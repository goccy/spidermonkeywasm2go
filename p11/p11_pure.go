//go:build !arm64 && !amd64

package p11

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p10"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn206(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var R, k, o, z, A, B, C, D, l, S, c, e, g, T, p, h float64
	var E, F, q, G, b, aj, r, j, U, ak, f, H, al, w, I, am float64
	var s, an, t, ao, V, i, ap, u, aq, W, ar, X, as, at, x, au float64
	var av, n, aw, ax, ay, Y, Z, v, az, aa, ab, aA, aB, y, aC, ac float64
	var aD, aE, J, aF, aG, aH, aI, ad, aJ, aK, aL, aM, aN, K, ae, aO float64
	var aP, L, aQ, aR, aS, aT, M, aU, aV, af, aW, aX, aY, aZ, a0, a1 float64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ag, N float64
	var bg, bh, O, P, bi, d, bj, bk, ah, Q, ai float64
	R = base.F64_mul(l0, l0)
	k = base.F64_mul(l0, R)
	o = float64(360)
	m.StepsLeft = a - 1
	z = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(35999.0502909)), float64(357.5291092)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0001536)))), base.F64_div(k, float64(2.449e+07))), o)
	a = m.StepsLeft
	A = base.F64_mul(l0, k)
	m.StepsLeft = a - 1
	B = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(445267.1114034)), float64(297.85019021)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0018819)))), base.F64_div(k, float64(545868))), base.F64_div(A, float64(-1.13065e+08))), o)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(477198.8675055)), float64(134.9633964)), base.F64_mul(l0, base.F64_mul(l0, float64(0.0087414)))), base.F64_div(k, float64(69699))), base.F64_div(A, float64(-1.4712e+07))), o)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(483202.0175233)), float64(93.272095)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0036539)))), base.F64_div(k, float64(-3.526e+06))), base.F64_div(A, float64(8.6331e+08))), o)
	a = m.StepsLeft
	if base.F64_lt(D, float64(0)) != 0 {
		l = base.F64_add(D, o)
	} else {
		l = D
	}
	S = float64(0)
	c = base.F64_mul(l, S)
	if base.F64_lt(C, S) != 0 {
		e = base.F64_add(C, float64(360))
	} else {
		e = C
	}
	if base.F64_lt(z, float64(0)) != 0 {
		g = base.F64_add(z, float64(360))
	} else {
		g = z
	}
	T = float64(0)
	p = base.F64_mul(g, T)
	if base.F64_lt(B, T) != 0 {
		h = base.F64_add(B, float64(360))
	} else {
		h = B
	}
	E = float64(0)
	F = base.F64_mul(h, E)
	q = base.F64_add(p, F)
	G = base.F64_add(e, q)
	b = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	aj = Fn209(m, base.F64_mul(base.F64_add(c, G), b))
	a = m.StepsLeft
	r = base.F64_add(h, h)
	j = base.F64_add(p, r)
	U = base.F64_sub(j, e)
	m.StepsLeft = a - 1
	ak = Fn209(m, base.F64_mul(base.F64_add(c, U), b))
	a = m.StepsLeft
	f = base.F64_mul(e, E)
	H = base.F64_add(f, j)
	m.StepsLeft = a - 1
	al = Fn209(m, base.F64_mul(base.F64_add(c, H), b))
	a = m.StepsLeft
	w = base.F64_add(e, e)
	I = base.F64_add(w, q)
	m.StepsLeft = a - 1
	am = Fn209(m, base.F64_mul(base.F64_add(c, I), b))
	a = m.StepsLeft
	s = base.F64_add(g, F)
	m.StepsLeft = a - 1
	an = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(f, s)), b))
	a = m.StepsLeft
	t = base.F64_add(l, l)
	m.StepsLeft = a - 1
	ao = Fn209(m, base.F64_mul(base.F64_add(t, base.F64_add(f, q)), b))
	a = m.StepsLeft
	V = float64(-2)
	i = base.F64_mul(e, V)
	m.StepsLeft = a - 1
	ap = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, j)), b))
	a = m.StepsLeft
	u = base.F64_sub(r, g)
	m.StepsLeft = a - 1
	aq = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(u, e)), b))
	a = m.StepsLeft
	W = base.F64_add(e, j)
	m.StepsLeft = a - 1
	ar = Fn209(m, base.F64_mul(base.F64_add(c, W), b))
	a = m.StepsLeft
	X = base.F64_add(f, u)
	m.StepsLeft = a - 1
	as = Fn209(m, base.F64_mul(base.F64_add(c, X), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	at = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(s, e)), b))
	a = m.StepsLeft
	x = base.F64_add(h, p)
	m.StepsLeft = a - 1
	au = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(x, f)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	av = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, s)), b))
	a = m.StepsLeft
	n = base.F64_mul(l, V)
	m.StepsLeft = a - 1
	aw = Fn209(m, base.F64_mul(base.F64_add(n, H), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn209(m, base.F64_mul(base.F64_add(t, G), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn209(m, base.F64_mul(base.F64_add(n, G), b))
	a = m.StepsLeft
	Y = float64(4)
	Z = base.F64_mul(h, Y)
	v = base.F64_add(p, Z)
	m.StepsLeft = a - 1
	az = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(v, e)), b))
	a = m.StepsLeft
	aa = float64(3)
	ab = base.F64_mul(e, aa)
	m.StepsLeft = a - 1
	aA = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(ab, q)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aB = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, v)), b))
	a = m.StepsLeft
	y = base.F64_add(g, r)
	m.StepsLeft = a - 1
	aC = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(y, e)), b))
	a = m.StepsLeft
	ac = base.F64_add(f, y)
	m.StepsLeft = a - 1
	aD = Fn209(m, base.F64_mul(base.F64_add(c, ac), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aE = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(x, e)), b))
	a = m.StepsLeft
	J = base.F64_add(g, h)
	m.StepsLeft = a - 1
	aF = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(J, f)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aG = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, u)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aH = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(w, j)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aI = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(f, v)), b))
	a = m.StepsLeft
	ad = base.F64_mul(e, float64(-3))
	m.StepsLeft = a - 1
	aJ = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(ad, j)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aK = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, s)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aL = Fn209(m, base.F64_mul(base.F64_add(t, U), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aM = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, u)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aN = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, x)), b))
	a = m.StepsLeft
	K = base.F64_add(g, g)
	ae = base.F64_sub(r, K)
	m.StepsLeft = a - 1
	aO = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(f, ae)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aP = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(w, s)), b))
	a = m.StepsLeft
	L = base.F64_add(K, F)
	m.StepsLeft = a - 1
	aQ = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(f, L)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aR = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(ae, e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = Fn209(m, base.F64_mul(base.F64_add(n, W), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aT = Fn209(m, base.F64_mul(base.F64_add(t, H), b))
	a = m.StepsLeft
	M = base.F64_sub(Z, g)
	m.StepsLeft = a - 1
	aU = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(M, e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aV = Fn209(m, base.F64_mul(base.F64_add(t, I), b))
	a = m.StepsLeft
	af = base.F64_add(p, base.F64_mul(h, aa))
	m.StepsLeft = a - 1
	aW = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(af, e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, y)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aY = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, M)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aZ = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(L, e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a0 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(base.F64_add(K, r), e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a1 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, y)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn209(m, base.F64_mul(base.F64_add(n, X), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a3 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, v)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a4 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(base.F64_mul(e, Y), q)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a5 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(f, M)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a6 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(x, i)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a7 = Fn209(m, base.F64_mul(base.F64_add(n, ac), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a8 = Fn209(m, base.F64_mul(base.F64_add(n, I), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a9 = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, J)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ba = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(i, af)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(ad, v)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bc = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(w, u)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bd = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(e, L)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	be = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_sub(J, e)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bf = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(ab, j)), b))
	a = m.StepsLeft
	ag = float64(360)
	m.StepsLeft = a - 1
	N = Fn578(m, base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(-0.0015786)), float64(481267.88123421)), base.F64_div(R, float64(538841))), base.F64_div(k, float64(-6.5194e+07)))), float64(218.3164477)), ag)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bg = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(131.849)), float64(119.75)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bh = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(479264.29)), float64(53.09)), b))
	a = m.StepsLeft
	if base.F64_lt(N, E) != 0 {
		O = base.F64_add(N, ag)
	} else {
		O = N
	}
	P = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	bi = Fn209(m, base.F64_mul(base.F64_sub(O, l), P))
	a = m.StepsLeft
	d = base.F64_add(base.F64_add(base.F64_mul(l0, float64(-0.002516)), float64(1)), base.F64_mul(l0, base.F64_mul(l0, float64(-7.4e-06))))
	m.StepsLeft = a - 1
	bj = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(l0, float64(-1934.134)), float64(124.9)), base.F64_mul(l0, base.F64_mul(l0, float64(0.002063)))), P))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bk = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(l0, float64(72001.5377)), float64(201.11)), base.F64_mul(l0, base.F64_mul(l0, float64(0.00057)))), P))
	a = m.StepsLeft
	ah = float64(360)
	m.StepsLeft = a - 1
	Q = Fn578(m, base.F64_add(base.F64_add(base.F64_mul(bi, float64(0.001962)), base.F64_add(base.F64_mul(bh, float64(0.000318)), base.F64_add(base.F64_mul(bg, float64(0.003958)), base.F64_add(O, base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aj, float64(6.288774e+06)), base.F64_mul(ak, float64(1.274027e+06))), base.F64_mul(al, float64(658314))), base.F64_mul(am, float64(213618))), base.F64_mul(an, base.F64_mul(d, float64(-185116)))), base.F64_mul(ao, float64(-114332))), base.F64_mul(ap, float64(58793))), base.F64_mul(aq, base.F64_mul(d, float64(57066)))), base.F64_mul(ar, float64(53322))), base.F64_mul(as, base.F64_mul(d, float64(45758)))), base.F64_mul(at, base.F64_mul(d, float64(-40923)))), base.F64_mul(au, float64(-34720))), base.F64_mul(av, base.F64_mul(d, float64(-30383)))), base.F64_mul(aw, float64(15327))), base.F64_mul(ax, float64(-12528))), base.F64_mul(ay, float64(10980))), base.F64_mul(az, float64(10675))), base.F64_mul(aA, float64(10034))), base.F64_mul(aB, float64(8548))), base.F64_mul(aC, base.F64_mul(d, float64(-7888)))), base.F64_mul(aD, base.F64_mul(d, float64(-6766)))), base.F64_mul(aE, float64(-5163))), base.F64_mul(aF, base.F64_mul(d, float64(4987)))), base.F64_mul(aG, base.F64_mul(d, float64(4036)))), base.F64_mul(aH, float64(3994))), base.F64_mul(aI, float64(3861))), base.F64_mul(aJ, float64(3665))), base.F64_mul(aK, base.F64_mul(d, float64(-2689)))), base.F64_mul(aL, float64(-2602))), base.F64_mul(aM, base.F64_mul(d, float64(2390)))), base.F64_mul(aN, float64(-2348))), base.F64_mul(aO, base.F64_mul(d, base.F64_mul(d, float64(2236))))), base.F64_mul(aP, base.F64_mul(d, float64(-2120)))), base.F64_mul(aQ, base.F64_mul(d, base.F64_mul(d, float64(-2069))))), base.F64_mul(aR, base.F64_mul(d, base.F64_mul(d, float64(2048))))), base.F64_mul(aS, float64(-1773))), base.F64_mul(aT, float64(-1595))), base.F64_mul(aU, base.F64_mul(d, float64(1215)))), base.F64_mul(aV, float64(-1110))), base.F64_mul(aW, float64(-892))), base.F64_mul(aX, base.F64_mul(d, float64(-810)))), base.F64_mul(aY, base.F64_mul(d, float64(759)))), base.F64_mul(aZ, base.F64_mul(d, base.F64_mul(d, float64(-713))))), base.F64_mul(a0, base.F64_mul(d, base.F64_mul(d, float64(-700))))), base.F64_mul(a1, base.F64_mul(d, float64(691)))), base.F64_mul(a2, base.F64_mul(d, float64(596)))), base.F64_mul(a3, float64(549))), base.F64_mul(a4, float64(537))), base.F64_mul(a5, base.F64_mul(d, float64(520)))), base.F64_mul(a6, float64(-487))), base.F64_mul(a7, base.F64_mul(d, float64(-399)))), base.F64_mul(a8, float64(-381))), base.F64_mul(a9, base.F64_mul(d, float64(351)))), base.F64_mul(ba, float64(-340))), base.F64_mul(bb, float64(330))), base.F64_mul(bc, base.F64_mul(d, float64(327)))), base.F64_mul(bd, base.F64_mul(d, base.F64_mul(d, float64(-323))))), base.F64_mul(be, base.F64_mul(d, float64(299)))), base.F64_mul(bf, float64(294))), float64(1e+06)))))), base.F64_add(base.F64_mul(bj, float64(-0.004778)), base.F64_mul(bk, float64(-0.0003667)))), ah)
	a = m.StepsLeft
	if base.F64_lt(Q, float64(0)) != 0 {
		ai = base.F64_add(Q, ah)
	} else {
		ai = Q
	}
	m.StepsLeft = a
	return ai
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, p, f, q, g, e, h, i, j, k, r, s, l, n, o int32
	m.StepsLeft = b - 1
	c = Fn3273(m, l0-852, l1)
	a = m.M
	b = m.StepsLeft
	d = l0 - 940
	p = *(*int32)(unsafe.Add(a, uint32(d)+616))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + p
	f = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if uint32(c) < uint32(f) {
		q = *(*int32)(unsafe.Add(a, uint32(d)+92))
		g = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
		m.StepsLeft = b - 1
		e = Fn3281(m, d+24, c, l1, g, l1-g, l0+88)
		a = m.M
		b = m.StepsLeft
		if c != 0 {
			h = 1073741823
			i = e + 1
			if uint32(h) <= uint32(i) {
				j = h
			} else {
				j = i
			}
			*(*int32)(unsafe.Add(a, uint32(l3))) = j
		} else {
			if 3221225472 <= uint32(e-1073741823) {
				k = 1073741823
				r = *(*int32)(unsafe.Add(a, uint32(d)+28))
				s = *(*int32)(unsafe.Add(a, uint32(r)+52))
				l = s + e
				if uint32(k) <= uint32(l) {
					n = k
				} else {
					n = l
				}
				o = n
			} else {
				o = 1073741823
			}
			*(*int32)(unsafe.Add(a, uint32(l3))) = o
		}
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn10874(m, c, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var aE uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A2, ak4, k, cW, A3, ak5, ak6, ak7, A4, ak8, ak9, A5, n, ala, bK, alb int32
	var alc, ald, ale, alf, alg, alh, ali, x, alj, hf, A6, alk, A7, A8, A9, all int32
	var Ba, Bb, Bc, alm, Bd, Be, Bf, aln, Bg, Bh, Bi, alo, Bj, Bk, Bl, alp int32
	var Bm, Bn, Bo, alq, Bp, hg, alr, oH, hh, hi, oI, hj, hk, als, oJ, alt int32
	var oK, hl, Bq, Br, hm, alu, Bs, Bt, oL, v, Bu, hn, Bv, alv, Bw, Bx int32
	var alw, oM, By, ho, Bz, alx, BA, oN, BB, BC, BD, aly, alz, ei, ej, BE int32
	var BF, BG, alA, BH, alB, alC, alD, alE, ek, alF, el, BI, BJ, BK, alG, BL int32
	var alH, alI, alJ, alK, em, en, BM, BN, BO, alL, BP, alM, alN, alO, alP, eo int32
	var ep, BQ, BR, BS, alQ, BT, alR, alS, alT, alU, hp, alV, BU, alW, alX, bL int32
	var alY, alZ, al0, BV, al1, al2, al3, eq, al4, al5, al6, al7, al8, BW, hq, al9 int32
	var ama, hr, amb, hs, amc, BX, amd, BY, ame, amf, BZ, amg, er, B0, es, B1 int32
	var B2, B3, amh, ami, amj, amk, B4, cX, aml, amm, B5, amn, amo, amp, amq, amr int32
	var ams, B6, et, oO, amt, ht, amu, B7, amv, amw, hu, B8, amx, amy, amz, B9 int32
	var amA, Ca, Cb, amB, amC, amD, cY, amE, amF, amG, amH, Cc, amI, Cd, amJ, Ce int32
	var amK, amL, amM, oP, amN, amO, Cf, amP, amQ, eu, amR, cZ, oQ, hv, amS, oR int32
	var amT, oS, hw, Cg, amU, amV, amW, Ch, amX, amY, oT, amZ, oU, hx, Ci, am0 int32
	var am1, Cj, Ck, am2, am3, am4, Cl, ev, am5, Cm, Cn, Co, am6, Cp, am7, am8 int32
	var am9, ana, Cq, hy, Cr, Cs, Ct, anb, Cu, Cv, Cw, hz, anc, Cx, Cy, and int32
	var Cz, CA, CB, CC, hA, CD, CE, CF, ane, CG, CH, CI, hB, anf, CJ, CK int32
	var ang, CL, CM, CN, anh, ew, ani, CO, anj, oV, CP, oW, oX, ba, ank, anl int32
	var anm, CQ, CR, ann, CS, aF, oY, ano, anp, anq, CT, CU, anr, ans, oZ, hC int32
	var CV, ant, CW, CX, hD, anu, CY, CZ, C0, C1, o0, o1, o2, o3, o4, anv int32
	var o5, hE, anw, o6, o7, anx, o8, C2, ex, anz, anA, anB, c0, C3, anC, anD int32
	var anE, aU, hF, anF, c1, C4, bb, C5, C6, anG, bc, C7, C8, C9, Da, o9 int32
	var pa, ey, Db, bd, Dc, Dd, anH, be, De, Df, Dg, Dh, ez, Di, Dj, hG int32
	var anI, Dk, Dl, hH, anJ, anK, anL, ae, Dm, Dn, anM, Do, anN, Dp, Dq, Dr int32
	var Ds, c, anO, d, e, pb, anP, anQ, anR, anS, anT, Dt, anU, Du, anV, anW int32
	var anX, pc, anY, anZ, Dv, an0, Dw, an1, an2, an3, pd, an4, an5, Dx, an6, Dy int32
	var an7, an8, an9, pe, aoa, aob, Dz, aoc, DA, aod, aoe, aof, pf, aog, aoh, DB int32
	var aoi, DC, aoj, aok, aol, pg, aom, aon, DD, aoo, DE, aop, aoq, aor, ph, aos int32
	var aot, DF, aou, DG, aov, aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG int32
	var aoH, DH, bf, DI, DJ, DK, bg, DL, DM, DN, DO, DP, DQ, DR, DS, DT int32
	var DU, pi, aoI, aoJ, aoK, aoL, aoM, DV, aoN, DW, aoO, aoP, aoQ, pj, aoR, aoS int32
	var DX, aoT, DY, aoU, aoV, aoW, pk, aoX, aoY, DZ, aoZ, D0, ao0, ao1, ao2, pl int32
	var ao3, ao4, D1, ao5, D2, ao6, ao7, ao8, pm, ao9, apa, D3, apb, D4, apc, apd int32
	var ape, pn, apf, apg, D5, aph, D6, api, apj, apk, po, apl, apm, D7, apn, D8 int32
	var apo, app, apq, apr, aps, apt, apu, apv, apw, apx, apy, apz, apA, bh, D9, Ea int32
	var Eb, bi, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, pp, apB, apC, apD int32
	var apE, apF, Em, apG, En, apH, apI, apJ, pq, apK, apL, Eo, apM, Ep, apN, apO int32
	var apP, pr, apQ, apR, Eq, apS, Er, apT, apU, apV, ps, apW, apX, Es, apY, Et int32
	var apZ, ap0, ap1, pt, ap2, ap3, Eu, ap4, Ev, ap5, ap6, ap7, pu, ap8, ap9, Ew int32
	var aqa, Ex, aqb, aqc, aqd, pv, aqe, aqf, Ey, aqg, Ez, aqh, aqi, aqj, aqk, aql int32
	var aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, bj, EA, EB, EC, bk, ED, EE, EF int32
	var EG, EH, EI, EJ, EK, EL, EM, aqu, aqv, aqw, pw, aqx, hI, aqy, EN, aqz int32
	var EO, aqA, eA, px, hJ, hK, py, hL, q, hM, hN, aqB, cp, aqC, hO, aqD int32
	var aqE, eB, EP, hP, EQ, V, pz, aqF, ER, ES, aqG, ET, aqH, aqI, aqJ, aqK int32
	var aqL, aqM, eC, pA, hQ, EU, bM, EV, W, EW, aqN, EX, aqO, EY, aqP, aqQ int32
	var aqR, aqS, aqT, aqU, EZ, aqV, aqW, aqX, eD, E0, hR, aqY, aqZ, c2, aq0, aq1 int32
	var aq2, aG, pB, E1, aq3, E2, aq4, E3, E4, aq5, aq6, aq7, E5, c3, aq8, pC int32
	var E6, E7, aq9, ara, E8, arb, eE, cq, hS, E9, arc, Fa, ard, are, Fb, Fc int32
	var Fd, af, arf, arg, Fe, arh, Ff, ari, Fg, arj, ark, arl, pD, arm, arn, Fh int32
	var aro, Fi, Fj, Fk, arp, eF, cr, Fl, arq, arr, Fm, Fn, ars, art, hT, hU int32
	var Fo, aru, arv, arw, Fp, Fq, Fr, Fs, pE, arx, pF, cs, eG, pG, Ft, bN int32
	var Fu, X, Fv, ary, Fw, arz, Fx, arA, arB, arC, arD, arE, arF, Fy, arG, arH int32
	var arI, eH, Fz, hV, arJ, arK, c4, arL, arM, arN, aH, pH, FA, arO, FB, arP int32
	var FC, FD, arQ, arR, arS, FE, c5, arT, pI, FF, FG, arU, arV, FH, arW, eI int32
	var ct, hW, FI, arX, FJ, arY, arZ, FK, FL, FM, ag, ar0, ar1, FN, ar2, FO int32
	var ar3, FP, ar4, ar5, ar6, pJ, ar7, ar8, FQ, ar9, FR, FS, FT, asa, bO, FU int32
	var Y, FV, asb, FW, asc, FX, asd, ase, asf, asg, ash, asi, FY, asj, ask, asl int32
	var eJ, FZ, hX, asm, asn, c6, aso, asp, asq, aI, pK, F0, asr, F1, ass, F2 int32
	var F3, ast, asu, asv, F4, c7, asw, pL, F5, F6, asx, asy, F7, asz, eK, cu int32
	var hY, F8, asA, F9, asB, asC, Ga, Gb, Gc, ah, asD, asE, Gd, asF, Ge, asG int32
	var Gf, asH, asI, asJ, pM, asK, asL, Gg, asM, Gh, Gi, Gj, Gk, asN, eL, asO int32
	var hZ, Gl, asP, eM, asQ, h0, asR, asS, h1, pN, pO, pP, asT, asU, pQ, eN int32
	var h2, h3, pR, asV, asW, asX, h4, Gm, h5, Gn, asY, Go, Gp, Gq, asZ, as0 int32
	var Gr, as1, as2, bl, Gs, as3, as4, as5, as6, as7, pS, Gt, as8, as9, ata, pT int32
	var atb, atc, pU, Gu, Gv, atd, eO, Gw, h6, ate, z, pV, aJ, Gx, atf, atg int32
	var ath, Gy, ati, Gz, atj, atk, atl, atm, atn, GA, ato, GB, atp, h7, atq, h8 int32
	var GC, pW, atr, eP, ats, h9, att, atu, ia, pX, pY, pZ, atv, atw, p0, eQ int32
	var ib, ic, p1, atx, aty, atz, id, GD, ie, GE, atA, GF, GG, GH, atB, atC int32
	var GI, atD, atE, bm, GJ, atF, atG, atH, atI, atJ, p2, GK, atK, atL, atM, p3 int32
	var atN, atO, p4, GL, GM, atP, atQ, atR, atS, GN, atT, atU, atV, atW, atX, atY int32
	var atZ, at0, p5, GO, at1, GP, ig, at2, ih, GQ, p6, at3, eR, at4, ii, at5 int32
	var at6, ij, p7, p8, p9, at7, at8, qa, eS, ik, il, qb, at9, aua, aub, im int32
	var GR, in, GS, auc, GT, GU, GV, aud, aue, GW, auf, aug, bn, GX, auh, aui int32
	var auj, auk, aul, qc, GY, aum, aun, auo, qd, aup, auq, qe, GZ, G2, aur, io int32
	var aus, ip, G3, qf, aut, eT, auu, iq, auv, auw, ir, qg, qh, qi, aux, auy int32
	var qj, eU, is, it, qk, auz, auA, auB, iu, G4, iv, G5, auC, G6, G7, G8 int32
	var auD, auE, G9, auF, auG, bo, Ha, auH, auI, auJ, auK, auL, ql, Hb, auM, auN int32
	var auO, qm, auP, auQ, qn, Hc, Hd, auR, He, Hf, auS, eV, auT, iw, Hg, auU int32
	var eW, auV, ix, auW, auX, iy, qo, qp, qq, auY, auZ, qr, eX, iz, iA, qs int32
	var au0, au1, au2, iB, Hh, iC, Hi, au3, Hj, Hk, Hl, au4, au5, Hm, au6, au7 int32
	var bp, Hn, au8, au9, ava, avb, avc, qt, Ho, avd, ave, avf, qu, avg, avh, qv int32
	var Hp, Hq, avi, avj, bP, qw, avk, avl, bQ, qx, avm, avn, bR, qy, avo, eY int32
	var Hr, iD, Hs, qz, avp, avq, avr, Ht, qA, j, E, avs, iE, avt, Hu, avu int32
	var avv, iF, avw, Hv, avx, l, avy, c8, bq, Hw, avz, c9, bS, avA, Hx, avB int32
	var Hy, avC, avD, avE, avF, avG, avH, Hz, avI, avJ, avK, avL, br, avM, HA, HB int32
	var avN, HC, iG, HD, avO, qB, HE, avP, HF, HG, HH, avQ, qC, HI, avR, HJ int32
	var HK, avS, avT, avU, avV, avW, da, avX, HL, qD, qE, iH, avY, db, qF, avZ int32
	var iI, eZ, HM, e0, av0, av1, dc, bT, av2, HN, av3, HO, av4, av5, av6, av7 int32
	var av8, av9, HP, awa, awb, awc, awd, bs, awe, HQ, HR, awf, HS, iJ, HT, awg int32
	var qG, HU, awh, HV, HW, HX, awi, qH, HY, awj, HZ, H0, awk, awl, awm, awn int32
	var awo, H1, e1, iK, H2, awp, H3, awq, iL, awr, H4, aws, awt, iM, awu, H5 int32
	var awv, aww, dd, H6, qI, H7, awx, H8, bt, awy, H9, Ia, awz, Ib, Ic, awA int32
	var awB, awC, awD, awE, awF, qJ, awG, awH, Id, Ie, awI, awJ, awK, qK, e2, awL int32
	var aV, awM, If, awN, Ig, iN, Ih, awO, qL, Ii, awP, Ij, Ik, Il, awQ, qM int32
	var Im, awR, In, Io, awS, awT, awU, awV, awW, de, awX, Ip, qN, qO, iO, awY int32
	var df, qP, awZ, iP, e3, Iq, e4, aw0, qQ, Ir, aw1, Is, bu, aw2, It, Iu int32
	var aw3, Iv, Iw, aw4, aw5, aw6, aw7, aw8, aw9, qR, axa, axb, Ix, Iy, axc, axd int32
	var axe, qS, e5, axf, aW, axg, Iz, axh, IA, iQ, IB, axi, qT, IC, axj, ID int32
	var IE, IF, axk, qU, IG, axl, IH, II, axm, axn, axo, axp, axq, IJ, e6, iR int32
	var IK, axr, IL, axs, iS, axt, IM, axu, axv, iT, axw, IN, axx, axy, dg, e7 int32
	var IO, e8, axz, axA, axB, IP, IQ, axC, axD, axE, qV, axF, IR, axG, axH, aX int32
	var IS, axI, IT, iU, IU, axJ, qW, IV, axK, IW, IX, IY, axL, qX, IZ, axM int32
	var I0, I1, axN, axO, axP, axQ, axR, dh, axS, I2, qY, qZ, iV, axT, di, q0 int32
	var axU, iW, e9, I3, fa, axV, fb, axW, axX, axY, I4, I5, axZ, ax0, ax1, q1 int32
	var ax2, I6, ax3, ax4, aY, I7, ax5, I8, iX, I9, ax6, q2, Ja, ax7, Jb, Jc int32
	var Jd, ax8, q3, Je, ax9, Jf, Jg, aya, ayb, ayc, ayd, aye, Jh, fc, iY, Ji int32
	var ayf, Jj, ayg, dj, fd, Jk, ai, ayh, ayi, ayj, Jl, Jm, ayk, ayl, aym, fe int32
	var Jn, iZ, ayn, ayo, dk, ayp, ayq, ayr, cv, q4, Jo, ays, Jp, ayt, Jq, Jr int32
	var ayu, ayv, ayw, Js, cw, i0, Jt, ayx, Ju, ayy, ayz, Jv, Jw, Jx, aj, ayA int32
	var ayB, Jy, ayC, Jz, ayD, JA, ayE, ayF, ayG, q5, ayH, ayI, JB, ayJ, q6, ayK int32
	var JC, ayL, ayM, aZ, JD, ayN, JE, i1, JF, ayO, q7, JG, ayP, JH, JI, JJ int32
	var ayQ, q8, JK, ayR, JL, JM, ayS, ayT, ayU, ayV, ayW, dl, ayX, JN, q9, ra int32
	var i2, ayY, dm, rb, ayZ, i3, ff, JO, fg, ay0, ak, ay1, ay2, ay3, JP, JQ int32
	var ay4, ay5, ay6, fh, JR, i4, ay7, ay8, dn, ay9, aza, azb, cx, rc, JS, azc int32
	var JT, azd, JU, JV, aze, azf, azg, JW, cy, i5, JX, azh, JY, azi, azj, JZ int32
	var J0, J1, al, azk, azl, J2, azm, J3, azn, J4, azo, azp, azq, rd, azr, azs int32
	var J5, azt, re, azu, J6, azv, azw, a0, J7, azx, J8, i6, J9, azy, rf, Ka int32
	var azz, Kb, Kc, Kd, azA, rg, Ke, azB, Kf, Kg, azC, azD, azE, azF, azG, Kh int32
	var fi, i7, Ki, azH, Kj, azI, do, fj, Kk, fk, azJ, azK, azL, Kl, Km, azM int32
	var azN, azO, rh, azP, Kn, azQ, azR, Ko, dp, azS, Kp, ri, rj, i8, azT, dq int32
	var rk, azU, i9, fl, Kq, fm, azV, fn, azW, azX, azY, Kr, Ks, azZ, az0, az1 int32
	var rl, az2, Kt, az3, az4, Ku, Kv, fo, ja, Kw, az5, az6, rm, az7, jb, az8 int32
	var dr, az9, Kx, aAa, Ky, Kz, aAb, aAc, aAd, aAe, aAf, aAg, jc, aAh, KA, aAi int32
	var aAj, KB, ds, aAk, KC, rn, ro, jd, aAl, dt, rp, aAm, je, fp, KD, fq int32
	var aAn, jf, aAo, du, aAp, KE, aAq, KF, KG, aAr, aAs, aAt, aAu, aAv, aAw, jg int32
	var aAx, KH, aAy, aAz, KI, KJ, fr, jh, KK, aAA, aAB, ji, aAC, KL, aAD, aAE int32
	var jj, aAF, KM, aAG, aAH, cz, aAI, jk, rq, jl, aAJ, fs, ft, aAK, fu, jm int32
	var rr, KN, fv, jn, aAL, dv, aAM, jo, aAN, KO, aAO, aAP, jp, aAQ, KP, aAR int32
	var rs, aAS, rt, jq, jr, js, ru, KQ, aAT, jt, rv, KR, KS, KT, KU, rw int32
	var ju, aAU, aAV, dw, aAW, jv, aAX, KV, aAY, aAZ, jw, aA0, KW, aA1, J, r int32
	var rx, aA2, aA3, KX, aA4, aA5, aA6, KY, cA, aA7, aA8, fw, aA9, KZ, aBa, K0 int32
	var K1, K2, aBb, K3, K4, K5, K6, K7, aBc, aBd, aBe, aBf, aBg, fx, K8, aBh int32
	var aBi, K9, aBj, fy, La, aBk, Lb, aBl, Lc, Ld, aBm, fz, aBn, ry, aBo, aBp int32
	var dx, aBq, bU, Le, aBr, aBs, aBt, aBu, aBv, Lf, fA, aBw, rz, aBx, jx, aBy int32
	var aBz, Lg, Lh, aBA, aBB, Li, dy, aBC, fB, aBD, Lj, aBE, Lk, Ll, Lm, aBF int32
	var Ln, Lo, Lp, Lq, aBG, Lr, aBH, aBI, aBJ, aK, Ls, rA, rB, aBK, rC, aBL int32
	var Lt, aBM, aBN, aBO, aBP, aBQ, fC, aBR, rD, aBS, jy, aBT, aBU, aBV, Lu, Lv int32
	var Lw, rE, aBW, jz, aBX, Lx, aBY, aL, bv, Ly, Lz, LA, bw, LB, LC, LD int32
	var LE, LF, LG, LH, LI, LJ, LK, aBZ, aB0, rF, aB1, jA, aB2, LL, aB3, O int32
	var s, rG, aB4, aB5, LM, aB6, aB7, aB8, LN, cB, aB9, aCa, fD, aCb, LO, aCc int32
	var LP, LQ, LR, aCd, LS, LT, LU, LV, LW, aCe, aCf, aCg, aCh, aCi, fE, LX int32
	var aCj, aCk, LY, aCl, fF, LZ, aCm, L0, aCn, L2, L3, aCo, fG, aCp, rH, aCq int32
	var aCr, dz, aCs, bV, L4, aCt, aCu, aCv, aCw, aCx, L5, fH, aCy, rI, aCz, jB int32
	var aCA, aCB, L6, Ma, Mb, Mc, rJ, Md, Me, aCC, aCD, Mf, dA, aCE, fI, aCF int32
	var Mg, aCG, Mh, Mi, Mj, aCH, Mk, Ml, Mm, Mn, aCI, Mo, aCJ, aCK, aCL, aM int32
	var Mp, rK, rL, aCM, rM, aCN, Mq, aCO, aCP, aCQ, aCR, aCS, fJ, aCT, rN, aCU int32
	var jC, aCV, aCW, aCX, Mr, Ms, Mt, dB, aCY, jD, aCZ, Mu, aC0, aC1, jE, aC2 int32
	var Mv, aC3, rO, Mw, Mx, jF, My, jG, Mz, aC4, aC5, aC6, MA, MB, dC, MC int32
	var jH, jI, MD, aC7, aC8, aC9, aDa, rP, ME, jJ, MF, aDb, MG, dD, aDc, jK int32
	var aDd, MH, aDe, aDf, jL, aDg, MI, aDh, jM, aDi, MJ, MK, rQ, ML, jN, aDj int32
	var aDk, MM, MN, rR, MO, jO, jP, MP, MQ, aDl, am, aDm, jQ, aDn, MR, aDo int32
	var aDp, jR, aDq, MS, aDr, A, MT, rS, aDs, MU, fK, an, rT, aDt, MV, MW int32
	var aDu, MX, aDv, aDw, aDx, aDy, aDz, aDA, fL, rU, jS, MY, MZ, bW, bX, aDB int32
	var M0, aDC, M1, aDD, aDE, aDF, aDG, aDH, aDI, M2, aDJ, aDK, aDL, M3, M4, M5 int32
	var aDM, dE, fM, M6, aDN, aDO, M7, M8, aDP, aDQ, jT, jU, aDR, M9, aDS, aDT int32
	var aDU, Na, Nb, Nc, Nd, rV, aDV, aDW, rW, cC, fN, rX, Ne, Nf, bY, bZ int32
	var aDX, Ng, aDY, Nh, aDZ, aD0, aD1, aD2, aD3, aD4, Ni, aD5, aD6, aD7, Nj, Nk int32
	var Nl, aD8, Nm, b0, b1, aD9, Nn, aEa, No, aEb, aEc, aEd, aEe, aEf, aEg, Np int32
	var aEh, aEi, aEj, Nq, Nr, aEk, aEl, fO, aEm, jV, Ns, aEn, fP, aEo, jW, aEp int32
	var aEq, jX, rY, rZ, r0, aEr, aEs, r1, fQ, jY, jZ, r2, aEt, aEu, aEv, j0 int32
	var Nt, j1, Nu, aEw, Nv, Nw, Nx, aEx, aEy, Ny, aEz, aEA, bx, Nz, aEB, aEC int32
	var aED, aEE, aEF, r3, NA, aEG, aEH, aEI, r4, aEJ, aEK, r5, NB, NC, aEL, ND int32
	var aEM, j2, aEN, NE, aEO, aEP, j3, aEQ, NF, aER, NG, r6, aES, aET, aEU, by int32
	var ao, NH, aEV, NI, aEW, aEX, NJ, aEY, aEZ, aE0, NK, aE1, aE2, aE3, aE4, aE5 int32
	var fR, aE6, j4, NL, aE7, fS, aE8, j5, aE9, aFa, j6, r7, r8, r9, aFb, aFc int32
	var sa, fT, j7, j8, sb, aFd, aFe, aFf, j9, NM, ka, NN, aFg, NO, NP, NQ int32
	var aFh, aFi, NR, aFj, aFk, bz, NS, aFl, aFm, aFn, aFo, aFp, sc, NT, aFq, aFr int32
	var aFs, sd, aFt, aFu, se, NU, NV, aFv, NW, dF, aFw, kb, aFx, NX, aFy, aFz int32
	var kc, aFA, NY, aFB, aFC, fU, sf, aFD, kd, aFE, NZ, aFF, N0, ke, sg, aa int32
	var aFG, kf, aFH, N1, aFI, N2, N3, aFJ, kg, N4, sh, kh, N5, N6, si, aFK int32
	var sj, b2, fV, bA, aFL, fW, ki, fX, sk, aFM, N7, N8, N9, sl, Oa, Ob int32
	var Oc, Od, Oe, sm, Of, aFN, Og, sn, so, Oh, Oi, kj, Oj, Ok, sp, dG int32
	var kk, sq, ap, aFO, fY, kl, fZ, sr, aFP, Ol, Om, On, ss, Oo, Op, Oq int32
	var Or, Os, st, Ot, aFQ, su, sv, sw, aFR, Ou, km, Ov, Ow, Ox, f0, Oy int32
	var aFS, sx, sy, sz, aFT, Oz, aFU, aFV, aFW, f1, kn, OA, OB, OC, aFX, OD int32
	var sA, sB, OE, OF, aFY, b3, sC, aFZ, aF0, OG, OH, OI, OJ, aF1, bB, sD int32
	var ko, OK, aF2, OL, OM, kp, aF3, ON, OO, OP, OQ, sE, sF, sG, sH, sI int32
	var aF4, sJ, kq, aF5, sK, sL, aF6, OR, OS, sM, aF7, aF8, aF9, aGa, OT, aGb int32
	var OU, OV, aGc, aGd, OW, aGe, aGf, kr, OX, aq, f2, aN, aGg, aGh, OY, aGi int32
	var aGj, OZ, a1, aGk, f3, O0, O1, ks, O2, sN, O3, sO, O4, O5, O6, aGl int32
	var O7, O8, O9, Pa, Pb, sP, sQ, sR, Pc, aGm, Pd, Pe, Pf, sS, sT, Pg int32
	var aGn, aGo, Ph, Pi, aGp, aGq, kt, aGr, aGs, Pj, cD, sU, Pk, aGt, Pl, P int32
	var aGu, f4, Pm, Pn, ku, Po, kv, Pp, sV, Pq, Pr, sW, aGv, Ps, Pt, Pu int32
	var Pv, Pw, kw, sX, sY, Px, aGw, Py, Pz, PA, PB, sZ, s0, PC, aGx, PD int32
	var aGy, a2, aGz, PE, PF, s1, kx, s2, PG, s3, s4, PH, PI, PJ, s5, PK int32
	var PL, s6, PM, s7, s8, s9, aGA, PN, PO, ky, aGB, PP, PQ, aGC, aGD, PR int32
	var PS, PT, aGE, PU, PV, aGF, ta, PW, PX, aGG, tb, aGH, kz, tc, PY, PZ int32
	var cE, P0, aGI, kA, P1, P2, aGJ, P3, aGK, P4, aGL, P5, kB, P6, aGM, P7 int32
	var P8, P9, Qa, Qb, Qc, dH, dI, Qd, Qe, td, te, Qf, tf, Qg, Qh, Qi int32
	var tg, Qj, Qk, th, Ql, Qm, ti, tj, Qn, Qo, Qp, Qq, dJ, dK, aGN, aGO int32
	var aGP, tk, tl, Qr, Qs, Qt, aGQ, Qu, a3, tm, aGR, Qv, Qw, Qx, Qy, kC int32
	var Qz, QA, QB, cF, ar, QC, a4, QD, aGS, aGT, QE, aGU, QF, aGV, aGW, QG int32
	var aGX, aGY, QH, aGZ, aG0, aG1, QI, aG2, QJ, aG3, QK, aG4, aG5, QL, aG6, aG7 int32
	var QM, aG8, aG9, QN, aHa, aHb, aHc, QO, aHd, QP, aHe, aHf, aHg, aHh, aHi, tn int32
	var QQ, aHj, aHk, aHl, to, aHm, aHn, aHo, aHp, bC, tp, aHq, QR, QS, QT, QU int32
	var bD, QV, kD, tq, kE, aHr, f5, f6, aHs, f7, kF, ab, QW, f8, QX, b4 int32
	var QY, aHt, aHu, QZ, aHv, Q0, aHw, aHx, Q1, aHy, aHz, Q2, aHA, aHB, aHC, Q3 int32
	var aHD, Q4, aHE, Q5, aHF, aHG, Q6, aHH, aHI, Q7, aHJ, aHK, Q8, Q9, Ra, Rb int32
	var aHL, Rc, aHM, Rd, tr, ts, Re, tt, Rf, Rg, aHN, Rh, Ri, aHO, Rj, kG int32
	var Rk, Rl, Rm, Rn, kH, tu, Ro, tv, tw, Rp, Rq, tx, Rr, Rs, Rt, ty int32
	var Ru, tz, tA, tB, aHP, Rv, Rw, tC, Rx, aHQ, Ry, Rz, aHR, aHS, aHT, RA int32
	var aHU, aHV, aHW, RB, aHX, RC, aHY, aHZ, aH0, aH1, aH2, tD, RD, aH3, aH4, aH5 int32
	var tE, aH6, aH7, kI, f9, aH8, aH9, aIa, b5, tF, aIb, aIc, dL, aId, RE, RF int32
	var tG, RG, kJ, aIe, aIf, RH, RI, tH, RJ, RK, RL, RM, tI, tJ, RN, RO int32
	var RP, RQ, RR, RS, RT, RU, RV, b6, RW, aIg, ga, RX, kK, RY, aO, gb int32
	var tK, t, aIh, cG, gc, RZ, tL, R0, kL, R1, kM, R2, tM, R3, R4, tN int32
	var aIi, R5, R6, R7, R8, R9, tO, tP, kN, Sa, aIj, Sb, Sc, Sd, Se, Sf int32
	var a5, Sg, aIk, gd, aIl, Sh, aIm, aIn, aIo, aIp, aIq, aIr, Si, aIs, aIt, Sj int32
	var Sk, aIu, aIv, kO, dM, ge, aIw, aIx, aIy, aIz, aIA, aIB, aIC, Sl, aID, aIE int32
	var Sm, Sn, aIF, aIG, kP, aIH, aII, kQ, aIJ, b7, tQ, tR, So, kR, Sp, Sq int32
	var kS, tS, tT, aIK, Sr, Ss, St, Su, tU, tV, tW, aIL, Sv, Sw, Sx, aIM int32
	var Sy, aIN, aIO, tX, Sz, aIP, aIQ, kT, SA, SB, kU, tY, SC, tZ, SD, aIR int32
	var SE, SF, SG, SH, SI, t0, t1, t2, SJ, SK, aIS, SL, SM, SN, SO, t3 int32
	var kV, aIT, aIU, aIV, SP, aIW, aIX, SQ, SR, SS, t4, ST, aIY, SU, kW, t5 int32
	var SV, t6, t7, SW, SX, SY, t8, SZ, S0, t9, S1, ua, ub, uc, aIZ, S2 int32
	var S3, ud, aI0, S4, S5, aI1, S6, S7, S8, aI2, S9, Ta, aI3, ue, Tb, Tc int32
	var aI4, uf, ug, Td, Te, cH, Tf, aI5, kX, Tg, Th, aI6, Ti, aI7, Tj, aI8 int32
	var Tk, kY, Tl, aI9, Tm, Tn, To, Tp, Tq, Tr, dN, Ts, dO, Tt, uh, ui int32
	var Tu, uj, Tv, Tw, Tx, uk, Ty, Tz, ul, TA, TB, um, un, TC, TD, TE int32
	var TF, gf, cI, TG, aJa, aJb, aJc, aJd, aJe, uo, up, TH, TI, TJ, aJf, TK int32
	var aJg, b8, uq, TL, aJh, ur, aJi, us, ut, aJj, TM, TN, TO, TP, TQ, kZ int32
	var k0, k1, TR, k2, k3, k4, ac, k5, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, lf, aJk, lg, uu, aJl, H, cJ, aJm, lh, gg, uv, aJn, li, gh, aJo int32
	var lj, aJp, B, lk, TS, G, Z, a6, aJq, gi, TT, uw, TU, ll, TV, lm int32
	var TW, ux, TX, TY, uy, aJr, TZ, T1, T2, T3, T4, ln, T5, uz, uA, aJs int32
	var T6, T7, T8, T9, cK, Ua, Ub, aJt, aJu, Uc, aJv, aJw, aJx, aJy, aJz, aJA int32
	var Ud, aJB, aJC, Ue, Uf, aJD, aJE, lo, aJF, dP, aJG, aJH, aJI, aJJ, aJK, aJL int32
	var aJM, Ug, aJN, aJO, Uh, Ui, aJP, aJQ, lp, aJR, aJS, aJT, b9, aJU, gj, Uj int32
	var Uk, lq, Ul, uB, Um, uC, Un, Uo, Up, Uq, aJV, Ur, Us, Ut, Uu, Uv int32
	var uD, uE, uF, Uw, Ux, aJW, Uy, Uz, UA, UB, UC, UD, UE, UF, aJX, aJY int32
	var uG, aJZ, UG, aJ0, aJ1, UH, UI, UJ, uH, UK, aJ2, UL, lr, uI, UM, uJ int32
	var uK, UN, UO, uL, UP, UQ, UR, uM, US, uN, uO, uP, aJ3, UT, UU, uQ int32
	var aJ4, UV, UW, aJ5, UX, aJ6, aJ7, UY, UZ, aJ8, uR, U0, U1, aJ9, uS, uT int32
	var U2, U3, cL, U4, aKa, ls, U5, U6, aKb, U7, aKc, U8, aKd, U9, lt, Va int32
	var aKe, Vb, Vc, Vd, Ve, Vf, Vg, dQ, Vh, dR, Vi, uU, uV, Vj, uW, Vk int32
	var Vl, Vm, uX, Vn, Vo, uY, Vp, Vq, uZ, u0, Vr, Vs, Vt, Vu, gk, cM int32
	var Vv, aKf, aKg, aKh, aKi, aKj, u1, u2, Vw, Vx, Vy, aKk, dS, u3, u4, aKl int32
	var as, u5, aKm, Vz, VA, VB, VC, aKn, lu, u6, u7, aKo, dT, VD, aKp, aKq int32
	var aKr, VE, aKs, aKt, aKu, aKv, dU, VF, aKw, aKx, aKy, VG, aKz, aKA, aKB, aKC int32
	var aKD, aKE, aKF, VH, dV, lv, aKG, u8, u9, va, vb, vc, lw, vd, ve, vf int32
	var vg, vh, vi, vj, vk, vl, vm, vn, VI, VJ, lx, aKH, ca, vo, aKI, aKJ int32
	var aKK, y, u, Q, vp, VK, gl, aKL, aKM, VL, aKN, aKO, aKP, VM, cb, aKQ int32
	var ly, gm, lz, VN, vq, S, gn, VO, VP, aKR, aKS, aKT, VQ, aKU, aKV, aKW int32
	var aKX, VR, vr, aKY, gp, VS, VT, lA, VU, lB, vs, VV, VW, vt, aKZ, VX int32
	var VY, VZ, V0, lC, vu, vv, aK0, V1, V2, V3, V4, gq, vw, V5, V6, V7 int32
	var lD, lE, V8, vx, vy, V9, Wa, Wb, Wc, vz, aP, Wd, gr, We, Wf, aK1 int32
	var aK2, aK3, Wg, aK4, aK5, aK6, aK7, Wh, vA, aK8, gs, Wi, Wj, lF, Wk, lG int32
	var vB, Wl, Wm, vC, aK9, Wn, Wo, Wp, Wq, lH, vD, vE, aLa, Wr, Ws, Wt int32
	var Wu, gt, vF, aLb, Wv, aLc, Ww, lI, Wx, Wy, Wz, vG, WA, WB, WC, WD int32
	var WE, vH, WF, lJ, vI, aQ, WG, gu, WH, WI, aLd, aLe, aLf, WJ, aLg, aLh int32
	var aLi, aLj, WK, vJ, aLk, gv, WL, WM, lK, WN, lL, vK, WO, WP, vL, aLl int32
	var WQ, WR, WS, WT, lM, vM, vN, aLm, WU, WV, WW, WX, gw, vO, aLn, aLo int32
	var gx, WY, WZ, vP, W0, W1, cc, gy, aLp, aLq, aLr, aLs, aLt, W2, aLu, W3 int32
	var lN, lO, vQ, W4, W5, vR, lP, aLv, W6, W7, W8, W9, vS, Xa, Xb, Xc int32
	var Xd, vT, lQ, Xe, aLw, Xf, Xg, aLx, Xh, Xi, Xj, Xk, gz, aLy, Xl, aLz int32
	var aLA, aLB, cN, Xm, vU, aLC, vV, Xn, aLD, aLE, aLF, aLG, Xo, vW, aLH, aLI int32
	var aLJ, aLK, Xp, Xq, aLL, aLM, lR, aLN, Xr, aLO, aLP, gA, gB, aLQ, lS, vX int32
	var aLR, bE, cO, lT, aLS, aLT, aLU, aLV, aLW, Xs, aLX, Xt, lU, lV, vY, Xu int32
	var Xv, vZ, lW, aLY, Xw, Xx, Xy, Xz, v0, XA, XB, XC, XD, v1, lX, XE int32
	var aLZ, XF, XG, aL0, XH, XI, XJ, XK, gC, aL1, XL, aL2, aL3, aL4, aL5, gD int32
	var v2, XM, aL6, aL7, aL8, aL9, XN, dW, v3, aMa, aMb, aMc, v4, aMd, XO, aMe int32
	var aMf, lY, lZ, dX, gE, dY, aMg, aMh, cd, v5, aMi, aMj, ce, v6, aMk, XP int32
	var XQ, XR, XS, v7, v8, v9, XT, wa, XU, wb, wc, wd, we, wf, wg, wh int32
	var wi, wj, XV, i, wk, l3, w, wl, at, wm, wn, wo, wp, wq, wr, aMl int32
	var XW, ws, XX, wt, XY, gF, aMm, aMn, aMo, aMp, aMq, gG, XZ, aMr, X0, aMs int32
	var aMt, X1, aMu, aMv, X2, X3, X4, wu, X5, wv, X6, gH, aMw, aMx, aMy, aMz int32
	var aMA, gI, X7, aMB, X8, aMC, aMD, X9, aME, aMF, Ya, Yb, aMG, ww, aMH, wx int32
	var Yc, Yd, l4, Ye, l5, Yf, aMI, aMJ, aMK, Yg, Yh, dZ, Yi, l6, l7, Yj int32
	var aML, aMM, aMN, aMO, wy, Yk, l8, Yl, aMP, Ym, wz, aMQ, R, cP, aMR, l9 int32
	var wA, ma, aMS, gJ, gK, aMT, gL, mb, mc, gM, wB, aMU, aMV, aMW, aMX, aMY int32
	var aMZ, aM0, aM1, Yn, aM2, aM3, Yo, md, me, gN, aM4, Yp, Yq, Yr, aM5, Ys int32
	var Yt, Yu, aM6, wC, aM7, aM8, aM9, aNa, Yv, Yw, aNb, wD, aNc, aNd, aNe, d0 int32
	var aNf, mf, aNg, Yx, aNh, aNi, mg, aNj, Yy, aNk, aNl, h, aNm, Yz, mh, aNn int32
	var YA, YB, YC, cf, wE, YD, aNo, aNp, YE, YF, aNq, aNr, aNs, aNt, aNu, YG int32
	var YH, aNv, aNw, YI, aNx, aNy, YJ, aNz, wF, aNA, YK, aNB, YL, aNC, aND, aNE int32
	var aNF, YM, mi, aNG, YN, mj, wG, wH, aNH, aNI, aNJ, wI, aNK, aNL, mk, aNM int32
	var aNN, YO, aNO, wJ, YP, YQ, gO, YR, YS, aNP, gP, aNQ, YT, aNR, aNS, ml int32
	var aNT, aNU, YU, aNV, wK, aNW, bF, YV, wL, aNX, cQ, aNY, YW, YX, d1, YY int32
	var wM, wN, YZ, wO, Y0, Y1, Y2, wP, Y3, aNZ, wQ, Y4, Y5, aN0, wR, Y6 int32
	var aN1, aN2, Y7, mm, aN3, Y8, Y9, aN4, wS, mn, Za, wT, d2, Zb, Zc, wU int32
	var wV, wW, Zd, aN5, Ze, aN6, aN7, Zf, Zg, Zh, wX, Zi, wY, wZ, Zj, Zk int32
	var Zl, Zm, aN8, aN9, aOa, mo, w0, w1, aOb, aOc, aOd, w2, aOe, aOf, mp, aOg int32
	var aOh, Zn, aOi, w3, Zo, Zp, Zq, Zr, Zs, aOj, mq, aOk, Zt, aOl, w4, aOm int32
	var aOn, Zu, aOo, K, w5, Zv, aOp, aOq, Zw, Zx, aOr, aOs, aOt, aOu, w6, w7 int32
	var gQ, mr, Zy, Zz, w8, w9, xa, xb, ZA, ms, ZB, xc, xd, ZC, ZD, ZE int32
	var aOv, aOw, mt, aOx, ZF, xe, xf, xg, ZG, ZH, ZI, ZJ, ZK, a7, xh, xi int32
	var gR, xj, ZL, xk, xl, ZM, ZN, ZO, ZP, ZQ, ZR, mu, ZS, ZT, xm, ZU int32
	var ZV, xn, ZW, xo, xp, ZX, ZY, ZZ, Z0, Z1, xq, xr, Z2, aOy, Z3, xs int32
	var Z4, xt, xu, Z5, Z6, Z7, Z8, Z9, xv, aaa, aOz, aab, aOA, xw, aac, xx int32
	var xy, aad, aae, xz, aaf, aag, aR, aah, aOB, aai, xA, aOC, aaj, aak, aal, aOD int32
	var aam, xB, aOE, aan, aao, aOF, gS, aap, aaq, mv, aar, mw, xC, aas, aat, xD int32
	var aOG, aau, aav, aaw, aax, xE, mx, xF, aOH, aay, aaz, aaA, aaB, aaC, gT, aOI int32
	var aaD, aOJ, aOK, aOL, xG, aaE, aaF, aOM, aON, xH, aOO, aOP, aOQ, aOR, aaG, my int32
	var aaH, aOS, aOT, aOU, aOV, aaI, aOW, xI, aOX, aaJ, aOY, aaK, aOZ, aO0, aO1, aaL int32
	var aaM, aO2, aO3, aaN, aO4, aaO, aO5, aaP, aO6, aaQ, aaR, d3, aO7, mz, aO8, aaS int32
	var aO9, aPa, mA, aPb, aaT, aPc, xJ, aaU, aPd, au, aPe, mB, aPf, aaV, aPg, aPh int32
	var mC, aPi, aaW, aPj, F, cg, a8, aaX, aPk, C, aaY, aaZ, aa0, aPl, aPm, aPn int32
	var aPo, aa1, aPp, aPq, aPr, aPs, aPt, mD, xK, mE, mF, mG, aa2, mH, aPu, aPv int32
	var xL, xM, aPw, aa3, aPx, aa4, aPy, aPz, aPA, gU, xN, mI, aa5, bG, xO, mJ int32
	var aa6, aPB, aa7, aa8, mK, aPC, aa9, aba, abb, abc, xP, xQ, xR, xS, xT, aPD int32
	var xU, mL, aPE, xV, xW, aPF, abd, xX, abe, aPG, aPH, aPI, aPJ, abf, aPK, abg int32
	var aPL, aPM, aPN, mM, aPO, abh, aPP, aPQ, mN, aPR, abi, aPS, mO, gV, abj, xY int32
	var abk, gW, aPT, abl, abm, abn, aPU, abo, aPV, aPW, aPX, aPY, d4, aPZ, mP, aP0 int32
	var abp, aP1, aP2, mQ, aP3, abq, aP4, aP5, bH, abr, aP6, abs, aP7, abt, xZ, x0 int32
	var aP8, mR, aP9, abu, aQa, aQb, aQc, x1, aQd, x2, mS, abv, aQe, aQf, aQg, abw int32
	var aQh, aQi, x3, aQj, x4, mT, abx, aQk, aQl, aby, abz, aQm, x5, abA, abB, aQn int32
	var aQo, aQp, abC, aQq, abD, aQr, f, x6, aS, g, abE, abF, abG, aQs, abH, aQt int32
	var aQu, aQv, x7, aQw, mU, aQx, abI, aQy, abJ, x8, abK, aQz, x9, abL, abM, aQA int32
	var ya, yb, abN, aQB, yc, aQC, abO, abP, aQD, aQE, mV, aQF, abQ, aQG, abR, aQH int32
	var abS, yd, abT, aQI, ch, aT, mW, aQJ, abU, aQK, ye, abV, aQL, abW, yf, abX int32
	var yg, abY, abZ, aQM, ab0, ab1, mX, yh, aQN, aQO, aQP, aQQ, aQR, ci, yi, aQS int32
	var aQT, cj, yj, aQU, aQV, mY, aQW, ab2, ab3, yk, ab4, ab5, I, aQX, aQY, ab6 int32
	var ab7, mZ, aQZ, ab8, yl, aQ0, aQ1, ab9, aQ2, d5, aQ3, aca, m0, acb, aQ4, aQ5 int32
	var acc, acd, aQ6, aQ7, aQ8, aQ9, aRa, aRb, ace, acf, aRc, aRd, aRe, ym, aRf, yn int32
	var acg, aRg, aRh, ach, aci, aRi, aRj, acj, yo, aRk, ack, acl, yp, acm, aRl, yq int32
	var acn, aco, yr, aRm, aRn, aRo, acp, gX, aRp, aRq, acq, aRr, aRs, aRt, aRu, aRv int32
	var acr, aRw, acs, act, acu, ys, aRx, aRy, bI, yt, m1, acv, aRz, acw, acx, m2 int32
	var aRA, acy, acz, acA, acB, yu, yv, yw, yx, yy, aRB, yz, m3, aRC, yA, yB int32
	var aRD, acC, acD, yC, aRE, aRF, aRG, aRH, acE, aRI, acF, av, aRJ, aRK, aRL, aw int32
	var acG, acH, aRM, acI, acJ, acK, acL, acM, acN, aRN, aRO, acO, yD, aRP, m4, aRQ int32
	var acP, aRR, acQ, U, aRS, acR, acS, yE, acT, m5, aRT, aRU, acU, acV, yF, acW int32
	var yG, acX, acY, aRV, m6, aRW, aRX, m7, aRY, aRZ, aR0, aR1, gY, aR2, acZ, ac0 int32
	var yH, ac1, m8, aR3, aR4, ac2, ac3, m9, yI, yJ, aR5, ac4, yK, yL, yM, aR6 int32
	var ac5, aR7, yN, ac6, ac7, na, aR8, yO, aR9, ac8, o, ac9, nb, aSa, ada, yP int32
	var aSb, ax, yQ, aSc, adb, yR, adc, aSd, yS, aSe, aSf, aSg, aSh, add, nc, aSi int32
	var ade, yT, aSj, ay, yU, aSk, adf, yV, adg, aSl, yW, aSm, aSn, aSo, aSp, gZ int32
	var adh, adi, yX, yY, g0, D, nd, ne, adj, adk, aSq, aSr, aSs, aSt, adl, aSu int32
	var aSv, adm, adn, ado, aSw, aSx, aSy, adp, aSz, aSA, yZ, aSB, aSC, nf, aSD, aSE int32
	var adq, aSF, g1, adr, y0, ads, y1, aSG, y2, adt, aSH, adu, adv, adw, adx, ady int32
	var y3, aSI, adz, adA, aSJ, aSK, ng, nh, ni, y4, adB, adC, aSL, adD, adE, y5 int32
	var adF, nj, aSM, aSN, adG, adH, y6, adI, d6, aSO, y7, g2, g3, aSP, aSQ, y8 int32
	var aSR, y9, aSS, adJ, aST, aSU, cR, za, zb, aSV, aSW, adK, adL, zc, adM, adN int32
	var zd, adO, adP, aSX, adQ, aSY, d7, aSZ, adR, nk, aS0, aS1, aS2, aS3, adS, aS4 int32
	var aS5, adT, bJ, ze, cS, zf, aS6, zg, adU, adV, adW, adX, adY, adZ, zh, ad0 int32
	var ad1, aS7, ad2, aS8, d8, aS9, ad, nl, aTa, nm, aTb, aTc, aTd, ad3, aTe, aTf int32
	var aTg, ad4, nn, aTh, ad5, zi, aTi, az, zj, aTj, ad6, zk, ad7, aTk, zl, aTl int32
	var aTm, aTn, aTo, ad8, no, aTp, ad9, zm, aTq, aA, zn, aTr, aea, zo, aeb, aTs int32
	var zp, aTt, aTu, aTv, aTw, g4, np, aTx, aec, aed, zq, nq, aee, aTy, aTz, aef int32
	var aeg, zr, zs, d9, aeh, ea, aei, nr, ns, aej, aek, cT, aTA, aTB, zt, aTC int32
	var aTD, zu, ael, aTE, zv, aem, aen, aTF, aeo, L, nt, aTG, ck, zw, aep, aTH int32
	var aTI, zx, aeq, eb, aTJ, aTK, zy, aer, zz, zA, aTL, aTM, aTN, aTO, aTP, aTQ int32
	var aTR, zB, g5, aTS, aTT, aTU, zC, zD, zE, aTV, aes, aTW, aet, aeu, zF, nu int32
	var nv, zG, aev, aTX, aTY, aTZ, aew, aex, nw, aT0, aey, zH, aT1, aB, zI, aT2 int32
	var aez, zJ, aeA, aT3, zK, aT4, aT5, aT6, aT7, aT8, aeB, zL, aeC, nx, aT9, aeD int32
	var zM, aUa, aC, zN, aUb, aeE, zO, aeF, aUc, zP, aUd, aUe, aUf, aUg, a9, aUh int32
	var ny, aUi, aeG, aUj, aUk, nz, aUl, aeH, aUm, aUn, nA, aUo, aeI, aUp, aeJ, aUq int32
	var ec, aUr, aeK, aUs, aUt, aeL, aUu, aUv, aeM, aUw, aUx, zQ, aUy, aeN, aUz, aUA int32
	var aeO, aeP, aUB, aUC, aeQ, aeR, aUD, aeS, aUE, aUF, ed, aeT, g6, aeU, aeV, aeW int32
	var aUG, aUH, aUI, aUJ, aeX, ee, aUK, aUL, aeY, aUM, aUN, aUO, aUP, aUQ, aUR, aeZ int32
	var aUS, ae0, N, nB, aUT, ae1, aUU, ae2, nC, nD, cl, ae3, ae4, ae5, aUV, aUW int32
	var ae6, aUX, aUY, g7, aUZ, aU0, aU1, ae7, aU2, ae8, aU3, ae9, aU4, aU5, aU6, nE int32
	var aU7, cm, afa, aU8, aU9, afb, aVa, zR, afc, aVb, afd, aVc, afe, p, aVd, aVe int32
	var aVf, aVg, aff, afg, ef, zS, zT, afh, afi, aVh, aVi, aVj, afj, aVk, nF, afk int32
	var aVl, aVm, aVn, aVo, aVp, aVq, zU, afl, aVr, zV, aVs, aD, zW, aVt, afm, zX int32
	var afn, aVu, zY, aVv, aVw, aVx, aVy, aVz, aVA, aVB, zZ, aVC, aVD, aVE, nG, nH int32
	var nI, aVF, nJ, aVG, afo, aVH, nK, aVI, afp, aVJ, afq, aVK, aVL, afr, aVM, aVN int32
	var afs, aVO, aVP, aVQ, aVR, z0, aVS, aVT, aft, aVU, afu, aVV, aVW, afv, aVX, aVY int32
	var afw, aVZ, aV0, aV1, aV2, z1, aV3, aV4, afx, aV5 int32
	var afy, aV6, afz, afA, afB, aV7, z2, aV8, aV9, afC, afD, nL, afE, afF, afG, afH int64
	var afI, afJ, aWa, aWb, aWc, nM, aWd, nN, T, cU, z3, z4, aWe, aWf, aWg, aWh int64
	var aWi, aWj, aWk, aWl, aWm, aWn, afK, aWo, aWp, aWq, aWr, aWs, afL, aWt, aWu, aWv int64
	var aWw, aWx, aWy, aWz, aWA, aWB, aWC, afM, aWD, aWE, aWF, aWG, aWH, afN, aWI, aWJ int64
	var aWK, aWL, aWM, aWN, aWO, aWP, aWQ, aWR, afO, aWS, aWT, aWU, aWV, aWW, afP, afQ int64
	var afR, afS, aWX, aWY, aWZ, nO, z5, aW0, aW1, nP, z6, aW2, aW3, nQ, z7, aW4 int64
	var aW5, afT, afU, afV, aW6, afW, aW7, aW8, afX, afY, nR, afZ, af0, z8, aW9, af1 int64
	var af2, af3, aXa, aXb, aXc, aXd, nS, z9, aXe, nT, Aa, af4, af5, af6, aXf, af7 int64
	var aXg, aXh, af8, af9, nU, aga, agb, Ab, aXi, agc, agd, age, aXj, aXk, aXl, agf int64
	var agg, agh, aXm, agi, aXn, aXo, agj, agk, nV, agl, agm, Ac, aXp, agn, ago, agp int64
	var aXq, aXr, aXs, aXt, aXu, aXv, aXw, agq, agr, ags, aXx, agt, aXy, aXz, agu, agv int64
	var nW, agw, agx, Ad, aXA, agy, agz, agA, aXB, aXC, aXD, agB, agC, agD, aXE, agE int64
	var aXF, aXG, agF, agG, nX, agH, agI, Ae, aXH, agJ, agK, agL, aXI, aXJ, aXK, agM int64
	var agN, agO, aXL, agP, aXM, aXN, agQ, agR, nY, agS, agT, Af, aXO, agU, agV, agW int64
	var aXP, aXQ, aXR, aXS, aXT, agX, Ag, nZ, aXU, Ah, agY, n0, agZ, ag0, Ai, aXV int64
	var aXW, aXX, aXY, aXZ, aX0, Aj, ag1, n1, aX1, aX2, ag2, Ak, n2, aX3, Al, ag3 int64
	var n3, ag4, ag5, Am, aX4, aX5, ag6, aX6, ag7, aX7, aX8, ag8, n4, ag9, aha, ahb int64
	var aX9, aYa, aYb, aYc, An, ahc, n5, ahd, ahe, ahf, aYd, ahg, aYe, aYf, ahh, ahi int64
	var n6, ahj, ahk, Ao, aYg, ahl, ahm, ahn, aYh, aYi, aYj, aYk, aYl, aho, Ap, n7 int64
	var aYm, Aq, ahp, n8, ahq, ahr, Ar, aYn, aYo, aYp, aYq, aYr, aYs, As, ahs, n9 int64
	var aYt, aYu, aht, At, oa, aYv, Au, ahu, ob, ahv, ahw, Av, aYw, aYx, ahx, aYy int64
	var ahy, aYz, aYA, ahz, oc, ahA, ahB, ahC, aYB, aYC, aYD, aYE, Aw, ahD, od, ahE int64
	var ahF, ahG, aYF, ahH, aYG, aYH, ahI, ahJ, oe, ahK, ahL, Ax, aYI, ahM, ahN, ahO int64
	var aYJ, aYK, aYL, ahP, ahQ, ahR, aYM, ahS, aYN, aYO, ahT, ahU, of, ahV, ahW, Ay int64
	var aYP, ahX, ahY, ahZ, aYQ, aYR, aYS, eg, ah0, ah1, ah2, aYT, ah3, aYU, aYV, ah4 int64
	var ah5, og, ah6, ah7, Az, aYW, ah8, ah9, aia, aYX, aYY, aYZ, oh, AA, oi, AB int64
	var oj, AC, aib, aic, aid, aY0, aie, aY1, aY2, aif, aig, ok, aih, aii, AD, aY3 int64
	var aij, aik, ail, aY4, aY5, aY6, aim, ain, aio, aY7, aip, aY8, aY9, aiq, air, ol int64
	var ais, ait, AE, aZa, aiu, aiv, aiw, aZb, aZc, aZd, aZe, aZf, aix, aiy, aiz, aZg int64
	var aZh, aZi, aZj, aZk, aZl, aZm, aZn, aZo, AF, aiA, aiB, aiC, aiD, aZp, aZq, AG int64
	var aiE, aiF, aiG, aiH, aZr, aZs, AH, aiI, aZt, aiJ, aZu, aiK, aiL, aZv, aiM, aZw int64
	var aZx, aiN, aiO, aiP, aiQ, aZy, aiR, aZz, aZA, aZB, AI, aZC, aiS, aiT, aiU, aiV int64
	var aiW, aZD, aiX, aiY, aiZ, aZE, ai0, aZF, aZG, ai1, ai2, om, ai3, ai4, AJ, aZH int64
	var ai5, ai6, ai7, aZI, aZJ, aZK, ai8, aZL, ai9, aja, ajb, aZM, ajc, aZN, aZO, ajd int64
	var aje, on, ajf, ajg, AK, aZP, ajh, aji, ajj, aZQ, aZR, aZS, ajk, ajl, ajm, aZT int64
	var ajn, aZU, aZV, ajo, ajp, oo, ajq, ajr, AL, aZW, ajs, ajt, aju, aZX, aZY, aZZ int64
	var op, ajv, aZ0, ajw, ajx, ajy, aZ1, ajz, aZ2, aZ3, ajA, ajB, oq, ajC, ajD, AM int64
	var aZ4, ajE, ajF, ajG, aZ5, aZ6, aZ7, ajH, ajI, ajJ, aZ8, ajK, aZ9, a0a, ajL, ajM int64
	var or, ajN, ajO, AN, a0b, ajP, ajQ, ajR, a0c, a0d, a0e, a0f, ajS, ajT, ajU, a0g int64
	var ajV, a0h, a0i, ajW, ajX, os, ajY, ajZ, AO, a0j, aj0, aj1, aj2, a0k, a0l, a0m int64
	var cn, a0n, aj3, aj4, ot, aj5, aj6, aj7, aj8, aj9, ou, aka, akb, cV, akc, akd int64
	var ov, ake, akf, ow, AP, akg, akh, ox, aki, akj, akk, oy, oz, akl, akm, akn int64
	var a0o, a0p, a0q, ako, a0r, akp, akq, akr, aks, a0s, akt, a0t, a0u, aku, akv, oA int64
	var akw, akx, AQ, a0v, aky, akz, akA, a0w, a0x, a0y, akB, akC, akD, a0z, akE, a0A int64
	var a0B, akF, akG, oB, akH, akI, AR, a0C, a0D, g8, g9, a0E, a0F, AS, a0G, a0H int64
	var a0I, a0J, a0K, a0L, a0M, a0N, a0O, a0P, a0Q, a0R, a0S, a0T, a0U, a0V, akJ, akK int64
	var akL, akM, oC, akN, akO, oD, AT, a0W, a0X, a0Y, a0Z int64
	var a00, AU, a01, akP, akQ, a02, a03, a04, akR, akS, AV, AW, akT, akU, ha, oE float64
	var AX, akV, akW, hb, akX, AY, oF, akY, AZ, a05, hc, akZ, A0, a06, ak0, ak1 float64
	var ak2, hd, co, eh, A1, ak3, he, oG, a07 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = alf, als, al2, al5, al9, amD, amH, ani, anr, ans, anw, aqB, as2, atb, atE, atN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = atS, atV, atW, aug, aup, auG, auP, au7, avg, aA9, aBr, aBv, aBD, aBL, aBM, aBQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCb, aCt, aCx, aCF, aCN, aCO, aCS, aDi, aDl, aEA, aEJ, aE0, aE3, aFk, aFt, aFE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aFW, aF0, aF5, aGr, aG0, aG9, aHm, aHB, aHK, aH6, aId, aJh, aJF, aJR, aKr, aKu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aKy, aKB, aLF, aLJ, aLN, aL8, aMc, aMl, aM9, aNe, aNC, aOo, aOZ, aPn, aPE, aQY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aRj, aRC, aRS, aR1, aR2, aR8, aSc, aSe, aSg, aSh, aSk, aSm, aSo, aSp, aSL, aSZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aTe, aTj, aTl, aTn, aTo, aTr, aTt, aTv, aTw, aTx, aTX, aT2, aT4, aT6, aT7, aUb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUd, aUf, aUg, aUT, aUV, aU1, aVo, aVt, aVv, aVx, aVy, aVC, aVS, aVU, aV3, aV5
	A2 = 0
	ak4 = m.G0
	k = ak4 - 1040
	m.G0 = k
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	A3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	ak5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak5 == A2 {
		bK = cW
		goto z
	}
	ak6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if ak6 == 0 {
		bK = cW
		goto z
	}
	ak7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak7 == 0 {
		bK = cW
		goto z
	}
	A4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if A4 == 0 {
		bK = cW
		goto z
	}
	ak8 = *(*int32)(unsafe.Add(a, _consts[4]))
	ak9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak8)))))
	if ak9 < 3 {
		bK = cW
		goto z
	}
	switch l2 {
	case 0:
		A5 = 8558707
		goto bS
	case 1:
		goto fe
	case 2:
		goto ff
	case 3:
		goto fg
	case 4:
		goto fh
	case 5:
		goto fi
	case 6:
		goto fj
	case 7:
		goto fk
	case 8:
		goto fl
	case 9:
		goto fm
	case 10:
		goto fn
	case 11:
		goto fo
	case 12:
		goto fp
	case 13:
		goto fq
	case 14:
		goto fr
	case 15:
		goto fs
	case 16:
		goto ft
	case 17:
		goto fu
	case 18:
		goto fv
	case 19:
		goto fw
	case 20:
		goto fx
	case 21:
		goto fy
	case 22:
		goto fz
	case 23:
		goto fA
	case 24:
		goto fB
	case 25:
		goto fC
	case 26:
		goto fD
	case 27:
		goto fE
	case 28:
		goto fF
	case 29:
		goto fG
	case 30:
		goto fH
	case 31:
		goto fI
	case 32:
		goto fJ
	case 33:
		goto fK
	case 34:
		goto fL
	case 35:
		goto fM
	case 36:
		goto fN
	case 37:
		goto fO
	case 38:
		goto fP
	case 39:
		goto fQ
	case 40:
		goto fR
	case 41:
		goto fS
	case 42:
		goto fT
	case 43:
		goto fU
	case 44:
		goto fV
	case 45:
		goto fW
	case 46:
		goto fX
	case 47:
		goto fY
	case 48:
		goto fZ
	case 49:
		goto f0
	case 50:
		goto f1
	case 51:
		goto f2
	case 52:
		goto f3
	case 53:
		goto f4
	case 54:
		goto f5
	case 55:
		goto f6
	case 56:
		goto f7
	case 57:
		goto f8
	default:
	case 90:
		goto f9
	case 91:
		goto ga
	case 92:
		goto gb
	case 93:
		goto gc
	case 94:
		goto gd
	case 95:
		goto ge
	case 96:
		goto gf
	case 97:
		goto gg
	case 98:
		goto gh
	case 99:
		goto gi
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8592603
	base.Wasm_trap_unreachable()
	for {
	}
z:
	alb = *(*int32)(unsafe.Add(a, uint32(bK)+136))
	*(*int32)(unsafe.Add(a, uint32(bK)+136)) = 0
	m.StepsLeft = b - 1
	Fn5620(m, A3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bK)+136)) = alb
	alc = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if alc != 99 {
		goto gj
	}
gk:
	alg = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if alg != 0 {
		goto gl
	}
gm:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	alj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))))
	if alj != 1 {
		goto O
	}
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = uint8(hf)
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = hf
	A6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if A6 == hf {
		goto bT
	}
	alk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))))
	A7 = int32(4) << (uint(32-alk) % 32)
	if A7 == 0 {
		goto bT
	}
	base.MemoryFill(m, A6, int32(0), A7)
bT:
	A8 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))) = A8
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = 0
	A9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if A9 == A8 {
		goto bU
	}
	all = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))))
	Ba = int32(4) << (uint(32-all) % 32)
	if Ba == 0 {
		goto bU
	}
	base.MemoryFill(m, A9, int32(0), Ba)
bU:
	Bb = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = Bb
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = 0
	Bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	if Bc == Bb {
		goto bV
	}
	alm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))))
	Bd = int32(4) << (uint(32-alm) % 32)
	if Bd == 0 {
		goto bV
	}
	base.MemoryFill(m, Bc, int32(0), Bd)
bV:
	Be = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = Be
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[21]))) = 0
	Bf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	if Bf == Be {
		goto bW
	}
	aln = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))))
	Bg = int32(4) << (uint(32-aln) % 32)
	if Bg == 0 {
		goto bW
	}
	base.MemoryFill(m, Bf, int32(0), Bg)
bW:
	Bh = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = Bh
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))) = 0
	Bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	if Bi == Bh {
		goto bX
	}
	alo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))))
	Bj = int32(4) << (uint(32-alo) % 32)
	if Bj == 0 {
		goto bX
	}
	base.MemoryFill(m, Bi, int32(0), Bj)
bX:
	Bk = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))) = Bk
	afy = 0
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[29]))) = afy
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = afy
	Bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	if Bl == Bk {
		goto bY
	}
	alp = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[32]))))
	Bm = int32(4) << (uint(32-alp) % 32)
	if Bm == 0 {
		goto bY
	}
	base.MemoryFill(m, Bl, int32(0), Bm)
bY:
	Bn = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33]))) = Bn
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34]))) = 0
	Bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	if Bo == Bn {
		goto bZ
	}
	alq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))))
	Bp = int32(4) << (uint(32-alq) % 32)
	if Bp == 0 {
		goto bZ
	}
	base.MemoryFill(m, Bo, int32(0), Bp)
bZ:
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	if hg == 0 {
		goto aC
	}
	alr = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	if alr == 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8615460
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = n
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, A4, 3, 8451839, k+368)
	a = m.M
	b = m.StepsLeft
	ala = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bK = ala
	goto z
bS:
	n = A5
	goto a
fe:
	A5 = 8551017
	goto bS
gi:
	n = 8554448
	goto a
gh:
	n = 8573525
	goto a
gg:
	n = 8573890
	goto a
gf:
	n = 8574451
	goto a
ge:
	n = 8574536
	goto a
gd:
	n = 8574929
	goto a
gc:
	n = 8575021
	goto a
gb:
	n = 8576659
	goto a
ga:
	n = 8577080
	goto a
f9:
	n = 8578319
	goto a
f8:
	n = 8571456
	goto a
f7:
	n = 8547444
	goto a
f6:
	n = 8550595
	goto a
f5:
	n = 8556769
	goto a
f4:
	n = 8554054
	goto a
f3:
	n = 8561813
	goto a
f2:
	n = 8577090
	goto a
f1:
	n = 8572254
	goto a
f0:
	n = 8550688
	goto a
fZ:
	n = 8578329
	goto a
fY:
	n = 8572094
	goto a
fX:
	n = 8550714
	goto a
fW:
	n = 8571628
	goto a
fV:
	n = 8547434
	goto a
fU:
	n = 8556755
	goto a
fT:
	n = 8554073
	goto a
fS:
	n = 8540642
	goto a
fR:
	n = 8567414
	goto a
fQ:
	n = 8576669
	goto a
fP:
	n = 8568598
	goto a
fO:
	n = 8571387
	goto a
fN:
	n = 8571263
	goto a
fM:
	n = 8563541
	goto a
fL:
	n = 8547418
	goto a
fK:
	n = 8547401
	goto a
fJ:
	n = 8546990
	goto a
fI:
	n = 8575031
	goto a
fH:
	n = 8551271
	goto a
fG:
	n = 8567152
	goto a
fF:
	n = 8551299
	goto a
fE:
	n = 8551434
	goto a
fD:
	n = 8560556
	goto a
fC:
	n = 8572075
	goto a
fB:
	n = 8572051
	goto a
fA:
	n = 8540498
	goto a
fz:
	n = 8551476
	goto a
fy:
	n = 8551254
	goto a
fx:
	n = 8551382
	goto a
fw:
	n = 8551458
	goto a
fv:
	n = 8551494
	goto a
fu:
	n = 8551359
	goto a
ft:
	n = 8572006
	goto a
fs:
	n = 8571246
	goto a
fr:
	n = 8554846
	goto a
fq:
	n = 8544895
	goto a
fp:
	n = 8551324
	goto a
fo:
	n = 8540580
	goto a
fn:
	n = 8540594
	goto a
fm:
	n = 8545171
	goto a
fl:
	n = 8569575
	goto a
fk:
	n = 8572085
	goto a
fj:
	n = 8551023
	goto a
fi:
	n = 8571636
	goto a
fh:
	n = 8559442
	goto a
fg:
	n = 8569528
	goto a
ff:
	n = 8564671
	goto a
gj:
	ald = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ald
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 99
	ale = *(*int32)(unsafe.Add(a, uint32(A3)+68))
	alf = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(ale)+1260)), base.Ui32(int32(-2))))
	goto gk
aD:
	afu = 8530192
	aVV = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(aVV+40)))
	m.StepsLeft = b - 1
	afv = Fn927(m, aVW)
	a = m.M
	b = m.StepsLeft
	aVX = *(*int32)(unsafe.Add(a, _consts[39]))
	if aVX < 0 {
		goto gp
	}
	m.StepsLeft = b - 1
	aVY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	afw = aVY
gq:
	aVZ = *(*int32)(unsafe.Add(a, _consts[40]))
	aV0 = *(*int32)(unsafe.Add(a, _consts[41]))
	aV1 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aV1 == 0 {
		goto gr
	}
	m.StepsLeft = b - 1
	aV2 = Fn1018(m, afu)
	a = m.M
	b = m.StepsLeft
	z1 = 25925896
	m.StepsLeft = b - 1
	aV3 = Fn985(m, afu, aV2, 1, z1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, z1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, z1)
	a = m.M
	b = m.StepsLeft
gr:
	m.StepsLeft = b - 1
	aV4 = Fn1018(m, afv)
	a = m.M
	b = m.StepsLeft
	afx = 25925896
	m.StepsLeft = b - 1
	aV5 = Fn985(m, afv, aV4, 1, afx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, afx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = aV0
	*(*int32)(unsafe.Add(a, _consts[40])) = aVZ
	if base.B2i32(afw == 0) == 0 {
		goto gs
	}
gt:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
P:
	afq = 8530256
	aVK = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(aVK+40)))
	m.StepsLeft = b - 1
	afr = Fn927(m, aVL)
	a = m.M
	b = m.StepsLeft
	aVM = *(*int32)(unsafe.Add(a, _consts[39]))
	if aVM < 0 {
		goto gu
	}
	m.StepsLeft = b - 1
	aVN = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	afs = aVN
gv:
	aVO = *(*int32)(unsafe.Add(a, _consts[40]))
	aVP = *(*int32)(unsafe.Add(a, _consts[41]))
	aVQ = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aVQ == 0 {
		goto gw
	}
	m.StepsLeft = b - 1
	aVR = Fn1018(m, afq)
	a = m.M
	b = m.StepsLeft
	z0 = 25925896
	m.StepsLeft = b - 1
	aVS = Fn985(m, afq, aVR, 1, z0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, z0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, z0)
	a = m.M
	b = m.StepsLeft
gw:
	m.StepsLeft = b - 1
	aVT = Fn1018(m, afr)
	a = m.M
	b = m.StepsLeft
	aft = 25925896
	m.StepsLeft = b - 1
	aVU = Fn985(m, afr, aVT, 1, aft)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aft)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = aVP
	*(*int32)(unsafe.Add(a, _consts[40])) = aVO
	if base.B2i32(afs == 0) == 0 {
		goto gx
	}
gy:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	aVJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aVJ+40))) = afp
	goto aD
C:
	afo = 0
	aVH = m.G0
	nK = aVH - 16
	m.G0 = nK
	*(*int32)(unsafe.Add(a, uint32(nK)+4)) = afo
	*(*int32)(unsafe.Add(a, uint32(nK))) = afo
	m.StepsLeft = b - 1
	aVI = Fn10873(m, 8584077, nK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aVI
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aVF = m.G0
	nJ = aVF - 16
	m.G0 = nJ
	*(*int32)(unsafe.Add(a, uint32(nJ)+4)) = nI
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nH
	m.StepsLeft = b - 1
	aVG = Fn10873(m, 8584077, nJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aVG
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = nG + 1040
	m.StepsLeft = b
	return
b1:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	alV = *(*int32)(unsafe.Add(a, uint32(hp)+136))
	*(*int32)(unsafe.Add(a, uint32(hp)+136)) = 3
	BU = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+388)) = uint8(BU)
	*(*uint8)(unsafe.Add(a, uint32(k)+384)) = uint8(BU)
	*(*int32)(unsafe.Add(a, uint32(k)+376)) = hp
	*(*int32)(unsafe.Add(a, uint32(k)+380)) = alV
	alW = *(*int32)(unsafe.Add(a, uint32(hp)))
	alX = *(*int32)(unsafe.Add(a, uint32(alW)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(alX)+76))
	*(*int32)(unsafe.Add(a, uint32(k)+384)) = bL
	if bL != 0 {
		goto gz
	}
gA:
	BW = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+388)) = uint8(BW)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	al9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hq)+2280)), base.Ui32(BW)))
	ama = *(*int32)(unsafe.Add(a, uint32(hq)+144))
	aV6 = *(*int64)(unsafe.Add(a, uint32(ama)+3200))
	*(*int64)(unsafe.Add(a, uint32(hq)+2352)) = aV6
	hr = k + 760
	amb = m.G0
	hs = amb - 16
	m.G0 = hs
	amc = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	BX = Fn918(m, amc, 1, hs+8)
	a = m.M
	b = m.StepsLeft
	if BX != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = 0
	afz = *(*int64)(unsafe.Add(a, uint32(hs)+8))
	afA = 1000000000
	afB = base.I64_div_u_s(afz, afA)
	*(*int64)(unsafe.Add(a, uint32(hr))) = afB
	aV7 = afz - afB*afA
	*(*uint32)(unsafe.Add(a, uint32(hr)+8)) = uint32(aV7)
gC:
	m.G0 = hs + 16
	BY = *(*int32)(unsafe.Add(a, uint32(hq)+144))
	z2 = *(*int64)(unsafe.Add(a, uint32(BY)+uint32(_consts[45])))
	if z2 == 0 {
		goto b2
	}
	aV8 = int64(*(*int32)(unsafe.Add(a, uint32(k)+768)))
	aV9 = *(*int64)(unsafe.Add(a, uint32(k)+760))
	ame = *(*int32)(unsafe.Add(a, uint32(BY)))
	amf = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+768)) = uint8(amf)
	afC = 9223372036854775807
	afD = aV8 + aV9*1000000000
	nL = afD - z2
	if uint64(afC) <= uint64(nL) {
		goto gD
	}
	afE = nL
gE:
	if 0 < nL {
		goto gF
	}
	afF = nL
gG:
	if uint64(z2) < uint64(afD) {
		goto gH
	}
	afG = afF
gI:
	*(*int64)(unsafe.Add(a, uint32(k)+760)) = afG
	BZ = *(*int32)(unsafe.Add(a, uint32(ame)+80))
	if BZ == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	m.T0[BZ].(func(*base.Module, int32, int32))(m, 46, hr)
	a = m.M
	b = m.StepsLeft
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+768)))
	if 3 <= uint32(amg) {
		goto n
	}
b2:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	B0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[46])))
	if B0 == 0 {
		goto b3
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[47])))
	B1 = B0 << 3
	B2 = 8
	B3 = B1 - B2
	if B3&B2 == 0 {
		goto gJ
	}
	B4 = es
gK:
	if B3 == 0 {
		goto b3
	}
	cX = B4
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aml = *(*int32)(unsafe.Add(a, uint32(er)))
	amm = *(*int32)(unsafe.Add(a, uint32(aml)+68))
	B5 = 0
	amn = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	amo = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.StepsLeft = b - 1
	m.T0[amo].(func(*base.Module, int32, int32, int32, int32))(m, amm, B5, l2, amn)
	a = m.M
	b = m.StepsLeft
	amp = *(*int32)(unsafe.Add(a, uint32(er)))
	amq = *(*int32)(unsafe.Add(a, uint32(amp)+68))
	amr = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	ams = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	m.StepsLeft = b - 1
	m.T0[ams].(func(*base.Module, int32, int32, int32, int32))(m, amq, B5, l2, amr)
	a = m.M
	b = m.StepsLeft
	B6 = cX + 16
	if B6 != es+B1 {
		cX = B6
		goto gL
	}
b3:
	et = l0 + 384
	base.MemoryFill(m, et, int32(0), int32(168))
	oO = k + 760
	amt = m.G0
	ht = amt - 16
	m.G0 = ht
	amu = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	B7 = Fn918(m, amu, 1, ht+8)
	a = m.M
	b = m.StepsLeft
	if B7 != 0 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(oO)+12)) = 0
	afH = *(*int64)(unsafe.Add(a, uint32(ht)+8))
	afI = 1000000000
	afJ = base.I64_div_u_s(afH, afI)
	*(*int64)(unsafe.Add(a, uint32(oO))) = afJ
	aWa = afH - afJ*afI
	*(*uint32)(unsafe.Add(a, uint32(oO)+8)) = uint32(aWa)
gN:
	m.G0 = ht + 16
	aWb = int64(*(*int32)(unsafe.Add(a, uint32(k)+768)))
	aWc = *(*int64)(unsafe.Add(a, uint32(k)+760))
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 99
	amw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1032)) = uint8(amw)
	*(*int64)(unsafe.Add(a, uint32(l0)+740)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = aWb + aWc*1000000000
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = hu
	B8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = B8
	amx = *(*int32)(unsafe.Add(a, uint32(l0)))
	amy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	amz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B9 = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+732)) = amx + (hu - amy) + (B8-amz)<<(uint(B9)%32)
	amA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ca = amA << (uint(B9) % 32)
	if uint32(Ca) < uint32(hu) {
		goto gO
	}
	Cb = hu
gP:
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = Cb << (uint(amB) % 32)
	nM = 0
	*(*int64)(unsafe.Add(a, uint32(k)+760)) = nM
	*(*int64)(unsafe.Add(a, uint32(k)+768)) = nM
	amC = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	*(*int64)(unsafe.Add(a, uint32(k)+352)) = nM
	*(*int64)(unsafe.Add(a, uint32(k)+360)) = nM
	m.StepsLeft = b - 1
	amD = Fn3480(m, amC, k+352)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2455)))
	if amE != 1 {
		goto b4
	}
	amF = *(*int32)(unsafe.Add(a, uint32(cY)))
	amG = *(*int32)(unsafe.Add(a, uint32(amF)+64))
	if amG != 0 {
		goto b4
	}
	amH = 25953036
	Cc = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Cc + 1
	amI = base.I32_rem_s(Cc, int32(200))
	if amI != 0 {
		goto b5
	}
	Cd = cY + 144
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2453)))
	if amJ == 1 {
		goto gQ
	}
gR:
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(Ce)+uint32(_consts[49]))))
	if amK == 1 {
		goto gS
	}
gT:
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2455)))
	if amL != 1 {
		goto b5
	}
	amM = *(*int32)(unsafe.Add(a, uint32(cY)+152))
	m.StepsLeft = b - 1
	Fn3435(m, amM)
	a = m.M
	b = m.StepsLeft
b5:
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aWd = *(*int64)(unsafe.Add(a, uint32(oP)+1224))
	amN = *(*int32)(unsafe.Add(a, uint32(oP)+152))
	m.StepsLeft = b - 1
	Fn3436(m, oP, aWd, 0, amN)
	a = m.M
	b = m.StepsLeft
b4:
	amO = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Cf = 0
	amP = *(*int32)(unsafe.Add(a, uint32(l0)))
	amQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eu = base.B2i32(amO == Cf) | base.B2i32(amP == amQ)
	if eu == Cf {
		goto gU
	}
	f = l0
	x6 = l1
	aS = l2
	g = k
	abE = et
	abF = eu
gV:
	if base.B2i32(x6 == 1)|base.B2i32(aS == 4)|base.B2i32(aS == 35) == 0 {
		goto gW
	}
gX:
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = 0
	abH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(abH)
	aQt = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ch = aQt
	aT = abH
D:
	mW = *(*int32)(unsafe.Add(a, uint32(ch)+2676))
	aQJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if aQJ != 1 {
		goto gY
	}
	abU = int32(uint32(mW) >> 1)
	if 2097152 <= uint32(mW) {
		goto gZ
	}
	ye = *(*int32)(unsafe.Add(a, _consts[50]))
	abV = abU + int32(uint32(ye)>>1)
	aQL = base.I32_rem_u_s(abV, ye)
	abW = ye
	yf = abV - aQL
g0:
	abX = *(*int32)(unsafe.Add(a, uint32(ch)+2680))
	if 2097151 < uint32(abX) {
		goto g1
	}
	yg = abW
g2:
	abY = 1
	abZ = int32(uint32(yg)>>(uint(abY)%32)) + int32(uint32(abX)>>(uint(abY)%32))
	aQM = base.I32_rem_u_s(abZ, yg)
	ab0 = abZ - aQM
	if uint32(ab0) < uint32(aT) {
		goto g3
	}
	ab1 = aT
g4:
	if uint32(aT) < uint32(yf) {
		goto g5
	}
	mX = ab1
g6:
	yh = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if mX == yh {
		goto aE
	}
	aQN = *(*int32)(unsafe.Add(a, uint32(f)))
	aQO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(mX) < uint32(aQN+(yh-aQO)+(aQP-aQQ)<<20) {
		goto aE
	}
	ab5 = yh
	I = mX
g7:
	if uint32(ab5) < uint32(I) {
		goto g8
	}
	oz = 0
	*(*int64)(unsafe.Add(a, uint32(g)+480)) = oz
	*(*int64)(unsafe.Add(a, uint32(g)+488)) = oz
	aRi = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	*(*int64)(unsafe.Add(a, uint32(g)+336)) = oz
	*(*int64)(unsafe.Add(a, uint32(g)+344)) = oz
	m.StepsLeft = b - 1
	aRj = Fn3480(m, aRi, g+336)
	a = m.M
	b = m.StepsLeft
	acj = *(*int32)(unsafe.Add(a, uint32(f)+148))
	yo = int32(uint32(I+1048575) >> 20)
	aRk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(yo) < uint32(aRk) {
		goto g9
	}
ha:
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = I
	ack = 1048577
	if uint32(I) <= uint32(ack) {
		goto hb
	}
	acl = I
hc:
	if I != 0 {
		goto hd
	}
	yp = 0
he:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = yp
	acm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if acm == 1 {
		goto hf
	}
hg:
	aRl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	yq = aRl - 1
	acn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(acn) <= uint32(yq) {
		goto hh
	}
	aco = 1048568
	if uint32(aco) <= uint32(I) {
		goto hi
	}
	yr = I
hj:
	aRm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aRn = *(*int32)(unsafe.Add(a, uint32(aRm+yq<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = yr + aRn
	if acm != 0 {
		goto hk
	}
	acr = I
hl:
	if 1048560 < uint32(acr) {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn3696(m, f, f, acj, I)
	a = m.M
	b = m.StepsLeft
	aRw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if aRw != 1 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn3696(m, f+72, f, acj, I)
	a = m.M
	b = m.StepsLeft
b6:
	acs = 25954296
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = acs
	*(*int64)(unsafe.Add(a, uint32(g)+764)) = 4294967296
	act = g + 772
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = act
	m.StepsLeft = b - 1
	acu = Fn1044(m, acs)
	a = m.M
	b = m.StepsLeft
	if acu != 0 {
		goto hm
	}
	ys = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	aRx = *(*int32)(unsafe.Add(a, uint32(ys)+64))
	aRy = *(*int32)(unsafe.Add(a, uint32(ys)+76))
	if aRx|aRy != 0 {
		goto hn
	}
ho:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+776))
	yt = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	acv = m1 & 128
	aRz = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	acw = m1 & 15
	if acw == yt {
		yv = yt
		yw = yt
		goto aF
	}
	acx = m.G1
	m2 = acx + 52
	aRA = *(*int32)(unsafe.Add(a, uint32(m2)+20))
	acy = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if aRA != acy&1073741823 {
		yA = 63
		goto aG
	}
	if m1&3 != 1 {
		goto b7
	}
	acz = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if acz == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = acz - 1
	yB = 0
hp:
	if yB != 0 {
		goto hq
	}
	aRD = *(*int32)(unsafe.Add(a, uint32(g)+764))
	if aRD != 0 {
		goto hr
	}
hs:
	*(*int32)(unsafe.Add(a, uint32(g)+764)) = 0
	acF = *(*int32)(unsafe.Add(a, uint32(g)+760))
	if acF == act {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, acF)
	a = m.M
	b = m.StepsLeft
aH:
	av = *(*int32)(unsafe.Add(a, uint32(f)+144))
	A0 = float64(1)
	a06 = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[51])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[52])))
	aRK = *(*int32)(unsafe.Add(a, uint32(aRJ)+148))
	aRL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[53])))
	ak0 = base.F64_mul(base.F64_add(base.F64_mul(a06, base.F64_add(base.F64_mul(base.F64_convert_i32_u(aRK), float64(5.960464477539063e-08)), float64(-1))), A0), base.F64_convert_i32_u(aRL))
	if base.F64_lt(ak0, A0) != 0 {
		goto ht
	}
	ak1 = ak0
hu:
	aw = base.I32_trunc_sat_f64_u(ak1)
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54]))) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55]))) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[56]))) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57]))) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58]))) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59]))) = aw
	acG = 72
	acH = 10
	aRM = base.I32_div_u_s(aw, acH)
	if uint32(aw) < uint32(acH) {
		goto hv
	}
	acI = aRM * acG
hw:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[60]))) = acI
	acJ = 2
	if uint32(aw) <= uint32(acJ) {
		goto hx
	}
	acK = aw
hy:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[61]))) = int32(uint32(acK) >> 1)
	acL = 4
	if uint32(aw) <= uint32(acL) {
		goto hz
	}
	acM = aw
hA:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[62]))) = acM << 1 & -8
aE:
	acN = *(*int32)(unsafe.Add(a, uint32(f)+732))
	if acN == 0 {
		goto hB
	}
	aRN = *(*int32)(unsafe.Add(a, uint32(f)+740))
	ak2 = base.F64_convert_i32_u(acN)
	aRO = *(*int32)(unsafe.Add(a, uint32(f)+724))
	hd = base.F64_div(base.F64_convert_i32_u(aRN), ak2)
	acO = base.F64_lt(base.F64_mul(base.F64_convert_i32_u(aRO), float64(0.9)), ak2)
hC:
	yD = g + 760
	aRP = m.G0
	m4 = aRP - 16
	m.G0 = m4
	aRQ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	acP = Fn918(m, aRQ, 1, m4+8)
	a = m.M
	b = m.StepsLeft
	if acP != 0 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(yD)+12)) = 0
	akl = *(*int64)(unsafe.Add(a, uint32(m4)+8))
	akm = 1000000000
	akn = base.I64_div_u_s(akl, akm)
	*(*int64)(unsafe.Add(a, uint32(yD))) = akn
	a0o = akl - akn*akm
	*(*uint32)(unsafe.Add(a, uint32(yD)+8)) = uint32(a0o)
hE:
	m.G0 = m4 + 16
	a0p = int64(*(*int32)(unsafe.Add(a, uint32(g)+768)))
	a0q = *(*int64)(unsafe.Add(a, uint32(g)+760))
	acQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = acQ
	*(*int64)(unsafe.Add(a, uint32(f)+376)) = a0p + a0q*1000000000
	U = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aRS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	acR = *(*int32)(unsafe.Add(a, uint32(U)+112))
	acS = acR << 2
	yE = *(*int32)(unsafe.Add(a, uint32(U)+108))
	if acR == acQ {
		yF = yE
		goto b8
	}
	acT = acS
	m5 = yE
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aRT = *(*int32)(unsafe.Add(a, uint32(m5)))
	aRU = int32(*(*uint8)(unsafe.Add(a, uint32(aRT)+16)))
	if aRU != 1 {
		yF = m5
		goto b8
	}
	acU = 4
	acV = acT - acU
	if acV != 0 {
		acT = acV
		m5 = m5 + acU
		goto hF
	}
b9:
	aR1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	gY = 0
	if acO != 0 {
		goto hG
	}
	yO = gY
hH:
	aR9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if aR9 == 1 {
		goto hI
	}
hJ:
	gZ = f + 196
	adh = *(*int32)(unsafe.Add(a, uint32(f)+156))
	adi = 1
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = adi
	if adh == adi {
		goto hK
	}
	yY = 0
	g0 = yY
	D = adh
	nd = yY
	ne = yY
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	adk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(adk) <= 536870911 {
		goto hM
	}
	if adk < 1610612736 {
		ng = g0
		nh = nd
		ni = ne
		goto ca
	}
	aSB = *(*int32)(unsafe.Add(a, uint32(D)))
	aSC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	nf = aSB + int32(uint32(aSC)>>28)*24
	aSD = *(*int32)(unsafe.Add(a, uint32(nf)+1416))
	aSE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(nf)+1416)) = aSD + aSE
	adq = *(*int32)(unsafe.Add(a, uint32(nf)+1420))
	aSF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(nf)+1420)) = (adq+aSF)&16777215 | adq&-16777216
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if uint32(g1) < 201 {
		eh = float64(0)
		goto E
	}
	adr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	co = base.F64_div(base.F64_convert_i32_u(adr&16777215), base.F64_convert_i32_u(g1))
	if adr&251658240 == 83886080 {
		eh = co
		goto E
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	switch y0&3 - 1 {
	case 0:
		goto hN
	case 1:
		goto hO
	case 2:
		eh = co
		goto E
	default:
	}
	ads = y0 & -4
	if base.F64_ge(co, float64(0.9)) != 0 {
		y1 = ads | 1
		goto cb
	}
	y1 = ads | 2
cb:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = y1
	eh = co
E:
	aSG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if aSG != 1 {
		goto F
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	adt = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if adt != 0 {
		goto hP
	}
hQ:
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	if int32(1)<<(uint(int32(uint32(y2)>>29))%32)&adw != 0 {
		goto hR
	}
	adx = adw
hS:
	if adx != 0 {
		goto F
	}
	ady = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	y3 = 0
	aSI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	adz = base.B2i32(ady != y3) & base.B2i32(int32(1)<<(uint(int32(uint32(aSI)>>28))%32)&ady == y3)
	if adz|base.B2i32(y2&-536870912 != 1610612736)&base.B2i32(536870911 < uint32(y2)) == y3 {
		goto hT
	}
	if adz != 0 {
		goto F
	}
cc:
	m.StepsLeft = b - 1
	Fn3698(m, D, base.B2i32(200 < uint32(g1)), eh, 0)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	aSK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+23)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aSK << 24
	ng = g0
	nh = nd
	ni = ne + 1
ca:
	if adj != 1 {
		g0 = ng
		D = adj
		nd = nh
		ne = ni
		goto hL
	}
	y4 = ng
	adB = nh
	adC = ni
hU:
	aSL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	adD = *(*int32)(unsafe.Add(a, uint32(U)+112))
	adE = adD << 2
	y5 = *(*int32)(unsafe.Add(a, uint32(U)+108))
	if adD == 0 {
		y6 = y5
		goto cd
	}
	adF = adE
	nj = y5
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSM = *(*int32)(unsafe.Add(a, uint32(nj)))
	aSN = int32(*(*uint8)(unsafe.Add(a, uint32(aSM)+16)))
	if aSN != 1 {
		y6 = nj
		goto cd
	}
	adG = 4
	adH = adF - adG
	if adH != 0 {
		adF = adH
		nj = nj + adG
		goto hV
	}
ce:
	aTe = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	aTf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if aTf == 0 {
		goto cf
	}
	aTg = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = adB
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = y4
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = adC
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = aTg
	ad4 = 8631348
	nn = g + 240
	aTh = m.G0
	ad5 = 16
	zi = aTh - ad5
	m.G0 = zi
	*(*int32)(unsafe.Add(a, uint32(zi)+12)) = nn
	aTi = m.G0
	az = aTi - 1072
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+1052)) = nn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = nn
	*(*int32)(unsafe.Add(a, uint32(az)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(az)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(az)+1060)) = 0
	zj = az + ad5
	*(*int32)(unsafe.Add(a, uint32(az)+1064)) = zj
	m.StepsLeft = b - 1
	aTj = Fn10906(m, az+1056, ad4, nn)
	a = m.M
	b = m.StepsLeft
	ad6 = 1023
	zk = *(*int32)(unsafe.Add(a, uint32(az)+1060))
	if uint32(ad6) <= uint32(zk) {
		goto hW
	}
	ad7 = zk
hX:
	aTk = 0
	*(*uint8)(unsafe.Add(a, uint32(ad7+zj))) = uint8(aTk)
	zl = *(*int32)(unsafe.Add(a, _consts[63]))
	if zk <= 1023 {
		goto hY
	}
	aTm = *(*int32)(unsafe.Add(a, uint32(az)+12))
	m.StepsLeft = b - 1
	aTn = Fn1052(m, zl, ad4, aTm)
	a = m.M
	b = m.StepsLeft
hZ:
	m.StepsLeft = b - 1
	aTo = Fn965(m, zl)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 1072
	m.G0 = zi + 16
	if yO == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = yO
	ad8 = 8631173
	no = g + 224
	aTp = m.G0
	ad9 = 16
	zm = aTp - ad9
	m.G0 = zm
	*(*int32)(unsafe.Add(a, uint32(zm)+12)) = no
	aTq = m.G0
	aA = aTq - 1072
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+1052)) = no
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = no
	*(*int32)(unsafe.Add(a, uint32(aA)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(aA)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aA)+1060)) = 0
	zn = aA + ad9
	*(*int32)(unsafe.Add(a, uint32(aA)+1064)) = zn
	m.StepsLeft = b - 1
	aTr = Fn10906(m, aA+1056, ad8, no)
	a = m.M
	b = m.StepsLeft
	aea = 1023
	zo = *(*int32)(unsafe.Add(a, uint32(aA)+1060))
	if uint32(aea) <= uint32(zo) {
		goto h0
	}
	aeb = zo
h1:
	aTs = 0
	*(*uint8)(unsafe.Add(a, uint32(aeb+zn))) = uint8(aTs)
	zp = *(*int32)(unsafe.Add(a, _consts[63]))
	if zo <= 1023 {
		goto h2
	}
	aTu = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	m.StepsLeft = b - 1
	aTv = Fn1052(m, zp, ad8, aTu)
	a = m.M
	b = m.StepsLeft
h3:
	m.StepsLeft = b - 1
	aTw = Fn965(m, zp)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 1072
	m.G0 = zm + 16
cf:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = g4
	np = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aTx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(np)+3188)), base.Ui32(int32(1))))
	aec = *(*int32)(unsafe.Add(a, uint32(np)+112))
	aed = aec << 2
	zq = *(*int32)(unsafe.Add(a, uint32(np)+108))
	if aec == g4 {
		zs = zq
		goto cg
	}
	nq = zq
	aee = aed
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTy = *(*int32)(unsafe.Add(a, uint32(nq)))
	aTz = int32(*(*uint8)(unsafe.Add(a, uint32(aTy)+16)))
	if aTz != 1 {
		zs = nq
		goto cg
	}
	aef = 4
	aeg = aee - aef
	if aeg != 0 {
		nq = nq + aef
		aee = aeg
		goto h4
	}
	zr = 0
	zF = zr
	nu = zr
	nv = zr
	zG = g4
ch:
	aev = 1
	aTX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(np)+3188)), base.Ui32(aev)))
	aTY = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(aTY)+2300)) = zG
	aTZ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(aTZ)+2308)) = zF
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if base.B2i32(nv == 0)|base.B2i32(aew != aev) != 0 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = nv
	aex = 8630465
	nw = g + 208
	aT0 = m.G0
	aey = 16
	zH = aT0 - aey
	m.G0 = zH
	*(*int32)(unsafe.Add(a, uint32(zH)+12)) = nw
	aT1 = m.G0
	aB = aT1 - 1072
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+1052)) = nw
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = nw
	*(*int32)(unsafe.Add(a, uint32(aB)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(aB)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aB)+1060)) = 0
	zI = aB + aey
	*(*int32)(unsafe.Add(a, uint32(aB)+1064)) = zI
	m.StepsLeft = b - 1
	aT2 = Fn10906(m, aB+1056, aex, nw)
	a = m.M
	b = m.StepsLeft
	aez = 1023
	zJ = *(*int32)(unsafe.Add(a, uint32(aB)+1060))
	if uint32(aez) <= uint32(zJ) {
		goto h6
	}
	aeA = zJ
h7:
	aT3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aeA+zI))) = uint8(aT3)
	zK = *(*int32)(unsafe.Add(a, _consts[63]))
	if zJ <= 1023 {
		goto h8
	}
	aT5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m.StepsLeft = b - 1
	aT6 = Fn1052(m, zK, aex, aT5)
	a = m.M
	b = m.StepsLeft
h9:
	m.StepsLeft = b - 1
	aT7 = Fn965(m, zK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + 1072
	m.G0 = zH + 16
	aT8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	aeB = aT8
ia:
	zL = 0
	if base.B2i32(aeB&1 == zL)|base.B2i32(nu == zL) == zL {
		goto ib
	}
ic:
	a9 = g + 760
	aUh = m.G0
	ny = aUh - 16
	m.G0 = ny
	aUi = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aeG = Fn918(m, aUi, 1, ny+8)
	a = m.M
	b = m.StepsLeft
	if aeG != 0 {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 0
	akq = *(*int64)(unsafe.Add(a, uint32(ny)+8))
	akr = 1000000000
	aks = base.I64_div_u_s(akq, akr)
	*(*int64)(unsafe.Add(a, uint32(a9))) = aks
	a0s = akq - aks*akr
	*(*uint32)(unsafe.Add(a, uint32(a9)+8)) = uint32(a0s)
ie:
	m.G0 = ny + 16
	akt = 9223372036854775807
	a0t = int64(*(*int32)(unsafe.Add(a, uint32(g)+768)))
	a0u = *(*int64)(unsafe.Add(a, uint32(g)+760))
	aku = a0t + a0u*1000000000
	akv = *(*int64)(unsafe.Add(a, uint32(f)+376))
	oA = aku - akv
	if uint64(akt) <= uint64(oA) {
		goto ig
	}
	akw = oA
ih:
	if 0 < oA {
		goto ii
	}
	akx = oA
ij:
	if uint64(akv) < uint64(aku) {
		goto ik
	}
	AQ = akx
il:
	*(*int64)(unsafe.Add(a, uint32(f)+544)) = AQ
	a0v = *(*int64)(unsafe.Add(a, uint32(f)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+712)) = AQ + a0v
	aUk = m.G0
	nz = aUk - 16
	m.G0 = nz
	aUl = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aeH = Fn918(m, aUl, 1, nz+8)
	a = m.M
	b = m.StepsLeft
	if aeH != 0 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 0
	aky = *(*int64)(unsafe.Add(a, uint32(nz)+8))
	akz = 1000000000
	akA = base.I64_div_u_s(aky, akz)
	*(*int64)(unsafe.Add(a, uint32(a9))) = akA
	a0w = aky - akA*akz
	*(*uint32)(unsafe.Add(a, uint32(a9)+8)) = uint32(a0w)
in:
	m.G0 = nz + 16
	a0x = int64(*(*int32)(unsafe.Add(a, uint32(g)+768)))
	a0y = *(*int64)(unsafe.Add(a, uint32(g)+760))
	*(*int64)(unsafe.Add(a, uint32(f)+752)) = a0x + a0y*1000000000
	aUn = m.G0
	nA = aUn - 16
	m.G0 = nA
	aUo = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aeI = Fn918(m, aUo, 1, nA+8)
	a = m.M
	b = m.StepsLeft
	if aeI != 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 0
	akB = *(*int64)(unsafe.Add(a, uint32(nA)+8))
	akC = 1000000000
	akD = base.I64_div_u_s(akB, akC)
	*(*int64)(unsafe.Add(a, uint32(a9))) = akD
	a0z = akB - akD*akC
	*(*uint32)(unsafe.Add(a, uint32(a9)+8)) = uint32(a0z)
ip:
	m.G0 = nA + 16
	akE = 9223372036854775807
	a0A = int64(*(*int32)(unsafe.Add(a, uint32(g)+768)))
	a0B = *(*int64)(unsafe.Add(a, uint32(g)+760))
	akF = a0A + a0B*1000000000
	akG = *(*int64)(unsafe.Add(a, uint32(f)+216))
	oB = akF - akG
	if uint64(akE) <= uint64(oB) {
		goto iq
	}
	akH = oB
ir:
	if 0 < oB {
		goto is
	}
	akI = oB
it:
	if uint64(akG) < uint64(akF) {
		goto iu
	}
	AR = akI
iv:
	*(*int64)(unsafe.Add(a, uint32(f)+384)) = AR
	a0C = *(*int64)(unsafe.Add(a, uint32(f)+552))
	*(*int64)(unsafe.Add(a, uint32(f)+552)) = AR + a0C
	aeJ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	a0D = *(*int64)(unsafe.Add(a, uint32(aeJ)+3200))
	*(*int64)(unsafe.Add(a, uint32(aeJ)+3200)) = a0D + 1
	g8 = *(*int64)(unsafe.Add(a, uint32(f)+384))
	aUq = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ec = *(*int32)(unsafe.Add(a, uint32(aUq)))
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = aS
	aUr = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUr)
	aeK = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	if aeK == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	m.T0[aeK].(func(*base.Module, int32, int32))(m, 27, a9)
	a = m.M
	b = m.StepsLeft
	aUs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if uint32(aUs) < 3 {
		goto ci
	}
	goto n
gl:
	alh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ali = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if alh != ali {
		goto b1
	}
	goto gm
O:
	alU = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if alU == 0 {
		nG = k
		goto R
	}
	goto b1
iw:
	v = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	if v == 0 {
		goto O
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if Bu == 0 {
		goto cj
	}
	hn = Bu
	Bv = 0
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alv = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	Bw = alv + (Bv - hn) - 16
	Bx = *(*int32)(unsafe.Add(a, uint32(hn)))
	if Bx != 0 {
		hn = Bx
		Bv = Bw
		goto ix
	}
	if Bw == 0 {
		goto cj
	}
	alw = m.G0
	oM = alw - 16
	m.G0 = oM
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 0
	By = *(*int32)(unsafe.Add(a, uint32(v)))
	if By != 0 {
		goto iy
	}
iz:
	alx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if alx != 0 {
		goto iA
	}
iB:
	alz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if alz != 0 {
		goto iC
	}
iD:
	m.G0 = oM + 16
	goto O
aC:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65]))) = 0
	goto iw
aI:
	m.StepsLeft = b - 1
	Fn2610(m, oL)
	a = m.M
	b = m.StepsLeft
	goto aC
ck:
	hl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	Bq = *(*int32)(unsafe.Add(a, uint32(hl)))
	if Bq == 0 {
		oL = hl
		goto aI
	}
	Br = 0
	hm = Bq
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alu = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	Bs = alu + (Br - hm) - 16
	Bt = *(*int32)(unsafe.Add(a, uint32(hm)))
	if Bt != 0 {
		Br = Bs
		hm = Bt
		goto iE
	}
	if Bs == 0 {
		oL = hl
		goto aI
	}
	m.StepsLeft = b - 1
	Fn3386(m, hl)
	a = m.M
	b = m.StepsLeft
	goto aC
gn:
	oH = *(*int32)(unsafe.Add(a, uint32(hg)))
	if oH == 0 {
		oL = hg
		goto aI
	}
	hh = oH + 16
	hi = oH
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oI = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	if base.B2i32(oI == 0)&base.B2i32(uint32(hj) <= uint32(hh)) != 0 {
		goto ck
	}
	hk = (0-hh)&7 + hh
	als = base.B2i32(uint32(hj) < uint32(hk+72))
	if uint32(hj) < uint32(hk+72) {
		goto iG
	}
	oJ = hk
iH:
	alt = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(alt)+16)) = 25952916
	if uint32(hj) < uint32(hk+72) {
		goto iI
	}
	oK = hi
iJ:
	if oK != 0 {
		hh = oJ + 72
		hi = oK
		goto iF
	}
	goto ck
iG:
	oJ = oI + 16
	goto iH
iI:
	oK = oI
	goto iJ
cj:
	alE = m.G0
	ek = alE - 16
	m.G0 = ek
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 0
	alF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if alF != 0 {
		goto cl
	}
iK:
	alK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if alK != 0 {
		goto iL
	}
iM:
	alP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if alP != 0 {
		goto iN
	}
iO:
	m.G0 = ek + 16
	goto O
iy:
	ho = By
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = ho + 16
	Bz = *(*int32)(unsafe.Add(a, uint32(ho)))
	if Bz != 0 {
		ho = Bz
		goto iP
	}
	goto iz
iA:
	BA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if oN != 0 {
		goto iQ
	}
	BC = v + 16
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BA
	if BD == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn2133(m, BD)
	a = m.M
	b = m.StepsLeft
aJ:
	aly = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aly
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto iB
iQ:
	BB = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = BA
	if BB == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn2133(m, BB)
	a = m.M
	b = m.StepsLeft
	goto aJ
iC:
	ei = v + 8
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(ei))) = BE
	BF = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = BE
	BG = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = BF
	if BG != 0 {
		goto iS
	}
	BH = BF
iT:
	if BH == 0 {
		goto iU
	}
iV:
	alB = *(*int32)(unsafe.Add(a, uint32(v)+36))
	alC = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = alB + (ej - alC)
	*(*int32)(unsafe.Add(a, uint32(oM)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ej)
	a = m.M
	b = m.StepsLeft
	alD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if alD != 0 {
		goto iR
	}
	goto iD
iS:
	m.StepsLeft = b - 1
	Fn2133(m, BG)
	a = m.M
	b = m.StepsLeft
	alA = *(*int32)(unsafe.Add(a, uint32(ei)))
	BH = alA
	goto iT
iU:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	goto iV
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(v)))
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = BI
	BK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = BJ
	if BK != 0 {
		goto iW
	}
	BL = BJ
iX:
	if BL == 0 {
		goto iY
	}
iZ:
	alH = *(*int32)(unsafe.Add(a, uint32(v)+36))
	alI = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = alH + (el - alI)
	*(*int32)(unsafe.Add(a, uint32(ek)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, el)
	a = m.M
	b = m.StepsLeft
	alJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if alJ != 0 {
		goto cl
	}
	goto iK
iW:
	m.StepsLeft = b - 1
	Fn2133(m, BK)
	a = m.M
	b = m.StepsLeft
	alG = *(*int32)(unsafe.Add(a, uint32(v)))
	BL = alG
	goto iX
iY:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto iZ
iL:
	em = v + 8
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(em))) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = BM
	BO = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = BN
	if BO != 0 {
		goto i1
	}
	BP = BN
i2:
	if BP == 0 {
		goto i3
	}
i4:
	alM = *(*int32)(unsafe.Add(a, uint32(v)+36))
	alN = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = alM + (en - alN)
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, en)
	a = m.M
	b = m.StepsLeft
	alO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if alO != 0 {
		goto i0
	}
	goto iM
i1:
	m.StepsLeft = b - 1
	Fn2133(m, BO)
	a = m.M
	b = m.StepsLeft
	alL = *(*int32)(unsafe.Add(a, uint32(em)))
	BP = alL
	goto i2
i3:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	goto i4
iN:
	eo = v + 16
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	BQ = 0
	*(*int32)(unsafe.Add(a, uint32(eo))) = BQ
	BR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = BQ
	BS = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = BR
	if BS != 0 {
		goto i6
	}
	BT = BR
i7:
	if BT == 0 {
		goto i8
	}
i9:
	alR = *(*int32)(unsafe.Add(a, uint32(v)+36))
	alS = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = alR + (ep - alS)
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ep)
	a = m.M
	b = m.StepsLeft
	alT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if alT != 0 {
		goto i5
	}
	goto iO
i6:
	m.StepsLeft = b - 1
	Fn2133(m, BS)
	a = m.M
	b = m.StepsLeft
	alQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	BT = alQ
	goto i7
i8:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	goto i9
gz:
	alY = 8572122
	alZ = 0
	al0 = k + 384
	BV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	al1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(al1) <= uint32(BV) {
		goto ja
	}
jb:
	al2 = 4
	al3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+4))))
	eq = al3 + BV*40
	al4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eq))), uint32(alY))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eq)+4)), uint32(alZ))
	al5 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eq)+8)), uint32(al0))
	al6 = 1704065
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eq)+32)), uint32(al6))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eq)+24)), uint32(al4))
	al7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	al8 = al7 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bL)+8)), uint32(al8))
	goto gA
ja:
	m.StepsLeft = b - 1
	Fn5250(m, bL)
	a = m.M
	b = m.StepsLeft
	goto jb
gB:
	amd = m.G1
	*(*int32)(unsafe.Add(a, uint32(amd+40))) = BX
	goto gC
gD:
	afE = afC
	goto gE
gF:
	afF = int64(-9223372036854775807 - 1)
	goto gG
gH:
	afG = afE
	goto gI
gJ:
	amh = *(*int32)(unsafe.Add(a, uint32(er)))
	ami = *(*int32)(unsafe.Add(a, uint32(amh)+68))
	amj = *(*int32)(unsafe.Add(a, uint32(es)+4))
	amk = *(*int32)(unsafe.Add(a, uint32(es)))
	m.StepsLeft = b - 1
	m.T0[amk].(func(*base.Module, int32, int32, int32, int32))(m, ami, 0, l2, amj)
	a = m.M
	b = m.StepsLeft
	B4 = es + 8
	goto gK
gM:
	amv = m.G1
	*(*int32)(unsafe.Add(a, uint32(amv+40))) = B7
	goto gN
gO:
	Cb = Ca
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn3727(m, Cd)
	a = m.M
	b = m.StepsLeft
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn3690(m, Ce+4992)
	a = m.M
	b = m.StepsLeft
	goto gT
hq:
	aR0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR0+40))) = yB
	goto aD
hm:
	aRZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aRZ+40))) = acu
	goto P
hh:
	aRX = m.G0
	m7 = aRX - 16
	m.G0 = m7
	*(*int32)(unsafe.Add(a, uint32(m7)+4)) = acn
	*(*int32)(unsafe.Add(a, uint32(m7))) = yq
	m.StepsLeft = b - 1
	aRY = Fn10873(m, 8584077, m7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aRY
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	aRV = m.G0
	m6 = aRV - 16
	m.G0 = m6
	*(*int32)(unsafe.Add(a, uint32(m6)+4)) = acg
	*(*int32)(unsafe.Add(a, uint32(m6))) = yn
	m.StepsLeft = b - 1
	aRW = Fn10873(m, 8584077, m6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aRW
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
je:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	ab2 = *(*int32)(unsafe.Add(a, uint32(ch)+2680))
	if uint32(ab2) < uint32(aT) {
		goto jj
	}
	ab3 = aT
jk:
	if uint32(aT) < uint32(mW) {
		goto jl
	}
	yk = ab3
jm:
	ab4 = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if yk == ab4 {
		goto aE
	}
	ab5 = ab4
	I = yk
	goto g7
jn:
	aQV = m.G0
	mY = aQV - 16
	m.G0 = mY
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = mO
	*(*int32)(unsafe.Add(a, uint32(mY))) = xY
	m.StepsLeft = b - 1
	aQW = Fn10873(m, 8584077, mY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aQW
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	aQT = m.G0
	cj = aQT - 1056
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = 8571988
	yj = cj + 32
	m.StepsLeft = b - 1
	Fn3720(m, yj, 8452071, cj+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(cj))) = yj
	aQU = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aQU, 8631474, cj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = yj
	base.Wasm_trap_unreachable()
	for {
	}
jp:
	aQR = m.G0
	ci = aQR - 1056
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = 8571988
	yi = ci + 32
	m.StepsLeft = b - 1
	Fn3720(m, yi, 8452071, ci+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ci))) = yi
	aQS = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aQS, 8631474, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = yi
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	amR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(amR)))
	oQ = *(*int32)(unsafe.Add(a, uint32(cZ)+856))
	*(*int32)(unsafe.Add(a, uint32(cZ)+856)) = 1
	hv = l0 + 72
	m.StepsLeft = b - 1
	Fn3693(m, l0, hv)
	a = m.M
	b = m.StepsLeft
	amS = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(amS)
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	amT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(oR) < uint32(amT) {
		goto jq
	}
jr:
	amY = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(amY)
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	amZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(oT) < uint32(amZ) {
		goto js
	}
jt:
	am3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if am3 == 1 {
		goto ju
	}
jv:
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	if Cq == 0 {
		goto cm
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	Cr = Cq << 2
	Cs = 4
	Ct = Cr - Cs
	if Ct&Cs == 0 {
		goto jw
	}
	Cw = hy
jx:
	if Ct == 0 {
		goto cm
	}
	hz = Cw
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anc = *(*int32)(unsafe.Add(a, uint32(hz)))
	Cx = anc + 72
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	if Cy != 0 {
		goto jz
	}
jA:
	*(*int64)(unsafe.Add(a, uint32(Cx))) = 0
	and = *(*int32)(unsafe.Add(a, uint32(hz+4)))
	Cz = and + 72
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	if CA != 0 {
		goto jB
	}
jC:
	*(*int64)(unsafe.Add(a, uint32(Cz))) = 0
	CB = hz + 8
	if CB != hy+Cr {
		hz = CB
		goto jy
	}
cm:
	CC = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	if CC == 0 {
		goto cn
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	CD = CC << 2
	CE = 4
	CF = CD - CE
	if CF&CE == 0 {
		goto jD
	}
	CI = hA
jE:
	if CF == 0 {
		goto cn
	}
	hB = CI
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anf = *(*int32)(unsafe.Add(a, uint32(hB)))
	CJ = anf + 72
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	if CK != 0 {
		goto jG
	}
jH:
	*(*int64)(unsafe.Add(a, uint32(CJ))) = 0
	ang = *(*int32)(unsafe.Add(a, uint32(hB+4)))
	CL = ang + 72
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	if CM != 0 {
		goto jI
	}
jJ:
	*(*int64)(unsafe.Add(a, uint32(CL))) = 0
	CN = hB + 8
	if CN != hA+CD {
		hB = CN
		goto jF
	}
cn:
	anh = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(anh)))
	ani = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ew)+4020)), base.Ui32(int32(1))))
	CO = *(*int32)(unsafe.Add(a, uint32(ew)+944))
	if CO != 0 {
		goto jK
	}
	anr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ew)+4020)), base.Ui32(int32(1))))
co:
	anx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	o8 = 1
	C2 = base.B2i32(l2 == 11) | base.B2i32(l2 == 24) | base.B2i32(anx != o8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1032)) = uint8(C2)
	nN = 0
	*(*int64)(unsafe.Add(a, uint32(k)+404)) = nN
	*(*int32)(unsafe.Add(a, uint32(k)+400)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+396)) = cZ
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+412)) = uint8(ex)
	anz = 259
	*(*uint16)(unsafe.Add(a, uint32(k)+417)) = uint16(anz)
	*(*uint8)(unsafe.Add(a, uint32(k)+416)) = uint8(o8)
	*(*uint16)(unsafe.Add(a, uint32(k)+472)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(k)+420)) = l0
	*(*int32)(unsafe.Add(a, uint32(k)+392)) = 25404044
	*(*int64)(unsafe.Add(a, uint32(k)+424)) = nN
	*(*int64)(unsafe.Add(a, uint32(k)+432)) = nN
	*(*uint8)(unsafe.Add(a, uint32(k)+475)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(k)+474)) = uint8(C2)
	*(*uint8)(unsafe.Add(a, uint32(k)+464)) = uint8(o8)
	*(*int32)(unsafe.Add(a, uint32(k)+456)) = ex
	*(*int64)(unsafe.Add(a, uint32(k)+448)) = nN
	*(*int64)(unsafe.Add(a, uint32(k)+440)) = 27
	anA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	anB = *(*int32)(unsafe.Add(a, uint32(anA)))
	c0 = *(*int32)(unsafe.Add(a, uint32(anB)+68))
	C3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)+1028))))
	anC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)+1032))))
	if C3 == ex {
		goto jL
	}
jM:
	anE = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c0)+1032)), uint32(anE))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(k)+656)) = aU
	T = 0
	*(*int64)(unsafe.Add(a, uint32(k)+648)) = T
	cU = 27
	*(*int64)(unsafe.Add(a, uint32(k)+640)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+632)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+624)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+616)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+608)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+600)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+592)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+576)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+568)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+560)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+544)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+536)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+528)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+512)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+504)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+480)) = cU
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(k)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+664)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+680)) = cU
	*(*int32)(unsafe.Add(a, uint32(k)+696)) = aU
	*(*int64)(unsafe.Add(a, uint32(k)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+704)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+720)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+728)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+732)) = hF
	*(*uint16)(unsafe.Add(a, uint32(k)+752)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(k)+754)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(k)+736)) = hF + 4992
	anF = *(*int32)(unsafe.Add(a, uint32(hF)+2816))
	*(*int32)(unsafe.Add(a, uint32(k)+740)) = anF
	a00 = *(*float64)(unsafe.Add(a, uint32(hF)+2824))
	*(*float64)(unsafe.Add(a, uint32(k)+744)) = a00
	c1 = k + 712
	C4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if C4 != 0 {
		o9 = C4
		goto aK
	}
	m.StepsLeft = b - 1
	bb = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto jN
	}
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = C6
	z3 = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = z3
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = z3
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = z3
	anG = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(bb)+48)) = anG
	m.StepsLeft = b - 1
	Fn2609(m, bb, 8192)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bb
	if bc == C6 {
		o9 = bb
		goto aK
	}
	m.StepsLeft = b - 1
	Fn2610(m, bc)
	a = m.M
	b = m.StepsLeft
	C7 = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = 0
	if C7 != 0 {
		goto jO
	}
jP:
	C8 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	if C8 != 0 {
		goto jQ
	}
jR:
	C9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	if C9 != 0 {
		goto jS
	}
jT:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	Da = *(*int32)(unsafe.Add(a, uint32(c1)))
	if Da != 0 {
		o9 = Da
		goto aK
	}
	pa = 0
cp:
	if pa == 0 {
		goto cq
	}
	ey = k + 724
	Db = *(*int32)(unsafe.Add(a, uint32(ey)))
	if Db != 0 {
		ez = Db
		goto aL
	}
	m.StepsLeft = b - 1
	bd = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto jU
	}
	Dd = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+40)) = Dd
	z4 = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = z4
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = z4
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = z4
	anH = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = anH
	m.StepsLeft = b - 1
	Fn2609(m, bd, 8192)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd
	if be == Dd {
		ez = bd
		goto aL
	}
	m.StepsLeft = b - 1
	Fn2610(m, be)
	a = m.M
	b = m.StepsLeft
	De = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = 0
	if De != 0 {
		goto jV
	}
jW:
	Df = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	if Df != 0 {
		goto jX
	}
jY:
	Dg = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	if Dg != 0 {
		goto jZ
	}
j0:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	Dh = *(*int32)(unsafe.Add(a, uint32(ey)))
	if Dh != 0 {
		ez = Dh
		goto aL
	}
	hH = 0
aM:
	if hH == 0 {
		goto cq
	}
	AU = float64(1)
	a01 = *(*float64)(unsafe.Add(a, uint32(k)+744))
	anJ = *(*int32)(unsafe.Add(a, uint32(k)+736))
	anK = *(*int32)(unsafe.Add(a, uint32(anJ)+148))
	anL = *(*int32)(unsafe.Add(a, uint32(k)+740))
	akP = base.F64_mul(base.F64_add(base.F64_mul(a01, base.F64_add(base.F64_mul(base.F64_convert_i32_u(anK), float64(5.960464477539063e-08)), float64(-1))), AU), base.F64_convert_i32_u(anL))
	if base.F64_lt(akP, AU) != 0 {
		goto j1
	}
	akQ = akP
j2:
	ae = base.I32_trunc_sat_f64_u(akQ)
	*(*int32)(unsafe.Add(a, uint32(k)+704)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+632)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+600)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+568)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+536)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+504)) = ae
	Dm = 72
	Dn = 10
	anM = base.I32_div_u_s(ae, Dn)
	if uint32(ae) < uint32(Dn) {
		goto j3
	}
	Do = anM * Dm
j4:
	*(*int32)(unsafe.Add(a, uint32(k)+716)) = Do
	anN = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+753)) = uint8(anN)
	Dp = 2
	if uint32(ae) <= uint32(Dp) {
		goto j5
	}
	Dq = ae
j6:
	*(*int32)(unsafe.Add(a, uint32(k)+664)) = int32(uint32(Dq) >> 1)
	Dr = 4
	if uint32(ae) <= uint32(Dr) {
		goto j7
	}
	Ds = ae
j8:
	*(*int32)(unsafe.Add(a, uint32(k)+728)) = Ds << 1 & -8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	anO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	d = k + 760
	e = k + 480
	pb = 0
	aWe = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aWe
	anP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = anP
	anQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = anQ
	anR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = anR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pb
	aWf = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aWf&-256 + 286
	anS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = anS
	anT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = anT
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = pb
	Dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Dt == pb {
		goto cr
	}
	anU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Du = int32(4) << (uint(32-anU) % 32)
	if Du == 0 {
		goto cr
	}
	base.MemoryFill(m, Dt, int32(0), Du)
cr:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	aWg = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aWg
	anV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = anV
	anW = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = anW
	anX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = anX
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = pc
	aWh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aWh&-256 + 286
	anY = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = anY
	anZ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = anZ
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = pc
	Dv = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if Dv == pc {
		goto cs
	}
	an0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	Dw = int32(4) << (uint(32-an0) % 32)
	if Dw == 0 {
		goto cs
	}
	base.MemoryFill(m, Dv, int32(0), Dw)
cs:
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	aWi = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aWi
	an1 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = an1
	an2 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = an2
	an3 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = an3
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = pd
	aWj = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aWj&-256 + 286
	an4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = an4
	an5 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = an5
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = pd
	Dx = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if Dx == pd {
		goto ct
	}
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	Dy = int32(4) << (uint(32-an6) % 32)
	if Dy == 0 {
		goto ct
	}
	base.MemoryFill(m, Dx, int32(0), Dy)
ct:
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = 0
	aWk = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = aWk
	an7 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = an7
	an8 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = an8
	an9 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = an9
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = pe
	aWl = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = aWl&-256 + 286
	aoa = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aoa
	aob = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aob
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = pe
	Dz = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if Dz == pe {
		goto cu
	}
	aoc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	DA = int32(4) << (uint(32-aoc) % 32)
	if DA == 0 {
		goto cu
	}
	base.MemoryFill(m, Dz, int32(0), DA)
cu:
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = 0
	aWm = *(*int64)(unsafe.Add(a, uint32(e)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = aWm
	aod = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aod
	aoe = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aoe
	aof = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aof
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = pf
	aWn = *(*int64)(unsafe.Add(a, uint32(e)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = aWn&-256 + 286
	aog = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aog
	aoh = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aoh
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = pf
	DB = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if DB == pf {
		goto cv
	}
	aoi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	DC = int32(4) << (uint(32-aoi) % 32)
	if DC == 0 {
		goto cv
	}
	base.MemoryFill(m, DB, int32(0), DC)
cv:
	afK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+140)) = afK
	aWo = *(*int64)(unsafe.Add(a, uint32(e)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = aWo
	aoj = *(*int32)(unsafe.Add(a, uint32(e)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aoj
	aok = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = aok
	aol = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aol
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = pg
	aWp = *(*int64)(unsafe.Add(a, uint32(e)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = aWp&-256 + 286
	aom = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = aom
	aon = *(*int32)(unsafe.Add(a, uint32(e)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aon
	aWq = *(*int64)(unsafe.Add(a, uint32(e)+188))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = aWq
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = pg
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = afK
	DD = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if DD == pg {
		goto cw
	}
	aoo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	DE = int32(4) << (uint(32-aoo) % 32)
	if DE == 0 {
		goto cw
	}
	base.MemoryFill(m, DD, int32(0), DE)
cw:
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = 0
	aWr = *(*int64)(unsafe.Add(a, uint32(e)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = aWr
	aop = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aop
	aoq = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = aoq
	aor = *(*int32)(unsafe.Add(a, uint32(e)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = aor
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ph
	aWs = *(*int64)(unsafe.Add(a, uint32(e)+200))
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = aWs&-256 + 286
	aos = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aos
	aot = *(*int32)(unsafe.Add(a, uint32(e)+228))
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = aot
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = ph
	DF = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if DF == ph {
		goto cx
	}
	aou = int32(*(*uint8)(unsafe.Add(a, uint32(e)+200)))
	DG = int32(4) << (uint(32-aou) % 32)
	if DG == 0 {
		goto cx
	}
	base.MemoryFill(m, DF, int32(0), DG)
cx:
	afL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = afL
	aov = *(*int32)(unsafe.Add(a, uint32(e)+232))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = aov
	aow = *(*int32)(unsafe.Add(a, uint32(e)+236))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = aow
	aox = *(*int32)(unsafe.Add(a, uint32(e)+240))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = aox
	aoy = *(*int32)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(e)+240)) = afL
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aoy
	aoz = *(*int32)(unsafe.Add(a, uint32(e)+248))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = aoz
	aoA = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = aoA
	aoB = *(*int32)(unsafe.Add(a, uint32(e)+256))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = aoB
	aoC = *(*int32)(unsafe.Add(a, uint32(e)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = aoC
	a02 = *(*float64)(unsafe.Add(a, uint32(e)+264))
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = a02
	aoD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aoD)
	aoE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	*(*uint8)(unsafe.Add(a, uint32(d)+273)) = uint8(aoE)
	aoF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+274)))
	*(*uint8)(unsafe.Add(a, uint32(d)+274)) = uint8(aoF)
	aoG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aoG == 1 {
		goto j9
	}
ka:
	DH = c + 6032
	if e != DH {
		goto kb
	}
kc:
	if d != DH {
		goto kd
	}
ke:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+244))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 0
	if bj != 0 {
		goto kf
	}
kg:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	if bk != 0 {
		goto kh
	}
ki:
	EG = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if EG != 0 {
		goto kj
	}
kk:
	EH = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if EH != 0 {
		goto kl
	}
km:
	EI = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if EI != 0 {
		goto kn
	}
ko:
	EJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if EJ != 0 {
		goto kp
	}
kq:
	EK = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if EK != 0 {
		goto kr
	}
ks:
	EL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if EL != 0 {
		goto kt
	}
ku:
	EM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if EM != 0 {
		goto kv
	}
kw:
	if anO&1 == 0 {
		goto cy
	}
	aqu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aqu&1 != 0 {
		goto cy
	}
	aqv = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aqw = 1
	*(*uint8)(unsafe.Add(a, uint32(aqv)+uint32(_consts[7]))) = uint8(aqw)
cy:
	pw = k + 760
	aqx = m.G0
	hI = aqx - 16
	m.G0 = hI
	aqy = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	EN = Fn918(m, aqy, 1, hI+8)
	a = m.M
	b = m.StepsLeft
	if EN != 0 {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(pw)+12)) = 0
	afQ = *(*int64)(unsafe.Add(a, uint32(hI)+8))
	afR = 1000000000
	afS = base.I64_div_u_s(afQ, afR)
	*(*int64)(unsafe.Add(a, uint32(pw))) = afS
	aWX = afQ - afS*afR
	*(*uint32)(unsafe.Add(a, uint32(pw)+8)) = uint32(aWX)
ky:
	m.G0 = hI + 16
	aWY = int64(*(*int32)(unsafe.Add(a, uint32(k)+768)))
	aWZ = *(*int64)(unsafe.Add(a, uint32(k)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = aWY + aWZ*1000000000
	EO = *(*int32)(unsafe.Add(a, uint32(k)+712))
	aqA = *(*int32)(unsafe.Add(a, uint32(EO)+12))
	if aqA != 0 {
		goto kz
	}
	eA = k + 680
	px = *(*int32)(unsafe.Add(a, uint32(EO)))
	if px == 0 {
		j = k
		goto aN
	}
	hJ = px + 16
	hK = px
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	if base.B2i32(py == 0)&base.B2i32(uint32(hL) <= uint32(hJ)) != 0 {
		j = k
		goto aN
	}
	q = k + 392
	hM = 0
	hN = (hM-hJ)&7 + hJ
	aqB = base.B2i32(uint32(hL) < uint32(hN+72))
	if uint32(hL) < uint32(hN+72) {
		goto kB
	}
	cp = hN
kC:
	aqC = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aqC)+16)) = 25952916
	hO = *(*int32)(unsafe.Add(a, uint32(cp)))
	aqD = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+4)))
	aqE = *(*int32)(unsafe.Add(a, uint32(aqD<<2)+uint32(_consts[67])))
	switch aqE {
	case 0:
		goto kD
	default:
	case 2:
		goto kE
	case 8:
		goto kF
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604719
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	oS = oR << 2
	hw = oR
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Cg) <= uint32(hw) {
		nH = hw
		nI = Cg
		goto Q
	}
	amU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	amV = *(*int32)(unsafe.Add(a, uint32(amU+oS)))
	amW = 3
	*(*uint8)(unsafe.Add(a, uint32(amV)+8)) = uint8(amW)
	Ch = hw + 1
	amX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Ch) < uint32(amX) {
		oS = oS + 4
		hw = Ch
		goto kG
	}
	goto jr
js:
	oU = oT << 2
	hx = oT
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(Ci) <= uint32(hx) {
		nH = hx
		nI = Ci
		goto Q
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	am1 = *(*int32)(unsafe.Add(a, uint32(am0+oU)))
	Cj = 4
	*(*uint8)(unsafe.Add(a, uint32(am1)+8)) = uint8(Cj)
	Ck = hx + 1
	am2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(Ck) < uint32(am2) {
		oU = oU + Cj
		hx = Ck
		goto kH
	}
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	am4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am4 == 0 {
		goto C
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ev + 16
	am5 = *(*int32)(unsafe.Add(a, uint32(Cl)))
	Cm = 1048568
	Cn = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(Cm) <= uint32(Cn) {
		goto kI
	}
	Co = Cn
kJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am5 + Co
	am6 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Cp = *(*int32)(unsafe.Add(a, uint32(am6)))
	am7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	am8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ev)+9)) = uint8(am8)
	*(*uint8)(unsafe.Add(a, uint32(ev)+8)) = uint8(am7)
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = Cp
	*(*int32)(unsafe.Add(a, uint32(ev))) = Cp + 6864
	am9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am9
	ana = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ana - 1
	goto jv
kI:
	Co = Cm
	goto kJ
jw:
	anb = *(*int32)(unsafe.Add(a, uint32(hy)))
	Cu = anb + 72
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if Cv != 0 {
		goto kK
	}
kL:
	*(*int64)(unsafe.Add(a, uint32(Cu))) = 0
	Cw = hy + 4
	goto jx
kK:
	*(*int64)(unsafe.Add(a, uint32(Cv+48))) = 0
	goto kL
jz:
	*(*int64)(unsafe.Add(a, uint32(Cy+48))) = 0
	goto jA
jB:
	*(*int64)(unsafe.Add(a, uint32(CA+48))) = 0
	goto jC
jD:
	ane = *(*int32)(unsafe.Add(a, uint32(hA)))
	CG = ane + 72
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	if CH != 0 {
		goto kM
	}
kN:
	*(*int64)(unsafe.Add(a, uint32(CG))) = 0
	CI = hA + 4
	goto jE
kM:
	*(*int64)(unsafe.Add(a, uint32(CH+48))) = 0
	goto kN
jG:
	*(*int64)(unsafe.Add(a, uint32(CK+48))) = 0
	goto jH
jI:
	*(*int64)(unsafe.Add(a, uint32(CM+48))) = 0
	goto jJ
kO:
	ans = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ew)+4020)), base.Ui32(int32(1))))
	if oY&255 == 0 {
		goto co
	}
	oZ = 0
	hC = *(*int32)(unsafe.Add(a, uint32(aF)))
	CV = hC & 128
	ant = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	CW = hC & 15
	if CW == oZ {
		o1 = oZ
		o2 = oZ
		goto aO
	}
	CX = m.G1
	hD = CX + 52
	anu = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	CY = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if anu != CY&1073741823 {
		o6 = 63
		goto aP
	}
	if hC&3 != 1 {
		goto cz
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if CZ == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = CZ - 1
	o7 = 0
kP:
	if o7 == 0 {
		goto co
	}
	afp = o7
	goto b0
jK:
	anj = *(*int32)(unsafe.Add(a, uint32(ew)+940))
	oV = anj
	CP = CO << 2
	oW = 0
	oX = A2
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(oV)))
	ank = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1288)))
	if ank != 2 {
		goto kR
	}
kS:
	if oX&255 != 0 {
		CS = oW
		goto cA
	}
	anm = *(*int32)(unsafe.Add(a, uint32(ba)+1004))
	CQ = anm + 6328
	m.StepsLeft = b - 1
	CR = Fn1044(m, CQ)
	a = m.M
	b = m.StepsLeft
	if CR == 0 {
		CS = CQ
		goto cA
	}
	ann = m.G1
	*(*int32)(unsafe.Add(a, uint32(ann+40))) = CR
	goto P
cB:
	ano = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+1288)) = uint8(ano)
	anp = *(*int32)(unsafe.Add(a, uint32(ba)+1272))
	anq = *(*int32)(unsafe.Add(a, uint32(ba)+1264))
	*(*int32)(unsafe.Add(a, uint32(ba)+1272)) = anq
	*(*int32)(unsafe.Add(a, uint32(ba)+1264)) = anp
	CT = 4
	CU = CP - CT
	if CU != 0 {
		oV = oV + CT
		CP = CU
		oW = aF
		oX = oY
		goto kQ
	}
	goto kO
kR:
	anl = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1289)))
	if anl != 2 {
		aF = oW
		oY = oX
		goto cB
	}
	goto kS
cA:
	m.StepsLeft = b - 1
	Fn3413(m, ba+996)
	a = m.M
	b = m.StepsLeft
	aF = CS
	oY = 1
	goto cB
aP:
	o7 = o6
	goto kP
aO:
	o3 = aF + 4
kT:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	anv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o3))), base.Ui32(o4), base.Ui32(o1)))
	if o4 != anv {
		goto kT
	}
	o5 = 0
	if base.B2i32(CW == o5)|base.B2i32(CV == o5) == o5 {
		goto kU
	}
kV:
	hE = 0
	if base.B2i32(ant == hE)&base.B2i32(hE <= o4) != 0 {
		o6 = hE
		goto aP
	}
	anw = base.AtomicNotify(m, o3, int32(0), int32(1))
	o6 = hE
	goto aP
cz:
	if CV != 0 {
		goto kW
	}
kX:
	C0 = CY << 1 & (hC << 29) >> 31 & 2147483647
	C1 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	o0 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(C1))) = o0
	if o0 == CX+124 {
		o1 = C0
		o2 = hD
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(o0-4))) = C1
	o1 = C0
	o2 = hD
	goto aO
kW:
	*(*int32)(unsafe.Add(a, uint32(hD)+80)) = aF + 16
	goto kX
kU:
	*(*int32)(unsafe.Add(a, uint32(o2)+80)) = 0
	goto kV
jL:
	anD = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c0)+1028)), uint32(anD))
	goto jM
cC:
	aF0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kd)+4020)), base.Ui32(int32(1))))
	OG = 25954296
	*(*int32)(unsafe.Add(a, uint32(j)+776)) = OG
	OH = j + 772
	*(*int32)(unsafe.Add(a, uint32(j)+760)) = OH
	*(*int64)(unsafe.Add(a, uint32(j)+764)) = 4294967296
	m.StepsLeft = b - 1
	OI = Fn1044(m, OG)
	a = m.M
	b = m.StepsLeft
	if OI == 0 {
		goto kY
	}
	aH9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH9+40))) = OI
	goto P
kZ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8615460
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8615460
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	aFY = m.G0
	b3 = aFY - 1056
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = 8432388
	sC = b3 + 32
	m.StepsLeft = b - 1
	Fn3720(m, sC, 8452071, b3+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(b3))) = sC
	aFZ = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aFZ, 8631474, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = sC
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(o9)+32)) = -1
	m.StepsLeft = b - 1
	Fn3385(m, c1)
	a = m.M
	b = m.StepsLeft
	pa = 1
	goto cp
jN:
	C5 = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = C5
	pa = C5
	goto cp
jO:
	m.StepsLeft = b - 1
	Fn2133(m, C7)
	a = m.M
	b = m.StepsLeft
	goto jP
jQ:
	m.StepsLeft = b - 1
	Fn2133(m, C8)
	a = m.M
	b = m.StepsLeft
	goto jR
jS:
	m.StepsLeft = b - 1
	Fn2133(m, C9)
	a = m.M
	b = m.StepsLeft
	goto jT
aL:
	Di = *(*int32)(unsafe.Add(a, uint32(ez)))
	if Di == 0 {
		goto cD
	}
	Dj = 0
	hG = Di
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anI = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	Dk = anI + (Dj - hG) - 16
	Dl = *(*int32)(unsafe.Add(a, uint32(hG)))
	if Dl != 0 {
		Dj = Dk
		hG = Dl
		goto k0
	}
	if Dk == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	Fn3386(m, ez)
	a = m.M
	b = m.StepsLeft
	hH = 1
	goto aM
jU:
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(ey))) = Dc
	hH = Dc
	goto aM
jV:
	m.StepsLeft = b - 1
	Fn2133(m, De)
	a = m.M
	b = m.StepsLeft
	goto jW
jX:
	m.StepsLeft = b - 1
	Fn2133(m, Df)
	a = m.M
	b = m.StepsLeft
	goto jY
jZ:
	m.StepsLeft = b - 1
	Fn2133(m, Dg)
	a = m.M
	b = m.StepsLeft
	goto j0
cD:
	m.StepsLeft = b - 1
	Fn2610(m, ez)
	a = m.M
	b = m.StepsLeft
	hH = 1
	goto aM
j1:
	akQ = AU
	goto j2
j3:
	Do = Dm
	goto j4
j5:
	Dq = Dp
	goto j6
j7:
	Ds = Dr
	goto j8
j9:
	aoH = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+272)) = uint16(aoH)
	goto ka
kb:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+244))
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = 0
	if bf != 0 {
		goto k1
	}
k2:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+232))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 0
	if bg != 0 {
		goto k3
	}
k4:
	DO = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if DO != 0 {
		goto k5
	}
k6:
	DP = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if DP != 0 {
		goto k7
	}
k8:
	DQ = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if DQ != 0 {
		goto k9
	}
la:
	DR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if DR != 0 {
		goto lb
	}
lc:
	DS = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if DS != 0 {
		goto ld
	}
le:
	DT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if DT != 0 {
		goto lf
	}
lg:
	DU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if DU != 0 {
		goto lh
	}
li:
	pi = 0
	aWt = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(e))) = aWt
	aoI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aoI
	aoJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aoJ
	aoK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aoK
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = pi
	aWu = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = aWu&-256 + 286
	aoL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aoL
	aoM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aoM
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = pi
	DV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if DV == pi {
		goto cE
	}
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	DW = int32(4) << (uint(32-aoN) % 32)
	if DW == 0 {
		goto cE
	}
	base.MemoryFill(m, DV, int32(0), DW)
cE:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 0
	aWv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aWv
	aoO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aoO
	aoP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aoP
	aoQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aoQ
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = pj
	aWw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = aWw&-256 + 286
	aoR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aoR
	aoS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aoS
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = pj
	DX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if DX == pj {
		goto cF
	}
	aoT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	DY = int32(4) << (uint(32-aoT) % 32)
	if DY == 0 {
		goto cF
	}
	base.MemoryFill(m, DX, int32(0), DY)
cF:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	aWx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aWx
	aoU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aoU
	aoV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aoV
	aoW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aoW
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = pk
	aWy = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = aWy&-256 + 286
	aoX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aoX
	aoY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aoY
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = pk
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if DZ == pk {
		goto cG
	}
	aoZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	D0 = int32(4) << (uint(32-aoZ) % 32)
	if D0 == 0 {
		goto cG
	}
	base.MemoryFill(m, DZ, int32(0), D0)
cG:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 0
	aWz = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = aWz
	ao0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ao0
	ao1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ao1
	ao2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = ao2
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = pl
	aWA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = aWA&-256 + 286
	ao3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = ao3
	ao4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = ao4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = pl
	D1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if D1 == pl {
		goto cH
	}
	ao5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	D2 = int32(4) << (uint(32-ao5) % 32)
	if D2 == 0 {
		goto cH
	}
	base.MemoryFill(m, D1, int32(0), D2)
cH:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = 0
	aWB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = aWB
	ao6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ao6
	ao7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ao7
	ao8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ao8
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = pm
	aWC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = aWC&-256 + 286
	ao9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ao9
	apa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = apa
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = pm
	D3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if D3 == pm {
		goto cI
	}
	apb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	D4 = int32(4) << (uint(32-apb) % 32)
	if D4 == 0 {
		goto cI
	}
	base.MemoryFill(m, D3, int32(0), D4)
cI:
	afM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = afM
	aWD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = aWD
	apc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = apc
	apd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = apd
	ape = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = ape
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = pn
	aWE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = aWE&-256 + 286
	apf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = apf
	apg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = apg
	aWF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = aWF
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = pn
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = afM
	D5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if D5 == pn {
		goto cJ
	}
	aph = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	D6 = int32(4) << (uint(32-aph) % 32)
	if D6 == 0 {
		goto cJ
	}
	base.MemoryFill(m, D5, int32(0), D6)
cJ:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = 0
	aWG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = aWG
	api = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = api
	apj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = apj
	apk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = apk
	po = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = po
	aWH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = aWH&-256 + 286
	apl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = apl
	apm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = apm
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = po
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if D7 == po {
		goto cK
	}
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	D8 = int32(4) << (uint(32-apn) % 32)
	if D8 == 0 {
		goto cK
	}
	base.MemoryFill(m, D7, int32(0), D8)
cK:
	afN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = afN
	apo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = apo
	app = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = app
	apq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = apq
	apr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = afN
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = apr
	aps = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = aps
	apt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = apt
	apu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = apu
	apv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = apv
	a03 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(e)+264)) = a03
	apw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(apw)
	apx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+273)) = uint8(apx)
	apy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+274)) = uint8(apy)
	apz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if apz == 1 {
		goto lj
	}
lk:
	goto kc
k1:
	m.StepsLeft = b - 1
	Fn2610(m, bf)
	a = m.M
	b = m.StepsLeft
	DI = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = 0
	if DI != 0 {
		goto ll
	}
lm:
	DJ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	if DJ != 0 {
		goto ln
	}
lo:
	DK = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	if DK != 0 {
		goto lp
	}
lq:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto k2
ll:
	m.StepsLeft = b - 1
	Fn2133(m, DI)
	a = m.M
	b = m.StepsLeft
	goto lm
ln:
	m.StepsLeft = b - 1
	Fn2133(m, DJ)
	a = m.M
	b = m.StepsLeft
	goto lo
lp:
	m.StepsLeft = b - 1
	Fn2133(m, DK)
	a = m.M
	b = m.StepsLeft
	goto lq
k3:
	m.StepsLeft = b - 1
	Fn2610(m, bg)
	a = m.M
	b = m.StepsLeft
	DL = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
	if DL != 0 {
		goto lr
	}
ls:
	DM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	if DM != 0 {
		goto lt
	}
lu:
	DN = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	if DN != 0 {
		goto lv
	}
lw:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto k4
lr:
	m.StepsLeft = b - 1
	Fn2133(m, DL)
	a = m.M
	b = m.StepsLeft
	goto ls
lt:
	m.StepsLeft = b - 1
	Fn2133(m, DM)
	a = m.M
	b = m.StepsLeft
	goto lu
lv:
	m.StepsLeft = b - 1
	Fn2133(m, DN)
	a = m.M
	b = m.StepsLeft
	goto lw
k5:
	m.StepsLeft = b - 1
	Fn1062(m, DO)
	a = m.M
	b = m.StepsLeft
	goto k6
k7:
	m.StepsLeft = b - 1
	Fn1062(m, DP)
	a = m.M
	b = m.StepsLeft
	goto k8
k9:
	m.StepsLeft = b - 1
	Fn1062(m, DQ)
	a = m.M
	b = m.StepsLeft
	goto la
lb:
	m.StepsLeft = b - 1
	Fn1062(m, DR)
	a = m.M
	b = m.StepsLeft
	goto lc
ld:
	m.StepsLeft = b - 1
	Fn1062(m, DS)
	a = m.M
	b = m.StepsLeft
	goto le
lf:
	m.StepsLeft = b - 1
	Fn1062(m, DT)
	a = m.M
	b = m.StepsLeft
	goto lg
lh:
	m.StepsLeft = b - 1
	Fn1062(m, DU)
	a = m.M
	b = m.StepsLeft
	goto li
lj:
	apA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint16(apA)
	goto lk
kd:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = 0
	if bh != 0 {
		goto lx
	}
ly:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 0
	if bi != 0 {
		goto lz
	}
lA:
	Ef = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if Ef != 0 {
		goto lB
	}
lC:
	Eg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if Eg != 0 {
		goto lD
	}
lE:
	Eh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if Eh != 0 {
		goto lF
	}
lG:
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if Ei != 0 {
		goto lH
	}
lI:
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if Ej != 0 {
		goto lJ
	}
lK:
	Ek = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if Ek != 0 {
		goto lL
	}
lM:
	El = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if El != 0 {
		goto lN
	}
lO:
	pp = 0
	aWI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = aWI
	apB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = apB
	apC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = apC
	apD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = apD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pp
	aWJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aWJ&-256 + 286
	apE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = apE
	apF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = apF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = pp
	Em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Em == pp {
		goto cL
	}
	apG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	En = int32(4) << (uint(32-apG) % 32)
	if En == 0 {
		goto cL
	}
	base.MemoryFill(m, Em, int32(0), En)
cL:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	aWK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = aWK
	apH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = apH
	apI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = apI
	apJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = apJ
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = pq
	aWL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aWL&-256 + 286
	apK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = apK
	apL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = apL
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = pq
	Eo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if Eo == pq {
		goto cM
	}
	apM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	Ep = int32(4) << (uint(32-apM) % 32)
	if Ep == 0 {
		goto cM
	}
	base.MemoryFill(m, Eo, int32(0), Ep)
cM:
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	aWM = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = aWM
	apN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = apN
	apO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = apO
	apP = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = apP
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = pr
	aWN = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aWN&-256 + 286
	apQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = apQ
	apR = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = apR
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = pr
	Eq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if Eq == pr {
		goto cN
	}
	apS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	Er = int32(4) << (uint(32-apS) % 32)
	if Er == 0 {
		goto cN
	}
	base.MemoryFill(m, Eq, int32(0), Er)
cN:
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 0
	aWO = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = aWO
	apT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = apT
	apU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = apU
	apV = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = apV
	ps = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ps
	aWP = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = aWP&-256 + 286
	apW = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = apW
	apX = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = apX
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ps
	Es = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if Es == ps {
		goto cO
	}
	apY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	Et = int32(4) << (uint(32-apY) % 32)
	if Et == 0 {
		goto cO
	}
	base.MemoryFill(m, Es, int32(0), Et)
cO:
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = 0
	aWQ = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = aWQ
	apZ = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = apZ
	ap0 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = ap0
	ap1 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = ap1
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = pt
	aWR = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = aWR&-256 + 286
	ap2 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = ap2
	ap3 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = ap3
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = pt
	Eu = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if Eu == pt {
		goto cP
	}
	ap4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	Ev = int32(4) << (uint(32-ap4) % 32)
	if Ev == 0 {
		goto cP
	}
	base.MemoryFill(m, Eu, int32(0), Ev)
cP:
	afO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = afO
	aWS = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = aWS
	ap5 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = ap5
	ap6 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = ap6
	ap7 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = ap7
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = pu
	aWT = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = aWT&-256 + 286
	ap8 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = ap8
	ap9 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = ap9
	aWU = *(*int64)(unsafe.Add(a, uint32(d)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = aWU
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = pu
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = afO
	Ew = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if Ew == pu {
		goto cQ
	}
	aqa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	Ex = int32(4) << (uint(32-aqa) % 32)
	if Ex == 0 {
		goto cQ
	}
	base.MemoryFill(m, Ew, int32(0), Ex)
cQ:
	*(*int64)(unsafe.Add(a, uint32(d)+172)) = 0
	aWV = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = aWV
	aqb = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = aqb
	aqc = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = aqc
	aqd = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = aqd
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = pv
	aWW = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = aWW&-256 + 286
	aqe = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = aqe
	aqf = *(*int32)(unsafe.Add(a, uint32(d)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = aqf
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = pv
	Ey = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if Ey == pv {
		goto cR
	}
	aqg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	Ez = int32(4) << (uint(32-aqg) % 32)
	if Ez == 0 {
		goto cR
	}
	base.MemoryFill(m, Ey, int32(0), Ez)
cR:
	afP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = afP
	aqh = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = aqh
	aqi = *(*int32)(unsafe.Add(a, uint32(d)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = aqi
	aqj = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = aqj
	aqk = *(*int32)(unsafe.Add(a, uint32(d)+244))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = afP
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = aqk
	aql = *(*int32)(unsafe.Add(a, uint32(d)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = aql
	aqm = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = aqm
	aqn = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = aqn
	aqo = *(*int32)(unsafe.Add(a, uint32(d)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = aqo
	a04 = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = a04
	aqp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(aqp)
	aqq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(aqq)
	aqr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+274)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(aqr)
	aqs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aqs == 1 {
		goto lP
	}
lQ:
	goto ke
lx:
	m.StepsLeft = b - 1
	Fn2610(m, bh)
	a = m.M
	b = m.StepsLeft
	D9 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 0
	if D9 != 0 {
		goto lR
	}
lS:
	Ea = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	if Ea != 0 {
		goto lT
	}
lU:
	Eb = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	if Eb != 0 {
		goto lV
	}
lW:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto ly
lR:
	m.StepsLeft = b - 1
	Fn2133(m, D9)
	a = m.M
	b = m.StepsLeft
	goto lS
lT:
	m.StepsLeft = b - 1
	Fn2133(m, Ea)
	a = m.M
	b = m.StepsLeft
	goto lU
lV:
	m.StepsLeft = b - 1
	Fn2133(m, Eb)
	a = m.M
	b = m.StepsLeft
	goto lW
lz:
	m.StepsLeft = b - 1
	Fn2610(m, bi)
	a = m.M
	b = m.StepsLeft
	Ec = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = 0
	if Ec != 0 {
		goto lX
	}
lY:
	Ed = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	if Ed != 0 {
		goto lZ
	}
l0:
	Ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	if Ee != 0 {
		goto l1
	}
l2:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto lA
lX:
	m.StepsLeft = b - 1
	Fn2133(m, Ec)
	a = m.M
	b = m.StepsLeft
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fn2133(m, Ed)
	a = m.M
	b = m.StepsLeft
	goto l0
l1:
	m.StepsLeft = b - 1
	Fn2133(m, Ee)
	a = m.M
	b = m.StepsLeft
	goto l2
lB:
	m.StepsLeft = b - 1
	Fn1062(m, Ef)
	a = m.M
	b = m.StepsLeft
	goto lC
lD:
	m.StepsLeft = b - 1
	Fn1062(m, Eg)
	a = m.M
	b = m.StepsLeft
	goto lE
lF:
	m.StepsLeft = b - 1
	Fn1062(m, Eh)
	a = m.M
	b = m.StepsLeft
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn1062(m, Ei)
	a = m.M
	b = m.StepsLeft
	goto lI
lJ:
	m.StepsLeft = b - 1
	Fn1062(m, Ej)
	a = m.M
	b = m.StepsLeft
	goto lK
lL:
	m.StepsLeft = b - 1
	Fn1062(m, Ek)
	a = m.M
	b = m.StepsLeft
	goto lM
lN:
	m.StepsLeft = b - 1
	Fn1062(m, El)
	a = m.M
	b = m.StepsLeft
	goto lO
lP:
	aqt = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+272)) = uint16(aqt)
	goto lQ
kf:
	m.StepsLeft = b - 1
	Fn2610(m, bj)
	a = m.M
	b = m.StepsLeft
	EA = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = 0
	if EA != 0 {
		goto l3
	}
l4:
	EB = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	if EB != 0 {
		goto l5
	}
l6:
	EC = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	if EC != 0 {
		goto l7
	}
l8:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto kg
l3:
	m.StepsLeft = b - 1
	Fn2133(m, EA)
	a = m.M
	b = m.StepsLeft
	goto l4
l5:
	m.StepsLeft = b - 1
	Fn2133(m, EB)
	a = m.M
	b = m.StepsLeft
	goto l6
l7:
	m.StepsLeft = b - 1
	Fn2133(m, EC)
	a = m.M
	b = m.StepsLeft
	goto l8
kh:
	m.StepsLeft = b - 1
	Fn2610(m, bk)
	a = m.M
	b = m.StepsLeft
	ED = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	if ED != 0 {
		goto l9
	}
ma:
	EE = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	if EE != 0 {
		goto mb
	}
mc:
	EF = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	if EF != 0 {
		goto md
	}
me:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto ki
l9:
	m.StepsLeft = b - 1
	Fn2133(m, ED)
	a = m.M
	b = m.StepsLeft
	goto ma
mb:
	m.StepsLeft = b - 1
	Fn2133(m, EE)
	a = m.M
	b = m.StepsLeft
	goto mc
md:
	m.StepsLeft = b - 1
	Fn2133(m, EF)
	a = m.M
	b = m.StepsLeft
	goto me
kj:
	m.StepsLeft = b - 1
	Fn1062(m, EG)
	a = m.M
	b = m.StepsLeft
	goto kk
kl:
	m.StepsLeft = b - 1
	Fn1062(m, EH)
	a = m.M
	b = m.StepsLeft
	goto km
kn:
	m.StepsLeft = b - 1
	Fn1062(m, EI)
	a = m.M
	b = m.StepsLeft
	goto ko
kp:
	m.StepsLeft = b - 1
	Fn1062(m, EJ)
	a = m.M
	b = m.StepsLeft
	goto kq
kr:
	m.StepsLeft = b - 1
	Fn1062(m, EK)
	a = m.M
	b = m.StepsLeft
	goto ks
kt:
	m.StepsLeft = b - 1
	Fn1062(m, EL)
	a = m.M
	b = m.StepsLeft
	goto ku
kv:
	m.StepsLeft = b - 1
	Fn1062(m, EM)
	a = m.M
	b = m.StepsLeft
	goto kw
kx:
	aqz = m.G1
	*(*int32)(unsafe.Add(a, uint32(aqz+40))) = EN
	goto ky
aN:
	E = j + 760
	avs = m.G0
	iE = avs - 16
	m.G0 = iE
	avt = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Hu = Fn918(m, avt, 1, iE+8)
	a = m.M
	b = m.StepsLeft
	if Hu != 0 {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	afT = *(*int64)(unsafe.Add(a, uint32(iE)+8))
	afU = 1000000000
	afV = base.I64_div_u_s(afT, afU)
	*(*int64)(unsafe.Add(a, uint32(E))) = afV
	aW6 = afT - afV*afU
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aW6)
mg:
	m.G0 = iE + 16
	afW = 9223372036854775807
	aW7 = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aW8 = *(*int64)(unsafe.Add(a, uint32(j)+760))
	afX = aW7 + aW8*1000000000
	afY = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	nR = afX - afY
	if uint64(afW) <= uint64(nR) {
		goto mh
	}
	afZ = nR
mi:
	if 0 < nR {
		goto mj
	}
	af0 = nR
mk:
	if uint64(afY) < uint64(afX) {
		goto ml
	}
	z8 = af0
mm:
	*(*int64)(unsafe.Add(a, uint32(l0)+424)) = z8
	aW9 = *(*int64)(unsafe.Add(a, uint32(l0)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+592)) = z8 + aW9
	avv = m.G0
	iF = avv - 16
	m.G0 = iF
	avw = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Hv = Fn918(m, avw, 1, iF+8)
	a = m.M
	b = m.StepsLeft
	if Hv != 0 {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	af1 = *(*int64)(unsafe.Add(a, uint32(iF)+8))
	af2 = 1000000000
	af3 = base.I64_div_u_s(af1, af2)
	*(*int64)(unsafe.Add(a, uint32(E))) = af3
	aXa = af1 - af3*af2
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXa)
mo:
	m.G0 = iF + 16
	aXb = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXc = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = aXb + aXc*1000000000
	l = j + 392
	avy = m.G0
	c8 = avy - 16
	m.G0 = c8
	bq = j + 480
	Hw = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	if Hw == 0 {
		goto o
	}
	aXd = *(*int64)(unsafe.Add(a, uint32(Hw)))
	if uint64(aXd) < 18446743571198377984 {
		goto o
	}
	avz = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(avz)
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	nS = *(*int64)(unsafe.Add(a, uint32(c9)))
	if uint64(nS) < 18446743571198377984 {
		goto S
	}
	bS = base.I32_wrap_i64(nS)
	avA = int32(*(*uint8)(unsafe.Add(a, uint32(bS&-1048576)+8)))
	if avA != 4 {
		goto S
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if Hx&1 != 0 {
		goto mp
	}
	z9 = nS & -4294967296
	if z9 != -502511173632 {
		goto mq
	}
	m.StepsLeft = b - 1
	avJ = Fn3791(m, l, bS)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(avJ) | -502511173632
T:
	avL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if avL != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	avM = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = avM
	HA = br + 6864
	HB = c8 + 8
	avN = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[76]))))
	if avN != 1 {
		goto o
	}
	HC = *(*int32)(unsafe.Add(a, uint32(HB)))
	iG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[77])))
	HD = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if HD != 0 {
		goto mr
	}
ms:
	HH = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if HH != 0 {
		goto mt
	}
mu:
	avS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78])))
	if avS != 0 {
		goto mv
	}
mw:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78]))) = 0
	avU = *(*int32)(unsafe.Add(a, uint32(HB)))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78]))) = avU
	avV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79])))
	avW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[80])))
	if uint32(avV) < uint32(avW) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, HA, 19)
	a = m.M
	b = m.StepsLeft
o:
	da = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	avX = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if da != 0 {
		goto mx
	}
	HL = 0
my:
	qD = HL << 2
	qE = da + qD
	iH = qE + qD
	if da == 0 {
		goto mz
	}
	avY = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1 < uint32(avY) {
		iI = da
		eZ = qE
		goto aQ
	}
	db = da + 4
mA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = db + qD
	if uint32(iH) <= uint32(qF) {
		iI = db
		eZ = qF
		goto aQ
	}
	avZ = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(avZ) < 2 {
		db = db + 4
		goto mA
	}
	iI = db
	eZ = qF
aQ:
	if eZ != iH {
		goto mB
	}
mC:
	H3 = 16
	m.G0 = c8 + H3
	awq = m.G0
	iL = awq - H3
	m.G0 = iL
	awr = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	H4 = Fn918(m, awr, 1, iL+8)
	a = m.M
	b = m.StepsLeft
	if H4 != 0 {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	af4 = *(*int64)(unsafe.Add(a, uint32(iL)+8))
	af5 = 1000000000
	af6 = base.I64_div_u_s(af4, af5)
	*(*int64)(unsafe.Add(a, uint32(E))) = af6
	aXf = af4 - af6*af5
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXf)
mE:
	m.G0 = iL + 16
	af7 = 9223372036854775807
	aXg = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXh = *(*int64)(unsafe.Add(a, uint32(j)+760))
	af8 = aXg + aXh*1000000000
	af9 = *(*int64)(unsafe.Add(a, uint32(l0)+224))
	nU = af8 - af9
	if uint64(af7) <= uint64(nU) {
		goto mF
	}
	aga = nU
mG:
	if 0 < nU {
		goto mH
	}
	agb = nU
mI:
	if uint64(af9) < uint64(af8) {
		goto mJ
	}
	Ab = agb
mK:
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = Ab
	aXi = *(*int64)(unsafe.Add(a, uint32(l0)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+560)) = Ab + aXi
	awt = m.G0
	iM = awt - 16
	m.G0 = iM
	awu = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	H5 = Fn918(m, awu, 1, iM+8)
	a = m.M
	b = m.StepsLeft
	if H5 != 0 {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	agc = *(*int64)(unsafe.Add(a, uint32(iM)+8))
	agd = 1000000000
	age = base.I64_div_u_s(agc, agd)
	*(*int64)(unsafe.Add(a, uint32(E))) = age
	aXj = agc - age*agd
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXj)
mM:
	m.G0 = iM + 16
	aXk = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXl = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = aXk + aXl*1000000000
	aww = m.G0
	dd = aww - 16
	m.G0 = dd
	H6 = *(*int32)(unsafe.Add(a, uint32(eA)+28))
	if H6 == 0 {
		goto i
	}
	qI = *(*int32)(unsafe.Add(a, uint32(H6)))
	if qI == 0 {
		goto i
	}
	H7 = 1
	switch qI&(qI<<(uint(H7)%32)^-1)&3 - H7 {
	case 0:
		goto i
	default:
	case 2:
		goto mN
	}
	awx = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(awx)
	H8 = *(*int32)(unsafe.Add(a, uint32(eA)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(H8)))
	awy = int32(*(*uint8)(unsafe.Add(a, uint32(bt&-1048576)+8)))
	if awy == 4 {
		goto mO
	}
mP:
	awL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if awL != 1 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	awM = *(*int32)(unsafe.Add(a, uint32(eA)+28))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = awM
	If = dd + 8
	awN = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[76]))))
	if awN != 1 {
		goto i
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	iN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
	Ih = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	if Ih != 0 {
		goto mQ
	}
mR:
	Il = *(*int32)(unsafe.Add(a, uint32(iN)+84))
	if Il != 0 {
		goto mS
	}
mT:
	awS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	if awS != 0 {
		goto mU
	}
mV:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81]))) = 0
	awU = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81]))) = awU
	awV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[82])))
	awW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	if uint32(awV) < uint32(awW) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, aV+6864, 27)
	a = m.M
	b = m.StepsLeft
i:
	de = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	awX = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if de != 0 {
		goto mW
	}
	Ip = 0
mX:
	qN = Ip << 2
	qO = de + qN
	iO = qO + qN
	if de == 0 {
		goto mY
	}
	awY = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1 < uint32(awY) {
		iP = de
		e3 = qO
		goto aR
	}
	df = de + 4
mZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = df + qN
	if uint32(iO) <= uint32(qP) {
		iP = df
		e3 = qP
		goto aR
	}
	awZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if uint32(awZ) < 2 {
		df = df + 4
		goto mZ
	}
	iP = df
	e3 = qP
aR:
	if e3 != iO {
		goto m0
	}
m1:
	IL = 16
	m.G0 = dd + IL
	axs = m.G0
	iS = axs - IL
	m.G0 = iS
	axt = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	IM = Fn918(m, axt, 1, iS+8)
	a = m.M
	b = m.StepsLeft
	if IM != 0 {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	agf = *(*int64)(unsafe.Add(a, uint32(iS)+8))
	agg = 1000000000
	agh = base.I64_div_u_s(agf, agg)
	*(*int64)(unsafe.Add(a, uint32(E))) = agh
	aXm = agf - agh*agg
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXm)
m3:
	m.G0 = iS + 16
	agi = 9223372036854775807
	aXn = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXo = *(*int64)(unsafe.Add(a, uint32(j)+760))
	agj = aXn + aXo*1000000000
	agk = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	nV = agj - agk
	if uint64(agi) <= uint64(nV) {
		goto m4
	}
	agl = nV
m5:
	if 0 < nV {
		goto m6
	}
	agm = nV
m7:
	if uint64(agk) < uint64(agj) {
		goto m8
	}
	Ac = agm
m9:
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = Ac
	aXp = *(*int64)(unsafe.Add(a, uint32(l0)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+584)) = Ac + aXp
	axv = m.G0
	iT = axv - 16
	m.G0 = iT
	axw = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	IN = Fn918(m, axw, 1, iT+8)
	a = m.M
	b = m.StepsLeft
	if IN != 0 {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	agn = *(*int64)(unsafe.Add(a, uint32(iT)+8))
	ago = 1000000000
	agp = base.I64_div_u_s(agn, ago)
	*(*int64)(unsafe.Add(a, uint32(E))) = agp
	aXq = agn - agp*ago
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXq)
nb:
	m.G0 = iT + 16
	aXr = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXs = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = aXr + aXs*1000000000
	axy = m.G0
	dg = axy - 16
	m.G0 = dg
	e7 = j + 512
	IO = *(*int32)(unsafe.Add(a, uint32(e7)+28))
	if IO == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(IO)))
	if e8 == 0 {
		goto j
	}
	axz = int32(*(*uint8)(unsafe.Add(a, uint32(e8&-1048576)+8)))
	if axz != 4 {
		goto j
	}
	axA = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if axA&1 != 0 {
		goto nc
	}
	m.StepsLeft = b - 1
	axE = Fn3786(m, l, e8)
	a = m.M
	b = m.StepsLeft
	qV = axE
cS:
	axF = *(*int32)(unsafe.Add(a, uint32(e7)+28))
	*(*int32)(unsafe.Add(a, uint32(axF))) = qV
	IR = *(*int32)(unsafe.Add(a, uint32(e7)+28))
	axG = *(*int32)(unsafe.Add(a, uint32(IR)))
	axH = *(*int32)(unsafe.Add(a, uint32(axG&-1048576)))
	if axH == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = IR
	IS = dg + 8
	axI = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[76]))))
	if axI != 1 {
		goto j
	}
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	iU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	IU = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if IU != 0 {
		goto nd
	}
ne:
	IY = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if IY != 0 {
		goto nf
	}
ng:
	axN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	if axN != 0 {
		goto nh
	}
ni:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84]))) = 0
	axP = *(*int32)(unsafe.Add(a, uint32(IS)))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84]))) = axP
	axQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	axR = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[86])))
	if uint32(axQ) < uint32(axR) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, aX+6864, 28)
	a = m.M
	b = m.StepsLeft
j:
	dh = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	axS = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if dh != 0 {
		goto nj
	}
	I2 = 0
nk:
	qY = I2 << 2
	qZ = dh + qY
	iV = qZ + qY
	if dh == 0 {
		goto nl
	}
	axT = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1 < uint32(axT) {
		iW = dh
		e9 = qZ
		goto aS
	}
	di = dh + 4
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = di + qY
	if uint32(iV) <= uint32(q0) {
		iW = di
		e9 = q0
		goto aS
	}
	axU = *(*int32)(unsafe.Add(a, uint32(di)))
	if uint32(axU) < 2 {
		di = di + 4
		goto nm
	}
	iW = di
	e9 = q0
aS:
	if e9 != iV {
		goto nn
	}
no:
	Jj = 16
	m.G0 = dg + Jj
	ayg = m.G0
	dj = ayg - Jj
	m.G0 = dj
	fd = bq - -64
	Jk = *(*int32)(unsafe.Add(a, uint32(fd)+28))
	if Jk == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(Jk)))
	if ai == 0 {
		goto k
	}
	ayh = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-1048576)+8)))
	if ayh != 4 {
		goto k
	}
	ayi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ayi&1 != 0 {
		goto np
	}
	aym = *(*int32)(unsafe.Add(a, uint32(ai-8)))
	fe = aym & -4
	Jn = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	*(*int32)(unsafe.Add(a, uint32(fe)+20)) = (Jn+1)&16777215 | Jn&-16777216
	iZ = *(*int32)(unsafe.Add(a, uint32(fe)))
	ayn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+82)))
	if ayn != 0 {
		goto aT
	}
	ayo = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+1309)))
	if ayo != 1 {
		goto aT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ayp = *(*int32)(unsafe.Add(a, uint32(dk)+152))
	ayq = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-1048576)+9)))
	if uint32(ai&1048575|ayq<<20) <= uint32(ayp) {
		goto aT
	}
	ayr = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ayr&-536870912 == 1073741824 {
		goto nq
	}
	cv = iZ + 1568
nr:
	q4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	Jo = q4 + 24
	ays = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if uint32(Jo) <= uint32(ays) {
		goto ns
	}
	ayv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ayw = *(*int32)(unsafe.Add(a, uint32(ayv)+68))
	m.StepsLeft = b - 1
	Js = Fn3392(m, ayw, 1, 16, cv)
	a = m.M
	b = m.StepsLeft
	if Js != 0 {
		aj = Js
		goto U
	}
aT:
	cw = *(*int32)(unsafe.Add(a, uint32(iZ)+560))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+2)))
	if uint32(i0) < uint32(Jt) {
		goto nt
	}
	if i0 == 0 {
		goto nu
	}
	Ju = cw + Jt
	ayy = int32(*(*uint16)(unsafe.Add(a, uint32(Ju))))
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(ayy)
	ayz = int32(*(*uint16)(unsafe.Add(a, uint32(Ju)+2)))
	*(*uint16)(unsafe.Add(a, uint32(cw)+2)) = uint16(ayz)
nv:
	Jv = cw + i0
	if Jv != 0 {
		aj = Jv
		goto U
	}
nu:
	Jw = 0
	m.StepsLeft = b - 1
	Jx = Fn3394(m, iZ+208, 42, Jw)
	a = m.M
	b = m.StepsLeft
	if Jx == Jw {
		goto nw
	}
	aj = Jx
U:
	ayA = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if ayA != 0 {
		goto nx
	}
ny:
	aXt = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = aXt
	aXu = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aXu
	Jy = 16
	ayC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(ayC) < 3 {
		q5 = Jy
		goto cT
	}
	Jz = aj + 8
	ayD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	JA = ayD << 2
	m.StepsLeft = b - 1
	ayE = Fn3700(m, Jz, aj, JA)
	a = m.M
	b = m.StepsLeft
	if ayE == 0 {
		q5 = Jy
		goto cT
	}
	ayF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ayG = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(ayF))) = ayG
	q5 = JA + 16
cT:
	ayH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ayH + q5
	ayI = *(*int32)(unsafe.Add(a, uint32(l)+36))
	JB = 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ayI + JB
	ayJ = aj | JB
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai))), uint32(ayJ))
	q6 = aj
cU:
	ayK = *(*int32)(unsafe.Add(a, uint32(fd)+28))
	*(*int32)(unsafe.Add(a, uint32(ayK))) = q6
	JC = *(*int32)(unsafe.Add(a, uint32(fd)+28))
	ayL = *(*int32)(unsafe.Add(a, uint32(JC)))
	ayM = *(*int32)(unsafe.Add(a, uint32(ayL&-1048576)))
	if ayM == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = JC
	JD = dj + 8
	ayN = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76]))))
	if ayN != 1 {
		goto k
	}
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	i1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[77])))
	JF = *(*int32)(unsafe.Add(a, uint32(i1)+12))
	if JF != 0 {
		goto nz
	}
nA:
	JJ = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if JJ != 0 {
		goto nB
	}
nC:
	ayS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[87])))
	if ayS != 0 {
		goto nD
	}
nE:
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[87]))) = 0
	ayU = *(*int32)(unsafe.Add(a, uint32(JD)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[87]))) = ayU
	ayV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	ayW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[89])))
	if uint32(ayV) < uint32(ayW) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, aZ+6864, 30)
	a = m.M
	b = m.StepsLeft
k:
	dl = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	ayX = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if dl != 0 {
		goto nF
	}
	JN = 0
nG:
	q9 = JN << 2
	ra = dl + q9
	i2 = ra + q9
	if dl == 0 {
		goto nH
	}
	ayY = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1 < uint32(ayY) {
		i3 = dl
		ff = ra
		goto aU
	}
	dm = dl + 4
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = dm + q9
	if uint32(i2) <= uint32(rb) {
		i3 = dm
		ff = rb
		goto aU
	}
	ayZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if uint32(ayZ) < 2 {
		dm = dm + 4
		goto nI
	}
	i3 = dm
	ff = rb
aU:
	if ff != i2 {
		goto nJ
	}
nK:
	Kj = 16
	m.G0 = dj + Kj
	azI = m.G0
	do = azI - Kj
	m.G0 = do
	fj = j + 576
	Kk = *(*int32)(unsafe.Add(a, uint32(fj)+28))
	if Kk == 0 {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Kk)))
	if fk == 0 {
		goto V
	}
	azJ = int32(*(*uint8)(unsafe.Add(a, uint32(fk&-1048576)+8)))
	if azJ != 4 {
		goto V
	}
	azK = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if azK&1 != 0 {
		goto nL
	}
	m.StepsLeft = b - 1
	azO = Fn3791(m, l, fk)
	a = m.M
	b = m.StepsLeft
	rh = azO
cV:
	azP = *(*int32)(unsafe.Add(a, uint32(fj)+28))
	*(*int32)(unsafe.Add(a, uint32(azP))) = rh
	Kn = *(*int32)(unsafe.Add(a, uint32(fj)+28))
	azQ = *(*int32)(unsafe.Add(a, uint32(Kn)))
	azR = *(*int32)(unsafe.Add(a, uint32(azQ&-1048576)))
	if azR == 0 {
		goto V
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = Kn
	m.StepsLeft = b - 1
	Fn3796(m, Ko+6864, Ko+6960, do+8)
	a = m.M
	b = m.StepsLeft
V:
	dp = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	azS = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if dp != 0 {
		goto nM
	}
	Kp = 0
nN:
	ri = Kp << 2
	rj = dp + ri
	i8 = rj + ri
	if dp == 0 {
		goto nO
	}
	azT = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1 < uint32(azT) {
		i9 = dp
		fl = rj
		goto aV
	}
	dq = dp + 4
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = dq + ri
	if uint32(i8) <= uint32(rk) {
		i9 = dq
		fl = rk
		goto aV
	}
	azU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if uint32(azU) < 2 {
		dq = dq + 4
		goto nP
	}
	i9 = dq
	fl = rk
aV:
	if fl != i8 {
		goto nQ
	}
nR:
	m.G0 = do + 16
	az6 = *(*int32)(unsafe.Add(a, uint32(bq)+156))
	if az6 != 0 {
		goto nS
	}
nT:
	ds = *(*int32)(unsafe.Add(a, uint32(bq)+136))
	aAk = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+128)))
	if ds != 0 {
		goto nU
	}
	KC = 0
nV:
	rn = KC << 2
	ro = ds + rn
	jd = ro + rn
	if ds == 0 {
		goto nW
	}
	aAl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1 < uint32(aAl) {
		je = ds
		fp = ro
		goto aW
	}
	dt = ds + 4
nX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = dt + rn
	if uint32(jd) <= uint32(rp) {
		je = dt
		fp = rp
		goto aW
	}
	aAm = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(aAm) < 2 {
		dt = dt + 4
		goto nX
	}
	je = dt
	fp = rp
aW:
	if fp != jd {
		goto nY
	}
nZ:
	aAB = m.G0
	ji = aAB - 16
	m.G0 = ji
	aAC = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KL = Fn918(m, aAC, 1, ji+8)
	a = m.M
	b = m.StepsLeft
	if KL != 0 {
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	agq = *(*int64)(unsafe.Add(a, uint32(ji)+8))
	agr = 1000000000
	ags = base.I64_div_u_s(agq, agr)
	*(*int64)(unsafe.Add(a, uint32(E))) = ags
	aXx = agq - ags*agr
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXx)
n1:
	m.G0 = ji + 16
	agt = 9223372036854775807
	aXy = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXz = *(*int64)(unsafe.Add(a, uint32(j)+760))
	agu = aXy + aXz*1000000000
	agv = *(*int64)(unsafe.Add(a, uint32(l0)+232))
	nW = agu - agv
	if uint64(agt) <= uint64(nW) {
		goto n2
	}
	agw = nW
n3:
	if 0 < nW {
		goto n4
	}
	agx = nW
n5:
	if uint64(agv) < uint64(agu) {
		goto n6
	}
	Ad = agx
n7:
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = Ad
	aXA = *(*int64)(unsafe.Add(a, uint32(l0)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+568)) = Ad + aXA
	aAE = m.G0
	jj = aAE - 16
	m.G0 = jj
	aAF = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KM = Fn918(m, aAF, 1, jj+8)
	a = m.M
	b = m.StepsLeft
	if KM != 0 {
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	agy = *(*int64)(unsafe.Add(a, uint32(jj)+8))
	agz = 1000000000
	agA = base.I64_div_u_s(agy, agz)
	*(*int64)(unsafe.Add(a, uint32(E))) = agA
	aXB = agy - agA*agz
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(aXB)
n9:
	m.G0 = jj + 16
	aXC = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXD = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = aXC + aXD*1000000000
	aAH = *(*int32)(unsafe.Add(a, uint32(j)+668))
	if aAH != 0 {
		goto oa
	}
ob:
	cz = *(*int32)(unsafe.Add(a, uint32(j)+648))
	aAI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+640)))
	if cz != 0 {
		goto oc
	}
	jk = 0
od:
	rq = cz + jk<<2
	jl = rq + jk*12
	if cz == 0 {
		goto oe
	}
	aAJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1 < uint32(aAJ) {
		fu = rq
		jm = cz
		goto aX
	}
	fs = jk<<2 + cz + 12
	ft = cz + 4
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jl) <= uint32(fs) {
		fu = fs
		jm = ft
		goto aX
	}
	aAK = *(*int32)(unsafe.Add(a, uint32(ft)))
	if uint32(aAK) < 2 {
		fs = fs + 12
		ft = ft + 4
		goto of
	}
	fu = fs
	jm = ft
aX:
	if fu != jl {
		goto og
	}
oh:
	dv = j + 760
	aAM = m.G0
	jo = aAM - 16
	m.G0 = jo
	aAN = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KO = Fn918(m, aAN, 1, jo+8)
	a = m.M
	b = m.StepsLeft
	if KO != 0 {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = 0
	agB = *(*int64)(unsafe.Add(a, uint32(jo)+8))
	agC = 1000000000
	agD = base.I64_div_u_s(agB, agC)
	*(*int64)(unsafe.Add(a, uint32(dv))) = agD
	aXE = agB - agD*agC
	*(*uint32)(unsafe.Add(a, uint32(dv)+8)) = uint32(aXE)
oj:
	m.G0 = jo + 16
	agE = 9223372036854775807
	aXF = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXG = *(*int64)(unsafe.Add(a, uint32(j)+760))
	agF = aXF + aXG*1000000000
	agG = *(*int64)(unsafe.Add(a, uint32(l0)+240))
	nX = agF - agG
	if uint64(agE) <= uint64(nX) {
		goto ok
	}
	agH = nX
ol:
	if 0 < nX {
		goto om
	}
	agI = nX
on:
	if uint64(agG) < uint64(agF) {
		goto oo
	}
	Ae = agI
op:
	*(*int64)(unsafe.Add(a, uint32(l0)+408)) = Ae
	aXH = *(*int64)(unsafe.Add(a, uint32(l0)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+576)) = Ae + aXH
	aAP = m.G0
	jp = aAP - 16
	m.G0 = jp
	aAQ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KP = Fn918(m, aAQ, 1, jp+8)
	a = m.M
	b = m.StepsLeft
	if KP != 0 {
		goto oq
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = 0
	agJ = *(*int64)(unsafe.Add(a, uint32(jp)+8))
	agK = 1000000000
	agL = base.I64_div_u_s(agJ, agK)
	*(*int64)(unsafe.Add(a, uint32(dv))) = agL
	aXI = agJ - agL*agK
	*(*uint32)(unsafe.Add(a, uint32(dv)+8)) = uint32(aXI)
or:
	m.G0 = jp + 16
	aXJ = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXK = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = aXJ + aXK*1000000000
	rs = *(*int32)(unsafe.Add(a, uint32(j)+724))
	if rs == 0 {
		goto aY
	}
	aAS = *(*int32)(unsafe.Add(a, uint32(rs)+12))
	if aAS != 0 {
		goto kZ
	}
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	if rt == 0 {
		goto aY
	}
	jq = rt + 16
	jr = rt
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	ru = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	if base.B2i32(js == 0)&base.B2i32(uint32(ru) <= uint32(jq)) != 0 {
		goto aY
	}
	KQ = (0-jq)&7 + jq
	if uint32(ru) < uint32(KQ+4) {
		goto ot
	}
	jt = KQ
	rv = jr
	KR = ru
ou:
	KS = jt + (-4-jt)&7 + 4
	KT = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(KR) < uint32(KS+KT) {
		goto ov
	}
	rw = rv
	ju = KS
ow:
	aAU = *(*int32)(unsafe.Add(a, uint32(ju)))
	aAV = *(*int32)(unsafe.Add(a, uint32(aAU)))
	m.StepsLeft = b - 1
	m.T0[aAV].(func(*base.Module, int32, int32))(m, ju, j+392)
	a = m.M
	b = m.StepsLeft
	if rw != 0 {
		jq = KT + ju
		jr = rw
		goto os
	}
aY:
	dw = j + 760
	aAW = m.G0
	jv = aAW - 16
	m.G0 = jv
	aAX = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KV = Fn918(m, aAX, 1, jv+8)
	a = m.M
	b = m.StepsLeft
	if KV != 0 {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = 0
	agM = *(*int64)(unsafe.Add(a, uint32(jv)+8))
	agN = 1000000000
	agO = base.I64_div_u_s(agM, agN)
	*(*int64)(unsafe.Add(a, uint32(dw))) = agO
	aXL = agM - agO*agN
	*(*uint32)(unsafe.Add(a, uint32(dw)+8)) = uint32(aXL)
oy:
	m.G0 = jv + 16
	agP = 9223372036854775807
	aXM = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXN = *(*int64)(unsafe.Add(a, uint32(j)+760))
	agQ = aXM + aXN*1000000000
	agR = *(*int64)(unsafe.Add(a, uint32(l0)+264))
	nY = agQ - agR
	if uint64(agP) <= uint64(nY) {
		goto oz
	}
	agS = nY
oA:
	if 0 < nY {
		goto oB
	}
	agT = nY
oC:
	if uint64(agR) < uint64(agQ) {
		goto oD
	}
	Af = agT
oE:
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = Af
	aXO = *(*int64)(unsafe.Add(a, uint32(l0)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+600)) = Af + aXO
	aAZ = m.G0
	jw = aAZ - 16
	m.G0 = jw
	aA0 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	KW = Fn918(m, aA0, 1, jw+8)
	a = m.M
	b = m.StepsLeft
	if KW != 0 {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = 0
	agU = *(*int64)(unsafe.Add(a, uint32(jw)+8))
	agV = 1000000000
	agW = base.I64_div_u_s(agU, agV)
	*(*int64)(unsafe.Add(a, uint32(dw))) = agW
	aXP = agU - agW*agV
	*(*uint32)(unsafe.Add(a, uint32(dw)+8)) = uint32(aXP)
oG:
	m.G0 = jw + 16
	aXQ = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aXR = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+280)) = aXQ + aXR*1000000000
	J = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	r = J + 144
	rx = *(*int32)(unsafe.Add(a, uint32(J)+2388))
	if rx == 0 {
		goto aZ
	}
	aA2 = *(*int32)(unsafe.Add(a, uint32(J)+2384))
	aA3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA2+rx-1))))
	if aA3 != 0 {
		goto aZ
	}
	KX = rx
oH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA4 = *(*int32)(unsafe.Add(a, uint32(J)+2400))
	aA5 = *(*int32)(unsafe.Add(a, uint32(J)+2404))
	aA6 = *(*int32)(unsafe.Add(a, uint32(J)+2384))
	KY = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA6+KX-KY))))
	*(*uint8)(unsafe.Add(a, uint32(aA4+aA5))) = uint8(cA)
	aA7 = *(*int32)(unsafe.Add(a, uint32(J)+2404))
	*(*int32)(unsafe.Add(a, uint32(J)+2404)) = aA7 + KY
	aA8 = m.G0
	fw = aA8 - 16
	m.G0 = fw
	m.StepsLeft = b - 1
	aA9 = Fn914(m, 25349928, fw)
	a = m.M
	b = m.StepsLeft
	if uint32(cA) < 127 {
		goto oI
	}
	m.StepsLeft = b - 1
	Fn10874(m, cA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oJ:
	j = k
	goto aN
kB:
	cp = py + 16
	goto kC
a0:
	if uint32(hL) < uint32(hN+72) {
		goto oK
	}
	qA = hK
oL:
	if qA != 0 {
		hJ = cp + 72
		hK = qA
		goto kA
	}
	goto oJ
kF:
	eY = hM
oM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(cp+8+int32(uint32(eY)>>3))))
	if Hr != 0 {
		goto oN
	}
oO:
	if uint32(eY) < 480 {
		eY = eY + 32
		goto oM
	}
	goto a0
oP:
	avn = m.G0
	bR = avn - 1056
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 8572203
	qy = bR + 32
	m.StepsLeft = b - 1
	Fn3720(m, qy, 8452071, bR+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(bR))) = qy
	avo = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, avo, 8631474, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = qy
	base.Wasm_trap_unreachable()
	for {
	}
oQ:
	avl = m.G0
	bQ = avl - 1056
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 8572203
	qx = bQ + 32
	m.StepsLeft = b - 1
	Fn3720(m, qx, 8452071, bQ+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qx
	avm = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, avm, 8631474, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = qx
	base.Wasm_trap_unreachable()
	for {
	}
oR:
	avj = m.G0
	bP = avj - 1056
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 8572203
	qw = bP + 32
	m.StepsLeft = b - 1
	Fn3720(m, qw, 8452071, bP+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(bP))) = qw
	avk = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, avk, 8631474, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = qw
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	eO = hM
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(cp+8+int32(uint32(eO)>>3))))
	if Gw != 0 {
		goto oT
	}
oU:
	if uint32(eO) < 480 {
		eO = eO + 32
		goto oS
	}
	goto a0
kD:
	eB = hM
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EP = *(*int32)(unsafe.Add(a, uint32(cp+8+int32(uint32(eB)>>3))))
	if EP != 0 {
		goto oW
	}
oX:
	if uint32(eB) < 480 {
		eB = eB + 32
		goto oV
	}
	goto a0
oW:
	hP = EP
oY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EQ = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(EQ)
	V = (base.I32_ctz(hP)|eB)<<3 + hO
	pz = *(*int32)(unsafe.Add(a, uint32(V)))
	aqF = *(*int32)(unsafe.Add(a, uint32(pz)))
	ER = *(*int32)(unsafe.Add(a, uint32(aqF)))
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+8))
	if ES == EQ {
		eC = pz
		goto cW
	}
	aqG = *(*int32)(unsafe.Add(a, uint32(ES)+36))
	if aqG == 0 {
		eC = pz
		goto cW
	}
	ET = int32(*(*uint16)(unsafe.Add(a, uint32(q)+80)))
	if 256 <= uint32(ET) {
		goto oZ
	}
o0:
	aqI = *(*int32)(unsafe.Add(a, uint32(V&-1048576)))
	aqJ = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+81)) = uint8(aqJ)
	*(*uint8)(unsafe.Add(a, uint32(q)+80)) = uint8(base.B2i32(aqI != 0))
	aqK = *(*int32)(unsafe.Add(a, uint32(ER)+8))
	aqL = *(*int32)(unsafe.Add(a, uint32(aqK)+36))
	m.StepsLeft = b - 1
	m.T0[aqL].(func(*base.Module, int32, int32))(m, q, V)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(q)+80)) = uint16(ET)
	aqM = *(*int32)(unsafe.Add(a, uint32(V)))
	eC = aqM
cW:
	pA = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if pA&16 == 0 {
		goto cX
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if base.B2i32(hQ == 25516576)|base.B2i32(hQ == 25516600) != 0 {
		eF = eC
		cr = pA
		goto cY
	}
	EU = *(*int32)(unsafe.Add(a, uint32(hQ-12)))
	if EU == 0 {
		eF = eC
		cr = pA
		goto cY
	}
	bM = hQ
	EV = EU << 3
o1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int64)(unsafe.Add(a, uint32(bM)))
	if uint64(nO) < 18446743571198377984 {
		goto p
	}
	W = base.I32_wrap_i64(nO)
	EW = W & -1048576
	aqN = int32(*(*uint8)(unsafe.Add(a, uint32(EW)+8)))
	if aqN != 4 {
		goto p
	}
	EX = *(*int32)(unsafe.Add(a, uint32(W)))
	if EX&1 != 0 {
		goto o2
	}
	z5 = nO & -4294967296
	if z5 != -502511173632 {
		goto o3
	}
	m.StepsLeft = b - 1
	aqW = Fn3791(m, q, W)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(aqW) | -502511173632
p:
	Fi = 8
	Fj = EV - Fi
	if Fj != 0 {
		bM = bM + Fi
		EV = Fj
		goto o1
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(V)))
	arp = *(*int32)(unsafe.Add(a, uint32(Fk)+4))
	eF = Fk
	cr = arp
cY:
	Fl = 48
	if cr&Fl == Fl {
		goto o4
	}
	Fm = 1023
	Fn = int32(uint32(cr)>>11) & Fm
	if Fn != Fm {
		pF = cr
		cs = Fn
		goto cZ
	}
	ars = *(*int32)(unsafe.Add(a, uint32(eF)))
	art = *(*int32)(unsafe.Add(a, uint32(ars)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(art+5))))
	hU = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	if hU == 0 {
		pE = hT
		goto c0
	}
	Fo = cr&15 - 1
	aru = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if aru&8 != 0 {
		goto o5
	}
	arw = *(*int32)(unsafe.Add(a, uint32(hU+Fo<<2)+44))
	Fp = arw
o6:
	Fq = int32(uint32(Fp) >> 8)
	if Fq == 16777215 {
		pE = hT
		goto c0
	}
	Fr = Fq + 1
	if uint32(hT) < uint32(Fr) {
		goto o7
	}
	Fs = hT
o8:
	pE = Fs
c0:
	arx = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	pF = arx
	cs = pE
cZ:
	eG = int32(uint32(pF)>>6) & 31
	pG = 0
	if base.B2i32(eG == pG)|base.B2i32(cs == pG) == pG {
		goto o9
	}
pa:
	if uint32(cs) <= uint32(eG) {
		goto cX
	}
	FT = 3
	asa = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bO = asa
	FU = cs<<(uint(FT)%32) - eG<<(uint(FT)%32)
pb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(bO)))
	if uint64(nQ) < 18446743571198377984 {
		goto q
	}
	Y = base.I32_wrap_i64(nQ)
	FV = Y & -1048576
	asb = int32(*(*uint8)(unsafe.Add(a, uint32(FV)+8)))
	if asb != 4 {
		goto q
	}
	FW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if FW&1 != 0 {
		goto pc
	}
	z7 = nQ & -4294967296
	if z7 != -502511173632 {
		goto pd
	}
	m.StepsLeft = b - 1
	ask = Fn3791(m, q, Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bO))) = base.I64_extend_i32_u(ask) | -502511173632
q:
	Gh = 8
	Gi = FU - Gh
	if Gi != 0 {
		bO = bO + Gh
		FU = Gi
		goto pb
	}
cX:
	Gj = 1
	Gk = (hP - Gj) & hP
	asN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	if asN != Gj {
		goto a1
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	asO = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[90])))
	if asO == V {
		goto a1
	}
	hZ = V & -4096
	Gl = *(*int32)(unsafe.Add(a, uint32(hZ)+16))
	if Gl == 25952916 {
		goto pe
	}
	Gu = Gl
pf:
	Gv = Gu + int32(uint32(V)>>6)&60
	atd = *(*int32)(unsafe.Add(a, uint32(Gv)+8))
	*(*int32)(unsafe.Add(a, uint32(Gv)+8)) = int32(int64(atd) | int64(int32(1)<<(uint(int32(uint32(V)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[90]))) = V
a1:
	if Gk != 0 {
		hP = Gk
		goto oY
	}
	goto oX
oZ:
	aqH = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+81)) = uint8(aqH)
	goto o0
o2:
	aqO = 0
	EY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(EY&-8) | nO&-4294967296
	aqP = *(*int32)(unsafe.Add(a, uint32(EY&-1048576)))
	if aqP == aqO {
		goto p
	}
	aqQ = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(aqQ)
	goto p
pg:
	aqX = *(*int32)(unsafe.Add(a, uint32(W-8)))
	eD = aqX & -4
	E0 = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	*(*int32)(unsafe.Add(a, uint32(eD)+20)) = (E0+1)&16777215 | E0&-16777216
	hR = *(*int32)(unsafe.Add(a, uint32(eD)))
	aqY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+82)))
	if aqY != 0 {
		goto a2
	}
	aqZ = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+1309)))
	if aqZ != 1 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aq0 = *(*int32)(unsafe.Add(a, uint32(c2)+152))
	aq1 = int32(*(*uint8)(unsafe.Add(a, uint32(EW)+9)))
	if uint32(W&1048575|aq1<<20) <= uint32(aq0) {
		goto a2
	}
	aq2 = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if aq2&-536870912 == 1073741824 {
		goto ph
	}
	aG = hR + 1568
pi:
	pB = *(*int32)(unsafe.Add(a, uint32(c2)))
	E1 = pB + 24
	aq3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if uint32(E1) <= uint32(aq3) {
		goto pj
	}
	aq6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq7 = *(*int32)(unsafe.Add(a, uint32(aq6)+68))
	E5 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aq7)+80))
	m.StepsLeft = b - 1
	aq8 = Fn3680(m, c3)
	a = m.M
	b = m.StepsLeft
	if aq8 != 99 {
		eE = E5
		goto a3
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c3)))
	E6 = pC + 8
	E7 = pC + 24
	aq9 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if uint32(aq9) < uint32(E7) {
		eE = E5
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = E7
	*(*int32)(unsafe.Add(a, uint32(pC))) = 1 | aG
	ara = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	E8 = ara + 1
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = E8
	if E8 != 200 {
		eE = E6
		goto a3
	}
	arb = *(*int32)(unsafe.Add(a, uint32(c3)+156))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = arb
	*(*int32)(unsafe.Add(a, uint32(c3)+156)) = aG
	eE = E6
a3:
	if eE != 0 {
		af = eE
		goto W
	}
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(hR)+560))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	E9 = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+2)))
	if uint32(hS) < uint32(E9) {
		goto pk
	}
	if hS == 0 {
		goto pl
	}
	Fa = cq + E9
	ard = int32(*(*uint16)(unsafe.Add(a, uint32(Fa))))
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(ard)
	are = int32(*(*uint16)(unsafe.Add(a, uint32(Fa)+2)))
	*(*uint16)(unsafe.Add(a, uint32(cq)+2)) = uint16(are)
pm:
	Fb = cq + hS
	if Fb != 0 {
		af = Fb
		goto W
	}
pl:
	Fc = 0
	m.StepsLeft = b - 1
	Fd = Fn3394(m, hR+208, 42, Fc)
	a = m.M
	b = m.StepsLeft
	if Fd == Fc {
		goto oP
	}
	af = Fd
W:
	arf = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if arf != 0 {
		goto pn
	}
po:
	aW0 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = aW0
	aW1 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(af))) = aW1
	Fe = 16
	arh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(arh) < 3 {
		pD = Fe
		goto c1
	}
	Ff = af + 8
	ari = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fg = ari << 2
	m.StepsLeft = b - 1
	arj = Fn3700(m, Ff, af, Fg)
	a = m.M
	b = m.StepsLeft
	if arj == 0 {
		pD = Fe
		goto c1
	}
	ark = *(*int32)(unsafe.Add(a, uint32(W)+8))
	arl = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(ark))) = arl
	pD = Fg + 16
c1:
	arm = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = arm + pD
	arn = *(*int32)(unsafe.Add(a, uint32(q)+36))
	Fh = 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = arn + Fh
	aro = af | Fh
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(aro))
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(af) | -493921239040
	goto p
o3:
	if z5 == -489626271744 {
		m.StepsLeft = b - 1
		aqV = Fn3786(m, q, W)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(aqV) | -489626271744
		goto p
	}
	if z5 != -498216206336 {
		goto pg
	}
	aqR = *(*int32)(unsafe.Add(a, uint32(EX)))
	aqS = *(*int32)(unsafe.Add(a, uint32(aqR)))
	if aqS == 25377512 {
		goto pp
	}
	m.StepsLeft = b - 1
	aqU = Fn3784(m, q, W)
	a = m.M
	b = m.StepsLeft
	EZ = aqU
pq:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(EZ) | -498216206336
	goto p
pp:
	m.StepsLeft = b - 1
	aqT = Fn3783(m, q, W)
	a = m.M
	b = m.StepsLeft
	EZ = aqT
	goto pq
ph:
	aG = eD
	goto pi
pj:
	*(*int32)(unsafe.Add(a, uint32(c2))) = E1
	E2 = 1
	*(*int32)(unsafe.Add(a, uint32(pB))) = aG | E2
	aq4 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	E3 = aq4 + E2
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = E3
	E4 = pB + 8
	if E3 != 200 {
		af = E4
		goto W
	}
	aq5 = *(*int32)(unsafe.Add(a, uint32(c2)+156))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aq5
	*(*int32)(unsafe.Add(a, uint32(c2)+156)) = aG
	af = E4
	goto W
pk:
	arc = hS + 16
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(arc)
	goto pm
pn:
	arg = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(arg)
	goto po
o4:
	arq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	arr = *(*int32)(unsafe.Add(a, uint32(arq-12)))
	pF = cr
	cs = arr
	goto cZ
o5:
	arv = int32(*(*uint16)(unsafe.Add(a, uint32(hU+Fo<<1)+36)))
	Fp = arv
	goto o6
o7:
	Fs = Fr
	goto o8
o9:
	if uint32(cs) < uint32(eG) {
		goto pr
	}
	Ft = eG
ps:
	bN = V + 16
	Fu = Ft << 3
pt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int64)(unsafe.Add(a, uint32(bN)))
	if uint64(nP) < 18446743571198377984 {
		goto r
	}
	X = base.I32_wrap_i64(nP)
	Fv = X & -1048576
	ary = int32(*(*uint8)(unsafe.Add(a, uint32(Fv)+8)))
	if ary != 4 {
		goto r
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if Fw&1 != 0 {
		goto pu
	}
	z6 = nP & -4294967296
	if z6 != -502511173632 {
		goto pv
	}
	m.StepsLeft = b - 1
	arH = Fn3791(m, q, X)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(arH) | -502511173632
r:
	FR = 8
	FS = Fu - FR
	if FS != 0 {
		bN = bN + FR
		Fu = FS
		goto pt
	}
	goto pa
pr:
	Ft = cs
	goto ps
pu:
	arz = 0
	Fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(Fx&-8) | nP&-4294967296
	arA = *(*int32)(unsafe.Add(a, uint32(Fx&-1048576)))
	if arA == arz {
		goto r
	}
	arB = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(arB)
	goto r
pw:
	arI = *(*int32)(unsafe.Add(a, uint32(X-8)))
	eH = arI & -4
	Fz = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	*(*int32)(unsafe.Add(a, uint32(eH)+20)) = (Fz+1)&16777215 | Fz&-16777216
	hV = *(*int32)(unsafe.Add(a, uint32(eH)))
	arJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+82)))
	if arJ != 0 {
		goto a4
	}
	arK = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+1309)))
	if arK != 1 {
		goto a4
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	arL = *(*int32)(unsafe.Add(a, uint32(c4)+152))
	arM = int32(*(*uint8)(unsafe.Add(a, uint32(Fv)+9)))
	if uint32(X&1048575|arM<<20) <= uint32(arL) {
		goto a4
	}
	arN = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if arN&-536870912 == 1073741824 {
		goto px
	}
	aH = hV + 1568
py:
	pH = *(*int32)(unsafe.Add(a, uint32(c4)))
	FA = pH + 24
	arO = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if uint32(FA) <= uint32(arO) {
		goto pz
	}
	arR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	arS = *(*int32)(unsafe.Add(a, uint32(arR)+68))
	FE = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(arS)+80))
	m.StepsLeft = b - 1
	arT = Fn3680(m, c5)
	a = m.M
	b = m.StepsLeft
	if arT != 99 {
		eI = FE
		goto a5
	}
	pI = *(*int32)(unsafe.Add(a, uint32(c5)))
	FF = pI + 8
	FG = pI + 24
	arU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if uint32(arU) < uint32(FG) {
		eI = FE
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = FG
	*(*int32)(unsafe.Add(a, uint32(pI))) = 1 | aH
	arV = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	FH = arV + 1
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = FH
	if FH != 200 {
		eI = FF
		goto a5
	}
	arW = *(*int32)(unsafe.Add(a, uint32(c5)+156))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = arW
	*(*int32)(unsafe.Add(a, uint32(c5)+156)) = aH
	eI = FF
a5:
	if eI != 0 {
		ag = eI
		goto X
	}
a4:
	ct = *(*int32)(unsafe.Add(a, uint32(hV)+560))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	FI = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+2)))
	if uint32(hW) < uint32(FI) {
		goto pA
	}
	if hW == 0 {
		goto pB
	}
	FJ = ct + FI
	arY = int32(*(*uint16)(unsafe.Add(a, uint32(FJ))))
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(arY)
	arZ = int32(*(*uint16)(unsafe.Add(a, uint32(FJ)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ct)+2)) = uint16(arZ)
pC:
	FK = ct + hW
	if FK != 0 {
		ag = FK
		goto X
	}
pB:
	FL = 0
	m.StepsLeft = b - 1
	FM = Fn3394(m, hV+208, 42, FL)
	a = m.M
	b = m.StepsLeft
	if FM == FL {
		goto oQ
	}
	ag = FM
X:
	ar0 = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if ar0 != 0 {
		goto pD
	}
pE:
	aW2 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aW2
	aW3 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = aW3
	FN = 16
	ar2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(ar2) < 3 {
		pJ = FN
		goto c2
	}
	FO = ag + 8
	ar3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	FP = ar3 << 2
	m.StepsLeft = b - 1
	ar4 = Fn3700(m, FO, ag, FP)
	a = m.M
	b = m.StepsLeft
	if ar4 == 0 {
		pJ = FN
		goto c2
	}
	ar5 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ar6 = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(ar5))) = ar6
	pJ = FP + 16
c2:
	ar7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = ar7 + pJ
	ar8 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	FQ = 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = ar8 + FQ
	ar9 = ag | FQ
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X))), uint32(ar9))
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(ag) | -493921239040
	goto r
pv:
	if z6 == -489626271744 {
		m.StepsLeft = b - 1
		arG = Fn3786(m, q, X)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(arG) | -489626271744
		goto r
	}
	if z6 != -498216206336 {
		goto pw
	}
	arC = *(*int32)(unsafe.Add(a, uint32(Fw)))
	arD = *(*int32)(unsafe.Add(a, uint32(arC)))
	if arD == 25377512 {
		goto pF
	}
	m.StepsLeft = b - 1
	arF = Fn3784(m, q, X)
	a = m.M
	b = m.StepsLeft
	Fy = arF
pG:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(Fy) | -498216206336
	goto r
pF:
	m.StepsLeft = b - 1
	arE = Fn3783(m, q, X)
	a = m.M
	b = m.StepsLeft
	Fy = arE
	goto pG
px:
	aH = eH
	goto py
pz:
	*(*int32)(unsafe.Add(a, uint32(c4))) = FA
	FB = 1
	*(*int32)(unsafe.Add(a, uint32(pH))) = aH | FB
	arP = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	FC = arP + FB
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = FC
	FD = pH + 8
	if FC != 200 {
		ag = FD
		goto X
	}
	arQ = *(*int32)(unsafe.Add(a, uint32(c4)+156))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = arQ
	*(*int32)(unsafe.Add(a, uint32(c4)+156)) = aH
	ag = FD
	goto X
pA:
	arX = hW + 16
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(arX)
	goto pC
pD:
	ar1 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(ar1)
	goto pE
pc:
	asc = 0
	FX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	*(*int64)(unsafe.Add(a, uint32(bO))) = base.I64_extend_i32_u(FX&-8) | nQ&-4294967296
	asd = *(*int32)(unsafe.Add(a, uint32(FX&-1048576)))
	if asd == asc {
		goto q
	}
	ase = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(ase)
	goto q
pH:
	asl = *(*int32)(unsafe.Add(a, uint32(Y-8)))
	eJ = asl & -4
	FZ = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	*(*int32)(unsafe.Add(a, uint32(eJ)+20)) = (FZ+1)&16777215 | FZ&-16777216
	hX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	asm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+82)))
	if asm != 0 {
		goto a6
	}
	asn = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+1309)))
	if asn != 1 {
		goto a6
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aso = *(*int32)(unsafe.Add(a, uint32(c6)+152))
	asp = int32(*(*uint8)(unsafe.Add(a, uint32(FV)+9)))
	if uint32(Y&1048575|asp<<20) <= uint32(aso) {
		goto a6
	}
	asq = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if asq&-536870912 == 1073741824 {
		goto pI
	}
	aI = hX + 1568
pJ:
	pK = *(*int32)(unsafe.Add(a, uint32(c6)))
	F0 = pK + 24
	asr = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if uint32(F0) <= uint32(asr) {
		goto pK
	}
	asu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+68))
	F4 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(asv)+80))
	m.StepsLeft = b - 1
	asw = Fn3680(m, c7)
	a = m.M
	b = m.StepsLeft
	if asw != 99 {
		eK = F4
		goto a7
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c7)))
	F5 = pL + 8
	F6 = pL + 24
	asx = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if uint32(asx) < uint32(F6) {
		eK = F4
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = F6
	*(*int32)(unsafe.Add(a, uint32(pL))) = 1 | aI
	asy = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	F7 = asy + 1
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = F7
	if F7 != 200 {
		eK = F5
		goto a7
	}
	asz = *(*int32)(unsafe.Add(a, uint32(c7)+156))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = asz
	*(*int32)(unsafe.Add(a, uint32(c7)+156)) = aI
	eK = F5
a7:
	if eK != 0 {
		ah = eK
		goto Y
	}
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(hX)+560))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+2)))
	if uint32(hY) < uint32(F8) {
		goto pL
	}
	if hY == 0 {
		goto pM
	}
	F9 = cu + F8
	asB = int32(*(*uint16)(unsafe.Add(a, uint32(F9))))
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(asB)
	asC = int32(*(*uint16)(unsafe.Add(a, uint32(F9)+2)))
	*(*uint16)(unsafe.Add(a, uint32(cu)+2)) = uint16(asC)
pN:
	Ga = cu + hY
	if Ga != 0 {
		ah = Ga
		goto Y
	}
pM:
	Gb = 0
	m.StepsLeft = b - 1
	Gc = Fn3394(m, hX+208, 42, Gb)
	a = m.M
	b = m.StepsLeft
	if Gc == Gb {
		goto oR
	}
	ah = Gc
Y:
	asD = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if asD != 0 {
		goto pO
	}
pP:
	aW4 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aW4
	aW5 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = aW5
	Gd = 16
	asF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(asF) < 3 {
		pM = Gd
		goto c3
	}
	Ge = ah + 8
	asG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Gf = asG << 2
	m.StepsLeft = b - 1
	asH = Fn3700(m, Ge, ah, Gf)
	a = m.M
	b = m.StepsLeft
	if asH == 0 {
		pM = Gd
		goto c3
	}
	asI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	asJ = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(asI))) = asJ
	pM = Gf + 16
c3:
	asK = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = asK + pM
	asL = *(*int32)(unsafe.Add(a, uint32(q)+36))
	Gg = 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = asL + Gg
	asM = ah | Gg
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y))), uint32(asM))
	*(*int64)(unsafe.Add(a, uint32(bO))) = base.I64_extend_i32_u(ah) | -493921239040
	goto q
pd:
	if z7 == -489626271744 {
		m.StepsLeft = b - 1
		asj = Fn3786(m, q, Y)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(bO))) = base.I64_extend_i32_u(asj) | -489626271744
		goto q
	}
	if z7 != -498216206336 {
		goto pH
	}
	asf = *(*int32)(unsafe.Add(a, uint32(FW)))
	asg = *(*int32)(unsafe.Add(a, uint32(asf)))
	if asg == 25377512 {
		goto pQ
	}
	m.StepsLeft = b - 1
	asi = Fn3784(m, q, Y)
	a = m.M
	b = m.StepsLeft
	FY = asi
pR:
	*(*int64)(unsafe.Add(a, uint32(bO))) = base.I64_extend_i32_u(FY) | -498216206336
	goto q
pQ:
	m.StepsLeft = b - 1
	ash = Fn3783(m, q, Y)
	a = m.M
	b = m.StepsLeft
	FY = ash
	goto pR
pI:
	aI = eJ
	goto pJ
pK:
	*(*int32)(unsafe.Add(a, uint32(c6))) = F0
	F1 = 1
	*(*int32)(unsafe.Add(a, uint32(pK))) = aI | F1
	ass = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	F2 = ass + F1
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = F2
	F3 = pK + 8
	if F2 != 200 {
		ah = F3
		goto Y
	}
	ast = *(*int32)(unsafe.Add(a, uint32(c6)+156))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ast
	*(*int32)(unsafe.Add(a, uint32(c6)+156)) = aI
	ah = F3
	goto Y
pL:
	asA = hY + 16
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(asA)
	goto pN
pO:
	asE = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(asE)
	goto pP
pe:
	asP = *(*int32)(unsafe.Add(a, uint32(hZ&-1048576)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(asP)))
	asQ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[91])))
	if asQ == 0 {
		goto pS
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[92])))
	asR = *(*int32)(unsafe.Add(a, uint32(h0)+32))
	if uint32(asR) <= 71 {
		goto pT
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	if h1 == 0 {
		goto c4
	}
	pN = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	pO = (0-pN)&7 + pN
	pP = pO + 72
	asT = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	if base.B2i32(uint32(asT) < uint32(pP))|base.B2i32(uint32(pP) < uint32(pN)) != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = pP
	if pO != 0 {
		eN = pO
		goto pU
	}
c4:
	m.StepsLeft = b - 1
	asU = Fn2611(m, h0, 72)
	a = m.M
	b = m.StepsLeft
	pQ = asU
pV:
	if pQ == 0 {
		goto pW
	}
	eN = pQ
pU:
	*(*int32)(unsafe.Add(a, uint32(eN))) = hZ
	base.MemoryFill(m, eN+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(hZ)+16)) = eN
	h2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[92])))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	if h3 != 0 {
		goto pX
	}
pY:
	asW = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	if asW == 0 {
		goto Z
	}
	asX = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = asX
c5:
	Gm = 0
	if h4 != 0 {
		goto pZ
	}
	Gq = Gm
p0:
	asZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[93])))
	if uint32(Gq) < uint32(asZ) {
		goto Z
	}
	as0 = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[94]))))
	if as0 == 0 {
		goto p1
	}
p2:
	bl = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[77])))
	Gs = *(*int32)(unsafe.Add(a, uint32(bl)+144))
	as3 = *(*int32)(unsafe.Add(a, uint32(Gs)))
	as4 = *(*int32)(unsafe.Add(a, uint32(as3)+968))
	if as4 == 3 {
		goto Z
	}
	as5 = *(*int32)(unsafe.Add(a, uint32(bl)+204))
	if as5 != 99 {
		goto Z
	}
	as6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl)+208)) = as6
	as7 = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	pS = as7 - 1
	Gt = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if uint32(Gt) <= uint32(pS) {
		goto p3
	}
	as8 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	as9 = *(*int32)(unsafe.Add(a, uint32(as8+pS<<2)))
	*(*int32)(unsafe.Add(a, uint32(bl)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bl))) = as9 - -1048576
	ata = *(*int32)(unsafe.Add(a, uint32(Gs)))
	pT = *(*int32)(unsafe.Add(a, uint32(ata)+68))
	atb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(pT)+1260)), base.Ui32(int32(1))))
	atc = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(pT)+1276)), uint32(atc))
	m.StepsLeft = b - 1
	Fn7353(m, pT)
	a = m.M
	b = m.StepsLeft
Z:
	pU = eN
p4:
	if pU == 0 {
		goto a1
	}
	Gu = pU
	goto pf
pS:
	pU = 0
	goto p4
p3:
	m.StepsLeft = b - 1
	Fn10874(m, pS, Gt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pW:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pT:
	m.StepsLeft = b - 1
	asS = Fn2612(m, h0, 72)
	a = m.M
	b = m.StepsLeft
	pQ = asS
	goto pV
pX:
	pR = *(*int32)(unsafe.Add(a, uint32(h2)))
	if pR != h3 {
		h4 = pR
		goto c5
	}
	asV = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if asV != h3+16 {
		h4 = pR
		goto c5
	}
	goto pY
pZ:
	h5 = h4
	Gn = Gm
p5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asY = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Go = asY + (Gn - h5) - 16
	Gp = *(*int32)(unsafe.Add(a, uint32(h5)))
	if Gp != 0 {
		h5 = Gp
		Gn = Go
		goto p5
	}
	Gq = Go
	goto p0
p1:
	Gr = 1
	*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[94]))) = uint8(Gr)
	as1 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[95])))
	as2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(as1)+2284)), base.Ui32(Gr)))
	goto p2
oT:
	h6 = Gw
p6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ate = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(ate)
	z = (base.I32_ctz(h6)|eO)<<3 + hO
	pV = *(*int32)(unsafe.Add(a, uint32(z)))
	if pV&32 != 0 {
		goto p7
	}
	if pV&16 != 0 {
		goto d
	}
	atQ = *(*int32)(unsafe.Add(a, uint32(q)))
	atR = *(*int32)(unsafe.Add(a, uint32(atQ)+24))
	m.StepsLeft = b - 1
	atS = m.T0[atR].(func(*base.Module, int32, int32, int32) int32)(m, q, z+8, 8524488)
	a = m.M
	b = m.StepsLeft
	GN = 8524476
p8:
	atT = *(*int32)(unsafe.Add(a, uint32(q)))
	atU = *(*int32)(unsafe.Add(a, uint32(atT)+24))
	m.StepsLeft = b - 1
	atV = m.T0[atU].(func(*base.Module, int32, int32, int32) int32)(m, q, z+12, GN)
	a = m.M
	b = m.StepsLeft
d:
	He = 1
	Hf = (h6 - He) & h6
	auS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	if auS != He {
		goto a8
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	auT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[90])))
	if auT == z {
		goto a8
	}
	iw = z & -4096
	Hg = *(*int32)(unsafe.Add(a, uint32(iw)+16))
	if Hg == 25952916 {
		goto p9
	}
	Hp = Hg
qa:
	Hq = Hp + int32(uint32(z)>>6)&60
	avi = *(*int32)(unsafe.Add(a, uint32(Hq)+8))
	*(*int32)(unsafe.Add(a, uint32(Hq)+8)) = int32(int64(avi) | int64(int32(1)<<(uint(int32(uint32(z)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[90]))) = z
a8:
	if Hf != 0 {
		h6 = Hf
		goto p6
	}
	goto oU
a9:
	atX = *(*int32)(unsafe.Add(a, uint32(z)))
	atY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	atZ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	at0 = 0
	p5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	GO = p5 & -8
	at1 = *(*int32)(unsafe.Add(a, uint32(GO)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = GO
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at1 + (atY - atZ)
	GP = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if atX&1024 == at0 {
		goto qb
	}
	if GP != 0 {
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(p5&-1048576)))
	if io == 0 {
		goto d
	}
	aus = *(*int32)(unsafe.Add(a, uint32(io)+240))
	if aus == z {
		goto d
	}
	ip = z & -4096
	G3 = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	if G3 == 25952916 {
		goto qc
	}
	Hc = G3
qd:
	Hd = Hc + int32(uint32(z)>>6)&60
	auR = *(*int32)(unsafe.Add(a, uint32(Hd)+8))
	*(*int32)(unsafe.Add(a, uint32(Hd)+8)) = int32(int64(auR) | int64(int32(1)<<(uint(int32(uint32(z)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(io)+240)) = z
	goto d
qe:
	m.StepsLeft = b - 1
	atW = Fn3786(m, q, aJ)
	a = m.M
	b = m.StepsLeft
	goto a9
p7:
	if pV&520 == 512 {
		GN = 8505363
		goto p8
	}
	aJ = z
qf:
	aE++
	if aE&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	if Gx&1 != 0 {
		goto qg
	}
	if Gx&32 == 0 {
		goto qh
	}
	Gy = 12
qi:
	ati = *(*int32)(unsafe.Add(a, uint32(Gy+aJ)))
	aJ = ati
	goto qf
c6:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aJ
	atp = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if atp != 0 {
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(GB)))
	if h7 == 0 {
		goto d
	}
	atq = *(*int32)(unsafe.Add(a, uint32(h7)+240))
	if atq == z {
		goto d
	}
	h8 = z & -4096
	GC = *(*int32)(unsafe.Add(a, uint32(h8)+16))
	if GC == 25952916 {
		goto qj
	}
	GL = GC
qk:
	GM = GL + int32(uint32(z)>>6)&60
	atP = *(*int32)(unsafe.Add(a, uint32(GM)+8))
	*(*int32)(unsafe.Add(a, uint32(GM)+8)) = int32(int64(atP) | int64(int32(1)<<(uint(int32(uint32(z)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(h7)+240)) = z
	goto d
qh:
	GA = aJ & -1048576
	ato = int32(*(*uint8)(unsafe.Add(a, uint32(GA)+8)))
	if ato == 4 {
		goto qe
	}
	GB = GA
	goto c6
ql:
	Gz = aJ & -1048576
	atj = int32(*(*uint8)(unsafe.Add(a, uint32(Gz)+8)))
	if atj != 4 {
		GB = Gz
		goto c6
	}
	atk = 0
	atl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	atm = *(*int32)(unsafe.Add(a, uint32(atl&-1048576)))
	if atm == atk {
		goto a9
	}
	atn = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(atn)
	goto a9
qg:
	atf = 0
	atg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	ath = int32(*(*uint8)(unsafe.Add(a, uint32(atg&-8))))
	if ath&32 == atf {
		goto ql
	}
	Gy = 8
	goto qi
qj:
	pW = h7 + 232
	atr = *(*int32)(unsafe.Add(a, uint32(h8&-1048576)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(atr)))
	ats = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[91])))
	if ats == 0 {
		goto qm
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(pW)))
	att = *(*int32)(unsafe.Add(a, uint32(h9)+32))
	if uint32(att) <= 71 {
		goto qn
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if ia == 0 {
		goto c7
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	pY = (0-pX)&7 + pX
	pZ = pY + 72
	atv = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	if base.B2i32(uint32(atv) < uint32(pZ))|base.B2i32(uint32(pZ) < uint32(pX)) != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = pZ
	if pY != 0 {
		eQ = pY
		goto qo
	}
c7:
	m.StepsLeft = b - 1
	atw = Fn2611(m, h9, 72)
	a = m.M
	b = m.StepsLeft
	p0 = atw
qp:
	if p0 == 0 {
		goto qq
	}
	eQ = p0
qo:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = h8
	base.MemoryFill(m, eQ+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(h8)+16)) = eQ
	ib = *(*int32)(unsafe.Add(a, uint32(pW)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic != 0 {
		goto qr
	}
qs:
	aty = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	if aty == 0 {
		goto aa
	}
	atz = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = atz
c8:
	GD = 0
	if id != 0 {
		goto qt
	}
	GH = GD
qu:
	atB = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	if uint32(GH) < uint32(atB) {
		goto aa
	}
	atC = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[94]))))
	if atC == 0 {
		goto qv
	}
qw:
	bm = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[77])))
	GJ = *(*int32)(unsafe.Add(a, uint32(bm)+144))
	atF = *(*int32)(unsafe.Add(a, uint32(GJ)))
	atG = *(*int32)(unsafe.Add(a, uint32(atF)+968))
	if atG == 3 {
		goto aa
	}
	atH = *(*int32)(unsafe.Add(a, uint32(bm)+204))
	if atH != 99 {
		goto aa
	}
	atI = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm)+208)) = atI
	atJ = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	p2 = atJ - 1
	GK = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if uint32(GK) <= uint32(p2) {
		goto qx
	}
	atK = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	atL = *(*int32)(unsafe.Add(a, uint32(atK+p2<<2)))
	*(*int32)(unsafe.Add(a, uint32(bm)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bm))) = atL - -1048576
	atM = *(*int32)(unsafe.Add(a, uint32(GJ)))
	p3 = *(*int32)(unsafe.Add(a, uint32(atM)+68))
	atN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p3)+1260)), base.Ui32(int32(1))))
	atO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p3)+1276)), uint32(atO))
	m.StepsLeft = b - 1
	Fn7353(m, p3)
	a = m.M
	b = m.StepsLeft
aa:
	p4 = eQ
qy:
	if p4 == 0 {
		goto d
	}
	GL = p4
	goto qk
qm:
	p4 = 0
	goto qy
qx:
	m.StepsLeft = b - 1
	Fn10874(m, p2, GK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qq:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qn:
	m.StepsLeft = b - 1
	atu = Fn2612(m, h9, 72)
	a = m.M
	b = m.StepsLeft
	p0 = atu
	goto qp
qr:
	p1 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if p1 != ic {
		id = p1
		goto c8
	}
	atx = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	if atx != ic+16 {
		id = p1
		goto c8
	}
	goto qs
qt:
	ie = id
	GE = GD
qz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atA = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	GF = atA + (GE - ie) - 16
	GG = *(*int32)(unsafe.Add(a, uint32(ie)))
	if GG != 0 {
		ie = GG
		GE = GF
		goto qz
	}
	GH = GF
	goto qu
qv:
	GI = 1
	*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[94]))) = uint8(GI)
	atD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[95])))
	atE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(atD)+2284)), base.Ui32(GI)))
	goto qw
qb:
	if GP != 0 {
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(p5&-1048576)))
	if ig == 0 {
		goto d
	}
	at2 = *(*int32)(unsafe.Add(a, uint32(ig)+240))
	if at2 == z {
		goto d
	}
	ih = z & -4096
	GQ = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	if GQ == 25952916 {
		goto qA
	}
	GZ = GQ
qB:
	G2 = GZ + int32(uint32(z)>>6)&60
	aur = *(*int32)(unsafe.Add(a, uint32(G2)+8))
	*(*int32)(unsafe.Add(a, uint32(G2)+8)) = int32(int64(aur) | int64(int32(1)<<(uint(int32(uint32(z)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(ig)+240)) = z
	goto d
qA:
	p6 = ig + 232
	at3 = *(*int32)(unsafe.Add(a, uint32(ih&-1048576)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(at3)))
	at4 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[91])))
	if at4 == 0 {
		goto qC
	}
	ii = *(*int32)(unsafe.Add(a, uint32(p6)))
	at5 = *(*int32)(unsafe.Add(a, uint32(ii)+32))
	if uint32(at5) <= 71 {
		goto qD
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if ij == 0 {
		goto c9
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	p8 = (0-p7)&7 + p7
	p9 = p8 + 72
	at7 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	if base.B2i32(uint32(at7) < uint32(p9))|base.B2i32(uint32(p9) < uint32(p7)) != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = p9
	if p8 != 0 {
		eS = p8
		goto qE
	}
c9:
	m.StepsLeft = b - 1
	at8 = Fn2611(m, ii, 72)
	a = m.M
	b = m.StepsLeft
	qa = at8
qF:
	if qa == 0 {
		goto qG
	}
	eS = qa
qE:
	*(*int32)(unsafe.Add(a, uint32(eS))) = ih
	base.MemoryFill(m, eS+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ih)+16)) = eS
	ik = *(*int32)(unsafe.Add(a, uint32(p6)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if il != 0 {
		goto qH
	}
qI:
	aua = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	if aua == 0 {
		goto ab
	}
	aub = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = aub
da:
	GR = 0
	if im != 0 {
		goto qJ
	}
	GV = GR
qK:
	aud = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	if uint32(GV) < uint32(aud) {
		goto ab
	}
	aue = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[94]))))
	if aue == 0 {
		goto qL
	}
qM:
	bn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[77])))
	GX = *(*int32)(unsafe.Add(a, uint32(bn)+144))
	auh = *(*int32)(unsafe.Add(a, uint32(GX)))
	aui = *(*int32)(unsafe.Add(a, uint32(auh)+968))
	if aui == 3 {
		goto ab
	}
	auj = *(*int32)(unsafe.Add(a, uint32(bn)+204))
	if auj != 99 {
		goto ab
	}
	auk = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn)+208)) = auk
	aul = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	qc = aul - 1
	GY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if uint32(GY) <= uint32(qc) {
		goto qN
	}
	aum = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aun = *(*int32)(unsafe.Add(a, uint32(aum+qc<<2)))
	*(*int32)(unsafe.Add(a, uint32(bn)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bn))) = aun - -1048576
	auo = *(*int32)(unsafe.Add(a, uint32(GX)))
	qd = *(*int32)(unsafe.Add(a, uint32(auo)+68))
	aup = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(qd)+1260)), base.Ui32(int32(1))))
	auq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(qd)+1276)), uint32(auq))
	m.StepsLeft = b - 1
	Fn7353(m, qd)
	a = m.M
	b = m.StepsLeft
ab:
	qe = eS
qO:
	if qe == 0 {
		goto d
	}
	GZ = qe
	goto qB
qC:
	qe = 0
	goto qO
qN:
	m.StepsLeft = b - 1
	Fn10874(m, qc, GY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qG:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qD:
	m.StepsLeft = b - 1
	at6 = Fn2612(m, ii, 72)
	a = m.M
	b = m.StepsLeft
	qa = at6
	goto qF
qH:
	qb = *(*int32)(unsafe.Add(a, uint32(ik)))
	if qb != il {
		im = qb
		goto da
	}
	at9 = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if at9 != il+16 {
		im = qb
		goto da
	}
	goto qI
qJ:
	in = im
	GS = GR
qP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	auc = *(*int32)(unsafe.Add(a, uint32(in)+4))
	GT = auc + (GS - in) - 16
	GU = *(*int32)(unsafe.Add(a, uint32(in)))
	if GU != 0 {
		in = GU
		GS = GT
		goto qP
	}
	GV = GT
	goto qK
qL:
	GW = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[94]))) = uint8(GW)
	auf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[95])))
	aug = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(auf)+2284)), base.Ui32(GW)))
	goto qM
qc:
	qf = io + 232
	aut = *(*int32)(unsafe.Add(a, uint32(ip&-1048576)+32))
	eT = *(*int32)(unsafe.Add(a, uint32(aut)))
	auu = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[91])))
	if auu == 0 {
		goto qQ
	}
	iq = *(*int32)(unsafe.Add(a, uint32(qf)))
	auv = *(*int32)(unsafe.Add(a, uint32(iq)+32))
	if uint32(auv) <= 71 {
		goto qR
	}
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	if ir == 0 {
		goto db
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	qh = (0-qg)&7 + qg
	qi = qh + 72
	aux = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	if base.B2i32(uint32(aux) < uint32(qi))|base.B2i32(uint32(qi) < uint32(qg)) != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = qi
	if qh != 0 {
		eU = qh
		goto qS
	}
db:
	m.StepsLeft = b - 1
	auy = Fn2611(m, iq, 72)
	a = m.M
	b = m.StepsLeft
	qj = auy
qT:
	if qj == 0 {
		goto qU
	}
	eU = qj
qS:
	*(*int32)(unsafe.Add(a, uint32(eU))) = ip
	base.MemoryFill(m, eU+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ip)+16)) = eU
	is = *(*int32)(unsafe.Add(a, uint32(qf)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+4))
	if it != 0 {
		goto qV
	}
qW:
	auA = *(*int32)(unsafe.Add(a, uint32(is)+12))
	if auA == 0 {
		goto ac
	}
	auB = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = auB
dc:
	G4 = 0
	if iu != 0 {
		goto qX
	}
	G8 = G4
qY:
	auD = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	if uint32(G8) < uint32(auD) {
		goto ac
	}
	auE = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[94]))))
	if auE == 0 {
		goto qZ
	}
q0:
	bo = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[77])))
	Ha = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	auH = *(*int32)(unsafe.Add(a, uint32(Ha)))
	auI = *(*int32)(unsafe.Add(a, uint32(auH)+968))
	if auI == 3 {
		goto ac
	}
	auJ = *(*int32)(unsafe.Add(a, uint32(bo)+204))
	if auJ != 99 {
		goto ac
	}
	auK = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo)+208)) = auK
	auL = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	ql = auL - 1
	Hb = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if uint32(Hb) <= uint32(ql) {
		goto q1
	}
	auM = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	auN = *(*int32)(unsafe.Add(a, uint32(auM+ql<<2)))
	*(*int32)(unsafe.Add(a, uint32(bo)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bo))) = auN - -1048576
	auO = *(*int32)(unsafe.Add(a, uint32(Ha)))
	qm = *(*int32)(unsafe.Add(a, uint32(auO)+68))
	auP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(qm)+1260)), base.Ui32(int32(1))))
	auQ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(qm)+1276)), uint32(auQ))
	m.StepsLeft = b - 1
	Fn7353(m, qm)
	a = m.M
	b = m.StepsLeft
ac:
	qn = eU
q2:
	if qn == 0 {
		goto d
	}
	Hc = qn
	goto qd
qQ:
	qn = 0
	goto q2
q1:
	m.StepsLeft = b - 1
	Fn10874(m, ql, Hb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qU:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qR:
	m.StepsLeft = b - 1
	auw = Fn2612(m, iq, 72)
	a = m.M
	b = m.StepsLeft
	qj = auw
	goto qT
qV:
	qk = *(*int32)(unsafe.Add(a, uint32(is)))
	if qk != it {
		iu = qk
		goto dc
	}
	auz = *(*int32)(unsafe.Add(a, uint32(it)+4))
	if auz != it+16 {
		iu = qk
		goto dc
	}
	goto qW
qX:
	iv = iu
	G5 = G4
q3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	auC = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	G6 = auC + (G5 - iv) - 16
	G7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if G7 != 0 {
		iv = G7
		G5 = G6
		goto q3
	}
	G8 = G6
	goto qY
qZ:
	G9 = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[94]))) = uint8(G9)
	auF = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[95])))
	auG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(auF)+2284)), base.Ui32(G9)))
	goto q0
p9:
	auU = *(*int32)(unsafe.Add(a, uint32(iw&-1048576)+32))
	eW = *(*int32)(unsafe.Add(a, uint32(auU)))
	auV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[91])))
	if auV == 0 {
		goto q4
	}
	ix = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
	auW = *(*int32)(unsafe.Add(a, uint32(ix)+32))
	if uint32(auW) <= 71 {
		goto q5
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	if iy == 0 {
		goto dd
	}
	qo = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	qp = (0-qo)&7 + qo
	qq = qp + 72
	auY = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	if base.B2i32(uint32(auY) < uint32(qq))|base.B2i32(uint32(qq) < uint32(qo)) != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = qq
	if qp != 0 {
		eX = qp
		goto q6
	}
dd:
	m.StepsLeft = b - 1
	auZ = Fn2611(m, ix, 72)
	a = m.M
	b = m.StepsLeft
	qr = auZ
q7:
	if qr == 0 {
		goto q8
	}
	eX = qr
q6:
	*(*int32)(unsafe.Add(a, uint32(eX))) = iw
	base.MemoryFill(m, eX+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(iw)+16)) = eX
	iz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if iA != 0 {
		goto q9
	}
ra:
	au1 = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	if au1 == 0 {
		goto ad
	}
	au2 = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = au2
de:
	Hh = 0
	if iB != 0 {
		goto rb
	}
	Hl = Hh
rc:
	au4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[93])))
	if uint32(Hl) < uint32(au4) {
		goto ad
	}
	au5 = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+uint32(_consts[94]))))
	if au5 == 0 {
		goto rd
	}
re:
	bp = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[77])))
	Hn = *(*int32)(unsafe.Add(a, uint32(bp)+144))
	au8 = *(*int32)(unsafe.Add(a, uint32(Hn)))
	au9 = *(*int32)(unsafe.Add(a, uint32(au8)+968))
	if au9 == 3 {
		goto ad
	}
	ava = *(*int32)(unsafe.Add(a, uint32(bp)+204))
	if ava != 99 {
		goto ad
	}
	avb = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp)+208)) = avb
	avc = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	qt = avc - 1
	Ho = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if uint32(Ho) <= uint32(qt) {
		goto rf
	}
	avd = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ave = *(*int32)(unsafe.Add(a, uint32(avd+qt<<2)))
	*(*int32)(unsafe.Add(a, uint32(bp)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bp))) = ave - -1048576
	avf = *(*int32)(unsafe.Add(a, uint32(Hn)))
	qu = *(*int32)(unsafe.Add(a, uint32(avf)+68))
	avg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(qu)+1260)), base.Ui32(int32(1))))
	avh = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(qu)+1276)), uint32(avh))
	m.StepsLeft = b - 1
	Fn7353(m, qu)
	a = m.M
	b = m.StepsLeft
ad:
	qv = eX
rg:
	if qv == 0 {
		goto a8
	}
	Hp = qv
	goto qa
q4:
	qv = 0
	goto rg
rf:
	m.StepsLeft = b - 1
	Fn10874(m, qt, Ho)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q8:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	m.StepsLeft = b - 1
	auX = Fn2612(m, ix, 72)
	a = m.M
	b = m.StepsLeft
	qr = auX
	goto q7
q9:
	qs = *(*int32)(unsafe.Add(a, uint32(iz)))
	if qs != iA {
		iB = qs
		goto de
	}
	au0 = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	if au0 != iA+16 {
		iB = qs
		goto de
	}
	goto ra
rb:
	iC = iB
	Hi = Hh
rh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au3 = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Hj = au3 + (Hi - iC) - 16
	Hk = *(*int32)(unsafe.Add(a, uint32(iC)))
	if Hk != 0 {
		iC = Hk
		Hi = Hj
		goto rh
	}
	Hl = Hj
	goto rc
rd:
	Hm = 1
	*(*uint8)(unsafe.Add(a, uint32(eW)+uint32(_consts[94]))) = uint8(Hm)
	au6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[95])))
	au7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au6)+2284)), base.Ui32(Hm)))
	goto re
oN:
	iD = Hr
ri:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(Hs)
	qz = (base.I32_ctz(iD)|eY)<<3 + hO
	avp = int32(*(*uint8)(unsafe.Add(a, uint32(qz)+29)))
	if avp&1 == Hs {
		goto rj
	}
rk:
	Ht = (iD - 1) & iD
	if Ht != 0 {
		iD = Ht
		goto ri
	}
	goto oO
rj:
	avq = *(*int32)(unsafe.Add(a, uint32(qz)+20))
	if avq != 0 {
		goto e
	}
	avr = *(*int32)(unsafe.Add(a, uint32(qz)+24))
	if avr != 0 {
		goto e
	}
	goto rk
oK:
	qA = py
	goto oL
mf:
	avu = m.G1
	*(*int32)(unsafe.Add(a, uint32(avu+40))) = Hu
	goto mg
mh:
	afZ = afW
	goto mi
mj:
	af0 = int64(-9223372036854775807 - 1)
	goto mk
ml:
	z8 = afZ
	goto mm
mn:
	avx = m.G1
	*(*int32)(unsafe.Add(a, uint32(avx+40))) = Hv
	goto mo
S:
	goto T
mp:
	avB = 0
	Hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)))))
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(Hy&-8) | nS&-4294967296
	avC = *(*int32)(unsafe.Add(a, uint32(Hy&-1048576)))
	if avC == avB {
		goto S
	}
	avD = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(avD)
	goto T
rl:
	m.StepsLeft = b - 1
	avK = Fn3789(m, l, bS)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(avK) | -493921239040
	goto S
mq:
	if z9 == -489626271744 {
		m.StepsLeft = b - 1
		avI = Fn3786(m, l, bS)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(avI) | -489626271744
		goto T
	}
	if z9 != -498216206336 {
		goto rl
	}
	avE = *(*int32)(unsafe.Add(a, uint32(Hx)))
	avF = *(*int32)(unsafe.Add(a, uint32(avE)))
	if avF == 25377512 {
		goto rm
	}
	m.StepsLeft = b - 1
	avH = Fn3784(m, l, bS)
	a = m.M
	b = m.StepsLeft
	Hz = avH
rn:
	*(*int64)(unsafe.Add(a, uint32(c9))) = base.I64_extend_i32_u(Hz) | -498216206336
	goto T
rm:
	m.StepsLeft = b - 1
	avG = Fn3783(m, l, bS)
	a = m.M
	b = m.StepsLeft
	Hz = avG
	goto rn
ro:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mr:
	avO = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	qB = avO
	HE = HD << 2
rp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	avP = *(*int32)(unsafe.Add(a, uint32(qB)))
	if uint32(HC-avP) <= 1048575 {
		goto o
	}
	HF = 4
	HG = HE - HF
	if HG != 0 {
		qB = qB + HF
		HE = HG
		goto rp
	}
	goto ms
mt:
	avQ = *(*int32)(unsafe.Add(a, uint32(iG)+80))
	qC = avQ
	HI = HH << 2
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	avR = *(*int32)(unsafe.Add(a, uint32(qC)))
	if uint32(HC-avR) <= 1048575 {
		goto o
	}
	HJ = 4
	HK = HI - HJ
	if HK != 0 {
		qC = qC + HJ
		HI = HK
		goto rq
	}
	goto mu
mv:
	m.StepsLeft = b - 1
	avT = Fn1535(m, HA, br+6892)
	a = m.M
	b = m.StepsLeft
	if avT == 0 {
		goto ro
	}
	goto mw
mx:
	HL = int32(1) << (uint(32-avX) % 32)
	goto my
mz:
	iI = 0
	eZ = qE
	goto aQ
mB:
	HM = iI
	e0 = eZ
rr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av0 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aXe = *(*int64)(unsafe.Add(a, uint32(av0)))
	if uint64(aXe) < 18446743571198377984 {
		goto A
	}
	av1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(av1)
	dc = *(*int32)(unsafe.Add(a, uint32(e0)))
	nT = *(*int64)(unsafe.Add(a, uint32(dc)))
	if uint64(nT) < 18446743571198377984 {
		goto ae
	}
	bT = base.I32_wrap_i64(nT)
	av2 = int32(*(*uint8)(unsafe.Add(a, uint32(bT&-1048576)+8)))
	if av2 != 4 {
		goto ae
	}
	HN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if HN&1 != 0 {
		goto rs
	}
	Aa = nT & -4294967296
	if Aa != -502511173632 {
		goto rt
	}
	m.StepsLeft = b - 1
	awb = Fn3791(m, l, bT)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_extend_i32_u(awb) | -502511173632
af:
	awd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if awd != 1 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	awe = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = awe
	HQ = bs + 6864
	HR = c8 + 12
	awf = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[76]))))
	if awf != 1 {
		goto A
	}
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[77])))
	HT = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	if HT != 0 {
		goto ru
	}
rv:
	HX = *(*int32)(unsafe.Add(a, uint32(iJ)+84))
	if HX != 0 {
		goto rw
	}
rx:
	awk = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78])))
	if awk != 0 {
		goto ry
	}
rz:
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78]))) = 0
	awm = *(*int32)(unsafe.Add(a, uint32(HR)))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78]))) = awm
	awn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	awo = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[80])))
	if uint32(awn) < uint32(awo) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3388(m, HQ, 19)
	a = m.M
	b = m.StepsLeft
A:
	H1 = 4
	e1 = e0 + H1
	iK = HM + H1
rA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iH) <= uint32(e1) {
		goto rB
	}
	H2 = 4
	awp = *(*int32)(unsafe.Add(a, uint32(iK)))
	if uint32(awp) < 2 {
		e1 = e1 + H2
		iK = iK + H2
		goto rA
	}
rB:
	if e1 != iH {
		HM = iK
		e0 = e1
		goto rr
	}
	goto mC
ae:
	goto af
rs:
	av3 = 0
	HO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_extend_i32_u(HO&-8) | nT&-4294967296
	av4 = *(*int32)(unsafe.Add(a, uint32(HO&-1048576)))
	if av4 == av3 {
		goto ae
	}
	av5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(av5)
	goto af
rC:
	m.StepsLeft = b - 1
	awc = Fn3789(m, l, bT)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_extend_i32_u(awc) | -493921239040
	goto ae
rt:
	if Aa == -489626271744 {
		m.StepsLeft = b - 1
		awa = Fn3786(m, l, bT)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_extend_i32_u(awa) | -489626271744
		goto af
	}
	if Aa != -498216206336 {
		goto rC
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(HN)))
	av7 = *(*int32)(unsafe.Add(a, uint32(av6)))
	if av7 == 25377512 {
		goto rD
	}
	m.StepsLeft = b - 1
	av9 = Fn3784(m, l, bT)
	a = m.M
	b = m.StepsLeft
	HP = av9
rE:
	*(*int64)(unsafe.Add(a, uint32(dc))) = base.I64_extend_i32_u(HP) | -498216206336
	goto af
rD:
	m.StepsLeft = b - 1
	av8 = Fn3783(m, l, bT)
	a = m.M
	b = m.StepsLeft
	HP = av8
	goto rE
rF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ru:
	awg = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	qG = awg
	HU = HT << 2
rG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awh = *(*int32)(unsafe.Add(a, uint32(qG)))
	if uint32(HS-awh) <= 1048575 {
		goto A
	}
	HV = 4
	HW = HU - HV
	if HW != 0 {
		qG = qG + HV
		HU = HW
		goto rG
	}
	goto rv
rw:
	awi = *(*int32)(unsafe.Add(a, uint32(iJ)+80))
	qH = awi
	HY = HX << 2
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awj = *(*int32)(unsafe.Add(a, uint32(qH)))
	if uint32(HS-awj) <= 1048575 {
		goto A
	}
	HZ = 4
	H0 = HY - HZ
	if H0 != 0 {
		qH = qH + HZ
		HY = H0
		goto rH
	}
	goto rx
ry:
	m.StepsLeft = b - 1
	awl = Fn1535(m, HQ, bs+6892)
	a = m.M
	b = m.StepsLeft
	if awl == 0 {
		goto rF
	}
	goto rz
mD:
	aws = m.G1
	*(*int32)(unsafe.Add(a, uint32(aws+40))) = H4
	goto mE
mF:
	aga = af7
	goto mG
mH:
	agb = int64(-9223372036854775807 - 1)
	goto mI
mJ:
	Ab = aga
	goto mK
mL:
	awv = m.G1
	*(*int32)(unsafe.Add(a, uint32(awv+40))) = H5
	goto mM
mN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
mO:
	if bt == 0 {
		goto df
	}
	H9 = 1
	switch bt&(bt<<(uint(H9)%32)^-1)&3 - H9 {
	case 0:
		goto df
	case 1:
		goto rI
	case 2:
		goto rJ
	default:
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(bt)))
	if Ia&1 != 0 {
		goto rK
	}
	awC = *(*int32)(unsafe.Add(a, uint32(Ia)))
	awD = *(*int32)(unsafe.Add(a, uint32(awC)))
	if awD == 25377512 {
		goto rL
	}
	m.StepsLeft = b - 1
	awF = Fn3784(m, l, bt)
	a = m.M
	b = m.StepsLeft
	e2 = awF
ag:
	*(*int32)(unsafe.Add(a, uint32(H8))) = e2
	goto mP
rI:
	qJ = bt & -4
	awG = int32(*(*uint8)(unsafe.Add(a, uint32(qJ))))
	if awG&1 != 0 {
		goto rM
	}
	m.StepsLeft = b - 1
	awK = Fn3786(m, l, qJ)
	a = m.M
	b = m.StepsLeft
	qK = awK
dg:
	e2 = qK | 2
	goto ag
rJ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
rK:
	awz = 0
	Ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	Ic = Ib & -8
	awA = *(*int32)(unsafe.Add(a, uint32(Ib&-1048576)))
	if awA == awz {
		e2 = Ic
		goto ag
	}
	awB = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(awB)
	e2 = Ic
	goto ag
rL:
	m.StepsLeft = b - 1
	awE = Fn3783(m, l, bt)
	a = m.M
	b = m.StepsLeft
	e2 = awE
	goto ag
rM:
	awH = 0
	Id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qJ)))))
	Ie = Id & -8
	awI = *(*int32)(unsafe.Add(a, uint32(Id&-1048576)))
	if awI == awH {
		qK = Ie
		goto dg
	}
	awJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(awJ)
	qK = Ie
	goto dg
rN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mQ:
	awO = *(*int32)(unsafe.Add(a, uint32(iN)+8))
	qL = awO
	Ii = Ih << 2
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awP = *(*int32)(unsafe.Add(a, uint32(qL)))
	if uint32(Ig-awP) <= 1048575 {
		goto i
	}
	Ij = 4
	Ik = Ii - Ij
	if Ik != 0 {
		qL = qL + Ij
		Ii = Ik
		goto rO
	}
	goto mR
mS:
	awQ = *(*int32)(unsafe.Add(a, uint32(iN)+80))
	qM = awQ
	Im = Il << 2
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awR = *(*int32)(unsafe.Add(a, uint32(qM)))
	if uint32(Ig-awR) <= 1048575 {
		goto i
	}
	In = 4
	Io = Im - In
	if Io != 0 {
		qM = qM + In
		Im = Io
		goto rP
	}
	goto mT
mU:
	m.StepsLeft = b - 1
	awT = Fn1535(m, aV+7064, aV+7092)
	a = m.M
	b = m.StepsLeft
	if awT == 0 {
		goto rN
	}
	goto mV
mW:
	Ip = int32(1) << (uint(32-awX) % 32)
	goto mX
mY:
	iP = 0
	e3 = qO
	goto aR
m0:
	Iq = iP
	e4 = e3
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw0 = *(*int32)(unsafe.Add(a, uint32(e4)))
	qQ = *(*int32)(unsafe.Add(a, uint32(aw0)))
	if qQ == 0 {
		goto s
	}
	Ir = 1
	switch qQ&(qQ<<(uint(Ir)%32)^-1)&3 - Ir {
	case 0:
		goto s
	default:
	case 2:
		goto rR
	}
	aw1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(aw1)
	Is = *(*int32)(unsafe.Add(a, uint32(e4)))
	bu = *(*int32)(unsafe.Add(a, uint32(Is)))
	aw2 = int32(*(*uint8)(unsafe.Add(a, uint32(bu&-1048576)+8)))
	if aw2 == 4 {
		goto rS
	}
rT:
	axf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if axf != 1 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	axg = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = axg
	Iz = dd + 12
	axh = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[76]))))
	if axh != 1 {
		goto s
	}
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[77])))
	IB = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	if IB != 0 {
		goto rU
	}
rV:
	IF = *(*int32)(unsafe.Add(a, uint32(iQ)+84))
	if IF != 0 {
		goto rW
	}
rX:
	axm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	if axm != 0 {
		goto rY
	}
rZ:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81]))) = 0
	axo = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81]))) = axo
	axp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
	axq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	if uint32(axp) < uint32(axq) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3388(m, aW+6864, 27)
	a = m.M
	b = m.StepsLeft
s:
	IJ = 4
	e6 = e4 + IJ
	iR = Iq + IJ
r0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iO) <= uint32(e6) {
		goto r1
	}
	IK = 4
	axr = *(*int32)(unsafe.Add(a, uint32(iR)))
	if uint32(axr) < 2 {
		e6 = e6 + IK
		iR = iR + IK
		goto r0
	}
r1:
	if e6 != iO {
		Iq = iR
		e4 = e6
		goto rQ
	}
	goto m1
rR:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
rS:
	if bu == 0 {
		goto dh
	}
	It = 1
	switch bu&(bu<<(uint(It)%32)^-1)&3 - It {
	case 0:
		goto dh
	case 1:
		goto r2
	case 2:
		goto r3
	default:
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if Iu&1 != 0 {
		goto r4
	}
	aw6 = *(*int32)(unsafe.Add(a, uint32(Iu)))
	aw7 = *(*int32)(unsafe.Add(a, uint32(aw6)))
	if aw7 == 25377512 {
		goto r5
	}
	m.StepsLeft = b - 1
	aw9 = Fn3784(m, l, bu)
	a = m.M
	b = m.StepsLeft
	e5 = aw9
ah:
	*(*int32)(unsafe.Add(a, uint32(Is))) = e5
	goto rT
r2:
	qR = bu & -4
	axa = int32(*(*uint8)(unsafe.Add(a, uint32(qR))))
	if axa&1 != 0 {
		goto r6
	}
	m.StepsLeft = b - 1
	axe = Fn3786(m, l, qR)
	a = m.M
	b = m.StepsLeft
	qS = axe
di:
	e5 = qS | 2
	goto ah
r3:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
r4:
	aw3 = 0
	Iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)))))
	Iw = Iv & -8
	aw4 = *(*int32)(unsafe.Add(a, uint32(Iv&-1048576)))
	if aw4 == aw3 {
		e5 = Iw
		goto ah
	}
	aw5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(aw5)
	e5 = Iw
	goto ah
r5:
	m.StepsLeft = b - 1
	aw8 = Fn3783(m, l, bu)
	a = m.M
	b = m.StepsLeft
	e5 = aw8
	goto ah
r6:
	axb = 0
	Ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qR)))))
	Iy = Ix & -8
	axc = *(*int32)(unsafe.Add(a, uint32(Ix&-1048576)))
	if axc == axb {
		qS = Iy
		goto di
	}
	axd = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(axd)
	qS = Iy
	goto di
r7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rU:
	axi = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	qT = axi
	IC = IB << 2
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axj = *(*int32)(unsafe.Add(a, uint32(qT)))
	if uint32(IA-axj) <= 1048575 {
		goto s
	}
	ID = 4
	IE = IC - ID
	if IE != 0 {
		qT = qT + ID
		IC = IE
		goto r8
	}
	goto rV
rW:
	axk = *(*int32)(unsafe.Add(a, uint32(iQ)+80))
	qU = axk
	IG = IF << 2
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axl = *(*int32)(unsafe.Add(a, uint32(qU)))
	if uint32(IA-axl) <= 1048575 {
		goto s
	}
	IH = 4
	II = IG - IH
	if II != 0 {
		qU = qU + IH
		IG = II
		goto r9
	}
	goto rX
rY:
	m.StepsLeft = b - 1
	axn = Fn1535(m, aW+7064, aW+7092)
	a = m.M
	b = m.StepsLeft
	if axn == 0 {
		goto r7
	}
	goto rZ
m2:
	axu = m.G1
	*(*int32)(unsafe.Add(a, uint32(axu+40))) = IM
	goto m3
m4:
	agl = agi
	goto m5
m6:
	agm = int64(-9223372036854775807 - 1)
	goto m7
m8:
	Ac = agl
	goto m9
na:
	axx = m.G1
	*(*int32)(unsafe.Add(a, uint32(axx+40))) = IN
	goto nb
nc:
	axB = 0
	IP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e8)))))
	IQ = IP & -8
	axC = *(*int32)(unsafe.Add(a, uint32(IP&-1048576)))
	if axC == axB {
		qV = IQ
		goto cS
	}
	axD = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(axD)
	qV = IQ
	goto cS
sa:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	axJ = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	qW = axJ
	IV = IU << 2
sb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axK = *(*int32)(unsafe.Add(a, uint32(qW)))
	if uint32(IT-axK) <= 1048575 {
		goto j
	}
	IW = 4
	IX = IV - IW
	if IX != 0 {
		qW = qW + IW
		IV = IX
		goto sb
	}
	goto ne
nf:
	axL = *(*int32)(unsafe.Add(a, uint32(iU)+80))
	qX = axL
	IZ = IY << 2
sc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axM = *(*int32)(unsafe.Add(a, uint32(qX)))
	if uint32(IT-axM) <= 1048575 {
		goto j
	}
	I0 = 4
	I1 = IZ - I0
	if I1 != 0 {
		qX = qX + I0
		IZ = I1
		goto sc
	}
	goto ng
nh:
	m.StepsLeft = b - 1
	axO = Fn1535(m, aX+6896, aX+6924)
	a = m.M
	b = m.StepsLeft
	if axO == 0 {
		goto sa
	}
	goto ni
nj:
	I2 = int32(1) << (uint(32-axS) % 32)
	goto nk
nl:
	iW = 0
	e9 = qZ
	goto aS
nn:
	I3 = iW
	fa = e9
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axV = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(axV)))
	if fb == 0 {
		goto t
	}
	axW = int32(*(*uint8)(unsafe.Add(a, uint32(fb&-1048576)+8)))
	if axW != 4 {
		goto t
	}
	axX = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if axX&1 != 0 {
		goto se
	}
	m.StepsLeft = b - 1
	ax1 = Fn3786(m, l, fb)
	a = m.M
	b = m.StepsLeft
	q1 = ax1
dj:
	ax2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(ax2))) = q1
	I6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	ax3 = *(*int32)(unsafe.Add(a, uint32(I6)))
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax3&-1048576)))
	if ax4 == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = I6
	I7 = dg + 12
	ax5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[76]))))
	if ax5 != 1 {
		goto t
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	iX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	I9 = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	if I9 != 0 {
		goto sf
	}
sg:
	Jd = *(*int32)(unsafe.Add(a, uint32(iX)+84))
	if Jd != 0 {
		goto sh
	}
si:
	aya = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	if aya != 0 {
		goto sj
	}
sk:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84]))) = 0
	ayc = *(*int32)(unsafe.Add(a, uint32(I7)))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84]))) = ayc
	ayd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	aye = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	if uint32(ayd) < uint32(aye) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3388(m, aY+6864, 28)
	a = m.M
	b = m.StepsLeft
t:
	Jh = 4
	fc = fa + Jh
	iY = I3 + Jh
sl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iV) <= uint32(fc) {
		goto sm
	}
	Ji = 4
	ayf = *(*int32)(unsafe.Add(a, uint32(iY)))
	if uint32(ayf) < 2 {
		fc = fc + Ji
		iY = iY + Ji
		goto sl
	}
sm:
	if fc != iV {
		I3 = iY
		fa = fc
		goto sd
	}
	goto no
se:
	axY = 0
	I4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fb)))))
	I5 = I4 & -8
	axZ = *(*int32)(unsafe.Add(a, uint32(I4&-1048576)))
	if axZ == axY {
		q1 = I5
		goto dj
	}
	ax0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(ax0)
	q1 = I5
	goto dj
sn:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sf:
	ax6 = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	q2 = ax6
	Ja = I9 << 2
so:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax7 = *(*int32)(unsafe.Add(a, uint32(q2)))
	if uint32(I8-ax7) <= 1048575 {
		goto t
	}
	Jb = 4
	Jc = Ja - Jb
	if Jc != 0 {
		q2 = q2 + Jb
		Ja = Jc
		goto so
	}
	goto sg
sh:
	ax8 = *(*int32)(unsafe.Add(a, uint32(iX)+80))
	q3 = ax8
	Je = Jd << 2
sp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax9 = *(*int32)(unsafe.Add(a, uint32(q3)))
	if uint32(I8-ax9) <= 1048575 {
		goto t
	}
	Jf = 4
	Jg = Je - Jf
	if Jg != 0 {
		q3 = q3 + Jf
		Je = Jg
		goto sp
	}
	goto si
sj:
	m.StepsLeft = b - 1
	ayb = Fn1535(m, aY+6896, aY+6924)
	a = m.M
	b = m.StepsLeft
	if ayb == 0 {
		goto sn
	}
	goto sk
np:
	ayj = 0
	Jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	Jm = Jl & -8
	ayk = *(*int32)(unsafe.Add(a, uint32(Jl&-1048576)))
	if ayk == ayj {
		q6 = Jm
		goto cU
	}
	ayl = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(ayl)
	q6 = Jm
	goto cU
nw:
	m.StepsLeft = b - 1
	Fn6691(m, 8572203)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nq:
	cv = fe
	goto nr
ns:
	*(*int32)(unsafe.Add(a, uint32(dk))) = Jo
	Jp = 1
	*(*int32)(unsafe.Add(a, uint32(q4))) = cv | Jp
	ayt = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	Jq = ayt + Jp
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = Jq
	Jr = q4 + 8
	if Jq != 200 {
		aj = Jr
		goto U
	}
	ayu = *(*int32)(unsafe.Add(a, uint32(dk)+156))
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = ayu
	*(*int32)(unsafe.Add(a, uint32(dk)+156)) = cv
	aj = Jr
	goto U
nt:
	ayx = i0 + 16
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(ayx)
	goto nv
nx:
	ayB = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(ayB)
	goto ny
sq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nz:
	ayO = *(*int32)(unsafe.Add(a, uint32(i1)+8))
	q7 = ayO
	JG = JF << 2
sr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayP = *(*int32)(unsafe.Add(a, uint32(q7)))
	if uint32(JE-ayP) <= 1048575 {
		goto k
	}
	JH = 4
	JI = JG - JH
	if JI != 0 {
		q7 = q7 + JH
		JG = JI
		goto sr
	}
	goto nA
nB:
	ayQ = *(*int32)(unsafe.Add(a, uint32(i1)+80))
	q8 = ayQ
	JK = JJ << 2
ss:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayR = *(*int32)(unsafe.Add(a, uint32(q8)))
	if uint32(JE-ayR) <= 1048575 {
		goto k
	}
	JL = 4
	JM = JK - JL
	if JM != 0 {
		q8 = q8 + JL
		JK = JM
		goto ss
	}
	goto nC
nD:
	m.StepsLeft = b - 1
	ayT = Fn1535(m, aZ+6928, aZ+6956)
	a = m.M
	b = m.StepsLeft
	if ayT == 0 {
		goto sq
	}
	goto nE
nF:
	JN = int32(1) << (uint(32-ayX) % 32)
	goto nG
nH:
	i3 = 0
	ff = ra
	goto aU
nJ:
	JO = i3
	fg = ff
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay0 = *(*int32)(unsafe.Add(a, uint32(fg)))
	ak = *(*int32)(unsafe.Add(a, uint32(ay0)))
	if ak == 0 {
		goto u
	}
	ay1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-1048576)+8)))
	if ay1 != 4 {
		goto u
	}
	ay2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ay2&1 != 0 {
		goto su
	}
	ay6 = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	fh = ay6 & -4
	JR = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	*(*int32)(unsafe.Add(a, uint32(fh)+20)) = (JR+1)&16777215 | JR&-16777216
	i4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	ay7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+82)))
	if ay7 != 0 {
		goto ba
	}
	ay8 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+1309)))
	if ay8 != 1 {
		goto ba
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ay9 = *(*int32)(unsafe.Add(a, uint32(dn)+152))
	aza = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-1048576)+9)))
	if uint32(ak&1048575|aza<<20) <= uint32(ay9) {
		goto ba
	}
	azb = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	if azb&-536870912 == 1073741824 {
		goto sv
	}
	cx = i4 + 1568
sw:
	rc = *(*int32)(unsafe.Add(a, uint32(dn)))
	JS = rc + 24
	azc = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if uint32(JS) <= uint32(azc) {
		goto sx
	}
	azf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	azg = *(*int32)(unsafe.Add(a, uint32(azf)+68))
	m.StepsLeft = b - 1
	JW = Fn3392(m, azg, 1, 16, cx)
	a = m.M
	b = m.StepsLeft
	if JW != 0 {
		al = JW
		goto ai
	}
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(i4)+560))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	JX = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+2)))
	if uint32(i5) < uint32(JX) {
		goto sy
	}
	if i5 == 0 {
		goto sz
	}
	JY = cy + JX
	azi = int32(*(*uint16)(unsafe.Add(a, uint32(JY))))
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(azi)
	azj = int32(*(*uint16)(unsafe.Add(a, uint32(JY)+2)))
	*(*uint16)(unsafe.Add(a, uint32(cy)+2)) = uint16(azj)
sA:
	JZ = cy + i5
	if JZ != 0 {
		al = JZ
		goto ai
	}
sz:
	J0 = 0
	m.StepsLeft = b - 1
	J1 = Fn3394(m, i4+208, 42, J0)
	a = m.M
	b = m.StepsLeft
	if J1 == J0 {
		goto sB
	}
	al = J1
ai:
	azk = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if azk != 0 {
		goto sC
	}
sD:
	aXv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = aXv
	aXw = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(al))) = aXw
	J2 = 16
	azm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if uint32(azm) < 3 {
		rd = J2
		goto dk
	}
	J3 = al + 8
	azn = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J4 = azn << 2
	m.StepsLeft = b - 1
	azo = Fn3700(m, J3, al, J4)
	a = m.M
	b = m.StepsLeft
	if azo == 0 {
		rd = J2
		goto dk
	}
	azp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	azq = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(azp))) = azq
	rd = J4 + 16
dk:
	azr = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = azr + rd
	azs = *(*int32)(unsafe.Add(a, uint32(l)+36))
	J5 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = azs + J5
	azt = al | J5
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak))), uint32(azt))
	re = al
dl:
	azu = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(azu))) = re
	J6 = *(*int32)(unsafe.Add(a, uint32(fg)))
	azv = *(*int32)(unsafe.Add(a, uint32(J6)))
	azw = *(*int32)(unsafe.Add(a, uint32(azv&-1048576)))
	if azw == 0 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = J6
	J7 = dj + 12
	azx = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[76]))))
	if azx != 1 {
		goto u
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	i6 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[77])))
	J9 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	if J9 != 0 {
		goto sE
	}
sF:
	Kd = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if Kd != 0 {
		goto sG
	}
sH:
	azC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[87])))
	if azC != 0 {
		goto sI
	}
sJ:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[87]))) = 0
	azE = *(*int32)(unsafe.Add(a, uint32(J7)))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[87]))) = azE
	azF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
	azG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[89])))
	if uint32(azF) < uint32(azG) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3388(m, a0+6864, 30)
	a = m.M
	b = m.StepsLeft
u:
	Kh = 4
	fi = fg + Kh
	i7 = JO + Kh
sK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i2) <= uint32(fi) {
		goto sL
	}
	Ki = 4
	azH = *(*int32)(unsafe.Add(a, uint32(i7)))
	if uint32(azH) < 2 {
		fi = fi + Ki
		i7 = i7 + Ki
		goto sK
	}
sL:
	if fi != i2 {
		JO = i7
		fg = fi
		goto st
	}
	goto nK
su:
	ay3 = 0
	JP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	JQ = JP & -8
	ay4 = *(*int32)(unsafe.Add(a, uint32(JP&-1048576)))
	if ay4 == ay3 {
		re = JQ
		goto dl
	}
	ay5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(ay5)
	re = JQ
	goto dl
sB:
	m.StepsLeft = b - 1
	Fn6691(m, 8572203)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sv:
	cx = fh
	goto sw
sx:
	*(*int32)(unsafe.Add(a, uint32(dn))) = JS
	JT = 1
	*(*int32)(unsafe.Add(a, uint32(rc))) = cx | JT
	azd = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	JU = azd + JT
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = JU
	JV = rc + 8
	if JU != 200 {
		al = JV
		goto ai
	}
	aze = *(*int32)(unsafe.Add(a, uint32(dn)+156))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = aze
	*(*int32)(unsafe.Add(a, uint32(dn)+156)) = cx
	al = JV
	goto ai
sy:
	azh = i5 + 16
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(azh)
	goto sA
sC:
	azl = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(azl)
	goto sD
sM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sE:
	azy = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	rf = azy
	Ka = J9 << 2
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azz = *(*int32)(unsafe.Add(a, uint32(rf)))
	if uint32(J8-azz) <= 1048575 {
		goto u
	}
	Kb = 4
	Kc = Ka - Kb
	if Kc != 0 {
		rf = rf + Kb
		Ka = Kc
		goto sN
	}
	goto sF
sG:
	azA = *(*int32)(unsafe.Add(a, uint32(i6)+80))
	rg = azA
	Ke = Kd << 2
sO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azB = *(*int32)(unsafe.Add(a, uint32(rg)))
	if uint32(J8-azB) <= 1048575 {
		goto u
	}
	Kf = 4
	Kg = Ke - Kf
	if Kg != 0 {
		rg = rg + Kf
		Ke = Kg
		goto sO
	}
	goto sH
sI:
	m.StepsLeft = b - 1
	azD = Fn1535(m, a0+6928, a0+6956)
	a = m.M
	b = m.StepsLeft
	if azD == 0 {
		goto sM
	}
	goto sJ
nL:
	azL = 0
	Kl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fk)))))
	Km = Kl & -8
	azM = *(*int32)(unsafe.Add(a, uint32(Kl&-1048576)))
	if azM == azL {
		rh = Km
		goto cV
	}
	azN = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(azN)
	rh = Km
	goto cV
nM:
	Kp = int32(1) << (uint(32-azS) % 32)
	goto nN
nO:
	i9 = 0
	fl = rj
	goto aV
nQ:
	Kq = i9
	fm = fl
sP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azV = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(azV)))
	if fn == 0 {
		goto bb
	}
	azW = int32(*(*uint8)(unsafe.Add(a, uint32(fn&-1048576)+8)))
	if azW != 4 {
		goto bb
	}
	azX = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if azX&1 != 0 {
		goto sQ
	}
	m.StepsLeft = b - 1
	az1 = Fn3791(m, l, fn)
	a = m.M
	b = m.StepsLeft
	rl = az1
dm:
	az2 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(az2))) = rl
	Kt = *(*int32)(unsafe.Add(a, uint32(fm)))
	az3 = *(*int32)(unsafe.Add(a, uint32(Kt)))
	az4 = *(*int32)(unsafe.Add(a, uint32(az3&-1048576)))
	if az4 == 0 {
		goto bb
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = Kt
	m.StepsLeft = b - 1
	Fn3796(m, Ku+6864, Ku+6960, do+12)
	a = m.M
	b = m.StepsLeft
bb:
	Kv = 4
	fo = fm + Kv
	ja = Kq + Kv
sR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i8) <= uint32(fo) {
		goto sS
	}
	Kw = 4
	az5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if uint32(az5) < 2 {
		fo = fo + Kw
		ja = ja + Kw
		goto sR
	}
sS:
	if fo != i8 {
		Kq = ja
		fm = fo
		goto sP
	}
	goto nR
sQ:
	azY = 0
	Kr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fn)))))
	Ks = Kr & -8
	azZ = *(*int32)(unsafe.Add(a, uint32(Kr&-1048576)))
	if azZ == azY {
		rl = Ks
		goto dm
	}
	az0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(az0)
	rl = Ks
	goto dm
nS:
	rm = j + 636
	az7 = m.G0
	jb = az7 - 16
	m.G0 = jb
	az8 = *(*int32)(unsafe.Add(a, uint32(rm)))
	dr = *(*int32)(unsafe.Add(a, uint32(az8)))
	if dr == 0 {
		goto bc
	}
	az9 = int32(*(*uint8)(unsafe.Add(a, uint32(dr&-1048576)+8)))
	if az9 != 4 {
		goto bc
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(dr)))
	if Kx&1 != 0 {
		goto sT
	}
	aAd = *(*int32)(unsafe.Add(a, uint32(Kx)))
	aAe = *(*int32)(unsafe.Add(a, uint32(aAd)))
	if aAe == 25377512 {
		goto sU
	}
	m.StepsLeft = b - 1
	aAg = Fn3784(m, l, dr)
	a = m.M
	b = m.StepsLeft
	jc = aAg
bd:
	aAh = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(aAh))) = jc
	KA = *(*int32)(unsafe.Add(a, uint32(rm)))
	aAi = *(*int32)(unsafe.Add(a, uint32(KA)))
	aAj = *(*int32)(unsafe.Add(a, uint32(aAi&-1048576)))
	if aAj == 0 {
		goto bc
	}
	KB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(jb)+12)) = KA
	m.StepsLeft = b - 1
	Fn1422(m, KB+6864, KB+6992, jb+12, 20)
	a = m.M
	b = m.StepsLeft
bc:
	m.G0 = jb + 16
	goto nT
sT:
	aAa = 0
	Ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dr)))))
	Kz = Ky & -8
	aAb = *(*int32)(unsafe.Add(a, uint32(Ky&-1048576)))
	if aAb == aAa {
		jc = Kz
		goto bd
	}
	aAc = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(aAc)
	jc = Kz
	goto bd
sU:
	m.StepsLeft = b - 1
	aAf = Fn3783(m, l, dr)
	a = m.M
	b = m.StepsLeft
	jc = aAf
	goto bd
nU:
	KC = int32(1) << (uint(32-aAk) % 32)
	goto nV
nW:
	je = 0
	fp = ro
	goto aW
nY:
	KD = je
	fq = fp
sV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAn = m.G0
	jf = aAn - 16
	m.G0 = jf
	aAo = *(*int32)(unsafe.Add(a, uint32(fq)))
	du = *(*int32)(unsafe.Add(a, uint32(aAo)))
	if du == 0 {
		goto be
	}
	aAp = int32(*(*uint8)(unsafe.Add(a, uint32(du&-1048576)+8)))
	if aAp != 4 {
		goto be
	}
	KE = *(*int32)(unsafe.Add(a, uint32(du)))
	if KE&1 != 0 {
		goto sW
	}
	aAt = *(*int32)(unsafe.Add(a, uint32(KE)))
	aAu = *(*int32)(unsafe.Add(a, uint32(aAt)))
	if aAu == 25377512 {
		goto sX
	}
	m.StepsLeft = b - 1
	aAw = Fn3784(m, l, du)
	a = m.M
	b = m.StepsLeft
	jg = aAw
bf:
	aAx = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aAx))) = jg
	KH = *(*int32)(unsafe.Add(a, uint32(fq)))
	aAy = *(*int32)(unsafe.Add(a, uint32(KH)))
	aAz = *(*int32)(unsafe.Add(a, uint32(aAy&-1048576)))
	if aAz == 0 {
		goto be
	}
	KI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(jf)+12)) = KH
	m.StepsLeft = b - 1
	Fn1422(m, KI+6864, KI+6992, jf+12, 20)
	a = m.M
	b = m.StepsLeft
be:
	m.G0 = jf + 16
	KJ = 4
	fr = fq + KJ
	jh = KD + KJ
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jd) <= uint32(fr) {
		goto sZ
	}
	KK = 4
	aAA = *(*int32)(unsafe.Add(a, uint32(jh)))
	if uint32(aAA) < 2 {
		fr = fr + KK
		jh = jh + KK
		goto sY
	}
sZ:
	if fr != jd {
		KD = jh
		fq = fr
		goto sV
	}
	goto nZ
sW:
	aAq = 0
	KF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(du)))))
	KG = KF & -8
	aAr = *(*int32)(unsafe.Add(a, uint32(KF&-1048576)))
	if aAr == aAq {
		jg = KG
		goto bf
	}
	aAs = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(aAs)
	jg = KG
	goto bf
sX:
	m.StepsLeft = b - 1
	aAv = Fn3783(m, l, du)
	a = m.M
	b = m.StepsLeft
	jg = aAv
	goto bf
n0:
	aAD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAD+40))) = KL
	goto n1
n2:
	agw = agt
	goto n3
n4:
	agx = int64(-9223372036854775807 - 1)
	goto n5
n6:
	Ad = agw
	goto n7
n8:
	aAG = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAG+40))) = KM
	goto n9
oa:
	m.StepsLeft = b - 1
	Fn3795(m, j+668, l)
	a = m.M
	b = m.StepsLeft
	goto ob
oc:
	jk = int32(1) << (uint(32-aAI) % 32)
	goto od
oe:
	fu = rq
	jm = 0
	goto aX
og:
	rr = fu
	KN = jm
s0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3795(m, rr, j+392)
	a = m.M
	b = m.StepsLeft
	fv = rr + 12
	jn = KN + 4
s1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jl) <= uint32(fv) {
		goto s2
	}
	aAL = *(*int32)(unsafe.Add(a, uint32(jn)))
	if uint32(aAL) < 2 {
		fv = fv + 12
		jn = jn + 4
		goto s1
	}
s2:
	if fv != jl {
		rr = fv
		KN = jn
		goto s0
	}
	goto oh
oi:
	aAO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAO+40))) = KO
	goto oj
ok:
	agH = agE
	goto ol
om:
	agI = int64(-9223372036854775807 - 1)
	goto on
oo:
	Ae = agH
	goto op
oq:
	aAR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAR+40))) = KP
	goto or
ot:
	aAT = *(*int32)(unsafe.Add(a, uint32(js)+4))
	jt = js + 16
	rv = js
	KR = aAT
	goto ou
ov:
	KU = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = KU
	ju = KU + 16
	goto ow
ox:
	aAY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAY+40))) = KV
	goto oy
oz:
	agS = agP
	goto oA
oB:
	agT = int64(-9223372036854775807 - 1)
	goto oC
oD:
	Af = agS
	goto oE
oF:
	aA1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA1+40))) = KW
	goto oG
aZ:
	aBg = m.G0
	fx = aBg - 16
	m.G0 = fx
	switch int32(-59) {
	case 0:
		goto s3
	case 1:
		dx = 128
		goto bg
	default:
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if K8 != 0 {
		goto s4
	}
	K9 = 127
s5:
	aBj = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	fy = aBj
s6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(fy) {
		goto s7
	}
	La = fy << 4
	aBk = int32(*(*uint8)(unsafe.Add(a, uint32(La)+uint32(_consts[97]))))
	if aBk == K9 {
		dx = fy
		goto bg
	}
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(La)+uint32(_consts[98]))))
	if Lb != 127 {
		fy = Lb
		goto s6
	}
	m.StepsLeft = b - 1
	aBl = Fn3719(m, 7)
	a = m.M
	b = m.StepsLeft
	Lc = 66
	Ld = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if Ld == 0 {
		ry = Lc
		goto dn
	}
	aBm = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aBm+Ld-1))))
	if base.B2i32(fz == 0)|base.B2i32(fz == 127) != 0 {
		ry = Lc
		goto dn
	}
	if 127 <= uint32(fz) {
		goto s8
	}
	aBn = int32(*(*uint8)(unsafe.Add(a, uint32(fz<<4)+uint32(_consts[99]))))
	ry = aBn
dn:
	m.StepsLeft = b - 1
	aBo = Fn3719(m, ry)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = aBo
	*(*int32)(unsafe.Add(a, uint32(fx))) = aBl
	m.StepsLeft = b - 1
	aBp = Fn10873(m, 8451942, fx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aBp
	base.Wasm_trap_unreachable()
	for {
	}
s9:
	aBc = *(*int32)(unsafe.Add(a, uint32(J)+2400))
	aBd = *(*int32)(unsafe.Add(a, uint32(J)+2404))
	aBe = 128
	*(*uint8)(unsafe.Add(a, uint32(aBc+aBd))) = uint8(aBe)
	aBf = *(*int32)(unsafe.Add(a, uint32(J)+2404))
	*(*int32)(unsafe.Add(a, uint32(J)+2404)) = aBf + 1
	goto aZ
ta:
	K7 = *(*int32)(unsafe.Add(a, uint32(J)+2388))
	if K7 != 0 {
		KX = K7
		goto oH
	}
	goto s9
tb:
	K6 = 0
	m.StepsLeft = b - 1
	Fn10874(m, K6, K6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tc:
	K5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, K5, K5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oI:
	aXS = int64(*(*int32)(unsafe.Add(a, uint32(fw)+8)))
	aXT = *(*int64)(unsafe.Add(a, uint32(fw)))
	agX = aXS + aXT*1000000000
	KZ = r - -64 + cA<<3
	Ag = *(*int64)(unsafe.Add(a, uint32(KZ)))
	if uint64(agX) < uint64(Ag) {
		goto td
	}
	nZ = agX
te:
	if cA != 0 {
		goto tf
	}
	*(*int64)(unsafe.Add(a, uint32(r)+1088)) = nZ
	K1 = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if K1 == 0 {
		goto tb
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = K1 - 1
	aXU = *(*int64)(unsafe.Add(a, uint32(r)+64))
	Ah = aXU
tg:
	agY = 9223372036854775807
	n0 = nZ - Ah
	if uint64(agY) <= uint64(n0) {
		goto th
	}
	agZ = n0
ti:
	if 0 < n0 {
		goto tj
	}
	ag0 = n0
tk:
	if uint64(Ah) < uint64(nZ) {
		goto tl
	}
	Ai = ag0
tm:
	K2 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if K2 != 0 {
		goto tn
	}
to:
	*(*int64)(unsafe.Add(a, uint32(KZ))) = 0
	K4 = r + cA<<3
	aXW = *(*int64)(unsafe.Add(a, uint32(K4)+1104))
	*(*int64)(unsafe.Add(a, uint32(K4)+1104)) = aXW + Ai
	m.G0 = fw + 16
	goto ta
td:
	aBa = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2308)) = uint8(aBa)
	nZ = Ag
	goto te
tf:
	K0 = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if K0 == 0 {
		goto tc
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = K0 - 1
	Ah = Ag
	goto tg
th:
	agZ = agY
	goto ti
tj:
	ag0 = int64(-9223372036854775807 - 1)
	goto tk
tl:
	Ai = agZ
	goto tm
tn:
	aBb = *(*int32)(unsafe.Add(a, uint32(r)+48))
	K3 = aBb + K2*2176 + cA<<3 - 2072
	aXV = *(*int64)(unsafe.Add(a, uint32(K3)))
	*(*int64)(unsafe.Add(a, uint32(K3))) = aXV + Ai
	goto to
tp:
	aBq = m.G0
	bU = aBq - 16
	m.G0 = bU
	Le = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if Le == 0 {
		goto tq
	}
	aBt = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	aBu = int32(*(*uint8)(unsafe.Add(a, uint32(aBt+Le-1))))
	m.StepsLeft = b - 1
	aBv = Fn914(m, 25349928, bU)
	a = m.M
	b = m.StepsLeft
	aXZ = int64(*(*int32)(unsafe.Add(a, uint32(bU)+8)))
	aX0 = *(*int64)(unsafe.Add(a, uint32(bU)))
	Aj = aXZ + aX0*1000000000
	Lf = 127
	fA = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if aBu == Lf {
		goto tr
	}
	if fA == 0 {
		Lg = Lf
		goto do
	}
	aBw = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(aBw+fA-1))))
	if 127 <= uint32(rz) {
		Lg = rz
		goto do
	}
	ag1 = *(*int64)(unsafe.Add(a, uint32(r - -64 + rz<<3)))
	if uint64(ag1) <= uint64(Aj) {
		goto ts
	}
	aBx = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2308)) = uint8(aBx)
	jx = fA
	n1 = ag1
bh:
	aBy = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aBy+jx))) = uint8(dx)
	aBz = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = aBz + 1
	if 127 <= uint32(dx) {
		goto tt
	}
	*(*int64)(unsafe.Add(a, uint32(r+dx<<3)+64)) = n1
	m.G0 = bU + 16
	m.StepsLeft = b - 1
	Fn3694(m, J, j+392, 0)
	a = m.M
	b = m.StepsLeft
	Lh = *(*int32)(unsafe.Add(a, uint32(J)+2388))
	if Lh != 0 {
		goto tu
	}
	Li = 127
tv:
	dy = Li & 255
	aBC = m.G0
	fB = aBC - 16
	m.G0 = fB
	m.StepsLeft = b - 1
	aBD = Fn914(m, 25349928, fB)
	a = m.M
	b = m.StepsLeft
	if uint32(dy) < 127 {
		goto tw
	}
	m.StepsLeft = b - 1
	Fn10874(m, dy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s7:
	m.StepsLeft = b - 1
	Fn10874(m, fy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = fx + 16
	goto tp
s3:
	dx = 127
	goto bg
s4:
	aBh = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	aBi = int32(*(*uint8)(unsafe.Add(a, uint32(aBh+K8-1))))
	K9 = aBi
	goto s5
s8:
	m.StepsLeft = b - 1
	Fn10874(m, fz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tt:
	m.StepsLeft = b - 1
	Fn10874(m, dx, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
do:
	m.StepsLeft = b - 1
	Fn10874(m, Lg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tq:
	m.StepsLeft = b - 1
	aBr = Fn914(m, 25349928, bU)
	a = m.M
	b = m.StepsLeft
	aXX = int64(*(*int32)(unsafe.Add(a, uint32(bU)+8)))
	aXY = *(*int64)(unsafe.Add(a, uint32(bU)))
	aBs = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	jx = aBs
	n1 = aXX + aXY*1000000000
	goto bh
tr:
	jx = fA
	n1 = Aj
	goto bh
ts:
	jx = fA
	n1 = Aj
	goto bh
tu:
	aBA = *(*int32)(unsafe.Add(a, uint32(J)+2384))
	aBB = int32(*(*uint8)(unsafe.Add(a, uint32(aBA+Lh-1))))
	Li = aBB
	goto tv
tx:
	aBG = *(*int32)(unsafe.Add(a, uint32(J)+2388))
	if aBG != 0 {
		goto aj
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(J)+2404))
	if Lr == 0 {
		goto aj
	}
	aBH = *(*int32)(unsafe.Add(a, uint32(J)+2400))
	aBI = int32(*(*uint8)(unsafe.Add(a, uint32(aBH+Lr-1))))
	if aBI != 128 {
		goto aj
	}
	aBJ = m.G0
	aK = aBJ - 16
	m.G0 = aK
	Ls = *(*int32)(unsafe.Add(a, uint32(r)+2260))
	if Ls != 0 {
		goto ty
	}
	Lv = 0
	m.StepsLeft = b - 1
	Fn10874(m, Lv, Lv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tz:
	Lq = 0
	m.StepsLeft = b - 1
	Fn10874(m, Lq, Lq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tA:
	Lp = 0
	m.StepsLeft = b - 1
	Fn10874(m, Lp, Lp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tw:
	aX1 = int64(*(*int32)(unsafe.Add(a, uint32(fB)+8)))
	aX2 = *(*int64)(unsafe.Add(a, uint32(fB)))
	ag2 = aX1 + aX2*1000000000
	Lj = r - -64 + dy<<3
	Ak = *(*int64)(unsafe.Add(a, uint32(Lj)))
	if uint64(ag2) < uint64(Ak) {
		goto tB
	}
	n2 = ag2
tC:
	if dy != 0 {
		goto tD
	}
	*(*int64)(unsafe.Add(a, uint32(r)+1088)) = n2
	Ll = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if Ll == 0 {
		goto tz
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = Ll - 1
	aX3 = *(*int64)(unsafe.Add(a, uint32(r)+64))
	Al = aX3
tE:
	ag3 = 9223372036854775807
	n3 = n2 - Al
	if uint64(ag3) <= uint64(n3) {
		goto tF
	}
	ag4 = n3
tG:
	if 0 < n3 {
		goto tH
	}
	ag5 = n3
tI:
	if uint64(Al) < uint64(n2) {
		goto tJ
	}
	Am = ag5
tK:
	Lm = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if Lm != 0 {
		goto tL
	}
tM:
	*(*int64)(unsafe.Add(a, uint32(Lj))) = 0
	Lo = r + dy<<3
	aX5 = *(*int64)(unsafe.Add(a, uint32(Lo)+1104))
	*(*int64)(unsafe.Add(a, uint32(Lo)+1104)) = aX5 + Am
	m.G0 = fB + 16
	goto tx
tB:
	aBE = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2308)) = uint8(aBE)
	n2 = Ak
	goto tC
tD:
	Lk = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if Lk == 0 {
		goto tA
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = Lk - 1
	Al = Ak
	goto tE
tF:
	ag4 = ag3
	goto tG
tH:
	ag5 = int64(-9223372036854775807 - 1)
	goto tI
tJ:
	Am = ag4
	goto tK
tL:
	aBF = *(*int32)(unsafe.Add(a, uint32(r)+48))
	Ln = aBF + Lm*2176 + dy<<3 - 2072
	aX4 = *(*int64)(unsafe.Add(a, uint32(Ln)))
	*(*int64)(unsafe.Add(a, uint32(Ln))) = aX4 + Am
	goto tM
aj:
	rE = j + 760
	aBW = m.G0
	jz = aBW - 16
	m.G0 = jz
	aBX = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Lx = Fn918(m, aBX, 1, jz+8)
	a = m.M
	b = m.StepsLeft
	if Lx != 0 {
		goto tN
	}
	*(*int32)(unsafe.Add(a, uint32(rE)+12)) = 0
	ahd = *(*int64)(unsafe.Add(a, uint32(jz)+8))
	ahe = 1000000000
	ahf = base.I64_div_u_s(ahd, ahe)
	*(*int64)(unsafe.Add(a, uint32(rE))) = ahf
	aYd = ahd - ahf*ahe
	*(*uint32)(unsafe.Add(a, uint32(rE)+8)) = uint32(aYd)
tO:
	m.G0 = jz + 16
	ahg = 9223372036854775807
	aYe = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYf = *(*int64)(unsafe.Add(a, uint32(j)+760))
	ahh = aYe + aYf*1000000000
	ahi = *(*int64)(unsafe.Add(a, uint32(l0)+280))
	n6 = ahh - ahi
	if uint64(ahg) <= uint64(n6) {
		goto tP
	}
	ahj = n6
tQ:
	if 0 < n6 {
		goto tR
	}
	ahk = n6
tS:
	if uint64(ahi) < uint64(ahh) {
		goto tT
	}
	Ao = ahk
tU:
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = Ao
	aYg = *(*int64)(unsafe.Add(a, uint32(l0)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+616)) = Ao + aYg
	aL = j + 480
	bv = *(*int32)(unsafe.Add(a, uint32(aL)+244))
	*(*int32)(unsafe.Add(a, uint32(aL)+244)) = 0
	if bv != 0 {
		goto tV
	}
tW:
	bw = *(*int32)(unsafe.Add(a, uint32(aL)+232))
	*(*int32)(unsafe.Add(a, uint32(aL)+232)) = 0
	if bw != 0 {
		goto tX
	}
tY:
	LE = *(*int32)(unsafe.Add(a, uint32(aL)+208))
	if LE != 0 {
		goto tZ
	}
t0:
	LF = *(*int32)(unsafe.Add(a, uint32(aL)+168))
	if LF != 0 {
		goto t1
	}
t2:
	LG = *(*int32)(unsafe.Add(a, uint32(aL)+136))
	if LG != 0 {
		goto t3
	}
t4:
	LH = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	if LH != 0 {
		goto t5
	}
t6:
	LI = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if LI != 0 {
		goto t7
	}
t8:
	LJ = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	if LJ != 0 {
		goto t9
	}
ua:
	LK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if LK != 0 {
		goto ub
	}
uc:
	if C3 == 0 {
		goto ud
	}
ue:
	aB0 = base.B2i32(anC != 0)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c0)+1032)), uint32(aB0))
	rF = j + 760
	aB1 = m.G0
	jA = aB1 - 16
	m.G0 = jA
	aB2 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	LL = Fn918(m, aB2, 1, jA+8)
	a = m.M
	b = m.StepsLeft
	if LL != 0 {
		goto uf
	}
	*(*int32)(unsafe.Add(a, uint32(rF)+12)) = 0
	ahl = *(*int64)(unsafe.Add(a, uint32(jA)+8))
	ahm = 1000000000
	ahn = base.I64_div_u_s(ahl, ahm)
	*(*int64)(unsafe.Add(a, uint32(rF))) = ahn
	aYh = ahl - ahn*ahm
	*(*uint32)(unsafe.Add(a, uint32(rF)+8)) = uint32(aYh)
ug:
	m.G0 = jA + 16
	aYi = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYj = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = aYi + aYj*1000000000
	O = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	s = O + 144
	rG = *(*int32)(unsafe.Add(a, uint32(O)+2388))
	if rG == 0 {
		goto bi
	}
	aB4 = *(*int32)(unsafe.Add(a, uint32(O)+2384))
	aB5 = int32(*(*uint8)(unsafe.Add(a, uint32(aB4+rG-1))))
	if aB5 != 0 {
		goto bi
	}
	LM = rG
uh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB6 = *(*int32)(unsafe.Add(a, uint32(O)+2400))
	aB7 = *(*int32)(unsafe.Add(a, uint32(O)+2404))
	aB8 = *(*int32)(unsafe.Add(a, uint32(O)+2384))
	LN = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aB8+LM-LN))))
	*(*uint8)(unsafe.Add(a, uint32(aB6+aB7))) = uint8(cB)
	aB9 = *(*int32)(unsafe.Add(a, uint32(O)+2404))
	*(*int32)(unsafe.Add(a, uint32(O)+2404)) = aB9 + LN
	aCa = m.G0
	fD = aCa - 16
	m.G0 = fD
	m.StepsLeft = b - 1
	aCb = Fn914(m, 25349928, fD)
	a = m.M
	b = m.StepsLeft
	if uint32(cB) < 127 {
		goto ui
	}
	m.StepsLeft = b - 1
	Fn10874(m, cB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uj:
	goto aj
dp:
	m.StepsLeft = b - 1
	Fn10874(m, Lw, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ty:
	rA = Ls - 1
	*(*int32)(unsafe.Add(a, uint32(r)+2260)) = rA
	if rA == 0 {
		goto dq
	}
	rB = rA
uk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBK = *(*int32)(unsafe.Add(a, uint32(r)+2256))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(aBK+rB-1))))
	if uint32((rC-127)&255) < 2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2260)) = rB - 1
	if rC != 0 {
		goto ul
	}
	ag6 = *(*int64)(unsafe.Add(a, uint32(r)+1088))
	m.StepsLeft = b - 1
	aBL = Fn914(m, 25349928, aK)
	a = m.M
	b = m.StepsLeft
	aX6 = *(*int64)(unsafe.Add(a, uint32(r)+1096))
	ag7 = 9223372036854775807
	aX7 = int64(*(*int32)(unsafe.Add(a, uint32(aK)+8)))
	aX8 = *(*int64)(unsafe.Add(a, uint32(aK)))
	ag8 = aX7 + aX8*1000000000
	n4 = ag8 - ag6
	if uint64(ag7) <= uint64(n4) {
		goto um
	}
	ag9 = n4
un:
	if 0 < n4 {
		goto uo
	}
	aha = n4
up:
	if uint64(ag6) < uint64(ag8) {
		goto uq
	}
	ahb = aha
ur:
	*(*int64)(unsafe.Add(a, uint32(r)+1096)) = aX6 + ahb
	Lt = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if Lt == 0 {
		goto us
	}
	aBO = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	aBP = int32(*(*uint8)(unsafe.Add(a, uint32(aBO+Lt-1))))
	m.StepsLeft = b - 1
	aBQ = Fn914(m, 25349928, aK)
	a = m.M
	b = m.StepsLeft
	aYb = int64(*(*int32)(unsafe.Add(a, uint32(aK)+8)))
	aYc = *(*int64)(unsafe.Add(a, uint32(aK)))
	An = aYb + aYc*1000000000
	fC = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	if aBP == 127 {
		goto ut
	}
	if fC == 0 {
		goto uu
	}
	aBR = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(aBR+fC-1))))
	if 127 <= uint32(rD) {
		Lw = rD
		goto dp
	}
	ahc = *(*int64)(unsafe.Add(a, uint32(r - -64 + rD<<3)))
	if uint64(ahc) <= uint64(An) {
		goto uv
	}
	aBS = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2308)) = uint8(aBS)
	jy = fC
	n5 = ahc
bj:
	aBT = *(*int32)(unsafe.Add(a, uint32(r)+2240))
	aBU = 0
	*(*uint8)(unsafe.Add(a, uint32(aBT+jy))) = uint8(aBU)
	*(*int64)(unsafe.Add(a, uint32(r)+64)) = n5
	aBV = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	*(*int32)(unsafe.Add(a, uint32(r)+2244)) = aBV + 1
uw:
	Lu = *(*int32)(unsafe.Add(a, uint32(r)+2260))
	if Lu != 0 {
		rB = Lu
		goto uk
	}
dq:
	m.G0 = aK + 16
	goto uj
ul:
	m.StepsLeft = b - 1
	Fn3730(m, r, rC)
	a = m.M
	b = m.StepsLeft
	goto uw
um:
	ag9 = ag7
	goto un
uo:
	aha = int64(-9223372036854775807 - 1)
	goto up
uq:
	ahb = ag9
	goto ur
us:
	m.StepsLeft = b - 1
	aBM = Fn914(m, 25349928, aK)
	a = m.M
	b = m.StepsLeft
	aX9 = int64(*(*int32)(unsafe.Add(a, uint32(aK)+8)))
	aYa = *(*int64)(unsafe.Add(a, uint32(aK)))
	aBN = *(*int32)(unsafe.Add(a, uint32(r)+2244))
	jy = aBN
	n5 = aX9 + aYa*1000000000
	goto bj
ut:
	jy = fC
	n5 = An
	goto bj
uu:
	Lw = 127
	goto dp
uv:
	jy = fC
	n5 = An
	goto bj
tN:
	aBY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aBY+40))) = Lx
	goto tO
tP:
	ahj = ahg
	goto tQ
tR:
	ahk = int64(-9223372036854775807 - 1)
	goto tS
tT:
	Ao = ahj
	goto tU
tV:
	m.StepsLeft = b - 1
	Fn2610(m, bv)
	a = m.M
	b = m.StepsLeft
	Ly = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = 0
	if Ly != 0 {
		goto ux
	}
uy:
	Lz = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 0
	if Lz != 0 {
		goto uz
	}
uA:
	LA = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	if LA != 0 {
		goto uB
	}
uC:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto tW
ux:
	m.StepsLeft = b - 1
	Fn2133(m, Ly)
	a = m.M
	b = m.StepsLeft
	goto uy
uz:
	m.StepsLeft = b - 1
	Fn2133(m, Lz)
	a = m.M
	b = m.StepsLeft
	goto uA
uB:
	m.StepsLeft = b - 1
	Fn2133(m, LA)
	a = m.M
	b = m.StepsLeft
	goto uC
tX:
	m.StepsLeft = b - 1
	Fn2610(m, bw)
	a = m.M
	b = m.StepsLeft
	LB = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	if LB != 0 {
		goto uD
	}
uE:
	LC = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 0
	if LC != 0 {
		goto uF
	}
uG:
	LD = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	if LD != 0 {
		goto uH
	}
uI:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto tY
uD:
	m.StepsLeft = b - 1
	Fn2133(m, LB)
	a = m.M
	b = m.StepsLeft
	goto uE
uF:
	m.StepsLeft = b - 1
	Fn2133(m, LC)
	a = m.M
	b = m.StepsLeft
	goto uG
uH:
	m.StepsLeft = b - 1
	Fn2133(m, LD)
	a = m.M
	b = m.StepsLeft
	goto uI
tZ:
	m.StepsLeft = b - 1
	Fn1062(m, LE)
	a = m.M
	b = m.StepsLeft
	goto t0
t1:
	m.StepsLeft = b - 1
	Fn1062(m, LF)
	a = m.M
	b = m.StepsLeft
	goto t2
t3:
	m.StepsLeft = b - 1
	Fn1062(m, LG)
	a = m.M
	b = m.StepsLeft
	goto t4
t5:
	m.StepsLeft = b - 1
	Fn1062(m, LH)
	a = m.M
	b = m.StepsLeft
	goto t6
t7:
	m.StepsLeft = b - 1
	Fn1062(m, LI)
	a = m.M
	b = m.StepsLeft
	goto t8
t9:
	m.StepsLeft = b - 1
	Fn1062(m, LJ)
	a = m.M
	b = m.StepsLeft
	goto ua
ub:
	m.StepsLeft = b - 1
	Fn1062(m, LK)
	a = m.M
	b = m.StepsLeft
	goto uc
ud:
	aBZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c0)+1028)), uint32(aBZ))
	goto ue
uf:
	aB3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB3+40))) = LL
	goto ug
bi:
	aCi = m.G0
	fE = aCi - 16
	m.G0 = fE
	switch int32(-59) {
	case 0:
		goto uJ
	case 1:
		dz = 128
		goto bk
	default:
	}
	LX = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if LX != 0 {
		goto uK
	}
	LY = 127
uL:
	aCl = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	fF = aCl
uM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(fF) {
		goto uN
	}
	LZ = fF << 4
	aCm = int32(*(*uint8)(unsafe.Add(a, uint32(LZ)+uint32(_consts[97]))))
	if aCm == LY {
		dz = fF
		goto bk
	}
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(LZ)+uint32(_consts[98]))))
	if L0 != 127 {
		fF = L0
		goto uM
	}
	m.StepsLeft = b - 1
	aCn = Fn3719(m, 7)
	a = m.M
	b = m.StepsLeft
	L2 = 66
	L3 = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if L3 == 0 {
		rH = L2
		goto dr
	}
	aCo = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aCo+L3-1))))
	if base.B2i32(fG == 0)|base.B2i32(fG == 127) != 0 {
		rH = L2
		goto dr
	}
	if 127 <= uint32(fG) {
		goto uO
	}
	aCp = int32(*(*uint8)(unsafe.Add(a, uint32(fG<<4)+uint32(_consts[99]))))
	rH = aCp
dr:
	m.StepsLeft = b - 1
	aCq = Fn3719(m, rH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = aCq
	*(*int32)(unsafe.Add(a, uint32(fE))) = aCn
	m.StepsLeft = b - 1
	aCr = Fn10873(m, 8451942, fE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aCr
	base.Wasm_trap_unreachable()
	for {
	}
uP:
	aCe = *(*int32)(unsafe.Add(a, uint32(O)+2400))
	aCf = *(*int32)(unsafe.Add(a, uint32(O)+2404))
	aCg = 128
	*(*uint8)(unsafe.Add(a, uint32(aCe+aCf))) = uint8(aCg)
	aCh = *(*int32)(unsafe.Add(a, uint32(O)+2404))
	*(*int32)(unsafe.Add(a, uint32(O)+2404)) = aCh + 1
	goto bi
uQ:
	LW = *(*int32)(unsafe.Add(a, uint32(O)+2388))
	if LW != 0 {
		LM = LW
		goto uh
	}
	goto uP
uR:
	LV = 0
	m.StepsLeft = b - 1
	Fn10874(m, LV, LV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uS:
	LU = 0
	m.StepsLeft = b - 1
	Fn10874(m, LU, LU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ui:
	aYk = int64(*(*int32)(unsafe.Add(a, uint32(fD)+8)))
	aYl = *(*int64)(unsafe.Add(a, uint32(fD)))
	aho = aYk + aYl*1000000000
	LO = s - -64 + cB<<3
	Ap = *(*int64)(unsafe.Add(a, uint32(LO)))
	if uint64(aho) < uint64(Ap) {
		goto uT
	}
	n7 = aho
uU:
	if cB != 0 {
		goto uV
	}
	*(*int64)(unsafe.Add(a, uint32(s)+1088)) = n7
	LQ = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if LQ == 0 {
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = LQ - 1
	aYm = *(*int64)(unsafe.Add(a, uint32(s)+64))
	Aq = aYm
uW:
	ahp = 9223372036854775807
	n8 = n7 - Aq
	if uint64(ahp) <= uint64(n8) {
		goto uX
	}
	ahq = n8
uY:
	if 0 < n8 {
		goto uZ
	}
	ahr = n8
u0:
	if uint64(Aq) < uint64(n7) {
		goto u1
	}
	Ar = ahr
u2:
	LR = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if LR != 0 {
		goto u3
	}
u4:
	*(*int64)(unsafe.Add(a, uint32(LO))) = 0
	LT = s + cB<<3
	aYo = *(*int64)(unsafe.Add(a, uint32(LT)+1104))
	*(*int64)(unsafe.Add(a, uint32(LT)+1104)) = aYo + Ar
	m.G0 = fD + 16
	goto uQ
uT:
	aCc = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(aCc)
	n7 = Ap
	goto uU
uV:
	LP = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if LP == 0 {
		goto uS
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = LP - 1
	Aq = Ap
	goto uW
uX:
	ahq = ahp
	goto uY
uZ:
	ahr = int64(-9223372036854775807 - 1)
	goto u0
u1:
	Ar = ahq
	goto u2
u3:
	aCd = *(*int32)(unsafe.Add(a, uint32(s)+48))
	LS = aCd + LR*2176 + cB<<3 - 2072
	aYn = *(*int64)(unsafe.Add(a, uint32(LS)))
	*(*int64)(unsafe.Add(a, uint32(LS))) = aYn + Ar
	goto u4
u5:
	aCs = m.G0
	bV = aCs - 16
	m.G0 = bV
	L4 = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if L4 == 0 {
		goto u6
	}
	aCv = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	aCw = int32(*(*uint8)(unsafe.Add(a, uint32(aCv+L4-1))))
	m.StepsLeft = b - 1
	aCx = Fn914(m, 25349928, bV)
	a = m.M
	b = m.StepsLeft
	aYr = int64(*(*int32)(unsafe.Add(a, uint32(bV)+8)))
	aYs = *(*int64)(unsafe.Add(a, uint32(bV)))
	As = aYr + aYs*1000000000
	L5 = 127
	fH = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if aCw == L5 {
		goto u7
	}
	if fH == 0 {
		L6 = L5
		goto ds
	}
	aCy = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(aCy+fH-1))))
	if 127 <= uint32(rI) {
		L6 = rI
		goto ds
	}
	ahs = *(*int64)(unsafe.Add(a, uint32(s - -64 + rI<<3)))
	if uint64(ahs) <= uint64(As) {
		goto u8
	}
	aCz = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(aCz)
	jB = fH
	n9 = ahs
bl:
	aCA = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aCA+jB))) = uint8(dz)
	aCB = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = aCB + 1
	if 127 <= uint32(dz) {
		goto u9
	}
	*(*int64)(unsafe.Add(a, uint32(s+dz<<3)+64)) = n9
	m.G0 = bV + 16
	Ma = *(*int32)(unsafe.Add(a, uint32(j)+396))
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+692))
	Mc = Ma + 692
	if Mb != Mc {
		goto va
	}
vb:
	Me = *(*int32)(unsafe.Add(a, uint32(O)+2388))
	if Me != 0 {
		goto vc
	}
	Mf = 127
vd:
	dA = Mf & 255
	aCE = m.G0
	fI = aCE - 16
	m.G0 = fI
	m.StepsLeft = b - 1
	aCF = Fn914(m, 25349928, fI)
	a = m.M
	b = m.StepsLeft
	if uint32(dA) < 127 {
		goto ve
	}
	m.StepsLeft = b - 1
	Fn10874(m, dA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uN:
	m.StepsLeft = b - 1
	Fn10874(m, fF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = fE + 16
	goto u5
uJ:
	dz = 127
	goto bk
uK:
	aCj = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	aCk = int32(*(*uint8)(unsafe.Add(a, uint32(aCj+LX-1))))
	LY = aCk
	goto uL
uO:
	m.StepsLeft = b - 1
	Fn10874(m, fG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u9:
	m.StepsLeft = b - 1
	Fn10874(m, dz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	m.StepsLeft = b - 1
	Fn10874(m, L6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u6:
	m.StepsLeft = b - 1
	aCt = Fn914(m, 25349928, bV)
	a = m.M
	b = m.StepsLeft
	aYp = int64(*(*int32)(unsafe.Add(a, uint32(bV)+8)))
	aYq = *(*int64)(unsafe.Add(a, uint32(bV)))
	aCu = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	jB = aCu
	n9 = aYp + aYq*1000000000
	goto bl
u7:
	jB = fH
	n9 = As
	goto bl
u8:
	jB = fH
	n9 = As
	goto bl
va:
	rJ = Mb
vf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2519(m, rJ, j+392)
	a = m.M
	b = m.StepsLeft
	Md = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if Md != Mc {
		rJ = Md
		goto vf
	}
	goto vb
vc:
	aCC = *(*int32)(unsafe.Add(a, uint32(O)+2384))
	aCD = int32(*(*uint8)(unsafe.Add(a, uint32(aCC+Me-1))))
	Mf = aCD
	goto vd
vg:
	aCI = *(*int32)(unsafe.Add(a, uint32(O)+2388))
	if aCI != 0 {
		goto ak
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(O)+2404))
	if Mo == 0 {
		goto ak
	}
	aCJ = *(*int32)(unsafe.Add(a, uint32(O)+2400))
	aCK = int32(*(*uint8)(unsafe.Add(a, uint32(aCJ+Mo-1))))
	if aCK != 128 {
		goto ak
	}
	aCL = m.G0
	aM = aCL - 16
	m.G0 = aM
	Mp = *(*int32)(unsafe.Add(a, uint32(s)+2260))
	if Mp != 0 {
		goto vh
	}
	Ms = 0
	m.StepsLeft = b - 1
	Fn10874(m, Ms, Ms)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vi:
	Mn = 0
	m.StepsLeft = b - 1
	Fn10874(m, Mn, Mn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vj:
	Mm = 0
	m.StepsLeft = b - 1
	Fn10874(m, Mm, Mm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ve:
	aYt = int64(*(*int32)(unsafe.Add(a, uint32(fI)+8)))
	aYu = *(*int64)(unsafe.Add(a, uint32(fI)))
	aht = aYt + aYu*1000000000
	Mg = s - -64 + dA<<3
	At = *(*int64)(unsafe.Add(a, uint32(Mg)))
	if uint64(aht) < uint64(At) {
		goto vk
	}
	oa = aht
vl:
	if dA != 0 {
		goto vm
	}
	*(*int64)(unsafe.Add(a, uint32(s)+1088)) = oa
	Mi = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if Mi == 0 {
		goto vi
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = Mi - 1
	aYv = *(*int64)(unsafe.Add(a, uint32(s)+64))
	Au = aYv
vn:
	ahu = 9223372036854775807
	ob = oa - Au
	if uint64(ahu) <= uint64(ob) {
		goto vo
	}
	ahv = ob
vp:
	if 0 < ob {
		goto vq
	}
	ahw = ob
vr:
	if uint64(Au) < uint64(oa) {
		goto vs
	}
	Av = ahw
vt:
	Mj = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if Mj != 0 {
		goto vu
	}
vv:
	*(*int64)(unsafe.Add(a, uint32(Mg))) = 0
	Ml = s + dA<<3
	aYx = *(*int64)(unsafe.Add(a, uint32(Ml)+1104))
	*(*int64)(unsafe.Add(a, uint32(Ml)+1104)) = aYx + Av
	m.G0 = fI + 16
	goto vg
vk:
	aCG = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(aCG)
	oa = At
	goto vl
vm:
	Mh = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if Mh == 0 {
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = Mh - 1
	Au = At
	goto vn
vo:
	ahv = ahu
	goto vp
vq:
	ahw = int64(-9223372036854775807 - 1)
	goto vr
vs:
	Av = ahv
	goto vt
vu:
	aCH = *(*int32)(unsafe.Add(a, uint32(s)+48))
	Mk = aCH + Mj*2176 + dA<<3 - 2072
	aYw = *(*int64)(unsafe.Add(a, uint32(Mk)))
	*(*int64)(unsafe.Add(a, uint32(Mk))) = aYw + Av
	goto vv
ak:
	dB = j + 760
	aCY = m.G0
	jD = aCY - 16
	m.G0 = jD
	aCZ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Mu = Fn918(m, aCZ, 1, jD+8)
	a = m.M
	b = m.StepsLeft
	if Mu != 0 {
		goto vw
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = 0
	ahE = *(*int64)(unsafe.Add(a, uint32(jD)+8))
	ahF = 1000000000
	ahG = base.I64_div_u_s(ahE, ahF)
	*(*int64)(unsafe.Add(a, uint32(dB))) = ahG
	aYF = ahE - ahG*ahF
	*(*uint32)(unsafe.Add(a, uint32(dB)+8)) = uint32(aYF)
vx:
	m.G0 = jD + 16
	ahH = 9223372036854775807
	aYG = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYH = *(*int64)(unsafe.Add(a, uint32(j)+760))
	ahI = aYG + aYH*1000000000
	ahJ = *(*int64)(unsafe.Add(a, uint32(l0)+288))
	oe = ahI - ahJ
	if uint64(ahH) <= uint64(oe) {
		goto vy
	}
	ahK = oe
vz:
	if 0 < oe {
		goto vA
	}
	ahL = oe
vB:
	if uint64(ahJ) < uint64(ahI) {
		goto vC
	}
	Ax = ahL
vD:
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = Ax
	aYI = *(*int64)(unsafe.Add(a, uint32(l0)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+624)) = Ax + aYI
	aC1 = m.G0
	jE = aC1 - 16
	m.G0 = jE
	aC2 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Mv = Fn918(m, aC2, 1, jE+8)
	a = m.M
	b = m.StepsLeft
	if Mv != 0 {
		goto vE
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = 0
	ahM = *(*int64)(unsafe.Add(a, uint32(jE)+8))
	ahN = 1000000000
	ahO = base.I64_div_u_s(ahM, ahN)
	*(*int64)(unsafe.Add(a, uint32(dB))) = ahO
	aYJ = ahM - ahO*ahN
	*(*uint32)(unsafe.Add(a, uint32(dB)+8)) = uint32(aYJ)
vF:
	m.G0 = jE + 16
	aYK = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYL = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = aYK + aYL*1000000000
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	Mw = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	Mx = Mw << 2
	jF = rO + Mx
	if Mw == 0 {
		dC = rO
		goto dt
	}
	My = Mx
	jG = rO
vG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(jG)))
	aC4 = *(*int32)(unsafe.Add(a, uint32(Mz)))
	aC5 = *(*int32)(unsafe.Add(a, uint32(aC4)+36))
	m.StepsLeft = b - 1
	aC6 = m.T0[aC5].(func(*base.Module, int32, int32) int32)(m, Mz, j+392)
	a = m.M
	b = m.StepsLeft
	if aC6 != 0 {
		dC = jG
		goto dt
	}
	MA = 4
	MB = My - MA
	if MB != 0 {
		My = MB
		jG = jG + MA
		goto vG
	}
	jJ = jF
bm:
	MF = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	aDb = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	MG = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+1020)) = MF - (aDb+MF<<(uint(MG)%32)-jJ)>>(uint(MG)%32)
	dD = j + 760
	aDc = m.G0
	jK = aDc - 16
	m.G0 = jK
	aDd = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	MH = Fn918(m, aDd, 1, jK+8)
	a = m.M
	b = m.StepsLeft
	if MH != 0 {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = 0
	ahP = *(*int64)(unsafe.Add(a, uint32(jK)+8))
	ahQ = 1000000000
	ahR = base.I64_div_u_s(ahP, ahQ)
	*(*int64)(unsafe.Add(a, uint32(dD))) = ahR
	aYM = ahP - ahR*ahQ
	*(*uint32)(unsafe.Add(a, uint32(dD)+8)) = uint32(aYM)
vI:
	m.G0 = jK + 16
	ahS = 9223372036854775807
	aYN = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYO = *(*int64)(unsafe.Add(a, uint32(j)+760))
	ahT = aYN + aYO*1000000000
	ahU = *(*int64)(unsafe.Add(a, uint32(l0)+296))
	of = ahT - ahU
	if uint64(ahS) <= uint64(of) {
		goto vJ
	}
	ahV = of
vK:
	if 0 < of {
		goto vL
	}
	ahW = of
vM:
	if uint64(ahU) < uint64(ahT) {
		goto vN
	}
	Ay = ahW
vO:
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = Ay
	aYP = *(*int64)(unsafe.Add(a, uint32(l0)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+632)) = Ay + aYP
	aDf = m.G0
	jL = aDf - 16
	m.G0 = jL
	aDg = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	MI = Fn918(m, aDg, 1, jL+8)
	a = m.M
	b = m.StepsLeft
	if MI != 0 {
		goto vP
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = 0
	ahX = *(*int64)(unsafe.Add(a, uint32(jL)+8))
	ahY = 1000000000
	ahZ = base.I64_div_u_s(ahX, ahY)
	*(*int64)(unsafe.Add(a, uint32(dD))) = ahZ
	aYQ = ahX - ahZ*ahY
	*(*uint32)(unsafe.Add(a, uint32(dD)+8)) = uint32(aYQ)
vQ:
	m.G0 = jL + 16
	aYR = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYS = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = aYR + aYS*1000000000
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aDi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jM)+3188)), base.Ui32(int32(1))))
	MJ = *(*int32)(unsafe.Add(a, uint32(jM)+112))
	MK = MJ << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(jM)+108))
	if MJ == 0 {
		rR = rQ
		goto du
	}
	ML = MK
	jN = rQ
vR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDj = *(*int32)(unsafe.Add(a, uint32(jN)))
	aDk = int32(*(*uint8)(unsafe.Add(a, uint32(aDj)+16)))
	if aDk != 1 {
		rR = jN
		goto du
	}
	MM = 4
	MN = ML - MM
	if MN != 0 {
		ML = MN
		jN = jN + MM
		goto vR
	}
dv:
	aDl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jM)+3188)), base.Ui32(int32(1))))
	am = j + 760
	aDm = m.G0
	jQ = aDm - 16
	m.G0 = jQ
	aDn = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	MR = Fn918(m, aDn, 1, jQ+8)
	a = m.M
	b = m.StepsLeft
	if MR != 0 {
		goto vS
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	ah0 = *(*int64)(unsafe.Add(a, uint32(jQ)+8))
	ah1 = 1000000000
	ah2 = base.I64_div_u_s(ah0, ah1)
	*(*int64)(unsafe.Add(a, uint32(am))) = ah2
	aYT = ah0 - ah2*ah1
	*(*uint32)(unsafe.Add(a, uint32(am)+8)) = uint32(aYT)
vT:
	m.G0 = jQ + 16
	ah3 = 9223372036854775807
	aYU = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYV = *(*int64)(unsafe.Add(a, uint32(j)+760))
	ah4 = aYU + aYV*1000000000
	ah5 = *(*int64)(unsafe.Add(a, uint32(l0)+304))
	og = ah4 - ah5
	if uint64(ah3) <= uint64(og) {
		goto vU
	}
	ah6 = og
vV:
	if 0 < og {
		goto vW
	}
	ah7 = og
vX:
	if uint64(ah5) < uint64(ah4) {
		goto vY
	}
	Az = ah7
vZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = Az
	aYW = *(*int64)(unsafe.Add(a, uint32(l0)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+640)) = Az + aYW
	aDp = m.G0
	jR = aDp - 16
	m.G0 = jR
	aDq = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	MS = Fn918(m, aDq, 1, jR+8)
	a = m.M
	b = m.StepsLeft
	if MS != 0 {
		goto v0
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	ah8 = *(*int64)(unsafe.Add(a, uint32(jR)+8))
	ah9 = 1000000000
	aia = base.I64_div_u_s(ah8, ah9)
	*(*int64)(unsafe.Add(a, uint32(am))) = aia
	aYX = ah8 - aia*ah9
	*(*uint32)(unsafe.Add(a, uint32(am)+8)) = uint32(aYX)
v1:
	m.G0 = jR + 16
	aYY = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aYZ = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = aYY + aYZ*1000000000
	A = j + 392
	MT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if MT != 0 {
		goto v2
	}
v3:
	aEM = m.G0
	j2 = aEM - 16
	m.G0 = j2
	aEN = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	NE = Fn918(m, aEN, 1, j2+8)
	a = m.M
	b = m.StepsLeft
	if NE != 0 {
		goto v4
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	aib = *(*int64)(unsafe.Add(a, uint32(j2)+8))
	aic = 1000000000
	aid = base.I64_div_u_s(aib, aic)
	*(*int64)(unsafe.Add(a, uint32(am))) = aid
	aY0 = aib - aid*aic
	*(*uint32)(unsafe.Add(a, uint32(am)+8)) = uint32(aY0)
v5:
	m.G0 = j2 + 16
	aie = 9223372036854775807
	aY1 = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aY2 = *(*int64)(unsafe.Add(a, uint32(j)+760))
	aif = aY1 + aY2*1000000000
	aig = *(*int64)(unsafe.Add(a, uint32(l0)+312))
	ok = aif - aig
	if uint64(aie) <= uint64(ok) {
		goto v6
	}
	aih = ok
v7:
	if 0 < ok {
		goto v8
	}
	aii = ok
v9:
	if uint64(aig) < uint64(aif) {
		goto wa
	}
	AD = aii
wb:
	*(*int64)(unsafe.Add(a, uint32(l0)+480)) = AD
	aY3 = *(*int64)(unsafe.Add(a, uint32(l0)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+648)) = AD + aY3
	aEP = m.G0
	j3 = aEP - 16
	m.G0 = j3
	aEQ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	NF = Fn918(m, aEQ, 1, j3+8)
	a = m.M
	b = m.StepsLeft
	if NF != 0 {
		goto wc
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	aij = *(*int64)(unsafe.Add(a, uint32(j3)+8))
	aik = 1000000000
	ail = base.I64_div_u_s(aij, aik)
	*(*int64)(unsafe.Add(a, uint32(am))) = ail
	aY4 = aij - ail*aik
	*(*uint32)(unsafe.Add(a, uint32(am)+8)) = uint32(aY4)
wd:
	m.G0 = j3 + 16
	aY5 = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aY6 = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = aY5 + aY6*1000000000
	NG = *(*int32)(unsafe.Add(a, uint32(j)+436))
	if NG != 0 {
		goto we
	}
wf:
	dF = j + 760
	aFw = m.G0
	kb = aFw - 16
	m.G0 = kb
	aFx = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	NX = Fn918(m, aFx, 1, kb+8)
	a = m.M
	b = m.StepsLeft
	if NX != 0 {
		goto wg
	}
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = 0
	aim = *(*int64)(unsafe.Add(a, uint32(kb)+8))
	ain = 1000000000
	aio = base.I64_div_u_s(aim, ain)
	*(*int64)(unsafe.Add(a, uint32(dF))) = aio
	aY7 = aim - aio*ain
	*(*uint32)(unsafe.Add(a, uint32(dF)+8)) = uint32(aY7)
wh:
	m.G0 = kb + 16
	aip = 9223372036854775807
	aY8 = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aY9 = *(*int64)(unsafe.Add(a, uint32(j)+760))
	aiq = aY8 + aY9*1000000000
	air = *(*int64)(unsafe.Add(a, uint32(l0)+320))
	ol = aiq - air
	if uint64(aip) <= uint64(ol) {
		goto wi
	}
	ais = ol
wj:
	if 0 < ol {
		goto wk
	}
	ait = ol
wl:
	if uint64(air) < uint64(aiq) {
		goto wm
	}
	AE = ait
wn:
	*(*int64)(unsafe.Add(a, uint32(l0)+488)) = AE
	aZa = *(*int64)(unsafe.Add(a, uint32(l0)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+656)) = AE + aZa
	aFz = m.G0
	kc = aFz - 16
	m.G0 = kc
	aFA = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	NY = Fn918(m, aFA, 1, kc+8)
	a = m.M
	b = m.StepsLeft
	if NY != 0 {
		goto wo
	}
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = 0
	aiu = *(*int64)(unsafe.Add(a, uint32(kc)+8))
	aiv = 1000000000
	aiw = base.I64_div_u_s(aiu, aiv)
	*(*int64)(unsafe.Add(a, uint32(dF))) = aiw
	aZb = aiu - aiw*aiv
	*(*uint32)(unsafe.Add(a, uint32(dF)+8)) = uint32(aZb)
wp:
	m.G0 = kc + 16
	aZc = int64(*(*int32)(unsafe.Add(a, uint32(j)+768)))
	aZd = *(*int64)(unsafe.Add(a, uint32(j)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+336)) = aZc + aZd*1000000000
	aFC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	fU = *(*int32)(unsafe.Add(a, uint32(aFC)))
	sf = *(*int32)(unsafe.Add(a, uint32(fU)+856))
	*(*int32)(unsafe.Add(a, uint32(fU)+856)) = 4
	aFD = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	kd = *(*int32)(unsafe.Add(a, uint32(aFD)))
	aFE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(kd)+4020)), base.Ui32(int32(1))))
	NZ = *(*int32)(unsafe.Add(a, uint32(kd)+944))
	if NZ == 0 {
		goto cC
	}
	aFF = *(*int32)(unsafe.Add(a, uint32(kd)+940))
	N0 = NZ << 2
	ke = aFF
wq:
	aE++
	if aE&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ke)))
	aa = sg + 996
	aFG = m.G0
	kf = aFG - 16
	m.G0 = kf
	aFH = *(*int32)(unsafe.Add(a, uint32(aa)+276))
	N1 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aFI = *(*int32)(unsafe.Add(a, uint32(aa)+256))
	N2 = aFH | (N1 | aFI)
	N3 = 0
	if N2 == N3 {
		goto wr
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if kg != 0 {
		goto ws
	}
	N4 = -1
wt:
	if kg&1 != 0 {
		goto wu
	}
	sh = N4
wv:
	if 16 < uint32(sh) {
		goto bn
	}
	kh = sh
ww:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(sg+1020+kh<<2))) = 0
	if kh == 16 {
		goto bn
	}
	N5 = int32(-2) << (uint(kh) % 32) & kg
	if N5 == 0 {
		goto bn
	}
	N6 = base.I32_ctz(N5)
	if uint32(N6) < 17 {
		kh = N6
		goto ww
	}
bn:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = si
	aFK = *(*int32)(unsafe.Add(a, uint32(aa)+168))
	*(*int32)(unsafe.Add(a, uint32(aa)+168)) = N1
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aFK
	sj = kf + 12
	*(*int32)(unsafe.Add(a, uint32(sj))) = si
	b2 = sg + 1180
	fV = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if fV&131072 != 0 {
		goto wx
	}
	Oi = si
	kj = fV
wy:
	Oj = kj & -2
	if Oj != 0 {
		goto wz
	}
	Ok = -1
wA:
	if kj&1 != 0 {
		goto wB
	}
	sp = Ok
wC:
	if 17 < uint32(sp) {
		goto bo
	}
	dG = Oi
	kk = sp
wD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = b2 + kk<<2
	ap = *(*int32)(unsafe.Add(a, uint32(sq)))
	if ap == 0 {
		km = dG
		goto bp
	}
	aFO = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+157)))
	if aFO == 0 {
		km = dG
		goto bp
	}
	fY = ap
wE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	fZ = kl & -2
	sr = kl & 1
	if sr|base.B2i32(fZ == 0) != 0 {
		goto wF
	}
	aFP = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+157)))
	if aFP != 0 {
		fY = fZ
		goto wE
	}
wF:
	Ol = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	Om = Ol & 1
	if kl&Om != 0 {
		goto wG
	}
	if Om != 0 {
		goto wH
	}
	Oq = fZ
	Or = kl
	Os = sr
	st = Ol
wI:
	*(*int32)(unsafe.Add(a, uint32(st&-2)+12)) = Or
	*(*int32)(unsafe.Add(a, uint32(Oq)+16)) = Os | st
	Ot = 1
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = ap | Ot
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fY | Ot
wJ:
	if dG == 0 {
		goto wK
	}
	aFQ = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	su = -2
	sv = aFQ & su
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+12))
	aFR = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(sv)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = sv
	Ou = aFR & su
	*(*int32)(unsafe.Add(a, uint32(Ou)+12)) = sw
	*(*int32)(unsafe.Add(a, uint32(sw&su)+16)) = sw&1 | Ou
	km = dG
bp:
	if kk == 17 {
		goto bo
	}
	Ov = int32(-2) << (uint(kk) % 32) & kj
	if Ov == 0 {
		goto bo
	}
	Ow = base.I32_ctz(Ov)
	if uint32(Ow) <= 17 {
		dG = km
		kk = Ow
		goto wD
	}
bo:
	Ox = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+72)) = Ox
	f0 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	if f0 == Ox {
		goto dw
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(aa)+168))
	if Oy == 0 {
		goto wL
	}
	aFS = *(*int32)(unsafe.Add(a, uint32(Oy)+16))
	sx = -2
	sy = aFS & sx
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+12))
	aFT = *(*int32)(unsafe.Add(a, uint32(f0)+16))
	*(*int32)(unsafe.Add(a, uint32(sy)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(f0)+16)) = sy
	Oz = aFT & sx
	*(*int32)(unsafe.Add(a, uint32(Oz)+12)) = sz
	*(*int32)(unsafe.Add(a, uint32(sz&sx)+16)) = sz&1 | Oz
dw:
	aFU = 2
	*(*uint8)(unsafe.Add(a, uint32(aa)+292)) = uint8(aFU)
	aFV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aFW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[100]))), base.Ui32(int32(1))))
wM:
	m.G0 = kf + 16
	if base.B2i32(N2 != N3) == 0 {
		goto dx
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ke)))
	kn = f1 + 996
	OA = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+60))
	if OB == 0 {
		goto wN
	}
	aFX = *(*int32)(unsafe.Add(a, uint32(OB)+4))
	OD = -2
	sA = aFX & OD
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = kn
	*(*int32)(unsafe.Add(a, uint32(f1)+996)) = sB
	*(*int32)(unsafe.Add(a, uint32(f1)+1000)) = sA
	*(*int32)(unsafe.Add(a, uint32(sB&OD)+4)) = sB&1 | kn
dx:
	OE = 4
	OF = N0 - OE
	if OF != 0 {
		N0 = OF
		ke = ke + OE
		goto wq
	}
	goto cC
dy:
	m.StepsLeft = b - 1
	Fn10874(m, Mt, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vh:
	rK = Mp - 1
	*(*int32)(unsafe.Add(a, uint32(s)+2260)) = rK
	if rK == 0 {
		goto dz
	}
	rL = rK
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aCM = *(*int32)(unsafe.Add(a, uint32(s)+2256))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(aCM+rL-1))))
	if uint32((rM-127)&255) < 2 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2260)) = rL - 1
	if rM != 0 {
		goto wP
	}
	ahx = *(*int64)(unsafe.Add(a, uint32(s)+1088))
	m.StepsLeft = b - 1
	aCN = Fn914(m, 25349928, aM)
	a = m.M
	b = m.StepsLeft
	aYy = *(*int64)(unsafe.Add(a, uint32(s)+1096))
	ahy = 9223372036854775807
	aYz = int64(*(*int32)(unsafe.Add(a, uint32(aM)+8)))
	aYA = *(*int64)(unsafe.Add(a, uint32(aM)))
	ahz = aYz + aYA*1000000000
	oc = ahz - ahx
	if uint64(ahy) <= uint64(oc) {
		goto wQ
	}
	ahA = oc
wR:
	if 0 < oc {
		goto wS
	}
	ahB = oc
wT:
	if uint64(ahx) < uint64(ahz) {
		goto wU
	}
	ahC = ahB
wV:
	*(*int64)(unsafe.Add(a, uint32(s)+1096)) = aYy + ahC
	Mq = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if Mq == 0 {
		goto wW
	}
	aCQ = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	aCR = int32(*(*uint8)(unsafe.Add(a, uint32(aCQ+Mq-1))))
	m.StepsLeft = b - 1
	aCS = Fn914(m, 25349928, aM)
	a = m.M
	b = m.StepsLeft
	aYD = int64(*(*int32)(unsafe.Add(a, uint32(aM)+8)))
	aYE = *(*int64)(unsafe.Add(a, uint32(aM)))
	Aw = aYD + aYE*1000000000
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if aCR == 127 {
		goto wX
	}
	if fJ == 0 {
		goto wY
	}
	aCT = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(aCT+fJ-1))))
	if 127 <= uint32(rN) {
		Mt = rN
		goto dy
	}
	ahD = *(*int64)(unsafe.Add(a, uint32(s - -64 + rN<<3)))
	if uint64(ahD) <= uint64(Aw) {
		goto wZ
	}
	aCU = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(aCU)
	jC = fJ
	od = ahD
bq:
	aCV = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	aCW = 0
	*(*uint8)(unsafe.Add(a, uint32(aCV+jC))) = uint8(aCW)
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = od
	aCX = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = aCX + 1
w0:
	Mr = *(*int32)(unsafe.Add(a, uint32(s)+2260))
	if Mr != 0 {
		rL = Mr
		goto wO
	}
dz:
	m.G0 = aM + 16
	goto ak
wP:
	m.StepsLeft = b - 1
	Fn3730(m, s, rM)
	a = m.M
	b = m.StepsLeft
	goto w0
wQ:
	ahA = ahy
	goto wR
wS:
	ahB = int64(-9223372036854775807 - 1)
	goto wT
wU:
	ahC = ahA
	goto wV
wW:
	m.StepsLeft = b - 1
	aCO = Fn914(m, 25349928, aM)
	a = m.M
	b = m.StepsLeft
	aYB = int64(*(*int32)(unsafe.Add(a, uint32(aM)+8)))
	aYC = *(*int64)(unsafe.Add(a, uint32(aM)))
	aCP = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	jC = aCP
	od = aYB + aYC*1000000000
	goto bq
wX:
	jC = fJ
	od = Aw
	goto bq
wY:
	Mt = 127
	goto dy
wZ:
	jC = fJ
	od = Aw
	goto bq
vw:
	aC0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC0+40))) = Mu
	goto vx
vy:
	ahK = ahH
	goto vz
vA:
	ahL = int64(-9223372036854775807 - 1)
	goto vB
vC:
	Ax = ahK
	goto vD
vE:
	aC3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC3+40))) = Mv
	goto vF
dt:
	if dC == jF {
		jJ = dC
		goto bm
	}
	MC = dC + 4
	if MC == jF {
		jJ = dC
		goto bm
	}
	jH = MC
	jI = dC
w1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MD = *(*int32)(unsafe.Add(a, uint32(jH)))
	aC7 = *(*int32)(unsafe.Add(a, uint32(MD)))
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC7)+36))
	m.StepsLeft = b - 1
	aC9 = m.T0[aC8].(func(*base.Module, int32, int32) int32)(m, MD, j+392)
	a = m.M
	b = m.StepsLeft
	if aC9 == 0 {
		goto w2
	}
	rP = jI
w3:
	ME = jH + 4
	if ME != jF {
		jH = ME
		jI = rP
		goto w1
	}
	jJ = rP
	goto bm
w2:
	aDa = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = aDa
	rP = jI + 4
	goto w3
vH:
	aDe = m.G1
	*(*int32)(unsafe.Add(a, uint32(aDe+40))) = MH
	goto vI
vJ:
	ahV = ahS
	goto vK
vL:
	ahW = int64(-9223372036854775807 - 1)
	goto vM
vN:
	Ay = ahV
	goto vO
vP:
	aDh = m.G1
	*(*int32)(unsafe.Add(a, uint32(aDh+40))) = MI
	goto vQ
du:
	MO = MK + rQ
	if rR == MO {
		goto dv
	}
	jO = rR
w4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(jP)+1952)) = eg
	*(*int64)(unsafe.Add(a, uint32(jP)+1944)) = eg
	*(*int64)(unsafe.Add(a, uint32(jP)+1936)) = eg
	*(*int64)(unsafe.Add(a, uint32(jP)+1928)) = eg
	MP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int64)(unsafe.Add(a, uint32(MP)+1968)) = eg
	*(*int64)(unsafe.Add(a, uint32(MP)+1960)) = eg
	MQ = jO + 4
	if MQ != MO {
		jO = MQ
		goto w4
	}
	goto dv
vS:
	aDo = m.G1
	*(*int32)(unsafe.Add(a, uint32(aDo+40))) = MR
	goto vT
vU:
	ah6 = ah3
	goto vV
vW:
	ah7 = int64(-9223372036854775807 - 1)
	goto vX
vY:
	Az = ah6
	goto vZ
v0:
	aDr = m.G1
	*(*int32)(unsafe.Add(a, uint32(aDr+40))) = MS
	goto v1
v2:
	rS = MT
w5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDs = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = aDs
	MU = 0
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rS)))))
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(MU)
	an = fK & -8
	rT = *(*int32)(unsafe.Add(a, uint32(an)))
	aDt = *(*int32)(unsafe.Add(a, uint32(rT)))
	MV = *(*int32)(unsafe.Add(a, uint32(aDt)))
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+8))
	if MW == MU {
		fL = rT
		goto dA
	}
	aDu = *(*int32)(unsafe.Add(a, uint32(MW)+36))
	if aDu == 0 {
		fL = rT
		goto dA
	}
	MX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+80)))
	if 256 <= uint32(MX) {
		goto w6
	}
w7:
	aDw = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	aDx = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+81)) = uint8(aDx)
	*(*uint8)(unsafe.Add(a, uint32(A)+80)) = uint8(base.B2i32(aDw != 0))
	aDy = *(*int32)(unsafe.Add(a, uint32(MV)+8))
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)+36))
	m.StepsLeft = b - 1
	m.T0[aDz].(func(*base.Module, int32, int32))(m, A, an)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(A)+80)) = uint16(MX)
	aDA = *(*int32)(unsafe.Add(a, uint32(an)))
	fL = aDA
dA:
	rU = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if rU&16 == 0 {
		goto dB
	}
	jS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if base.B2i32(jS == 25516576)|base.B2i32(jS == 25516600) != 0 {
		dE = rU
		fM = fL
		goto dC
	}
	MY = *(*int32)(unsafe.Add(a, uint32(jS-12)))
	if MY == 0 {
		dE = rU
		fM = fL
		goto dC
	}
	MZ = MY << 3
	bW = jS
w8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int64)(unsafe.Add(a, uint32(bW)))
	if uint64(oh) < 18446743571198377984 {
		goto al
	}
	bX = base.I32_wrap_i64(oh)
	aDB = int32(*(*uint8)(unsafe.Add(a, uint32(bX&-1048576)+8)))
	if aDB != 4 {
		goto al
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if M0&1 != 0 {
		goto w9
	}
	AA = oh & -4294967296
	if AA != -502511173632 {
		goto xa
	}
	m.StepsLeft = b - 1
	aDK = Fn3791(m, A, bX)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bW))) = base.I64_extend_i32_u(aDK) | -502511173632
am:
	M3 = 8
	M4 = MZ - M3
	if M4 != 0 {
		MZ = M4
		bW = bW + M3
		goto w8
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(an)))
	aDM = *(*int32)(unsafe.Add(a, uint32(M5)+4))
	dE = aDM
	fM = M5
dC:
	M6 = 48
	if dE&M6 == M6 {
		goto xb
	}
	M7 = 1023
	M8 = int32(uint32(dE)>>11) & M7
	if M8 != M7 {
		rW = dE
		cC = M8
		goto dD
	}
	aDP = *(*int32)(unsafe.Add(a, uint32(fM)))
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDP)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aDQ+5))))
	jU = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	if jU == 0 {
		rV = jT
		goto dE
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	M9 = aDR&15 - 1
	aDS = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	if aDS&8 != 0 {
		goto xc
	}
	aDU = *(*int32)(unsafe.Add(a, uint32(jU+M9<<2)+44))
	Na = aDU
xd:
	Nb = int32(uint32(Na) >> 8)
	if Nb == 16777215 {
		rV = jT
		goto dE
	}
	Nc = Nb + 1
	if uint32(jT) < uint32(Nc) {
		goto xe
	}
	Nd = jT
xf:
	rV = Nd
dE:
	aDV = *(*int32)(unsafe.Add(a, uint32(an)))
	aDW = *(*int32)(unsafe.Add(a, uint32(aDV)+4))
	rW = aDW
	cC = rV
dD:
	fN = int32(uint32(rW)>>6) & 31
	rX = 0
	if base.B2i32(fN == rX)|base.B2i32(cC == rX) == rX {
		goto xg
	}
xh:
	if uint32(cC) <= uint32(fN) {
		goto dB
	}
	Nl = 3
	aD8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Nm = cC<<(uint(Nl)%32) - fN<<(uint(Nl)%32)
	b0 = aD8
xi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b0)))
	if uint64(oj) < 18446743571198377984 {
		goto an
	}
	b1 = base.I32_wrap_i64(oj)
	aD9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1&-1048576)+8)))
	if aD9 != 4 {
		goto an
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if Nn&1 != 0 {
		goto xj
	}
	AC = oj & -4294967296
	if AC != -502511173632 {
		goto xk
	}
	m.StepsLeft = b - 1
	aEi = Fn3791(m, A, b1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b0))) = base.I64_extend_i32_u(aEi) | -502511173632
ao:
	Nq = 8
	Nr = Nm - Nq
	if Nr != 0 {
		Nm = Nr
		b0 = b0 + Nq
		goto xi
	}
dB:
	aEk = *(*int32)(unsafe.Add(a, uint32(fK&-1048576)))
	if aEk != 0 {
		goto ap
	}
	aEl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if aEl&1 == 0 {
		goto ap
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aEm = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[90])))
	if aEm == an {
		goto ap
	}
	jV = fK & -4096
	Ns = *(*int32)(unsafe.Add(a, uint32(jV)+16))
	if Ns == 25952916 {
		goto xl
	}
	NB = Ns
xm:
	NC = NB + int32(uint32(fK)>>6)&60
	aEL = *(*int32)(unsafe.Add(a, uint32(NC)+8))
	*(*int32)(unsafe.Add(a, uint32(NC)+8)) = int32(int64(aEL) | int64(int32(1)<<(uint(int32(uint32(fK)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[90]))) = an
ap:
	ND = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if ND != 0 {
		rS = ND
		goto w5
	}
	goto v3
w6:
	aDv = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+81)) = uint8(aDv)
	goto w7
al:
	goto am
w9:
	aDC = 0
	M1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)))))
	*(*int64)(unsafe.Add(a, uint32(bW))) = base.I64_extend_i32_u(M1&-8) | oh&-4294967296
	aDD = *(*int32)(unsafe.Add(a, uint32(M1&-1048576)))
	if aDD == aDC {
		goto al
	}
	aDE = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(aDE)
	goto am
xn:
	m.StepsLeft = b - 1
	aDL = Fn3789(m, A, bX)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bW))) = base.I64_extend_i32_u(aDL) | -493921239040
	goto al
xa:
	if AA == -489626271744 {
		m.StepsLeft = b - 1
		aDJ = Fn3786(m, A, bX)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(bW))) = base.I64_extend_i32_u(aDJ) | -489626271744
		goto am
	}
	if AA != -498216206336 {
		goto xn
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(M0)))
	aDG = *(*int32)(unsafe.Add(a, uint32(aDF)))
	if aDG == 25377512 {
		goto xo
	}
	m.StepsLeft = b - 1
	aDI = Fn3784(m, A, bX)
	a = m.M
	b = m.StepsLeft
	M2 = aDI
xp:
	*(*int64)(unsafe.Add(a, uint32(bW))) = base.I64_extend_i32_u(M2) | -498216206336
	goto am
xo:
	m.StepsLeft = b - 1
	aDH = Fn3783(m, A, bX)
	a = m.M
	b = m.StepsLeft
	M2 = aDH
	goto xp
xb:
	aDN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aDO = *(*int32)(unsafe.Add(a, uint32(aDN-12)))
	rW = dE
	cC = aDO
	goto dD
xc:
	aDT = int32(*(*uint16)(unsafe.Add(a, uint32(jU+M9<<1)+36)))
	Na = aDT
	goto xd
xe:
	Nd = Nc
	goto xf
xg:
	if uint32(cC) < uint32(fN) {
		goto xq
	}
	Ne = fN
xr:
	Nf = Ne << 3
	bY = an + 16
xs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = *(*int64)(unsafe.Add(a, uint32(bY)))
	if uint64(oi) < 18446743571198377984 {
		goto aq
	}
	bZ = base.I32_wrap_i64(oi)
	aDX = int32(*(*uint8)(unsafe.Add(a, uint32(bZ&-1048576)+8)))
	if aDX != 4 {
		goto aq
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if Ng&1 != 0 {
		goto xt
	}
	AB = oi & -4294967296
	if AB != -502511173632 {
		goto xu
	}
	m.StepsLeft = b - 1
	aD6 = Fn3791(m, A, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(aD6) | -502511173632
ar:
	Nj = 8
	Nk = Nf - Nj
	if Nk != 0 {
		Nf = Nk
		bY = bY + Nj
		goto xs
	}
	goto xh
xq:
	Ne = cC
	goto xr
aq:
	goto ar
xt:
	aDY = 0
	Nh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)))))
	*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(Nh&-8) | oi&-4294967296
	aDZ = *(*int32)(unsafe.Add(a, uint32(Nh&-1048576)))
	if aDZ == aDY {
		goto aq
	}
	aD0 = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(aD0)
	goto ar
xv:
	m.StepsLeft = b - 1
	aD7 = Fn3789(m, A, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(aD7) | -493921239040
	goto aq
xu:
	if AB == -489626271744 {
		m.StepsLeft = b - 1
		aD5 = Fn3786(m, A, bZ)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(aD5) | -489626271744
		goto ar
	}
	if AB != -498216206336 {
		goto xv
	}
	aD1 = *(*int32)(unsafe.Add(a, uint32(Ng)))
	aD2 = *(*int32)(unsafe.Add(a, uint32(aD1)))
	if aD2 == 25377512 {
		goto xw
	}
	m.StepsLeft = b - 1
	aD4 = Fn3784(m, A, bZ)
	a = m.M
	b = m.StepsLeft
	Ni = aD4
xx:
	*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(Ni) | -498216206336
	goto ar
xw:
	m.StepsLeft = b - 1
	aD3 = Fn3783(m, A, bZ)
	a = m.M
	b = m.StepsLeft
	Ni = aD3
	goto xx
an:
	goto ao
xj:
	aEa = 0
	No = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)))))
	*(*int64)(unsafe.Add(a, uint32(b0))) = base.I64_extend_i32_u(No&-8) | oj&-4294967296
	aEb = *(*int32)(unsafe.Add(a, uint32(No&-1048576)))
	if aEb == aEa {
		goto an
	}
	aEc = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(aEc)
	goto ao
xy:
	m.StepsLeft = b - 1
	aEj = Fn3789(m, A, b1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b0))) = base.I64_extend_i32_u(aEj) | -493921239040
	goto an
xk:
	if AC == -489626271744 {
		m.StepsLeft = b - 1
		aEh = Fn3786(m, A, b1)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(b0))) = base.I64_extend_i32_u(aEh) | -489626271744
		goto ao
	}
	if AC != -498216206336 {
		goto xy
	}
	aEd = *(*int32)(unsafe.Add(a, uint32(Nn)))
	aEe = *(*int32)(unsafe.Add(a, uint32(aEd)))
	if aEe == 25377512 {
		goto xz
	}
	m.StepsLeft = b - 1
	aEg = Fn3784(m, A, b1)
	a = m.M
	b = m.StepsLeft
	Np = aEg
xA:
	*(*int64)(unsafe.Add(a, uint32(b0))) = base.I64_extend_i32_u(Np) | -498216206336
	goto ao
xz:
	m.StepsLeft = b - 1
	aEf = Fn3783(m, A, b1)
	a = m.M
	b = m.StepsLeft
	Np = aEf
	goto xA
xl:
	aEn = *(*int32)(unsafe.Add(a, uint32(jV&-1048576)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(aEn)))
	aEo = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[91])))
	if aEo == 0 {
		goto xB
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[92])))
	aEp = *(*int32)(unsafe.Add(a, uint32(jW)+32))
	if uint32(aEp) <= 71 {
		goto xC
	}
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	if jX == 0 {
		goto dF
	}
	rY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	rZ = (0-rY)&7 + rY
	r0 = rZ + 72
	aEr = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	if base.B2i32(uint32(aEr) < uint32(r0))|base.B2i32(uint32(r0) < uint32(rY)) != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = r0
	if rZ != 0 {
		fQ = rZ
		goto xD
	}
dF:
	m.StepsLeft = b - 1
	aEs = Fn2611(m, jW, 72)
	a = m.M
	b = m.StepsLeft
	r1 = aEs
xE:
	if r1 == 0 {
		goto xF
	}
	fQ = r1
xD:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = jV
	base.MemoryFill(m, fQ+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(jV)+16)) = fQ
	jY = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[92])))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if jZ != 0 {
		goto xG
	}
xH:
	aEu = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	if aEu == 0 {
		goto as
	}
	aEv = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = aEv
dG:
	Nt = 0
	if j0 != 0 {
		goto xI
	}
	Nx = Nt
xJ:
	aEx = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[93])))
	if uint32(Nx) < uint32(aEx) {
		goto as
	}
	aEy = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[94]))))
	if aEy == 0 {
		goto xK
	}
xL:
	bx = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[77])))
	Nz = *(*int32)(unsafe.Add(a, uint32(bx)+144))
	aEB = *(*int32)(unsafe.Add(a, uint32(Nz)))
	aEC = *(*int32)(unsafe.Add(a, uint32(aEB)+968))
	if aEC == 3 {
		goto as
	}
	aED = *(*int32)(unsafe.Add(a, uint32(bx)+204))
	if aED != 99 {
		goto as
	}
	aEE = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx)+208)) = aEE
	aEF = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	r3 = aEF - 1
	NA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if uint32(NA) <= uint32(r3) {
		goto xM
	}
	aEG = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG+r3<<2)))
	*(*int32)(unsafe.Add(a, uint32(bx)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bx))) = aEH - -1048576
	aEI = *(*int32)(unsafe.Add(a, uint32(Nz)))
	r4 = *(*int32)(unsafe.Add(a, uint32(aEI)+68))
	aEJ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r4)+1260)), base.Ui32(int32(1))))
	aEK = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r4)+1276)), uint32(aEK))
	m.StepsLeft = b - 1
	Fn7353(m, r4)
	a = m.M
	b = m.StepsLeft
as:
	r5 = fQ
xN:
	if r5 == 0 {
		goto ap
	}
	NB = r5
	goto xm
xB:
	r5 = 0
	goto xN
xM:
	m.StepsLeft = b - 1
	Fn10874(m, r3, NA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xF:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xC:
	m.StepsLeft = b - 1
	aEq = Fn2612(m, jW, 72)
	a = m.M
	b = m.StepsLeft
	r1 = aEq
	goto xE
xG:
	r2 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if r2 != jZ {
		j0 = r2
		goto dG
	}
	aEt = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	if aEt != jZ+16 {
		j0 = r2
		goto dG
	}
	goto xH
xI:
	j1 = j0
	Nu = Nt
xO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aEw = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	Nv = aEw + (Nu - j1) - 16
	Nw = *(*int32)(unsafe.Add(a, uint32(j1)))
	if Nw != 0 {
		j1 = Nw
		Nu = Nv
		goto xO
	}
	Nx = Nv
	goto xJ
xK:
	Ny = 1
	*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[94]))) = uint8(Ny)
	aEz = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[95])))
	aEA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aEz)+2284)), base.Ui32(Ny)))
	goto xL
v4:
	aEO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aEO+40))) = NE
	goto v5
v6:
	aih = aie
	goto v7
v8:
	aii = int64(-9223372036854775807 - 1)
	goto v9
wa:
	AD = aih
	goto wb
wc:
	aER = m.G1
	*(*int32)(unsafe.Add(a, uint32(aER+40))) = NF
	goto wd
we:
	r6 = NG
xP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aES = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+436)) = aES
	aET = 0
	aEU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r6)))))
	by = aEU & -8
	ao = j + 392
	*(*uint8)(unsafe.Add(a, uint32(ao)+83)) = uint8(aET)
	NH = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+80)))
	if 256 <= uint32(NH) {
		goto xQ
	}
xR:
	NI = by & -1048576
	aEW = *(*int32)(unsafe.Add(a, uint32(NI)))
	aEX = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+81)) = uint8(aEX)
	*(*uint8)(unsafe.Add(a, uint32(ao)+80)) = uint8(base.B2i32(aEW != 0))
	NJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if NJ&32 != 0 {
		goto xS
	}
	if NJ&16 != 0 {
		goto G
	}
	aEY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aEZ = *(*int32)(unsafe.Add(a, uint32(aEY)+24))
	m.StepsLeft = b - 1
	aE0 = m.T0[aEZ].(func(*base.Module, int32, int32, int32) int32)(m, ao, by+8, 8524488)
	a = m.M
	b = m.StepsLeft
	NK = 8524476
xT:
	aE1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aE2 = *(*int32)(unsafe.Add(a, uint32(aE1)+24))
	m.StepsLeft = b - 1
	aE3 = m.T0[aE2].(func(*base.Module, int32, int32, int32) int32)(m, ao, by+12, NK)
	a = m.M
	b = m.StepsLeft
	aE4 = *(*int32)(unsafe.Add(a, uint32(NI)))
	if aE4 != 0 {
		goto G
	}
	aE5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	if aE5&1 == 0 {
		goto G
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aE6 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[90])))
	if by == aE6 {
		goto G
	}
	j4 = by & -4096
	NL = *(*int32)(unsafe.Add(a, uint32(j4)+16))
	if NL == 25952916 {
		goto xU
	}
	NU = NL
xV:
	NV = NU + int32(uint32(by)>>6)&60
	aFv = *(*int32)(unsafe.Add(a, uint32(NV)+8))
	*(*int32)(unsafe.Add(a, uint32(NV)+8)) = int32(int64(aFv) | int64(int32(1)<<(uint(int32(uint32(by)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[90]))) = by
G:
	*(*uint16)(unsafe.Add(a, uint32(ao)+80)) = uint16(NH)
	NW = *(*int32)(unsafe.Add(a, uint32(j)+436))
	if NW != 0 {
		r6 = NW
		goto xP
	}
	goto wf
xQ:
	aEV = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+81)) = uint8(aEV)
	goto xR
xS:
	NK = 8505363
	goto xT
xU:
	aE7 = *(*int32)(unsafe.Add(a, uint32(j4&-1048576)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(aE7)))
	aE8 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[91])))
	if aE8 == 0 {
		goto xW
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[92])))
	aE9 = *(*int32)(unsafe.Add(a, uint32(j5)+32))
	if uint32(aE9) <= 71 {
		goto xX
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	if j6 == 0 {
		goto dH
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	r8 = (0-r7)&7 + r7
	r9 = r8 + 72
	aFb = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	if base.B2i32(uint32(aFb) < uint32(r9))|base.B2i32(uint32(r9) < uint32(r7)) != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = r9
	if r8 != 0 {
		fT = r8
		goto xY
	}
dH:
	m.StepsLeft = b - 1
	aFc = Fn2611(m, j5, 72)
	a = m.M
	b = m.StepsLeft
	sa = aFc
xZ:
	if sa == 0 {
		goto x0
	}
	fT = sa
xY:
	*(*int32)(unsafe.Add(a, uint32(fT))) = j4
	base.MemoryFill(m, fT+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(j4)+16)) = fT
	j7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[92])))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	if j8 != 0 {
		goto x1
	}
x2:
	aFe = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	if aFe == 0 {
		goto at
	}
	aFf = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = aFf
dI:
	NM = 0
	if j9 != 0 {
		goto x3
	}
	NQ = NM
x4:
	aFh = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[93])))
	if uint32(NQ) < uint32(aFh) {
		goto at
	}
	aFi = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[94]))))
	if aFi == 0 {
		goto x5
	}
x6:
	bz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[77])))
	NS = *(*int32)(unsafe.Add(a, uint32(bz)+144))
	aFl = *(*int32)(unsafe.Add(a, uint32(NS)))
	aFm = *(*int32)(unsafe.Add(a, uint32(aFl)+968))
	if aFm == 3 {
		goto at
	}
	aFn = *(*int32)(unsafe.Add(a, uint32(bz)+204))
	if aFn != 99 {
		goto at
	}
	aFo = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz)+208)) = aFo
	aFp = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	sc = aFp - 1
	NT = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if uint32(NT) <= uint32(sc) {
		goto x7
	}
	aFq = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aFr = *(*int32)(unsafe.Add(a, uint32(aFq+sc<<2)))
	*(*int32)(unsafe.Add(a, uint32(bz)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(bz))) = aFr - -1048576
	aFs = *(*int32)(unsafe.Add(a, uint32(NS)))
	sd = *(*int32)(unsafe.Add(a, uint32(aFs)+68))
	aFt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(sd)+1260)), base.Ui32(int32(1))))
	aFu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(sd)+1276)), uint32(aFu))
	m.StepsLeft = b - 1
	Fn7353(m, sd)
	a = m.M
	b = m.StepsLeft
at:
	se = fT
x8:
	if se == 0 {
		goto G
	}
	NU = se
	goto xV
xW:
	se = 0
	goto x8
x7:
	m.StepsLeft = b - 1
	Fn10874(m, sc, NT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x0:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xX:
	m.StepsLeft = b - 1
	aFa = Fn2612(m, j5, 72)
	a = m.M
	b = m.StepsLeft
	sa = aFa
	goto xZ
x1:
	sb = *(*int32)(unsafe.Add(a, uint32(j7)))
	if sb != j8 {
		j9 = sb
		goto dI
	}
	aFd = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	if aFd != j8+16 {
		j9 = sb
		goto dI
	}
	goto x2
x3:
	ka = j9
	NN = NM
x9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFg = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	NO = aFg + (NN - ka) - 16
	NP = *(*int32)(unsafe.Add(a, uint32(ka)))
	if NP != 0 {
		ka = NP
		NN = NO
		goto x9
	}
	NQ = NO
	goto x4
x5:
	NR = 1
	*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[94]))) = uint8(NR)
	aFj = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[95])))
	aFk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aFj)+2284)), base.Ui32(NR)))
	goto x6
wg:
	aFy = m.G1
	*(*int32)(unsafe.Add(a, uint32(aFy+40))) = NX
	goto wh
wi:
	ais = aip
	goto wj
wk:
	ait = int64(-9223372036854775807 - 1)
	goto wl
wm:
	AE = ais
	goto wn
wo:
	aFB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aFB+40))) = NY
	goto wp
wr:
	aFJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+292)) = uint8(aFJ)
	goto wM
ws:
	N4 = base.I32_ctz(kg)
	goto wt
wu:
	sh = 0
	goto wv
wx:
	bA = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	if bA == 0 {
		goto ya
	}
	aFL = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+157)))
	if aFL == 0 {
		goto yb
	}
	fW = bA
yc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = ki & -2
	sk = ki & 1
	if sk|base.B2i32(fX == 0) != 0 {
		goto yd
	}
	aFM = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+157)))
	if aFM != 0 {
		fW = fX
		goto yc
	}
yd:
	N7 = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	N8 = N7 & 1
	if ki&N8 != 0 {
		goto ye
	}
	if N8 != 0 {
		goto yf
	}
	Oc = fX
	Od = ki
	Oe = sk
	sm = N7
yg:
	*(*int32)(unsafe.Add(a, uint32(sm&-2)+12)) = Od
	*(*int32)(unsafe.Add(a, uint32(Oc)+16)) = Oe | sm
	Of = 1
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = bA | Of
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = fW | Of
	aFN = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	Og = aFN
yh:
	*(*int32)(unsafe.Add(a, uint32(sj))) = bA
	sn = bA
	so = Og
dJ:
	Oh = so & -131073
	*(*int32)(unsafe.Add(a, uint32(b2)+72)) = Oh
	Oi = sn
	kj = Oh
	goto wy
ya:
	sn = 0
	so = fV
	goto dJ
yb:
	sn = 0
	so = fV
	goto dJ
ye:
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = 0
	Og = fV
	goto yh
yf:
	if sk != 0 {
		goto yi
	}
	N9 = fX
yj:
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = N9
	sl = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	Oa = 1
	Ob = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	Oc = sl & -2
	Od = sl | Ob&Oa
	Oe = sl & Oa
	sm = Ob
	goto yg
yi:
	N9 = 0
	goto yj
wz:
	Ok = base.I32_ctz(Oj)
	goto wA
wB:
	sp = 0
	goto wC
wG:
	*(*int32)(unsafe.Add(a, uint32(sq))) = 0
	goto wJ
wH:
	if sr != 0 {
		goto yk
	}
	On = fZ
yl:
	*(*int32)(unsafe.Add(a, uint32(sq))) = On
	ss = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	Oo = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	Op = 1
	Oq = ss & -2
	Or = ss | Oo&Op
	Os = ss & Op
	st = Oo
	goto wI
yk:
	On = 0
	goto yl
wK:
	*(*int32)(unsafe.Add(a, uint32(sj))) = ap
	km = ap
	goto bp
wL:
	*(*int32)(unsafe.Add(a, uint32(aa)+168)) = f0
	goto dw
wN:
	OC = kn | 1
	*(*int32)(unsafe.Add(a, uint32(f1)+1000)) = OC
	*(*int32)(unsafe.Add(a, uint32(f1)+996)) = OC
	*(*int32)(unsafe.Add(a, uint32(OA)+60)) = kn
	goto dx
dK:
	if bD != 0 {
		goto ym
	}
yn:
	aIc = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	dL = *(*int32)(unsafe.Add(a, uint32(aIc)))
	aId = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dL)+4020)), base.Ui32(int32(1))))
	RE = *(*int32)(unsafe.Add(a, uint32(dL)+944))
	RF = RE << 2
	tG = *(*int32)(unsafe.Add(a, uint32(dL)+940))
	if RE == 0 {
		tH = tG
		goto dL
	}
	RG = RF
	kJ = tG
yo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIe = *(*int32)(unsafe.Add(a, uint32(kJ)))
	aIf = int32(*(*uint8)(unsafe.Add(a, uint32(aIe)+16)))
	if aIf != 1 {
		tH = kJ
		goto dL
	}
	RH = 4
	RI = RG - RH
	if RI != 0 {
		RG = RI
		kJ = kJ + RH
		goto yo
	}
	i = l0
	wk = l1
	l3 = l2
	w = j
	wl = dL
	at = cZ
	wm = fU
	wn = sf
	wo = et
	wp = eu
	wq = oQ
	wr = hv
dM:
	aMl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(wl)+4020)), base.Ui32(int32(1))))
	XW = *(*int32)(unsafe.Add(a, uint32(i)+848))
	ws = *(*int32)(unsafe.Add(a, uint32(i)+844))
	*(*int64)(unsafe.Add(a, uint32(i)+848)) = 0
	XX = i + 844
	*(*int32)(unsafe.Add(a, uint32(XX))) = 4
	if XW != 0 {
		goto yp
	}
yq:
	X4 = *(*int32)(unsafe.Add(a, uint32(i)+860))
	wu = *(*int32)(unsafe.Add(a, uint32(i)+856))
	*(*int64)(unsafe.Add(a, uint32(i)+860)) = 0
	X5 = i + 856
	*(*int32)(unsafe.Add(a, uint32(X5))) = 4
	if X4 != 0 {
		goto yr
	}
ys:
	if wu != 4 {
		goto yt
	}
yu:
	if ws != 4 {
		goto yv
	}
yw:
	aMG = *(*int32)(unsafe.Add(a, uint32(i)+144))
	ww = *(*int32)(unsafe.Add(a, uint32(aMG)))
	aMH = *(*int32)(unsafe.Add(a, uint32(ww)+856))
	*(*int32)(unsafe.Add(a, uint32(ww)+856)) = 1
	wx = *(*int32)(unsafe.Add(a, uint32(i)+1016))
	Yc = *(*int32)(unsafe.Add(a, uint32(i)+1020))
	Yd = Yc << 2
	l4 = wx + Yd
	if Yc == 0 {
		dZ = wx
		goto dN
	}
	Ye = Yd
	l5 = wx
yx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(l5)))
	aMI = *(*int32)(unsafe.Add(a, uint32(Yf)))
	aMJ = *(*int32)(unsafe.Add(a, uint32(aMI)+40))
	m.StepsLeft = b - 1
	aMK = m.T0[aMJ].(func(*base.Module, int32) int32)(m, Yf)
	a = m.M
	b = m.StepsLeft
	if aMK != 0 {
		dZ = l5
		goto dN
	}
	Yg = 4
	Yh = Ye - Yg
	if Yh != 0 {
		Ye = Yh
		l5 = l5 + Yg
		goto yx
	}
	l8 = l4
br:
	Yl = *(*int32)(unsafe.Add(a, uint32(i)+1020))
	aMP = *(*int32)(unsafe.Add(a, uint32(i)+1016))
	Ym = 2
	*(*int32)(unsafe.Add(a, uint32(i)+1020)) = Yl - (aMP+Yl<<(uint(Ym)%32)-l8)>>(uint(Ym)%32)
	*(*int32)(unsafe.Add(a, uint32(ww)+856)) = aMH
	wz = 0
	aMQ = *(*int32)(unsafe.Add(a, uint32(i)+144))
	R = *(*int32)(unsafe.Add(a, uint32(aMQ)))
	cP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	aMR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))))
	if cP != 0 {
		goto yy
	}
	l9 = wz
yz:
	wA = cP + l9<<2
	ma = wA + l9<<4
	if cP == 0 {
		goto yA
	}
	aMS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1 < uint32(aMS) {
		gL = wA
		mb = cP
		goto bs
	}
	gJ = l9<<2 + cP + 16
	gK = cP + 4
yB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ma) <= uint32(gJ) {
		gL = gJ
		mb = gK
		goto bs
	}
	aMT = *(*int32)(unsafe.Add(a, uint32(gK)))
	if uint32(aMT) < 2 {
		gJ = gJ + 16
		gK = gK + 4
		goto yB
	}
	gL = gJ
	mb = gK
bs:
	if gL != ma {
		goto yC
	}
	Yp = wz
yD:
	Yq = R + 23936
	Yr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	if Yr == 0 {
		goto yE
	}
	Yt = Yr << 2
	if 12 <= uint32(Yt) {
		goto yF
	}
	wC = 4
yG:
	aM7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	if aM7 == 0 {
		goto bt
	}
	aM8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))))
	if int32(uint32(wC)>>(uint(32-aM8)%32)) != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	aM9 = Fn1409(m, Yq, wC)
	a = m.M
	b = m.StepsLeft
bt:
	if Yp == 0 {
		goto bu
	}
	aNa = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	Yv = aNa << 2
	if 12 <= uint32(Yv) {
		goto yH
	}
	wD = 4
yI:
	aNc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	if aNc == 0 {
		goto bu
	}
	aNd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))))
	if int32(uint32(wD)>>(uint(32-aNd)%32)) != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	aNe = Fn1409(m, Yq, wD)
	a = m.M
	b = m.StepsLeft
bu:
	*(*int32)(unsafe.Add(a, uint32(wm)+856)) = wn
	d0 = w + 760
	aNf = m.G0
	mf = aNf - 16
	m.G0 = mf
	aNg = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Yx = Fn918(m, aNg, 1, mf+8)
	a = m.M
	b = m.StepsLeft
	if Yx != 0 {
		goto yJ
	}
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = 0
	aiX = *(*int64)(unsafe.Add(a, uint32(mf)+8))
	aiY = 1000000000
	aiZ = base.I64_div_u_s(aiX, aiY)
	*(*int64)(unsafe.Add(a, uint32(d0))) = aiZ
	aZE = aiX - aiZ*aiY
	*(*uint32)(unsafe.Add(a, uint32(d0)+8)) = uint32(aZE)
yK:
	m.G0 = mf + 16
	ai0 = 9223372036854775807
	aZF = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZG = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ai1 = aZF + aZG*1000000000
	ai2 = *(*int64)(unsafe.Add(a, uint32(i)+336))
	om = ai1 - ai2
	if uint64(ai0) <= uint64(om) {
		goto yL
	}
	ai3 = om
yM:
	if 0 < om {
		goto yN
	}
	ai4 = om
yO:
	if uint64(ai2) < uint64(ai1) {
		goto yP
	}
	AJ = ai4
yQ:
	*(*int64)(unsafe.Add(a, uint32(i)+504)) = AJ
	aZH = *(*int64)(unsafe.Add(a, uint32(i)+672))
	*(*int64)(unsafe.Add(a, uint32(i)+672)) = AJ + aZH
	aNi = m.G0
	mg = aNi - 16
	m.G0 = mg
	aNj = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Yy = Fn918(m, aNj, 1, mg+8)
	a = m.M
	b = m.StepsLeft
	if Yy != 0 {
		goto yR
	}
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = 0
	ai5 = *(*int64)(unsafe.Add(a, uint32(mg)+8))
	ai6 = 1000000000
	ai7 = base.I64_div_u_s(ai5, ai6)
	*(*int64)(unsafe.Add(a, uint32(d0))) = ai7
	aZI = ai5 - ai7*ai6
	*(*uint32)(unsafe.Add(a, uint32(d0)+8)) = uint32(aZI)
yS:
	m.G0 = mg + 16
	aZJ = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZK = *(*int64)(unsafe.Add(a, uint32(w)+760))
	*(*int64)(unsafe.Add(a, uint32(i)+344)) = aZJ + aZK*1000000000
	aNl = m.G0
	h = aNl - 144
	m.G0 = h
	aNm = *(*int32)(unsafe.Add(a, uint32(at)+68))
	Yz = *(*int32)(unsafe.Add(a, uint32(aNm)+132))
	if Yz == 0 {
		goto bv
	}
	mh = Yz
yT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNn = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+34)))
	if aNn == 0 {
		goto yU
	}
	YB = h + 128
	YC = h + 120
	cf = mh
yV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(wE)
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = wE
	YD = h + 4
	aNo = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+36)))
	if aNo&1 == wE {
		goto yW
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 2
	m.StepsLeft = b - 1
	aNr = Fn7120(m, YD, cf, 0)
	a = m.M
	b = m.StepsLeft
	aNs = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch aNs - 1 {
	case 0:
		goto bw
	case 1:
		goto yX
	default:
	}
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aND = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch aND {
	case 0:
		goto bx
	case 1:
		goto yY
	case 2:
		goto yZ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
y0:
	aIa = m.G0
	b5 = aIa - 1056
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = 8463176
	tF = b5 + 32
	m.StepsLeft = b - 1
	Fn3720(m, tF, 8452071, b5+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(b5))) = tF
	aIb = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aIb, 8631474, b5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = tF
	base.Wasm_trap_unreachable()
	for {
	}
kY:
	OJ = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	aF1 = *(*int32)(unsafe.Add(a, uint32(OJ)+60))
	if aF1 != 0 {
		goto y1
	}
y2:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+776))
	sD = 0
	ko = *(*int32)(unsafe.Add(a, uint32(bB)))
	OK = ko & 128
	aF2 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	OL = ko & 15
	if OL == sD {
		sF = sD
		sG = sD
		goto by
	}
	OM = m.G1
	kp = OM + 52
	aF3 = *(*int32)(unsafe.Add(a, uint32(kp)+20))
	ON = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if aF3 != ON&1073741823 {
		sK = 63
		goto bz
	}
	if ko&3 != 1 {
		goto dO
	}
	OO = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if OO == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = OO - 1
	sL = 0
y3:
	if sL != 0 {
		afp = sL
		goto b0
	}
	aF6 = *(*int32)(unsafe.Add(a, uint32(j)+764))
	if aF6 != 0 {
		goto y4
	}
y5:
	OU = 0
	*(*int32)(unsafe.Add(a, uint32(j)+764)) = OU
	OV = *(*int32)(unsafe.Add(a, uint32(j)+760))
	if OH != OV {
		goto y6
	}
y7:
	aGc = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aGd = *(*int32)(unsafe.Add(a, uint32(aGc)))
	*(*int64)(unsafe.Add(a, uint32(j)+772)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+768)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+764)) = aGd
	OW = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+780)) = uint8(OW)
	aGe = 259
	*(*uint16)(unsafe.Add(a, uint32(j)+785)) = uint16(aGe)
	aGf = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+784)) = uint8(aGf)
	*(*int32)(unsafe.Add(a, uint32(j)+760)) = 25404104
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	OX = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if OX == OW {
		goto y8
	}
	aq = kr
	f2 = kr
y9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f2)))
	aGg = 0
	aGh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	if aGh&1 == aGg {
		goto za
	}
	aGs = 0
	Pj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	cD = Pj & -8
	sU = Pj & -1048576
	Pk = *(*int32)(unsafe.Add(a, uint32(sU)))
	if Pk == aGs {
		goto zb
	}
	aGt = *(*int32)(unsafe.Add(a, uint32(cD-8)))
	Pl = aGt & -4
zc:
	if aN != cD {
		goto zd
	}
	Qu = Pk
ze:
	if Qu == 0 {
		a3 = aq
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = cD
	if aq != f2 {
		goto zf
	}
zg:
	a3 = aq + 4
l:
	tm = f2 + 4
	aGR = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	Qv = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if tm != aGR+Qv<<2 {
		aq = a3
		f2 = tm
		goto y9
	}
	Qw = Qv
	Qx = a3
	Qy = tm
zh:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = Qw - (Qy-Qx)>>2
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	Qz = 0
	QA = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if QA == Qz {
		goto zi
	}
	QB = l0 + 968
	cF = kC
	ar = kC
zj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QC = cF + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(QC)))
	QD = *(*int32)(unsafe.Add(a, uint32(cF)))
	aGS = 0
	aGT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(QD)))))
	if aGT&1 == aGS {
		goto zk
	}
	aG1 = 0
	QI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(QD)))))
	aG2 = *(*int32)(unsafe.Add(a, uint32(QI&-1048576)))
	if aG2 == aG1 {
		goto zl
	}
	QN = QI & -8
	if QN == 0 {
		bC = ar
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = QN
	aHa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	if 1 < uint32(aHa) {
		goto au
	}
	aHb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aHc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	QO = aHb + aHc + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = QO
	aHd = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(QO) <= uint32(aHd<<3) {
		goto au
	}
	QP = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aHe = *(*int32)(unsafe.Add(a, uint32(QP)))
	aHf = *(*int32)(unsafe.Add(a, uint32(aHe)+968))
	if aHf == 3 {
		goto au
	}
	aHg = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if aHg != 99 {
		goto au
	}
	aHh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = aHh
	aHi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tn = aHi - 1
	QQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(QQ) <= uint32(tn) {
		goto zm
	}
	aHj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aHk = *(*int32)(unsafe.Add(a, uint32(aHj+tn<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = aHk - -1048576
	aHl = *(*int32)(unsafe.Add(a, uint32(QP)))
	to = *(*int32)(unsafe.Add(a, uint32(aHl)+68))
	aHm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(to)+1260)), base.Ui32(int32(1))))
	aHn = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(to)+1276)), uint32(aHn))
	m.StepsLeft = b - 1
	Fn7353(m, to)
	a = m.M
	b = m.StepsLeft
au:
	if cF != ar {
		goto zn
	}
zo:
	bC = ar + 8
v:
	tp = cF + 8
	aHq = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	QR = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if tp != aHq+QR<<3 {
		cF = tp
		ar = bC
		goto zj
	}
	QS = tp
	QT = QR
	QU = bC
zp:
	*(*int64)(unsafe.Add(a, uint32(l0)+956)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	QV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = QV
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = QT - (QS-QU)>>3
	aiA = *(*int64)(unsafe.Add(a, uint32(l0)+944))
	*(*int64)(unsafe.Add(a, uint32(l0)+944)) = aiA&-256 + 286
	if bD != 0 {
		goto zq
	}
	kD = QV
zr:
	tq = bD + kD<<2
	kE = tq + kD<<3
	if bD == 0 {
		f7 = tq
		kF = Qz
		goto bA
	}
	aHr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1 < uint32(aHr) {
		f7 = tq
		kF = bD
		goto bA
	}
	f5 = kD<<2 + bD + 8
	f6 = bD + 4
zs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kE) <= uint32(f5) {
		f7 = f5
		kF = f6
		goto bA
	}
	aHs = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(aHs) < 2 {
		f5 = f5 + 8
		f6 = f6 + 4
		goto zs
	}
	f7 = f5
	kF = f6
bA:
	if f7 == kE {
		goto dK
	}
	ab = l0 + 944
	QW = l0 + 968
	f8 = f7
	QX = kF
zt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	QY = *(*int32)(unsafe.Add(a, uint32(f8)))
	aHt = 0
	aHu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(QY)))))
	if aHu&1 == aHt {
		goto zu
	}
	aHC = 0
	Q3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(QY)))))
	aHD = *(*int32)(unsafe.Add(a, uint32(Q3&-1048576)))
	if aHD == aHC {
		goto zv
	}
	Q8 = Q3 & -8
	*(*int32)(unsafe.Add(a, uint32(j)+480)) = Q8
	if Q8 == 0 {
		goto f
	}
	Q9 = j + 480
	Ra = f8 + 4
	Rb = 0
	aHL = *(*int32)(unsafe.Add(a, uint32(Q9)))
	Rc = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aHM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	tr = 32 - Rd
	ts = int32(1) << (uint(tr) % 32)
	Re = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if Re != 0 {
		goto zw
	}
	tt = Rb
zx:
	if uint32(int32(uint32(tt*3)>>2)) <= uint32(Rc+aHM) {
		goto zy
	}
	Rj = Rd
	kG = Re
	Rk = tr
	Rl = ts
zz:
	Rm = -2
	Rn = aHL * -480352335
	if uint32(Rn) <= 1 {
		goto zA
	}
	kH = Rn & Rm
zB:
	tu = int32(uint32(kH) >> (uint(Rj) % 32))
	Ro = 2
	tv = kG + tu<<(uint(Ro)%32)
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	if uint32(tw) < uint32(Ro) {
		goto zC
	}
	Rq = -1
	tx = 1
	Rr = tu
	Rs = tv
	Rt = tw
zD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = 1
	*(*int32)(unsafe.Add(a, uint32(Rs))) = Rt | ty
	Ru = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	tz = (tx + Rr) & int32(int64(Rq<<(uint(Rk)%32))^int64(Rq))
	tA = Ru + tz<<2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	if uint32(ty) < uint32(tB) {
		tx = tx + ty
		Rr = tz
		Rs = tA
		Rt = tB
		goto zD
	}
	aHP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	Rv = tA
	Rw = tB
	tC = Ru + int32(1)<<(uint(32-aHP)%32)<<2 + tz<<3
zE:
	Rx = 1
	if Rw == Rx {
		goto zF
	}
	Rz = kH
zG:
	*(*int32)(unsafe.Add(a, uint32(Rv))) = Rz
	aHR = *(*int32)(unsafe.Add(a, uint32(Q9)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = aHR
	aHS = *(*int32)(unsafe.Add(a, uint32(Ra)))
	*(*int32)(unsafe.Add(a, uint32(tC)+4)) = aHS
	aHT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aHT + 1
	RA = Rx
zH:
	if RA == 0 {
		goto y0
	}
	aHU = *(*int32)(unsafe.Add(a, uint32(Ra)))
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU)+4))
	aHW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	RB = aHV + aHW + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = RB
	aHX = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(RB) <= uint32(aHX<<3) {
		goto f
	}
	RC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aHY = *(*int32)(unsafe.Add(a, uint32(RC)))
	aHZ = *(*int32)(unsafe.Add(a, uint32(aHY)+968))
	if aHZ == 3 {
		goto f
	}
	aH0 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if aH0 != 99 {
		goto f
	}
	aH1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = aH1
	aH2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tD = aH2 - 1
	RD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(RD) <= uint32(tD) {
		goto zI
	}
	aH3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH4 = *(*int32)(unsafe.Add(a, uint32(aH3+tD<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH4 - -1048576
	aH5 = *(*int32)(unsafe.Add(a, uint32(RC)))
	tE = *(*int32)(unsafe.Add(a, uint32(aH5)+68))
	aH6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(tE)+1260)), base.Ui32(int32(1))))
	aH7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(tE)+1276)), uint32(aH7))
	m.StepsLeft = b - 1
	Fn7353(m, tE)
	a = m.M
	b = m.StepsLeft
f:
	kI = QX + 4
	f9 = f8 + 8
zJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kE) <= uint32(f9) {
		goto zK
	}
	aH8 = *(*int32)(unsafe.Add(a, uint32(kI)))
	if uint32(aH8) < 2 {
		kI = kI + 4
		f9 = f9 + 8
		goto zJ
	}
zK:
	if f9 != kE {
		f8 = f9
		QX = kI
		goto zt
	}
	goto dK
y1:
	m.StepsLeft = b - 1
	Fn3513(m, OJ, j+760)
	a = m.M
	b = m.StepsLeft
	goto y2
bz:
	sL = sK
	goto y3
by:
	sH = bB + 4
zL:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	aF4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(sH))), base.Ui32(sI), base.Ui32(sF)))
	if sI != aF4 {
		goto zL
	}
	sJ = 0
	if base.B2i32(OL == sJ)|base.B2i32(OK == sJ) == sJ {
		goto zM
	}
zN:
	kq = 0
	if base.B2i32(aF2 == kq)&base.B2i32(kq <= sI) != 0 {
		sK = kq
		goto bz
	}
	aF5 = base.AtomicNotify(m, sH, int32(0), int32(1))
	sK = kq
	goto bz
dO:
	if OK != 0 {
		goto zO
	}
zP:
	OP = ON << 1 & (ko << 29) >> 31 & 2147483647
	OQ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	*(*int32)(unsafe.Add(a, uint32(OQ))) = sE
	if sE == OM+124 {
		sF = OP
		sG = kp
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(sE-4))) = OQ
	sF = OP
	sG = kp
	goto by
zO:
	*(*int32)(unsafe.Add(a, uint32(kp)+80)) = bB + 16
	goto zP
zM:
	*(*int32)(unsafe.Add(a, uint32(sG)+80)) = 0
	goto zN
y4:
	OR = 0
	OS = OR
	sM = OR
zQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF7 = *(*int32)(unsafe.Add(a, uint32(j)+760))
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF7+sM)))
	aF9 = *(*int32)(unsafe.Add(a, _consts[104]))
	aGa = *(*int32)(unsafe.Add(a, uint32(aF9)+324))
	m.StepsLeft = b - 1
	m.T0[aGa].(func(*base.Module, int32))(m, aF8)
	a = m.M
	b = m.StepsLeft
	OT = OS + 1
	aGb = *(*int32)(unsafe.Add(a, uint32(j)+764))
	if uint32(OT) < uint32(aGb) {
		OS = OT
		sM = sM + 4
		goto zQ
	}
	goto y5
y6:
	m.StepsLeft = b - 1
	Fn1062(m, OV)
	a = m.M
	b = m.StepsLeft
	goto y7
y8:
	Qw = OU
	Qx = kr
	Qy = kr + OX<<2
	goto zh
za:
	OY = aN & -1048576
	aGi = *(*int32)(unsafe.Add(a, uint32(OY)))
	if aGi == 0 {
		goto zR
	}
	aGj = *(*int32)(unsafe.Add(a, uint32(aN-8)))
	OZ = aGj & -4
zS:
	a1 = *(*int32)(unsafe.Add(a, uint32(OZ)))
	aGk = *(*int32)(unsafe.Add(a, uint32(a1)+1724))
	if aGk == 0 {
		a3 = aq
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)+1720))
	O0 = -2
	O1 = aN * -480352335
	if uint32(O1) <= 1 {
		goto zT
	}
	ks = O1 & O0
zU:
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1712)))
	sN = int32(uint32(ks) >> (uint(O2) % 32))
	O3 = f3 + sN<<2
	sO = *(*int32)(unsafe.Add(a, uint32(O3)))
	if sO == 0 {
		a3 = aq
		goto l
	}
	O4 = 32 - O2
	if f3 != 0 {
		goto zV
	}
	O5 = 0
zW:
	O6 = f3 + O5<<2
	if ks == sO&-2 {
		goto zX
	}
zY:
	O7 = -1
	O8 = int32(int64(O7<<(uint(O4)%32)) ^ int64(O7))
	O9 = O8 & (sN + 1)
	Pa = f3 + O9<<2
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)))
	if Pb == 0 {
		a3 = aq
		goto l
	}
	sP = O9
	sQ = 2
	sR = Pb
	Pc = Pa
zZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == sR&-2 {
		goto z0
	}
z1:
	Pd = (sP + sQ) & O8
	Pe = f3 + Pd<<2
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
	if Pf != 0 {
		sP = Pd
		sQ = sQ + 1
		sR = Pf
		Pc = Pe
		goto zZ
	}
	a3 = aq
	goto l
zR:
	OZ = OY + 32
	goto zS
zT:
	ks = O0
	goto zU
zV:
	O5 = int32(1) << (uint(O4) % 32)
	goto zW
dP:
	if uint32(sS) < 2 {
		a3 = aq
		goto l
	}
	if sS&1 != 0 {
		goto z2
	}
	*(*int32)(unsafe.Add(a, uint32(sT))) = 0
z3:
	aGo = *(*int32)(unsafe.Add(a, uint32(a1)+1724))
	Ph = 1
	Pi = aGo - Ph
	*(*int32)(unsafe.Add(a, uint32(a1)+1724)) = Pi
	aGp = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1712)))
	aGq = *(*int32)(unsafe.Add(a, uint32(a1)+1720))
	if aGq != 0 {
		goto z4
	}
	kt = 0
z5:
	if base.B2i32(uint32(kt) < 5)|base.B2i32(uint32(int32(uint32(kt)>>2)) < uint32(Pi)) != 0 {
		a3 = aq
		goto l
	}
	m.StepsLeft = b - 1
	aGr = Fn2954(m, a1+1712, int32(uint32(kt)>>1))
	a = m.M
	b = m.StepsLeft
	a3 = aq
	goto l
zX:
	aGl = *(*int32)(unsafe.Add(a, uint32(O6+sN<<4)))
	if aGl == aN {
		sS = sO
		sT = O3
		goto dP
	}
	goto zY
z0:
	aGm = *(*int32)(unsafe.Add(a, uint32(O6+sP<<4)))
	if aGm == aN {
		sS = sR
		sT = Pc
		goto dP
	}
	goto z1
z2:
	Pg = 1
	*(*int32)(unsafe.Add(a, uint32(sT))) = Pg
	aGn = *(*int32)(unsafe.Add(a, uint32(a1)+1728))
	*(*int32)(unsafe.Add(a, uint32(a1)+1728)) = aGn + Pg
	goto z3
z4:
	kt = Ph << (uint(32-aGp) % 32)
	goto z5
zb:
	Pl = sU + 32
	goto zc
zd:
	P = *(*int32)(unsafe.Add(a, uint32(Pl)))
	aGu = *(*int32)(unsafe.Add(a, uint32(P)+1724))
	if aGu == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(P)+1720))
	Pm = -2
	Pn = aN * -480352335
	if uint32(Pn) <= 1 {
		goto z6
	}
	ku = Pn & Pm
z7:
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1712)))
	kv = int32(uint32(ku) >> (uint(Po) % 32))
	Pp = f4 + kv<<2
	sV = *(*int32)(unsafe.Add(a, uint32(Pp)))
	if sV == 0 {
		goto w
	}
	Pq = 32 - Po
	if f4 != 0 {
		goto z8
	}
	Pr = 0
z9:
	sW = f4 + Pr<<2
	if ku == sV&-2 {
		goto Aa
	}
Ab:
	Ps = -1
	Pt = int32(int64(Ps<<(uint(Pq)%32)) ^ int64(Ps))
	Pu = Pt & (kv + 1)
	Pv = f4 + Pu<<2
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	if Pw == 0 {
		goto w
	}
	kw = Pu
	sX = 2
	sY = Pw
	Px = Pv
Ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ku == sY&-2 {
		goto Ad
	}
Ae:
	Py = (kw + sX) & Pt
	Pz = f4 + Py<<2
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)))
	if PA != 0 {
		kw = Py
		sX = sX + 1
		sY = PA
		Px = Pz
		goto Ac
	}
w:
	aGQ = *(*int32)(unsafe.Add(a, uint32(sU)))
	Qu = aGQ
	goto ze
z6:
	ku = Pm
	goto z7
z8:
	Pr = int32(1) << (uint(Pq) % 32)
	goto z9
dQ:
	if uint32(sZ) < 2 {
		goto w
	}
	PC = sW + PB<<4
	aGx = *(*int32)(unsafe.Add(a, uint32(PC)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+488)) = aGx
	aZe = *(*int64)(unsafe.Add(a, uint32(PC)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+480)) = aZe
	if sZ&1 != 0 {
		goto Af
	}
	*(*int32)(unsafe.Add(a, uint32(s0))) = 0
Ag:
	a2 = P + 1712
	aGz = *(*int32)(unsafe.Add(a, uint32(P)+1724))
	*(*int32)(unsafe.Add(a, uint32(P)+1724)) = aGz - 1
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1712)))
	PF = 32 - PE
	s1 = *(*int32)(unsafe.Add(a, uint32(P)+1720))
	if cD != 0 {
		goto Ah
	}
	kx = -2
Ai:
	s2 = int32(uint32(kx) >> (uint(PE) % 32))
	PG = 2
	s3 = s1 + s2<<(uint(PG)%32)
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	if uint32(s4) < uint32(PG) {
		goto Aj
	}
	PI = -1
	PJ = s2
	s5 = 1
	PK = s4
	PL = s3
Ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = 1
	*(*int32)(unsafe.Add(a, uint32(PL))) = PK | s6
	PM = *(*int32)(unsafe.Add(a, uint32(P)+1720))
	s7 = (PJ + s5) & int32(int64(PI<<(uint(PF)%32))^int64(PI))
	s8 = PM + s7<<2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	if uint32(s6) < uint32(s9) {
		PJ = s7
		s5 = s5 + s6
		PK = s9
		PL = s8
		goto Ak
	}
	aGA = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	PN = s9
	PO = s8
	ky = PM + int32(1)<<(uint(32-aGA)%32)<<2 + s7<<4
Al:
	if PN == 1 {
		goto Am
	}
	PQ = kx
An:
	*(*int32)(unsafe.Add(a, uint32(PO))) = PQ
	aZf = *(*int64)(unsafe.Add(a, uint32(j)+480))
	*(*int64)(unsafe.Add(a, uint32(ky)+4)) = aZf
	*(*int32)(unsafe.Add(a, uint32(ky))) = cD
	aGC = *(*int32)(unsafe.Add(a, uint32(j)+488))
	*(*int32)(unsafe.Add(a, uint32(ky)+12)) = aGC
	aGD = *(*int32)(unsafe.Add(a, uint32(P)+1724))
	PR = 1
	PS = aGD + PR
	*(*int32)(unsafe.Add(a, uint32(P)+1724)) = PS
	PT = *(*int32)(unsafe.Add(a, uint32(P)+1728))
	aGE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1712)))
	PU = 32 - aGE
	PV = PR << (uint(PU) % 32)
	aGF = *(*int32)(unsafe.Add(a, uint32(P)+1720))
	if aGF != 0 {
		goto Ao
	}
	ta = 0
Ap:
	if uint32(PS+PT) < uint32(int32(uint32(ta*3)>>2)) {
		goto w
	}
	PW = 2
	if uint32(PT) < uint32(int32(uint32(ta)>>(uint(PW)%32))) {
		goto Aq
	}
	PX = PV
Ar:
	m.StepsLeft = b - 1
	aGG = Fn2954(m, a2, PX)
	a = m.M
	b = m.StepsLeft
	if aGG != 2 {
		goto w
	}
	tb = 0
	aGH = m.G0
	kz = aGH - 16
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = tb
	aix = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = aix + 256
	tc = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if tc == tb {
		goto bB
	}
	PY = 32 - base.I32_wrap_i64(aix)&255
	PZ = int32(1) << (uint(PY) % 32)
	if 2 <= uint32(PY) {
		goto As
	}
	kB = tc
	P6 = PZ
At:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGM = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = aGM & -2
	P7 = P6 - 1
	if P7 != 0 {
		kB = kB + 4
		P6 = P7
		goto At
	}
Au:
	P8 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if P8 == 0 {
		goto bB
	}
	aiy = *(*int64)(unsafe.Add(a, uint32(a2)))
	P9 = base.I32_wrap_i64(aiy) & 255
	Qa = 32 - P9
	Qb = Qa
	Qc = P9
	dH = P8
	dI = tb
	Qd = int32(1) << (uint(Qa) % 32)
	aiz = aiy
Av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qe = 2
	td = dH + dI<<(uint(Qe)%32)
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	Qf = 0
	if base.B2i32(uint32(Qe) <= uint32(te))&base.B2i32(te&1 == Qf) == Qf {
		goto Aw
	}
	tf = int32(uint32(te) >> (uint(Qc) % 32))
	Qg = dH + tf<<2
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)))
	if Qh&1 != 0 {
		goto Ax
	}
	ti = tf
	tj = Qg
	Qn = Qh
Ay:
	if ti == dI {
		goto dR
	}
	Qo = 2
	Qp = dH + Qd<<(uint(Qo)%32)
	Qq = 4
	dJ = Qp + dI<<(uint(Qq)%32)
	dK = Qp + ti<<(uint(Qq)%32)
	if uint32(Qo) <= uint32(Qn) {
		goto Az
	}
	aZm = *(*int64)(unsafe.Add(a, uint32(dJ)+8))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = aZm
	aZn = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(dK))) = aZn
dR:
	aGN = *(*int32)(unsafe.Add(a, uint32(td)))
	aGO = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(td))) = aGO
	*(*int32)(unsafe.Add(a, uint32(tj))) = aGN | 1
	aZo = *(*int64)(unsafe.Add(a, uint32(a2)))
	aGP = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	tk = aGP
	tl = dI
	AF = aZo
AA:
	if tk == 0 {
		goto bB
	}
	Qr = base.I32_wrap_i64(AF) & 255
	Qs = 32 - Qr
	Qt = int32(1) << (uint(Qs) % 32)
	if uint32(tl) < uint32(Qt) {
		Qb = Qs
		Qc = Qr
		dH = tk
		dI = tl
		Qd = Qt
		aiz = AF
		goto Av
	}
bB:
	goto w
Aa:
	aGv = *(*int32)(unsafe.Add(a, uint32(sW+kv<<4)))
	if aGv == aN {
		PB = kv
		sZ = sV
		s0 = Pp
		goto dQ
	}
	goto Ab
Ad:
	aGw = *(*int32)(unsafe.Add(a, uint32(sW+kw<<4)))
	if aGw == aN {
		PB = kw
		sZ = sY
		s0 = Px
		goto dQ
	}
	goto Ae
Af:
	PD = 1
	*(*int32)(unsafe.Add(a, uint32(s0))) = PD
	aGy = *(*int32)(unsafe.Add(a, uint32(P)+1728))
	*(*int32)(unsafe.Add(a, uint32(P)+1728)) = aGy + PD
	goto Ag
Ah:
	kx = cD * -480352335
	goto Ai
Aj:
	if s1 != 0 {
		goto AB
	}
	PH = 0
AC:
	PN = s4
	PO = s3
	ky = s1 + PH<<2 + s2<<4
	goto Al
AB:
	PH = int32(1) << (uint(PF) % 32)
	goto AC
Am:
	aGB = *(*int32)(unsafe.Add(a, uint32(P)+1728))
	PP = 1
	*(*int32)(unsafe.Add(a, uint32(P)+1728)) = aGB - PP
	PQ = kx | PP
	goto An
Ao:
	ta = PV
	goto Ap
Aq:
	PX = PW << (uint(PU) % 32)
	goto Ar
As:
	cE = tc
	P0 = PZ & -4
AD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGI = *(*int32)(unsafe.Add(a, uint32(cE)))
	kA = -2
	*(*int32)(unsafe.Add(a, uint32(cE))) = aGI & kA
	P1 = 4
	P2 = cE + P1
	aGJ = *(*int32)(unsafe.Add(a, uint32(P2)))
	*(*int32)(unsafe.Add(a, uint32(P2))) = aGJ & kA
	P3 = cE + 8
	aGK = *(*int32)(unsafe.Add(a, uint32(P3)))
	*(*int32)(unsafe.Add(a, uint32(P3))) = aGK & kA
	P4 = cE + 12
	aGL = *(*int32)(unsafe.Add(a, uint32(P4)))
	*(*int32)(unsafe.Add(a, uint32(P4))) = aGL & kA
	P5 = P0 - P1
	if P5 != 0 {
		cE = cE + 16
		P0 = P5
		goto AD
	}
	goto Au
Aw:
	tk = dH
	tl = dI + 1
	AF = aiz
	goto AA
Ax:
	Qi = -1
	tg = 1
	Qj = tf
AE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qk = 1
	th = (tg + Qj) & int32(int64(Qi<<(uint(Qb)%32))^int64(Qi))
	Ql = dH + th<<2
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)))
	if Qm&Qk != 0 {
		tg = tg + Qk
		Qj = th
		goto AE
	}
	ti = th
	tj = Ql
	Qn = Qm
	goto Ay
Az:
	aZg = *(*int64)(unsafe.Add(a, uint32(dJ)+8))
	*(*int64)(unsafe.Add(a, uint32(kz)+8)) = aZg
	aZh = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(kz))) = aZh
	aZi = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = aZi
	aZj = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(dJ))) = aZj
	aZk = *(*int64)(unsafe.Add(a, uint32(kz)+8))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = aZk
	aZl = *(*int64)(unsafe.Add(a, uint32(kz)))
	*(*int64)(unsafe.Add(a, uint32(dK))) = aZl
	goto dR
zf:
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	goto zg
zi:
	QS = kC + QA<<3
	QT = 0
	QU = kC
	goto zp
zk:
	QE = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aGU = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	if QE == aGU {
		goto AF
	}
	QG = QE
AG:
	aGX = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	*(*int32)(unsafe.Add(a, uint32(aGX+QG<<2))) = a4
	aGY = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	*(*int32)(unsafe.Add(a, uint32(l0)+972)) = aGY + 1
	bC = ar
	goto v
AH:
	QH = 1
	aGZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a4))), base.Ui32(QH)))
	if aGZ != QH {
		bC = ar
		goto v
	}
	aG0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	bC = ar
	goto v
AF:
	QF = 3
	m.StepsLeft = b - 1
	aGV = Fn11094(m, QB, 2, QF, QF, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if aGV == 0 {
		goto AH
	}
	aGW = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	QG = aGW
	goto AG
zl:
	QJ = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aG3 = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	if QJ == aG3 {
		goto AI
	}
	QL = QJ
AJ:
	aG6 = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	*(*int32)(unsafe.Add(a, uint32(aG6+QL<<2))) = a4
	aG7 = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	*(*int32)(unsafe.Add(a, uint32(l0)+972)) = aG7 + 1
	bC = ar
	goto v
AK:
	QM = 1
	aG8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a4))), base.Ui32(QM)))
	if aG8 != QM {
		bC = ar
		goto v
	}
	aG9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	bC = ar
	goto v
AI:
	QK = 3
	m.StepsLeft = b - 1
	aG4 = Fn11094(m, QB, 2, QK, QK, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if aG4 == 0 {
		goto AK
	}
	aG5 = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	QL = aG5
	goto AJ
zm:
	m.StepsLeft = b - 1
	Fn10874(m, tn, QQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zn:
	aHo = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aHo
	aHp = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aHp
	goto zo
zq:
	kD = int32(1) << (uint(32-base.I32_wrap_i64(aiA)&255) % 32)
	goto zr
zu:
	QZ = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aHv = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	if QZ == aHv {
		goto AL
	}
	Q1 = QZ
AM:
	aHy = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	*(*int32)(unsafe.Add(a, uint32(aHy+Q1<<2))) = b4
	aHz = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	*(*int32)(unsafe.Add(a, uint32(l0)+972)) = aHz + 1
	goto f
AN:
	Q2 = 1
	aHA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b4))), base.Ui32(Q2)))
	if aHA != Q2 {
		goto f
	}
	aHB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto f
AL:
	Q0 = 3
	m.StepsLeft = b - 1
	aHw = Fn11094(m, QW, 2, Q0, Q0, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if aHw == 0 {
		goto AN
	}
	aHx = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	Q1 = aHx
	goto AM
zv:
	Q4 = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aHE = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	if Q4 == aHE {
		goto AO
	}
	Q6 = Q4
AP:
	aHH = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	*(*int32)(unsafe.Add(a, uint32(aHH+Q6<<2))) = b4
	aHI = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	*(*int32)(unsafe.Add(a, uint32(l0)+972)) = aHI + 1
	goto f
AQ:
	Q7 = 1
	aHJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b4))), base.Ui32(Q7)))
	if aHJ != Q7 {
		goto f
	}
	aHK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto f
AO:
	Q5 = 3
	m.StepsLeft = b - 1
	aHF = Fn11094(m, QW, 2, Q5, Q5, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if aHF == 0 {
		goto AQ
	}
	aHG = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	Q6 = aHG
	goto AP
zw:
	tt = ts
	goto zx
zy:
	Rf = 2
	if uint32(Rc) < uint32(int32(uint32(tt)>>(uint(Rf)%32))) {
		goto AR
	}
	Rg = ts
AS:
	m.StepsLeft = b - 1
	aHN = Fn2608(m, ab, Rg)
	a = m.M
	b = m.StepsLeft
	if aHN == 2 {
		RA = Rb
		goto zH
	}
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	Ri = 32 - Rh
	aHO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	Rj = Rh
	kG = aHO
	Rk = Ri
	Rl = int32(1) << (uint(Ri) % 32)
	goto zz
AR:
	Rg = Rf << (uint(tr) % 32)
	goto AS
zA:
	kH = Rm
	goto zB
zC:
	if kG != 0 {
		goto AT
	}
	Rp = 0
AU:
	Rv = tv
	Rw = tw
	tC = kG + Rp<<2 + tu<<3
	goto zE
AT:
	Rp = Rl
	goto AU
zF:
	aHQ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	Ry = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aHQ - Ry
	Rz = kH | Ry
	goto zG
zI:
	m.StepsLeft = b - 1
	Fn10874(m, tD, RD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ym:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto yn
dL:
	RJ = RF + tG
	if tH == RJ {
		i = l0
		wk = l1
		l3 = l2
		w = j
		wl = dL
		at = cZ
		wm = fU
		wn = sf
		wo = et
		wp = eu
		wq = oQ
		wr = hv
		goto dM
	}
	RK = l0
	RL = l1
	RM = l2
	tI = tH
	tJ = j
	RN = dL
	RO = cZ
	RP = fU
	RQ = sf
	RR = et
	RS = eu
	RT = oQ
	RU = hv
	RV = RJ
AV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(tI)))
	RW = 0
	aIg = m.G0
	ga = aIg - 16
	m.G0 = ga
	RX = tJ + 760
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = RX
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = b6 + 1768
	kK = *(*int32)(unsafe.Add(a, uint32(b6)+1804))
	RY = *(*int32)(unsafe.Add(a, uint32(b6)+1808))
	if RY == RW {
		goto AW
	}
	aO = kK
	gb = kK
AX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = ga + 8
	t = *(*int32)(unsafe.Add(a, uint32(tK)))
	aIh = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aIh == 0 {
		ur = 1
		goto dS
	}
	cG = 1
	gc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	RZ = -2
	tL = *(*int32)(unsafe.Add(a, uint32(aO)))
	R0 = tL * -480352335
	if uint32(R0) <= uint32(cG) {
		goto AY
	}
	kL = R0 & RZ
AZ:
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	kM = int32(uint32(kL) >> (uint(R1) % 32))
	R2 = gc + kM<<2
	tM = *(*int32)(unsafe.Add(a, uint32(R2)))
	if tM == 0 {
		b8 = cG
		goto x
	}
	R3 = 32 - R1
	if gc != 0 {
		goto A0
	}
	R4 = 0
A1:
	tN = gc + R4<<2
	if kL == tM&-2 {
		goto A2
	}
A3:
	R5 = -1
	R6 = int32(int64(R5<<(uint(R3)%32)) ^ int64(R5))
	R7 = R6 & (kM + 1)
	R8 = gc + R7<<2
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)))
	if R9 == 0 {
		b8 = cG
		goto x
	}
	tO = R9
	tP = 2
	kN = R7
	Sa = R8
A4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kL == tO&-2 {
		goto A5
	}
A6:
	Sb = (tP + kN) & R6
	Sc = gc + Sb<<2
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)))
	if Sd != 0 {
		tO = Sd
		tP = tP + 1
		kN = Sb
		Sa = Sc
		goto A4
	}
	b8 = cG
x:
	ur = b8
dS:
	if ur == 0 {
		goto A7
	}
	us = gb
A8:
	ut = aO + 4
	aJj = *(*int32)(unsafe.Add(a, uint32(b6)+1804))
	TM = *(*int32)(unsafe.Add(a, uint32(b6)+1808))
	if ut != aJj+TM<<2 {
		aO = ut
		gb = us
		goto AX
	}
	TN = ut
	TO = us
	TP = TM
A9:
	*(*int32)(unsafe.Add(a, uint32(b6)+1808)) = TP - (TN-TO)>>2
	TQ = *(*int32)(unsafe.Add(a, uint32(b6)+1752))
	kZ = RK
	k0 = RL
	k1 = RM
	TR = TQ
	k2 = tI
	k3 = tJ
	k4 = TQ
	ac = RX
	k5 = b6
	k6 = ga
	k7 = RN
	k8 = RO
	k9 = RP
	la = RQ
	lb = RR
	lc = RS
	ld = RT
	le = RU
	lf = RV
Ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJk = *(*int32)(unsafe.Add(a, uint32(k5)+1756))
	if uint32(k4) < uint32(TR+aJk<<2) {
		goto Bb
	}
	v7 = kZ
	v8 = k0
	v9 = k1
	XT = k2
	wa = k3
	XU = k6
	wb = k7
	wc = k8
	wd = k9
	we = la
	wf = lb
	wg = lc
	wh = ld
	wi = le
	wj = lf
Bc:
	m.G0 = XU + 16
	XV = XT + 4
	if XV != wj {
		RK = v7
		RL = v8
		RM = v9
		tI = XV
		tJ = wa
		RN = wb
		RO = wc
		RP = wd
		RQ = we
		RR = wf
		RS = wg
		RT = wh
		RU = wi
		RV = wj
		goto AV
	}
	i = v7
	wk = v8
	l3 = v9
	w = wa
	wl = wb
	at = wc
	wm = wd
	wn = we
	wo = wf
	wp = wg
	wq = wh
	wr = wi
	goto dM
AW:
	TN = kK + RY<<2
	TO = kK
	TP = RW
	goto A9
bC:
	TL = 1
	m.StepsLeft = b - 1
	aJh = Fn3869(m, t, int32(uint32(uq)>>(uint(TL)%32)), 0)
	a = m.M
	b = m.StepsLeft
	ur = TL
	goto dS
AY:
	kL = RZ
	goto AZ
A0:
	R4 = int32(1) << (uint(R3) % 32)
	goto A1
dT:
	if uint32(Se) < 2 {
		b8 = cG
		goto x
	}
	Sg = tN + Sf<<3
	aIk = *(*int32)(unsafe.Add(a, uint32(Sg)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(tK)+4))
	aIl = 1
	*(*uint8)(unsafe.Add(a, uint32(gd)+20)) = uint8(aIl)
	Sh = Sg + 4
	if aIk == 0 {
		goto Bd
	}
	aIn = *(*int32)(unsafe.Add(a, uint32(gd)))
	aIo = *(*int32)(unsafe.Add(a, uint32(aIn)+24))
	m.StepsLeft = b - 1
	aIp = m.T0[aIo].(func(*base.Module, int32, int32, int32) int32)(m, gd, Sh, 8452984)
	a = m.M
	b = m.StepsLeft
	aIq = 0
	*(*uint8)(unsafe.Add(a, uint32(gd)+20)) = uint8(aIq)
	if aIp != 0 {
		goto dU
	}
	aIr = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aIr&1 != 0 {
		goto Be
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
Bf:
	aIt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Sj = 1
	Sk = aIt - Sj
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = Sk
	aIu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	aIv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aIv != 0 {
		goto Bg
	}
	kO = 0
Bh:
	if base.B2i32(uint32(kO) < 5)|base.B2i32(uint32(int32(uint32(kO)>>2)) < uint32(Sk)) != 0 {
		b8 = cG
		goto x
	}
	uq = kO
	goto bC
A2:
	aIi = *(*int32)(unsafe.Add(a, uint32(tN+kM<<3)))
	if aIi == tL {
		Se = tM
		Sf = kM
		a5 = R2
		goto dT
	}
	goto A3
A5:
	aIj = *(*int32)(unsafe.Add(a, uint32(tN+kN<<3)))
	if aIj == tL {
		Se = tO
		Sf = kN
		a5 = Sa
		goto dT
	}
	goto A6
dU:
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	ge = *(*int32)(unsafe.Add(a, uint32(tK)+4))
	aIw = 1
	*(*uint8)(unsafe.Add(a, uint32(ge)+20)) = uint8(aIw)
	if dM == 0 {
		goto Bi
	}
	aIy = *(*int32)(unsafe.Add(a, uint32(ge)))
	aIz = *(*int32)(unsafe.Add(a, uint32(aIy)+24))
	m.StepsLeft = b - 1
	aIA = m.T0[aIz].(func(*base.Module, int32, int32, int32) int32)(m, ge, aO, 8397257)
	a = m.M
	b = m.StepsLeft
	aIB = 0
	*(*uint8)(unsafe.Add(a, uint32(ge)+20)) = uint8(aIB)
	if aIA != 0 {
		goto dV
	}
	aIC = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aIC&1 != 0 {
		goto Bj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
Bk:
	aIE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Sm = 1
	Sn = aIE - Sm
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = Sn
	aIF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	aIG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aIG != 0 {
		goto Bl
	}
	kP = 0
Bm:
	if base.B2i32(uint32(kP) < 5)|base.B2i32(uint32(int32(uint32(kP)>>2)) < uint32(Sn)) != 0 {
		b8 = cG
		goto x
	}
	uq = kP
	goto bC
Bd:
	aIm = 0
	*(*uint8)(unsafe.Add(a, uint32(gd)+20)) = uint8(aIm)
	goto dU
Be:
	Si = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Si
	aIs = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aIs + Si
	goto Bf
Bg:
	kO = Sj << (uint(32-aIu) % 32)
	goto Bh
dV:
	aIH = *(*int32)(unsafe.Add(a, uint32(Sh)))
	aII = *(*int32)(unsafe.Add(a, uint32(aIH&-1048576)))
	kQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dM != kQ {
		goto Bn
	}
	TK = dM
Bo:
	aJg = *(*int32)(unsafe.Add(a, uint32(TK&-1048576)))
	b8 = base.B2i32(aII|aJg == 0)
	goto x
Bi:
	aIx = 0
	*(*uint8)(unsafe.Add(a, uint32(ge)+20)) = uint8(aIx)
	goto dV
Bj:
	Sl = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Sl
	aID = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aID + Sl
	goto Bk
Bl:
	kP = Sm << (uint(32-aIF) % 32)
	goto Bm
Bn:
	aIJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aIJ == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	tR = 32 - tQ
	if b7 != 0 {
		goto Bp
	}
	So = 0
Bq:
	kR = b7 + So<<2
	Sp = -2
	Sq = kQ * -480352335
	if uint32(Sq) <= 1 {
		goto Br
	}
	kS = Sq & Sp
Bs:
	tS = int32(uint32(kS) >> (uint(tQ) % 32))
	tT = *(*int32)(unsafe.Add(a, uint32(b7+tS<<2)))
	if tT == 0 {
		goto bD
	}
	if kS == tT&-2 {
		goto Bt
	}
Bu:
	Sr = -1
	Ss = int32(int64(Sr<<(uint(tR)%32)) ^ int64(Sr))
	St = Ss & (tS + 1)
	Su = *(*int32)(unsafe.Add(a, uint32(b7+St<<2)))
	if Su == 0 {
		goto bD
	}
	tU = Su
	tV = 2
	tW = St
Bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kS == tU&-2 {
		goto Bw
	}
Bx:
	Sv = (tV + tW) & Ss
	Sw = *(*int32)(unsafe.Add(a, uint32(b7+Sv<<2)))
	if Sw != 0 {
		tU = Sw
		tV = tV + 1
		tW = Sv
		goto Bv
	}
bD:
	SA = -2
	SB = dM * -480352335
	if uint32(SB) <= 1 {
		goto By
	}
	kU = SB & SA
Bz:
	tY = int32(uint32(kU) >> (uint(tQ) % 32))
	SC = b7 + tY<<2
	tZ = *(*int32)(unsafe.Add(a, uint32(SC)))
	if tZ == 0 {
		goto y
	}
	if kU == tZ&-2 {
		goto BA
	}
BB:
	SE = -1
	SF = int32(int64(SE<<(uint(tR)%32)) ^ int64(SE))
	SG = SF & (tY + 1)
	SH = b7 + SG<<2
	SI = *(*int32)(unsafe.Add(a, uint32(SH)))
	if SI == 0 {
		goto y
	}
	t0 = SI
	t1 = 2
	t2 = SG
	SJ = SH
BC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kU == t0&-2 {
		goto BD
	}
BE:
	SL = (t1 + t2) & SF
	SM = b7 + SL<<2
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	if SN != 0 {
		t0 = SN
		t1 = t1 + 1
		t2 = SL
		SJ = SM
		goto BC
	}
y:
	aJf = *(*int32)(unsafe.Add(a, uint32(aO)))
	TK = aJf
	goto Bo
Bp:
	So = int32(1) << (uint(tR) % 32)
	goto Bq
Br:
	kS = Sp
	goto Bs
dW:
	if uint32(Sx) < 2 {
		goto bD
	}
	aIM = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aIM&1 != 0 {
		goto BF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
BG:
	aIO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	tX = 1
	Sz = aIO - tX
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = Sz
	aIP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	aIQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aIQ != 0 {
		goto BH
	}
	kT = 0
BI:
	if base.B2i32(uint32(kT) < 5)|base.B2i32(uint32(int32(uint32(kT)>>2)) < uint32(Sz)) != 0 {
		b8 = tX
		goto x
	}
	uq = kT
	goto bC
Bt:
	aIK = *(*int32)(unsafe.Add(a, uint32(kR+tS<<3)))
	if aIK == kQ {
		Sx = tT
		goto dW
	}
	goto Bu
Bw:
	aIL = *(*int32)(unsafe.Add(a, uint32(kR+tW<<3)))
	if aIL == kQ {
		Sx = tU
		goto dW
	}
	goto Bx
BF:
	Sy = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Sy
	aIN = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aIN + Sy
	goto BG
BH:
	kT = tX << (uint(32-aIP) % 32)
	goto BI
By:
	kU = SA
	goto Bz
dX:
	if uint32(SO) < 2 {
		goto y
	}
	aIT = *(*int32)(unsafe.Add(a, uint32(t3)+4))
	*(*int64)(unsafe.Add(a, uint32(t3))) = 0
	aIU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aIV = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if aIV&1 != 0 {
		goto BJ
	}
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
BK:
	aIX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	SQ = 1
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aIX - SQ
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	SS = 32 - SR
	t4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ST = -2
	aIY = *(*int32)(unsafe.Add(a, uint32(aO)))
	SU = aIY * -480352335
	if uint32(SU) <= uint32(SQ) {
		goto BL
	}
	kW = SU & ST
BM:
	t5 = int32(uint32(kW) >> (uint(SR) % 32))
	SV = 2
	t6 = t4 + t5<<(uint(SV)%32)
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	if uint32(t7) < uint32(SV) {
		goto BN
	}
	SX = -1
	SY = t6
	t8 = 1
	SZ = t7
	S0 = t5
BO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t9 = 1
	*(*int32)(unsafe.Add(a, uint32(SY))) = SZ | t9
	S1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ua = (t8 + S0) & int32(int64(SX<<(uint(SS)%32))^int64(SX))
	ub = S1 + ua<<2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	if uint32(t9) < uint32(uc) {
		SY = ub
		t8 = t8 + t9
		SZ = uc
		S0 = ua
		goto BO
	}
	aIZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	S2 = ub
	S3 = uc
	ud = S1 + int32(1)<<(uint(32-aIZ)%32)<<2 + ua<<3
BP:
	if S3 == 1 {
		goto BQ
	}
	S5 = kW
BR:
	*(*int32)(unsafe.Add(a, uint32(S2))) = S5
	*(*int32)(unsafe.Add(a, uint32(ud)+4)) = aIT
	*(*int32)(unsafe.Add(a, uint32(ud))) = aIU
	aI1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	S6 = 1
	S7 = aI1 + S6
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = S7
	S8 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	aI2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	S9 = 32 - aI2
	Ta = S6 << (uint(S9) % 32)
	aI3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aI3 != 0 {
		goto BS
	}
	ue = 0
BT:
	if uint32(S7+S8) < uint32(int32(uint32(ue*3)>>2)) {
		goto y
	}
	Tb = 2
	if uint32(S8) < uint32(int32(uint32(ue)>>(uint(Tb)%32))) {
		goto BU
	}
	Tc = Ta
BV:
	m.StepsLeft = b - 1
	aI4 = Fn3869(m, t, Tc, 0)
	a = m.M
	b = m.StepsLeft
	if aI4 != 2 {
		goto y
	}
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = uf
	aiB = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aiB + 256
	ug = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ug == uf {
		goto bE
	}
	Td = 32 - base.I32_wrap_i64(aiB)&255
	Te = int32(1) << (uint(Td) % 32)
	if 2 <= uint32(Td) {
		goto BW
	}
	kY = ug
	Tl = Te
BX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI9 = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = aI9 & -2
	Tm = Tl - 1
	if Tm != 0 {
		kY = kY + 4
		Tl = Tm
		goto BX
	}
BY:
	Tn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Tn == 0 {
		goto bE
	}
	aiC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	To = base.I32_wrap_i64(aiC) & 255
	Tp = 32 - To
	Tq = Tp
	Tr = To
	dN = Tn
	Ts = int32(1) << (uint(Tp) % 32)
	dO = uf
	aiD = aiC
BZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tt = 2
	uh = dN + dO<<(uint(Tt)%32)
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	Tu = 0
	if base.B2i32(uint32(Tt) <= uint32(ui))&base.B2i32(ui&1 == Tu) == Tu {
		goto B0
	}
	uj = int32(uint32(ui) >> (uint(Tr) % 32))
	Tv = dN + uj<<2
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	if Tw&1 != 0 {
		goto B1
	}
	um = uj
	un = Tv
	TC = Tw
B2:
	if um == dO {
		goto dY
	}
	TD = 2
	TE = dN + Ts<<(uint(TD)%32)
	TF = 3
	gf = TE + um<<(uint(TF)%32)
	cI = TE + dO<<(uint(TF)%32)
	TG = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	if uint32(TD) <= uint32(TC) {
		goto B3
	}
	aJb = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gf))) = TG
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = aJb
dY:
	aJc = *(*int32)(unsafe.Add(a, uint32(uh)))
	aJd = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = aJd
	*(*int32)(unsafe.Add(a, uint32(un))) = aJc | 1
	aZq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aJe = *(*int32)(unsafe.Add(a, uint32(t)+16))
	uo = aJe
	up = dO
	AG = aZq
B4:
	if uo == 0 {
		goto bE
	}
	TH = base.I32_wrap_i64(AG) & 255
	TI = 32 - TH
	TJ = int32(1) << (uint(TI) % 32)
	if uint32(up) < uint32(TJ) {
		Tq = TI
		Tr = TH
		dN = uo
		Ts = TJ
		dO = up
		aiD = AG
		goto BZ
	}
bE:
	goto y
BA:
	SD = kR + tY<<3
	aIR = *(*int32)(unsafe.Add(a, uint32(SD)))
	if aIR == dM {
		SO = tZ
		t3 = SD
		kV = SC
		goto dX
	}
	goto BB
BD:
	SK = kR + t2<<3
	aIS = *(*int32)(unsafe.Add(a, uint32(SK)))
	if aIS == dM {
		SO = t0
		t3 = SK
		kV = SJ
		goto dX
	}
	goto BE
BJ:
	SP = 1
	*(*int32)(unsafe.Add(a, uint32(kV))) = SP
	aIW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aIW + SP
	goto BK
BL:
	kW = ST
	goto BM
BN:
	if t4 != 0 {
		goto B5
	}
	SW = 0
B6:
	S2 = t6
	S3 = t7
	ud = t4 + SW<<2 + t5<<3
	goto BP
B5:
	SW = int32(1) << (uint(SS) % 32)
	goto B6
BQ:
	aI0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	S4 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aI0 - S4
	S5 = kW | S4
	goto BR
BS:
	ue = Ta
	goto BT
BU:
	Tc = Tb << (uint(S9) % 32)
	goto BV
BW:
	cH = ug
	Tf = Te & -4
B7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	kX = -2
	*(*int32)(unsafe.Add(a, uint32(cH))) = aI5 & kX
	Tg = 4
	Th = cH + Tg
	aI6 = *(*int32)(unsafe.Add(a, uint32(Th)))
	*(*int32)(unsafe.Add(a, uint32(Th))) = aI6 & kX
	Ti = cH + 8
	aI7 = *(*int32)(unsafe.Add(a, uint32(Ti)))
	*(*int32)(unsafe.Add(a, uint32(Ti))) = aI7 & kX
	Tj = cH + 12
	aI8 = *(*int32)(unsafe.Add(a, uint32(Tj)))
	*(*int32)(unsafe.Add(a, uint32(Tj))) = aI8 & kX
	Tk = Tf - Tg
	if Tk != 0 {
		cH = cH + 16
		Tf = Tk
		goto B7
	}
	goto BY
B0:
	uo = dN
	up = dO + 1
	AG = aiD
	goto B4
B1:
	Tx = -1
	uk = 1
	Ty = uj
B8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tz = 1
	ul = (uk + Ty) & int32(int64(Tx<<(uint(Tq)%32))^int64(Tx))
	TA = dN + ul<<2
	TB = *(*int32)(unsafe.Add(a, uint32(TA)))
	if TB&Tz != 0 {
		uk = uk + Tz
		Ty = ul
		goto B8
	}
	um = ul
	un = TA
	TC = TB
	goto B2
B3:
	aJa = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = 0
	aZp = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = aZp
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = aJa
	*(*int32)(unsafe.Add(a, uint32(gf))) = TG
	goto dY
A7:
	if aO != gb {
		goto B9
	}
Ca:
	us = gb + 4
	goto A8
B9:
	aJi = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = aJi
	goto Ca
Bb:
	lg = *(*int32)(unsafe.Add(a, uint32(k4)))
	uu = lg + 16
	aJl = m.G0
	H = aJl - 48
	m.G0 = H
	cJ = *(*int32)(unsafe.Add(a, uint32(uu)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cJ
	aJm = int32(*(*uint8)(unsafe.Add(a, uint32(uu)+8)))
	if cJ != 0 {
		goto Cb
	}
	lh = 0
Cc:
	gg = cJ + lh<<2
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = gg
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = gg
	uv = gg + lh*56
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = uv
	if cJ == 0 {
		lj = gg
		goto dZ
	}
	aJn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1 < uint32(aJn) {
		lj = gg
		goto dZ
	}
	li = cJ + 4
	gh = lh<<2 + cJ + 56
Cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(uv) <= uint32(gh) {
		goto Ce
	}
	aJo = *(*int32)(unsafe.Add(a, uint32(li)))
	if uint32(aJo) < 2 {
		li = li + 4
		gh = gh + 56
		goto Cd
	}
Ce:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = li
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = gh
	lj = gh
dZ:
	aJp = 0
	*(*uint16)(unsafe.Add(a, uint32(H)+36)) = uint16(aJp)
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = uu
	if lj != uv {
		goto Cf
	}
	u8 = kZ
	u9 = k0
	va = k1
	vb = k2
	vc = k3
	lw = ac
	vd = k5
	ve = k6
	vf = k7
	vg = k8
	vh = k9
	vi = la
	vj = lb
	vk = lc
	vl = ld
	vm = le
	vn = lf
Cg:
	m.StepsLeft = b - 1
	Fn6440(m, H+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 48
	VI = *(*int32)(unsafe.Add(a, uint32(lg)+60))
	VJ = VI
	lx = VI
Ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aKH = *(*int32)(unsafe.Add(a, uint32(lg)+64))
	if uint32(lx) < uint32(VJ+aKH<<2) {
		goto Ci
	}
Cj:
	XR = k4 + 4
	XS = *(*int32)(unsafe.Add(a, uint32(vd)+1752))
	if uint32(XS) <= uint32(XR) {
		kZ = u8
		k0 = u9
		k1 = va
		TR = XS
		k2 = vb
		k3 = vc
		k4 = XR
		ac = lw
		k5 = vd
		k6 = ve
		k7 = vf
		k8 = vg
		k9 = vh
		la = vi
		lb = vj
		lc = vk
		ld = vl
		le = vm
		lf = vn
		goto Ba
	}
	v7 = u8
	v8 = u9
	v9 = va
	XT = vb
	wa = vc
	XU = ve
	wb = vf
	wc = vg
	wd = vh
	we = vi
	wf = vj
	wg = vk
	wh = vl
	wi = vm
	wj = vn
	goto Bc
Cb:
	lh = int32(1) << (uint(32-aJm) % 32)
	goto Cc
Cf:
	B = lj
Ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = *(*int32)(unsafe.Add(a, uint32(B)+44))
	TS = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if TS == 0 {
		goto Cl
	}
	G = B + 8
	Z = lk
	a6 = lk
Cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJq = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aJq == 0 {
		as = Z
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(B)+24))
	TT = -2
	uw = *(*int32)(unsafe.Add(a, uint32(a6)))
	TU = uw * -480352335
	if uint32(TU) <= 1 {
		goto Cn
	}
	ll = TU & TT
Co:
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	lm = int32(uint32(ll) >> (uint(TV) % 32))
	TW = gi + lm<<2
	ux = *(*int32)(unsafe.Add(a, uint32(TW)))
	if ux == 0 {
		as = Z
		goto g
	}
	TX = 32 - TV
	if gi != 0 {
		goto Cp
	}
	TY = 0
Cq:
	uy = gi + TY<<2
	if ll == ux&-2 {
		goto Cr
	}
Cs:
	TZ = -1
	T1 = int32(int64(TZ<<(uint(TX)%32)) ^ int64(TZ))
	T2 = T1 & (lm + 1)
	T3 = gi + T2<<2
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)))
	if T4 == 0 {
		as = Z
		goto g
	}
	ln = T2
	T5 = T3
	uz = T4
	uA = 2
Ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ll == uz&-2 {
		goto Cu
	}
Cv:
	T6 = (ln + uA) & T1
	T7 = gi + T6<<2
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)))
	if T8 != 0 {
		ln = T6
		T5 = T7
		uz = T8
		uA = uA + 1
		goto Ct
	}
	as = Z
g:
	u5 = a6 + 4
	aKm = *(*int32)(unsafe.Add(a, uint32(B)+44))
	Vz = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if u5 != aKm+Vz<<2 {
		Z = as
		a6 = u5
		goto Cm
	}
	VA = as
	VB = u5
	VC = Vz
Cw:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = VC - (VB-VA)>>2
	aKn = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aKn == 0 {
		goto Cx
	}
Cy:
	aKE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aKF = *(*int32)(unsafe.Add(a, uint32(H)+20))
	VH = *(*int32)(unsafe.Add(a, uint32(H)+24))
	dV = aKE + 56
	lv = aKF + 4
Cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(VH) <= uint32(dV) {
		goto CA
	}
	aKG = *(*int32)(unsafe.Add(a, uint32(lv)))
	if uint32(aKG) < 2 {
		dV = dV + 56
		lv = lv + 4
		goto Cz
	}
CA:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = lv
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dV
	if dV != VH {
		B = dV
		goto Ck
	}
	u8 = kZ
	u9 = k0
	va = k1
	vb = k2
	vc = k3
	lw = ac
	vd = k5
	ve = k6
	vf = k7
	vg = k8
	vh = k9
	vi = la
	vj = lb
	vk = lc
	vl = ld
	vm = le
	vn = lf
	goto Cg
Cl:
	VA = lk
	VB = lk + TS<<2
	VC = 0
	goto Cw
Cn:
	ll = TT
	goto Co
Cp:
	TY = int32(1) << (uint(TX) % 32)
	goto Cq
d0:
	if uint32(Ua) < 2 {
		as = Z
		goto g
	}
	Ub = uy + T9<<3
	aJt = *(*int32)(unsafe.Add(a, uint32(Ub)+4))
	aJu = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJu)
	Uc = Ub + 4
	if aJt == 0 {
		goto CB
	}
	aJw = *(*int32)(unsafe.Add(a, uint32(ac)))
	aJx = *(*int32)(unsafe.Add(a, uint32(aJw)+12))
	m.StepsLeft = b - 1
	aJy = m.T0[aJx].(func(*base.Module, int32, int32, int32) int32)(m, ac, Uc, 8452984)
	a = m.M
	b = m.StepsLeft
	aJz = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJz)
	if aJy != 0 {
		goto d1
	}
	aJA = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if aJA&1 != 0 {
		goto CC
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
CD:
	aJC = *(*int32)(unsafe.Add(a, uint32(B)+28))
	Ue = 1
	Uf = aJC - Ue
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = Uf
	aJD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	aJE = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if aJE != 0 {
		goto CE
	}
	lo = 0
CF:
	if base.B2i32(uint32(lo) < 5)|base.B2i32(uint32(int32(uint32(lo)>>2)) < uint32(Uf)) != 0 {
		as = Z
		goto g
	}
	m.StepsLeft = b - 1
	aJF = Fn1130(m, G, int32(uint32(lo)>>1), 0)
	a = m.M
	b = m.StepsLeft
	as = Z
	goto g
Cr:
	aJr = *(*int32)(unsafe.Add(a, uint32(uy+lm<<3)))
	if aJr == uw {
		T9 = lm
		cK = TW
		Ua = ux
		goto d0
	}
	goto Cs
Cu:
	aJs = *(*int32)(unsafe.Add(a, uint32(uy+ln<<3)))
	if aJs == uw {
		T9 = ln
		cK = T5
		Ua = uz
		goto d0
	}
	goto Cv
d1:
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	aJG = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJG)
	if dP == 0 {
		goto CG
	}
	aJI = *(*int32)(unsafe.Add(a, uint32(ac)))
	aJJ = *(*int32)(unsafe.Add(a, uint32(aJI)+12))
	m.StepsLeft = b - 1
	aJK = m.T0[aJJ].(func(*base.Module, int32, int32, int32) int32)(m, ac, a6, 8397257)
	a = m.M
	b = m.StepsLeft
	aJL = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJL)
	if aJK != 0 {
		goto d2
	}
	aJM = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if aJM&1 != 0 {
		goto CH
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
CI:
	aJO = *(*int32)(unsafe.Add(a, uint32(B)+28))
	Uh = 1
	Ui = aJO - Uh
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = Ui
	aJP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	aJQ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if aJQ != 0 {
		goto CJ
	}
	lp = 0
CK:
	if base.B2i32(uint32(lp) < 5)|base.B2i32(uint32(int32(uint32(lp)>>2)) < uint32(Ui)) != 0 {
		as = Z
		goto g
	}
	m.StepsLeft = b - 1
	aJR = Fn1130(m, G, int32(uint32(lp)>>1), 0)
	a = m.M
	b = m.StepsLeft
	as = Z
	goto g
CB:
	aJv = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJv)
	goto d1
CC:
	Ud = 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Ud
	aJB = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = aJB + Ud
	goto CD
CE:
	lo = Ue << (uint(32-aJD) % 32)
	goto CF
d2:
	aJS = *(*int32)(unsafe.Add(a, uint32(Uc)))
	aJT = *(*int32)(unsafe.Add(a, uint32(aJS&-1048576)))
	b9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dP == b9 {
		u3 = dP
		u4 = b9
		goto d3
	}
	aJU = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aJU == 0 {
		dS = b9
		goto av
	}
	gj = *(*int32)(unsafe.Add(a, uint32(B)+24))
	Uj = -2
	Uk = dP * -480352335
	if uint32(Uk) <= 1 {
		goto CL
	}
	lq = Uk & Uj
CM:
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	uB = int32(uint32(lq) >> (uint(Ul) % 32))
	Um = gj + uB<<2
	uC = *(*int32)(unsafe.Add(a, uint32(Um)))
	if uC == 0 {
		dS = b9
		goto av
	}
	Un = 32 - Ul
	if gj != 0 {
		goto CN
	}
	Uo = 0
CO:
	Up = gj + Uo<<2
	if lq == uC&-2 {
		goto CP
	}
CQ:
	Ur = -1
	Us = int32(int64(Ur<<(uint(Un)%32)) ^ int64(Ur))
	Ut = Us & (uB + 1)
	Uu = gj + Ut<<2
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)))
	if Uv == 0 {
		dS = b9
		goto av
	}
	uD = Ut
	uE = Uv
	uF = 2
	Uw = Uu
CR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lq == uE&-2 {
		goto CS
	}
CT:
	Uy = (uD + uF) & Us
	Uz = gj + Uy<<2
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)))
	if UA != 0 {
		uD = Uy
		uE = UA
		uF = uF + 1
		Uw = Uz
		goto CR
	}
	dS = b9
av:
	u3 = dS
	u4 = dS
d3:
	aKl = *(*int32)(unsafe.Add(a, uint32(u3&-1048576)))
	if aJT|aKl == 0 {
		as = Z
		goto g
	}
	if Z != a6 {
		goto CU
	}
CV:
	as = Z + 4
	goto g
CG:
	aJH = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(aJH)
	goto d2
CH:
	Ug = 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Ug
	aJN = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = aJN + Ug
	goto CI
CJ:
	lp = Uh << (uint(32-aJP) % 32)
	goto CK
CL:
	lq = Uj
	goto CM
CN:
	Uo = int32(1) << (uint(Un) % 32)
	goto CO
d4:
	if uint32(UB) < 2 {
		u3 = b9
		u4 = b9
		goto d3
	}
	aiE = base.I64_extend_i32_u(UD) | base.I64_extend_i32_u(UC)<<32
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aiE
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = aiE
	UE = H + 8
	UF = *(*int32)(unsafe.Add(a, uint32(UE)))
	aJX = *(*int32)(unsafe.Add(a, uint32(UF)+4))
	*(*int64)(unsafe.Add(a, uint32(UF))) = 0
	aJY = *(*int32)(unsafe.Add(a, uint32(a6)))
	uG = *(*int32)(unsafe.Add(a, uint32(UE)+4))
	aJZ = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	if aJZ&1 != 0 {
		goto CW
	}
	*(*int32)(unsafe.Add(a, uint32(uG))) = 0
CX:
	aJ1 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	UH = 1
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aJ1 - UH
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	UJ = 32 - UI
	uH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	UK = -2
	aJ2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	UL = aJ2 * -480352335
	if uint32(UL) <= uint32(UH) {
		goto CY
	}
	lr = UL & UK
CZ:
	uI = int32(uint32(lr) >> (uint(UI) % 32))
	UM = 2
	uJ = uH + uI<<(uint(UM)%32)
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	if uint32(uK) < uint32(UM) {
		goto C0
	}
	UO = -1
	uL = 1
	UP = uJ
	UQ = uI
	UR = uK
C1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = 1
	*(*int32)(unsafe.Add(a, uint32(UP))) = UR | uM
	US = *(*int32)(unsafe.Add(a, uint32(G)+16))
	uN = (uL + UQ) & int32(int64(UO<<(uint(UJ)%32))^int64(UO))
	uO = US + uN<<2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	if uint32(uM) < uint32(uP) {
		uL = uL + uM
		UP = uO
		UQ = uN
		UR = uP
		goto C1
	}
	aJ3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	UT = uO
	UU = uP
	uQ = US + int32(1)<<(uint(32-aJ3)%32)<<2 + uN<<3
C2:
	if UU == 1 {
		goto C3
	}
	UW = lr
C4:
	*(*int32)(unsafe.Add(a, uint32(UT))) = UW
	*(*int32)(unsafe.Add(a, uint32(uQ)+4)) = aJX
	*(*int32)(unsafe.Add(a, uint32(uQ))) = aJY
	aJ5 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aJ5 + 1
	UX = *(*int32)(unsafe.Add(a, uint32(B)+32))
	aJ6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	aJ7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	UY = 32 - aJ7
	UZ = int32(1) << (uint(UY) % 32)
	aJ8 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if aJ8 != 0 {
		goto C5
	}
	uR = 0
C6:
	if uint32(UX+aJ6) < uint32(int32(uint32(uR*3)>>2)) {
		goto H
	}
	U0 = 2
	if uint32(UX) < uint32(int32(uint32(uR)>>(uint(U0)%32))) {
		goto C7
	}
	U1 = UZ
C8:
	m.StepsLeft = b - 1
	aJ9 = Fn1130(m, G, U1, 0)
	a = m.M
	b = m.StepsLeft
	if aJ9 != 2 {
		goto H
	}
	uS = 0
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = uS
	aiF = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aiF + 256
	uT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if uT == uS {
		goto H
	}
	U2 = 32 - base.I32_wrap_i64(aiF)&255
	U3 = int32(1) << (uint(U2) % 32)
	if 2 <= uint32(U2) {
		goto C9
	}
	lt = uT
	Va = U3
Da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aKe = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = aKe & -2
	Vb = Va - 1
	if Vb != 0 {
		lt = lt + 4
		Va = Vb
		goto Da
	}
Db:
	Vc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if Vc == 0 {
		goto H
	}
	aiG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	Vd = base.I32_wrap_i64(aiG) & 255
	Ve = 32 - Vd
	Vf = Ve
	Vg = Vd
	dQ = Vc
	Vh = int32(1) << (uint(Ve) % 32)
	dR = uS
	aiH = aiG
Dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vi = 2
	uU = dQ + dR<<(uint(Vi)%32)
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	Vj = 0
	if base.B2i32(uint32(Vi) <= uint32(uV))&base.B2i32(uV&1 == Vj) == Vj {
		goto Dd
	}
	uW = int32(uint32(uV) >> (uint(Vg) % 32))
	Vk = dQ + uW<<2
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)))
	if Vl&1 != 0 {
		goto De
	}
	uZ = uW
	u0 = Vk
	Vr = Vl
Df:
	if uZ == dR {
		goto d5
	}
	Vs = 2
	Vt = dQ + Vh<<(uint(Vs)%32)
	Vu = 3
	gk = Vt + uZ<<(uint(Vu)%32)
	cM = Vt + dR<<(uint(Vu)%32)
	Vv = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	if uint32(Vs) <= uint32(Vr) {
		goto Dg
	}
	aKg = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gk))) = Vv
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = aKg
d5:
	aKh = *(*int32)(unsafe.Add(a, uint32(uU)))
	aKi = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = aKi
	*(*int32)(unsafe.Add(a, uint32(u0))) = aKh | 1
	aZs = *(*int64)(unsafe.Add(a, uint32(G)+8))
	aKj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	u1 = aKj
	u2 = dR
	AH = aZs
Dh:
	if u1 == 0 {
		goto H
	}
	Vw = base.I32_wrap_i64(AH) & 255
	Vx = 32 - Vw
	Vy = int32(1) << (uint(Vx) % 32)
	if uint32(u2) < uint32(Vy) {
		Vf = Vx
		Vg = Vw
		dQ = u1
		Vh = Vy
		dR = u2
		aiH = AH
		goto Dc
	}
H:
	aKk = *(*int32)(unsafe.Add(a, uint32(a6)))
	dS = aKk
	goto av
CP:
	Uq = Up + uB<<3
	aJV = *(*int32)(unsafe.Add(a, uint32(Uq)))
	if aJV == dP {
		UB = uC
		UC = Um
		UD = Uq
		goto d4
	}
	goto CQ
CS:
	Ux = Up + uD<<3
	aJW = *(*int32)(unsafe.Add(a, uint32(Ux)))
	if aJW == dP {
		UB = uE
		UC = Uw
		UD = Ux
		goto d4
	}
	goto CT
CW:
	UG = 1
	*(*int32)(unsafe.Add(a, uint32(uG))) = UG
	aJ0 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aJ0 + UG
	goto CX
CY:
	lr = UK
	goto CZ
C0:
	if uH != 0 {
		goto Di
	}
	UN = 0
Dj:
	UT = uJ
	UU = uK
	uQ = uH + UN<<2 + uI<<3
	goto C2
Di:
	UN = int32(1) << (uint(UJ) % 32)
	goto Dj
C3:
	aJ4 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	UV = 1
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aJ4 - UV
	UW = lr | UV
	goto C4
C5:
	uR = UZ
	goto C6
C7:
	U1 = U0 << (uint(UY) % 32)
	goto C8
C9:
	cL = uT
	U4 = U3 & -4
Dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aKa = *(*int32)(unsafe.Add(a, uint32(cL)))
	ls = -2
	*(*int32)(unsafe.Add(a, uint32(cL))) = aKa & ls
	U5 = 4
	U6 = cL + U5
	aKb = *(*int32)(unsafe.Add(a, uint32(U6)))
	*(*int32)(unsafe.Add(a, uint32(U6))) = aKb & ls
	U7 = cL + 8
	aKc = *(*int32)(unsafe.Add(a, uint32(U7)))
	*(*int32)(unsafe.Add(a, uint32(U7))) = aKc & ls
	U8 = cL + 12
	aKd = *(*int32)(unsafe.Add(a, uint32(U8)))
	*(*int32)(unsafe.Add(a, uint32(U8))) = aKd & ls
	U9 = U4 - U5
	if U9 != 0 {
		cL = cL + 16
		U4 = U9
		goto Dk
	}
	goto Db
Dd:
	u1 = dQ
	u2 = dR + 1
	AH = aiH
	goto Dh
De:
	Vm = -1
	uX = 1
	Vn = uW
Dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vo = 1
	uY = (uX + Vn) & int32(int64(Vm<<(uint(Vf)%32))^int64(Vm))
	Vp = dQ + uY<<2
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)))
	if Vq&Vo != 0 {
		uX = uX + Vo
		Vn = uY
		goto Dl
	}
	uZ = uY
	u0 = Vp
	Vr = Vq
	goto Df
Dg:
	aKf = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = 0
	aZr = *(*int64)(unsafe.Add(a, uint32(gk)))
	*(*int64)(unsafe.Add(a, uint32(cM))) = aZr
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = aKf
	*(*int32)(unsafe.Add(a, uint32(gk))) = Vv
	goto d5
CU:
	*(*int32)(unsafe.Add(a, uint32(Z))) = u4
	goto CV
Cx:
	lu = *(*int32)(unsafe.Add(a, uint32(H)+32))
	u6 = H + 16
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	aKo = int32(*(*uint8)(unsafe.Add(a, uint32(u7))))
	if aKo&1 != 0 {
		goto Dm
	}
	*(*int32)(unsafe.Add(a, uint32(u7))) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(u6)))
	VF = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	switch VF {
	case 0, 4:
		goto Dn
	default:
	}
	aKw = *(*int32)(unsafe.Add(a, uint32(dU)+40))
	aKx = *(*int32)(unsafe.Add(a, uint32(dU)+52))
	aKy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aKw)+48)), base.Ui32(aKx<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, VF)
	a = m.M
	b = m.StepsLeft
Dn:
	VG = *(*int32)(unsafe.Add(a, uint32(dU)+24))
	if VG == 0 {
		goto d6
	}
	aKz = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	aKA = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+16)))
	aKB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aKz)+48)), base.Ui32(int32(12)<<(uint(32-aKA)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, VG)
	a = m.M
	b = m.StepsLeft
d6:
	aKC = *(*int32)(unsafe.Add(a, uint32(lu)+20))
	*(*int32)(unsafe.Add(a, uint32(lu)+20)) = aKC - 1
	aKD = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+37)) = uint8(aKD)
	goto Cy
Dm:
	*(*int32)(unsafe.Add(a, uint32(u7))) = 1
	dT = *(*int32)(unsafe.Add(a, uint32(u6)))
	VD = *(*int32)(unsafe.Add(a, uint32(dT)+44))
	switch VD {
	case 0, 4:
		goto Do
	default:
	}
	aKp = *(*int32)(unsafe.Add(a, uint32(dT)+40))
	aKq = *(*int32)(unsafe.Add(a, uint32(dT)+52))
	aKr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aKp)+48)), base.Ui32(aKq<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, VD)
	a = m.M
	b = m.StepsLeft
Do:
	VE = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	if VE != 0 {
		goto Dp
	}
Dq:
	aKv = *(*int32)(unsafe.Add(a, uint32(lu)+24))
	*(*int32)(unsafe.Add(a, uint32(lu)+24)) = aKv + 1
	goto d6
Dp:
	aKs = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	aKt = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+16)))
	aKu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aKs)+48)), base.Ui32(int32(12)<<(uint(32-aKt)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, VE)
	a = m.M
	b = m.StepsLeft
	goto Dq
Ci:
	ca = *(*int32)(unsafe.Add(a, uint32(lx)))
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+892)) = vo
	*(*int32)(unsafe.Add(a, uint32(ca)+952)) = vo
	aKI = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	if aKI == vo {
		goto Dr
	}
Ds:
	aKK = m.G0
	y = aKK - 48
	m.G0 = y
	u = ca + 104
	Q = ca + 136
	vp = *(*int32)(unsafe.Add(a, uint32(u)+36))
	VK = 0
	gl = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if base.B2i32(vp == VK)&base.B2i32(gl == 4) == VK {
		goto Dt
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = 0
	aKO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+44)))
	aKP = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+44)) = uint8(aKP)
	if aKO != 0 {
		goto d7
	}
	VM = ca + 148
Du:
	cb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cb
	aKQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cb != 0 {
		goto Dv
	}
	ly = 0
Dw:
	gm = cb + ly<<2
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = gm
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gm
	lz = gm + ly*28
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lz
	if cb != 0 {
		goto Dx
	}
	lS = gm
	vX = 0
d8:
	aLR = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(aLR)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = u
	if lS != lz {
		goto Dy
	}
Dz:
	m.StepsLeft = b - 1
	Fn5313(m, y+8)
	a = m.M
	b = m.StepsLeft
bF:
	if gl == 4 {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn1062(m, gl)
	a = m.M
	b = m.StepsLeft
d7:
	m.G0 = y + 48
DA:
	XP = lx + 4
	XQ = *(*int32)(unsafe.Add(a, uint32(lg)+60))
	if uint32(XQ) <= uint32(XP) {
		VJ = XQ
		lx = XP
		goto Ch
	}
	goto Cj
Dr:
	aKJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+148)))
	if aKJ&1 != 0 {
		goto DA
	}
	goto Ds
DB:
	aMj = m.G0
	ce = aMj - 1056
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = 8524949
	v6 = ce + 32
	m.StepsLeft = b - 1
	Fn3720(m, v6, 8452071, ce+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ce))) = v6
	aMk = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aMk, 8631474, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = v6
	base.Wasm_trap_unreachable()
	for {
	}
DC:
	aMh = m.G0
	cd = aMh - 1056
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 8524949
	v5 = cd + 32
	m.StepsLeft = b - 1
	Fn3720(m, v5, 8452071, cd+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(cd))) = v5
	aMi = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn973(m, aMi, 8631474, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = v5
	base.Wasm_trap_unreachable()
	for {
	}
Dx:
	aLP = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1 < uint32(aLP) {
		lS = gm
		vX = cb
		goto d8
	}
	gA = ly<<2 + cb + 28
	gB = cb + 4
DD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(lz) <= uint32(gA) {
		goto DE
	}
	aLQ = *(*int32)(unsafe.Add(a, uint32(gB)))
	if uint32(aLQ) < 2 {
		gA = gA + 28
		gB = gB + 4
		goto DD
	}
DE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gA
	lS = gA
	vX = gB
	goto d8
DF:
	VN = 1
	vq = gl
DG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if VN == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(vq)))
	if S != 0 {
		goto DH
	}
	lD = -2
DI:
	lE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aiK = *(*int64)(unsafe.Add(a, uint32(u)+8))
	V8 = base.I32_wrap_i64(aiK) & 255
	vx = int32(uint32(lD) >> (uint(V8) % 32))
	vy = lE + vx<<2
	V9 = *(*int32)(unsafe.Add(a, uint32(vy)))
	if V9 == 0 {
		goto h
	}
	Wa = 32 - V8
	Wb = int32(1) << (uint(Wa) % 32)
	if lD == V9&-2 {
		goto DJ
	}
	Ww = Wa
	lI = lE
	Wx = Wb
	aiO = aiK
DK:
	Wy = -1
	Wz = int32(int64(Wy<<(uint(Ww)%32)) ^ int64(Wy))
	vG = Wz & (vx + 1)
	WA = lI + vG<<2
	WB = *(*int32)(unsafe.Add(a, uint32(WA)))
	if WB == 0 {
		goto h
	}
	WC = 2
	WD = WB
	WE = vG
	vH = WC
	WF = lI
	lJ = lI + Wx<<(uint(WC)%32) + vG*28
	vI = WA
	aiP = aiO
DL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lD == WD&-2 {
		goto DM
	}
	gx = WF
	AI = aiP
DN:
	if gx != 0 {
		goto DO
	}
	WY = 0
DP:
	WZ = 2
	vP = (WE + vH) & Wz
	W0 = gx + vP<<(uint(WZ)%32)
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)))
	if W1 != 0 {
		WD = W1
		WE = vP
		vH = vH + 1
		WF = gx
		lJ = gx + WY<<(uint(WZ)%32) + vP*28
		vI = W0
		aiP = AI
		goto DL
	}
h:
	Xr = vq + 4
	if Xr == gl+vp<<2 {
		goto bF
	}
	aLO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	VN = aLO
	vq = Xr
	goto DG
Dt:
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 4
	aKL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+44)))
	aKM = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+44)) = uint8(aKM)
	VL = ca + 148
	if aKL == 0 {
		VM = VL
		goto Du
	}
	if vp == 0 {
		goto bF
	}
	aKN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aKN == 0 {
		goto bF
	}
	goto DF
Dv:
	ly = int32(1) << (uint(32-aKQ) % 32)
	goto Dw
DH:
	gn = 0
	VO = S & -1048576
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	if VP == gn {
		goto DQ
	}
	aKT = *(*int32)(unsafe.Add(a, uint32(S-8)))
	VQ = aKT & 3
DR:
	if VQ != 0 {
		goto d9
	}
	aKU = *(*int32)(unsafe.Add(a, uint32(S)))
	aKV = int32(*(*uint8)(unsafe.Add(a, uint32(aKU)+4)))
	if aKV&16 == 0 {
		goto d9
	}
	aKW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aiI = *(*int64)(unsafe.Add(a, uint32(aKW-8)))
	if 1 < uint64(aiI) {
		aiJ = aiI
		goto ea
	}
	vw = 0
eb:
	if vw == 0 {
		goto h
	}
	V5 = -2
	aZu = *(*int64)(unsafe.Add(a, uint32(y)+8))
	V6 = base.I32_wrap_i64(aZu) * -1640531527
	if uint32(V6) <= 1 {
		goto DS
	}
	V7 = V6 & V5
DT:
	lD = V7
	goto DI
I:
	vw = gq
	goto eb
ea:
	*(*int64)(unsafe.Add(a, uint32(y+8))) = aiJ
	gq = 1
	goto I
d9:
	if VP != 0 {
		goto DU
	}
	VR = VO + 32
DV:
	vr = *(*int32)(unsafe.Add(a, uint32(VR)))
	aKY = *(*int32)(unsafe.Add(a, uint32(vr)+1724))
	if aKY == 0 {
		goto DW
	}
	gp = *(*int32)(unsafe.Add(a, uint32(vr)+1720))
	VS = -2
	VT = S * -480352335
	if uint32(VT) <= 1 {
		goto DX
	}
	lA = VT & VS
DY:
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(vr)+1712)))
	lB = int32(uint32(lA) >> (uint(VU) % 32))
	vs = *(*int32)(unsafe.Add(a, uint32(gp+lB<<2)))
	if vs == 0 {
		gq = gn
		goto I
	}
	VV = 32 - VU
	if gp != 0 {
		goto DZ
	}
	VW = 0
D0:
	vt = gp + VW<<2
	if lA == vs&-2 {
		goto D1
	}
D2:
	VX = -1
	VY = int32(int64(VX<<(uint(VV)%32)) ^ int64(VX))
	VZ = VY & (lB + 1)
	V0 = *(*int32)(unsafe.Add(a, uint32(gp+VZ<<2)))
	if V0 == 0 {
		gq = gn
		goto I
	}
	lC = VZ
	vu = V0
	vv = 2
D3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lA == vu&-2 {
		goto D4
	}
D5:
	V1 = (lC + vv) & VY
	V2 = *(*int32)(unsafe.Add(a, uint32(gp+V1<<2)))
	if V2 != 0 {
		lC = V1
		vu = V2
		vv = vv + 1
		goto D3
	}
	gq = gn
	goto I
DQ:
	aKR = int32(*(*uint8)(unsafe.Add(a, uint32(S&-4096)+4)))
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR<<2)+uint32(_consts[105])))
	VQ = aKS
	goto DR
DU:
	aKX = *(*int32)(unsafe.Add(a, uint32(S-8)))
	VR = aKX & -4
	goto DV
DW:
	vw = 0
	goto eb
DX:
	lA = VS
	goto DY
DZ:
	VW = int32(1) << (uint(VV) % 32)
	goto D0
ec:
	if uint32(V4) < 2 {
		gq = gn
		goto I
	}
	aZt = *(*int64)(unsafe.Add(a, uint32(vt+V3<<4)+8))
	aiJ = aZt
	goto ea
D1:
	aKZ = *(*int32)(unsafe.Add(a, uint32(vt+lB<<4)))
	if aKZ == S {
		V3 = lB
		V4 = vs
		goto ec
	}
	goto D2
D4:
	aK0 = *(*int32)(unsafe.Add(a, uint32(vt+lC<<4)))
	if aK0 == S {
		V3 = lC
		V4 = vu
		goto ec
	}
	goto D5
DS:
	V7 = V5
	goto DT
aw:
	aLp = *(*int32)(unsafe.Add(a, uint32(gy)))
	if uint32(aLp) < 2 {
		goto h
	}
	aLq = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	m.StepsLeft = b - 1
	aLr = Fn5311(m, cc+4, lw, aLq)
	a = m.M
	b = m.StepsLeft
	if aLr != 0 {
		goto D6
	}
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = gy
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = cc
	aZC = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y))) = aZC
	aiS = *(*int64)(unsafe.Add(a, uint32(y)))
	cN = base.I32_wrap_i64(aiS)
	Xm = cN + 20
	vU = base.I32_wrap_i64(int64(uint64(aiS) >> 32))
	aLC = int32(*(*uint8)(unsafe.Add(a, uint32(vU))))
	if aLC&1 != 0 {
		goto D7
	}
	Xo = 0
	*(*int32)(unsafe.Add(a, uint32(vU))) = Xo
	vW = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if base.B2i32(Xm == vW)|base.B2i32(vW == Xo) != 0 {
		goto ed
	}
	aLH = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aLI = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	aLJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aLH)+48)), base.Ui32(aLI<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, vW)
	a = m.M
	b = m.StepsLeft
ed:
	aLK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Xp = 1
	Xq = aLK - Xp
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Xq
	aLL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	aLM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aLM != 0 {
		goto D8
	}
	lR = 0
D9:
	if base.B2i32(uint32(lR) < 5)|base.B2i32(uint32(int32(uint32(lR)>>2)) < uint32(Xq)) == 0 {
		goto Ea
	}
Eb:
	goto h
DJ:
	if lE != 0 {
		goto Ec
	}
	Wc = 0
Ed:
	vz = lE + Wc<<2 + vx*28
	aP = *(*int32)(unsafe.Add(a, uint32(vz)))
	if aP == S {
		cc = vz
		gy = vy
		goto aw
	}
	Wd = 0
	if base.B2i32(S == Wd)|base.B2i32(aP == Wd) != 0 {
		goto ee
	}
	gr = 0
	We = aP & -1048576
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	if Wf == gr {
		goto Ee
	}
	aK3 = *(*int32)(unsafe.Add(a, uint32(aP-8)))
	Wg = aK3 & 3
Ef:
	if Wg != 0 {
		goto ef
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aK5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK4)+4)))
	if aK5&16 == 0 {
		goto ef
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aiL = *(*int64)(unsafe.Add(a, uint32(aK6-8)))
	if 1 < uint64(aiL) {
		aiM = aiL
		goto eg
	}
	vF = 0
eh:
	if vF == 0 {
		goto ee
	}
	aZw = *(*int64)(unsafe.Add(a, uint32(y)+40))
	m.StepsLeft = b - 1
	aLb = Fn1423(m, S, y+8)
	a = m.M
	b = m.StepsLeft
	if aLb == 0 {
		goto DC
	}
	aZx = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aZw == aZx {
		cc = vz
		gy = vy
		goto aw
	}
ee:
	aiN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	Wv = 32 - base.I32_wrap_i64(aiN)&255
	aLc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Ww = Wv
	lI = aLc
	Wx = int32(1) << (uint(Wv) % 32)
	aiO = aiN
	goto DK
Ec:
	Wc = Wb
	goto Ed
J:
	vF = gt
	goto eh
eg:
	*(*int64)(unsafe.Add(a, uint32(y+40))) = aiM
	gt = 1
	goto J
ef:
	if Wf != 0 {
		goto Eg
	}
	Wh = We + 32
Eh:
	vA = *(*int32)(unsafe.Add(a, uint32(Wh)))
	aK8 = *(*int32)(unsafe.Add(a, uint32(vA)+1724))
	if aK8 == 0 {
		goto Ei
	}
	gs = *(*int32)(unsafe.Add(a, uint32(vA)+1720))
	Wi = -2
	Wj = aP * -480352335
	if uint32(Wj) <= 1 {
		goto Ej
	}
	lF = Wj & Wi
Ek:
	Wk = int32(*(*uint8)(unsafe.Add(a, uint32(vA)+1712)))
	lG = int32(uint32(lF) >> (uint(Wk) % 32))
	vB = *(*int32)(unsafe.Add(a, uint32(gs+lG<<2)))
	if vB == 0 {
		gt = gr
		goto J
	}
	Wl = 32 - Wk
	if gs != 0 {
		goto El
	}
	Wm = 0
Em:
	vC = gs + Wm<<2
	if lF == vB&-2 {
		goto En
	}
Eo:
	Wn = -1
	Wo = int32(int64(Wn<<(uint(Wl)%32)) ^ int64(Wn))
	Wp = Wo & (lG + 1)
	Wq = *(*int32)(unsafe.Add(a, uint32(gs+Wp<<2)))
	if Wq == 0 {
		gt = gr
		goto J
	}
	lH = Wp
	vD = Wq
	vE = 2
Ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lF == vD&-2 {
		goto Eq
	}
Er:
	Wr = (lH + vE) & Wo
	Ws = *(*int32)(unsafe.Add(a, uint32(gs+Wr<<2)))
	if Ws != 0 {
		lH = Wr
		vD = Ws
		vE = vE + 1
		goto Ep
	}
	gt = gr
	goto J
Ee:
	aK1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP&-4096)+4)))
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1<<2)+uint32(_consts[105])))
	Wg = aK2
	goto Ef
Eg:
	aK7 = *(*int32)(unsafe.Add(a, uint32(aP-8)))
	Wh = aK7 & -4
	goto Eh
Ei:
	vF = 0
	goto eh
Ej:
	lF = Wi
	goto Ek
El:
	Wm = int32(1) << (uint(Wl) % 32)
	goto Em
ei:
	if uint32(Wu) < 2 {
		gt = gr
		goto J
	}
	aZv = *(*int64)(unsafe.Add(a, uint32(vC+Wt<<4)+8))
	aiM = aZv
	goto eg
En:
	aK9 = *(*int32)(unsafe.Add(a, uint32(vC+lG<<4)))
	if aK9 == aP {
		Wt = lG
		Wu = vB
		goto ei
	}
	goto Eo
Eq:
	aLa = *(*int32)(unsafe.Add(a, uint32(vC+lH<<4)))
	if aLa == aP {
		Wt = lH
		Wu = vD
		goto ei
	}
	goto Er
DM:
	aQ = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if aQ == S {
		cc = lJ
		gy = vI
		goto aw
	}
	WG = 0
	if base.B2i32(S == WG)|base.B2i32(aQ == WG) != 0 {
		goto ej
	}
	gu = 0
	WH = aQ & -1048576
	WI = *(*int32)(unsafe.Add(a, uint32(WH)))
	if WI == gu {
		goto Es
	}
	aLf = *(*int32)(unsafe.Add(a, uint32(aQ-8)))
	WJ = aLf & 3
Et:
	if WJ != 0 {
		goto ek
	}
	aLg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aLh = int32(*(*uint8)(unsafe.Add(a, uint32(aLg)+4)))
	if aLh&16 == 0 {
		goto ek
	}
	aLi = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aiQ = *(*int64)(unsafe.Add(a, uint32(aLi-8)))
	if 1 < uint64(aiQ) {
		aiR = aiQ
		goto el
	}
	vO = 0
em:
	if vO == 0 {
		goto ej
	}
	aZz = *(*int64)(unsafe.Add(a, uint32(y)+40))
	m.StepsLeft = b - 1
	aLn = Fn1423(m, S, y+8)
	a = m.M
	b = m.StepsLeft
	if aLn == 0 {
		goto DB
	}
	aZA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aZz == aZA {
		cc = lJ
		gy = vI
		goto aw
	}
ej:
	aZB = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aLo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gx = aLo
	AI = aZB
	goto DN
K:
	vO = gw
	goto em
el:
	*(*int64)(unsafe.Add(a, uint32(y+40))) = aiR
	gw = 1
	goto K
ek:
	if WI != 0 {
		goto Eu
	}
	WK = WH + 32
Ev:
	vJ = *(*int32)(unsafe.Add(a, uint32(WK)))
	aLk = *(*int32)(unsafe.Add(a, uint32(vJ)+1724))
	if aLk == 0 {
		goto Ew
	}
	gv = *(*int32)(unsafe.Add(a, uint32(vJ)+1720))
	WL = -2
	WM = aQ * -480352335
	if uint32(WM) <= 1 {
		goto Ex
	}
	lK = WM & WL
Ey:
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(vJ)+1712)))
	lL = int32(uint32(lK) >> (uint(WN) % 32))
	vK = *(*int32)(unsafe.Add(a, uint32(gv+lL<<2)))
	if vK == 0 {
		gw = gu
		goto K
	}
	WO = 32 - WN
	if gv != 0 {
		goto Ez
	}
	WP = 0
EA:
	vL = gv + WP<<2
	if lK == vK&-2 {
		goto EB
	}
EC:
	WQ = -1
	WR = int32(int64(WQ<<(uint(WO)%32)) ^ int64(WQ))
	WS = WR & (lL + 1)
	WT = *(*int32)(unsafe.Add(a, uint32(gv+WS<<2)))
	if WT == 0 {
		gw = gu
		goto K
	}
	lM = WS
	vM = WT
	vN = 2
ED:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lK == vM&-2 {
		goto EE
	}
EF:
	WU = (lM + vN) & WR
	WV = *(*int32)(unsafe.Add(a, uint32(gv+WU<<2)))
	if WV != 0 {
		lM = WU
		vM = WV
		vN = vN + 1
		goto ED
	}
	gw = gu
	goto K
Es:
	aLd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ&-4096)+4)))
	aLe = *(*int32)(unsafe.Add(a, uint32(aLd<<2)+uint32(_consts[105])))
	WJ = aLe
	goto Et
Eu:
	aLj = *(*int32)(unsafe.Add(a, uint32(aQ-8)))
	WK = aLj & -4
	goto Ev
Ew:
	vO = 0
	goto em
Ex:
	lK = WL
	goto Ey
Ez:
	WP = int32(1) << (uint(WO) % 32)
	goto EA
en:
	if uint32(WX) < 2 {
		gw = gu
		goto K
	}
	aZy = *(*int64)(unsafe.Add(a, uint32(vL+WW<<4)+8))
	aiR = aZy
	goto el
EB:
	aLl = *(*int32)(unsafe.Add(a, uint32(vL+lL<<4)))
	if aLl == aQ {
		WW = lL
		WX = vK
		goto en
	}
	goto EC
EE:
	aLm = *(*int32)(unsafe.Add(a, uint32(vL+lM<<4)))
	if aLm == aQ {
		WW = lM
		WX = vM
		goto en
	}
	goto EF
DO:
	WY = int32(1) << (uint(32-base.I32_wrap_i64(AI)&255) % 32)
	goto DP
D6:
	aLs = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	aLt = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if uint32(aLt) <= uint32(aLs) {
		goto h
	}
	W2 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	aLu = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if W2 == aLu {
		goto EG
	}
	Xl = W2
EH:
	aLz = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(aLz+Xl<<2))) = S
	aLA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aLA + 1
	goto h
EI:
	aLB = 0
	*(*uint8)(unsafe.Add(a, uint32(VL))) = uint8(aLB)
	goto h
EG:
	W3 = 0
	lN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if lN != 4 {
		goto EJ
	}
	m.StepsLeft = b - 1
	vQ = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if vQ == 0 {
		goto EK
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if W4 != 0 {
		goto EL
	}
EM:
	W8 = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = W8
	*(*int32)(unsafe.Add(a, uint32(Q))) = vQ
	gz = W8
ax:
	if gz == 0 {
		goto EI
	}
	aLy = *(*int32)(unsafe.Add(a, uint32(u)+36))
	Xl = aLy
	goto EH
eo:
	gz = Xk
	goto ax
ep:
	m.StepsLeft = b - 1
	Fn1062(m, Xh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Xj
	*(*int32)(unsafe.Add(a, uint32(Q))) = Xi
	Xk = 1
	goto eo
EN:
	vS = 1
	Xa = 0
	Xb = 3
	Xc = lO << (uint(Xb) % 32)
	Xd = lO<<(uint(vS)%32) | base.B2i32(uint32(Xb) < uint32(vS<<(uint(Xa-base.I32_clz(Xc-vS))%32)-Xc))
	m.StepsLeft = b - 1
	vT = Fn1061(m, Xd<<2)
	a = m.M
	b = m.StepsLeft
	if vT == Xa {
		Xk = W3
		goto eo
	}
	lQ = W3
EO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xe = lN + lQ
	aLw = *(*int32)(unsafe.Add(a, uint32(Xe)))
	*(*int32)(unsafe.Add(a, uint32(Xe))) = 0
	*(*int32)(unsafe.Add(a, uint32(lQ+vT))) = aLw
	Xf = lQ + 4
	Xg = *(*int32)(unsafe.Add(a, uint32(Q)))
	aLx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(lN+Xf) < uint32(Xg+aLx<<2) {
		lQ = Xf
		goto EO
	}
	Xh = Xg
	Xi = vT
	Xj = Xd
	goto ep
EP:
	m.StepsLeft = b - 1
	W9 = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if W9 != 0 {
		Xh = lN
		Xi = W9
		Xj = 1
		goto ep
	}
	gz = 0
	goto ax
EJ:
	lO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if lO == 0 {
		goto EP
	}
	if uint32(lO) < 268435456 {
		goto EN
	}
	gz = 0
	goto ax
EK:
	gz = 0
	goto ax
EL:
	W5 = 4
	vR = vQ
	lP = W5
EQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLv = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	*(*int32)(unsafe.Add(a, uint32(vR))) = aLv
	W6 = 4
	W7 = lP + W6
	if uint32(W7) < uint32(W4<<2+W5) {
		vR = vR + W6
		lP = W7
		goto EQ
	}
	goto EM
D7:
	*(*int32)(unsafe.Add(a, uint32(vU))) = 1
	vV = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	Xn = 0
	if base.B2i32(Xm == vV)|base.B2i32(vV == Xn) == Xn {
		goto ER
	}
ES:
	aLG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aLG + 1
	goto ed
ER:
	aLD = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aLE = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	aLF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aLD)+48)), base.Ui32(aLE<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, vV)
	a = m.M
	b = m.StepsLeft
	goto ES
D8:
	lR = Xp << (uint(32-aLL) % 32)
	goto D9
Ea:
	m.StepsLeft = b - 1
	aLN = Fn5309(m, u, int32(uint32(lR)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto Eb
Dy:
	bE = lS
	cO = vX
	lT = lz
ET:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLS = *(*int32)(unsafe.Add(a, uint32(bE)))
	aLT = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	m.StepsLeft = b - 1
	aLU = Fn5311(m, bE+4, lw, aLT)
	a = m.M
	b = m.StepsLeft
	if aLU != 0 {
		goto EU
	}
	aL5 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if aL5&1 != 0 {
		goto EV
	}
	XN = 0
	*(*int32)(unsafe.Add(a, uint32(cO))) = XN
	dW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	v3 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if base.B2i32(v3 == dW+20)|base.B2i32(v3 == XN) != 0 {
		v4 = dW
		goto eq
	}
	aMa = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	aMb = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	aMc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aMa)+48)), base.Ui32(aMb<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, v3)
	a = m.M
	b = m.StepsLeft
	v4 = dW
eq:
	aMd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	XO = 1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aMd - XO
	*(*uint8)(unsafe.Add(a, uint32(y)+29)) = uint8(XO)
	aMe = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aMf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	lY = v4
	lZ = aMe
	dX = aMf
bG:
	gE = lZ + 4
	dY = lY + 28
EW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gE
	if uint32(dX) <= uint32(dY) {
		goto EX
	}
	aMg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if uint32(aMg) < 2 {
		gE = gE + 4
		dY = dY + 28
		goto EW
	}
EX:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dY
	if dY != dX {
		bE = dY
		cO = gE
		lT = dX
		goto ET
	}
	goto Dz
EU:
	aLV = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	aLW = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if uint32(aLW) <= uint32(aLV) {
		lY = bE
		lZ = cO
		dX = lT
		goto bG
	}
	Xs = *(*int32)(unsafe.Add(a, uint32(u)+36))
	aLX = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if Xs == aLX {
		goto EY
	}
	XL = Xs
EZ:
	aL2 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(aL2+XL<<2))) = aLS
	aL3 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aL3 + 1
	lY = bE
	lZ = cO
	dX = lT
	goto bG
E0:
	aL4 = 0
	*(*uint8)(unsafe.Add(a, uint32(VM))) = uint8(aL4)
	lY = bE
	lZ = cO
	dX = lT
	goto bG
EY:
	Xt = 0
	lU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if lU != 4 {
		goto E1
	}
	m.StepsLeft = b - 1
	vY = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if vY == 0 {
		goto E2
	}
	Xu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if Xu != 0 {
		goto E3
	}
E4:
	Xy = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Xy
	*(*int32)(unsafe.Add(a, uint32(Q))) = vY
	gC = Xy
ay:
	if gC == 0 {
		goto E0
	}
	aL1 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	XL = aL1
	goto EZ
er:
	gC = XK
	goto ay
es:
	m.StepsLeft = b - 1
	Fn1062(m, XH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = XJ
	*(*int32)(unsafe.Add(a, uint32(Q))) = XI
	XK = 1
	goto er
E5:
	v0 = 1
	XA = 0
	XB = 3
	XC = lV << (uint(XB) % 32)
	XD = lV<<(uint(v0)%32) | base.B2i32(uint32(XB) < uint32(v0<<(uint(XA-base.I32_clz(XC-v0))%32)-XC))
	m.StepsLeft = b - 1
	v1 = Fn1061(m, XD<<2)
	a = m.M
	b = m.StepsLeft
	if v1 == XA {
		XK = Xt
		goto er
	}
	lX = Xt
E6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XE = lU + lX
	aLZ = *(*int32)(unsafe.Add(a, uint32(XE)))
	*(*int32)(unsafe.Add(a, uint32(XE))) = 0
	*(*int32)(unsafe.Add(a, uint32(lX+v1))) = aLZ
	XF = lX + 4
	XG = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(lU+XF) < uint32(XG+aL0<<2) {
		lX = XF
		goto E6
	}
	XH = XG
	XI = v1
	XJ = XD
	goto es
E7:
	m.StepsLeft = b - 1
	Xz = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Xz != 0 {
		XH = lU
		XI = Xz
		XJ = 1
		goto es
	}
	gC = 0
	goto ay
E1:
	lV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if lV == 0 {
		goto E7
	}
	if uint32(lV) < 268435456 {
		goto E5
	}
	gC = 0
	goto ay
E2:
	gC = 0
	goto ay
E3:
	Xv = 4
	vZ = vY
	lW = Xv
E8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLY = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = 0
	*(*int32)(unsafe.Add(a, uint32(vZ))) = aLY
	Xw = 4
	Xx = lW + Xw
	if uint32(Xx) < uint32(Xu<<2+Xv) {
		vZ = vZ + Xw
		lW = Xx
		goto E8
	}
	goto E4
EV:
	*(*int32)(unsafe.Add(a, uint32(cO))) = 1
	gD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	XM = 0
	if base.B2i32(v2 == gD+20)|base.B2i32(v2 == XM) == XM {
		goto E9
	}
Fa:
	aL9 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aL9 + 1
	v4 = gD
	goto eq
E9:
	aL6 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	aL7 = *(*int32)(unsafe.Add(a, uint32(gD)+16))
	aL8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aL6)+48)), base.Ui32(aL7<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, v2)
	a = m.M
	b = m.StepsLeft
	goto Fa
yp:
	wt = ws
	XY = XW << 2
Fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(wt)))
	aMm = int32(*(*uint8)(unsafe.Add(a, uint32(gF&-1048576)+8)))
	if aMm == 4 {
		goto Fc
	}
Fd:
	aMp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)))))
	if aMp&1 != 0 {
		goto Fe
	}
	gG = gF
Ff:
	aiT = int64(*(*uint32)(unsafe.Add(a, uint32(gG+72))))
	aiU = 0
	*(*int64)(unsafe.Add(a, uint32(gG+96))) = base.I64_extend_i32_u(base.B2i32(aiT != aiU)) | -515396075520
	if base.B2i32(gG == 0)|base.B2i32(aiT == aiU) != 0 {
		goto et
	}
	XZ = *(*int32)(unsafe.Add(a, uint32(i)+848))
	aMr = *(*int32)(unsafe.Add(a, uint32(i)+852))
	if XZ == aMr {
		goto Fg
	}
	X1 = XZ
Fh:
	aMu = *(*int32)(unsafe.Add(a, uint32(i)+844))
	*(*int32)(unsafe.Add(a, uint32(aMu+X1<<2))) = gG
	aMv = *(*int32)(unsafe.Add(a, uint32(i)+848))
	*(*int32)(unsafe.Add(a, uint32(i)+848)) = aMv + 1
et:
	X2 = 4
	X3 = XY - X2
	if X3 != 0 {
		wt = wt + X2
		XY = X3
		goto Fb
	}
	goto yq
Fc:
	aMn = 0
	aMo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)))))
	if aMo&1 == aMn {
		goto et
	}
	goto Fd
Fe:
	aMq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)))))
	gG = aMq & -8
	goto Ff
Fg:
	X0 = 3
	m.StepsLeft = b - 1
	aMs = Fn11080(m, XX, 1, 4, 2, X0, X0, 268435455)
	a = m.M
	b = m.StepsLeft
	if aMs == 0 {
		goto jp
	}
	aMt = *(*int32)(unsafe.Add(a, uint32(i)+848))
	X1 = aMt
	goto Fh
yr:
	wv = wu
	X6 = X4 << 2
Fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int32)(unsafe.Add(a, uint32(wv)))
	aMw = int32(*(*uint8)(unsafe.Add(a, uint32(gH&-1048576)+8)))
	if aMw == 4 {
		goto Fj
	}
Fk:
	aMz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gH)))))
	if aMz&1 != 0 {
		goto Fl
	}
	gI = gH
Fm:
	aiV = int64(*(*uint32)(unsafe.Add(a, uint32(gI+72))))
	aiW = 0
	*(*int64)(unsafe.Add(a, uint32(gI+96))) = base.I64_extend_i32_u(base.B2i32(aiV != aiW)) | -515396075520
	if base.B2i32(gI == 0)|base.B2i32(aiV == aiW) != 0 {
		goto eu
	}
	X7 = *(*int32)(unsafe.Add(a, uint32(i)+860))
	aMB = *(*int32)(unsafe.Add(a, uint32(i)+864))
	if X7 == aMB {
		goto Fn
	}
	X9 = X7
Fo:
	aME = *(*int32)(unsafe.Add(a, uint32(i)+856))
	*(*int32)(unsafe.Add(a, uint32(aME+X9<<2))) = gI
	aMF = *(*int32)(unsafe.Add(a, uint32(i)+860))
	*(*int32)(unsafe.Add(a, uint32(i)+860)) = aMF + 1
eu:
	Ya = 4
	Yb = X6 - Ya
	if Yb != 0 {
		wv = wv + Ya
		X6 = Yb
		goto Fi
	}
	goto ys
Fj:
	aMx = 0
	aMy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gH)))))
	if aMy&1 == aMx {
		goto eu
	}
	goto Fk
Fl:
	aMA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gH)))))
	gI = aMA & -8
	goto Fm
Fn:
	X8 = 3
	m.StepsLeft = b - 1
	aMC = Fn11080(m, X5, 1, 4, 2, X8, X8, 268435455)
	a = m.M
	b = m.StepsLeft
	if aMC == 0 {
		goto jo
	}
	aMD = *(*int32)(unsafe.Add(a, uint32(i)+860))
	X9 = aMD
	goto Fo
yt:
	m.StepsLeft = b - 1
	Fn1062(m, wu)
	a = m.M
	b = m.StepsLeft
	goto yu
yv:
	m.StepsLeft = b - 1
	Fn1062(m, ws)
	a = m.M
	b = m.StepsLeft
	goto yw
dN:
	if dZ == l4 {
		l8 = dZ
		goto br
	}
	Yi = dZ + 4
	if Yi == l4 {
		l8 = dZ
		goto br
	}
	l6 = Yi
	l7 = dZ
Fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yj = *(*int32)(unsafe.Add(a, uint32(l6)))
	aML = *(*int32)(unsafe.Add(a, uint32(Yj)))
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)+40))
	m.StepsLeft = b - 1
	aMN = m.T0[aMM].(func(*base.Module, int32) int32)(m, Yj)
	a = m.M
	b = m.StepsLeft
	if aMN == 0 {
		goto Fq
	}
	wy = l7
Fr:
	Yk = l6 + 4
	if Yk != l4 {
		l6 = Yk
		l7 = wy
		goto Fp
	}
	l8 = wy
	goto br
Fq:
	aMO = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = aMO
	wy = l7 + 4
	goto Fr
yy:
	l9 = int32(1) << (uint(32-aMR) % 32)
	goto yz
yA:
	gL = wA
	mb = 0
	goto bs
yC:
	mc = gL
	gM = mb
	wB = wz
Fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMU = *(*int32)(unsafe.Add(a, uint32(mc)))
	aMV = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+780)) = uint8(aMV)
	if aMU == 0 {
		goto Ft
	}
	aMX = *(*int32)(unsafe.Add(a, uint32(w)+760))
	aMY = *(*int32)(unsafe.Add(a, uint32(aMX)+24))
	m.StepsLeft = b - 1
	aMZ = m.T0[aMY].(func(*base.Module, int32, int32, int32) int32)(m, w+760, mc, 8452709)
	a = m.M
	b = m.StepsLeft
	aM0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+780)) = uint8(aM0)
	if aMZ != 0 {
		md = wB
		goto ev
	}
	aM1 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if aM1&1 != 0 {
		goto Fu
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
Fv:
	aM3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	Yo = 1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103]))) = aM3 - Yo
	md = Yo
ev:
	me = gM + 4
	gN = mc + 16
Fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ma) <= uint32(gN) {
		goto Fx
	}
	aM4 = *(*int32)(unsafe.Add(a, uint32(me)))
	if uint32(aM4) < 2 {
		me = me + 4
		gN = gN + 16
		goto Fw
	}
Fx:
	if gN != ma {
		mc = gN
		gM = me
		wB = md
		goto Fs
	}
	Yp = md
	goto yD
Ft:
	aMW = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+780)) = uint8(aMW)
	md = wB
	goto ev
Fu:
	Yn = 1
	*(*int32)(unsafe.Add(a, uint32(gM))) = Yn
	aM2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106]))) = aM2 + Yn
	goto Fv
yE:
	aM5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	m.StepsLeft = b - 1
	Fn1062(m, aM5)
	a = m.M
	b = m.StepsLeft
	Ys = 0
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106]))) = Ys
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101]))) = Ys
	aZD = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))) = aZD&-256 + 286
	goto bt
yF:
	Yu = 1
	aM6 = base.I32_div_u_s(Yt|2, int32(3))
	wC = Yu << (uint(0-base.I32_clz(aM6-Yu)) % 32)
	goto yG
yH:
	Yw = 1
	aNb = base.I32_div_u_s(Yv|2, int32(3))
	wD = Yw << (uint(0-base.I32_clz(aNb-Yw)) % 32)
	goto yI
yJ:
	aNh = m.G1
	*(*int32)(unsafe.Add(a, uint32(aNh+40))) = Yx
	goto yK
yL:
	ai3 = ai0
	goto yM
yN:
	ai4 = int64(-9223372036854775807 - 1)
	goto yO
yP:
	AJ = ai3
	goto yQ
yR:
	aNk = m.G1
	*(*int32)(unsafe.Add(a, uint32(aNk+40))) = Yy
	goto yS
bv:
	m.G0 = h + 144
	aaO = *(*int32)(unsafe.Add(a, uint32(i)+784))
	if aaO != 0 {
		goto Fy
	}
	aaQ = 0
Fz:
	*(*int64)(unsafe.Add(a, uint32(i)+788)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, aaQ)
	a = m.M
	b = m.StepsLeft
	aaR = 0
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = aaR
	*(*int32)(unsafe.Add(a, uint32(i)+784)) = aaR
	aZL = *(*int64)(unsafe.Add(a, uint32(i)+776))
	*(*int64)(unsafe.Add(a, uint32(i)+776)) = aZL&-256 + 286
	d3 = w + 760
	aO7 = m.G0
	mz = aO7 - 16
	m.G0 = mz
	aO8 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aaS = Fn918(m, aO8, 1, mz+8)
	a = m.M
	b = m.StepsLeft
	if aaS != 0 {
		goto FA
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = 0
	ai9 = *(*int64)(unsafe.Add(a, uint32(mz)+8))
	aja = 1000000000
	ajb = base.I64_div_u_s(ai9, aja)
	*(*int64)(unsafe.Add(a, uint32(d3))) = ajb
	aZM = ai9 - ajb*aja
	*(*uint32)(unsafe.Add(a, uint32(d3)+8)) = uint32(aZM)
FB:
	m.G0 = mz + 16
	ajc = 9223372036854775807
	aZN = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZO = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ajd = aZN + aZO*1000000000
	aje = *(*int64)(unsafe.Add(a, uint32(i)+344))
	on = ajd - aje
	if uint64(ajc) <= uint64(on) {
		goto FC
	}
	ajf = on
FD:
	if 0 < on {
		goto FE
	}
	ajg = on
FF:
	if uint64(aje) < uint64(ajd) {
		goto FG
	}
	AK = ajg
FH:
	*(*int64)(unsafe.Add(a, uint32(i)+512)) = AK
	aZP = *(*int64)(unsafe.Add(a, uint32(i)+680))
	*(*int64)(unsafe.Add(a, uint32(i)+680)) = AK + aZP
	aPa = m.G0
	mA = aPa - 16
	m.G0 = mA
	aPb = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aaT = Fn918(m, aPb, 1, mA+8)
	a = m.M
	b = m.StepsLeft
	if aaT != 0 {
		goto FI
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = 0
	ajh = *(*int64)(unsafe.Add(a, uint32(mA)+8))
	aji = 1000000000
	ajj = base.I64_div_u_s(ajh, aji)
	*(*int64)(unsafe.Add(a, uint32(d3))) = ajj
	aZQ = ajh - ajj*aji
	*(*uint32)(unsafe.Add(a, uint32(d3)+8)) = uint32(aZQ)
FJ:
	m.G0 = mA + 16
	aZR = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZS = *(*int64)(unsafe.Add(a, uint32(w)+760))
	*(*int64)(unsafe.Add(a, uint32(i)+328)) = aZR + aZS*1000000000
	xJ = *(*int32)(unsafe.Add(a, uint32(i)+144))
	aaU = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[107])))
	if aaU != 0 {
		goto FK
	}
FL:
	au = w + 760
	aPe = m.G0
	mB = aPe - 16
	m.G0 = mB
	aPf = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aaV = Fn918(m, aPf, 1, mB+8)
	a = m.M
	b = m.StepsLeft
	if aaV != 0 {
		goto FM
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	ajk = *(*int64)(unsafe.Add(a, uint32(mB)+8))
	ajl = 1000000000
	ajm = base.I64_div_u_s(ajk, ajl)
	*(*int64)(unsafe.Add(a, uint32(au))) = ajm
	aZT = ajk - ajm*ajl
	*(*uint32)(unsafe.Add(a, uint32(au)+8)) = uint32(aZT)
FN:
	m.G0 = mB + 16
	ajn = 9223372036854775807
	aZU = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZV = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ajo = aZU + aZV*1000000000
	ajp = *(*int64)(unsafe.Add(a, uint32(i)+328))
	oo = ajo - ajp
	if uint64(ajn) <= uint64(oo) {
		goto FO
	}
	ajq = oo
FP:
	if 0 < oo {
		goto FQ
	}
	ajr = oo
FR:
	if uint64(ajp) < uint64(ajo) {
		goto FS
	}
	AL = ajr
FT:
	*(*int64)(unsafe.Add(a, uint32(i)+496)) = AL
	aZW = *(*int64)(unsafe.Add(a, uint32(i)+664))
	*(*int64)(unsafe.Add(a, uint32(i)+664)) = AL + aZW
	aPh = m.G0
	mC = aPh - 16
	m.G0 = mC
	aPi = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aaW = Fn918(m, aPi, 1, mC+8)
	a = m.M
	b = m.StepsLeft
	if aaW != 0 {
		goto FU
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	ajs = *(*int64)(unsafe.Add(a, uint32(mC)+8))
	ajt = 1000000000
	aju = base.I64_div_u_s(ajs, ajt)
	*(*int64)(unsafe.Add(a, uint32(au))) = aju
	aZX = ajs - aju*ajt
	*(*uint32)(unsafe.Add(a, uint32(au)+8)) = uint32(aZX)
FV:
	m.G0 = mC + 16
	aZY = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZZ = *(*int64)(unsafe.Add(a, uint32(w)+760))
	*(*int64)(unsafe.Add(a, uint32(i)+352)) = aZY + aZZ*1000000000
	F = *(*int32)(unsafe.Add(a, uint32(i)+144))
	cg = i + 112
	a8 = i + 968
	aaX = 0
	aPk = m.G0
	C = aPk - 96
	m.G0 = C
	aaY = 25954296
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = aaY
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = 4294967296
	aaZ = C + 44
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aaZ
	m.StepsLeft = b - 1
	aa0 = Fn1044(m, aaY)
	a = m.M
	b = m.StepsLeft
	if aa0 == aaX {
		goto FW
	}
	aPL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPL+40))) = aa0
	goto P
yU:
	YA = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	if YA != 0 {
		mh = YA
		goto yT
	}
	goto bv
bw:
	aNy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aNy != 8 {
		goto B
	}
	YJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aNz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(aNz)))
	aNA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if aNA == 1 {
		goto FX
	}
	YL = YJ
FY:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 2
	m.StepsLeft = b - 1
	aNC = Fn7120(m, YD, YL, wF)
	a = m.M
	b = m.StepsLeft
	goto B
yW:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 1
	aNp = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cf
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	YE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(YE)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aNp
	YF = *(*int32)(unsafe.Add(a, uint32(cf)+120))
	if YF == YE {
		goto bw
	}
	aNq = *(*int32)(unsafe.Add(a, uint32(YF)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aNq
	goto bw
yX:
	aNt = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aNt != 0 {
		goto B
	}
	aNu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if aNu&1 == 0 {
		goto B
	}
	YG = *(*int32)(unsafe.Add(a, uint32(h)))
	YH = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aNv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if aNv == 1 {
		goto FZ
	}
	YI = YG
F0:
	*(*int32)(unsafe.Add(a, uint32(aNr))) = YH
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = YI
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	aNx = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aNx)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 6
	goto B
FZ:
	*(*int32)(unsafe.Add(a, uint32(YG)+36)) = YH
	aNw = *(*int32)(unsafe.Add(a, uint32(h)))
	YI = aNw
	goto F0
FX:
	if wF != 0 {
		goto F1
	}
	YK = 0
F2:
	*(*int32)(unsafe.Add(a, uint32(YJ)+36)) = YK
	aNB = *(*int32)(unsafe.Add(a, uint32(h)))
	YL = aNB
	goto FY
F1:
	YK = wF | 1
	goto F2
bH:
	aON = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch aON - 1 {
	case 0:
		goto F3
	case 1:
		goto F4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	aOL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	xG = aOL
F5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaE = 1
	aaF = xG + aaE
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aaF
	aOM = int32(*(*uint8)(unsafe.Add(a, uint32(xG))))
	if aOM&aaE != 0 {
		xG = aaF
		goto F5
	}
	goto bH
F6:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
F7:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
F8:
	aOJ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	aOK = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	Fn7175(m, aOJ, h+4, aOK, at+5824)
	a = m.M
	b = m.StepsLeft
	goto bH
F9:
	YN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(YN)+12))
	wG = mj & 3
	if 2 <= uint32(wG) {
		goto Ga
	}
	wI = mj & -4
	aNK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wI)))))
	if aNK&1 != 0 {
		goto Gb
	}
	mk = wI
Gc:
	aNM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mk)))))
	if aNM&1 != 0 {
		goto Gd
	}
	YO = mk
Ge:
	aNO = *(*int32)(unsafe.Add(a, uint32(YO+32)))
	wJ = aNO
ey:
	YP = *(*int32)(unsafe.Add(a, uint32(wJ)+4))
	if YP&3 != 0 {
		goto e
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)+28))
	if YQ == 0 {
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)+44))
	YS = *(*int32)(unsafe.Add(a, uint32(YR)))
	if uint32(gO) < uint32(YS) {
		goto e
	}
	aNP = *(*int32)(unsafe.Add(a, uint32(YR)+12))
	if uint32(YS+aNP) < uint32(gO) {
		goto e
	}
	gP = mj & -4
	aNQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)))))
	YT = aNQ & 1
	if wG == 2 {
		goto Gf
	}
	if YT != 0 {
		goto Gg
	}
	ml = gP
Gh:
	aNT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ml)))))
	if aNT&1 != 0 {
		goto Gi
	}
	YU = ml
Gj:
	aNV = *(*int32)(unsafe.Add(a, uint32(YU+32)))
	wK = aNV
ez:
	aNW = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aNW&-4)+28))
	YV = *(*int32)(unsafe.Add(a, uint32(bF)+44))
	wL = *(*int32)(unsafe.Add(a, uint32(YV)))
	if uint32(gO) < uint32(wL) {
		goto ex
	}
	aNX = *(*int32)(unsafe.Add(a, uint32(YV)+12))
	if uint32(wL+aNX) < uint32(gO) {
		goto ex
	}
	cQ = gO - wL
	aNY = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	YW = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	YX = aNY - YW
	if 7 < uint32(YX) {
		goto Gk
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609697
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	YM = cf
Gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(YM)+8))
	if mi == 0 {
		goto bv
	}
	aNG = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+34)))
	if aNG == 0 {
		YM = mi
		goto Gl
	}
	cf = mi
	goto yV
yZ:
	aNF = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aNF != 0 {
		goto F8
	}
	goto bx
yY:
	aNE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch aNE {
	case 0:
		goto F9
	default:
		goto bH
	case 3, 8:
		goto bx
	}
Ga:
	if wG == 3 {
		goto F7
	}
	wH = mj & -4
	aNH = 0
	aNI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wH)))))
	if aNI&1 == aNH {
		wJ = wH
		goto ey
	}
	aNJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wH)))))
	wJ = aNJ & -8
	goto ey
Gb:
	aNL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wI)))))
	mk = aNL & -8
	goto Gc
Gd:
	aNN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mk)))))
	YO = aNN & -8
	goto Ge
Gf:
	if YT == 0 {
		wK = gP
		goto ez
	}
	aNR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)))))
	wK = aNR & -8
	goto ez
Gg:
	aNS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)))))
	ml = aNS & -8
	goto Gh
Gi:
	aNU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ml)))))
	YU = aNU & -8
	goto Gj
eA:
	aN1 = *(*int32)(unsafe.Add(a, uint32(Y6)+4))
	aN2 = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	Y7 = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(YC))) = mm
	*(*uint8)(unsafe.Add(a, uint32(YC)+4)) = uint8(mm)
	ai8 = 0
	*(*int64)(unsafe.Add(a, uint32(YB))) = ai8
	*(*int64)(unsafe.Add(a, uint32(YB)+8)) = ai8
	aN3 = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	Y8 = 2
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = int32(uint32(aN3) >> (uint(Y8) % 32))
	Y9 = bF + Y7
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = Y9 + (aN2 - Y7)
	aN4 = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = int32(uint32(aN4)>>(uint(Y8)%32)) + 1
	wS = mm
	mn = aN1 + Y9 + 4
	Za = mm
Gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = mn - 3
	wT = 1
	d2 = mn + wT
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(mn-4))))
	Zc = int32(int64(int32(uint32(Zb)>>(uint(wT)%32))<<(uint(wS)%32)) | int64(Za))
	if Zb&wT != 0 {
		wS = wS + 7
		mn = d2
		Za = Zc
		goto Gm
	}
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = Zc
	wU = d2 - 3
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = wU
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(d2-4))))
	*(*uint8)(unsafe.Add(a, uint32(h)+123)) = uint8(wV)
	if wV == 0 {
		goto Gn
	}
	Zd = d2 - 2
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = Zd
	aN5 = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	*(*uint8)(unsafe.Add(a, uint32(h)+120)) = uint8(aN5)
	Ze = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = Ze
	aN6 = int32(*(*uint8)(unsafe.Add(a, uint32(Zd))))
	*(*uint8)(unsafe.Add(a, uint32(h)+122)) = uint8(aN6)
	aN7 = int32(*(*uint8)(unsafe.Add(a, uint32(Ze))))
	Zf = d2
	Zg = aN7
Go:
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(Zg)
	Zh = 0
	wX = Zf
	Zi = Zh
	wY = Zh
Gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = 1
	Zj = wX + wZ
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = Zj
	Zk = int32(*(*uint8)(unsafe.Add(a, uint32(wX))))
	Zl = int32(int64(int32(uint32(Zk)>>(uint(wZ)%32))<<(uint(wY)%32)) | int64(Zi))
	if Zk&wZ != 0 {
		wX = Zj
		Zi = Zl
		wY = wY + 7
		goto Gp
	}
	Zm = 0
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = Zm
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = Zm
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = Zl
	aN8 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+108)) = uint8(aN8)
	aN9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aN9 == 7 {
		goto bI
	}
	aOa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(aOa)+12))
	w0 = mo & 3
	if 2 <= uint32(w0) {
		goto Gq
	}
	w2 = mo & -4
	aOe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w2)))))
	if aOe&1 != 0 {
		goto Gr
	}
	mp = w2
Gs:
	aOg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mp)))))
	if aOg&1 != 0 {
		goto Gt
	}
	Zn = mp
Gu:
	aOi = *(*int32)(unsafe.Add(a, uint32(Zn+32)))
	w3 = aOi
eB:
	Zo = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	if Zo&3 != 0 {
		goto e
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)+28))
	if Zp == 0 {
		goto e
	}
	Zq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Zr = *(*int32)(unsafe.Add(a, uint32(Zp)+44))
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)))
	if uint32(Zq) < uint32(Zs) {
		goto e
	}
	aOj = *(*int32)(unsafe.Add(a, uint32(Zr)+12))
	if uint32(Zs+aOj) < uint32(Zq) {
		goto e
	}
	mq = mo & -4
	aOk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mq)))))
	Zt = aOk & 1
	if w0 == 2 {
		goto Gv
	}
	if Zt != 0 {
		goto Gw
	}
	w4 = mq
Gx:
	aOm = 0
	aOn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w4)))))
	if aOn&1 == aOm {
		goto bI
	}
	Zu = w4
Gy:
	aOo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zu)))))
bI:
	if wV != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = 0
Gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = h + 88
	w5 = h + 84
	Zv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if Zv != 0 {
		goto GA
	}
	aOq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	Zw = 31
	Zx = 5
	aOr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aOs = *(*int32)(unsafe.Add(a, uint32(K)+24))
	aOt = *(*int32)(unsafe.Add(a, uint32(K)))
	aOu = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	w6 = aOt
	w7 = aOu
	gQ = aOs
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w7&1 != 0 {
		goto GB
	}
	if gQ == int32(uint32(aOr+Zw)>>(uint(Zx)%32)) {
		goto GC
	}
GD:
	Zy = 0
	Zz = Zy
	w8 = w6
	w9 = Zy
GE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xa = 1
	xb = w8 + xa
	*(*int32)(unsafe.Add(a, uint32(K))) = xb
	ZA = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	ms = int32(int64(int32(uint32(ZA)>>(uint(xa)%32))<<(uint(w9)%32)) | int64(Zz))
	if ZA&xa != 0 {
		Zz = ms
		w8 = xb
		w9 = w9 + 7
		goto GE
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ms
	ZB = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = ZB
	if ms == 0 {
		w6 = xb
		gQ = ZB
		goto eC
	}
	xc = ms
	xd = w7
GF:
	ZC = -2
	ZD = 1
	ZE = base.I32_clz(xc|ZD) ^ 31
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = xc & base.I32_rotl(ZC, ZE)
	aOv = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = aOv&ZC | xd
	aOw = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(w5))) = aOw<<8 | ZE<<3 + xd - 256
	ZJ = ZD
GG:
	if ZJ != 0 {
		goto Gz
	}
	ZK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ZK
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = ZK
GH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = h + 88
	xh = 0
	xi = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	*(*int32)(unsafe.Add(a, uint32(a7)+44)) = xi - 1
	gR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if xi == xh {
		goto GI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gR + 1
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	ZQ = 2
	ZR = gR + ZQ
	*(*int32)(unsafe.Add(a, uint32(a7))) = ZR
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+1)))
	ZS = int32(uint32(mu)>>(uint(ZQ)%32)) & 7
	ZT = 31
	xm = int32(uint32(ZP|mu<<8)>>5) & ZT
	ZU = 3
	if uint32(mu) <= uint32(ZT) {
		xq = xm<<(uint(ZU)%32) | ZU
		goto eD
	}
	if xm == 31 {
		goto GJ
	}
	Z0 = xm
GK:
	Z1 = Z0 << 3
	if mu&224 == 32 {
		xq = Z1 | 5
		goto eD
	}
	xq = Z1 | 7
eD:
	*(*int32)(unsafe.Add(a, uint32(h+80))) = xq
	xr = ZP & 31
	Z2 = 3
	if ZS == 0 {
		xv = xr<<(uint(Z2)%32) | Z2
		goto eE
	}
	if xr == 31 {
		goto GL
	}
	Z8 = xr
GM:
	Z9 = Z8 << 3
	if ZS == 1 {
		xv = Z9 | 5
		goto eE
	}
	xv = Z9 | 7
eE:
	*(*int32)(unsafe.Add(a, uint32(h+76))) = xv
GN:
	if xi != 0 {
		goto GH
	}
	aaa = *(*int32)(unsafe.Add(a, uint32(h)+136))
	*(*int32)(unsafe.Add(a, uint32(h)+136)) = aaa - 1
	if aaa == 0 {
		goto ew
	}
GO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOz = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = aOz | 1
	aab = 0
	aOA = *(*int32)(unsafe.Add(a, uint32(h)+88))
	xw = aab
	aac = aab
	xx = aOA
GP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = 1
	aad = xx + xy
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aad
	aae = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	xz = int32(int64(int32(uint32(aae)>>(uint(xy)%32))<<(uint(xw)%32)) | int64(aac))
	if aae&xy != 0 {
		xw = xw + 7
		aac = xz
		xx = aad
		goto GP
	}
	aaf = 1
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = xz<<(uint(aaf)%32) | aaf
	aag = YN - xz&2147483647
	aR = *(*int32)(unsafe.Add(a, uint32(aag)))
	if aR&1048575 == 0 {
		goto bJ
	}
	aah = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[108])))
	if aah != 0 {
		goto GQ
	}
GR:
	aal = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	if aal == 0 {
		goto bJ
	}
	aOD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[110])))
	aam = aal << 2
	xB = aOD
GS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOE = *(*int32)(unsafe.Add(a, uint32(xB)))
	if uint32(aR-aOE) <= 1048575 {
		goto eF
	}
	aan = 4
	aao = aam - aan
	if aao != 0 {
		aam = aao
		xB = xB + aan
		goto GS
	}
bJ:
	aaD = *(*int32)(unsafe.Add(a, uint32(h)+136))
	*(*int32)(unsafe.Add(a, uint32(h)+136)) = aaD - 1
	if aaD != 0 {
		goto GO
	}
	goto ew
eG:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8611635
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583952
	base.Wasm_trap_unreachable()
	for {
	}
Gk:
	d1 = bF + YW
	YY = int32(uint32(YX) >> 3)
	if YY == 1 {
		goto GT
	}
	wM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if uint32(cQ) < uint32(wM) {
		goto eH
	}
	wN = YY - 1
	YZ = *(*int32)(unsafe.Add(a, uint32(d1+wN<<3)))
	if uint32(YZ) < uint32(cQ) {
		goto eH
	}
	wO = base.I32_div_u_s((cQ-wM)*wN, YZ-wM)
	Y0 = d1 + wO<<3
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)))
	if Y1 == cQ {
		wR = Y0
		goto eI
	}
	if uint32(Y1) <= uint32(cQ) {
		goto GU
	}
	wQ = wO
GV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wQ == 0 {
		goto eG
	}
	Y4 = wQ - 1
	Y5 = d1 + Y4<<3
	aN0 = *(*int32)(unsafe.Add(a, uint32(Y5)))
	if aN0 != cQ {
		wQ = Y4
		goto GV
	}
	wR = Y5
eI:
	Y6 = wR
	goto eA
GT:
	Y6 = d1
	goto eA
GU:
	Y2 = wO
GW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wP = Y2 + 1
	if uint32(wN) < uint32(wP) {
		goto eG
	}
	Y3 = d1 + wP<<3
	aNZ = *(*int32)(unsafe.Add(a, uint32(Y3)))
	if aNZ != cQ {
		Y2 = wP
		goto GW
	}
	wR = Y3
	goto eI
Gn:
	wW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+122)) = uint8(wW)
	*(*uint16)(unsafe.Add(a, uint32(h)+120)) = uint16(wW)
	Zf = wU
	Zg = wW
	goto Go
Gq:
	if w0 == 3 {
		goto F6
	}
	w1 = mo & -4
	aOb = 0
	aOc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w1)))))
	if aOc&1 == aOb {
		w3 = w1
		goto eB
	}
	aOd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w1)))))
	w3 = aOd & -8
	goto eB
Gr:
	aOf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w2)))))
	mp = aOf & -8
	goto Gs
Gt:
	aOh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mp)))))
	Zn = aOh & -8
	goto Gu
Gv:
	if Zt != 0 {
		Zu = mq
		goto Gy
	}
	goto bI
Gw:
	aOl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mq)))))
	w4 = aOl & -8
	goto Gx
GC:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = mt
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = mt
	aOx = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(aOx)
	ZF = mt
	xe = w6
	xf = mt
GX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = 1
	ZG = xe + xg
	*(*int32)(unsafe.Add(a, uint32(K))) = ZG
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(xe))))
	ZI = int32(int64(int32(uint32(ZH)>>(uint(xg)%32))<<(uint(xf)%32)) | int64(ZF))
	if ZH&xg != 0 {
		ZF = ZI
		xe = ZG
		xf = xf + 7
		goto GX
	}
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = ZI
	ZJ = 0
	goto GG
GA:
	aOp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	xc = Zv
	xd = aOp
	goto GF
GB:
	if gQ != int32(uint32(aOq+Zw)>>(uint(Zx)%32)) {
		goto GD
	}
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(mr)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = mr
	w7 = mr
	gQ = mr
	goto eC
GI:
	xj = gR
	ZL = xh
	xk = xh
GY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = 1
	ZM = xj + xl
	*(*int32)(unsafe.Add(a, uint32(a7))) = ZM
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(xj))))
	ZO = int32(int64(int32(uint32(ZN)>>(uint(xl)%32))<<(uint(xk)%32)) | int64(ZL))
	if ZN&xl != 0 {
		xj = ZM
		ZL = ZO
		xk = xk + 7
		goto GY
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+48)) = ZO
	goto GN
GJ:
	ZV = 0
	xn = ZV
	ZW = ZV
	xo = ZR
GZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xp = 1
	ZX = xo + xp
	*(*int32)(unsafe.Add(a, uint32(a7))) = ZX
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(xo))))
	ZZ = int32(int64(int32(uint32(ZY)>>(uint(xp)%32))<<(uint(xn)%32)) | int64(ZW))
	if ZY&xp != 0 {
		xn = xn + 7
		ZW = ZZ
		xo = ZX
		goto GZ
	}
	Z0 = ZZ
	goto GK
GL:
	aOy = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z3 = 0
	xs = aOy
	Z4 = Z3
	xt = Z3
G0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = 1
	Z5 = xs + xu
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z5
	Z6 = int32(*(*uint8)(unsafe.Add(a, uint32(xs))))
	Z7 = int32(int64(int32(uint32(Z6)>>(uint(xu)%32))<<(uint(xt)%32)) | int64(Z4))
	if Z6&xu != 0 {
		xs = Z5
		Z4 = Z7
		xt = xt + 7
		goto G0
	}
	Z8 = Z7
	goto GM
eF:
	aOF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[111])))
	if aOF == 0 {
		gT = aR
		goto az
	}
	gS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[112])))
	aap = -2
	aaq = aR * -480352335
	if uint32(aaq) <= 1 {
		goto G1
	}
	mv = aaq & aap
G2:
	aar = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[113]))))
	mw = int32(uint32(mv) >> (uint(aar) % 32))
	xC = *(*int32)(unsafe.Add(a, uint32(gS+mw<<2)))
	if xC == 0 {
		gT = aR
		goto az
	}
	aas = 32 - aar
	if gS != 0 {
		goto G3
	}
	aat = 0
G4:
	xD = gS + aat<<2
	if mv == xC&-2 {
		goto G5
	}
G6:
	aau = -1
	aav = int32(int64(aau<<(uint(aas)%32)) ^ int64(aau))
	aaw = aav & (mw + 1)
	aax = *(*int32)(unsafe.Add(a, uint32(gS+aaw<<2)))
	if aax == 0 {
		gT = aR
		goto az
	}
	xE = aax
	mx = aaw
	xF = 2
G7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mv == xE&-2 {
		goto G8
	}
G9:
	aay = (mx + xF) & aav
	aaz = *(*int32)(unsafe.Add(a, uint32(gS+aay<<2)))
	if aaz != 0 {
		xE = aaz
		mx = aay
		xF = xF + 1
		goto G7
	}
	gT = aR
az:
	aOI = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aag))) = aOI
	goto bJ
GQ:
	aOB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	aai = aah << 2
	xA = aOB
Ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOC = *(*int32)(unsafe.Add(a, uint32(xA)))
	if uint32(aR-aOC) <= 1048575 {
		goto eF
	}
	aaj = 4
	aak = aai - aaj
	if aak != 0 {
		aai = aak
		xA = xA + aaj
		goto Ha
	}
	goto GR
G1:
	mv = aap
	goto G2
G3:
	aat = int32(1) << (uint(aas) % 32)
	goto G4
eJ:
	if 1 < uint32(aaA) {
		goto Hb
	}
	aaC = aR
Hc:
	gT = aaC
	goto az
G5:
	aOG = *(*int32)(unsafe.Add(a, uint32(xD+mw<<3)))
	if aOG == aR {
		aaA = xC
		aaB = mw
		goto eJ
	}
	goto G6
G8:
	aOH = *(*int32)(unsafe.Add(a, uint32(xD+mx<<3)))
	if aOH == aR {
		aaA = xE
		aaB = mx
		goto eJ
	}
	goto G9
Hb:
	aaC = xD + aaB<<3 + 4
	goto Hc
eK:
	goto B
L:
	aOU = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch aOU - 1 {
	case 0:
		goto Hd
	case 1:
		goto He
	default:
	}
aA:
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn4934(m, xH)
	a = m.M
	b = m.StepsLeft
	goto L
F4:
	aOT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, h+4, aOT)
	a = m.M
	b = m.StepsLeft
	goto L
F3:
	xH = h + 4
	aOO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if aOO != 1 {
		goto eL
	}
	aOP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch aOP {
	case 0, 1:
		aaG = xH
	default:
		goto eL
	case 7:
		goto Hf
	}
Hg:
	my = *(*int32)(unsafe.Add(a, uint32(aaG)))
	m.StepsLeft = b - 1
	Fn4934(m, xH)
	a = m.M
	b = m.StepsLeft
	if my == 0 {
		goto L
	}
	aaH = *(*int32)(unsafe.Add(a, uint32(h)))
	aOS = *(*int32)(unsafe.Add(a, uint32(aaH)+36))
	if aOS == my {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aaH)+36)) = my
	*(*int32)(unsafe.Add(a, uint32(my-4))) = 9
	goto L
Hf:
	aOQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aOR = *(*int32)(unsafe.Add(a, uint32(aOQ)+120))
	aaG = aOR + 20
	goto Hg
He:
	aO0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aO0 != 0 {
		goto aA
	}
	aO1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if aO1&1 == 0 {
		goto aA
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(h)))
	aaM = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aO2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if aO2 == 1 {
		goto Hh
	}
	aaN = aaL
Hi:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aaN
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	aO4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aO4)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aaM
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 1
	goto aA
Hd:
	aOV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aOV != 8 {
		goto aA
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(h)))
	aOW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xI = *(*int32)(unsafe.Add(a, uint32(aOW)))
	aOX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if aOX == 1 {
		goto Hj
	}
	aaK = aaI
Hk:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 2
	m.StepsLeft = b - 1
	aOZ = Fn7120(m, h+4, aaK, xI)
	a = m.M
	b = m.StepsLeft
	goto eK
Hj:
	if xI != 0 {
		goto Hl
	}
	aaJ = 0
Hm:
	*(*int32)(unsafe.Add(a, uint32(aaI)+36)) = aaJ
	aOY = *(*int32)(unsafe.Add(a, uint32(h)))
	aaK = aOY
	goto Hk
Hl:
	aaJ = xI | 1
	goto Hm
Hh:
	*(*int32)(unsafe.Add(a, uint32(aaL)+36)) = aaM
	aO3 = *(*int32)(unsafe.Add(a, uint32(h)))
	aaN = aO3
	goto Hi
Fy:
	aO5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+776)))
	aaP = int32(4) << (uint(32-aO5) % 32)
	if aaP != 0 {
		goto Hn
	}
Ho:
	aO6 = *(*int32)(unsafe.Add(a, uint32(i)+784))
	aaQ = aO6
	goto Fz
Hn:
	base.MemoryFill(m, aaO, int32(0), aaP)
	goto Ho
FA:
	aO9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO9+40))) = aaS
	goto FB
FC:
	ajf = ajc
	goto FD
FE:
	ajg = int64(-9223372036854775807 - 1)
	goto FF
FG:
	AK = ajf
	goto FH
FI:
	aPc = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPc+40))) = aaT
	goto FJ
FK:
	aPd = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[115])))
	m.StepsLeft = b - 1
	m.T0[aaU].(func(*base.Module, int32, int32))(m, xJ+8, aPd)
	a = m.M
	b = m.StepsLeft
	goto FL
FM:
	aPg = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPg+40))) = aaV
	goto FN
FO:
	ajq = ajn
	goto FP
FQ:
	ajr = int64(-9223372036854775807 - 1)
	goto FR
FS:
	AL = ajq
	goto FT
FU:
	aPj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPj+40))) = aaW
	goto FV
Hp:
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = 0
	aPN = m.G0
	mM = aPN - 16
	m.G0 = mM
	aPO = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abh = Fn918(m, aPO, 1, mM+8)
	a = m.M
	b = m.StepsLeft
	if abh != 0 {
		goto Hq
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	ajw = *(*int64)(unsafe.Add(a, uint32(mM)+8))
	ajx = 1000000000
	ajy = base.I64_div_u_s(ajw, ajx)
	*(*int64)(unsafe.Add(a, uint32(au))) = ajy
	aZ1 = ajw - ajy*ajx
	*(*uint32)(unsafe.Add(a, uint32(au)+8)) = uint32(aZ1)
Hr:
	m.G0 = mM + 16
	ajz = 9223372036854775807
	aZ2 = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZ3 = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ajA = aZ2 + aZ3*1000000000
	ajB = *(*int64)(unsafe.Add(a, uint32(i)+352))
	oq = ajA - ajB
	if uint64(ajz) <= uint64(oq) {
		goto Hs
	}
	ajC = oq
Ht:
	if 0 < oq {
		goto Hu
	}
	ajD = oq
Hv:
	if uint64(ajB) < uint64(ajA) {
		goto Hw
	}
	AM = ajD
Hx:
	*(*int64)(unsafe.Add(a, uint32(i)+520)) = AM
	aZ4 = *(*int64)(unsafe.Add(a, uint32(i)+688))
	*(*int64)(unsafe.Add(a, uint32(i)+688)) = AM + aZ4
	aPQ = m.G0
	mN = aPQ - 16
	m.G0 = mN
	aPR = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abi = Fn918(m, aPR, 1, mN+8)
	a = m.M
	b = m.StepsLeft
	if abi != 0 {
		goto Hy
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	ajE = *(*int64)(unsafe.Add(a, uint32(mN)+8))
	ajF = 1000000000
	ajG = base.I64_div_u_s(ajE, ajF)
	*(*int64)(unsafe.Add(a, uint32(au))) = ajG
	aZ5 = ajE - ajG*ajF
	*(*uint32)(unsafe.Add(a, uint32(au)+8)) = uint32(aZ5)
Hz:
	m.G0 = mN + 16
	aZ6 = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	aZ7 = *(*int64)(unsafe.Add(a, uint32(w)+760))
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = aZ6 + aZ7*1000000000
	mO = *(*int32)(unsafe.Add(a, uint32(i)+84))
	gV = *(*int32)(unsafe.Add(a, uint32(i)+100))
	abj = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if uint32(gV) < uint32(abj) {
		goto HA
	}
HB:
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 1
	if mO == 0 {
		goto C
	}
	abk = *(*int32)(unsafe.Add(a, uint32(i)+80))
	gW = *(*int32)(unsafe.Add(a, uint32(abk)))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = gW + 16
	aPT = *(*int32)(unsafe.Add(a, uint32(abk)))
	abl = 1048568
	abm = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if uint32(abl) <= uint32(abm) {
		goto HC
	}
	abn = abm
HD:
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = aPT + abn
	aPU = *(*int32)(unsafe.Add(a, uint32(i)+144))
	abo = *(*int32)(unsafe.Add(a, uint32(aPU)))
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	aPW = 0
	*(*uint8)(unsafe.Add(a, uint32(gW)+9)) = uint8(aPW)
	*(*uint8)(unsafe.Add(a, uint32(gW)+8)) = uint8(aPV)
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = abo
	*(*int32)(unsafe.Add(a, uint32(gW))) = abo + 6864
	aPX = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = aPX
	aPY = *(*int32)(unsafe.Add(a, uint32(i)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = aPY - 1
	d4 = w + 760
	aPZ = m.G0
	mP = aPZ - 16
	m.G0 = mP
	aP0 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abp = Fn918(m, aP0, 1, mP+8)
	a = m.M
	b = m.StepsLeft
	if abp != 0 {
		goto HE
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = 0
	ajH = *(*int64)(unsafe.Add(a, uint32(mP)+8))
	ajI = 1000000000
	ajJ = base.I64_div_u_s(ajH, ajI)
	*(*int64)(unsafe.Add(a, uint32(d4))) = ajJ
	aZ8 = ajH - ajJ*ajI
	*(*uint32)(unsafe.Add(a, uint32(d4)+8)) = uint32(aZ8)
HF:
	m.G0 = mP + 16
	ajK = 9223372036854775807
	aZ9 = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	a0a = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ajL = aZ9 + a0a*1000000000
	ajM = *(*int64)(unsafe.Add(a, uint32(i)+360))
	or = ajL - ajM
	if uint64(ajK) <= uint64(or) {
		goto HG
	}
	ajN = or
HH:
	if 0 < or {
		goto HI
	}
	ajO = or
HJ:
	if uint64(ajM) < uint64(ajL) {
		goto HK
	}
	AN = ajO
HL:
	*(*int64)(unsafe.Add(a, uint32(i)+528)) = AN
	a0b = *(*int64)(unsafe.Add(a, uint32(i)+696))
	*(*int64)(unsafe.Add(a, uint32(i)+696)) = AN + a0b
	aP2 = m.G0
	mQ = aP2 - 16
	m.G0 = mQ
	aP3 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abq = Fn918(m, aP3, 1, mQ+8)
	a = m.M
	b = m.StepsLeft
	if abq != 0 {
		goto HM
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = 0
	ajP = *(*int64)(unsafe.Add(a, uint32(mQ)+8))
	ajQ = 1000000000
	ajR = base.I64_div_u_s(ajP, ajQ)
	*(*int64)(unsafe.Add(a, uint32(d4))) = ajR
	a0c = ajP - ajR*ajQ
	*(*uint32)(unsafe.Add(a, uint32(d4)+8)) = uint32(a0c)
HN:
	m.G0 = mQ + 16
	a0d = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	a0e = *(*int64)(unsafe.Add(a, uint32(w)+760))
	*(*int64)(unsafe.Add(a, uint32(i)+368)) = a0d + a0e*1000000000
	aP5 = *(*int32)(unsafe.Add(a, uint32(i)+144))
	bH = *(*int32)(unsafe.Add(a, uint32(aP5)))
	abr = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
	if abr != 0 {
		goto HO
	}
	abt = 0
HP:
	*(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[117]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, abt)
	a = m.M
	b = m.StepsLeft
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118]))) = xZ
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116]))) = xZ
	a0f = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[119]))) = a0f&-256 + 286
	base.MemoryFill(m, bH+23984, xZ, int32(144))
	x0 = w + 760
	aP8 = m.G0
	mR = aP8 - 16
	m.G0 = mR
	aP9 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abu = Fn918(m, aP9, 1, mR+8)
	a = m.M
	b = m.StepsLeft
	if abu != 0 {
		goto HQ
	}
	*(*int32)(unsafe.Add(a, uint32(x0)+12)) = 0
	ajS = *(*int64)(unsafe.Add(a, uint32(mR)+8))
	ajT = 1000000000
	ajU = base.I64_div_u_s(ajS, ajT)
	*(*int64)(unsafe.Add(a, uint32(x0))) = ajU
	a0g = ajS - ajU*ajT
	*(*uint32)(unsafe.Add(a, uint32(x0)+8)) = uint32(a0g)
HR:
	m.G0 = mR + 16
	ajV = 9223372036854775807
	a0h = int64(*(*int32)(unsafe.Add(a, uint32(w)+768)))
	a0i = *(*int64)(unsafe.Add(a, uint32(w)+760))
	ajW = a0h + a0i*1000000000
	ajX = *(*int64)(unsafe.Add(a, uint32(i)+368))
	os = ajW - ajX
	if uint64(ajV) <= uint64(os) {
		goto HS
	}
	ajY = os
HT:
	if 0 < os {
		goto HU
	}
	ajZ = os
HV:
	if uint64(ajX) < uint64(ajW) {
		goto HW
	}
	AO = ajZ
HX:
	*(*int64)(unsafe.Add(a, uint32(i)+536)) = AO
	a0j = *(*int64)(unsafe.Add(a, uint32(i)+704))
	*(*int64)(unsafe.Add(a, uint32(i)+704)) = AO + a0j
	aQb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+192)))
	if aQb == 0 {
		goto HY
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(i)))
	abA = x5 & 1048575
	if abA == 0 {
		goto HZ
	}
	aQo = int32(*(*uint8)(unsafe.Add(a, uint32(x5&-1048576)+9)))
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = aQo<<20 | abA
bK:
	aQp = *(*int32)(unsafe.Add(a, uint32(w)+424))
	abC = *(*int32)(unsafe.Add(a, uint32(w)+428))
	aQq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+464)))
	if aQq == 0 {
		goto eM
	}
	abD = *(*int32)(unsafe.Add(a, uint32(w)+448))
	if abD == 0 {
		goto eM
	}
	m.StepsLeft = b - 1
	Fn1062(m, abD)
	a = m.M
	b = m.StepsLeft
eM:
	*(*int32)(unsafe.Add(a, uint32(at)+856)) = wq
	*(*int32)(unsafe.Add(a, uint32(i)+744)) = abC
	*(*int32)(unsafe.Add(a, uint32(i)+740)) = aQp + abC<<3
	*(*int32)(unsafe.Add(a, uint32(i)+720)) = l3
	aQr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+736)) = aQr
	f = i
	x6 = wk
	aS = l3
	g = w
	abE = wo
	abF = wp
	goto gV
H0:
	aPM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPM+40))) = xW
	goto aD
FW:
	aPl = *(*int32)(unsafe.Add(a, uint32(F)+3468))
	aPm = *(*int32)(unsafe.Add(a, uint32(F)+3484))
	if aPl|aPm != 0 {
		goto H1
	}
	aa1 = aaX
H2:
	aPp = *(*int32)(unsafe.Add(a, uint32(F)+3472))
	*(*int32)(unsafe.Add(a, uint32(F)+3472)) = 0
	aPq = *(*int32)(unsafe.Add(a, uint32(F)+3464))
	*(*int64)(unsafe.Add(a, uint32(F)+3464)) = 0
	ajv = *(*int64)(unsafe.Add(a, uint32(F)+3456))
	*(*int64)(unsafe.Add(a, uint32(F)+3456)) = ajv&-256 + 286
	aZ0 = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(F)+3456)) = aZ0
	aPr = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+3464)) = aPr
	aPs = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+3468)) = aPs
	aPt = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+3472)) = aPt
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = aPp
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aa1
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = aPq
	*(*int64)(unsafe.Add(a, uint32(cg))) = ajv
	mD = *(*int32)(unsafe.Add(a, uint32(F)+3484))
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = mD
	xK = *(*int32)(unsafe.Add(a, uint32(F)+3488))
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = xK
	mE = *(*int32)(unsafe.Add(a, uint32(F)+3480))
	mF = F + 3492
	if mE == mF {
		goto H3
	}
	*(*int32)(unsafe.Add(a, uint32(F)+3480)) = mF
	*(*int64)(unsafe.Add(a, uint32(F)+3484)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = mE
	mH = mE
eN:
	aPu = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+3484)) = aPu
	aPv = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+3488)) = aPv
	xL = *(*int32)(unsafe.Add(a, uint32(a8)))
	xM = i + 980
	if xL != xM {
		goto H4
	}
	*(*int32)(unsafe.Add(a, uint32(F)+3480)) = mF
	aPw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aa3 = aPw << 2
	if aa3 != 0 {
		goto H5
	}
H6:
	aa4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if xL == aa4 {
		gU = mH
		xN = xK
		mI = mD
		goto eO
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa4)
	a = m.M
	b = m.StepsLeft
	aPy = *(*int32)(unsafe.Add(a, uint32(C)+52))
	aPz = *(*int32)(unsafe.Add(a, uint32(C)+60))
	aPA = *(*int32)(unsafe.Add(a, uint32(C)+56))
	gU = aPy
	xN = aPz
	mI = aPA
eO:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = xN
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = mI
	if C - -64 == gU {
		goto H7
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gU
eP:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+48))
	xO = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	aa6 = mJ & 128
	aPB = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aa7 = mJ & 15
	if aa7 == xO {
		xQ = xO
		xR = xO
		goto bL
	}
	aa8 = m.G1
	mK = aa8 + 52
	aPC = *(*int32)(unsafe.Add(a, uint32(mK)+20))
	aa9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if aPC != aa9&1073741823 {
		xV = 63
		goto bM
	}
	if mJ&3 != 1 {
		goto eQ
	}
	aba = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if aba == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = aba - 1
	xW = 0
H8:
	if xW != 0 {
		goto H0
	}
	aPF = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if aPF != 0 {
		goto H9
	}
Ia:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 0
	abg = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if aaZ != abg {
		goto Ib
	}
Ic:
	m.G0 = C + 96
	goto Hp
H1:
	op = 0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = op
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = op
	*(*int64)(unsafe.Add(a, uint32(C))) = op
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = op
	m.StepsLeft = b - 1
	aPn = Fn3478(m, F+4864, C+32, C)
	a = m.M
	b = m.StepsLeft
	aPo = *(*int32)(unsafe.Add(a, uint32(F)+3468))
	aa1 = aPo
	goto H2
H3:
	mG = C - -64
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = mG
	aa2 = mD << 2
	if aa2 == 0 {
		mH = mG
		goto eN
	}
	base.MemoryCopy(m, mG, mE, aa2)
	mH = mG
	goto eN
H4:
	*(*int32)(unsafe.Add(a, uint32(F)+3480)) = xL
	gU = mH
	xN = xK
	mI = mD
	goto eO
H5:
	aPx = *(*int32)(unsafe.Add(a, uint32(a8)))
	base.MemoryCopy(m, mF, aPx, aa3)
	goto H6
H7:
	*(*int32)(unsafe.Add(a, uint32(a8))) = xM
	aa5 = mI << 2
	if aa5 == 0 {
		goto eP
	}
	base.MemoryCopy(m, xM, gU, aa5)
	goto eP
bM:
	xW = xV
	goto H8
bL:
	xS = bG + 4
Id:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	aPD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(xS))), base.Ui32(xT), base.Ui32(xQ)))
	if xT != aPD {
		goto Id
	}
	xU = 0
	if base.B2i32(aa7 == xU)|base.B2i32(aa6 == xU) == xU {
		goto Ie
	}
If:
	mL = 0
	if base.B2i32(aPB == mL)&base.B2i32(mL <= xT) != 0 {
		xV = mL
		goto bM
	}
	aPE = base.AtomicNotify(m, xS, int32(0), int32(1))
	xV = mL
	goto bM
eQ:
	if aa6 != 0 {
		goto Ig
	}
Ih:
	abb = aa9 << 1 & (mJ << 29) >> 31 & 2147483647
	abc = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	xP = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	*(*int32)(unsafe.Add(a, uint32(abc))) = xP
	if xP == aa8+124 {
		xQ = abb
		xR = mK
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(xP-4))) = abc
	xQ = abb
	xR = mK
	goto bL
Ig:
	*(*int32)(unsafe.Add(a, uint32(mK)+80)) = bG + 16
	goto Ih
Ie:
	*(*int32)(unsafe.Add(a, uint32(xR)+80)) = 0
	goto If
H9:
	abd = 0
	xX = abd
	abe = abd
Ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPG = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aPH = *(*int32)(unsafe.Add(a, uint32(aPG+xX)))
	aPI = *(*int32)(unsafe.Add(a, _consts[104]))
	aPJ = *(*int32)(unsafe.Add(a, uint32(aPI)+324))
	m.StepsLeft = b - 1
	m.T0[aPJ].(func(*base.Module, int32))(m, aPH)
	a = m.M
	b = m.StepsLeft
	abf = abe + 1
	aPK = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if uint32(abf) < uint32(aPK) {
		xX = xX + 4
		abe = abf
		goto Ii
	}
	goto Ia
Ib:
	m.StepsLeft = b - 1
	Fn1062(m, abg)
	a = m.M
	b = m.StepsLeft
	goto Ic
Hq:
	aPP = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPP+40))) = abh
	goto Hr
Hs:
	ajC = ajz
	goto Ht
Hu:
	ajD = int64(-9223372036854775807 - 1)
	goto Hv
Hw:
	AM = ajC
	goto Hx
Hy:
	aPS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aPS+40))) = abi
	goto Hz
HA:
	if uint32(mO) < uint32(gV) {
		goto Ij
	}
	xY = mO
Ik:
	if uint32(xY-gV) <= uint32(abj+(gV^-1)) {
		goto jn
	}
	goto HB
Ij:
	xY = gV
	goto Ik
HC:
	abn = abl
	goto HD
HE:
	aP1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP1+40))) = abp
	goto HF
HG:
	ajN = ajK
	goto HH
HI:
	ajO = int64(-9223372036854775807 - 1)
	goto HJ
HK:
	AN = ajN
	goto HL
HM:
	aP4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP4+40))) = abq
	goto HN
HO:
	aP6 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[119]))))
	abs = int32(4) << (uint(32-aP6) % 32)
	if abs != 0 {
		goto Il
	}
Im:
	aP7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
	abt = aP7
	goto HP
Il:
	base.MemoryFill(m, abr, int32(0), abs)
	goto Im
HQ:
	aQa = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQa+40))) = abu
	goto HR
HS:
	ajY = ajV
	goto HT
HU:
	ajZ = int64(-9223372036854775807 - 1)
	goto HV
HW:
	AO = ajY
	goto HX
HY:
	m.StepsLeft = b - 1
	Fn3693(m, i, wr)
	a = m.M
	b = m.StepsLeft
	aQc = 3
	*(*uint8)(unsafe.Add(a, uint32(i)+68)) = uint8(aQc)
	x1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aQd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(x1) < uint32(aQd) {
		goto In
	}
Io:
	aQi = 4
	*(*uint8)(unsafe.Add(a, uint32(i)+140)) = uint8(aQi)
	x3 = *(*int32)(unsafe.Add(a, uint32(i)+100))
	aQj = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if uint32(aQj) <= uint32(x3) {
		goto bK
	}
	x4 = x3 << 2
	mT = x3
Ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abx = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if uint32(abx) <= uint32(mT) {
		nH = mT
		nI = abx
		goto Q
	}
	aQk = *(*int32)(unsafe.Add(a, uint32(i)+80))
	aQl = *(*int32)(unsafe.Add(a, uint32(aQk+x4)))
	aby = 4
	*(*uint8)(unsafe.Add(a, uint32(aQl)+8)) = uint8(aby)
	abz = mT + 1
	aQm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if uint32(abz) < uint32(aQm) {
		x4 = x4 + aby
		mT = abz
		goto Ip
	}
	goto bK
In:
	x2 = x1 << 2
	mS = x1
Iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(abv) <= uint32(mS) {
		nH = mS
		nI = abv
		goto Q
	}
	aQe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQf = *(*int32)(unsafe.Add(a, uint32(aQe+x2)))
	aQg = 3
	*(*uint8)(unsafe.Add(a, uint32(aQf)+8)) = uint8(aQg)
	abw = mS + 1
	aQh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(abw) < uint32(aQh) {
		x2 = x2 + 4
		mS = abw
		goto Iq
	}
	goto Io
HZ:
	abB = -1048576
	aQn = int32(*(*uint8)(unsafe.Add(a, uint32((x5-1)&abB)+9)))
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = aQn<<20 - abB
	goto bK
Ir:
	if x6 == 2 {
		goto Is
	}
	x7 = g + 760
	aQw = m.G0
	mU = aQw - 16
	m.G0 = mU
	aQx = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	abI = Fn918(m, aQx, 1, mU+8)
	a = m.M
	b = m.StepsLeft
	if abI != 0 {
		goto It
	}
	*(*int32)(unsafe.Add(a, uint32(x7)+12)) = 0
	aj0 = *(*int64)(unsafe.Add(a, uint32(mU)+8))
	aj1 = 1000000000
	aj2 = base.I64_div_u_s(aj0, aj1)
	*(*int64)(unsafe.Add(a, uint32(x7))) = aj2
	a0k = aj0 - aj2*aj1
	*(*uint32)(unsafe.Add(a, uint32(x7)+8)) = uint32(a0k)
Iu:
	m.G0 = mU + 16
	if aS == 57 {
		goto Iv
	}
	a0l = int64(*(*int32)(unsafe.Add(a, uint32(g)+768)))
	a0m = *(*int64)(unsafe.Add(a, uint32(g)+760))
	cn = a0l + a0m*1000000000
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+760)))
	if yc != 1 {
		goto bN
	}
	aQC = *(*int32)(unsafe.Add(a, uint32(f)+732))
	if aQC != 0 {
		goto bN
	}
	abO = *(*int32)(unsafe.Add(a, uint32(f)+144))
	a0n = *(*int64)(unsafe.Add(a, uint32(abO)+2768))
	aj3 = 9223372036854775807
	aj4 = *(*int64)(unsafe.Add(a, uint32(f)+752))
	ot = cn - aj4
	if uint64(aj3) <= uint64(ot) {
		goto Iw
	}
	aj5 = ot
Ix:
	if 0 < ot {
		goto Iy
	}
	aj6 = ot
Iz:
	if uint64(aj4) < uint64(cn) {
		goto IA
	}
	aj7 = aj6
IB:
	if aj7 <= a0n {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = 0
	abP = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(abP)
	ch = abO
	aT = abP
	goto D
gW:
	abG = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aQs = int32(*(*uint8)(unsafe.Add(a, uint32(abG)+uint32(_consts[120]))))
	if aQs != 1 {
		goto Ir
	}
	goto gX
Is:
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = 0
	aQu = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(aQu)
	aQv = *(*int32)(unsafe.Add(a, uint32(f)+148))
	ch = abG
	aT = aQv
	goto D
It:
	aQy = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQy+40))) = abI
	goto Iu
Iv:
	abJ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	x8 = *(*int32)(unsafe.Add(a, uint32(abJ)+2680))
	abK = *(*int32)(unsafe.Add(a, _consts[50]))
	aQz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if aQz == 1 {
		goto IC
	}
	ya = x8
ID:
	if 1048576 <= uint32(ya) {
		goto IE
	}
	yb = abK
IF:
	abN = int32(uint32(yb)>>1) + ya
	aQB = base.I32_rem_u_s(abN, yb)
	ch = abJ
	aT = abN - aQB
	goto D
IC:
	if 2097151 < uint32(x8) {
		goto IG
	}
	x9 = abK
IH:
	abL = 1
	abM = int32(uint32(x9)>>(uint(abL)%32)) + int32(uint32(x8)>>(uint(abL)%32))
	aQA = base.I32_rem_u_s(abM, x9)
	ya = abM - aQA
	goto ID
IG:
	x9 = 1048576
	goto IH
IE:
	yb = 1048576
	goto IF
bN:
	aj8 = 9223372036854775807
	aj9 = *(*int64)(unsafe.Add(a, uint32(f)+216))
	ou = cn - aj9
	if uint64(aj8) <= uint64(ou) {
		goto II
	}
	aka = ou
IJ:
	if 0 < ou {
		goto IK
	}
	akb = ou
IL:
	if uint64(aj9) < uint64(cn) {
		goto IM
	}
	cV = akb
IN:
	aQD = *(*int32)(unsafe.Add(a, uint32(f)+740))
	aQE = *(*int32)(unsafe.Add(a, uint32(f)+724))
	akR = base.F64_div(base.F64_div(base.F64_convert_i32_u(aQD), base.F64_convert_i32_u(aQE)), float64(0.02))
	if yc != 0 {
		goto IO
	}
	akT = float64(0)
IP:
	akU = base.F64_div(akT, float64(0.01))
	if base.F64_lt(akR, akU) != 0 {
		goto IQ
	}
	ha = akR
IR:
	mV = *(*int32)(unsafe.Add(a, uint32(f)+144))
	AP = *(*int64)(unsafe.Add(a, uint32(mV)+2808))
	if AP == 9223372036854775807 {
		oE = math.Float64frombits(uint64(0x7ff0000000000000))
		goto eR
	}
	if AP == int64(-9223372036854775807-1) {
		oE = math.Float64frombits(uint64(0xfff0000000000000))
		goto eR
	}
	oE = base.F64_mul(base.F64_div(base.F64_convert_i64_s(AP), float64(1e+09)), float64(1000))
eR:
	if base.F64_eq(oE, float64(0)) != 0 {
		hb = ha
		goto eS
	}
	aQF = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[121])))
	if aQF != 0 {
		hb = ha
		goto eS
	}
	if cV == 9223372036854775807 {
		AX = math.Float64frombits(uint64(0x7ff0000000000000))
		goto eT
	}
	if cV == int64(-9223372036854775807-1) {
		AX = math.Float64frombits(uint64(0xfff0000000000000))
		goto eT
	}
	AX = base.F64_mul(base.F64_div(base.F64_convert_i64_s(cV), float64(1e+09)), float64(1000))
eT:
	akV = base.F64_div(oE, AX)
	if base.F64_gt(ha, akV) != 0 {
		goto IS
	}
	akW = ha
IT:
	hb = akW
eS:
	akX = float64(0.5)
	if base.F64_le(hb, akX) != 0 {
		goto IU
	}
	if base.F64_ge(hb, float64(2)) == 0 {
		AY = hb
		oF = float64(0.25)
		goto eU
	}
	AY = float64(2)
	oF = float64(0.5)
eU:
	abQ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	akY = base.F64_convert_i32_u(abQ)
	AZ = base.F64_mul(AY, akY)
	if yc == 0 {
		hc = AZ
		goto eV
	}
	akg = 9223372036854775807
	akh = *(*int64)(unsafe.Add(a, uint32(f)+752))
	ox = cn - akh
	if uint64(akg) <= uint64(ox) {
		goto IV
	}
	aki = ox
IW:
	if 0 < ox {
		goto IX
	}
	akj = ox
IY:
	if uint64(akh) < uint64(cn) {
		goto IZ
	}
	akk = akj
I0:
	if 199999999 < akk {
		hc = AZ
		goto eV
	}
	a05 = *(*float64)(unsafe.Add(a, uint32(f)+768))
	hc = base.F64_add(base.F64_mul(oF, AZ), base.F64_mul(base.F64_sub(float64(1), oF), a05))
eV:
	*(*float64)(unsafe.Add(a, uint32(f)+768)) = hc
	aQG = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(aQG)
	akZ = base.F64_div(hc, akY)
	if base.F64_gt(akZ, float64(0.6666666666666666))&base.F64_lt(akZ, float64(1.5)) != 0 {
		ch = mV
		aT = abQ
		goto D
	}
	abR = 1048576
	aQH = *(*int32)(unsafe.Add(a, _consts[50]))
	abS = base.I32_trunc_sat_f64_u(hc)
	if uint32(abR) <= uint32(abS) {
		goto I1
	}
	yd = aQH
I2:
	abT = int32(uint32(yd)>>1) + abS
	aQI = base.I32_rem_u_s(abT, yd)
	ch = mV
	aT = abT - aQI
	goto D
Iw:
	aj5 = aj3
	goto Ix
Iy:
	aj6 = int64(-9223372036854775807 - 1)
	goto Iz
IA:
	aj7 = aj5
	goto IB
II:
	aka = aj8
	goto IJ
IK:
	akb = int64(-9223372036854775807 - 1)
	goto IL
IM:
	cV = aka
	goto IN
IO:
	akc = 9223372036854775807
	akd = *(*int64)(unsafe.Add(a, uint32(f)+752))
	ov = cn - akd
	if uint64(akc) <= uint64(ov) {
		goto I3
	}
	ake = ov
I4:
	if 0 < ov {
		goto I5
	}
	akf = ov
I6:
	if uint64(akd) < uint64(cn) {
		goto I7
	}
	ow = akf
I8:
	akS = math.Float64frombits(uint64(0x7ff0000000000000))
	if cV == 9223372036854775807 {
		AV = akS
		goto eW
	}
	if cV == int64(-9223372036854775807-1) {
		AV = math.Float64frombits(uint64(0xfff0000000000000))
		goto eW
	}
	AV = base.F64_div(base.F64_convert_i64_s(cV), float64(1e+09))
eW:
	if ow == 9223372036854775807 {
		AW = akS
		goto eX
	}
	if ow == int64(-9223372036854775807-1) {
		goto I9
	}
	AW = base.F64_div(base.F64_convert_i64_s(ow), float64(1e+09))
eX:
	akT = base.F64_div(AV, AW)
	goto IP
I3:
	ake = akc
	goto I4
I5:
	akf = int64(-9223372036854775807 - 1)
	goto I6
I7:
	ow = ake
	goto I8
I9:
	AW = math.Float64frombits(uint64(0xfff0000000000000))
	goto eX
IQ:
	ha = akU
	goto IR
IS:
	akW = akV
	goto IT
IU:
	AY = float64(0.5)
	oF = akX
	goto eU
IV:
	aki = akg
	goto IW
IX:
	akj = int64(-9223372036854775807 - 1)
	goto IY
IZ:
	akk = aki
	goto I0
I1:
	yd = abR
	goto I2
gZ:
	aQK = *(*int32)(unsafe.Add(a, _consts[50]))
	abW = aQK
	yf = (abU + 524288) & -1048576
	goto g0
g1:
	yg = 1048576
	goto g2
g3:
	ab1 = ab0
	goto g4
g5:
	mX = yf
	goto g6
jj:
	ab3 = ab2
	goto jk
jl:
	yk = mW
	goto jm
g8:
	oy = 0
	*(*int64)(unsafe.Add(a, uint32(g)+760)) = oy
	*(*int64)(unsafe.Add(a, uint32(g)+768)) = oy
	aQX = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	*(*int64)(unsafe.Add(a, uint32(g)+320)) = oy
	*(*int64)(unsafe.Add(a, uint32(g)+328)) = oy
	m.StepsLeft = b - 1
	aQY = Fn3480(m, aQX, g+320)
	a = m.M
	b = m.StepsLeft
	ab6 = 1048577
	if uint32(I) <= uint32(ab6) {
		goto Ja
	}
	ab7 = I
Jb:
	mZ = int32(uint32(ab7) >> 20)
	aQZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	ab8 = mZ << (uint(aQZ) % 32)
	yl = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(yl)+68))
	if uint32(aQ0) < uint32(ab8) {
		goto Jc
	}
Jd:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(d5) <= 1048560 {
		goto Je
	}
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mZ
	aRe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if aRe != 1 {
		goto Jf
	}
	ym = 96
eY:
	*(*int32)(unsafe.Add(a, uint32(f+ym))) = mZ
Jf:
	aRf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	yn = aRf - 1
	acg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(acg) <= uint32(yn) {
		goto jc
	}
	aRg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aRh = *(*int32)(unsafe.Add(a, uint32(aRg+yn<<2)))
	ach = 1048568
	if uint32(ach) <= uint32(I) {
		goto Jg
	}
	aci = I
Jh:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aRh + aci
	goto aH
Ja:
	ab7 = ab6
	goto Jb
Jc:
	aQ1 = *(*int32)(unsafe.Add(a, uint32(yl)+64))
	ab9 = 3
	m.StepsLeft = b - 1
	aQ2 = Fn11080(m, yl+60, ab8-aQ1, 4, 2, ab9, ab9, 268435455)
	a = m.M
	b = m.StepsLeft
	if aQ2 == 0 {
		goto aH
	}
	goto Jd
Je:
	aQ3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aQ3 == 0 {
		goto C
	}
	aca = 1048576
	if uint32(aca) <= uint32(I) {
		goto Ji
	}
	m0 = I
Jj:
	acb = base.B2i32(m0 == d5)
	if acb == 0 {
		goto Jk
	}
Jl:
	aQ8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	if aQ8 == 0 {
		goto Jm
	}
	aQ9 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if aQ9 == 0 {
		goto C
	}
	if acb == 0 {
		goto Jn
	}
Jo:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mZ
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = I
	ym = 96
	goto eY
Ji:
	m0 = aca
	goto Jj
Jk:
	aQ4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(aQ4)))
	acc = d5 + aQ5
	if acc == 0 {
		goto ji
	}
	acd = *(*int32)(unsafe.Add(a, _consts[50]))
	aQ6 = base.I32_rem_u_s(acc, acd)
	if aQ6 != 0 {
		goto jh
	}
	aQ7 = base.I32_rem_u_s(m0-d5, acd)
	if aQ7 != 0 {
		goto jg
	}
	goto Jl
Jm:
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = I
	ym = 24
	goto eY
Jn:
	aRa = *(*int32)(unsafe.Add(a, uint32(f)+80))
	aRb = *(*int32)(unsafe.Add(a, uint32(aRa)))
	ace = d5 + aRb
	if ace == 0 {
		goto jf
	}
	acf = *(*int32)(unsafe.Add(a, _consts[50]))
	aRc = base.I32_rem_u_s(ace, acf)
	if aRc != 0 {
		goto je
	}
	aRd = base.I32_rem_u_s(m0-d5, acf)
	if aRd != 0 {
		goto jd
	}
	goto Jo
Jg:
	aci = ach
	goto Jh
g9:
	m.StepsLeft = b - 1
	Fn3678(m, f, f, yo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3678(m, f, f+72, yo)
	a = m.M
	b = m.StepsLeft
	goto ha
hb:
	acl = ack
	goto hc
hd:
	yp = int32(uint32(acl) >> 20)
	goto he
hf:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = yp
	goto hg
hi:
	yr = aco
	goto hj
hk:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 1
	aRo = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if aRo == 0 {
		goto C
	}
	acp = *(*int32)(unsafe.Add(a, uint32(f)+80))
	gX = *(*int32)(unsafe.Add(a, uint32(acp)))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gX + 16
	aRp = *(*int32)(unsafe.Add(a, uint32(acp)))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = yr + aRp
	aRq = *(*int32)(unsafe.Add(a, uint32(f)+144))
	acq = *(*int32)(unsafe.Add(a, uint32(aRq)))
	aRr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	aRs = 0
	*(*uint8)(unsafe.Add(a, uint32(gX)+9)) = uint8(aRs)
	*(*uint8)(unsafe.Add(a, uint32(gX)+8)) = uint8(aRr)
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = acq
	*(*int32)(unsafe.Add(a, uint32(gX))) = acq + 6864
	aRt = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = aRt
	aRu = *(*int32)(unsafe.Add(a, uint32(f)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = aRu - 1
	aRv = *(*int32)(unsafe.Add(a, uint32(f)+148))
	acr = aRv
	goto hl
hn:
	m.StepsLeft = b - 1
	Fn3513(m, ys, g+760)
	a = m.M
	b = m.StepsLeft
	goto ho
aG:
	yB = yA
	goto hp
aF:
	yx = bI + 4
Jp:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	aRB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(yx))), base.Ui32(yy), base.Ui32(yv)))
	if yy != aRB {
		goto Jp
	}
	yz = 0
	if base.B2i32(acw == yz)|base.B2i32(acv == yz) == yz {
		goto Jq
	}
Jr:
	m3 = 0
	if base.B2i32(aRz == m3)&base.B2i32(m3 <= yy) != 0 {
		yA = m3
		goto aG
	}
	aRC = base.AtomicNotify(m, yx, int32(0), int32(1))
	yA = m3
	goto aG
b7:
	if acv != 0 {
		goto Js
	}
Jt:
	acA = acy << 1 & (m1 << 29) >> 31 & 2147483647
	acB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	yu = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	*(*int32)(unsafe.Add(a, uint32(acB))) = yu
	if yu == acx+124 {
		yv = acA
		yw = m2
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(yu-4))) = acB
	yv = acA
	yw = m2
	goto aF
Js:
	*(*int32)(unsafe.Add(a, uint32(m2)+80)) = bI + 16
	goto Jt
Jq:
	*(*int32)(unsafe.Add(a, uint32(yw)+80)) = 0
	goto Jr
hr:
	acC = 0
	acD = acC
	yC = acC
Ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aRE = *(*int32)(unsafe.Add(a, uint32(g)+760))
	aRF = *(*int32)(unsafe.Add(a, uint32(aRE+yC)))
	aRG = *(*int32)(unsafe.Add(a, _consts[104]))
	aRH = *(*int32)(unsafe.Add(a, uint32(aRG)+324))
	m.StepsLeft = b - 1
	m.T0[aRH].(func(*base.Module, int32))(m, aRF)
	a = m.M
	b = m.StepsLeft
	acE = acD + 1
	aRI = *(*int32)(unsafe.Add(a, uint32(g)+764))
	if uint32(acE) < uint32(aRI) {
		acD = acE
		yC = yC + 4
		goto Ju
	}
	goto hs
ht:
	ak1 = A0
	goto hu
hv:
	acI = acG
	goto hw
hx:
	acK = acJ
	goto hy
hz:
	acM = acL
	goto hA
hB:
	hd = float64(0)
	acO = 0
	goto hC
hD:
	aRR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aRR+40))) = acP
	goto hE
b8:
	acW = acS + yE
	if yF == acW {
		goto b9
	}
	yG = yF
Jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acX = *(*int32)(unsafe.Add(a, uint32(yG)))
	ako = 0
	*(*int64)(unsafe.Add(a, uint32(acX)+1700)) = ako
	*(*int64)(unsafe.Add(a, uint32(acX)+1692)) = ako
	acY = yG + 4
	if acY != acW {
		yG = acY
		goto Jv
	}
	goto b9
hG:
	aR2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	acZ = *(*int32)(unsafe.Add(a, uint32(U)+112))
	ac0 = acZ << 2
	yH = *(*int32)(unsafe.Add(a, uint32(U)+108))
	if acZ == 0 {
		m9 = yH
		goto eZ
	}
	ac1 = ac0
	m8 = yH
Jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR3 = *(*int32)(unsafe.Add(a, uint32(m8)))
	aR4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR3)+16)))
	if aR4 != 1 {
		m9 = m8
		goto eZ
	}
	ac2 = 4
	ac3 = ac1 - ac2
	if ac3 != 0 {
		ac1 = ac3
		m8 = m8 + ac2
		goto Jw
	}
	na = gY
bO:
	aR8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U)+3188)), base.Ui32(int32(1))))
	yO = na
	goto hH
eZ:
	yI = ac0 + yH
	if yI == m9 {
		na = gY
		goto bO
	}
	if base.F64_gt(hd, float64(0.6)) == 0 {
		goto Jx
	}
	yK = m9
	yL = gY
Jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yM = *(*int32)(unsafe.Add(a, uint32(yK)))
	aR6 = *(*int32)(unsafe.Add(a, uint32(yM)+1516))
	if uint32(aR6&16777200) < 10000 {
		goto Jz
	}
	ac5 = 1
	aR7 = *(*int32)(unsafe.Add(a, uint32(yM)+1688))
	yN = yL + ac5
	ac6 = aR7 + ac5
JA:
	*(*int32)(unsafe.Add(a, uint32(yM)+1688)) = ac6
	ac7 = yK + 4
	if ac7 != yI {
		yK = ac7
		yL = yN
		goto Jy
	}
	na = yN
	goto bO
Jx:
	yJ = m9
JB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR5 = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(aR5)+1688)) = 0
	ac4 = yJ + 4
	if ac4 != yI {
		yJ = ac4
		goto JB
	}
	na = gY
	goto bO
Jz:
	yN = yL
	ac6 = 0
	goto JA
hI:
	a0r = *(*int64)(unsafe.Add(a, uint32(U)+3200))
	switch aS {
	case 0:
		ac8 = 8558707
		goto e0
	case 1:
		goto JC
	case 2:
		goto JD
	case 3:
		goto JE
	case 4:
		goto JF
	case 5:
		goto JG
	case 6:
		goto JH
	case 7:
		goto JI
	case 8:
		goto JJ
	case 9:
		goto JK
	case 10:
		goto JL
	case 11:
		goto JM
	case 12:
		goto JN
	case 13:
		goto JO
	case 14:
		goto JP
	case 15:
		goto JQ
	case 16:
		goto JR
	case 17:
		goto JS
	case 18:
		goto JT
	case 19:
		goto JU
	case 20:
		goto JV
	case 21:
		goto JW
	case 22:
		goto JX
	case 23:
		goto JY
	case 24:
		goto JZ
	case 25:
		goto J0
	case 26:
		goto J1
	case 27:
		goto J2
	case 28:
		goto J3
	case 29:
		goto J4
	case 30:
		goto J5
	case 31:
		goto J6
	case 32:
		goto J7
	case 33:
		goto J8
	case 34:
		goto J9
	case 35:
		goto Ka
	case 36:
		goto Kb
	case 37:
		goto Kc
	case 38:
		goto Kd
	case 39:
		goto Ke
	case 40:
		goto Kf
	case 41:
		goto Kg
	case 42:
		goto Kh
	case 43:
		goto Ki
	case 44:
		goto Kj
	case 45:
		goto Kk
	case 46:
		goto Kl
	case 47:
		goto Km
	case 48:
		goto Kn
	case 49:
		goto Ko
	case 50:
		goto Kp
	case 51:
		goto Kq
	case 52:
		goto Kr
	case 53:
		goto Ks
	case 54:
		goto Kt
	case 55:
		goto Ku
	case 56:
		goto Kv
	case 57:
		goto Kw
	default:
	case 90:
		goto Kx
	case 91:
		goto Ky
	case 92:
		goto Kz
	case 93:
		goto KA
	case 94:
		goto KB
	case 95:
		goto KC
	case 96:
		goto KD
	case 97:
		goto KE
	case 98:
		goto KF
	case 99:
		goto KG
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8592603
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(g)+312)) = base.F64_mul(hd, float64(100))
	*(*int32)(unsafe.Add(a, uint32(g)+308)) = o
	*(*uint32)(unsafe.Add(a, uint32(g)+304)) = uint32(a0r)
	ac9 = 8634446
	nb = g + 304
	aSa = m.G0
	ada = 16
	yP = aSa - ada
	m.G0 = yP
	*(*int32)(unsafe.Add(a, uint32(yP)+12)) = nb
	aSb = m.G0
	ax = aSb - 1072
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+1052)) = nb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = nb
	*(*int32)(unsafe.Add(a, uint32(ax)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(ax)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(ax)+1060)) = 0
	yQ = ax + ada
	*(*int32)(unsafe.Add(a, uint32(ax)+1064)) = yQ
	m.StepsLeft = b - 1
	aSc = Fn10906(m, ax+1056, ac9, nb)
	a = m.M
	b = m.StepsLeft
	adb = 1023
	yR = *(*int32)(unsafe.Add(a, uint32(ax)+1060))
	if uint32(adb) <= uint32(yR) {
		goto KH
	}
	adc = yR
KI:
	aSd = 0
	*(*uint8)(unsafe.Add(a, uint32(adc+yQ))) = uint8(aSd)
	yS = *(*int32)(unsafe.Add(a, _consts[63]))
	if yR <= 1023 {
		goto KJ
	}
	aSf = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.StepsLeft = b - 1
	aSg = Fn1052(m, yS, ac9, aSf)
	a = m.M
	b = m.StepsLeft
KK:
	m.StepsLeft = b - 1
	aSh = Fn965(m, yS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 1072
	m.G0 = yP + 16
	*(*int32)(unsafe.Add(a, uint32(g+292))) = 8502468
	*(*int32)(unsafe.Add(a, uint32(g+288))) = 8503540
	*(*int32)(unsafe.Add(a, uint32(g+284))) = 8445016
	*(*int32)(unsafe.Add(a, uint32(g+280))) = 8449319
	*(*int32)(unsafe.Add(a, uint32(g+276))) = 8523251
	*(*int32)(unsafe.Add(a, uint32(g+272))) = 8523231
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = 8467507
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = 8474147
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = 8509587
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 8502280
	add = 8630711
	nc = g + 256
	aSi = m.G0
	ade = 16
	yT = aSi - ade
	m.G0 = yT
	*(*int32)(unsafe.Add(a, uint32(yT)+12)) = nc
	aSj = m.G0
	ay = aSj - 1072
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+1052)) = nc
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = nc
	*(*int32)(unsafe.Add(a, uint32(ay)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(ay)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(ay)+1060)) = 0
	yU = ay + ade
	*(*int32)(unsafe.Add(a, uint32(ay)+1064)) = yU
	m.StepsLeft = b - 1
	aSk = Fn10906(m, ay+1056, add, nc)
	a = m.M
	b = m.StepsLeft
	adf = 1023
	yV = *(*int32)(unsafe.Add(a, uint32(ay)+1060))
	if uint32(adf) <= uint32(yV) {
		goto KL
	}
	adg = yV
KM:
	aSl = 0
	*(*uint8)(unsafe.Add(a, uint32(adg+yU))) = uint8(aSl)
	yW = *(*int32)(unsafe.Add(a, _consts[63]))
	if yV <= 1023 {
		goto KN
	}
	aSn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	aSo = Fn1052(m, yW, add, aSn)
	a = m.M
	b = m.StepsLeft
KO:
	m.StepsLeft = b - 1
	aSp = Fn965(m, yW)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + 1072
	m.G0 = yT + 16
	goto hJ
e0:
	o = ac8
	goto b
JC:
	ac8 = 8551017
	goto e0
KG:
	o = 8554448
	goto b
KF:
	o = 8573525
	goto b
KE:
	o = 8573890
	goto b
KD:
	o = 8574451
	goto b
KC:
	o = 8574536
	goto b
KB:
	o = 8574929
	goto b
KA:
	o = 8575021
	goto b
Kz:
	o = 8576659
	goto b
Ky:
	o = 8577080
	goto b
Kx:
	o = 8578319
	goto b
Kw:
	o = 8571456
	goto b
Kv:
	o = 8547444
	goto b
Ku:
	o = 8550595
	goto b
Kt:
	o = 8556769
	goto b
Ks:
	o = 8554054
	goto b
Kr:
	o = 8561813
	goto b
Kq:
	o = 8577090
	goto b
Kp:
	o = 8572254
	goto b
Ko:
	o = 8550688
	goto b
Kn:
	o = 8578329
	goto b
Km:
	o = 8572094
	goto b
Kl:
	o = 8550714
	goto b
Kk:
	o = 8571628
	goto b
Kj:
	o = 8547434
	goto b
Ki:
	o = 8556755
	goto b
Kh:
	o = 8554073
	goto b
Kg:
	o = 8540642
	goto b
Kf:
	o = 8567414
	goto b
Ke:
	o = 8576669
	goto b
Kd:
	o = 8568598
	goto b
Kc:
	o = 8571387
	goto b
Kb:
	o = 8571263
	goto b
Ka:
	o = 8563541
	goto b
J9:
	o = 8547418
	goto b
J8:
	o = 8547401
	goto b
J7:
	o = 8546990
	goto b
J6:
	o = 8575031
	goto b
J5:
	o = 8551271
	goto b
J4:
	o = 8567152
	goto b
J3:
	o = 8551299
	goto b
J2:
	o = 8551434
	goto b
J1:
	o = 8560556
	goto b
J0:
	o = 8572075
	goto b
JZ:
	o = 8572051
	goto b
JY:
	o = 8540498
	goto b
JX:
	o = 8551476
	goto b
JW:
	o = 8551254
	goto b
JV:
	o = 8551382
	goto b
JU:
	o = 8551458
	goto b
JT:
	o = 8551494
	goto b
JS:
	o = 8551359
	goto b
JR:
	o = 8572006
	goto b
JQ:
	o = 8571246
	goto b
JP:
	o = 8554846
	goto b
JO:
	o = 8544895
	goto b
JN:
	o = 8551324
	goto b
JM:
	o = 8540580
	goto b
JL:
	o = 8540594
	goto b
JK:
	o = 8545171
	goto b
JJ:
	o = 8569575
	goto b
JI:
	o = 8572085
	goto b
JH:
	o = 8551023
	goto b
JG:
	o = 8571636
	goto b
JF:
	o = 8559442
	goto b
JE:
	o = 8569528
	goto b
JD:
	o = 8564671
	goto b
KH:
	adc = adb
	goto KI
KJ:
	m.StepsLeft = b - 1
	aSe = Fn977(m, yQ, yS)
	a = m.M
	b = m.StepsLeft
	goto KK
KL:
	adg = adf
	goto KM
KN:
	m.StepsLeft = b - 1
	aSm = Fn977(m, yU, yW)
	a = m.M
	b = m.StepsLeft
	goto KO
hK:
	yX = 0
	y4 = yX
	adB = yX
	adC = yX
	goto hU
hM:
	aSq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aSr = *(*int32)(unsafe.Add(a, uint32(f)+164))
	aSs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = aSr + aSs
	aSt = *(*int32)(unsafe.Add(a, uint32(D)))
	adl = aSt + int32(uint32(aSq)>>26)&60
	aSu = *(*int32)(unsafe.Add(a, uint32(adl)+1692))
	aSv = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(adl)+1692)) = aSu + aSv&16777215
	m.StepsLeft = b - 1
	adm = Fn3697(m, D, U, 200, gZ)
	a = m.M
	b = m.StepsLeft
	if adm == 0 {
		yZ = g0
		goto e1
	}
	adn = g0 + 1
	ado = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(ado) < 8 {
		yZ = adn
		goto e1
	}
	aSw = *(*int32)(unsafe.Add(a, uint32(ado&-4)+12))
	aSx = *(*int32)(unsafe.Add(a, uint32(aSw)))
	aSy = *(*int32)(unsafe.Add(a, uint32(aSx)))
	adp = *(*int32)(unsafe.Add(a, uint32(aSy)+4))
	aSz = int32(*(*uint16)(unsafe.Add(a, uint32(adp)+958)))
	aSA = aSz + 1
	*(*uint16)(unsafe.Add(a, uint32(adp)+958)) = uint16(aSA)
	yZ = adn
e1:
	ng = yZ
	nh = nd + base.B2i32(adm == 2)
	ni = ne + 1
	goto ca
e2:
	y1 = y0 & -4
	goto cb
hN:
	if base.F64_ge(co, float64(0.9)) != 0 {
		eh = co
		goto E
	}
	goto e2
hO:
	if base.F64_ge(co, float64(0.9)) != 0 {
		goto e2
	}
	eh = co
	goto E
hP:
	aSH = *(*int32)(unsafe.Add(a, uint32(D)+20))
	adu = aSH & 16777215
	if uint32(adu) < uint32(g1) {
		goto KP
	}
	adv = adu
KQ:
	if uint32(adv) < uint32(adt) {
		goto F
	}
	goto hQ
KP:
	adv = g1
	goto KQ
hR:
	adx = 0
	goto hS
hT:
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+202)))
	if adA == 0 {
		goto cc
	}
	aSJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if int32(1)<<(uint(aSJ&3)%32)&adA != 0 {
		goto cc
	}
	goto F
cd:
	adI = adE + y5
	if y6 == adI {
		goto ce
	}
	d6 = y6
KR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aSO = *(*int32)(unsafe.Add(a, uint32(d6)))
	y7 = 0
KS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = y7 + aSO
	g3 = g2 + 1420
	aSP = *(*int32)(unsafe.Add(a, uint32(g3)))
	aSQ = *(*int32)(unsafe.Add(a, uint32(f)+164))
	y8 = g2 + 1416
	aSR = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = aSQ + aSR
	y9 = g2 + 1400
	aSS = *(*int32)(unsafe.Add(a, uint32(y9)))
	adJ = aSS + int32(uint32(aSP)>>26)&60
	aST = *(*int32)(unsafe.Add(a, uint32(adJ)+1692))
	aSU = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(adJ)+1692)) = aST + aSU&16777215
	cR = *(*int32)(unsafe.Add(a, uint32(g3)))
	if uint32(cR) <= 268435455 {
		goto KT
	}
	m.StepsLeft = b - 1
	aSZ = Fn3697(m, y9, U, 30000, gZ)
	a = m.M
	b = m.StepsLeft
e3:
	adR = y7 + 24
	if adR != 96 {
		y7 = adR
		goto KS
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d6)))
	aS0 = *(*int32)(unsafe.Add(a, uint32(nk)+1516))
	aS1 = *(*int32)(unsafe.Add(a, uint32(f)+164))
	aS2 = *(*int32)(unsafe.Add(a, uint32(nk)+1512))
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = aS1 + aS2
	aS3 = *(*int32)(unsafe.Add(a, uint32(nk)+1496))
	adS = aS3 + int32(uint32(aS0)>>26)&60
	aS4 = *(*int32)(unsafe.Add(a, uint32(adS)+1692))
	aS5 = *(*int32)(unsafe.Add(a, uint32(nk)+1516))
	adT = 16777215
	*(*int32)(unsafe.Add(a, uint32(adS)+1692)) = aS4 + aS5&adT
	bJ = *(*int32)(unsafe.Add(a, uint32(d6)))
	ze = *(*int32)(unsafe.Add(a, uint32(bJ)+1512))
	cS = *(*int32)(unsafe.Add(a, uint32(bJ)+1516))
	zf = cS & adT
	if ze|zf != 0 {
		goto KU
	}
	ad = bJ
KV:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+1560)) = nl
	*(*int32)(unsafe.Add(a, uint32(ad)+1584)) = nl
	*(*int32)(unsafe.Add(a, uint32(ad)+1608)) = nl
	*(*int32)(unsafe.Add(a, uint32(ad)+1632)) = nl
	aTa = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1567)))
	nm = 24
	*(*int32)(unsafe.Add(a, uint32(ad)+1564)) = aTa << (uint(nm) % 32)
	aTb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1591)))
	*(*int32)(unsafe.Add(a, uint32(ad)+1588)) = aTb << (uint(nm) % 32)
	aTc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1615)))
	*(*int32)(unsafe.Add(a, uint32(ad)+1612)) = aTc << (uint(nm) % 32)
	aTd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1639)))
	*(*int32)(unsafe.Add(a, uint32(ad)+1636)) = aTd << (uint(nm) % 32)
	ad3 = d6 + 4
	if ad3 != adI {
		d6 = ad3
		goto KR
	}
	goto ce
KT:
	za = *(*int32)(unsafe.Add(a, uint32(y8)))
	zb = cR & 16777215
	if za|zb == 0 {
		goto e3
	}
	aSV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if aSV != 1 {
		d7 = cR
		goto M
	}
	aSW = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if uint32(zb) < uint32(za) {
		goto KW
	}
	adK = zb
KX:
	if uint32(adK) < uint32(aSW) {
		d7 = cR
		goto M
	}
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	zc = *(*int32)(unsafe.Add(a, uint32(g2+1412)))
	if adL&(int32(1)<<(uint(int32(uint32(zc)>>29))%32)) != 0 {
		goto KY
	}
	adM = adL
KZ:
	if adM != 0 {
		d7 = cR
		goto M
	}
	adN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	zd = 0
	adO = base.B2i32(adN != zd) & base.B2i32(adN&1 == zd)
	if adO|base.B2i32(zc&-536870912 != 1610612736)&base.B2i32(536870911 < uint32(zc)) == zd {
		goto K0
	}
	if adO != 0 {
		d7 = cR
		goto M
	}
e4:
	adQ = 0
	m.StepsLeft = b - 1
	Fn3698(m, y9, adQ, float64(0), adQ)
	a = m.M
	b = m.StepsLeft
	aSY = *(*int32)(unsafe.Add(a, uint32(g3)))
	d7 = aSY
M:
	*(*int32)(unsafe.Add(a, uint32(g3))) = d7 & -16777216
	*(*int32)(unsafe.Add(a, uint32(y8))) = 0
	goto e3
KW:
	adK = za
	goto KX
KY:
	adM = 0
	goto KZ
K0:
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+202)))
	if adP == 0 {
		goto e4
	}
	aSX = *(*int32)(unsafe.Add(a, uint32(g2+1404)))
	if int32(1)<<(uint(aSX&3)%32)&adP != 0 {
		goto e4
	}
	d7 = cR
	goto M
KU:
	aS6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+203)))
	if aS6 != 1 {
		d8 = cS
		goto N
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bJ)+1508))
	adU = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if uint32(zf) < uint32(ze) {
		goto K1
	}
	adV = zf
K2:
	if uint32(adV) < uint32(adU) {
		goto K3
	}
	adW = 0
K4:
	if adW != 0 {
		d8 = cS
		goto N
	}
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	if int32(1)<<(uint(int32(uint32(zg)>>29))%32)&adX != 0 {
		goto K5
	}
	adY = adX
K6:
	if adY != 0 {
		d8 = cS
		goto N
	}
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	zh = 0
	ad0 = base.B2i32(adZ != zh) & base.B2i32(int32(1)<<(uint(int32(uint32(cS)>>28))%32)&adZ == zh)
	if ad0|base.B2i32(zg&-536870912 != 1610612736)&base.B2i32(536870911 < uint32(zg)) == zh {
		goto K7
	}
	if ad0 != 0 {
		d8 = cS
		goto N
	}
e5:
	ad2 = 0
	m.StepsLeft = b - 1
	Fn3698(m, bJ+1496, ad2, float64(0), ad2)
	a = m.M
	b = m.StepsLeft
	aS8 = *(*int32)(unsafe.Add(a, uint32(bJ)+1516))
	d8 = aS8
N:
	*(*int32)(unsafe.Add(a, uint32(bJ)+1512)) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+1516)) = d8 & -16777216
	aS9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ad = aS9
	goto KV
K1:
	adV = ze
	goto K2
K3:
	adW = adU
	goto K4
K5:
	adY = 0
	goto K6
K7:
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+202)))
	if ad1 == 0 {
		goto e5
	}
	aS7 = *(*int32)(unsafe.Add(a, uint32(bJ)+1500))
	if int32(1)<<(uint(aS7&3)%32)&ad1 != 0 {
		goto e5
	}
	d8 = cS
	goto N
hW:
	ad7 = ad6
	goto hX
hY:
	m.StepsLeft = b - 1
	aTl = Fn977(m, zj, zl)
	a = m.M
	b = m.StepsLeft
	goto hZ
h0:
	aeb = aea
	goto h1
h2:
	m.StepsLeft = b - 1
	aTt = Fn977(m, zn, zp)
	a = m.M
	b = m.StepsLeft
	goto h3
cg:
	d9 = 0
	aeh = aed + zq
	if zs == aeh {
		zF = d9
		nu = d9
		nv = d9
		zG = g4
		goto ch
	}
	ea = zs
	aei = d9
	nr = d9
	ns = d9
	aej = g4
K8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aek = 0
	cT = *(*int32)(unsafe.Add(a, uint32(ea)))
	aTA = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1308)))
	if aTA == 1 {
		goto K9
	}
	zt = aek
La:
	aTC = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1309)))
	if aTC == 1 {
		goto Lb
	}
	zu = aek
Lc:
	if zu|zt == 1 {
		goto Ld
	}
	zC = cT
	zD = nr
	zE = ns
Le:
	aTV = *(*int32)(unsafe.Add(a, uint32(zC)+1696))
	aes = aTV + aei
	aTW = *(*int32)(unsafe.Add(a, uint32(zC)+1700))
	aet = aTW + aej
	aeu = ea + 4
	if aeu != aeh {
		ea = aeu
		aei = aes
		nr = zD
		ns = zE
		aej = aet
		goto K8
	}
	zF = aes
	nu = zD
	nv = zE
	zG = aet
	goto ch
K9:
	aTB = *(*int32)(unsafe.Add(a, uint32(cT)+1452))
	zt = base.B2i32(aTB&3 == 1)
	goto La
Lb:
	aTD = *(*int32)(unsafe.Add(a, uint32(cT)+1428))
	zu = base.B2i32(aTD&3 == 1)
	goto Lc
Ld:
	if zt != 0 {
		goto Lf
	}
	zv = cT
	aem = ns
Lg:
	if zu != 0 {
		goto Lh
	}
	aeo = nr
	L = zv
Li:
	nt = 0
	aTG = m.G0
	ck = aTG - 16
	m.G0 = ck
	zw = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if zw == nt {
		zx = nt
		goto e6
	}
	aep = 0
	aTH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+193)))
	if aTH&1 == aep {
		zx = aep
		goto e6
	}
	aTI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1305)))
	zx = aTI ^ 1
e6:
	aeq = 0
	eb = base.B2i32(zw != aeq)
	if zw == aeq {
		zy = nt
		goto e7
	}
	aTJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+194)))
	if aTJ&1 == 0 {
		zy = nt
		goto e7
	}
	aTK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1306)))
	zy = aTK ^ 1
e7:
	aer = 1
	zz = zx & aer
	zA = zy & aer
	aTL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1307)))
	if aTL != eb {
		goto bP
	}
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1308)))
	if aTM != zz {
		goto bP
	}
	aTN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1309)))
	if aTN != zA {
		goto bP
	}
	aTO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1310)))
	if aTO == eb {
		goto e8
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(ck))) = L
	aTP = 1
	*(*uint8)(unsafe.Add(a, uint32(ck)+8)) = uint8(aTP)
	m.StepsLeft = b - 1
	Fn6653(m, ck)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(L)+1314)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(L)+1313)) = uint8(zA)
	*(*uint8)(unsafe.Add(a, uint32(L)+1312)) = uint8(zz)
	*(*uint8)(unsafe.Add(a, uint32(L)+1311)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(L)+1310)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(L)+1309)) = uint8(zA)
	*(*uint8)(unsafe.Add(a, uint32(L)+1308)) = uint8(zz)
	*(*uint8)(unsafe.Add(a, uint32(L)+1307)) = uint8(eb)
	aTQ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aTR = *(*int32)(unsafe.Add(a, uint32(aTQ)))
	zB = 0
	*(*uint8)(unsafe.Add(a, uint32(ck)+14)) = uint8(zB)
	*(*uint16)(unsafe.Add(a, uint32(ck)+12)) = uint16(zB)
	m.StepsLeft = b - 1
	Fn3841(m, L, aTR+840, ck+12)
	a = m.M
	b = m.StepsLeft
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+2308))
	if g5 == zB {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(g5)+140)) = 0
	akp = 0
	*(*int64)(unsafe.Add(a, uint32(g5)+132)) = akp
	*(*int64)(unsafe.Add(a, uint32(g5)+124)) = akp
	aTS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1308)))
	aTT = aTS ^ 1
	*(*uint8)(unsafe.Add(a, uint32(g5)+162)) = uint8(aTT)
e8:
	m.G0 = ck + 16
	aTU = *(*int32)(unsafe.Add(a, uint32(ea)))
	zC = aTU
	zD = aeo
	zE = aem
	goto Le
Lf:
	ael = 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+1305)) = uint8(ael)
	aTE = *(*int32)(unsafe.Add(a, uint32(ea)))
	zv = aTE
	aem = ns + ael
	goto Lg
Lh:
	aen = 1
	*(*uint8)(unsafe.Add(a, uint32(zv)+1306)) = uint8(aen)
	aTF = *(*int32)(unsafe.Add(a, uint32(ea)))
	aeo = nr + aen
	L = aTF
	goto Li
h5:
	aeB = aew
	goto ia
h6:
	aeA = aez
	goto h7
h8:
	m.StepsLeft = b - 1
	aT4 = Fn977(m, zI, zK)
	a = m.M
	b = m.StepsLeft
	goto h9
ib:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = nu
	aeC = 8630348
	nx = g + 192
	aT9 = m.G0
	aeD = 16
	zM = aT9 - aeD
	m.G0 = zM
	*(*int32)(unsafe.Add(a, uint32(zM)+12)) = nx
	aUa = m.G0
	aC = aUa - 1072
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+1052)) = nx
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = nx
	*(*int32)(unsafe.Add(a, uint32(aC)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(aC)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aC)+1060)) = 0
	zN = aC + aeD
	*(*int32)(unsafe.Add(a, uint32(aC)+1064)) = zN
	m.StepsLeft = b - 1
	aUb = Fn10906(m, aC+1056, aeC, nx)
	a = m.M
	b = m.StepsLeft
	aeE = 1023
	zO = *(*int32)(unsafe.Add(a, uint32(aC)+1060))
	if uint32(aeE) <= uint32(zO) {
		goto Lj
	}
	aeF = zO
Lk:
	aUc = 0
	*(*uint8)(unsafe.Add(a, uint32(aeF+zN))) = uint8(aUc)
	zP = *(*int32)(unsafe.Add(a, _consts[63]))
	if zO <= 1023 {
		goto Ll
	}
	aUe = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	aUf = Fn1052(m, zP, aeC, aUe)
	a = m.M
	b = m.StepsLeft
Lm:
	m.StepsLeft = b - 1
	aUg = Fn965(m, zP)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + 1072
	m.G0 = zM + 16
	goto ic
Lj:
	aeF = aeE
	goto Lk
Ll:
	m.StepsLeft = b - 1
	aUd = Fn977(m, zN, zP)
	a = m.M
	b = m.StepsLeft
	goto Lm
id:
	aUj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aUj+40))) = aeG
	goto ie
ig:
	akw = akt
	goto ih
ii:
	akx = int64(-9223372036854775807 - 1)
	goto ij
ik:
	AQ = akw
	goto il
im:
	aUm = m.G1
	*(*int32)(unsafe.Add(a, uint32(aUm+40))) = aeH
	goto in
io:
	aUp = m.G1
	*(*int32)(unsafe.Add(a, uint32(aUp+40))) = aeI
	goto ip
iq:
	akH = akE
	goto ir
is:
	akI = int64(-9223372036854775807 - 1)
	goto it
iu:
	AR = akH
	goto iv
ci:
	if base.B2i32(base.F64_gt(base.F64_mul(base.F64_div(base.F64_convert_i64_s(g8), float64(1e+09)), float64(1000)), float64(1)) == 0)&base.B2i32(g8 != 9223372036854775807)|base.B2i32(g8 == int64(-9223372036854775807-1)) != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = aS
	aUt = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUt)
	aeL = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	if aeL == 0 {
		goto e9
	}
	m.StepsLeft = b - 1
	m.T0[aeL].(func(*base.Module, int32, int32))(m, 28, g+760)
	a = m.M
	b = m.StepsLeft
	aUu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 <= uint32(aUu) {
		goto n
	}
e9:
	*(*int64)(unsafe.Add(a, uint32(g)+760)) = g8
	aUv = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUv)
	aeM = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	if aeM != 0 {
		goto Ln
	}
	zQ = 0
Lo:
	aUy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	aeN = *(*int32)(unsafe.Add(a, uint32(f)+148))
	aUz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aUA = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUA)
	aeO = aUz << 20
	if uint32(aeO) < uint32(aeN) {
		goto Lp
	}
	aeP = aeN
Lq:
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = aeP << (uint(aUy) % 32)
	if zQ != 0 {
		goto Lr
	}
Ls:
	if abF != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = y4
	aUC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUC)
	aeQ = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	if aeQ == 0 {
		goto bQ
	}
	aeR = g + 760
	m.StepsLeft = b - 1
	m.T0[aeQ].(func(*base.Module, int32, int32))(m, 31, aeR)
	a = m.M
	b = m.StepsLeft
	aUD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 <= uint32(aUD) {
		goto n
	}
	aeS = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = base.I32_trunc_sat_f64_u(base.F64_mul(hd, float64(100)))
	aUE = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(aUE)
	if aeS == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	m.T0[aeS].(func(*base.Module, int32, int32))(m, 32, aeR)
	a = m.M
	b = m.StepsLeft
	aUF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 <= uint32(aUF) {
		goto n
	}
bQ:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aeT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[46])))
	if aeT != 0 {
		goto Lt
	}
	ae0 = ed
Lu:
	*(*int32)(unsafe.Add(a, uint32(ae0)+2316)) = 0
	g9 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = g9
	N = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int64)(unsafe.Add(a, uint32(N)+2600)) = g9
	a0E = *(*int64)(unsafe.Add(a, uint32(N)+2592))
	*(*int64)(unsafe.Add(a, uint32(N)+2592)) = g9
	a0F = *(*int64)(unsafe.Add(a, uint32(N)+2584))
	*(*int64)(unsafe.Add(a, uint32(N)+2584)) = g9
	AS = *(*int64)(unsafe.Add(a, uint32(N)+2576))
	*(*int64)(unsafe.Add(a, uint32(N)+2576)) = g9
	nB = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aUT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nB)+3188)), base.Ui32(int32(1))))
	ae1 = *(*int32)(unsafe.Add(a, uint32(nB)+112))
	if ae1 != 0 {
		goto Lv
	}
Lw:
	ae5 = 1
	aUV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(nB)+3188)), base.Ui32(ae5)))
	aUW = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ae6 = N + 2576
	a0S = *(*int64)(unsafe.Add(a, uint32(ae6)))
	a0T = a0S - AS
	*(*uint32)(unsafe.Add(a, uint32(aUW)+2304)) = uint32(a0T)
	aUX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	if aUX != ae5 {
		goto aB
	}
	aUY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+177)))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aUZ = *(*int32)(unsafe.Add(a, uint32(g7)))
	aU0 = *(*int32)(unsafe.Add(a, uint32(aUZ)+64))
	if (aUY^1)&base.B2i32(aU0 != 0) != 0 {
		goto aB
	}
	a0U = *(*int64)(unsafe.Add(a, uint32(f)+184))
	if g8 < a0U {
		goto aB
	}
	aU1 = 25953036
	ae7 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ae7 + 1
	aU2 = base.I32_rem_s(ae7, int32(200))
	if aU2 != 0 {
		goto fa
	}
	ae8 = g7 + 144
	aU3 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+2453)))
	if aU3 == 1 {
		goto Lx
	}
Ly:
	ae9 = *(*int32)(unsafe.Add(a, uint32(ae8)))
	aU4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae9)+uint32(_consts[49]))))
	if aU4 == 1 {
		goto Lz
	}
LA:
	aU5 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+2455)))
	if aU5 != 1 {
		goto fa
	}
	aU6 = *(*int32)(unsafe.Add(a, uint32(g7)+152))
	m.StepsLeft = b - 1
	Fn3435(m, aU6)
	a = m.M
	b = m.StepsLeft
fa:
	*(*int64)(unsafe.Add(a, uint32(g)+780)) = 0
	nE = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+772)) = uint8(nE)
	*(*int32)(unsafe.Add(a, uint32(g)+768)) = nE
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(nE)
	aU7 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(g)+788)) = aU7
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = 25397120
	m.StepsLeft = b - 1
	cm = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = cm
	if cm == nE {
		goto LB
	}
	zR = 0
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(zR)
	*(*uint8)(unsafe.Add(a, uint32(cm)+63)) = uint8(zR)
	*(*int64)(unsafe.Add(a, uint32(g)+780)) = 34359738432
	afc = 8573345
	if base.B2i32(uint32(cm - -64) <= uint32(afc))|base.B2i32(uint32(afc) < uint32(cm)) == zR {
		goto LC
	}
	akJ = 4198277834460784973
LD:
	aVb = 0
	*(*uint8)(unsafe.Add(a, uint32(cm)+8)) = uint8(aVb)
	*(*int64)(unsafe.Add(a, uint32(cm))) = akJ
	akK = *(*int64)(unsafe.Add(a, uint32(f)+216))
	afd = *(*int32)(unsafe.Add(a, uint32(f)+144))
	akL = *(*int64)(unsafe.Add(a, uint32(afd)+1224))
	aVc = *(*int32)(unsafe.Add(a, uint32(afd)))
	switch aS {
	case 0:
		afe = 8558707
		goto fb
	case 1:
		goto LE
	case 2:
		goto LF
	case 3:
		goto LG
	case 4:
		goto LH
	case 5:
		goto LI
	case 6:
		goto LJ
	case 7:
		goto LK
	case 8:
		goto LL
	case 9:
		goto LM
	case 10:
		goto LN
	case 11:
		goto LO
	case 12:
		goto LP
	case 13:
		goto LQ
	case 14:
		goto LR
	case 15:
		goto LS
	case 16:
		goto LT
	case 17:
		goto LU
	case 18:
		goto LV
	case 19:
		goto LW
	case 20:
		goto LX
	case 21:
		goto LY
	case 22:
		goto LZ
	case 23:
		goto L0
	case 24:
		goto L1
	case 25:
		goto L2
	case 26:
		goto L3
	case 27:
		goto L4
	case 28:
		goto L5
	case 29:
		goto L6
	case 30:
		goto L7
	case 31:
		goto L8
	case 32:
		goto L9
	case 33:
		goto Ma
	case 34:
		goto Mb
	case 35:
		goto Mc
	case 36:
		goto Md
	case 37:
		goto Me
	case 38:
		goto Mf
	case 39:
		goto Mg
	case 40:
		goto Mh
	case 41:
		goto Mi
	case 42:
		goto Mj
	case 43:
		goto Mk
	case 44:
		goto Ml
	case 45:
		goto Mm
	case 46:
		goto Mn
	case 47:
		goto Mo
	case 48:
		goto Mp
	case 49:
		goto Mq
	case 50:
		goto Mr
	case 51:
		goto Ms
	case 52:
		goto Mt
	case 53:
		goto Mu
	case 54:
		goto Mv
	case 55:
		goto Mw
	case 56:
		goto Mx
	case 57:
		goto My
	default:
	case 90:
		goto Mz
	case 91:
		goto MA
	case 92:
		goto MB
	case 93:
		goto MC
	case 94:
		goto MD
	case 95:
		goto ME
	case 96:
		goto MF
	case 97:
		goto MG
	case 98:
		goto MH
	case 99:
		goto MI
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8592603
	base.Wasm_trap_unreachable()
	for {
	}
Ln:
	m.StepsLeft = b - 1
	m.T0[aeM].(func(*base.Module, int32, int32))(m, 29, g+760)
	a = m.M
	b = m.StepsLeft
	aUw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 2 < uint32(aUw) {
		goto n
	}
	aUx = *(*int32)(unsafe.Add(a, uint32(ec)+80))
	zQ = aUx
	goto Lo
Lp:
	aeP = aeO
	goto Lq
Lr:
	m.StepsLeft = b - 1
	m.T0[zQ].(func(*base.Module, int32, int32))(m, 30, g+760)
	a = m.M
	b = m.StepsLeft
	aUB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 <= uint32(aUB) {
		goto n
	}
	goto Ls
Lt:
	g6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[47])))
	aeU = aeT << 3
	aeV = 8
	aeW = aeU - aeV
	if aeW&aeV == 0 {
		goto MJ
	}
	aeX = g6
MK:
	if aeW != 0 {
		goto ML
	}
MM:
	aUS = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ae0 = aUS
	goto Lu
MJ:
	aUG = *(*int32)(unsafe.Add(a, uint32(ed)))
	aUH = *(*int32)(unsafe.Add(a, uint32(aUG)+68))
	aUI = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	aUJ = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.StepsLeft = b - 1
	m.T0[aUJ].(func(*base.Module, int32, int32, int32, int32))(m, aUH, 1, aS, aUI)
	a = m.M
	b = m.StepsLeft
	aeX = g6 + 8
	goto MK
ML:
	ee = aeX
MN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUK = *(*int32)(unsafe.Add(a, uint32(ed)))
	aUL = *(*int32)(unsafe.Add(a, uint32(aUK)+68))
	aeY = 1
	aUM = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	aUN = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.StepsLeft = b - 1
	m.T0[aUN].(func(*base.Module, int32, int32, int32, int32))(m, aUL, aeY, aS, aUM)
	a = m.M
	b = m.StepsLeft
	aUO = *(*int32)(unsafe.Add(a, uint32(ed)))
	aUP = *(*int32)(unsafe.Add(a, uint32(aUO)+68))
	aUQ = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	aUR = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	m.StepsLeft = b - 1
	m.T0[aUR].(func(*base.Module, int32, int32, int32, int32))(m, aUP, aeY, aS, aUQ)
	a = m.M
	b = m.StepsLeft
	aeZ = ee + 16
	if aeZ != g6+aeU {
		ee = aeZ
		goto MN
	}
	goto MM
Lv:
	aUU = *(*int32)(unsafe.Add(a, uint32(nB)+108))
	ae2 = ae1 << 2
	nC = aUU
MO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0G = *(*int64)(unsafe.Add(a, uint32(N)+2576))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	a0H = *(*int64)(unsafe.Add(a, uint32(nD)+1368))
	*(*int64)(unsafe.Add(a, uint32(N)+2576)) = a0G + a0H
	a0I = *(*int64)(unsafe.Add(a, uint32(N)+2584))
	a0J = *(*int64)(unsafe.Add(a, uint32(nD)+1376))
	*(*int64)(unsafe.Add(a, uint32(N)+2584)) = a0I + a0J
	a0K = *(*int64)(unsafe.Add(a, uint32(N)+2592))
	a0L = *(*int64)(unsafe.Add(a, uint32(nD)+1384))
	*(*int64)(unsafe.Add(a, uint32(N)+2592)) = a0K + a0L
	a0M = *(*int64)(unsafe.Add(a, uint32(N)+2600))
	a0N = *(*int64)(unsafe.Add(a, uint32(nD)+1392))
	*(*int64)(unsafe.Add(a, uint32(N)+2600)) = a0M + a0N
	cl = *(*int32)(unsafe.Add(a, uint32(nC)))
	a0O = *(*int64)(unsafe.Add(a, uint32(cl)+1392))
	*(*int64)(unsafe.Add(a, uint32(cl)+1360)) = a0O
	a0P = *(*int64)(unsafe.Add(a, uint32(cl)+1384))
	*(*int64)(unsafe.Add(a, uint32(cl)+1352)) = a0P
	a0Q = *(*int64)(unsafe.Add(a, uint32(cl)+1376))
	*(*int64)(unsafe.Add(a, uint32(cl)+1344)) = a0Q
	a0R = *(*int64)(unsafe.Add(a, uint32(cl)+1368))
	*(*int64)(unsafe.Add(a, uint32(cl)+1336)) = a0R
	ae3 = 4
	ae4 = ae2 - ae3
	if ae4 != 0 {
		ae2 = ae4
		nC = nC + ae3
		goto MO
	}
	goto Lw
aB:
	aVq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+195)))
	if aVq != 1 {
		goto fc
	}
	a0W = *(*int64)(unsafe.Add(a, uint32(ae6)))
	if uint64(a0W) <= uint64(AS) {
		goto fc
	}
	a0X = *(*int64)(unsafe.Add(a, uint32(N)+2576))
	a0Y = *(*int64)(unsafe.Add(a, uint32(N)+2584))
	a0Z = *(*int64)(unsafe.Add(a, uint32(N)+2592))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = a0Z - a0E
	zU = 16
	*(*int64)(unsafe.Add(a, uint32(g+zU))) = a0Y - a0F
	*(*int32)(unsafe.Add(a, uint32(g))) = 42
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a0X - AS
	afl = 8630281
	aVr = m.G0
	zV = aVr - zU
	m.G0 = zV
	*(*int32)(unsafe.Add(a, uint32(zV)+12)) = g
	aVs = m.G0
	aD = aVs - 1072
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+1052)) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(aD)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aD)+1060)) = 0
	zW = aD + zU
	*(*int32)(unsafe.Add(a, uint32(aD)+1064)) = zW
	m.StepsLeft = b - 1
	aVt = Fn10906(m, aD+1056, afl, g)
	a = m.M
	b = m.StepsLeft
	afm = 1023
	zX = *(*int32)(unsafe.Add(a, uint32(aD)+1060))
	if uint32(afm) <= uint32(zX) {
		goto MP
	}
	afn = zX
MQ:
	aVu = 0
	*(*uint8)(unsafe.Add(a, uint32(afn+zW))) = uint8(aVu)
	zY = *(*int32)(unsafe.Add(a, _consts[63]))
	if zX <= 1023 {
		goto MR
	}
	aVw = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	m.StepsLeft = b - 1
	aVx = Fn1052(m, zY, afl, aVw)
	a = m.M
	b = m.StepsLeft
MS:
	m.StepsLeft = b - 1
	aVy = Fn965(m, zY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + 1072
	m.G0 = zV + 16
fc:
	aVz = *(*int32)(unsafe.Add(a, uint32(g)+376))
	aVA = *(*int32)(unsafe.Add(a, uint32(g)+380))
	*(*int32)(unsafe.Add(a, uint32(aVz)+136)) = aVA
	aVB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+388)))
	if aVB == 0 {
		nG = g
		goto R
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(g)+384))
	if zZ == 0 {
		nG = g
		goto R
	}
	aVC = 8
	aVD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zZ)+8))))
	aVE = aVD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(zZ)+8)), uint32(aVE))
	nG = g
	goto R
Lx:
	m.StepsLeft = b - 1
	Fn3727(m, ae8)
	a = m.M
	b = m.StepsLeft
	goto Ly
Lz:
	m.StepsLeft = b - 1
	Fn3690(m, ae9+4992)
	a = m.M
	b = m.StepsLeft
	goto LA
m:
	*(*int32)(unsafe.Add(a, uint32(g)+760)) = 25455760
	aVp = *(*int32)(unsafe.Add(a, uint32(g)+776))
	m.StepsLeft = b - 1
	Fn1062(m, aVp)
	a = m.M
	b = m.StepsLeft
	goto aB
LB:
	afa = g + 760
	aU8 = int32(*(*uint8)(unsafe.Add(a, uint32(afa)+4)))
	if aU8 == 0 {
		goto MT
	}
MU:
	afb = *(*int32)(unsafe.Add(a, uint32(g)+768))
	if afb == 0 {
		goto m
	}
	aVa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+772)))
	if aVa&1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn6684(m, afb)
	a = m.M
	b = m.StepsLeft
	goto m
MT:
	aU9 = 1
	*(*uint8)(unsafe.Add(a, uint32(afa)+4)) = uint8(aU9)
	goto MU
LC:
	a0V = *(*int64)(unsafe.Add(a, _consts[122]))
	akJ = a0V
	goto LD
c:
	aVd = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aVe = *(*int32)(unsafe.Add(a, uint32(aVd)+2304))
	aVf = *(*int32)(unsafe.Add(a, uint32(f)+724))
	aVg = *(*int32)(unsafe.Add(a, uint32(f)+148))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = 42
	aff = g + 760
	m.StepsLeft = b - 1
	Fn5445(m, aff, 8403416, g+176)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = aVc
	m.StepsLeft = b - 1
	Fn5445(m, aff, 8467525, g+160)
	a = m.M
	b = m.StepsLeft
	afg = 10
	akM = 9223372036854775807
	oC = akK - akL
	if uint64(akM) <= uint64(oC) {
		goto MV
	}
	akN = oC
MW:
	if 0 < oC {
		goto MX
	}
	akO = oC
MY:
	if uint64(akL) < uint64(akK) {
		goto MZ
	}
	oD = akO
M0:
	if oD == 9223372036854775807 {
		A1 = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fd
	}
	if oD == int64(-9223372036854775807-1) {
		A1 = math.Float64frombits(uint64(0xfff0000000000000))
		goto fd
	}
	A1 = base.F64_div(base.F64_convert_i64_s(oD), float64(1e+09))
fd:
	*(*float64)(unsafe.Add(a, uint32(g)+144)) = A1
	ef = g + 760
	m.StepsLeft = b - 1
	Fn5445(m, ef, 8498568, g+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = p
	m.StepsLeft = b - 1
	Fn5445(m, ef, 8451525, g+128)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(g)+112)) = base.F64_mul(hd, float64(100))
	m.StepsLeft = b - 1
	Fn5445(m, ef, 8627199, g+112)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = int32(uint32(aVf) >> (uint(afg) % 32))
	zS = 8403422
	m.StepsLeft = b - 1
	Fn5445(m, ef, zS, g+96)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = int32(uint32(aVg) >> (uint(afg) % 32))
	m.StepsLeft = b - 1
	Fn5445(m, ef, zS, g+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aVe
	m.StepsLeft = b - 1
	Fn5445(m, ef, zS, g - -64)
	a = m.M
	b = m.StepsLeft
	zT = 0
M1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AT = *(*int64)(unsafe.Add(a, uint32(zT+abE)))
	if AT == 9223372036854775807 {
		goto M2
	}
	if AT == int64(-9223372036854775807-1) {
		goto M3
	}
	ak3 = float64(1000)
	he = base.F64_mul(base.F64_mul(base.F64_div(base.F64_convert_i64_s(AT), float64(1e+09)), ak3), ak3)
	if base.F64_lt(he, float64(0.001)) != 0 {
		oG = he
		goto bR
	}
	if base.F64_ge(he, float64(1)) == 0 {
		goto M4
	}
	oG = he
bR:
	m.StepsLeft = b - 1
	a07 = Fn3469(m, oG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = base.I32_trunc_sat_f64_s(a07)
	m.StepsLeft = b - 1
	Fn5445(m, g+760, 8524931, g+32)
	a = m.M
	b = m.StepsLeft
M5:
	afh = zT + 8
	if afh != 168 {
		zT = afh
		goto M1
	}
	afi = 1
	aVh = *(*int32)(unsafe.Add(a, uint32(g)+760))
	aVi = *(*int32)(unsafe.Add(a, uint32(aVh)))
	m.StepsLeft = b - 1
	m.T0[aVi].(func(*base.Module, int32, int32, int32))(m, g+760, 8637599, afi)
	a = m.M
	b = m.StepsLeft
	aVj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	if aVj == afi {
		goto M6
	}
	*(*int64)(unsafe.Add(a, uint32(g)+780)) = 0
	nF = *(*int32)(unsafe.Add(a, uint32(g)+776))
	afk = 0
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = afk
	if nF == afk {
		goto m
	}
	aVl = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aVm = *(*int32)(unsafe.Add(a, uint32(aVl)+152))
	m.StepsLeft = b - 1
	aVn = Fn1018(m, nF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aVo = Fn985(m, nF, 1, aVn, aVm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nF)
	a = m.M
	b = m.StepsLeft
	goto m
fb:
	p = afe
	goto c
LE:
	afe = 8551017
	goto fb
MI:
	p = 8554448
	goto c
MH:
	p = 8573525
	goto c
MG:
	p = 8573890
	goto c
MF:
	p = 8574451
	goto c
ME:
	p = 8574536
	goto c
MD:
	p = 8574929
	goto c
MC:
	p = 8575021
	goto c
MB:
	p = 8576659
	goto c
MA:
	p = 8577080
	goto c
Mz:
	p = 8578319
	goto c
My:
	p = 8571456
	goto c
Mx:
	p = 8547444
	goto c
Mw:
	p = 8550595
	goto c
Mv:
	p = 8556769
	goto c
Mu:
	p = 8554054
	goto c
Mt:
	p = 8561813
	goto c
Ms:
	p = 8577090
	goto c
Mr:
	p = 8572254
	goto c
Mq:
	p = 8550688
	goto c
Mp:
	p = 8578329
	goto c
Mo:
	p = 8572094
	goto c
Mn:
	p = 8550714
	goto c
Mm:
	p = 8571628
	goto c
Ml:
	p = 8547434
	goto c
Mk:
	p = 8556755
	goto c
Mj:
	p = 8554073
	goto c
Mi:
	p = 8540642
	goto c
Mh:
	p = 8567414
	goto c
Mg:
	p = 8576669
	goto c
Mf:
	p = 8568598
	goto c
Me:
	p = 8571387
	goto c
Md:
	p = 8571263
	goto c
Mc:
	p = 8563541
	goto c
Mb:
	p = 8547418
	goto c
Ma:
	p = 8547401
	goto c
L9:
	p = 8546990
	goto c
L8:
	p = 8575031
	goto c
L7:
	p = 8551271
	goto c
L6:
	p = 8567152
	goto c
L5:
	p = 8551299
	goto c
L4:
	p = 8551434
	goto c
L3:
	p = 8560556
	goto c
L2:
	p = 8572075
	goto c
L1:
	p = 8572051
	goto c
L0:
	p = 8540498
	goto c
LZ:
	p = 8551476
	goto c
LY:
	p = 8551254
	goto c
LX:
	p = 8551382
	goto c
LW:
	p = 8551458
	goto c
LV:
	p = 8551494
	goto c
LU:
	p = 8551359
	goto c
LT:
	p = 8572006
	goto c
LS:
	p = 8571246
	goto c
LR:
	p = 8554846
	goto c
LQ:
	p = 8544895
	goto c
LP:
	p = 8551324
	goto c
LO:
	p = 8540580
	goto c
LN:
	p = 8540594
	goto c
LM:
	p = 8545171
	goto c
LL:
	p = 8569575
	goto c
LK:
	p = 8572085
	goto c
LJ:
	p = 8551023
	goto c
LI:
	p = 8571636
	goto c
LH:
	p = 8559442
	goto c
LG:
	p = 8569528
	goto c
LF:
	p = 8564671
	goto c
MV:
	akN = akM
	goto MW
MX:
	akO = int64(-9223372036854775807 - 1)
	goto MY
MZ:
	oD = akN
	goto M0
M4:
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = he
	m.StepsLeft = b - 1
	Fn5445(m, g+760, 8498576, g+48)
	a = m.M
	b = m.StepsLeft
	goto M5
M2:
	oG = math.Float64frombits(uint64(0x7ff0000000000000))
	goto bR
M3:
	oG = math.Float64frombits(uint64(0xfff0000000000000))
	goto bR
M6:
	afj = *(*int32)(unsafe.Add(a, uint32(g)+768))
	if afj == 0 {
		goto m
	}
	aVk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+772)))
	if aVk&1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn6684(m, afj)
	a = m.M
	b = m.StepsLeft
	goto m
MP:
	afn = afm
	goto MQ
MR:
	m.StepsLeft = b - 1
	aVv = Fn977(m, zW, zY)
	a = m.M
	b = m.StepsLeft
	goto MS
gu:
	afs = 0
	goto gv
gx:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto gy
gp:
	afw = 0
	goto gq
gs:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto gt
}
func Fn8681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var an, bQ, ao, i, ap, E, h, aO, F, j, G, aP, k, aQ, aR, aS int32
	var aT, aU, l, H, aV, n, I, aW, e, c, bR, bS, bT, aX, aY, aZ int32
	var a0, t, bU, q, bV, a1, a2, a3, J, aq, bW, K, L, a4, z, ar int32
	var a5, a6, bX, a7, bY, N, a8, a9, as, bZ, O, P, ba, at, u, bb int32
	var b0, bc, b1, bd, be, Q, au, b2, R, S, bf, av, v, aw, f, d int32
	var b3, b4, b5, bg, bh, bi, bj, w, b6, r, b7, bk, bl, bm, T, ax int32
	var b8, U, V, bn, A, ay, bo, bp, b9, bq, ca, W, br, bs, az, cb int32
	var X, Y, bt, aA, x, bu, cc, bv, cd, bw, bx, Z, aB, ce, aa, ab int32
	var by, aC, y, aD, g, aE, aF, cf, B, bz, cg, aG, ch, bA, o, ci int32
	var aH, bB, bC, ac, bD, cj, bE, C, bF, ad, ae, bG, D, p, bH, af int32
	var aI, aJ, ck, ag, ah, bI, cl, bJ, ai, bK, aK, cm, aj, ak, bL, al int32
	var bM, aL, cn, co, cp, aM, bN, cq, aN, bO, am, bP, cr, s int32
	_, _, _, _, _, _, _, _, _ = bW, bZ, b2, b8, cb, ce, cj, cm, cr
	an = 0
	bQ = m.G0
	ao = bQ - 320
	m.G0 = ao
	if an < l2 {
		goto s
	}
	if 0 <= l2 {
		s = an
		goto b
	}
	aE = an
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = aE + 2
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(l1+aE))))
	if cf != 0 {
		aE = aF
		goto t
	}
	if aF == 2 {
		goto u
	}
	B = (aF - 2) >> 1
v:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if bz != 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aG == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	if ch == 0 {
		goto h
	}
	if l3 != 0 {
		goto x
	}
	bA = 41
y:
	m.StepsLeft = a - 1
	o = Fn8740(m, ao, l0, aG, bA)
	b = m.M
	a = m.StepsLeft
	ci = *(*int32)(unsafe.Add(b, uint32(o)+180))
	if ci != 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(b, uint32(o)+156))
	bB = o + 4
	if base.B2i32(aH == 0)|base.B2i32(aH == bB) != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	bC = Fn8674(m, aH)
	b = m.M
	a = m.StepsLeft
	if bC == 25542640 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1062(m, bC)
	b = m.M
	a = m.StepsLeft
i:
	ac = *(*int32)(unsafe.Add(b, uint32(o)+164))
	bD = 0
	if base.B2i32(ac == 25542640)|base.B2i32(ac == bD)|base.B2i32(ac == o+192) == bD {
		goto A
	}
B:
	m.StepsLeft = a - 1
	cj = Fn8674(m, bB)
	b = m.M
	a = m.StepsLeft
h:
	bE = 0
	C = bE
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = 1
	ad = C + bF
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(l1+C<<(uint(bF)%32)))))
	if base.B2i32(ad == B)|base.B2i32(ae&64512 != 55296) != 0 {
		D = ad
		p = ae
		goto j
	}
	bG = int32(*(*uint16)(unsafe.Add(b, uint32(l1+ad<<1))))
	if bG&64512 != 56320 {
		D = ad
		p = ae
		goto j
	}
	D = C + 2
	p = ae<<10 + bG - 56613888
j:
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if bH == 0 {
		goto D
	}
	aL = bH
E:
	cn = *(*int32)(unsafe.Add(b, uint32(aL)))
	co = *(*int32)(unsafe.Add(b, uint32(cn)+8))
	m.StepsLeft = a - 1
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aL, p)
	b = m.M
	a = m.StepsLeft
	aM = cp
k:
	if aM != base.B2i32(l3 != bE) {
		s = C
		goto b
	}
	if D < B {
		C = D
		goto C
	}
	s = D
b:
	m.G0 = ao + 320
	m.StepsLeft = a
	return s
z:
	bN = o + 4
	m.StepsLeft = a - 1
	cq = Fn8742(m, o, l1, B, l3)
	b = m.M
	a = m.StepsLeft
	aN = *(*int32)(unsafe.Add(b, uint32(o)+156))
	if base.B2i32(aN == 0)|base.B2i32(aN == bN) != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bO = Fn8674(m, aN)
	b = m.M
	a = m.StepsLeft
	if bO == 25542640 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn1062(m, bO)
	b = m.M
	a = m.StepsLeft
l:
	am = *(*int32)(unsafe.Add(b, uint32(o)+164))
	bP = 0
	if base.B2i32(am == 25542640)|base.B2i32(am == bP)|base.B2i32(am == o+192) == bP {
		goto F
	}
G:
	m.StepsLeft = a - 1
	cr = Fn8674(m, bN)
	b = m.M
	a = m.StepsLeft
	s = cq
	goto b
u:
	s = 0
	goto b
s:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if i == 0 {
		B = l2
		goto v
	}
	ap = 1
	E = l2<<(uint(ap)%32) + l1
	h = *(*int32)(unsafe.Add(b, uint32(i)+848))
	aO = 4
	F = h - aO
	j = *(*int32)(unsafe.Add(b, uint32(i)+832))
	G = 2
	aP = F + j<<(uint(G)%32)
	k = *(*int32)(unsafe.Add(b, uint32(i)+844))
	aQ = F + k<<(uint(G)%32)
	aR = i + 776
	aS = i + 520
	aT = i + aO
	aU = i + 264
	l = *(*int32)(unsafe.Add(b, uint32(i)+828))
	H = (j + l) >> (uint(ap) % 32)
	aV = h + l<<(uint(G)%32)
	n = *(*int32)(unsafe.Add(b, uint32(i)+840))
	I = (k + n) >> (uint(ap) % 32)
	aW = h + n<<(uint(G)%32)
	if l3 == 0 {
		goto H
	}
	f = l1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if uint32(d) <= 255 {
		goto J
	}
	if uint32(d) <= 2047 {
		goto K
	}
	if uint32((d - -8192)&65535) <= 63487 {
		goto L
	}
	if 56319 < uint32(d) {
		goto m
	}
	ay = f + 2
	if ay == E {
		goto m
	}
	bo = int32(*(*uint16)(unsafe.Add(b, uint32(ay))))
	if 64511 < uint32((bo - -8192)&65535) {
		goto M
	}
m:
	bp = *(*int32)(unsafe.Add(b, uint32(aV)))
	b9 = base.B2i32(d < bp)
	if d < bp {
		goto N
	}
	bq = j
O:
	if b9|base.B2i32(j <= l) != 0 {
		aA = bq
		goto n
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aP)))
	if base.B2i32(l == H)|base.B2i32(ca <= d) != 0 {
		aA = j
		goto n
	}
	W = H
	br = j
	bs = l
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = *(*int32)(unsafe.Add(b, uint32(h+W<<2)))
	cb = base.B2i32(d < az)
	if d < az {
		goto Q
	}
	X = W
R:
	if d < az {
		goto S
	}
	Y = br
T:
	bt = (X + Y) >> 1
	if X != bt {
		W = bt
		br = Y
		bs = X
		goto P
	}
	aA = Y
n:
	if aA&1 != 0 {
		y = f
		goto c
	}
	g = f
a:
	s = (g - l1) >> 1
	goto b
H:
	e = l1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if uint32(c) <= 255 {
		goto V
	}
	if uint32(c) <= 2047 {
		goto W
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto X
	}
	if 56319 < uint32(c) {
		goto o
	}
	ar = e + 2
	if ar == E {
		goto o
	}
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(ar))))
	if 64511 < uint32((a5 - -8192)&65535) {
		goto Y
	}
o:
	a6 = *(*int32)(unsafe.Add(b, uint32(aV)))
	bX = base.B2i32(c < a6)
	if c < a6 {
		goto Z
	}
	a7 = j
aa:
	if bX|base.B2i32(j <= l) != 0 {
		at = a7
		goto p
	}
	bY = *(*int32)(unsafe.Add(b, uint32(aP)))
	if base.B2i32(l == H)|base.B2i32(bY <= c) != 0 {
		at = j
		goto p
	}
	N = H
	a8 = j
	a9 = l
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(h+N<<2)))
	bZ = base.B2i32(c < as)
	if c < as {
		goto ac
	}
	O = N
ad:
	if c < as {
		goto ae
	}
	P = a8
af:
	ba = (O + P) >> 1
	if O != ba {
		N = ba
		a8 = P
		a9 = O
		goto ab
	}
	at = P
p:
	if at&1 == 0 {
		v = e
		goto d
	}
	g = e
	goto a
d:
	aw = v + 2
	if uint32(aw) < uint32(E) {
		e = aw
		goto U
	}
	g = aw
	goto a
V:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(c+aT))))
	if bR == 0 {
		v = e
		goto d
	}
	g = e
	goto a
W:
	bS = *(*int32)(unsafe.Add(b, uint32(aU+c&63<<2)))
	if int32(uint32(bS)>>(uint(int32(uint32(c)>>6))%32))&1 == 0 {
		v = e
		goto d
	}
	g = e
	goto a
X:
	bT = *(*int32)(unsafe.Add(b, uint32(aS+int32(uint32(c)>>4)&252)))
	aX = int32(uint32(c) >> 12)
	aY = int32(uint32(bT)>>(uint(aX)%32)) & 65537
	if uint32(aY) <= 1 {
		goto ag
	}
	aZ = 2
	a0 = aR + aX<<(uint(aZ)%32)
	t = *(*int32)(unsafe.Add(b, uint32(a0)))
	bU = *(*int32)(unsafe.Add(b, uint32(h+t<<(uint(aZ)%32))))
	if c < bU {
		goto ah
	}
	q = *(*int32)(unsafe.Add(b, uint32(a0)+4))
	if q <= t {
		z = q
		goto e
	}
	bV = *(*int32)(unsafe.Add(b, uint32(F+q<<2)))
	if bV <= c {
		z = q
		goto e
	}
	a1 = (t + q) >> 1
	if a1 == t {
		z = q
		goto e
	}
	a2 = t
	a3 = q
	J = a1
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(h+J<<2)))
	bW = base.B2i32(c < aq)
	if c < aq {
		goto aj
	}
	K = J
ak:
	if c < aq {
		goto al
	}
	L = a3
am:
	a4 = (K + L) >> 1
	if K != a4 {
		a2 = K
		a3 = L
		J = a4
		goto ai
	}
	z = L
e:
	if z&1 == 0 {
		v = e
		goto d
	}
	g = e
	goto a
ag:
	if aY == 0 {
		v = e
		goto d
	}
	g = e
	goto a
ah:
	z = t
	goto e
aj:
	K = a2
	goto ak
al:
	L = J
	goto am
Y:
	u = c<<10 + a5 - 56613888
	bb = *(*int32)(unsafe.Add(b, uint32(aW)))
	b0 = base.B2i32(u < bb)
	if u < bb {
		goto an
	}
	bc = k
ao:
	if b0|base.B2i32(k <= n) != 0 {
		av = bc
		goto q
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if base.B2i32(I == n)|base.B2i32(b1 <= u) != 0 {
		av = k
		goto q
	}
	bd = k
	be = n
	Q = I
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(h+Q<<2)))
	b2 = base.B2i32(u < au)
	if u < au {
		goto aq
	}
	R = Q
ar:
	if u < au {
		goto as
	}
	S = bd
at:
	bf = (R + S) >> 1
	if R != bf {
		bd = S
		be = R
		Q = bf
		goto ap
	}
	av = S
q:
	if av&1 != 0 {
		g = e
		goto a
	}
	v = ar
	goto d
Z:
	a7 = l
	goto aa
ac:
	O = a9
	goto ad
ae:
	P = N
	goto af
an:
	bc = n
	goto ao
aq:
	R = be
	goto ar
as:
	S = Q
	goto at
au:
	g = aD
	goto a
c:
	aD = y + 2
	if uint32(aD) < uint32(E) {
		f = aD
		goto I
	}
	goto au
J:
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d+aT))))
	if b3 != 0 {
		y = f
		goto c
	}
	g = f
	goto a
K:
	b4 = *(*int32)(unsafe.Add(b, uint32(aU+d&63<<2)))
	if int32(uint32(b4)>>(uint(int32(uint32(d)>>6))%32))&1 != 0 {
		y = f
		goto c
	}
	g = f
	goto a
L:
	b5 = *(*int32)(unsafe.Add(b, uint32(aS+int32(uint32(d)>>4)&252)))
	bg = int32(uint32(d) >> 12)
	bh = int32(uint32(b5)>>(uint(bg)%32)) & 65537
	if uint32(bh) <= 1 {
		goto av
	}
	bi = 2
	bj = aR + bg<<(uint(bi)%32)
	w = *(*int32)(unsafe.Add(b, uint32(bj)))
	b6 = *(*int32)(unsafe.Add(b, uint32(h+w<<(uint(bi)%32))))
	if d < b6 {
		goto aw
	}
	r = *(*int32)(unsafe.Add(b, uint32(bj)+4))
	if r <= w {
		A = r
		goto f
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(F+r<<2)))
	if b7 <= d {
		A = r
		goto f
	}
	bk = (w + r) >> 1
	if bk == w {
		A = r
		goto f
	}
	bl = w
	bm = r
	T = bk
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = *(*int32)(unsafe.Add(b, uint32(h+T<<2)))
	b8 = base.B2i32(d < ax)
	if d < ax {
		goto ay
	}
	U = T
az:
	if d < ax {
		goto aA
	}
	V = bm
aB:
	bn = (U + V) >> 1
	if U != bn {
		bl = U
		bm = V
		T = bn
		goto ax
	}
	A = V
f:
	if A&1 != 0 {
		y = f
		goto c
	}
	g = f
	goto a
av:
	if bh != 0 {
		y = f
		goto c
	}
	g = f
	goto a
aw:
	A = w
	goto f
ay:
	U = bl
	goto az
aA:
	V = T
	goto aB
M:
	x = d<<10 + bo - 56613888
	bu = *(*int32)(unsafe.Add(b, uint32(aW)))
	cc = base.B2i32(x < bu)
	if x < bu {
		goto aC
	}
	bv = k
aD:
	if cc|base.B2i32(k <= n) != 0 {
		aC = bv
		goto r
	}
	cd = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if base.B2i32(I == n)|base.B2i32(cd <= x) != 0 {
		aC = k
		goto r
	}
	bw = k
	bx = n
	Z = I
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = *(*int32)(unsafe.Add(b, uint32(h+Z<<2)))
	ce = base.B2i32(x < aB)
	if x < aB {
		goto aF
	}
	aa = Z
aG:
	if x < aB {
		goto aH
	}
	ab = bw
aI:
	by = (aa + ab) >> 1
	if aa != by {
		bw = ab
		bx = aa
		Z = by
		goto aE
	}
	aC = ab
r:
	if aC&1 == 0 {
		g = f
		goto a
	}
	y = ay
	goto c
N:
	bq = l
	goto O
Q:
	X = bs
	goto R
S:
	Y = W
	goto T
aC:
	bv = n
	goto aD
aF:
	aa = bx
	goto aG
aH:
	ab = Z
	goto aI
w:
	m.StepsLeft = a - 1
	cg = Fn8742(m, bz, l1, B, l3)
	b = m.M
	a = m.StepsLeft
	s = cg
	goto b
x:
	bA = 42
	goto y
A:
	m.StepsLeft = a - 1
	Fn1062(m, ac)
	b = m.M
	a = m.StepsLeft
	goto B
D:
	af = l0
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(af)+48))
	if aI == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(b, uint32(aI)+28))
	if bM == 0 {
		af = aI + 4
		goto aJ
	}
	aL = bM
	goto E
aK:
	if 1114111 < p {
		aM = 0
		goto k
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(af)+8))
	ck = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if p < ck {
		al = 0
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(af)+16))
	ah = ag - 1
	bI = 2
	if base.B2i32(ag == bI)|base.B2i32(ag < bI) != 0 {
		al = ah
		goto g
	}
	cl = *(*int32)(unsafe.Add(b, uint32(aJ+ag<<2-8)))
	if cl <= p {
		al = ah
		goto g
	}
	bJ = 0
	ai = int32(uint32(ah) >> 1)
	bK = ah
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(aJ+ai<<2)))
	cm = base.B2i32(p < aK)
	if p < aK {
		goto aM
	}
	aj = ai
aN:
	if p < aK {
		goto aO
	}
	ak = bK
aP:
	bL = int32(uint32(aj+ak) >> 1)
	if aj != bL {
		bJ = aj
		ai = bL
		bK = ak
		goto aL
	}
	al = ak
g:
	aM = al & 1
	goto k
aM:
	aj = bJ
	goto aN
aO:
	ak = ai
	goto aP
F:
	m.StepsLeft = a - 1
	Fn1062(m, am)
	b = m.M
	a = m.StepsLeft
	goto G
}
func Fn8705(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dt, du, dv, h, aI, dw, bp, dx, dy, aJ, bq, dz, q, dA, aK, br int32
	var bs, Z, bt, dB, dC, b, aa, aL, ab, bu, p, dD, J, bv, dE, bw int32
	var ac, bx, aM, dF, ad, ae, by, K, r, af, L, aN, dG, dH, s, dI int32
	var bz, bA, bB, ag, aO, dJ, ah, ai, bC, B, bD, dK, aP, C, dL, t int32
	var dM, bE, bF, bG, aj, aQ, dN, ak, al, bH, N, dO, am, aR, O, aS int32
	var bI, bJ, dP, an, bK, bL, bM, bN, bO, bP, bQ, dQ, dR, bR, bS, ao int32
	var ap, bT, bU, aT, aU, bV, aV, aW, D, P, Q, bW, u, i, bX, aq int32
	var j, bY, dS, R, E, aX, ar, bZ, dT, b0, aY, v, b1, dU, b2, b3 int32
	var dV, b4, dW, b5, dX, b6, aZ, as, b7, dY, b8, b9, a0, S, dZ, ca int32
	var d0, cb, d1, cc, d2, cd, a1, at, ce, au, a2, T, d3, cf, d4, cg int32
	var d5, ch, d6, ci, F, cj, ck, w, cl, d7, cm, cn, d8, co, d9, cp int32
	var ea, a3, cq, av, cr, eb, cs, ct, a4, a5, ec, cu, ed, a6, a7, a8 int32
	var cv, cw, cx, cy, cz, o, a9, aw, U, ba, x, cA, k, cB, ee, cC int32
	var cD, ax, bb, cE, bc, V, G, l, cF, ay, n, cG, ef, W, H, bd int32
	var az, cH, eg, cI, be, y, cJ, eh, cK, cL, ei, cM, ej, cN, ek, cO int32
	var bf, aA, cP, el, cQ, cR, bg, X, em, cS, en, cT, eo, cU, ep, cV int32
	var bh, aB, cW, aC, bi, Y, eq, cX, er, cY, es, cZ, et, c0, I, c1 int32
	var c2, z, c3, eu, c4, c5, ev, c6, ew, c7, ex, bj, c8, aD, c9, ey int32
	var da, db, ez, dc, aE, aF, dd, de, bk, eA, df, eB, dg, dh, eC, bl int32
	var aG, di, eD, aH, dj, eE, dk, eF, dl, eG, dm, eH, d, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, e, f, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, g int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var bm, A, gg, dn, do, dp, bn, dq, gh, dr, gi, gj, bo, ds, gk int32
	_, _, _, _ = dB, dF, dJ, dN
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dt|du != 0 {
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dv&1 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn8699(m, l0)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if aI == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dw == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	bp = Fn1061(m, 320)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	q = Fn8740(m, bp, h, aI, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	dA = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if dA != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+156))
	br = q + 4
	if base.B2i32(aK == 0)|base.B2i32(aK == br) != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	bs = Fn8674(m, aK)
	a = m.M
	c = m.StepsLeft
	if bs == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, bs)
	a = m.M
	c = m.StepsLeft
i:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+164))
	bt = 0
	if base.B2i32(Z == 25542640)|base.B2i32(Z == bt)|base.B2i32(Z == q+192) == bt {
		goto n
	}
o:
	m.StepsLeft = c - 1
	dB = Fn8674(m, br)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
p:
	m.StepsLeft = c - 1
	b = Fn1061(m, 856)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bm != 0 {
		goto r
	}
s:
	A = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if A != 0 {
		goto t
	}
u:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(gk)
c:
	m.StepsLeft = c
	return l0
h:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dC != 0 {
		goto c
	}
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dx != 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aJ != 0 {
		goto v
	}
w:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bq == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn8929(m, bq)
	a = m.M
	c = m.StepsLeft
j:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dz)
	m.StepsLeft = c
	return l0
v:
	if aJ != 25542640 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 0
	goto w
x:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto y
n:
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
	goto o
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 25808344
	bu = b + 4
	base.MemoryFill(m, bu, aL, int32(256))
	p = b + 264
	base.MemoryFill(m, p, aL, int32(512))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 2048 < dD {
		K = aL
		goto f
	}
	J = ab - 1
	bv = 2
	if base.B2i32(ab == bv)|base.B2i32(ab < bv) != 0 {
		K = J
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aa+J<<2-4)))
	if dE < 2049 {
		K = J
		goto f
	}
	bw = J
	ac = int32(uint32(J) >> 1)
	bx = 0
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aa+ac<<2)))
	dF = base.B2i32(2048 < aM)
	if 2048 < aM {
		goto A
	}
	ad = ac
B:
	if 2048 < aM {
		goto C
	}
	ae = bw
D:
	by = (ad + ae) >> 1
	if ad != by {
		bw = ae
		ac = by
		bx = ad
		goto z
	}
	K = ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = K
	r = K
	af = 1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = af << 12
	aN = *(*int32)(unsafe.Add(a, uint32(b)+848))
	dG = *(*int32)(unsafe.Add(a, uint32(aN+r<<2)))
	if L < dG {
		B = r
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+852))
	s = dH - 1
	if s <= r {
		B = s
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aN+s<<2-4)))
	if dI <= L {
		B = s
		goto d
	}
	bz = (s + r) >> 1
	if bz == r {
		B = s
		goto d
	}
	bA = s
	bB = r
	ag = bz
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN+ag<<2)))
	dJ = base.B2i32(L < aO)
	if L < aO {
		goto G
	}
	ah = ag
H:
	if L < aO {
		goto I
	}
	ai = bA
J:
	bC = (ah + ai) >> 1
	if ah != bC {
		bA = ai
		bB = ah
		ag = bC
		goto F
	}
	B = ai
d:
	*(*int32)(unsafe.Add(a, uint32(b+776+af<<2))) = B
	bD = af + 1
	if bD != 17 {
		r = B
		af = bD
		goto E
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+852))
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = dK - 1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+848))
	C = *(*int32)(unsafe.Add(a, uint32(b)+836))
	dL = *(*int32)(unsafe.Add(a, uint32(aP+C<<2)))
	if 65533 < dL {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if t <= C {
		N = t
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aP+t<<2-4)))
	if dM < 65534 {
		N = t
		goto e
	}
	bE = (t + C) >> 1
	if bE == C {
		N = t
		goto e
	}
	bF = t
	bG = C
	aj = bE
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+aj<<2)))
	dN = base.B2i32(65533 < aQ)
	if 65533 < aQ {
		goto M
	}
	ak = aj
N:
	if 65533 < aQ {
		goto O
	}
	al = bF
P:
	bH = (ak + al) >> 1
	if ak != bH {
		bF = al
		bG = ak
		aj = bH
		goto L
	}
	N = al
e:
	dO = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(dO)
	am = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+848))
	O = *(*int32)(unsafe.Add(a, uint32(aR+am<<2)))
	aS = am + 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if bI <= aS {
		goto R
	}
	bJ = 2
	dP = *(*int32)(unsafe.Add(a, uint32(aR+aS<<(uint(bJ)%32))))
	an = dP
	bK = am + bJ
S:
	if 255 < O {
		bR = aR
		bS = bI
		goto T
	}
	bL = O + 1
	if bL < an {
		goto U
	}
	bM = bL
V:
	bN = O ^ -1 + bM
	bO = 255 - O
	if uint32(bN) < uint32(bO) {
		goto W
	}
	bP = bO
X:
	bQ = bP + 1
	if bQ != 0 {
		goto Y
	}
Z:
	if an < 257 {
		am = bK
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+852))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+848))
	bR = dR
	bS = dQ
T:
	ao = bR
	ap = 0
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bS <= ap+1 {
		goto ab
	}
	bT = ap + 2
	bU = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if bU <= 128 {
		ao = ao + 8
		ap = bT
		goto aa
	}
	aT = bT
	aU = bU
ac:
	bV = 128
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aV <= bV {
		goto ad
	}
	aW = aV
ae:
	if aV <= 2047 {
		goto af
	}
	a8 = aW
	cv = aT
	cw = aU
ag:
	if 65535 < uint32(a8) {
		goto k
	}
	cx = a8
	cy = cv
	cz = cw
ah:
	o = b + 520
	a9 = cx
	aw = cy
	U = 2048
	ba = cz
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if U < a9 {
		goto aj
	}
	x = U
ak:
	cA = 65536
	if cA <= ba {
		goto al
	}
	k = ba
am:
	if k <= x {
		aE = U
		aF = k
		goto g
	}
	if x&63 != 0 {
		goto an
	}
	ax = x
	bb = U
ao:
	if k <= ax {
		aE = bb
		aF = k
		goto g
	}
	cE = k & -64
	if ax < cE {
		goto ap
	}
aq:
	if k&63 == 0 {
		aE = bb
		aF = k
		goto g
	}
	db = o + int32(uint32(k)>>4)&252
	ez = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = int32(int64(ez) | int64(int32(65537)<<(uint(int32(uint32(k)>>12))%32)))
	dc = cE - -64
	aE = dc
	aF = dc
g:
	if aF == 65536 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+848))
	de = *(*int32)(unsafe.Add(a, uint32(dd+aw<<2)))
	bk = aw + 1
	eA = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if eA <= bk {
		goto ar
	}
	df = 2
	eB = *(*int32)(unsafe.Add(a, uint32(dd+bk<<(uint(df)%32))))
	dg = eB
	dh = aw + df
as:
	if de < 65536 {
		a9 = de
		aw = dh
		U = aE
		ba = dg
		goto ai
	}
k:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+260)))
	if eC != 0 {
		goto at
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+648))
	g = -536879105
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fJ & g
	fK = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fK & g
	fL = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fL & g
	fM = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fM & g
	fN = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fN & g
	fO = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fO & g
	fP = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fP & g
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fQ & g
	fR = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fR & g
	fS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fS & g
	fT = *(*int32)(unsafe.Add(a, uint32(b)+688))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fT & g
	fU = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fU & g
	fV = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fV & g
	fW = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fW & g
	fX = *(*int32)(unsafe.Add(a, uint32(b)+704))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fX & g
	fY = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fY & g
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fZ & g
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = f0 & g
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = f1 & g
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = f2 & g
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = f3 & g
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = f4 & g
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = f5 & g
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = f6 & g
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = f7 & g
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = f8 & g
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = f9 & g
	ga = *(*int32)(unsafe.Add(a, uint32(b)+756))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ga & g
	gb = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = gb & g
	gc = *(*int32)(unsafe.Add(a, uint32(b)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = gc & g
	gd = *(*int32)(unsafe.Add(a, uint32(b)+768))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = gd & g
	ge = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = ge & g
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = c
	return l0
A:
	ad = bx
	goto B
C:
	ae = ac
	goto D
G:
	ah = bB
	goto H
I:
	ai = ag
	goto J
K:
	N = C
	goto e
M:
	ak = bG
	goto N
O:
	al = aj
	goto P
R:
	an = 1114112
	bK = aS
	goto S
U:
	bM = an
	goto V
W:
	bP = bN
	goto X
Y:
	base.MemoryFill(m, O+bu, int32(1), bQ)
	goto Z
ab:
	aT = ap + 1
	aU = 1114112
	goto ac
ad:
	aW = bV
	goto ae
af:
	D = aW
	P = aT
	Q = aU
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = 2048
	if bW <= Q {
		goto aw
	}
	u = Q
ax:
	i = D & 63
	bX = 1
	aq = D >> 6
	j = bX << (uint(aq) % 32)
	if u == D+bX {
		goto ay
	}
	R = u & 63
	E = u >> 6
	if E == aq {
		goto az
	}
	if i != 0 {
		goto aA
	}
	a1 = aq
aB:
	if a1 < E {
		goto aC
	}
aD:
	if R == 0 {
		goto a
	}
	if E == 32 {
		goto aE
	}
	F = int32(1) << (uint(E) % 32)
aF:
	cj = u & 3
	ck = 0
	if 4 <= uint32(R) {
		goto aG
	}
	cq = ck
aH:
	av = p + cq<<2
	cr = cj
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eb | F
	cs = cr - 1
	if cs != 0 {
		av = av + 4
		cr = cs
		goto aI
	}
a:
	if 2048 < Q {
		goto aJ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+848))
	a4 = *(*int32)(unsafe.Add(a, uint32(ct+P<<2)))
	a5 = P + 1
	ec = *(*int32)(unsafe.Add(a, uint32(b)+852))
	if ec <= a5 {
		goto aK
	}
	cu = 2
	ed = *(*int32)(unsafe.Add(a, uint32(ct+a5<<(uint(cu)%32))))
	a6 = ed
	a7 = P + cu
aL:
	if a4 < 2048 {
		D = a4
		P = a7
		Q = a6
		goto av
	}
	a8 = a4
	cv = a7
	cw = a6
	goto ag
aw:
	u = bW
	goto ax
ay:
	bY = p + i<<2
	dS = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(dS) | int64(j))
	goto a
az:
	if uint32(R) <= uint32(i) {
		goto a
	}
	aX = (u - D) & 3
	if aX != 0 {
		goto aM
	}
	aY = i
aN:
	if 4294967292 < uint32(i-R) {
		goto a
	}
	v = p + aY<<2
	b1 = R - aY
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(dU) | int64(j))
	b2 = 4
	b3 = v + b2
	dV = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = int32(int64(dV) | int64(j))
	b4 = v + 8
	dW = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = int32(int64(dW) | int64(j))
	b5 = v + 12
	dX = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = int32(int64(dX) | int64(j))
	b6 = b1 - b2
	if b6 != 0 {
		v = v + 16
		b1 = b6
		goto aO
	}
	goto a
aM:
	ar = p + i<<2
	bZ = aX
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(int64(dT) | int64(j))
	b0 = bZ - 1
	if b0 != 0 {
		ar = ar + 4
		bZ = b0
		goto aP
	}
	aY = i + aX
	goto aN
aA:
	aZ = (0 - D) & 3
	if aZ != 0 {
		goto aQ
	}
	b9 = i
aR:
	if 3 <= uint32(i^63) {
		goto aS
	}
aT:
	a1 = aq + 1
	goto aB
aQ:
	as = p + i<<2
	b7 = aZ
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = int32(int64(dY) | int64(j))
	b8 = b7 - 1
	if b8 != 0 {
		as = as + 4
		b7 = b8
		goto aU
	}
	b9 = i + aZ
	goto aR
aS:
	a0 = b9 << 2
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = p + a0
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(dZ) | int64(j))
	ca = S + 4
	d0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = int32(int64(d0) | int64(j))
	cb = S + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = int32(int64(d1) | int64(j))
	cc = S + 12
	d2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = int32(int64(d2) | int64(j))
	cd = a0 + 16
	if cd != 256 {
		a0 = cd
		goto aV
	}
	goto aT
aC:
	at = -1
	if 32 <= E {
		goto aW
	}
	ce = int32(int64(at<<(uint(E)%32)) ^ int64(at))
aX:
	au = at << (uint(a1) % 32) & ce
	a2 = 0
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = p + a2
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d3 | au
	cf = T + 4
	d4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = d4 | au
	cg = T + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = d5 | au
	ch = T + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = d6 | au
	ci = a2 + 16
	if ci != 256 {
		a2 = ci
		goto aY
	}
	goto aD
aW:
	ce = at
	goto aX
aE:
	F = -2147483648
	goto aF
aG:
	w = p
	cl = ck
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d7 | F
	cm = 4
	cn = w + cm
	d8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = d8 | F
	co = w + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = d9 | F
	cp = w + 12
	ea = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ea | F
	a3 = cl + cm
	if u&60 != a3 {
		w = w + 16
		cl = a3
		goto aZ
	}
	if cj == 0 {
		goto a
	}
	cq = a3
	goto aH
aJ:
	cx = 2048
	cy = P
	cz = Q
	goto ah
aK:
	a6 = 1114112
	a7 = a5
	goto aL
aj:
	x = a9
	goto ak
al:
	k = cA
	goto am
an:
	cB = o + int32(uint32(x)>>4)&252
	ee = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = int32(int64(ee) | int64(int32(65537)<<(uint(int32(uint32(x)>>12))%32)))
	cC = -64
	cD = x&cC - cC
	ax = cD
	bb = cD
	goto ao
ap:
	bc = 6
	V = int32(uint32(ax) >> (uint(bc) % 32))
	G = int32(uint32(k) >> (uint(bc) % 32))
	l = V & 63
	cF = 1
	ay = V >> (uint(bc) % 32)
	n = cF << (uint(ay) % 32)
	if G == V+cF {
		goto a0
	}
	W = G & 63
	H = G >> 6
	if H == ay {
		goto a1
	}
	if l != 0 {
		goto a2
	}
	bh = ay
a3:
	if bh < H {
		goto a4
	}
a5:
	if W == 0 {
		goto b
	}
	if H == 32 {
		goto a6
	}
	I = int32(1) << (uint(H) % 32)
a7:
	c1 = G & 3
	c2 = 0
	if 4 <= uint32(W) {
		goto a8
	}
	c8 = c2
a9:
	aD = o + c8<<2
	c9 = c1
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ey | I
	da = c9 - 1
	if da != 0 {
		aD = aD + 4
		c9 = da
		goto ba
	}
b:
	goto aq
a0:
	cG = o + l<<2
	ef = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = int32(int64(ef) | int64(n))
	goto b
a1:
	if uint32(W) <= uint32(l) {
		goto b
	}
	bd = (G - V) & 3
	if bd != 0 {
		goto bb
	}
	be = l
bc:
	if 4294967292 < uint32(l-W) {
		goto b
	}
	y = o + be<<2
	cJ = W - be
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = int32(int64(eh) | int64(n))
	cK = 4
	cL = y + cK
	ei = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = int32(int64(ei) | int64(n))
	cM = y + 8
	ej = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = int32(int64(ej) | int64(n))
	cN = y + 12
	ek = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = int32(int64(ek) | int64(n))
	cO = cJ - cK
	if cO != 0 {
		y = y + 16
		cJ = cO
		goto bd
	}
	goto b
bb:
	az = o + l<<2
	cH = bd
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = int32(int64(eg) | int64(n))
	cI = cH - 1
	if cI != 0 {
		az = az + 4
		cH = cI
		goto be
	}
	be = l + bd
	goto bc
a2:
	bf = (0 - V) & 3
	if bf != 0 {
		goto bf
	}
	cR = l
bg:
	if 3 <= uint32(l^63) {
		goto bh
	}
bi:
	bh = ay + 1
	goto a3
bf:
	aA = o + l<<2
	cP = bf
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = int32(int64(el) | int64(n))
	cQ = cP - 1
	if cQ != 0 {
		aA = aA + 4
		cP = cQ
		goto bj
	}
	cR = l + bf
	goto bg
bh:
	bg = cR << 2
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = o + bg
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(em) | int64(n))
	cS = X + 4
	en = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = int32(int64(en) | int64(n))
	cT = X + 8
	eo = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = int32(int64(eo) | int64(n))
	cU = X + 12
	ep = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = int32(int64(ep) | int64(n))
	cV = bg + 16
	if cV != 256 {
		bg = cV
		goto bk
	}
	goto bi
a4:
	aB = -1
	if 32 <= H {
		goto bl
	}
	cW = int32(int64(aB<<(uint(H)%32)) ^ int64(aB))
bm:
	aC = aB << (uint(bh) % 32) & cW
	bi = 0
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = o + bi
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = eq | aC
	cX = Y + 4
	er = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = er | aC
	cY = Y + 8
	es = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = es | aC
	cZ = Y + 12
	et = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = et | aC
	c0 = bi + 16
	if c0 != 256 {
		bi = c0
		goto bn
	}
	goto a5
bl:
	cW = aB
	goto bm
a6:
	I = -2147483648
	goto a7
a8:
	z = o
	c3 = c2
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = eu | I
	c4 = 4
	c5 = z + c4
	ev = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ev | I
	c6 = z + 8
	ew = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ew | I
	c7 = z + 12
	ex = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ex | I
	bj = c3 + c4
	if G&60 != bj {
		z = z + 16
		c3 = bj
		goto bo
	}
	if c1 == 0 {
		goto b
	}
	c8 = bj
	goto a9
ar:
	dg = 1114112
	dh = bk
	goto as
at:
	bl = 0
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = b + bl
	di = aG + 264
	eD = *(*int32)(unsafe.Add(a, uint32(di)))
	aH = 3
	*(*int32)(unsafe.Add(a, uint32(di))) = eD | aH
	dj = aG + 268
	eE = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = eE | aH
	dk = aG + 272
	eF = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = eF | aH
	dl = aG + 276
	eG = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = eG | aH
	dm = bl + 16
	if dm != 256 {
		bl = dm
		goto bp
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+520))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eH | d
	eI = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eI | d
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eJ | d
	eK = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eK | d
	eL = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eL | d
	eM = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eM | d
	eN = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eN | d
	eO = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eO | d
	eP = *(*int32)(unsafe.Add(a, uint32(b)+552))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eP | d
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eQ | d
	eR = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eR | d
	eS = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eS | d
	eT = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = eT | d
	eU = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = eU | d
	eV = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = eV | d
	eW = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eW | d
	eX = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eX | d
	eY = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eY | d
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eZ | d
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = e0 | d
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = e1 | d
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e2 | d
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e3 | d
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e4 | d
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e5 | d
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = e6 | d
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = e7 | d
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = e8 | d
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = e9 | d
	fa = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = fa | d
	fb = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fb | d
	fc = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fc | d
	fd = *(*int32)(unsafe.Add(a, uint32(b)+648))
	e = -536879105
	f = 8192
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fd&e | f
	fe = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fe&e | f
	ff = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ff&e | f
	fg = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fg&e | f
	fh = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fh&e | f
	fi = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fi&e | f
	fj = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fj&e | f
	fk = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fk&e | f
	fl = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fl&e | f
	fm = *(*int32)(unsafe.Add(a, uint32(b)+684))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fm&e | f
	fn = *(*int32)(unsafe.Add(a, uint32(b)+688))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fn&e | f
	fo = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fo&e | f
	fp = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fp&e | f
	fq = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fq&e | f
	fr = *(*int32)(unsafe.Add(a, uint32(b)+704))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fr&e | f
	fs = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fs&e | f
	ft = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ft&e | f
	fu = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fu&e | f
	fv = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fv&e | f
	fw = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = fw&e | f
	fx = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = fx&e | f
	fy = *(*int32)(unsafe.Add(a, uint32(b)+732))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = fy&e | f
	fz = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = fz&e | f
	fA = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fA&e | f
	fB = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = fB&e | f
	fC = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fC&e | f
	fD = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = fD&e | f
	fE = *(*int32)(unsafe.Add(a, uint32(b)+756))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = fE&e | f
	fF = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = fF&e | f
	fG = *(*int32)(unsafe.Add(a, uint32(b)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = fG&e | f
	fH = *(*int32)(unsafe.Add(a, uint32(b)+768))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = fH&e | f
	fI = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = fI&e | f
	goto au
r:
	if bm != 25542640 {
		goto bq
	}
br:
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 0
	goto s
bq:
	m.StepsLeft = c - 1
	Fn1062(m, bm)
	a = m.M
	c = m.StepsLeft
	goto br
t:
	gg = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gg == 0 {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dn <= 0 {
		goto l
	}
	do = 0
	dp = dn
	bn = do
	dq = do
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(gh+bn)))
	if dr != 0 {
		goto bt
	}
	bo = dp
bu:
	ds = dq + 1
	if ds < bo {
		dp = bo
		bn = bn + 4
		dq = ds
		goto bs
	}
l:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto u
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = c - 1
	m.T0[gi].(func(*base.Module, int32))(m, dr)
	a = m.M
	c = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = gj
	goto bu
}
func Fn8706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aK, bP, an, g, ao, aL, f, aM, F, h, G, aN, i, aO, aP, aQ int32
	var aR, aS, j, H, aT, k, I, aU, n, q, c, bQ, bR, bS, aV, aW int32
	var aX, aY, x, bT, r, bU, aZ, a0, a1, J, ap, bV, K, L, a2, C int32
	var a3, a4, a5, bW, a6, bX, a7, N, a8, aq, bY, O, P, a9, ar, y int32
	var ba, bZ, bb, b0, Q, bc, bd, as, b1, R, S, be, at, s, o, t int32
	var d, b2, b3, b4, bf, bg, bh, bi, z, b5, u, b6, bj, bk, bl, T int32
	var au, b7, U, V, bm, D, bn, bo, bp, b8, bq, b9, br, W, bs, av int32
	var ca, X, Y, bt, aw, A, bu, cb, bv, cc, Z, bw, bx, ax, cd, aa int32
	var ab, by, ay, v, e, az, aA, ce, ac, bz, cf, aB, cg, bA, l, ch int32
	var aC, bB, bC, ad, bD, ci, B, bE, aD, ae, bF, p, E, bG, af, aE int32
	var aF, cj, ag, ah, bH, ck, ai, bI, bJ, aG, cl, aj, ak, bK, al, bL int32
	var aH, cm, cn, co, aI, bM, cp, aJ, bN, am, bO, cq, w int32
	_, _, _, _, _, _, _, _, _ = bV, bY, b1, b7, ca, cd, ci, cl, cq
	aK = 0
	bP = m.G0
	an = bP - 320
	m.G0 = an
	if aK < l2 {
		goto r
	}
	if 0 <= l2 {
		goto s
	}
	az = aK
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = az + 2
	ce = int32(*(*uint16)(unsafe.Add(b, uint32(l1+az))))
	if ce != 0 {
		az = aA
		goto t
	}
	if aA == 2 {
		goto u
	}
	ac = (aA - 2) >> 1
v:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if bz != 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aB == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	if cg == 0 {
		goto h
	}
	if l3 != 0 {
		goto x
	}
	bA = 25
y:
	m.StepsLeft = a - 1
	l = Fn8740(m, an, l0, aB, bA)
	b = m.M
	a = m.StepsLeft
	ch = *(*int32)(unsafe.Add(b, uint32(l)+180))
	if ch != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l)+156))
	bB = l + 4
	if base.B2i32(aC == 0)|base.B2i32(aC == bB) != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	bC = Fn8674(m, aC)
	b = m.M
	a = m.StepsLeft
	if bC == 25542640 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1062(m, bC)
	b = m.M
	a = m.StepsLeft
i:
	ad = *(*int32)(unsafe.Add(b, uint32(l)+164))
	bD = 0
	if base.B2i32(ad == 25542640)|base.B2i32(ad == bD)|base.B2i32(ad == l+192) == bD {
		goto A
	}
B:
	m.StepsLeft = a - 1
	ci = Fn8674(m, bB)
	b = m.M
	a = m.StepsLeft
h:
	B = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 1
	aD = B - bE
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(l1+aD<<(uint(bE)%32)))))
	if base.B2i32(ae&64512 != 56320)|base.B2i32(B < 2) != 0 {
		p = ae
		E = aD
		goto j
	}
	bF = int32(*(*uint16)(unsafe.Add(b, uint32(l1-4+B<<1))))
	if bF&64512 != 55296 {
		p = ae
		E = aD
		goto j
	}
	p = ae + bF<<10 - 56613888
	E = B - 2
j:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if bG == 0 {
		goto D
	}
	aH = bG
E:
	cm = *(*int32)(unsafe.Add(b, uint32(aH)))
	cn = *(*int32)(unsafe.Add(b, uint32(cm)+8))
	m.StepsLeft = a - 1
	co = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aH, p)
	b = m.M
	a = m.StepsLeft
	aI = co
k:
	if aI != base.B2i32(l3 != 0) {
		w = B
		goto b
	}
	if 0 < E {
		B = E
		goto C
	}
	w = E
b:
	m.G0 = an + 320
	m.StepsLeft = a
	return w
z:
	bM = l + 4
	m.StepsLeft = a - 1
	cp = Fn8743(m, l, l1, ac, l3)
	b = m.M
	a = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(b, uint32(l)+156))
	if base.B2i32(aJ == 0)|base.B2i32(aJ == bM) != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bN = Fn8674(m, aJ)
	b = m.M
	a = m.StepsLeft
	if bN == 25542640 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn1062(m, bN)
	b = m.M
	a = m.StepsLeft
l:
	am = *(*int32)(unsafe.Add(b, uint32(l)+164))
	bO = 0
	if base.B2i32(am == 25542640)|base.B2i32(am == bO)|base.B2i32(am == l+192) == bO {
		goto F
	}
G:
	m.StepsLeft = a - 1
	cq = Fn8674(m, bM)
	b = m.M
	a = m.StepsLeft
	w = cp
	goto b
u:
	w = 0
	goto b
r:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == 0 {
		ac = l2
		goto v
	}
	ao = 1
	aL = l1 + l2<<(uint(ao)%32)
	f = *(*int32)(unsafe.Add(b, uint32(g)+848))
	aM = 4
	F = f - aM
	h = *(*int32)(unsafe.Add(b, uint32(g)+832))
	G = 2
	aN = F + h<<(uint(G)%32)
	i = *(*int32)(unsafe.Add(b, uint32(g)+844))
	aO = F + i<<(uint(G)%32)
	aP = g + aM
	aQ = g + 264
	aR = g + 776
	aS = g + 520
	j = *(*int32)(unsafe.Add(b, uint32(g)+828))
	H = (h + j) >> (uint(ao) % 32)
	aT = f + j<<(uint(G)%32)
	k = *(*int32)(unsafe.Add(b, uint32(g)+840))
	I = (i + k) >> (uint(ao) % 32)
	aU = f + k<<(uint(G)%32)
	if l3 == 0 {
		goto H
	}
	o = aL
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = o - 2
	d = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	if uint32(d) <= 255 {
		goto J
	}
	if uint32(d) <= 2047 {
		goto K
	}
	if uint32((d - -8192)&65535) <= 63487 {
		goto L
	}
	if base.B2i32(t == l1)|base.B2i32(uint32(d) < 56320) == 0 {
		goto M
	}
N:
	bp = *(*int32)(unsafe.Add(b, uint32(aT)))
	b8 = base.B2i32(d < bp)
	if d < bp {
		goto O
	}
	bq = h
P:
	if b8|base.B2i32(h <= j) != 0 {
		aw = bq
		goto m
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(aN)))
	if base.B2i32(j == H)|base.B2i32(b9 <= d) != 0 {
		aw = h
		goto m
	}
	br = h
	W = H
	bs = j
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = *(*int32)(unsafe.Add(b, uint32(f+W<<2)))
	ca = base.B2i32(d < av)
	if d < av {
		goto R
	}
	X = W
S:
	if d < av {
		goto T
	}
	Y = br
U:
	bt = (X + Y) >> 1
	if X != bt {
		br = Y
		W = bt
		bs = X
		goto Q
	}
	aw = Y
m:
	if aw&1 != 0 {
		v = t
		goto c
	}
	e = o
a:
	w = (e - l1) >> 1
	goto b
n:
	e = l1
	goto a
H:
	n = aL
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = n - 2
	c = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if uint32(c) <= 255 {
		goto W
	}
	if uint32(c) <= 2047 {
		goto X
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto Y
	}
	if base.B2i32(q == l1)|base.B2i32(uint32(c) < 56320) == 0 {
		goto Z
	}
aa:
	a5 = *(*int32)(unsafe.Add(b, uint32(aT)))
	bW = base.B2i32(c < a5)
	if c < a5 {
		goto ab
	}
	a6 = h
ac:
	if bW|base.B2i32(h <= j) != 0 {
		ar = a6
		goto o
	}
	bX = *(*int32)(unsafe.Add(b, uint32(aN)))
	if base.B2i32(j == H)|base.B2i32(bX <= c) != 0 {
		ar = h
		goto o
	}
	a7 = h
	N = H
	a8 = j
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(f+N<<2)))
	bY = base.B2i32(c < aq)
	if c < aq {
		goto ae
	}
	O = N
af:
	if c < aq {
		goto ag
	}
	P = a7
ah:
	a9 = (O + P) >> 1
	if O != a9 {
		a7 = P
		N = a9
		a8 = O
		goto ad
	}
	ar = P
o:
	if ar&1 == 0 {
		s = q
		goto d
	}
	e = n
	goto a
d:
	if s != l1 {
		n = s
		goto V
	}
	goto n
W:
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(c+aP))))
	if bQ == 0 {
		s = q
		goto d
	}
	e = n
	goto a
X:
	bR = *(*int32)(unsafe.Add(b, uint32(aQ+c&63<<2)))
	if int32(uint32(bR)>>(uint(int32(uint32(c)>>6))%32))&1 == 0 {
		s = q
		goto d
	}
	e = n
	goto a
Y:
	bS = *(*int32)(unsafe.Add(b, uint32(aS+int32(uint32(c)>>4)&252)))
	aV = int32(uint32(c) >> 12)
	aW = int32(uint32(bS)>>(uint(aV)%32)) & 65537
	if uint32(aW) <= 1 {
		goto ai
	}
	aX = 2
	aY = aR + aV<<(uint(aX)%32)
	x = *(*int32)(unsafe.Add(b, uint32(aY)))
	bT = *(*int32)(unsafe.Add(b, uint32(f+x<<(uint(aX)%32))))
	if c < bT {
		goto aj
	}
	r = *(*int32)(unsafe.Add(b, uint32(aY)+4))
	if r <= x {
		C = r
		goto e
	}
	bU = *(*int32)(unsafe.Add(b, uint32(F+r<<2)))
	if bU <= c {
		C = r
		goto e
	}
	aZ = (r + x) >> 1
	if aZ == x {
		C = r
		goto e
	}
	a0 = r
	a1 = x
	J = aZ
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(f+J<<2)))
	bV = base.B2i32(c < ap)
	if c < ap {
		goto al
	}
	K = J
am:
	if c < ap {
		goto an
	}
	L = a0
ao:
	a2 = (K + L) >> 1
	if K != a2 {
		a0 = L
		a1 = K
		J = a2
		goto ak
	}
	C = L
e:
	if C&1 == 0 {
		s = q
		goto d
	}
	e = n
	goto a
ai:
	if aW == 0 {
		s = q
		goto d
	}
	e = n
	goto a
aj:
	C = x
	goto e
al:
	K = a1
	goto am
an:
	L = J
	goto ao
ap:
	y = c + a4<<10 - 56613888
	ba = *(*int32)(unsafe.Add(b, uint32(aU)))
	bZ = base.B2i32(y < ba)
	if y < ba {
		goto aq
	}
	bb = i
ar:
	if bZ|base.B2i32(i <= k) != 0 {
		at = bb
		goto p
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(aO)))
	if base.B2i32(k == I)|base.B2i32(b0 <= y) != 0 {
		at = i
		goto p
	}
	Q = I
	bc = k
	bd = i
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(f+Q<<2)))
	b1 = base.B2i32(y < as)
	if y < as {
		goto at
	}
	R = Q
au:
	if y < as {
		goto av
	}
	S = bd
aw:
	be = (R + S) >> 1
	if R != be {
		Q = be
		bc = R
		bd = S
		goto as
	}
	at = S
p:
	if at&1 != 0 {
		e = n
		goto a
	}
	s = a3
	goto d
Z:
	a3 = n - 4
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(a3))))
	if 64511 < uint32((a4+9216)&65535) {
		goto ap
	}
	goto aa
ab:
	a6 = j
	goto ac
ae:
	O = a8
	goto af
ag:
	P = N
	goto ah
aq:
	bb = k
	goto ar
at:
	R = bc
	goto au
av:
	S = Q
	goto aw
c:
	if v != l1 {
		o = v
		goto I
	}
	goto n
J:
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(d+aP))))
	if b2 != 0 {
		v = t
		goto c
	}
	e = o
	goto a
K:
	b3 = *(*int32)(unsafe.Add(b, uint32(aQ+d&63<<2)))
	if int32(uint32(b3)>>(uint(int32(uint32(d)>>6))%32))&1 != 0 {
		v = t
		goto c
	}
	e = o
	goto a
L:
	b4 = *(*int32)(unsafe.Add(b, uint32(aS+int32(uint32(d)>>4)&252)))
	bf = int32(uint32(d) >> 12)
	bg = int32(uint32(b4)>>(uint(bf)%32)) & 65537
	if uint32(bg) <= 1 {
		goto ax
	}
	bh = 2
	bi = aR + bf<<(uint(bh)%32)
	z = *(*int32)(unsafe.Add(b, uint32(bi)))
	b5 = *(*int32)(unsafe.Add(b, uint32(f+z<<(uint(bh)%32))))
	if d < b5 {
		goto ay
	}
	u = *(*int32)(unsafe.Add(b, uint32(bi)+4))
	if u <= z {
		D = u
		goto f
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(F+u<<2)))
	if b6 <= d {
		D = u
		goto f
	}
	bj = (u + z) >> 1
	if bj == z {
		D = u
		goto f
	}
	bk = u
	bl = z
	T = bj
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(f+T<<2)))
	b7 = base.B2i32(d < au)
	if d < au {
		goto aA
	}
	U = T
aB:
	if d < au {
		goto aC
	}
	V = bk
aD:
	bm = (U + V) >> 1
	if U != bm {
		bk = V
		bl = U
		T = bm
		goto az
	}
	D = V
f:
	if D&1 != 0 {
		v = t
		goto c
	}
	e = o
	goto a
ax:
	if bg != 0 {
		v = t
		goto c
	}
	e = o
	goto a
ay:
	D = z
	goto f
aA:
	U = bl
	goto aB
aC:
	V = T
	goto aD
aE:
	A = d + bo<<10 - 56613888
	bu = *(*int32)(unsafe.Add(b, uint32(aU)))
	cb = base.B2i32(A < bu)
	if A < bu {
		goto aF
	}
	bv = i
aG:
	if cb|base.B2i32(i <= k) != 0 {
		ay = bv
		goto q
	}
	cc = *(*int32)(unsafe.Add(b, uint32(aO)))
	if base.B2i32(k == I)|base.B2i32(cc <= A) != 0 {
		ay = i
		goto q
	}
	Z = I
	bw = k
	bx = i
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f+Z<<2)))
	cd = base.B2i32(A < ax)
	if A < ax {
		goto aI
	}
	aa = Z
aJ:
	if A < ax {
		goto aK
	}
	ab = bx
aL:
	by = (aa + ab) >> 1
	if aa != by {
		Z = by
		bw = aa
		bx = ab
		goto aH
	}
	ay = ab
q:
	if ay&1 == 0 {
		e = o
		goto a
	}
	v = bn
	goto c
M:
	bn = o - 4
	bo = int32(*(*uint16)(unsafe.Add(b, uint32(bn))))
	if 64511 < uint32((bo+9216)&65535) {
		goto aE
	}
	goto N
O:
	bq = j
	goto P
R:
	X = bs
	goto S
T:
	Y = W
	goto U
aF:
	bv = k
	goto aG
aI:
	aa = bw
	goto aJ
aK:
	ab = Z
	goto aL
s:
	w = 0
	goto b
w:
	m.StepsLeft = a - 1
	cf = Fn8743(m, bz, l1, ac, l3)
	b = m.M
	a = m.StepsLeft
	w = cf
	goto b
x:
	bA = 26
	goto y
A:
	m.StepsLeft = a - 1
	Fn1062(m, ad)
	b = m.M
	a = m.StepsLeft
	goto B
D:
	af = l0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = *(*int32)(unsafe.Add(b, uint32(af)+48))
	if aE == 0 {
		goto aN
	}
	bL = *(*int32)(unsafe.Add(b, uint32(aE)+28))
	if bL == 0 {
		af = aE + 4
		goto aM
	}
	aH = bL
	goto E
aN:
	if 1114111 < p {
		aI = 0
		goto k
	}
	aF = *(*int32)(unsafe.Add(b, uint32(af)+8))
	cj = *(*int32)(unsafe.Add(b, uint32(aF)))
	if p < cj {
		al = 0
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(af)+16))
	ah = ag - 1
	bH = 2
	if base.B2i32(ag == bH)|base.B2i32(ag < bH) != 0 {
		al = ah
		goto g
	}
	ck = *(*int32)(unsafe.Add(b, uint32(aF+ag<<2-8)))
	if ck <= p {
		al = ah
		goto g
	}
	ai = int32(uint32(ah) >> 1)
	bI = 0
	bJ = ah
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(aF+ai<<2)))
	cl = base.B2i32(p < aG)
	if p < aG {
		goto aP
	}
	aj = ai
aQ:
	if p < aG {
		goto aR
	}
	ak = bJ
aS:
	bK = int32(uint32(aj+ak) >> 1)
	if aj != bK {
		ai = bK
		bI = aj
		bJ = ak
		goto aO
	}
	al = ak
g:
	aI = al & 1
	goto k
aP:
	aj = bI
	goto aQ
aR:
	ak = ai
	goto aS
F:
	m.StepsLeft = a - 1
	Fn1062(m, am)
	b = m.M
	a = m.StepsLeft
	goto G
}
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bH, ac, e, c, ad, aG, ae, af, aH, bI, aI, ag, aJ, ah, ai int32
	var aK, bJ, aL, aj, aM, ak, al, am, aN, s, an, aO, ao, aP, bK, aQ int32
	var ap, bL, bM, aR, bN, aS, g, h, aT, aq, aU, o, t, x, I, y int32
	var aV, bO, ar, aW, z, aX, bP, as, aY, p, f, aZ, at, bQ, A, bR int32
	var a0, bS, au, a1, B, a2, a3, u, bT, q, bU, a4, a5, a6, J, av int32
	var bV, K, L, a7, C, bW, a8, bX, a9, ba, D, aw, bY, bZ, bb, bc int32
	var bd, N, ax, b0, O, P, be, E, bf, b1, bg, b2, v, F, j, bh int32
	var n, bi, b3, ay, b4, bj, k, b5, az, bk, bl, Q, bm, b6, G, l int32
	var w, R, bn, b7, bo, bp, b8, bq, S, b9, br, bs, bt, bu, bv, T int32
	var bw, ca, bx, i, d, by, U, aA, bz, aB, cb, cc, cd, aC, ce, V int32
	var W, bA, cf, X, bB, bC, aD, cg, Y, Z, bD, aa, aE, bE, ch, aF int32
	var bF, ab, bG, ci, r int32
	_, _, _, _, _ = bV, b0, b6, cg, ci
	H = 0
	bH = m.G0
	ac = bH - 320
	m.G0 = ac
	if H < l2 {
		goto q
	}
	if 0 <= l2 {
		r = H
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		r = H
		goto e
	}
	n = bh
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bi != 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ay == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if b4 == 0 {
		goto l
	}
	if l3 != 0 {
		goto t
	}
	bj = 37
u:
	m.StepsLeft = b - 1
	k = Fn8740(m, ac, l0, ay, bj)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if b5 != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+156))
	bk = k + 4
	if base.B2i32(az == 0)|base.B2i32(az == bk) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bl = Fn8674(m, az)
	a = m.M
	b = m.StepsLeft
	if bl == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
m:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+164))
	bm = 0
	if base.B2i32(Q == 25542640)|base.B2i32(Q == bm)|base.B2i32(Q == k+192) == bm {
		goto w
	}
x:
	m.StepsLeft = b - 1
	b6 = Fn8674(m, bk)
	a = m.M
	b = m.StepsLeft
l:
	G = H
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = G + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1+G))))
	R = w & 255
	if 0 <= w {
		i = l
		d = R
		goto b
	}
	if n == l {
		goto i
	}
	if 4294967264 <= uint32(w) {
		goto z
	}
	if uint32(w) < 4294967234 {
		goto A
	}
	T = l
	bw = R & 31
B:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	bx = (ca ^ -128) & 255
	if 63 < uint32(bx) {
		goto C
	}
	i = T + 1
	d = bw<<6 | bx
b:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by == 0 {
		goto D
	}
	aB = by
E:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aB, d)
	a = m.M
	b = m.StepsLeft
	aE = cd
n:
	if aE != base.B2i32(l3 != 0) {
		r = G
		goto e
	}
	if i < n {
		G = i
		goto y
	}
	r = i
e:
	m.G0 = ac + 320
	m.StepsLeft = b
	return r
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		n = l2
		goto r
	}
	c = l1 + l2
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= ad {
		goto F
	}
	al = l1
	am = l2
G:
	aN = 0
	s = base.B2i32(l3 != aN)
	an = c - 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if aN <= aO {
		goto H
	}
	if uint32(aO) <= 4294967231 {
		goto I
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	if bN == s {
		goto J
	}
	aS = an
K:
	g = an
	h = aS
c:
	if uint32(g) <= uint32(al) {
		j = h
		goto a
	}
	aT = e + 4
	aq = *(*int32)(unsafe.Add(a, uint32(e)+848))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+844))
	t = *(*int32)(unsafe.Add(a, uint32(e)+840))
	x = al
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if I < 0 {
		p = I
		f = x
		goto o
	}
	if l3 == 0 {
		goto M
	}
	y = x + 1
	aV = I
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aV&255))))
	if bO == 0 {
		goto O
	}
	if g == y {
		j = h
		goto a
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aW = y + 1
	if 0 <= ar {
		y = aW
		aV = ar
		goto N
	}
	p = ar
	f = aW - 1
o:
	aZ = p & 255
	at = f + 1
	if 4294967264 <= uint32(p) {
		goto P
	}
	if uint32(p) < 4294967232 {
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bg = (b1 ^ -128) & 255
	if 63 < uint32(bg) {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e+264+bg<<2)))
	if (int32(uint32(b2)>>(uint(aZ)%32))^base.B2i32(l3 != 0))&1 != 0 {
		v = f
		goto f
	}
	F = f + 2
j:
	if uint32(F) < uint32(g) {
		x = F
		goto L
	}
	j = h
a:
	r = j - l1
	goto e
F:
	aG = e + 4
	if l3 != 0 {
		goto Q
	}
	ah = l2 - 1
	ai = l1
	aK = ad
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aK&255))))
	if bJ != 0 {
		j = ai
		goto a
	}
	if ah == 0 {
		j = c
		goto a
	}
	aL = 1
	aj = ai + aL
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if 0 <= aM {
		ah = ah - aL
		ai = aj
		aK = aM
		goto R
	}
	ak = aj
S:
	al = ak
	am = c - ak
	goto G
Q:
	ae = l2 - 1
	af = l1
	aH = ad
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aH&255))))
	if bI == 0 {
		j = af
		goto a
	}
	if ae == 0 {
		j = c
		goto a
	}
	aI = 1
	ag = af + aI
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if 0 <= aJ {
		ae = ae - aI
		af = ag
		aH = aJ
		goto T
	}
	ak = ag
	goto S
H:
	g = c
	h = c
	goto c
I:
	if am < 2 {
		goto U
	}
	ao = c - 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 224 <= uint32(aP) {
		goto V
	}
	if am == 2 {
		goto W
	}
	if -65 < base.I32_extend8_s(aP) {
		goto X
	}
	ap = c - 3
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(bL) < 240 {
		goto Y
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	if bM == s {
		goto Z
	}
	aR = ap
aa:
	g = ap
	h = aR
	goto c
U:
	g = c
	h = c
	goto c
V:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+260)))
	if bK == s {
		goto ab
	}
	aQ = ao
ac:
	g = ao
	h = aQ
	goto c
ab:
	aQ = c
	goto ac
W:
	g = c
	h = c
	goto c
X:
	g = c
	h = c
	goto c
Y:
	g = c
	h = c
	goto c
Z:
	aR = c
	goto aa
J:
	aS = c
	goto K
f:
	j = v
	goto a
ad:
	v = z - 1
	goto f
M:
	z = x + 1
	aX = I
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aX&255))))
	if bP != 0 {
		goto ad
	}
	if g != z {
		goto af
	}
	j = h
	goto a
O:
	j = y - 1
	goto a
ag:
	p = as
	f = aY - 1
	goto o
af:
	as = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aY = z + 1
	if as < 0 {
		goto ag
	}
	z = aY
	aX = as
	goto ae
d:
	if s == aU {
		F = at
		goto j
	}
	v = f
	goto f
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	A = bQ ^ 128
	if uint32(p) <= 4294967279 {
		goto ah
	}
	if 63 < uint32(A) {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a8 = bW ^ 128
	if 63 < uint32(a8) {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	a9 = (bX ^ -128) & 255
	if 63 < uint32(a9) {
		goto d
	}
	ba = aZ<<18 + A<<12
	if uint32(ba-62980096) <= 1048575 {
		goto ai
	}
	bf = aU
aj:
	if bf != s {
		v = f
		goto f
	}
	F = f + 4
	goto j
ah:
	if 63 < uint32(A) {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a0 = bR ^ 128
	if 63 < uint32(a0) {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e+520+A<<2)))
	au = p & 15
	a1 = int32(uint32(bS)>>(uint(au)%32)) & 65537
	if uint32(a1) <= 1 {
		goto ak
	}
	B = A<<6 | au<<12 | a0
	a2 = 2
	a3 = e + 776 + au<<(uint(a2)%32)
	u = *(*int32)(unsafe.Add(a, uint32(a3)))
	bT = *(*int32)(unsafe.Add(a, uint32(aq+u<<(uint(a2)%32))))
	if B < bT {
		goto al
	}
	q = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if q <= u {
		C = q
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aq+q<<2-4)))
	if bU <= B {
		C = q
		goto g
	}
	a4 = (u + q) >> 1
	if a4 == u {
		C = q
		goto g
	}
	a5 = u
	a6 = q
	J = a4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(aq+J<<2)))
	bV = base.B2i32(B < av)
	if B < av {
		goto an
	}
	K = J
ao:
	if B < av {
		goto ap
	}
	L = a6
aq:
	a7 = (K + L) >> 1
	if K != a7 {
		a5 = K
		a6 = L
		J = a7
		goto am
	}
	C = L
g:
	if (base.B2i32(l3 != 0)^C)&1 != 0 {
		v = f
		goto f
	}
ar:
	F = f + 3
	goto j
ak:
	if a1 == s {
		goto ar
	}
	v = f
	goto f
al:
	C = u
	goto g
an:
	K = a5
	goto ao
ap:
	L = J
	goto aq
ai:
	D = ba - 62914560 | (a8<<6 | a9)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+848))
	bY = *(*int32)(unsafe.Add(a, uint32(aw+t<<2)))
	if D < bY {
		goto as
	}
	if o <= t {
		E = o
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aw+o<<2-4)))
	if bZ <= D {
		E = o
		goto h
	}
	bb = (o + t) >> 1
	if bb == t {
		E = o
		goto h
	}
	bc = o
	bd = t
	N = bb
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw+N<<2)))
	b0 = base.B2i32(D < ax)
	if D < ax {
		goto au
	}
	O = N
av:
	if D < ax {
		goto aw
	}
	P = bc
ax:
	be = (O + P) >> 1
	if O != be {
		bc = P
		bd = O
		N = be
		goto at
	}
	E = P
h:
	bf = E & 1
	goto aj
as:
	E = t
	goto h
au:
	O = bd
	goto av
aw:
	P = N
	goto ax
s:
	m.StepsLeft = b - 1
	b3 = Fn8744(m, bi, l1, n, l3)
	a = m.M
	b = m.StepsLeft
	r = b3
	goto e
v:
	bE = k + 4
	m.StepsLeft = b - 1
	ch = Fn8744(m, k, l1, n, l3)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if base.B2i32(aF == 0)|base.B2i32(aF == bE) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bF = Fn8674(m, aF)
	a = m.M
	b = m.StepsLeft
	if bF == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
p:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+164))
	bG = 0
	if base.B2i32(ab == 25542640)|base.B2i32(ab == bG)|base.B2i32(ab == k+192) == bG {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	ci = Fn8674(m, bE)
	a = m.M
	b = m.StepsLeft
	r = ch
	goto e
t:
	bj = 38
	goto u
w:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	i = n
	d = 65533
	goto b
z:
	if uint32(w) <= 4294967279 {
		goto aA
	}
	if 4294967284 < uint32(w) {
		goto aB
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bp)>>4))+uint32(_consts[123]))))
	bq = R - 240
	if int32(uint32(b8)>>(uint(bq)%32))&1 == 0 {
		goto aC
	}
	S = G + 2
	if S == n {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+S))))
	br = b9 ^ -128
	if 63 < uint32(br&255) {
		goto aD
	}
	bs = br
	bt = S
	bu = bp&63 | bq<<6
aE:
	bv = bt + 1
	if bv == n {
		goto i
	}
	T = bv
	bw = bs&255 | bu<<6
	goto B
aA:
	bn = R & 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[124]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if int32(uint32(b7)>>(uint(int32(uint32(bo)>>5))%32))&1 != 0 {
		bs = bo & 63
		bt = l
		bu = bn
		goto aE
	}
	i = l
	d = 65533
	goto b
aB:
	i = l
	d = 65533
	goto b
aC:
	i = l
	d = 65533
	goto b
aD:
	i = S
	d = 65533
	goto b
A:
	i = l
	d = 65533
	goto b
C:
	i = T
	d = 65533
	goto b
aF:
	if 1114111 < d {
		aE = 0
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d < ce {
		aa = 0
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = V - 1
	bA = 2
	if base.B2i32(V == bA)|base.B2i32(V < bA) != 0 {
		aa = W
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aC+V<<2-8)))
	if cf <= d {
		aa = W
		goto k
	}
	X = int32(uint32(W) >> 1)
	bB = 0
	bC = W
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC+X<<2)))
	cg = base.B2i32(d < aD)
	if d < aD {
		goto aH
	}
	Y = X
aI:
	if d < aD {
		goto aJ
	}
	Z = bC
aK:
	bD = int32(uint32(Y+Z) >> 1)
	if Y != bD {
		X = bD
		bB = Y
		bC = Z
		goto aG
	}
	aa = Z
k:
	aE = aa & 1
	goto n
D:
	U = l0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if aA == 0 {
		goto aF
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if bz == 0 {
		U = aA + 4
		goto aL
	}
	aB = bz
	goto E
aH:
	Y = bB
	goto aI
aJ:
	Z = X
	goto aK
ay:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto az
}
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bG, r, g, bH, j, aB, aC, G, x, aD, H, aE, s, bI, aF int32
	var ai, aG, t, bJ, aH, aj, u, ak, y, z, I, J, d, aI, aJ, aK int32
	var bK, aL, K, k, aM, bL, A, aN, aO, aP, aQ, bM, aR, aS, bN, aT int32
	var aU, L, aV, al, aW, c, bO, bP, aX, aY, am, aZ, a0, v, bQ, l int32
	var bR, a1, a2, a3, N, an, bS, O, P, a4, B, ao, w, bT, n, bU int32
	var a5, a6, a7, Q, ap, bV, R, S, a8, C, a9, ba, h, bb, T, bc int32
	var bW, aq, bX, bd, f, bY, ar, be, bf, U, bg, bZ, as, bh, o, D int32
	var V, W, e, bi, bj, bk, b0, bl, X, p, bm, b1, E, bn, bo, bp int32
	var bq, b2, br, bs, b3, bt, bu, Y, bv, at, bw, F, i, bx, Z, au int32
	var av, b4, aa, ab, by, b5, ac, bz, bA, aw, b6, ad, ae, bB, af, bC int32
	var ax, b7, b8, b9, ay, az, bD, ca, aA, bE, ag, bF, cb, q int32
	_, _, _, _, _ = bS, bV, bZ, b6, cb
	ah = 0
	bG = m.G0
	r = bG - 336
	m.G0 = r
	if ah < l2 {
		goto t
	}
	if 0 <= l2 {
		q = ah
		goto d
	}
	m.StepsLeft = b - 1
	bb = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		q = ah
		goto d
	}
	T = bb
u:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bc != 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aq == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bX == 0 {
		goto m
	}
	if l3 != 0 {
		goto w
	}
	bd = 21
x:
	m.StepsLeft = b - 1
	f = Fn8740(m, r+12, l0, aq, bd)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if bY != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+156))
	be = f + 4
	if base.B2i32(ar == 0)|base.B2i32(ar == be) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bf = Fn8674(m, ar)
	a = m.M
	b = m.StepsLeft
	if bf == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
n:
	U = *(*int32)(unsafe.Add(a, uint32(f)+164))
	bg = 0
	if base.B2i32(U == 25542640)|base.B2i32(U == bg)|base.B2i32(U == f+192) == bg {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bZ = Fn8674(m, be)
	a = m.M
	b = m.StepsLeft
m:
	as = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = as - 1
	*(*int32)(unsafe.Add(a, uint32(r)+332)) = bh
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	if base.I32_extend8_s(o) < 0 {
		goto C
	}
	i = o
D:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bx == 0 {
		goto E
	}
	ax = bx
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	m.StepsLeft = b - 1
	b9 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ax, i)
	a = m.M
	b = m.StepsLeft
	ay = b9
o:
	if ay != base.B2i32(l3 != 0) {
		q = as
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+332))
	if 0 < az {
		as = az
		goto B
	}
	q = az
d:
	m.G0 = r + 336
	m.StepsLeft = b
	return q
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		T = l2
		goto u
	}
	bH = m.G0
	j = bH - 16
	m.G0 = j
	aB = l1 - 2
	aC = g + 4
	G = base.B2i32(l3 != 0)
	x = l2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = x - 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	H = int32(*(*int8)(unsafe.Add(a, uint32(aD+l1))))
	if H < 0 {
		goto H
	}
	if l3 != 0 {
		goto I
	}
	aG = H
	t = x
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aG&255))))
	if bJ != 0 {
		goto K
	}
	if t == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t - 2
	aH = t - 1
	aj = int32(*(*int8)(unsafe.Add(a, uint32(t+aB))))
	if 0 <= aj {
		aG = aj
		t = aH
		goto J
	}
	u = aH
	ak = aj
p:
	y = j + 12
	z = ak & 255
	if z&192 != 128 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I <= 0 {
		goto a
	}
	J = I - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if uint32((d+62)&255) <= 50 {
		goto M
	}
	if base.B2i32(J <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto a
	}
	aL = z & 63
	K = I - 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	if uint32((k+32)&255) <= 20 {
		goto N
	}
	if base.B2i32(K <= 0)|base.B2i32(-65 < base.I32_extend8_s(k)) != 0 {
		goto a
	}
	aR = I - 3
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	if 4 < uint32((aS+16)&255) {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[125]))))
	aT = aS & 7
	if int32(uint32(bN)>>(uint(aT)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	aU = k<<12&258048 | aT<<18
	L = aU | (d<<6&4032 | aL)
	aV = 65534
	if base.B2i32(uint32(L) < 64976)|1|(base.B2i32(L&aV != aV)|base.B2i32(1114111 < uint32(aU)))&base.B2i32(65008 <= uint32(L)) != 0 {
		al = L
		goto i
	}
	c = 1114111
e:
	if c <= 2047 {
		goto O
	}
	if uint32(c) <= 65535 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+848))
	w = *(*int32)(unsafe.Add(a, uint32(g)+840))
	bT = *(*int32)(unsafe.Add(a, uint32(ao+w<<2)))
	if c < bT {
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+844))
	if n <= w {
		C = n
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ao+n<<2-4)))
	if bU <= c {
		C = n
		goto f
	}
	a5 = (w + n) >> 1
	if a5 == w {
		C = n
		goto f
	}
	a6 = w
	a7 = n
	Q = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao+Q<<2)))
	bV = base.B2i32(c < ap)
	if c < ap {
		goto S
	}
	R = Q
T:
	if c < ap {
		goto U
	}
	S = a7
V:
	a8 = (R + S) >> 1
	if R != a8 {
		a6 = R
		a7 = S
		Q = a8
		goto R
	}
	C = S
f:
	if (C^G)&1 != 0 {
		h = u
		goto c
	}
j:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a9 < ba {
		x = ba
		goto G
	}
	h = a9
c:
	m.G0 = j + 16
	q = h
	goto d
H:
	u = x
	ak = H
	goto p
I:
	aE = H
	s = x
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aE&255))))
	if bI == 0 {
		goto X
	}
	if s == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s - 2
	aF = s - 1
	ai = int32(*(*int8)(unsafe.Add(a, uint32(s+aB))))
	if 0 <= ai {
		aE = ai
		s = aF
		goto W
	}
	u = aF
	ak = ai
	goto p
X:
	h = s
	goto c
Y:
	h = 0
	goto c
K:
	h = t
	goto c
L:
	h = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	c = 65533
	goto e
i:
	c = al
	goto e
a:
	al = 65533
	goto i
M:
	if uint32(d) <= 223 {
		goto Z
	}
	if uint32(d) <= 239 {
		goto aa
	}
	aJ = d & 7
	aK = int32(uint32(z)>>4)&11 + 25857296
ab:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if int32(uint32(bK)>>(uint(aJ)%32))&1 == 0 {
		goto a
	}
	aW = J
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	c = z&63 | d<<6 - 12288
	goto e
aa:
	aI = 5
	aJ = int32(uint32(z)>>(uint(aI)%32)) & aI
	aK = d&15 + 8578932
	goto ab
N:
	if uint32(k) <= 239 {
		goto ac
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[125]))))
	if int32(uint32(bM)>>(uint(k&7)%32))&1 == 0 {
		goto a
	}
	aW = K
	goto q
ac:
	aM = k & 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[124]))))
	if int32(uint32(bL)>>(uint(int32(uint32(d)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	A = d<<6&4032 | aM<<12 | aL
	if base.B2i32(uint32(A) < 64976)|1 != 0 {
		al = A
		goto i
	}
	aN = 65535
	aO = 65534
	if A&aO == aO {
		goto ad
	}
	aP = A
ae:
	if uint32(A) < 65008 {
		goto af
	}
	aQ = aP
ag:
	c = aQ
	goto e
ad:
	aP = aN
	goto ae
af:
	aQ = aN
	goto ag
O:
	bO = *(*int32)(unsafe.Add(a, uint32(g+264+c&63<<2)))
	if (G^int32(uint32(bO)>>(uint(c>>6)%32)))&1 == 0 {
		goto j
	}
	h = u
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, uint32(g+520+int32(uint32(c)>>4)&252)))
	aX = int32(uint32(c) >> 12)
	aY = int32(uint32(bP)>>(uint(aX)%32)) & 65537
	if uint32(aY) <= 1 {
		goto ah
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+848))
	aZ = 2
	a0 = g + 776 + aX<<(uint(aZ)%32)
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(am+v<<(uint(aZ)%32))))
	if c < bQ {
		goto ai
	}
	l = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if l <= v {
		B = l
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(am+l<<2-4)))
	if bR <= c {
		B = l
		goto g
	}
	a1 = (v + l) >> 1
	if a1 == v {
		B = l
		goto g
	}
	a2 = v
	a3 = l
	N = a1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+N<<2)))
	bS = base.B2i32(c < an)
	if c < an {
		goto ak
	}
	O = N
al:
	if c < an {
		goto am
	}
	P = a3
an:
	a4 = (O + P) >> 1
	if O != a4 {
		a2 = O
		a3 = P
		N = a4
		goto aj
	}
	B = P
g:
	if (B^G)&1 == 0 {
		goto j
	}
	h = u
	goto c
ah:
	if aY == G {
		goto j
	}
	h = u
	goto c
ai:
	B = v
	goto g
ak:
	O = a2
	goto al
am:
	P = N
	goto an
Q:
	C = w
	goto f
S:
	R = a6
	goto T
U:
	S = Q
	goto V
v:
	m.StepsLeft = b - 1
	bW = Fn8746(m, bc, l1, T, l3)
	a = m.M
	b = m.StepsLeft
	q = bW
	goto d
y:
	bD = f + 4
	m.StepsLeft = b - 1
	ca = Fn8746(m, f, l1, T, l3)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if base.B2i32(aA == 0)|base.B2i32(aA == bD) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bE = Fn8674(m, aA)
	a = m.M
	b = m.StepsLeft
	if bE == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
r:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+164))
	bF = 0
	if base.B2i32(ag == 25542640)|base.B2i32(ag == bF)|base.B2i32(ag == f+192) == bF {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	cb = Fn8674(m, bD)
	a = m.M
	b = m.StepsLeft
	q = ca
	goto d
w:
	bd = 22
	goto x
z:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto A
C:
	D = r + 332
	if o&192 != 128 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V <= 0 {
		goto b
	}
	W = V - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+W))))
	if uint32((e+62)&255) <= 50 {
		goto aq
	}
	if base.B2i32(W <= 0)|base.B2i32(-65 < base.I32_extend8_s(e)) != 0 {
		goto b
	}
	bl = o & 63
	X = V - 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	if uint32((p+32)&255) <= 20 {
		goto ar
	}
	if base.B2i32(X <= 0)|base.B2i32(-65 < base.I32_extend8_s(p)) != 0 {
		goto b
	}
	br = V - 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+br))))
	if 4 < uint32((bs+16)&255) {
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[125]))))
	bt = bs & 7
	if int32(uint32(b3)>>(uint(bt)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	bu = p<<12&258048 | bt<<18
	Y = bu | (e<<6&4032 | bl)
	bv = 65534
	if base.B2i32(uint32(Y) < 64976)|1|(base.B2i32(Y&bv != bv)|base.B2i32(1114111 < uint32(bu)))&base.B2i32(65008 <= uint32(Y)) != 0 {
		at = Y
		goto k
	}
	F = 1114111
h:
	i = F
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	F = 65533
	goto h
k:
	F = at
	goto h
b:
	at = 65533
	goto k
aq:
	if uint32(e) <= 223 {
		goto as
	}
	if uint32(e) <= 239 {
		goto at
	}
	bj = e & 7
	bk = int32(uint32(o)>>4)&11 + 25857296
au:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if int32(uint32(b0)>>(uint(bj)%32))&1 == 0 {
		goto b
	}
	bw = W
	goto s
as:
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	F = o&63 | e<<6 - 12288
	goto h
at:
	bi = 5
	bj = int32(uint32(o)>>(uint(bi)%32)) & bi
	bk = e&15 + 8578932
	goto au
ar:
	if uint32(p) <= 239 {
		goto av
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[125]))))
	if int32(uint32(b2)>>(uint(p&7)%32))&1 == 0 {
		goto b
	}
	bw = X
	goto s
av:
	bm = p & 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[124]))))
	if int32(uint32(b1)>>(uint(int32(uint32(e)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	E = e<<6&4032 | bm<<12 | bl
	if base.B2i32(uint32(E) < 64976)|1 != 0 {
		at = E
		goto k
	}
	bn = 65535
	bo = 65534
	if E&bo == bo {
		goto aw
	}
	bp = E
ax:
	if uint32(E) < 65008 {
		goto ay
	}
	bq = bp
az:
	F = bq
	goto h
aw:
	bp = bn
	goto ax
ay:
	bq = bn
	goto az
E:
	Z = l0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if au == 0 {
		goto aB
	}
	bC = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if bC == 0 {
		Z = au + 4
		goto aA
	}
	ax = bC
	goto F
aB:
	if 1114111 < i {
		ay = 0
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if i < b4 {
		af = 0
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = aa - 1
	by = 2
	if base.B2i32(aa == by)|base.B2i32(aa < by) != 0 {
		af = ab
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(av+aa<<2-8)))
	if b5 <= i {
		af = ab
		goto l
	}
	ac = int32(uint32(ab) >> 1)
	bz = 0
	bA = ab
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+ac<<2)))
	b6 = base.B2i32(i < aw)
	if i < aw {
		goto aD
	}
	ad = ac
aE:
	if i < aw {
		goto aF
	}
	ae = bA
aG:
	bB = int32(uint32(ad+ae) >> 1)
	if ad != bB {
		ac = bB
		bz = ad
		bA = ae
		goto aC
	}
	af = ae
l:
	ay = af & 1
	goto o
aD:
	ad = bz
	goto aE
aF:
	ae = ac
	goto aG
ao:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto ap
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ho, ed, j, k, hp, aq, ee, bf, hq, ef, eg, hr, hs, ht, hu int32
	var eh, hv, hw, hx, ei, hy, cj, q, ej, hz, r, bg, ck, aQ, cl, cm int32
	var ek, hA, hB, bh, el, cn, hC, A, hD, x, co, hE, hF, bi, em, t int32
	var en, bj, hG, cp, R, eo, cq, f, S, ah, bk, ep, hH, hI, eq, er int32
	var es, hJ, hK, hL, et, cr, J, eu, cs, ev, ew, hM, hN, hO, ct, cu int32
	var hP, hQ, hR, hS, ar, as, ex, ey, ez, T, eA, cv, at, l, bl, eB int32
	var B, hT, hU, eC, eD, hV, hW, hX, eE, cw, cx, cy, hY, cz, hZ, h0 int32
	var h1, eF, cA, cB, cC, cD, eG, bm, bn, eH, eI, cE, bo, cF, bp, c int32
	var Y, C, h2, h3, eJ, eK, h4, h5, h6, eL, bq, u, eM, cG, h7, h8 int32
	var eN, eO, h9, ia, ib, cH, cI, ic, id, ie, ig, Z, ai, eP, eQ, au int32
	var av, aw, br, aR, cJ, bs, ih, eR, cK, cL, cM, aS, aT, eS, eT, cN int32
	var aU, eU, bt, ii, eV, cO, cP, cQ, eW, ax, ay, aV, ij, eX, ik, eY int32
	var aa, eZ, e0, e1, bu, il, im, aW, e2, cR, e3, cS, in, io, bv, e4 int32
	var cT, ip, cU, iq, bw, e5, ir, e6, cV, e7, cW, e8, cX, is, it, bx int32
	var e9, cY, iu, cZ, iv, az, fa, iw, c0, ix, by, fb, c1, iy, iz, iA int32
	var iB, fc, iC, c2, bz, fd, fe, c3, bA, ff, fg, fh, fi, fj, aX, aY int32
	var bB, bC, fk, c4, c5, fl, s, K, bD, iD, iE, bE, fm, c6, iF, i int32
	var iG, n, c7, fn, iH, fo, fp, fq, iI, fr, fs, ft, iJ, fu, fv, iK int32
	var iL, aZ, y, a0, fw, bF, iM, a1, D, fx, c8, g, U, aj, bG, fy int32
	var iN, iO, fz, fA, fB, iP, iQ, iR, fC, c9, L, fD, da, fE, fF, iS int32
	var iT, iU, db, dc, iV, iW, iX, iY, aA, aB, fG, fH, V, fI, dd, aC int32
	var o, bH, fJ, E, iZ, i0, fK, fL, i1, i2, i3, fM, de, df, dg, i4 int32
	var dh, i5, i6, i7, fN, di, dj, dk, dl, fO, bI, bJ, fP, fQ, dm, bK int32
	var dn, bL, d, ab, F, i8, i9, fR, fS, ja, jb, jc, fT, bM, v, fU int32
	var do, jd, je, fV, fW, jf, jg, jh, dp, dq, ji, jj, jk, jl, ac, ak int32
	var fX, fY, aD, aE, aF, bN, a2, dr, bO, jm, fZ, ds, dt, du, a3, a4 int32
	var f0, f1, dv, a5, f2, bP, jn, f3, dw, dx, dy, f4, aG, aH, a6, jo int32
	var f5, jp, f6, ad, jq, jr, f7, js, al, f8, f9, ga, gb, gc, gd, jt int32
	var ge, gf, gg, gh, gi, gj, am, bQ, gk, N, dz, gl, gm, bR, dA, gn int32
	var dB, ju, jv, jw, dC, jx, bS, bT, gp, jy, bU, gq, gr, dD, jz, bV int32
	var bW, gs, bX, gt, gu, gv, gw, jA, gx, gy, bY, gz, O, dE, gA, gB int32
	var bZ, dF, gC, dG, jB, jC, jD, dH, jE, b0, b1, gD, jF, b2, gE, gF int32
	var dI, jG, b3, b4, gG, b5, gH, gI, gJ, gK, jH, jI, jJ, a7, P, a8 int32
	var gL, b6, jK, a9, G, gM, dJ, h, W, an, b7, gN, jL, jM, gO, gP int32
	var gQ, jN, jO, jP, gR, dK, Q, gS, dL, gT, gU, jQ, jR, jS, dM, dN int32
	var jT, jU, jV, jW, aI, aJ, gV, gW, X, gX, dO, aK, p, b8, gY, H int32
	var jX, jY, gZ, g0, jZ, j0, j1, g1, dP, dQ, dR, j2, dS, j3, j4, j5 int32
	var g2, dT, dU, dV, dW, g3, b9, ca, g4, g5, dX, cb, dY, cc, e, ae int32
	var I, j6, j7, g6, g7, j8, j9, ka, g8, cd, w, g9, dZ, kb, kc, ha int32
	var hb, kd, ke, kf, d0, d1, kg, kh, ki, kj, af, ao, hc, hd, aL, aM int32
	var aN, ce, ba, d2, cf, kk, he, d3, d4, d5, bb, bc, hf, hg, d6, bd int32
	var hh, cg, kl, hi, d7, d8, d9, hj, aO, aP, be, km, hk, kn, hl, ag int32
	var ko, kp, hm, kq, ea, kr, ch, ks, ci, kt, ku, kv, ap, hn, kw, kx int32
	var ky int32
	var eb, ec int64
	_, _, _, _, _, _, _ = hE, iz, jz, jA, jG, jH, ky
	z = 0
	ho = m.G0
	ed = 16
	j = ho - ed
	m.G0 = j
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eb
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l0 + 56
	k = l0 + 4
	hp = m.G0
	aq = hp - ed
	m.G0 = aq
	ee = 1114112
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bf&1 == 0 {
		goto k
	}
	if bf != 1 {
		goto au
	}
	eg = -2
av:
	hr = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if hr|hs != 0 {
		goto k
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if ht&1 != 0 {
		goto k
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eh = hu + bf<<2
	if z == eg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(eh-4))) = z
	hw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	hx = Fn8667(m, k, hw+1)
	a = m.M
	b = m.StepsLeft
	if hx == 0 {
		goto L
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ei + 1
	hy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(hy+ei<<2))) = 1114112
L:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cj == 0 {
		goto M
	}
	if cj != 25542640 {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = 0
M:
	m.G0 = aq + 16
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ec
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ec
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(base.B2i32(l3 == 63))
	m.StepsLeft = b - 1
	q = Fn8695(m, k, l1)
	a = m.M
	b = m.StepsLeft
	ej = l3 & 1
	if ej != 0 {
		goto az
	}
aA:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if 0 < r {
		goto aB
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return l0
k:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = z
	m.StepsLeft = b - 1
	Fn8668(m, k, aq+4, 2)
	a = m.M
	b = m.StepsLeft
	goto M
au:
	hq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(hq+bf<<2-8)))
	if z < ef {
		goto k
	}
	eg = ef
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(eh-8))) = ee
	hv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = hv - 1
	goto L
ax:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = q
	goto aA
aD:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if iy == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	iz = Fn8705(m, q)
	a = m.M
	b = m.StepsLeft
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if iA == 0 {
		goto N
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c2 = 0
	bz = iB + r<<3
O:
	fd = l0 + 164
	if bz <= 128 {
		goto aE
	}
	m.StepsLeft = b - 1
	c3 = Fn1061(m, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fd))) = c3
	if c3 != 0 {
		bA = c3
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto x
aB:
	bg = l3 & 2
	ck = l3 & 8
	aQ = l3 & 4
	if aQ != 0 {
		goto aF
	}
	if ck == 0 {
		goto aG
	}
	cW = 0
	e8 = z
	cX = z
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	it = *(*int32)(unsafe.Add(a, uint32(is)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(it+cW)))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+4)))
	cY = base.I32_extend16_s(e9)
	if e9&17 != 0 {
		cZ = 0
		goto Q
	}
	if cY&2 != 0 {
		cZ = bx + 6
		goto Q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	cZ = iu
Q:
	iv = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if cY < 0 {
		goto aI
	}
	az = cY >> 5
aJ:
	if az == 0 {
		by = cX
		goto R
	}
	fa = 1
	m.StepsLeft = b - 1
	iw = Fn8681(m, q, cZ, az, fa)
	a = m.M
	b = m.StepsLeft
	if iw < az {
		goto aK
	}
	c0 = cX
aL:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if az <= ix {
		by = c0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = az
	by = c0
R:
	fb = e8 + 1
	if r != fb {
		cW = cW + 4
		e8 = fb
		cX = by
		goto aH
	}
	c1 = by
S:
	if c1&255 != 0 {
		goto aD
	}
	goto aC
aF:
	cl = 0
	cm = z
	ek = z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(hB+cl)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+4)))
	cn = base.I32_extend16_s(el)
	if el&17 != 0 {
		A = 0
		goto T
	}
	if cn&2 != 0 {
		A = bh + 6
		goto T
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	A = hC
T:
	hD = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cn < 0 {
		goto aN
	}
	x = cn >> 5
aO:
	if x == 0 {
		aW = cm
		goto y
	}
	m.StepsLeft = b - 1
	co = Fn8681(m, q, A, x, 1)
	a = m.M
	b = m.StepsLeft
	hE = base.B2i32(x <= co)
	if ck == 0 {
		goto U
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if x <= hF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = x
U:
	if x <= co {
		goto aP
	}
	bi = 1
aQ:
	if x <= co {
		goto aR
	}
	em = 1
aS:
	if em == 0 {
		aW = bi
		goto y
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	en = j + 8
	bj = j + 12
	hG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if t < hG {
		goto l
	}
	cp = 0
	if cp|(base.B2i32(A == cp)&base.B2i32(x != cp)|(0|base.B2i32(x < -1))) != 0 {
		aa = 1
		goto a
	}
	R = 0
	if x == -1 {
		goto aT
	}
	ey = 0
	ez = base.I32_div_s(ey, int32(3))
	if A != 0 {
		goto aU
	}
	T = ey
aV:
	eA = (T - A) >> 1
	if ez < eA {
		goto aW
	}
	cv = eA
aX:
	if cv < 3 {
		goto aY
	}
	at = A
	l = t
	bl = cv
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = at + 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if uint32(B) <= 127 {
		goto aZ
	}
	if uint32(B) <= 2047 {
		goto a0
	}
	if uint32((B - -8192)&65535) <= 63487 {
		goto a1
	}
	eE = bl - 1
	if eE == 0 {
		bm = at
		bn = l
		goto a2
	}
	if B&1024 != 0 {
		goto W
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	if cw&64512 != 56320 {
		goto W
	}
	cx = 63
	cy = 128
	hY = cw&cx | cy
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(hY)
	cz = B<<10 + cw - 56613888
	hZ = int32(uint32(cz)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hZ)
	h0 = int32(uint32(cz)>>6)&cx | cy
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(h0)
	h1 = int32(uint32(cz)>>12)&cx | cy
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(h1)
	eF = 4
	cB = l + eF
	cC = eE
	cD = at + eF
a3:
	eG = 1
	if eG < cC {
		at = cD
		l = cB
		bl = cC - eG
		goto V
	}
	bm = cD
	bn = cB
a2:
	eH = base.I32_div_s(R-bn, int32(3))
	eI = (T - bm) >> 1
	if eH < eI {
		goto a4
	}
	cE = eI
a5:
	if 3 <= cE {
		at = bm
		l = bn
		bl = cE
		goto V
	}
	bo = bm
	cF = bn
a6:
	if uint32(bo) < uint32(T) {
		goto a7
	}
	eP = bo
	eQ = cF
a8:
	au = eQ
	av = eP
	aw = t
m:
	if uint32(T) <= uint32(av) {
		ax = au
		ay = aw
		goto e
	}
	br = av
	aR = aw
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = br + 2
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if uint32(bs) <= 127 {
		cK = aR + 1
		goto z
	}
	if uint32(bs) <= 2047 {
		cK = aR + 2
		goto z
	}
	if bs&63488 != 55296 {
		cK = aR + 3
		goto z
	}
	if bs&1024|base.B2i32(uint32(T) <= uint32(cJ)) != 0 {
		goto X
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	if ih&64512 != 56320 {
		goto X
	}
	eR = 4
	cL = aR + eR
	cM = br + eR
ba:
	if uint32(cM) < uint32(T) {
		br = cM
		aR = cL
		goto a9
	}
	ax = au
	ay = cL
e:
	aV = ax - t + ay
	if en != 0 {
		goto bb
	}
bc:
	if aV < 0 {
		goto l
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 0 < ij {
		goto l
	}
	if aV < t {
		goto bd
	}
	if t == aV {
		goto be
	}
	eY = 15
bf:
	aa = eY
a:
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
l:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e0 == 15 {
		goto bg
	}
	e1 = 0
bh:
	if e0 <= 0 {
		goto bi
	}
	bu = e1
bj:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bu + il
	im = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if bu <= im {
		aW = bi
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bu
	aW = bi
y:
	e2 = ek + 1
	if r != e2 {
		cl = cl + 4
		cm = aW
		ek = e2
		goto aM
	}
	c1 = aW
	goto S
aN:
	x = hD
	goto aO
aP:
	bi = cm
	goto aQ
aR:
	em = bg
	goto aS
n:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if eS == 0 {
		ax = f
		ay = aT
		goto e
	}
	eT = eS
	cN = aS
	aU = aT
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = cN + 2
	bt = eT & 65535
	if uint32(bt) <= 127 {
		cO = aU + 1
		goto A
	}
	if uint32(bt) <= 2047 {
		cO = aU + 2
		goto A
	}
	if bt&63488 != 55296 {
		cO = aU + 3
		goto A
	}
	if bt&1024 != 0 {
		goto Y
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if ii&64512 != 56320 {
		goto Y
	}
	eV = 4
	cP = aU + eV
	cQ = cN + eV
bl:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if eW != 0 {
		eT = eW
		cN = cQ
		aU = cP
		goto bk
	}
	ax = f
	ay = cP
	goto e
aT:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if eo == 0 {
		goto bm
	}
	cq = A
	f = t
	S = eo
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = cq + 2
	bk = S & 65535
	if uint32(bk) <= 127 {
		goto bo
	}
	if uint32(bk) <= 2047 {
		goto bp
	}
	if uint32((S - -8192)&65535) <= 63487 {
		goto bq
	}
	if bk&1024 != 0 {
		goto Z
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if et&64512 != 56320 {
		goto Z
	}
	cr = cq + 4
	J = bk<<10 + et - 56613888
	if uint32(J-1114112) < 4293910528 {
		goto br
	}
	if uint32(J) < 65536 {
		goto bs
	}
	eu = 4
bt:
	cs = eu
bu:
	if R-f < cs {
		aS = cr
		aT = cs
		goto n
	}
	if uint32(J) <= 65535 {
		goto bv
	}
	ct = 63
	cu = 128
	hP = J&ct | cu
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(hP)
	hQ = int32(uint32(J)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(hQ)
	hR = int32(uint32(J)>>6)&ct | cu
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(hR)
	hS = int32(uint32(J)>>12)&ct | cu
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(hS)
	ar = cr
	as = f + 4
o:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if ex != 0 {
		cq = ar
		f = as
		S = ex
		goto bn
	}
	ax = as
	ay = 0
	goto e
bm:
	ax = t
	ay = t
	goto e
bo:
	if !(uint32(R) <= uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
		ar = ah
		as = f + 1
		goto o
	}
	aS = ah
	aT = 1
	goto n
bp:
	ep = 2
	if R-f < ep {
		aS = ah
		aT = ep
		goto n
	}
	hH = S&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(hH)
	hI = int32(uint32(S)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(hI)
	ar = ah
	as = f + 2
	goto o
bq:
	eq = 3
	if R-f < eq {
		aS = ah
		aT = eq
		goto n
	}
	er = 63
	es = 128
	hJ = S&er | es
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(hJ)
	hK = int32(uint32(S)>>6)&er | es
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(hK)
	hL = int32(uint32(S&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(hL)
	ar = ah
	as = f + 3
	goto o
Z:
	aa = 10
	goto a
br:
	cs = 0
	goto bu
bs:
	eu = 3
	goto bt
bv:
	ev = 63
	ew = 128
	hM = J&ev | ew
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(hM)
	hN = int32(uint32(J)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(hN)
	hO = int32(uint32(J)>>6)&ev | ew
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(hO)
	ar = cr
	as = f + 3
	goto o
aU:
	T = A + x<<1
	goto aV
aW:
	cv = ez
	goto aX
aY:
	bo = A
	cF = t
	goto a6
B:
	cB = cA
	cC = bl
	cD = eB
	goto a3
aZ:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(B)
	cA = l + 1
	goto B
a0:
	hT = B&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(hT)
	hU = int32(uint32(B)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hU)
	cA = l + 2
	goto B
a1:
	eC = 63
	eD = 128
	hV = B&eC | eD
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(hV)
	hW = int32(uint32(B)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(hW)
	hX = int32(uint32(B)>>6)&eC | eD
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(hX)
	cA = l + 3
	goto B
W:
	aa = 10
	goto a
a4:
	cE = eH
	goto a5
a7:
	bp = bo
	c = cF
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bp + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if uint32(C) <= 127 {
		goto bx
	}
	if uint32(C) <= 2047 {
		goto by
	}
	if uint32((C - -8192)&65535) <= 63487 {
		goto bz
	}
	if C&1024|base.B2i32(uint32(T) <= uint32(Y)) != 0 {
		goto aa
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if eL&64512 != 56320 {
		goto aa
	}
	bq = bp + 4
	u = C<<10 + eL - 56613888
	if uint32(u-1114112) < 4293910528 {
		goto bA
	}
	if uint32(u) < 65536 {
		goto bB
	}
	eM = 4
bC:
	cG = eM
bD:
	if R-c < cG {
		goto bE
	}
	if uint32(u) <= 2047 {
		goto bF
	}
	if uint32(u) <= 65535 {
		goto bG
	}
	cH = 63
	cI = 128
	ic = u&cH | cI
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ic)
	id = int32(uint32(u)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(id)
	ie = int32(uint32(u)>>6)&cH | cI
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ie)
	ig = int32(uint32(u)>>12)&cH | cI
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ig)
	Z = bq
	ai = c + 4
f:
	if uint32(Z) < uint32(T) {
		bp = Z
		c = ai
		goto bw
	}
	eP = Z
	eQ = ai
	goto a8
bx:
	if !(uint32(R) <= uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		Z = Y
		ai = c + 1
		goto f
	}
	au = c
	av = Y
	aw = 1
	goto m
by:
	if !(R-c < 2) {
		h2 = C&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h2)
		h3 = int32(uint32(C)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h3)
		Z = Y
		ai = c + 2
		goto f
	}
	au = c
	av = Y
	aw = 2
	goto m
bz:
	if !(R-c < 3) {
		eJ = 63
		eK = 128
		h4 = C&eJ | eK
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(h4)
		h5 = int32(uint32(C)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h5)
		h6 = int32(uint32(C)>>6)&eJ | eK
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h6)
		Z = Y
		ai = c + 3
		goto f
	}
	au = c
	av = Y
	aw = 3
	goto m
aa:
	aa = 10
	goto a
bA:
	cG = 0
	goto bD
bB:
	eM = 3
	goto bC
bE:
	au = c
	av = bq
	aw = cG
	goto m
bF:
	h7 = u&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h7)
	h8 = int32(uint32(u)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h8)
	Z = bq
	ai = c + 2
	goto f
bG:
	eN = 63
	eO = 128
	h9 = u&eN | eO
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(h9)
	ia = int32(uint32(u)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ia)
	ib = int32(uint32(u)>>6)&eN | eO
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ib)
	Z = bq
	ai = c + 3
	goto f
z:
	cL = cK
	cM = cJ
	goto ba
X:
	aa = 10
	goto a
A:
	cP = cO
	cQ = eU
	goto bl
Y:
	aa = 10
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(en))) = aV
	goto bc
bd:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(t+aV))) = uint8(eX)
	ik = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ik == -124 {
		aa = eX
		goto a
	}
	goto l
be:
	eY = -124
	goto bf
bg:
	e1 = eZ
	goto bh
bi:
	bu = eZ
	goto bj
aG:
	cR = 0
	e3 = z
	cS = z
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	io = *(*int32)(unsafe.Add(a, uint32(in)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(io+cR)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+4)))
	cT = base.I32_extend16_s(e4)
	if e4&17 != 0 {
		cU = 0
		goto ab
	}
	if cT&2 != 0 {
		cU = bv + 6
		goto ab
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	cU = ip
ab:
	iq = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if cT < 0 {
		goto bI
	}
	bw = cT >> 5
bJ:
	if bw != 0 {
		goto bK
	}
	cV = cS
bL:
	e7 = e3 + 1
	if r != e7 {
		cR = cR + 4
		e3 = e7
		cS = cV
		goto bH
	}
	c1 = cV
	goto S
bI:
	bw = iq
	goto bJ
bK:
	e5 = 1
	m.StepsLeft = b - 1
	ir = Fn8681(m, q, cU, bw, e5)
	a = m.M
	b = m.StepsLeft
	if ir < bw {
		goto bM
	}
	e6 = cS
bN:
	cV = e6
	goto bL
bM:
	e6 = e5
	goto bN
aI:
	az = iv
	goto aJ
aK:
	c0 = fa
	goto aL
N:
	fc = 1
	if aQ == 0 {
		c2 = fc
		bz = r
		goto O
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c2 = fc
	bz = iC + r*5
	goto O
P:
	if c2 == 0 {
		goto bO
	}
	if aQ != 0 {
		goto bP
	}
	aX = bA
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aX
	aY = aX
	bB = aX
	bC = aX
bR:
	fk = l0 + 28
	c4 = l3 & 16
	c5 = l3 & 32
	fl = 0
	s = fl
	K = fl
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = s << 2
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+iE)))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+4)))
	c6 = base.I32_extend16_s(fm)
	if fm&17 != 0 {
		i = 0
		goto ac
	}
	if c6&2 != 0 {
		i = bE + 6
		goto ac
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	i = iF
ac:
	iG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if c6 < 0 {
		goto bT
	}
	n = c6 >> 5
bU:
	m.StepsLeft = b - 1
	c7 = Fn8681(m, q, i, n, 1)
	a = m.M
	b = m.StepsLeft
	fn = 0
	if base.B2i32(n <= c7)|base.B2i32(n <= fn) == fn {
		goto bV
	}
	if aQ == 0 {
		ch = K
		goto ad
	}
	if bg != 0 {
		goto bW
	}
	kr = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(kr+bD))) = 0
	ch = K
ad:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ks != 0 {
		goto bX
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	kv = 255
	*(*uint8)(unsafe.Add(a, uint32(ku+s))) = uint8(kv)
	ap = ch
d:
	hn = s + 1
	if hn != r {
		s = hn
		K = ap
		goto bS
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if kw == 0 {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	ky = Fn8705(m, kx)
	a = m.M
	b = m.StepsLeft
	goto x
aE:
	fe = l0 + 192
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = fe
	bA = fe
	goto P
bO:
	ff = bA + r<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ff
	fg = ff + r
	fh = fg + r
	fi = fh + r
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = fi + r
	aY = fi
	bB = fh
	bC = fg
	goto bR
bP:
	fj = bA + r<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = fj + r
	aX = fj
	goto bQ
bT:
	n = iG
	goto bU
bV:
	if ck == 0 {
		goto ae
	}
	if bg != 0 {
		goto bY
	}
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(s+bC))) = uint8(ft)
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	fu = ft
	fv = iJ
bZ:
	*(*uint8)(unsafe.Add(a, uint32(fv+s))) = uint8(fu)
ae:
	if aQ == 0 {
		am = K
		goto af
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aZ
	y = iK + K
	a0 = iL - K
	fw = j + 8
	bF = j + 12
	iM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if aZ < iM {
		goto p
	}
	a1 = 0
	if base.B2i32(y == a1)&base.B2i32(a0 != a1)|(base.B2i32(i == a1)&base.B2i32(n != a1)|(base.B2i32(a0 < a1)|base.B2i32(n < -1))) != 0 {
		ad = 1
		goto b
	}
	if y != 0 {
		goto b0
	}
	D = 0
b1:
	if n == -1 {
		goto b2
	}
	fH = base.I32_div_s(D-y, int32(3))
	if i != 0 {
		goto b3
	}
	V = 0
b4:
	fI = (V - i) >> 1
	if fH < fI {
		goto b5
	}
	dd = fI
b6:
	if dd < 3 {
		goto b7
	}
	aC = i
	o = y
	bH = dd
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = aC + 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(E) <= 127 {
		goto b8
	}
	if uint32(E) <= 2047 {
		goto b9
	}
	if uint32((E - -8192)&65535) <= 63487 {
		goto ca
	}
	fM = bH - 1
	if fM == 0 {
		bI = aC
		bJ = o
		goto cb
	}
	if E&1024 != 0 {
		goto ah
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	if de&64512 != 56320 {
		goto ah
	}
	df = 63
	dg = 128
	i4 = de&df | dg
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(i4)
	dh = E<<10 + de - 56613888
	i5 = int32(uint32(dh)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(i5)
	i6 = int32(uint32(dh)>>6)&df | dg
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(i6)
	i7 = int32(uint32(dh)>>12)&df | dg
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(i7)
	fN = 4
	dj = o + fN
	dk = fM
	dl = aC + fN
cc:
	fO = 1
	if fO < dk {
		aC = dl
		o = dj
		bH = dk - fO
		goto ag
	}
	bI = dl
	bJ = dj
cb:
	fP = base.I32_div_s(D-bJ, int32(3))
	fQ = (V - bI) >> 1
	if fP < fQ {
		goto cd
	}
	dm = fQ
ce:
	if 3 <= dm {
		aC = bI
		o = bJ
		bH = dm
		goto ag
	}
	bK = bI
	dn = bJ
cf:
	if uint32(bK) < uint32(V) {
		goto cg
	}
	fX = bK
	fY = dn
ch:
	aD = fY
	aE = fX
	aF = aZ
q:
	if uint32(V) <= uint32(aE) {
		aG = aD
		aH = aF
		goto g
	}
	bN = aE
	a2 = aF
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = bN + 2
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if uint32(bO) <= 127 {
		ds = a2 + 1
		goto C
	}
	if uint32(bO) <= 2047 {
		ds = a2 + 2
		goto C
	}
	if bO&63488 != 55296 {
		ds = a2 + 3
		goto C
	}
	if bO&1024|base.B2i32(uint32(V) <= uint32(dr)) != 0 {
		goto ai
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	if jm&64512 != 56320 {
		goto ai
	}
	fZ = 4
	dt = a2 + fZ
	du = bN + fZ
cj:
	if uint32(du) < uint32(V) {
		bN = du
		a2 = dt
		goto ci
	}
	aG = aD
	aH = dt
g:
	a6 = aG - y + aH
	if fw != 0 {
		goto ck
	}
cl:
	if a6 < 0 {
		goto p
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < jo {
		goto p
	}
	if a6 < a0 {
		goto cm
	}
	if a0 == a6 {
		goto cn
	}
	f6 = 15
co:
	ad = f6
b:
	*(*int32)(unsafe.Add(a, uint32(bF))) = ad
p:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	jr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f7 = 0
	js = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if js <= f7 {
		goto cp
	}
	al = f7
cq:
	*(*int32)(unsafe.Add(a, uint32(jq+bD))) = al
	f8 = al + K
	if al == 0 {
		goto cr
	}
	if bg != 0 {
		goto cs
	}
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aY))) = uint8(gg)
	gh = gg
ct:
	gi = gh
	gj = bB
cu:
	*(*uint8)(unsafe.Add(a, uint32(gj+s))) = uint8(gi)
	am = f8
af:
	if ej == 0 {
		ap = am
		goto d
	}
	if c5 == 0 {
		goto D
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(n == 1)|base.B2i32(bQ&64512 != 55296) != 0 {
		N = bQ
		goto aj
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if gk&64512 != 56320 {
		N = bQ
		goto aj
	}
	N = bQ<<10 + gk - 56613888
aj:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if dz != q {
		goto cv
	}
	gl = 0
cw:
	if gl == 0 {
		goto cx
	}
	gw = dz
cy:
	m.StepsLeft = b - 1
	jA = Fn8669(m, gw, N)
	a = m.M
	b = m.StepsLeft
D:
	if c4 == 0 {
		ap = am
		goto d
	}
	gx = i + n<<1
	gy = 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(gx-gy))))
	if base.B2i32(bY&64512 != 56320)|base.B2i32(uint32(n) < uint32(gy)) != 0 {
		O = bY
		goto ak
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(gx-4))))
	if gz&64512 != 55296 {
		O = bY
		goto ak
	}
	O = bY + gz<<10 - 56613888
ak:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if dE != q {
		goto cz
	}
	gA = 0
cA:
	if gA == 0 {
		goto cB
	}
	gK = dE
cC:
	m.StepsLeft = b - 1
	jH = Fn8669(m, gK, O)
	a = m.M
	b = m.StepsLeft
	ap = am
	goto d
bY:
	if c5 != 0 {
		goto cD
	}
cE:
	if c4 == 0 {
		goto ae
	}
	fq = 254
	m.StepsLeft = b - 1
	iI = Fn8706(m, q, i, n, 1)
	a = m.M
	b = m.StepsLeft
	fr = n - iI
	if fq <= fr {
		goto cF
	}
	fs = fr
cG:
	fu = fs
	fv = bC
	goto bZ
cD:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	fo = 254
	if fo <= c7 {
		goto cH
	}
	fp = c7
cI:
	*(*uint8)(unsafe.Add(a, uint32(iH+s))) = uint8(fp)
	goto cE
cH:
	fp = fo
	goto cI
cF:
	fs = fq
	goto cG
b0:
	D = y + a0
	goto b1
r:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if f0 == 0 {
		aG = g
		aH = a4
		goto g
	}
	f1 = f0
	dv = a3
	a5 = a4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = dv + 2
	bP = f1 & 65535
	if uint32(bP) <= 127 {
		dw = a5 + 1
		goto E
	}
	if uint32(bP) <= 2047 {
		dw = a5 + 2
		goto E
	}
	if bP&63488 != 55296 {
		dw = a5 + 3
		goto E
	}
	if bP&1024 != 0 {
		goto al
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(f2))))
	if jn&64512 != 56320 {
		goto al
	}
	f3 = 4
	dx = a5 + f3
	dy = dv + f3
cK:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(dy))))
	if f4 != 0 {
		f1 = f4
		dv = dy
		a5 = dx
		goto cJ
	}
	aG = g
	aH = dx
	goto g
b2:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if fx == 0 {
		goto cL
	}
	c8 = i
	g = y
	U = fx
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = c8 + 2
	bG = U & 65535
	if uint32(bG) <= 127 {
		goto cN
	}
	if uint32(bG) <= 2047 {
		goto cO
	}
	if uint32((U - -8192)&65535) <= 63487 {
		goto cP
	}
	if bG&1024 != 0 {
		goto am
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if fC&64512 != 56320 {
		goto am
	}
	c9 = c8 + 4
	L = bG<<10 + fC - 56613888
	if uint32(L-1114112) < 4293910528 {
		goto cQ
	}
	if uint32(L) < 65536 {
		goto cR
	}
	fD = 4
cS:
	da = fD
cT:
	if D-g < da {
		a3 = c9
		a4 = da
		goto r
	}
	if uint32(L) <= 65535 {
		goto cU
	}
	db = 63
	dc = 128
	iV = L&db | dc
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(iV)
	iW = int32(uint32(L)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(iW)
	iX = int32(uint32(L)>>6)&db | dc
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(iX)
	iY = int32(uint32(L)>>12)&db | dc
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(iY)
	aA = c9
	aB = g + 4
s:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if fG != 0 {
		c8 = aA
		g = aB
		U = fG
		goto cM
	}
	aG = aB
	aH = 0
	goto g
cL:
	aG = y
	aH = aZ
	goto g
cN:
	if !(uint32(D) <= uint32(g)) {
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
		aA = aj
		aB = g + 1
		goto s
	}
	a3 = aj
	a4 = 1
	goto r
cO:
	fy = 2
	if D-g < fy {
		a3 = aj
		a4 = fy
		goto r
	}
	iN = U&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(iN)
	iO = int32(uint32(U)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(iO)
	aA = aj
	aB = g + 2
	goto s
cP:
	fz = 3
	if D-g < fz {
		a3 = aj
		a4 = fz
		goto r
	}
	fA = 63
	fB = 128
	iP = U&fA | fB
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(iP)
	iQ = int32(uint32(U)>>6)&fA | fB
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(iQ)
	iR = int32(uint32(U&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(iR)
	aA = aj
	aB = g + 3
	goto s
am:
	ad = 10
	goto b
cQ:
	da = 0
	goto cT
cR:
	fD = 3
	goto cS
cU:
	fE = 63
	fF = 128
	iS = L&fE | fF
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(iS)
	iT = int32(uint32(L)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(iT)
	iU = int32(uint32(L)>>6)&fE | fF
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(iU)
	aA = c9
	aB = g + 3
	goto s
b3:
	V = i + n<<1
	goto b4
b5:
	dd = fH
	goto b6
b7:
	bK = i
	dn = y
	goto cf
F:
	dj = di
	dk = bH
	dl = fJ
	goto cc
b8:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	di = o + 1
	goto F
b9:
	iZ = E&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(iZ)
	i0 = int32(uint32(E)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(i0)
	di = o + 2
	goto F
ca:
	fK = 63
	fL = 128
	i1 = E&fK | fL
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(i1)
	i2 = int32(uint32(E)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(i2)
	i3 = int32(uint32(E)>>6)&fK | fL
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(i3)
	di = o + 3
	goto F
ah:
	ad = 10
	goto b
cd:
	dm = fP
	goto ce
cg:
	bL = bK
	d = dn
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bL + 2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if uint32(F) <= 127 {
		goto cW
	}
	if uint32(F) <= 2047 {
		goto cX
	}
	if uint32((F - -8192)&65535) <= 63487 {
		goto cY
	}
	if F&1024|base.B2i32(uint32(V) <= uint32(ab)) != 0 {
		goto an
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if fT&64512 != 56320 {
		goto an
	}
	bM = bL + 4
	v = F<<10 + fT - 56613888
	if uint32(v-1114112) < 4293910528 {
		goto cZ
	}
	if uint32(v) < 65536 {
		goto c0
	}
	fU = 4
c1:
	do = fU
c2:
	if D-d < do {
		goto c3
	}
	if uint32(v) <= 2047 {
		goto c4
	}
	if uint32(v) <= 65535 {
		goto c5
	}
	dp = 63
	dq = 128
	ji = v&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ji)
	jj = int32(uint32(v)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jj)
	jk = int32(uint32(v)>>6)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(jk)
	jl = int32(uint32(v)>>12)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jl)
	ac = bM
	ak = d + 4
h:
	if uint32(ac) < uint32(V) {
		bL = ac
		d = ak
		goto cV
	}
	fX = ac
	fY = ak
	goto ch
cW:
	if !(uint32(D) <= uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
		ac = ab
		ak = d + 1
		goto h
	}
	aD = d
	aE = ab
	aF = 1
	goto q
cX:
	if !(D-d < 2) {
		i8 = F&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i8)
		i9 = int32(uint32(F)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i9)
		ac = ab
		ak = d + 2
		goto h
	}
	aD = d
	aE = ab
	aF = 2
	goto q
cY:
	if !(D-d < 3) {
		fR = 63
		fS = 128
		ja = F&fR | fS
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ja)
		jb = int32(uint32(F)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jb)
		jc = int32(uint32(F)>>6)&fR | fS
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jc)
		ac = ab
		ak = d + 3
		goto h
	}
	aD = d
	aE = ab
	aF = 3
	goto q
an:
	ad = 10
	goto b
cZ:
	do = 0
	goto c2
c0:
	fU = 3
	goto c1
c3:
	aD = d
	aE = bM
	aF = do
	goto q
c4:
	jd = v&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jd)
	je = int32(uint32(v)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(je)
	ac = bM
	ak = d + 2
	goto h
c5:
	fV = 63
	fW = 128
	jf = v&fV | fW
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(jf)
	jg = int32(uint32(v)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jg)
	jh = int32(uint32(v)>>6)&fV | fW
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jh)
	ac = bM
	ak = d + 3
	goto h
C:
	dt = ds
	du = dr
	goto cj
ai:
	ad = 10
	goto b
E:
	dx = dw
	dy = f2
	goto cK
al:
	ad = 10
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(fw))) = a6
	goto cl
cm:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(y+a6))) = uint8(f5)
	jp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if jp == -124 {
		ad = f5
		goto b
	}
	goto p
cn:
	f6 = -124
	goto co
cp:
	al = jr
	goto cq
cr:
	f9 = 255
	*(*uint8)(unsafe.Add(a, uint32(s+aY))) = uint8(f9)
	gh = f9
	goto ct
cs:
	if c5 != 0 {
		goto c6
	}
c7:
	if c4 == 0 {
		am = f8
		goto af
	}
	gd = 254
	m.StepsLeft = b - 1
	jt = Fn8708(m, q, y, al, 1)
	a = m.M
	b = m.StepsLeft
	ge = al - jt
	if gd <= ge {
		goto c8
	}
	gf = ge
c9:
	gi = gf
	gj = aY
	goto cu
c6:
	ga = 254
	m.StepsLeft = b - 1
	gb = Fn8707(m, q, y, al, 1)
	a = m.M
	b = m.StepsLeft
	if ga <= gb {
		goto da
	}
	gc = gb
db:
	*(*uint8)(unsafe.Add(a, uint32(s+bB))) = uint8(gc)
	goto c7
da:
	gc = ga
	goto db
c8:
	gf = gd
	goto c9
cv:
	gl = dz
	goto cw
cx:
	gm = *(*int32)(unsafe.Add(a, uint32(fk)))
	if gm == 0 {
		goto dc
	}
	dB = gm
dd:
	ju = *(*int32)(unsafe.Add(a, uint32(dB)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	m.StepsLeft = b - 1
	jw = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, dB, N)
	a = m.M
	b = m.StepsLeft
	gt = jw
de:
	if gt != 0 {
		goto D
	}
df:
	m.StepsLeft = b - 1
	gu = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	gv = Fn8671(m, gu, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = gv
	gw = gv
	goto cy
dg:
	if 1114111 < N {
		goto df
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(dC)))
	if N < jx {
		bX = 0
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	bT = bS - 1
	gp = 2
	if base.B2i32(bS == gp)|base.B2i32(bS < gp) != 0 {
		bX = bT
		goto G
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dC+bS<<2-8)))
	if jy <= N {
		bX = bT
		goto G
	}
	bU = int32(uint32(bT) >> 1)
	gq = 0
	gr = bT
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC+bU<<2)))
	jz = base.B2i32(N < dD)
	if N < dD {
		goto di
	}
	bV = bU
dj:
	if N < dD {
		goto dk
	}
	bW = gr
dl:
	gs = int32(uint32(bV+bW) >> 1)
	if bV != gs {
		bU = gs
		gq = bV
		gr = bW
		goto dh
	}
	bX = bW
G:
	gt = bX & 1
	goto de
dc:
	bR = q
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bR)+48))
	if dA == 0 {
		goto dg
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dA)+28))
	if gn == 0 {
		bR = dA + 4
		goto dm
	}
	dB = gn
	goto dd
di:
	bV = gq
	goto dj
dk:
	bW = bU
	goto dl
cz:
	gA = dE
	goto cA
cB:
	gB = *(*int32)(unsafe.Add(a, uint32(fk)))
	if gB == 0 {
		goto dn
	}
	dG = gB
do:
	jB = *(*int32)(unsafe.Add(a, uint32(dG)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	m.StepsLeft = b - 1
	jD = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, dG, O)
	a = m.M
	b = m.StepsLeft
	gH = jD
dp:
	if gH != 0 {
		ap = am
		goto d
	}
dq:
	m.StepsLeft = b - 1
	gI = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		ap = am
		goto d
	}
	m.StepsLeft = b - 1
	gJ = Fn8671(m, gI, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = gJ
	gK = gJ
	goto cC
dr:
	if 1114111 < O {
		goto dq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(dH)))
	if O < jE {
		b5 = 0
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	b1 = b0 - 1
	gD = 2
	if base.B2i32(b0 == gD)|base.B2i32(b0 < gD) != 0 {
		b5 = b1
		goto H
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dH+b0<<2-8)))
	if jF <= O {
		b5 = b1
		goto H
	}
	b2 = int32(uint32(b1) >> 1)
	gE = b1
	gF = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH+b2<<2)))
	jG = base.B2i32(O < dI)
	if O < dI {
		goto dt
	}
	b3 = b2
du:
	if O < dI {
		goto dv
	}
	b4 = gE
dw:
	gG = int32(uint32(b3+b4) >> 1)
	if b3 != gG {
		b2 = gG
		gE = b4
		gF = b3
		goto ds
	}
	b5 = b4
H:
	gH = b5 & 1
	goto dp
dn:
	bZ = q
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bZ)+48))
	if dF == 0 {
		goto dr
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dF)+28))
	if gC == 0 {
		bZ = dF + 4
		goto dx
	}
	dG = gC
	goto do
dt:
	b3 = gF
	goto du
dv:
	b4 = b2
	goto dw
bW:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	P = jI + K
	a8 = jJ - K
	gL = j + 8
	b6 = j + 12
	jK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if a7 < jK {
		goto t
	}
	a9 = 0
	if base.B2i32(P == a9)&base.B2i32(a8 != a9)|(base.B2i32(i == a9)&base.B2i32(n != a9)|(base.B2i32(a8 < a9)|base.B2i32(n < -1))) != 0 {
		ag = 1
		goto c
	}
	if P != 0 {
		goto dy
	}
	G = 0
dz:
	if n == -1 {
		goto dA
	}
	gW = base.I32_div_s(G-P, int32(3))
	if i != 0 {
		goto dB
	}
	X = 0
dC:
	gX = (X - i) >> 1
	if gW < gX {
		goto dD
	}
	dO = gX
dE:
	if dO < 3 {
		goto dF
	}
	aK = i
	p = P
	b8 = dO
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = aK + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if uint32(H) <= 127 {
		goto dG
	}
	if uint32(H) <= 2047 {
		goto dH
	}
	if uint32((H - -8192)&65535) <= 63487 {
		goto dI
	}
	g1 = b8 - 1
	if g1 == 0 {
		b9 = aK
		ca = p
		goto dJ
	}
	if H&1024 != 0 {
		goto ap
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(gY))))
	if dP&64512 != 56320 {
		goto ap
	}
	dQ = 63
	dR = 128
	j2 = dP&dQ | dR
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(j2)
	dS = H<<10 + dP - 56613888
	j3 = int32(uint32(dS)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(j3)
	j4 = int32(uint32(dS)>>6)&dQ | dR
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(j4)
	j5 = int32(uint32(dS)>>12)&dQ | dR
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j5)
	g2 = 4
	dU = p + g2
	dV = g1
	dW = aK + g2
dK:
	g3 = 1
	if g3 < dV {
		aK = dW
		p = dU
		b8 = dV - g3
		goto ao
	}
	b9 = dW
	ca = dU
dJ:
	g4 = base.I32_div_s(G-ca, int32(3))
	g5 = (X - b9) >> 1
	if g4 < g5 {
		goto dL
	}
	dX = g5
dM:
	if 3 <= dX {
		aK = b9
		p = ca
		b8 = dX
		goto ao
	}
	cb = b9
	dY = ca
dN:
	if uint32(cb) < uint32(X) {
		goto dO
	}
	hc = cb
	hd = dY
dP:
	aL = hd
	aM = hc
	aN = a7
u:
	if uint32(X) <= uint32(aM) {
		aO = aL
		aP = aN
		goto i
	}
	ce = aM
	ba = aN
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = ce + 2
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if uint32(cf) <= 127 {
		d3 = ba + 1
		goto I
	}
	if uint32(cf) <= 2047 {
		d3 = ba + 2
		goto I
	}
	if cf&63488 != 55296 {
		d3 = ba + 3
		goto I
	}
	if cf&1024|base.B2i32(uint32(X) <= uint32(d2)) != 0 {
		goto aq
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	if kk&64512 != 56320 {
		goto aq
	}
	he = 4
	d4 = ba + he
	d5 = ce + he
dR:
	if uint32(d5) < uint32(X) {
		ce = d5
		ba = d4
		goto dQ
	}
	aO = aL
	aP = d4
i:
	be = aO - P + aP
	if gL != 0 {
		goto dS
	}
dT:
	if be < 0 {
		goto t
	}
	km = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 0 < km {
		goto t
	}
	if be < a8 {
		goto dU
	}
	if a8 == be {
		goto dV
	}
	hl = 15
dW:
	ag = hl
c:
	*(*int32)(unsafe.Add(a, uint32(b6))) = ag
t:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	kp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hm = 0
	kq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if kq <= hm {
		goto dX
	}
	ea = hm
dY:
	*(*int32)(unsafe.Add(a, uint32(ko+bD))) = ea
	ch = ea + K
	goto ad
dy:
	G = P + a8
	goto dz
v:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if hf == 0 {
		aO = h
		aP = bc
		goto i
	}
	hg = hf
	d6 = bb
	bd = bc
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = d6 + 2
	cg = hg & 65535
	if uint32(cg) <= 127 {
		d7 = bd + 1
		goto J
	}
	if uint32(cg) <= 2047 {
		d7 = bd + 2
		goto J
	}
	if cg&63488 != 55296 {
		d7 = bd + 3
		goto J
	}
	if cg&1024 != 0 {
		goto ar
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(hh))))
	if kl&64512 != 56320 {
		goto ar
	}
	hi = 4
	d8 = bd + hi
	d9 = d6 + hi
d0:
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if hj != 0 {
		hg = hj
		d6 = d9
		bd = d8
		goto dZ
	}
	aO = h
	aP = d8
	goto i
dA:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if gM == 0 {
		goto d1
	}
	dJ = i
	h = P
	W = gM
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = dJ + 2
	b7 = W & 65535
	if uint32(b7) <= 127 {
		goto d3
	}
	if uint32(b7) <= 2047 {
		goto d4
	}
	if uint32((W - -8192)&65535) <= 63487 {
		goto d5
	}
	if b7&1024 != 0 {
		goto as
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if gR&64512 != 56320 {
		goto as
	}
	dK = dJ + 4
	Q = b7<<10 + gR - 56613888
	if uint32(Q-1114112) < 4293910528 {
		goto d6
	}
	if uint32(Q) < 65536 {
		goto d7
	}
	gS = 4
d8:
	dL = gS
d9:
	if G-h < dL {
		bb = dK
		bc = dL
		goto v
	}
	if uint32(Q) <= 65535 {
		goto ea
	}
	dM = 63
	dN = 128
	jT = Q&dM | dN
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(jT)
	jU = int32(uint32(Q)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(jU)
	jV = int32(uint32(Q)>>6)&dM | dN
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(jV)
	jW = int32(uint32(Q)>>12)&dM | dN
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(jW)
	aI = dK
	aJ = h + 4
w:
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if gV != 0 {
		dJ = aI
		h = aJ
		W = gV
		goto d2
	}
	aO = aJ
	aP = 0
	goto i
d1:
	aO = P
	aP = a7
	goto i
d3:
	if !(uint32(G) <= uint32(h)) {
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(W)
		aI = an
		aJ = h + 1
		goto w
	}
	bb = an
	bc = 1
	goto v
d4:
	gN = 2
	if G-h < gN {
		bb = an
		bc = gN
		goto v
	}
	jL = W&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(jL)
	jM = int32(uint32(W)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(jM)
	aI = an
	aJ = h + 2
	goto w
d5:
	gO = 3
	if G-h < gO {
		bb = an
		bc = gO
		goto v
	}
	gP = 63
	gQ = 128
	jN = W&gP | gQ
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(jN)
	jO = int32(uint32(W)>>6)&gP | gQ
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(jO)
	jP = int32(uint32(W&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(jP)
	aI = an
	aJ = h + 3
	goto w
as:
	ag = 10
	goto c
d6:
	dL = 0
	goto d9
d7:
	gS = 3
	goto d8
ea:
	gT = 63
	gU = 128
	jQ = Q&gT | gU
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(jQ)
	jR = int32(uint32(Q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(jR)
	jS = int32(uint32(Q)>>6)&gT | gU
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(jS)
	aI = dK
	aJ = h + 3
	goto w
dB:
	X = i + n<<1
	goto dC
dD:
	dO = gW
	goto dE
dF:
	cb = i
	dY = P
	goto dN
K:
	dU = dT
	dV = b8
	dW = gY
	goto dK
dG:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	dT = p + 1
	goto K
dH:
	jX = H&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(jX)
	jY = int32(uint32(H)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(jY)
	dT = p + 2
	goto K
dI:
	gZ = 63
	g0 = 128
	jZ = H&gZ | g0
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(jZ)
	j0 = int32(uint32(H)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(j0)
	j1 = int32(uint32(H)>>6)&gZ | g0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j1)
	dT = p + 3
	goto K
ap:
	ag = 10
	goto c
dL:
	dX = g4
	goto dM
dO:
	cc = cb
	e = dY
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cc + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if uint32(I) <= 127 {
		goto ec
	}
	if uint32(I) <= 2047 {
		goto ed
	}
	if uint32((I - -8192)&65535) <= 63487 {
		goto ee
	}
	if I&1024|base.B2i32(uint32(X) <= uint32(ae)) != 0 {
		goto at
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if g8&64512 != 56320 {
		goto at
	}
	cd = cc + 4
	w = I<<10 + g8 - 56613888
	if uint32(w-1114112) < 4293910528 {
		goto ef
	}
	if uint32(w) < 65536 {
		goto eg
	}
	g9 = 4
eh:
	dZ = g9
ei:
	if G-e < dZ {
		goto ej
	}
	if uint32(w) <= 2047 {
		goto ek
	}
	if uint32(w) <= 65535 {
		goto el
	}
	d0 = 63
	d1 = 128
	kg = w&d0 | d1
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(kg)
	kh = int32(uint32(w)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(kh)
	ki = int32(uint32(w)>>6)&d0 | d1
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ki)
	kj = int32(uint32(w)>>12)&d0 | d1
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(kj)
	af = cd
	ao = e + 4
j:
	if uint32(af) < uint32(X) {
		cc = af
		e = ao
		goto eb
	}
	hc = af
	hd = ao
	goto dP
ec:
	if !(uint32(G) <= uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
		af = ae
		ao = e + 1
		goto j
	}
	aL = e
	aM = ae
	aN = 1
	goto u
ed:
	if !(G-e < 2) {
		j6 = I&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(j6)
		j7 = int32(uint32(I)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j7)
		af = ae
		ao = e + 2
		goto j
	}
	aL = e
	aM = ae
	aN = 2
	goto u
ee:
	if !(G-e < 3) {
		g6 = 63
		g7 = 128
		j8 = I&g6 | g7
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(j8)
		j9 = int32(uint32(I)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j9)
		ka = int32(uint32(I)>>6)&g6 | g7
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ka)
		af = ae
		ao = e + 3
		goto j
	}
	aL = e
	aM = ae
	aN = 3
	goto u
at:
	ag = 10
	goto c
ef:
	dZ = 0
	goto ei
eg:
	g9 = 3
	goto eh
ej:
	aL = e
	aM = cd
	aN = dZ
	goto u
ek:
	kb = w&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(kb)
	kc = int32(uint32(w)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(kc)
	af = cd
	ao = e + 2
	goto j
el:
	ha = 63
	hb = 128
	kd = w&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(kd)
	ke = int32(uint32(w)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ke)
	kf = int32(uint32(w)>>6)&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(kf)
	af = cd
	ao = e + 3
	goto j
I:
	d4 = d3
	d5 = d2
	goto dR
aq:
	ag = 10
	goto c
J:
	d8 = d7
	d9 = hh
	goto d0
ar:
	ag = 10
	goto c
dS:
	*(*int32)(unsafe.Add(a, uint32(gL))) = be
	goto dT
dU:
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(P+be))) = uint8(hk)
	kn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if kn == -124 {
		ag = hk
		goto c
	}
	goto t
dV:
	hl = -124
	goto dW
dX:
	ea = kp
	goto dY
bX:
	ci = 255
	*(*uint8)(unsafe.Add(a, uint32(s+aY))) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(s+bB))) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(s+bC))) = uint8(ci)
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*uint8)(unsafe.Add(a, uint32(kt+s))) = uint8(ci)
	ap = ch
	goto d
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, dA, d, K, dB, bW, L, aX, dC, aY, aZ, bX, k, bY, bZ, q int32
	var b0, N, a0, b1, a1, dD, dE, dF, a2, dG, O, P, b2, dH, Q, b3 int32
	var b4, a3, dI, R, S, b5, T, b6, b7, U, a4, b8, a5, dJ, dK, dL int32
	var a6, dM, V, W, b9, dN, X, ca, cb, a7, dO, Y, Z, cc, aa, cd int32
	var ab, ce, cf, ac, cg, ad, a8, a9, ba, ch, bb, ci, dP, dQ, u, bc int32
	var C, l, c, h, bd, e, dR, ae, dS, cj, af, dT, be, dU, dV, ag int32
	var ck, bf, dW, D, dX, i, ah, dY, dZ, cl, E, bg, cm, F, ai, d0 int32
	var d1, cn, co, cp, cq, d2, bh, aj, bi, bj, cr, d3, d4, cs, ct, cu int32
	var d5, d6, cv, d7, d8, cw, d9, cx, cy, ea, eb, ec, bk, v, n, ak int32
	var al, cz, bl, ed, bm, ee, r, cA, bn, am, cB, G, w, ef, bo, an int32
	var bp, bq, cC, eg, eh, cD, cE, cF, ei, ej, cG, ek, el, cH, x, y int32
	var cI, ao, cJ, cK, cL, cM, cN, br, z, cO, cP, cQ, cR, o, em, bs int32
	var cS, s, ap, bt, cT, bu, en, eo, ep, bv, eq, aq, ar, cU, er, as int32
	var cV, cW, bw, es, at, au, cX, av, cY, bx, aw, by, bz, et, ax, ay int32
	var cZ, eu, az, c0, c1, bA, ev, aA, aB, c2, aC, c3, bB, ew, ex, ey int32
	var c4, H, ez, c5, c6, c7, c8, eA, c9, eB, eC, eD, aD, da, db, bC int32
	var I, bD, dc, aE, eE, eF, eG, eH, eI, eJ, eK, bE, A, bF, aF, bG int32
	var eL, bH, j, B, p, bI, dd, de, aG, bJ, df, bK, eM, eN, eO, bL int32
	var eP, aH, aI, dg, eQ, aJ, dh, di, bM, eR, aK, aL, dj, aM, dk, t int32
	var dl, aN, bN, dm, bO, eS, eT, eU, bP, eV, aO, aP, dn, eW, aQ, do int32
	var dp, bQ, eX, aR, aS, dq, aT, dr, bR, eY, eZ, aU, e0, e1, aV, ds int32
	var bS, e2, bT, e3, J, bU, bV, dt, e4, e5, du, dv, dw, e6, e7, dx int32
	var e8, e9, dy, dz, f, g int32
	_, _, _, _, _, _ = dI, dO, es, ev, eR, eX
	aW = 0
	dA = m.G0
	d = dA - 32
	m.G0 = d
	if l3 == aW {
		goto G
	}
	cf = l0 + 4
	m.StepsLeft = b - 1
	ac = Fn8681(m, cf, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	if l2 == ac {
		f = l2
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	cg = 16
	ad = d + cg
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if l3 != 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if 17 <= a8 {
		goto H
	}
	ba = cg
	ch = ad
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	bb = ba
	ci = ch
J:
	if bb == 0 {
		goto r
	}
	base.MemoryFill(m, ci, int32(0), bb)
r:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	u = l0
	bc = l1
	C = l2
	l = ac
	c = d
	h = ac
	bd = cf
	e = l2 - ac
	dR = ad
	ae = dQ
	dS = base.B2i32(l3 == 1)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dS == 0 {
		goto K
	}
	if ae <= 0 {
		goto s
	}
	af = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)+168))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(dT+af))))
	if be == 255 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)+160))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(dV+af<<2)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	bf = base.I32_extend16_s(ck)
	if ck&17 != 0 {
		D = 0
		goto t
	}
	if bf&2 != 0 {
		D = ag + 6
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	D = dW
t:
	dX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bf < 0 {
		goto M
	}
	i = bf >> 5
N:
	if be != 254 {
		E = be
		goto i
	}
	ah = i - 1
	if i < 2 {
		E = ah
		goto i
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(D+ah<<1))))
	if dY&-1024 != 56320 {
		E = ah
		goto i
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(D+i<<1-4))))
	if dZ&64512 == 55296 {
		goto O
	}
	cl = ah
P:
	E = cl
i:
	if E < l {
		goto Q
	}
	bg = l
R:
	cm = i - bg
	if e < cm {
		goto h
	}
	F = cm
	ai = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = d1 + F
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if co <= cn {
		goto T
	}
	cp = 0
U:
	cq = d0 + (cn - cp)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if d2 != 0 {
		goto d
	}
	bh = h - ai
	aj = bc + bh<<1
	bi = aj
	bj = D
	cr = i + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if d3 != d4 {
		goto d
	}
	cs = 2
	ct = 1
	cu = cr - ct
	if ct < cu {
		bi = bi + cs
		bj = bj + cs
		cr = cu
		goto V
	}
	if bh <= 0 {
		goto u
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(aj-2))))
	if d5&64512 != 55296 {
		goto u
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if d6&64512 == 56320 {
		goto d
	}
u:
	if C-bh <= i {
		goto v
	}
	cv = aj + i<<1
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(cv-2))))
	if d7&64512 != 55296 {
		goto v
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if d8&64512 == 56320 {
		goto d
	}
v:
	if F == e {
		A = C
		goto b
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(cw)
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d9 + cw
d:
	if ai == 0 {
		goto h
	}
	cx = 1
	if F != e {
		F = F + cx
		ai = ai - cx
		goto S
	}
h:
	cy = af + 1
	if cy != ae {
		af = cy
		goto L
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto W
	}
	cN = 1
X:
	if cN != 0 {
		goto Y
	}
	br = bc + h<<1
	if cM != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	z = Fn8681(m, bd, br, e, 1)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto aa
	}
	cO = 0
ab:
	if cO == 0 {
		goto ac
	}
	cP = z
	cQ = z
	cR = e - z
ad:
	l = cQ
	h = cP + h
	e = cR
	goto g
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return f
ae:
	aF = l2
	bG = aW
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	bH = Fn8681(m, eL, l1+bG<<1, aF, 0)
	a = m.M
	b = m.StepsLeft
	if aF == bH {
		f = l2
		g = d
		goto a
	}
	j = bG + bH
	B = l1 + j<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bI = aF - bH
	if base.B2i32(p&64512 != 55296)|base.B2i32(bI < 2) == 0 {
		goto ag
	}
ah:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if de == 0 {
		goto ai
	}
	bK = de
aj:
	eM = *(*int32)(unsafe.Add(a, uint32(bK)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	m.StepsLeft = b - 1
	eO = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, bK, p)
	a = m.M
	b = m.StepsLeft
	dk = eO
ak:
	if dk != 0 {
		goto al
	}
	bR = -1
am:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aU = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+eZ))))
	if e0 == 255 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e1+aU<<2)))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+4)))
	bS = base.I32_extend16_s(ds)
	if ds&17 != 0 {
		bT = 0
		goto w
	}
	if bS&2 != 0 {
		bT = aV + 6
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	bT = e2
w:
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bS < 0 {
		goto ao
	}
	J = bS >> 5
ap:
	if bI < J {
		goto c
	}
	bU = bT
	bV = B
	dt = J + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if e4 != e5 {
		goto c
	}
	du = 2
	dv = 1
	dw = dt - dv
	if dv < dw {
		bU = bU + du
		bV = bV + du
		dt = dw
		goto aq
	}
	if j <= 0 {
		goto x
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	if e6&64512 != 55296 {
		goto x
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if e7&64512 == 56320 {
		goto c
	}
x:
	if l2-j <= J {
		goto ar
	}
	dx = B + J<<1
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(dx-2))))
	if e8&64512 != 55296 {
		goto as
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	if e9&64512 == 56320 {
		goto c
	}
	f = j
	g = d
	goto a
G:
	K = l0 + 4
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bW = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if 0 < bW {
		goto ae
	}
	L = l2
	aX = aW
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	aY = Fn8681(m, dC, l1+aX<<1, L, 0)
	a = m.M
	b = m.StepsLeft
	if L == aY {
		f = l2
		g = d
		goto a
	}
	aZ = aX + aY
	bX = l1 + aZ<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = L - aY
	if base.B2i32(k&64512 != 55296)|base.B2i32(bY < 2) != 0 {
		goto y
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2)))
	if bZ&64512 != 56320 {
		goto y
	}
	q = k<<10 + bZ - 56613888
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b0 == 0 {
		goto au
	}
	a1 = b0
av:
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	m.StepsLeft = b - 1
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, a1, q)
	a = m.M
	b = m.StepsLeft
	b6 = dF
aw:
	if b6 != 0 {
		goto z
	}
	ab = -2
A:
	ce = ab + bY
	if ce != 0 {
		L = ce
		aX = aZ - ab
		goto at
	}
	f = l2
	g = d
	goto a
ax:
	ab = -1
	goto A
z:
	f = aZ
	g = d
	goto a
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b7 == 0 {
		goto ay
	}
	a5 = b7
az:
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, a5, k)
	a = m.M
	b = m.StepsLeft
	cd = dL
aA:
	if cd == 0 {
		goto ax
	}
	goto z
aB:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if q < dG {
		T = 0
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = O - 1
	b2 = 2
	if base.B2i32(O == b2)|base.B2i32(O < b2) != 0 {
		T = P
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a2+O<<2-8)))
	if dH <= q {
		T = P
		goto j
	}
	Q = int32(uint32(P) >> 1)
	b3 = 0
	b4 = P
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+Q<<2)))
	dI = base.B2i32(q < a3)
	if q < a3 {
		goto aD
	}
	R = Q
aE:
	if q < a3 {
		goto aF
	}
	S = b4
aG:
	b5 = int32(uint32(R+S) >> 1)
	if R != b5 {
		Q = b5
		b3 = R
		b4 = S
		goto aC
	}
	T = S
j:
	b6 = T & 1
	goto aw
au:
	N = K
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if a0 == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	if b1 == 0 {
		N = a0 + 4
		goto aH
	}
	a1 = b1
	goto av
aI:
	if q <= 1114111 {
		goto aB
	}
	ab = -2
	goto A
aD:
	R = b3
	goto aE
aF:
	S = Q
	goto aG
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if k < dM {
		aa = 0
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = V - 1
	b9 = 2
	if base.B2i32(V == b9)|base.B2i32(V < b9) != 0 {
		aa = W
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(a6+V<<2-8)))
	if dN <= k {
		aa = W
		goto k
	}
	X = int32(uint32(W) >> 1)
	ca = 0
	cb = W
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+X<<2)))
	dO = base.B2i32(k < a7)
	if k < a7 {
		goto aL
	}
	Y = X
aM:
	if k < a7 {
		goto aN
	}
	Z = cb
aO:
	cc = int32(uint32(Y+Z) >> 1)
	if Y != cc {
		X = cc
		ca = Y
		cb = Z
		goto aK
	}
	aa = Z
k:
	cd = aa & 1
	goto aA
ay:
	U = K
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if a4 == 0 {
		goto aJ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	if b8 == 0 {
		U = a4 + 4
		goto aP
	}
	a5 = b8
	goto az
aL:
	Y = ca
	goto aM
aN:
	Z = X
	goto aO
H:
	m.StepsLeft = b - 1
	a9 = Fn1061(m, a8)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = a9
		ba = a8
		ch = a9
		goto I
	}
	bb = 0
	ci = ad
	goto J
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(bF == dR)|base.B2i32(bF == 25542640) != 0 {
		f = A
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	f = A
	g = c
	goto a
b:
	goto aQ
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = db
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = bC + 1
	if da <= I {
		goto aS
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bC+aD+1))))
	if eH == 0 {
		bC = I
		goto aR
	}
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aD))) = uint8(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK - 1
	bE = I - eJ
aT:
	l = 0
	h = bE + h
	e = e - bE
	goto g
Z:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if base.B2i32(o&64512 == 55296)&base.B2i32(2 <= e) == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(br)+2)))
	if cS&64512 != 56320 {
		bx = bs
		goto B
	}
	s = o<<10 + cS - 56613888
	if bs == 0 {
		goto aV
	}
	bu = bs
aW:
	en = *(*int32)(unsafe.Add(a, uint32(bu)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+8))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, bu, s)
	a = m.M
	b = m.StepsLeft
	cY = ep
aX:
	if cY == 0 {
		goto e
	}
	H = 2
aY:
	if e == H {
		A = C
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = ez + H
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 <= c5 {
		goto aZ
	}
	c7 = 0
a0:
	c8 = c5 - c7
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = c8 + eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if eB != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8
	l = 0
	h = H + h
	e = e - H
	goto g
C:
	if cJ|ao == 0 {
		goto s
	}
	cK = 0
	cL = e - ao
	if cL == cK {
		A = C
		goto b
	}
	cP = ao
	cQ = cK
	cR = cL
	goto ad
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(u)+168))
	eb = *(*int32)(unsafe.Add(a, uint32(u)+160))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bk = 0
	v = bk
	n = bk
	ak = bk
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ec+ak<<2)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	bl = base.I32_extend16_s(cz)
	if cz&17 != 0 {
		bm = 0
		goto D
	}
	if bl&2 != 0 {
		bm = al + 6
		goto D
	}
	ed = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bm = ed
D:
	ee = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if bl < 0 {
		goto a5
	}
	r = bl >> 5
a6:
	if r == 0 {
		x = v
		y = n
		goto f
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak+ea))))
	if 253 < uint32(cA) {
		goto a7
	}
	bn = cA
a8:
	if bn < l {
		goto a9
	}
	am = l
ba:
	cB = r - am
	if base.B2i32(e < cB)|base.B2i32(am < n) != 0 {
		x = v
		y = n
		goto f
	}
	G = cB
	w = am
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = base.B2i32(n < w)
	if base.B2i32(ef == 0)&base.B2i32(G <= v) != 0 {
		goto l
	}
	bo = h - w
	an = bc + bo<<1
	bp = an
	bq = bm
	cC = r + 1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if eg != eh {
		goto l
	}
	cD = 2
	cE = 1
	cF = cC - cE
	if cE < cF {
		bp = bp + cD
		bq = bq + cD
		cC = cF
		goto bc
	}
	if bo <= 0 {
		goto E
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(an-2))))
	if ei&64512 != 55296 {
		goto E
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ej&64512 == 56320 {
		goto l
	}
E:
	if C-bo <= r {
		goto m
	}
	cG = an + r<<1
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(cG-2))))
	if ek&64512 != 55296 {
		goto m
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if el&64512 != 56320 {
		goto m
	}
l:
	if e <= G {
		x = v
		y = n
		goto f
	}
	cH = 1
	if n < w {
		G = G + cH
		w = w - cH
		goto bb
	}
	x = v
	y = n
f:
	cI = ak + 1
	if cI != ae {
		v = x
		n = y
		ak = cI
		goto a4
	}
	ao = x
	cJ = base.B2i32(y != 0)
	goto C
K:
	if 0 < ae {
		goto a3
	}
	cj = 0
	ao = cj
	cJ = cj
	goto C
M:
	i = dX
	goto N
O:
	cl = i - 2
	goto P
Q:
	bg = E
	goto R
T:
	cp = co
	goto U
a5:
	r = ee
	goto a6
a7:
	bn = r
	goto a8
a9:
	am = bn
	goto ba
bd:
	x = G
	y = w
	goto f
m:
	goto bd
W:
	cN = l
	goto X
Y:
	if cM != 0 {
		goto e
	}
	A = h
	goto b
aa:
	cO = base.B2i32(z != e)
	goto ab
ac:
	A = z + h
	goto b
B:
	if bx == 0 {
		goto be
	}
	bB = bx
bf:
	ew = *(*int32)(unsafe.Add(a, uint32(bB)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	m.StepsLeft = b - 1
	ey = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, bB, o)
	a = m.M
	b = m.StepsLeft
	c4 = ey
bg:
	if c4 == 0 {
		goto e
	}
	H = 1
	goto aY
aU:
	em = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bx = em
	goto B
bh:
	if 1114111 < s {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if s < eq {
		av = 0
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = aq - 1
	cU = 2
	if base.B2i32(aq == cU)|base.B2i32(aq < cU) != 0 {
		av = ar
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bv+aq<<2-8)))
	if er <= s {
		av = ar
		goto n
	}
	as = int32(uint32(ar) >> 1)
	cV = 0
	cW = ar
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv+as<<2)))
	es = base.B2i32(s < bw)
	if s < bw {
		goto bj
	}
	at = as
bk:
	if s < bw {
		goto bl
	}
	au = cW
bm:
	cX = int32(uint32(at+au) >> 1)
	if at != cX {
		as = cX
		cV = at
		cW = au
		goto bi
	}
	av = au
n:
	cY = av & 1
	goto aX
aV:
	ap = bd
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if bt == 0 {
		goto bh
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if cT == 0 {
		ap = bt + 4
		goto bn
	}
	bu = cT
	goto aW
bj:
	at = cV
	goto bk
bl:
	au = as
	goto bm
be:
	aw = bd
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if by == 0 {
		goto bp
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(by)+28))
	if c3 == 0 {
		aw = by + 4
		goto bo
	}
	bB = c3
	goto bf
bp:
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if o < et {
		aC = 0
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = ax - 1
	cZ = 2
	if base.B2i32(ax == cZ)|base.B2i32(ax < cZ) != 0 {
		aC = ay
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bz+ax<<2-8)))
	if eu <= o {
		aC = ay
		goto o
	}
	az = int32(uint32(ay) >> 1)
	c0 = 0
	c1 = ay
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz+az<<2)))
	ev = base.B2i32(o < bA)
	if o < bA {
		goto br
	}
	aA = az
bs:
	if o < bA {
		goto bt
	}
	aB = c1
bu:
	c2 = int32(uint32(aA+aB) >> 1)
	if aA != c2 {
		az = c2
		c0 = aA
		c1 = aB
		goto bq
	}
	aC = aB
o:
	c4 = aC & 1
	goto bg
br:
	aA = c0
	goto bs
bt:
	aB = az
	goto bu
aZ:
	c7 = c6
	goto a0
a1:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eD - 1
	goto a2
aS:
	bD = -1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = 1
	aE = bD + dc
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aD+dc))))
	if eE == 0 {
		bD = aE
		goto bv
	}
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aD))) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eG - 1
	bE = da - db + aE
	goto aT
bw:
	f = l2
	g = d
	goto a
bx:
	t = p<<10 + dd - 56613888
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dl == 0 {
		goto by
	}
	bO = dl
bz:
	eS = *(*int32)(unsafe.Add(a, uint32(bO)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	m.StepsLeft = b - 1
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, bO, t)
	a = m.M
	b = m.StepsLeft
	dr = eU
bA:
	if dr == 0 {
		goto F
	}
	f = j
	g = d
	goto a
ag:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if dd&64512 == 56320 {
		goto bx
	}
	goto ah
bB:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if p < eP {
		aM = 0
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aI = aH - 1
	dg = 2
	if base.B2i32(aH == dg)|base.B2i32(aH < dg) != 0 {
		aM = aI
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bL+aH<<2-8)))
	if eQ <= p {
		aM = aI
		goto p
	}
	aJ = int32(uint32(aI) >> 1)
	dh = 0
	di = aI
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL+aJ<<2)))
	eR = base.B2i32(p < bM)
	if p < bM {
		goto bD
	}
	aK = aJ
bE:
	if p < bM {
		goto bF
	}
	aL = di
bG:
	dj = int32(uint32(aK+aL) >> 1)
	if aK != dj {
		aJ = dj
		dh = aK
		di = aL
		goto bC
	}
	aM = aL
p:
	dk = aM & 1
	goto ak
ai:
	aG = K
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+48))
	if bJ == 0 {
		goto bB
	}
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	if df == 0 {
		aG = bJ + 4
		goto bH
	}
	bK = df
	goto aj
bD:
	aK = dh
	goto bE
bF:
	aL = aJ
	goto bG
al:
	f = j
	g = d
	goto a
F:
	bR = -2
	goto am
bI:
	if 1114111 < t {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if t < eV {
		aT = 0
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = aO - 1
	dn = 2
	if base.B2i32(aO == dn)|base.B2i32(aO < dn) != 0 {
		aT = aP
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bP+aO<<2-8)))
	if eW <= t {
		aT = aP
		goto q
	}
	aQ = int32(uint32(aP) >> 1)
	do = 0
	dp = aP
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+aQ<<2)))
	eX = base.B2i32(t < bQ)
	if t < bQ {
		goto bK
	}
	aR = aQ
bL:
	if t < bQ {
		goto bM
	}
	aS = dp
bN:
	dq = int32(uint32(aR+aS) >> 1)
	if aR != dq {
		aQ = dq
		do = aR
		dp = aS
		goto bJ
	}
	aT = aS
q:
	dr = aT & 1
	goto bA
by:
	aN = K
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if bN == 0 {
		goto bI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	if dm == 0 {
		aN = bN + 4
		goto bO
	}
	bO = dm
	goto bz
bK:
	aR = do
	goto bL
bM:
	aS = aQ
	goto bN
bP:
	dz = bR + bI
	if dz != 0 {
		aF = dz
		bG = j - bR
		goto af
	}
	goto bw
c:
	dy = aU + 1
	if dy != bW {
		aU = dy
		goto an
	}
	goto bP
ao:
	J = e3
	goto ap
ar:
	f = j
	g = d
	goto a
as:
	f = j
	g = d
	goto a
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, dB, c, G, dC, bL, bM, dD, bN, s, bO, bP, i, bQ, n, bR int32
	var H, aN, bS, aO, dE, dF, dG, aP, dH, I, J, bT, dI, K, bU, bV int32
	var aQ, dJ, L, N, bW, O, bX, bY, P, aR, bZ, aS, dK, dL, dM, aT int32
	var dN, Q, R, b0, dO, S, b1, b2, aU, dP, T, U, b3, V, b4, aV int32
	var b5, W, aW, b6, X, aX, aY, aZ, b7, a0, b8, dQ, dR, z, dS, b9 int32
	var ca, d, h, cb, Y, a1, dT, dU, Z, cc, a2, dV, A, dW, o, cd int32
	var dX, dY, ce, a3, a4, a5, cf, t, a6, cg, dZ, ch, ci, cj, ck, d0 int32
	var a7, aa, a8, a9, cl, d1, d2, cm, cn, co, d3, d4, cp, d5, d6, cq int32
	var d7, cr, cs, d8, d9, ba, j, u, ab, ac, ct, bb, ea, bc, eb, p int32
	var cu, bd, ad, cv, v, B, ec, be, ae, bf, bg, cw, ed, ee, cx, cy int32
	var cz, ef, eg, cA, eh, ei, cB, w, x, cC, bh, cD, cE, cF, cG, cH int32
	var C, cI, cJ, cK, k, ej, bi, cL, q, af, bj, cM, bk, ek, el, em int32
	var bl, en, ag, ah, cN, eo, ai, cO, cP, bm, ep, aj, ak, cQ, al, cR int32
	var bn, am, bo, bp, eq, an, ao, cS, er, ap, cT, cU, bq, es, aq, ar int32
	var cV, as, cW, br, et, eu, ev, cX, at, ew, cY, cZ, c0, c1, ex, c2 int32
	var ey, ez, eA, au, c3, c4, bs, D, bt, c5, av, eB, eC, eD, eE, eF int32
	var eG, eH, c6, E, eI, bu, bv, aw, c7, c8, eJ, c9, g, bw, da, db int32
	var l, dc, dd, ax, bx, de, by, eK, eL, eM, bz, eN, ay, az, df, eO int32
	var aA, dg, dh, bA, eP, aB, aC, di, aD, dj, r, dk, aE, bB, dl, bC int32
	var eQ, eR, eS, bD, eT, aF, aG, dm, eU, aH, dn, do, bE, eV, aI, aJ int32
	var dp, aK, dq, dr, eW, eX, aL, eY, eZ, aM, ds, bF, e0, bG, e1, F int32
	var dt, bH, bI, bJ, bK, du, e2, e3, dv, dw, dx, e4, e5, e6, e7, dy int32
	var dz, dA, e, f int32
	_, _, _, _, _, _ = dJ, dP, ep, es, eP, eV
	y = 0
	dB = m.G0
	c = dB - 32
	m.G0 = c
	if l3 == y {
		goto G
	}
	W = l0 + 4
	m.StepsLeft = b - 1
	aW = Fn8706(m, W, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		e = y
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	b6 = 16
	X = c + b6
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if l3 != 1 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if 17 <= aX {
		goto H
	}
	aZ = b6
	b7 = X
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	a0 = aZ
	b8 = b7
J:
	if a0 == 0 {
		goto q
	}
	base.MemoryFill(m, b8, int32(0), a0)
q:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	z = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if dS != 0 {
		goto K
	}
	b9 = 0
L:
	ca = dQ + b9
	d = aW
	h = l2 - aW
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(l3 == 1) == 0 {
		goto M
	}
	if z <= 0 {
		goto r
	}
	Y = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ca))))
	if a1 == 255 {
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(dU+Y<<2)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	a2 = base.I32_extend16_s(cc)
	if cc&17 != 0 {
		A = 0
		goto s
	}
	if a2&2 != 0 {
		A = Z + 6
		goto s
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	A = dV
s:
	dW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a2 < 0 {
		goto O
	}
	o = a2 >> 5
P:
	if a1 == 254 {
		goto Q
	}
	a4 = a1
R:
	if a4 < h {
		goto S
	}
	a5 = h
T:
	cf = o - a5
	if d < cf {
		goto h
	}
	t = cf
	a6 = a5
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = dZ + t
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ci <= ch {
		goto V
	}
	cj = 0
W:
	ck = cg + (ch - cj)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if d0 != 0 {
		goto e
	}
	a7 = d - t
	aa = l1 + a7<<1
	a8 = aa
	a9 = A
	cl = o + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if d1 != d2 {
		goto e
	}
	cm = 2
	cn = 1
	co = cl - cn
	if cn < co {
		a8 = a8 + cm
		a9 = a9 + cm
		cl = co
		goto X
	}
	if a7 <= 0 {
		goto t
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aa-2))))
	if d3&64512 != 55296 {
		goto t
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if d4&64512 == 56320 {
		goto e
	}
t:
	if l2-a7 <= o {
		goto u
	}
	cp = aa + o<<1
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(cp-2))))
	if d5&64512 != 55296 {
		goto u
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if d6&64512 == 56320 {
		goto e
	}
u:
	if d == t {
		goto Y
	}
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cq)
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7 + cq
e:
	if a6 == 0 {
		goto h
	}
	cr = 1
	if d != t {
		t = t + cr
		a6 = a6 - cr
		goto U
	}
h:
	cs = Y + 1
	if cs != z {
		Y = cs
		goto N
	}
r:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = 0
	if base.B2i32(h == cH)&base.B2i32(l2 != d) == cH {
		goto Z
	}
	if cG == 0 {
		goto aa
	}
	cJ = l1 + d<<1
	cK = 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(cJ-cK))))
	if base.B2i32(k&64512 == 56320)&base.B2i32(cK <= d) == 0 {
		goto ab
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cJ-4))))
	if cL&64512 != 55296 {
		bn = bi
		goto v
	}
	q = k + cL<<10 - 56613888
	if bi == 0 {
		goto ac
	}
	bk = bi
ad:
	ek = *(*int32)(unsafe.Add(a, uint32(bk)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bk, q)
	a = m.M
	b = m.StepsLeft
	cR = em
ae:
	if cR == 0 {
		goto f
	}
	at = 2
af:
	if d == at {
		goto ag
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = ew + at
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cZ <= cY {
		goto ah
	}
	c0 = 0
ai:
	c1 = cY - c0
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = c1 + ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if ey != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	d = d - at
	h = 0
	goto d
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
al:
	c7 = l2
	c8 = y
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	c9 = 0
	m.StepsLeft = b - 1
	g = Fn8706(m, eJ, l1, c7, c9)
	a = m.M
	b = m.StepsLeft
	if g == c9 {
		e = c8
		f = c
		goto a
	}
	bw = l1 + g<<1
	da = 2
	db = bw - da
	l = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if base.B2i32(l&64512 != 56320)|base.B2i32(g < da) == 0 {
		goto an
	}
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dd == 0 {
		goto ap
	}
	by = dd
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(by)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	m.StepsLeft = b - 1
	eM = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, by, l)
	a = m.M
	b = m.StepsLeft
	dj = eM
ar:
	if dj != 0 {
		goto as
	}
	dr = -1
at:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aL = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aL+eX))))
	if eY == 255 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(eZ+aL<<2)))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+4)))
	bF = base.I32_extend16_s(ds)
	if ds&17 != 0 {
		bG = 0
		goto w
	}
	if bF&2 != 0 {
		bG = aM + 6
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bG = e0
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bF < 0 {
		goto av
	}
	F = bF >> 5
aw:
	if g < F {
		goto b
	}
	dt = 1
	bH = g - F
	bI = l1 + bH<<(uint(dt)%32)
	bJ = bG
	bK = bI
	du = F + dt
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if e2 != e3 {
		goto b
	}
	dv = 2
	dw = 1
	dx = du - dw
	if dw < dx {
		bJ = bJ + dv
		bK = bK + dv
		du = dx
		goto ax
	}
	if bH <= 0 {
		goto x
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bI-2))))
	if e4&64512 != 55296 {
		goto x
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if e5&64512 == 56320 {
		goto b
	}
x:
	if l2-bH <= F {
		goto ay
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if e6&64512 != 55296 {
		goto az
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if e7&64512 == 56320 {
		goto b
	}
	e = g
	f = c
	goto a
G:
	G = l0 + 4
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if 0 < bL {
		goto al
	}
	bM = l2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	bN = 0
	m.StepsLeft = b - 1
	s = Fn8706(m, dD, l1, bM, bN)
	a = m.M
	b = m.StepsLeft
	if s == bN {
		e = y
		f = c
		goto a
	}
	bO = l1 + s<<1
	bP = 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bO-bP))))
	if base.B2i32(i&64512 != 56320)|base.B2i32(s < bP) != 0 {
		goto y
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bO-4))))
	if bQ&64512 != 55296 {
		goto y
	}
	n = i + bQ<<10 - 56613888
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bR == 0 {
		goto aB
	}
	aO = bR
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, aO, n)
	a = m.M
	b = m.StepsLeft
	bX = dG
aD:
	if bX != 0 {
		goto aE
	}
	aV = -2
z:
	b5 = aV + s
	if b5 != 0 {
		bM = b5
		goto aA
	}
	e = y
	f = c
	goto a
y:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bY == 0 {
		goto aF
	}
	aS = bY
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	m.StepsLeft = b - 1
	dM = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, aS, i)
	a = m.M
	b = m.StepsLeft
	b4 = dM
aH:
	if b4 != 0 {
		goto aI
	}
	aV = -1
	goto z
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if n < dH {
		O = 0
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = I - 1
	bT = 2
	if base.B2i32(I == bT)|base.B2i32(I < bT) != 0 {
		O = J
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aP+I<<2-8)))
	if dI <= n {
		O = J
		goto i
	}
	K = int32(uint32(J) >> 1)
	bU = 0
	bV = J
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+K<<2)))
	dJ = base.B2i32(n < aQ)
	if n < aQ {
		goto aL
	}
	L = K
aM:
	if n < aQ {
		goto aN
	}
	N = bV
aO:
	bW = int32(uint32(L+N) >> 1)
	if L != bW {
		K = bW
		bU = L
		bV = N
		goto aK
	}
	O = N
i:
	bX = O & 1
	goto aD
aB:
	H = G
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if aN == 0 {
		goto aQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if bS == 0 {
		H = aN + 4
		goto aP
	}
	aO = bS
	goto aC
aQ:
	if n <= 1114111 {
		goto aJ
	}
	aV = -2
	goto z
aL:
	L = bU
	goto aM
aN:
	N = K
	goto aO
aE:
	e = s
	f = c
	goto a
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if i < dN {
		V = 0
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = Q - 1
	b0 = 2
	if base.B2i32(Q == b0)|base.B2i32(Q < b0) != 0 {
		V = R
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aT+Q<<2-8)))
	if dO <= i {
		V = R
		goto j
	}
	S = int32(uint32(R) >> 1)
	b1 = 0
	b2 = R
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT+S<<2)))
	dP = base.B2i32(i < aU)
	if i < aU {
		goto aT
	}
	T = S
aU:
	if i < aU {
		goto aV
	}
	U = b2
aW:
	b3 = int32(uint32(T+U) >> 1)
	if T != b3 {
		S = b3
		b1 = T
		b2 = U
		goto aS
	}
	V = U
j:
	b4 = V & 1
	goto aH
aF:
	P = G
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if aR == 0 {
		goto aR
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	if bZ == 0 {
		P = aR + 4
		goto aX
	}
	aS = bZ
	goto aG
aT:
	T = b1
	goto aU
aV:
	U = S
	goto aW
aI:
	e = s
	f = c
	goto a
H:
	m.StepsLeft = b - 1
	aY = Fn1061(m, aX)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = aY
		aZ = aX
		b7 = aY
		goto I
	}
	a0 = 0
	b8 = X
	goto J
K:
	b9 = z
	goto L
A:
	if base.B2i32(X == aw)|base.B2i32(aw == 25542640) != 0 {
		e = bu
		f = bv
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	e = bu
	f = bv
	goto a
aY:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = E
	bv = c
	aw = eI
	goto A
c:
	goto aY
B:
	if cD|bh == 0 {
		goto r
	}
	cE = 0
	cF = d - bh
	if cF != 0 {
		d = cF
		h = cE
		goto d
	}
	E = cE
	goto c
aZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	ba = 0
	j = ba
	u = ba
	ab = ba
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d9+ab<<2)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	bb = base.I32_extend16_s(ct)
	if ct&17 != 0 {
		bc = 0
		goto C
	}
	if bb&2 != 0 {
		bc = ac + 6
		goto C
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bc = ea
C:
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bb < 0 {
		goto a1
	}
	p = bb >> 5
a2:
	if p == 0 {
		w = j
		x = u
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ca))))
	if 253 < uint32(cu) {
		goto a3
	}
	bd = cu
a4:
	if bd < h {
		goto a5
	}
	ad = h
a6:
	cv = p - ad
	if base.B2i32(d < cv)|base.B2i32(ad < j) != 0 {
		w = j
		x = u
		goto g
	}
	v = cv
	B = ad
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = base.B2i32(j < B)
	if base.B2i32(ec == 0)&base.B2i32(v <= u) != 0 {
		goto k
	}
	be = d - v
	ae = l1 + be<<1
	bf = ae
	bg = bc
	cw = p + 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if ed != ee {
		goto k
	}
	cx = 2
	cy = 1
	cz = cw - cy
	if cy < cz {
		bf = bf + cx
		bg = bg + cx
		cw = cz
		goto a8
	}
	if be <= 0 {
		goto D
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ae-2))))
	if ef&64512 != 55296 {
		goto D
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if eg&64512 == 56320 {
		goto k
	}
D:
	if l2-be <= p {
		goto l
	}
	cA = ae + p<<1
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(cA-2))))
	if eh&64512 != 55296 {
		goto l
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if ei&64512 != 56320 {
		goto l
	}
k:
	if d <= v {
		w = j
		x = u
		goto g
	}
	cB = 1
	if j < B {
		v = v + cB
		B = B - cB
		goto a7
	}
	w = j
	x = u
g:
	cC = ab + 1
	if cC != z {
		j = w
		u = x
		ab = cC
		goto a0
	}
	bh = x
	cD = base.B2i32(w != 0)
	goto B
M:
	if 0 < z {
		goto aZ
	}
	cb = 0
	bh = cb
	cD = cb
	goto B
O:
	o = dW
	goto P
Q:
	cd = -1
	if o == 1 {
		a3 = cd
		goto E
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if dX&-1024 != 55296 {
		a3 = cd
		goto E
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	if dY&64512 == 56320 {
		goto a9
	}
	ce = -1
ba:
	a3 = ce
E:
	a4 = a3 + o
	goto R
a9:
	ce = -2
	goto ba
S:
	a5 = a4
	goto T
V:
	cj = ci
	goto W
Y:
	bu = 0
	bv = c
	aw = cg
	goto A
a1:
	p = eb
	goto a2
a3:
	bd = p
	goto a4
a5:
	ad = bd
	goto a6
bb:
	w = B
	x = v
	goto g
l:
	goto bb
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = c4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = bs + 1
	if c3 <= D {
		goto bd
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bs+au+1))))
	if eE == 0 {
		bs = D
		goto bc
	}
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(D+au))) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eH - 1
	c6 = D - eG
be:
	d = d - c6
	h = 0
	goto d
Z:
	if cG != 0 {
		goto f
	}
	E = d
	goto c
aa:
	m.StepsLeft = b - 1
	C = Fn8706(m, W, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		E = C
		goto c
	}
	cI = d - C
	if cI != 0 {
		d = C
		h = cI
		goto d
	}
	E = C
	goto c
v:
	if bn == 0 {
		goto bf
	}
	br = bn
bg:
	et = *(*int32)(unsafe.Add(a, uint32(br)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+8))
	m.StepsLeft = b - 1
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, br, k)
	a = m.M
	b = m.StepsLeft
	cX = ev
bh:
	if cX == 0 {
		goto f
	}
	at = 1
	goto af
ab:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bn = ej
	goto v
bi:
	if 1114111 < q {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(af)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bl)))
	if q < en {
		al = 0
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ah = ag - 1
	cN = 2
	if base.B2i32(ag == cN)|base.B2i32(ag < cN) != 0 {
		al = ah
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bl+ag<<2-8)))
	if eo <= q {
		al = ah
		goto m
	}
	ai = int32(uint32(ah) >> 1)
	cO = 0
	cP = ah
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+ai<<2)))
	ep = base.B2i32(q < bm)
	if q < bm {
		goto bk
	}
	aj = ai
bl:
	if q < bm {
		goto bm
	}
	ak = cP
bn:
	cQ = int32(uint32(aj+ak) >> 1)
	if aj != cQ {
		ai = cQ
		cO = aj
		cP = ak
		goto bj
	}
	al = ak
m:
	cR = al & 1
	goto ae
ac:
	af = W
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if bj == 0 {
		goto bi
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	if cM == 0 {
		af = bj + 4
		goto bo
	}
	bk = cM
	goto ad
bk:
	aj = cO
	goto bl
bm:
	ak = ai
	goto bn
bf:
	am = W
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if bo == 0 {
		goto bq
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	if cW == 0 {
		am = bo + 4
		goto bp
	}
	br = cW
	goto bg
bq:
	bp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if k < eq {
		as = 0
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = an - 1
	cS = 2
	if base.B2i32(an == cS)|base.B2i32(an < cS) != 0 {
		as = ao
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bp+an<<2-8)))
	if er <= k {
		as = ao
		goto n
	}
	ap = int32(uint32(ao) >> 1)
	cT = 0
	cU = ao
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+ap<<2)))
	es = base.B2i32(k < bq)
	if k < bq {
		goto bs
	}
	aq = ap
bt:
	if k < bq {
		goto bu
	}
	ar = cU
bv:
	cV = int32(uint32(aq+ar) >> 1)
	if aq != cV {
		ap = cV
		cT = aq
		cU = ar
		goto br
	}
	as = ar
n:
	cX = as & 1
	goto bh
bs:
	aq = cT
	goto bt
bu:
	ar = ap
	goto bv
ag:
	E = 0
	goto c
ah:
	c0 = cZ
	goto ai
aj:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eA - 1
	goto ak
bd:
	bt = -1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = 1
	av = bt + c5
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+au+c5))))
	if eB == 0 {
		bt = av
		goto bw
	}
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(av+au))) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eD - 1
	c6 = c3 - c4 + av
	goto be
bx:
	e = dz
	f = c
	goto a
by:
	r = l + dc<<10 - 56613888
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dk == 0 {
		goto bz
	}
	bC = dk
bA:
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	m.StepsLeft = b - 1
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, bC, r)
	a = m.M
	b = m.StepsLeft
	dq = eS
bB:
	if dq == 0 {
		goto F
	}
	e = g
	f = c
	goto a
an:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bw-4))))
	if dc&64512 == 55296 {
		goto by
	}
	goto ao
bC:
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if l < eN {
		aD = 0
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = ay - 1
	df = 2
	if base.B2i32(ay == df)|base.B2i32(ay < df) != 0 {
		aD = az
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bz+ay<<2-8)))
	if eO <= l {
		aD = az
		goto o
	}
	aA = int32(uint32(az) >> 1)
	dg = 0
	dh = az
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aA<<2)))
	eP = base.B2i32(l < bA)
	if l < bA {
		goto bE
	}
	aB = aA
bF:
	if l < bA {
		goto bG
	}
	aC = dh
bH:
	di = int32(uint32(aB+aC) >> 1)
	if aB != di {
		aA = di
		dg = aB
		dh = aC
		goto bD
	}
	aD = aC
o:
	dj = aD & 1
	goto ar
ap:
	ax = G
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if bx == 0 {
		goto bC
	}
	de = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	if de == 0 {
		ax = bx + 4
		goto bI
	}
	by = de
	goto aq
bE:
	aB = dg
	goto bF
bG:
	aC = aA
	goto bH
as:
	e = g
	f = c
	goto a
F:
	dr = -2
	goto at
bJ:
	if 1114111 < r {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if r < eT {
		aK = 0
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aG = aF - 1
	dm = 2
	if base.B2i32(aF == dm)|base.B2i32(aF < dm) != 0 {
		aK = aG
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bD+aF<<2-8)))
	if eU <= r {
		aK = aG
		goto p
	}
	aH = int32(uint32(aG) >> 1)
	dn = 0
	do = aG
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD+aH<<2)))
	eV = base.B2i32(r < bE)
	if r < bE {
		goto bL
	}
	aI = aH
bM:
	if r < bE {
		goto bN
	}
	aJ = do
bO:
	dp = int32(uint32(aI+aJ) >> 1)
	if aI != dp {
		aH = dp
		dn = aI
		do = aJ
		goto bK
	}
	aK = aJ
p:
	dq = aK & 1
	goto bB
bz:
	aE = G
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if bB == 0 {
		goto bJ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	if dl == 0 {
		aE = bB + 4
		goto bP
	}
	bC = dl
	goto bA
bL:
	aI = dn
	goto bM
bN:
	aJ = aH
	goto bO
bQ:
	dz = 0
	dA = g + dr
	if dA != 0 {
		c7 = dA
		c8 = dz
		goto am
	}
	goto bx
b:
	dy = aL + 1
	if dy != bL {
		aL = dy
		goto au
	}
	goto bQ
av:
	F = e1
	goto aw
ay:
	e = g
	f = c
	goto a
az:
	e = g
	f = c
	goto a
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bX, d, aP, bY, aj, K, ak, bZ, al, am, aQ, an, aR, aS, L int32
	var aT, N, ao, ap, aq, aU, ar, aV, b0, b1, aW, b2, aX, u, l, v int32
	var O, c, e, g, q, n, r, A, B, aY, j, P, b3, C, as, f int32
	var b4, at, Q, o, aZ, a0, b5, au, w, a1, a2, b6, a3, a4, b7, R int32
	var k, S, av, a5, D, E, b8, b9, ca, a6, a7, a8, a9, cb, aw, ax int32
	var ba, cc, cd, T, bb, bc, ce, bd, be, bf, cf, ay, p, U, x, V int32
	var F, bg, az, W, bh, s, G, cg, aA, aB, bi, ch, ci, X, bj, bk int32
	var Y, Z, aC, bl, aD, bm, bn, aa, bo, bp, bq, br, bs, bt, y, bu int32
	var H, cj, bv, bw, bx, by, ck, bz, cl, cm, cn, ab, bA, bB, aE, I int32
	var aF, bC, ac, co, cp, cq, cr, cs, ct, cu, aG, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, z, t, J, aH, cv, cw, bR int32
	var ad, aI, cx, aJ, ae, bS, aK, aL, cy, cz, af, aM, ag, cA, aN, aO int32
	var bT, cB, cC, ah, bU, bV, bW, h, i int32
	ai = 0
	bX = m.G0
	d = bX - 32
	m.G0 = d
	if l3 == ai {
		goto r
	}
	aS = l0 + 4
	m.StepsLeft = b - 1
	L = Fn8707(m, aS, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	if l2 == L {
		h = l2
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	aT = 16
	N = d + aT
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if l3 != 1 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if 17 <= ao {
		goto s
	}
	aq = aT
	aU = N
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	ar = aq
	aV = aU
u:
	if ar == 0 {
		goto i
	}
	base.MemoryFill(m, aV, int32(0), ar)
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aW = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b2 != 0 {
		goto v
	}
	aX = 0
w:
	u = l0
	l = l1
	v = l2
	O = l3
	c = d
	e = l2 - L
	g = L
	q = L
	n = N
	r = aW
	A = aS
	B = b0 + aX
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if O != 1 {
		goto x
	}
	if r <= 0 {
		goto k
	}
	j = aY
	P = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+164))
	C = *(*int32)(unsafe.Add(a, uint32(b3+P<<2)))
	if C != 0 {
		goto z
	}
	be = j
A:
	bf = P + 1
	if bf != r {
		j = be
		P = bf
		goto y
	}
k:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		goto B
	}
	bs = 1
C:
	if bs != 0 {
		goto D
	}
	bt = l + g
	if br == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	H = Fn8745(m, A, bt, e)
	a = m.M
	b = m.StepsLeft
	if H <= 0 {
		goto l
	}
	if e == H {
		z = v
		t = c
		J = n
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cj + H
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bw <= bv {
		goto F
	}
	bx = 0
G:
	by = bv - bx
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = by + ck
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if cl != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bD = H
	bE = e - H
J:
	bF = u
	bG = l
	bH = v
	bI = O
	bJ = c
	bK = bE
	bL = bD
	bM = 0
	bN = n
	bO = r
	bP = A
	bQ = B
K:
	u = bF
	l = bG
	v = bH
	O = bI
	c = bJ
	e = bK
	g = bL + g
	q = bM
	n = bN
	r = bO
	A = bP
	B = bQ
	goto j
a:
	m.G0 = i + 32
	m.StepsLeft = b
	return h
L:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if cw != 0 {
		goto M
	}
	bR = 0
N:
	ad = l2
	aI = ai
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	aJ = Fn8707(m, cx, l1+aI, ad, 0)
	a = m.M
	b = m.StepsLeft
	if ad == aJ {
		h = l2
		i = d
		goto a
	}
	ae = aI + aJ
	bS = l1 + ae
	aK = ad - aJ
	m.StepsLeft = b - 1
	aL = Fn8745(m, aP, bS, aK)
	a = m.M
	b = m.StepsLeft
	if 0 < aL {
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	af = 0
	aM = cz
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(cy+af<<2)))
	if base.B2i32(ag == 0)|base.B2i32(aK < ag) != 0 {
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(af+(cv+bR)))))
	if cA == 255 {
		goto e
	}
	aN = bS
	aO = aM
	bT = ag + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cB != cC {
		goto e
	}
	ah = 1
	bU = bT - ah
	if ah < bU {
		aN = aN + ah
		aO = aO + ah
		bT = bU
		goto R
	}
	h = ae
	i = d
	goto a
r:
	aP = l0 + 4
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aj = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if 0 < aj {
		goto L
	}
	K = l2
	ak = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	al = Fn8707(m, bZ, l1+ak, K, 0)
	a = m.M
	b = m.StepsLeft
	if K == al {
		h = l2
		i = d
		goto a
	}
	am = ak + al
	aQ = K - al
	m.StepsLeft = b - 1
	an = Fn8745(m, aP, l1+am, aQ)
	a = m.M
	b = m.StepsLeft
	if 0 < an {
		goto T
	}
	aR = aQ + an
	if aR != 0 {
		K = aR
		ak = am - an
		goto S
	}
	h = l2
	i = d
	goto a
T:
	h = am
	i = d
	goto a
s:
	m.StepsLeft = b - 1
	ap = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = ap
		aq = ao
		aU = ap
		goto t
	}
	ar = 0
	aV = N
	goto u
v:
	aX = aW << 1
	goto w
U:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(aH == J)|base.B2i32(aH == 25542640) != 0 {
		h = z
		i = t
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	h = z
	i = t
	goto a
c:
	goto U
m:
	if bn != 0 {
		goto V
	}
	bo = 1
W:
	if bo == 0 {
		goto k
	}
	bp = 0
	bq = e - aa
	if bq == bp {
		z = v
		t = c
		J = n
		goto c
	}
	bF = u
	bG = l
	bH = v
	bI = O
	bJ = c
	bK = bq
	bL = aa
	bM = bp
	bN = n
	bO = r
	bP = A
	bQ = B
	goto K
X:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+164))
	ay = 0
	p = ay
	U = aY
	x = ay
	V = ay
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(cf+V<<2)))
	if F != 0 {
		goto Z
	}
	aC = p
	bl = U
	aD = x
aa:
	bm = V + 1
	if bm != r {
		p = aC
		U = bl
		x = aD
		V = bm
		goto Y
	}
	bn = base.B2i32(aC == 0)
	aa = aD
	goto m
x:
	if 0 < r {
		goto X
	}
	bn = 1
	aa = 0
	goto m
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P+B))))
	if as == 255 {
		goto f
	}
	if as != 254 {
		S = as
		goto n
	}
	f = C - 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(j+f))))
	if -65 < b4 {
		S = f
		goto n
	}
	if f <= 0 {
		k = f
		goto b
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f+j))))
	if -65 < at {
		k = f
		goto b
	}
	Q = f - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j+Q))))
	if uint32((o+62)&255) <= 50 {
		goto ab
	}
	if base.B2i32(Q <= 0)|base.B2i32(-65 < base.I32_extend8_s(o)) != 0 {
		k = f
		goto b
	}
	au = f - 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+au))))
	if uint32((w+32)&255) <= 20 {
		goto ac
	}
	if base.B2i32(au <= 0)|base.B2i32(-65 < base.I32_extend8_s(w)) != 0 {
		k = f
		goto b
	}
	a1 = f - 3
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+a1))))
	if 4 < uint32((a2+16)&255) {
		k = f
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[125]))))
	if int32(uint32(b6)>>(uint(a2&7)%32))&1 != 0 {
		R = a1
		goto d
	}
	k = f
b:
	S = k
n:
	if S < q {
		goto ad
	}
	av = q
ae:
	a5 = C - av
	if e < a5 {
		goto f
	}
	D = av
	E = a5
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(l+(g-D)))))
	if b8 < -64 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = ca + E
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 <= a6 {
		goto ag
	}
	a8 = 0
ah:
	a9 = b9 + (a6 - a8)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cb != 0 {
		goto g
	}
	aw = l + g - D
	ax = j
	ba = C + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cc != cd {
		goto g
	}
	T = 1
	bb = ba - T
	if T < bb {
		aw = aw + T
		ax = ax + T
		ba = bb
		goto ai
	}
	if e == E {
		z = v
		t = c
		J = n
		goto c
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bc)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce + bc
g:
	if D == 0 {
		goto f
	}
	bd = 1
	if e != E {
		D = D - bd
		E = E + bd
		goto af
	}
f:
	be = j + C
	goto A
d:
	k = R
	goto b
ab:
	if uint32(o) < 224 {
		R = Q
		goto d
	}
	if uint32(o) <= 239 {
		goto aj
	}
	aZ = int32(uint32(at&240)>>4) + 25857296
	a0 = o & 7
ak:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if int32(uint32(b5)>>(uint(a0)%32))&1 != 0 {
		R = Q
		goto d
	}
	k = f
	goto b
aj:
	aZ = o&15 + 8578932
	a0 = int32(uint32(at&224) >> 5)
	goto ak
o:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if int32(uint32(b7)>>(uint(a4)%32))&1 == 0 {
		k = f
		goto b
	}
	R = au
	goto d
al:
	a3 = int32(uint32(o)>>4) + 25857296
	a4 = w & 7
	goto o
ac:
	if 239 < uint32(w) {
		goto al
	}
	a3 = w&15 + 8578932
	a4 = int32(uint32(o) >> 5)
	goto o
ad:
	av = S
	goto ae
ag:
	a8 = a7
	goto ah
Z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(V+B))))
	if 253 < uint32(bg) {
		goto am
	}
	az = bg
an:
	if az < q {
		goto ao
	}
	W = q
ap:
	bh = F - W
	if base.B2i32(e < bh)|base.B2i32(W < p) != 0 {
		Y = p
		Z = x
		goto h
	}
	s = W
	G = bh
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(l+(g-s)))))
	if base.B2i32(s <= p)&base.B2i32(G <= x)|base.B2i32(cg < -64) != 0 {
		goto p
	}
	aA = l + g - s
	aB = U
	bi = F + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if ch != ci {
		goto p
	}
	X = 1
	bj = bi - X
	if X < bj {
		aA = aA + X
		aB = aB + X
		bi = bj
		goto ar
	}
	Y = s
	Z = G
h:
	aC = Y
	bl = U + F
	aD = Z
	goto aa
am:
	az = F
	goto an
ao:
	W = az
	goto ap
as:
	Y = p
	Z = x
	goto h
p:
	if e <= G {
		Y = p
		Z = x
		goto h
	}
	bk = 1
	if p < s {
		s = s - bk
		G = G + bk
		goto aq
	}
	goto as
V:
	bo = aa
	goto W
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = bB
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = aE + 1
	if bA <= I {
		goto au
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ab+1))))
	if cr == 0 {
		aE = I
		goto at
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(I+ab))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu - 1
	aG = I - ct
av:
	bD = aG
	bE = e - aG
	goto J
B:
	bs = q
	goto C
D:
	if br != 0 {
		goto l
	}
	z = g
	t = c
	J = n
	goto c
E:
	m.StepsLeft = b - 1
	y = Fn8707(m, A, bt, e, 1)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto aw
	}
	bu = 0
ax:
	if bu == 0 {
		goto ay
	}
	e = e - y
	g = g + y
	q = y
	goto j
aw:
	bu = base.B2i32(y != e)
	goto ax
ay:
	z = g + y
	t = c
	J = n
	goto c
F:
	bx = bw
	goto G
H:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn - 1
	goto I
au:
	aF = -1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 1
	ac = aF + bC
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aF+ab+bC))))
	if co == 0 {
		aF = ac
		goto az
	}
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ab))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cq - 1
	aG = bA - bB + ac
	goto av
M:
	bR = aj << 1
	goto N
aA:
	h = l2
	i = d
	goto a
P:
	h = ae
	i = d
	goto a
q:
	bW = aK + aL
	if bW != 0 {
		ad = bW
		aI = ae - aL
		goto O
	}
	goto aA
e:
	bV = af + 1
	if bV != aj {
		af = bV
		aM = aM + ag
		goto Q
	}
	goto q
	goto q
}
func Fn8746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, eQ, d, X, eR, bk, ci, eS, cj, y, Y, ck, h, cl, Z, bl int32
	var cm, bm, eT, eU, eV, bn, eW, aa, ab, cn, eX, ac, co, cp, bo, eY int32
	var ad, ae, cq, af, H, ag, ah, i, cr, cs, ct, eZ, cu, ai, z, cv int32
	var e0, I, cw, cx, cy, cz, e1, cA, cB, e2, cC, cD, aj, cE, bp, cF int32
	var j, e3, bq, cG, cH, ak, br, cI, bs, e4, e5, e6, bt, e7, al, am int32
	var cJ, e8, an, cK, cL, bu, e9, ao, ap, cM, aq, cN, cO, bv, ar, cP int32
	var bw, as, bx, by, bz, cQ, bA, cR, fa, fb, cS, fc, cT, J, s, fd int32
	var e, c, bB, t, E, at, cU, fe, cV, u, au, ff, v, bC, av, K int32
	var cW, cX, fg, fh, cY, cZ, fi, c0, fj, fk, c1, k, bD, bE, c2, bF int32
	var A, fl, c3, fm, c4, c5, c6, c7, fn, bG, bH, c8, fo, fp, aw, c9 int32
	var da, fq, db, dc, dd, fr, bI, ax, F, ay, x, L, de, bJ, az, df int32
	var N, B, fs, bK, bL, dg, ft, fu, aA, dh, di, aB, aC, dj, bM, bN int32
	var dk, dl, bO, dm, dn, do, dp, dq, O, dr, ds, dt, l, du, aD, bP int32
	var dv, bQ, fv, fw, fx, bR, fy, aE, aF, dw, fz, aG, dx, dy, bS, fA int32
	var aH, aI, dz, aJ, dA, P, aK, aL, n, dB, dC, dD, fB, dE, aM, C int32
	var dF, fC, Q, dG, dH, dI, dJ, fD, dK, dL, fE, dM, dN, aN, dO, bT int32
	var dP, o, fF, bU, dQ, dR, aO, bV, dS, bW, fG, fH, fI, bX, fJ, aP int32
	var aQ, dT, fK, aR, dU, dV, bY, fL, aS, aT, dW, aU, dX, dY, bZ, aV int32
	var fM, dZ, d0, d1, d2, fN, d3, fO, fP, fQ, aW, d4, d5, b0, R, b1 int32
	var d6, aX, fR, fS, fT, fU, fV, fW, fX, d7, S, G, T, fY, b2, b3 int32
	var aY, d8, fZ, f0, d9, ea, eb, f1, ec, w, ed, ee, p, U, aZ, a0 int32
	var q, ef, eg, eh, f2, ei, a1, D, ej, f3, V, ek, el, em, en, f4 int32
	var eo, ep, f5, eq, er, a2, es, b4, et, r, f6, b5, eu, ev, a3, b6 int32
	var ew, b7, f7, f8, f9, b8, ga, a4, a5, ex, gb, a6, ey, ez, b9, gc int32
	var a7, a8, eA, a9, eB, eC, ca, eD, ba, cb, eE, cc, gd, ge, gf, cd int32
	var gg, bb, bc, eF, gh, bd, eG, eH, ce, gi, be, bf, eI, bg, eJ, eK int32
	var gj, gk, cf, bh, W, gl, cg, ch, eL, gm, gn, bi, eM, eN, eO, eP int32
	var f, g int32
	_, _, _, _, _, _ = eY, e9, fA, fL, gc, gi
	bj = 0
	eQ = m.G0
	d = eQ - 48
	m.G0 = d
	if l3 == bj {
		goto J
	}
	cP = l0 + 4
	m.StepsLeft = b - 1
	bw = Fn8708(m, cP, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		f = bj
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	as = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if l3 != 1 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if 17 <= bx {
		goto K
	}
	bz = 16
	cQ = as
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	bA = bz
	cR = cQ
M:
	if bA == 0 {
		goto y
	}
	base.MemoryFill(m, cR, int32(0), bA)
y:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cS = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if fc != 0 {
		goto N
	}
	cT = 0
O:
	J = l0
	s = l1
	fd = l2
	e = bw
	c = d
	bB = cP
	t = l2 - bw
	E = as
	at = cS
	cU = fa + cT
	fe = base.B2i32(l3 == 1)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if fe == 0 {
		goto P
	}
	if at <= 0 {
		goto z
	}
	u = cV
	au = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)+164))
	v = *(*int32)(unsafe.Add(a, uint32(ff+au<<2)))
	if v != 0 {
		goto R
	}
	dc = u
S:
	dd = au + 1
	if dd != at {
		u = dc
		au = dd
		goto Q
	}
z:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = 0
	if base.B2i32(t == dq)&base.B2i32(fd != e) == dq {
		goto T
	}
	if dp == 0 {
		goto U
	}
	ds = e - 1
	dt = int32(*(*int8)(unsafe.Add(a, uint32(s+ds))))
	l = dt & 255
	if 0 <= dt {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ds
	P = c + 44
	if l&192 != 128 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if aK <= 0 {
		goto c
	}
	aL = aK - 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(s+aL))))
	if uint32((n+62)&255) <= 50 {
		goto W
	}
	if base.B2i32(aL <= 0)|base.B2i32(-65 < base.I32_extend8_s(n)) != 0 {
		goto c
	}
	dE = l & 63
	aM = aK - 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s+aM))))
	if uint32((C+32)&255) <= 20 {
		goto X
	}
	if base.B2i32(aM <= 0)|base.B2i32(-65 < base.I32_extend8_s(C)) != 0 {
		goto c
	}
	dK = aK - 3
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(s+dK))))
	if 4 < uint32((dL+16)&255) {
		goto c
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[125]))))
	dM = dL & 7
	if int32(uint32(fE)>>(uint(dM)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dK
	dN = C<<12&258048 | dM<<18
	aN = dN | (n<<6&4032 | dE)
	dO = 65534
	if base.B2i32(uint32(aN) < 64976)|1|(base.B2i32(aN&dO != dO)|base.B2i32(1114111 < uint32(dN)))&base.B2i32(65008 <= uint32(aN)) != 0 {
		bT = aN
		goto k
	}
	o = 1114111
h:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bU = e - fF
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if dR == dQ {
		goto Y
	}
	bW = dR
Z:
	fG = *(*int32)(unsafe.Add(a, uint32(bW)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	m.StepsLeft = b - 1
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, bW, o)
	a = m.M
	b = m.StepsLeft
	dX = fI
aa:
	if dX != 0 {
		goto ab
	}
	dY = dQ - bU
ac:
	bZ = dY
ad:
	if bZ <= 0 {
		goto l
	}
	aV = bZ
ae:
	if aV == e {
		goto af
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dZ = fM + aV
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d0 <= dZ {
		goto ag
	}
	d1 = 0
ah:
	d2 = dZ - d1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = d2 + fN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if fO != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d2
	e = e - aV
	t = 0
	goto g
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return f
ak:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if f0 != 0 {
		goto al
	}
	d9 = 0
am:
	ea = l2
	eb = bj
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ec = 0
	m.StepsLeft = b - 1
	w = Fn8708(m, f1, l1, ea, ec)
	a = m.M
	b = m.StepsLeft
	if w == ec {
		f = eb
		g = d
		goto a
	}
	ed = w - 1
	ee = int32(*(*int8)(unsafe.Add(a, uint32(l1+ed))))
	p = ee & 255
	if ee < 0 {
		goto ao
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if eD == 0 {
		goto ap
	}
	cc = eD
aq:
	gd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	m.StepsLeft = b - 1
	gf = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, cc, p)
	a = m.M
	b = m.StepsLeft
	eJ = gf
ar:
	if eJ == 0 {
		eK = -1
		goto A
	}
	f = w
	g = d
	goto a
J:
	X = l0 + 4
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bk = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if 0 < bk {
		goto ak
	}
	ci = l2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cj = 0
	m.StepsLeft = b - 1
	y = Fn8708(m, eS, l1, ci, cj)
	a = m.M
	b = m.StepsLeft
	if y == cj {
		goto at
	}
	Y = y - 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(l1+Y))))
	h = ck & 255
	if 0 <= ck {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	H = d + 12
	if h&192 != 128 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag <= 0 {
		goto d
	}
	ah = ag - 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah))))
	if uint32((i+62)&255) <= 50 {
		goto av
	}
	if base.B2i32(ah <= 0)|base.B2i32(-65 < base.I32_extend8_s(i)) != 0 {
		goto d
	}
	cu = h & 63
	ai = ag - 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	if uint32((z+32)&255) <= 20 {
		goto aw
	}
	if base.B2i32(ai <= 0)|base.B2i32(-65 < base.I32_extend8_s(z)) != 0 {
		goto d
	}
	cA = ag - 3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cA))))
	if 4 < uint32((cB+16)&255) {
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>4))+uint32(_consts[125]))))
	cC = cB & 7
	if int32(uint32(e2)>>(uint(cC)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	cD = z<<12&258048 | cC<<18
	aj = cD | (i<<6&4032 | cu)
	cE = 65534
	if base.B2i32(uint32(aj) < 64976)|1|(base.B2i32(aj&cE != cE)|base.B2i32(1114111 < uint32(cD)))&base.B2i32(65008 <= uint32(aj)) != 0 {
		bp = aj
		goto m
	}
	j = 1114111
i:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = y - e3
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cH == cG {
		goto ax
	}
	bs = cH
ay:
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	m.StepsLeft = b - 1
	e6 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, bs, j)
	a = m.M
	b = m.StepsLeft
	cN = e6
az:
	if cN != 0 {
		goto aA
	}
	cO = cG - bq
aB:
	bv = cO
aC:
	if 0 < bv {
		f = y
		g = d
		goto a
	}
	ar = bv + y
B:
	if ar != 0 {
		ci = ar
		goto as
	}
	f = 0
	g = d
	goto a
at:
	f = 0
	g = d
	goto a
au:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cl == 0 {
		goto aD
	}
	bm = cl
aE:
	eT = *(*int32)(unsafe.Add(a, uint32(bm)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	m.StepsLeft = b - 1
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, bm, h)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		ar = Y
		goto B
	}
	f = y
	g = d
	goto a
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h < eW {
		af = 0
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = aa - 1
	cn = 2
	if base.B2i32(aa == cn)|base.B2i32(aa < cn) != 0 {
		af = ab
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bn+aa<<2-8)))
	if eX <= h {
		af = ab
		goto n
	}
	ac = int32(uint32(ab) >> 1)
	co = 0
	cp = ab
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ac<<2)))
	eY = base.B2i32(h < bo)
	if h < bo {
		goto aH
	}
	ad = ac
aI:
	if h < bo {
		goto aJ
	}
	ae = cp
aK:
	cq = int32(uint32(ad+ae) >> 1)
	if ad != cq {
		ac = cq
		co = ad
		cp = ae
		goto aG
	}
	af = ae
n:
	if af&1 == 0 {
		ar = Y
		goto B
	}
	f = y
	g = d
	goto a
aD:
	Z = X
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if bl == 0 {
		goto aF
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if cm == 0 {
		Z = bl + 4
		goto aL
	}
	bm = cm
	goto aE
aH:
	ad = co
	goto aI
aJ:
	ae = ac
	goto aK
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	j = 65533
	goto i
m:
	j = bp
	goto i
d:
	bp = 65533
	goto m
av:
	if uint32(i) <= 223 {
		goto aM
	}
	if uint32(i) <= 239 {
		goto aN
	}
	cs = i & 7
	ct = int32(uint32(h)>>4)&11 + 25857296
aO:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if int32(uint32(eZ)>>(uint(cs)%32))&1 == 0 {
		goto d
	}
	cF = ah
	goto C
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = ah
	j = h&63 | i<<6 - 12288
	goto i
aN:
	cr = 5
	cs = int32(uint32(h)>>(uint(cr)%32)) & cr
	ct = i&15 + 8578932
	goto aO
aw:
	if uint32(z) <= 239 {
		goto aP
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>4))+uint32(_consts[125]))))
	if int32(uint32(e1)>>(uint(z&7)%32))&1 == 0 {
		goto d
	}
	cF = ai
	goto C
aP:
	cv = z & 15
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[124]))))
	if int32(uint32(e0)>>(uint(int32(uint32(i)>>5))%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	I = i<<6&4032 | cv<<12 | cu
	if base.B2i32(uint32(I) < 64976)|1 != 0 {
		bp = I
		goto m
	}
	cw = 65535
	cx = 65534
	if I&cx == cx {
		goto aQ
	}
	cy = I
aR:
	if uint32(I) < 65008 {
		goto aS
	}
	cz = cy
aT:
	j = cz
	goto i
aQ:
	cy = cw
	goto aR
aS:
	cz = cw
	goto aT
aU:
	if 1114112 <= j {
		bv = 0 - bq
		goto aC
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if j < e7 {
		aq = 0
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	am = al - 1
	cJ = 2
	if base.B2i32(al == cJ)|base.B2i32(al < cJ) != 0 {
		aq = am
		goto o
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bt+al<<2-8)))
	if e8 <= j {
		aq = am
		goto o
	}
	an = int32(uint32(am) >> 1)
	cK = 0
	cL = am
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt+an<<2)))
	e9 = base.B2i32(j < bu)
	if j < bu {
		goto aW
	}
	ao = an
aX:
	if j < bu {
		goto aY
	}
	ap = cL
aZ:
	cM = int32(uint32(ao+ap) >> 1)
	if ao != cM {
		an = cM
		cK = ao
		cL = ap
		goto aV
	}
	aq = ap
o:
	cN = aq & 1
	goto az
ax:
	ak = X
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if br == 0 {
		goto aU
	}
	cI = *(*int32)(unsafe.Add(a, uint32(br)+28))
	if cI == 0 {
		ak = br + 4
		goto a0
	}
	bs = cI
	goto ay
aW:
	ao = cK
	goto aX
aY:
	ap = an
	goto aZ
aA:
	cO = bq
	goto aB
K:
	m.StepsLeft = b - 1
	by = Fn1061(m, bx)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = by
		bz = bx
		cQ = by
		goto L
	}
	bA = 0
	cR = as
	goto M
N:
	cT = cS * 3
	goto O
D:
	if base.B2i32(aY == d8)|base.B2i32(aY == 25542640) != 0 {
		f = b2
		g = b3
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	f = b2
	g = b3
	goto a
a1:
	fY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b2 = S
	b3 = G
	aY = fY
	d8 = T
	goto D
f:
	goto a1
E:
	if dl != 0 {
		goto a2
	}
	dm = 1
a3:
	if dm == 0 {
		goto z
	}
	dn = 0
	do = e - bO
	if do != 0 {
		e = do
		t = dn
		goto g
	}
	S = dn
	G = c
	T = E
	goto f
a4:
	fr = *(*int32)(unsafe.Add(a, uint32(J)+164))
	bI = 0
	ax = cV
	F = bI
	ay = bI
	x = bI
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(fr+ay<<2)))
	if L != 0 {
		goto a6
	}
	dj = ax
	bM = F
	bN = x
a7:
	dk = ay + 1
	if dk != at {
		ax = dj
		F = bM
		ay = dk
		x = bN
		goto a5
	}
	dl = base.B2i32(bN == 0)
	bO = bM
	goto E
P:
	if 0 < at {
		goto a4
	}
	dl = 1
	bO = 0
	goto E
R:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(au+cU))))
	if bC == 255 {
		goto p
	}
	if bC == 254 {
		goto a8
	}
	bD = bC
a9:
	if bD < t {
		goto ba
	}
	bE = t
bb:
	c2 = v - bE
	if e < c2 {
		goto p
	}
	bF = bE
	A = c2
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(s+(e-A)))))
	if fl < -64 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c4 = fm + A
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c5 <= c4 {
		goto bd
	}
	c6 = 0
be:
	c7 = c3 + (c4 - c6)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if fn != 0 {
		goto q
	}
	bG = s + e - A
	bH = u
	c8 = v + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if fo != fp {
		goto q
	}
	aw = 1
	c9 = c8 - aw
	if aw < c9 {
		bG = bG + aw
		bH = bH + aw
		c8 = c9
		goto bf
	}
	if e == A {
		goto bg
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(da)
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fq + da
q:
	if bF == 0 {
		goto p
	}
	db = 1
	if e != A {
		bF = bF - db
		A = A + db
		goto bc
	}
p:
	dc = u + v
	goto S
a8:
	av = -1
	if v == 1 {
		k = av
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((K+11)&255) < 205 {
		k = av
		goto b
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cX = base.I32_extend8_s(cW)
	if K&240 == 224 {
		goto bh
	}
	if uint32(K) <= 223 {
		goto bi
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cW)>>4))+uint32(_consts[126]))))
	if int32(uint32(fi)>>(uint(K&7)%32))&1 == 0 {
		k = av
		goto b
	}
	c0 = -2
	if v == 2 {
		k = c0
		goto b
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < fj {
		k = c0
		goto b
	}
	if v == 3 {
		goto bj
	}
	fk = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if fk < -64 {
		goto bk
	}
	c1 = -3
bl:
	k = c1
b:
	bD = k + v
	goto a9
bh:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(K&15)+uint32(_consts[124]))))
	if int32(uint32(fg)>>(uint(int32(uint32(cX&224)>>5))%32))&1 == 0 {
		k = av
		goto b
	}
	if v == 2 {
		goto bm
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if fh < -64 {
		goto bn
	}
	cY = -2
bo:
	k = cY
	goto b
bm:
	k = -2
	goto b
bn:
	cY = -3
	goto bo
bi:
	if cX < -64 {
		goto bp
	}
	cZ = -1
bq:
	k = cZ
	goto b
bp:
	cZ = -2
	goto bq
bj:
	k = -3
	goto b
bk:
	c1 = -4
	goto bl
ba:
	bE = bD
	goto bb
bd:
	c6 = c5
	goto be
bg:
	b2 = 0
	b3 = c
	aY = c3
	d8 = E
	goto D
a6:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ay+cU))))
	if 253 < uint32(de) {
		goto br
	}
	bJ = de
bs:
	if bJ < t {
		goto bt
	}
	az = t
bu:
	df = L - az
	if base.B2i32(e < df)|base.B2i32(az < x) != 0 {
		aB = F
		aC = x
		goto r
	}
	N = az
	B = df
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(s+(e-B)))))
	if base.B2i32(N <= x)&base.B2i32(B <= F)|base.B2i32(fs < -64) != 0 {
		goto F
	}
	bK = s + e - B
	bL = ax
	dg = L + 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ft != fu {
		goto F
	}
	aA = 1
	dh = dg - aA
	if aA < dh {
		bK = bK + aA
		bL = bL + aA
		dg = dh
		goto bw
	}
	aB = B
	aC = N
r:
	dj = ax + L
	bM = aB
	bN = aC
	goto a7
br:
	bJ = L
	goto bs
bt:
	az = bJ
	goto bu
bx:
	aB = F
	aC = x
	goto r
F:
	if e <= B {
		aB = F
		aC = x
		goto r
	}
	di = 1
	if x < N {
		N = N - di
		B = B + di
		goto bv
	}
	goto bx
a2:
	dm = bO
	goto a3
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = d5
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = b0 + 1
	if d4 <= R {
		goto bz
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b0+aW+1))))
	if fU == 0 {
		b0 = R
		goto by
	}
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(R+aW))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	fX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fX - 1
	d7 = R - fW
bA:
	e = e - d7
	t = 0
	goto g
T:
	if dp != 0 {
		goto l
	}
	S = e
	G = c
	T = E
	goto f
U:
	m.StepsLeft = b - 1
	O = Fn8708(m, bB, s, e, 1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		S = O
		G = c
		T = E
		goto f
	}
	dr = e - O
	if dr != 0 {
		e = O
		t = dr
		goto g
	}
	S = O
	G = c
	T = E
	goto f
V:
	du = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if du == 0 {
		goto bB
	}
	bQ = du
bC:
	fv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	m.StepsLeft = b - 1
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, bQ, l)
	a = m.M
	b = m.StepsLeft
	dA = fx
bD:
	if dA != 0 {
		aV = 1
		goto ae
	}
	goto l
bE:
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if l < fy {
		aJ = 0
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aF = aE - 1
	dw = 2
	if base.B2i32(aE == dw)|base.B2i32(aE < dw) != 0 {
		aJ = aF
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bR+aE<<2-8)))
	if fz <= l {
		aJ = aF
		goto s
	}
	aG = int32(uint32(aF) >> 1)
	dx = 0
	dy = aF
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR+aG<<2)))
	fA = base.B2i32(l < bS)
	if l < bS {
		goto bG
	}
	aH = aG
bH:
	if l < bS {
		goto bI
	}
	aI = dy
bJ:
	dz = int32(uint32(aH+aI) >> 1)
	if aH != dz {
		aG = dz
		dx = aH
		dy = aI
		goto bF
	}
	aJ = aI
s:
	dA = aJ & 1
	goto bD
bB:
	aD = bB
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	if bP == 0 {
		goto bE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	if dv == 0 {
		aD = bP + 4
		goto bK
	}
	bQ = dv
	goto bC
bG:
	aH = dx
	goto bH
bI:
	aI = aG
	goto bJ
G:
	*(*int32)(unsafe.Add(a, uint32(P))) = dP
	o = 65533
	goto h
k:
	o = bT
	goto h
c:
	bT = 65533
	goto k
W:
	if uint32(n) <= 223 {
		goto bL
	}
	if uint32(n) <= 239 {
		goto bM
	}
	dC = n & 7
	dD = int32(uint32(l)>>4)&11 + 25857296
bN:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if int32(uint32(fB)>>(uint(dC)%32))&1 == 0 {
		goto c
	}
	dP = aL
	goto G
bL:
	*(*int32)(unsafe.Add(a, uint32(P))) = aL
	o = l&63 | n<<6 - 12288
	goto h
bM:
	dB = 5
	dC = int32(uint32(l)>>(uint(dB)%32)) & dB
	dD = n&15 + 8578932
	goto bN
X:
	if uint32(C) <= 239 {
		goto bO
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[125]))))
	if int32(uint32(fD)>>(uint(C&7)%32))&1 == 0 {
		goto c
	}
	dP = aM
	goto G
bO:
	dF = C & 15
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[124]))))
	if int32(uint32(fC)>>(uint(int32(uint32(n)>>5))%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM
	Q = n<<6&4032 | dF<<12 | dE
	if base.B2i32(uint32(Q) < 64976)|1 != 0 {
		bT = Q
		goto k
	}
	dG = 65535
	dH = 65534
	if Q&dH == dH {
		goto bP
	}
	dI = Q
bQ:
	if uint32(Q) < 65008 {
		goto bR
	}
	dJ = dI
bS:
	o = dJ
	goto h
bP:
	dI = dG
	goto bQ
bR:
	dJ = dG
	goto bS
bT:
	if 1114112 <= o {
		bZ = 0 - bU
		goto ad
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if o < fJ {
		aU = 0
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aQ = aP - 1
	dT = 2
	if base.B2i32(aP == dT)|base.B2i32(aP < dT) != 0 {
		aU = aQ
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bX+aP<<2-8)))
	if fK <= o {
		aU = aQ
		goto t
	}
	aR = int32(uint32(aQ) >> 1)
	dU = 0
	dV = aQ
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX+aR<<2)))
	fL = base.B2i32(o < bY)
	if o < bY {
		goto bV
	}
	aS = aR
bW:
	if o < bY {
		goto bX
	}
	aT = dV
bY:
	dW = int32(uint32(aS+aT) >> 1)
	if aS != dW {
		aR = dW
		dU = aS
		dV = aT
		goto bU
	}
	aU = aT
t:
	dX = aU & 1
	goto aa
Y:
	aO = bB
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+48))
	if bV == 0 {
		goto bT
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	if dS == 0 {
		aO = bV + 4
		goto bZ
	}
	bW = dS
	goto Z
bV:
	aS = dU
	goto bW
bX:
	aT = aR
	goto bY
ab:
	dY = bU
	goto ac
af:
	S = 0
	G = c
	T = E
	goto f
ag:
	d1 = d0
	goto ah
ai:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fQ - 1
	goto aj
bz:
	b1 = -1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	aX = b1 + d6
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b1+aW+d6))))
	if fR == 0 {
		b1 = aX
		goto b0
	}
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+aW))) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	fT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fT - 1
	d7 = d4 - d5 + aX
	goto bA
al:
	d9 = bk * 3
	goto am
b1:
	f = eO
	g = d
	goto a
A:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	cf = gk
	bh = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(gj+bh<<2)))
	if base.B2i32(W == 0)|base.B2i32(w < W) != 0 {
		goto u
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bh+(fZ+d9)))))
	if gl == 255 {
		goto u
	}
	cg = l1 + w - W
	ch = cf
	eL = W + 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if gm != gn {
		goto u
	}
	bi = 1
	eM = eL - bi
	if bi < eM {
		cg = cg + bi
		ch = ch + bi
		eL = eM
		goto b3
	}
	f = w
	g = d
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ed
	U = d + 12
	if p&192 != 128 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aZ <= 0 {
		goto e
	}
	a0 = aZ - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a0))))
	if uint32((q+62)&255) <= 50 {
		goto b4
	}
	if base.B2i32(a0 <= 0)|base.B2i32(-65 < base.I32_extend8_s(q)) != 0 {
		goto e
	}
	ei = p & 63
	a1 = aZ - 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1))))
	if uint32((D+32)&255) <= 20 {
		goto b5
	}
	if base.B2i32(a1 <= 0)|base.B2i32(-65 < base.I32_extend8_s(D)) != 0 {
		goto e
	}
	eo = aZ - 3
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eo))))
	if 4 < uint32((ep+16)&255) {
		goto e
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>4))+uint32(_consts[125]))))
	eq = ep & 7
	if int32(uint32(f5)>>(uint(eq)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	er = D<<12&258048 | eq<<18
	a2 = er | (q<<6&4032 | ei)
	es = 65534
	if base.B2i32(uint32(a2) < 64976)|1|(base.B2i32(a2&es != es)|base.B2i32(1114111 < uint32(er)))&base.B2i32(65008 <= uint32(a2)) != 0 {
		b4 = a2
		goto v
	}
	r = 1114111
j:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = w - f6
	eu = 0
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ev == eu {
		goto b6
	}
	b7 = ev
b7:
	f7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	m.StepsLeft = b - 1
	f9 = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, b7, r)
	a = m.M
	b = m.StepsLeft
	eB = f9
b8:
	if eB != 0 {
		goto b9
	}
	eC = eu - b5
ca:
	ca = eC
cb:
	if ca <= 0 {
		eK = ca
		goto A
	}
	f = w
	g = d
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	r = 65533
	goto j
v:
	r = b4
	goto j
e:
	b4 = 65533
	goto v
b4:
	if uint32(q) <= 223 {
		goto cc
	}
	if uint32(q) <= 239 {
		goto cd
	}
	eg = q & 7
	eh = int32(uint32(p)>>4)&11 + 25857296
ce:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if int32(uint32(f2)>>(uint(eg)%32))&1 == 0 {
		goto e
	}
	et = a0
	goto H
cc:
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	r = p&63 | q<<6 - 12288
	goto j
cd:
	ef = 5
	eg = int32(uint32(p)>>(uint(ef)%32)) & ef
	eh = q&15 + 8578932
	goto ce
b5:
	if uint32(D) <= 239 {
		goto cf
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[125]))))
	if int32(uint32(f4)>>(uint(D&7)%32))&1 == 0 {
		goto e
	}
	et = a1
	goto H
cf:
	ej = D & 15
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[124]))))
	if int32(uint32(f3)>>(uint(int32(uint32(q)>>5))%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1
	V = q<<6&4032 | ej<<12 | ei
	if base.B2i32(uint32(V) < 64976)|1 != 0 {
		b4 = V
		goto v
	}
	ek = 65535
	el = 65534
	if V&el == el {
		goto cg
	}
	em = V
ch:
	if uint32(V) < 65008 {
		goto ci
	}
	en = em
cj:
	r = en
	goto j
cg:
	em = ek
	goto ch
ci:
	en = ek
	goto cj
ck:
	if 1114112 <= r {
		ca = 0 - b5
		goto cb
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(b8)))
	if r < ga {
		a9 = 0
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a5 = a4 - 1
	ex = 2
	if base.B2i32(a4 == ex)|base.B2i32(a4 < ex) != 0 {
		a9 = a5
		goto w
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b8+a4<<2-8)))
	if gb <= r {
		a9 = a5
		goto w
	}
	a6 = int32(uint32(a5) >> 1)
	ey = 0
	ez = a5
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+a6<<2)))
	gc = base.B2i32(r < b9)
	if r < b9 {
		goto cm
	}
	a7 = a6
cn:
	if r < b9 {
		goto co
	}
	a8 = ez
cp:
	eA = int32(uint32(a7+a8) >> 1)
	if a7 != eA {
		a6 = eA
		ey = a7
		ez = a8
		goto cl
	}
	a9 = a8
w:
	eB = a9 & 1
	goto b8
b6:
	a3 = X
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if b6 == 0 {
		goto ck
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b6)+28))
	if ew == 0 {
		a3 = b6 + 4
		goto cq
	}
	b7 = ew
	goto b7
cm:
	a7 = ey
	goto cn
co:
	a8 = a6
	goto cp
b9:
	eC = b5
	goto ca
cr:
	cd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if p < gg {
		bg = 0
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	bc = bb - 1
	eF = 2
	if base.B2i32(bb == eF)|base.B2i32(bb < eF) != 0 {
		bg = bc
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cd+bb<<2-8)))
	if gh <= p {
		bg = bc
		goto x
	}
	bd = int32(uint32(bc) >> 1)
	eG = 0
	eH = bc
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd+bd<<2)))
	gi = base.B2i32(p < ce)
	if p < ce {
		goto ct
	}
	be = bd
cu:
	if p < ce {
		goto cv
	}
	bf = eH
cw:
	eI = int32(uint32(be+bf) >> 1)
	if be != eI {
		bd = eI
		eG = be
		eH = bf
		goto cs
	}
	bg = bf
x:
	eJ = bg & 1
	goto ar
ap:
	ba = X
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if cb == 0 {
		goto cr
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	if eE == 0 {
		ba = cb + 4
		goto cx
	}
	cc = eE
	goto aq
ct:
	be = eG
	goto cu
cv:
	bf = bd
	goto cw
I:
	eO = 0
	eP = w + eK
	if eP != 0 {
		ea = eP
		eb = eO
		goto an
	}
	goto b1
u:
	eN = bh + 1
	if eN != bk {
		cf = W + cf
		bh = eN
		goto b2
	}
	goto I
	goto I
}
