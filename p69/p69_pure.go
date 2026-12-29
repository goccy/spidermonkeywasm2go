//go:build !arm64 && !amd64

package p69

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p68"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn208(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var u, i, c, d, W, k, s, n, y, v, j, X, w, z, Y, A float64
	var B, Z, p, aa, C, ab, D, ac, J, ad, t, ae, af, ag, K, L float64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, M float64
	var o, N, E, x, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG float64
	var aH, aI, O, G, P, g, a, Q, e, q, r, f, l float64
	var h, aJ, H, R, S, T int32
	var U, I, aK, aL, V int64
	u = float64(0)
	i = base.F64_add(base.F64_convert_i32_s(l0), float64(-24724))
	c = base.F64_div(i, float64(1236.85))
	d = float64(0.017453292519943295)
	m.StepsLeft = b - 1
	W = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-1934.1314601779998)), float64(124.7746)), base.F64_mul(c, base.F64_mul(c, float64(0.0020672)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(2.15e-06))))), d))
	b = m.StepsLeft
	k = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(35998.960434395)), float64(2.5534)), base.F64_mul(c, base.F64_mul(c, float64(-1.4e-06)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-1.1e-07)))))
	s = base.F64_mul(k, u)
	n = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(477197.67640106793)), float64(201.5643)), base.F64_mul(c, base.F64_mul(c, float64(0.0107582)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(1.238e-05))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-5.8e-08))))))
	y = base.F64_add(s, n)
	v = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(483200.81143765396)), float64(160.7108)), base.F64_mul(c, base.F64_mul(c, float64(-0.0016118)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-2.27e-06))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(1.1e-08))))))
	j = base.F64_mul(v, u)
	m.StepsLeft = b - 1
	X = Fn209(m, base.F64_mul(base.F64_add(y, j), d))
	b = m.StepsLeft
	w = base.F64_mul(n, u)
	z = base.F64_add(k, w)
	m.StepsLeft = b - 1
	Y = Fn209(m, base.F64_mul(base.F64_add(j, z), d))
	b = m.StepsLeft
	A = base.F64_add(n, n)
	B = base.F64_add(s, A)
	m.StepsLeft = b - 1
	Z = Fn209(m, base.F64_mul(base.F64_add(j, B), d))
	b = m.StepsLeft
	p = base.F64_add(v, v)
	m.StepsLeft = b - 1
	aa = Fn209(m, base.F64_mul(base.F64_add(p, base.F64_add(s, w)), d))
	b = m.StepsLeft
	C = base.F64_sub(n, k)
	m.StepsLeft = b - 1
	ab = Fn209(m, base.F64_mul(base.F64_add(C, j), d))
	b = m.StepsLeft
	D = base.F64_add(k, n)
	m.StepsLeft = b - 1
	ac = Fn209(m, base.F64_mul(base.F64_add(D, j), d))
	b = m.StepsLeft
	J = base.F64_add(k, k)
	m.StepsLeft = b - 1
	ad = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(J, w)), d))
	b = m.StepsLeft
	t = base.F64_mul(v, float64(-2))
	m.StepsLeft = b - 1
	ae = Fn209(m, base.F64_mul(base.F64_add(y, t), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn209(m, base.F64_mul(base.F64_add(y, p), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(k, A)), d))
	b = m.StepsLeft
	K = float64(3)
	L = base.F64_mul(n, K)
	m.StepsLeft = b - 1
	ah = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(s, L)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn209(m, base.F64_mul(base.F64_add(p, z), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aj = Fn209(m, base.F64_mul(base.F64_add(t, z), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_sub(A, k)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(J, n), j), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn209(m, base.F64_mul(base.F64_add(t, B), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(base.F64_mul(k, K), w)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn209(m, base.F64_mul(base.F64_add(D, t), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn209(m, base.F64_mul(base.F64_add(p, B), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn209(m, base.F64_mul(base.F64_add(D, p), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn209(m, base.F64_mul(base.F64_add(C, p), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn209(m, base.F64_mul(base.F64_add(C, t), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(k, L)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn209(m, base.F64_mul(base.F64_add(j, base.F64_add(s, base.F64_mul(n, float64(4)))), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	av = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(c, float64(132.8475848)), float64(299.77)), base.F64_mul(c, base.F64_mul(c, float64(-0.009173)))), d))
	b = m.StepsLeft
	M = float64(1)
	o = base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.002516)), M), base.F64_mul(c, base.F64_mul(c, float64(-7.4e-06))))
	N = float64(0.00042)
	E = float64(4e-05)
	x = float64(3e-05)
	F = float64(2e-05)
	m.StepsLeft = b - 1
	aw = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(0.016321)), float64(251.88)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(26.651886)), float64(251.83)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(36.412478)), float64(349.42)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(18.206239)), float64(84.66)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aA = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(53.303771)), float64(141.74)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aB = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(2.453732)), float64(207.14)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(7.30686)), float64(154.84)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(27.261239)), float64(34.52)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aE = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(0.121824)), float64(207.19)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(1.844379)), float64(291.34)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(24.198154)), float64(161.72)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(25.513099)), float64(239.56)), d))
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aI = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(i, float64(3.592518)), float64(331.55)), d))
	b = m.StepsLeft
	O = base.F64_add(base.F64_add(base.F64_mul(av, float64(0.000325)), base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(36524.908832727844)), float64(5.09766)), base.F64_mul(c, base.F64_mul(c, float64(0.00015437)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-1.5e-07))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(7.3e-10)))))), float64(730120.5)), base.F64_add(base.F64_add(base.F64_sub(base.F64_sub(base.F64_add(base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(Y, base.F64_mul(o, float64(0.17241))), base.F64_mul(X, float64(-0.4072))), base.F64_mul(Z, float64(0.01608))), base.F64_mul(aa, float64(0.01039))), base.F64_mul(ab, base.F64_mul(o, float64(0.00739)))), base.F64_mul(ac, base.F64_mul(o, float64(-0.00514)))), base.F64_mul(ad, base.F64_mul(o, base.F64_mul(o, float64(0.00208))))), base.F64_mul(ae, float64(-0.00111))), base.F64_mul(af, float64(-0.00057))), base.F64_mul(ag, base.F64_mul(o, float64(0.00056)))), base.F64_mul(ah, N)), base.F64_mul(ai, base.F64_mul(o, N))), base.F64_mul(aj, base.F64_mul(o, float64(0.00038)))), base.F64_mul(ak, base.F64_mul(o, float64(-0.00024)))), base.F64_mul(al, float64(-7e-05))), base.F64_mul(am, E)), base.F64_mul(an, E)), base.F64_mul(ao, x)), base.F64_mul(ap, x)), base.F64_mul(aq, x)), base.F64_mul(ar, x)), base.F64_mul(as, F)), base.F64_mul(at, F)), base.F64_mul(au, F)), base.F64_mul(W, float64(-0.00017))))), base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aw, float64(0.000165)), base.F64_mul(ax, float64(0.000164))), base.F64_mul(ay, float64(0.000126))), base.F64_mul(az, float64(0.00011))), base.F64_mul(aA, float64(6.2e-05))), base.F64_mul(aB, float64(6e-05))), base.F64_mul(aC, float64(5.6e-05))), base.F64_mul(aD, float64(4.7e-05))), base.F64_mul(aE, float64(4.2e-05))), base.F64_mul(aF, E)), base.F64_mul(aG, float64(3.7e-05))), base.F64_mul(aH, float64(3.5e-05))), base.F64_mul(aI, float64(2.3e-05))))
	G = base.F64_div(O, float64(365.2425))
	if base.F64_gt(G, u) != 0 {
		P = base.F64_add(G, M)
	} else {
		P = G
	}
	h = base.I32_trunc_sat_f64_s(P)
	aJ = base.I32_rem_s(h, int32(25))
	U = base.I64_extend_i32_s(h)
	I = U + 2147483999
	aK = base.I64_div_u_s(I, int64(100))
	aL = base.I64_div_u_s(I, int64(400))
	H = h - 1820
	if 100 <= uint32(h-2051) {
		g = base.F64_convert_i32_s(h - 2000)
		if uint32(h-2006) < 45 {
			l = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(g, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(g, float64(0.005589)), g)), float64(86400))
		} else {
			if uint32(h-1987) < 19 {
				l = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(g, float64(-0.060374)), g)), base.F64_mul(base.F64_mul(base.F64_mul(g, float64(0.0017275)), g), g)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(g, float64(0.000651814)), g), g), g)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(g, float64(2.373599e-05)), g), g), g), g)), float64(86400))
			} else {
				if aJ != 0 {
					R = 3
				} else {
					R = 15
				}
				if R&h != 0 {
					V = 181
				} else {
					V = 182
				}
				a = base.F64_div(base.F64_add(base.F64_convert_i64_s(U*365-aK+int64(uint64(I)>>2)+aL+V-520765234), float64(-693596)), float64(36525))
				if uint32(h-1900) < 87 {
					l = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.000297)), float64(-2e-05)), base.F64_mul(a, base.F64_mul(a, float64(0.025184)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.181133))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.55304)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.861938))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.677066)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.212591)))))))))
				} else {
					if uint32(h-1800) < 100 {
						l = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.003844)), float64(-9e-06)), base.F64_mul(a, base.F64_mul(a, float64(0.083563)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.865736))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(4.867575)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(15.845535))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(31.332267)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(38.291999))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(28.316289)))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(11.636204))))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(2.043794))))))))))))
					} else {
						S = h - 1700
						if uint32(S) < 100 {
							q = base.F64_convert_i32_s(S)
							l = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(q, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(q, float64(0.003336121)), q)), base.F64_mul(base.F64_mul(base.F64_mul(q, float64(-2.66484e-05)), q), q)), float64(86400))
						} else {
							T = h - 1600
							if uint32(T) < 100 {
								r = base.F64_convert_i32_s(T)
								l = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(r, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(r, float64(-0.01532)), r)), base.F64_mul(base.F64_mul(base.F64_mul(r, float64(0.000140272128)), r), r)), float64(86400))
							} else {
								if uint32(h-500) < 1100 {
									f = base.F64_div(base.F64_convert_i32_s(h-1000), float64(100))
									l = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, float64(-556.01)), float64(1574.2)), base.F64_mul(f, base.F64_mul(f, float64(71.23472)))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.319781))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-0.8503463)))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-0.005050998))))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.0083572073)))))))), float64(86400))
								} else {
									if 999 <= uint32(h+499) {
										Q = base.F64_div(base.F64_convert_i32_s(H), float64(100))
										l = base.F64_div(base.F64_add(base.F64_mul(Q, base.F64_mul(Q, float64(32))), float64(-20)), float64(86400))
									} else {
										e = base.F64_div(base.F64_convert_i32_s(h), float64(100))
										l = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(e, float64(-1014.41)), float64(10583.6)), base.F64_mul(e, base.F64_mul(e, float64(33.78311)))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-5.952053))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-0.1798452)))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.022174192))))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.0090316521)))))))), float64(86400))
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		l = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-h), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(H*H), float64(10000)), float64(32)), float64(-20))), float64(86400))
	}
	m.StepsLeft = b
	return base.F64_sub(O, l)
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, cU, ae, bv, z, bw, bx, al, by, am, q, w, af, aA, F, l int32
	var G, U, V, W, X, aB, r, ag, x, ah, y, an, H, n, k, ai int32
	var bz, A, bA, B, I, bB, Y, bC, Z, bD, bE, bF, d, ao, bG, c int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var bH, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, o, p, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, bI, aT, dt, e, bJ, bK, aU, bL, bM, aV int32
	var aW, aX, bN, aY, aZ, bO, a0, bP, bQ, a1, s, t, P, a2, bR, J int32
	var Q, a3, a4, du, a5, bS, dv, bT, bU, bV, dw, bW, bX, bY, bZ, ap int32
	var b0, a6, b1, b2, dx, b3, dy, b4, b5, b6, b7, dz, dA, aq, ar, a7 int32
	var b8, b9, dB, as, at, a8, a9, K, ba, dC, f, bb, bc, dD, g, bd int32
	var be, ca, bf, au, cb, cc, cd, dE, ce, cf, bg, cg, ch, ci, bh, dF int32
	var h, R, aa, E, C, av, aw, S, cj, dG, ck, dH, cl, cm, cn, dI int32
	var co, cp, dJ, aj, ax, u, v, L, bi, cq, dK, N, cr, dL, cs, ay int32
	var ct, dM, T, ab, cu, cv, dN, dO, cw, dP, dQ, dR, cx, dS, dT, ac int32
	var D, cy, cz, bj, bk, bl, bm, bn, dU, i, bo, bp, bq, br, bs, bt int32
	var az, cA, dV, ad, bu, dW, j, dX, O int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, dY, cN, cO, cP int64
	var cQ, cR, cS, cT int64
	ak = 0
	cU = m.G0
	ae = cU - 16
	m.G0 = ae
	if uint32(l1) < uint32(l3) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522140, 79, 21522180)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bv = ak
	z = ak
	bw = 191
	bx = 128
	al = ak
	by = ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(l3) {
		goto r
	}
	bn = 21522332
	dU = m.G0
	i = dU - 32
	m.G0 = i
	if uint32(z) <= uint32(l3) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	cO = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | cO
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | cO
	m.StepsLeft = b - 1
	Fn197(m, 8389200, i+16, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dX = m.G0
	O = dX - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = az
	cT = 154618822656
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = base.I64_extend_i32_u(O+8) | cT
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = base.I64_extend_i32_u(O+12) | cT
	m.StepsLeft = b - 1
	Fn197(m, 8389145, O+16, 21522316)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bu = 21522348
	dW = m.G0
	j = dW - 32
	m.G0 = j
	if uint32(ad) <= uint32(l1) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	cR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(j+12) | cR
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(j+8) | cR
	m.StepsLeft = b - 1
	Fn197(m, 8389200, j+16, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = bo + z
	if uint32(l3) <= uint32(az) {
		goto t
	}
	cA = 1
	dV = 65533
	*(*uint16)(unsafe.Add(a, uint32(l2+az<<(uint(cA)%32)))) = uint16(dV)
	ad = bp + al
	if uint32(ad) <= uint32(l1) {
		bv = bq
		z = az + cA
		bw = br
		bx = bs
		al = ad
		by = bt
		goto q
	}
	goto u
r:
	am = l0 + al
	q = l1 - al
	w = l3 - z
	af = l2 + z<<1
	aA = 0
	F = aA
	l = aA
	G = aA
	U = bv
	V = bw
	W = bx
	X = by
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = l + 1
	r = G
	ag = U
	x = V
	ah = G + am
	y = W
	an = q - G
	H = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto x
	}
	if uint32(q) <= uint32(r) {
		cg = x
		ch = y
		goto j
	}
	if uint32(w) <= uint32(aB) {
		goto k
	}
	bd = 128
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r+am))))
	if base.B2i32(uint32(be) < uint32(y))|base.B2i32(uint32(x) < uint32(be)) != 0 {
		goto y
	}
	ca = ag << 6
	bf = ca | be&63
	au = 1
	cb = r + au
	cc = 191
	cd = H + au
	if F != cd {
		r = cb
		ag = bf
		x = cc
		ah = ah + au
		y = bd
		an = an - au
		H = cd
		goto w
	}
	if F == 3 {
		goto z
	}
	ce = aB
	cf = bf
A:
	*(*uint16)(unsafe.Add(a, uint32(af+l<<1))) = uint16(cf)
	bg = 0
	F = bg
	l = ce
	G = cb
	U = bg
	V = cc
	W = bd
	X = bg
	goto c
f:
	F = 3
	l = L
	G = ac
	U = D & 7
	V = bl
	W = bm
	X = H
	goto c
B:
	cz = cy - 224
	if cz != 0 {
		goto C
	}
	bj = x
	bk = 160
l:
	F = 2
	l = L
	G = ac
	U = D & 15
	V = bj
	W = bk
	X = H
	goto c
D:
	F = 1
	l = L
	G = ac
	U = D & 31
	V = x
	W = y
	X = H
	goto c
E:
	*(*uint16)(unsafe.Add(a, uint32(af+L<<1))) = uint16(D)
	F = 0
	l = cq
	G = ac
	U = ag
	V = x
	W = y
	X = H
	goto c
F:
	m.G0 = ae + 16
	m.StepsLeft = b
	return L + z
G:
	ac = bi + 1
	D = int32(*(*int8)(unsafe.Add(a, uint32(bi+am))))
	if 0 <= D {
		goto E
	}
	if uint32(D) < 4294967234 {
		bo = L
		bp = ac
		bq = ag
		br = x
		bs = y
		bt = H
		goto e
	}
	if uint32(D) < 4294967264 {
		goto D
	}
	cy = D & 255
	if uint32(D) < 4294967280 {
		goto B
	}
	if 4294967285 <= uint32(D) {
		bo = L
		bp = ac
		bq = ag
		br = x
		bs = y
		bt = H
		goto e
	}
	switch cy - 240 {
	case 0:
		goto H
	default:
		bl = x
		bm = y
		goto f
	case 4:
		goto I
	}
k:
	dK = m.G0
	N = dK - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 209
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 21522196
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+28)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 21522300
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = N + 12
	dL = m.G0
	cs = 16
	ay = dL - cs
	m.G0 = ay
	ct = N + 20
	dY = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ct
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = dY
	dM = m.G0
	T = dM - cs
	m.G0 = T
	ab = ay + 4
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if cv&cr != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ab
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+8)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+9)))
	m.StepsLeft = b - 1
	Fn535(m, T, 25335264, dR, dS, dT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = u + l
	bi = v + r
	if uint32(q) <= uint32(bi) {
		goto F
	}
	cq = L + 1
	if uint32(cq) < uint32(w) {
		goto G
	}
	goto k
d:
	if base.B2i32(uint32(n) <= uint32(R))|base.B2i32(uint32(k) <= uint32(aa)) != 0 {
		u = R
		v = aa
		goto b
	}
	E = R
	C = aa
	av = af + (R<<1 + bz)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = C + ai
	S = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if S < 0 {
		goto L
	}
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(S)
	aj = C + 1
M:
	ax = E + 1
	if uint32(k) <= uint32(aj) {
		u = ax
		v = aj
		goto b
	}
	if uint32(ax) < uint32(n) {
		E = ax
		C = aj
		av = av + 2
		goto K
	}
	u = ax
	v = aj
	goto b
N:
	R = Q
	aa = J + 3
	goto d
O:
	bh = 21522604
	dF = m.G0
	h = dF - 32
	m.G0 = h
	if uint32(l) <= uint32(w) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	cL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cL
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cL
	m.StepsLeft = b - 1
	Fn197(m, 8389200, h+16, bh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = 0
	bo = l
	bp = r
	bq = ci
	br = cg
	bs = ch
	bt = ci
	goto e
y:
	cg = 191
	ch = bd
	goto j
x:
	if uint32(r) <= uint32(q) {
		goto Q
	}
	bc = 21522620
	dD = m.G0
	g = dD - 32
	m.G0 = g
	if uint32(r) <= uint32(q) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	cI = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cI
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cI
	m.StepsLeft = b - 1
	Fn197(m, 8389200, g+16, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if uint32(w) < uint32(l) {
		goto O
	}
	n = w - l
	k = q - r
	ai = r + am
	bz = l << 1
	A = af + bz
	bA = 0
	B = bA
	I = bA
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(n) {
		goto T
	}
	aT = 21522572
	dt = m.G0
	e = dt - 32
	m.G0 = e
	if uint32(B) <= uint32(n) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	cC = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cC
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cC
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, aT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = n
	v = bb
	goto b
V:
	ba = 21522588
	dC = m.G0
	f = dC - 32
	m.G0 = f
	if uint32(K) <= uint32(k) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	cF = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | cF
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | cF
	m.StepsLeft = b - 1
	Fn197(m, 8389200, f+16, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bQ = a0 + B
	a1 = a0 + I
	if uint32(k) < uint32(a1+4) {
		R = bQ
		aa = a1
		goto d
	}
	s = bQ
	t = a1
	P = bP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 30 <= uint32((P+62)&255) {
		goto X
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(t+ai+1))))
	if -64 <= b8 {
		goto i
	}
	b9 = 1
	dB = b8&63 | P&31<<6
	*(*uint16)(unsafe.Add(a, uint32(A+s<<(uint(b9)%32)))) = uint16(dB)
	as = t + 2
	at = s + b9
	if at == n {
		bb = as
		goto g
	}
	if uint32(k) < uint32(t+6) {
		R = at
		aa = as
		goto d
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(as+ai))))
	if a8 < 0 {
		s = at
		t = as
		P = a8
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(A+at<<1))) = uint16(a8)
	a9 = s + 2
	K = t + 3
n:
	if uint32(K) <= uint32(k) {
		B = a9
		I = K
		goto S
	}
	goto V
o:
	if Z&15 != 0 {
		goto Y
	}
Z:
	u = B + Z
	v = I + Z
	goto b
T:
	bB = B << 1
	Y = n - B
	bC = k - I
	if uint32(Y) < uint32(bC) {
		goto aa
	}
	Z = bC
ab:
	if int32(uint32(Z)>>4) == 0 {
		goto ac
	}
	bD = 0
	bE = an - I
	if uint32(Y) < uint32(bE) {
		goto ad
	}
	bF = bE
ae:
	d = A + bB
	ao = bD
	bG = bD - int32(uint32(bF)>>4)
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = ao + (I + ah)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(cV|(cW|(cX|(cY|(cZ|(c0|(c1|(c2|(c3|(c4|(c5|(c6|(c7|(c8|(c9|da)))))))))))))))) == 0 {
		goto ag
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(ds)
	bI = bG + 1
	if bI != 0 {
		d = d + 32
		ao = ao + 16
		bG = bI
		goto af
	}
	bJ = Z & 1073741808
	goto o
aa:
	Z = Y
	goto ab
ac:
	bJ = 0
	goto o
ad:
	bF = Y
	goto ae
ag:
	bH = ae + 8
	aC = 0
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aD < aC {
		o = aD
		p = aC
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aD)
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if aE < 0 {
		goto ah
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(aE)
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if aF < 0 {
		goto ai
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aF)
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if aG < 0 {
		goto aj
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if aH < 0 {
		goto ak
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aH)
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if aI < 0 {
		goto al
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(aI)
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	if aJ < 0 {
		goto am
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aJ)
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	if aK < 0 {
		goto an
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aK)
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if aL < 0 {
		goto ao
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aL)
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	if aM < 0 {
		goto ap
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(aM)
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if aN < 0 {
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aN)
	aO = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if aO < 0 {
		goto ar
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(aO)
	aP = int32(*(*int8)(unsafe.Add(a, uint32(c)+12)))
	if aP < 0 {
		goto as
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(aP)
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+13)))
	if aQ < 0 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(aQ)
	aR = int32(*(*int8)(unsafe.Add(a, uint32(c)+14)))
	if aR < 0 {
		goto au
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aR)
	aS = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if aS < 0 {
		goto av
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(aS)
	o = 0
	p = aC
a:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = p
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(o)
	db = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	a0 = db + ao
	bP = dc
	goto m
ah:
	o = aE
	p = 1
	goto a
ai:
	o = aF
	p = 2
	goto a
aj:
	o = aG
	p = 3
	goto a
ak:
	o = aH
	p = 4
	goto a
al:
	o = aI
	p = 5
	goto a
am:
	o = aJ
	p = 6
	goto a
an:
	o = aK
	p = 7
	goto a
ao:
	o = aL
	p = 8
	goto a
ap:
	o = aM
	p = 9
	goto a
aq:
	o = aN
	p = 10
	goto a
ar:
	o = aO
	p = 11
	goto a
as:
	o = aP
	p = 12
	goto a
at:
	o = aQ
	p = 13
	goto a
au:
	o = aR
	p = 14
	goto a
av:
	o = aS
	p = 15
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	cD = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cD
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cD
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, aT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if base.B2i32(uint32(B) <= uint32(n))|base.B2i32(uint32(n) < uint32(n)) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	cB = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cB
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cB
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, aT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bK = an - I
	if uint32(Y) < uint32(bK) {
		goto ax
	}
	aU = bK
ay:
	bL = 4
	bM = int32(uint32(aU)>>(uint(bL)%32)) & 67108863
	aV = A + (bM<<5 + bB)
	aW = ah + (I + bM<<(uint(bL)%32))
	aX = bJ
	bN = aU & 15
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if aY < 0 {
		a0 = aX
		bP = aY
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aY)
	aZ = 1
	bO = bN - aZ
	if bO != 0 {
		aV = aV + 2
		aW = aW + aZ
		aX = aX + aZ
		bN = bO
		goto az
	}
	goto Z
ax:
	aU = Y
	goto ay
i:
	u = s
	v = t
	goto b
X:
	a2 = P & 255
	if uint32(a2) <= 239 {
		goto aA
	}
	b0 = s + 1
	if b0 == n {
		goto i
	}
	a6 = t + ai
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+3))))
	b2 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[0]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+1))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[1]))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+b2))))
	if b1&192<<(uint(b2)%32)|(dx&dy|int32(uint32(b4)>>6)) != 514 {
		goto i
	}
	b5 = 1
	b6 = 63
	b7 = b4 & b6 << 6
	dz = b7 | b1&b6 | 56320
	*(*uint16)(unsafe.Add(a, uint32(A+b0<<(uint(b5)%32)))) = uint16(dz)
	dA = int32(uint32(b3<<12&258048|a2<<18&1835008|b7)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(A+s<<(uint(b5)%32)))) = uint16(dA)
	aq = t + 4
	ar = s + 2
	if ar == n {
		bb = aq
		goto g
	}
	if uint32(k) < uint32(t+8) {
		R = ar
		aa = aq
		goto d
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(aq+ai))))
	if a7 < 0 {
		s = ar
		t = aq
		P = a7
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(A+ar<<1))) = uint16(a7)
	a9 = s + 3
	K = t + 5
	goto n
aA:
	bR = 1
	J = t
	Q = s + bR
	a3 = P
	a4 = A + s<<(uint(bR)%32)
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a3&255)+uint32(_consts[0]))))
	a5 = J + ah
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[1]))))
	bT = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a5+bT))))
	if du&dv|int32(uint32(bU)>>6) != bT {
		goto aC
	}
	bV = 63
	dw = bU&bV | (bS&bV<<6 | a3<<12)
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(dw)
	if Q == n {
		goto aD
	}
	if uint32(k) < uint32(J+7) {
		goto N
	}
	bW = 3
	bX = J + bW
	bY = Q + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5+bW))))
	ap = base.I32_extend8_s(bZ)
	if bZ&240 == 224 {
		J = bX
		Q = bY
		a3 = ap
		a4 = a4 + 2
		goto aB
	}
	if ap < 0 {
		s = Q
		t = bX
		P = ap
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(A+Q<<1))) = uint16(ap)
	a9 = bY
	K = J + 4
	goto n
aD:
	bb = J + 3
	goto g
aC:
	u = Q - 1
	v = J
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	cG = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | cG
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | cG
	m.StepsLeft = b - 1
	Fn197(m, 8389257, f+16, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if base.B2i32(uint32(K) <= uint32(k))|base.B2i32(uint32(k) < uint32(k)) != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	cE = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | cE
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | cE
	m.StepsLeft = b - 1
	Fn197(m, 8389105, f+16, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	cJ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cJ
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cJ
	m.StepsLeft = b - 1
	Fn197(m, 8389257, g+16, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if base.B2i32(uint32(r) <= uint32(q))|base.B2i32(uint32(q) < uint32(q)) != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	cH = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cH
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cH
	m.StepsLeft = b - 1
	Fn197(m, 8389105, g+16, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dE = bf&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(af+aB<<1))) = uint16(dE)
	ce = l + 2
	cf = int32(uint32(ca)>>10) - 10304
	goto A
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	cM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cM
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cM
	m.StepsLeft = b - 1
	Fn197(m, 8389257, h+16, bh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if base.B2i32(uint32(l) <= uint32(w))|base.B2i32(uint32(w) < uint32(w)) != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	cK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cK
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cK
	m.StepsLeft = b - 1
	Fn197(m, 8389105, h+16, bh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if 30 <= uint32((S+62)&255) {
		goto aH
	}
	co = C + 2
	if uint32(k) < uint32(co) {
		u = E
		v = C
		goto b
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	if -65 < cp {
		u = E
		v = C
		goto b
	}
	dJ = cp&63 | S&31<<6
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(dJ)
	aj = co
	goto M
aH:
	if 4294967280 <= uint32(S) {
		u = E
		v = C
		goto b
	}
	cj = C + 3
	if uint32(k) < uint32(cj) {
		u = E
		v = C
		goto b
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(S&255)+uint32(_consts[0]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[1]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dG&dH|int32(uint32(cl)>>6) != 2 {
		u = E
		v = C
		goto b
	}
	cm = 1
	cn = 63
	dI = cl&cn | (ck&cn<<6 | S<<12)
	*(*uint16)(unsafe.Add(a, uint32(A+E<<(uint(cm)%32)))) = uint16(dI)
	u = E + cm
	v = cj
	goto b
J:
	dN = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = int32(uint32(cv) >> 1)
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+8)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+9)))
	m.StepsLeft = b - 1
	Fn535(m, T, 25335236, dO, dP, dQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bl = 143
	bm = y
	goto f
H:
	bl = x
	bm = 144
	goto f
C:
	if cz != 13 {
		bj = x
		bk = y
		goto l
	}
	bj = 159
	bk = y
	goto l
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	cP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | cP
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | cP
	m.StepsLeft = b - 1
	Fn197(m, 8389257, i+16, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.B2i32(uint32(z) <= uint32(l3))|base.B2i32(uint32(l3) < uint32(l3)) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	cN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | cN
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | cN
	m.StepsLeft = b - 1
	Fn197(m, 8389105, i+16, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	cS = 154618822656
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(j+12) | cS
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(j+8) | cS
	m.StepsLeft = b - 1
	Fn197(m, 8389257, j+16, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if base.B2i32(uint32(ad) <= uint32(l1))|base.B2i32(uint32(l1) < uint32(l1)) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	cQ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(j+12) | cQ
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(j+8) | cQ
	m.StepsLeft = b - 1
	Fn197(m, 8389105, j+16, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn865(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, aA, B, aB, e, aC, aD, C, R, aE, aF, D, E, aG, aH, S int32
	var aI, aJ, F, aK, f, aL, aM, G, T, aN, aO, H, I, aP, aQ, U int32
	var V, W, X, Y, g, aR, aS, Z, J, aa, aT, ab, aU, c, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, h, ac, a4, a5, a6, a7, a8, K, ad int32
	var a9, ba, bb, i, ae, bc, bd, be, bf, bg, j, af, bh, bi, bj, bk int32
	var bl, k, ag, bm, bn, bo, bp, bq, L, ah, br, bs, bt, N, ai, bu int32
	var bv, bw, l, aj, bx, by, bz, bA, bB, n, ak, bC, bD, bE, bF, o int32
	var al, bG, bH, bI, bJ, bK, O, am, bL, bM, bN, P, an, bO, bP, bQ int32
	var p, ao, bR, bS, bT, bU, bV, q, ap, bW, bX, bY, bZ, b0, r, aq int32
	var b1, b2, b3, b4, b5, s, ar, b6, b7, b8, b9, ca, t, as, cb, cc int32
	var cd, ce, cf, u, at, cg, ch, ci, cj, ck, v, au, cl, cm, cn, co int32
	var cp, w, av, cq, cr, cs, ct, cu, x, aw, cv, cw, cx, cy, cz, y int32
	var ax, cA, cB, cC, cD, cE, z, ay, cF, cG, cH, cI, cJ, A, Q, cK int32
	var cL, cM, cN, d, cO, cP, cQ, cR, cS, cT, cU int32
	var cV int64
	_, _, _ = aF, aO, aR
	az = base.AtomicLoad32_8u(m, int32(25947020), int32(0))
	if az&1 != 0 {
		goto a
	}
	aA = 25947020
	B = 0
	aB = m.G0
	e = aB - 32
	m.G0 = e
	aC = base.AtomicLoad32_8u(m, aA, B)
	if aC == B {
		goto d
	}
	S = B
e:
	m.G0 = e + 32
	if S == 0 {
		goto a
	}
	aI = base.AtomicLoad32_8u(m, int32(25947792), int32(0))
	if aI&1 != 0 {
		goto b
	}
	aJ = 25947792
	F = 0
	aK = m.G0
	f = aK - 32
	m.G0 = f
	aL = base.AtomicLoad32_8u(m, aJ, F)
	if aL == F {
		goto f
	}
	U = F
g:
	m.G0 = f + 32
	if U == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	if V == 0 {
		goto h
	}
	X = V
i:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if Y == 32 {
		goto j
	}
	Z = X
	J = Y
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = J + 1
	aa = Z + J<<2
	*(*int32)(unsafe.Add(a, uint32(aa+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 191
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	aT = 25947792
	ab = 0
	aU = m.G0
	c = aU - 48
	m.G0 = c
	aV = 1
	base.AtomicStore32_8(m, aT, ab, aV)
	m.StepsLeft = b - 1
	aW = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aW == ab {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, c+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b
	return cU
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	aD = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto o
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C&2 != 0 {
		goto p
	}
	E = C
q:
	if E != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	aH = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto n
	}
	S = base.B2i32(E != 1)
	goto e
p:
	R = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = R | 4
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(aE)
	m.StepsLeft = b - 1
	aF = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if D&2 != 0 {
		R = D
		goto t
	}
	E = D
	goto q
r:
	aG = 2
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(aG)
	goto s
b:
	a1 = int32(*(*int8)(unsafe.Add(a, _consts[6])))
	if a1 < 0 {
		goto u
	}
	a3 = 7
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(a3)
	h = 25947504
v:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(ac)
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(h)+3)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	a6 = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	if a6 < ac {
		goto w
	}
	a8 = 8
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(a8)
	K = 25947516
x:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(K))) = 8751164182992414022
	a9 = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	if a9 < ad {
		goto y
	}
	bb = 5
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bb)
	i = 25947528
z:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(ae)
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if be < ae {
		goto A
	}
	bg = 5
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bg)
	j = 25947540
B:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(af)
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	bj = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if bj < af {
		goto C
	}
	bl = 3
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(bl)
	k = 25947552
D:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(ag)
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bn)
	bo = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	if bo < ag {
		goto E
	}
	bq = 4
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(bq)
	L = 25947564
F:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(L))) = 1701737802
	br = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if br < ah {
		goto G
	}
	bt = 4
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(bt)
	N = 25947576
H:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(N))) = 2037151050
	bu = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	if bu < ai {
		goto I
	}
	bw = 6
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bw)
	l = 25947588
J:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(aj)
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	bz = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if bz < aj {
		goto K
	}
	bB = 9
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(bB)
	n = 25947600
L:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(ak)
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bC)
	cV = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(n))) = cV
	bD = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	if bD < ak {
		goto M
	}
	bF = 7
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bF)
	o = 25947612
N:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(al)
	bG = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(o)+3)) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	bI = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	if bI < al {
		goto O
	}
	bK = 8
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bK)
	O = 25947624
P:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(O))) = 8243102914964778830
	bL = int32(*(*int8)(unsafe.Add(a, _consts[31])))
	if bL < am {
		goto Q
	}
	bN = 8
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(bN)
	P = 25947636
R:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(P))) = 8243102914963531076
	bO = int32(*(*int8)(unsafe.Add(a, _consts[32])))
	if bO < an {
		goto S
	}
	bQ = 3
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(bQ)
	p = 25947648
T:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(ao)
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bR)
	bS = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bS)
	bT = int32(*(*int8)(unsafe.Add(a, _consts[35])))
	if bT < ao {
		goto U
	}
	bV = 3
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(bV)
	q = 25947660
V:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(ap)
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bW)
	bX = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bX)
	bY = int32(*(*int8)(unsafe.Add(a, _consts[38])))
	if bY < ap {
		goto W
	}
	b0 = 3
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(b0)
	r = 25947672
X:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(aq)
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(b1)
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b2)
	b3 = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	if b3 < aq {
		goto Y
	}
	b5 = 3
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(b5)
	s = 25947684
Z:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(ar)
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(b6)
	b7 = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(b7)
	b8 = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	if b8 < ar {
		goto aa
	}
	ca = 3
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(ca)
	t = 25947696
ab:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(as)
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(cb)
	cc = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cc)
	cd = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	if cd < as {
		goto ac
	}
	cf = 3
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(cf)
	u = 25947708
ad:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(at)
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ch)
	ci = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	if ci < at {
		goto ae
	}
	ck = 3
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(ck)
	v = 25947720
af:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(au)
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cm)
	cn = int32(*(*int8)(unsafe.Add(a, _consts[51])))
	if cn < au {
		goto ag
	}
	cp = 3
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(cp)
	w = 25947732
ah:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(av)
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cr)
	cs = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	if cs < av {
		goto ai
	}
	cu = 3
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(cu)
	x = 25947744
aj:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(aw)
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(cv)
	cw = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cw)
	cx = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	if cx < aw {
		goto ak
	}
	cz = 3
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(cz)
	y = 25947756
al:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+3)) = uint8(ax)
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(cA)
	cB = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cB)
	cC = int32(*(*int8)(unsafe.Add(a, _consts[60])))
	if cC < ax {
		goto am
	}
	cE = 3
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(cE)
	z = 25947768
an:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(ay)
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(cF)
	cG = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cG)
	cH = int32(*(*int8)(unsafe.Add(a, _consts[63])))
	if cH < ay {
		goto ao
	}
	cJ = 3
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(cJ)
	A = 25947780
ap:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(Q)
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(cK)
	cL = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cL)
	*(*int32)(unsafe.Add(a, _consts[2])) = 25947504
	cM = 25947020
	cN = m.G0
	d = cN - 48
	m.G0 = d
	cO = 1
	base.AtomicStore32_8(m, cM, Q, cO)
	m.StepsLeft = b - 1
	cP = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cP == Q {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	aM = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto as
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if G&2 != 0 {
		goto at
	}
	I = G
au:
	if I != 1 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	aQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto ar
	}
	U = base.B2i32(I != 1)
	goto g
at:
	T = G
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = T | 4
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aN)
	m.StepsLeft = b - 1
	aO = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if H&2 != 0 {
		T = H
		goto ax
	}
	I = H
	goto au
av:
	aP = 2
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aP)
	goto aw
h:
	W = 25948596
	*(*int32)(unsafe.Add(a, _consts[4])) = W
	X = W
	goto i
j:
	m.StepsLeft = b - 1
	g = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto l
	}
	aR = 25948588
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	Z = g
	J = 0
	goto k
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aY)
	m.StepsLeft = b - 1
	aZ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto az
	}
	if aX&4 != 0 {
		goto aA
	}
aB:
	m.G0 = c + 48
	goto b
aA:
	m.StepsLeft = b - 1
	a0 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto ay
	}
	goto aB
u:
	*(*int32)(unsafe.Add(a, _consts[67])) = 7
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	h = a2
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[69])) = 8
	a7 = *(*int32)(unsafe.Add(a, _consts[70]))
	K = a7
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[71])) = 5
	ba = *(*int32)(unsafe.Add(a, _consts[72]))
	i = ba
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[73])) = 5
	bf = *(*int32)(unsafe.Add(a, _consts[74]))
	j = bf
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[75])) = 3
	bk = *(*int32)(unsafe.Add(a, _consts[76]))
	k = bk
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[77])) = 4
	bp = *(*int32)(unsafe.Add(a, _consts[78]))
	L = bp
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[79])) = 4
	bs = *(*int32)(unsafe.Add(a, _consts[80]))
	N = bs
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[81])) = 6
	bv = *(*int32)(unsafe.Add(a, _consts[82]))
	l = bv
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[83])) = 9
	bA = *(*int32)(unsafe.Add(a, _consts[84]))
	n = bA
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[85])) = 7
	bE = *(*int32)(unsafe.Add(a, _consts[86]))
	o = bE
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[87])) = 8
	bJ = *(*int32)(unsafe.Add(a, _consts[88]))
	O = bJ
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[89])) = 8
	bM = *(*int32)(unsafe.Add(a, _consts[90]))
	P = bM
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[91])) = 3
	bP = *(*int32)(unsafe.Add(a, _consts[92]))
	p = bP
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[93])) = 3
	bU = *(*int32)(unsafe.Add(a, _consts[94]))
	q = bU
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[95])) = 3
	bZ = *(*int32)(unsafe.Add(a, _consts[96]))
	r = bZ
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[97])) = 3
	b4 = *(*int32)(unsafe.Add(a, _consts[98]))
	s = b4
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[99])) = 3
	b9 = *(*int32)(unsafe.Add(a, _consts[100]))
	t = b9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[101])) = 3
	ce = *(*int32)(unsafe.Add(a, _consts[102]))
	u = ce
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[103])) = 3
	cj = *(*int32)(unsafe.Add(a, _consts[104]))
	v = cj
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[105])) = 3
	co = *(*int32)(unsafe.Add(a, _consts[106]))
	w = co
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[107])) = 3
	ct = *(*int32)(unsafe.Add(a, _consts[108]))
	x = ct
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[109])) = 3
	cy = *(*int32)(unsafe.Add(a, _consts[110]))
	y = cy
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[111])) = 3
	cD = *(*int32)(unsafe.Add(a, _consts[112]))
	z = cD
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[113])) = 3
	cI = *(*int32)(unsafe.Add(a, _consts[114]))
	A = cI
	goto ap
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	cR = 1
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(cR)
	m.StepsLeft = b - 1
	cS = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cS != 0 {
		goto aD
	}
	if cQ&4 != 0 {
		goto aE
	}
c:
	m.G0 = d + 48
	goto a
aE:
	m.StepsLeft = b - 1
	cT = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		goto aC
	}
	goto c
	goto c
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, f, g, az, aA, aB, aC, H, aD, aE, I, aF, aG, J, aH, aI int32
	var aJ, K, L, aK, N, aL, aM, O, aN, P, aO, aP, Q, aQ, aR, aS int32
	var h, aT, c, aU, x, aV, aW, aX, aY, aZ, i, a0, R, S, y, j int32
	var T, a1, a2, U, V, z, W, k, a3, X, a4, l, Y, a5, a6, a7 int32
	var a8, a9, n, ba, d, bb, A, bc, bd, be, bf, bg, o, bh, Z, aa int32
	var B, p, ab, bi, bj, ac, ad, C, ae, q, bk, af, bl, r, ag, bm int32
	var bn, bo, ah, s, bp, e, bq, D, br, bs, bt, bu, bv, t, bw, ai int32
	var aj, E, u, ak, bx, by, al, am, F, an, v, bz, ao, bA, w, ap int32
	var bB, bC, bD, aq, G, bE, bF, ar, bG, bH, as, bI, at, bJ, bK, au int32
	var bL int32
	var av, aw, ax int64
	_, _, _, _, _, _ = a0, a5, bh, bm, bw, bB
	ay = m.G0
	f = ay - 192
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch l1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 16:
		goto A
	default:
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	case 25:
		goto H
	case 26:
		goto I
	case 27:
		goto J
	case 28:
		goto K
	case 29:
		goto L
	case 30:
		goto M
	case 31:
		goto N
	}
a:
	m.G0 = f + 192
	m.StepsLeft = b
	return
N:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if l2 != 0 {
		goto O
	}
	au = 0
P:
	bL = bK&65527 | au
	*(*uint16)(unsafe.Add(a, uint32(l0)+116)) = uint16(bL)
	goto a
M:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if l2 != 0 {
		goto Q
	}
	at = 0
R:
	bJ = bI&65531 | at
	*(*uint16)(unsafe.Add(a, uint32(l0)+116)) = uint16(bJ)
	goto a
L:
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(base.B2i32(l2 != 0))
	goto a
K:
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(base.B2i32(l2 != 0))
	goto a
J:
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(base.B2i32(l2 != 0))
	goto a
I:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(base.B2i32(l2 != 0))
	goto a
H:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(base.B2i32(l2 != 0))
	goto a
G:
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(base.B2i32(l2 != 0))
	goto a
F:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(base.B2i32(l2 != 0))
	goto a
E:
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(base.B2i32(l2 != 0))
	goto a
B:
	if l2 == -1 {
		goto S
	}
	as = l2
T:
	*(*int32)(unsafe.Add(a, _consts[123])) = as
	goto a
v:
	if l2 == -1 {
		goto U
	}
	ar = l2
V:
	*(*int32)(unsafe.Add(a, _consts[124])) = ar
	goto a
A:
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto a
	}
D:
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(base.B2i32(l2 == 0))
	goto a
C:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(base.B2i32(l2 != 0))
	goto a
x:
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		goto a
	}
w:
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		goto a
	}
u:
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	m.StepsLeft = b - 1
	aQ = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+164))
	*(*int32)(unsafe.Add(a, _consts[127])) = aR
	goto a
t:
	if l2 == -1 {
		goto ae
	}
	Q = l2
af:
	*(*int32)(unsafe.Add(a, _consts[128])) = Q
	goto a
r:
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		goto a
	}
q:
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		goto a
	}
s:
	if l2 == 0 {
		goto ak
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(aL)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8579583, 0)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	if l2 == 0 {
		goto al
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(aK)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8579444, 0)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	if l2 == 0 {
		goto am
	}
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(K)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8554146, K)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	if l2 == -1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = l2
	goto a
m:
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(base.B2i32(l2 != 0))
	goto a
l:
	if l2 == -1 {
		goto ao
	}
	J = l2
ap:
	*(*int32)(unsafe.Add(a, _consts[134])) = J
	goto a
k:
	if l2 == -1 {
		goto aq
	}
	I = l2
ar:
	*(*int32)(unsafe.Add(a, _consts[135])) = I
	goto a
z:
	if l2 == -1 {
		goto as
	}
	H = l2
at:
	*(*int32)(unsafe.Add(a, _consts[136])) = H
	goto a
y:
	switch l2 {
	case 0:
	case 1:
		goto au
	default:
		goto a
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(aA)
	goto a
au:
	az = 1
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(az)
	goto a
as:
	m.StepsLeft = b - 1
	aB = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+80))
	H = aC
	goto at
aq:
	m.StepsLeft = b - 1
	aD = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	I = aE
	goto ar
ao:
	m.StepsLeft = b - 1
	aF = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	J = aG
	goto ap
an:
	m.StepsLeft = b - 1
	aH = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	*(*int32)(unsafe.Add(a, _consts[132])) = aI
	goto a
am:
	aJ = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(aJ)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8554128, 0)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(L)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8579479, L)
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(N)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8579619, N)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(O)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8475779, O)
	a = m.M
	b = m.StepsLeft
	goto a
aj:
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(aM)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8475791, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(P)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8441909, P)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(aN)
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8441960, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ae:
	m.StepsLeft = b - 1
	aO = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	Q = aP
	goto af
ad:
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
	goto a
ac:
	*(*int32)(unsafe.Add(a, _consts[127])) = 2
	goto a
aa:
	h = g + 840
	aT = m.G0
	c = aT - 16
	m.G0 = c
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	aV = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(x+776)))
	if aW == 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if aX&1 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Fn6654(m, aY, c+4)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	aZ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aZ)
	m.StepsLeft = b - 1
	Fn6653(m, c+4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+3188)), base.Ui32(int32(1))))
	R = *(*int32)(unsafe.Add(a, uint32(i)+112))
	S = R << 2
	y = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if R == 0 {
		z = y
		goto c
	}
	j = y
	T = S
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if a2 != 1 {
		z = j
		goto c
	}
	U = 4
	V = T - U
	if V != 0 {
		j = j + U
		T = V
		goto av
	}
d:
	a5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+3188)), base.Ui32(int32(1))))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	Fn5686(m, a7)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	a8 = 0
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(a8)
	goto a
ab:
	aS = 1
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(aS)
	goto a
c:
	W = S + y
	if z == W {
		goto d
	}
	k = z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(X)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(X)
	m.StepsLeft = b - 1
	Fn3841(m, a3, h, c+4)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(a4)+2308))
	if l != 0 {
		goto ax
	}
ay:
	Y = k + 4
	if Y != W {
		k = Y
		goto aw
	}
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l)+132)) = av
	*(*int64)(unsafe.Add(a, uint32(l)+124)) = av
	goto ay
Y:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(ah)
	s = g + 840
	bp = m.G0
	e = bp - 16
	m.G0 = e
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	br = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(D+776)))
	if bs == ah {
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if bt&1 != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Fn6654(m, bu, e+4)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	bv = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bv)
	m.StepsLeft = b - 1
	Fn6653(m, e+4)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+3188)), base.Ui32(int32(1))))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+112))
	aj = ai << 2
	E = *(*int32)(unsafe.Add(a, uint32(t)+108))
	if ai == 0 {
		F = E
		goto f
	}
	u = E
	ak = aj
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	if by != 1 {
		F = u
		goto f
	}
	al = 4
	am = ak - al
	if am != 0 {
		u = u + al
		ak = am
		goto az
	}
g:
	bB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+3188)), base.Ui32(int32(1))))
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	Fn5686(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b - 1
	Fn4977(m, 30, 8509874, 0)
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	a9 = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(a9)
	n = g + 840
	ba = m.G0
	d = ba - 16
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	bc = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(A+776)))
	if bd == 0 {
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if be&1 != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Fn6654(m, bf, d+4)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	bg = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bg)
	m.StepsLeft = b - 1
	Fn6653(m, d+4)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	bh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aa = Z << 2
	B = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if Z == 0 {
		C = B
		goto i
	}
	p = B
	ab = aa
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if bj != 1 {
		C = p
		goto i
	}
	ac = 4
	ad = ab - ac
	if ad != 0 {
		p = p + ac
		ab = ad
		goto aA
	}
j:
	bm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = b - 1
	Fn5686(m, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b - 1
	Fn4977(m, 30, 8509891, 0)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	ae = aa + B
	if C == ae {
		goto j
	}
	q = C
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	m.StepsLeft = b - 1
	Fn3841(m, bk, n, d+4)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(bl)+2308))
	if r != 0 {
		goto aC
	}
aD:
	ag = q + 4
	if ag != ae {
		q = ag
		goto aB
	}
	goto j
aC:
	*(*int32)(unsafe.Add(a, uint32(r)+140)) = 0
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(r)+132)) = aw
	*(*int64)(unsafe.Add(a, uint32(r)+124)) = aw
	goto aD
f:
	an = aj + E
	if F == an {
		goto g
	}
	v = F
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ao)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ao)
	m.StepsLeft = b - 1
	Fn3841(m, bz, s, e+4)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(bA)+2308))
	if w != 0 {
		goto aF
	}
aG:
	ap = v + 4
	if ap != an {
		v = ap
		goto aE
	}
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(w)+140)) = 0
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(w)+132)) = ax
	*(*int64)(unsafe.Add(a, uint32(w)+124)) = ax
	goto aG
W:
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))), uint32(G))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))), uint32(G))
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8473916, G)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	aq = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))), uint32(aq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))), uint32(aq))
	m.StepsLeft = b - 1
	Fn4977(m, 38, 8473946, 0)
	a = m.M
	b = m.StepsLeft
	goto a
U:
	m.StepsLeft = b - 1
	bE = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+100))
	ar = bF
	goto V
S:
	m.StepsLeft = b - 1
	bG = Fn4962(m, f)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+108))
	as = bH
	goto T
Q:
	at = 4
	goto R
O:
	au = 8
	goto P
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, dC, aU, f, dD, aV, aW, y, K, dE, ah, dF, dG, dH, aq, z int32
	var aX, dI, dJ, ar, ai, as, aj, aY, dK, dL, aZ, dM, a0, dN, at, a1 int32
	var a2, a3, a4, a5, a6, ak, au, dO, al, t, a7, dP, am, dQ, dR, a8 int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, L, a9, d1, ba, bb, an, b int32
	var d2, d3, av, bc, bd, be, d4, bf, bg, A, d5, d6, bh, d7, d8, d9 int32
	var ea, g, bi, aw, eb, ec, bj, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var N, bk, bl, bm, ax, em, bn, en, bo, O, bp, bq, br, B, eo, ep int32
	var bs, eq, er, es, et, h, bt, ay, eu, ev, bu, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, P, bv, bw, bx, az, eF, by, eG, bz, Q, bA, bB int32
	var bC, C, eH, eI, bD, eJ, eK, eL, eM, i, bE, aA, eN, eO, bF, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, R, bG, bH, bI, aB, eY, bJ, eZ int32
	var bK, S, bL, bM, bN, bO, D, e0, e1, bP, e2, e3, e4, e5, j, bQ int32
	var aC, e6, e7, bR, e8, e9, fa, fb, fc, fd, fe, ff, fg, T, bS, bT int32
	var bU, aD, fh, bV, fi, bW, U, bX, bY, bZ, b0, E, fj, fk, b1, fl int32
	var fm, fn, fo, k, b2, aE, fp, fq, b3, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, V, b4, b5, b6, aF, fA, b7, fB, b8, W, b9, ca, cb, F int32
	var fC, fD, cc, fE, fF, fG, fH, l, cd, aG, fI, fJ, ce, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, X, cf, cg, ch, aH, fT, ci, fU, cj, Y int32
	var ck, fV, cl, cm, G, fW, fX, cn, fY, fZ, f0, f1, n, co, aI, f2 int32
	var f3, cp, f4, f5, f6, f7, f8, f9, ga, gb, gc, Z, cq, cr, cs, aJ int32
	var gd, ct, ge, cu, aa, cv, aK, ab, gf, aL, ac, gg, aM, cw, cx, gh int32
	var cy, cz, gi, gj, gk, o, cA, gl, cB, cC, p, cD, gm, gn, cE, gp int32
	var gq, cF, cG, cH, cI, cJ, u, cK, gr, gs, cL, cM, H, gt, gu, cN int32
	var gv, gw, gx, gy, q, cO, aN, gz, gA, cP, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, ad, cQ, cR, cS, aO, gK, cT, gL, cU, ae, cV, aP, af int32
	var gM, aQ, ag, gN, aR, cW, cX, gO, cY, cZ, gP, gQ, gR, r, c0, gS int32
	var c1, c2, s, c3, gT, gU, c4, gV, gW, c5, c6, c7, c8, c9, ao, d int32
	var gX, gY int32
	var da, db, v, aS, ap, dc, dd, de, gZ, df, dg, dh, g0, di, dj, dk int64
	var g1, dl, dm, dn, g2, do, dp, dq, g3, dr, ds, dt, du, dv, dw, aT int64
	var dx, I, dy, dz, dA, J int64
	var g4, w, dB, x float64
	_, _ = gl, gS
	e = 0
	dC = m.G0
	aU = 16
	f = dC - aU
	m.G0 = f
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dD
	if l1 != 0 {
		goto G
	}
	aV = 8637704
H:
	da = *(*int64)(unsafe.Add(a, uint32(aV)))
	aW = f + 12
	if da&-4294967296 != -498216206336 {
		goto v
	}
	y = base.I32_wrap_i64(da)
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	ah = *(*int32)(unsafe.Add(a, uint32(dE)))
	if base.B2i32(25493792 <= uint32(ah))&base.B2i32(uint32(ah) < 25494656) != 0 {
		aj = y
		aY = K
		goto B
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if dF&48 != 0 {
		ar = y
		ai = ah
		as = K
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH != 25437567 {
		ar = y
		ai = ah
		as = K
		goto C
	}
	aq = y
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	z = Fn5120(m, aq)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto J
	}
K:
	if z == 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = *(*int32)(unsafe.Add(a, uint32(aX)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	ar = z
	ai = dJ
	as = aX
C:
	if uint32(ai) < 25493792 {
		goto v
	}
	if uint32(ai) < 25494656 {
		aj = ar
		aY = as
		goto B
	}
v:
	a6 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 636, a6)
	a = m.M
	c = m.StepsLeft
	ak = a6
w:
	if ak == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	au = l2 + 24
N:
	dO = m.G0
	al = dO - 16
	m.G0 = al
	t = *(*int32)(unsafe.Add(a, uint32(aW)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if a7 != 0 {
		L = a7
		goto k
	}
	m.StepsLeft = c - 1
	dP = Fn5319(m, t)
	a = m.M
	c = m.StepsLeft
	if dP != 0 {
		goto O
	}
	am = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-16))))
	if dR&8 == am {
		L = am
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	dS = *(*int32)(unsafe.Add(a, uint32(a8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU != 25489056 {
		L = am
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if dV == 0 {
		L = am
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW)+8))))
	dY = *(*int32)(unsafe.Add(a, uint32(t+32)))
	m.StepsLeft = c - 1
	dZ = Fn5317(m, t)
	a = m.M
	c = m.StepsLeft
	d0 = base.I32_div_u_s(dX-dY, dZ)
	L = d0
k:
	v = *(*int64)(unsafe.Add(a, uint32(au)))
	if v&-2147483648 == -541165879296 {
		goto P
	}
	aS = v & -4294967296
	if aS == -523986010112 {
		ap = 0
		goto x
	}
	if aS == -541165879296 {
		x = base.F64_convert_i32_s(base.I32_wrap_i64(v))
		goto l
	}
	if uint64(v) < 18446743528248705024 {
		goto Q
	}
	if aS != -489626271744 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	if a9&2048 == 0 {
		goto D
	}
	x = base.F64_convert_i32_u(int32(uint32(a9) >> 16))
l:
	if base.F64_lt(x, float64(0))|base.F64_ge(x, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	c = m.StepsLeft
S:
	an = 0
y:
	m.G0 = al + 16
	if an == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	av = *(*int32)(unsafe.Add(a, uint32(d3)))
	bc = 25494368
	if uint32(av) < uint32(bc) {
		goto T
	}
	bd = bc
U:
	if uint32(av) < 25494080 {
		goto V
	}
	be = bd
W:
	d4 = base.I32_div_s(av-be, int32(24))
	switch d4 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	m.G0 = f + 16
	m.StepsLeft = c
	return d
G:
	aV = l2 + aU
	goto H
L:
	a5 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 124, a5)
	a = m.M
	c = m.StepsLeft
	ak = a5
	goto w
B:
	dK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK-16))))
	if dL&8 != 0 {
		goto m
	}
	db = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	if db&-4294967296 == -515396075520 {
		goto m
	}
	aZ = base.I32_wrap_i64(db)
	if aZ == 0 {
		goto m
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+40))))
	if dM&8 == 0 {
		goto m
	}
	a0 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 602, a0)
	a = m.M
	c = m.StepsLeft
	ak = a0
	goto w
J:
	if aq != z {
		aq = z
		goto I
	}
	goto K
m:
	dN = *(*int32)(unsafe.Add(a, uint32(aY)))
	at = *(*int32)(unsafe.Add(a, uint32(dN)))
	a1 = 25494368
	if uint32(at) < uint32(a1) {
		goto af
	}
	a2 = a1
ag:
	if uint32(at) < 25494080 {
		goto ah
	}
	a3 = a2
ai:
	a4 = base.I32_div_s(at-a3, int32(24))
	if base.B2i32(uint32(a4) < 6)|base.B2i32(uint32(a4-9) < 2) != 0 {
		goto aj
	}
	goto v
af:
	a2 = 25494080
	goto ag
ah:
	a3 = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aj
	ak = 1
	goto w
M:
	au = 8637704
	goto N
O:
	bb = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 605, bb)
	a = m.M
	c = m.StepsLeft
	an = bb
	goto y
x:
	if uint64(base.I64_extend_i32_u(L)) <= uint64(ap) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(ap)
	an = 1
	goto y
P:
	ap = v & 2147483647
	goto x
R:
	ap = base.I64_trunc_sat_f64_u(x)
	goto x
Q:
	w = base.F64_reinterpret_i64(v)
al:
	if base.F64_eq(w, float64(0)) != 0 {
		x = float64(0)
		goto l
	}
	if base.F64_eq(w, w) != 0 {
		goto am
	}
	dB = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(w)&9223372036854775807) {
		x = dB
		goto l
	}
	x = base.F64_add(base.F64_trunc(w), float64(0))
	goto l
D:
	m.StepsLeft = c - 1
	d1 = Fn1672(m, l0, au, al+8)
	a = m.M
	c = m.StepsLeft
	if d1 == 0 {
		goto S
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	w = g4
	goto al
am:
	dB = w
	goto an
ak:
	ba = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 596, ba)
	a = m.M
	c = m.StepsLeft
	an = ba
	goto y
j:
	d = 1
	goto a
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cM != 0 {
		goto ao
	}
	H = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt-16))))
	if gu&8 != 0 {
		q = H
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dy&-4294967296 == -515396075520 {
		q = H
		goto b
	}
	cN = base.I32_wrap_i64(dy)
	if cN == 0 {
		q = H
		goto b
	}
	dz = *(*int64)(unsafe.Add(a, uint32(cN+40)))
	if base.B2i32(dz&8 == 0) == 0 {
		goto ap
	}
	if dz&16 == 0 {
		q = H
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gv != 0 {
		q = H
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if gw != 0 {
		q = H
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if gx != 0 {
		q = 1
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	q = base.B2i32(gy != 0)
b:
	cO = q
aq:
	if cO != 0 {
		goto ar
	}
	aN = 596
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz-16))))
	if gA&8 == 0 {
		ae = aN
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gB = *(*int32)(unsafe.Add(a, uint32(cP)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if gD != 25489056 {
		ae = aN
		goto n
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gE == 0 {
		ae = aN
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)+8))))
	gH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(b)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	ad = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto as
	}
	cQ = 25494368
	if uint32(ad) < uint32(cQ) {
		goto at
	}
	cR = cQ
au:
	if uint32(ad) < 25494080 {
		goto av
	}
	cS = cR
aw:
	aO = base.I32_div_s(ad-cS, int32(24))
	if base.B2i32(14 < uint32(aO))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aO)%32))&1 == 0) != 0 {
		goto ax
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[146])))
	cT = gK
ay:
	gL = base.I32_div_u_s(gG-gH, cT)
	cU = gL
az:
	if uint32(cL) < uint32(cU) {
		goto aA
	}
	ae = 596
n:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cm != 0 {
		goto aB
	}
	G = 0
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW-16))))
	if fX&8 != 0 {
		n = G
		goto c
	}
	du = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if du&-4294967296 == -515396075520 {
		n = G
		goto c
	}
	cn = base.I32_wrap_i64(du)
	if cn == 0 {
		n = G
		goto c
	}
	dv = *(*int64)(unsafe.Add(a, uint32(cn+40)))
	if base.B2i32(dv&8 == 0) == 0 {
		goto aC
	}
	if dv&16 == 0 {
		n = G
		goto c
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fY != 0 {
		n = G
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fZ != 0 {
		n = G
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if f0 != 0 {
		n = 1
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	n = base.B2i32(f1 != 0)
c:
	co = n
aD:
	if co != 0 {
		goto aE
	}
	aI = 596
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2-16))))
	if f3&8 == 0 {
		aa = aI
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if f6 != 25489056 {
		aa = aI
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if f7 == 0 {
		aa = aI
		goto o
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f8)+8))))
	ga = *(*int32)(unsafe.Add(a, uint32(b+32)))
	gb = *(*int32)(unsafe.Add(a, uint32(b)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	Z = *(*int32)(unsafe.Add(a, uint32(gc)))
	if base.B2i32(uint32(Z) < 25493792)|base.B2i32(25494656 <= uint32(Z)) != 0 {
		goto aF
	}
	cq = 25494368
	if uint32(Z) < uint32(cq) {
		goto aG
	}
	cr = cq
aH:
	if uint32(Z) < 25494080 {
		goto aI
	}
	cs = cr
aJ:
	aJ = base.I32_div_s(Z-cs, int32(24))
	if base.B2i32(14 < uint32(aJ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aJ)%32))&1 == 0) != 0 {
		goto aK
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[146])))
	ct = gd
aL:
	ge = base.I32_div_u_s(f9-ga, ct)
	cu = ge
aM:
	if uint32(cl) < uint32(cu) {
		goto aN
	}
	aa = 596
o:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aa, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cb != 0 {
		goto aO
	}
	F = 0
	fC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC-16))))
	if fD&8 != 0 {
		l = F
		goto d
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dr&-4294967296 == -515396075520 {
		l = F
		goto d
	}
	cc = base.I32_wrap_i64(dr)
	if cc == 0 {
		l = F
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(cc+40)))
	if base.B2i32(ds&8 == 0) == 0 {
		goto aP
	}
	if ds&16 == 0 {
		l = F
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fE != 0 {
		l = F
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fF != 0 {
		l = F
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fG != 0 {
		l = 1
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	l = base.B2i32(fH != 0)
d:
	cd = l
aQ:
	if cd != 0 {
		goto aR
	}
	aG = 596
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI-16))))
	if fJ&8 == 0 {
		Y = aG
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(ce)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM != 25489056 {
		Y = aG
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fN == 0 {
		Y = aG
		goto p
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ce+16)))
	fP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fO)+8))))
	fQ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fR = *(*int32)(unsafe.Add(a, uint32(b)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	X = *(*int32)(unsafe.Add(a, uint32(fS)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto aS
	}
	cf = 25494368
	if uint32(X) < uint32(cf) {
		goto aT
	}
	cg = cf
aU:
	if uint32(X) < 25494080 {
		goto aV
	}
	ch = cg
aW:
	aH = base.I32_div_s(X-ch, int32(24))
	if base.B2i32(14 < uint32(aH))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aH)%32))&1 == 0) != 0 {
		goto aX
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[146])))
	ci = fT
aY:
	fU = base.I32_div_u_s(fP-fQ, ci)
	cj = fU
aZ:
	if uint32(ca) < uint32(cj) {
		goto a0
	}
	Y = 596
p:
	m.StepsLeft = c - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b0 != 0 {
		goto a1
	}
	E = 0
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj-16))))
	if fk&8 != 0 {
		k = E
		goto e
	}
	do = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if do&-4294967296 == -515396075520 {
		k = E
		goto e
	}
	b1 = base.I32_wrap_i64(do)
	if b1 == 0 {
		k = E
		goto e
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b1+40)))
	if base.B2i32(dp&8 == 0) == 0 {
		goto a2
	}
	if dp&16 == 0 {
		k = E
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fl != 0 {
		k = E
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fm != 0 {
		k = E
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fn != 0 {
		k = 1
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	k = base.B2i32(fo != 0)
e:
	b2 = k
a3:
	if b2 != 0 {
		goto a4
	}
	aE = 596
	fp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp-16))))
	if fq&8 == 0 {
		W = aE
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fr = *(*int32)(unsafe.Add(a, uint32(b3)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 25489056 {
		W = aE
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fu == 0 {
		W = aE
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fv)+8))))
	fx = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fy = *(*int32)(unsafe.Add(a, uint32(b)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	V = *(*int32)(unsafe.Add(a, uint32(fz)))
	if base.B2i32(uint32(V) < 25493792)|base.B2i32(25494656 <= uint32(V)) != 0 {
		goto a5
	}
	b4 = 25494368
	if uint32(V) < uint32(b4) {
		goto a6
	}
	b5 = b4
a7:
	if uint32(V) < 25494080 {
		goto a8
	}
	b6 = b5
a9:
	aF = base.I32_div_s(V-b6, int32(24))
	if base.B2i32(14 < uint32(aF))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aF)%32))&1 == 0) != 0 {
		goto ba
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[146])))
	b7 = fA
bb:
	fB = base.I32_div_u_s(fw-fx, b7)
	b8 = fB
bc:
	if uint32(bZ) < uint32(b8) {
		goto bd
	}
	W = 596
q:
	m.StepsLeft = c - 1
	Fn11038(m, l0, W, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bO != 0 {
		goto be
	}
	D = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0-16))))
	if e1&8 != 0 {
		j = D
		goto f
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dl&-4294967296 == -515396075520 {
		j = D
		goto f
	}
	bP = base.I32_wrap_i64(dl)
	if bP == 0 {
		j = D
		goto f
	}
	dm = *(*int64)(unsafe.Add(a, uint32(bP+40)))
	if base.B2i32(dm&8 == 0) == 0 {
		goto bf
	}
	if dm&16 == 0 {
		j = D
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if e2 != 0 {
		j = D
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e3 != 0 {
		j = D
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if e4 != 0 {
		j = 1
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = base.B2i32(e5 != 0)
f:
	bQ = j
bg:
	if bQ != 0 {
		goto bh
	}
	aC = 596
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6-16))))
	if e7&8 == 0 {
		U = aC
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa != 25489056 {
		U = aC
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fb == 0 {
		U = aC
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bR+16)))
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fc)+8))))
	fe = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ff = *(*int32)(unsafe.Add(a, uint32(b)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	T = *(*int32)(unsafe.Add(a, uint32(fg)))
	if base.B2i32(uint32(T) < 25493792)|base.B2i32(25494656 <= uint32(T)) != 0 {
		goto bi
	}
	bS = 25494368
	if uint32(T) < uint32(bS) {
		goto bj
	}
	bT = bS
bk:
	if uint32(T) < 25494080 {
		goto bl
	}
	bU = bT
bm:
	aD = base.I32_div_s(T-bU, int32(24))
	if base.B2i32(14 < uint32(aD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aD)%32))&1 == 0) != 0 {
		goto bn
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[146])))
	bV = fh
bo:
	fi = base.I32_div_u_s(fd-fe, bV)
	bW = fi
bp:
	if uint32(bN) < uint32(bW) {
		goto bq
	}
	U = 596
r:
	m.StepsLeft = c - 1
	Fn11038(m, l0, U, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bC != 0 {
		goto br
	}
	C = 0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH-16))))
	if eI&8 != 0 {
		i = C
		goto g
	}
	di = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if di&-4294967296 == -515396075520 {
		i = C
		goto g
	}
	bD = base.I32_wrap_i64(di)
	if bD == 0 {
		i = C
		goto g
	}
	dj = *(*int64)(unsafe.Add(a, uint32(bD+40)))
	if base.B2i32(dj&8 == 0) == 0 {
		goto bs
	}
	if dj&16 == 0 {
		i = C
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eJ != 0 {
		i = C
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if eK != 0 {
		i = C
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if eL != 0 {
		i = 1
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	i = base.B2i32(eM != 0)
g:
	bE = i
bt:
	if bE != 0 {
		goto bu
	}
	aA = 596
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN-16))))
	if eO&8 == 0 {
		S = aA
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(bF)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if eR != 25489056 {
		S = aA
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if eS == 0 {
		S = aA
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bF+16)))
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT)+8))))
	eV = *(*int32)(unsafe.Add(a, uint32(b+32)))
	eW = *(*int32)(unsafe.Add(a, uint32(b)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	R = *(*int32)(unsafe.Add(a, uint32(eX)))
	if base.B2i32(uint32(R) < 25493792)|base.B2i32(25494656 <= uint32(R)) != 0 {
		goto bv
	}
	bG = 25494368
	if uint32(R) < uint32(bG) {
		goto bw
	}
	bH = bG
bx:
	if uint32(R) < 25494080 {
		goto by
	}
	bI = bH
bz:
	aB = base.I32_div_s(R-bI, int32(24))
	if base.B2i32(14 < uint32(aB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aB)%32))&1 == 0) != 0 {
		goto bA
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[146])))
	bJ = eY
bB:
	eZ = base.I32_div_u_s(eU-eV, bJ)
	bK = eZ
bC:
	if uint32(bB) < uint32(bK) {
		goto bD
	}
	S = 596
s:
	m.StepsLeft = c - 1
	Fn11038(m, l0, S, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if br != 0 {
		goto bE
	}
	B = 0
	eo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo-16))))
	if ep&8 != 0 {
		h = B
		goto h
	}
	df = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if df&-4294967296 == -515396075520 {
		h = B
		goto h
	}
	bs = base.I32_wrap_i64(df)
	if bs == 0 {
		h = B
		goto h
	}
	dg = *(*int64)(unsafe.Add(a, uint32(bs+40)))
	if base.B2i32(dg&8 == 0) == 0 {
		goto bF
	}
	if dg&16 == 0 {
		h = B
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eq != 0 {
		h = B
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if er != 0 {
		h = B
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if es != 0 {
		h = 1
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	h = base.B2i32(et != 0)
h:
	bt = h
bG:
	if bt != 0 {
		goto bH
	}
	ay = 596
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu-16))))
	if ev&8 == 0 {
		Q = ay
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(bu)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ey != 25489056 {
		Q = ay
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ez == 0 {
		Q = ay
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)+8))))
	eC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	P = *(*int32)(unsafe.Add(a, uint32(eE)))
	if base.B2i32(uint32(P) < 25493792)|base.B2i32(25494656 <= uint32(P)) != 0 {
		goto bI
	}
	bv = 25494368
	if uint32(P) < uint32(bv) {
		goto bJ
	}
	bw = bv
bK:
	if uint32(P) < 25494080 {
		goto bL
	}
	bx = bw
bM:
	az = base.I32_div_s(P-bx, int32(24))
	if base.B2i32(14 < uint32(az))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(az)%32))&1 == 0) != 0 {
		goto bN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[146])))
	by = eF
bO:
	eG = base.I32_div_u_s(eB-eC, by)
	bz = eG
bP:
	if uint32(bq) < uint32(bz) {
		goto bQ
	}
	Q = 596
t:
	m.StepsLeft = c - 1
	Fn11038(m, l0, Q, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
X:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bg != 0 {
		goto bR
	}
	A = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5-16))))
	if d6&8 != 0 {
		g = A
		goto i
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dc&-4294967296 == -515396075520 {
		g = A
		goto i
	}
	bh = base.I32_wrap_i64(dc)
	if bh == 0 {
		g = A
		goto i
	}
	dd = *(*int64)(unsafe.Add(a, uint32(bh+40)))
	if base.B2i32(dd&8 == 0) == 0 {
		goto bS
	}
	if dd&16 == 0 {
		g = A
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if d7 != 0 {
		g = A
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if d8 != 0 {
		g = A
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if d9 != 0 {
		g = 1
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	g = base.B2i32(ea != 0)
i:
	bi = g
bT:
	if bi != 0 {
		goto bU
	}
	aw = 596
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb-16))))
	if ec&8 == 0 {
		O = aw
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ed = *(*int32)(unsafe.Add(a, uint32(bj)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ef != 25489056 {
		O = aw
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if eg == 0 {
		O = aw
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eh)+8))))
	ej = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	N = *(*int32)(unsafe.Add(a, uint32(el)))
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		goto bV
	}
	bk = 25494368
	if uint32(N) < uint32(bk) {
		goto bW
	}
	bl = bk
bX:
	if uint32(N) < 25494080 {
		goto bY
	}
	bm = bl
bZ:
	ax = base.I32_div_s(N-bm, int32(24))
	if base.B2i32(14 < uint32(ax))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ax)%32))&1 == 0) != 0 {
		goto b0
	}
	em = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[146])))
	bn = em
b1:
	en = base.I32_div_u_s(ei-ej, bn)
	bo = en
b2:
	if uint32(bf) < uint32(bo) {
		goto b3
	}
	O = 596
u:
	m.StepsLeft = c - 1
	Fn11038(m, l0, O, 0, 1)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
T:
	bd = 25494080
	goto U
V:
	be = 25493792
	goto W
b3:
	de = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if de&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	bp = base.I32_wrap_i64(de)
	if bp == 0 {
		d = e
		goto a
	}
	gZ = base.AtomicLoad64_8u(m, bp+bf, int32(0))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(gZ)&4294967295 | -541165879296
	goto j
bR:
	bo = bg
	goto b2
bS:
	bi = 1
	goto bT
bU:
	O = 602
	goto u
b0:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	bn = 1
	goto b1
bW:
	bl = 25494080
	goto bX
bY:
	bm = 25493792
	goto bZ
bQ:
	dh = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dh&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	bA = base.I32_wrap_i64(dh)
	if bA == 0 {
		d = e
		goto a
	}
	g0 = base.AtomicLoad64_8u(m, bA+bq, int32(0))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g0 | -541165879296
	goto j
bE:
	bz = br
	goto bP
bF:
	bt = 1
	goto bG
bH:
	Q = 602
	goto t
bN:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	by = 1
	goto bO
bJ:
	bw = 25494080
	goto bK
bL:
	bx = 25493792
	goto bM
bD:
	dk = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dk&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	bL = base.I32_wrap_i64(dk)
	if bL == 0 {
		d = e
		goto a
	}
	bM = 1
	g1 = base.AtomicLoad64_16u(m, bL+bB<<(uint(bM)%32), int32(0))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(g1)&4294967295 | -541165879296
	d = bM
	goto a
br:
	bK = bC
	goto bC
bs:
	bE = 1
	goto bt
bu:
	S = 602
	goto s
bA:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bJ = 1
	goto bB
bw:
	bH = 25494080
	goto bx
by:
	bI = 25493792
	goto bz
bq:
	dn = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dn&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	bX = base.I32_wrap_i64(dn)
	if bX == 0 {
		d = e
		goto a
	}
	bY = 1
	g2 = base.AtomicLoad64_16u(m, bX+bN<<(uint(bY)%32), int32(0))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g2 | -541165879296
	d = bY
	goto a
be:
	bW = bO
	goto bp
bf:
	bQ = 1
	goto bg
bh:
	U = 602
	goto r
bn:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bV = 1
	goto bo
bj:
	bT = 25494080
	goto bk
bl:
	bU = 25493792
	goto bm
bd:
	dq = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dq&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	b9 = base.I32_wrap_i64(dq)
	if b9 == 0 {
		d = e
		goto a
	}
	g3 = base.AtomicLoad64_32u(m, b9+bZ<<2, int32(0))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g3 | -541165879296
	goto j
a1:
	b8 = b0
	goto bc
a2:
	b2 = 1
	goto a3
a4:
	W = 602
	goto q
ba:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	b7 = 1
	goto bb
a6:
	b5 = 25494080
	goto a7
a8:
	b6 = 25493792
	goto a9
a0:
	dt = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dt&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ck = base.I32_wrap_i64(dt)
	if ck == 0 {
		d = e
		goto a
	}
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck+ca<<2)))))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(fV)
	goto j
aO:
	cj = cb
	goto aZ
aP:
	cd = 1
	goto aQ
aR:
	Y = 602
	goto p
aX:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ci = 1
	goto aY
aT:
	cg = 25494080
	goto aU
aV:
	ch = 25493792
	goto aW
aN:
	dw = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dw&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cv = base.I32_wrap_i64(dw)
	if cv == 0 {
		d = e
		goto a
	}
	aK = 0
	aT = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(cv+cl<<3)))))
	dx = aT >> 63
	I = aT ^ dx - dx
	if I == 0 {
		goto b4
	}
	gl = base.B2i32(uint64(I) < 4294967296)
	if uint64(I) < 4294967296 {
		goto b5
	}
	cB = 2
b6:
	cC = 0
	m.StepsLeft = c - 1
	p = Fn5350(m, l0, cB, cC, aK)
	a = m.M
	c = m.StepsLeft
	if p == cC {
		cJ = aK
		goto b7
	}
	cD = p + 8
	gm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(gn) < 3 {
		goto b8
	}
	cE = gm
b9:
	*(*uint32)(unsafe.Add(a, uint32(cE))) = uint32(I)
	if uint64(I) < 4294967296 {
		goto ca
	}
	gp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(gq) < 3 {
		goto cb
	}
	cF = gp
cc:
	cG = cF
	cH = base.I32_wrap_i64(int64(uint64(I) >> 32))
	cI = p
cd:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cH
	cJ = cI
b7:
	u = cJ
E:
	cK = 0
	if base.B2i32(u == cK)|base.B2i32(0 <= aT) == cK {
		goto ce
	}
	if u == 0 {
		d = e
		goto a
	}
cf:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(u) | -493921239040
	goto j
aB:
	cu = cm
	goto aM
aC:
	co = 1
	goto aD
aE:
	aa = 602
	goto o
aK:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ct = 1
	goto aL
aG:
	cr = 25494080
	goto aH
aI:
	cs = 25493792
	goto aJ
b4:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1313)))
	if uint32(aK) < uint32(gf) {
		goto cg
	}
	m.StepsLeft = c - 1
	gk = Fn3396(m, l0, 42)
	a = m.M
	c = m.StepsLeft
	o = gk
z:
	if o == 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	cA = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(cA))
	cG = o
	cH = cA
	cI = o
	goto cd
cg:
	aL = ab + 1424
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	cw = aM + 24
	if !(uint32(cw) <= uint32(gg)) {
		m.StepsLeft = c - 1
		gj = Fn3395(m, l0, 1, 42, 16, aL)
		a = m.M
		c = m.StepsLeft
		o = gj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | cx
	gh = *(*int32)(unsafe.Add(a, uint32(ab)+1440))
	cy = gh + cx
	*(*int32)(unsafe.Add(a, uint32(ab)+1440)) = cy
	cz = aM + 8
	if cy != 200 {
		o = cz
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	*(*int32)(unsafe.Add(a, uint32(ab)+1432)) = gi
	*(*int32)(unsafe.Add(a, uint32(ac)+156)) = aL
	o = cz
	goto z
ch:
	u = 0
	goto E
b5:
	cB = 1
	goto b6
b8:
	cE = cD
	goto b9
ca:
	u = p
	goto E
cb:
	cF = cD
	goto cc
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	gs = gr | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(gs))
	goto cf
aA:
	dA = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dA&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cV = base.I32_wrap_i64(dA)
	if cV == 0 {
		d = e
		goto a
	}
	aP = 0
	J = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(cV+cL<<3)))))
	if J == 0 {
		goto ci
	}
	gS = base.B2i32(uint64(J) < 4294967296)
	if uint64(J) < 4294967296 {
		goto cj
	}
	c1 = 2
ck:
	c2 = 0
	m.StepsLeft = c - 1
	s = Fn5350(m, l0, c1, c2, aP)
	a = m.M
	c = m.StepsLeft
	if s == c2 {
		c9 = aP
		goto cl
	}
	c3 = s + 8
	gT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(gU) < 3 {
		goto cm
	}
	c4 = gT
cn:
	*(*uint32)(unsafe.Add(a, uint32(c4))) = uint32(J)
	if uint64(J) < 4294967296 {
		goto co
	}
	gV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(gW) < 3 {
		goto cp
	}
	c5 = gV
cq:
	c6 = c5
	c7 = base.I32_wrap_i64(int64(uint64(J) >> 32))
	c8 = s
cr:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c7
	c9 = c8
cl:
	ao = c9
F:
	if ao == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ao) | -493921239040
	goto j
ao:
	cU = cM
	goto az
ap:
	cO = 1
	goto aq
ar:
	ae = 602
	goto n
ax:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cT = 1
	goto ay
at:
	cR = 25494080
	goto au
av:
	cS = 25493792
	goto aw
ci:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1313)))
	if uint32(aP) < uint32(gM) {
		goto cs
	}
	m.StepsLeft = c - 1
	gR = Fn3396(m, l0, 42)
	a = m.M
	c = m.StepsLeft
	r = gR
A:
	if r == 0 {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	c0 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(c0))
	c6 = r
	c7 = c0
	c8 = r
	goto cr
cs:
	aQ = af + 1424
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	cW = aR + 24
	if !(uint32(cW) <= uint32(gN)) {
		m.StepsLeft = c - 1
		gQ = Fn3395(m, l0, 1, 42, 16, aQ)
		a = m.M
		c = m.StepsLeft
		r = gQ
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ | cX
	gO = *(*int32)(unsafe.Add(a, uint32(af)+1440))
	cY = gO + cX
	*(*int32)(unsafe.Add(a, uint32(af)+1440)) = cY
	cZ = aR + 8
	if cY != 200 {
		r = cZ
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(af)+1432)) = gP
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = aQ
	r = cZ
	goto A
ct:
	ao = 0
	goto F
cj:
	c1 = 1
	goto ck
cm:
	c4 = c3
	goto cn
co:
	ao = s
	goto F
cp:
	c5 = c3
	goto cq
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eY, c, aE, eZ, e0, e1, e2, bO, bP, e3, e4, d, e5, j, e6, bQ int32
	var x, bR, bS, e7, e8, e9, bT, fa, fb, fc, fd, bU, aF, fe, y, bV int32
	var bW, Y, bX, Z, aG, bY, bZ, aH, ff, b0, b1, b2, b3, aa, aI, aJ int32
	var fg, b4, b5, b6, b7, z, aK, fh, aL, o, ab, b8, b9, ac, ca, aM int32
	var ad, cb, cc, cd, ce, ae, cf, cg, e, aN, ch, A, ci, cj, fi, fj int32
	var fk, ck, fl, fm, fn, fo, cl, aO, fp, B, cm, cn, af, co, ag, aP int32
	var cp, cq, aQ, fq, cr, cs, ct, cu, ah, aR, aS, fr, cv, cw, cx, cy int32
	var C, aT, fs, ft, cz, fu, aU, cA, cB, cC, cD, aV, cE, cF, cG, cH int32
	var aW, D, cI, ai, cJ, cK, f, aX, cL, E, cM, cN, fv, fw, fx, cO int32
	var fy, fz, fA, fB, cP, aY, fC, F, cQ, cR, aj, cS, ak, aZ, cT, cU int32
	var a0, fD, cV, cW, cX, cY, al, a1, a2, fE, cZ, c0, c1, c2, G, a3 int32
	var fF, a4, fG, c3, c4, a5, c5, c6, p, s, fH, a6, c7, fI, a7, c8 int32
	var c9, t, a8, a9, ba, da, H, am, fJ, bb, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, db, I, an, fU, bc, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, u, dc, f5, f6, f7, bd, f8, dd, f9, ga, gb, gc, gd int32
	var ge, gf, gg, de, v, df, gh, gi, gj, be, gk, dg, gl, gm, gn, gp int32
	var gq, gr, gs, gt, bf, dh, di, gu, g, gv, k, gw, dj, J, dk, dl int32
	var gx, gy, gz, dm, gA, gB, gC, gD, dn, bg, gE, K, do, dp, ao, dq int32
	var ap, bh, dr, ds, bi, gF, dt, du, dv, dw, aq, bj, bk, gG, dx, dy int32
	var dz, dA, L, bl, gH, bm, bn, dB, dC, ar, dD, bo, as, dE, dF, at int32
	var dG, dH, h, bp, dI, N, dJ, dK, gI, gJ, gK, dL, gL, gM, gN, gO int32
	var dM, bq, gP, O, dN, dO, au, dP, av, br, dQ, dR, bs, gQ, dS, dT int32
	var dU, dV, aw, bt, bu, gR, dW, dX, dY, dZ, P, bv, gS, d0, d1, gT int32
	var d2, d3, bw, d4, d5, d6, Q, ax, d7, d8, bx, d9, ea, i, by, eb int32
	var R, ec, ed, gU, gV, gW, ee, gX, gY, gZ, g0, ef, bz, g1, S, eg int32
	var eh, ay, ei, az, bA, ej, ek, bB, g2, el, em, en, eo, aA, bC, bD int32
	var g3, ep, eq, er, es, T, bE, g4, bF, g5, et, eu, bG, ev, ew, q int32
	var l, ex, ey, g6, g7, g8, g9, ez, eA, ha, hb, aB, hc, eB, hd, he int32
	var hf, hg, eC, hh, n, bH, hi int32
	var eD, aC, bI, w, eE, eF, hj, eG, bJ, U, eH, hk, eI, hl, hm, bK int64
	var V, eJ, hn, eK, ho, hp, eL, aD, bL, eM, eN, eO, eP, eQ, eR, eS int64
	var hq, eT, bM, W, eU, hr, eV, hs, ht, bN, X, eW, hu, eX, hv, hw int64
	var r int64
	_, _, _ = g6, g8, hc
	eY = m.G0
	c = eY - 80
	m.G0 = c
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD&-4294967296 == -498216206336 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8480583
	m.StepsLeft = b - 1
	Fn11038(m, l0, 700, c+16, 1)
	a = m.M
	b = m.StepsLeft
	eC = 0
W:
	m.G0 = c + 80
	m.StepsLeft = b
	return eC
r:
	hh = m.G0
	n = hh - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8524949
	bH = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, bH, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	hi = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	Fn973(m, hi, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bO
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + bO
	if l1 != 0 {
		goto Y
	}
	bP = 8637704
Z:
	aC = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aC
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e3
	bI = aC & -4294967296
	if bI == -498216206336 {
		goto t
	}
	if bI == -485331304448 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8458491
	m.StepsLeft = b - 1
	Fn11038(m, l0, 703, c, 1)
	a = m.M
	b = m.StepsLeft
	eB = 0
ac:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	he = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	eC = eB
	goto W
U:
	aE = base.I32_wrap_i64(eD)
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 == 25361904 {
		goto X
	}
	goto V
Y:
	bP = l2 + 16
	goto Z
t:
	w = -515396075520
	eE = *(*int64)(unsafe.Add(a, uint32(aE+24)))
	d = base.I32_wrap_i64(eE)
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e5 == 0 {
		r = w
		goto b
	}
	j = base.I32_wrap_i64(aC)
	if bI == -485331304448 {
		goto ad
	}
	bQ = 0
	if j == bQ {
		aL = bQ
		goto u
	}
	x = 0
	bR = j & -1048576
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == x {
		goto ae
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j-8)))
	bT = e9 & 3
af:
	if bT != 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+4)))
	if fb&16 == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(fc-8)))
	if 1 < uint64(eF) {
		eG = eF
		goto w
	}
	aK = 0
x:
	if aK == 0 {
		r = w
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aL = fh
u:
	if eE&-4294967296 != -523986010112 {
		goto ag
	}
	o = 0
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b8 = -2
	b9 = aL * -1640531527
	if uint32(b9) <= 1 {
		goto ai
	}
	ac = b9 & b8
aj:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	aM = int32(uint32(ac) >> (uint(ca) % 32))
	ad = ab + aM<<2
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == 0 {
		r = w
		goto b
	}
	cc = 32 - ca
	cd = int32(1) << (uint(cc) % 32)
	if ac == cb&-2 {
		goto ak
	}
	aU = ab
	cA = cd
	cB = cc
al:
	cC = -1
	cD = int32(int64(cC<<(uint(cB)%32)) ^ int64(cC))
	aV = cD & (aM + 1)
	cE = aU + aV<<2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF == 0 {
		r = w
		goto b
	}
	cG = 2
	cH = aV
	aW = cG
	D = aU + cA<<(uint(cG)%32) + aV<<5
	cI = cF
	ai = cE
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cI&-2 != ac {
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18446743528248705024 <= uint64(bK) {
		goto an
	}
	cJ = 0
ao:
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if 18446743528248705024 <= uint64(V) {
		goto ap
	}
	cK = 0
aq:
	if cJ != cK {
		goto e
	}
	f = base.I32_wrap_i64(bK)
	if V&-4294967296 == -485331304448 {
		goto ar
	}
	aX = base.I32_wrap_i64(V)
	if f == aX {
		p = D
		s = ai
		goto c
	}
	cL = 0
	if base.B2i32(f == cL)|base.B2i32(aX == cL) != 0 {
		goto e
	}
	E = 0
	cM = f & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN == E {
		goto as
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cO = fx & 3
at:
	if cO != 0 {
		goto y
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+4)))
	if fz&16 == 0 {
		goto y
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(fA-8)))
	if 1 < uint64(eJ) {
		eK = eJ
		goto z
	}
	a3 = 0
A:
	if a3 == 0 {
		goto e
	}
	ho = *(*int64)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	fF = Fn1423(m, aX, c+72)
	a = m.M
	b = m.StepsLeft
	if fF == 0 {
		goto r
	}
	hp = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if ho == hp {
		p = D
		s = ai
		goto c
	}
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a4 != 0 {
		goto au
	}
	c3 = 0
av:
	c4 = 2
	a5 = (cH + aW) & cD
	c5 = a4 + a5<<(uint(c4)%32)
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != 0 {
		cH = a5
		aW = aW + 1
		D = a4 + c3<<(uint(c4)%32) + a5<<5
		cI = c6
		ai = c5
		goto am
	}
	r = w
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	eB = 1
	goto ac
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC))+4))
	if e4 != -2 {
		goto t
	}
	goto ab
ad:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = e6
	goto u
f:
	aK = z
	goto x
w:
	*(*int64)(unsafe.Add(a, uint32(c+72))) = eG
	z = 1
	goto f
v:
	if bS != 0 {
		goto aw
	}
	bU = bR + 32
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(bU)))
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+1724))
	if fe == 0 {
		goto ay
	}
	y = *(*int32)(unsafe.Add(a, uint32(aF)+1720))
	bV = -2
	bW = j * -480352335
	if uint32(bW) <= 1 {
		goto az
	}
	Y = bW & bV
aA:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1712)))
	Z = int32(uint32(Y) >> (uint(bX) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(y+Z<<2)))
	if aG == 0 {
		z = x
		goto f
	}
	bY = 32 - bX
	if y != 0 {
		goto aB
	}
	bZ = 0
aC:
	aH = y + bZ<<2
	if Y == aG&-2 {
		goto aD
	}
aE:
	b0 = -1
	b1 = int32(int64(b0<<(uint(bY)%32)) ^ int64(b0))
	b2 = b1 & (Z + 1)
	b3 = *(*int32)(unsafe.Add(a, uint32(y+b2<<2)))
	if b3 == 0 {
		z = x
		goto f
	}
	aa = b2
	aI = b3
	aJ = 2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aI&-2 {
		goto aG
	}
aH:
	b4 = (aa + aJ) & b1
	b5 = *(*int32)(unsafe.Add(a, uint32(y+b4<<2)))
	if b5 != 0 {
		aa = b4
		aI = b5
		aJ = aJ + 1
		goto aF
	}
	z = x
	goto f
ae:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[148])))
	bT = e8
	goto af
aw:
	fd = *(*int32)(unsafe.Add(a, uint32(j-8)))
	bU = fd & -4
	goto ax
ay:
	aK = 0
	goto x
az:
	Y = bV
	goto aA
aB:
	bZ = int32(1) << (uint(bY) % 32)
	goto aC
B:
	if uint32(b7) < 2 {
		z = x
		goto f
	}
	hj = *(*int64)(unsafe.Add(a, uint32(aH+b6<<4)+8))
	eG = hj
	goto w
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(aH+Z<<4)))
	if ff == j {
		b6 = Z
		b7 = aG
		goto B
	}
	goto aE
aG:
	fg = *(*int32)(unsafe.Add(a, uint32(aH+aa<<4)))
	if fg == j {
		b6 = aa
		b7 = aI
		goto B
	}
	goto aH
ag:
	o = d
	goto ah
ai:
	ac = b8
	goto aj
c:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(fH) < 2 {
		r = w
		goto b
	}
	a6 = c + 40
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if c7 != 0 {
		goto aI
	}
	eQ = -515396075520
aJ:
	gu = m.G0
	g = gu - 16
	m.G0 = g
	gv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gv == 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(a6)))
	k = base.I32_wrap_i64(eR)
	if eR&-4294967296 == -485331304448 {
		goto aK
	}
	dj = 0
	if k == dj {
		bm = dj
		goto C
	}
	J = 0
	dk = k & -1048576
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == J {
		goto aL
	}
	gz = *(*int32)(unsafe.Add(a, uint32(k-8)))
	dm = gz & 3
aM:
	if dm != 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+4)))
	if gB&16 == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(gC-8)))
	if 1 < uint64(eS) {
		eT = eS
		goto E
	}
	bl = 0
F:
	if bl == 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = gH
C:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dB = -2
	dC = bm * -1640531527
	if uint32(dC) <= 1 {
		goto aN
	}
	ar = dC & dB
aO:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bo = int32(uint32(ar) >> (uint(dD) % 32))
	as = bn + bo<<2
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if dE == 0 {
		goto a
	}
	if dE&-2 != ar {
		goto g
	}
	if bn != 0 {
		goto aP
	}
	dF = 0
aQ:
	at = bn + dF<<2 + bo<<5
	bM = *(*int64)(unsafe.Add(a, uint32(at)))
	if 18446743528248705024 <= uint64(bM) {
		goto aR
	}
	dG = 0
aS:
	W = *(*int64)(unsafe.Add(a, uint32(a6)))
	if 18446743528248705024 <= uint64(W) {
		goto aT
	}
	dH = 0
aU:
	if dG != dH {
		goto g
	}
	h = base.I32_wrap_i64(bM)
	if W&-4294967296 == -485331304448 {
		goto aV
	}
	bp = base.I32_wrap_i64(W)
	if h == bp {
		q = at
		l = as
		goto d
	}
	dI = 0
	if base.B2i32(h == dI)|base.B2i32(bp == dI) != 0 {
		goto g
	}
	N = 0
	dJ = h & -1048576
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK == N {
		goto aW
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h-8)))
	dL = gK & 3
aX:
	if dL != 0 {
		goto G
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+4)))
	if gM&16 == 0 {
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(gN-8)))
	if 1 < uint64(eU) {
		eV = eU
		goto H
	}
	bv = 0
I:
	if bv == 0 {
		goto g
	}
	hs = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	gS = Fn1423(m, bp, g+8)
	a = m.M
	b = m.StepsLeft
	if gS == 0 {
		goto r
	}
	ht = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if hs == ht {
		q = at
		l = as
		goto d
	}
g:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = -1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	d2 = 32 - gT
	d3 = int32(int64(d1<<(uint(d2)%32)) ^ int64(d1))
	bw = d3 & (bo + 1)
	d4 = d0 + bw<<2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == 0 {
		goto a
	}
	d6 = 2
	Q = d0 + int32(1)<<(uint(d2)%32)<<(uint(d6)%32) + bw<<5
	ax = d4
	d7 = bw
	d8 = d5
	bx = d6
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8&-2 != ar {
		goto h
	}
	bN = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18446743528248705024 <= uint64(bN) {
		goto aZ
	}
	d9 = 0
a0:
	X = *(*int64)(unsafe.Add(a, uint32(a6)))
	if 18446743528248705024 <= uint64(X) {
		goto a1
	}
	ea = 0
a2:
	if d9 != ea {
		goto h
	}
	i = base.I32_wrap_i64(bN)
	if X&-4294967296 == -485331304448 {
		goto a3
	}
	by = base.I32_wrap_i64(X)
	if i == by {
		q = Q
		l = ax
		goto d
	}
	eb = 0
	if base.B2i32(i == eb)|base.B2i32(by == eb) != 0 {
		goto h
	}
	R = 0
	ec = i & -1048576
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed == R {
		goto a4
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i-8)))
	ee = gW & 3
a5:
	if ee != 0 {
		goto J
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+4)))
	if gY&16 == 0 {
		goto J
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(gZ-8)))
	if 1 < uint64(eW) {
		eX = eW
		goto K
	}
	bE = 0
L:
	if bE == 0 {
		goto h
	}
	hv = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	g4 = Fn1423(m, by, g+8)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		goto r
	}
	hw = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if hv == hw {
		q = Q
		l = ax
		goto d
	}
h:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bF != 0 {
		goto a6
	}
	et = 0
a7:
	eu = 2
	bG = (d7 + bx) & d3
	ev = bF + bG<<(uint(eu)%32)
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew != 0 {
		Q = bF + et<<(uint(eu)%32) + bG<<5
		ax = ev
		d7 = bG
		d8 = ew
		bx = bx + 1
		goto aY
	}
a:
	m.G0 = g + 16
	r = eQ
	goto b
ak:
	if ab != 0 {
		goto a8
	}
	ce = 0
a9:
	ae = ab + ce<<2 + aM<<5
	bJ = *(*int64)(unsafe.Add(a, uint32(ae)))
	if 18446743528248705024 <= uint64(bJ) {
		goto ba
	}
	cf = 0
bb:
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if 18446743528248705024 <= uint64(U) {
		goto bc
	}
	cg = 0
bd:
	if cf != cg {
		goto s
	}
	e = base.I32_wrap_i64(bJ)
	if U&-4294967296 == -485331304448 {
		goto be
	}
	aN = base.I32_wrap_i64(U)
	if e == aN {
		p = ae
		s = ad
		goto c
	}
	ch = 0
	if base.B2i32(e == ch)|base.B2i32(aN == ch) != 0 {
		goto s
	}
	A = 0
	ci = e & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == A {
		goto bf
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e-8)))
	ck = fk & 3
bg:
	if ck != 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+4)))
	if fm&16 == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(fn-8)))
	if 1 < uint64(eH) {
		eI = eH
		goto N
	}
	aT = 0
O:
	if aT == 0 {
		goto s
	}
	hl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	fs = Fn1423(m, aN, c+72)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto r
	}
	hm = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if hl == hm {
		p = ae
		s = ad
		goto c
	}
s:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	cz = 32 - ft
	fu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aU = fu
	cA = int32(1) << (uint(cz) % 32)
	cB = cz
	goto al
a8:
	ce = cd
	goto a9
ba:
	cf = base.I32_wrap_i64(int64(uint64(bJ)>>32)) & 15
	goto bb
bc:
	cg = base.I32_wrap_i64(int64(uint64(U)>>32)) & 15
	goto bd
be:
	if e != base.I32_wrap_i64(U) {
		goto s
	}
	p = ae
	s = ad
	goto c
i:
	aT = C
	goto O
N:
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = eI
	C = 1
	goto i
M:
	if cj != 0 {
		goto bh
	}
	cl = ci + 32
bi:
	aO = *(*int32)(unsafe.Add(a, uint32(cl)))
	fp = *(*int32)(unsafe.Add(a, uint32(aO)+1724))
	if fp == 0 {
		goto bj
	}
	B = *(*int32)(unsafe.Add(a, uint32(aO)+1720))
	cm = -2
	cn = e * -480352335
	if uint32(cn) <= 1 {
		goto bk
	}
	af = cn & cm
bl:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1712)))
	ag = int32(uint32(af) >> (uint(co) % 32))
	aP = *(*int32)(unsafe.Add(a, uint32(B+ag<<2)))
	if aP == 0 {
		C = A
		goto i
	}
	cp = 32 - co
	if B != 0 {
		goto bm
	}
	cq = 0
bn:
	aQ = B + cq<<2
	if af == aP&-2 {
		goto bo
	}
bp:
	cr = -1
	cs = int32(int64(cr<<(uint(cp)%32)) ^ int64(cr))
	ct = cs & (ag + 1)
	cu = *(*int32)(unsafe.Add(a, uint32(B+ct<<2)))
	if cu == 0 {
		C = A
		goto i
	}
	ah = ct
	aR = cu
	aS = 2
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == aR&-2 {
		goto br
	}
bs:
	cv = (ah + aS) & cs
	cw = *(*int32)(unsafe.Add(a, uint32(B+cv<<2)))
	if cw != 0 {
		ah = cv
		aR = cw
		aS = aS + 1
		goto bq
	}
	C = A
	goto i
bf:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi<<2)+uint32(_consts[148])))
	ck = fj
	goto bg
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(e-8)))
	cl = fo & -4
	goto bi
bj:
	aT = 0
	goto O
bk:
	af = cm
	goto bl
bm:
	cq = int32(1) << (uint(cp) % 32)
	goto bn
P:
	if uint32(cy) < 2 {
		C = A
		goto i
	}
	hk = *(*int64)(unsafe.Add(a, uint32(aQ+cx<<4)+8))
	eI = hk
	goto N
bo:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ+ag<<4)))
	if fq == e {
		cx = ag
		cy = aP
		goto P
	}
	goto bp
br:
	fr = *(*int32)(unsafe.Add(a, uint32(aQ+ah<<4)))
	if fr == e {
		cx = ah
		cy = aR
		goto P
	}
	goto bs
an:
	cJ = base.I32_wrap_i64(int64(uint64(bK)>>32)) & 15
	goto ao
ap:
	cK = base.I32_wrap_i64(int64(uint64(V)>>32)) & 15
	goto aq
ar:
	if f == base.I32_wrap_i64(V) {
		p = D
		s = ai
		goto c
	}
	goto e
j:
	a3 = G
	goto A
z:
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = eK
	G = 1
	goto j
y:
	if cN != 0 {
		goto bt
	}
	cP = cM + 32
bu:
	aY = *(*int32)(unsafe.Add(a, uint32(cP)))
	fC = *(*int32)(unsafe.Add(a, uint32(aY)+1724))
	if fC == 0 {
		goto bv
	}
	F = *(*int32)(unsafe.Add(a, uint32(aY)+1720))
	cQ = -2
	cR = f * -480352335
	if uint32(cR) <= 1 {
		goto bw
	}
	aj = cR & cQ
bx:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1712)))
	ak = int32(uint32(aj) >> (uint(cS) % 32))
	aZ = *(*int32)(unsafe.Add(a, uint32(F+ak<<2)))
	if aZ == 0 {
		G = E
		goto j
	}
	cT = 32 - cS
	if F != 0 {
		goto by
	}
	cU = 0
bz:
	a0 = F + cU<<2
	if aj == aZ&-2 {
		goto bA
	}
bB:
	cV = -1
	cW = int32(int64(cV<<(uint(cT)%32)) ^ int64(cV))
	cX = cW & (ak + 1)
	cY = *(*int32)(unsafe.Add(a, uint32(F+cX<<2)))
	if cY == 0 {
		G = E
		goto j
	}
	al = cX
	a1 = cY
	a2 = 2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == a1&-2 {
		goto bD
	}
bE:
	cZ = (al + a2) & cW
	c0 = *(*int32)(unsafe.Add(a, uint32(F+cZ<<2)))
	if c0 != 0 {
		al = cZ
		a1 = c0
		a2 = a2 + 1
		goto bC
	}
	G = E
	goto j
as:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[148])))
	cO = fw
	goto at
bt:
	fB = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cP = fB & -4
	goto bu
bv:
	a3 = 0
	goto A
bw:
	aj = cQ
	goto bx
by:
	cU = int32(1) << (uint(cT) % 32)
	goto bz
Q:
	if uint32(c2) < 2 {
		G = E
		goto j
	}
	hn = *(*int64)(unsafe.Add(a, uint32(a0+c1<<4)+8))
	eK = hn
	goto z
bA:
	fD = *(*int32)(unsafe.Add(a, uint32(a0+ak<<4)))
	if fD == f {
		c1 = ak
		c2 = aZ
		goto Q
	}
	goto bB
bD:
	fE = *(*int32)(unsafe.Add(a, uint32(a0+al<<4)))
	if fE == f {
		c1 = al
		c2 = a1
		goto Q
	}
	goto bE
au:
	c3 = int32(1) << (uint(32-fG) % 32)
	goto av
aI:
	fI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = fI
	c8 = c7 << 2
	c9 = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = t + 32
	eL = *(*int64)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(eL&-4294967296 == -523986010112)|base.B2i32(eL&4294967295 == 0) == 0 {
		goto bG
	}
	bf = c9
bH:
	dh = 4
	di = c8 - dh
	if di != 0 {
		a7 = a7 + dh
		c8 = di
		c9 = bf
		goto bF
	}
	eQ = base.I64_extend_i32_u(bf)&1 | -515396075520
	goto aJ
bG:
	aD = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if aD&-4294967296 != -523986010112 {
		goto bI
	}
bJ:
	eO = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(eO) < 18446743571198377984 {
		goto k
	}
	u = base.I32_wrap_i64(eO)
	dc = u & -1048576
	f5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f5 != 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	f7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f6)+8))))
	if f7 == 0 {
		goto k
	}
	bd = u & -1048576
	f8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd|int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(f8)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+16)))
	if f9 == 1 {
		goto bK
	}
bL:
	ge = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, ge, u, gg)
	a = m.M
	b = m.StepsLeft
k:
	*(*int64)(unsafe.Add(a, uint32(a8))) = -523986010112
	de = t + 40
	eP = *(*int64)(unsafe.Add(a, uint32(de)))
	if uint64(eP) < 18446743571198377984 {
		goto l
	}
	v = base.I32_wrap_i64(eP)
	df = v & -1048576
	gh = *(*int32)(unsafe.Add(a, uint32(df)))
	if gh != 0 {
		goto l
	}
	gi = *(*int32)(unsafe.Add(a, uint32(df)+32))
	gj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gi)+8))))
	if gj == 0 {
		goto l
	}
	be = v & -1048576
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be|int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(gk)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(be)+32))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	if gl == 1 {
		goto bM
	}
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, gr, v, gt)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(de))) = -523986010112
	bf = 1
	goto bH
bI:
	bL = *(*int64)(unsafe.Add(a, uint32(t+24)))
	a9 = base.I32_wrap_i64(aD)
	if a9&1 == 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(a9&-2)+8)) = bL
bP:
	ba = base.I32_wrap_i64(bL)
	if ba&1 == 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(ba&-2))) = aD
bR:
	da = t + 16
	eM = *(*int64)(unsafe.Add(a, uint32(da)))
	if uint64(eM) < 18446743571198377984 {
		goto m
	}
	H = base.I32_wrap_i64(eM)
	am = H & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if fJ != 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(am)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+8))))
	if fK == 0 {
		goto m
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(fL)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto m
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if fM == 1 {
		goto bS
	}
bT:
	fR = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, fR, H, fT)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(da))) = -523986010112
	db = t + 24
	eN = *(*int64)(unsafe.Add(a, uint32(db)))
	if uint64(eN) < 18446743571198377984 {
		goto n
	}
	I = base.I32_wrap_i64(eN)
	an = I & -1048576
	fU = *(*int32)(unsafe.Add(a, uint32(an)))
	if fU != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(an)+32))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if fV == 0 {
		goto n
	}
	fW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(fW)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto n
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	if fX == 1 {
		goto bU
	}
bV:
	f2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, f2, I, f4)
	a = m.M
	b = m.StepsLeft
n:
	*(*int64)(unsafe.Add(a, uint32(db))) = -523986010112
	goto bJ
bO:
	m.StepsLeft = b - 1
	Fn3449(m, a9, bL)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3448(m, ba, aD)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	fN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+172)))
	if fO != fQ {
		goto m
	}
	goto bT
bU:
	fY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+68))
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+172)))
	if fZ != f1 {
		goto n
	}
	goto bV
bK:
	ga = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+68))
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc+172)))
	if gb != gd {
		goto k
	}
	goto bL
bM:
	gm = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+68))
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp+172)))
	if gn != gq {
		goto l
	}
	goto bN
aK:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = gw
	goto C
o:
	bl = L
	goto F
E:
	*(*int64)(unsafe.Add(a, uint32(g+8))) = eT
	L = 1
	goto o
D:
	if dl != 0 {
		goto bW
	}
	dn = dk + 32
bX:
	bg = *(*int32)(unsafe.Add(a, uint32(dn)))
	gE = *(*int32)(unsafe.Add(a, uint32(bg)+1724))
	if gE == 0 {
		goto bY
	}
	K = *(*int32)(unsafe.Add(a, uint32(bg)+1720))
	do = -2
	dp = k * -480352335
	if uint32(dp) <= 1 {
		goto bZ
	}
	ao = dp & do
b0:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1712)))
	ap = int32(uint32(ao) >> (uint(dq) % 32))
	bh = *(*int32)(unsafe.Add(a, uint32(K+ap<<2)))
	if bh == 0 {
		L = J
		goto o
	}
	dr = 32 - dq
	if K != 0 {
		goto b1
	}
	ds = 0
b2:
	bi = K + ds<<2
	if ao == bh&-2 {
		goto b3
	}
b4:
	dt = -1
	du = int32(int64(dt<<(uint(dr)%32)) ^ int64(dt))
	dv = du & (ap + 1)
	dw = *(*int32)(unsafe.Add(a, uint32(K+dv<<2)))
	if dw == 0 {
		L = J
		goto o
	}
	aq = dv
	bj = dw
	bk = 2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == bj&-2 {
		goto b6
	}
b7:
	dx = (aq + bk) & du
	dy = *(*int32)(unsafe.Add(a, uint32(K+dx<<2)))
	if dy != 0 {
		aq = dx
		bj = dy
		bk = bk + 1
		goto b5
	}
	L = J
	goto o
aL:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx<<2)+uint32(_consts[148])))
	dm = gy
	goto aM
bW:
	gD = *(*int32)(unsafe.Add(a, uint32(k-8)))
	dn = gD & -4
	goto bX
bY:
	bl = 0
	goto F
bZ:
	ao = do
	goto b0
b1:
	ds = int32(1) << (uint(dr) % 32)
	goto b2
R:
	if uint32(dA) < 2 {
		L = J
		goto o
	}
	hq = *(*int64)(unsafe.Add(a, uint32(bi+dz<<4)+8))
	eT = hq
	goto E
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(bi+ap<<4)))
	if gF == k {
		dz = ap
		dA = bh
		goto R
	}
	goto b4
b6:
	gG = *(*int32)(unsafe.Add(a, uint32(bi+aq<<4)))
	if gG == k {
		dz = aq
		dA = bj
		goto R
	}
	goto b7
aN:
	ar = dB
	goto aO
d:
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ex) < 2 {
		goto a
	}
	if ex&1 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	m.StepsLeft = b - 1
	g8 = Fn1414(m, q)
	a = m.M
	b = m.StepsLeft
b9:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ez = 1
	eA = g9 - ez
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eA
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hb != 0 {
		goto ca
	}
	aB = 0
cb:
	if base.B2i32(uint32(aB) < 5)|base.B2i32(uint32(int32(uint32(aB)>>2)) < uint32(eA)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hc = Fn1425(m, d, int32(uint32(aB)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
aP:
	dF = int32(1) << (uint(32-dD) % 32)
	goto aQ
aR:
	dG = base.I32_wrap_i64(int64(uint64(bM)>>32)) & 15
	goto aS
aT:
	dH = base.I32_wrap_i64(int64(uint64(W)>>32)) & 15
	goto aU
aV:
	if h != base.I32_wrap_i64(W) {
		goto g
	}
	q = at
	l = as
	goto d
p:
	bv = P
	goto I
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = eV
	P = 1
	goto p
G:
	if dK != 0 {
		goto cc
	}
	dM = dJ + 32
cd:
	bq = *(*int32)(unsafe.Add(a, uint32(dM)))
	gP = *(*int32)(unsafe.Add(a, uint32(bq)+1724))
	if gP == 0 {
		goto ce
	}
	O = *(*int32)(unsafe.Add(a, uint32(bq)+1720))
	dN = -2
	dO = h * -480352335
	if uint32(dO) <= 1 {
		goto cf
	}
	au = dO & dN
cg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1712)))
	av = int32(uint32(au) >> (uint(dP) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(O+av<<2)))
	if br == 0 {
		P = N
		goto p
	}
	dQ = 32 - dP
	if O != 0 {
		goto ch
	}
	dR = 0
ci:
	bs = O + dR<<2
	if au == br&-2 {
		goto cj
	}
ck:
	dS = -1
	dT = int32(int64(dS<<(uint(dQ)%32)) ^ int64(dS))
	dU = dT & (av + 1)
	dV = *(*int32)(unsafe.Add(a, uint32(O+dU<<2)))
	if dV == 0 {
		P = N
		goto p
	}
	aw = dU
	bt = dV
	bu = 2
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == bt&-2 {
		goto cm
	}
cn:
	dW = (aw + bu) & dT
	dX = *(*int32)(unsafe.Add(a, uint32(O+dW<<2)))
	if dX != 0 {
		aw = dW
		bt = dX
		bu = bu + 1
		goto cl
	}
	P = N
	goto p
aW:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<2)+uint32(_consts[148])))
	dL = gJ
	goto aX
cc:
	gO = *(*int32)(unsafe.Add(a, uint32(h-8)))
	dM = gO & -4
	goto cd
ce:
	bv = 0
	goto I
cf:
	au = dN
	goto cg
ch:
	dR = int32(1) << (uint(dQ) % 32)
	goto ci
S:
	if uint32(dZ) < 2 {
		P = N
		goto p
	}
	hr = *(*int64)(unsafe.Add(a, uint32(bs+dY<<4)+8))
	eV = hr
	goto H
cj:
	gQ = *(*int32)(unsafe.Add(a, uint32(bs+av<<4)))
	if gQ == h {
		dY = av
		dZ = br
		goto S
	}
	goto ck
cm:
	gR = *(*int32)(unsafe.Add(a, uint32(bs+aw<<4)))
	if gR == h {
		dY = aw
		dZ = bt
		goto S
	}
	goto cn
aZ:
	d9 = base.I32_wrap_i64(int64(uint64(bN)>>32)) & 15
	goto a0
a1:
	ea = base.I32_wrap_i64(int64(uint64(X)>>32)) & 15
	goto a2
a3:
	if i == base.I32_wrap_i64(X) {
		q = Q
		l = ax
		goto d
	}
	goto h
q:
	bE = T
	goto L
K:
	*(*int64)(unsafe.Add(a, uint32(g))) = eX
	T = 1
	goto q
J:
	if ed != 0 {
		goto co
	}
	ef = ec + 32
cp:
	bz = *(*int32)(unsafe.Add(a, uint32(ef)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+1724))
	if g1 == 0 {
		goto cq
	}
	S = *(*int32)(unsafe.Add(a, uint32(bz)+1720))
	eg = -2
	eh = i * -480352335
	if uint32(eh) <= 1 {
		goto cr
	}
	ay = eh & eg
cs:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1712)))
	az = int32(uint32(ay) >> (uint(ei) % 32))
	bA = *(*int32)(unsafe.Add(a, uint32(S+az<<2)))
	if bA == 0 {
		T = R
		goto q
	}
	ej = 32 - ei
	if S != 0 {
		goto ct
	}
	ek = 0
cu:
	bB = S + ek<<2
	if ay == bA&-2 {
		goto cv
	}
cw:
	el = -1
	em = int32(int64(el<<(uint(ej)%32)) ^ int64(el))
	en = em & (az + 1)
	eo = *(*int32)(unsafe.Add(a, uint32(S+en<<2)))
	if eo == 0 {
		T = R
		goto q
	}
	aA = en
	bC = eo
	bD = 2
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == bC&-2 {
		goto cy
	}
cz:
	ep = (aA + bD) & em
	eq = *(*int32)(unsafe.Add(a, uint32(S+ep<<2)))
	if eq != 0 {
		aA = ep
		bC = eq
		bD = bD + 1
		goto cx
	}
	T = R
	goto q
a4:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU<<2)+uint32(_consts[148])))
	ee = gV
	goto a5
co:
	g0 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	ef = g0 & -4
	goto cp
cq:
	bE = 0
	goto L
cr:
	ay = eg
	goto cs
ct:
	ek = int32(1) << (uint(ej) % 32)
	goto cu
T:
	if uint32(es) < 2 {
		T = R
		goto q
	}
	hu = *(*int64)(unsafe.Add(a, uint32(bB+er<<4)+8))
	eX = hu
	goto K
cv:
	g2 = *(*int32)(unsafe.Add(a, uint32(bB+az<<4)))
	if g2 == i {
		er = az
		es = bA
		goto T
	}
	goto cw
cy:
	g3 = *(*int32)(unsafe.Add(a, uint32(bB+aA<<4)))
	if g3 == i {
		er = aA
		es = bC
		goto T
	}
	goto cz
a6:
	et = int32(1) << (uint(32-g5) % 32)
	goto a7
b8:
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	m.StepsLeft = b - 1
	g6 = Fn1414(m, q)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g7 + ey
	goto b9
ca:
	aB = ez << (uint(32-ha) % 32)
	goto cb
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var R uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b9, c, B, aE, ca, cb, cc, cd, ce, j, aF, cf, aG, cg, ch, ci int32
	var cj, ck, cl, e, S, cm, aH, cn, aI, aJ, co, cp, aK, aL, cq, cr int32
	var l, h, cs, ct, cu, aM, cv, cw, cx, cy, k, cz, T, cA, aN, U int32
	var aO, cB, aP, cC, aQ, cD, aR, aS, cE, cF, cG, cH, n, d, C, o int32
	var i, aT, cI, cJ, aU, aV, cK, cL, aW, aX, cM, cN, cO, D, cP, aY int32
	var cQ, cR, aZ, a0, cS, cT, a1, p, cU, q, cV, f, a2, a3, cW, cX int32
	var V, E, a4, cY, a5, a6, F, cZ, a7, a8, a9, ba, W, X, Y, Z int32
	var aa, c0, ab, G, c1, ac, ad, bb, c2, c3, r, c4, g, bc, bd, c5 int32
	var c6, ae, H, be, c7, bf, bg, I, c8, bh, bi, bj, bk, af, ag, ah int32
	var ai, aj, c9, ak, J, da, al, am, bl, s, x, db, dc, bm, bn, bo int32
	var dd, bp, de, df, bq, dg, dh, br, di, dj, dk, dl, an, dm, dn, bs int32
	var do, bt, dp, bu, bv, dq, dr, bw, ds, dt, bx, du, dv, dw, dx, ao int32
	var dy, dz, by, dA int32
	var y, dB, u, K, L, N, O, z, bz, dC, bA, bB, ap, bC, bD, dD int64
	var dE, bE, bF, aq, bG, bH, t, bI, bJ, bK, bL, bM, dF, bN, bO, bP int64
	var dG, ar, bQ, bR, A, bS, bT, as, bU, bV, dH, dI, bW, bX, at, bY int64
	var bZ, P, v, b0 int64
	var au, b1, b2, b3, b4, dJ, Q, av, aw, ax, ay, b5, az, b6, aA, b7 float64
	var aB, b8, w, aC, aD float64
	_, _, _, _, _, _ = c1, da, dm, do, dy, dA
	b9 = m.G0
	c = b9 - 96
	m.G0 = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y&-4294967296 != -498216206336 {
		u = y
		goto g
	}
	B = base.I32_wrap_i64(y)
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == 25361976 {
		goto u
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if cc&48 != 0 {
		u = y
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if ce != 25437567 {
		u = y
		goto g
	}
	j = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if cf&48 != 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if cg != 25437567 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+672))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ci == ck {
		goto y
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	if cl != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	S = e & -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if cm != 0 {
		l = e
		goto b
	}
	aH = S - -64
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH+int32(uint32(e)>>6)&16380-256)))))
	aI = int32(uint32(e) >> 3)
	if int32(uint32(cn)>>(uint(aI)%32))&1 != 0 {
		l = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+32))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	if co != 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if cp == 1 {
		l = e
		goto b
	}
	aK = 1
	aL = aI&131071 + aK
	cq = 0
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH+int32(uint32(aL)>>3)&32764-256)))))
	if int32(uint32(cr)>>(uint(aL)%32))&aK == cq {
		l = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
b:
	h = l
c:
	if h != 0 {
		goto A
	}
B:
	if h == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu == 25361976 {
		T = h
		goto m
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = dB
g:
	if 18446743528248705024 <= uint64(u) {
		goto D
	}
	aM = 0
E:
	switch aM {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto F
	case 6:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dp = m.G1
	bu = 40
	*(*int32)(unsafe.Add(a, uint32(dp+bu))) = bt
	bv = 8530192
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+bu)))
	m.StepsLeft = b - 1
	bw = Fn927(m, dr)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[150]))
	if ds < 0 {
		goto N
	}
	m.StepsLeft = b - 1
	dt = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bx = dt
O:
	du = *(*int32)(unsafe.Add(a, _consts[151]))
	dv = *(*int32)(unsafe.Add(a, _consts[152]))
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if dw == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dx = Fn1018(m, bv)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	dy = Fn985(m, bv, dx, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ao)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	dz = Fn1018(m, bw)
	a = m.M
	b = m.StepsLeft
	by = 25925896
	m.StepsLeft = b - 1
	dA = Fn985(m, bw, dz, 1, by)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[152])) = dv
	*(*int32)(unsafe.Add(a, _consts[151])) = du
	if base.B2i32(bx == 0) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bp = 8530256
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de+40)))
	m.StepsLeft = b - 1
	bq = Fn927(m, df)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, _consts[150]))
	if dg < 0 {
		goto S
	}
	m.StepsLeft = b - 1
	dh = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	br = dh
T:
	di = *(*int32)(unsafe.Add(a, _consts[151]))
	dj = *(*int32)(unsafe.Add(a, _consts[152]))
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if dk == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	dl = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	an = 25925896
	m.StepsLeft = b - 1
	dm = Fn985(m, bp, dl, 1, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, an)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	dn = Fn1018(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = 25925896
	m.StepsLeft = b - 1
	do = Fn985(m, bq, dn, 1, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[152])) = dj
	*(*int32)(unsafe.Add(a, _consts[151])) = di
	if base.B2i32(br == 0) == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd+40))) = bc
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	m.G0 = c + 96
	m.StepsLeft = b
	return bm
m:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0 + 12
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = T
	aN = 16
	au = *(*float64)(unsafe.Add(a, uint32(T+aN)))
	if l1 != 0 {
		goto Y
	}
	U = 8637704
Z:
	K = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint64(K) <= 18446743536838639615 {
		goto aa
	}
	aO = 0
	m.StepsLeft = b - 1
	cB = Fn1672(m, l0, U, c - -64)
	a = m.M
	b = m.StepsLeft
	if cB == aO {
		x = aO
		goto d
	}
ab:
	if uint32(l1) <= 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(L) <= 18446743536838639615 {
		goto ac
	}
	aP = 0
	m.StepsLeft = b - 1
	cC = Fn1672(m, l0, l2+24, c+56)
	a = m.M
	b = m.StepsLeft
	if cC == aP {
		x = aP
		goto d
	}
ad:
	if l1 == 2 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(N) <= 18446743536838639615 {
		goto ae
	}
	aQ = 0
	m.StepsLeft = b - 1
	cD = Fn1672(m, l0, l2+32, c+48)
	a = m.M
	b = m.StepsLeft
	if cD == aQ {
		x = aQ
		goto d
	}
af:
	if uint32(l1) < 4 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if uint64(O) <= 18446743536838639615 {
		goto ag
	}
	aR = 0
	aS = 40
	m.StepsLeft = b - 1
	cE = Fn1672(m, l0, l2+aS, c+aS)
	a = m.M
	b = m.StepsLeft
	if cE == aR {
		x = aR
		goto d
	}
e:
	if base.F64_ne(au, au) != 0 {
		goto ah
	}
	z = base.I64_trunc_sat_f64_s(au)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	n = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ai
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto aj
	}
	aW = C + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aX == 0 {
		goto ak
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cO = Fn1015(m, cM, cN)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aZ = aW
am:
	a0 = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
h:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = cT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		goto an
	}
ao:
	p = cS
ap:
	if p != 0 {
		goto aq
	}
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	a2 = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto ar
	}
	a3 = f + 24
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cW != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 658
	dE = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dE
	bE = 1000
	bF = base.I64_div_s(z, bE)
	aq = (z-bF*bE)>>63 + bF
	if aq < -8640000000000 {
		goto au
	}
	bG = aq
av:
	if 8640000000000 < aq {
		goto aw
	}
	bH = bG
ax:
	m.StepsLeft = b - 1
	cX = Fn6465(m, a3, f+112, bH, c+8)
	a = m.M
	b = m.StepsLeft
	V = 0
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = E & 128
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = E & 15
	if a5 == V {
		X = V
		Y = V
		goto i
	}
	a6 = m.G1
	F = a6 + 52
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cZ != a7&1073741823 {
		ac = 63
		goto j
	}
	if E&3 != 1 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a8 - 1
	ad = 0
ay:
	if ad != 0 {
		bt = ad
		goto n
	}
	bb = cX
az:
	t = base.I64_extend_i32_s(bb) + z
	if uint32(l1) <= 1 {
		goto aA
	}
	if l1 != 2 {
		goto aB
	}
aC:
	bM = 1000
	dF = base.I64_div_s(t, bM)
	bN = base.I64_rem_s(t, bM)
	bO = 63
	bP = base.I64_rem_s(dF+bN>>(uint(bO)%64), int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_s(base.I32_wrap_i64(bP>>(uint(bO)%64))&60 + base.I32_wrap_i64(bP))
	ar = bN
aD:
	Q = base.F64_convert_i32_s(base.I32_wrap_i64(ar) + base.I32_wrap_i64(ar>>63)&1000)
aE:
	bQ = 86400000
	bR = base.I64_div_s(t, bQ)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(Q)&9223372036854775807) {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(av)&9223372036854775807) {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	aw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(aw)&9223372036854775807) {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	ax = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(ax)&9223372036854775807) {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	ay = float64(0)
	if base.F64_eq(Q, ay) != 0 {
		goto aF
	}
	b5 = base.F64_add(base.F64_trunc(Q), ay)
aG:
	az = float64(0)
	if base.F64_eq(av, az) != 0 {
		goto aH
	}
	b6 = base.F64_mul(base.F64_add(base.F64_trunc(av), az), float64(3.6e+06))
aI:
	aA = float64(0)
	if base.F64_eq(aw, aA) != 0 {
		goto aJ
	}
	b7 = base.F64_mul(base.F64_add(base.F64_trunc(aw), aA), float64(60000))
aK:
	aB = float64(0)
	if base.F64_eq(ax, aB) != 0 {
		goto aL
	}
	b8 = base.F64_mul(base.F64_add(base.F64_trunc(ax), aB), float64(1000))
aM:
	w = base.F64_add(b5, base.F64_add(base.F64_add(b6, b7), b8))
f:
	if uint64(base.I64_reinterpret_f64(w)&9223372036854775807) < 9218868437227405312 {
		goto aN
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
aO:
	if base.F64_lt(base.F64_abs(aC), float64(8.6400000864e+15)) != 0 {
		goto aP
	}
	P = int64(-9223372036854775807 - 1)
aQ:
	s = *(*int32)(unsafe.Add(a, uint32(c)+84))
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = v
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = v
	*(*int64)(unsafe.Add(a, uint32(s+56))) = v
	*(*int64)(unsafe.Add(a, uint32(s+48))) = v
	*(*int64)(unsafe.Add(a, uint32(s+40))) = v
	*(*int64)(unsafe.Add(a, uint32(s+32))) = v
	b0 = P >> 63
	if 8640000000000000 < uint64(P^b0-b0) {
		goto aR
	}
	aD = base.F64_convert_i64_s(P)
aS:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = aD
	*(*float64)(unsafe.Add(a, uint32(l2))) = aD
aT:
	x = 1
d:
	db = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bm = x
	bn = db
	bo = dc
	goto p
r:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 76
	bm = 0
	bn = cz
	bo = l0 + 12
	goto p
u:
	T = B
	goto m
w:
	h = j
	goto c
x:
	h = j
	goto c
y:
	h = j
	goto c
z:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
A:
	if j != h {
		j = h
		goto v
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8435064
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto r
H:
	k = 8477382
	goto a
I:
	k = 8534366
	goto a
J:
	cv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	k = cy
	goto a
K:
	k = 8411591
	goto a
M:
	k = 8479425
	goto a
L:
	k = 8493787
	goto a
F:
	k = 8480040
	goto a
G:
	k = 8529440
	goto a
D:
	aM = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto E
Y:
	U = l2 + aN
	goto Z
aa:
	if uint64(K) < 18446743528248705024 {
		goto aU
	}
	b1 = base.F64_convert_i32_s(base.I32_wrap_i64(K))
aV:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = b1
	goto ab
aU:
	b1 = base.F64_reinterpret_i64(K)
	goto aV
ac:
	if uint64(L) < 18446743528248705024 {
		goto aW
	}
	b2 = base.F64_convert_i32_s(base.I32_wrap_i64(L))
aX:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = b2
	goto ad
aW:
	b2 = base.F64_reinterpret_i64(L)
	goto aX
ae:
	if uint64(N) < 18446743528248705024 {
		goto aY
	}
	b3 = base.F64_convert_i32_s(base.I32_wrap_i64(N))
aZ:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = b3
	goto af
aY:
	b3 = base.F64_reinterpret_i64(N)
	goto aZ
ag:
	if uint64(O) < 18446743528248705024 {
		goto a0
	}
	b4 = base.F64_convert_i32_s(base.I32_wrap_i64(O))
a1:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = b4
	goto e
a0:
	b4 = base.F64_reinterpret_i64(O)
	goto a1
ah:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aT
a2:
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Q = dJ
	goto aE
ar:
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+40))) = a2
	goto o
ai:
	p = 0
	goto ap
ak:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 3
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bz
	dC = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dC
	cI = int32(*(*uint16)(unsafe.Add(a, _consts[157])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bz
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = cJ - aT
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		goto a4
	}
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aV == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cK = Fn6462(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cL != 0 {
		goto h
	}
a6:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto a6
a4:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a5
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 3
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if D == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = cP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cQ + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = cR
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ao
aq:
	cU = m.G0
	q = cU - 32
	m.G0 = q
	bA = 1000
	bB = base.I64_div_s(z, bA)
	ap = (z-bB*bA)>>63 + bB
	if ap < -8640000000000 {
		goto a7
	}
	bC = ap
a8:
	if 8640000000000 < ap {
		goto a9
	}
	bD = bC
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	dD = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dD
	m.StepsLeft = b - 1
	cV = Fn6465(m, p, p+88, bD, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	bb = cV
	goto az
a7:
	bC = -8639999913600
	goto a8
a9:
	bD = 8640000000000
	goto ba
as:
	m.StepsLeft = b - 1
	Fn6461(m, a3)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	bG = -8639999913600
	goto av
aw:
	bH = 8640000000000
	goto ax
j:
	ad = ac
	goto ay
i:
	Z = f + 4
bb:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	c0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Z))), base.Ui32(aa), base.Ui32(X)))
	if aa != c0 {
		goto bb
	}
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(a4 == ab) == ab {
		goto bc
	}
bd:
	G = 0
	if base.B2i32(cY == G)&base.B2i32(G <= aa) != 0 {
		ac = G
		goto j
	}
	c1 = base.AtomicNotify(m, Z, int32(0), int32(1))
	ac = G
	goto j
q:
	if a4 != 0 {
		goto be
	}
bf:
	a9 = a7 << 1 & (E << 29) >> 31 & 2147483647
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ba))) = W
	if W == a6+124 {
		X = a9
		Y = F
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(W-4))) = ba
	X = a9
	Y = F
	goto i
be:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = f + 16
	goto bf
bc:
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = 0
	goto bd
aB:
	if 3 < uint32(l1) {
		goto a2
	}
	dG = base.I64_rem_s(t, int64(1000))
	ar = dG
	goto aD
aA:
	bI = 60000
	bJ = base.I64_div_s(t, bI)
	bK = 63
	bL = base.I64_rem_s((t-bJ*bI)>>(uint(bK)%64)+bJ, int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_s(base.I32_wrap_i64(bL>>(uint(bK)%64))&60 + base.I32_wrap_i64(bL))
	goto aC
aF:
	b5 = ay
	goto aG
aH:
	b6 = az
	goto aI
aJ:
	b7 = aA
	goto aK
aL:
	b8 = aB
	goto aM
aN:
	aC = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((t-bR*bQ)>>63+bR)), float64(8.64e+07)), w)
	goto aO
aP:
	A = base.I64_trunc_sat_f64_s(aC)
	if p != 0 {
		goto bg
	}
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	bc = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto X
	}
	bd = g + 24
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if c5 != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 657
	dI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = dI
	bW = 1000
	bX = base.I64_div_s(A, bW)
	at = (A-bX*bW)>>63 + bX
	if at < -8640000000000 {
		goto bj
	}
	bY = at
bk:
	if 8640000000000 < at {
		goto bl
	}
	bZ = bY
bm:
	m.StepsLeft = b - 1
	c6 = Fn6465(m, bd, g+72, bZ, c)
	a = m.M
	b = m.StepsLeft
	ae = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	be = H & 128
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = H & 15
	if bf == ae {
		ag = ae
		ah = ae
		goto k
	}
	bg = m.G1
	I = bg + 52
	c8 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c8 != bh&1073741823 {
		al = 63
		goto l
	}
	if H&3 != 1 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bi == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bi - 1
	am = 0
bn:
	if am != 0 {
		bt = am
		goto n
	}
	bl = c6
bo:
	P = A - base.I64_extend_i32_s(bl)
	goto aQ
bg:
	c3 = m.G0
	r = c3 - 32
	m.G0 = r
	bS = 1000
	bT = base.I64_div_s(A, bS)
	as = (A-bT*bS)>>63 + bT
	if as < -8640000000000 {
		goto bp
	}
	bU = as
bq:
	if 8640000000000 < as {
		goto br
	}
	bV = bU
bs:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	dH = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dH
	m.StepsLeft = b - 1
	c4 = Fn6465(m, p, p+48, bV, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bl = c4
	goto bo
bp:
	bU = -8639999913600
	goto bq
br:
	bV = 8640000000000
	goto bs
bh:
	m.StepsLeft = b - 1
	Fn6461(m, bd)
	a = m.M
	b = m.StepsLeft
	goto bi
bj:
	bY = -8639999913600
	goto bk
bl:
	bZ = 8640000000000
	goto bm
l:
	am = al
	goto bn
k:
	ai = g + 4
bt:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	c9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ai))), base.Ui32(aj), base.Ui32(ag)))
	if aj != c9 {
		goto bt
	}
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(be == ak) == ak {
		goto bu
	}
bv:
	J = 0
	if base.B2i32(c7 == J)&base.B2i32(J <= aj) != 0 {
		al = J
		goto l
	}
	da = base.AtomicNotify(m, ai, int32(0), int32(1))
	al = J
	goto l
t:
	if be != 0 {
		goto bw
	}
bx:
	bj = bh << 1 & (H << 29) >> 31 & 2147483647
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	if af == bg+124 {
		ag = bj
		ah = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(af-4))) = bk
	ag = bj
	ah = I
	goto k
bw:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = g + 16
	goto bx
bu:
	*(*int32)(unsafe.Add(a, uint32(ah)+80)) = 0
	goto bv
aR:
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aS
S:
	br = 0
	goto T
V:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto W
N:
	bx = 0
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn1762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ct, aU, cu, cv, cw, aV, cx, K, q, cy, aW, r, cz, cA, aj int32
	var cB, ak, f, i, d, g, c, s, cC, t, cD, u, cE, L, cF, N int32
	var aX, O, al, aY, aZ, P, am, cG, an, Q, ao, ap, e, cH, aq, cI int32
	var cJ, ar, a0, a1, a2, a3, a4, cK, cL, a5, a6, cM, a7, as, a8, a9 int32
	var ba, bb, bc, cN, cO, bd, be, j, cP, at, au, bf, cQ, bg, cR, cS int32
	var cT, av, aw, bh, cU, bi, cV, bj, cW, cX, cY, bk, cZ, h, ax, c0 int32
	var bl, c1, ay, c2, c3, R, az, bm, c4, bn, c5, c6, c7, aA, S, aB int32
	var bo, c8, bp, c9, bq, da, db, dc, br, dd, k, bs, v, bt, bu, de int32
	var T, bv, df, aC, U, aD, bw, dg, bx, dh, di, dj, aE, V, aF, by int32
	var dk, bz, dl, bA, dm, dn, do, bB, dp, l, bC, dq, bD, w, aG, dr int32
	var x, ds, W, y, dt, bE, bF, bG, du, bH, dv, dw, bI, bJ, dx, bK int32
	var dy, bL, dz, dA, dB, bM, dC, n, aH, dD, bN, bO, z, aI, dE, bP int32
	var dF, bQ, bR, A, dG, bS, aJ, dH, bT, dI, bU, aK, bV, X, B, bW int32
	var dJ, Y, dK, bX, C, dL, bY, aL, dM, bZ, dN, D, dO, Z, E, dP int32
	var b0, b1, b2, dQ, b3, dR, dS, b4, b5, dT, b6, dU, b7, dV, dW, dX int32
	var b8, dY, o, aM, dZ, b9, ca, F, aN, d0, cb, d1, cc, cd, G, d2 int32
	var ce, aO, d3, cf, d4, cg, aP, ch, aa, H, ci, cj, d5, ab, d6, d7 int32
	var ac, d8, d9, ad, ea, eb, aQ, ck, ec, ed, I, aR, cl, ee, cm, ef int32
	var eg, eh, aS, ae, aT, cn, ei, co, ej, cp, ek, el, em, cq, en, p int32
	var cr, eo, ep, af, eq, ag, ah, er, ai, es, et, cs int32
	_ = cG
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if J != 1088 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ct == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aU == cu {
		goto q
	}
	aV = aU
r:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = cx + aV*28
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2305843348516110336
	*(*int64)(unsafe.Add(a, uint32(K))) = 2305843352811077631
s:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = et + cs
	m.StepsLeft = b
	return cs
a:
	m.StepsLeft = b
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch cy - 1047 {
	case 0:
		goto t
	default:
	case 10, 11, 31:
		goto u
	case 42:
		goto v
	case 52:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8602293
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	cv = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aV = cw
	goto r
d:
	er = m.G0
	ai = er - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	m.StepsLeft = b - 1
	es = Fn10873(m, 8584077, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = es
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ep = m.G0
	af = ep - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(af))) = aT
	m.StepsLeft = b - 1
	eq = Fn10873(m, 8584077, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = eq
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b
	return 1
t:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(ck)+60))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+69)))
	if ed&24 != 0 {
		goto y
	}
	I = ec
z:
	if I&-268435456 == 268435456 {
		goto A
	}
	aS = aQ
B:
	if J == 1088 {
		goto C
	}
	ae = I
D:
	if ae&-268435456 == 268435456 {
		goto E
	}
F:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if cp == ek {
		goto G
	}
	cq = cp
H:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	p = en + cq*28
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eo + cr
	goto j
k:
	d9 = m.G0
	ad = d9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	m.StepsLeft = b - 1
	ea = Fn10873(m, 8584077, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = ea
	base.Wasm_trap_unreachable()
	for {
	}
I:
	d7 = m.G0
	ac = d7 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ac))) = au
	m.StepsLeft = b - 1
	d8 = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d5 = m.G0
	ab = d5 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw
	m.StepsLeft = b - 1
	d6 = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = d6
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bs == 0 {
		goto K
	}
	v = bs
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bt == 1148 {
		goto M
	}
	T = v
	bv = bt
N:
	switch bv&65535 - 1023 {
	case 0:
		goto O
	default:
	case 7:
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if bX == 0 {
		goto b
	}
	C = bX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	switch dL - 1097 {
	case 0:
		bZ = C
		goto R
	case 1:
		bY = 16
		goto S
	default:
	}
	bY = 20
S:
	aL = *(*int32)(unsafe.Add(a, uint32(C+bY)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if dM != 1148 {
		D = aL
		goto T
	}
	bZ = aL
R:
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	D = dN
T:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	switch dO - 1023 {
	case 0:
		goto U
	default:
	case 7:
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cd == 0 {
		goto W
	}
	G = cd
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	switch d2 - 1097 {
	case 0:
		cf = G
		goto Y
	case 1:
		ce = 16
		goto Z
	default:
	}
	ce = 20
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(G+ce)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if d3 != 1148 {
		cg = aO
		goto aa
	}
	cf = aO
Y:
	d4 = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	cg = d4
aa:
	m.StepsLeft = b - 1
	aP = Fn1764(m, l0, cg)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		aa = aP
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ch != 0 {
		G = ch
		goto X
	}
	aa = aP
g:
	H = aa
e:
	if H != 0 {
		goto ab
	}
	goto a
w:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if R&-268435456 == 268435456 {
		goto ac
	}
	aA = ay
ad:
	if J == 1088 {
		goto ae
	}
	S = R
af:
	if S&-268435456 == 268435456 {
		goto ag
	}
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bq == da {
		goto ai
	}
	br = bq
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	k = dd + br*28
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	goto s
v:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aW == 0 {
		goto ak
	}
	r = aW
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = f + 88
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int32)(unsafe.Add(a, uint32(i)+532))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(g) < uint32(c) {
		goto am
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b
	return 1
l:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+616))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if cz == 0 {
		goto an
	}
	if uint32(aq) <= uint32(e) {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f+92)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cM+e<<2)))
	m.StepsLeft = b - 1
	as = Fn3281(m, f+24, e, d, a7, d-a7, f+1040)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ao
	}
	bb = 1073741823
	if uint32(as-bb) < 3221225472 {
		j = bb
		goto c
	}
	bc = 1073741823
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	bd = cO + as
	if uint32(bc) <= uint32(bd) {
		goto ap
	}
	be = bd
aq:
	j = be
c:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if ak&-268435456 == 268435456 {
		goto ar
	}
	av = at
as:
	if aj&-268435456 == 268435456 {
		goto at
	}
au:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bj == cW {
		goto av
	}
	bk = bj
aw:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h = cZ + bk*28
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e + cH
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c0 + 1
	bl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bl == ax {
		goto j
	}
	r = bl
	goto al
ax:
	m.StepsLeft = b - 1
	Fn10874(m, P, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn10874(m, L, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn10874(m, u, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn10874(m, t, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(s+g<<2)))
	if uint32(cC) <= uint32(d) {
		goto aB
	}
	N = 0
aC:
	aX = c - 2
	if uint32(aX) <= uint32(N) {
		goto aD
	}
	O = N
	al = aX
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	aZ = int32(uint32(al-O)>>(uint(aY)%32)) + O
	P = aZ + aY
	if uint32(c) <= uint32(P) {
		goto ax
	}
	am = *(*int32)(unsafe.Add(a, uint32(s+P<<2)))
	cG = base.B2i32(uint32(d) < uint32(am))
	if uint32(d) < uint32(am) {
		goto aF
	}
	an = al
aG:
	if uint32(d) < uint32(am) {
		goto aH
	}
	Q = P
aI:
	if uint32(Q) < uint32(an) {
		O = Q
		al = an
		goto aE
	}
	ao = Q
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ao
	ap = ao
m:
	e = ap
	goto l
aB:
	t = g + 1
	if uint32(c) <= uint32(t) {
		goto aA
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s+t<<2)))
	if uint32(d) < uint32(cD) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = t
	u = g + 2
	if uint32(c) <= uint32(u) {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s+u<<2)))
	if uint32(d) < uint32(cE) {
		ap = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = u
	L = g + 3
	if uint32(c) <= uint32(L) {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(s+L<<2)))
	if uint32(d) < uint32(cF) {
		ap = u
		goto m
	}
	N = L
	goto aC
aK:
	e = g
	goto l
aD:
	ao = N
	goto aJ
aF:
	an = aZ
	goto aG
aH:
	Q = O
	goto aI
an:
	if uint32(aq) <= uint32(e) {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+e<<2)))
	ar = d - cJ
	if e != 0 {
		goto aL
	}
	a3 = 1073741823
	if uint32(ar-a3) < 3221225472 {
		j = a3
		goto c
	}
	a4 = 1073741823
	cK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+52))
	a5 = cL + ar
	if uint32(a4) <= uint32(a5) {
		goto aM
	}
	a6 = a5
aN:
	j = a6
	goto c
aL:
	a0 = 1073741823
	a1 = ar + 1
	if uint32(a0) <= uint32(a1) {
		goto aO
	}
	a2 = a1
aP:
	j = a2
	goto c
aO:
	a2 = a0
	goto aP
aM:
	a6 = a4
	goto aN
ao:
	a8 = 1073741823
	a9 = as + 1
	if uint32(a8) <= uint32(a9) {
		goto aQ
	}
	ba = a9
aR:
	j = ba
	goto c
aQ:
	ba = a8
	goto aR
ap:
	be = bc
	goto aq
ar:
	au = ak & 268435455
	bf = *(*int32)(unsafe.Add(a, uint32(at)+276))
	if uint32(bf) <= uint32(au) {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+272))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ+au<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cR | 6
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	av = cT
	goto as
at:
	aw = aj & 268435455
	bh = *(*int32)(unsafe.Add(a, uint32(av)+276))
	if uint32(bh) <= uint32(aw) {
		goto J
	}
	cU = *(*int32)(unsafe.Add(a, uint32(av)+272))
	bi = *(*int32)(unsafe.Add(a, uint32(cU+aw<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cV | 6
	goto au
av:
	m.StepsLeft = b - 1
	cX = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bk = cY
	goto aw
ac:
	az = R & 268435455
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+276))
	if uint32(bm) <= uint32(az) {
		ag = az
		ah = bm
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)+272))
	bn = *(*int32)(unsafe.Add(a, uint32(c4+az<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = c5 | 6
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aA = c7
	goto ad
ae:
	S = 536870991
	goto af
ag:
	aB = S & 268435455
	bo = *(*int32)(unsafe.Add(a, uint32(aA)+276))
	if uint32(bo) <= uint32(aB) {
		ag = aB
		ah = bo
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	bp = *(*int32)(unsafe.Add(a, uint32(c8+aB<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = c9 | 6
	goto ah
ai:
	m.StepsLeft = b - 1
	db = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	br = dc
	goto aj
K:
	m.StepsLeft = b
	return 1
aS:
	m.StepsLeft = b
	return 1
b:
	cj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cj != 0 {
		v = cj
		goto L
	}
	goto aS
aT:
	dJ = m.G0
	Y = dJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF
	m.StepsLeft = b - 1
	dK = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = dK
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bD = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if bD == 0 {
		goto b
	}
	w = bD
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aG == 1024 {
		goto n
	}
	if aG != 1148 {
		goto aV
	}
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = dr
aX:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch ds - 1023 {
	case 0:
		goto aY
	default:
	case 7:
		goto aZ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bR == 0 {
		goto a0
	}
	A = bR
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	switch dG - 1097 {
	case 0:
		bT = A
		goto a2
	case 1:
		bS = 16
		goto a3
	default:
	}
	bS = 20
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(A+bS)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if dH != 1148 {
		bU = aJ
		goto a4
	}
	bT = aJ
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bU = dI
a4:
	m.StepsLeft = b - 1
	aK = Fn1764(m, l0, bU)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		X = aK
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bV != 0 {
		A = bV
		goto a1
	}
	X = aK
h:
	B = X
f:
	if B != 0 {
		goto n
	}
	goto a
P:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(df)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if U&-268435456 == 268435456 {
		goto a5
	}
	aE = aC
a6:
	if J == 1088 {
		goto a7
	}
	V = U
a8:
	if V&-268435456 == 268435456 {
		goto a9
	}
ba:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bA == dm {
		goto bb
	}
	bB = bA
bc:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = dp + bB*28
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dq + bC
	goto b
M:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+16))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	T = bu
	bv = de
	goto N
a5:
	aD = U & 268435455
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+276))
	if uint32(bw) <= uint32(aD) {
		ag = aD
		ah = bw
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+272))
	bx = *(*int32)(unsafe.Add(a, uint32(dg+aD<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = dh | 6
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	aE = dj
	goto a6
a7:
	V = 536870991
	goto a8
a9:
	aF = V & 268435455
	by = *(*int32)(unsafe.Add(a, uint32(aE)+276))
	if uint32(by) <= uint32(aF) {
		goto aT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aE)+272))
	bz = *(*int32)(unsafe.Add(a, uint32(dk+aF<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dl | 6
	goto ba
bb:
	m.StepsLeft = b - 1
	dn = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bB = do
	goto bc
n:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bW != 0 {
		w = bW
		goto aU
	}
	goto b
aV:
	if aG != 1097 {
		x = w
		goto aX
	}
	goto aW
bd:
	m.StepsLeft = b - 1
	Fn10874(m, y, bJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn10874(m, y, bF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bN = 1
	bO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bO == 0 {
		X = bN
		goto h
	}
	z = bO
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aI == 1024 {
		goto o
	}
	if aI != 1148 {
		goto bg
	}
bh:
	dE = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bP = dE
bi:
	m.StepsLeft = b - 1
	dF = Fn1764(m, l0, bP)
	a = m.M
	b = m.StepsLeft
	if dF != 0 {
		goto o
	}
	B = 0
	goto f
aZ:
	W = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if W&-268435456 == 268435456 {
		goto bj
	}
bk:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bL == dz {
		goto bl
	}
	bM = bL
bm:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	n = dC + bM*28
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dD + aH
	B = aH
	goto f
bj:
	y = W & 268435455
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+276))
	if uint32(bF) <= uint32(y) {
		goto be
	}
	bG = y << 2
	du = *(*int32)(unsafe.Add(a, uint32(bE)+272))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dv | 6
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+276))
	if uint32(bJ) <= uint32(y) {
		goto bd
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bI)+272))
	bK = *(*int32)(unsafe.Add(a, uint32(dx+bG)))
	dy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dy | 6
	goto bk
bl:
	m.StepsLeft = b - 1
	dA = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		bM = dB
		goto bm
	}
	B = 0
	goto f
bn:
	X = bN
	goto h
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bQ != 0 {
		z = bQ
		goto bf
	}
	goto bn
bg:
	if aI != 1097 {
		bP = z
		goto bi
	}
	goto bh
a0:
	B = 1
	goto f
bo:
	m.StepsLeft = b - 1
	Fn10874(m, E, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	Fn10874(m, E, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b9 = 1
	ca = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ca == 0 {
		aa = b9
		goto g
	}
	F = ca
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if aN == 1024 {
		goto p
	}
	if aN != 1148 {
		goto br
	}
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cb = d0
bt:
	m.StepsLeft = b - 1
	d1 = Fn1764(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		goto p
	}
	H = 0
	goto e
V:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if Z&-268435456 == 268435456 {
		goto bu
	}
bv:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b7 == dV {
		goto bw
	}
	b8 = b7
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = dY + b8*28
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dZ + aM
	H = aM
	goto e
bu:
	E = Z & 268435455
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+276))
	if uint32(b1) <= uint32(E) {
		goto bp
	}
	b2 = E << 2
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+272))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dR | 6
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+276))
	if uint32(b5) <= uint32(E) {
		goto bo
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b4)+272))
	b6 = *(*int32)(unsafe.Add(a, uint32(dT+b2)))
	dU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = dU | 6
	goto bv
bw:
	m.StepsLeft = b - 1
	dW = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		dX = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		b8 = dX
		goto bx
	}
	H = 0
	goto e
by:
	aa = b9
	goto g
p:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cc != 0 {
		F = cc
		goto bq
	}
	goto by
br:
	if aN != 1097 {
		cb = F
		goto bt
	}
	goto bs
W:
	H = 1
	goto e
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ci == 0 {
		goto b
	}
	C = ci
	goto Q
y:
	I = 0
	goto z
A:
	aR = I & 268435455
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+276))
	if uint32(cl) <= uint32(aR) {
		ag = aR
		ah = cl
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)+272))
	cm = *(*int32)(unsafe.Add(a, uint32(ee+aR<<2)))
	ef = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = ef | 6
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	aS = eh
	goto B
C:
	ae = 536870991
	goto D
E:
	aT = ae & 268435455
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+276))
	if uint32(cn) <= uint32(aT) {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)+272))
	co = *(*int32)(unsafe.Add(a, uint32(ei+aT<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = ej | 6
	goto F
G:
	m.StepsLeft = b - 1
	el = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cq = em
	goto H
}
func Fn1815(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aX, b, g, aY, z, P, aZ, Q, A, R, a0, S, T, a1, a2, e int32
	var l, q, B, U, V, C, a3, n, W, X, D, a4, r, Y, a5, Z int32
	var a6, E, aa, a7, ab, ac, ad, F, a8, ae, a9, af, ag, ah, ai, h int32
	var ba, bb, bc, aj, ak, al, bd, am, an, G, ao, s, be, H, bf, bg int32
	var ap, aq, ar, I, bh, t, as, bi, at, bj, bk, bl, au, bm, bn, av int32
	var bo, bp, bq, br, u, aw, i, J, ax, bs, bt, bu, bv, bw, bx, ay int32
	var az, by, bz, bA, v, aA, K, bB, bC, bD, L, aB, bE, aC, bF, bG int32
	var aD, bH, bI, aE, bJ, w, aF, x, bK, bL, bM, aG, bN, bO, bP, bQ int32
	var aH, bR, bS, bT, j, aI, bU, bV, bW, aJ, bX, bY, bZ, b0, aK, b1 int32
	var b2, b3, aL, N, aM, b4, b5, b6, b7, o, b8, aN, aO, b9, aP, ca int32
	var cb, cc, d, cd, ce, cf, cg, ch, ci, p, cj, ck, aQ, cl, aR, aS int32
	var aT, k, cm, f, aU, aV, aW, cn, co int32
	var y, O, cp int64
	aX = m.G0
	b = aX - 336
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l0
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = P
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aY
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	if g == 0 {
		goto g
	}
	A = Q
	R = g << 2
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 != z {
		goto o
	}
	m.StepsLeft = c - 1
	a1 = Fn5977(m, l0, 8389324, 2, 0)
	a = m.M
	c = m.StepsLeft
	k = a1
c:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	if cm != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+1168))
	if 2 <= uint32(aU) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1168)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(f)+1164))
	aW = f + 1176
	if aV == aW {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+1172)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+1164)) = aW
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	co = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	m.G0 = b + 336
	m.StepsLeft = c
	return k
q:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if a2 == g {
		goto r
	}
	aj = z
	ak = Q
	al = g
s:
	*(*int32)(unsafe.Add(a, uint32(al<<2+ak))) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = bd + am
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 80
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25954168
	G = l0 | am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	ao = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(ao)
	s = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	if g == an {
		goto t
	}
	H = ao
u:
	bf = 123
	*(*uint8)(unsafe.Add(a, uint32(H+s))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = 56
	aq = b + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	ar = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	I = l0 + ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25358704
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 276
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = G
	as = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+323)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = b + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bi
	m.StepsLeft = c - 1
	bj = Fn6680(m, at, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = as
	bk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	au = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if au != 0 {
		goto v
	}
w:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bj != 0 {
		goto x
	}
	p = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25358724
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar != aQ {
		goto z
	}
A:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch cl - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		k = p
		goto c
	}
o:
	S = 4
	T = R - S
	if T != 0 {
		A = A + S
		R = T
		goto n
	}
	goto g
r:
	e = l0 + 1160
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == l0+1176 {
		n = 16
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == 0 {
		goto D
	}
	if 268435455 < uint32(q) {
		goto E
	}
	B = 1
	U = 3
	V = q << (uint(U) % 32)
	n = q<<(uint(B)%32) | base.B2i32(uint32(U) < uint32(B<<(uint(0-base.I32_clz(V-B))%32)-V))
h:
	if l0+1176 == l {
		goto F
	}
	ac = n << 2
	m.StepsLeft = c - 1
	ad = Fn1064(m, l, ac)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		ag = ad
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&1 == 0 {
		goto G
	}
	ae = F & -2
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	m.StepsLeft = c - 1
	af = Fn5610(m, a9, 2, ac, l, ae)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		ag = af
		goto i
	}
	h = 0
d:
	if h == 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	aj = bb
	ak = ba
	al = bc
	goto s
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&1 != 0 {
		goto I
	}
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+74)) = uint8(a3)
	h = 0
	goto d
D:
	n = 1
	goto h
I:
	m.StepsLeft = c - 1
	Fn6732(m, C&-2)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto d
j:
	h = ai
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	ai = 1
	goto j
F:
	W = n << 2
	m.StepsLeft = c - 1
	X = Fn1061(m, W)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		goto J
	}
	E = X
	aa = l
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = a7 << 2
	if ab != 0 {
		goto L
	}
M:
	ah = E
	goto k
J:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D&1 == 0 {
		goto N
	}
	r = 0
	Y = D & -2
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	m.StepsLeft = c - 1
	Z = Fn5610(m, a5, r, W, r, Y)
	a = m.M
	c = m.StepsLeft
	if Z == r {
		ai = r
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = Z
	aa = a6
	goto K
N:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+73)) = uint8(a4)
	h = 0
	goto d
L:
	base.MemoryCopy(m, E, aa, ab)
	goto M
i:
	ah = ag
	goto k
G:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+73)) = uint8(a8)
	h = 0
	goto d
H:
	k = 0
	goto c
t:
	be = 40
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(be)
	H = 9
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 51
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 248 | 4
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		goto O
	}
P:
	w = b + 116
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bK == 1 {
		goto Q
	}
	if aF == x {
		goto R
	}
	aH = x
S:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = 125
	*(*uint16)(unsafe.Add(a, uint32(bR+aH<<1))) = uint16(bS)
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = bT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	if g == 0 {
		goto U
	}
	N = j
V:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if aM == N {
		goto W
	}
	if 1073741823 <= uint32(N-aM) {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ca == 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	cc = Fn5138(m, b+112, aP, 0)
	a = m.M
	c = m.StepsLeft
	d = cc
a:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25377396
	cf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	p = d
	goto y
O:
	u = b + 16
	aw = b + 264
	i = b + 32
	J = av
	ax = 0
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if ay != 0 {
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	by = Fn7007(m, l0, l1, i, aw)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		d = 0
		goto a
	}
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if bA == 0 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+264)))
	if v&384 != 0 {
		goto ad
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	if O&-4294967296 != -498216206336 {
		goto f
	}
	aC = base.I32_wrap_i64(O)
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if base.B2i32(aD != 25515568)&base.B2i32(aD != 25515592) != 0 {
		goto f
	}
	cp = *(*int64)(unsafe.Add(a, uint32(aC+16)))
	if cp&6 != 2 {
		goto f
	}
	m.StepsLeft = c - 1
	bH = Fn1816(m, b+36, i, u, 2)
	a = m.M
	c = m.StepsLeft
	if bH != 0 {
		goto b
	}
	d = 0
	goto a
ae:
	m.StepsLeft = c - 1
	bz = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, i, aw)
	a = m.M
	c = m.StepsLeft
	if bz != 0 {
		goto ac
	}
	d = 0
	goto a
aa:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if az != 0 {
		goto ae
	}
	goto ab
b:
	aE = ax + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(aE) < uint32(bJ) {
		J = J + 4
		ax = aE
		goto Z
	}
	goto P
ad:
	if v&128 == 0 {
		L = v
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aA == 0 {
		L = v
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(aA) | -498216206336
	K = 0
	m.StepsLeft = c - 1
	bB = Fn1816(m, b+36, i, u, K)
	a = m.M
	c = m.StepsLeft
	if bB == K {
		d = K
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if bC == 0 {
		goto q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+264)))
	L = bD
l:
	if L&256 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(aB) | -498216206336
	m.StepsLeft = c - 1
	bE = Fn1816(m, b+36, i, u, 1)
	a = m.M
	c = m.StepsLeft
	if bE != 0 {
		goto b
	}
	d = 0
	goto a
f:
	m.StepsLeft = c - 1
	bI = Fn1816(m, b+36, i, u, 3)
	a = m.M
	c = m.StepsLeft
	if bI != 0 {
		goto b
	}
	d = 0
	goto a
Q:
	if aF == x {
		goto af
	}
	aG = x
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bO = 125
	*(*uint8)(unsafe.Add(a, uint32(aG+bN))) = uint8(bO)
	goto T
af:
	m.StepsLeft = c - 1
	bL = Fn1105(m, w, 1)
	a = m.M
	c = m.StepsLeft
	if bL != 0 {
		bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
		aG = bM
		goto ag
	}
	d = 0
	goto a
R:
	m.StepsLeft = c - 1
	bP = Fn1106(m, w, 1)
	a = m.M
	c = m.StepsLeft
	if bP != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
		aH = bQ
		goto S
	}
	d = 0
	goto a
U:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bU == 1 {
		goto ah
	}
	if aI == j {
		goto ai
	}
	aK = j
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b2 = 41
	*(*uint16)(unsafe.Add(a, uint32(b1+aK<<1))) = uint16(b2)
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	N = aL
	goto V
ah:
	if aI == j {
		goto al
	}
	aJ = j
am:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bY = 41
	*(*uint8)(unsafe.Add(a, uint32(aJ+bX))) = uint8(bY)
	goto ak
al:
	m.StepsLeft = c - 1
	bV = Fn1105(m, w, 1)
	a = m.M
	c = m.StepsLeft
	if bV != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
		aJ = bW
		goto am
	}
	d = 0
	goto a
ai:
	m.StepsLeft = c - 1
	bZ = Fn1106(m, w, 1)
	a = m.M
	c = m.StepsLeft
	if bZ != 0 {
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
		aK = b0
		goto aj
	}
	d = 0
	goto a
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[158])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+448))
	d = b7
	goto a
X:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+160))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = b8 + aN
	aO = 0
	m.StepsLeft = c - 1
	Fn11038(m, o, 129, aO, aN)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = b9 - 1
	d = aO
	goto a
Y:
	m.StepsLeft = c - 1
	cb = Fn5137(m, b+112, aP, 0)
	a = m.M
	c = m.StepsLeft
	d = cb
	goto a
z:
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
	goto A
m:
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
	k = p
	goto c
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS == s {
		k = p
		goto c
	}
	aT = aS
	goto m
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != s {
		aT = aR
		goto m
	}
	k = p
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(f)+1168)) = aU - 1
	goto e
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ck, c, I, cl, v, X, aF, aG, aH, aI, Y, aJ, J, aK, w int32
	var cm, f, x, cn, Z, aL, co, aM, aN, cp, aa, cq, y, aO, ab, aP int32
	var aQ, cr, cs, aR, ct, cu, cv, cw, n, cx, ac, aS, aT, cy, aU, cz int32
	var ad, aV, aW, cA, cB, aX, aY, cC, K, ae, aZ, cD, af, cE, o, cF int32
	var cG, a0, cH, a1, cI, j, a2, ag, r, cJ, a3, a4, cK, cL, cM, ah int32
	var s, cN, a5, a6, cO, a7, a8, cP, a9, ba, bb, bc, ai, cQ, bd, z int32
	var be, cR, bf, L, N, cS, cT, cU, aj, bg, cV, cW, bh, ak, al, O int32
	var P, cX, A, am, bi, bj, bk, bl, an, bm, B, cY, cZ, bn, bo, ao int32
	var bp, c0, e, g, k, bq, p, c1, br, bs, c2, c3, c4, ap, t, c5 int32
	var bt, bu, c6, bv, bw, c7, bx, by, bz, bA, bB, c8, bC, bD, aq, C int32
	var c9, da, bE, Q, R, db, dc, dd, ar, bF, de, df, bG, as, at, dg int32
	var dh, au, di, dj, S, bH, av, bI, aw, ax, bJ, dk, bK, bL, bM, bN int32
	var bO, bP, h, i, dl, bQ, dm, bR, dn, bS, do, bT, dp, dq, dr, ds int32
	var bU, dt, du, bV, D, ay, T, bW, dv, E, az, bX, bY, bZ, b0, aA int32
	var b1, aB, dw, dx, b2, b3, aC, b4, u, dy, dz, dA, dB, dC, aD, b5 int32
	var dD, dE, b6, l, dF, dG, dH, dI, dJ, aE, b7, dK, dL, b8, q int32
	var U, dM, F, b9, ca, cb, cc, cd, ce, cf, cg, ch, V, dN, G, ci int64
	var W, dO, H, cj int64
	_, _, _, _ = cW, df, dE, dL
	d = 0
	ck = m.G0
	c = ck - 112
	m.G0 = c
	I = l2 + 16
	if l1 == 1 {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = c + 84
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25380888
	ag = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cI
	if l1 == a2 {
		ao = d
		bp = d
		goto n
	}
	ca = *(*int64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(ca&-4294967296 != -541165879296)|base.B2i32(ca&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if base.B2i32(cb&-4294967296 != -541165879296)|base.B2i32(cb&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 2 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if base.B2i32(cc&-4294967296 != -541165879296)|base.B2i32(cc&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 3 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if base.B2i32(cd&-4294967296 != -541165879296)|base.B2i32(cd&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 4 {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if base.B2i32(ce&-4294967296 != -541165879296)|base.B2i32(ce&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 5 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	if base.B2i32(cf&-4294967296 != -541165879296)|base.B2i32(cf&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 6 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	if base.B2i32(cg&-4294967296 != -541165879296)|base.B2i32(cg&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
	if l1 == 7 {
		goto b
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	if ch&-4294967296 != -541165879296 {
		goto b
	}
	if base.B2i32(ch&65280 == 0) == 0 {
		e = d
		g = d
		k = j
		goto a
	}
b:
	r = c + 56
	if uint32(l1) < 25 {
		ak = 1
		goto o
	}
	if 1073741823 <= uint32(l1) {
		goto F
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1308)))
	if cM != 1 {
		goto e
	}
	ah = (l1 + 7) & 2147483640
	if 1024 < uint32(ah) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = a5 + ah
	if uint32(cN) < uint32(a6) {
		goto G
	}
	a9 = a5
	ba = a6
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	L = a9
	N = 1
j:
	cS = *(*int32)(unsafe.Add(a, uint32(r)+44))
	switch cS - 2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = l1
	ak = 1
o:
	al = ak
q:
	if al == 0 {
		l = 0
		goto c
	}
	O = I
	P = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(O)))
	if V&-4294967296 == -541165879296 {
		goto L
	}
	if 18446743528248705024 <= uint64(V) {
		goto M
	}
	G = V
N:
	A = base.I32_wrap_i64(int64(uint64(G)>>52)) & 2047
	if base.B2i32(uint32(A) < 1023)|base.B2i32(1090 < uint32(A)) != 0 {
		B = 0
		goto r
	}
	am = (A - 1023) & 65535
	bi = 52
	if 1076 <= uint32(A) {
		goto O
	}
	ci = int64(uint64(G) >> (uint(base.I64_extend_i32_u(bi-am)) % 64))
P:
	bj = base.I32_wrap_i64(ci)
	bk = 1
	bl = bk << (uint(am) % 32)
	if uint32(A) < 1039 {
		goto Q
	}
	an = bj
R:
	if G < 0 {
		goto S
	}
	bm = an
T:
	B = bm
r:
	if 255 < uint32(B&65535) {
		ao = P
		bp = B
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cZ != 0 {
		goto U
	}
	bn = c + 56
V:
	*(*uint8)(unsafe.Add(a, uint32(bn+P))) = uint8(B)
	bo = P + 1
	if l1 != bo {
		O = O + 8
		P = bo
		goto K
	}
W:
	av = 0
	m.StepsLeft = b - 1
	bI = Fn5990(m, c+56, l0, l1, av)
	a = m.M
	b = m.StepsLeft
	if bI == av {
		l = av
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bI) | -489626271744
	l = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25380888
	dF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	switch dH - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		q = l
	}
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return q
E:
	U = *(*int64)(unsafe.Add(a, uint32(I)))
	if U&-4294967296 == -541165879296 {
		goto Z
	}
	if 18446743528248705024 <= uint64(U) {
		goto aa
	}
	F = U
ab:
	v = base.I32_wrap_i64(int64(uint64(F)>>52)) & 2047
	if base.B2i32(uint32(v) < 1023)|base.B2i32(1090 < uint32(v)) != 0 {
		J = 0
		goto s
	}
	X = (v - 1023) & 65535
	aF = 52
	if 1076 <= uint32(v) {
		goto ac
	}
	b9 = int64(uint64(F) >> (uint(base.I64_extend_i32_u(aF-X)) % 64))
ad:
	aG = base.I32_wrap_i64(b9)
	aH = 1
	aI = aH << (uint(X) % 32)
	if uint32(v) < 1039 {
		goto ae
	}
	Y = aG
af:
	if F < 0 {
		goto ag
	}
	aJ = Y
ah:
	J = aJ
s:
	aK = J & 65535
	if 256 <= uint32(aK) {
		goto ai
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[159])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG+aK<<2)+uint32(_consts[160])))
	if a0 != 0 {
		a1 = a0
		goto t
	}
	q = 0
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(a1) | -489626271744
	q = 1
	goto d
aj:
	cH = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(cH))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	a1 = o
	goto t
Z:
	J = base.I32_wrap_i64(U)
	goto s
aa:
	m.StepsLeft = b - 1
	cl = Fn1672(m, l0, I, c+56)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		q = d
		goto d
	}
	dM = *(*int64)(unsafe.Add(a, uint32(c)+56))
	F = dM
	goto ab
ac:
	b9 = F << (uint(base.I64_extend_i32_u(X-aF)) % 64)
	goto ad
ae:
	Y = int32(int64(aG&(aI-aH)) + int64(aI))
	goto af
ag:
	aJ = 0 - Y
	goto ah
ai:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1312)))
	if cm != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cE = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	o = cE
k:
	if o != 0 {
		goto aj
	}
	q = 0
	goto d
ak:
	f = w + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = Z + 24
	if uint32(aL) <= uint32(cn) {
		goto al
	}
	aa = 2
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aO = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aO == 99 {
		goto am
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ct != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cu+832, aO)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, _consts[161]))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cv))))
	if cw != 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = ac + 8
	aT = ac + 24
	if uint32(aT) <= uint32(cx) {
		goto an
	}
	m.StepsLeft = b - 1
	cz = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cz != 99 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = ad + 8
	aW = ad + 24
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cA) < uint32(aW) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa | f
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = cB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	if aX != 200 {
		K = aV
		goto g
	}
	aY = aV
ao:
	ae = n
	aZ = aY
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(ae)+156)) = f
	af = aZ
u:
	o = af
	goto k
al:
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	*(*int32)(unsafe.Add(a, uint32(Z))) = f | 2
	co = *(*int32)(unsafe.Add(a, uint32(w)+1464))
	aM = co + 1
	*(*int32)(unsafe.Add(a, uint32(w)+1464)) = aM
	aN = Z + 8
	if aM != 200 {
		o = aN
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1456)) = cp
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = f
	o = aN
	goto k
g:
	af = K
	goto u
am:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = ab + 8
	aQ = ab + 24
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cr) < uint32(aQ) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | f
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = cs + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aR
	if aR != 200 {
		K = aP
		goto g
	}
	ae = y
	aZ = aP
	goto ap
aq:
	af = 0
	goto u
f:
	m.StepsLeft = b - 1
	cC = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	K = cC
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | f
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aU
	if aU == 200 {
		aY = aS
		goto ao
	}
	K = aS
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25380908
	dy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch dA - 2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		l = u
		goto c
	}
l:
	if g&65535 != 0 {
		goto at
	}
	D = e
au:
	if uint32(D) < uint32(l1) {
		goto av
	}
aw:
	aC = 0
	m.StepsLeft = b - 1
	b4 = Fn5991(m, c+8, l0, l1, aC)
	a = m.M
	b = m.StepsLeft
	if b4 == aC {
		u = aC
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(b4) | -489626271744
	u = 1
	goto h
v:
	if uint32(e) < 8 {
		goto l
	}
	h = bO
	i = bP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dl)
	bQ = 2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+bQ))) = uint16(dm)
	bR = 4
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(h+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(i+bR))) = uint16(dn)
	bS = 6
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+bS))) = uint16(do)
	bT = 8
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bR))))
	*(*uint16)(unsafe.Add(a, uint32(i+bT))) = uint16(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(h+bS))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(ds)
	bU = h + bT
	if bU != S+e {
		h = bU
		i = i + 16
		goto ax
	}
	goto l
ay:
	aw = S
	ax = au
	bJ = bH
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(dk)
	bK = ax + 2
	bL = 1
	bM = aw + bL
	bN = bJ - bL
	if bN != 0 {
		aw = bM
		ax = bK
		bJ = bN
		goto az
	}
	bO = bM
	bP = bK
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	p = c + 8
	if uint32(l1) < 13 {
		as = 1
		goto w
	}
	if 1073741823 <= uint32(l1) {
		goto aA
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1308)))
	if c4 != 1 {
		goto i
	}
	ap = (l1<<1 + 7) & -8
	if 1024 < uint32(ap) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = bt + ap
	if uint32(c5) < uint32(bu) {
		goto aB
	}
	bx = bt
	by = bu
aC:
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	Q = bx
	R = 1
m:
	db = *(*int32)(unsafe.Add(a, uint32(p)+44))
	switch db - 2 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = l1
	as = 1
w:
	at = as
y:
	if at == 0 {
		u = bq
		goto h
	}
	if e == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dh != 0 {
		goto aF
	}
	au = p
aG:
	di = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dj != 0 {
		goto aH
	}
	S = c + 56
aI:
	bH = e & 7
	if bH != 0 {
		goto ay
	}
	bO = S
	bP = au
	goto v
n:
	if l1 == ao {
		goto W
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ao
	g = bp
	k = c0
	goto a
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cJ + a3
	a4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, a4)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cK - a3
	al = a4
	goto q
e:
	if uint32(l1) <= 513 {
		goto aJ
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, l1+9)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	be = 1
	cR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(be))
	bf = z + 8
	*(*uint8)(unsafe.Add(a, uint32(bf+l1))) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l1 + be
	L = bf
	N = 3
	goto j
G:
	m.StepsLeft = b - 1
	cO = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if cO != 99 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = a7 + ah
	cP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(cP) < uint32(a8) {
		goto e
	}
	a9 = a7
	ba = a8
	goto H
aJ:
	bb = 2
	m.StepsLeft = b - 1
	bc = Fn1061(m, l1)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		L = bc
		N = bb
		goto j
	}
	ai = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bd = Fn5610(m, cQ, ai, l1, ai, l0)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		L = bd
		N = bb
		goto j
	}
	ak = ai
	goto o
aK:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	al = 0
	goto q
z:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto p
J:
	cU = *(*int32)(unsafe.Add(a, uint32(r)+40))
	aj = cU - 8
	bg = 1
	cV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(bg)))
	if cV != bg {
		goto p
	}
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	bh = aj
	goto z
I:
	cT = *(*int32)(unsafe.Add(a, uint32(r)+40))
	bh = cT
	goto z
aL:
	l = 0
	goto c
L:
	B = base.I32_wrap_i64(V)
	goto r
M:
	m.StepsLeft = b - 1
	cX = Fn1672(m, l0, O, c+8)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto aL
	}
	dN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = dN
	goto N
O:
	ci = G << (uint(base.I64_extend_i32_u(am-bi)) % 64)
	goto P
Q:
	an = int32(int64(bj&(bl-bk)) + int64(bl))
	goto R
S:
	bm = 0 - an
	goto T
U:
	bn = cY
	goto V
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c1 + br
	bs = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bs)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c2 - br
	at = bs
	goto y
i:
	if uint32(l1) <= 256 {
		goto aM
	}
	aq = l1 << 1
	m.StepsLeft = b - 1
	C = Fn1061(m, aq+10)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	c9 = 1
	da = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(c9))
	bE = C + 8
	*(*uint16)(unsafe.Add(a, uint32(bE+aq))) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aq + 2
	Q = bE
	R = 3
	goto m
aB:
	m.StepsLeft = b - 1
	c6 = Fn3680(m, t)
	a = m.M
	b = m.StepsLeft
	if c6 != 99 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = bv + ap
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(c7) < uint32(bw) {
		goto i
	}
	bx = bv
	by = bw
	goto aC
aM:
	bz = 2
	bA = l1 << 1
	m.StepsLeft = b - 1
	bB = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		Q = bB
		R = bz
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = 0
	m.StepsLeft = b - 1
	bD = Fn5610(m, c8, bC, bA, bC, l0)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		Q = bD
		R = bz
		goto m
	}
	as = 0
	goto w
aN:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	at = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto x
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ar = dd - 8
	bF = 1
	de = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ar))), base.Ui32(bF)))
	if de != bF {
		goto x
	}
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	bG = ar
	goto A
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(p)+40))
	bG = dc
	goto A
aF:
	au = dg
	goto aG
aH:
	S = di
	goto aI
at:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	du = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if du != 0 {
		goto aO
	}
	bV = c + 8
aP:
	*(*uint16)(unsafe.Add(a, uint32(e<<1+bV))) = uint16(g)
	D = e + 1
	goto au
aO:
	bV = dt
	goto aP
aQ:
	u = 0
	goto h
av:
	ay = D << 1
	T = D<<3 + l2 + 16
	bW = l1 - D
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int64)(unsafe.Add(a, uint32(T)))
	if W&-4294967296 == -541165879296 {
		goto aS
	}
	if 18446743528248705024 <= uint64(W) {
		goto aT
	}
	H = W
aU:
	E = base.I32_wrap_i64(int64(uint64(H)>>52)) & 2047
	if base.B2i32(uint32(E) < 1023)|base.B2i32(1090 < uint32(E)) != 0 {
		aB = 0
		goto B
	}
	az = (E - 1023) & 65535
	bX = 52
	if 1076 <= uint32(E) {
		goto aV
	}
	cj = int64(uint64(H) >> (uint(base.I64_extend_i32_u(bX-az)) % 64))
aW:
	bY = base.I32_wrap_i64(cj)
	bZ = 1
	b0 = bZ << (uint(az) % 32)
	if uint32(E) < 1039 {
		goto aX
	}
	aA = bY
aY:
	if H < 0 {
		goto aZ
	}
	b1 = aA
a0:
	aB = b1
B:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dx != 0 {
		goto a1
	}
	b2 = c + 8
a2:
	*(*uint16)(unsafe.Add(a, uint32(b2+ay))) = uint16(aB)
	b3 = bW - 1
	if b3 != 0 {
		ay = ay + 2
		T = T + 8
		bW = b3
		goto aR
	}
	goto aw
aS:
	aB = base.I32_wrap_i64(W)
	goto B
aT:
	m.StepsLeft = b - 1
	dv = Fn1672(m, l0, T, c+104)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto aQ
	}
	dO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	H = dO
	goto aU
aV:
	cj = H << (uint(base.I64_extend_i32_u(az-bX)) % 64)
	goto aW
aX:
	aA = int32(int64(bY&(b0-bZ)) + int64(b0))
	goto aY
aZ:
	b1 = 0 - aA
	goto a0
a1:
	b2 = dw
	goto a2
C:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	l = u
	goto c
as:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = dC - 8
	b5 = 1
	dD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aD))), base.Ui32(b5)))
	if dD != b5 {
		l = u
		goto c
	}
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	b6 = aD
	goto C
ar:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = dB
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	q = l
	goto d
Y:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aE = dJ - 8
	b7 = 1
	dK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aE))), base.Ui32(b7)))
	if dK != b7 {
		q = l
		goto d
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	b8 = aE
	goto D
X:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b8 = dI
	goto D
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, ba, b, bb, ag, ah, N, d, bc, ai, bd, aj, ak, q, r, be int32
	var bf, bg, al, bh, bi, bj, am, bk, bl, bm, bn, e, an, bo, j, y int32
	var z, O, ao, s, ap, P, bp, aq, ar, A, bq, as, Q, br, at, R int32
	var au, p, bs, bt, bu, av, bv, bw, bx, t, aw, ax, by, bz, bA, bB int32
	var f, i, ay, bC, B, C, S, az, u, aA, T, bD, aB, aC, D, bE int32
	var aD, U, bF, aE, V, aF, bG, E, bH, aG, aH, bI, bJ, aI, bK, bL int32
	var bM, aJ, bN, bO, bP, bQ, g, aK, bR, k, F, G, W, aL, v, aM int32
	var X, bS, aN, aO, H, bT, aP, Y, bU, aQ, Z, aR, bV, bW, aS, bX int32
	var bY, bZ, aT, b0, b1, b2, b3, h, aU, b4, l, I, J, aa, aV, w int32
	var aW, ab, b5, aX, aY, K, b6, aZ, ac, b7, a0, ad, a1, a2, b8, n int32
	var a3, a4, a5, a6, o, x, a7, b9, a8, ca, L, cb int32
	var ae float64
	var a9 int64
	af = 0
	ba = m.G0
	b = ba - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	m.StepsLeft = c - 1
	bb = Fn9347(m, l1, b+216, b+220)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if af < ag {
		goto C
	}
	N = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = c - 1
	d = Fn1061(m, N)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto r
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	ai = 0
	if base.B2i32(bc&3 == ai)|base.B2i32(N == ai) != 0 {
		goto r
	}
	base.MemoryFill(m, d, int32(0), N)
r:
	if d == 0 {
		goto D
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d))) = 1430472192
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	ak = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68719476736
	if l4 != 0 {
		goto E
	}
	q = 14
F:
	if l3 != 0 {
		goto G
	}
	r = 15
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if be == 0 {
		goto I
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(ae, ae) != 0 {
		goto s
	}
	aH = d + 8
	if uint64(base.I64_reinterpret_f64(ae)&9223372036854775807) <= 9218868437227405311 {
		goto J
	}
	if l1 == 0 {
		goto K
	}
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bI != 1430672896 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ != 1430472192 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	m.StepsLeft = c - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH, b+220)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aJ {
		n = aJ
		goto e
	}
	if bM == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 1430472192 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	switch bQ {
	case 0:
		goto O
	case 1:
		g = 7
		goto a
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	default:
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	x = 4
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != a7 {
		goto aa
	}
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b9 != 1430472192 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
l:
	m.G0 = b + 240
	m.StepsLeft = c
	return
m:
	a8 = 0
	ca = m.G0
	L = ca - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	m.StepsLeft = c - 1
	cb = Fn10873(m, 8584077, L)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = cb
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if ag == 7 {
		goto ac
	}
	ah = 4
ad:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ah)
	goto l
ac:
	ah = 2
	goto ad
D:
	bd = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
E:
	q = 16
	goto F
G:
	r = 12
	goto H
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	x = o
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a6
	o = 4
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a5
	o = 4
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4
	o = 4
	goto g
e:
	if n == 7 {
		goto ae
	}
	a3 = 4
af:
	o = a3
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 3
	x = 4
	goto j
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	m.StepsLeft = c - 1
	b8 = Fn2213(m, b+12, a2, b+224, l5)
	a = m.M
	c = m.StepsLeft
	if b8 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	x = 0
	goto j
I:
	if l1 == 0 {
		a6 = aj
		goto t
	}
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bf != 1430672896 {
		goto ai
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg != 1430472192 {
		goto aj
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	m.StepsLeft = c - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, al, d+8, b+220)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < am {
		n = am
		goto e
	}
	if bj == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk != 1430472192 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	switch bn {
	case 0:
		goto ak
	case 1:
		e = 7
		goto b
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto ar
	default:
		goto f
	case 10:
		goto as
	case 11:
		goto at
	case 12:
		goto au
	case 13:
		goto av
	}
aw:
	n = au
	goto e
ai:
	a6 = 3
	goto t
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 3
	o = 4
	goto g
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an == bo {
		goto ax
	}
	as = an
ay:
	Q = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if Q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = 12
	R = br + Q*at
	*(*uint16)(unsafe.Add(a, uint32(R-4))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(R-8))) = bl
	*(*int32)(unsafe.Add(a, uint32(R-at))) = bm
	au = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if au <= 0 {
		goto ah
	}
	goto aw
ak:
	e = 10
	goto b
al:
	e = 3
	goto b
am:
	e = 6
	goto b
an:
	e = 5
	goto b
ao:
	e = 4
	goto b
ap:
	e = 8
	goto b
aq:
	e = 2
	goto b
ar:
	e = q
	goto b
av:
	e = 0
	goto b
as:
	e = r
	goto b
at:
	e = 16
	goto b
au:
	e = 1
	goto b
ax:
	j = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == b+24 {
		s = 21
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z == 0 {
		s = 1
		goto w
	}
	if 89478485 < uint32(z) {
		goto az
	}
	O = 1
	ao = z * 24
	s = z<<(uint(O)%32) | base.B2i32(11 < uint32(O<<(uint(0-base.I32_clz(ao-O))%32)-ao))
w:
	ap = s * 12
	if b+24 == y {
		goto aA
	}
	m.StepsLeft = c - 1
	ar = Fn1064(m, y, ap)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
aC:
	A = 1
n:
	if A == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = bq
	goto ay
az:
	A = 0
	goto n
aA:
	m.StepsLeft = c - 1
	P = Fn1061(m, ap)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto aD
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = bp * 12
	if aq != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	goto aC
aD:
	A = 0
	goto n
aE:
	base.MemoryCopy(m, P, y, aq)
	goto aF
aB:
	A = 0
	goto n
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = b + 220
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs <= 0 {
		goto aG
	}
	aw = 0
aH:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < ax {
		n = ax
		goto e
	}
	if aw == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 1430472192 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	switch bB {
	case 0:
		goto aI
	case 1:
		f = 7
		goto c
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 8:
		goto aP
	default:
		goto f
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 13:
		goto aT
	}
aG:
	if l1 == 0 {
		goto aU
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt != 1430672896 {
		goto aV
	}
	if d == 0 {
		goto aW
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu != 1430472192 {
		goto aX
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	m.StepsLeft = c - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, av, d+8, p)
	a = m.M
	c = m.StepsLeft
	t = bx
k:
	aw = t
	goto aH
aU:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	t = 0
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	t = 0
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	t = 0
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	t = 0
	goto k
c:
	i = b + 12
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ay == bC {
		goto aY
	}
	aD = ay
aZ:
	U = aD + 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	if U != 0 {
		goto a0
	}
	aF = 0
	bG = m.G0
	E = bG - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	m.StepsLeft = c - 1
	bH = Fn10873(m, 8584077, E)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	f = 13
	goto c
aJ:
	f = 3
	goto c
aK:
	f = 6
	goto c
aL:
	f = 5
	goto c
aM:
	f = 4
	goto c
aN:
	f = 8
	goto c
aO:
	f = 2
	goto c
aP:
	f = q
	goto c
aT:
	f = 0
	goto c
aQ:
	f = r
	goto c
aR:
	f = 16
	goto c
aS:
	f = 1
	goto c
x:
	if aG != 0 {
		goto s
	}
	goto f
aY:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == b+24 {
		u = 21
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C == 0 {
		u = 1
		goto y
	}
	if 89478485 < uint32(C) {
		goto a1
	}
	S = 1
	az = C * 24
	u = C<<(uint(S)%32) | base.B2i32(11 < uint32(S<<(uint(0-base.I32_clz(az-S))%32)-az))
y:
	aA = u * 12
	if b+24 == B {
		goto a2
	}
	m.StepsLeft = c - 1
	aC = Fn1064(m, B, aA)
	a = m.M
	c = m.StepsLeft
	if aC == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
a4:
	D = 1
o:
	if D == 0 {
		aG = 0
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = bE
	goto aZ
a1:
	D = 0
	goto o
a2:
	m.StepsLeft = c - 1
	T = Fn1061(m, aA)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto a5
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = bD * 12
	if aB != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	goto a4
a5:
	D = 0
	goto o
a6:
	base.MemoryCopy(m, T, B, aB)
	goto a7
a3:
	D = 0
	goto o
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = 12
	V = bF + U*aE
	*(*uint16)(unsafe.Add(a, uint32(V-4))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(V-8))) = bz
	*(*int32)(unsafe.Add(a, uint32(V-aE))) = bA
	aG = 1
	goto x
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bV != 1430672896 {
		goto a8
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW != 1430472192 {
		goto a9
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	m.StepsLeft = c - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, aS, aH, b+220)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aT {
		n = aT
		goto e
	}
	if bZ == 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 != 1430472192 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	switch b3 {
	case 0:
		goto ba
	case 1:
		h = 7
		goto d
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	default:
		goto f
	case 10:
		goto bi
	case 11:
		goto bj
	case 12:
		goto bk
	case 13:
		goto bl
	}
J:
	if l1 != 0 {
		goto z
	}
	a4 = 1
	goto v
K:
	a5 = 1
	goto u
bm:
	n = aR
	goto e
M:
	a5 = 3
	goto u
N:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 3
	o = 4
	goto g
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == bR {
		goto bn
	}
	aP = aK
bo:
	Y = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if Y == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = 12
	Z = bU + Y*aQ
	*(*uint16)(unsafe.Add(a, uint32(Z-4))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = bO
	*(*int32)(unsafe.Add(a, uint32(Z-aQ))) = bP
	aR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aR <= 0 {
		goto L
	}
	goto bm
O:
	g = 9
	goto a
P:
	g = 3
	goto a
Q:
	g = 6
	goto a
R:
	g = 5
	goto a
S:
	g = 4
	goto a
T:
	g = 8
	goto a
U:
	g = 2
	goto a
V:
	g = q
	goto a
Z:
	g = 0
	goto a
W:
	g = r
	goto a
X:
	g = 16
	goto a
Y:
	g = 1
	goto a
bn:
	k = b + 12
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == b+24 {
		v = 21
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		v = 1
		goto A
	}
	if 89478485 < uint32(G) {
		goto bp
	}
	W = 1
	aL = G * 24
	v = G<<(uint(W)%32) | base.B2i32(11 < uint32(W<<(uint(0-base.I32_clz(aL-W))%32)-aL))
A:
	aM = v * 12
	if b+24 == F {
		goto bq
	}
	m.StepsLeft = c - 1
	aO = Fn1064(m, F, aM)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
bs:
	H = 1
p:
	if H == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = bT
	goto bo
bp:
	H = 0
	goto p
bq:
	m.StepsLeft = c - 1
	X = Fn1061(m, aM)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		goto bt
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = bS * 12
	if aN != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	goto bs
bt:
	H = 0
	goto p
bu:
	base.MemoryCopy(m, X, F, aN)
	goto bv
br:
	H = 0
	goto p
bw:
	n = a1
	goto e
a8:
	a4 = 3
	goto v
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 3
	o = 4
	goto g
d:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU == b4 {
		goto bx
	}
	aZ = aU
by:
	ac = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if ac == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = 12
	ad = b7 + ac*a0
	*(*uint16)(unsafe.Add(a, uint32(ad-4))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(ad-8))) = b1
	*(*int32)(unsafe.Add(a, uint32(ad-a0))) = b2
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if a1 <= 0 {
		goto z
	}
	goto bw
bl:
	h = 0
	goto d
bk:
	h = 1
	goto d
bj:
	h = 16
	goto d
bi:
	h = r
	goto d
bh:
	h = q
	goto d
bg:
	h = 2
	goto d
bf:
	h = 8
	goto d
be:
	h = 4
	goto d
bd:
	h = 5
	goto d
bc:
	h = 6
	goto d
bb:
	h = 3
	goto d
ba:
	h = 10
	goto d
bx:
	l = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == b+24 {
		w = 21
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J == 0 {
		w = 1
		goto B
	}
	if 89478485 < uint32(J) {
		goto bz
	}
	aa = 1
	aV = J * 24
	w = J<<(uint(aa)%32) | base.B2i32(11 < uint32(aa<<(uint(0-base.I32_clz(aV-aa))%32)-aV))
B:
	aW = w * 12
	if b+24 == I {
		goto bA
	}
	m.StepsLeft = c - 1
	aY = Fn1064(m, I, aW)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
bC:
	K = 1
q:
	if K == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = b6
	goto by
bz:
	K = 0
	goto q
bA:
	m.StepsLeft = c - 1
	ab = Fn1061(m, aW)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto bD
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = b5 * 12
	if aX != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	goto bC
bD:
	K = 0
	goto q
bE:
	base.MemoryCopy(m, ab, I, aX)
	goto bF
bB:
	K = 0
	goto q
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	x = 4
	goto j
ae:
	a3 = 2
	goto af
aa:
	m.StepsLeft = c - 1
	Fn1062(m, a7)
	a = m.M
	c = m.StepsLeft
	goto ab
}
func Fn2482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d7, c, d8, d9, ea, eb, ec, k, ed, ai, by, ee, bz, p, bA int32
	var bB, bC, w, A, J, ef, eg, eh, bD, K, ei, L, aj, B, u, N int32
	var ej, ek, ak, al, el, em, O, en, P, eo, Q, am, x, R, ep, an int32
	var ao, bE, bF, ap, bG, bH, S, eq, er, es, et, eu, ev, ew, aq, bI int32
	var ar, ex, ey, ez, as, eA, eB, T, eC, eD, bJ, eE, eF, C, eG, eH int32
	var eI, eJ, eK, bK, eL, eM, bL, bM, bN, bO, bP, U, V, eN, n, W int32
	var eO, bQ, eP, eQ, eR, eS, eT, bR, eU, bS, bT, bU, eV, eW, bV, eX int32
	var bW, bX, at, au, eY, q, eZ, bY, av, bZ, b0, b1, aw, e0, e1, b2 int32
	var e2, e3, b3, e4, e5, e6, e7, b4, ax, e8, e9, fa, b5, g, ay, fb int32
	var D, b6, b7, b8, az, b9, aA, ca, X, aB, aC, aD, aE, fc, cb, cc int32
	var aF, cd, aG, ce, cf, aH, aI, aJ, cg, fd, aK, ch, aL, ci, aM, aN int32
	var aO, cj, ck, v, aP, fe, cl, ff, cm, aQ, fg, fh, cn, co, fi, fj int32
	var cp, fk, cq, cr, fl, fm, cs, fn, fo, E, ct, fp, cu, aR, aS, cv int32
	var aT, cw, cx, fq, cy, cz, fr, cA, Y, cB, cC, aU, cD, aV, aW, cE int32
	var cF, cG, aX, cH, cI, aY, cJ, aZ, a0, a1, fs, cK, cL, Z, ft, cM int32
	var y, z, cN, fu, cO, aa, cP, fv, a2, cQ, fw, cR, cS, cT, fx, a3 int32
	var cU, fy, cV, cW, fz, fA, fB, fC, fD, fE, d, cX, cY, fF, cZ, c0 int32
	var f, a4, fG, fH, j, fI, fJ, fK, fL, fM, fN, fO, fP, a5, c1, fQ int32
	var r, fR, fS, fT, fU, c2, c3, fV, c4, c5, a6, s, fW, fX, a7, fY int32
	var fZ, f0, c6, c7, f1, a8, f2, f3, f4, c8, ab, f5, c9, a9, da, ba int32
	var db, bb, dc, f6, dd, de, df, dg, o, f7, t, f8, f9, ga, gb, gc int32
	var gd, ge, dh, gf, gg, gh, gi, gj, bc, gk, gl, di, ac, gm, gn, bd int32
	var dj, be, gp, gq, gr, bf, gs, gt, ad, gu, gv, dk, gw, gx, l, gy int32
	var dl, dm, gz, dn, gA, do, dp, dq, gB, dr, F, ds, dt, du, bg, dv int32
	var dw, ae, bh, bi, dx, gC, dy, dz, bj, dA, dB, bk, dC, bl, dD, gD int32
	var bm, dE, dF, G, gE, gF, gG, dG, gH, gI, bn, dH, bo, gJ, gK, gL int32
	var bp, gM, gN, af, gO, gP, dI, gQ, gR, i, gS, dJ, dK, gT, dL, gU int32
	var dM, dN, dO, gV, gW, dP, gX, dQ, dR, H, dS, dT, dU, bq, dV, dW int32
	var ag, br, bs, dX, gY, dY, dZ, bt, d0, d1, bu, d2, bv, d3, gZ, bw int32
	var d4, d5, I, g0, g1, g2, bx, g3, ah, g4, g5, g6, g7, g8, g9, d6 int32
	var ha, hb int32
	var e, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr int64
	_, _, _, _, _, _, _, _, _, _, _ = eh, el, em, ep, e8, fR, fS, fT, f5, gf, gk
	h = 0
	d7 = m.G0
	c = d7 - 416
	m.G0 = c
	m.StepsLeft = b - 1
	d8 = Fn6613(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 400
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 132
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	eb = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l0 + 68
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = e
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ea
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = 1099511627776
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	k = l1 & -4
	m.StepsLeft = b - 1
	Fn6591(m, c+8)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = l1 & 3
	switch ai - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)+8))
	C = ew
e:
	eG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	bK = eK
I:
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bL = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+824))
	if bM != 0 {
		goto J
	}
K:
	ac = 0
	m.StepsLeft = b - 1
	gm = Fn2475(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gm == ac {
		ah = ac
		goto k
	}
	switch ai {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	gx = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = gx
f:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+45)))
	if gy&8 == 0 {
		goto r
	}
	dl = l & -1048576
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	if gz != 4 {
		goto l
	}
	dn = dl - -64
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dn+int32(uint32(l)>>6)&16380-256)))))
	do = int32(uint32(l) >> 3)
	if int32(uint32(gA)>>(uint(do)%32))&1 != 0 {
		goto l
	}
	dp = 1
	dq = do&131071 + dp
	gB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dn+int32(uint32(dq)>>3)&32764-256)))))
	if int32(uint32(gB)>>(uint(dq)%32))&dp != 0 {
		goto l
	}
	dG = 0
N:
	if dG == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	gH = Fn2483(m, l0)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		ah = ac
		goto k
	}
r:
	switch ai {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+24))
	i = gR
g:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+45)))
	if gS&8 == 0 {
		goto s
	}
	dJ = i & -1048576
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if gT != 4 {
		goto m
	}
	dL = dJ - -64
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dL+int32(uint32(i)>>6)&16380-256)))))
	dM = int32(uint32(i) >> 3)
	if int32(uint32(gU)>>(uint(dM)%32))&1 != 0 {
		goto m
	}
	dN = 1
	dO = dM&131071 + dN
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dL+int32(uint32(dO)>>3)&32764-256)))))
	if int32(uint32(gV)>>(uint(dO)%32))&dN != 0 {
		goto m
	}
	bx = 0
t:
	if bx == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	g3 = Fn2484(m, l0)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		ah = ac
		goto k
	}
s:
	ah = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25432296
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+396)))
	if 3 <= uint32(g4) {
		goto u
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	d6 = ah
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+400))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+404))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	m.G0 = c + 416
	m.StepsLeft = b
	return d6
n:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25432296
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+396)))
	if 3 <= uint32(g7) {
		goto u
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	m.StepsLeft = b - 1
	Fn2485(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d6 = 0
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto v
G:
	eF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	C = eF
	goto e
F:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+60))
	bI = aq & 3
	if 2 <= uint32(bI) {
		goto S
	}
	as = aq & -4
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if eA&1 != 0 {
		goto T
	}
	T = as
U:
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if eC&1 != 0 {
		goto V
	}
	bJ = T
W:
	eE = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	C = eE
	goto e
H:
	by = 0
	ee = m.G0
	bz = 32
	p = ee - bz
	m.G0 = p
	bA = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = by
	bB = k + bz
	m.StepsLeft = b - 1
	bC = Fn7352(m, bA, p+8)
	a = m.M
	b = m.StepsLeft
	if bC == by {
		S = bB
		goto o
	}
	w = bA
	A = bC
	J = bB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+24)))
	if uint32((eg-1)&255) < 2 {
		S = J
		goto o
	}
	eh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+280)), base.Ui32(int32(1))))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+276))))
	K = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if K != 0 {
		goto Y
	}
Z:
	el = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+280)), base.Ui32(int32(1))))
h:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	bH = Fn7352(m, bG, p+8)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		w = bG
		A = bH
		J = ap
		goto X
	}
	S = ap
o:
	eq = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	er = Fn7170(m, eq)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	m.G0 = p + 32
	bK = ev
	goto I
aa:
	m.StepsLeft = b - 1
	Fn10874(m, x, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn10874(m, B, K)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	em = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+280)), base.Ui32(int32(1))))
	O = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if O == 0 {
		goto h
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = w - en
	eo = *(*int32)(unsafe.Add(a, uint32(u)+128))
	Q = 0
	am = O
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(am-Q)>>1) + Q
	if uint32(O) <= uint32(x) {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(eo+x<<2)))
	if R != P {
		goto ae
	}
	bE = 12
	m.StepsLeft = b - 1
	Fn7090(m, p+bE, u+104, x, u+84)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if uint32(bE) < uint32(bF) {
		goto h
	}
	if int32(1)<<(uint(bF)%32)&4246 != 0 {
		S = J
		goto o
	}
	goto h
Y:
	ei = *(*int32)(unsafe.Add(a, uint32(bD)))
	L = 0
	aj = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(uint32(aj-L)>>1) + L
	if uint32(K) <= uint32(B) {
		goto ab
	}
	u = *(*int32)(unsafe.Add(a, uint32(ei+B<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ej = base.B2i32(uint32(w) < uint32(N))
	if ej == 0 {
		goto ag
	}
ah:
	if uint32(w) < uint32(N) {
		goto ai
	}
	ak = aj
aj:
	if uint32(w) < uint32(N) {
		goto ak
	}
	al = B + 1
al:
	if ak != al {
		L = al
		aj = ak
		goto af
	}
	goto Z
ag:
	ek = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(w) < uint32(N+ek) {
		goto ac
	}
	goto ah
ai:
	ak = B
	goto aj
ak:
	al = L
	goto al
ae:
	ep = base.B2i32(uint32(P) < uint32(R))
	if uint32(P) < uint32(R) {
		goto am
	}
	an = am
an:
	if uint32(P) < uint32(R) {
		goto ao
	}
	ao = x + 1
ap:
	if an != ao {
		Q = ao
		am = an
		goto ad
	}
	goto h
am:
	an = x
	goto an
ao:
	ao = Q
	goto ap
S:
	if bI == 3 {
		goto n
	}
	ar = aq & -4
	ex = 0
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if ey&1 == ex {
		C = ar
		goto e
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	C = ez & -8
	goto e
T:
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	T = eB & -8
	goto U
V:
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	bJ = eD & -8
	goto W
J:
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+820))
	bO = -2
	bP = l1 * -480352335
	if uint32(bP) <= 1 {
		goto aq
	}
	U = bP & bO
ar:
	V = bN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	n = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if n == 0 {
		goto b
	}
	W = n & -1048576
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	if eO != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+32))
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+8))))
	if eP != 0 {
		goto at
	}
	bR = W - -64
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR+int32(uint32(n)>>6)&16380-256)))))
	bS = int32(uint32(n) >> 3)
	if int32(uint32(eU)>>(uint(bS)%32))&1 != 0 {
		goto b
	}
	bT = 1
	bU = bS&131071 + bT
	eV = 0
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR+int32(uint32(bU)>>3)&32764-256)))))
	if int32(uint32(eW)>>(uint(bU)%32))&bT == eV {
		goto b
	}
	bV = 7
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(eX<<2)+uint32(_consts[149])))
	if uint32(bV) <= uint32(bW) {
		goto au
	}
	bX = bW
av:
	at = n | bX
	au = 0
	eY = m.G0
	q = eY - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(au)
	eZ = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eZ+172)))
	if bY != 0 {
		goto aw
	}
	b1 = au
ax:
	aw = at & -1048576
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if e0 == 0 {
		goto ay
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(at&-8-8)))
	b2 = e1 & -4
az:
	e2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	if e3 != 1 {
		goto aA
	}
	b4 = b1
aB:
	if b4 == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ax == 0 {
		goto w
	}
	e8 = 8
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	fa = e9 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ax)+8)), uint32(fa))
w:
	m.G0 = q + 16
b:
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	ay = g + 232
	fb = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	if fb == 0 {
		goto aC
	}
	D = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+40)))
	b7 = 32 - b6
	if D != 0 {
		goto aD
	}
	b8 = 0
aE:
	az = D + b8<<2
	b9 = -2
	aA = *(*int32)(unsafe.Add(a, uint32(c+408)))
	ca = aA * -480352335
	if uint32(ca) <= 1 {
		goto aF
	}
	X = ca & b9
aG:
	aB = int32(uint32(X) >> (uint(b6) % 32))
	aC = az + aB<<3
	aD = D + aB<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		aM = aC
		aN = aD
		goto x
	}
	if X == aE&-2 {
		goto aH
	}
aI:
	cb = -1
	cc = int32(int64(cb<<(uint(b7)%32)) ^ int64(cb))
	aF = cc & (aB + 1)
	cd = az + aF<<3
	aG = D + aF<<2
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ce == 0 {
		aM = cd
		aN = aG
		goto x
	}
	cf = aF
	aH = 2
	aI = cd
	aJ = ce
	cg = aG
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aJ&-2 {
		goto aK
	}
aL:
	aK = (cf + aH) & cc
	ch = az + aK<<3
	aL = D + aK<<2
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ci != 0 {
		cf = aK
		aH = aH + 1
		aI = ch
		aJ = ci
		cg = aL
		goto aJ
	}
	aM = ch
	aN = aL
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
p:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs == 0 {
		goto y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if uint32(fo) < 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+224))
	fp = *(*int32)(unsafe.Add(a, uint32(g)+220))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	aR = 32 - cu
	aS = int32(1) << (uint(aR) % 32)
	cv = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if cv != 0 {
		goto aM
	}
	aT = 0
aN:
	if uint32(int32(uint32(aT*3)>>2)) <= uint32(ct+fp) {
		goto aO
	}
	cA = cu
	Y = cv
	cB = aR
	cC = aS
aP:
	aU = int32(uint32(U) >> (uint(cA) % 32))
	cD = 2
	aV = Y + aU<<(uint(cD)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aW) < uint32(cD) {
		goto aQ
	}
	cF = -1
	cG = aU
	aX = 1
	cH = aV
	cI = aW
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI | aY
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+216))
	aZ = (cG + aX) & int32(int64(cF<<(uint(cB)%32))^int64(cF))
	a0 = cJ + aZ<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(aY) < uint32(a1) {
		cG = aZ
		aX = aX + aY
		cH = a0
		cI = a1
		goto aR
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	cK = a0
	cL = a1
	Z = cJ + int32(1)<<(uint(32-fs)%32)<<2 + aZ<<3
aS:
	if cL == 1 {
		goto aT
	}
	cM = U
aU:
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Z))) = l1
	if E == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = Z + 4
	z = y + 128
	cN = c + 412
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if fu != 1 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+256))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cP != 0 {
		goto aV
	}
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if cT != 0 {
		goto aX
	}
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if fz != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(fC) < uint32(fD) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 20)
	a = m.M
	b = m.StepsLeft
c:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+220))
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = fE + 1
	d = c + 8
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cY = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		f = cY
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	cZ = 0
	m.StepsLeft = b - 1
	c0 = Fn5610(m, fF, cZ, 120, cZ, cX)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		f = c0
		goto z
	}
	a5 = 0
a1:
	if a5 == 0 {
		goto v
	}
	c1 = E & -1048576
	fQ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fQ != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c1)+32))
	fR = 48
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	fT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(int32(120))))
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if uint32(fU) < uint32(c2) {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	fV = *(*int32)(unsafe.Add(a, uint32(c3)+968))
	if fV != 0 {
		goto a
	}
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if c5 == -1 {
		goto a2
	}
	a6 = c5
a3:
	if uint32(c4) < uint32(a6) {
		goto a
	}
	s = c3 + 832
	fW = 5
	fX = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fX+172)))
	fY = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+968))
	if fZ != 0 {
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	c6 = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+2349)) = uint16(c6)
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2348)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(s)+2351)) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(s)+2340)) = base.I64_extend_i32_u(c4) | base.I64_extend_i32_u(a6)<<32
	if f0 == c7 {
		goto a4
	}
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2316)) = uint8(gh)
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if gi != 99 {
		goto a
	}
a5:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+3196)), uint32(fW))
	gj = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(gj)+68))
	gk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bc)+1260)), base.Ui32(int32(2))))
	gl = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bc)+1276)), uint32(gl))
	m.StepsLeft = b - 1
	Fn7353(m, bc)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(E+16))) = base.I64_extend_i32_u(a5)
y:
	di = V + 8
	if di != bN+bM<<3 {
		V = di
		goto as
	}
	goto K
aq:
	U = bO
	goto ar
at:
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(eQ)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, eR, n, eT)
	a = m.M
	b = m.StepsLeft
	goto b
au:
	bX = bV
	goto av
aw:
	av = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = av
	if av != 0 {
		goto a6
	}
a7:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(b0)
	b1 = b0
	goto ax
a6:
	bZ = 0
	m.StepsLeft = b - 1
	Fn1154(m, av, 8495374, bZ, q+8, 31, bZ)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	b5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b5, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	b2 = aw + 32
	goto az
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(b3)+3444))
	if e4 == 0 {
		goto a8
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b3)+3440))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.StepsLeft = b - 1
	Fn3524(m, e6, at)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	b4 = e7
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto p
aD:
	b8 = int32(1) << (uint(b7) % 32)
	goto aE
aF:
	X = b9
	goto aG
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if uint32(cj) < 2 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = v & -1048576
	fe = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fe != 0 {
		goto d
	}
	cl = aP - -64
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(v)>>6)&16380-256)))))
	cm = int32(uint32(v) >> 3)
	if int32(uint32(ff)>>(uint(cm)%32))&1 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if fg != 0 {
		goto a9
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if fk == 1 {
		goto d
	}
	cq = 1
	cr = cm&131071 + cq
	fl = 0
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(cr)>>3)&32764-256)))))
	if int32(uint32(fm)>>(uint(cr)%32))&cq == fl {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, v)
	a = m.M
	b = m.StepsLeft
d:
	goto p
aH:
	fc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fc == aA {
		aO = aC
		cj = aE
		ck = aD
		goto A
	}
	goto aI
aK:
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fd == aA {
		aO = aI
		cj = aJ
		ck = cg
		goto A
	}
	goto aL
a9:
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cn = 7
	co = v & cn
	if co == cn {
		goto ba
	}
	cp = co
bb:
	m.StepsLeft = b - 1
	Fn3508(m, fh, v&-8, cp)
	a = m.M
	b = m.StepsLeft
	goto p
ba:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi<<2)+uint32(_consts[149])))
	cp = fj
	goto bb
aM:
	aT = aS
	goto aN
aO:
	cw = 2
	if uint32(ct) < uint32(int32(uint32(aT)>>(uint(cw)%32))) {
		goto bc
	}
	cx = aS
bd:
	m.StepsLeft = b - 1
	fq = Fn2466(m, g+200, cx, 1)
	a = m.M
	b = m.StepsLeft
	if fq == 2 {
		goto R
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	cz = 32 - cy
	fr = *(*int32)(unsafe.Add(a, uint32(g)+216))
	cA = cy
	Y = fr
	cB = cz
	cC = int32(1) << (uint(cz) % 32)
	goto aP
bc:
	cx = cw << (uint(aR) % 32)
	goto bd
aQ:
	if Y != 0 {
		goto be
	}
	cE = 0
bf:
	cK = aV
	cL = aW
	Z = Y + cE<<2 + aU<<3
	goto aS
be:
	cE = cC
	goto bf
aT:
	ft = *(*int32)(unsafe.Add(a, uint32(g)+224))
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = ft - 1
	cM = U | 1
	goto aU
bg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a2 = fv
	cQ = cP << 2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(cO-fw) <= 1048575 {
		goto c
	}
	cR = 4
	cS = cQ - cR
	if cS != 0 {
		a2 = a2 + cR
		cQ = cS
		goto bh
	}
	goto aW
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	a3 = fx
	cU = cT << 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(cO-fy) <= 1048575 {
		goto c
	}
	cV = 4
	cW = cU - cV
	if cW != 0 {
		a3 = a3 + cV
		cU = cW
		goto bi
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	fA = Fn1535(m, z, y+156)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto bg
	}
	goto a0
z:
	hc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hg
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = a4
	fG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(fH)
	j = f + 44
	fI = *(*int32)(unsafe.Add(a, uint32(d)+108))
	switch fI {
	case 0:
		goto B
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 2
	hk = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(j))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = hr
B:
	fK = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fL != 2 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fM != 1 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch fN {
	case 0, 7:
		goto bk
	default:
	}
q:
	a5 = f
	goto a1
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 1
	hh = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(j))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hj
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = fJ
	goto B
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+340))
	fP = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = fO - fP
	goto q
a2:
	a6 = c2
	goto a3
a4:
	f1 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	if a8 != a7 {
		goto C
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+968))
	if f3&-2 == 2 {
		goto C
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f4)+3668)) = uint8(c8)
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	f5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ab)+4020)), base.Ui32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)+944))
	if c9 == 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+940))
	da = c9 << 2
	ba = da - 4
	db = 28
	if ba&db != db {
		goto bl
	}
	dg = a9
bm:
	if uint32(ba) < 28 {
		goto D
	}
	o = dg
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(f7)+2316)) = uint8(t)
	f8 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*uint8)(unsafe.Add(a, uint32(f8)+2316)) = uint8(t)
	f9 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint8)(unsafe.Add(a, uint32(f9)+2316)) = uint8(t)
	ga = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*uint8)(unsafe.Add(a, uint32(ga)+2316)) = uint8(t)
	gb = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*uint8)(unsafe.Add(a, uint32(gb)+2316)) = uint8(t)
	gc = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*uint8)(unsafe.Add(a, uint32(gc)+2316)) = uint8(t)
	gd = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*uint8)(unsafe.Add(a, uint32(gd)+2316)) = uint8(t)
	ge = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint8)(unsafe.Add(a, uint32(ge)+2316)) = uint8(t)
	dh = o + 32
	if dh != a9+da {
		o = dh
		goto bn
	}
D:
	gf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab)+4020)), base.Ui32(int32(1))))
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if gg == 99 {
		goto a5
	}
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bb = a9
	dc = 0 - (int32(uint32(ba)>>2)+1)&7
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(f6)+2316)) = uint8(dd)
	de = bb + 4
	df = dc + dd
	if df != 0 {
		bb = de
		dc = df
		goto bo
	}
	dg = de
	goto bm
M:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+60))
	dj = bd & 3
	if 2 <= uint32(dj) {
		goto bp
	}
	bf = bd & -4
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if gs&1 != 0 {
		goto bq
	}
	ad = bf
br:
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if gu&1 != 0 {
		goto bs
	}
	dk = ad
bt:
	gw = *(*int32)(unsafe.Add(a, uint32(dk+32)))
	l = gw
	goto f
L:
	gn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = gn
	goto f
bp:
	if dj == 3 {
		goto n
	}
	be = bd & -4
	gp = 0
	gq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if gq&1 == gp {
		l = be
		goto f
	}
	gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	l = gr & -8
	goto f
bq:
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	ad = gt & -8
	goto br
bs:
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	dk = gv & -8
	goto bt
l:
	dr = *(*int32)(unsafe.Add(a, uint32(dm)+1324))
	F = *(*int32)(unsafe.Add(a, uint32(dr)+48))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+40)))
	dt = 32 - ds
	if F != 0 {
		goto bu
	}
	du = 0
bv:
	bg = F + du<<2
	dv = -2
	dw = l * -480352335
	if uint32(dw) <= 1 {
		goto bw
	}
	ae = dw & dv
bx:
	bh = int32(uint32(ae) >> (uint(ds) % 32))
	bi = bg + bh<<3
	dx = *(*int32)(unsafe.Add(a, uint32(F+bh<<2)))
	if dx == 0 {
		G = bi
		goto i
	}
	if ae == dx&-2 {
		goto by
	}
bz:
	dy = -1
	dz = int32(int64(dy<<(uint(dt)%32)) ^ int64(dy))
	bj = dz & (bh + 1)
	dA = bg + bj<<3
	dB = *(*int32)(unsafe.Add(a, uint32(F+bj<<2)))
	if dB == 0 {
		G = dA
		goto i
	}
	bk = dA
	dC = bj
	bl = 2
	dD = dB
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == dD&-2 {
		goto bB
	}
bC:
	bm = (dC + bl) & dz
	dE = bg + bm<<3
	dF = *(*int32)(unsafe.Add(a, uint32(F+bm<<2)))
	if dF != 0 {
		bk = dE
		dC = bm
		bl = bl + 1
		dD = dF
		goto bA
	}
	G = dE
i:
	gE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+16)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	dG = base.B2i32(gG != 0)
	goto N
bu:
	du = int32(1) << (uint(dt) % 32)
	goto bv
bw:
	ae = dv
	goto bx
by:
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gC == l {
		G = bi
		goto i
	}
	goto bz
bB:
	gD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gD == l {
		G = bk
		goto i
	}
	goto bC
P:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+60))
	dH = bn & 3
	if 2 <= uint32(dH) {
		goto bD
	}
	bp = bn & -4
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	if gM&1 != 0 {
		goto bE
	}
	af = bp
bF:
	gO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if gO&1 != 0 {
		goto bG
	}
	dI = af
bH:
	gQ = *(*int32)(unsafe.Add(a, uint32(dI+32)))
	i = gQ
	goto g
O:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i = gI
	goto g
bD:
	if dH == 3 {
		goto n
	}
	bo = bn & -4
	gJ = 0
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	if gK&1 == gJ {
		i = bo
		goto g
	}
	gL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	i = gL & -8
	goto g
bE:
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	af = gN & -8
	goto bF
bG:
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	dI = gP & -8
	goto bH
m:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+45)))
	if gW&8 == 0 {
		goto bI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if dP != 0 {
		goto bJ
	}
	dQ = 0
bK:
	dR = *(*int32)(unsafe.Add(a, uint32(dK)+1324))
	H = *(*int32)(unsafe.Add(a, uint32(dR)+48))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+40)))
	dT = 32 - dS
	if H != 0 {
		goto bL
	}
	dU = 0
bM:
	bq = H + dU<<2
	dV = -2
	dW = i * -480352335
	if uint32(dW) <= 1 {
		goto bN
	}
	ag = dW & dV
bO:
	br = int32(uint32(ag) >> (uint(dS) % 32))
	bs = bq + br<<3
	dX = *(*int32)(unsafe.Add(a, uint32(H+br<<2)))
	if dX == 0 {
		I = bs
		goto j
	}
	if ag == dX&-2 {
		goto bP
	}
bQ:
	dY = -1
	dZ = int32(int64(dY<<(uint(dT)%32)) ^ int64(dY))
	bt = dZ & (br + 1)
	d0 = bq + bt<<3
	d1 = *(*int32)(unsafe.Add(a, uint32(H+bt<<2)))
	if d1 == 0 {
		I = d0
		goto j
	}
	bu = 2
	d2 = bt
	bv = d0
	d3 = d1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == d3&-2 {
		goto bS
	}
E:
	bw = (bu + d2) & dZ
	d4 = bq + bw<<3
	d5 = *(*int32)(unsafe.Add(a, uint32(H+bw<<2)))
	if d5 != 0 {
		bu = bu + 1
		d2 = bw
		bv = d4
		d3 = d5
		goto bR
	}
	I = d4
j:
	g0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+16)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+(ed-dQ)<<2)+16))
	bx = base.B2i32(g2 != 0)
	goto t
bI:
	bx = 0
	goto t
bJ:
	gX = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	dQ = gX + 33
	goto bK
bL:
	dU = int32(1) << (uint(dT) % 32)
	goto bM
bN:
	ag = dV
	goto bO
bP:
	gY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gY == i {
		I = bs
		goto j
	}
	goto bQ
bS:
	gZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if gZ == i {
		I = bv
		goto j
	}
	goto E
	goto E
}
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aO, cf, b, cg, t, ah, k, aP, aQ, aR, aS, ai, ch, aj, ci, cj int32
	var ck, ak, l, aT, i, cl, u, v, aU, aV, cm, n, o, cn, w, x int32
	var co, cp, aW, cq, y, cr, cs, ct, cu, cv, cw, z, cx, cy, cz, cA int32
	var cB, A, B, cC, aX, cD, C, cE, aY, cF, aZ, D, cG, cH, cI, cJ int32
	var al, a0, am, E, cK, cL, F, an, ao, ap, cM, cN, aq, a1, j, p int32
	var G, a2, q, cO, cP, cQ, ar, a3, a4, a5, as, at, cR, a6, a7, cS int32
	var cT, a8, a9, au, ba, r, cU, cV, av, bb, bc, aw, ax, cW, bd, be int32
	var cX, cY, H, bf, ay, bg, az, bh, aA, aB, bi, cZ, bj, bk, bl, bm int32
	var bn, aC, d, e, c0, bo, c1, bp, c2, bq, c3, br, c4, bs, c5, bt int32
	var c6, bu, c7, bv, bw, bx, s, by, aD, bz, aE, bA, aF, aG, bB, c8 int32
	var bC, bD, bE, bF, bG, bH, f, g, c9, bI, da, bJ, db, bK, dc, bL int32
	var dd, bM, de, bN, df, bO, dg, bP, bQ, bR, bS, dh, di, bT, aH, bU int32
	var I, bV, bW, dj, dk, dl, bX, aI, bY, dm, bZ, dn, do, dp, b0, dq int32
	var dr, b1, b2, ds, dt, du, dv, dw, J, K, dx, dy, L, dz, dA, dB int32
	var dC, dD, dE, N, dF, dG, dH, dI, dJ, O, P, dK, b3, dL, dM, dN int32
	var b4, dO, dP, b5, b6, dQ, dR, dS, dT, dU, Q, R, dV, dW, S, dX int32
	var dY, dZ, d0, d1, d2, T, d3, d4, d5, d6, d7, U, V, d8, b7, d9 int32
	var ea, eb, b8, ec, ed, b9, ca, ee, ef, eg, eh, ei, W, X, ej, ek int32
	var Y, el, em, en, eo, ep, eq, Z, er, es, et, eu, ev, aa, ab, ew int32
	var ac, ad, cb, cc, cd, ae, ex, ey, af, aJ, aK, aL, ez, eA, aM, eB int32
	var eC, h, eD, eE, eF, eG, ag int32
	var aN, ce, eH int64
	_ = ci
	aO = 0
	cf = m.G0
	b = cf - 160
	m.G0 = b
	m.StepsLeft = c - 1
	cg = Fn2617(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if cg == aO {
		ag = aO
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = 25769803776
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	aP = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	aQ = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aR = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	aS = ah + 8
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = base.B2i32(ai|aj&4096 != 0)
	cj = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if l1 != cj {
		goto B
	}
	ak = 1
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if aT != 0 {
		goto D
	}
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cp)
	aW = l + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW + cq<<4
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ak)
	if ak != 0 {
		goto c
	}
	y = base.B2i32(aT == 0)
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y&1 != 0 {
		goto F
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ct == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cu == cv {
		goto c
	}
H:
	m.StepsLeft = c - 1
	cw = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if cw != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if z == 1 {
		goto I
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cy == 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = cz + 16
	B = cA + 4
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if uint32(cB) <= uint32(A) {
		y = z
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cC) <= 1 {
		A = A + 16
		B = B + 4
		goto K
	}
	y = z
	goto h
L:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8604957
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	m.StepsLeft = c
	return ag
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+92)))
	ak = base.B2i32(t+60 == l1) & base.B2i32(ck != 0)
	goto C
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aX == 0 {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != cG {
		goto O
	}
P:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	al = cH + (cI + cJ)
	if al == 0 {
		goto Q
	}
	am = al << 2
	E = am + 12
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if uint32(cK) < uint32(E) {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if F == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ao = (0-an)&7 + an
	ap = ao + E
	cM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cM) < uint32(ap))|base.B2i32(uint32(ap) < uint32(an)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ap
	if ao != 0 {
		j = ao
		goto r
	}
q:
	m.StepsLeft = c - 1
	cN = Fn2611(m, aS, E)
	a = m.M
	c = m.StepsLeft
	aq = cN
S:
	if aq != 0 {
		j = aq
		goto r
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+73)) = uint8(a1)
	ac = 0
	ad = a1
i:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aR != cb {
		goto T
	}
U:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ != cc {
		goto V
	}
W:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP != cd {
		goto X
	}
Y:
	if ad != 0 {
		ag = 0
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(ex) <= 27 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aK = (0-aJ)&7 + aJ
	aL = aK + 28
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(ez) < uint32(aL))|base.B2i32(uint32(aL) < uint32(aJ)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aL
	if aK != 0 {
		h = aK
		goto t
	}
s:
	m.StepsLeft = c - 1
	eA = Fn2611(m, ae, 28)
	a = m.M
	c = m.StepsLeft
	aM = eA
aa:
	if aM != 0 {
		h = aM
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(eB)+73)) = uint8(eC)
	ag = 0
	goto b
D:
	i = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if i != 0 {
		goto ab
	}
	u = 0
ac:
	v = i + u<<2
	aU = v + u<<4
	aV = 0
	if i == aV {
		w = aV
		x = v
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(cm) {
		goto ad
	}
	n = u<<2 + i + 16
	o = i + 4
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aU) <= uint32(n) {
		w = o
		x = n
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cn) < 2 {
		n = n + 16
		o = o + 4
		goto ae
	}
	w = o
	x = n
j:
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = 0
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = 0
	goto E
ab:
	u = int32(1) << (uint(32-cl) % 32)
	goto ac
ad:
	w = i
	x = v
	goto j
c:
	goto d
J:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto af
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cr != cs {
		goto H
	}
	goto c
I:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx + 16
	y = z
	goto h
ag:
	ac = 0
	ad = 1
	goto i
a:
	goto ag
u:
	if aH != 0 {
		goto ah
	}
	bV = bU
ai:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+12)))
	if 2 <= uint32(bW-17) {
		goto aj
	}
	if aX != 0 {
		goto ak
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dk == 0 {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = 0
	aI = dl
al:
	if aI != 0 {
		goto am
	}
	bY = bX
an:
	dm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dm == 536871018 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b3 == dL {
		goto ap
	}
	b4 = b3
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(dO+b4<<2))) = I
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b6 == b5 {
		goto ar
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dR == 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = dS + 16
	R = dT + 4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if uint32(dU) <= uint32(Q) {
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(dV) < 2 {
		Q = Q + 16
		R = R + 4
		goto as
	}
v:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dW != 0 {
		goto e
	}
	S = b6
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if S&1 != 0 {
		goto at
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dZ == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d0 == d1 {
		goto e
	}
au:
	m.StepsLeft = c - 1
	d2 = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if d2 != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if T == 1 {
		goto av
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if d4 == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = d5 + 16
	V = d6 + 4
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if uint32(d7) <= uint32(U) {
		S = T
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(d8) <= 1 {
		U = U + 16
		V = V + 4
		goto aw
	}
	S = T
	goto l
O:
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai|aj&4096 != 0 {
		goto ax
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+13)))
	bT = di << 30
ay:
	aH = 0
	bU = D
	I = bT | dh
	goto u
N:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cD == 0 {
		goto az
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == cE {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if ai|aj&4096 != 0 {
		goto aA
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+13)))
	aZ = cF<<30 | aY
aB:
	aH = C
	bU = 0
	I = aZ
	goto u
az:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aZ = aY | 1073741824
	goto aB
Q:
	a0 = 0
	ac = a0
	ad = a0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	p = j + 12
	if am != 0 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25769803776
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	G = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 7 <= uint32(q) {
		goto aE
	}
	ar = 0
	if q == ar {
		goto aF
	}
	a3 = ar
	a4 = G
aG:
	a5 = 2
	as = a4 + a3<<(uint(a5)%32)
	at = a2
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	a6 = 4
	a7 = at + a6
	if uint32(a7) < uint32(a2+q<<(uint(a5)%32)) {
		as = as + a6
		at = a7
		goto aH
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = cS
	a9 = cT
aI:
	au = a8 + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	ba = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(a9) < uint32(r+au) {
		goto aJ
	}
	av = au
aK:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto aL
	}
	H = bb
	bf = av
aM:
	ay = bf + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if ay == 0 {
		s = p
		goto w
	}
	bg = ay << 2
	az = bg - 4
	bh = 28
	if az&bh != bh {
		goto aN
	}
	bn = H
	aC = p
aO:
	if uint32(az) < 28 {
		s = aC
		goto w
	}
	d = bn
	e = aC
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	bo = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(d+bo)))
	*(*int32)(unsafe.Add(a, uint32(e+bo))) = c1
	bp = 8
	c2 = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = c2
	bq = 12
	c3 = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	*(*int32)(unsafe.Add(a, uint32(e+bq))) = c3
	br = 16
	c4 = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(e+br))) = c4
	bs = 20
	c5 = *(*int32)(unsafe.Add(a, uint32(d+bs)))
	*(*int32)(unsafe.Add(a, uint32(e+bs))) = c5
	bt = 24
	c6 = *(*int32)(unsafe.Add(a, uint32(d+bt)))
	*(*int32)(unsafe.Add(a, uint32(e+bt))) = c6
	bu = 28
	c7 = *(*int32)(unsafe.Add(a, uint32(d+bu)))
	*(*int32)(unsafe.Add(a, uint32(e+bu))) = c7
	bv = 32
	bw = e + bv
	bx = d + bv
	if bx != H+bg {
		d = bx
		e = bw
		goto aP
	}
	s = bw
w:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = int32(uint32(s-p) >> 2)
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if by == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz = by << 2
	aE = bz - 4
	bA = 28
	if aE&bA == bA {
		goto aQ
	}
	aF = aD
	aG = s
	bB = 0 - (int32(uint32(aE)>>2)+1)&7
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = c8
	bC = 4
	bD = aG + bC
	bE = aF + bC
	bF = bB + 1
	if bF != 0 {
		aF = bE
		aG = bD
		bB = bF
		goto aR
	}
	bG = bE
	bH = bD
aS:
	if uint32(aE) < 28 {
		goto x
	}
	f = bG
	g = bH
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	bI = 4
	da = *(*int32)(unsafe.Add(a, uint32(f+bI)))
	*(*int32)(unsafe.Add(a, uint32(g+bI))) = da
	bJ = 8
	db = *(*int32)(unsafe.Add(a, uint32(f+bJ)))
	*(*int32)(unsafe.Add(a, uint32(g+bJ))) = db
	bK = 12
	dc = *(*int32)(unsafe.Add(a, uint32(f+bK)))
	*(*int32)(unsafe.Add(a, uint32(g+bK))) = dc
	bL = 16
	dd = *(*int32)(unsafe.Add(a, uint32(f+bL)))
	*(*int32)(unsafe.Add(a, uint32(g+bL))) = dd
	bM = 20
	de = *(*int32)(unsafe.Add(a, uint32(f+bM)))
	*(*int32)(unsafe.Add(a, uint32(g+bM))) = de
	bN = 24
	df = *(*int32)(unsafe.Add(a, uint32(f+bN)))
	*(*int32)(unsafe.Add(a, uint32(g+bN))) = df
	bO = 28
	dg = *(*int32)(unsafe.Add(a, uint32(f+bO)))
	*(*int32)(unsafe.Add(a, uint32(g+bO))) = dg
	bP = 32
	bQ = f + bP
	if bQ != aD+bz {
		f = bQ
		g = g + bP
		goto aT
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G != bR {
		goto aU
	}
aV:
	ac = j
	ad = 0
	goto i
R:
	m.StepsLeft = c - 1
	cL = Fn2612(m, aS, E)
	a = m.M
	c = m.StepsLeft
	aq = cL
	goto S
aC:
	base.MemoryFill(m, p, int32(0), am)
	goto aD
y:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bS == G {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bS)
	a = m.M
	c = m.StepsLeft
	goto a
aF:
	a8 = ar
	a9 = 6
	goto aI
aE:
	m.StepsLeft = c - 1
	cO = Fn2730(m, b, q)
	a = m.M
	c = m.StepsLeft
	if cO == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = cP
	a4 = cQ
	goto aG
aJ:
	m.StepsLeft = c - 1
	cU = Fn2730(m, b, r)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = cV
	goto aK
aL:
	bc = 2
	aw = bb + av<<(uint(bc)%32)
	ax = ba
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cW
	bd = 4
	be = ax + bd
	if uint32(be) < uint32(ba+r<<(uint(bc)%32)) {
		aw = aw + bd
		ax = be
		goto aW
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = cX
	bf = cY
	goto aM
aN:
	aA = H
	aB = p
	bi = (int32(uint32(az)>>2) + 1) & 7
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cZ
	bj = 4
	bk = aB + bj
	bl = aA + bj
	bm = bi - 1
	if bm != 0 {
		aA = bl
		aB = bk
		bi = bm
		goto aX
	}
	bn = bl
	aC = bk
	goto aO
aQ:
	bG = aD
	bH = s
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn1062(m, bR)
	a = m.M
	c = m.StepsLeft
	goto aV
ax:
	bT = 1073741824
	goto ay
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == d9 {
		goto aZ
	}
	b8 = b7
a0:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ec+b8<<2))) = I
	ed = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ca == b9 {
		goto a1
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ef == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = eg + 16
	X = eh + 4
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if uint32(ei) <= uint32(W) {
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(ej) < 2 {
		W = W + 16
		X = X + 4
		goto a2
	}
z:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if ek != 0 {
		goto f
	}
	Y = ca
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Y&1 != 0 {
		goto a3
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if en == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eo == ep {
		goto f
	}
a4:
	m.StepsLeft = c - 1
	eq = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if eq != 0 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if Z == 1 {
		goto a5
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if es == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = et + 16
	ab = eu + 4
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if uint32(ev) <= uint32(aa) {
		Y = Z
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ew) <= 1 {
		aa = aa + 16
		ab = ab + 4
		goto a6
	}
	Y = Z
	goto n
ah:
	bV = aH
	goto ai
aj:
	switch bW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L
	default:
	case 19:
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = dj
	aI = 0
	goto al
am:
	bY = aI
	goto an
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ == dn {
		goto a7
	}
	b0 = bZ
a8:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(dq+b0<<2))) = I
	dr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b2 == b1 {
		goto a9
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dt == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = du + 16
	K = dv + 4
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if uint32(dw) <= uint32(J) {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dx) < 2 {
		J = J + 16
		K = K + 4
		goto ba
	}
A:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dy != 0 {
		goto g
	}
	L = b2
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L&1 != 0 {
		goto bb
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dB == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dC == dD {
		goto g
	}
bc:
	m.StepsLeft = c - 1
	dE = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if dE != 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if N == 1 {
		goto bd
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dG == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = dH + 16
	P = dI + 4
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if uint32(dJ) <= uint32(O) {
		L = N
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dK) <= 1 {
		O = O + 16
		P = P + 4
		goto be
	}
	L = N
	goto p
a7:
	m.StepsLeft = c - 1
	do = Fn2730(m, b+120, 1)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b0 = dp
	goto a8
o:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds + 16
	goto A
g:
	goto d
bb:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dz != dA {
		goto bc
	}
	goto g
bd:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + 16
	L = N
	goto p
ap:
	m.StepsLeft = c - 1
	dM = Fn2730(m, b+80, 1)
	a = m.M
	c = m.StepsLeft
	if dM == 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b4 = dN
	goto aq
k:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ + 16
	goto v
e:
	goto d
at:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dX != dY {
		goto au
	}
	goto e
av:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3 + 16
	S = T
	goto l
aZ:
	m.StepsLeft = c - 1
	ea = Fn2730(m, b+40, 1)
	a = m.M
	c = m.StepsLeft
	if ea == 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b8 = eb
	goto a0
m:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ee + 16
	goto z
f:
	goto d
a3:
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	em = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if el != em {
		goto a4
	}
	goto f
a5:
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = er + 16
	Y = Z
	goto n
T:
	m.StepsLeft = c - 1
	Fn1062(m, cb)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	m.StepsLeft = c - 1
	Fn1062(m, cd)
	a = m.M
	c = m.StepsLeft
	goto Y
t:
	eD = 1101
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	eF = eE & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(eF)
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	eG = 8
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = eH
	ag = h
	goto b
Z:
	m.StepsLeft = c - 1
	ey = Fn2612(m, ae, 28)
	a = m.M
	c = m.StepsLeft
	aM = ey
	goto aa
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, e, s, R, bu, bv, w, aB, S, bw, bx, T, U, aC, by, x int32
	var bz, y, bA, bB, z, V, W, X, bC, bD, Y, bE, bF, c, bG, bH int32
	var bI, t, u, aD, aE, aF, bJ, aG, aH, aI, bK, bL, aJ, g, bM, A int32
	var bN, bO, B, Z, aa, ab, bP, bQ, ac, bR, bS, l, bT, bU, bV, bW int32
	var bX, bY, bZ, aK, aL, b0, aM, aN, aO, b1, b2, aP, n, b3, q, b4 int32
	var b5, aQ, ad, b6, ae, C, aR, b7, aS, b8, D, b9, ca, E, af, ag int32
	var ah, cb, cc, ai, cd, ce, h, F, cf, cg, ch, ci, cj, aT, o, aU int32
	var G, ck, cl, H, aj, ak, al, cm, cn, am, co, cp, i, cq, cr, cs int32
	var ct, cu, cv, cw, r, cx, cy, aV, an, cz, ao, I, aW, cA, aX, cB int32
	var J, cC, cD, K, ap, aq, ar, cE, cF, as, cG, cH, j, L, cI, cJ int32
	var cK, cL, cM, aY, d, aZ, a0, cN, a1, a2, cO, a3, cP, cQ, a4, cR int32
	var cS, N, p, cT, cU, a5, a6, cV, cW, cX, cY, cZ, O, c0, c1, P int32
	var at, au, av, c2, c3, aw, c4, c5, k, c6, c7, c8, c9, a7, da, db int32
	var a8, a9, dc, Q, dd, v, de, df, dg, dh, ba, bb, di, bc, bd, dj int32
	var be, dk, dl, bf, dm, bg, bh, dn, bi, bj, ax, do, bk, dp, dq, ay int32
	var bl, dr, bm, bn, ds, dt, bo, du, f, az, dv int32
	var aA, bp, bq, dw, dx, dy, br, dz, bs, dA, dB, dC int64
	bt = m.G0
	e = bt - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if R == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)+104))
	*(*int32)(unsafe.Add(a, uint32(R)+104)) = bv + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+92))
	S = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if S == 0 {
		T = aB
		U = w
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if uint32(bx) <= uint32(bw) {
		aC = w
		goto A
	}
	T = aB
	U = w
i:
	if uint32(T) < uint32(e) {
		goto B
	}
	aC = U
A:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+72)) = uint8(by)
	f = 0
a:
	az = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if az != 0 {
		goto C
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
B:
	x = l0 + 628
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(x+bz<<5))))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bA) <= 31 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = (0-V)&7 + V
	X = W + 32
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bC) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	if W != 0 {
		c = W
		goto k
	}
j:
	m.StepsLeft = b - 1
	bD = Fn2611(m, y, 32)
	a = m.M
	b = m.StepsLeft
	Y = bD
F:
	if Y != 0 {
		c = Y
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+73)) = uint8(bF)
	f = 0
	goto a
z:
	bu = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = bu
	U = s
	goto i
k:
	bG = 1023
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bG)
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bI = bH & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aA<<32 | aA + 4294967296
	t = l0 + 624
	u = l0 + 948
	aD = 268435453
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aE != 0 {
		goto H
	}
	aI = 0
	m.StepsLeft = b - 1
	bK = Fn3324(m, u, e+12, aI)
	a = m.M
	b = m.StepsLeft
	if bK == aI {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aJ = bL
I:
	g = aJ & 255
	switch g - 3 {
	case 0:
		goto J
	default:
	case 6:
		goto K
	case 9:
		goto L
	}
	cw = m.G0
	r = cw - 32
	m.G0 = r
	switch g - 11 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	aV = 28
	an = 255
	if base.B2i32(uint32((g-aV)&an) < uint32(aV))|base.B2i32(uint32((g-73)&an) < 6)|(base.B2i32(g == 17)|base.B2i32(uint32((g-56)&an) < 16)) != 0 {
		goto f
	}
	switch g - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((g-25)&255) < 3 {
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn3366(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cz
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, r+16)
	a = m.M
	b = m.StepsLeft
	d = 0
c:
	m.G0 = r + 32
	if d == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aZ != 0 {
		goto O
	}
	a2 = e + 13
	m.StepsLeft = b - 1
	cO = Fn3324(m, u, a2, 1)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto b
	}
	a3 = a2
P:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cP == 110 {
		goto Q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c9 + a7
	da = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (da - a7) & 3
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	a8 = db - 1023
	if 22 < uint32(a8) {
		goto R
	}
	a9 = int32(1) << (uint(a8) % 32)
	if a9&7907328 != 0 {
		goto S
	}
	if a9&17 == 0 {
		goto T
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dc&2 == 0 {
		v = d
		goto l
	}
	Q = d
g:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dd | 2
	v = Q
l:
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(df))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v + 12
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg + 1
m:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dh == 3 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ba != 0 {
		goto U
	}
	bd = e + 14
	m.StepsLeft = b - 1
	dj = Fn3324(m, u, bd, 1)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto V
	}
	be = bd
W:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if dk == 3 {
		goto X
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bg = 1
	bh = dm + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bh
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dn - bg) & 3
	ay = bh
Y:
	if ay != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	ds = Fn3324(m, u, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto aa
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	bo = dt
ab:
	if bo&255 == 12 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 180, 182, base.I32_wrap_i64(aA), 1040)
	a = m.M
	b = m.StepsLeft
aa:
	f = 0
	goto a
E:
	m.StepsLeft = b - 1
	bB = Fn2612(m, y, 32)
	a = m.M
	b = m.StepsLeft
	Y = bB
	goto F
b:
	f = 0
	goto a
V:
	f = 0
	goto a
L:
	ax = l0 + 756
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do + bk
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dp - bk) & 3
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = dq
	goto Y
ad:
	bj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, bj, 1)
	a = m.M
	b = m.StepsLeft
	f = bj
	goto a
H:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aE - aF
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aG = (bJ + aF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+aG<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aH)
	aJ = aH
	goto I
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(x+bZ<<5))))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if aK != 0 {
		goto ae
	}
	aO = 0
	m.StepsLeft = b - 1
	b1 = Fn3324(m, u, e+11, aO)
	a = m.M
	b = m.StepsLeft
	if b1 == aO {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	aP = b2
af:
	n = aP & 255
	b3 = m.G0
	q = b3 - 32
	m.G0 = q
	switch n - 11 {
	case 0:
		goto ag
	default:
	case 2:
		goto ah
	}
	aQ = 28
	ad = 255
	if base.B2i32(uint32((n-aQ)&ad) < uint32(aQ))|base.B2i32(uint32((n-73)&ad) < 6)|(base.B2i32(n == 17)|base.B2i32(uint32((n-56)&ad) < 16)) != 0 {
		goto h
	}
	switch n - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto h
	default:
	}
	if uint32((n-25)&255) < 3 {
		goto h
	}
	m.StepsLeft = b - 1
	b6 = Fn3366(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b6
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, q+16)
	a = m.M
	b = m.StepsLeft
	o = 0
d:
	m.G0 = q + 32
	if o == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(ck) <= 19 {
		goto ai
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = (0-aj)&7 + aj
	al = ak + 20
	cm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cm) < uint32(al))|base.B2i32(uint32(al) < uint32(aj)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	if ak != 0 {
		i = ak
		goto p
	}
o:
	m.StepsLeft = b - 1
	cn = Fn2611(m, G, 20)
	a = m.M
	b = m.StepsLeft
	am = cn
aj:
	if am != 0 {
		i = am
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+73)) = uint8(cp)
	f = 0
	goto a
J:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bq = *(*int64)(unsafe.Add(a, uint32(x+bM<<5)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(bN) <= 15 {
		goto ak
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 16
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(bP) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	if aa != 0 {
		l = aa
		goto r
	}
q:
	m.StepsLeft = b - 1
	bQ = Fn2611(m, A, 16)
	a = m.M
	b = m.StepsLeft
	ac = bQ
al:
	if ac != 0 {
		l = ac
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+73)) = uint8(bS)
	goto b
r:
	bT = 1024
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = bq
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bV = bU & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(bV)
	dw = int64(uint64(bq) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(dw)
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bW))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 12
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX + 1
	bY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bY | 2
	goto m
ak:
	m.StepsLeft = b - 1
	bO = Fn2612(m, A, 16)
	a = m.M
	b = m.StepsLeft
	ac = bO
	goto al
ae:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK - aL
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = (b0 + aL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t+aM<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aN)
	aP = aN
	goto af
ah:
	m.StepsLeft = b - 1
	b5 = Fn2719(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = b5
	goto d
ag:
	m.StepsLeft = b - 1
	b4 = Fn2718(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = b4
	goto d
h:
	ae = 0
	m.StepsLeft = b - 1
	C = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if C == ae {
		o = ae
		goto d
	}
	aR = l0 + 628
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dy = *(*int64)(unsafe.Add(a, uint32(aR+b7<<5)))
	if C == 536870925 {
		goto am
	}
an:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(b9) <= 23 {
		goto ao
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = (0-af)&7 + af
	ah = ag + 24
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(cb) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ah
	if ag != 0 {
		h = ag
		goto t
	}
s:
	m.StepsLeft = b - 1
	cc = Fn2611(m, D, 24)
	a = m.M
	b = m.StepsLeft
	ai = cc
ap:
	if ai != 0 {
		h = ai
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+73)) = uint8(ce)
	o = ae
	goto d
am:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)+168))
	*(*int32)(unsafe.Add(a, uint32(aS)+168)) = b8 + 1
	goto an
t:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	cf = 1030
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = dy
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ch = cg & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	br = *(*int64)(unsafe.Add(a, uint32(aR+ci<<5)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = br
	m.StepsLeft = b - 1
	cj = Fn2682(m, l0, C, l1, q+8, F)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto aq
	}
	aT = F
ar:
	o = aT
	goto d
ao:
	m.StepsLeft = b - 1
	ca = Fn2612(m, D, 24)
	a = m.M
	b = m.StepsLeft
	ai = ca
	goto ap
aq:
	aT = h
	goto ar
p:
	cq = 1097
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cs = cr & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = base.I64_extend_i32_u(aU)<<32 | dx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ct))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 12
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cv | 2
	goto m
ai:
	m.StepsLeft = b - 1
	cl = Fn2612(m, G, 20)
	a = m.M
	b = m.StepsLeft
	am = cl
	goto aj
N:
	m.StepsLeft = b - 1
	cy = Fn2719(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	d = cy
	goto c
M:
	m.StepsLeft = b - 1
	cx = Fn2718(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	d = cx
	goto c
f:
	ao = 0
	m.StepsLeft = b - 1
	I = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if I == ao {
		d = ao
		goto c
	}
	aW = l0 + 628
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dz = *(*int64)(unsafe.Add(a, uint32(aW+cA<<5)))
	if I == 536870925 {
		goto as
	}
at:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if uint32(cC) <= 23 {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aq = (0-ap)&7 + ap
	ar = aq + 24
	cE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if base.B2i32(uint32(cE) < uint32(ar))|base.B2i32(uint32(ar) < uint32(ap)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ar
	if aq != 0 {
		j = aq
		goto v
	}
u:
	m.StepsLeft = b - 1
	cF = Fn2611(m, J, 24)
	a = m.M
	b = m.StepsLeft
	as = cF
av:
	if as != 0 {
		j = as
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(cG)+73)) = uint8(cH)
	d = ao
	goto c
as:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)+168))
	*(*int32)(unsafe.Add(a, uint32(aX)+168)) = cB + 1
	goto at
v:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	cI = 1030
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = dz
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	cK = cJ & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bs = *(*int64)(unsafe.Add(a, uint32(aW+cL<<5)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bs
	m.StepsLeft = b - 1
	cM = Fn2682(m, l0, I, l1, r+8, L)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto aw
	}
	aY = L
ax:
	d = aY
	goto c
au:
	m.StepsLeft = b - 1
	cD = Fn2612(m, J, 24)
	a = m.M
	b = m.StepsLeft
	as = cD
	goto av
aw:
	aY = j
	goto ax
O:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aZ - a0
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a1 = (cN + a0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a1
	a3 = t + a1<<5
	goto P
Q:
	if l1 == 1 {
		goto ay
	}
az:
	N = 0
	m.StepsLeft = b - 1
	p = Fn2650(m, l0, N, l2, 1, N, N)
	a = m.M
	b = m.StepsLeft
	if p == N {
		goto b
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cT != 1030 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cU&1 != 0 {
		goto e
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if a5 != 1099 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cX != 0 {
		goto e
	}
w:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cZ = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(cZ)
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(c0) <= 23 {
		goto aB
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)+4))
	au = (0-at)&7 + at
	av = au + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(c2) < uint32(av))|base.B2i32(uint32(av) < uint32(at)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = av
	if au != 0 {
		k = au
		goto y
	}
x:
	m.StepsLeft = b - 1
	c3 = Fn2611(m, O, 24)
	a = m.M
	b = m.StepsLeft
	aw = c3
aC:
	if aw != 0 {
		k = aw
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+73)) = uint8(c5)
	f = 0
	goto a
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+88)))
	cS = cR | 8
	*(*uint16)(unsafe.Add(a, uint32(a4)+88)) = uint16(cS)
	goto az
aA:
	if a5 != 1047 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+69)))
	if cV&24 != 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	if cW == 0 {
		goto w
	}
	goto e
y:
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(p)+8)))
	c6 = 1148
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	c8 = c7 & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(c8)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = dA | dB<<32
	Q = k
	goto g
aB:
	m.StepsLeft = b - 1
	c1 = Fn2612(m, O, 24)
	a = m.M
	b = m.StepsLeft
	aw = c1
	goto aC
R:
	Q = d
	goto g
S:
	v = d
	goto l
T:
	Q = d
	goto g
n:
	bi = aD - 1
	if bi != 0 {
		aD = bi
		goto G
	}
	goto ad
U:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ba - bb
	di = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bc = (di + bb) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bc
	be = t + bc<<5
	goto W
X:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dl != 9 {
		goto n
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, bf, 1)
	a = m.M
	b = m.StepsLeft
	f = bf
	goto a
ac:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(x+du<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(dC)
	f = c
	goto a
Z:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - bl
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bm = (dr + bl) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t+bm<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bn)
	bo = bn
	goto ab
C:
	dv = *(*int32)(unsafe.Add(a, uint32(az)+104))
	*(*int32)(unsafe.Add(a, uint32(az)+104)) = dv - 1
	goto D
}
func Fn2877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, bt, d, p, t, u, an, ao, ap, bu, aq, ar, as, bv, bw, l int32
	var v, at, L, bx, au, av, aw, by, ax, bz, ay, w, az, bA, x, bB int32
	var bC, y, N, O, P, bD, bE, Q, bF, bG, bH, aA, R, S, aB, aC int32
	var bI, z, bJ, aD, aE, aF, q, aG, bK, aH, bL, T, A, bM, bN, B int32
	var U, V, W, bO, bP, X, bQ, bR, Y, bS, Z, bT, h, aI, j, aJ int32
	var bU, bV, aK, aL, bW, aM, aN, aO, bX, aP, bY, aQ, aR, bZ, aS, aT int32
	var aU, b0, b1, n, aV, aW, aX, aY, b2, aZ, b3, b4, a0, a1, c, aa int32
	var a2, a3, a4, b5, a5, i, b6, o, a6, a7, a8, C, D, b7, b8, E int32
	var ab, a9, ba, b9, ca, cb, ac, cc, r, bb, bc, cd, ce, bd, be, s int32
	var ad, cf, bf, cg, ch, ci, cj, ck, k, cl, bg, cm, F, cn, co, G int32
	var ae, af, ag, cp, cq, ah, cr, cs, f, H, ct, cu, cv, cw, cx, bh int32
	var I, cy, cz, J, ai, aj, ak, cA, cB, al, cC, cD, g, cE, cF, cG int32
	var cH, cI, bi, bj, cJ, bk, bl, bm, cK, cL, bn, bo, bp, cM, K, cN int32
	var bq, e int32
	var cO, cP, br, cQ, bs, cR int64
	am = 0
	bt = m.G0
	d = bt - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = am
	p = l0 + 624
	t = l0 + 628
	u = l0 + 948
	an = am
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ao != 0 {
		goto w
	}
	as = 0
	m.StepsLeft = b - 1
	bv = Fn3351(m, u, d+46, as)
	a = m.M
	b = m.StepsLeft
	if bv == as {
		e = an
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	l = bw
x:
	v = l & 255
	if v == 14 {
		e = 1
		goto b
	}
	at = 28
	L = 255
	if base.B2i32(uint32((l-at)&L) < uint32(at))|base.B2i32(uint32((l-73)&L) < 6)|(base.B2i32(v == 17)|base.B2i32(uint32((l-56)&L) < 16)) != 0 {
		goto j
	}
	switch v - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto j
	default:
	}
	if 2 < uint32((l-25)&255) {
		goto y
	}
j:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	au = bx << 5
	av = p + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32((aw-17)&255) <= 1 {
		goto z
	}
	ax = (aw - 25) & 255
	if uint32(ax) <= 81 {
		goto A
	}
	ay = 0
B:
	w = ay
C:
	cO = *(*int64)(unsafe.Add(a, uint32(au+t)))
	if w == 536870925 {
		goto D
	}
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bB) <= 23 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = (0-N)&7 + N
	P = O + 24
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bD) < uint32(P))|base.B2i32(uint32(P) < uint32(N)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	if O != 0 {
		Z = O
		goto l
	}
k:
	m.StepsLeft = b - 1
	bE = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	Q = bE
G:
	if Q != 0 {
		Z = Q
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+73)) = uint8(bG)
	e = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
f:
	bq = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, bq, 1)
	a = m.M
	b = m.StepsLeft
	e = bq
	goto b
H:
	e = 0
	goto b
I:
	cM = m.G0
	K = cM - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(K))) = S
	m.StepsLeft = b - 1
	cN = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bp = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 257, bp, 1)
	a = m.M
	b = m.StepsLeft
	e = bp
	goto b
K:
	if bo == 14 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 275, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = i
	goto b
w:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao - ap
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bu + ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+aq<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+46)) = uint8(ar)
	l = ar
	goto x
m:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = br
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bV = bU & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bV)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aK != 0 {
		goto M
	}
	aN = d + 47
	aO = 0
	m.StepsLeft = b - 1
	bX = Fn3351(m, u, aN, aO)
	a = m.M
	b = m.StepsLeft
	if bX == aO {
		goto H
	}
	aP = aN
N:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bY == 56 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b2 + aZ
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b3 - aZ) & 3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	if b4 == 20 {
		goto P
	}
	if j <= 537002839 {
		goto Q
	}
	switch j - 537003151 {
	case 0:
		goto R
	case 1, 2, 3, 4, 5, 6, 7:
		goto d
	case 8:
		goto S
	default:
	}
	if j == 537002840 {
		goto T
	}
	if j != 537003535 {
		goto d
	}
	c = 25398120
a:
	if c == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a2 = 28
	if uint32(a2) <= uint32((aa-a2)&255) {
		goto U
	}
V:
	a4 = (aa - 25) & 255
	if uint32(a4) <= 81 {
		goto W
	}
	a5 = 0
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	m.StepsLeft = b - 1
	Fn11114(m, l0, 143, d+16, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
l:
	bT = 1030
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bT)
	h = Z
	aI = w
	br = cO
	j = w
	goto m
y:
	if v != 20 {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = bH << 5
	R = *(*int32)(unsafe.Add(a, uint32(l0+640+aA)))
	if R&-268435456 != 268435456 {
		goto g
	}
	S = R & 268435455
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+276))
	if uint32(aC) <= uint32(S) {
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+272))
	z = *(*int32)(unsafe.Add(a, uint32(bI+S<<2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bJ&1 == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aD == 0 {
		goto g
	}
	aE = 12
	aF = z + aD<<1 + aE
	q = z + aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = q + 2
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	aH = bK & 64512
	if aH != 55296 {
		goto Z
	}
	if aF == aG {
		goto f
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if bL&64512 != 56320 {
		goto f
	}
	T = q + 4
aa:
	if uint32(T) < uint32(aF) {
		q = T
		goto Y
	}
g:
	cP = *(*int64)(unsafe.Add(a, uint32(aA+t)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(bM) <= 23 {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	V = (0-U)&7 + U
	W = V + 24
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(bO) < uint32(W))|base.B2i32(uint32(W) < uint32(U)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	if V != 0 {
		Y = V
		goto o
	}
n:
	m.StepsLeft = b - 1
	bP = Fn2611(m, A, 24)
	a = m.M
	b = m.StepsLeft
	X = bP
ac:
	if X != 0 {
		Y = X
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+73)) = uint8(bR)
	e = 0
	goto b
z:
	by = *(*int32)(unsafe.Add(a, uint32(av)+16))
	w = by
	goto C
A:
	bz = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[162])))
	ay = bz
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(az)+168))
	*(*int32)(unsafe.Add(a, uint32(az)+168)) = bA + 1
	goto E
F:
	m.StepsLeft = b - 1
	bC = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	Q = bC
	goto G
Z:
	if aH != 56320 {
		T = aG
		goto aa
	}
	goto f
o:
	bS = 1036
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bS)
	h = Y
	aI = R
	br = cP
	j = 0
	goto m
ab:
	m.StepsLeft = b - 1
	bN = Fn2612(m, A, 24)
	a = m.M
	b = m.StepsLeft
	X = bN
	goto ac
M:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK - aL
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = (bW + aL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aM
	aP = p + aM<<5
	goto N
c:
	i = 0
	b6 = m.G0
	o = b6 - 32
	m.G0 = o
	a6 = l0 + 624
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a8 = a7 << 5
	C = a6 + a8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((D-17)&255) <= 1 {
		goto ad
	}
	m.StepsLeft = b - 1
	ce = Fn3364(m, D&255)
	a = m.M
	b = m.StepsLeft
	bd = D
	be = a8
	s = ce
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+be+628)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	if cg&1 == 0 {
		goto af
	}
ag:
	if s == 536871040 {
		goto ah
	}
	if s != 536870925 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 8432773
	m.StepsLeft = b - 1
	ci = Fn2688(m, l0, ad, 171, o)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto h
	}
	k = 536870925
i:
	m.G0 = o + 32
	if k == 0 {
		e = i
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cQ = *(*int64)(unsafe.Add(a, uint32(t+cl<<5)))
	if k == 536870925 {
		goto ai
	}
aj:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cn) <= 23 {
		goto ak
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+4))
	af = (0-ae)&7 + ae
	ag = af + 24
	cp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cp) < uint32(ag))|base.B2i32(uint32(ag) < uint32(ae)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ag
	if af != 0 {
		f = af
		goto r
	}
q:
	m.StepsLeft = b - 1
	cq = Fn2611(m, F, 24)
	a = m.M
	b = m.StepsLeft
	ah = cq
al:
	if ah != 0 {
		f = ah
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+73)) = uint8(cs)
	e = i
	goto b
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aQ != 0 {
		goto am
	}
	aU = 0
	m.StepsLeft = b - 1
	b0 = Fn3351(m, u, d+47, aU)
	a = m.M
	b = m.StepsLeft
	if b0 == aU {
		goto an
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	n = b1
ao:
	aV = 28
	aW = 255
	if base.B2i32(uint32((n-aV)&aW) < uint32(aV))|base.B2i32(uint32((n-73)&aW) < 6) != 0 {
		goto c
	}
	aX = 255
	aY = n & aX
	if base.B2i32(aY == 17)|base.B2i32(uint32((n-56)&aX) < 16) != 0 {
		goto c
	}
	switch aY - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto c
	default:
	}
	if uint32((n-25)&255) < 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
an:
	e = 0
	goto b
am:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aQ - aR
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aS = (bZ + aR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+aS<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aT)
	n = aT
	goto ao
P:
	a0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 144, a0, 1)
	a = m.M
	b = m.StepsLeft
	e = a0
	goto b
ap:
	c = 25398056
	goto a
s:
	c = a1
	goto a
d:
	a1 = 0
	goto s
aq:
	if j == 537002652 {
		goto ap
	}
	goto d
ar:
	c = 25398160
	goto a
as:
	c = 25398152
	goto a
at:
	c = 25398144
	goto a
au:
	c = 25398136
	goto a
av:
	c = 25398128
	goto a
aw:
	c = 25398112
	goto a
ax:
	c = 25398104
	goto a
ay:
	c = 25398096
	goto a
az:
	c = 25398088
	goto a
aA:
	c = 25398080
	goto a
aB:
	c = 25398072
	goto a
aC:
	c = 25398064
	goto a
aD:
	c = 25398048
	goto a
aE:
	c = 25398040
	goto a
aF:
	c = 25398032
	goto a
aG:
	c = 25398024
	goto a
aH:
	c = 25398016
	goto a
aI:
	c = 25398008
	goto a
aJ:
	c = 25398000
	goto a
aK:
	c = 25397992
	goto a
aL:
	c = 25397984
	goto a
aM:
	c = 25397976
	goto a
aN:
	c = 25397968
	goto a
aO:
	c = 25397960
	goto a
aP:
	c = 25397952
	goto a
aQ:
	c = 25397944
	goto a
aR:
	c = 25397936
	goto a
aS:
	c = 25397928
	goto a
aT:
	c = 25397920
	goto a
aU:
	c = 25397912
	goto a
aV:
	c = 25397904
	goto a
aW:
	c = 25397896
	goto a
aX:
	c = 25397888
	goto a
aY:
	c = 25397880
	goto a
aZ:
	c = 25397872
	goto a
a0:
	c = 25397864
	goto a
a1:
	c = 25397856
	goto a
S:
	c = 25397848
	goto a
R:
	c = 25397840
	goto a
a2:
	c = 25397832
	goto a
a3:
	c = 25397824
	goto a
a4:
	c = 25397816
	goto a
a5:
	c = 25397808
	goto a
T:
	c = 25397800
	goto a
a6:
	c = 25397792
	goto a
a7:
	c = 25397784
	goto a
a8:
	c = 25397776
	goto a
a9:
	c = 25397768
	goto a
ba:
	c = 25397760
	goto a
bb:
	c = 25397752
	goto a
bc:
	c = 25397744
	goto a
bd:
	c = 25397736
	goto a
be:
	c = 25397728
	goto a
bf:
	c = 25397720
	goto a
Q:
	switch j - 536870934 {
	case 0:
		goto aC
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto d
	case 4:
		goto aB
	case 7:
		goto bd
	case 18:
		goto bc
	case 20:
		goto bb
	case 23:
		goto aM
	case 34:
		goto ba
	case 38:
		goto a9
	case 53:
		goto a8
	case 57:
		goto a7
	case 58:
		goto aA
	case 61:
		goto a6
	case 89:
		goto a5
	case 98:
		goto aJ
	case 111:
		goto aN
	case 112:
		goto aL
	case 114:
		a1 = 25397712
		goto s
	case 118:
		goto a4
	case 128:
		goto a3
	case 136:
		goto az
	case 142:
		goto ay
	case 185:
		goto aI
	case 186:
		goto aO
	case 197:
		goto a1
	case 199:
		goto aH
	case 230:
		goto ax
	case 252:
		goto aw
	case 288:
		goto a0
	case 303:
		goto be
	case 332:
		goto aG
	case 344:
		goto aF
	case 346:
		goto aE
	case 350:
		goto aD
	case 374:
		goto aZ
	case 387:
		goto av
	case 401:
		goto at
	case 408:
		goto au
	case 415:
		goto aK
	case 417:
		goto aY
	case 418:
		goto as
	case 422:
		goto aX
	case 423:
		goto aW
	case 447:
		goto bf
	case 448:
		goto aV
	case 451:
		goto aU
	case 470:
		goto aT
	case 475:
		goto aS
	case 477:
		goto aR
	case 489:
		goto aQ
	case 491:
		goto aP
	case 502:
		goto ar
	case 508:
		goto a2
	default:
		goto aq
	}
U:
	a3 = aa - 93
	if base.B2i32(13 < uint32(a3))|base.B2i32(int32(1)<<(uint(a3)%32)&12295 == 0) != 0 {
		goto c
	}
	goto V
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[163])))
	a5 = b5
	goto X
bg:
	m.StepsLeft = b - 1
	Fn10874(m, ab, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if E&-268435456 == 268435456 {
		goto bh
	}
	ac = E & -268238848
	if ac != 537001984 {
		goto bi
	}
	r = 2
e:
	if r != b8-b7 {
		goto bj
	}
	bb = D
bk:
	bc = a7 << 5
	cd = *(*int32)(unsafe.Add(a, uint32(a6+bc)+16))
	bd = bb
	be = bc
	s = cd
	goto ae
bh:
	ab = E & 268435455
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+276))
	if uint32(ba) <= uint32(ab) {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)+272))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+ab<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	r = cb
	goto e
bl:
	r = 3
	goto e
bi:
	if ac == 536936448 {
		r = 1
		goto e
	}
	if ac != 536870912 {
		goto bl
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E&65535*12)+uint32(_consts[164])))
	r = cc
	goto e
bj:
	bb = 126
	goto bk
h:
	k = 0
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8482065
	m.StepsLeft = b - 1
	ck = Fn2688(m, l0, ad, 171, o+16)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		k = 536871040
		goto i
	}
	goto h
p:
	m.StepsLeft = b - 1
	cj = Fn2679(m, l0, s, ad, i, bd&255)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto h
	}
	k = s
	goto i
af:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+33)))
	if ch&64 == 0 {
		goto p
	}
	goto ag
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(bg)+168))
	*(*int32)(unsafe.Add(a, uint32(bg)+168)) = cm + 1
	goto aj
r:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	ct = 1030
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cQ
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cv = cu & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bs = *(*int64)(unsafe.Add(a, uint32(t+cw<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bs
	m.StepsLeft = b - 1
	cx = Fn2867(m, l0, k, 9, d+8, H)
	a = m.M
	b = m.StepsLeft
	if cx == H {
		e = i
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(cy) <= 23 {
		goto bm
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aj = (0-ai)&7 + ai
	ak = aj + 24
	cA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(cA) < uint32(ak))|base.B2i32(uint32(ak) < uint32(ai)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ak
	if aj != 0 {
		g = aj
		goto u
	}
t:
	m.StepsLeft = b - 1
	cB = Fn2611(m, I, 24)
	a = m.M
	b = m.StepsLeft
	al = cB
bn:
	if al != 0 {
		g = al
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(cC)+73)) = uint8(cD)
	e = i
	goto b
ak:
	m.StepsLeft = b - 1
	co = Fn2612(m, F, 24)
	a = m.M
	b = m.StepsLeft
	ah = co
	goto al
u:
	cE = 1081
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cG = cF & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = base.I64_extend_i32_u(bh)<<32 | cR
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bh
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(cH))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 12
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = cI + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bi != 0 {
		goto bo
	}
	bm = 0
	m.StepsLeft = b - 1
	cK = Fn3351(m, u, d+47, bm)
	a = m.M
	b = m.StepsLeft
	if cK == bm {
		e = i
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	bn = cL
bp:
	bo = bn & 255
	if bo == 3 {
		an = i
		goto v
	}
	goto K
bm:
	m.StepsLeft = b - 1
	cz = Fn2612(m, I, 24)
	a = m.M
	b = m.StepsLeft
	al = cz
	goto bn
bo:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bi - bj
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bk = (cJ + bj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p+bk<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bl)
	bn = bl
	goto bp
L:
	e = 1
	goto b
}
func Fn3183(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, b, P, U, aE, z, V, t, aF, e, aG, A, W, aH, aI int32
	var X, aJ, v, aK, Y, aL, aM, k, l, aN, B, Z, aO, aP, aa, aQ int32
	var w, ab, ac, C, ad, ae, aR, aS, aT, aU, aV, aW, Q, af, aX, aY int32
	var aZ, a0, D, ag, a1, a2, n, R, ah, ai, aj, f, a3, E, ak, a4 int32
	var a5, al, a6, x, am, a7, an, a8, a9, o, g, ba, F, ao, bb, bc int32
	var ap, bd, G, aq, be, ar, bf, bg, p, y, as, at, au, H, q, av int32
	var I, h, bh, J, aw, bi, bj, ax, bk, K, bl, ay, bm, bn, r, az int32
	var bo, S, bp, T, aA, bq, br, bs, i, bt, L, aB, bu, bv, aC, bw int32
	var N, bx, aD, by, bz, s, u, bA, bB, O, bC int32
	j = l1
	d = m.G0
	b = d + -64
	m.G0 = b
	if j&-268435456 == 268435456 {
		goto m
	}
	R = j & -268238848
	if R != 537001984 {
		goto n
	}
	y = int32(uint32(j) >> 6)
	as = y & 255
	if uint32(as) <= 9 {
		goto o
	}
	if uint32(as) <= 35 {
		H = y + 87
		goto h
	}
	at = y & 255
	if uint32(at) <= 61 {
		H = y + 29
		goto h
	}
	if at == 62 {
		goto p
	}
	au = 95
q:
	H = au
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(H)
	q = j & 63
	if uint32(q) <= 9 {
		goto r
	}
	if uint32(q) <= 35 {
		I = q + 87
		goto i
	}
	if uint32(q) <= 61 {
		I = q + 29
		goto i
	}
	if q == 62 {
		goto s
	}
	av = 95
t:
	I = av
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	h = 0
	bh = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	m.StepsLeft = c - 1
	J = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if J == h {
		goto u
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(J)+63)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	m.StepsLeft = c - 1
	Fn5440(m, d+-20, d+-55, 2)
	a = m.M
	c = m.StepsLeft
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bl == 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = bn
a:
	u = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25455760
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return u
w:
	bB = m.G0
	O = bB - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	m.StepsLeft = c - 1
	bC = Fn10873(m, 8584077, O)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
m:
	P = j & 268435455
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(U) <= uint32(P) {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(aE+P<<2)))
	V = z + 12
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aF&1 == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	aN = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	m.StepsLeft = c - 1
	B = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == l {
		goto y
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(B)+63)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -55
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	if t == w {
		goto j
	}
	ab = 0
	if t != 1 {
		goto z
	}
	af = ab
A:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(V+af<<1))))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, d+-20, aX)
	a = m.M
	c = m.StepsLeft
B:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a0 != 1 {
		goto j
	}
	D = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag == D {
		n = D
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a1&1 == 0 {
		n = D
		goto b
	}
	m.StepsLeft = c - 1
	Fn6684(m, ag)
	a = m.M
	c = m.StepsLeft
	n = D
b:
	u = n
	goto g
x:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	aG = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	m.StepsLeft = c - 1
	A = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == e {
		goto C
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(A)+63)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -55
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	if t == v {
		goto k
	}
	m.StepsLeft = c - 1
	Fn5440(m, d+-20, V, t)
	a = m.M
	c = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aK != 1 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Y == 0 {
		k = e
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aL&1 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn6684(m, Y)
	a = m.M
	c = m.StepsLeft
	k = e
c:
	u = k
	goto g
C:
	W = d + -52
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if aH == 0 {
		goto D
	}
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X == 0 {
		k = e
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aJ&1 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn6684(m, X)
	a = m.M
	c = m.StepsLeft
	k = e
	goto c
D:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(aI)
	goto E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = aM
	goto c
y:
	Z = d + -52
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if aO == 0 {
		goto F
	}
G:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		n = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aQ&1 == 0 {
		n = l
		goto b
	}
	m.StepsLeft = c - 1
	Fn6684(m, aa)
	a = m.M
	c = m.StepsLeft
	n = l
	goto b
F:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+4)) = uint8(aP)
	goto G
j:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = a2
	goto b
z:
	ac = ab
	C = z + 14
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = d + -20
	ae = 2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(C-ae))))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = c - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, ad, aR)
	a = m.M
	c = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	m.StepsLeft = c - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, ad, aU)
	a = m.M
	c = m.StepsLeft
	Q = ac + ae
	if t&-2 != Q {
		ac = Q
		C = C + 4
		goto H
	}
	if t&1 == 0 {
		goto B
	}
	af = Q
	goto A
I:
	az = j & 255
	bo = base.I32_div_u_s(az, int32(100))
	S = 48
	bp = bo | S
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bp)
	T = 10
	aA = base.I32_div_u_s(az, T)
	bq = base.I32_rem_u_s(aA, T)
	br = bq | S
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(br)
	bs = j - aA*T | S
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bs)
	i = 0
	bt = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	m.StepsLeft = c - 1
	L = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if L == i {
		goto J
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(L)+63)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	m.StepsLeft = c - 1
	Fn5440(m, d+-20, d+-55, 3)
	a = m.M
	c = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bx == 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = bz
d:
	u = s
	goto g
n:
	if R != 536936448 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(j)
	g = 0
	ba = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	m.StepsLeft = c - 1
	F = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F == g {
		goto M
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(F)+63)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -55
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	aq = 1
	m.StepsLeft = c - 1
	Fn5440(m, d+-20, d+-1, aq)
	a = m.M
	c = m.StepsLeft
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if be == aq {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = bg
e:
	u = p
	goto g
L:
	if R != 536870912 {
		goto I
	}
	ah = j & 65535 * 12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[164])))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	f = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	m.StepsLeft = c - 1
	E = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if E == f {
		goto O
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(E)+63)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + -55
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -52
	if ai == x {
		goto l
	}
	if aj != 0 {
		goto P
	}
	am = 1
Q:
	m.StepsLeft = c - 1
	Fn5440(m, d+-20, am, ai)
	a = m.M
	c = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a7 != 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an == 0 {
		o = f
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a8&1 == 0 {
		o = f
		goto f
	}
	m.StepsLeft = c - 1
	Fn6684(m, an)
	a = m.M
	c = m.StepsLeft
	o = f
f:
	u = o
	goto g
O:
	ak = d + -52
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if a4 == 0 {
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al == 0 {
		o = f
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a6&1 == 0 {
		o = f
		goto f
	}
	m.StepsLeft = c - 1
	Fn6684(m, al)
	a = m.M
	c = m.StepsLeft
	o = f
	goto f
R:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+4)) = uint8(a5)
	goto S
l:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = a9
	goto f
P:
	am = aj
	goto Q
M:
	ao = d + -52
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if bb == 0 {
		goto T
	}
U:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == 0 {
		p = g
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bd&1 == 0 {
		p = g
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, ap)
	a = m.M
	c = m.StepsLeft
	p = g
	goto e
T:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(bc)
	goto U
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		p = g
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bf&1 == 0 {
		p = g
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, ar)
	a = m.M
	c = m.StepsLeft
	p = g
	goto e
o:
	H = y | 48
	goto h
p:
	au = 36
	goto q
r:
	I = q | 48
	goto i
s:
	av = 36
	goto t
u:
	aw = d + -52
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if bi == 0 {
		goto V
	}
W:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax == 0 {
		r = h
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bk&1 == 0 {
		r = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn6684(m, ax)
	a = m.M
	c = m.StepsLeft
	r = h
	goto a
V:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+4)) = uint8(bj)
	goto W
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ay == 0 {
		r = h
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bm&1 == 0 {
		r = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn6684(m, ay)
	a = m.M
	c = m.StepsLeft
	r = h
	goto a
J:
	aB = d + -52
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if bu == 0 {
		goto X
	}
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		s = i
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bw&1 == 0 {
		s = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn6684(m, aC)
	a = m.M
	c = m.StepsLeft
	s = i
	goto d
X:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(bv)
	goto Y
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == 0 {
		s = i
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if by&1 == 0 {
		s = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn6684(m, aD)
	a = m.M
	c = m.StepsLeft
	s = i
	goto d
}
func Fn3370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cM, a6, cN, d, o, cO, cP, cQ, aE, a7, cR, cS, cT, cU, cV int32
	var a8, cW, cX, cY, aF, cZ, c0, aG, a9, i, c1, aH, c2, c3, ba, R int32
	var c4, c5, c6, c7, c8, c9, bb, bc, da, db, I, dc, bd, dd, de, df int32
	var dg, dh, di, S, t, aI, be, dj, dk, dl, dm, dn, bf, do, dp, dq int32
	var aJ, dr, f, bg, ds, J, dt, du, bh, T, dv, dw, dx, dy, dz, dA int32
	var dB, dC, aK, U, dD, V, bi, bj, dE, W, bk, bl, aL, X, bm, bn int32
	var dF, bo, dG, bp, dH, dI, Y, dJ, dK, dL, dM, Z, u, aM, bq, dN int32
	var dO, dP, dQ, dR, br, dS, dT, dU, aN, dV, x, dW, y, aO, dX, c int32
	var dY, aP, aQ, bs, dZ, d0, bt, d1, d2, d3, d4, bu, aR, d5, v, bv int32
	var d6, bw, bx, aa, aS, j, d7, by, ab, d8, d9, ea, eb, ec, ed, p int32
	var z, ac, bz, bA, ee, ef, eg, eh, ei, ej, bB, ek, el, bC, em, en int32
	var bD, eo, aT, bE, ep, eq, ad, er, es, et, bF, aU, eu, ev, ew, ex int32
	var ey, ez, eA, aV, K, eB, bG, aW, eC, bH, eD, eE, bI, eF, eG, bJ int32
	var g, eH, bK, ae, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, q, A, af int32
	var bL, bM, eR, eS, eT, eU, eV, eW, bN, eX, eY, bO, eZ, e0, bP, e1 int32
	var ag, e2, e3, e4, aX, ah, e5, G, e, bQ, e6, e7, e8, e9, bR, ai int32
	var fa, fb, fc, fd, fe, ff, fg, aj, bS, H, bT, fh, fi, bU, ak, fj int32
	var fk, fl, fm, fn, fo, bV, al, fp, fq, fr, fs, ft, bW, fu, bX, w int32
	var aY, bY, fv, fw, fx, fy, fz, bZ, fA, fB, fC, aZ, fD, fE, fF, b0 int32
	var am, fG, fH, fI, fJ, fK, fL, L, k, B, an, b1, b2, fM, fN, fO int32
	var fP, fQ, fR, b3, fS, fT, b4, fU, fV, N, b5, b6, fW, ao, b7, b8 int32
	var a0, ap, b9, ca, a1, l, aq, C, ar, cb, cc, fX, fY, fZ, f0, f1 int32
	var f2, cd, f3, f4, ce, f5, f6, O, cf, cg, f7, as, ch, ci, a2, at int32
	var cj, ck, a3, cl, f8, r, f9, cm, au, ga, gb, gc, gd, ge, av, aw int32
	var s, P, n, D, ax, cn, co, gf, gg, gh, gi, gj, gk, cp, gl, gm int32
	var cq, gn, gp, Q, cr, cs, gq, ay, ct, cu, a4, az, cv, cw, a5, cx int32
	var cy, aA, cz, cA, gr, E, cB, gs, gt, gu, cC, gv, aB, gw, gx, cD int32
	var cE, cF, aC, cG, cH, gy, F, cI, gz, gA, gB, cJ, gC, aD, cK, gD int32
	var cL int64
	h = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 1
	if uint32(a6) < uint32(cM-a6) {
		s = l0
		goto o
	}
	cN = m.G0
	d = cN - 48
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cO&-3 != 0 {
		aG = o
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+4)))
	if cQ&64 != 0 {
		aG = o
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a7 = aE + 1
	if a7 < 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aE == cT {
		goto D
	}
	a8 = a7
E:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a8
	cW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cX = 164
	*(*uint8)(unsafe.Add(a, uint32(cW+aE))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(o)+184))
	aF = cY - 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = aF
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(cZ) < uint32(aF) {
		goto F
	}
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = c0
p:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	i = d + 8
	c1 = m.G0
	aH = c1 - 16
	m.G0 = aH
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c2 != 0 {
		goto q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if c3 == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ba != 0 {
		goto H
	}
I:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(c9)
q:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	da = Fn2990(m, bc, 154, d+12)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		S = bb
		goto d
	}
	m.StepsLeft = b - 1
	db = Fn2991(m, bc, aH+12)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		S = bb
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+184))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dc
	bd = 1
	dd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dd != 0 {
		S = bd
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if de != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I + 424
	df = *(*int32)(unsafe.Add(a, uint32(I)+424))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(I)+424)) = d + 28
	dg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+80))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dh
	S = bd
d:
	m.G0 = aH + 16
	if S == 0 {
		r = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	be = aI + 1
	if be < 0 {
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aI == dl {
		goto L
	}
	bf = be
M:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bf
	do = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dp = 168
	*(*uint8)(unsafe.Add(a, uint32(do+aI))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(t)+184))
	aJ = dq - 2
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = aJ
	dr = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(dr) < uint32(aJ) {
		goto N
	}
O:
	f = d + 8
	bg = 0
	ds = m.G0
	J = ds - 16
	m.G0 = J
	dt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dt != 0 {
		goto r
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if du == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bh != 0 {
		goto P
	}
Q:
	dy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(dA)
r:
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	dC = Fn2990(m, dB, 153, d+16)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		Z = bg
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != -1 {
		goto R
	}
	bo = aK
S:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	dG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bo)+184)) = dG
	bp = 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dH != 0 {
		Z = bp
		goto e
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if dI != 0 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y + 424
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+424))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dJ
	*(*int32)(unsafe.Add(a, uint32(Y)+424)) = d + 28
	dK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+80))
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dL
	Z = bp
e:
	m.G0 = J + 16
	if Z == 0 {
		r = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bq = aM + 1
	if bq < 0 {
		goto U
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aM == dP {
		goto V
	}
	br = bq
W:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = br
	dS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dT = 226
	*(*uint8)(unsafe.Add(a, uint32(dS+aM))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(u)+184))
	aN = dU - 1
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = aN
	dV = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(dV) < uint32(aN) {
		goto X
	}
Y:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if dW == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 0
	dX = m.G0
	c = dX - 912
	m.G0 = c
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+908)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(c)+900)) = -9223372034707292161
	*(*int64)(unsafe.Add(a, uint32(c)+892)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+888)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(c)+364)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = y
	aP = aO
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if uint32(aQ) <= uint32(aP) {
		goto aa
	}
	bs = aP + 1
	m.StepsLeft = b - 1
	dZ = Fn3254(m, c+360, bs)
	a = m.M
	b = m.StepsLeft
	if dZ != 0 {
		aP = bs
		goto Z
	}
	bW = h
ab:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+888)))
	if fu == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if bX == c+376 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = c + 912
	if bW != 0 {
		goto f
	}
	r = h
a:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if f9 == 0 {
		av = l0
		aw = r
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cm != 0 {
		goto ac
	}
ad:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	av = l0
	aw = r
g:
	m.G0 = d + 48
	if aw != 0 {
		s = av
		goto o
	}
	m.StepsLeft = b
	return 0
o:
	P = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if P == -1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == -1 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+176))
	if ax != -1 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = D
	co = D + 5
	if co < 0 {
		goto ah
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n)+300))
	gi = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(gi-D) <= 4 {
		goto ai
	}
	cp = co
aj:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cp
	gl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gm = 151
	*(*uint8)(unsafe.Add(a, uint32(gl+D))) = uint8(gm)
	cq = *(*int32)(unsafe.Add(a, uint32(n)+184))
	gn = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(gn) < uint32(cq) {
		goto ak
	}
al:
	gp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(gp+D)+1)) = gh
	Q = D
am:
	cr = Q - P
	cs = 0
	if base.B2i32(cr < Q)^base.B2i32(cs < P) == cs {
		goto an
	}
h:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR)+74)) = uint8(cS)
	av = l0
	aw = h
	goto g
D:
	m.StepsLeft = b - 1
	cU = Fn11124(m, o+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		av = l0
		aw = h
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = cV + 1
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = aF
	goto G
H:
	R = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+140))
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(c4+c5<<2))) = ba
	c6 = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj)+74)) = uint8(dk)
	r = h
	goto a
L:
	m.StepsLeft = b - 1
	dm = Fn11124(m, t+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		r = h
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bf = dn + 1
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = aJ
	goto O
P:
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(dv+dw<<2))) = bh
	dx = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = dx + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto Q
T:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = -1
	m.StepsLeft = b - 1
	dD = Fn2991(m, aK, J+12)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		Z = bg
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bi = V - U
	bj = 0
	if base.B2i32(bi < V)^base.B2i32(bj < U) == bj {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dF
	goto S
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	W = U
	bk = bi
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = W + (dE + 1)
	aL = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	if aL == 0 {
		goto ar
	}
	X = W + aL
	if base.B2i32(aL < 0) != base.B2i32(X < W) {
		goto ao
	}
	bm = V - X
	bn = 0
	if base.B2i32(bm < V)^base.B2i32(bn < X) == bn {
		W = X
		bk = bm
		goto as
	}
	goto aq
U:
	dN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(dN)+74)) = uint8(dO)
	r = h
	goto a
V:
	m.StepsLeft = b - 1
	dQ = Fn11124(m, u+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		r = h
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)+20))
	br = dR + 1
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = aN
	goto Y
f:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fE != 0 {
		goto v
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if fF == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b0 != 0 {
		goto at
	}
au:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(fL)
v:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != -1 {
		goto av
	}
aw:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aq == -1 {
		goto ax
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+176))
	if ar != -1 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = C
	cc = C + 5
	if cc < 0 {
		goto aA
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+300))
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(f0-C) <= 4 {
		goto aB
	}
	cd = cc
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cd
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f4 = 151
	*(*uint8)(unsafe.Add(a, uint32(f3+C))) = uint8(f4)
	ce = *(*int32)(unsafe.Add(a, uint32(l)+184))
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(f5) < uint32(ce) {
		goto aD
	}
aE:
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(f6+C)+1)) = fZ
	O = C
aF:
	cf = O - aq
	cg = 0
	if base.B2i32(cf < O)^base.B2i32(cg < aq) == cg {
		goto aG
	}
i:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bY = aY + 1
	if bY < 0 {
		goto aH
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aY == fx {
		goto aI
	}
	bZ = bY
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bZ
	fA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fB = 226
	*(*uint8)(unsafe.Add(a, uint32(fA+aY))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(w)+184))
	aZ = fC - 1
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = aZ
	fD = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(aZ) <= uint32(fD) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = aZ
	goto f
aa:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+888)))
	if d0 != 0 {
		goto aK
	}
aL:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+908)))
	if d2 == 1 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8620372
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if bt != c+376 {
		goto aO
	}
aP:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+888)) = uint8(d1)
	goto aL
aO:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto aP
w:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cL
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cL
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+180)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = c + 228
	bv = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if 65537 <= uint32(bv) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bv
	m.StepsLeft = b - 1
	d6 = Fn3257(m, c+36, c+360)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		G = h
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if bw != 0 {
		goto aR
	}
aS:
	g = c + 36
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
	if eH != 0 {
		goto aT
	}
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+320))
	switch eO - 4 {
	case 0, 3:
		goto aV
	default:
	}
aW:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	af = *(*int32)(unsafe.Add(a, uint32(q)+176))
	if af != -1 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = A
	bM = A + 5
	if bM < 0 {
		goto aZ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(q)+300))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(eU-A) <= 4 {
		goto a0
	}
	bN = bM
a1:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bN
	eX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eY = 151
	*(*uint8)(unsafe.Add(a, uint32(eX+A))) = uint8(eY)
	bO = *(*int32)(unsafe.Add(a, uint32(q)+184))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(eZ) < uint32(bO) {
		goto a2
	}
a3:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(e0+A)+1)) = eT
	bP = A
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bP
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
	if e1 != 0 {
		goto a5
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = ag + 424
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = e2
	*(*int32)(unsafe.Add(a, uint32(ag)+424)) = c + 160
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+80))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = e4
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 9
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aX)
	ah = aX
j:
	if ah == 0 {
		G = h
		goto b
	}
	m.StepsLeft = b - 1
	e5 = Fn3260(m, g)
	a = m.M
	b = m.StepsLeft
	G = e5
b:
	e = c + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if bQ != c+228 {
		goto a6
	}
a7:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+172)))
	if e6 != 0 {
		goto a8
	}
a9:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if e9 != 0 {
		goto ba
	}
bb:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(e)+120)))
	if ff != 0 {
		goto bc
	}
bd:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if fo != 0 {
		goto be
	}
bf:
	bW = G
	goto ab
aM:
	if aQ == 0 {
		goto bg
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+904))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+900))
	bu = 1
	aR = d3 - d4 + bu
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = aR
	if base.B2i32(uint32(aR) <= 65535)&base.B2i32(uint32(aR) <= uint32(aQ<<(uint(bu)%32))) != 0 {
		goto w
	}
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+908)) = uint8(d5)
	goto aN
bg:
	*(*int64)(unsafe.Add(a, uint32(c)+900)) = -4294967296
	goto w
aQ:
	m.StepsLeft = b - 1
	Fn2998(m, y, 0)
	a = m.M
	b = m.StepsLeft
	G = h
	goto b
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aa = bx
	aS = 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = c + 36
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+140)))
	if d7 != 0 {
		goto bi
	}
bj:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+176))
	if ac != -1 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = z
	bA = z + 5
	if bA < 0 {
		goto bm
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)+300))
	eh = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(eh-z) <= 4 {
		goto bn
	}
	bB = bA
bo:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bB
	ek = *(*int32)(unsafe.Add(a, uint32(p)+16))
	el = 151
	*(*uint8)(unsafe.Add(a, uint32(ek+z))) = uint8(el)
	bC = *(*int32)(unsafe.Add(a, uint32(p)+184))
	em = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(em) < uint32(bC) {
		goto bp
	}
bq:
	en = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(en+z)+1)) = eg
	bD = z
br:
	eo = *(*int32)(unsafe.Add(a, uint32(c+360)+540))
	aT = aS - eo
	bE = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(bE) <= uint32(aT) {
		goto bs
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+180))
	*(*int32)(unsafe.Add(a, uint32(ep+aT<<2))) = bD
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+140)))
	if eq != 0 {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = ad + 424
	er = *(*int32)(unsafe.Add(a, uint32(ad)+424))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = er
	*(*int32)(unsafe.Add(a, uint32(ad)+424)) = c + 160
	es = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = 8
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+140)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(j)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+132)) = et
	aU = bF
x:
	if aU == 0 {
		G = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	eu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	ev = *(*int32)(unsafe.Add(a, uint32(y)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(y)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(y)+420))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	eA = Fn2995(m, c+12, ez, x)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(K)+212))
	if uint32(aV) < uint32(eB) {
		goto bu
	}
bv:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(K)+184)) = eG
	if eA == 0 {
		G = h
		goto b
	}
	bJ = aa + 8
	if bJ != bx+bw<<3 {
		aa = bJ
		aS = aS + 1
		goto bh
	}
	goto aS
bi:
	by = *(*int32)(unsafe.Add(a, uint32(j)+136))
	if by != 0 {
		goto bw
	}
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+124))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+140)) = uint8(ed)
	goto bj
bw:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+132))
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	*(*int32)(unsafe.Add(a, uint32(d8+d9<<2))) = by
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	*(*int32)(unsafe.Add(a, uint32(ab)+144)) = ea + 1
	*(*int32)(unsafe.Add(a, uint32(j)+136)) = 0
	goto bx
bt:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	Fn10874(m, aT, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bz = ac + 5
	if bz < ac {
		goto by
	}
	if z == bz {
		bD = ac
		goto br
	}
	goto bl
bm:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+74)) = uint8(ef)
	aU = 0
	goto x
bn:
	m.StepsLeft = b - 1
	ei = Fn2959(m, p+12, 5)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(p)+20))
		bB = ej + 5
		goto bo
	}
	aU = 0
	goto x
bp:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = bC
	goto bq
bu:
	bG = aV
	aW = aV<<4 | 8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(K)+208))
	bH = eC + aW
	eD = *(*int32)(unsafe.Add(a, uint32(K)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eD - eE
	bI = bG + 1
	eF = *(*int32)(unsafe.Add(a, uint32(K)+212))
	if uint32(bI) < uint32(eF) {
		bG = bI
		aW = aW + 16
		goto bz
	}
	goto bv
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if bK != 0 {
		goto bA
	}
bB:
	eL = *(*int32)(unsafe.Add(a, uint32(g)+124))
	eM = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(eN)
	goto aU
bA:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+132))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+140))
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+144))
	*(*int32)(unsafe.Add(a, uint32(eI+eJ<<2))) = bK
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+144))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = eK + 1
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = 0
	goto bB
aV:
	eP = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	eQ = Fn2990(m, eP, 160, c+68)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
		goto aW
	}
	ah = 0
	goto j
a5:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bL = af + 5
	if bL < af {
		goto bC
	}
	if A == bL {
		bP = af
		goto a4
	}
	goto aY
aZ:
	eR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+74)) = uint8(eS)
	ah = 0
	goto j
a0:
	m.StepsLeft = b - 1
	eV = Fn2959(m, q+12, 5)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(q)+20))
		bN = eW + 5
		goto a1
	}
	ah = 0
	goto j
a2:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = bO
	goto a3
a6:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	goto a9
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if bR != 0 {
		goto bD
	}
bE:
	fd = *(*int32)(unsafe.Add(a, uint32(e)+124))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	goto bb
bD:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+132))
	fa = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	fb = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(fa+fb<<2))) = bR
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = fc + 1
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 0
	goto bE
bc:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	if fg == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = bS
	if aj == bS {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	if H != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
y:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bU != 0 {
		goto bH
	}
bI:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	goto bd
bF:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bT != H+44 {
		goto bJ
	}
bK:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	fi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto bG
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto bK
bH:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+140))
	fk = *(*int32)(unsafe.Add(a, uint32(ak)+144))
	*(*int32)(unsafe.Add(a, uint32(fj+fk<<2))) = bU
	fl = *(*int32)(unsafe.Add(a, uint32(ak)+144))
	*(*int32)(unsafe.Add(a, uint32(ak)+144)) = fl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 0
	goto bI
be:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bV != 0 {
		goto bL
	}
bM:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	goto bf
bL:
	al = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(al)+140))
	fq = *(*int32)(unsafe.Add(a, uint32(al)+144))
	*(*int32)(unsafe.Add(a, uint32(fp+fq<<2))) = bV
	fr = *(*int32)(unsafe.Add(a, uint32(al)+144))
	*(*int32)(unsafe.Add(a, uint32(al)+144)) = fr + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	goto bM
aH:
	fv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(fv)+74)) = uint8(fw)
	r = h
	goto a
aI:
	m.StepsLeft = b - 1
	fy = Fn11124(m, w+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		r = h
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bZ = fz + 1
	goto aJ
at:
	am = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fG = *(*int32)(unsafe.Add(a, uint32(am)+140))
	fH = *(*int32)(unsafe.Add(a, uint32(am)+144))
	*(*int32)(unsafe.Add(a, uint32(fG+fH<<2))) = b0
	fI = *(*int32)(unsafe.Add(a, uint32(am)+144))
	*(*int32)(unsafe.Add(a, uint32(am)+144)) = fI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto au
av:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == -1 {
		goto bN
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	an = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if an != -1 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = B
	b2 = B + 5
	if b2 < 0 {
		goto bQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k)+300))
	fP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(fP-B) <= 4 {
		goto bR
	}
	b3 = b2
bS:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b3
	fS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fT = 151
	*(*uint8)(unsafe.Add(a, uint32(fS+B))) = uint8(fT)
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	fU = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(fU) < uint32(b4) {
		goto bT
	}
bU:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(fV+B)+1)) = fO
	N = B
bV:
	b5 = N - L
	b6 = 0
	if base.B2i32(b5 < N)^base.B2i32(b6 < L) == b6 {
		goto bW
	}
k:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if a1 == 0 {
		r = h
		goto a
	}
	goto aw
bN:
	a1 = 1
	goto l
z:
	a1 = 0
	goto l
bO:
	b1 = an + 5
	if b1 < an {
		goto k
	}
	if B == b1 {
		N = an
		goto bV
	}
	goto bP
bQ:
	fM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(fM)+74)) = uint8(fN)
	goto z
bR:
	m.StepsLeft = b - 1
	fQ = Fn2959(m, k+12, 5)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b3 = fR + 5
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = b4
	goto bU
bW:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = L
	b7 = b5
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = ao + (fW + 1)
	a0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7
	if a0 == 0 {
		goto bY
	}
	ap = ao + a0
	if base.B2i32(a0 < 0) != base.B2i32(ap < ao) {
		goto k
	}
	b9 = N - ap
	ca = 0
	if base.B2i32(b9 < N)^base.B2i32(ca < ap) == ca {
		ao = ap
		b7 = b9
		goto bX
	}
	goto k
bY:
	a1 = 1
	goto l
m:
	if a3 == 0 {
		r = h
		goto a
	}
	cl = 1
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(f8)+433)) = uint8(cl)
	r = cl
	goto a
ax:
	a3 = 1
	goto m
A:
	a3 = 0
	goto m
ay:
	cb = ar + 5
	if cb < ar {
		goto i
	}
	if C == cb {
		O = ar
		goto aF
	}
	goto az
aA:
	fX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(fX)+74)) = uint8(fY)
	goto A
aB:
	m.StepsLeft = b - 1
	f1 = Fn2959(m, l+12, 5)
	a = m.M
	b = m.StepsLeft
	if f1 == 0 {
		goto A
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cd = f2 + 5
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = ce
	goto aE
aG:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	as = aq
	ch = cf
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = as + (f7 + 1)
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	if a2 == 0 {
		goto b0
	}
	at = as + a2
	if base.B2i32(a2 < 0) != base.B2i32(at < as) {
		goto i
	}
	cj = O - at
	ck = 0
	if base.B2i32(cj < O)^base.B2i32(ck < at) == ck {
		as = at
		ch = cj
		goto bZ
	}
	goto i
b0:
	a3 = 1
	goto m
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(au)+140))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+144))
	*(*int32)(unsafe.Add(a, uint32(ga+gb<<2))) = cm
	gc = *(*int32)(unsafe.Add(a, uint32(au)+144))
	*(*int32)(unsafe.Add(a, uint32(au)+144)) = gc + 1
	goto ad
u:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(cx) <= 1 {
		goto b1
	}
	cD = cx
b2:
	cE = 1
	if uint32(cD-cE) <= uint32(cE) {
		goto b3
	}
b4:
	m.StepsLeft = b
	return 1
n:
	if a5 != 0 {
		goto u
	}
	m.StepsLeft = b
	return 0
ae:
	a5 = 1
	goto n
B:
	a5 = 0
	goto n
af:
	cn = ax + 5
	if cn < ax {
		goto h
	}
	if D == cn {
		Q = ax
		goto am
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf)+74)) = uint8(gg)
	goto B
ai:
	m.StepsLeft = b - 1
	gj = Fn2959(m, n+12, 5)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		goto B
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cp = gk + 5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = cq
	goto al
an:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ay = P
	ct = cr
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = ay + (gq + 1)
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	if a4 == 0 {
		goto b6
	}
	az = ay + a4
	if base.B2i32(a4 < 0) != base.B2i32(az < ay) {
		goto h
	}
	cv = Q - az
	cw = 0
	if base.B2i32(cv < Q)^base.B2i32(cw < az) == cw {
		ay = az
		ct = cv
		goto b5
	}
	goto h
b6:
	a5 = 1
	goto n
c:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	cy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aA = cy + 1
	if aA < cy {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cA = cz - aA
	if base.B2i32(cA < cz) != base.B2i32(0 < aA) {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(s)+16))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+196))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+200))
	if cB == gs {
		goto b7
	}
	cC = cB
b8:
	gv = *(*int32)(unsafe.Add(a, uint32(E)+192))
	aB = gv + cC<<4
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(E)+196))
	*(*int32)(unsafe.Add(a, uint32(E)+196)) = gw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = gx
	goto b2
b7:
	m.StepsLeft = b - 1
	gt = Fn11042(m, E+188, 1, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		gu = *(*int32)(unsafe.Add(a, uint32(E)+196))
		cC = gu
		goto b8
	}
	m.StepsLeft = b
	return 0
b3:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aC = cF + 1
	if aC < cF {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cH = cG - aC
	if base.B2i32(cH < cG) != base.B2i32(0 < aC) {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)+196))
	gz = *(*int32)(unsafe.Add(a, uint32(F)+200))
	if cI == gz {
		goto b9
	}
	cJ = cI
ca:
	gC = *(*int32)(unsafe.Add(a, uint32(F)+192))
	aD = gC + cJ<<4
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gy
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK
	gD = *(*int32)(unsafe.Add(a, uint32(F)+196))
	*(*int32)(unsafe.Add(a, uint32(F)+196)) = gD + cK
	goto b4
b9:
	m.StepsLeft = b - 1
	gA = Fn11042(m, F+188, 1, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if gA != 0 {
		gB = *(*int32)(unsafe.Add(a, uint32(F)+196))
		cJ = gB
		goto ca
	}
	m.StepsLeft = b
	return 0
}
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
	var ai uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, dw, h, f, bh, bi, dx, bj, bk, dy, aj, bl, bm, dz, bn, dA int32
	var bo, bp, c, ak, dB, dC, bq, dD, dE, dF, br, q, dG, dH, x, dI int32
	var bs, dJ, bt, bu, bv, dK, bw, bx, by, bz, bA, dL, dM, dN, dO, dP int32
	var y, bB, dQ, dR, bC, dS, z, bD, dT, bE, dU, bF, bG, dV, A, dW int32
	var al, dX, dY, s, dZ, n, bH, d0, d1, d2, d3, d4, bI, B, d5, am int32
	var d6, I, d7, d8, bJ, bK, bL, an, ao, ap, aq, C, ar, e, bM, d9 int32
	var ea, d, as, at, eb, au, bN, bO, bP, bQ, bR, bS, ec, ed, bT, av int32
	var ee, o, bU, ef, aw, D, ax, eg, bV, eh, i, bW, ei, ej, ek, el int32
	var em, en, eo, ep, bX, bY, J, eq, er, es, ay, et, bZ, eu, ev, K int32
	var b0, b1, ew, L, ex, b2, ey, N, ez, b3, b4, b5, az, b6, E, b7 int32
	var b8, eA, eB, eC, aA, eD, eE, O, b9, ca, P, cb, eF, cc, cd, eG int32
	var eH, Q, p, eI, k, aB, R, ce, eJ, cf, cg, S, eK, ch, ci, cj int32
	var ck, aC, aD, aE, aF, aG, eL, aH, T, eM, aI, aJ, eN, aK, cl, eO int32
	var eP, eQ, eR, cm, eS, eT, cn, eU, eV, eW, eX, eY, eZ, e0, aL, co int32
	var U, g, cp, e1, e2, r, F, aM, e3, e4, cq, e5, e6, e7, cr, cs int32
	var e8, ct, e9, fa, fb, fc, fd, fe, cu, ff, fg, cv, fh, cw, fi, fj int32
	var cx, aN, cy, aO, aP, cz, cA, fk, fl, aQ, aR, cB, fm, cC, cD, cE int32
	var t, l, aS, V, cF, fn, cG, cH, W, fo, cI, cJ, cK, cL, aT, aU int32
	var aV, aW, aX, fp, aY, X, fq, aZ, a0, fr, cM, a1, cN, fs, ft, fu int32
	var fv, cO, fw, cP, cQ, fx, fy, cR, u, fz, G, fA, cS, fB, cT, cU int32
	var cV, fC, cW, cX, cY, cZ, fD, c0, fE, fF, fG, j, c1, a2, a3, fH int32
	var a4, fI, c2, fJ, fK, fL, fM, fN, H, fO, a5, fP, Y, fQ, fR, fS int32
	var c3, c4, c5, v, fT, fU, Z, fV, fW, c6, fX, fY, c7, fZ, f0, c8 int32
	var f1, f2, f3, f4, a6, f5, f6, c9, f7, da, f8, f9, db, ga, gb, dc int32
	var gc, gd, ge, gf, a7, gg, gh, dd, gi int32
	var gj, gk, de, a8, aa, gl, a9, df, ab, dg, dh, ba, gm, gn, gp, gq int64
	var gr, gs, bb, di, ac, dj, gt, gu, gv, gw, gx, gy, w, gz, gA, gB int64
	var gC, gD, gE, dk, ad, gF, gG, dl, bc, ae, gH, bd, dm, af, dn, do int64
	var be, gI, gJ, dp, gK, dq, gL, gM, dr, ag, ds, dt, du, gN, gO, gP int64
	var gQ, bf, dv, ah int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dI, d0, d4, eo, eu, eM, fe, fq, fA, fI, fJ, fN, f5, f7, gg, gi
	bg = 0
	dw = m.G0
	h = dw - 32
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2632)))
	if bh == 2 {
		goto C
	}
	bi = 3544
D:
	dx = *(*int32)(unsafe.Add(a, uint32(f+bi)))
	if dx != 0 {
		goto n
	}
	bj = 1
	bk = *(*int32)(unsafe.Add(a, uint32(f)+2612))
	if bk == 0 {
		v = bj
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+2608))
	aj = dy
	bl = bk << 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+69)))
	if bh == dz {
		goto F
	}
	bn = 52
G:
	dA = *(*int32)(unsafe.Add(a, uint32(bm+bn)+12))
	if dA != 0 {
		goto n
	}
	bo = 4
	bp = bl - bo
	if bp != 0 {
		aj = aj + bo
		bl = bp
		goto E
	}
	v = bj
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return v
o:
	da = 8530256
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+40)))
	m.StepsLeft = b - 1
	db = Fn927(m, f9)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, _consts[150]))
	if ga < 0 {
		goto H
	}
	m.StepsLeft = b - 1
	gb = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dc = gb
I:
	gc = *(*int32)(unsafe.Add(a, _consts[151]))
	gd = *(*int32)(unsafe.Add(a, _consts[152]))
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if ge == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	gf = Fn1018(m, da)
	a = m.M
	b = m.StepsLeft
	a7 = 25925896
	m.StepsLeft = b - 1
	gg = Fn985(m, da, gf, 1, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a7)
	a = m.M
	b = m.StepsLeft
J:
	m.StepsLeft = b - 1
	gh = Fn1018(m, db)
	a = m.M
	b = m.StepsLeft
	dd = 25925896
	m.StepsLeft = b - 1
	gi = Fn985(m, db, gh, 1, dd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[152])) = gd
	*(*int32)(unsafe.Add(a, _consts[151])) = gc
	if base.B2i32(dc == 0) == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c6 = 8530192
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX+40)))
	m.StepsLeft = b - 1
	c7 = Fn927(m, fY)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, _consts[150]))
	if fZ < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	f0 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	c8 = f0
N:
	f1 = *(*int32)(unsafe.Add(a, _consts[151]))
	f2 = *(*int32)(unsafe.Add(a, _consts[152]))
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if f3 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	f4 = Fn1018(m, c6)
	a = m.M
	b = m.StepsLeft
	a6 = 25925896
	m.StepsLeft = b - 1
	f5 = Fn985(m, c6, f4, 1, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a6)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	f6 = Fn1018(m, c7)
	a = m.M
	b = m.StepsLeft
	c9 = 25925896
	m.StepsLeft = b - 1
	f7 = Fn985(m, c7, f6, 1, c9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[152])) = f2
	*(*int32)(unsafe.Add(a, _consts[151])) = f1
	if base.B2i32(c8 == 0) == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(fW+40))) = a0
	goto p
S:
	fU = m.G0
	Z = fU - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(uint32(aA) >> 5)
	m.StepsLeft = b - 1
	fV = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = fV
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(fT+40))) = b5
	goto o
n:
	c = f + 144
	ak = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if ak == 0 {
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+ak-1))))
	if dC != 0 {
		goto c
	}
	bq = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	br = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(dF+bq-br))))
	*(*uint8)(unsafe.Add(a, uint32(dD+dE))) = uint8(q)
	dG = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = dG + br
	dH = m.G0
	x = dH - 16
	m.G0 = x
	m.StepsLeft = b - 1
	dI = Fn914(m, 25349928, x)
	a = m.M
	b = m.StepsLeft
	if uint32(q) < 127 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bi = 3540
	goto D
F:
	bn = 36
	goto G
c:
	dP = m.G0
	y = dP - 16
	m.G0 = y
	switch int32(-37) {
	case 0:
		goto W
	case 1:
		s = 128
		goto d
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bB != 0 {
		goto X
	}
	bC = 127
Y:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	z = dS
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(z) {
		goto aa
	}
	bD = z << 4
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[168]))))
	if dT == bC {
		s = z
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[169]))))
	if bE != 127 {
		z = bE
		goto Z
	}
	m.StepsLeft = b - 1
	dU = Fn3719(m, 29)
	a = m.M
	b = m.StepsLeft
	bF = 66
	bG = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bG == 0 {
		al = bF
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(dV+bG-1))))
	if base.B2i32(A == 0)|base.B2i32(A == 127) != 0 {
		al = bF
		goto q
	}
	if 127 <= uint32(A) {
		goto ab
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[170]))))
	al = dW
q:
	m.StepsLeft = b - 1
	dX = Fn3719(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	m.StepsLeft = b - 1
	dY = Fn10873(m, 8451942, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = dY
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	dN = 128
	*(*uint8)(unsafe.Add(a, uint32(dL+dM))) = uint8(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = dO + 1
	goto c
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if bA != 0 {
		bq = bA
		goto U
	}
	goto ac
ae:
	bz = 0
	m.StepsLeft = b - 1
	Fn10874(m, bz, bz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	by = 0
	m.StepsLeft = b - 1
	Fn10874(m, by, by)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gj = int64(*(*int32)(unsafe.Add(a, uint32(x)+8)))
	gk = *(*int64)(unsafe.Add(a, uint32(x)))
	de = gj + gk*1000000000
	bs = c - -64 + q<<3
	a8 = *(*int64)(unsafe.Add(a, uint32(bs)))
	if uint64(de) < uint64(a8) {
		goto ag
	}
	aa = de
ah:
	if q != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = aa
	bu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bu == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bu - 1
	gl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	a9 = gl
aj:
	df = 9223372036854775807
	ab = aa - a9
	if uint64(df) <= uint64(ab) {
		goto ak
	}
	dg = ab
al:
	if 0 < ab {
		goto am
	}
	dh = ab
an:
	if uint64(a9) < uint64(aa) {
		goto ao
	}
	ba = dh
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bv != 0 {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	bx = c + q<<3
	gn = *(*int64)(unsafe.Add(a, uint32(bx)+1104))
	*(*int64)(unsafe.Add(a, uint32(bx)+1104)) = gn + ba
	m.G0 = x + 16
	goto ad
ag:
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dJ)
	aa = a8
	goto ah
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bt == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bt - 1
	a9 = a8
	goto aj
ak:
	dg = df
	goto al
am:
	dh = int64(-9223372036854775807 - 1)
	goto an
ao:
	ba = dg
	goto ap
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = dK + bv*2176 + q<<3 - 2072
	gm = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = gm + ba
	goto ar
as:
	dZ = m.G0
	n = dZ - 16
	m.G0 = n
	bH = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bH == 0 {
		goto at
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+bH-1))))
	m.StepsLeft = b - 1
	d4 = Fn914(m, 25349928, n)
	a = m.M
	b = m.StepsLeft
	gr = int64(*(*int32)(unsafe.Add(a, uint32(n)+8)))
	gs = *(*int64)(unsafe.Add(a, uint32(n)))
	bb = gr + gs*1000000000
	bI = 127
	B = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if d3 == bI {
		goto au
	}
	if B == 0 {
		bJ = bI
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d5+B-1))))
	if 127 <= uint32(am) {
		bJ = am
		goto r
	}
	di = *(*int64)(unsafe.Add(a, uint32(c - -64 + am<<3)))
	if uint64(di) <= uint64(bb) {
		goto av
	}
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(d6)
	I = B
	ac = di
e:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(d7+I))) = uint8(s)
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = d8 + 1
	if 127 <= uint32(s) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(c+s<<3)+64)) = ac
	m.G0 = n + 16
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+2612))
	if bL == 0 {
		goto s
	}
	an = l1 + 16
	ao = bL
	ap = bK
	aq = 0
	C = bg
	ar = bg
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) < uint32(ao) {
		goto ay
	}
	ew = m.G0
	L = ew - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	m.StepsLeft = b - 1
	ex = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = ex
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = y + 16
	goto as
W:
	s = 127
	goto d
X:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+bB-1))))
	bC = dR
	goto Y
ab:
	m.StepsLeft = b - 1
	Fn10874(m, A, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn10874(m, bJ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	d0 = Fn914(m, 25349928, n)
	a = m.M
	b = m.StepsLeft
	gp = int64(*(*int32)(unsafe.Add(a, uint32(n)+8)))
	gq = *(*int64)(unsafe.Add(a, uint32(n)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	I = d1
	ac = gp + gq*1000000000
	goto e
au:
	I = B
	ac = bb
	goto e
av:
	I = B
	ac = bb
	goto e
s:
	b3 = 25954296
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b3
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 4294967296
	b4 = h + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b4
	m.StepsLeft = b - 1
	b5 = Fn1044(m, b3)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+2612))
	if b6 == 0 {
		goto t
	}
	E = l0 + 320
	b7 = 0
	b8 = b6
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eA == 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(E-192)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+48))
	if eC != 0 {
		goto aA
	}
	O = b8
aB:
	b9 = b7 + 1
	if uint32(b9) < uint32(O) {
		E = E + 320
		b7 = b9
		b8 = O
		goto az
	}
	if uint32(O) < 2 {
		goto t
	}
	ca = az
	P = l0 + 640
	cb = 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if eF == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3763(m, ca, P-256, h+12)
	a = m.M
	b = m.StepsLeft
	cc = cb + 1
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(cd)+2612))
	if uint32(cc) < uint32(eG) {
		ca = cd
		P = P + 320
		cb = cc
		goto aC
	}
t:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if eH == 0 {
		goto b
	}
	Q = l0 - -64
	p = h + 12
	eI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eI != 0 {
		goto aD
	}
aE:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	Fn3491(m, Q, eV+840, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = 0
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if eY == 0 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+28))
	m.StepsLeft = b - 1
	m.T0[e0].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)+2612))
	if 2 <= uint32(co) {
		goto aF
	}
	aO = co
	aP = aL
aG:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2632)))
	if cz == 2 {
		goto aH
	}
	cA = 3544
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(aP+cA)))
	if fk != 0 {
		t = 0
		goto u
	}
	if aO == 0 {
		t = 1
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aP)+2608))
	aQ = fl
	aR = aO<<2 - 4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+69)))
	if cz == fm {
		goto aK
	}
	cC = 52
aL:
	cD = *(*int32)(unsafe.Add(a, uint32(cB+cC)+12))
	if cD == 0 {
		goto aM
	}
aN:
	t = base.B2i32(cD == 0)
u:
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aS = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = V & 128
	fn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = V & 15
	if cG == aS {
		aU = aS
		aV = aS
		goto f
	}
	cH = m.G1
	W = cH + 52
	fo = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fo != cI&1073741823 {
		aZ = 63
		goto g
	}
	if V&3 != 1 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cJ == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cJ - 1
	a0 = 0
aO:
	if a0 != 0 {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if fr != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b4 != cP {
		goto aR
	}
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if cQ != 0 {
		goto aT
	}
	cR = 127
aU:
	u = cR & 255
	fz = m.G0
	G = fz - 16
	m.G0 = G
	m.StepsLeft = b - 1
	fA = Fn914(m, 25349928, G)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b2 = 0
	ey = m.G0
	N = ey - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	m.StepsLeft = b - 1
	ez = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = ez
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	e = l0 + aq
	bM = e + 320
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d9 != 0 {
		goto aY
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ap)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(ea+ar)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2632)))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = 25401252
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(e+104))) = dj
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(e+96))) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(e+88))) = 3
	eb = 29
	*(*uint8)(unsafe.Add(a, uint32(e+84))) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(e+80))) = ap
	*(*uint8)(unsafe.Add(a, uint32(e+76))) = uint8(at)
	au = e + 68
	*(*int32)(unsafe.Add(a, uint32(e+72))) = au
	*(*int64)(unsafe.Add(a, uint32(e+112))) = dj
	*(*int32)(unsafe.Add(a, uint32(e+120))) = at
	*(*int32)(unsafe.Add(a, uint32(e+132))) = d
	*(*int32)(unsafe.Add(a, uint32(e+128))) = d
	*(*int32)(unsafe.Add(a, uint32(e+124))) = l0
	*(*int32)(unsafe.Add(a, uint32(au))) = au
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	*(*uint8)(unsafe.Add(a, uint32(e+136))) = uint8(bN)
	if bN == as {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(as)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bP|bQ != 0 {
		goto aZ
	}
	if as != 2 {
		goto h
	}
	bR = 0
	if bO&1 == bR {
		goto h
	}
	bS = bR
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bQ
	gt = *(*int64)(unsafe.Add(a, uint32(d)+36))
	gu = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = gu
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = gt
	ec = bS & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(ec)
h:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e+152))) = ed
	gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e+144))) = gv
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*uint8)(unsafe.Add(a, uint32(e+176))) = uint8(bT)
	av = e + 160
	switch bT {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	bS = bO ^ 1
	goto a0
i:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(e+184))) = ee
	o = e + 192
	bU = 0
	ef = m.G0
	aw = ef - 16
	m.G0 = aw
	D = aw + 12
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	ax = *(*int32)(unsafe.Add(a, _consts[171]))
	if base.B2i32(ax < bU)|base.B2i32(ax&2147483646 == 2) != 0 {
		goto a3
	}
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eg&-2147483648 | ax
	bV = 0
a4:
	if bV == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gx = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(av))) = gy
	goto i
a2:
	gw = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(av))) = gw
	goto i
a6:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(e+248))) = dk
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(e+244))) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(e+240))) = C
	*(*int64)(unsafe.Add(a, uint32(e+256))) = dk
	ej = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(ej)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(ek) {
		goto aX
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+32))
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+52))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = el
	ep = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ep)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bX)
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(bY)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400816
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bY)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if eq != 0 {
		K = J
		goto w
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)+2612))
	if er == 0 {
		goto aW
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)+2608))
	ay = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if uint32(et) < 3 {
		K = J
		goto w
	}
	bZ = 36
	m.StepsLeft = b - 1
	eu = Fn3552(m, ay, d+bZ, ay+bZ, 0)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = ev
w:
	b0 = C + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+2612))
	if uint32(b0) < uint32(b1) {
		ao = b1
		ap = K
		aq = aq + 320
		C = b0
		ar = ar + 4
		goto ax
	}
	goto s
a3:
	bV = 28
	goto a4
a5:
	eh = m.G0
	i = eh - 48
	w = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = w
	gz = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gz
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = w
	gA = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = w
	gB = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gB
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = w
	gC = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gC
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = w
	gD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gD
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = w
	gE = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = gE
	if D == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bW & 2147483647
	if 0 <= bW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
x:
	m.G0 = aw + 16
	goto a6
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(E-80)))
	if 32 <= uint32(aA) {
		goto S
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	*(*int32)(unsafe.Add(a, uint32(l0)+2628)) = int32(int64(eD) | int64(int32(1)<<(uint(aA)%32)))
	eE = *(*int32)(unsafe.Add(a, uint32(az)+2612))
	O = eE
	goto aB
a7:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX+40))) = cn
	goto o
a8:
	eW = m.G1
	*(*int32)(unsafe.Add(a, uint32(eW+40))) = aJ
	goto p
aD:
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aB = 0
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = R & 128
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cf = R & 15
	if cf == aB {
		aD = aB
		aE = aB
		goto j
	}
	cg = m.G1
	S = cg + 52
	eK = *(*int32)(unsafe.Add(a, uint32(S)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eK != ch&1073741823 {
		aI = 63
		goto k
	}
	if R&3 != 1 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ci == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ci - 1
	aJ = 0
a9:
	if aJ != 0 {
		goto a8
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eN != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	cn = Fn1044(m, eT)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto a7
	}
	goto aE
k:
	aJ = aI
	goto a9
j:
	aF = k + 4
bc:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	eL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aF))), base.Ui32(aG), base.Ui32(aD)))
	if aG != eL {
		goto bc
	}
	aH = 0
	if base.B2i32(cf == aH)|base.B2i32(ce == aH) == aH {
		goto bd
	}
be:
	T = 0
	if base.B2i32(eJ == T)&base.B2i32(T <= aG) != 0 {
		aI = T
		goto k
	}
	eM = base.AtomicNotify(m, aF, int32(0), int32(1))
	aI = T
	goto k
y:
	if ce != 0 {
		goto bf
	}
bg:
	cj = ch << 1 & (R << 29) >> 31 & 2147483647
	ck = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aC
	if aC == cg+124 {
		aD = cj
		aE = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aC-4))) = ck
	aD = cj
	aE = S
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = k + 16
	goto bg
bd:
	*(*int32)(unsafe.Add(a, uint32(aE)+80)) = 0
	goto be
ba:
	aK = 0
	cl = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+aK)))
	eQ = *(*int32)(unsafe.Add(a, _consts[140]))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+324))
	m.StepsLeft = b - 1
	m.T0[eR].(func(*base.Module, int32))(m, eP)
	a = m.M
	b = m.StepsLeft
	cm = cl + 1
	eS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cm) < uint32(eS) {
		aK = aK + 4
		cl = cm
		goto bh
	}
	goto bb
aF:
	U = l0 + 640
	g = aL
	cp = 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if e1 == 0 {
		goto b
	}
	e2 = m.G0
	r = e2 - 32
	m.G0 = r
	F = g + 144
	aM = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aM == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+aM-1))))
	if e4 != 0 {
		goto z
	}
	cq = aM
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	cr = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e7+cq-cr))))
	*(*uint8)(unsafe.Add(a, uint32(e5+e6))) = uint8(cs)
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = e8 + cr
	m.StepsLeft = b - 1
	Fn3729(m, F, cs)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if ct != 0 {
		cq = ct
		goto bj
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	fb = 128
	*(*uint8)(unsafe.Add(a, uint32(e9+fa))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = fc + 1
z:
	m.StepsLeft = b - 1
	fd = Fn3718(m, F, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, F, fd)
	a = m.M
	b = m.StepsLeft
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(r))) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ad
	m.StepsLeft = b - 1
	fe = Fn3478(m, U-256, h+12, r)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if cu != 0 {
		goto bk
	}
	cv = 127
bl:
	m.StepsLeft = b - 1
	Fn3729(m, F, cv&255)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if fh != 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if cw == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+cw-1))))
	if fj != 128 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3731(m, F)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = r + 32
	cx = cp + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+2612))
	if uint32(cx) < uint32(cy) {
		U = U + 320
		g = aN
		cp = cx
		goto bi
	}
	aO = cy
	aP = aN
	goto aG
bk:
	ff = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+cu-1))))
	cv = fg
	goto bl
aH:
	cA = 3540
	goto aI
aK:
	cC = 36
	goto aL
aM:
	cE = 4
	if aR != 0 {
		aQ = aQ + cE
		aR = aR - cE
		goto aJ
	}
	goto aN
g:
	a0 = aZ
	goto aO
f:
	aW = l + 4
bm:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	fp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aW))), base.Ui32(aX), base.Ui32(aU)))
	if aX != fp {
		goto bm
	}
	aY = 0
	if base.B2i32(cG == aY)|base.B2i32(cF == aY) == aY {
		goto bn
	}
bo:
	X = 0
	if base.B2i32(fn == X)&base.B2i32(X <= aX) != 0 {
		aZ = X
		goto g
	}
	fq = base.AtomicNotify(m, aW, int32(0), int32(1))
	aZ = X
	goto g
v:
	if cF != 0 {
		goto bp
	}
bq:
	cK = cI << 1 & (V << 29) >> 31 & 2147483647
	cL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	if aT == cH+124 {
		aU = cK
		aV = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aT-4))) = cL
	aU = cK
	aV = W
	goto f
bp:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = l + 16
	goto bq
bn:
	*(*int32)(unsafe.Add(a, uint32(aV)+80)) = 0
	goto bo
aP:
	cM = 0
	a1 = cM
	cN = cM
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+a1)))
	fu = *(*int32)(unsafe.Add(a, _consts[140]))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+324))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32))(m, ft)
	a = m.M
	b = m.StepsLeft
	cO = cN + 1
	fw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(cO) < uint32(fw) {
		a1 = a1 + 4
		cN = cO
		goto br
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	fx = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx+cQ-1))))
	cR = fy
	goto aU
bs:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if fD != 0 {
		v = t
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if c0 == 0 {
		v = t
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+c0-1))))
	if fF != 128 {
		v = t
		goto a
	}
	fG = m.G0
	j = fG - 16
	m.G0 = j
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if c1 != 0 {
		goto bt
	}
	c4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, c4, c4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	cY = 0
	m.StepsLeft = b - 1
	Fn10874(m, cY, cY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	gF = int64(*(*int32)(unsafe.Add(a, uint32(G)+8)))
	gG = *(*int64)(unsafe.Add(a, uint32(G)))
	dl = gF + gG*1000000000
	cS = c - -64 + u<<3
	bc = *(*int64)(unsafe.Add(a, uint32(cS)))
	if uint64(dl) < uint64(bc) {
		goto bw
	}
	ae = dl
bx:
	if u != 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ae
	cU = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cU == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cU - 1
	gH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bd = gH
bz:
	dm = 9223372036854775807
	af = ae - bd
	if uint64(dm) <= uint64(af) {
		goto bA
	}
	dn = af
bB:
	if 0 < af {
		goto bC
	}
	do = af
bD:
	if uint64(bd) < uint64(ae) {
		goto bE
	}
	be = do
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cV != 0 {
		goto bG
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(cS))) = 0
	cX = c + u<<3
	gJ = *(*int64)(unsafe.Add(a, uint32(cX)+1104))
	*(*int64)(unsafe.Add(a, uint32(cX)+1104)) = gJ + be
	m.G0 = G + 16
	goto bs
bw:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fB)
	ae = bc
	goto bx
by:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cT == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cT - 1
	bd = bc
	goto bz
bA:
	dn = dm
	goto bB
bC:
	do = int64(-9223372036854775807 - 1)
	goto bD
bE:
	be = dn
	goto bF
bG:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cW = fC + cV*2176 + u<<3 - 2072
	gI = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = gI + be
	goto bH
bI:
	v = t
	goto a
A:
	m.StepsLeft = b - 1
	Fn10874(m, c5, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	a2 = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a2
	if a2 == 0 {
		goto B
	}
	a3 = a2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+a3-1))))
	if uint32((a4-127)&255) < 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a3 - 1
	if a4 != 0 {
		goto bK
	}
	dp = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	fI = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	gK = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	dq = 9223372036854775807
	gL = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	gM = *(*int64)(unsafe.Add(a, uint32(j)))
	dr = gL + gM*1000000000
	ag = dr - dp
	if uint64(dq) <= uint64(ag) {
		goto bL
	}
	ds = ag
bM:
	if 0 < ag {
		goto bN
	}
	dt = ag
bO:
	if uint64(dp) < uint64(dr) {
		goto bP
	}
	du = dt
bQ:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = gK + du
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if c2 == 0 {
		goto bR
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+c2-1))))
	m.StepsLeft = b - 1
	fN = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	gP = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	gQ = *(*int64)(unsafe.Add(a, uint32(j)))
	bf = gP + gQ*1000000000
	H = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fM == 127 {
		goto bS
	}
	if H == 0 {
		goto bT
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(fO+H-1))))
	if 127 <= uint32(a5) {
		c5 = a5
		goto A
	}
	dv = *(*int64)(unsafe.Add(a, uint32(c - -64 + a5<<3)))
	if uint64(dv) <= uint64(bf) {
		goto bU
	}
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fP)
	Y = H
	ah = dv
m:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(fQ+Y))) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ah
	fS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fS + 1
bV:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if c3 != 0 {
		a3 = c3
		goto bJ
	}
B:
	m.G0 = j + 16
	goto bI
bK:
	m.StepsLeft = b - 1
	Fn3730(m, c, a4)
	a = m.M
	b = m.StepsLeft
	goto bV
bL:
	ds = dq
	goto bM
bN:
	dt = int64(-9223372036854775807 - 1)
	goto bO
bP:
	du = ds
	goto bQ
bR:
	m.StepsLeft = b - 1
	fJ = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	gN = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	gO = *(*int64)(unsafe.Add(a, uint32(j)))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	Y = fK
	ah = gN + gO*1000000000
	goto m
bS:
	Y = H
	ah = bf
	goto m
bT:
	c5 = 127
	goto A
bU:
	Y = H
	ah = bf
	goto m
M:
	c8 = 0
	goto N
P:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Q
H:
	dc = 0
	goto I
K:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto L
}
func Fn4052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, d, bt, bu, ap, bv, bw, bx, by, bz, aq, bA, L, ar, v, U int32
	var bB, bC, bD, as, i, bE, bF, z, V, bG, bH, bI, at, e, bJ, bK int32
	var au, W, av, f, bL, X, bM, bN, A, Y, B, aw, j, k, N, ax int32
	var ay, az, bO, aA, bP, Z, bQ, bR, C, aB, D, aC, aD, aE, aF, aG int32
	var aH, aI, l, n, o, aa, aJ, aK, aL, bS, aM, aN, aO, bT, aP, aQ int32
	var O, bU, bV, P, ab, ac, ad, bW, bX, ae, w, bY, af, ag, bZ, aR int32
	var b0, b1, b2, b3, Q, b4, aS, aT, ah, b5, aU, c, E, b6, b7, g int32
	var x, aV, y, ai, F, aW, aX, aY, aZ, a0, a1, a2, a3, aj, G, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, p, q, r, R, b8, H, ak, bc, bd int32
	var be, bf, al, s, t, u, S, b9, I, am, bg, bh, bi, bj, an, ca int32
	var ao, bk, cb, cc, J, cd, K, bl, bm, ce, cf, cg, bn, bo, bp, ch int32
	var ci, cj, T, h int32
	var bq, br int64
	_ = bx
	bs = m.G0
	d = bs - 32
	m.G0 = d
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if bt == 1 {
		goto s
	}
t:
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if by <= l2 {
		h = d
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if bz&1 != 0 {
		h = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bA <= 0 {
		bn = l2
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ar = aq
	v = l2
	U = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bB <= v {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bD + U*12
	i = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bE == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aQ == 0 {
		goto x
	}
	Q = aQ
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if b4&1 != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aS <= 0 {
		goto j
	}
	aT = aS
	ah = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	aU = b5 + ah<<3
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c <= L {
		goto B
	}
	ao = aT
C:
	bk = ah + 1
	if bk < ao {
		aT = ao
		ah = bk
		goto A
	}
j:
	K = v + 1
n:
	bl = U + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if bl < ce {
		ar = bm
		v = K
		U = bl
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if K < cf {
		bn = K
		goto m
	}
	if l2 != 0 {
		h = d
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cg != 0 {
		T = d
		goto h
	}
	h = d
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+1076))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	bx = Fn3887(m, bw, 8628827, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4070(m, bv, l0)
	a = m.M
	b = m.StepsLeft
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
	h = T
	goto a
m:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = 1
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bo, l1, bn, l3-bp, l4, bp)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		h = d
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cj != 1 {
		h = d
		goto a
	}
	T = d
	goto h
v:
	if l2 != 0 {
		h = d
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if bC != 0 {
		T = d
		goto h
	}
	h = d
	goto a
w:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bF <= 0 {
		K = v
		goto n
	}
	z = v
	V = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bG <= z {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(bI+V<<(uint(at)%32)))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bJ&at != 0 {
		goto F
	}
	if L < e {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bP < e {
		goto g
	}
	Z = 3
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	C = *(*int32)(unsafe.Add(a, uint32(bR+z<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aB == Z {
		aa = Z
		goto o
	}
	D = 2
	if uint32(e) <= 47 {
		goto G
	}
	aC = 58
	if uint32(e) < uint32(aC) {
		goto H
	}
	aD = 65
	if uint32(e) < uint32(aD) {
		goto I
	}
	aE = 91
	if uint32(e) < uint32(aE) {
		goto J
	}
	aF = 95
	if uint32(e) < uint32(aF) {
		goto K
	}
	aG = 95
	if e == aG {
		goto L
	}
	aH = 97
	if uint32(e) < uint32(aH) {
		goto M
	}
	aI = 123
	if uint32(e) < uint32(aI) {
		goto N
	}
	l = 123
	n = 1114112
	o = D
d:
	if base.B2i32(uint32(n) <= uint32(e))|base.B2i32(uint32(e) < uint32(l)) != 0 {
		aa = Z
		goto o
	}
	aa = aB | o
o:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aa
	aJ = C + int32(uint32(e)>>3)&12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = int32(1) << (uint(e) % 32)
	if aK&aL != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(int64(aK) | int64(aL))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bS + 1
g:
	aM = 1
	aN = z + aM
	aO = V + aM
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aO < bT {
		z = aN
		V = aO
		goto D
	}
	K = aN
	goto n
E:
	if l2 != 0 {
		h = d
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if bH != 0 {
		T = d
		goto h
	}
	h = d
	goto a
F:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	au = Fn4015(m, l0, bK, e, d)
	a = m.M
	b = m.StepsLeft
	if au <= 0 {
		goto g
	}
	W = d
	av = au
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	bL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bL < f {
		goto p
	}
	X = 3
	bM = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	A = *(*int32)(unsafe.Add(a, uint32(bN+z<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Y == X {
		N = X
		goto k
	}
	B = 2
	if f <= 47 {
		goto P
	}
	if uint32(f) < 58 {
		goto Q
	}
	if uint32(f) < 65 {
		goto R
	}
	if uint32(f) < 91 {
		goto S
	}
	if uint32(f) < 95 {
		goto T
	}
	aw = 95
	if f == aw {
		goto U
	}
	if uint32(f) < 97 {
		goto V
	}
	if uint32(f) < 123 {
		goto W
	}
	if 1114112 <= uint32(f) {
		goto X
	}
	j = B
	k = 123
e:
	if f < k {
		N = X
		goto k
	}
	N = Y | j
k:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = N
	ax = A + int32(uint32(f)>>3)&12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = int32(1) << (uint(f) % 32)
	if ay&az != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(int64(ay) | int64(az))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bO + 1
p:
	aA = av - 1
	if aA != 0 {
		W = W + 4
		av = aA
		goto O
	}
	goto g
P:
	j = B
	k = 0
	goto e
Q:
	j = 1
	k = 48
	goto e
R:
	j = B
	k = 58
	goto e
S:
	j = 1
	k = 65
	goto e
T:
	j = B
	k = 91
	goto e
U:
	j = 1
	k = aw
	goto e
V:
	j = B
	k = 96
	goto e
W:
	j = 1
	k = 97
	goto e
X:
	N = Y
	goto k
G:
	l = 0
	n = 48
	o = D
	goto d
H:
	l = 48
	n = aC
	o = 1
	goto d
I:
	l = 58
	n = aD
	o = D
	goto d
J:
	l = 65
	n = aE
	o = 1
	goto d
K:
	l = 91
	n = aF
	o = D
	goto d
L:
	l = aG
	n = 96
	o = 1
	goto d
M:
	l = 96
	n = aH
	o = D
	goto d
N:
	l = 97
	n = aI
	o = 1
	goto d
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	J = *(*int32)(unsafe.Add(a, uint32(cc+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 3
	cd = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cd == 128 {
		goto j
	}
	br = -1
	*(*int64)(unsafe.Add(a, uint32(J))) = br
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 128
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = br
	goto j
Y:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(bU) <= 11 {
		goto Z
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ac = (0-ab)&7 + ab
	ad = ac + 12
	bW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(bW) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	if ac != 0 {
		w = ac
		goto aa
	}
q:
	m.StepsLeft = b - 1
	bX = Fn2611(m, O, 12)
	a = m.M
	b = m.StepsLeft
	ae = bX
ab:
	if ae == 0 {
		goto ac
	}
	w = ae
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag < af {
		goto ad
	}
	aR = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if b0 == 0 {
		goto Y
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4079(m, b1, w, 0, b2)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = b3
	goto y
ac:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bV = Fn2612(m, O, 12)
	a = m.M
	b = m.StepsLeft
	ae = bV
	goto ab
ad:
	m.StepsLeft = b - 1
	bZ = Fn4037(m, bY, af)
	a = m.M
	b = m.StepsLeft
	aR = bZ
	goto ae
B:
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if E < c {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = *(*int32)(unsafe.Add(a, uint32(b7+v<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV < L {
		goto af
	}
	y = L
ag:
	if E < y {
		goto ah
	}
	aj = 3
	if x == aj {
		R = aj
		goto l
	}
	G = 2
	if c <= 47 {
		goto ai
	}
	a4 = 58
	if uint32(c) < uint32(a4) {
		goto aj
	}
	a5 = 65
	if uint32(c) < uint32(a5) {
		goto ak
	}
	a6 = 91
	if uint32(c) < uint32(a6) {
		goto al
	}
	a7 = 95
	if uint32(c) < uint32(a7) {
		goto am
	}
	a8 = 95
	if c == a8 {
		goto an
	}
	a9 = 97
	if uint32(c) < uint32(a9) {
		goto ao
	}
	ba = 123
	if uint32(c) < uint32(ba) {
		goto ap
	}
	bb = 1114112
	if uint32(c) < uint32(bb) {
		goto aq
	}
	R = x
l:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	if 127 < y-c+1 {
		goto r
	}
	if y < c {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = c
	ak = b8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(1) << (uint(H) % 32)
	bd = g + int32(uint32(H)>>3)&12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bc&be == 0 {
		goto as
	}
	al = ak
at:
	if al == 128 {
		goto f
	}
	if H < y {
		H = H + 1
		ak = al
		goto ar
	}
f:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ao = ca
	goto C
r:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 128
	bq = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(g))) = bq
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	if 127 < E-c+1 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = c
	am = b9
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(1) << (uint(I) % 32)
	bh = g + int32(uint32(I)>>3)&12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bg&bi == 0 {
		goto av
	}
	an = am
aw:
	if E <= I {
		goto f
	}
	if an != 128 {
		I = I + 1
		am = an
		goto au
	}
	goto f
b:
	if base.B2i32(c < t)|base.B2i32(s <= E) != 0 {
		S = ai
		goto i
	}
	S = x | u
	goto i
c:
	if base.B2i32(c < q)|base.B2i32(p <= y) != 0 {
		R = aj
		goto l
	}
	R = x | r
	goto l
aq:
	p = bb
	q = 123
	r = G
	goto c
ax:
	s = a3
	t = 123
	u = F
	goto b
af:
	y = aV
	goto ag
ah:
	ai = 3
	if x == ai {
		S = ai
		goto i
	}
	F = 2
	if c <= 47 {
		goto ay
	}
	aW = 58
	if uint32(c) < uint32(aW) {
		goto az
	}
	aX = 65
	if uint32(c) < uint32(aX) {
		goto aA
	}
	aY = 91
	if uint32(c) < uint32(aY) {
		goto aB
	}
	aZ = 95
	if uint32(c) < uint32(aZ) {
		goto aC
	}
	a0 = 95
	if c == a0 {
		goto aD
	}
	a1 = 97
	if uint32(c) < uint32(a1) {
		goto aE
	}
	a2 = 123
	if uint32(c) < uint32(a2) {
		goto aF
	}
	a3 = 1114112
	if uint32(c) < uint32(a3) {
		goto ax
	}
	S = x
	goto i
ay:
	s = 48
	t = 0
	u = F
	goto b
az:
	s = aW
	t = 48
	u = 1
	goto b
aA:
	s = aX
	t = 58
	u = F
	goto b
aB:
	s = aY
	t = 65
	u = 1
	goto b
aC:
	s = aZ
	t = 91
	u = F
	goto b
aD:
	s = 96
	t = a0
	u = 1
	goto b
aE:
	s = a1
	t = 96
	u = F
	goto b
aF:
	s = a2
	t = 97
	u = 1
	goto b
ai:
	p = 48
	q = 0
	r = G
	goto c
aj:
	p = a4
	q = 48
	r = 1
	goto c
ak:
	p = a5
	q = 58
	r = G
	goto c
al:
	p = a6
	q = 65
	r = 1
	goto c
am:
	p = a7
	q = 91
	r = G
	goto c
an:
	p = 96
	q = a8
	r = 1
	goto c
ao:
	p = a9
	q = 96
	r = G
	goto c
ap:
	p = ba
	q = 97
	r = 1
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(bd))) = int32(int64(bc) | int64(be))
	bf = ak + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bf
	al = bf
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(bh))) = int32(int64(bi) | int64(bg))
	bj = am + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bj
	an = bj
	goto aw
}
func Fn5246(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, ad, f, ae, bv, z, af, l, ag, bw, ah, bx, h, by, bz, b int32
	var bA, ai, bB, A, aj, B, bC, bD, bE, C, bF, bG, n, bH, bI, ak int32
	var bJ, bK, bL, o, bM, al, D, bN, bO, bP, bQ, E, am, F, bR, bS int32
	var bT, G, bU, bV, p, bW, bX, an, bY, q, ao, r, bZ, ap, b0, aq int32
	var b1, b2, b3, H, ar, I, b4, b5, b6, J, b7, b8, s, b9, ca, as int32
	var cb, t, cc, cd, at, ce, au, cf, av, aw, cg, ch, d, ci, cj, j int32
	var ck, ax, ay, az, cl, aA, aB, cm, g, cn, aC, K, co, cp, aD, aE int32
	var aF, L, N, cq, aG, u, cr, aH, cs, O, ct, cu, cv, aI, cw, aJ int32
	var cx, P, cy, cz, v, i, cA, cB, k, aK, cC, cD, aL, aM, cE, Q int32
	var aN, w, aO, R, S, aP, aQ, aR, aS, cF, aT, aU, aV, aW, T, U int32
	var V, aX, cG, aY, aZ, a0, W, cH, cI, cJ, X, x, cK, cL, a1, cM int32
	var a2, a3, a4, a5, cN, cO, cP, a6, cQ, cR, cS, a7, cT, cU, Y, cV int32
	var cW, cX, a8, cY, cZ, c0, c1, c2, a9, y, c3, c4, Z, c5, c6, c7 int32
	var ba, bb, c8, c9, da, db, dc, dd, bc, bd, be, de, df, dg, dh, bf int32
	var bg, bh, di, e, bi, dj, dk, aa, bj, dl, bk, ab, bl, dm, dn, do int32
	var bm, bn, bo, bp, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, bq int32
	var br, bs, dD, dE, bt, bu, dF int64
	_ = dp
	ac = 0
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ad
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(z-8))) = 4294967296
	af = 12
	l = z - af
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 48
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	ag = z - 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	bw = *(*int32)(unsafe.Add(a, uint32(f)+132))
	*(*int32)(unsafe.Add(a, uint32(bw)+36)) = l
	ah = *(*int32)(unsafe.Add(a, uint32(f)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	*(*int32)(unsafe.Add(a, uint32(ah)+60)) = ag
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bz = m.G0
	b = bz - 368
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bA + ad
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if bB == ac {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	o = bL
c:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bM&32 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if al&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if D == 0 {
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+68)))
	if bN != 1 {
		goto b
	}
	bO = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+68)) = uint8(bO)
b:
	m.StepsLeft = c - 1
	Fn4321(m, f, l2, 8408798, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 12
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	E = *(*int32)(unsafe.Add(a, uint32(h)+60))
	am = E & 3
	if 2 <= uint32(am) {
		goto o
	}
	G = E & -4
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bU&1 != 0 {
		goto p
	}
	p = G
q:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bW&1 != 0 {
		goto r
	}
	an = p
s:
	bY = *(*int32)(unsafe.Add(a, uint32(an+32)))
	q = bY
e:
	ao = 16
	r = f + ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + ao
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if ap != 0 {
		goto t
	}
	aq = ac
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	m.StepsLeft = c - 1
	Fn4323(m, f, h, l2)
	a = m.M
	c = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if b2&3 == 2 {
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if b3&1 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ar = H & 3
	if 2 <= uint32(ar) {
		goto v
	}
	J = H & -4
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if b7&1 != 0 {
		goto w
	}
	s = J
x:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if b9&1 != 0 {
		goto y
	}
	as = s
z:
	cb = *(*int32)(unsafe.Add(a, uint32(as+32)))
	t = cb
f:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = r
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = t
	cd = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	at = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if at != 0 {
		goto A
	}
	au = 0
B:
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	aw = 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aw))))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+68))
	d = b + 40
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = d | 4
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25412100
	br = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = br
	cj = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(cj)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = j
	ax = 68
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f + ax
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	ay = b + ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j
	cl = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = au + cd
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = -64512
	aA = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aA
	aB = cg & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+345)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(base.B2i32(av|aB == j))
	cm = m.G0
	g = cm - aw
	m.G0 = g
	cn = *(*int32)(unsafe.Add(a, uint32(d)+292))
	aC = *(*int32)(unsafe.Add(a, uint32(cn)))
	K = *(*int32)(unsafe.Add(a, uint32(aC)+48))
	if K == j {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aE) <= uint32(aD) {
		goto g
	}
	aF = K + 8
	if aF != 0 {
		goto C
	}
	L = 4
D:
	if L != 0 {
		goto E
	}
	N = 4
F:
	cq = *(*int32)(unsafe.Add(a, uint32(N+aD<<2)))
	aG = cq & -8
	if aG != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585153
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(dC)+60)) = bx
	if dq != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
h:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aj = A & 3
	if 2 <= uint32(aj) {
		goto K
	}
	C = A & -4
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if bF&1 != 0 {
		goto L
	}
	n = C
M:
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bH&1 != 0 {
		goto N
	}
	ak = n
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	o = bJ
	goto c
K:
	if aj == 3 {
		goto h
	}
	B = A & -4
	bC = 0
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bD&1 == bC {
		o = B
		goto c
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	o = bE & -8
	goto c
L:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	n = bG & -8
	goto M
N:
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ak = bI & -8
	goto O
i:
	goto h
o:
	if am == 3 {
		goto i
	}
	F = E & -4
	bR = 0
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bS&1 == bR {
		q = F
		goto e
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	q = bT & -8
	goto e
p:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	p = bV & -8
	goto q
r:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	an = bX & -8
	goto s
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = b0 + 33
	goto u
d:
	bf = 36
	bg = 24
	bh = 0
	di = m.G0
	e = di - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bh
	bi = f + 12
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bi
	dj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e + bg
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e + bf
	dk = *(*int32)(unsafe.Add(a, uint32(b+bg)))
	aa = *(*int32)(unsafe.Add(a, uint32(dk)+48))
	if aa != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if ar == 3 {
		goto i
	}
	I = H & -4
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if b5&1 == b4 {
		t = I
		goto f
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	t = b6 & -8
	goto f
w:
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	s = b8 & -8
	goto x
y:
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	as = ca & -8
	goto z
A:
	ce = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = ce + 33
	goto B
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25412100
	bc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aA != bc {
		goto R
	}
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az != bd {
		goto T
	}
U:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay != be {
		goto V
	}
W:
	de = *(*int32)(unsafe.Add(a, uint32(b)+48))
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	goto d
k:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dd = dc + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dd)
	goto j
X:
	if bb == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	da = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(da)
	m.StepsLeft = c - 1
	db = Fn4344(m, f, d, c9, c8, cf, l2, 1, b+366)
	a = m.M
	c = m.StepsLeft
	if db != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8408798
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
	goto j
Y:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(O+60))))
	if dD<<32 == -523986010112 {
		goto ad
	}
ae:
	cv = *(*int32)(unsafe.Add(a, uint32(O+24)))
	aI = cv + 16
af:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+296))
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)+1))
	if uint32(aE) <= uint32(aJ) {
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N+aJ<<2)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(P)
	cy = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+48)))
	v = cz + 104
	i = cx & -8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	if cA == P {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cB == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aK = i & 7
	if aK != 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = 192
	if cD&aL == aL {
		goto ah
	}
	aM = 20
ai:
	cE = *(*int32)(unsafe.Add(a, uint32(i+aM)))
	Q = cE
l:
	aN = Q * -1640531527
	if uint32(aN) <= 1 {
		goto aj
	}
	w = aN & -2
ak:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	R = int32(uint32(w) >> (uint(aO) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(k+R<<2)))
	if S == 0 {
		goto a
	}
	aP = 32 - aO
	if k != 0 {
		goto al
	}
	aQ = 0
am:
	aR = k + aQ<<2
	if w == S&-2 {
		goto an
	}
ao:
	aT = -1
	aU = int32(int64(aT<<(uint(aP)%32)) ^ int64(aT))
	aV = aU & (R + 1)
	aW = *(*int32)(unsafe.Add(a, uint32(k+aV<<2)))
	if aW == 0 {
		goto a
	}
	T = 2
	U = aW
	V = aV
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == U&-2 {
		goto aq
	}
ar:
	aY = (T + V) & aU
	aZ = *(*int32)(unsafe.Add(a, uint32(k+aY<<2)))
	if aZ != 0 {
		T = T + 1
		U = aZ
		V = aY
		goto ap
	}
a:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cI == 0 {
		goto aa
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = int32(uint32(cJ) >> 8)
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	a1 = int32(uint32(cL)>>6) & 31
	if uint32(X) < uint32(a1) {
		goto as
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a2 = cM + (X-a1)<<3
at:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	bu = bt & -4294967296
	if bu == -506806140928 {
		goto au
	}
	a3 = 0
av:
	if a3 != 0 {
		goto Z
	}
	if bu != -506806140928 {
		goto aw
	}
	bb = 0
ax:
	m.G0 = g + 16
	goto X
C:
	L = aF
	goto D
E:
	N = L
	goto F
G:
	u = aG
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cr == 14 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aH != 0 {
		u = aH
		goto ay
	}
	goto H
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(O+48)))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	if cu < 3 {
		aI = 16
		goto af
	}
	goto ae
ag:
	if aK != 4 {
		Q = i * -1640531527
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i^4)+8))
	Q = cC
	goto l
ah:
	aM = 28
	goto ai
aj:
	w = -2
	goto ak
al:
	aQ = int32(1) << (uint(aP) % 32)
	goto am
m:
	if uint32(a0) < 2 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cH
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(W)+8)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = dE | 4294967296
	goto a
an:
	aS = aR + R*12
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cF == i {
		a0 = S
		W = aS
		goto m
	}
	goto ao
aq:
	aX = aR + V*12
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cG == i {
		a0 = U
		W = aX
		goto m
	}
	goto ar
as:
	a2 = x + X<<3 + 16
	goto at
au:
	a3 = base.I32_wrap_i64(bt)
	goto av
aw:
	a4 = b + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 == cN {
		goto az
	}
	a6 = a5
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = 101
	*(*uint8)(unsafe.Add(a, uint32(a6+cQ))) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = cS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	Y = a7
aB:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cV == Y {
		goto aC
	}
	a8 = Y
aD:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+cY))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c0 + 1
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c2 + a9
	y = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = y + a9
	m.StepsLeft = c - 1
	Fn4706(m, d, y)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, d, base.I64_extend_i32_u(x), 5)
	a = m.M
	c = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c3 == 0 {
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = int32(uint32(c4) >> 8)
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ba = int32(uint32(c7)>>6) & 31
	if uint32(Z) < uint32(ba) {
		goto aF
	}
	m.StepsLeft = c - 1
	Fn11169(m, d, y, (Z-ba)<<3, 0, 1, 7)
	a = m.M
	c = m.StepsLeft
aG:
	bb = 1
	goto ax
aH:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = cU
	goto aB
az:
	m.StepsLeft = c - 1
	cO = Fn1773(m, a4, 1)
	a = m.M
	c = m.StepsLeft
	if cO == 0 {
		goto aH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = cP
	goto aA
aI:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(c1)
	goto aE
aC:
	m.StepsLeft = c - 1
	cW = Fn1773(m, a4, 1)
	a = m.M
	c = m.StepsLeft
	if cW == 0 {
		goto aI
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = cX
	goto aD
aF:
	m.StepsLeft = c - 1
	Fn11169(m, d, y, Z<<3+16, 0, 1, 4)
	a = m.M
	c = m.StepsLeft
	goto aG
R:
	m.StepsLeft = c - 1
	Fn1062(m, bc)
	a = m.M
	c = m.StepsLeft
	goto S
T:
	m.StepsLeft = c - 1
	Fn1062(m, bd)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, be)
	a = m.M
	c = m.StepsLeft
	goto W
aJ:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	m.G0 = b + 368
	goto I
aK:
	bk = aa + 8
	if bk != 0 {
		goto aL
	}
	ab = 4
aM:
	if ab != 0 {
		goto aN
	}
	bl = 4
aO:
	dm = *(*int32)(unsafe.Add(a, uint32(bj<<2+bl)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 24
	dn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dm & -8
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(do)
	bm = e + 20
	bn = e + 44
	bo = e + 32
	bp = e + 4
	m.StepsLeft = c - 1
	dp = Fn6854(m, f, bm, b+bf, bn, bo, bp)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	dq = Fn4329(m, f, bn, bo, bm, bp, by+72)
	a = m.M
	c = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	du = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	m.G0 = e + 48
	goto aJ
P:
	bj = *(*int32)(unsafe.Add(a, uint32(aq+b1)+1))
	dl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bj) < uint32(dl) {
		goto aK
	}
	goto Q
aL:
	ab = bk
	goto aM
aN:
	bl = ab
	goto aO
J:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dF = *(*int64)(unsafe.Add(a, uint32(bq)+72))
	*(*int64)(unsafe.Add(a, uint32(bq)+72)) = -523986010112
	m.StepsLeft = c
	return dF
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gL, c, cq, gM, cr, N, cs, ct, cu, cv, an, cw, cx, D, cy, B int32
	var gN, a1, gO, gP, cz, cA, ad, cB, gQ, a2, cC, a3, gR, gS, cD, cE int32
	var gT, a4, a5, a6, cF, cG, cH, a7, cI, a8, cJ, gU, a9, cK, ba, ao int32
	var O, ap, aq, ar, E, d, gV, cL, w, cM, cN, ae, cO, cP, cQ, as int32
	var cR, gW, gX, gY, cS, cT, bb, cU, cV, bc, cW, cX, cY, bd, be, gZ int32
	var cZ, c0, c1, c2, bf, c3, c4, c5, c6, g0, P, c7, c8, g1, at, g2 int32
	var g3, bg, c9, da, g4, db, dc, dd, bh, au, bi, de, df, dg, g5, dh int32
	var di, dj, dk, dl, af, dm, dn, do, F, g6, bj, dp, bk, g7, g8, dq int32
	var dr, g9, ds, bl, bm, bn, dt, du, dv, bo, dw, bp, dx, ha, bq, dy int32
	var br, av, Q, R, aw, ax, G, e, hb, dz, x, dA, dB, ag, dC, dD int32
	var dE, ay, dF, hc, hd, he, dG, dH, bs, dI, dJ, bt, dK, dL, dM, bu int32
	var bv, hf, dN, dO, dP, dQ, bw, dR, dS, dT, dU, hg, S, dV, dW, hh int32
	var az, hi, hj, bx, dX, dY, hk, dZ, d0, d1, aA, T, aB, d2, d3, d4 int32
	var d5, hl, d6, d7, hm, hn, d8, d9, ea, eb, ec, ed, ee, ef, eg, by int32
	var aC, ho, bz, eh, n, j, o, p, ei, ej, bA, k, ek, el, q, r int32
	var h, hp, em, en, eo, H, ep, C, hq, bB, hr, hs, eq, er, ah, es int32
	var et, ht, bC, eu, bD, hu, hv, ev, ew, ex, hw, bE, ey, bF, aD, U int32
	var aE, aF, aG, I, f, hx, ez, y, eA, eB, ai, eC, eD, eE, aH, eF int32
	var hy, hz, hA, eG, eH, bG, eI, eJ, bH, eK, eL, eM, bI, bJ, hB, eN int32
	var eO, eP, eQ, bK, eR, eS, eT, eU, hC, V, eV, eW, hD, aI, hE, hF int32
	var bL, eX, eY, hG, eZ, e0, e1, bM, aJ, bN, e2, e3, e4, hH, e5, e6 int32
	var e7, e8, e9, aj, hI, bO, bP, bQ, fa, fb, fc, bR, fd, bS, fe, ff int32
	var fg, J, fh, hJ, bT, fi, bU, hK, hL, fj, fk, hM, fl, bV, bW, bX int32
	var fm, fn, fo, bY, fp, bZ, fq, hN, b0, fr, b1, aK, W, X, aL, aM int32
	var K, g, hO, fs, z, ft, fu, ak, fv, fw, fx, aN, fy, hP, hQ, hR int32
	var fz, fA, b2, fB, fC, b3, fD, fE, fF, b4, b5, hS, fG, fH, fI, fJ int32
	var b6, fK, fL, fM, fN, hT, Y, fO, fP, hU, aO, hV, hW, b7, fQ, fR int32
	var hX, fS, fT, fU, aP, Z, aQ, fV, fW, fX, fY, hY, fZ, f0, hZ, h0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, b8, aR, u, aS, h1, v, aT int32
	var h2, ga, h3, h4, h5, h6, h7, h8, gb, h9, gc, gd, ge, ia, ib, gf int32
	var ic, gg, gh, b9, ca, id, A, ie, gi, cb, gj, gk, gl, cc, ig, ih int32
	var gm, ii, ij, gn, ik, il, im, in, gp, cd, io, ip, iq, gq, ir, ce int32
	var gr, gs, is, it, iu, iv, s, al, iw, L, ix, t, iy, gt, gu, cf int32
	var gv, iz, gw, gx, gy, aU, aa, cg, ch, iA, gz, aV, ci, cj, ck, gA int32
	var iB, gB, aW, gC, gD, gE, gF, aX, ab, cl, cm, gG, aY, cn, co, cp int32
	var gH, ac, gI, iC, iD, gJ, iE, aZ, gK, iF, a0, iG int32
	var iH, iI, iJ, l, iK, i, iL, am int64
	_ = io
	gL = m.G0
	c = gL - 32
	m.G0 = c
	cq = -2
	gM = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	cr = gM * -1640531527
	if uint32(cr) <= 1 {
		goto Q
	}
	N = cr & cq
R:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cs == 0 {
		goto S
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cu = int32(uint32(N) >> (uint(ct) % 32))
	cv = 2
	an = cs + cu<<(uint(cv)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	cw = an + int32(1)<<(uint(32-ct)%32)<<(uint(cv)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		goto T
	}
	if cx&-2 != N {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if cy != 0 {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != gN {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1&1024 == 0 {
		goto V
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cA = a1 & 64
	if cA != 0 {
		goto W
	}
	ad = cz
X:
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	switch cB {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		dm = cA
		dn = cB
		do = cz
	}
ab:
	if dm != 0 {
		goto ac
	}
	F = do
ad:
	switch dn {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
d:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bz)
	eh = -1
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	n = bz
	j = an
	o = bz
	p = cu
	l = iJ
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = c + 16
	if o != 0 {
		bA = ei
		i = l
		k = 1
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if ej == 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ej | 1
	bA = c + 24
	i = l
	k = 0
y:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = 1
	q = n + el
	r = (q + p) & int32(int64(eh<<(uint(32-ho)%32))^int64(eh))
	h = ek + r<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ek != 0 {
		goto ai
	}
	em = 0
aj:
	en = h + em<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo == 0 {
		u = bA
		goto c
	}
	if eo&-2 != N {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if ep != 0 {
		goto ak
	}
	C = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C != hq {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB&1024 == 0 {
		goto al
	}
	eq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	er = bB & 64
	if er != 0 {
		goto am
	}
	ah = eq
an:
	es = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	switch es {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		fe = er
		ff = es
		fg = eq
	}
ar:
	if fe != 0 {
		goto as
	}
	J = fg
at:
	switch ff {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
Q:
	N = cq
	goto R
ax:
	gK = 0
	iF = m.G0
	a0 = iF - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	m.StepsLeft = b - 1
	iG = Fn10873(m, 8584077, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = iG
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return aZ
o:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	is = *(*int32)(unsafe.Add(a, uint32(gs)+944))
	if is == gr {
		goto ax
	}
	it = *(*int32)(unsafe.Add(a, uint32(gs)+940))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	m.StepsLeft = b - 1
	s = Fn5983(m, l0, l2, l3, iv)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto ay
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	iw = al | 33032
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(iw))
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(L-11) < 4294967286 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if al&64 != 0 {
		goto az
	}
	t = ix
aA:
	if al&1024 != 0 {
		goto aB
	}
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	gB = iB - 48
	if 9 < uint32(gB&65535) {
		goto a
	}
	aW = gB & 255
	if aW != 0 {
		goto aC
	}
	if L != 1 {
		goto a
	}
aD:
	ac = 0
l:
	gI = al | 33544
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(gI))
	if al&2048|base.B2i32(65535 < uint32(ac)) != 0 {
		goto a
	}
	iC = ac<<16 | gI | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(iC))
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ce
	if ce != 0 {
		goto aE
	}
	gJ = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	if s != 0 {
		goto aG
	}
aH:
	aZ = 0
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	aS = base.I32_wrap_i64(am)
	if aS == 0 {
		goto o
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>32)))))
	if uint32(h1) < 2 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto j
	}
	aT = v & -1048576
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if h2 != 0 {
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ga)+8))))
	if h3 != 0 {
		goto aI
	}
	gb = aT - -64
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gb+int32(uint32(v)>>6)&16380-256)))))
	gc = int32(uint32(v) >> 3)
	if int32(uint32(h9)>>(uint(gc)%32))&1 != 0 {
		goto j
	}
	gd = 1
	ge = gc&131071 + gd
	ia = 0
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gb+int32(uint32(ge)>>3)&32764-256)))))
	if int32(uint32(ib)>>(uint(ge)%32))&gd == ia {
		goto j
	}
	gf = 7
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(ic<<2)+uint32(_consts[149])))
	if uint32(gf) <= uint32(gg) {
		goto aJ
	}
	gh = gg
aK:
	b9 = v | gh
	ca = 0
	id = m.G0
	A = id - 16
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(ca)
	ie = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ie+172)))
	if gi != 0 {
		goto aL
	}
	gl = ca
aM:
	cc = b9 & -1048576
	ig = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ig == 0 {
		goto aN
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b9&-8-8)))
	gm = ih & -4
aO:
	ii = *(*int32)(unsafe.Add(a, uint32(gm)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	if ij != 1 {
		goto aP
	}
	gp = gl
aQ:
	if gp == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cd == 0 {
		goto z
	}
	io = 8
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cd)+8))))
	iq = ip - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cd)+8)), uint32(iq))
z:
	m.G0 = A + 16
j:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	aZ = ir
	goto k
T:
	iH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	am = iH
	goto p
e:
	iI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	am = iI
	goto p
U:
	if cy == D {
		goto e
	}
	goto d
V:
	gO = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dm = a1 & 64
	dn = gO
	do = gP
	goto ab
W:
	ad = D + 8
	goto X
aa:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	gU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cJ + gU
	a9 = 0
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK == ba {
		goto aR
	}
	ao = cK - ba
	O = 0
	ap = a9
	aq = a9
	ar = a9
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = O + ba
	d = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 0 <= d {
		goto aT
	}
	cL = 255
	if uint32((base.I32_clz((d^-1)&cL)-29)&cL) <= 252 {
		goto f
	}
	w = base.I32_clz(d<<24 ^ -1)
	cM = O + w
	if uint32(ao) < uint32(cM) {
		goto aU
	}
	cP = -32
	cQ = E + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	if base.B2i32(d == cP)&base.B2i32(as&cP != -96)|base.B2i32(d == -19)&base.B2i32(-97 < as)|(base.B2i32(d == -16)&base.B2i32(as < -112)|base.B2i32(d == -12)&base.B2i32(-113 < as)) != 0 {
		goto f
	}
	cR = d & 255
	if uint32(d) <= 4294967231 {
		goto q
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	if -64 <= gW {
		goto f
	}
	if w == 2 {
		goto q
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(E+2))))
	if -65 < gX {
		goto f
	}
	if w == 3 {
		goto q
	}
	gY = int32(*(*int8)(unsafe.Add(a, uint32(E+3))))
	if -65 < gY {
		goto f
	}
	if w == 1 {
		de = cR
		df = aq
		dg = ar
		goto aV
	}
q:
	cS = -1
	cT = int32(int64(cS<<(uint(7-w)%32))^int64(cS)) & cR
	bb = w - 1
	cU = bb & 3
	if cU != 0 {
		goto aW
	}
	c2 = E
	bf = cT
	c3 = bb
	c4 = aq
	c5 = ar
aX:
	c6 = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(w<<(uint(c6)%32))+uint32(_consts[174])))
	if 3 <= uint32(w-c6) {
		goto aY
	}
	bh = bf
	au = c4
	bi = c5
aZ:
	if base.B2i32(bi&67108832 == 864)|base.B2i32(uint32(bh) < uint32(g0)) != 0 {
		goto A
	}
	if 65536 <= uint32(au) {
		goto a0
	}
	de = bh
	df = au
	dg = bi
aV:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ap))))
	if de == g5 {
		goto a1
	}
	af = 0
m:
	if af != 0 {
		goto e
	}
	goto d
Z:
	gT = *(*int32)(unsafe.Add(a, uint32(l4)))
	a4 = 0
	if B == a4 {
		a8 = a4
		goto B
	}
	a5 = ad
	a6 = gT
	cF = B
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cG == cH {
		goto a3
	}
	a8 = cG - cH
B:
	if a8 != 0 {
		goto d
	}
	goto e
Y:
	if B == 0 {
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	a2 = ad
	cC = B
	a3 = gQ
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gR != gS {
		goto d
	}
	cD = 1
	cE = cC - cD
	if cE != 0 {
		a2 = a2 + cD
		cC = cE
		a3 = a3 + 2
		goto a4
	}
	goto e
a3:
	a7 = 1
	cI = cF - a7
	if cI != 0 {
		a5 = a5 + a7
		a6 = a6 + a7
		cF = cI
		goto a2
	}
	a8 = a4
	goto B
aR:
	af = 1
	goto m
f:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	af = 1
	goto m
C:
	dk = 1
	dl = dh + dk
	if uint32(dl) < uint32(ao) {
		O = dl
		ap = ap + dk
		aq = di
		ar = dj
		goto aS
	}
	goto a7
aT:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ap))))
	if gV == d&255 {
		dh = O
		di = aq
		dj = ar
		goto C
	}
	af = 0
	goto m
aU:
	if uint32(ao) < uint32(O+2) {
		goto a6
	}
	cN = -32
	ae = int32(*(*int8)(unsafe.Add(a, uint32(E+1))))
	cO = -112
	if base.B2i32(d == cN)&base.B2i32(ae&cN != -96)|base.B2i32(d == -19)&base.B2i32(-97 < ae)|(base.B2i32(d == -16)&base.B2i32(ae < cO)|base.B2i32(d == -12)&base.B2i32(cO <= ae))|(base.B2i32(w == 3)|base.B2i32(-64 <= ae)) != 0 {
		goto f
	}
	if uint32(ao) < uint32(O+3) {
		goto a5
	}
	goto f
a1:
	dh = cM - 1
	di = df
	dj = dg
	goto C
A:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if 1114112 <= uint32(au) {
		goto A
	}
	af = 0
	goto m
aW:
	cV = E
	bc = cT
	cW = bb
	cX = cU
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = bc << 6
	bd = 1
	be = cV + bd
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cZ = cY | gZ&63
	c0 = cW - bd
	c1 = cX - bd
	if c1 != 0 {
		cV = be
		bc = cZ
		cW = c0
		cX = c1
		goto a8
	}
	c2 = be
	bf = cZ
	c3 = c0
	c4 = cY
	c5 = bc
	goto aX
aY:
	P = c2 + 4
	c7 = bf
	c8 = c3
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(P-1))))
	at = 63
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(P-2))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(P-3))))
	bg = 6
	c9 = g1&at | (g2&at|(c7<<12|g3&at<<(uint(bg)%32)))<<(uint(bg)%32)
	da = c9 << (uint(bg) % 32)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	db = da | g4&at
	dc = 4
	dd = c8 - dc
	if dd != 0 {
		P = P + dc
		c7 = db
		c8 = dd
		goto a9
	}
	bh = db
	au = da
	bi = c9
	goto aZ
ac:
	F = D + 8
	goto ad
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	ha = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dx + ha
	bq = 0
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if dy == br {
		goto ba
	}
	av = dy - br
	Q = 0
	R = bq
	aw = bq
	ax = bq
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Q + br
	e = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= e {
		goto bc
	}
	dz = 255
	if uint32((base.I32_clz((e^-1)&dz)-29)&dz) <= 252 {
		goto g
	}
	x = base.I32_clz(e<<24 ^ -1)
	dA = Q + x
	if uint32(av) < uint32(dA) {
		goto bd
	}
	dD = -32
	dE = G + 1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	if base.B2i32(e == dD)&base.B2i32(ay&dD != -96)|base.B2i32(e == -19)&base.B2i32(-97 < ay)|(base.B2i32(e == -16)&base.B2i32(ay < -112)|base.B2i32(e == -12)&base.B2i32(-113 < ay)) != 0 {
		goto g
	}
	dF = e & 255
	if uint32(e) <= 4294967231 {
		goto r
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	if -64 <= hc {
		goto g
	}
	if x == 2 {
		goto r
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(G+2))))
	if -65 < hd {
		goto g
	}
	if x == 3 {
		goto r
	}
	he = int32(*(*int8)(unsafe.Add(a, uint32(G+3))))
	if -65 < he {
		goto g
	}
	if x == 1 {
		d2 = dF
		d3 = aw
		d4 = ax
		goto be
	}
r:
	dG = -1
	dH = int32(int64(dG<<(uint(7-x)%32))^int64(dG)) & dF
	bs = x - 1
	dI = bs & 3
	if dI != 0 {
		goto bf
	}
	dQ = G
	bw = dH
	dR = bs
	dS = aw
	dT = ax
bg:
	dU = 2
	hg = *(*int32)(unsafe.Add(a, uint32(x<<(uint(dU)%32))+uint32(_consts[174])))
	if 3 <= uint32(x-dU) {
		goto bh
	}
	aA = bw
	T = dS
	aB = dT
bi:
	if base.B2i32(aB&67108832 == 864)|base.B2i32(uint32(aA) < uint32(hg)) != 0 {
		goto D
	}
	if 65536 <= uint32(T) {
		goto bj
	}
	d2 = aA
	d3 = T
	d4 = aB
be:
	d5 = 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(F+R<<(uint(d5)%32)))))
	if hl == d2&65535 {
		d8 = d5
		d9 = d3
		ea = d4
		goto E
	}
	aC = 0
s:
	if aC == 0 {
		goto d
	}
	goto e
ae:
	g9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ds = B << 1
	bl = 0
	if ds == bl {
		bp = bl
		goto F
	}
	bm = F
	bn = g9
	dt = ds
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if du == dv {
		goto bl
	}
	bp = du - dv
F:
	if bp == 0 {
		goto e
	}
	goto d
af:
	if B == 0 {
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	bj = g6
	dp = B
	bk = F
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if g7 != g8 {
		goto d
	}
	dq = 1
	dr = dp - dq
	if dr != 0 {
		bj = bj + dq
		dp = dr
		bk = bk + 2
		goto bm
	}
	goto e
bl:
	bo = 1
	dw = dt - bo
	if dw != 0 {
		bm = bm + bo
		bn = bn + bo
		dt = dw
		goto bk
	}
	bp = bl
	goto F
ba:
	aC = 1
	goto s
g:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	aC = by
	goto s
t:
	goto bp
G:
	ef = 1
	eg = eb + ef
	if uint32(eg) < uint32(av) {
		Q = eg
		R = ee
		aw = ec
		ax = ed
		goto bb
	}
	by = ef
	goto t
bc:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(F+R<<1))))
	if hb == e&65535 {
		eb = Q
		ec = aw
		ed = ax
		ee = R + 1
		goto G
	}
	aC = 0
	goto s
bd:
	if uint32(av) < uint32(Q+2) {
		goto bo
	}
	dB = -32
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G+1))))
	dC = -112
	if base.B2i32(e == dB)&base.B2i32(ag&dB != -96)|base.B2i32(e == -19)&base.B2i32(-97 < ag)|(base.B2i32(e == -16)&base.B2i32(ag < dC)|base.B2i32(e == -12)&base.B2i32(dC <= ag))|(base.B2i32(x == 3)|base.B2i32(-64 <= ag)) != 0 {
		goto g
	}
	if uint32(av) < uint32(Q+3) {
		goto bn
	}
	goto g
E:
	eb = dA - 1
	ec = d9
	ed = ea
	ee = d8 + R
	goto G
bj:
	if 1114111 < uint32(T) {
		goto D
	}
	d6 = 0
	d7 = R << 1
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(F+d7))))
	if hm != (int32(uint32(T)>>10)-10304)&65535 {
		by = d6
		goto t
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(d7+(F+2)))))
	if hn != (aA|56320)&57343 {
		by = d6
		goto t
	}
	d8 = 2
	d9 = T
	ea = aB
	goto E
bf:
	dJ = G
	bt = dH
	dK = bs
	dL = dI
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = bt << 6
	bu = 1
	bv = dJ + bu
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dN = dM | hf&63
	dO = dK - bu
	dP = dL - bu
	if dP != 0 {
		dJ = bv
		bt = dN
		dK = dO
		dL = dP
		goto bq
	}
	dQ = bv
	bw = dN
	dR = dO
	dS = dM
	dT = bt
	goto bg
bh:
	S = dQ + 4
	dV = bw
	dW = dR
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	az = 63
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(S-2))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(S-3))))
	bx = 6
	dX = hh&az | (hi&az|(dV<<12|hj&az<<(uint(bx)%32)))<<(uint(bx)%32)
	dY = dX << (uint(bx) % 32)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	dZ = dY | hk&az
	d0 = 4
	d1 = dW - d0
	if d1 != 0 {
		S = S + d0
		dV = dZ
		dW = d1
		goto br
	}
	aA = dZ
	T = dY
	aB = dX
	goto bi
c:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	iL = *(*int64)(unsafe.Add(a, uint32(u)))
	am = iL
	goto p
bs:
	u = c + 24
	goto c
ah:
	iK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bA = ei
	i = iK
	k = 1
	goto y
ai:
	em = el << (uint(32-hp) % 32)
	goto aj
ak:
	if H != ep {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	u = c + 24
	goto c
al:
	hr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fe = bB & 64
	ff = hr
	fg = hs
	goto ar
am:
	ah = H + 8
	goto an
ap:
	hI = *(*int32)(unsafe.Add(a, uint32(l4)))
	bO = 0
	if C == bO {
		bS = bO
		goto H
	}
	bP = ah
	bQ = hI
	fa = C
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if fb == fc {
		goto bu
	}
	bS = fb - fc
H:
	if bS != 0 {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	u = c + 24
	goto c
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	hw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ex + hw
	bE = 0
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if ey == bF {
		goto bv
	}
	aD = ey - bF
	U = 0
	aE = bE
	aF = bE
	aG = bE
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = U + bF
	f = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if 0 <= f {
		goto bx
	}
	ez = 255
	if uint32((base.I32_clz((f^-1)&ez)-29)&ez) <= 252 {
		goto h
	}
	y = base.I32_clz(f<<24 ^ -1)
	eA = U + y
	if uint32(aD) < uint32(eA) {
		goto by
	}
	eD = -32
	eE = I + 1
	aH = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	if base.B2i32(f == eD)&base.B2i32(aH&eD != -96)|base.B2i32(f == -19)&base.B2i32(-97 < aH)|(base.B2i32(f == -16)&base.B2i32(aH < -112)|base.B2i32(f == -12)&base.B2i32(-113 < aH)) != 0 {
		goto h
	}
	eF = f & 255
	if uint32(f) <= 4294967231 {
		goto u
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	if -64 <= hy {
		goto h
	}
	if y == 2 {
		goto u
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(I+2))))
	if -65 < hz {
		goto h
	}
	if y == 3 {
		goto u
	}
	hA = int32(*(*int8)(unsafe.Add(a, uint32(I+3))))
	if -65 < hA {
		goto h
	}
	if y == 1 {
		e2 = eF
		e3 = aF
		e4 = aG
		goto bz
	}
u:
	eG = -1
	eH = int32(int64(eG<<(uint(7-y)%32))^int64(eG)) & eF
	bG = y - 1
	eI = bG & 3
	if eI != 0 {
		goto bA
	}
	eQ = I
	bK = eH
	eR = bG
	eS = aF
	eT = aG
bB:
	eU = 2
	hC = *(*int32)(unsafe.Add(a, uint32(y<<(uint(eU)%32))+uint32(_consts[174])))
	if 3 <= uint32(y-eU) {
		goto bC
	}
	bM = bK
	aJ = eS
	bN = eT
bD:
	if base.B2i32(bN&67108832 == 864)|base.B2i32(uint32(bM) < uint32(hC)) != 0 {
		goto I
	}
	if 65536 <= uint32(aJ) {
		goto bE
	}
	e2 = bM
	e3 = aJ
	e4 = bN
bz:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aE))))
	if e2 == hH {
		goto bF
	}
	aj = 0
n:
	if aj == 0 {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	u = c + 24
	goto c
ao:
	et = c + 24
	if C == 0 {
		u = et
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l4)))
	bC = ht
	eu = C
	bD = ah
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if hu != hv {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	ev = 1
	ew = eu - ev
	if ew != 0 {
		bC = bC + 2
		eu = ew
		bD = bD + ev
		goto bG
	}
	u = et
	goto c
bv:
	aj = 1
	goto n
h:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	aj = 1
	goto n
J:
	e8 = 1
	e9 = e5 + e8
	if uint32(e9) < uint32(aD) {
		U = e9
		aE = aE + e8
		aF = e6
		aG = e7
		goto bw
	}
	goto bJ
bx:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aE))))
	if hx == f&255 {
		e5 = U
		e6 = aF
		e7 = aG
		goto J
	}
	aj = 0
	goto n
by:
	if uint32(aD) < uint32(U+2) {
		goto bI
	}
	eB = -32
	ai = int32(*(*int8)(unsafe.Add(a, uint32(I+1))))
	eC = -112
	if base.B2i32(f == eB)&base.B2i32(ai&eB != -96)|base.B2i32(f == -19)&base.B2i32(-97 < ai)|(base.B2i32(f == -16)&base.B2i32(ai < eC)|base.B2i32(f == -12)&base.B2i32(eC <= ai))|(base.B2i32(y == 3)|base.B2i32(-64 <= ai)) != 0 {
		goto h
	}
	if uint32(aD) < uint32(U+3) {
		goto bH
	}
	goto h
bF:
	e5 = eA - 1
	e6 = e3
	e7 = e4
	goto J
I:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	if 1114112 <= uint32(aJ) {
		goto I
	}
	aj = 0
	goto n
bA:
	eJ = I
	bH = eH
	eK = bG
	eL = eI
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = bH << 6
	bI = 1
	bJ = eJ + bI
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	eN = eM | hB&63
	eO = eK - bI
	eP = eL - bI
	if eP != 0 {
		eJ = bJ
		bH = eN
		eK = eO
		eL = eP
		goto bK
	}
	eQ = bJ
	bK = eN
	eR = eO
	eS = eM
	eT = bH
	goto bB
bC:
	V = eQ + 4
	eV = bK
	eW = eR
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	aI = 63
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(V-2))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(V-3))))
	bL = 6
	eX = hD&aI | (hE&aI|(eV<<12|hF&aI<<(uint(bL)%32)))<<(uint(bL)%32)
	eY = eX << (uint(bL) % 32)
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	eZ = eY | hG&aI
	e0 = 4
	e1 = eW - e0
	if e1 != 0 {
		V = V + e0
		eV = eZ
		eW = e1
		goto bL
	}
	bM = eZ
	aJ = eY
	bN = eX
	goto bD
bu:
	bR = 1
	fd = fa - bR
	if fd != 0 {
		bP = bP + bR
		bQ = bQ + bR
		fa = fd
		goto bt
	}
	bS = bO
	goto H
as:
	J = H + 8
	goto at
aw:
	fq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	hN = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fq + hN
	b0 = 0
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if fr == b1 {
		goto bM
	}
	aK = fr - b1
	W = 0
	X = b0
	aL = b0
	aM = b0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = W + b1
	g = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= g {
		goto bO
	}
	fs = 255
	if uint32((base.I32_clz((g^-1)&fs)-29)&fs) <= 252 {
		goto i
	}
	z = base.I32_clz(g<<24 ^ -1)
	ft = W + z
	if uint32(aK) < uint32(ft) {
		goto bP
	}
	fw = -32
	fx = K + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if base.B2i32(g == fw)&base.B2i32(aN&fw != -96)|base.B2i32(g == -19)&base.B2i32(-97 < aN)|(base.B2i32(g == -16)&base.B2i32(aN < -112)|base.B2i32(g == -12)&base.B2i32(-113 < aN)) != 0 {
		goto i
	}
	fy = g & 255
	if uint32(g) <= 4294967231 {
		goto v
	}
	hP = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if -64 <= hP {
		goto i
	}
	if z == 2 {
		goto v
	}
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(K+2))))
	if -65 < hQ {
		goto i
	}
	if z == 3 {
		goto v
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(K+3))))
	if -65 < hR {
		goto i
	}
	if z == 1 {
		fV = fy
		fW = aL
		fX = aM
		goto bQ
	}
v:
	fz = -1
	fA = int32(int64(fz<<(uint(7-z)%32))^int64(fz)) & fy
	b2 = z - 1
	fB = b2 & 3
	if fB != 0 {
		goto bR
	}
	fJ = K
	b6 = fA
	fK = b2
	fL = aL
	fM = aM
bS:
	fN = 2
	hT = *(*int32)(unsafe.Add(a, uint32(z<<(uint(fN)%32))+uint32(_consts[174])))
	if 3 <= uint32(z-fN) {
		goto bT
	}
	aP = b6
	Z = fL
	aQ = fM
bU:
	if base.B2i32(aQ&67108832 == 864)|base.B2i32(uint32(aP) < uint32(hT)) != 0 {
		goto K
	}
	if 65536 <= uint32(Z) {
		goto bV
	}
	fV = aP
	fW = Z
	fX = aQ
bQ:
	fY = 1
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(J+X<<(uint(fY)%32)))))
	if hY == fV&65535 {
		f1 = fY
		f2 = fW
		f3 = fX
		goto L
	}
	aR = 0
w:
	if aR == 0 {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	goto bs
au:
	hM = *(*int32)(unsafe.Add(a, uint32(l4)))
	fl = C << 1
	bV = 0
	if fl == bV {
		bZ = bV
		goto M
	}
	bW = J
	bX = hM
	fm = fl
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if fn == fo {
		goto bX
	}
	bZ = fn - fo
M:
	if bZ != 0 {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	u = c + 24
	goto c
av:
	fh = c + 24
	if C == 0 {
		u = fh
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	bT = J
	fi = C
	bU = hJ
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if hK != hL {
		n = q
		j = h
		o = k
		p = r
		l = i
		goto b
	}
	fj = 1
	fk = fi - fj
	if fk != 0 {
		bT = bT + 2
		fi = fk
		bU = bU + fj
		goto bY
	}
	u = fh
	goto c
bX:
	bY = 1
	fp = fm - bY
	if fp != 0 {
		bW = bW + bY
		bX = bX + bY
		fm = fp
		goto bW
	}
	bZ = bV
	goto M
bM:
	aR = 1
	goto w
i:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	aR = b8
	goto w
x:
	goto b1
N:
	f8 = 1
	f9 = f4 + f8
	if uint32(f9) < uint32(aK) {
		W = f9
		X = f7
		aL = f5
		aM = f6
		goto bN
	}
	b8 = f8
	goto x
bO:
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(J+X<<1))))
	if hO == g&65535 {
		f4 = W
		f5 = aL
		f6 = aM
		f7 = X + 1
		goto N
	}
	aR = 0
	goto w
bP:
	if uint32(aK) < uint32(W+2) {
		goto b0
	}
	fu = -32
	ak = int32(*(*int8)(unsafe.Add(a, uint32(K+1))))
	fv = -112
	if base.B2i32(g == fu)&base.B2i32(ak&fu != -96)|base.B2i32(g == -19)&base.B2i32(-97 < ak)|(base.B2i32(g == -16)&base.B2i32(ak < fv)|base.B2i32(g == -12)&base.B2i32(fv <= ak))|(base.B2i32(z == 3)|base.B2i32(-64 <= ak)) != 0 {
		goto i
	}
	if uint32(aK) < uint32(W+3) {
		goto bZ
	}
	goto i
L:
	f4 = ft - 1
	f5 = f2
	f6 = f3
	f7 = f1 + X
	goto N
bV:
	if 1114111 < uint32(Z) {
		goto K
	}
	fZ = 0
	f0 = X << 1
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(J+f0))))
	if hZ != (int32(uint32(Z)>>10)-10304)&65535 {
		b8 = fZ
		goto x
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(f0+(J+2)))))
	if h0 != (aP|56320)&57343 {
		b8 = fZ
		goto x
	}
	f1 = 2
	f2 = Z
	f3 = aQ
	goto L
bR:
	fC = K
	b3 = fA
	fD = b2
	fE = fB
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = b3 << 6
	b4 = 1
	b5 = fC + b4
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	fG = fF | hS&63
	fH = fD - b4
	fI = fE - b4
	if fI != 0 {
		fC = b5
		b3 = fG
		fD = fH
		fE = fI
		goto b2
	}
	fJ = b5
	b6 = fG
	fK = fH
	fL = fF
	fM = b3
	goto bS
bT:
	Y = fJ + 4
	fO = b6
	fP = fK
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(Y-1))))
	aO = 63
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(Y-2))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(Y-3))))
	b7 = 6
	fQ = hU&aO | (hV&aO|(fO<<12|hW&aO<<(uint(b7)%32)))<<(uint(b7)%32)
	fR = fQ << (uint(b7) % 32)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	fS = fR | hX&aO
	fT = 4
	fU = fP - fT
	if fU != 0 {
		Y = Y + fT
		fO = fS
		fP = fU
		goto b3
	}
	aP = fS
	Z = fR
	aQ = fQ
	goto bU
aI:
	h4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(h4)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto j
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6<<2)+uint32(_consts[149])))
	m.StepsLeft = b - 1
	Fn3508(m, h5, v, h7)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aZ = h8
	goto k
aJ:
	gh = gf
	goto aK
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(gi)+76))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cb
	if cb != 0 {
		goto b4
	}
b5:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(gk)
	gl = gk
	goto aM
b4:
	gj = 0
	m.StepsLeft = b - 1
	Fn1154(m, cb, 8495374, gj, A+8, 31, gj)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	gq = 0
	m.StepsLeft = b - 1
	Fn10874(m, gq, gq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gm = cc + 32
	goto aO
aP:
	gn = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(gn)+3444))
	if ik == 0 {
		goto b6
	}
	il = *(*int32)(unsafe.Add(a, uint32(gn)+3440))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.StepsLeft = b - 1
	Fn3524(m, im, b9)
	a = m.M
	b = m.StepsLeft
	in = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gp = in
	goto aQ
ay:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	t = s + 8
	goto aA
aB:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gt = iy - 48
	gu = gt & 255
	if 9 < uint32(gu) {
		goto a
	}
	if gu != 0 {
		goto b7
	}
	if L == 1 {
		goto aD
	}
	goto a
b7:
	cf = gt & 255
	if uint32(L) < 2 {
		ac = cf
		goto l
	}
	gv = t + L
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	gw = iz - 48
	if 9 < uint32(gw&255) {
		goto b8
	}
	gy = gw
	aU = cf
	aa = t + 2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = gy & 255
	ch = cg + aU*10
	if uint32(gv) <= uint32(aa) {
		aV = aU
		ci = aa
		cj = ch
		ck = cg
		goto O
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	gz = iA - 48
	if uint32(gz&255) <= 9 {
		gy = gz
		aU = ch
		aa = aa + 1
		goto b9
	}
	aV = aU
	ci = aa
	cj = ch
	ck = cg
O:
	if ci != gv {
		goto a
	}
	gA = 429496729
	if base.B2i32(aV == gA)&base.B2i32(uint32(ck) < 5)|base.B2i32(uint32(aV) < uint32(gA)) != 0 {
		ac = cj
		goto l
	}
	goto a
b8:
	gx = 0
	aV = gx
	ci = t + 1
	cj = cf
	ck = gx
	goto O
aC:
	if uint32(L) < 2 {
		ac = aW
		goto l
	}
	gC = t + L<<1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if 9 < uint32((gD-48)&65535) {
		goto ca
	}
	gF = gD
	aX = aW
	ab = t + 4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = gF & 15
	cm = cl + aX*10
	if uint32(gC) <= uint32(ab) {
		aY = aX
		cn = ab
		co = cm
		cp = cl
		goto P
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32((gG-48)&65535) <= 9 {
		gF = gG
		aX = cm
		ab = ab + 2
		goto cb
	}
	aY = aX
	cn = ab
	co = cm
	cp = cl
P:
	if cn != gC {
		goto a
	}
	gH = 429496729
	if base.B2i32(aY == gH)&base.B2i32(uint32(cp) < 5)|base.B2i32(uint32(aY) < uint32(gH)) != 0 {
		ac = co
		goto l
	}
	goto a
ca:
	gE = 0
	aY = gE
	cn = t + 2
	co = aW
	cp = gE
	goto P
aE:
	iD = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	gJ = iD
	goto aF
aG:
	m.StepsLeft = b - 1
	iE = Fn6719(m, l1, c, c+24)
	a = m.M
	b = m.StepsLeft
	if iE != 0 {
		aZ = s
		goto k
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aH
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cM, c, aV, aW, j, k, aX, aY, cN, F, T, aZ, a0, cO, a1 int32
	var cP, cQ, cR, a2, cS, cT, U, a3, cU, cV, cW, a4, cX, cY, a5, a6 int32
	var a7, V, a8, a9, ba, cZ, W, X, bb, Y, G, c0, bc, bd, be, Z int32
	var bf, H, e, bg, c1, c2, c3, bh, c4, d, c5, c6, I, J, bi, c7 int32
	var c8, aa, c9, da, ab, ac, bj, ad, ae, db, bk, dc, bl, dd, bm, de int32
	var bn, bo, df, dg, bp, dh, bq, di, br, dj, dk, bs, dl, bt, dm, bu int32
	var dn, do, bv, dp, bw, dq, bx, dr, ds, by, dt, bz, du, bA, bB, dv int32
	var af, dw, bC, dx, dy, x, dz, dA, K, dB, y, g, dC, bD, dD, bE int32
	var dE, bF, bG, bH, dF, dG, bI, bJ, ag, bK, bL, bM, bN, dH, L, N int32
	var O, bO, ah, dI, l, n, bP, bQ, ai, dJ, bR, dK, aj, bS, dL, bT int32
	var ak, dM, bU, bV, bW, bX, al, dN, bY, dO, bZ, b0, b1, o, am, b2 int32
	var b3, b4, b5, p, dP, P, dQ, dR, b6, dS, dT, an, dU, dV, b7, dW int32
	var ao, b8, b9, Q, dX, dY, ca, dZ, ap, cb, d0, q, aq, f, d1, cc int32
	var d2, ar, d3, d4, cd, d5, d6, d7, as, d8, d9, ce, cf, cg, ea, r int32
	var s, at, ch, au, av, ci, cj, aw, ck, ax, ay, az, aA, cl, cm, z int32
	var eb, cn, aB, ec, co, cp, ed, t, u, aC, cq, aD, aE, cr, cs, aF int32
	var ct, aG, aH, aI, aJ, cu, cv, A, ee, cw, aK, ef, cx, cy, eg, cz int32
	var eh, v, w, aL, cA, aM, aN, cB, cC, aO, cD, aP, aQ, aR, aS, cE int32
	var cF, B, ei, cG, aT, ej, cH, h, ek, C, cI, el, R, em, i, en int32
	var aU, eo, ep, D, cJ, cK int32
	var cL, S, eq, er, es, et, eu, ev, ew int64
	_ = c0
	E = 0
	cM = m.G0
	c = cM - 160
	m.G0 = c
	cL = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cL
	aV = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	aW = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cL
	j = c + 48
	k = c + 4
	aX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY != 0 {
		goto B
	}
	W = E
	X = E
	bb = aX
C:
	Y = 7
	S = base.I64_extend_i32_s(W) * 100
	G = base.I32_wrap_i64(S)
	c0 = base.B2i32(base.I32_wrap_i64(int64(uint64(S)>>32)) != G>>31)
	if base.I32_wrap_i64(int64(uint64(S)>>32)) != G>>31 {
		goto D
	}
	bc = 0
E:
	if W < 0 {
		goto F
	}
	bd = bc
G:
	if bb != 0 {
		goto H
	}
	be = 7
I:
	if base.I32_wrap_i64(int64(uint64(S)>>32)) != G>>31 {
		goto J
	}
	Z = G
K:
	if base.B2i32(Z < 0)^base.B2i32(Z+X < X) != 0 {
		goto L
	}
	bf = be
M:
	H = bf
s:
	if H&1 != 0 {
		D = H
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto N
	}
O:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = m.G0
	d = c4 - 272
	m.G0 = d
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg < c5 {
		goto c
	}
	if e == 0 {
		goto P
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c6 != 1179407188 {
		goto Q
	}
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+212)) = uint16(I)
	J = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = J
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = J
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = J
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	m.StepsLeft = b - 1
	c7 = Fn10792(m, c2, c3, bh, d+16, d+12, c)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8 <= bi {
		goto R
	}
S:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab == 0 {
		goto t
	}
	ac = ab - 4
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bj != 0 {
		goto T
	}
U:
	if ac == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 25837860
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+212)))
	if df&4 == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+224))
	bp = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dh - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bq != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+224))
	br = di - 4
	if br == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 25837860
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if dj&4 == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+160))
	bs = dk - 4
	dl = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dl - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+160))
	bu = dm - 4
	if bu == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if dn&4 == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bv = do - 4
	dp = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dp - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+96))
	bx = dq - 4
	if bx == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if dr&4 == 0 {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+32))
	by = ds - 4
	dt = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dt - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = du - 4
	if bA == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 272
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB <= 0 {
		goto V
	}
	if bB == 7 {
		goto W
	}
	ap = 5
X:
	if e != 0 {
		i = ap
		goto a
	}
	D = ap
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW != cJ {
		goto Y
	}
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aV != cK {
		goto aa
	}
ab:
	m.G0 = c + 160
	m.StepsLeft = b
	return D
B:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = cN
	T = E
	aZ = aX
	a0 = aY << 3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a1 == cP {
		goto ad
	}
	a2 = a1
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(cS+a2<<2))) = cO
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cT + 1
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a3 == cU {
		goto af
	}
	a4 = a3
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(cX+a4<<2))) = U
	cY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cY + 1
	a5 = 0
	a6 = U + T
	a7 = base.B2i32(U < a5) ^ base.B2i32(a6 < T)
	if a7 != 0 {
		goto ah
	}
	V = a6
ai:
	a8 = base.B2i32(a7 == 0) & aZ
	a9 = 8
	ba = a0 - a9
	if ba != 0 {
		F = F + a9
		T = V
		aZ = a8
		a0 = ba
		goto ac
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = cZ
	X = V
	bb = a8
	goto C
ad:
	m.StepsLeft = b - 1
	cQ = Fn3515(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
		a2 = cR
		goto ae
	}
	H = 5
	goto s
af:
	m.StepsLeft = b - 1
	cV = Fn3515(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
		a4 = cW
		goto ag
	}
	H = 5
	goto s
ah:
	V = a5
	goto ai
D:
	bc = Y
	goto E
F:
	bd = Y
	goto G
H:
	be = bd
	goto I
J:
	Z = 0
	goto K
L:
	bf = Y
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 115964116992
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25885320
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1179407188
	*(*int32)(unsafe.Add(a, uint32(e))) = 1430672896
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 12
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto c
R:
	m.StepsLeft = b - 1
	Fn9678(m, d, c1, c7, bh, c)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aa != 0 {
		goto aj
	}
ak:
	eq = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eq
	goto S
aj:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	ad = bj << 6
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + ab
	*(*int32)(unsafe.Add(a, uint32(ae+-64))) = 25837860
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ae-60))))
	if db&4 == 0 {
		goto m
	}
	bk = ae - 48
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dc - 4
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	bn = de - 4
	if bn == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
m:
	bo = ad + -64
	if bo != 0 {
		ad = bo
		goto al
	}
	goto U
a:
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if en != 1179407188 {
		D = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25885320
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aU != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	D = i
	goto e
ao:
	cb = 0
	d0 = m.G0
	q = d0 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cb
	aq = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = b - 1
	f = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto u
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	cc = 0
	if base.B2i32(d1&3 == cc)|base.B2i32(aq == cc) != 0 {
		goto u
	}
	base.MemoryFill(m, f, int32(0), aq)
u:
	if f == 0 {
		goto ap
	}
	d2 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(f))) = 1430472192
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	if e == 0 {
		goto aq
	}
	ar = cb
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d3 != 1430672896 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d4 != 1430472192 {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	m.StepsLeft = b - 1
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, cd, f+8, q+12)
	a = m.M
	b = m.StepsLeft
	as = 5
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 < d8 {
		h = as
		goto b
	}
	if d7 == 0 {
		goto au
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d9 != 1430472192 {
		C = as
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if base.B2i32(uint32(ce) <= uint32(ar)) == 0 {
		goto av
	}
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cp == ed {
		goto ax
	}
	cw = cp
ay:
	aK = cw + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aK
	if aK == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l3)))
	cx = ef + aK<<3
	*(*int32)(unsafe.Add(a, uint32(cx-4))) = cf
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(cx-8))) = cy
	eg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if eg <= cy {
		ar = cf
		goto ar
	}
	h = 5
b:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if ek != 1430472192 {
		C = h
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	C = h
f:
	m.G0 = q + 16
	i = C
	goto a
V:
	if e == 0 {
		goto az
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv != 1179407188 {
		i = 5
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if dw != 1430672896 {
		i = 5
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(bC)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32, int32, int32))(m, c+96, bC, c+92)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+100)))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < dz {
		y = af
		g = E
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if x < 0 {
		goto aA
	}
	K = x >> 5
aB:
	if x&17 != 0 {
		y = af
		g = K
		goto o
	}
	if x&2 != 0 {
		goto aC
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	y = dB
	g = K
o:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	if x&4 == 0 {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bD = dC - 4
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dD - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bF = dE - 4
	if bF == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
p:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < bG {
		goto aD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(dF) < uint32(g) {
		goto aE
	}
	if g == 0 {
		goto v
	}
aF:
	if y != 0 {
		goto aG
	}
	am = 2
aH:
	b2 = 3
	b3 = g & b2
	b4 = 0
	if uint32(b2) <= uint32(g-1) {
		goto aI
	}
	b8 = b4
aJ:
	b9 = b3
	Q = b8 << 1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(Q+am))))
	*(*uint16)(unsafe.Add(a, uint32(dX+Q))) = uint16(dY)
	ca = b9 - 1
	if ca != 0 {
		b9 = ca
		Q = Q + 2
		goto aK
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dZ == 1179407188 {
		goto ao
	}
	i = 5
	goto a
az:
	D = 3
	goto e
aA:
	K = dA
	goto aB
aC:
	y = c + 102
	g = K
	goto o
aD:
	if bG == 7 {
		goto aL
	}
	bH = 5
aM:
	i = bH
	goto a
aL:
	bH = 3
	goto aM
aE:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bI = g - dG
	if bI != 1 {
		goto aN
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L == l2+16 {
		goto aO
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto aP
	}
	if 536870911 < uint32(N) {
		goto q
	}
	O = 1
	bO = N << 2
	l = N<<(uint(O)%32) | base.B2i32(uint32(O) < uint32(O<<(uint(0-base.I32_clz(bO-O))%32)-bO))
	n = L
r:
	if l2+16 == n {
		goto aQ
	}
	bV = 1
	bW = l << (uint(bV) % 32)
	m.StepsLeft = b - 1
	bX = Fn1064(m, n, bW)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		b0 = bX
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al&1 == 0 {
		goto aR
	}
	bY = al & -2
	dO = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	m.StepsLeft = b - 1
	bZ = Fn5610(m, dO, 2, bW, n, bY)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		b0 = bZ
		goto w
	}
	o = 0
d:
	if o != 0 {
		goto aF
	}
	i = 3
	goto a
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah&1 != 0 {
		goto aS
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+74)) = uint8(dI)
	o = 0
	goto d
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = bJ + bI
	if base.B2i32(uint32(ag) < uint32(bJ))|base.B2i32(536870911 < uint32(ag)) != 0 {
		goto q
	}
	bK = 0
	bL = 1
	bM = (bK - base.I32_clz(ag<<(uint(bL)%32)-bL)) & 31
	if bM == bK {
		goto q
	}
	bN = 1
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = int32(uint32(bN<<(uint(bM)%32)) >> (uint(bN) % 32))
	n = dH
	goto r
aO:
	l = 64
	n = L
	goto r
aP:
	l = 1
	n = L
	goto r
aS:
	m.StepsLeft = b - 1
	Fn6732(m, ah&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto d
x:
	o = b1
	goto d
aQ:
	bP = l << 1
	m.StepsLeft = b - 1
	bQ = Fn1061(m, bP)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto aT
	}
	bT = n
	ak = bQ
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bU = dM << 1
	if bU != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	o = 1
	goto d
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai&1 == 0 {
		goto aX
	}
	bR = ai & -2
	dK = *(*int32)(unsafe.Add(a, uint32(bR)+112))
	aj = 0
	m.StepsLeft = b - 1
	bS = Fn5610(m, dK, aj, bP, aj, bR)
	a = m.M
	b = m.StepsLeft
	if bS == aj {
		b1 = 0
		goto x
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bT = dL
	ak = bS
	goto aU
aX:
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(dJ)
	o = 0
	goto d
aV:
	base.MemoryCopy(m, ak, bT, bU)
	goto aW
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b0
	b1 = bV
	goto x
aR:
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+73)) = uint8(dN)
	o = 0
	goto d
aG:
	am = y
	goto aH
aI:
	b5 = b4
	p = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = p + am
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(dP+p))) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = 2
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(P+b6))))
	*(*uint16)(unsafe.Add(a, uint32(dR+p+b6))) = uint16(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = 4
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(P+an))))
	*(*uint16)(unsafe.Add(a, uint32(dT+p+an))) = uint16(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = 6
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(P+b7))))
	*(*uint16)(unsafe.Add(a, uint32(dV+p+b7))) = uint16(dW)
	ao = b5 + an
	if g&-4 != ao {
		b5 = ao
		p = p + 8
		goto aY
	}
	if b3 == 0 {
		goto v
	}
	b8 = ao
	goto aJ
W:
	ap = 3
	goto X
n:
	cI = 0
	el = m.G0
	R = el - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R))) = cI
	m.StepsLeft = b - 1
	em = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = em
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	C = 5
	goto f
aq:
	h = 5
	goto b
au:
	if uint32(ar) < uint32(g) {
		goto aZ
	}
a0:
	h = 0
	goto b
as:
	h = 5
	goto b
at:
	C = 5
	goto f
av:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cg == ea {
		goto a1
	}
	cn = cg
a2:
	aB = cn + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aB
	if aB == 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	co = ec + aB<<3
	*(*int32)(unsafe.Add(a, uint32(co-4))) = ce
	*(*int32)(unsafe.Add(a, uint32(co-8))) = 1
	goto aw
a1:
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != l3+12 {
		goto a3
	}
	m.StepsLeft = b - 1
	at = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto a4
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ch != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = at
	z = 1
g:
	if z == 0 {
		goto a7
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cn = eb
	goto a2
y:
	m.StepsLeft = b - 1
	ay = Fn1061(m, ax<<3)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto a8
	}
	if s != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	z = 1
	goto g
bb:
	aw = 1
	ck = s << 4
	ax = s<<(uint(aw)%32) | base.B2i32(7 < uint32(aw<<(uint(0-base.I32_clz(ck-aw))%32)-ck))
	goto y
a3:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s == 0 {
		ax = 1
		goto y
	}
	if uint32(s) <= 134217727 {
		goto bb
	}
	z = 0
	goto g
a4:
	z = 0
	goto g
a5:
	au = at
	av = r
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = er
	ci = 8
	cj = av + ci
	if uint32(cj) < uint32(r+ch<<3) {
		au = au + ci
		av = cj
		goto bc
	}
	goto a6
a8:
	z = 0
	goto g
a9:
	az = r
	aA = ay
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = es
	cl = 8
	cm = az + cl
	if uint32(cm) < uint32(r+s<<3) {
		az = cm
		aA = aA + cl
		goto bd
	}
	goto ba
a7:
	h = 5
	goto b
ax:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t != l3+12 {
		goto be
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto bf
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cq != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
	A = 1
h:
	if A == 0 {
		goto bi
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cw = ee
	goto ay
z:
	m.StepsLeft = b - 1
	aH = Fn1061(m, aG<<3)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto bj
	}
	if u != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l3))) = aH
	A = 1
	goto h
bm:
	aF = 1
	ct = u << 4
	aG = u<<(uint(aF)%32) | base.B2i32(7 < uint32(aF<<(uint(0-base.I32_clz(ct-aF))%32)-ct))
	goto z
be:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if u == 0 {
		aG = 1
		goto z
	}
	if uint32(u) <= 134217727 {
		goto bm
	}
	A = 0
	goto h
bf:
	A = 0
	goto h
bg:
	aD = aC
	aE = t
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = et
	cr = 8
	cs = aE + cr
	if uint32(cs) < uint32(t+cq<<3) {
		aD = aD + cr
		aE = cs
		goto bn
	}
	goto bh
bj:
	A = 0
	goto h
bk:
	aI = t
	aJ = aH
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = eu
	cu = 8
	cv = aI + cu
	if uint32(cv) < uint32(t+u<<3) {
		aI = cv
		aJ = aJ + cu
		goto bo
	}
	goto bl
bi:
	h = 5
	goto b
aZ:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz == eh {
		goto bp
	}
	cG = cz
bq:
	aT = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aT
	if aT == 0 {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l3)))
	cH = ej + aT<<3
	*(*int32)(unsafe.Add(a, uint32(cH-4))) = g
	*(*int32)(unsafe.Add(a, uint32(cH-8))) = 1
	goto a0
bp:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v != l3+12 {
		goto br
	}
	m.StepsLeft = b - 1
	aL = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto bs
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cA != 0 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	B = 1
i:
	if B == 0 {
		h = as
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cG = ei
	goto bq
A:
	m.StepsLeft = b - 1
	aQ = Fn1061(m, aP<<3)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto bv
	}
	if w != 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ
	B = 1
	goto i
by:
	aO = 1
	cD = w << 4
	aP = w<<(uint(aO)%32) | base.B2i32(7 < uint32(aO<<(uint(0-base.I32_clz(cD-aO))%32)-cD))
	goto A
br:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w == 0 {
		aP = 1
		goto A
	}
	if uint32(w) <= 134217727 {
		goto by
	}
	B = 0
	goto i
bs:
	B = 0
	goto i
bt:
	aM = aL
	aN = v
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = ev
	cB = 8
	cC = aN + cB
	if uint32(cC) < uint32(v+cA<<3) {
		aM = aM + cB
		aN = cC
		goto bz
	}
	goto bu
bv:
	B = 0
	goto i
bw:
	aR = v
	aS = aQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = ew
	cE = 8
	cF = aR + cE
	if uint32(cF) < uint32(v+w<<3) {
		aR = cF
		aS = aS + cE
		goto bA
	}
	goto bx
am:
	eo = *(*int32)(unsafe.Add(a, uint32(aU)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.StepsLeft = b - 1
	m.T0[ep].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	goto an
Y:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, hr, c, dl, hs, ht, dm, hu, hv, hw, dn, hx, hy, hz, do, hA int32
	var dp, hB, dq, hC, dr, hD, ds, hE, dt, hF, bc, hG, du, hH, dv, hI int32
	var bd, hJ, dw, hK, hL, u, hM, dx, hN, dy, hO, v, w, be, dz, bf int32
	var hP, x, bg, y, bh, hQ, z, dA, hR, dB, hS, bi, A, dC, B, C int32
	var dD, dE, bj, hT, D, dF, hU, dG, hV, bk, bl, hW, E, F, dH, dI int32
	var dJ, hX, dK, bm, bn, g, hY, dL, bo, hZ, dM, h0, h1, h2, dN, h3 int32
	var G, H, bp, dO, bq, h4, I, br, J, bs, h5, K, dP, h6, dQ, h7 int32
	var bt, L, dR, N, O, dS, dT, bu, h8, P, dU, h9, dV, ia, bv, bw int32
	var ib, Q, R, dW, dX, dY, ic, dZ, bx, by, h, id, d0, d1, bz, ie int32
	var d2, ig, d3, bA, bB, d4, bC, i, d5, d6, bD, d7, d8, d9, ea, eb int32
	var ih, ec, ed, ii, ee, ij, bE, bF, ik, ef, il, S, T, bG, eg, bH int32
	var im, U, bI, V, bJ, in, W, eh, io, ei, ip, bK, X, ej, Y, Z int32
	var ek, el, bL, iq, aa, em, ir, en, is, bM, bN, it, ab, ac, eo, ep int32
	var eq, iu, er, bO, bP, j, iv, es, bQ, iw, et, ix, iy, bR, bS, bT int32
	var eu, bU, k, ev, ew, bV, ex, ey, ez, eA, eB, iz, eC, eD, iA, eE int32
	var iB, bW, bX, iC, eF, iD, ad, ae, bY, eG, bZ, iE, af, b0, ag, b1 int32
	var iF, ah, eH, iG, eI, iH, b2, ai, eJ, aj, ak, eK, eL, b3, iI, al int32
	var eM, iJ, eN, iK, b4, b5, iL, am, an, eO, eP, eQ, iM, eR, b6, b7 int32
	var l, iN, eS, b8, iO, eT, iP, iQ, eU, eV, ao, eW, iR, eX, iS, iT int32
	var iU, eY, eZ, b9, iV, e0, ca, e1, e2, iW, e3, e4, cb, e5, e6, cc int32
	var n, e7, e8, cd, e9, fa, fb, fc, fd, iX, fe, ff, iY, fg, iZ, ce int32
	var cf, i0, fh, i1, ap, aq, cg, fi, ch, i2, ar, ci, as, cj, i3, at int32
	var fj, i4, fk, i5, ck, au, fl, av, aw, fm, fn, cl, i6, ax, fo, i7 int32
	var fp, i8, cm, cn, i9, ay, az, fq, fr, fs, ja, ft, co, cp, o, jb int32
	var fu, cq, jc, fv, jd, je, fw, fx, aA, fy, jf, fz, jg, jh, ji, fA int32
	var fB, cr, jj, fC, cs, fD, fE, jk, jl, ct, cu, fF, cv, p, fG, fH int32
	var cw, fI, fJ, fK, fL, fM, jm, fN, fO, jn, fP, jo, cx, cy, jp, fQ int32
	var jq, aB, aC, cz, fR, cA, jr, aD, cB, aE, cC, js, aF, fS, jt, fT int32
	var ju, cD, aG, fU, aH, aI, fV, fW, cE, jv, aJ, fX, jw, fY, jx, cF int32
	var cG, jy, aK, aL, fZ, f0, f1, jz, f2, cH, cI, q, jA, f3, f4, cJ int32
	var jB, f5, cK, f6, jC, jD, f7, aM, f8, jE, f9, jF, jG, jH, ga, gb int32
	var cL, jI, gc, cM, gd, ge, jJ, jK, gf, aN, gg, jL, gh, jM, jN, jO int32
	var gi, gj, cN, jP, gk, cO, gl, gm, jQ, jR, gn, aO, gp, jS, gq, jT int32
	var jU, jV, gr, gs, cP, jW, gt, cQ, gu, gv, jX, jY, gw, cR, gx, gy int32
	var cS, r, gz, gA, cT, gB, gC, gD, gE, gF, jZ, gG, gH, j0, gI, j1 int32
	var cU, cV, j2, gJ, j3, aP, aQ, cW, gK, cX, j4, aR, cY, aS, cZ, j5 int32
	var aT, gL, j6, gM, j7, c0, aU, gN, aV, aW, gO, gP, c1, j8, aX, gQ int32
	var j9, gR, ka, c2, c3, kb, aY, aZ, gS, gT, gU, kc, gV, c4, c5, s int32
	var kd, gW, gX, c6, ke, gY, c7, gZ, kf, kg, kh, e, ki, g0, a0, a1 int32
	var c8, g1, c9, kj, a2, da, a3, db, kk, a4, g2, kl, g3, km, dc, a5 int32
	var g4, a6, a7, g5, g6, dd, kn, a8, g7, ko, g8, kp, de, df, kq, a9 int32
	var ba, g9, ha, hb, kr, hc, dg, dh, t, ks, hd, di, he, kt, hf, ku int32
	var hg, d, hh, kv, bb, kw int32
	var dj, hi, dk, hj, hk, hl, hm, hn, ho, hp, hq, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	f = 0
	hr = m.G0
	c = hr - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l2
	m.StepsLeft = b - 1
	dl = Fn7460(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	if dl == f {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn7567(m, c+24, dl)
	a = m.M
	b = m.StepsLeft
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch hs {
	case 0:
		goto ao
	default:
	case 2:
		goto ap
	case 4:
		goto aq
	case 6:
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hh = 0
	kv = m.G0
	bb = kv - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(bb))) = hh
	m.StepsLeft = b - 1
	kw = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = kw
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585558
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8595131
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601342
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
ao:
	dj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	hv = base.B2i32(dj&1095216660480 == 0)
	if hv == 0 {
		goto au
	}
av:
	hi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dn = base.I32_wrap_i64(int64(uint64(hi) >> 32))
	if dn&255 != 0 {
		goto aw
	}
ax:
	dk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	hy = base.B2i32(dk&1095216660480 == 0)
	if hy == 0 {
		goto ay
	}
az:
	hj = *(*int64)(unsafe.Add(a, uint32(c)+48))
	do = base.I32_wrap_i64(int64(uint64(hj) >> 32))
	if do&255 != 0 {
		goto aA
	}
aB:
	hk = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dp = base.B2i32(hk&1095216660480 == 0)
	if dp == 0 {
		goto aC
	}
aD:
	hl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	dq = base.I32_wrap_i64(int64(uint64(hl) >> 32))
	if dq&255 != 0 {
		goto aE
	}
aF:
	hm = *(*int64)(unsafe.Add(a, uint32(c)+72))
	dr = base.I32_wrap_i64(int64(uint64(hm) >> 32))
	if dr&255 != 0 {
		goto aG
	}
aH:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+80))
	ds = base.I32_wrap_i64(int64(uint64(hn) >> 32))
	if ds&255 != 0 {
		goto aI
	}
aJ:
	ho = *(*int64)(unsafe.Add(a, uint32(c)+88))
	dt = base.I32_wrap_i64(int64(uint64(ho) >> 32))
	if dt&255 != 0 {
		goto aK
	}
aL:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	if 256 <= uint32(bc) {
		goto aM
	}
aN:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+100))
	du = base.B2i32(hp&1095216660480 == 0)
	if du == 0 {
		goto aO
	}
aP:
	hq = *(*int64)(unsafe.Add(a, uint32(c)+108))
	dv = base.I32_wrap_i64(int64(uint64(hq) >> 32))
	if dv&255 != 0 {
		goto aQ
	}
aR:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+116)))
	if 256 <= uint32(bd) {
		goto aS
	}
aT:
	if du == 0 {
		goto aU
	}
aV:
	if 256 <= uint32(bc) {
		goto aW
	}
	if l3 == 0 {
		goto q
	}
aX:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[158])))
	if dp == 0 {
		goto aY
	}
	bR = d3
aZ:
	if dj&1095216660480 == 0 {
		goto a0
	}
	bS = base.I32_wrap_i64(dj)
	if 3 <= uint32(bS) {
		goto p
	}
	bT = 0
	eu = 2
	bU = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(eu)%32))+uint32(_consts[176])))
	k = bS | 4
	if uint32(k) <= uint32(eu) {
		goto a1
	}
	if uint32(k) < 1073741823 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iz + eC
	eD = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eD)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iA - eC
	bX = eD
a2:
	if bX == 0 {
		d = bT
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bR)+488))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eF == iD {
		goto a3
	}
	eS = eF
a4:
	b8 = eS + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b8
	if b8 == 0 {
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eT = iO + b8<<4
	*(*int32)(unsafe.Add(a, uint32(eT-8))) = iC
	*(*int64)(unsafe.Add(a, uint32(eT-16))) = base.I64_extend_i32_u(bX) | -489626271744
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[158])))
	eU = iQ
a5:
	if dn&255 == 0 {
		goto a6
	}
	switch base.I32_wrap_i64(hi) {
	case 0:
		goto a7
	case 1:
		eV = 8422652
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if l0 != 0 {
		goto a8
	}
a9:
	d = f
	goto a
aq:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
ap:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
a8:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ht + dm
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hu - dm
	goto a9
au:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(hw)
	goto av
aw:
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hx)
	goto ax
ay:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(hz)
	goto az
aA:
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(hA)
	goto aB
aC:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(hB)
	goto aD
aE:
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(hC)
	goto aF
aG:
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(hD)
	goto aH
aI:
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(hE)
	goto aJ
aK:
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(hF)
	goto aL
aM:
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(hG)
	goto aN
aO:
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(hH)
	goto aP
aQ:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(hI)
	goto aR
aS:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+117)) = uint8(hJ)
	goto aT
aU:
	dw = base.I32_wrap_i64(hp)
	if 4 <= uint32(dw) {
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[158])))
	u = 0
	hM = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[175])))
	m.StepsLeft = b - 1
	dx = Fn5977(m, l0, hM, 3, u)
	a = m.M
	b = m.StepsLeft
	if dx == u {
		d = u
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+796))
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dy == hO {
		goto ba
	}
	dL = dy
bb:
	bo = dL + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo
	if bo == 0 {
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dM = hZ + bo<<4
	*(*int32)(unsafe.Add(a, uint32(dM-8))) = hN
	*(*int64)(unsafe.Add(a, uint32(dM-16))) = base.I64_extend_i32_u(dx) | -489626271744
	goto aV
ba:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v == l2+24 {
		goto bc
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto bd
	}
	if uint32(w) <= 67108863 {
		goto be
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf&1 != 0 {
		goto bf
	}
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+74)) = uint8(hP)
	g = 0
h:
	if g == 0 {
		d = u
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dL = hY
	goto bb
r:
	bg = x << 4
	m.StepsLeft = b - 1
	y = Fn1061(m, bg)
	a = m.M
	b = m.StepsLeft
	if l2+24 == v {
		goto bg
	}
	if y == 0 {
		goto bh
	}
	bk = v
	bl = y
bi:
	hW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hW == 0 {
		goto bj
	}
	E = bl
	F = bk
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = kA
	dH = 16
	dI = F + dH
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(dI) < uint32(dJ+hX<<4) {
		E = E + dH
		F = dI
		goto bk
	}
	dK = dJ
bl:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	bm = bl
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bm
	bn = 1
G:
	g = bn
	goto h
bc:
	x = 16
	goto r
bd:
	x = 1
	goto r
be:
	be = 1
	dz = w << 5
	x = w<<(uint(be)%32) | base.B2i32(15 < uint32(be<<(uint(0-base.I32_clz(dz-be))%32)-dz))
	goto r
bf:
	m.StepsLeft = b - 1
	Fn6732(m, bf&-2)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto h
bg:
	if y == 0 {
		goto bm
	}
	bi = v
	A = y
bn:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dC == 0 {
		bm = A
		goto F
	}
	B = A
	C = bi
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ky
	dD = 16
	dE = C + dD
	if uint32(dE) < uint32(bi+dC<<4) {
		B = B + dD
		C = dE
		goto bo
	}
	bm = A
	goto F
bm:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bh&1 == 0 {
		goto bp
	}
	z = 0
	dA = bh & -2
	hR = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	m.StepsLeft = b - 1
	dB = Fn5610(m, hR, z, bg, z, dA)
	a = m.M
	b = m.StepsLeft
	if dB == z {
		bn = z
		goto G
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = hS
	A = dB
	goto bn
bp:
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+73)) = uint8(hQ)
	g = 0
	goto h
bh:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bj&1 == 0 {
		goto bq
	}
	D = 0
	dF = bj & -2
	hU = *(*int32)(unsafe.Add(a, uint32(dF)+112))
	m.StepsLeft = b - 1
	dG = Fn5610(m, hU, D, bg, D, dF)
	a = m.M
	b = m.StepsLeft
	if dG == D {
		bn = D
		goto G
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = hV
	bl = dG
	goto bi
bq:
	hT = 1
	*(*uint8)(unsafe.Add(a, uint32(bj)+73)) = uint8(hT)
	g = 0
	goto h
bj:
	dK = bk
	goto bl
q:
	d = 1
	goto a
aW:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[158])))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+792))
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dN == h3 {
		goto br
	}
	d0 = dN
bs:
	d1 = 1
	bz = d0 + d1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bz
	if bz == 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d2 = ie + bz<<4
	*(*int32)(unsafe.Add(a, uint32(d2-8))) = h2
	*(*int64)(unsafe.Add(a, uint32(d2-16))) = base.I64_extend_i32_u(bc)&1 | -515396075520
	if l3 != 0 {
		goto aX
	}
	d = d1
	goto a
br:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G == l2+24 {
		goto bt
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto bu
	}
	if uint32(H) <= 67108863 {
		goto bv
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bq&1 != 0 {
		goto bw
	}
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+74)) = uint8(h4)
	h = 0
i:
	if h == 0 {
		goto bx
	}
	id = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d0 = id
	goto bs
s:
	br = I << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, br)
	a = m.M
	b = m.StepsLeft
	if l2+24 == G {
		goto by
	}
	if J == 0 {
		goto bz
	}
	bv = G
	bw = J
bA:
	ib = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ib == 0 {
		goto bB
	}
	Q = bw
	R = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = kE
	dW = 16
	dX = R + dW
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(dX) < uint32(dY+ic<<4) {
		Q = Q + dW
		R = dX
		goto bC
	}
	dZ = dY
bD:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	bx = bw
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bx
	by = 1
I:
	h = by
	goto i
bt:
	I = 16
	goto s
bu:
	I = 1
	goto s
bv:
	bp = 1
	dO = H << 5
	I = H<<(uint(bp)%32) | base.B2i32(15 < uint32(bp<<(uint(0-base.I32_clz(dO-bp))%32)-dO))
	goto s
bw:
	m.StepsLeft = b - 1
	Fn6732(m, bq&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto i
by:
	if J == 0 {
		goto bE
	}
	bt = G
	L = J
bF:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dR == 0 {
		bx = L
		goto H
	}
	N = L
	O = bt
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = kC
	dS = 16
	dT = O + dS
	if uint32(dT) < uint32(bt+dR<<4) {
		N = N + dS
		O = dT
		goto bG
	}
	bx = L
	goto H
bE:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs&1 == 0 {
		goto bH
	}
	K = 0
	dP = bs & -2
	h6 = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	m.StepsLeft = b - 1
	dQ = Fn5610(m, h6, K, br, K, dP)
	a = m.M
	b = m.StepsLeft
	if dQ == K {
		by = K
		goto I
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = h7
	L = dQ
	goto bF
bH:
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(h5)
	h = 0
	goto i
bz:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu&1 == 0 {
		goto bI
	}
	P = 0
	dU = bu & -2
	h9 = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	m.StepsLeft = b - 1
	dV = Fn5610(m, h9, P, br, P, dU)
	a = m.M
	b = m.StepsLeft
	if dV == P {
		by = P
		goto I
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = ia
	bw = dV
	goto bA
bI:
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+73)) = uint8(h8)
	h = 0
	goto i
bB:
	dZ = bv
	goto bD
bx:
	d = 0
	goto a
aY:
	bA = base.I32_wrap_i64(hk)
	if 3 <= uint32(bA) {
		goto p
	}
	bB = 0
	d4 = 2
	bC = *(*int32)(unsafe.Add(a, uint32(bA<<(uint(d4)%32))+uint32(_consts[176])))
	i = bA | 4
	if uint32(i) <= uint32(d4) {
		goto bJ
	}
	if uint32(i) < 1073741823 {
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ih + ec
	ed = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ed)
	a = m.M
	b = m.StepsLeft
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ii - ec
	bF = ed
bK:
	if bF == 0 {
		d = bB
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(d3)+2028))
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	il = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ef == il {
		goto bL
	}
	es = ef
bM:
	bQ = es + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bQ
	if bQ == 0 {
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	et = iw + bQ<<4
	*(*int32)(unsafe.Add(a, uint32(et-8))) = ik
	*(*int64)(unsafe.Add(a, uint32(et-16))) = base.I64_extend_i32_u(bF) | -489626271744
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[158])))
	bR = iy
	goto aZ
t:
	bF = bE
	goto bK
d:
	m.StepsLeft = b - 1
	ij = Fn5977(m, l0, bC, i, bB)
	a = m.M
	b = m.StepsLeft
	bE = ij
	goto t
bN:
	ee = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[177])))
	if ee != 0 {
		bE = ee
		goto t
	}
	goto d
bJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i == 0 {
		goto bN
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[159])))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if i == 1 {
		goto bO
	}
	if base.I32_extend8_s(bD) < 0 {
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[178]))))
	if d7 == 255 {
		goto d
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(bC)+1)))
	if d8 < 0 {
		goto d
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[178]))))
	if d9 == 255 {
		goto d
	}
	ea = d6 + d7<<8 + d9<<2
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb == 0 {
		goto d
	}
	bE = eb
	goto t
bO:
	ea = d6 + bD<<2 + 16384
	goto bP
bL:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if S == l2+24 {
		goto bQ
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto bR
	}
	if uint32(T) <= 67108863 {
		goto bS
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH&1 != 0 {
		goto bT
	}
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+74)) = uint8(im)
	j = 0
j:
	if j == 0 {
		d = bB
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	es = iv
	goto bM
u:
	bI = U << 4
	m.StepsLeft = b - 1
	V = Fn1061(m, bI)
	a = m.M
	b = m.StepsLeft
	if l2+24 == S {
		goto bU
	}
	if V == 0 {
		goto bV
	}
	bM = S
	bN = V
bW:
	it = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if it == 0 {
		goto bX
	}
	ab = bN
	ac = bM
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = kI
	eo = 16
	ep = ac + eo
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(ep) < uint32(eq+iu<<4) {
		ab = ab + eo
		ac = ep
		goto bY
	}
	er = eq
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	bO = bN
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bO
	bP = 1
K:
	j = bP
	goto j
bQ:
	U = 16
	goto u
bR:
	U = 1
	goto u
bS:
	bG = 1
	eg = T << 5
	U = T<<(uint(bG)%32) | base.B2i32(15 < uint32(bG<<(uint(0-base.I32_clz(eg-bG))%32)-eg))
	goto u
bT:
	m.StepsLeft = b - 1
	Fn6732(m, bH&-2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto j
bU:
	if V == 0 {
		goto b0
	}
	bK = S
	X = V
b1:
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ej == 0 {
		bO = X
		goto J
	}
	Y = X
	Z = bK
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = kG
	ek = 16
	el = Z + ek
	if uint32(el) < uint32(bK+ej<<4) {
		Y = Y + ek
		Z = el
		goto b2
	}
	bO = X
	goto J
b0:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ&1 == 0 {
		goto b3
	}
	W = 0
	eh = bJ & -2
	io = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	m.StepsLeft = b - 1
	ei = Fn5610(m, io, W, bI, W, eh)
	a = m.M
	b = m.StepsLeft
	if ei == W {
		bP = W
		goto K
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bK = ip
	X = ei
	goto b1
b3:
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+73)) = uint8(in)
	j = 0
	goto j
bV:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL&1 == 0 {
		goto b4
	}
	aa = 0
	em = bL & -2
	ir = *(*int32)(unsafe.Add(a, uint32(em)+112))
	m.StepsLeft = b - 1
	en = Fn5610(m, ir, aa, bI, aa, em)
	a = m.M
	b = m.StepsLeft
	if en == aa {
		bP = aa
		goto K
	}
	is = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = is
	bN = en
	goto bW
b4:
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+73)) = uint8(iq)
	j = 0
	goto j
bX:
	er = bM
	goto bZ
a0:
	eU = bR
	goto a5
v:
	bX = bW
	goto a2
c:
	m.StepsLeft = b - 1
	iB = Fn5977(m, l0, bU, k, bT)
	a = m.M
	b = m.StepsLeft
	bW = iB
	goto v
b5:
	eE = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[177])))
	if eE != 0 {
		bW = eE
		goto v
	}
	goto c
a1:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto b5
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[159])))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if k == 1 {
		goto b6
	}
	if base.I32_extend8_s(bV) < 0 {
		goto c
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[178]))))
	if ex == 255 {
		goto c
	}
	ey = int32(*(*int8)(unsafe.Add(a, uint32(bU)+1)))
	if ey < 0 {
		goto c
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[178]))))
	if ez == 255 {
		goto c
	}
	eA = ew + ex<<8 + ez<<2
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		goto c
	}
	bW = eB
	goto v
b6:
	eA = ew + bV<<2 + 16384
	goto b7
a3:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ad == l2+24 {
		goto b8
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto b9
	}
	if uint32(ae) <= 67108863 {
		goto ca
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ&1 != 0 {
		goto cb
	}
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ)+74)) = uint8(iE)
	l = 0
k:
	if l == 0 {
		d = bT
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eS = iN
	goto a4
w:
	b0 = af << 4
	m.StepsLeft = b - 1
	ag = Fn1061(m, b0)
	a = m.M
	b = m.StepsLeft
	if l2+24 == ad {
		goto cc
	}
	if ag == 0 {
		goto cd
	}
	b4 = ad
	b5 = ag
ce:
	iL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iL == 0 {
		goto cf
	}
	am = b5
	an = b4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(am))) = kM
	eO = 16
	eP = an + eO
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(eP) < uint32(eQ+iM<<4) {
		am = am + eO
		an = eP
		goto cg
	}
	eR = eQ
ch:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	b6 = b5
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b6
	b7 = 1
M:
	l = b7
	goto k
b8:
	af = 16
	goto w
b9:
	af = 1
	goto w
ca:
	bY = 1
	eG = ae << 5
	af = ae<<(uint(bY)%32) | base.B2i32(15 < uint32(bY<<(uint(0-base.I32_clz(eG-bY))%32)-eG))
	goto w
cb:
	m.StepsLeft = b - 1
	Fn6732(m, bZ&-2)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto k
cc:
	if ag == 0 {
		goto ci
	}
	b2 = ad
	ai = ag
cj:
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 0 {
		b6 = ai
		goto L
	}
	aj = ai
	ak = b2
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = kK
	eK = 16
	eL = ak + eK
	if uint32(eL) < uint32(b2+eJ<<4) {
		aj = aj + eK
		ak = eL
		goto ck
	}
	b6 = ai
	goto L
ci:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b1&1 == 0 {
		goto cl
	}
	ah = 0
	eH = b1 & -2
	iG = *(*int32)(unsafe.Add(a, uint32(eH)+112))
	m.StepsLeft = b - 1
	eI = Fn5610(m, iG, ah, b0, ah, eH)
	a = m.M
	b = m.StepsLeft
	if eI == ah {
		b7 = ah
		goto M
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b2 = iH
	ai = eI
	goto cj
cl:
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(iF)
	l = 0
	goto k
cd:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b3&1 == 0 {
		goto cm
	}
	al = 0
	eM = b3 & -2
	iJ = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	m.StepsLeft = b - 1
	eN = Fn5610(m, iJ, al, b0, al, eM)
	a = m.M
	b = m.StepsLeft
	if eN == al {
		b7 = al
		goto M
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = iK
	b5 = eN
	goto ce
cm:
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+73)) = uint8(iI)
	l = 0
	goto k
cf:
	eR = b4
	goto ch
N:
	if e2 == 0 {
		goto cn
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e3 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[158])))
	if dk&1095216660480 == 0 {
		goto co
	}
	e4 = base.I32_wrap_i64(dk)
	if 5 <= uint32(e4) {
		goto as
	}
	cb = 0
	e5 = 2
	e6 = e4 << (uint(e5) % 32)
	cc = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[179])))
	n = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[180])))
	if uint32(n) <= uint32(e5) {
		goto cp
	}
	if uint32(n) < 1073741823 {
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iX + fe
	ff = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ff)
	a = m.M
	b = m.StepsLeft
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iY - fe
	cf = ff
cq:
	if cf == 0 {
		d = cb
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(e3)+1188))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fh == i1 {
		goto cr
	}
	fu = fh
cs:
	cq = fu + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cq
	if cq == 0 {
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fv = jc + cq<<4
	*(*int32)(unsafe.Add(a, uint32(fv-8))) = i0
	*(*int64)(unsafe.Add(a, uint32(fv-16))) = base.I64_extend_i32_u(cf) | -489626271744
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[158])))
	fw = je
ct:
	if do&255 == 0 {
		goto cu
	}
	switch base.I32_wrap_i64(hj) {
	case 0:
		goto cv
	case 1:
		fx = 8422652
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	e2 = 1
	goto N
E:
	ao = 0
	m.StepsLeft = b - 1
	eW = Fn5977(m, l0, eV, 7, ao)
	a = m.M
	b = m.StepsLeft
	if eW == ao {
		ca = ao
		goto P
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eU+2080)))
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eX == iS {
		goto cw
	}
	eY = eX
cx:
	eZ = 1
	b9 = eY + eZ
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b9
	if b9 == 0 {
		goto cy
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e0 = iV + b9<<4
	*(*int32)(unsafe.Add(a, uint32(e0-8))) = iR
	*(*int64)(unsafe.Add(a, uint32(e0-16))) = base.I64_extend_i32_u(eW) | -489626271744
	ca = eZ
P:
	e2 = ca
	goto N
a7:
	eV = 8534085
	goto E
cy:
	e1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, e1, e1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	iT = Fn1550(m, l2)
	a = m.M
	b = m.StepsLeft
	if iT == 0 {
		ca = ao
		goto P
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eY = iU
	goto cx
cn:
	d = 0
	goto a
co:
	fw = e3
	goto ct
x:
	cf = ce
	goto cq
e:
	m.StepsLeft = b - 1
	iZ = Fn5977(m, l0, cc, n, cb)
	a = m.M
	b = m.StepsLeft
	ce = iZ
	goto x
cz:
	fg = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[177])))
	if fg != 0 {
		ce = fg
		goto x
	}
	goto e
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n == 0 {
		goto cz
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[159])))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if n == 1 {
		goto cA
	}
	if base.I32_extend8_s(cd) < 0 {
		goto e
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[178]))))
	if e9 == 255 {
		goto e
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(cc)+1)))
	if fa < 0 {
		goto e
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[178]))))
	if fb == 255 {
		goto e
	}
	fc = e8 + e9<<8 + fb<<2
cB:
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if fd == 0 {
		goto e
	}
	ce = fd
	goto x
cA:
	fc = e8 + cd<<2 + 16384
	goto cB
cr:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ap == l2+24 {
		goto cC
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto cD
	}
	if uint32(aq) <= 67108863 {
		goto cE
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ch&1 != 0 {
		goto cF
	}
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+74)) = uint8(i2)
	o = 0
l:
	if o == 0 {
		d = cb
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fu = jb
	goto cs
y:
	ci = ar << 4
	m.StepsLeft = b - 1
	as = Fn1061(m, ci)
	a = m.M
	b = m.StepsLeft
	if l2+24 == ap {
		goto cG
	}
	if as == 0 {
		goto cH
	}
	cm = ap
	cn = as
cI:
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i9 == 0 {
		goto cJ
	}
	ay = cn
	az = cm
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = kQ
	fq = 16
	fr = az + fq
	fs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(fr) < uint32(fs+ja<<4) {
		ay = ay + fq
		az = fr
		goto cK
	}
	ft = fs
cL:
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	co = cn
Q:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = co
	cp = 1
R:
	o = cp
	goto l
cC:
	ar = 16
	goto y
cD:
	ar = 1
	goto y
cE:
	cg = 1
	fi = aq << 5
	ar = aq<<(uint(cg)%32) | base.B2i32(15 < uint32(cg<<(uint(0-base.I32_clz(fi-cg))%32)-fi))
	goto y
cF:
	m.StepsLeft = b - 1
	Fn6732(m, ch&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto l
cG:
	if as == 0 {
		goto cM
	}
	ck = ap
	au = as
cN:
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fl == 0 {
		co = au
		goto Q
	}
	av = au
	aw = ck
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = kO
	fm = 16
	fn = aw + fm
	if uint32(fn) < uint32(ck+fl<<4) {
		av = av + fm
		aw = fn
		goto cO
	}
	co = au
	goto Q
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cj&1 == 0 {
		goto cP
	}
	at = 0
	fj = cj & -2
	i4 = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	m.StepsLeft = b - 1
	fk = Fn5610(m, i4, at, ci, at, fj)
	a = m.M
	b = m.StepsLeft
	if fk == at {
		cp = at
		goto R
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ck = i5
	au = fk
	goto cN
cP:
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+73)) = uint8(i3)
	o = 0
	goto l
cH:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cl&1 == 0 {
		goto cQ
	}
	ax = 0
	fo = cl & -2
	i7 = *(*int32)(unsafe.Add(a, uint32(fo)+112))
	m.StepsLeft = b - 1
	fp = Fn5610(m, i7, ax, ci, ax, fo)
	a = m.M
	b = m.StepsLeft
	if fp == ax {
		cp = ax
		goto R
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cm = i8
	cn = fp
	goto cI
cQ:
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+73)) = uint8(i6)
	o = 0
	goto l
cJ:
	ft = cm
	goto cL
S:
	if fE == 0 {
		goto cR
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[158])))
	if dv&255 == 0 {
		f6 = 1
		goto T
	}
	ct = base.I32_wrap_i64(hq)
	if uint32(ct) < 3 {
		goto cS
	}
	goto p
cu:
	fE = 1
	goto S
O:
	aA = 0
	m.StepsLeft = b - 1
	fy = Fn5977(m, l0, fx, 7, aA)
	a = m.M
	b = m.StepsLeft
	if fy == aA {
		cs = aA
		goto U
	}
	jf = *(*int32)(unsafe.Add(a, uint32(fw+284)))
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fz == jg {
		goto cT
	}
	fA = fz
cU:
	fB = 1
	cr = fA + fB
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cr
	if cr == 0 {
		goto cV
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fC = jj + cr<<4
	*(*int32)(unsafe.Add(a, uint32(fC-8))) = jf
	*(*int64)(unsafe.Add(a, uint32(fC-16))) = base.I64_extend_i32_u(fy) | -489626271744
	cs = fB
U:
	fE = cs
	goto S
cv:
	fx = 8534085
	goto O
cV:
	fD = 0
	m.StepsLeft = b - 1
	Fn10874(m, fD, fD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	jh = Fn1550(m, l2)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		cs = aA
		goto U
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fA = ji
	goto cU
cR:
	d = 0
	goto a
T:
	if f6 == 0 {
		goto cW
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[158])))
	if dq&255 == 0 {
		goto cX
	}
	switch base.I32_wrap_i64(hl) {
	case 0:
		goto cY
	case 1:
		f7 = 8422652
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	goto b
cS:
	cu = 0
	fF = 2
	cv = *(*int32)(unsafe.Add(a, uint32(ct<<(uint(fF)%32))+uint32(_consts[176])))
	p = ct | 4
	if uint32(p) <= uint32(fF) {
		goto c0
	}
	if uint32(p) < 1073741823 {
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jm + fN
	fO = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, fO)
	a = m.M
	b = m.StepsLeft
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jn - fN
	cy = fO
c1:
	if cy == 0 {
		cK = cu
		goto W
	}
	jp = *(*int32)(unsafe.Add(a, uint32(jl+288)))
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fQ == jq {
		goto c2
	}
	f3 = fQ
c3:
	f4 = 1
	cJ = f3 + f4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cJ
	if cJ == 0 {
		goto cZ
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f5 = jB + cJ<<4
	*(*int32)(unsafe.Add(a, uint32(f5-8))) = jp
	*(*int64)(unsafe.Add(a, uint32(f5-16))) = base.I64_extend_i32_u(cy) | -489626271744
	cK = f4
W:
	f6 = cK
	goto T
z:
	cy = cx
	goto c1
f:
	m.StepsLeft = b - 1
	jo = Fn5977(m, l0, cv, p, cu)
	a = m.M
	b = m.StepsLeft
	cx = jo
	goto z
c4:
	fP = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[177])))
	if fP != 0 {
		cx = fP
		goto z
	}
	goto f
c0:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p == 0 {
		goto c4
	}
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[159])))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if p == 1 {
		goto c5
	}
	if base.I32_extend8_s(cw) < 0 {
		goto f
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[178]))))
	if fI == 255 {
		goto f
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(cv)+1)))
	if fJ < 0 {
		goto f
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[178]))))
	if fK == 255 {
		goto f
	}
	fL = fH + fI<<8 + fK<<2
c6:
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM == 0 {
		goto f
	}
	cx = fM
	goto z
c5:
	fL = fH + cw<<2 + 16384
	goto c6
c2:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aB == l2+24 {
		goto c7
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto c8
	}
	if uint32(aC) <= 67108863 {
		goto c9
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cA&1 != 0 {
		goto da
	}
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(jr)
	q = 0
m:
	if q == 0 {
		cK = cu
		goto W
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f3 = jA
	goto c3
A:
	cB = aD << 4
	m.StepsLeft = b - 1
	aE = Fn1061(m, cB)
	a = m.M
	b = m.StepsLeft
	if l2+24 == aB {
		goto db
	}
	if aE == 0 {
		goto dc
	}
	cF = aB
	cG = aE
dd:
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jy == 0 {
		goto de
	}
	aK = cG
	aL = cF
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = kU
	fZ = 16
	f0 = aL + fZ
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f0) < uint32(f1+jz<<4) {
		aK = aK + fZ
		aL = f0
		goto df
	}
	f2 = f1
dg:
	m.StepsLeft = b - 1
	Fn1062(m, f2)
	a = m.M
	b = m.StepsLeft
	cH = cG
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cH
	cI = 1
Y:
	q = cI
	goto m
c7:
	aD = 16
	goto A
c8:
	aD = 1
	goto A
c9:
	cz = 1
	fR = aC << 5
	aD = aC<<(uint(cz)%32) | base.B2i32(15 < uint32(cz<<(uint(0-base.I32_clz(fR-cz))%32)-fR))
	goto A
da:
	m.StepsLeft = b - 1
	Fn6732(m, cA&-2)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto m
db:
	if aE == 0 {
		goto dh
	}
	cD = aB
	aG = aE
di:
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fU == 0 {
		cH = aG
		goto X
	}
	aH = aG
	aI = cD
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = kS
	fV = 16
	fW = aI + fV
	if uint32(fW) < uint32(cD+fU<<4) {
		aH = aH + fV
		aI = fW
		goto dj
	}
	cH = aG
	goto X
dh:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cC&1 == 0 {
		goto dk
	}
	aF = 0
	fS = cC & -2
	jt = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	m.StepsLeft = b - 1
	fT = Fn5610(m, jt, aF, cB, aF, fS)
	a = m.M
	b = m.StepsLeft
	if fT == aF {
		cI = aF
		goto Y
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = ju
	aG = fT
	goto di
dk:
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(cC)+73)) = uint8(js)
	q = 0
	goto m
dc:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE&1 == 0 {
		goto dl
	}
	aJ = 0
	fX = cE & -2
	jw = *(*int32)(unsafe.Add(a, uint32(fX)+112))
	m.StepsLeft = b - 1
	fY = Fn5610(m, jw, aJ, cB, aJ, fX)
	a = m.M
	b = m.StepsLeft
	if fY == aJ {
		cI = aJ
		goto Y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cF = jx
	cG = fY
	goto dd
dl:
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(cE)+73)) = uint8(jv)
	q = 0
	goto m
de:
	f2 = cF
	goto dg
cW:
	d = 0
	goto a
Z:
	if ge == 0 {
		goto dm
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[158])))
	if dr&255 == 0 {
		goto dn
	}
	switch base.I32_wrap_i64(hm) {
	case 0:
		goto do
	case 1:
		gf = 8422652
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	ge = 1
	goto Z
V:
	aM = 0
	m.StepsLeft = b - 1
	f8 = Fn5977(m, l0, f7, 7, aM)
	a = m.M
	b = m.StepsLeft
	if f8 == aM {
		cM = aM
		goto ab
	}
	jE = *(*int32)(unsafe.Add(a, uint32(jD+788)))
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if f9 == jF {
		goto dp
	}
	ga = f9
dq:
	gb = 1
	cL = ga + gb
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cL
	if cL == 0 {
		goto dr
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gc = jI + cL<<4
	*(*int32)(unsafe.Add(a, uint32(gc-8))) = jE
	*(*int64)(unsafe.Add(a, uint32(gc-16))) = base.I64_extend_i32_u(f8) | -489626271744
	cM = gb
ab:
	ge = cM
	goto Z
cY:
	f7 = 8534085
	goto V
dr:
	gd = 0
	m.StepsLeft = b - 1
	Fn10874(m, gd, gd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.StepsLeft = b - 1
	jG = Fn1550(m, l2)
	a = m.M
	b = m.StepsLeft
	if jG == 0 {
		cM = aM
		goto ab
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ga = jH
	goto dq
dm:
	d = 0
	goto a
ac:
	if gm == 0 {
		goto ds
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[158])))
	if ds&255 == 0 {
		goto dt
	}
	switch base.I32_wrap_i64(hn) {
	case 0:
		goto du
	case 1:
		gn = 8422652
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	gm = 1
	goto ac
aa:
	aN = 0
	m.StepsLeft = b - 1
	gg = Fn5977(m, l0, gf, 7, aN)
	a = m.M
	b = m.StepsLeft
	if gg == aN {
		cO = aN
		goto ae
	}
	jL = *(*int32)(unsafe.Add(a, uint32(jK+1160)))
	gh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gh == jM {
		goto dv
	}
	gi = gh
dw:
	gj = 1
	cN = gi + gj
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cN
	if cN == 0 {
		goto dx
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gk = jP + cN<<4
	*(*int32)(unsafe.Add(a, uint32(gk-8))) = jL
	*(*int64)(unsafe.Add(a, uint32(gk-16))) = base.I64_extend_i32_u(gg) | -489626271744
	cO = gj
ae:
	gm = cO
	goto ac
do:
	gf = 8534085
	goto aa
dx:
	gl = 0
	m.StepsLeft = b - 1
	Fn10874(m, gl, gl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.StepsLeft = b - 1
	jN = Fn1550(m, l2)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		cO = aN
		goto ae
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gi = jO
	goto dw
ds:
	d = 0
	goto a
af:
	if gv == 0 {
		goto dy
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[158])))
	if dt&255 == 0 {
		gZ = 1
		goto ag
	}
	gw = base.I32_wrap_i64(ho)
	if uint32(gw) < 6 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8600856
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	gv = 1
	goto af
ad:
	aO = 0
	m.StepsLeft = b - 1
	gp = Fn5977(m, l0, gn, 7, aO)
	a = m.M
	b = m.StepsLeft
	if gp == aO {
		cQ = aO
		goto ah
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR+1616)))
	gq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gq == jT {
		goto dA
	}
	gr = gq
dB:
	gs = 1
	cP = gr + gs
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cP
	if cP == 0 {
		goto dC
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gt = jW + cP<<4
	*(*int32)(unsafe.Add(a, uint32(gt-8))) = jS
	*(*int64)(unsafe.Add(a, uint32(gt-16))) = base.I64_extend_i32_u(gp) | -489626271744
	cQ = gs
ah:
	gv = cQ
	goto af
du:
	gn = 8534085
	goto ad
dC:
	gu = 0
	m.StepsLeft = b - 1
	Fn10874(m, gu, gu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	jU = Fn1550(m, l2)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		cQ = aO
		goto ah
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gr = jV
	goto dB
dy:
	d = 0
	goto a
ag:
	if gZ == 0 {
		goto dD
	}
	if uint32(bd) < 256 {
		goto q
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[158])))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+624))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kh
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(bd)&255 | -541165879296
	e = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ki = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ki == g0 {
		goto dE
	}
	hd = g0
dF:
	di = hd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	if di != 0 {
		goto dG
	}
	goto b
dz:
	cR = 0
	gx = 2
	gy = gw << (uint(gx) % 32)
	cS = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[181])))
	r = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[182])))
	if uint32(r) <= uint32(gx) {
		goto dH
	}
	if uint32(r) < 1073741823 {
		goto g
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jZ + gG
	gH = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, gH)
	a = m.M
	b = m.StepsLeft
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = j0 - gG
	cV = gH
dI:
	if cV == 0 {
		c7 = cR
		goto ai
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(jY+1804)))
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gJ == j3 {
		goto dJ
	}
	gW = gJ
dK:
	gX = 1
	c6 = gW + gX
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c6
	if c6 == 0 {
		goto b
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gY = ke + c6<<4
	*(*int32)(unsafe.Add(a, uint32(gY-8))) = j2
	*(*int64)(unsafe.Add(a, uint32(gY-16))) = base.I64_extend_i32_u(cV) | -489626271744
	c7 = gX
ai:
	gZ = c7
	goto ag
B:
	cV = cU
	goto dI
g:
	m.StepsLeft = b - 1
	j1 = Fn5977(m, l0, cS, r, cR)
	a = m.M
	b = m.StepsLeft
	cU = j1
	goto B
dL:
	gI = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[177])))
	if gI != 0 {
		cU = gI
		goto B
	}
	goto g
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto dL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[159])))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if r == 1 {
		goto dM
	}
	if base.I32_extend8_s(cT) < 0 {
		goto g
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[178]))))
	if gB == 255 {
		goto g
	}
	gC = int32(*(*int8)(unsafe.Add(a, uint32(cS)+1)))
	if gC < 0 {
		goto g
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[178]))))
	if gD == 255 {
		goto g
	}
	gE = gA + gB<<8 + gD<<2
dN:
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == 0 {
		goto g
	}
	cU = gF
	goto B
dM:
	gE = gA + cT<<2 + 16384
	goto dN
dJ:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aP == l2+24 {
		goto dO
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto dP
	}
	if uint32(aQ) <= 67108863 {
		goto dQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cX&1 != 0 {
		goto dR
	}
	j4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cX)+74)) = uint8(j4)
	s = 0
n:
	if s == 0 {
		c7 = cR
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gW = kd
	goto dK
C:
	cY = aR << 4
	m.StepsLeft = b - 1
	aS = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if l2+24 == aP {
		goto dS
	}
	if aS == 0 {
		goto dT
	}
	c2 = aP
	c3 = aS
dU:
	kb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kb == 0 {
		goto dV
	}
	aY = c3
	aZ = c2
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = kY
	gS = 16
	gT = aZ + gS
	gU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(gT) < uint32(gU+kc<<4) {
		aY = aY + gS
		aZ = gT
		goto dW
	}
	gV = gU
dX:
	m.StepsLeft = b - 1
	Fn1062(m, gV)
	a = m.M
	b = m.StepsLeft
	c4 = c3
aj:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c4
	c5 = 1
ak:
	s = c5
	goto n
dO:
	aR = 16
	goto C
dP:
	aR = 1
	goto C
dQ:
	cW = 1
	gK = aQ << 5
	aR = aQ<<(uint(cW)%32) | base.B2i32(15 < uint32(cW<<(uint(0-base.I32_clz(gK-cW))%32)-gK))
	goto C
dR:
	m.StepsLeft = b - 1
	Fn6732(m, cX&-2)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto n
dS:
	if aS == 0 {
		goto dY
	}
	c0 = aP
	aU = aS
dZ:
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gN == 0 {
		c4 = aU
		goto aj
	}
	aV = aU
	aW = c0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = kW
	gO = 16
	gP = aW + gO
	if uint32(gP) < uint32(c0+gN<<4) {
		aV = aV + gO
		aW = gP
		goto d0
	}
	c4 = aU
	goto aj
dY:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cZ&1 == 0 {
		goto d1
	}
	aT = 0
	gL = cZ & -2
	j6 = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	m.StepsLeft = b - 1
	gM = Fn5610(m, j6, aT, cY, aT, gL)
	a = m.M
	b = m.StepsLeft
	if gM == aT {
		c5 = aT
		goto ak
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c0 = j7
	aU = gM
	goto dZ
d1:
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+73)) = uint8(j5)
	s = 0
	goto n
dT:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c1&1 == 0 {
		goto d2
	}
	aX = 0
	gQ = c1 & -2
	j9 = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	m.StepsLeft = b - 1
	gR = Fn5610(m, j9, aX, cY, aX, gQ)
	a = m.M
	b = m.StepsLeft
	if gR == aX {
		c5 = aX
		goto ak
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = ka
	c3 = gR
	goto dU
d2:
	j8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+73)) = uint8(j8)
	s = 0
	goto n
dV:
	gV = c2
	goto dX
dD:
	d = 0
	goto a
al:
	if hg == 0 {
		d = 0
		goto a
	}
	goto q
dE:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == e+24 {
		goto d3
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 == 0 {
		goto d4
	}
	if uint32(a1) <= 67108863 {
		goto d5
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c9&1 != 0 {
		goto d6
	}
	kj = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+74)) = uint8(kj)
	t = 0
o:
	if t == 0 {
		hg = 0
		goto al
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hd = ks
	goto dF
D:
	da = a2 << 4
	m.StepsLeft = b - 1
	a3 = Fn1061(m, da)
	a = m.M
	b = m.StepsLeft
	if e+24 == a0 {
		goto d7
	}
	if a3 == 0 {
		goto d8
	}
	de = a0
	df = a3
d9:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if kq == 0 {
		goto ea
	}
	a9 = df
	ba = de
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = k2
	g9 = 16
	ha = ba + g9
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ha) < uint32(hb+kr<<4) {
		a9 = a9 + g9
		ba = ha
		goto eb
	}
	hc = hb
ec:
	m.StepsLeft = b - 1
	Fn1062(m, hc)
	a = m.M
	b = m.StepsLeft
	dg = df
am:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dg
	dh = 1
an:
	t = dh
	goto o
d3:
	a2 = 16
	goto D
d4:
	a2 = 1
	goto D
d5:
	c8 = 1
	g1 = a1 << 5
	a2 = a1<<(uint(c8)%32) | base.B2i32(15 < uint32(c8<<(uint(0-base.I32_clz(g1-c8))%32)-g1))
	goto D
d6:
	m.StepsLeft = b - 1
	Fn6732(m, c9&-2)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto o
d7:
	if a3 == 0 {
		goto ed
	}
	dc = a0
	a5 = a3
ee:
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g4 == 0 {
		dg = a5
		goto am
	}
	a6 = a5
	a7 = dc
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = k0
	g5 = 16
	g6 = a7 + g5
	if uint32(g6) < uint32(dc+g4<<4) {
		a6 = a6 + g5
		a7 = g6
		goto ef
	}
	dg = a5
	goto am
ed:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if db&1 == 0 {
		goto eg
	}
	a4 = 0
	g2 = db & -2
	kl = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	m.StepsLeft = b - 1
	g3 = Fn5610(m, kl, a4, da, a4, g2)
	a = m.M
	b = m.StepsLeft
	if g3 == a4 {
		dh = a4
		goto an
	}
	km = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = km
	a5 = g3
	goto ee
eg:
	kk = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+73)) = uint8(kk)
	t = 0
	goto o
d8:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if dd&1 == 0 {
		goto eh
	}
	a8 = 0
	g7 = dd & -2
	ko = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	m.StepsLeft = b - 1
	g8 = Fn5610(m, ko, a8, da, a8, g7)
	a = m.M
	b = m.StepsLeft
	if g8 == a8 {
		dh = a8
		goto an
	}
	kp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = kp
	df = g8
	goto d9
eh:
	kn = 1
	*(*uint8)(unsafe.Add(a, uint32(dd)+73)) = uint8(kn)
	t = 0
	goto o
ea:
	hc = de
	goto ec
dG:
	he = 8
	k3 = *(*int64)(unsafe.Add(a, uint32(c+he)))
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hf = kt + di<<4
	ku = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(hf-he))) = ku
	*(*int64)(unsafe.Add(a, uint32(hf-16))) = k3
	hg = 1
	goto al
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aH, b, aI, G, H, z, aJ, i, I, aK, aL, J, aM, aN, K int32
	var aO, L, N, aP, O, P, Q, aQ, aR, aS, R, aT, S, g, T, s int32
	var aU, n, aV, aW, aX, o, t, aY, d, f, A, U, V, W, X, h int32
	var u, aZ, v, Y, Z, aa, a0, a1, a2, w, ab, ac, a3, a4, a5, B int32
	var ad, a6, a7, C, p, a8, a9, j, ba, q, bb, bc, bd, be, D, bf int32
	var bg, ae, bh, bi, bj, bk, E, bl, bm, af, bn, bo, ag, ah, r, bp int32
	var bq int32
	var br, ai, aj, bs, bt, bu, x, k, ak, bv, bw, bx, by, y, l, al int64
	var bz int64
	var am, bA, bB, bC, bD, bE, bF, bG, bH, bI, e, bJ, an, bK, ao, bL float64
	var ap, bM, aq, bN, ar, bO, as, bP, at, bQ, au, bR, av, aw, ax, ay float64
	var az, aA, aB, aC, aD, aE, aF, aG, bS, bT, bU, bV, bW, bX, bY, bZ float64
	F = 0
	aH = m.G0
	b = aH - 608
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = 8
	H = *(*int32)(unsafe.Add(a, uint32(aI-G)))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 25536156
	z = *(*int32)(unsafe.Add(a, uint32(H+16)))
	br = *(*int64)(unsafe.Add(a, uint32(H+24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 568 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	i = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = z & 255
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = z >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = int32(uint32(z)>>(uint(G)%32)) & 15
	I = b + 488
	base.MemoryFill(m, I, F, int32(80))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aL != 0 {
		goto n
	}
	J = 8637704
o:
	m.StepsLeft = c - 1
	aM = Fn7833(m, l0, J, I)
	a = m.M
	c = m.StepsLeft
	if aM == 0 {
		r = F
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+488))
	if l1 == 0 {
		goto p
	}
	e = float64(0)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	an = base.F64_sub(e, bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = an
	bK = *(*float64)(unsafe.Add(a, uint32(b)+552))
	ao = base.F64_sub(e, bK)
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = ao
	bL = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ap = base.F64_sub(e, bL)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ap
	bM = *(*float64)(unsafe.Add(a, uint32(b)+536))
	aq = base.F64_sub(e, bM)
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = aq
	bN = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ar = base.F64_sub(e, bN)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ar
	bO = *(*float64)(unsafe.Add(a, uint32(b)+520))
	as = base.F64_sub(e, bO)
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = as
	bP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	at = base.F64_sub(e, bP)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = at
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+504))
	au = base.F64_sub(e, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = au
	bR = *(*float64)(unsafe.Add(a, uint32(b)+496))
	av = base.F64_sub(e, bR)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = av
	aw = base.F64_sub(e, am)
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = aw
	ax = aw
	ay = an
	az = ao
	aA = ap
	aB = aq
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = av
q:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_trunc_sat_f64_s(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_trunc_sat_f64_s(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = base.I64_trunc_sat_f64_s(aG)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_trunc_sat_f64_s(ax)
	m.StepsLeft = c - 1
	Fn7823(m, b+472, aD, aC, aB, aA, az, ay)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aN) < 2 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(K)+8))
	aj = ai & -4294967296
	if aj == -523986010112 {
		goto i
	}
	if aj != -498216206336 {
		goto r
	}
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = O
	P = base.I32_wrap_i64(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = Q
	if P == 0 {
		ag = O
		ah = Q
		goto j
	}
	m.StepsLeft = c - 1
	aQ = Fn8036(m, l0, b+312, b+436)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+304))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	R = 0
	if aQ == R {
		r = R
		goto c
	}
i:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if bs|bt != 0 {
		goto k
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bu != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if aT == 0 {
		goto s
	}
k:
	bS = *(*float64)(unsafe.Add(a, uint32(b)+504))
	if base.F64_ne(bS, float64(0)) != 0 {
		g = 8442439
		goto b
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bT, float64(0)) != 0 {
		g = 8431063
		goto b
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+520))
	if base.F64_ne(bU, float64(0)) != 0 {
		g = 8435058
		goto b
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(bV, float64(0)) != 0 {
		g = 8444921
		goto b
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+536))
	if base.F64_ne(bW, float64(0)) != 0 {
		g = 8448937
		goto b
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bX, float64(0)) != 0 {
		g = 8448689
		goto b
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+552))
	if base.F64_ne(bY, float64(0)) != 0 {
		g = 8448567
		goto b
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(bZ, float64(0)) != 0 {
		goto t
	}
	S = 0
u:
	g = S
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn11038(m, l0, 761, b, 1)
	a = m.M
	c = m.StepsLeft
	r = 0
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = b + 608
	m.StepsLeft = c
	return r
n:
	J = aK
	goto o
p:
	bA = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+552))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+536))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+520))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+504))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ax = am
	ay = bA
	az = bB
	aA = bC
	aB = bD
	aC = bE
	aD = bF
	aE = bG
	aF = bH
	aG = bI
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	r = 0
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	aO = Fn6542(m, l0, K+8, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	if l1 != 0 {
		goto v
	}
	L = 8531878
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if N != 0 {
		goto x
	}
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = l0 + 12
	ah = aP
	goto j
v:
	L = 8430072
	goto w
x:
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	goto y
s:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25536196
	T = 0
	s = b + 320
	base.MemoryFill(m, s, T, int32(112))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 304 | 4
	x = -1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aU
	n = b + 600
	m.StepsLeft = c - 1
	aV = Fn7794(m, l0, n, b+584, 1, s)
	a = m.M
	c = m.StepsLeft
	if aV != 0 {
		goto z
	}
	af = T
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	r = af
	goto c
t:
	S = 8448601
	goto u
z:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 4607182418800017408
	aW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aW | 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 264 | 4
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aX
	o = 0
	t = b + 280
	aY = m.G0
	d = aY - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if A == o {
		goto B
	}
	if f&384 == 0 {
		h = 8519562
		goto a
	}
	if f&1 == 0 {
		h = 8399302
		goto a
	}
	U = A & 255
	if uint32(U-5) < 11 {
		goto l
	}
	switch U - 1 {
	case 0, 2:
		goto l
	case 1, 3:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	af = E
	goto A
D:
	if w == 0 {
		E = o
		goto g
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+436))
	m.StepsLeft = c - 1
	a3 = Fn7809(m, l0, n, t, b+440, ac, b+252)
	a = m.M
	c = m.StepsLeft
	if a3 == ab {
		E = o
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	bx = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25536156
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536196
	B = b + 96
	base.MemoryFill(m, B, int32(0), int32(112))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | ad
	y = -1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 208 | ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	m.StepsLeft = c - 1
	a6 = Fn7794(m, l0, b+240, b+224, 1, B)
	a = m.M
	c = m.StepsLeft
	if a6 != 0 {
		goto E
	}
	ae = o
F:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	E = ae
	goto g
d:
	m.G0 = d + 16
	goto D
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	aZ = Fn7796(m, l0, A, s, o, d+4)
	a = m.M
	c = m.StepsLeft
	if aZ == u {
		w = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(v+271820) < 547580 {
		goto e
	}
	if v < 0 {
		goto G
	}
	if v != 275760 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 9 {
		goto H
	}
	aa = base.B2i32(Z < 10)
I:
	if aa != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	w = u
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, d)
	a = m.M
	c = m.StepsLeft
	w = 0
	goto d
B:
	if f&8192 == 0 {
		h = 8464644
		goto a
	}
	if f&1 == 0 {
		h = 8399302
		goto a
	}
	if f&384 != 0 {
		goto h
	}
	h = 8488334
	goto a
l:
	V = 2
	W = f & V
	if int32(uint32(W)>>1) != int32(uint32(f&4)>>(uint(V)%32)) {
		goto J
	}
	if f&8196 != 0 {
		goto h
	}
	h = 8464920
	goto a
C:
	if f&8192 != 0 {
		goto h
	}
	h = 8464644
	goto a
J:
	if W != 0 {
		goto K
	}
	X = 8536996
L:
	h = X
	goto a
K:
	X = 8464920
	goto L
e:
	bv = *(*int64)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a2
	bw = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(t))) = bw
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bv
	w = 1
	goto d
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 14 <= a1 {
		goto f
	}
	goto e
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 <= 18 {
		goto f
	}
	goto e
G:
	if v != -271821 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == 4 {
		goto M
	}
	aa = base.B2i32(3 < Y)
	goto I
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	C = 0
	p = b + 56
	m.StepsLeft = c - 1
	a8 = Fn7803(m, l0, n, B, ac, p)
	a = m.M
	c = m.StepsLeft
	if a8 == C {
		D = C
		goto m
	}
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	ba = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = c - 1
	q = Fn6851(m, l0, 25540536, 8637760, j)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto N
	}
O:
	m.G0 = j + 16
	if q == 0 {
		D = C
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(be-16))) = base.I64_extend_i32_u(q) | -498216206336
	D = 1
m:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	ae = D
	goto F
N:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = base.I64_extend_i32_u(bb|(bc<<8|bd<<12)) | -541165879296
	bz = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(q+24))) = bz
	goto O
}
func Fn8848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dX, c, dY, bP, dZ, R, d0, d1, bQ, bR, z, d2, av, d3, d4 int32
	var l, o, d5, bS, d6, bT, d7, d8, e, aw, ax, bU, ay, az, S, bV int32
	var aA, d9, ea, aB, bW, d, aC, bX, aD, bY, bZ, aE, b0, aF, b1, b2 int32
	var aG, b3, b4, aH, b5, b6, aI, b7, p, u, q, J, eb, aJ, T, U int32
	var aK, b8, aL, b9, ca, aM, V, aN, W, cb, cc, cd, aO, aP, X, ce int32
	var aQ, cf, cg, aR, r, v, ch, ec, Y, ci, ed, Z, ee, ef, cj, ck int32
	var g, A, eg, eh, ei, cl, aS, ej, ek, cm, el, cn, em, co, en, eo int32
	var f, aT, aU, cp, aV, aW, aa, cq, aX, ep, eq, aY, cr, er, ab, cs int32
	var es, ac, et, eu, ct, cu, aZ, ev, cv, h, i, a0, ew, ex, ey, a1 int32
	var cw, a2, a3, a4, ad, cx, a5, a6, ez, eA, eB, s, eC, cy, cz, a7 int32
	var cA, cB, a8, cC, cD, cE, a9, cF, w, B, ae, cG, cH, cI, ba, cJ int32
	var cK, bb, af, cL, bc, ag, ah, bd, cM, cN, cO, cP, eD, be, cQ, cR int32
	var cS, eE, bf, cT, eF, eG, eH, eI, ai, cU, bg, cV, bh, bi, bj, aj int32
	var cW, bk, bl, eJ, cX, bm, eK, K, eL, cY, eM, eN, cZ, c0, eO, c1 int32
	var eP, eQ, C, c2, c3, bn, eR, c4, c5, eS, L, D, eT, c6, eU, c7 int32
	var c8, bo, c9, da, bp, db, dc, dd, bq, de, x, E, ak, df, dg, dh int32
	var br, di, dj, bs, al, dk, bt, am, an, bu, dl, dm, dn, do, y, eV int32
	var eW, bv, eX, eY, eZ, e0, dp, e1, e2, dq, ao, e3, e4, bw, bx, by int32
	var dr, ds, F, dt, du, bz, dv, bA, bB, bC, ap, dw, bD, bE, e5, e6 int32
	var bF, bG, e7, N, e8, dx, e9, fa, dy, dz, fb, bH, fc, bI, bJ, dA int32
	var dB, bK, fd, dC, dD, n, dE, fe, dF, G, H, aq, dG, dH, ff, dI int32
	var dJ, j, ar, fg, bL, O, fh, dK, as, fi, dL, fj, fk, bM, dM, at int32
	var fl, dN, bN, dO, au, dP, dQ, dR, dS, k, dT, dU, fm, dV, dW, bO int32
	var P, fn, fo, fp, fq, fr, fs, Q, t int32
	var ft int64
	I = 0
	dX = m.G0
	c = dX - 256
	m.G0 = c
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if I < dY {
		t = I
		goto b
	}
	if l3 != 2 {
		goto P
	}
	el = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if el != 0 {
		goto Q
	}
	em = 1
	*(*uint8)(unsafe.Add(a, _consts[183])) = uint8(em)
	co = 0
	en = 4
	eo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eo <= co {
		goto R
	}
S:
	aY = 0
t:
	*(*int32)(unsafe.Add(a, _consts[184])) = 4912
	*(*int32)(unsafe.Add(a, _consts[185])) = aY
	cr = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, _consts[186])) = cr
	if 0 < cr {
		t = I
		goto b
	}
T:
	if l2 == 0 {
		goto U
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ev != 0 {
		goto V
	}
	cv = 8409831
W:
	h = cv
X:
	m.StepsLeft = b - 1
	i = Fn8862(m, h, l1, l4)
	a = m.M
	b = m.StepsLeft
	a0 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a0 < ew {
		j = a0
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ex != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if base.B2i32(a1 == 0)|base.B2i32(a1 != cw) != 0 {
		a5 = a1
		a6 = cw
		goto u
	}
	a2 = h + 1
	a3 = 8409832
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ad == 0 {
		a5 = ad
		a6 = a4
		goto u
	}
	cx = 1
	if ad == a4 {
		a2 = a2 + cx
		a3 = a3 + cx
		goto Z
	}
	a5 = ad
	a6 = a4
u:
	if a5-a6 == 0 {
		C = i
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ez != 0 {
		C = i
		goto i
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if eA != 0 {
		C = i
		goto i
	}
	m.StepsLeft = b - 1
	eB = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	if 156 < uint32(eB) {
		C = i
		goto i
	}
	s = c + 80
	if (h^s)&3 != 0 {
		goto aa
	}
	if h&3 == 0 {
		w = h
		B = s
		goto j
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cy)
	if cy == 0 {
		goto e
	}
	cz = c + 81
	a7 = h + 1
	if a7&3 == 0 {
		goto ab
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(cA)
	if cA == 0 {
		goto e
	}
	cB = c + 82
	a8 = h + 2
	if a8&3 == 0 {
		goto ac
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(cC)
	if cC == 0 {
		goto e
	}
	cD = 3
	cE = c + 83
	a9 = h + cD
	if a9&cD == 0 {
		goto ad
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(cF)
	if cF == 0 {
		goto e
	}
	w = h + 4
	B = c + 84
j:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = -2139062144
	if (16843008-ae|ae)&cG != cG {
		bc = w
		ag = ae
		ah = B
		goto v
	}
	cH = w
	cI = ae
	ba = B
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cI
	cJ = 4
	cK = ba + cJ
	bb = cH + cJ
	af = *(*int32)(unsafe.Add(a, uint32(bb)))
	cL = -2139062144
	if (16843008-af|af)&cL == cL {
		cH = bb
		cI = af
		ba = cK
		goto ae
	}
	bc = bb
	ag = af
	ah = cK
v:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ag)
	if ag&255 == 0 {
		goto e
	}
	bd = bc + 1
	cM = ah
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = cM + cN
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(cP)
	if cP != 0 {
		bd = bd + cN
		cM = cO
		goto af
	}
e:
	m.StepsLeft = b - 1
	eD = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	be = eD + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = 0
	if be == cQ {
		bf = cQ
		goto ah
	}
	cR = be - 1
	cS = cR + s
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if eE != 95 {
		be = cR
		goto ag
	}
	bf = cS
ah:
	if bf == 0 {
		ai = i
		goto w
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cT)
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	eG = *(*int32)(unsafe.Add(a, uint32(s)))
	if eF|(eG^1953460082) == cT {
		ai = i
		goto w
	}
	m.StepsLeft = b - 1
	eH = Fn8863(m, c+16, s, l4)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = eI
w:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if base.B2i32(bg == 0)|base.B2i32(bg != cV) != 0 {
		bk = bg
		bl = cV
		goto x
	}
	bh = cU + 1
	bi = 8409832
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if aj == 0 {
		bk = aj
		bl = bj
		goto x
	}
	cW = 1
	if aj == bj {
		bh = bh + cW
		bi = bi + cW
		goto ai
	}
	bk = aj
	bl = bj
x:
	if bk-bl == 0 {
		goto q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if eJ != 0 {
		goto q
	}
	cX = 16
	bm = c + cX
	eK = m.G0
	K = eK - cX
	m.G0 = K
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eL {
		goto y
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cY
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	m.StepsLeft = b - 1
	cZ = Fn8862(m, 8409831, eN, K+12)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if cY < c0 {
		goto aj
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bm))) = cZ
y:
	m.G0 = K + 16
q:
	c1 = 0
	eP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c1 < eP {
		j = c1
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = eQ
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c2 != 0 {
		goto ak
	}
al:
	j = i
h:
	ar = 0
	fg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ar < fg {
		t = ar
		goto b
	}
	if j == 0 {
		goto am
	}
	if l0 == 0 {
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fj == 19700503 {
		goto ao
	}
	bM = 1
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dM != 0 {
		goto aq
	}
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dO = 0
	if base.B2i32(bN == dO)|base.B2i32(bN == 25542640) == dO {
		goto as
	}
at:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dP = 0
	if base.B2i32(au == 25542640)|base.B2i32(au == dP)|base.B2i32(au == l0+20) == dP {
		goto au
	}
av:
	dQ = 0
	base.MemoryFill(m, l0, dQ, int32(112))
	if bM != 0 {
		goto aw
	}
	dR = 19641227
ax:
	if bM != 0 {
		goto ay
	}
	dS = 19700503
az:
	k = l0
	dT = dR
	dU = dS
aA:
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = dT
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = dU
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	if l3 != 2 {
		goto aB
	}
	dV = 0
aC:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+93)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(dV)
	bO = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bO
	P = bO & 268435455
	switch int32(uint32(bO) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		Q = dW
		goto k
	case 2:
		goto aD
	case 4, 8:
		goto aE
	case 5, 9:
		goto aF
	default:
	}
z:
	Q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Q
	t = k
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return t
A:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ff == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dI == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
B:
	dJ = 0
	if dH == dJ {
		t = dJ
		goto b
	}
	j = dG
	goto h
l:
	dG = aq
	dH = 1
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	aq = G
	goto l
a:
	dE = 0
	fe = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dE < fe {
		aq = dE
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if dF == 0 {
		aq = n
		goto l
	}
	G = n
	H = dF
	goto c
f:
	if l3|A != 0 {
		goto C
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+75)))
	if eT|D&255 != 0 {
		goto C
	}
	c6 = 0
	if (g^d)&3 != 0 {
		goto aG
	}
	if g&3 == 0 {
		x = g
		E = d
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c7)
	if c7 == 0 {
		goto g
	}
	c8 = c + 81
	bo = g + 1
	if bo&3 == 0 {
		goto aH
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c9)
	if c9 == 0 {
		goto g
	}
	da = c + 82
	bp = g + 2
	if bp&3 == 0 {
		goto aI
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(db)
	if db == 0 {
		goto g
	}
	dc = 3
	dd = c + 83
	bq = g + dc
	if bq&dc == 0 {
		goto aJ
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(de)
	if de == 0 {
		goto g
	}
	x = g + 4
	E = c + 84
m:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	df = -2139062144
	if (16843008-ak|ak)&df != df {
		bt = x
		am = ak
		an = E
		goto D
	}
	dg = x
	dh = ak
	br = E
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dh
	di = 4
	dj = br + di
	bs = dg + di
	al = *(*int32)(unsafe.Add(a, uint32(bs)))
	dk = -2139062144
	if (16843008-al|al)&dk == dk {
		dg = bs
		dh = al
		br = dj
		goto aK
	}
	bt = bs
	am = al
	an = dj
D:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	if am&255 == 0 {
		goto g
	}
	bu = bt + 1
	dl = an
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
	if do != 0 {
		bu = bu + dm
		dl = dn
		goto aL
	}
g:
	m.StepsLeft = b - 1
	y = Fn8861(m, l1, d, g, 0, c+74, c+73, c+75, c+248)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if eV == 7 {
		G = c6
		H = 7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = -127
	if y == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if eW == 0 {
		goto aM
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	if eZ != 0 {
		n = y
		goto a
	}
aN:
	m.StepsLeft = b - 1
	e0 = Fn8863(m, c+76, d, l4)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		n = y
		goto a
	}
	bw = 1
	bx = 0
	by = y
F:
	dr = base.B2i32(bw == 0)
	ds = bx
	F = by
aO:
	if ds&255 != 0 {
		n = F
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if base.B2i32(bz == 0)|base.B2i32(bz != dv) != 0 {
		bD = bz
		bE = dv
		goto G
	}
	bA = du + 1
	bB = 8409832
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ap == 0 {
		bD = ap
		bE = bC
		goto G
	}
	dw = 1
	if ap == bC {
		bA = bA + dw
		bB = bB + dw
		goto aP
	}
	bD = ap
	bE = bC
G:
	if bD-bE == 0 {
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if e5 != 0 {
		goto n
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+56)))
	if e6 != 0 {
		goto n
	}
	bF = c + 76
	bG = 0
	e7 = m.G0
	N = e7 - 16
	m.G0 = N
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bG < e8 {
		bH = bG
		goto H
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dx
	e9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	m.StepsLeft = b - 1
	dy = Fn8862(m, 8409831, fa, N+12)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if dx < dz {
		goto aQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(bF))) = dy
	bH = 1
H:
	m.G0 = N + 16
	if bH == 0 {
		n = F
		goto a
	}
	if dr == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = -127
n:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = fc
	bJ = F
aR:
	dA = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if dA == 0 {
		n = bJ
		goto a
	}
	dB = bI + 8
	bK = dA
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bK)+64))
	*(*int32)(unsafe.Add(a, uint32(bK)+64)) = fd + 1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if dD != 0 {
		dB = dC + 8
		bK = dD
		goto aS
	}
	n = bJ
	goto a
I:
	m.StepsLeft = b - 1
	eS = Fn8863(m, c+76, d, l4)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		n = A
		goto a
	}
	L = 1
	D = 0
	goto f
P:
	if l2 != 0 {
		z = l2
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, _consts[188]))
	if bP == 0 {
		goto aT
	}
	R = bP
aU:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	switch d0 {
	case 0:
		z = 8637602
		goto o
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	d2 = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 25
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(av)
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d3 <= av {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	dG = z
	dH = I
	goto A
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	m.StepsLeft = b - 1
	dZ = Fn8475(m, c+80)
	a = m.M
	b = m.StepsLeft
	R = dZ
	goto aU
aV:
	z = R + 19
	goto o
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if bQ != 0 {
		goto aZ
	}
	bR = 8637602
a0:
	z = bR
	goto o
aZ:
	bR = bQ
	goto a0
a1:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(o)
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if d5 != 0 {
		goto a2
	}
	d6 = 1
	*(*uint8)(unsafe.Add(a, _consts[183])) = uint8(d6)
	bT = 0
	d7 = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d8 <= bT {
		goto a3
	}
a4:
	aB = 0
J:
	*(*int32)(unsafe.Add(a, _consts[184])) = 4912
	*(*int32)(unsafe.Add(a, _consts[185])) = aB
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, _consts[186])) = bW
	if 0 < bW {
		aq = o
		goto l
	}
a5:
	d = c + 80
	aC = 156
	if (d^l)&3 != 0 {
		goto a6
	}
	if l&3 == 0 {
		goto a7
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bX)
	if bX == 0 {
		goto a8
	}
	aD = c + 81
	bY = 155
	bZ = 0
	aE = l + 1
	if base.B2i32(aE&3 == bZ)|0 == bZ {
		goto a9
	}
	p = bY
	u = aE
	q = aD
	J = 1
p:
	if J == 0 {
		aR = q
		goto K
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if eb == 0 {
		goto ba
	}
	if uint32(p) < 4 {
		V = p
		aN = u
		W = q
		goto L
	}
	aJ = p
	T = u
	U = q
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	b8 = -2139062144
	if (16843008-aK|aK)&b8 != b8 {
		cb = aJ
		cc = T
		cd = U
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	aL = 4
	b9 = U + aL
	ca = T + aL
	aM = aJ - aL
	if 3 < uint32(aM) {
		aJ = aM
		T = ca
		U = b9
		goto bb
	}
	V = aM
	aN = ca
	W = b9
L:
	if V == 0 {
		aR = W
		goto K
	}
	cb = V
	cc = aN
	cd = W
bc:
	aO = cb
	aP = cc
	X = cd
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ce)
	if ce == 0 {
		goto be
	}
	aQ = 1
	cf = X + aQ
	cg = aO - aQ
	if cg != 0 {
		aO = cg
		aP = aP + aQ
		X = cf
		goto bd
	}
	aR = cf
K:
	r = 0
	v = aR
d:
	if r != 0 {
		goto bf
	}
bg:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(ch)
	ec = m.G0
	Y = ec - 16
	m.G0 = Y
	ci = *(*int32)(unsafe.Add(a, _consts[188]))
	if ci == ch {
		goto bh
	}
	Z = ci
bi:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	switch ee {
	case 0:
		g = 8637602
		goto r
	case 1:
		goto bj
	case 2:
		goto bk
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = z
	ft = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ft
	m.StepsLeft = b - 1
	Fn8640(m, c+8, c+248, 2, l4)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d4 <= 0 {
		goto a1
	}
	goto aY
a2:
	bS = *(*int32)(unsafe.Add(a, _consts[186]))
	if bS <= 0 {
		goto a5
	}
	G = o
	H = bS
	goto c
a3:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4911
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4910
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	aw = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aw
	ax = aw * 12
	if ax == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	ay = Fn1061(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay == 0 {
		goto bn
	}
	az = ay
bo:
	S = az
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 0
	bV = S + 12
	if uint32(bV) < uint32(ax+az) {
		S = bV
		goto bp
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aw), float32(0.5)))
	ea = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA < ea {
		goto M
	}
	aB = e
	goto J
bl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aB = 0
	goto J
M:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a4
bn:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto M
bm:
	bU = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	az = bU
	goto bo
a6:
	V = aC
	aN = l
	W = d
	goto L
a7:
	p = aC
	u = l
	q = d
	J = 1
	goto p
a8:
	r = aC
	v = d
	goto d
a9:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(b0)
	if b0 == 0 {
		r = bY
		v = aD
		goto d
	}
	aF = c + 82
	b1 = 154
	b2 = 0
	aG = l + 2
	if base.B2i32(aG&3 == b2)|0 != b2 {
		p = b1
		u = aG
		q = aF
		J = 1
		goto p
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(b3)
	if b3 == 0 {
		r = b1
		v = aF
		goto d
	}
	b4 = 3
	aH = c + 83
	b5 = 153
	b6 = 0
	aI = l + b4
	if base.B2i32(aI&b4 == b6)|0 != b6 {
		p = b5
		u = aI
		q = aH
		J = 1
		goto p
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(b7)
	if b7 == 0 {
		r = b5
		v = aH
		goto d
	}
	p = 152
	u = l + 4
	q = c + 84
	J = 1
	goto p
ba:
	r = p
	v = q
	goto d
be:
	r = aO
	v = X
	goto d
bf:
	base.MemoryFill(m, v, int32(0), r)
	goto bg
bq:
	m.StepsLeft = b - 1
	A = Fn8861(m, l1, d, g, l3, c+74, c+73, c+75, c+248)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if eg == 7 {
		G = o
		H = 7
		goto c
	}
	if A == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if ei == 0 {
		goto bs
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	if cm == 0 {
		goto I
	}
	L = 1
	D = cm
	goto f
bh:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	m.StepsLeft = b - 1
	ed = Fn8475(m, Y+12)
	a = m.M
	b = m.StepsLeft
	Z = ed
	goto bi
r:
	m.G0 = Y + 16
	goto bq
bj:
	g = Z + 19
	goto r
bk:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if cj != 0 {
		goto bt
	}
	ck = 8637602
bu:
	g = ck
	goto r
bt:
	ck = cj
	goto bu
br:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	L = o
	D = eh
	goto f
bs:
	cl = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ej == 0 {
		L = cl
		D = aS
		goto f
	}
	m.StepsLeft = b - 1
	ek = Fn1023(m, 8475972, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(ek == 0)|aS&255 != 0 {
		L = cl
		D = aS
		goto f
	}
	goto I
Q:
	cn = *(*int32)(unsafe.Add(a, _consts[186]))
	if cn <= 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = cn
	t = I
	goto b
R:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4911
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4910
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	aT = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aT
	aU = aT * 12
	if aU == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	aV = Fn1061(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV == 0 {
		goto bx
	}
	aW = aV
by:
	aa = aW
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = 0
	cq = aa + 12
	if uint32(cq) < uint32(aU+aW) {
		aa = cq
		goto bz
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aX
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aT), float32(0.5)))
	eq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aX < eq {
		goto N
	}
	aY = f
	goto t
bv:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aY = 0
	goto t
N:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto S
bx:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto N
bw:
	cp = 25542640
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aW = cp
	goto by
U:
	er = m.G0
	ab = er - 16
	m.G0 = ab
	cs = *(*int32)(unsafe.Add(a, _consts[188]))
	if cs == 0 {
		goto bA
	}
	ac = cs
bB:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	switch et {
	case 0:
		aZ = 8637602
		goto s
	case 1:
		goto bC
	case 2:
		goto bD
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	h = aZ
	goto X
bA:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	m.StepsLeft = b - 1
	es = Fn8475(m, ab+12)
	a = m.M
	b = m.StepsLeft
	ac = es
	goto bB
s:
	m.G0 = ab + 16
	goto bE
bC:
	aZ = ac + 19
	goto s
bD:
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ct != 0 {
		goto bF
	}
	cu = 8637602
bG:
	aZ = cu
	goto s
bF:
	cu = ct
	goto bG
V:
	cv = l2
	goto W
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ey - 1
	j = a0
	goto h
aa:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bc = h
	ag = eC
	ah = s
	goto v
ab:
	w = a7
	B = cz
	goto j
ac:
	w = a8
	B = cB
	goto j
ad:
	w = a9
	B = cE
	goto j
aj:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c0
	goto y
ak:
	c3 = C + 8
	bn = c2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	*(*int32)(unsafe.Add(a, uint32(bn)+64)) = eR + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c5 != 0 {
		c3 = c4 + 8
		bn = c5
		goto bH
	}
	goto al
E:
	dp = 0
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	dq = 7
	m.StepsLeft = b - 1
	ao = Fn8861(m, l1, d, g, l3, c+74, c+73, c+75, c+248)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if e3 == dq {
		G = dp
		H = dq
		goto c
	}
	if ao == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = -127
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	if e4 != 0 {
		n = ao
		goto a
	}
	bI = ao
	bJ = ao
	goto aR
C:
	if A != 0 {
		bw = L
		bx = D
		by = A
		goto F
	}
	goto E
aG:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bt = g
	am = eU
	an = d
	goto D
aH:
	x = bo
	E = c8
	goto m
aI:
	x = bp
	E = da
	goto m
aJ:
	x = bq
	E = dd
	goto m
aM:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eX == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eY = Fn1023(m, 8475972, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(eY == 0)|bv&255 != 0 {
		dr = c6
		ds = bv
		F = y
		goto aO
	}
	goto aN
bJ:
	bw = 1
	bx = bv
	by = y
	goto F
bI:
	G = dp
	H = 2
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = dz
	bH = bG
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	t = ar
	goto b
an:
	bL = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(112)))
	m.StepsLeft = b - 1
	O = Fn1061(m, bL)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto O
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(O-4))))
	dK = 0
	if base.B2i32(fh&3 == dK)|base.B2i32(bL == dK) != 0 {
		goto O
	}
	base.MemoryFill(m, O, int32(0), bL)
O:
	if O != 0 {
		goto bK
	}
	as = j
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(as)+64))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = fi - 1
	dL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if dL != 0 {
		as = dL
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	t = ar
	goto b
bK:
	k = O
	dT = 19641227
	dU = 19700503
	goto aA
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bM = base.B2i32(fk != 19641227)
	goto ap
aq:
	at = dM
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(at)+64))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = fl - 1
	dN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if dN != 0 {
		at = dN
		goto bM
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	dR = dQ
	goto ax
ay:
	dS = 0
	goto az
aB:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
	dV = base.B2i32(fm == 0)
	goto aC
aF:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr+P<<1))))
	Q = fs
	goto k
aD:
	if P == 0 {
		goto z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(fp+P<<2))))
	Q = fq
	goto k
aE:
	if P == 0 {
		goto z
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+P<<2)))
	Q = fo
	goto k
}
func Fn9943(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aO, b, aP, O, P, aQ, aR, aS, aT, Q, aU, R, q, s, aV int32
	var S, aW, C, aX, t, aY, u, T, v, j, aZ, a0, U, D, a1, V int32
	var W, a2, X, Y, a3, a4, a5, E, d, a6, a7, a8, a9, ba, bb, Z int32
	var bc, bd, be, aa, ab, ac, bf, bg, bh, bi, F, bj, bk, w, ad, x int32
	var k, bl, bm, ae, G, bn, af, ag, bo, ah, ai, bp, bq, br, bs, g int32
	var bt, bu, bv, aj, bw, bx, by, ak, bz, bA, bB, bC, bD, bE, bF, al int32
	var am, an, bG, bH, bI, bJ, H, bK, bL, y, ao, I, l, bM, bN, ap int32
	var J, bO, aq, ar, bP, as, at, bQ, bR, bS, bT, f, bU, bV, bW, au int32
	var bX, bY, bZ, b0, b1, K, b2, b3, av, b4, b5, b6, b7, b8, b9, ca int32
	var cb, aw, cc, cd, ax, ce, cf, cg, i, h, n, ch, ci, cj, ck, cl int32
	var ay, o, p, L, cm, cn, N, co, cp, cq, cr, az, cs, aA, ct, aB int32
	var cu, cv, cw, cx, cy, cz, aC, cA, aD, cB, aE int32
	var aF, cC int64
	var aG, r, aH, aI, z, aJ, aK, aL, A, cD, cE, aM, aN, B, cF float64
	_, _, _, _, _, _ = a9, bv, bW, b4, cb, ck
	e = 0
	aO = m.G0
	b = aO - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	aP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if e < aP {
		goto c
	}
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(O)
	P = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	m.StepsLeft = c - 1
	aS = m.T0[aR].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 0, b+32)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+60))
	m.StepsLeft = c - 1
	b9 = m.T0[b8].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, b+32)
	a = m.M
	c = m.StepsLeft
	if b9 != 0 {
		goto p
	}
	ax = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	m.StepsLeft = c - 1
	m.T0[cf].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, ax, b+188, b+184, l5)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ax < cg {
		o = e
		p = e
		goto b
	}
	i = e
	h = e
a:
	m.StepsLeft = c - 1
	n = Fn1061(m, 76)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if h == 0 {
		goto s
	}
	if i == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if cl != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
v:
	ay = 0
	o = ay
	p = ay
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25908952
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L != 0 {
		goto w
	}
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25837860
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if cq&4 == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = cr - 4
	cs = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cs - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = ct - 4
	if aB == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
e:
	if p != 0 {
		goto A
	}
B:
	if o != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25837860
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if cy&4 == 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aC = cz - 4
	cA = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cA - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aE = cB - 4
	if aE == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = b + 192
	m.StepsLeft = c
	return
o:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = 0
	m.StepsLeft = c - 1
	aU = Fn8750(m, b+120, aT+4, Q)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = *(*int32)(unsafe.Add(a, uint32(R)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	s = *(*int32)(unsafe.Add(a, uint32(R)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	aG = base.F64_add(l1, float64(3.1536e+10))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	r = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if s == Q {
		goto E
	}
	if base.F64_lt(r, aG) == 0 {
		goto F
	}
	if S != 0 {
		i = 0
		h = e
		goto a
	}
G:
	aH = base.F64_add(base.F64_add(r, base.F64_convert_i32_s(q)), base.F64_convert_i32_s(s))
	aW = m.G0
	C = aW - 16
	m.G0 = C
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aX {
		goto g
	}
	aI = float64(8.64e+07)
	z = base.F64_floor(base.F64_div(aH, aI))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aH), base.F64_mul(z, aI)))
	if base.F64_lt(z, float64(-2.147483648e+09))|base.F64_gt(z, float64(2.147483647e+09)) != 0 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn9384(m, base.I32_trunc_sat_f64_s(z), b+28, b+23, b+22, b+21, C+14, l5)
	a = m.M
	c = m.StepsLeft
g:
	m.G0 = C + 16
	t = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < aY {
		o = e
		p = t
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto I
	}
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	E = Fn8750(m, b+56, a5+4, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	d = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto K
	}
L:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	if bb != q {
		goto d
	}
	Z = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	m.StepsLeft = c - 1
	be = m.T0[bd].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, r, Z, b+32)
	a = m.M
	c = m.StepsLeft
	if be == Z {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ac = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if base.B2i32(ab == ac) == base.B2i32(bg == ac) {
		goto d
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.F64_lt(aJ, base.F64_add(r, float64(3.1536e+10))) == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	aK = base.F64_add(base.F64_add(aJ, base.F64_convert_i32_s(bh)), base.F64_convert_i32_s(ab))
	bi = m.G0
	F = bi - 16
	m.G0 = F
	bj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bj {
		goto h
	}
	aL = float64(8.64e+07)
	A = base.F64_floor(base.F64_div(aK, aL))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aK), base.F64_mul(A, aL)))
	if base.F64_lt(A, float64(-2.147483648e+09))|base.F64_gt(A, float64(2.147483647e+09)) != 0 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn9384(m, base.I32_trunc_sat_f64_s(A), b+28, b+23, b+22, b+21, F+14, l5)
	a = m.M
	c = m.StepsLeft
h:
	m.G0 = F + 16
	bk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bk {
		o = d
		p = t
		goto b
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	k = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto N
	}
O:
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	bs = Fn8750(m, E, br+4, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	g = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto P
	}
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	m.StepsLeft = c - 1
	by = Fn10761(m, g, l1, bw, bx, 1, b+8)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		goto f
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(cD, l1) != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if q != bz {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if s == bA {
		av = g
		goto i
	}
f:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.StepsLeft = c - 1
	m.T0[bC].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+60))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, b+32)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = *(*int32)(unsafe.Add(a, uint32(al)+72))
	an = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if base.B2i32(am == an) == base.B2i32(bH == an) {
		goto j
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+68))
	aM = base.F64_add(base.F64_add(cE, base.F64_convert_i32_s(bI)), base.F64_convert_i32_s(am))
	bJ = m.G0
	H = bJ - 16
	m.G0 = H
	bK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bK {
		goto k
	}
	aN = float64(8.64e+07)
	B = base.F64_floor(base.F64_div(aM, aN))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aM), base.F64_mul(B, aN)))
	if base.F64_lt(B, float64(-2.147483648e+09))|base.F64_gt(B, float64(2.147483647e+09)) != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn9384(m, base.I32_trunc_sat_f64_s(B), b+28, b+23, b+22, b+21, H+14, l5)
	a = m.M
	c = m.StepsLeft
k:
	m.G0 = H + 16
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bL {
		o = d
		p = t
		goto b
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	l = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto S
	}
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	bT = Fn8750(m, E, bS+4, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	f = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto U
	}
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+68))
	bY = *(*int32)(unsafe.Add(a, uint32(au)+72))
	m.StepsLeft = c - 1
	bZ = Fn10760(m, f, l1, bX, bY, 0, b+8)
	a = m.M
	c = m.StepsLeft
	if bZ != 0 {
		goto W
	}
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	m.StepsLeft = c - 1
	m.T0[b1].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
j:
	K = 0
	if d == K {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.StepsLeft = c - 1
	m.T0[b3].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	i = K
	h = 0
	goto a
E:
	if S == 0 {
		goto Z
	}
	if base.F64_lt(r, aG) != 0 {
		goto G
	}
	i = 0
	h = e
	goto a
Z:
	i = 0
	h = e
	goto a
F:
	i = 0
	h = e
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto g
I:
	if uint32(u-22) <= 6 {
		goto aa
	}
	W = 7
	a2 = base.I32_div_s(u+6, W)
	if uint32(u-29) < uint32(W) {
		goto ab
	}
	X = base.I32_extend16_s(a2)
ac:
	Y = X
ad:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = 25892036
	goto J
aa:
	if v&3 != 0 {
		D = 0
		goto l
	}
	aZ = base.I32_rem_s(v, int32(100))
	if aZ != 0 {
		D = 12
		goto l
	}
	a0 = base.I32_rem_s(v, int32(400))
	if a0 != 0 {
		goto ae
	}
	U = 12
af:
	D = U
l:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(D+T)+uint32(_consts[191]))))
	if a1 < u+7 {
		goto ag
	}
	V = 4
ah:
	Y = V
	goto ad
ae:
	U = 0
	goto af
ag:
	V = -1
	goto ah
ab:
	X = -1
	goto ac
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	a8 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908572
	m.StepsLeft = c - 1
	a9 = Fn8750(m, d+4, E, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908676
	goto L
i:
	m.StepsLeft = c - 1
	b4 = Fn8750(m, aU, d+4, 0)
	a = m.M
	c = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	i = av
	h = d
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
N:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	if uint32(w-22) <= 6 {
		goto ai
	}
	ag = 7
	bo = base.I32_div_s(w+6, ag)
	if uint32(w-29) < uint32(ag) {
		goto aj
	}
	ah = bo
ak:
	ai = ah
al:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(k))) = 25892036
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bp
	bq = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bq
	goto O
ai:
	if x&3 != 0 {
		G = 0
		goto m
	}
	bl = base.I32_rem_s(x, int32(100))
	if bl != 0 {
		G = 12
		goto m
	}
	bm = base.I32_rem_s(x, int32(400))
	if bm != 0 {
		goto am
	}
	ae = 12
an:
	G = ae
m:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(G+ad)+uint32(_consts[191]))))
	if bn < w+7 {
		goto ao
	}
	af = 4
ap:
	ai = af
	goto al
am:
	ae = 0
	goto an
ao:
	af = -1
	goto ap
aj:
	ah = -1
	goto ak
P:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cC = *(*int64)(unsafe.Add(a, uint32(bt)+68))
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(g))) = 25908572
	m.StepsLeft = c - 1
	bv = Fn8750(m, g+4, bs, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = x - 1
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 25908676
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = cC
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto k
S:
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	if uint32(y-22) <= 6 {
		goto aq
	}
	ar = 7
	bP = base.I32_div_s(y+6, ar)
	if uint32(y-29) < uint32(ar) {
		goto ar
	}
	as = bP
as:
	at = as
at:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = 25892036
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bQ
	bR = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bR
	goto T
aq:
	if I&3 != 0 {
		J = 0
		goto n
	}
	bM = base.I32_rem_s(I, int32(100))
	if bM != 0 {
		J = 12
		goto n
	}
	bN = base.I32_rem_s(I, int32(400))
	if bN != 0 {
		goto au
	}
	ap = 12
av:
	J = ap
n:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(J+ao)+uint32(_consts[191]))))
	if bO < y+7 {
		goto aw
	}
	aq = 4
ax:
	at = aq
	goto at
au:
	ap = 0
	goto av
aw:
	aq = -1
	goto ax
ar:
	as = -1
	goto as
U:
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = 25908572
	bV = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = c - 1
	bW = Fn8750(m, f+4, bT, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bV - 1
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = 25908676
	goto V
W:
	cF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_le(cF, r) == 0 {
		av = f
		goto i
	}
	goto X
Y:
	i = K
	h = 0
	goto a
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	cb = Fn8750(m, b+120, ca+4, 0)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	i = e
	h = e
	goto a
q:
	ch = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(ch)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(n))) = 25908572
	ci = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	m.StepsLeft = c - 1
	ck = Fn8750(m, n+4, b+120, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = cj
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = ci
	*(*int32)(unsafe.Add(a, uint32(n))) = 25908624
	goto r
s:
	o = h
	p = i
	goto b
t:
	o = h
	p = i
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto v
w:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = c - 1
	m.T0[cn].(func(*base.Module, int32))(m, L)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	m.StepsLeft = c - 1
	m.T0[cp].(func(*base.Module, int32))(m, N)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = c - 1
	m.T0[cv].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	goto B
C:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = c - 1
	m.T0[cx].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	goto D
}
func Fn10040(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, v, A, w, B, c, d, aM, aN, C, aO, D, aP, E, e, aQ int32
	var aR, F, aS, G, aT, H, f, aU, aV, I, aW, J, aX, K, g, aY int32
	var aZ, L, a0, N, a1, O, h, a2, a3, P, a4, Q, a5, R, i, a6 int32
	var a7, S, a8, T, a9, U, j, ba, bb, V, bc, W, bd, X, k, be int32
	var bf, Y, bg, Z, bh, aa, l, bi, bj, ab, bk, ac, bl, ad, n, bm int32
	var bn, ae, bo, af, bp, ag, o, bq, br, ah, bs, ai, bt, aj, p, bu int32
	var bv, ak, bw, al, bx, am, q, by, bz, an, bA, ao, bB, ap, r, bC int32
	var bD, aq, bE, ar, bF, as, s, bG, bH, at, bI, au, bJ, av, t, bK int32
	var bL, aw, bM, ax, bN, ay, az, aA, u, bO, bP, aB, bQ, aC, bR, aD int32
	var bS, bT, aE, bU, aF, bV, aG, x, y, bW, aH, bX, aI, bY, aJ, bZ int32
	var aK, aL int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894376
	v = z
	A = z
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		w = v
		B = 15
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = l0 + w
			d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
				if aM&4 == 0 {
				} else {
					aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
					C = aN - 4
					aO = *(*int32)(unsafe.Add(a, uint32(C)))
					D = aO - 1
					*(*int32)(unsafe.Add(a, uint32(C))) = D
					if D != 0 {
					} else {
						aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
						E = aP - 4
						if E == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, E)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if d == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				}
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
			if e == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
				if aQ&4 == 0 {
				} else {
					aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
					F = aR - 4
					aS = *(*int32)(unsafe.Add(a, uint32(F)))
					G = aS - 1
					*(*int32)(unsafe.Add(a, uint32(F))) = G
					if G != 0 {
					} else {
						aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
						H = aT - 4
						if H == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, H)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if e == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				}
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
			if f == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25837860
				aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
				if aU&4 == 0 {
				} else {
					aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
					I = aV - 4
					aW = *(*int32)(unsafe.Add(a, uint32(I)))
					J = aW - 1
					*(*int32)(unsafe.Add(a, uint32(I))) = J
					if J != 0 {
					} else {
						aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
						K = aX - 4
						if K == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, K)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if f == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				}
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
			if g == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25837860
				aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if aY&4 == 0 {
				} else {
					aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
					L = aZ - 4
					a0 = *(*int32)(unsafe.Add(a, uint32(L)))
					N = a0 - 1
					*(*int32)(unsafe.Add(a, uint32(L))) = N
					if N != 0 {
					} else {
						a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
						O = a1 - 4
						if O == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, O)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if g == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
			if h == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25837860
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
				if a2&4 == 0 {
				} else {
					a3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
					P = a3 - 4
					a4 = *(*int32)(unsafe.Add(a, uint32(P)))
					Q = a4 - 1
					*(*int32)(unsafe.Add(a, uint32(P))) = Q
					if Q != 0 {
					} else {
						a5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
						R = a5 - 4
						if R == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, R)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if h == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				}
			}
			i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
			if i == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25837860
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
				if a6&4 == 0 {
				} else {
					a7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
					S = a7 - 4
					a8 = *(*int32)(unsafe.Add(a, uint32(S)))
					T = a8 - 1
					*(*int32)(unsafe.Add(a, uint32(S))) = T
					if T != 0 {
					} else {
						a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
						U = a9 - 4
						if U == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, U)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if i == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, i)
					a = m.M
					b = m.StepsLeft
				}
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
			if j == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25837860
				ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
				if ba&4 == 0 {
				} else {
					bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
					V = bb - 4
					bc = *(*int32)(unsafe.Add(a, uint32(V)))
					W = bc - 1
					*(*int32)(unsafe.Add(a, uint32(V))) = W
					if W != 0 {
					} else {
						bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
						X = bd - 4
						if X == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, X)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if j == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
			if k == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25837860
				be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
				if be&4 == 0 {
				} else {
					bf = *(*int32)(unsafe.Add(a, uint32(k)+20))
					Y = bf - 4
					bg = *(*int32)(unsafe.Add(a, uint32(Y)))
					Z = bg - 1
					*(*int32)(unsafe.Add(a, uint32(Y))) = Z
					if Z != 0 {
					} else {
						bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
						aa = bh - 4
						if aa == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, aa)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if k == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
			if l == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25837860
				bi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
				if bi&4 == 0 {
				} else {
					bj = *(*int32)(unsafe.Add(a, uint32(l)+20))
					ab = bj - 4
					bk = *(*int32)(unsafe.Add(a, uint32(ab)))
					ac = bk - 1
					*(*int32)(unsafe.Add(a, uint32(ab))) = ac
					if ac != 0 {
					} else {
						bl = *(*int32)(unsafe.Add(a, uint32(l)+20))
						ad = bl - 4
						if ad == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ad)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if l == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, l)
					a = m.M
					b = m.StepsLeft
				}
			}
			n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
			if n == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25837860
				bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
				if bm&4 == 0 {
				} else {
					bn = *(*int32)(unsafe.Add(a, uint32(n)+20))
					ae = bn - 4
					bo = *(*int32)(unsafe.Add(a, uint32(ae)))
					af = bo - 1
					*(*int32)(unsafe.Add(a, uint32(ae))) = af
					if af != 0 {
					} else {
						bp = *(*int32)(unsafe.Add(a, uint32(n)+20))
						ag = bp - 4
						if ag == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ag)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if n == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, n)
					a = m.M
					b = m.StepsLeft
				}
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
			if o == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25837860
				bq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
				if bq&4 == 0 {
				} else {
					br = *(*int32)(unsafe.Add(a, uint32(o)+20))
					ah = br - 4
					bs = *(*int32)(unsafe.Add(a, uint32(ah)))
					ai = bs - 1
					*(*int32)(unsafe.Add(a, uint32(ah))) = ai
					if ai != 0 {
					} else {
						bt = *(*int32)(unsafe.Add(a, uint32(o)+20))
						aj = bt - 4
						if aj == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, aj)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if o == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				}
			}
			p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
			if p == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25837860
				bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
				if bu&4 == 0 {
				} else {
					bv = *(*int32)(unsafe.Add(a, uint32(p)+20))
					ak = bv - 4
					bw = *(*int32)(unsafe.Add(a, uint32(ak)))
					al = bw - 1
					*(*int32)(unsafe.Add(a, uint32(ak))) = al
					if al != 0 {
					} else {
						bx = *(*int32)(unsafe.Add(a, uint32(p)+20))
						am = bx - 4
						if am == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, am)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if p == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				}
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
			if q == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25837860
				by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
				if by&4 == 0 {
				} else {
					bz = *(*int32)(unsafe.Add(a, uint32(q)+20))
					an = bz - 4
					bA = *(*int32)(unsafe.Add(a, uint32(an)))
					ao = bA - 1
					*(*int32)(unsafe.Add(a, uint32(an))) = ao
					if ao != 0 {
					} else {
						bB = *(*int32)(unsafe.Add(a, uint32(q)+20))
						ap = bB - 4
						if ap == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ap)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if q == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
			if r == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(r)+4)) = 25837860
				bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
				if bC&4 == 0 {
				} else {
					bD = *(*int32)(unsafe.Add(a, uint32(r)+20))
					aq = bD - 4
					bE = *(*int32)(unsafe.Add(a, uint32(aq)))
					ar = bE - 1
					*(*int32)(unsafe.Add(a, uint32(aq))) = ar
					if ar != 0 {
					} else {
						bF = *(*int32)(unsafe.Add(a, uint32(r)+20))
						as = bF - 4
						if as == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, as)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if r == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, r)
					a = m.M
					b = m.StepsLeft
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
			if s == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25837860
				bG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
				if bG&4 == 0 {
				} else {
					bH = *(*int32)(unsafe.Add(a, uint32(s)+20))
					at = bH - 4
					bI = *(*int32)(unsafe.Add(a, uint32(at)))
					au = bI - 1
					*(*int32)(unsafe.Add(a, uint32(at))) = au
					if au != 0 {
					} else {
						bJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
						av = bJ - 4
						if av == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, av)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if s == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, s)
					a = m.M
					b = m.StepsLeft
				}
			}
			t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
			if t == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25837860
				bK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
				if bK&4 == 0 {
				} else {
					bL = *(*int32)(unsafe.Add(a, uint32(t)+20))
					aw = bL - 4
					bM = *(*int32)(unsafe.Add(a, uint32(aw)))
					ax = bM - 1
					*(*int32)(unsafe.Add(a, uint32(aw))) = ax
					if ax != 0 {
					} else {
						bN = *(*int32)(unsafe.Add(a, uint32(t)+20))
						ay = bN - 4
						if ay == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ay)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if t == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				}
			}
			az = B - 1
			if az != 0 {
				w = w - -64
				B = az
				continue
			}
			break
			break
		}
		aA = A + 1
		if aA != 3 {
			v = v + 960
			A = aA
			continue
		}
		break
		break
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[208])))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25837860
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
		if bO&4 == 0 {
		} else {
			bP = *(*int32)(unsafe.Add(a, uint32(u)+20))
			aB = bP - 4
			bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
			aC = bQ - 1
			*(*int32)(unsafe.Add(a, uint32(aB))) = aC
			if aC != 0 {
			} else {
				bR = *(*int32)(unsafe.Add(a, uint32(u)+20))
				aD = bR - 4
				if aD == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, aD)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[209]))) = 25837860
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[210]))))
	if bS&4 == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[211])))
		aE = bT - 4
		bU = *(*int32)(unsafe.Add(a, uint32(aE)))
		aF = bU - 1
		*(*int32)(unsafe.Add(a, uint32(aE))) = aF
		if aF != 0 {
		} else {
			bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[211])))
			aG = bV - 4
			if aG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	x = 17280
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		y = l0 + x
		*(*int32)(unsafe.Add(a, uint32(y-48))) = 25837860
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(y-44))))
		if bW&4 == 0 {
		} else {
			aH = y - 32
			bX = *(*int32)(unsafe.Add(a, uint32(aH)))
			aI = bX - 4
			bY = *(*int32)(unsafe.Add(a, uint32(aI)))
			aJ = bY - 1
			*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
			if aJ != 0 {
			} else {
				bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
				aK = bZ - 4
				if aK == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, aK)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		aL = x + -64
		if aL != 0 {
			x = aL
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l0
}
func Fn10180(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ae, c, B, af, d, C, n, be, bf, bg, ag, o, bh, bi, D int32
	var bj, bk, ah, bl, bm, ai, bn, aj, bo, ak, e, E, p, bp, bq, br int32
	var al, q, bs, bt, F, bu, bv, am, bw, bx, an, by, ao, bz, ap, f int32
	var G, r, bA, bB, bC, aq, s, bD, bE, H, bF, bG, ar, bH, bI, as int32
	var bJ, at, bK, au, av, aw, I, ax, ay, bL, g, J, t, bM, bN, bO int32
	var az, u, bP, bQ, K, bR, bS, aA, bT, bU, aB, bV, aC, bW, aD, bX int32
	var L, aE, bY, N, aF, aG, aH, O, aI, aJ, bZ, h, P, v, b0, b1 int32
	var b2, aK, w, b3, b4, Q, b5, b6, aL, b7, b8, aM, b9, aN, ca, aO int32
	var cb, R, aP, cc, S, cd, ce, aQ, cf, aR, cg, aS, aT, ch, T, U int32
	var V, aU, W, X, ci, aV, cj, aW, ck, aX, cl, aY, aZ, Y, cm, cn int32
	var a0, i, Z, x, co, cp, cq, a1, y, cr, cs, aa, ct, cu, a2, cv int32
	var cw, a3, cx, a4, cy, a5, a6, j, ab, z, cz, cA, cB, a7, A, cC int32
	var cD, ac, cE, cF, a8, cG, cH, a9, cI, ba, cJ, bb, ad, cK, cL, k int32
	var bc, bd, cM, cN int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l)))
		if ae != 0 {
			c = ae
			B = l + 4
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				af = 0
				d = *(*int32)(unsafe.Add(a, uint32(c)+80))
				if d == af {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(d)+80))
					n = *(*int32)(unsafe.Add(a, uint32(d)+84))
					if C != n {
						if n != 0 {
							be = *(*int32)(unsafe.Add(a, uint32(n)))
							bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
							m.StepsLeft = b - 1
							m.T0[bf].(func(*base.Module, int32))(m, n)
							a = m.M
							b = m.StepsLeft
							bg = *(*int32)(unsafe.Add(a, uint32(d)+80))
							ag = bg
						} else {
							ag = C
						}
						*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
						o = ag
					} else {
						o = C
					}
					if o != 0 {
						bh = *(*int32)(unsafe.Add(a, uint32(o)))
						bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
						m.StepsLeft = b - 1
						m.T0[bi].(func(*base.Module, int32))(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
					D = *(*int32)(unsafe.Add(a, uint32(d)+92))
					if D != 0 {
						bj = *(*int32)(unsafe.Add(a, uint32(D)))
						bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
						m.StepsLeft = b - 1
						m.T0[bk].(func(*base.Module, int32))(m, D)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
					ah = 0
					*(*int32)(unsafe.Add(a, uint32(d)+92)) = ah
					bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
					if bl&4 == ah {
					} else {
						bm = *(*int32)(unsafe.Add(a, uint32(d)+32))
						ai = bm - 4
						bn = *(*int32)(unsafe.Add(a, uint32(ai)))
						aj = bn - 1
						*(*int32)(unsafe.Add(a, uint32(ai))) = aj
						if aj != 0 {
						} else {
							bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
							ak = bo - 4
							if ak == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, ak)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					if d == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, d)
						a = m.M
						b = m.StepsLeft
					}
				}
				e = *(*int32)(unsafe.Add(a, uint32(c)+96))
				if e == 0 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(e)+80))
					p = *(*int32)(unsafe.Add(a, uint32(e)+84))
					if E != p {
						if p != 0 {
							bp = *(*int32)(unsafe.Add(a, uint32(p)))
							bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
							m.StepsLeft = b - 1
							m.T0[bq].(func(*base.Module, int32))(m, p)
							a = m.M
							b = m.StepsLeft
							br = *(*int32)(unsafe.Add(a, uint32(e)+80))
							al = br
						} else {
							al = E
						}
						*(*int32)(unsafe.Add(a, uint32(e)+84)) = 0
						q = al
					} else {
						q = E
					}
					if q != 0 {
						bs = *(*int32)(unsafe.Add(a, uint32(q)))
						bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
						m.StepsLeft = b - 1
						m.T0[bt].(func(*base.Module, int32))(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
					F = *(*int32)(unsafe.Add(a, uint32(e)+92))
					if F != 0 {
						bu = *(*int32)(unsafe.Add(a, uint32(F)))
						bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
						m.StepsLeft = b - 1
						m.T0[bv].(func(*base.Module, int32))(m, F)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
					am = 0
					*(*int32)(unsafe.Add(a, uint32(e)+92)) = am
					bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
					if bw&4 == am {
					} else {
						bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
						an = bx - 4
						by = *(*int32)(unsafe.Add(a, uint32(an)))
						ao = by - 1
						*(*int32)(unsafe.Add(a, uint32(an))) = ao
						if ao != 0 {
						} else {
							bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
							ap = bz - 4
							if ap == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, ap)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					if e == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, e)
						a = m.M
						b = m.StepsLeft
					}
				}
				f = *(*int32)(unsafe.Add(a, uint32(c)+100))
				if f == 0 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(f)+80))
					r = *(*int32)(unsafe.Add(a, uint32(f)+84))
					if G != r {
						if r != 0 {
							bA = *(*int32)(unsafe.Add(a, uint32(r)))
							bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
							m.StepsLeft = b - 1
							m.T0[bB].(func(*base.Module, int32))(m, r)
							a = m.M
							b = m.StepsLeft
							bC = *(*int32)(unsafe.Add(a, uint32(f)+80))
							aq = bC
						} else {
							aq = G
						}
						*(*int32)(unsafe.Add(a, uint32(f)+84)) = 0
						s = aq
					} else {
						s = G
					}
					if s != 0 {
						bD = *(*int32)(unsafe.Add(a, uint32(s)))
						bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
						m.StepsLeft = b - 1
						m.T0[bE].(func(*base.Module, int32))(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(f)+80)) = 0
					H = *(*int32)(unsafe.Add(a, uint32(f)+92))
					if H != 0 {
						bF = *(*int32)(unsafe.Add(a, uint32(H)))
						bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
						m.StepsLeft = b - 1
						m.T0[bG].(func(*base.Module, int32))(m, H)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25837860
					ar = 0
					*(*int32)(unsafe.Add(a, uint32(f)+92)) = ar
					bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
					if bH&4 == ar {
					} else {
						bI = *(*int32)(unsafe.Add(a, uint32(f)+32))
						as = bI - 4
						bJ = *(*int32)(unsafe.Add(a, uint32(as)))
						at = bJ - 1
						*(*int32)(unsafe.Add(a, uint32(as))) = at
						if at != 0 {
						} else {
							bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
							au = bK - 4
							if au == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, au)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					if f == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, f)
						a = m.M
						b = m.StepsLeft
					}
				}
				av = *(*int32)(unsafe.Add(a, uint32(c)+108))
				if av == 0 {
				} else {
					aw = *(*int32)(unsafe.Add(a, uint32(c)+112))
					if aw != 0 {
						I = 0
						ax = aw
						ay = af
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
							g = *(*int32)(unsafe.Add(a, uint32(bL+I)))
							if g != 0 {
								J = *(*int32)(unsafe.Add(a, uint32(g)+80))
								t = *(*int32)(unsafe.Add(a, uint32(g)+84))
								if J != t {
									if t != 0 {
										bM = *(*int32)(unsafe.Add(a, uint32(t)))
										bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
										m.StepsLeft = b - 1
										m.T0[bN].(func(*base.Module, int32))(m, t)
										a = m.M
										b = m.StepsLeft
										bO = *(*int32)(unsafe.Add(a, uint32(g)+80))
										az = bO
									} else {
										az = J
									}
									*(*int32)(unsafe.Add(a, uint32(g)+84)) = 0
									u = az
								} else {
									u = J
								}
								if u != 0 {
									bP = *(*int32)(unsafe.Add(a, uint32(u)))
									bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
									m.StepsLeft = b - 1
									m.T0[bQ].(func(*base.Module, int32))(m, u)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								*(*int32)(unsafe.Add(a, uint32(g)+80)) = 0
								K = *(*int32)(unsafe.Add(a, uint32(g)+92))
								if K != 0 {
									bR = *(*int32)(unsafe.Add(a, uint32(K)))
									bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
									m.StepsLeft = b - 1
									m.T0[bS].(func(*base.Module, int32))(m, K)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25837860
								aA = 0
								*(*int32)(unsafe.Add(a, uint32(g)+92)) = aA
								bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
								if bT&4 == aA {
								} else {
									bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
									aB = bU - 4
									bV = *(*int32)(unsafe.Add(a, uint32(aB)))
									aC = bV - 1
									*(*int32)(unsafe.Add(a, uint32(aB))) = aC
									if aC != 0 {
									} else {
										bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
										aD = bW - 4
										if aD == 25542640 {
										} else {
											m.StepsLeft = b - 1
											Fn1062(m, aD)
											a = m.M
											b = m.StepsLeft
										}
									}
								}
								if g != 25542640 {
									m.StepsLeft = b - 1
									Fn1062(m, g)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								bX = *(*int32)(unsafe.Add(a, uint32(c)+112))
								L = bX
							} else {
								L = ax
							}
							aE = ay + 1
							if uint32(aE) < uint32(L) {
								I = I + 4
								ax = L
								ay = aE
								continue
							}
							break
							break
						}
						bY = *(*int32)(unsafe.Add(a, uint32(c)+108))
						N = bY
					} else {
						N = av
					}
					if N == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, N)
						a = m.M
						b = m.StepsLeft
					}
				}
				aF = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if aF == 0 {
				} else {
					aG = *(*int32)(unsafe.Add(a, uint32(c)+72))
					if aG != 0 {
						aH = 0
						O = aH
						aI = aG
						aJ = aH
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							bZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
							h = *(*int32)(unsafe.Add(a, uint32(bZ+O)))
							if h != 0 {
								P = *(*int32)(unsafe.Add(a, uint32(h)+80))
								v = *(*int32)(unsafe.Add(a, uint32(h)+84))
								if P != v {
									if v != 0 {
										b0 = *(*int32)(unsafe.Add(a, uint32(v)))
										b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
										m.StepsLeft = b - 1
										m.T0[b1].(func(*base.Module, int32))(m, v)
										a = m.M
										b = m.StepsLeft
										b2 = *(*int32)(unsafe.Add(a, uint32(h)+80))
										aK = b2
									} else {
										aK = P
									}
									*(*int32)(unsafe.Add(a, uint32(h)+84)) = 0
									w = aK
								} else {
									w = P
								}
								if w != 0 {
									b3 = *(*int32)(unsafe.Add(a, uint32(w)))
									b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
									m.StepsLeft = b - 1
									m.T0[b4].(func(*base.Module, int32))(m, w)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								*(*int32)(unsafe.Add(a, uint32(h)+80)) = 0
								Q = *(*int32)(unsafe.Add(a, uint32(h)+92))
								if Q != 0 {
									b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
									b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
									m.StepsLeft = b - 1
									m.T0[b6].(func(*base.Module, int32))(m, Q)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25837860
								aL = 0
								*(*int32)(unsafe.Add(a, uint32(h)+92)) = aL
								b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
								if b7&4 == aL {
								} else {
									b8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
									aM = b8 - 4
									b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
									aN = b9 - 1
									*(*int32)(unsafe.Add(a, uint32(aM))) = aN
									if aN != 0 {
									} else {
										ca = *(*int32)(unsafe.Add(a, uint32(h)+32))
										aO = ca - 4
										if aO == 25542640 {
										} else {
											m.StepsLeft = b - 1
											Fn1062(m, aO)
											a = m.M
											b = m.StepsLeft
										}
									}
								}
								if h != 25542640 {
									m.StepsLeft = b - 1
									Fn1062(m, h)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								cb = *(*int32)(unsafe.Add(a, uint32(c)+72))
								R = cb
							} else {
								R = aI
							}
							aP = aJ + 1
							if uint32(aP) < uint32(R) {
								O = O + 4
								aI = R
								aJ = aP
								continue
							}
							break
							break
						}
						cc = *(*int32)(unsafe.Add(a, uint32(c)+68))
						S = cc
					} else {
						S = aF
					}
					if S == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, S)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
				cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
				if cd&4 == 0 {
				} else {
					ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
					aQ = ce - 4
					cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
					aR = cf - 1
					*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
					if aR != 0 {
					} else {
						cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
						aS = cg - 4
						if aS == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, aS)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if c != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aT = *(*int32)(unsafe.Add(a, uint32(B)))
				if aT != 0 {
					c = aT
					B = B + 4
					continue
				}
				break
				break
			}
			ch = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			T = ch
		} else {
			T = l
		}
		if T != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, T)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	} else {
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if U != 0 {
		V = U - 4
		aU = *(*int32)(unsafe.Add(a, uint32(V)))
		if aU != 0 {
			W = aU << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				X = U + W
				*(*int32)(unsafe.Add(a, uint32(X+-64))) = 25837860
				ci = int32(*(*uint8)(unsafe.Add(a, uint32(X-60))))
				if ci&4 == 0 {
				} else {
					aV = X - 48
					cj = *(*int32)(unsafe.Add(a, uint32(aV)))
					aW = cj - 4
					ck = *(*int32)(unsafe.Add(a, uint32(aW)))
					aX = ck - 1
					*(*int32)(unsafe.Add(a, uint32(aW))) = aX
					if aX != 0 {
					} else {
						cl = *(*int32)(unsafe.Add(a, uint32(aV)))
						aY = cl - 4
						if aY == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, aY)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				aZ = W + -64
				if aZ != 0 {
					W = aZ
					continue
				}
				break
				break
			}
		} else {
		}
		if V != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, V)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if Y != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(Y)))
		cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
		m.StepsLeft = b - 1
		m.T0[cn].(func(*base.Module, int32))(m, Y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = a0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if i == a0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(i)+80))
		x = *(*int32)(unsafe.Add(a, uint32(i)+84))
		if Z != x {
			if x != 0 {
				co = *(*int32)(unsafe.Add(a, uint32(x)))
				cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
				m.StepsLeft = b - 1
				m.T0[cp].(func(*base.Module, int32))(m, x)
				a = m.M
				b = m.StepsLeft
				cq = *(*int32)(unsafe.Add(a, uint32(i)+80))
				a1 = cq
			} else {
				a1 = Z
			}
			*(*int32)(unsafe.Add(a, uint32(i)+84)) = 0
			y = a1
		} else {
			y = Z
		}
		if y != 0 {
			cr = *(*int32)(unsafe.Add(a, uint32(y)))
			cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
			m.StepsLeft = b - 1
			m.T0[cs].(func(*base.Module, int32))(m, y)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(i)+80)) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(i)+92))
		if aa != 0 {
			ct = *(*int32)(unsafe.Add(a, uint32(aa)))
			cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
			m.StepsLeft = b - 1
			m.T0[cu].(func(*base.Module, int32))(m, aa)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
		a2 = 0
		*(*int32)(unsafe.Add(a, uint32(i)+92)) = a2
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
		if cv&4 == a2 {
		} else {
			cw = *(*int32)(unsafe.Add(a, uint32(i)+32))
			a3 = cw - 4
			cx = *(*int32)(unsafe.Add(a, uint32(a3)))
			a4 = cx - 1
			*(*int32)(unsafe.Add(a, uint32(a3))) = a4
			if a4 != 0 {
			} else {
				cy = *(*int32)(unsafe.Add(a, uint32(i)+32))
				a5 = cy - 4
				if a5 == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, a5)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if i == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		}
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = a6
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == a6 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(j)+80))
		z = *(*int32)(unsafe.Add(a, uint32(j)+84))
		if ab != z {
			if z != 0 {
				cz = *(*int32)(unsafe.Add(a, uint32(z)))
				cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
				m.StepsLeft = b - 1
				m.T0[cA].(func(*base.Module, int32))(m, z)
				a = m.M
				b = m.StepsLeft
				cB = *(*int32)(unsafe.Add(a, uint32(j)+80))
				a7 = cB
			} else {
				a7 = ab
			}
			*(*int32)(unsafe.Add(a, uint32(j)+84)) = 0
			A = a7
		} else {
			A = ab
		}
		if A != 0 {
			cC = *(*int32)(unsafe.Add(a, uint32(A)))
			cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
			m.StepsLeft = b - 1
			m.T0[cD].(func(*base.Module, int32))(m, A)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(j)+92))
		if ac != 0 {
			cE = *(*int32)(unsafe.Add(a, uint32(ac)))
			cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
			m.StepsLeft = b - 1
			m.T0[cF].(func(*base.Module, int32))(m, ac)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = 25837860
		a8 = 0
		*(*int32)(unsafe.Add(a, uint32(j)+92)) = a8
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
		if cG&4 == a8 {
		} else {
			cH = *(*int32)(unsafe.Add(a, uint32(j)+32))
			a9 = cH - 4
			cI = *(*int32)(unsafe.Add(a, uint32(a9)))
			ba = cI - 1
			*(*int32)(unsafe.Add(a, uint32(a9))) = ba
			if ba != 0 {
			} else {
				cJ = *(*int32)(unsafe.Add(a, uint32(j)+32))
				bb = cJ - 4
				if bb == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, bb)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ad != 0 {
		cK = *(*int32)(unsafe.Add(a, uint32(ad)))
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
		m.StepsLeft = b - 1
		m.T0[cL].(func(*base.Module, int32))(m, ad)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if k != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
		if bc == 0 {
		} else {
			bd = bc - 1
			*(*int32)(unsafe.Add(a, uint32(k)+4)) = bd
			if bd != 0 {
			} else {
				cM = *(*int32)(unsafe.Add(a, uint32(k)))
				cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
				m.StepsLeft = b - 1
				m.T0[cN].(func(*base.Module, int32))(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bm, g, s, bn, bo, ad, e, t, h, bp, bq, br, ae, i, bs int32
	var bt, u, bu, bv, af, bw, bx, ag, by, ah, bz, ai, aj, f, v, j int32
	var bA, bB, bC, ak, k, bD, bE, w, bF, bG, al, bH, bI, am, bJ, an int32
	var bK, ao, ap, bL, bM, aq, x, bN, c, ar, as, d, bO, y, at, bP int32
	var au, av, z, bQ, bR, aw, A, bS, bT, ax, bU, B, bV, C, ay, az int32
	var D, aA, aB, bW, l, bX, bY, bZ, b0, aC, b1, b2, n, aD, b3, aE int32
	var b4, aF, b5, b6, aG, b7, aH, b8, aI, aJ, aK, E, b9, F, aL, G int32
	var aM, aN, ca, o, cb, cc, cd, ce, aO, cf, cg, p, aP, ch, aQ, ci int32
	var aR, cj, ck, aS, cl, aT, cm, aU, aV, aW, aX, cn, H, aY, I, aZ int32
	var a0, co, q, cp, cq, cr, cs, a1, ct, cu, r, a2, cv, a3, cw, a4 int32
	var cx, cy, a5, cz, a6, cA, a7, a8, cB, J, a9, K, cC, cD, ba, L int32
	var cE, cF, N, bb, O, cG, cH, bc, P, cI, cJ, Q, bd, R, cK, cL int32
	var be, S, cM, cN, T, bf, U, cO, cP, bg, V, cQ, cR, W, bh, X int32
	var cS, cT, bi, Y, cU, cV, Z, bj, aa, cW, cX, bk, ab, cY, cZ, bl int32
	var c0 int32
	var c1, c2, c3, c4, c5, c6 int64
	ac = 0
	bm = m.G0
	g = bm - 16
	m.G0 = g
	if l1 == ac {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		if s != 0 {
			bn = *(*int32)(unsafe.Add(a, uint32(s)))
			bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
			m.StepsLeft = b - 1
			m.T0[bo].(func(*base.Module, int32))(m, s)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = l1
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
		e = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		if e == ad {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(e)+80))
			h = *(*int32)(unsafe.Add(a, uint32(e)+84))
			if t != h {
				if h != 0 {
					bp = *(*int32)(unsafe.Add(a, uint32(h)))
					bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
					m.StepsLeft = b - 1
					m.T0[bq].(func(*base.Module, int32))(m, h)
					a = m.M
					b = m.StepsLeft
					br = *(*int32)(unsafe.Add(a, uint32(e)+80))
					ae = br
				} else {
					ae = t
				}
				*(*int32)(unsafe.Add(a, uint32(e)+84)) = 0
				i = ae
			} else {
				i = t
			}
			if i != 0 {
				bs = *(*int32)(unsafe.Add(a, uint32(i)))
				bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
				m.StepsLeft = b - 1
				m.T0[bt].(func(*base.Module, int32))(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
			u = *(*int32)(unsafe.Add(a, uint32(e)+92))
			if u != 0 {
				bu = *(*int32)(unsafe.Add(a, uint32(u)))
				bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
				m.StepsLeft = b - 1
				m.T0[bv].(func(*base.Module, int32))(m, u)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
			af = 0
			*(*int32)(unsafe.Add(a, uint32(e)+92)) = af
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
			if bw&4 == af {
			} else {
				bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
				ag = bx - 4
				by = *(*int32)(unsafe.Add(a, uint32(ag)))
				ah = by - 1
				*(*int32)(unsafe.Add(a, uint32(ag))) = ah
				if ah != 0 {
				} else {
					bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
					ai = bz - 4
					if ai == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, ai)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aj
		m.StepsLeft = b - 1
		Fn10176(m, l0, g+12)
		a = m.M
		b = m.StepsLeft
		f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if f == aj {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(f)+80))
			j = *(*int32)(unsafe.Add(a, uint32(f)+84))
			if v != j {
				if j != 0 {
					bA = *(*int32)(unsafe.Add(a, uint32(j)))
					bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
					m.StepsLeft = b - 1
					m.T0[bB].(func(*base.Module, int32))(m, j)
					a = m.M
					b = m.StepsLeft
					bC = *(*int32)(unsafe.Add(a, uint32(f)+80))
					ak = bC
				} else {
					ak = v
				}
				*(*int32)(unsafe.Add(a, uint32(f)+84)) = 0
				k = ak
			} else {
				k = v
			}
			if k != 0 {
				bD = *(*int32)(unsafe.Add(a, uint32(k)))
				bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
				m.StepsLeft = b - 1
				m.T0[bE].(func(*base.Module, int32))(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+80)) = 0
			w = *(*int32)(unsafe.Add(a, uint32(f)+92))
			if w != 0 {
				bF = *(*int32)(unsafe.Add(a, uint32(w)))
				bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
				m.StepsLeft = b - 1
				m.T0[bG].(func(*base.Module, int32))(m, w)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25837860
			al = 0
			*(*int32)(unsafe.Add(a, uint32(f)+92)) = al
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
			if bH&4 == al {
			} else {
				bI = *(*int32)(unsafe.Add(a, uint32(f)+32))
				am = bI - 4
				bJ = *(*int32)(unsafe.Add(a, uint32(am)))
				an = bJ - 1
				*(*int32)(unsafe.Add(a, uint32(am))) = an
				if an != 0 {
				} else {
					bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
					ao = bK - 4
					if ao == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, ao)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			if f == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			}
		}
		ap = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ap
		m.StepsLeft = b - 1
		Fn10177(m, l0, g+12)
		a = m.M
		b = m.StepsLeft
		bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if bL == ap {
		} else {
			bM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
			if bM <= 0 {
			} else {
				aq = 0
				x = ac
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					c = *(*int32)(unsafe.Add(a, uint32(bN+x)))
					ar = 0
					as = m.G0
					d = as + -64
					m.G0 = d
					bO = *(*int32)(unsafe.Add(a, uint32(c)+72))
					if bO != 0 {
						y = ar
						at = ar
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							bP = *(*int32)(unsafe.Add(a, uint32(c)+68))
							au = *(*int32)(unsafe.Add(a, uint32(bP+y)))
							av = *(*int32)(unsafe.Add(a, uint32(au)+80))
							if av == 0 {
							} else {
								z = *(*int32)(unsafe.Add(a, uint32(av)+12))
								if z == 0 {
								} else {
									bQ = *(*int32)(unsafe.Add(a, uint32(z)))
									bR = *(*int32)(unsafe.Add(a, uint32(bQ)+164))
									m.StepsLeft = b - 1
									m.T0[bR].(func(*base.Module, int32, int32))(m, z, l1)
									a = m.M
									b = m.StepsLeft
								}
							}
							aw = *(*int32)(unsafe.Add(a, uint32(au)+84))
							if aw == 0 {
							} else {
								A = *(*int32)(unsafe.Add(a, uint32(aw)+12))
								if A == 0 {
								} else {
									bS = *(*int32)(unsafe.Add(a, uint32(A)))
									bT = *(*int32)(unsafe.Add(a, uint32(bS)+164))
									m.StepsLeft = b - 1
									m.T0[bT].(func(*base.Module, int32, int32))(m, A, l1)
									a = m.M
									b = m.StepsLeft
								}
							}
							ax = at + 1
							bU = *(*int32)(unsafe.Add(a, uint32(c)+72))
							if uint32(ax) < uint32(bU) {
								y = y + 4
								at = ax
								continue
							}
							break
							break
						}
					} else {
					}
					B = as + -58
					bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
					C = 0
					ay = *(*int32)(unsafe.Add(a, uint32(c)+112))
					if base.B2i32(bV == C)|base.B2i32(ay == C) == C {
						az = 0
						D = az
						aA = az
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							aB = *(*int32)(unsafe.Add(a, uint32(c)+108))
							if aB != 0 {
								bW = *(*int32)(unsafe.Add(a, uint32(aB+D)))
								l = bW
							} else {
								l = 0
							}
							bX = *(*int32)(unsafe.Add(a, uint32(c)+84))
							c1 = *(*int64)(unsafe.Add(a, uint32(bX)))
							c2 = *(*int64)(unsafe.Add(a, uint32(l)))
							if c1 != c2 {
							} else {
								bY = *(*int32)(unsafe.Add(a, uint32(c)+104))
								bZ = *(*int32)(unsafe.Add(a, uint32(bY)+168))
								b0 = 2
								*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b0)
								*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
								aC = 0
								m.StepsLeft = b - 1
								b1 = Fn8750(m, d, bZ+4, aC)
								a = m.M
								b = m.StepsLeft
								b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
								n = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
								if n < aC {
									aD = b2
								} else {
									aD = n >> 5
								}
								if aD != 0 {
									b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
									if n&2 != 0 {
										aE = B
									} else {
										aE = b3
									}
									b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
									aF = b4
								} else {
									aF = 65535
								}
								*(*int32)(unsafe.Add(a, uint32(b1))) = 25837860
								b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+14)))
								if n&4 == 0 {
								} else {
									b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
									aG = b6 - 4
									b7 = *(*int32)(unsafe.Add(a, uint32(aG)))
									aH = b7 - 1
									*(*int32)(unsafe.Add(a, uint32(aG))) = aH
									if aH != 0 {
									} else {
										b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
										aI = b8 - 4
										if aI == 25542640 {
										} else {
											m.StepsLeft = b - 1
											Fn1062(m, aI)
											a = m.M
											b = m.StepsLeft
										}
									}
								}
								if b5 != aF {
								} else {
									*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
								}
							}
							aJ = aA + 1
							aK = *(*int32)(unsafe.Add(a, uint32(c)+112))
							if uint32(aJ) < uint32(aK) {
								D = D + 4
								aA = aJ
								continue
							}
							break
							break
						}
						E = aK
					} else {
						E = ay
					}
					b9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
					F = 0
					if base.B2i32(b9 == F)|base.B2i32(E == F) == F {
						aL = 0
						G = aL
						aM = aL
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							aN = *(*int32)(unsafe.Add(a, uint32(c)+108))
							if aN != 0 {
								ca = *(*int32)(unsafe.Add(a, uint32(aN+G)))
								o = ca
							} else {
								o = 0
							}
							cb = *(*int32)(unsafe.Add(a, uint32(c)+88))
							c3 = *(*int64)(unsafe.Add(a, uint32(cb)))
							c4 = *(*int64)(unsafe.Add(a, uint32(o)))
							if c3 != c4 {
							} else {
								cc = *(*int32)(unsafe.Add(a, uint32(c)+104))
								cd = *(*int32)(unsafe.Add(a, uint32(cc)+168))
								ce = 2
								*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ce)
								*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
								aO = 0
								m.StepsLeft = b - 1
								cf = Fn8750(m, d, cd+4, aO)
								a = m.M
								b = m.StepsLeft
								cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
								p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
								if p < aO {
									aP = cg
								} else {
									aP = p >> 5
								}
								if aP != 0 {
									ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
									if p&2 != 0 {
										aQ = B
									} else {
										aQ = ch
									}
									ci = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
									aR = ci
								} else {
									aR = 65535
								}
								*(*int32)(unsafe.Add(a, uint32(cf))) = 25837860
								cj = int32(*(*uint16)(unsafe.Add(a, uint32(o)+14)))
								if p&4 == 0 {
								} else {
									ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
									aS = ck - 4
									cl = *(*int32)(unsafe.Add(a, uint32(aS)))
									aT = cl - 1
									*(*int32)(unsafe.Add(a, uint32(aS))) = aT
									if aT != 0 {
									} else {
										cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
										aU = cm - 4
										if aU == 25542640 {
										} else {
											m.StepsLeft = b - 1
											Fn1062(m, aU)
											a = m.M
											b = m.StepsLeft
										}
									}
								}
								if cj != aR {
								} else {
									*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
								}
							}
							aV = aM + 1
							aW = *(*int32)(unsafe.Add(a, uint32(c)+112))
							if uint32(aV) < uint32(aW) {
								G = G + 4
								aM = aV
								continue
							}
							break
							break
						}
						aX = aW
					} else {
						aX = E
					}
					cn = *(*int32)(unsafe.Add(a, uint32(c)+92))
					H = 0
					if base.B2i32(cn == H)|base.B2i32(aX == H) == H {
						aY = 0
						I = aY
						aZ = aY
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							a0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
							if a0 != 0 {
								co = *(*int32)(unsafe.Add(a, uint32(a0+I)))
								q = co
							} else {
								q = 0
							}
							cp = *(*int32)(unsafe.Add(a, uint32(c)+92))
							c5 = *(*int64)(unsafe.Add(a, uint32(cp)))
							c6 = *(*int64)(unsafe.Add(a, uint32(q)))
							if c5 != c6 {
							} else {
								cq = *(*int32)(unsafe.Add(a, uint32(c)+104))
								cr = *(*int32)(unsafe.Add(a, uint32(cq)+168))
								cs = 2
								*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cs)
								*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
								a1 = 0
								m.StepsLeft = b - 1
								ct = Fn8750(m, d, cr+4, a1)
								a = m.M
								b = m.StepsLeft
								cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
								r = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
								if r < a1 {
									a2 = cu
								} else {
									a2 = r >> 5
								}
								if a2 != 0 {
									cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
									if r&2 != 0 {
										a3 = B
									} else {
										a3 = cv
									}
									cw = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
									a4 = cw
								} else {
									a4 = 65535
								}
								*(*int32)(unsafe.Add(a, uint32(ct))) = 25837860
								cx = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
								if r&4 == 0 {
								} else {
									cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
									a5 = cy - 4
									cz = *(*int32)(unsafe.Add(a, uint32(a5)))
									a6 = cz - 1
									*(*int32)(unsafe.Add(a, uint32(a5))) = a6
									if a6 != 0 {
									} else {
										cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
										a7 = cA - 4
										if a7 == 25542640 {
										} else {
											m.StepsLeft = b - 1
											Fn1062(m, a7)
											a = m.M
											b = m.StepsLeft
										}
									}
								}
								if cx != a4 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
								}
							}
							a8 = aZ + 1
							cB = *(*int32)(unsafe.Add(a, uint32(c)+112))
							if uint32(a8) < uint32(cB) {
								I = I + 4
								aZ = a8
								continue
							}
							break
							break
						}
					} else {
					}
					J = *(*int32)(unsafe.Add(a, uint32(c)+80))
					if J == 0 {
					} else {
						a9 = *(*int32)(unsafe.Add(a, uint32(J)+80))
						if a9 == 0 {
						} else {
							K = *(*int32)(unsafe.Add(a, uint32(a9)+12))
							if K == 0 {
							} else {
								cC = *(*int32)(unsafe.Add(a, uint32(K)))
								cD = *(*int32)(unsafe.Add(a, uint32(cC)+164))
								m.StepsLeft = b - 1
								m.T0[cD].(func(*base.Module, int32, int32))(m, K, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						ba = *(*int32)(unsafe.Add(a, uint32(J)+84))
						if ba == 0 {
						} else {
							L = *(*int32)(unsafe.Add(a, uint32(ba)+12))
							if L == 0 {
							} else {
								cE = *(*int32)(unsafe.Add(a, uint32(L)))
								cF = *(*int32)(unsafe.Add(a, uint32(cE)+164))
								m.StepsLeft = b - 1
								m.T0[cF].(func(*base.Module, int32, int32))(m, L, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					N = *(*int32)(unsafe.Add(a, uint32(c)+84))
					if N == 0 {
					} else {
						bb = *(*int32)(unsafe.Add(a, uint32(N)+80))
						if bb == 0 {
						} else {
							O = *(*int32)(unsafe.Add(a, uint32(bb)+12))
							if O == 0 {
							} else {
								cG = *(*int32)(unsafe.Add(a, uint32(O)))
								cH = *(*int32)(unsafe.Add(a, uint32(cG)+164))
								m.StepsLeft = b - 1
								m.T0[cH].(func(*base.Module, int32, int32))(m, O, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						bc = *(*int32)(unsafe.Add(a, uint32(N)+84))
						if bc == 0 {
						} else {
							P = *(*int32)(unsafe.Add(a, uint32(bc)+12))
							if P == 0 {
							} else {
								cI = *(*int32)(unsafe.Add(a, uint32(P)))
								cJ = *(*int32)(unsafe.Add(a, uint32(cI)+164))
								m.StepsLeft = b - 1
								m.T0[cJ].(func(*base.Module, int32, int32))(m, P, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
					if Q == 0 {
					} else {
						bd = *(*int32)(unsafe.Add(a, uint32(Q)+80))
						if bd == 0 {
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(bd)+12))
							if R == 0 {
							} else {
								cK = *(*int32)(unsafe.Add(a, uint32(R)))
								cL = *(*int32)(unsafe.Add(a, uint32(cK)+164))
								m.StepsLeft = b - 1
								m.T0[cL].(func(*base.Module, int32, int32))(m, R, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						be = *(*int32)(unsafe.Add(a, uint32(Q)+84))
						if be == 0 {
						} else {
							S = *(*int32)(unsafe.Add(a, uint32(be)+12))
							if S == 0 {
							} else {
								cM = *(*int32)(unsafe.Add(a, uint32(S)))
								cN = *(*int32)(unsafe.Add(a, uint32(cM)+164))
								m.StepsLeft = b - 1
								m.T0[cN].(func(*base.Module, int32, int32))(m, S, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					T = *(*int32)(unsafe.Add(a, uint32(c)+92))
					if T == 0 {
					} else {
						bf = *(*int32)(unsafe.Add(a, uint32(T)+80))
						if bf == 0 {
						} else {
							U = *(*int32)(unsafe.Add(a, uint32(bf)+12))
							if U == 0 {
							} else {
								cO = *(*int32)(unsafe.Add(a, uint32(U)))
								cP = *(*int32)(unsafe.Add(a, uint32(cO)+164))
								m.StepsLeft = b - 1
								m.T0[cP].(func(*base.Module, int32, int32))(m, U, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						bg = *(*int32)(unsafe.Add(a, uint32(T)+84))
						if bg == 0 {
						} else {
							V = *(*int32)(unsafe.Add(a, uint32(bg)+12))
							if V == 0 {
							} else {
								cQ = *(*int32)(unsafe.Add(a, uint32(V)))
								cR = *(*int32)(unsafe.Add(a, uint32(cQ)+164))
								m.StepsLeft = b - 1
								m.T0[cR].(func(*base.Module, int32, int32))(m, V, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					W = *(*int32)(unsafe.Add(a, uint32(c)+96))
					if W == 0 {
					} else {
						bh = *(*int32)(unsafe.Add(a, uint32(W)+80))
						if bh == 0 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(bh)+12))
							if X == 0 {
							} else {
								cS = *(*int32)(unsafe.Add(a, uint32(X)))
								cT = *(*int32)(unsafe.Add(a, uint32(cS)+164))
								m.StepsLeft = b - 1
								m.T0[cT].(func(*base.Module, int32, int32))(m, X, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						bi = *(*int32)(unsafe.Add(a, uint32(W)+84))
						if bi == 0 {
						} else {
							Y = *(*int32)(unsafe.Add(a, uint32(bi)+12))
							if Y == 0 {
							} else {
								cU = *(*int32)(unsafe.Add(a, uint32(Y)))
								cV = *(*int32)(unsafe.Add(a, uint32(cU)+164))
								m.StepsLeft = b - 1
								m.T0[cV].(func(*base.Module, int32, int32))(m, Y, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					Z = *(*int32)(unsafe.Add(a, uint32(c)+100))
					if Z == 0 {
					} else {
						bj = *(*int32)(unsafe.Add(a, uint32(Z)+80))
						if bj == 0 {
						} else {
							aa = *(*int32)(unsafe.Add(a, uint32(bj)+12))
							if aa == 0 {
							} else {
								cW = *(*int32)(unsafe.Add(a, uint32(aa)))
								cX = *(*int32)(unsafe.Add(a, uint32(cW)+164))
								m.StepsLeft = b - 1
								m.T0[cX].(func(*base.Module, int32, int32))(m, aa, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
						bk = *(*int32)(unsafe.Add(a, uint32(Z)+84))
						if bk == 0 {
						} else {
							ab = *(*int32)(unsafe.Add(a, uint32(bk)+12))
							if ab == 0 {
							} else {
								cY = *(*int32)(unsafe.Add(a, uint32(ab)))
								cZ = *(*int32)(unsafe.Add(a, uint32(cY)+164))
								m.StepsLeft = b - 1
								m.T0[cZ].(func(*base.Module, int32, int32))(m, ab, l1)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					m.G0 = d - -64
					bl = aq + 1
					c0 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
					if bl < c0 {
						aq = bl
						x = x + 4
						continue
					}
					break
					break
				}
			}
		}
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bB, c, U, V, bC, bD, bE, W, bF, X, bG, Y, bH, Z, bI int32
	var f, bJ, bK, E, bL, aa, ab, n, o, bM, bN, ac, bO, ad, bP, ae int32
	var g, bQ, bR, af, bS, ag, bT, ah, bU, F, ai, bV, aj, p, ak, bW int32
	var bX, al, bY, G, H, am, bZ, an, ao, b0, b1, ap, aq, ar, b2, b3 int32
	var b4, as, b5, at, b6, au, b7, b8, b9, av, ca, aw, cb, ax, ay, az int32
	var cc, cd, ce, aA, cf, aB, cg, aC, ch, aD, aE, ci, cj, ck, aF, cl int32
	var aG, cm, aH, cn, aI, co, cp, cq, aJ, cr, k, cs, e, I, J, ct int32
	var aK, K, q, cu, aL, aM, aN, r, s, t, cv, aO, u, cw, aP, aQ int32
	var aR, cx, cy, v, aS, aT, aU, w, x, j, cz, cA, cB, y, aV, aW int32
	var cC, cD, aX, aY, aZ, cE, a0, cF, h, cG, cH, L, cI, a1, a2, z int32
	var A, cJ, cK, a3, cL, a4, cM, a5, i, a6, N, a7, cN, a8, B, a9 int32
	var cO, cP, cQ, cR, cS, ba, cT, bb, cU, bc, cV, bd, be, cW, bf, cX int32
	var bg, cY, cZ, c0, c1, c2, bh, c3, bi, c4, bj, c5, bk, bl, c6, bm int32
	var c7, c8, bn, bo, bp, c9, da, db, bq, dc, br, dd, bs, bt, de, df int32
	var dg, O, dh, di, dj, dk, dl, d, dm, dn, C, P, Q, bu, bv, bw int32
	var bx, R, by, bz, S, T, D, do, bA int32
	_, _, _, _, _, _, _, _, _, _, _, _ = b2, cq, cz, cA, cE, cQ, cW, c0, c6, c9, dm, dn
	l = 0
	bB = m.G0
	c = bB - 400
	m.G0 = c
	if l5 != 0 {
		goto v
	}
w:
	switch l1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
	case 17:
		goto C
	case 18:
		goto D
	case 19:
		goto E
	}
b:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(dg) {
		goto c
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = O
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l2, l3, O, c+80, c+16, c+144)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if O < dj {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d = dk + dl
	switch l1 {
	case 0, 1, 3, 5:
		goto F
	case 2, 4, 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto K
	case 11:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	case 16:
		goto Q
	default:
	}
a:
	if l5 == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if do != 0 {
		goto R
	}
	bA = 1
S:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bA
c:
	m.G0 = c + 400
	m.StepsLeft = b
	return l4
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto w
n:
	de = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.StepsLeft = b - 1
	Fn10650(m, df, l2, 2, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 144
	cF = m.G0
	h = cF - 80
	m.G0 = h
	m.StepsLeft = b - 1
	cG = Fn899(m, l2, 25906504, 25891924, a0)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		goto T
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = L
	cI = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cI)
	a1 = 25837860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a1
	a2 = 4
	m.StepsLeft = b - 1
	z = Fn8750(m, h+12, l2+a2, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn10816(m, z, h+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cJ&a2 == L {
		i = A
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	a3 = cK - 4
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		i = A
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	a5 = cM - 4
	if a5 == 25542640 {
		i = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	i = A
d:
	m.G0 = h + 80
	if i == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	N = l
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = N + 2
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i+N))))
	if cN != 0 {
		N = a7
		goto U
	}
	a8 = 1
	B = (a7 - 2) >> (uint(a8) % 32)
	if B <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	a9 = 65512
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B + a8
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	m.StepsLeft = b - 1
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, a6, c+16, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cR&4 == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = cS - 4
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cT - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bc = cU - 4
	if bc == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	cV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if base.I32_extend16_s(bd) < 0 {
		goto X
	}
	be = int32(uint32(bd&65504) >> 5)
Y:
	if be <= 0 {
		goto o
	}
	m.StepsLeft = b - 1
	cW = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if da&4 == 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bq = db - 4
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dc - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bs = dd - 4
	if bs == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto c
D:
	aJ = 0
	m.StepsLeft = b - 1
	cr = Fn899(m, l2, 25906504, 25891924, aJ)
	a = m.M
	b = m.StepsLeft
	if cr == aJ {
		y = l
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if k == 0 {
		y = l
		goto q
	}
	cs = m.G0
	e = cs - 160
	m.G0 = e
	I = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + 2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(k+I))))
	if ct != 0 {
		I = J
		goto Z
	}
	aK = J - 2
	K = aK >> 1
	if K <= 0 {
		goto r
	}
	if aK&2 != 0 {
		goto aa
	}
	aM = k
	aN = e + 16
ab:
	if J == 4 {
		goto r
	}
	r = aM
	s = aN
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(t) <= 127 {
		goto ad
	}
ae:
	aO = 0
af:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aO)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(u) <= 127 {
		goto ag
	}
ah:
	aP = 0
ai:
	aQ = s + 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aP)
	if e+K+15 != aQ {
		r = r + 4
		s = s + 2
		goto ac
	}
r:
	aR = e + 16
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+K))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cy != 0 {
		goto aj
	}
ak:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	x = e + 12
	m.StepsLeft = b - 1
	j = Fn8848(m, w, w, 25910048, 2, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn8855(m, j, 25910060, j, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn8855(m, j, 25910068, j, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cB = Fn8857(m, j, e+16, w, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 160
	y = cB
q:
	if y != 0 {
		goto al
	}
	aV = 25906792
am:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if aW&1 != 0 {
		goto an
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aX = base.I32_extend16_s(aW)
	if aX < 0 {
		goto ao
	}
	aY = aX >> 5
ap:
	aZ = aY
aq:
	m.StepsLeft = b - 1
	cE = Fn8759(m, l4, 0, aZ, aV, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto c
C:
	m.StepsLeft = b - 1
	cq = Fn8750(m, l4, l2+4, 0)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	Fn10621(m, l0, l2, 16, 32, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	m.StepsLeft = b - 1
	Fn10621(m, l0, l2, 2, 4, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aD != 0 {
		aI = aD
		goto s
	}
	m.StepsLeft = b - 1
	aE = Fn10655(m, l0+76, c+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aE
	ci = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ci <= 0 {
		aI = aE
		goto s
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if cj&4 == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aF = ck - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cl - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aH = cm - 4
	if aH == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
g:
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ay != 0 {
		bt = ay
		goto n
	}
	m.StepsLeft = b - 1
	az = Fn10655(m, l0+76, c+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = az
	cc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cc <= 0 {
		bt = az
		goto n
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if cd&4 == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aA = ce - 4
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aC = cg - 4
	if aC == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
h:
	ch = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if U != 0 {
		Z = U
		goto t
	}
	m.StepsLeft = b - 1
	V = Fn10655(m, l0+76, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = V
	bC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bC <= 0 {
		Z = V
		goto t
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bD&4 == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	W = bE - 4
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bF - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	Y = bG - 4
	if Y == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
i:
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	goto b
t:
	bI = m.G0
	f = bI - 80
	m.G0 = f
	m.StepsLeft = b - 1
	bJ = Fn899(m, l2, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto ar
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = E
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bL)
	aa = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = 4
	m.StepsLeft = b - 1
	n = Fn8750(m, f+12, l2+ab, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn10816(m, n, f+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bM&ab == E {
		g = o
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ac = bN - 4
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bO - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		g = o
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ae = bP - 4
	if ae == 25542640 {
		g = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	g = o
e:
	m.G0 = f + 80
	if g == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	F = l
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = F + 2
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(F+g))))
	if bV != 0 {
		F = ai
		goto at
	}
	aj = 1
	p = (ai - 2) >> (uint(aj) % 32)
	if p <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = p
	ak = 65512
av:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = p + aj
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	al = c + 144
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if uint32(bY) <= 31 {
		goto aw
	}
	m.StepsLeft = b - 1
	G = Fn10648(m, bX, al)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto ax
	}
aw:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if b3&4 == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	as = b4 - 4
	b5 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	au = b6 - 4
	if au == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
j:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if b8&4 == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	av = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = ca - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ax = cb - 4
	if ax == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	goto b
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	g = bK
	goto e
as:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bQ&4 == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	af = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bS - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ah = bT - 4
	if ah == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
l:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bU)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	goto b
au:
	ak = p<<5 | 8
	goto av
u:
	m.StepsLeft = b - 1
	b2 = Fn8759(m, l4, 0, ar, G, 0, (am-2)>>(uint(an)%32))
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ap = base.I32_extend16_s(ao)
	if ap < 0 {
		goto aA
	}
	aq = ap >> 5
aB:
	ar = aq
	goto u
ax:
	H = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = H + 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(G+H))))
	if bZ != 0 {
		H = am
		goto aC
	}
	an = 1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if ao&an == 0 {
		goto az
	}
	b0 = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(b0)
	ar = 0
	goto u
aA:
	aq = b1
	goto aB
s:
	co = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.StepsLeft = b - 1
	Fn10650(m, cp, l2, 4, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(q) <= 127 {
		goto aD
	}
aE:
	aL = 0
aF:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aL)
	aM = k + 2
	aN = e + 16 | 1
	goto ab
aD:
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[212])))
	if int32(uint32(cu)>>(uint(q)%32))&1 != 0 {
		aL = q
		goto aF
	}
	goto aE
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[212])))
	if int32(uint32(cv)>>(uint(t)%32))&1 != 0 {
		aO = t
		goto af
	}
	goto ae
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[212])))
	if int32(uint32(cw)>>(uint(u)%32))&1 != 0 {
		aP = u
		goto ai
	}
	goto ah
aj:
	v = aR | 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		goto aH
	}
	aU = aS
aI:
	if aU != 0 {
		v = v + 1
		goto aG
	}
	goto ak
aH:
	aT = 58
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aT)
	aU = aT
	goto aI
al:
	aV = y
	goto am
an:
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(cC)
	aZ = 0
	goto aq
ao:
	aY = cD
	goto ap
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25906848
	cX = 360
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cX)
	bg = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 12
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+44))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, bf, c+16, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if c1&4 == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = c2 - 4
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bj = c4 - 4
	if bj == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25906848
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if bk < 0 {
		goto aJ
	}
	bl = bk >> 5
aK:
	if 0 < bl {
		goto aL
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if bm&1 != 0 {
		goto aM
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bn = base.I32_extend16_s(bm)
	if bn < 0 {
		goto aN
	}
	bo = int32(uint32(bn&65504) >> 5)
aO:
	bp = bo
aP:
	m.StepsLeft = b - 1
	c9 = Fn8759(m, l4, 0, bp, 25906880, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto p
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	i = cH
	goto d
V:
	a9 = B<<5 | 8
	goto W
X:
	be = cV
	goto Y
aJ:
	bl = c5
	goto aK
aL:
	m.StepsLeft = b - 1
	c6 = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	goto p
aM:
	c7 = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(c7)
	bp = 0
	goto aP
aN:
	bo = c8
	goto aO
Q:
	D = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, D, D, D, D, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	T = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, T, 1, T, T, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	S = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, 1, S, S, S, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	by = 1
	bz = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, by, by, bz, bz, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	R = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, R, R, R, 1, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	bw = 0
	bx = 1
	m.StepsLeft = b - 1
	Fn10623(m, d, bw, bx, bw, bx, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	bu = 1
	bv = 0
	m.StepsLeft = b - 1
	Fn10623(m, d, bu, bv, bv, bu, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	Q = 1
	m.StepsLeft = b - 1
	Fn10623(m, d, Q, Q, 0, Q, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	P = 1
	m.StepsLeft = b - 1
	Fn10623(m, d, P, 0, P, P, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	C = 1
	m.StepsLeft = b - 1
	Fn10623(m, d, C, C, C, C, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	m.StepsLeft = b - 1
	dn = Fn10622(m, l0, d, 1, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	m.StepsLeft = b - 1
	dm = Fn10622(m, l0, d, 0, l4, c+144)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	bA = 2
	goto S
}
func Fn10852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bC, I, bD, Y, bE, bF, bG, bH, Z, bI, bJ, J, bK, B, bL int32
	var bM, bN, bO, bP, aa, K, bQ, ab, L, bR, ac, ad, ae, C, af, ag int32
	var l, ah, bS, bT, bU, bV, D, n, ai, s, t, E, aj, bW, bX, bY int32
	var bZ, b0, b1, x, o, ak, al, b2, p, b3, am, an, b4, b5, ao, ap int32
	var b6, b7, aq, ar, b8, b9, as, at, ca, cb, au, av, cc, cd, aw, ax int32
	var ce, cf, ay, az, cg, ch, q, aA, y, ci, cj, r, u, v, aB, aC int32
	var F, N, ck, O, aD, z, cl, cm, cn, P, aE, co, cp, aF, cq, aG int32
	var cr, aH, cs, ct, Q, aI, aJ, cu, aK, cv, cw, cx, G, aL, aM, aN int32
	var cy, aO, A, aP, cz, cA, cB, cC, cD, aQ, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, aR, cM, aS, cN, R, cO, aT, aU, cP, cQ, cR, cS, cT, aV int32
	var aW, w, cU, aX, aY, cV, aZ, cW, a0, cX, cY, cZ, c0, a1, c1, c2 int32
	var S, T, c3, a2, c4, i, c, a3, a4, a5, c5, c6, a6, c7, c8, a7 int32
	var a8, c9, da, db, dc, a9, ba, bb, f, dd, de, df, dg, dh, di, bc int32
	var dj, dk, dl, bd, H, be, U, dm, bf, dn, j, d, bg, bh, bi, do int32
	var dp, bj, dq, dr, bk, bl, ds, dt, du, dv, bm, bn, bo, g, dw, dx int32
	var dy, dz, dA, dB, bp, dC, dD, dE, bq, dF, dG, dH, V, dI, br, dJ int32
	var k, e, bs, bt, bu, dK, dL, bv, dM, dN, bw, bx, dO, dP, dQ, dR int32
	var by, bz, bA, h, dS, dT, dU, dV, dW, dX, bB, dY, dZ, d0, W int32
	X = l0 + 148
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bC) <= 261 {
		goto l
	}
m:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bE+2))))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = bD & int32(int64(bF)^int64(bG<<(uint(bH)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Z
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(bK+Z<<(uint(J)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(bI+Y&bJ<<(uint(J)%32)))) = uint16(B)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*uint16)(unsafe.Add(a, uint32(bL+bM<<(uint(J)%32)))) = uint16(bN)
	if B == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bO-262) < uint32(bP-B) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(K) < uint32(bQ) {
		goto n
	}
	ab = int32(uint32(aa) >> 2)
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = L - bR + 262
	if uint32(ac) <= uint32(L) {
		goto p
	}
	ad = 0
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ae) < uint32(C) {
		goto r
	}
	af = C
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = ag + L
	ah = K + l
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = B
	n = K
	ai = ab
	s = bS
	t = bT
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + ag
	aj = E + n
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bW != s {
		r = n
		u = s
		v = t
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aj-1))))
	if bX != t {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b0 != b1 {
		r = n
		u = s
		v = t
		goto b
	}
	x = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = x + l
	ak = 3
	al = o + ak
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	p = x + E
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ak))))
	if b2 != b3 {
		q = al
		goto a
	}
	am = 4
	an = o + am
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+am))))
	if b4 != b5 {
		q = an
		goto a
	}
	ao = 5
	ap = o + ao
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ao))))
	if b6 != b7 {
		q = ap
		goto a
	}
	aq = 6
	ar = o + aq
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+aq))))
	if b8 != b9 {
		q = ar
		goto a
	}
	as = 7
	at = o + as
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+as))))
	if ca != cb {
		q = at
		goto a
	}
	au = 8
	av = o + au
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+au))))
	if cc != cd {
		q = av
		goto a
	}
	aw = 9
	ax = o + aw
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+aw))))
	if ce != cf {
		q = ax
		goto a
	}
	ay = x + 8
	az = 10
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+az))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+az))))
	if cg == ch {
		goto v
	}
w:
	q = ay + l + 2
a:
	aA = q - (l + 258)
	y = aA + 258
	if y <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	if af <= y {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aA+(l+257)))))
	r = y
	u = ci
	v = cj
b:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(bV+D&bU<<1))))
	if uint32(aB) <= uint32(ad) {
		F = r
		goto f
	}
	aC = ai - 1
	if aC != 0 {
		D = aB
		n = r
		ai = aC
		s = u
		t = v
		goto t
	}
	F = r
f:
	if uint32(F) < uint32(C) {
		goto y
	}
	N = C
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
	O = N
A:
	if 3 <= uint32(O) {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cS+cT))))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aW + w
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+cU))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aY + w
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cV))) = uint8(aX)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aZ + w
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	*(*uint8)(unsafe.Add(a, uint32(aZ+cW))) = uint8(aV)
	a0 = X + aV<<2
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cY = cX + w
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cZ - w
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a1 = c0 + w
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[215])))
	if c1 != c2 {
		goto c
	}
	S = a1
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= T {
		goto C
	}
	a2 = 0
D:
	m.StepsLeft = b - 1
	Fn10863(m, l0, a2, S-T, 0)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c4
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	if a3 == 16 {
		goto E
	}
	if a3 < 8 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c9))) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = uint16(db)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	a9 = dc - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(ba) < uint32(bb) {
		goto H
	}
	f = bb
I:
	if f == 0 {
		goto h
	}
	if f != 0 {
		goto J
	}
K:
	df = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = df + f
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dg + f
	dh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dh + f
	di = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = di - f
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bc - f
	if bc != f {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
h:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if dl != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bd = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bd) <= uint32(H) {
		goto M
	}
	be = H
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[219]))) = be
	if l1 == 4 {
		goto O
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	if dH == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= V {
		goto P
	}
	br = 0
Q:
	m.StepsLeft = b - 1
	Fn10863(m, l0, br, H-V, 0)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dJ
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	if bs == 16 {
		goto R
	}
	if bs < 8 {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + 1
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dO))) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	by = dR - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bz) < uint32(bA) {
		goto U
	}
	h = bA
V:
	if h == 0 {
		goto j
	}
	if h != 0 {
		goto W
	}
X:
	dU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dU + h
	dV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dV + h
	dW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dW + h
	dX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dX - h
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB - h
	if bB != h {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dY
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	if d0 != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	O = ck
	goto A
l:
	m.StepsLeft = b - 1
	Fn10849(m, l0)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1|base.B2i32(262 <= uint32(I)) == 0 {
		goto Y
	}
	if I == 0 {
		goto L
	}
	if uint32(I) < 3 {
		goto d
	}
	goto m
Y:
	m.StepsLeft = b
	return 0
n:
	ab = aa
	goto o
p:
	ad = ac
	goto q
r:
	af = ae
	goto s
v:
	if uint32(x+2) < 250 {
		x = ay
		goto u
	}
	goto w
x:
	F = y
	goto f
y:
	N = F
	goto z
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aD + z
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = cm - cn
	*(*uint8)(unsafe.Add(a, uint32(aD+cl))) = uint8(P)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aE + z
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	cp = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE+co))) = uint8(cp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213]))) = aF + z
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[214])))
	aG = O - 3
	*(*uint8)(unsafe.Add(a, uint32(aF+cq))) = uint8(aG)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aG&255)+uint32(_consts[220]))))
	aH = X + cr<<2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+1028)))
	ct = cs + z
	*(*uint16)(unsafe.Add(a, uint32(aH)+1028)) = uint16(ct)
	Q = (P - z) & 65535
	aI = 256
	if uint32(Q) < uint32(aI) {
		goto Z
	}
	aJ = int32(uint32(Q)>>7) + aI
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[221]))))
	aK = l0 + 2440 + cu<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	cw = cv + 1
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aL = cx - G
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[215])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[213])))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if base.B2i32(uint32(aL) < 3)|base.B2i32(uint32(cy) < uint32(G)) == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = cN + G
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = cO + R
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aU
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aT+1))))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cP & int32(int64(cQ)^int64(aU<<(uint(cR)%32)))
	if aM != aN {
		goto c
	}
	S = R
	goto g
Z:
	aJ = Q
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = G - 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = 1
	aP = aO + A
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aP
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+cA+3))))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = cz & int32(int64(cB)^int64(cC<<(uint(cD)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aQ
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG+aQ<<(uint(A)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cE+cF&aP<<(uint(A)%32)))) = uint16(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*uint16)(unsafe.Add(a, uint32(cI+cJ<<(uint(A)%32)))) = uint16(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aR = cL - A
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aR
	if aR != 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aS = cM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aS
	if aM != aN {
		goto c
	}
	S = aS
	goto g
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = c3 + T
	goto D
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4 + a5
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(a4+c5))) = uint8(c6)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a5
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+c7))) = uint8(c8)
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = uint16(a7)
	a9 = a7
	goto G
H:
	f = ba
	goto I
J:
	dd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dd, de, f)
	goto K
M:
	be = bd
	goto N
e:
	m.StepsLeft = b
	return W
O:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= U {
		goto ad
	}
	bf = 0
ae:
	m.StepsLeft = b - 1
	Fn10863(m, l0, bf, H-U, 1)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dn
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	if bg == 16 {
		goto af
	}
	if bg < 8 {
		goto ag
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl + 1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+ds))) = uint8(dt)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[218]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[217]))) = uint16(du)
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	bm = dv - 8
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216]))) = bm
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bn) < uint32(bo) {
		goto ai
	}
	g = bo
aj:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto ak
	}
al:
	dy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dy + g
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dz + g
	dA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dA + g
	dB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dB - g
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bp - g
	if bp != g {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dC
k:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	if dE == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return 3
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bf = dm + U
	goto ae
af:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh + bi
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(bh+do))) = uint8(dp)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj + bi
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[218]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+dq))) = uint8(dr)
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[217]))) = uint16(bk)
	bm = bk
	goto ah
ai:
	g = bn
	goto aj
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, dw, dx, g)
	goto al
am:
	bq = 2
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dF != 0 {
		W = bq
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dG != 0 {
		W = bq
		goto e
	}
	goto an
i:
	W = 1
	goto e
P:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = dI + V
	goto Q
R:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bt + bu
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))))
	*(*uint8)(unsafe.Add(a, uint32(bt+dK))) = uint8(dL)
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bv + bu
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))))
	*(*uint8)(unsafe.Add(a, uint32(bv+dM))) = uint8(dN)
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))) = uint16(bw)
	by = bw
	goto T
U:
	h = bz
	goto V
W:
	dS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dS, dT, h)
	goto X
}
func Fn10859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var Q, r, b, aw, s, ax, B, b6, o, ay, b7, b8, b9, az, ca, cb int32
	var aA, cc, aB, cd, ce, cf, aC, cg, ch, R, aD, S, aE, ci, T, aF int32
	var cj, ck, aG, U, aH, cl, cm, i, j, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, aI, V, aJ, aK, aL, aM, f, e, h, W, X int32
	var Y, cz, aN, C, cA, aO, v, w, aP, aQ, Z, l, g, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, cB, bx, D, E, by, aa, bz, bA, cC int32
	var bB, F, bC, bD, cD, cE, ab, ac, bE, ad, bF, bG, cF, k, t, G int32
	var H, I, J, bH, bI, cG, ae, bJ, bK, bL, bM, x, af, K, bN, ag int32
	var p, y, L, bO, N, bP, cH, cI, ah, ai, aj, ak, al, z, bQ, bR int32
	var bS, u, am, bT, cJ, bU, q, O, bV, cK, cL, n, an, A, bW, bX int32
	var ao, bY, ap, cM, bZ, b0, b1, aq, b2, ar, as, at, au, cN, cO, b3 int32
	var b4, cP, av, cQ, cR, cS, b5, d int32
	var P int64
	Q = 0
	r = m.G0
	b = r + -64
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	if l2 != 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = cm
i:
	j = 0
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cn != 0 {
		goto j
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if co != 0 {
		goto k
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if cp != 0 {
		goto l
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cq != 0 {
		goto m
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cr != 0 {
		goto n
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cs != 0 {
		goto o
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if ct != 0 {
		goto p
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cu != 0 {
		goto q
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cv != 0 {
		goto r
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cw != 0 {
		goto s
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cx != 0 {
		goto t
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cy != 0 {
		goto u
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if aI != 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + aK
	aL = 320
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + aK
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	b5 = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b5
	d = 0
a:
	m.StepsLeft = c
	return d
e:
	g = -1
	if 2 < uint32(v&65535) {
		d = g
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aS = (4-v<<1)&65534 - aR
	if aS < 0 {
		d = g
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aU = aS<<1 - aT
	if aU < 0 {
		d = g
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aW = aU<<1 - aV
	if aW < 0 {
		d = g
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aY = aW<<1 - aX
	if aY < 0 {
		d = g
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	a0 = aY<<1 - aZ
	if a0 < 0 {
		d = g
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	a2 = a0<<1 - a1
	if a2 < 0 {
		d = g
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a4 = a2<<1 - a3
	if a4 < 0 {
		d = g
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a6 = a4<<1 - a5
	if a6 < 0 {
		d = g
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a8 = a6<<1 - a7
	if a8 < 0 {
		d = g
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	ba = a8<<1 - a9
	if ba < 0 {
		d = g
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	bc = ba<<1 - bb
	if bc < 0 {
		d = g
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	be = bc<<1 - bd
	if be < 0 {
		d = g
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bg = be<<1 - bf
	if bg < 0 {
		d = g
		goto a
	}
	bh = 1
	bi = bg << (uint(bh) % 32)
	bj = 0
	if base.B2i32(uint32(bi) < uint32(Z))|base.B2i32((aQ^bh)&base.B2i32(l0 != bj) == bj)&base.B2i32(Z != bi) != 0 {
		d = g
		goto a
	}
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	bl = v + aR
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bl)
	bm = bl + aT
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	bn = bm + aV
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bn)
	bo = bn + aX
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bo)
	bp = bo + aZ
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bp)
	bq = bp + a1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	br = bq + a3
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(br)
	bs = br + a5
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bs)
	bt = bs + a7
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bt)
	bu = bt + a9
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	bv = bu + bb
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bv)
	bw = bv + bd
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bw)
	cB = bw + bf
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cB)
	if l2 == bk {
		goto c
	}
	bx = 0
	if l2 != 1 {
		goto x
	}
	ac = bx
y:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ac<<1))))
	if bE == 0 {
		goto c
	}
	ad = 1
	bF = b + bE<<(uint(ad)%32)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	cF = bG + ad
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(cF)
	*(*uint16)(unsafe.Add(a, uint32(l5+bG<<(uint(ad)%32)))) = uint16(ac)
c:
	k = 0
	switch l0 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		t = k
		G = k
		H = k
		I = k
		J = k
	}
d:
	bH = 1
	bI = bH << (uint(l) % 32)
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = 0
	bJ = -1
	bK = aP
	bL = l
	bM = ae
	x = ae
	af = bI
	K = cG
	bN = ae
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = int32(1) << (uint(bL) % 32)
	p = bK
	y = bM
	L = bN
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5+L<<(uint(bO)%32)))))
	if uint32(N+bO) < uint32(t) {
		ah = N
		ai = 0
		goto g
	}
	if uint32(N) < uint32(t) {
		goto D
	}
	bP = (N - t) << 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(G+bP))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bP+H))))
	ah = cH
	ai = cI
g:
	aj = 2
	ak = p - x
	al = int32(-1) << (uint(ak) % 32)
	z = K + (int32(uint32(y)>>(uint(x)%32))<<(uint(aj)%32) + int32(int64(ag)+int64(al))<<(uint(aj)%32))
	bQ = ag
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ai)
	*(*uint16)(unsafe.Add(a, uint32(z+2))) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(ak)
	bR = int32(int64(bQ) + int64(al))
	if bR != 0 {
		z = z + al<<(uint(aj)%32)
		bQ = bR
		goto E
	}
	bS = 1
	u = bS << (uint(p-bS) % 32)
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u&y != 0 {
		u = int32(uint32(u) >> 1)
		goto F
	}
	am = 1
	bT = r + -32 + p<<(uint(am)%32)
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	bU = cJ - am
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(bU)
	if u != 0 {
		goto G
	}
	q = 0
H:
	O = L + 1
	if bU&65535 == 0 {
		goto I
	}
	n = p
J:
	if uint32(n) <= uint32(l) {
		p = n
		y = q
		L = O
		goto f
	}
	an = q & (bI - bH)
	if an == bJ {
		p = n
		y = q
		L = O
		goto f
	}
	if x != 0 {
		goto K
	}
	A = l
L:
	bW = n - A
	bX = int32(1) << (uint(bW) % 32)
	if uint32(n) < uint32(w) {
		goto M
	}
	b2 = bX
	ar = bW
N:
	as = b2 + af
	if J&base.B2i32(852 < uint32(as))|I&base.B2i32(592 < uint32(as)) != 0 {
		d = 1
		goto a
	}
	at = 2
	au = an << (uint(at) % 32)
	cN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(au+cN))) = uint8(ar)
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cO+au)+1)) = uint8(l)
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	b4 = K + ag<<(uint(at)%32)
	cP = int32(uint32(b4-b3) >> (uint(at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(au+b3)+2)) = uint16(cP)
	bJ = an
	bK = n
	bL = ar
	bM = q
	x = A
	af = as
	K = b4
	bN = O
	goto C
b:
	if uint32(f) < uint32(e) {
		goto O
	}
	W = e
P:
	X = r + -32 | 2
	Y = 1
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if cz != 0 {
		C = Y
		goto R
	}
	aN = Y + 1
	if e != aN {
		X = X + 2
		Y = aN
		goto Q
	}
	C = e
R:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if uint32(C) < uint32(W) {
		goto S
	}
	aO = C
T:
	v = cA
	w = e
	aP = C
	aQ = 1
	Z = h
	l = aO
	goto e
h:
	aw = l2 & 3
	if 4 <= uint32(l2) {
		goto U
	}
	aD = Q
V:
	S = l1 + aD<<1
	aE = aw
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = 1
	aF = r + -32 + ci<<(uint(T)%32)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	ck = cj + T
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(ck)
	aG = aE - T
	if aG != 0 {
		S = S + 2
		aE = aG
		goto W
	}
X:
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aH != 0 {
		goto Y
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cl == 0 {
		i = U
		goto i
	}
	f = U
	e = 14
	h = 0
	goto b
U:
	s = l1
	ax = Q
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = r + -32
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	o = 1
	ay = B + b6<<(uint(o)%32)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	b8 = b7 + o
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	az = b9<<(uint(o)%32) + B
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	cb = ca + o
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(cb)
	aA = 4
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA))))
	aB = cc<<(uint(o)%32) + B
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	ce = cd + o
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aC = cf<<(uint(o)%32) + B
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	ch = cg + o
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(ch)
	R = ax + aA
	if l2&-4 != R {
		s = s + 8
		ax = R
		goto Z
	}
	if aw == 0 {
		goto X
	}
	aD = R
	goto V
Y:
	f = U
	e = 15
	h = aH
	goto b
j:
	f = i
	e = 13
	h = j
	goto b
k:
	f = i
	e = 12
	h = j
	goto b
l:
	f = i
	e = 11
	h = j
	goto b
m:
	f = i
	e = 10
	h = j
	goto b
n:
	f = i
	e = 9
	h = j
	goto b
o:
	f = i
	e = 8
	h = j
	goto b
p:
	f = i
	e = 7
	h = j
	goto b
q:
	f = i
	e = 6
	h = j
	goto b
r:
	f = i
	e = 5
	h = j
	goto b
s:
	f = i
	e = 4
	h = j
	goto b
t:
	f = i
	e = 3
	h = j
	goto b
u:
	f = i
	e = 2
	h = j
	goto b
v:
	V = 1
	v = aI
	w = V
	aP = V
	aQ = Q
	Z = j
	l = V
	goto e
O:
	W = f
	goto P
S:
	aO = W
	goto T
x:
	D = l1
	E = bx
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if by != 0 {
		goto ab
	}
ac:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if bB != 0 {
		goto ad
	}
ae:
	ab = E + 2
	if l2&-2 != ab {
		D = D + 4
		E = ab
		goto aa
	}
	if l2&1 == 0 {
		goto c
	}
	ac = ab
	goto y
ab:
	aa = 1
	bz = b + by<<(uint(aa)%32)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	cC = bA + aa
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(l5+bA<<(uint(aa)%32)))) = uint16(E)
	goto ac
ad:
	F = 1
	bC = b + bB<<(uint(F)%32)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	cD = bD + F
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(cD)
	cE = E + F
	*(*uint16)(unsafe.Add(a, uint32(l5+bD<<(uint(F)%32)))) = uint16(cE)
	goto ae
B:
	if 9 < uint32(l) {
		d = 1
		goto a
	}
	t = k
	G = 25918640
	H = 25918704
	I = 1
	J = k
	goto d
A:
	if 9 < uint32(l) {
		d = 1
		goto a
	}
	t = 257
	G = 25918512
	H = 25918576
	I = k
	J = 1
	goto d
z:
	t = 20
	G = k
	H = k
	I = k
	J = k
	goto d
af:
	if q != 0 {
		goto ag
	}
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cS + af<<2
	b5 = l
	goto w
D:
	ah = 0
	ai = 96
	goto g
G:
	q = (u-am)&y + u
	goto H
I:
	if w == p {
		goto af
	}
	bV = 1
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l5+O<<(uint(bV)%32)))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cK<<(uint(bV)%32)))))
	n = cL
	goto J
K:
	A = x
	goto L
M:
	ao = n
	bY = bX
	ap = r + -32 + n<<1
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bZ = bY - cM
	if 0 < bZ {
		goto aj
	}
	aq = ao - A
ak:
	b2 = int32(1) << (uint(aq) % 32)
	ar = aq
	goto N
aj:
	b0 = 1
	b1 = ao + b0
	if uint32(b1) < uint32(w) {
		ao = b1
		bY = bZ << (uint(b0) % 32)
		ap = ap + 2
		goto ai
	}
	aq = w - A
	goto ak
ag:
	av = K + q<<2
	cQ = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(cQ)
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(ak)
	cR = 64
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cR)
	goto ah
}
