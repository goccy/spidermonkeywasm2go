//go:build !arm64 && !amd64

package p124

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p123"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, B, i, C, Z, n, aa, f, D, g, v, E, w, j, d, k int32
	var F, G, H, o, p, x, I, l, J, q, ab, ac, r, ad, K, ae int32
	var s, t, h, c, af, e, u, y, ag, L, ah, N, ai, z, O, aj int32
	var ak, al, P, am, Q, an, A, R, ao, ap, aq, ar, S, as, T, U int32
	var V, at, au int32
	var W, X, av int64
	Y = m.G0
	B = 16
	i = Y - B
	m.G0 = i
	C = i + 8
	Z = m.G0
	n = Z - B
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	aa = m.G0
	f = aa - 32
	m.G0 = f
	D = f + 24
	g = *(*int32)(unsafe.Add(a, uint32(n+12)))
	v = g + 4
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	j = v
	k = E
	w = j
	d = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(W) < uint64(X) {
		goto g
	}
	if W == X {
		o = d
		p = w
		goto b
	}
	G = d + 4
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 0 {
		j = G
		k = H
		w = j
		d = k
		goto c
	}
	o = d
	p = G
b:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	x = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I != 0 {
		goto h
	}
	l = f + 12
	J = 24
	m.StepsLeft = b - 1
	q = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	if q|0 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ab)
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = av
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(ad)))
	if K != 0 {
		goto j
	}
	s = r
k:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(base.B2i32(s == t))
	h = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == t {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if af != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == c {
		goto l
	}
	if u == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if al != 0 {
		goto e
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(e == t))
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(P)
	h = e
	goto d
f:
	o = v
	p = v
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		j = d
		k = F
		w = j
		d = k
		goto c
	}
	o = d
	p = d
	goto b
h:
	T = I
	U = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(C))) = T
	m.G0 = f + 32
	V = 16
	m.G0 = n + V
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(au)
	m.G0 = i + V
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn10870(m, J)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	T = ar
	U = 1
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	s = ae
	goto k
a:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aq + 1
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == h {
		goto p
	}
	A = e
	R = c
q:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(ap)
	m.StepsLeft = b - 1
	Fn172(m, A)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		goto r
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if ag == 0 {
		L = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(e == t))
		*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(L)
		h = e
		goto d
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != h {
		goto s
	}
	z = e
	O = c
t:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(aj)
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(ak)
	m.StepsLeft = b - 1
	Fn173(m, z)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	m.StepsLeft = b - 1
	Fn172(m, c)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(N)+8))
	z = ai
	O = N
	goto t
e:
	goto o
p:
	m.StepsLeft = b - 1
	Fn173(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = an
	R = Q
	goto q
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, e, h, p, q, i, j, r, k, f, s, t, l int32
	var d, u int64
	var g, v, n float64
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l1 != 0 {
		goto b
	}
	e = 8637704
c:
	d = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto d
	}
	h = 0
	m.StepsLeft = c - 1
	p = Fn1672(m, l0, e, b+24)
	a = m.M
	c = m.StepsLeft
	if p == h {
		l = h
		goto e
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+24))
	n = v
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	m.StepsLeft = c - 1
	i = Fn105(m, l0, base.I64_trunc_sat_f64_u(n), b+16)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	l = i
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	e = l2 + 16
	goto c
d:
	if uint64(d) < 18446743528248705024 {
		goto h
	}
	g = base.F64_convert_i32_s(base.I32_wrap_i64(d))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	n = g
	goto f
h:
	g = base.F64_reinterpret_i64(d)
	goto i
g:
	j = 0
	r = m.G0
	k = 16
	f = r - k
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	m.StepsLeft = c - 1
	Fn6549(m, l0, 8513323, 1, j)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + k
	goto a
	goto a
}
func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, e, g, h, p, q, r, i, j, k, l int32
	var n, o, s int64
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	e = l0 + 16
	g = 1
	h = f
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		n = *(*int64)(unsafe.Add(a, uint32(e)))
		if 18446743571198377984 <= uint64(n) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
			p = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(p)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
			m.StepsLeft = c - 1
			Fn3522(m, d+-40, d+-16, d+-52)
			a = m.M
			c = m.StepsLeft
			q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if q == 0 {
			} else {
				o = *(*int64)(unsafe.Add(a, uint32(b)+24))
				s = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if o == s {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e))) = o
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = r
		} else {
			i = h
		}
		j = 1
		k = i + j
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
		l = g - j
		if l != 0 {
			e = e + 8
			g = l
			h = k
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, v, R, d, w, f, g, h, x, y, z, i, A, B, C int32
	var D, E, S, T, F, e, j, G, H, I, J, U, k, l, K, L int32
	var N, V, n, W, X, o, p, Y, q, O, Z, aa, r, s, ab, t int32
	var P, ac, u int32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if v&33554432 == 0 {
		if v&67108864 != 0 {
			aa = *(*int32)(unsafe.Add(b, uint32(l0)))
			r = 9
			s = aa
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				ab = int32(*(*uint8)(unsafe.Add(b, uint32(s&15)+uint32(_consts[0]))))
				*(*uint8)(unsafe.Add(b, uint32(r+c+6))) = uint8(ab)
				t = r - 1
				P = int32(uint32(s) >> 4)
				if P != 0 {
					r = t
					s = P
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			ac = Fn255(m, l1, 25338920, 2, t+c+7, 9-t)
			b = m.M
			a = m.StepsLeft
			u = ac
		} else {
			R = m.G0
			d = R - 16
			m.G0 = d
			w = 10
			f = *(*int32)(unsafe.Add(b, uint32(l0)))
			if 1000 <= uint32(f) {
				g = f
				h = w
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					x = d + 6 + h
					y = 4
					z = 10000
					i = base.I32_div_u_s(g, z)
					A = g - i*z
					B = 65535
					C = 100
					D = base.I32_div_u_s(A&B, C)
					E = 1
					S = int32(*(*uint16)(unsafe.Add(b, uint32(D<<(uint(E)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(x-y))) = uint16(S)
					T = int32(*(*uint16)(unsafe.Add(b, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(x-2))) = uint16(T)
					F = h - y
					if 9999999 < uint32(g) {
						g = i
						h = F
						continue
					}
					break
					break
				}
				e = i
				j = F
			} else {
				e = f
				j = w
			}
			if 9 < uint32(e) {
				G = j - 2
				H = 65535
				I = 100
				J = base.I32_div_u_s(e&H, I)
				U = int32(*(*uint16)(unsafe.Add(b, uint32((e-J*I)&H<<1)+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(b, uint32(G+(d+6)))) = uint16(U)
				k = J
				l = G
			} else {
				k = e
				l = j
			}
			if k != 0 {
				K = 0
			} else {
				K = f
			}
			if K == 0 {
				L = 1
				N = l - L
				V = int32(*(*uint8)(unsafe.Add(b, uint32(k<<(uint(L)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(b, uint32(N+(d+6)))) = uint8(V)
				n = N
			} else {
				n = l
			}
			m.StepsLeft = a - 1
			W = Fn255(m, l1, 1, 0, d+6+n, 10-n)
			b = m.M
			a = m.StepsLeft
			m.G0 = d + 16
			u = W
		}
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(l0)))
		o = 9
		p = X
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Y = int32(*(*uint8)(unsafe.Add(b, uint32(p&15)+uint32(_consts[3]))))
			*(*uint8)(unsafe.Add(b, uint32(o+c+6))) = uint8(Y)
			q = o - 1
			O = int32(uint32(p) >> 4)
			if O != 0 {
				o = q
				p = O
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		Z = Fn255(m, l1, 25338920, 2, q+c+7, 9-q)
		b = m.M
		a = m.StepsLeft
		u = Z
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return u
}
func Fn254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, w, S, d, x, f, g, i, y, z, A, j, B, C int32
	var D, E, F, T, U, G, e, k, H, I, J, K, V, l, n, L int32
	var N, O, W, o, X, Y, p, q, Z, r, P, aa, ab, s, t, ac int32
	var u, Q, ad, v int32
	R = m.G0
	c = R - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w&33554432 == 0 {
		if w&67108864 != 0 {
			ab = *(*int32)(unsafe.Add(b, uint32(h)))
			s = 9
			t = ab
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				ac = int32(*(*uint8)(unsafe.Add(b, uint32(t&15)+uint32(_consts[0]))))
				*(*uint8)(unsafe.Add(b, uint32(s+c+6))) = uint8(ac)
				u = s - 1
				Q = int32(uint32(t) >> 4)
				if Q != 0 {
					s = u
					t = Q
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			ad = Fn255(m, l1, 25338920, 2, u+c+7, 9-u)
			b = m.M
			a = m.StepsLeft
			v = ad
		} else {
			S = m.G0
			d = S - 16
			m.G0 = d
			x = 10
			f = *(*int32)(unsafe.Add(b, uint32(h)))
			if 1000 <= uint32(f) {
				g = f
				i = x
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					y = d + 6 + i
					z = 4
					A = 10000
					j = base.I32_div_u_s(g, A)
					B = g - j*A
					C = 65535
					D = 100
					E = base.I32_div_u_s(B&C, D)
					F = 1
					T = int32(*(*uint16)(unsafe.Add(b, uint32(E<<(uint(F)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(y-z))) = uint16(T)
					U = int32(*(*uint16)(unsafe.Add(b, uint32((B-E*D)&C<<(uint(F)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(y-2))) = uint16(U)
					G = i - z
					if 9999999 < uint32(g) {
						g = j
						i = G
						continue
					}
					break
					break
				}
				e = j
				k = G
			} else {
				e = f
				k = x
			}
			if 9 < uint32(e) {
				H = k - 2
				I = 65535
				J = 100
				K = base.I32_div_u_s(e&I, J)
				V = int32(*(*uint16)(unsafe.Add(b, uint32((e-K*J)&I<<1)+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(b, uint32(H+(d+6)))) = uint16(V)
				l = K
				n = H
			} else {
				l = e
				n = k
			}
			if l != 0 {
				L = 0
			} else {
				L = f
			}
			if L == 0 {
				N = 1
				O = n - N
				W = int32(*(*uint8)(unsafe.Add(b, uint32(l<<(uint(N)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(b, uint32(O+(d+6)))) = uint8(W)
				o = O
			} else {
				o = n
			}
			m.StepsLeft = a - 1
			X = Fn255(m, l1, 1, 0, d+6+o, 10-o)
			b = m.M
			a = m.StepsLeft
			m.G0 = d + 16
			v = X
		}
	} else {
		Y = *(*int32)(unsafe.Add(b, uint32(h)))
		p = 9
		q = Y
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Z = int32(*(*uint8)(unsafe.Add(b, uint32(q&15)+uint32(_consts[3]))))
			*(*uint8)(unsafe.Add(b, uint32(p+c+6))) = uint8(Z)
			r = p - 1
			P = int32(uint32(q) >> 4)
			if P != 0 {
				p = r
				q = P
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		aa = Fn255(m, l1, 25338920, 2, r+c+7, 9-r)
		b = m.M
		a = m.StepsLeft
		v = aa
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return v
}
func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, w, S, d, x, f, g, i, y, z, A, j, B, C int32
	var D, E, F, T, U, G, e, k, H, I, J, K, V, l, n, L int32
	var N, O, W, o, X, p, q, Y, r, P, Z, s, t, aa, u, Q int32
	var ab, v int32
	R = m.G0
	c = R - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w&33554432 == 0 {
		if w&67108864 != 0 {
			s = h
			t = 9
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aa = int32(*(*uint8)(unsafe.Add(b, uint32(s&15)+uint32(_consts[0]))))
				*(*uint8)(unsafe.Add(b, uint32(t+c+6))) = uint8(aa)
				u = t - 1
				Q = int32(uint32(s) >> 4)
				if Q != 0 {
					s = Q
					t = u
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			ab = Fn255(m, l1, 25338920, 2, u+c+7, 9-u)
			b = m.M
			a = m.StepsLeft
			v = ab
		} else {
			S = m.G0
			d = S - 16
			m.G0 = d
			x = 10
			f = *(*int32)(unsafe.Add(b, uint32(c+4)))
			if 1000 <= uint32(f) {
				g = f
				i = x
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					y = d + 6 + i
					z = 4
					A = 10000
					j = base.I32_div_u_s(g, A)
					B = g - j*A
					C = 65535
					D = 100
					E = base.I32_div_u_s(B&C, D)
					F = 1
					T = int32(*(*uint16)(unsafe.Add(b, uint32(E<<(uint(F)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(y-z))) = uint16(T)
					U = int32(*(*uint16)(unsafe.Add(b, uint32((B-E*D)&C<<(uint(F)%32))+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(b, uint32(y-2))) = uint16(U)
					G = i - z
					if 9999999 < uint32(g) {
						g = j
						i = G
						continue
					}
					break
					break
				}
				e = j
				k = G
			} else {
				e = f
				k = x
			}
			if 9 < uint32(e) {
				H = k - 2
				I = 65535
				J = 100
				K = base.I32_div_u_s(e&I, J)
				V = int32(*(*uint16)(unsafe.Add(b, uint32((e-K*J)&I<<1)+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(b, uint32(H+(d+6)))) = uint16(V)
				l = K
				n = H
			} else {
				l = e
				n = k
			}
			if l != 0 {
				L = 0
			} else {
				L = f
			}
			if L == 0 {
				N = 1
				O = n - N
				W = int32(*(*uint8)(unsafe.Add(b, uint32(l<<(uint(N)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(b, uint32(O+(d+6)))) = uint8(W)
				o = O
			} else {
				o = n
			}
			m.StepsLeft = a - 1
			X = Fn255(m, l1, 1, 0, d+6+o, 10-o)
			b = m.M
			a = m.StepsLeft
			m.G0 = d + 16
			v = X
		}
	} else {
		p = h
		q = 9
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Y = int32(*(*uint8)(unsafe.Add(b, uint32(p&15)+uint32(_consts[3]))))
			*(*uint8)(unsafe.Add(b, uint32(q+c+6))) = uint8(Y)
			r = q - 1
			P = int32(uint32(p) >> 4)
			if P != 0 {
				p = P
				q = r
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		Z = Fn255(m, l1, 25338920, 2, r+c+7, 9-r)
		b = m.M
		a = m.StepsLeft
		v = Z
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return v
}
func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, f, n, o, p, q, r, g, h, i, d, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, e int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = 8
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		m.StepsLeft = b - 1
		p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 25335985, f)
		a = m.M
		b = m.StepsLeft
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		m.StepsLeft = b - 1
		r = Fn253(m, c+f, 25335993, 6, c+4, 58)
		a = m.M
		b = m.StepsLeft
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		i = 1
		if h&i|base.B2i32(g != i) != 0 {
			e = g | h
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if s&128 == 0 {
				t = *(*int32)(unsafe.Add(a, uint32(d)))
				u = *(*int32)(unsafe.Add(a, uint32(d)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				m.StepsLeft = b - 1
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 21519902, 2)
				a = m.M
				b = m.StepsLeft
				e = w
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(d)))
				y = *(*int32)(unsafe.Add(a, uint32(d)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				m.StepsLeft = b - 1
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 21519899, 1)
				a = m.M
				b = m.StepsLeft
				e = A
			}
		}
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		D = *(*int32)(unsafe.Add(a, uint32(C)+12))
		m.StepsLeft = b - 1
		E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 25335969, 16)
		a = m.M
		b = m.StepsLeft
		e = E
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, g, n, o, p, q, e, r, s, h, i, j, d, t int32
	var u, v, w, x, y, z, A, B, f int32
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 25335908, 6)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	e = 4
	m.StepsLeft = b - 1
	r = Fn253(m, c+8, 25335914, e, g+e, 41)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn253(m, r, 25338889, 5, c+e, 59)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	j = 1
	if i&j|base.B2i32(h != j) != 0 {
		f = h | i
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(s)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if t&128 == 0 {
			u = *(*int32)(unsafe.Add(a, uint32(d)))
			v = *(*int32)(unsafe.Add(a, uint32(d)+4))
			w = *(*int32)(unsafe.Add(a, uint32(v)+12))
			m.StepsLeft = b - 1
			x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			f = x
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(d)))
			z = *(*int32)(unsafe.Add(a, uint32(d)+4))
			A = *(*int32)(unsafe.Add(a, uint32(z)+12))
			m.StepsLeft = b - 1
			B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			f = B
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f & 1
}
func Fn404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, f, h, g, j, k, l, n, o, p, q, r, s, d int32
	var t int64
	i = m.G0
	c = i - 32
	m.G0 = c
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	j = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21531084, 17)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		d = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if k&128 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519896, 2)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		d = e
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	m.StepsLeft = b - 1
	q = Fn295(m, c+16, 25335918, 2)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn286(m, c, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		d = e
		goto a
	}
c:
	m.StepsLeft = b - 1
	s = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519900, 1)
	a = m.M
	b = m.StepsLeft
	d = s
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	l = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519895, 1)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn295(m, l1, 25335918, 2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	d = e
	goto a
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, c, u, v, o, d, w, x, e, p, y, z, q, f, A int32
	var B, r, g, i, s, j, k, l int32
	var t int64
	h = 1
	n = 4
	t = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.B2i32(int64(uint64(t)>>32) == 0) == 0 {
		goto d
	}
	c = base.I32_wrap_i64(t)
	if uint32(-2147483648-l4) < uint32(c) {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	if uint32(l4) <= uint32(c) {
		goto h
	}
	z = m.G0
	q = 16
	f = z - q
	m.G0 = f
	m.StepsLeft = a - 1
	A = Fn1066(m, f+12, l4, c)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.G0 = f + q
	if A != 0 {
		goto i
	}
	r = B
j:
	g = r
b:
	if g != 0 {
		i = g
		goto a
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l4
	s = h
l:
	j = c
	k = 8
	l = s
c:
	*(*int32)(unsafe.Add(b, uint32(l0+k))) = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	m.StepsLeft = a
	return
d:
	j = 0
	k = n
	l = h
	goto c
e:
	j = 0
	k = n
	l = h
	goto c
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	s = 0
	goto l
f:
	if uint32(l4) <= uint32(c) {
		goto m
	}
	v = m.G0
	o = 16
	d = v - o
	m.G0 = d
	m.StepsLeft = a - 1
	w = Fn1066(m, d+12, 4, 3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.G0 = d + o
	if w != 0 {
		goto n
	}
	e = x
o:
	if e == 0 {
		goto k
	}
	p = l1 * l5
	if p != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn1062(m, l2)
	b = m.M
	a = m.StepsLeft
	i = e
	goto a
m:
	m.StepsLeft = a - 1
	u = Fn1064(m, l2, c)
	b = m.M
	a = m.StepsLeft
	g = u
	goto b
n:
	e = 0
	goto o
p:
	base.MemoryCopy(m, e, l2, p)
	goto q
g:
	i = l4
	goto a
h:
	m.StepsLeft = a - 1
	y = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	g = y
	goto b
i:
	r = 0
	goto j
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, c, u, v, o, d, w, x, e, p, y, z, q, f, A int32
	var B, r, g, i, s, j, k, l int32
	var t int64
	h = 1
	n = 4
	t = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.B2i32(int64(uint64(t)>>32) == 0) == 0 {
		goto d
	}
	c = base.I32_wrap_i64(t)
	if uint32(-2147483648-l4) < uint32(c) {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	if uint32(l4) <= uint32(c) {
		goto h
	}
	z = m.G0
	q = 16
	f = z - q
	m.G0 = f
	m.StepsLeft = a - 1
	A = Fn1066(m, f+12, l4, c)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.G0 = f + q
	if A != 0 {
		goto i
	}
	r = B
j:
	g = r
b:
	if g != 0 {
		i = g
		goto a
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l4
	s = h
l:
	j = c
	k = 8
	l = s
c:
	*(*int32)(unsafe.Add(b, uint32(l0+k))) = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	m.StepsLeft = a
	return
d:
	j = 0
	k = n
	l = h
	goto c
e:
	j = 0
	k = n
	l = h
	goto c
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	s = 0
	goto l
f:
	if uint32(l4) <= uint32(c) {
		goto m
	}
	v = m.G0
	o = 16
	d = v - o
	m.G0 = d
	m.StepsLeft = a - 1
	w = Fn1066(m, d+12, l4, c)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.G0 = d + o
	if w != 0 {
		goto n
	}
	e = x
o:
	if e == 0 {
		goto k
	}
	p = l1 * l5
	if p != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn1062(m, l2)
	b = m.M
	a = m.StepsLeft
	i = e
	goto a
m:
	m.StepsLeft = a - 1
	u = Fn1064(m, l2, c)
	b = m.M
	a = m.StepsLeft
	g = u
	goto b
n:
	e = 0
	goto o
p:
	base.MemoryCopy(m, e, l2, p)
	goto q
g:
	i = l4
	goto a
h:
	m.StepsLeft = a - 1
	y = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	g = y
	goto b
i:
	r = 0
	goto j
}
func Fn501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, n, o, p, f, q, r, g, h, i, d, s, t int32
	var u, v, w, x, y, z, A, e int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 22761212, 13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	f = 5
	m.StepsLeft = b - 1
	q = Fn253(m, c+8, 22761225, f, l0, 63)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn253(m, q, 25338973, f, c+4, 64)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	i = 1
	if h&i|base.B2i32(g != i) != 0 {
		e = g | h
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(r)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if s&128 == 0 {
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			u = *(*int32)(unsafe.Add(a, uint32(d)+4))
			v = *(*int32)(unsafe.Add(a, uint32(u)+12))
			m.StepsLeft = b - 1
			w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			e = w
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			y = *(*int32)(unsafe.Add(a, uint32(d)+4))
			z = *(*int32)(unsafe.Add(a, uint32(y)+12))
			m.StepsLeft = b - 1
			A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			e = A
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, f, g, o, h, p, q, r, s, t, i, j, k, d int32
	var u, v, w, x, y, z, A, B, C, e int32
	l = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + g
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 9
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 25338772, h)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	m.StepsLeft = b - 1
	s = Fn253(m, c+8, 25338781, 11, f, 41)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn253(m, s, 25338792, h, c+g, 65)
	a = m.M
	b = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	k = 1
	if j&k|base.B2i32(i != k) != 0 {
		e = i | j
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(t)))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if u&128 == 0 {
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			w = *(*int32)(unsafe.Add(a, uint32(d)+4))
			x = *(*int32)(unsafe.Add(a, uint32(w)+12))
			m.StepsLeft = b - 1
			y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			e = y
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(d)))
			A = *(*int32)(unsafe.Add(a, uint32(d)+4))
			B = *(*int32)(unsafe.Add(a, uint32(A)+12))
			m.StepsLeft = b - 1
			C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			e = C
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, q, j, G, r, s, t, H, I, d, n, u, g, v, o int32
	var J, k, w, x, h, K, y, e, z, L, A, p, N, l, B, C int32
	var i, O, D, f, E, P int32
	var Q, R, S, T int64
	F = m.G0
	c = F - 1056
	m.G0 = c
	q = c + 528
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, q, j)
	a = m.M
	b = m.StepsLeft
	Q = *(*int64)(unsafe.Add(a, uint32(c)+528))
	R = *(*int64)(unsafe.Add(a, uint32(c)+536))
	if base.B2i32(Q^7199936582794304877|(R^-5076933981314334344) == 0) == 0 {
		goto e
	}
	s = j
	t = 4
f:
	H = *(*int32)(unsafe.Add(a, uint32(j+t)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	d = H
	n = I
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	o = 0
	J = m.G0
	k = J - 528
	m.G0 = k
	if d == o {
		e = o
		goto a
	}
	w = 511
	if uint32(w) <= uint32(d) {
		goto h
	}
	x = d
i:
	h = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(h) {
		goto k
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(n+h))))
	if K <= -65 {
		goto c
	}
	e = h
a:
	z = k + 16
	if e != 0 {
		goto l
	}
m:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e + 1
	base.MemoryCopy(m, c+12, k+12, int32(516))
	m.G0 = k + 528
	A = 528
	p = 0
	N = m.G0
	l = N - A
	m.G0 = l
	if g == p {
		f = p
		goto b
	}
	B = 511
	if uint32(B) <= uint32(g) {
		goto n
	}
	C = g
o:
	i = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(i) {
		goto q
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(v+i))))
	if O <= -65 {
		goto d
	}
	f = i
b:
	E = l + 16
	if f != 0 {
		goto r
	}
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(E+f))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f + 1
	base.MemoryCopy(m, c+A, l+12, int32(516))
	m.G0 = l + 528
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, q, j)
	a = m.M
	b = m.StepsLeft
	S = *(*int64)(unsafe.Add(a, uint32(c)+528))
	T = *(*int64)(unsafe.Add(a, uint32(c)+536))
	if base.B2i32(S^-8565879936230797262|(T^1355476939089681221) == 0) != 0 {
		s = j + 4
		t = 8
		goto f
	}
	d = 29
	n = 25203976
	goto g
h:
	x = w
	goto i
t:
	e = o
	goto a
c:
	y = h - 1
	if y != 0 {
		h = y
		goto j
	}
	goto t
k:
	if d != h {
		goto c
	}
	e = d
	goto a
l:
	base.MemoryCopy(m, z, n, e)
	goto m
n:
	C = B
	goto o
u:
	f = p
	goto b
d:
	D = i - 1
	if D != 0 {
		i = D
		goto p
	}
	goto u
q:
	if g != i {
		goto d
	}
	f = g
	goto b
r:
	base.MemoryCopy(m, E, v, f)
	goto s
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, e, f, u, v, h, l, n, o, w, i int32
	var p, c, q, r, s, t int64
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = 4294967295
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(p) <= uint64(c) {
		q = p
	} else {
		q = c
	}
	k = g - base.I32_wrap_i64(q)
	if uint32(k) <= uint32(g) {
		e = k
	} else {
		e = 0
	}
	if uint32(e) < uint32(l2) {
		f = e
	} else {
		f = l2
	}
	if f != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		r = base.I64_extend_i32_u(g)
		if uint64(c) < uint64(r) {
			s = c
		} else {
			s = r
		}
		base.MemoryCopy(m, u+base.I32_wrap_i64(s), l1, f)
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c + base.I64_extend_i32_u(f)
	if uint32(l2) <= uint32(e) {
		i = j
	} else {
		t = *(*int64)(unsafe.Add(a, _consts[4]))
		if t&255 == 4 {
			i = j
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if v == 3 {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				l = *(*int32)(unsafe.Add(a, uint32(h)))
				n = *(*int32)(unsafe.Add(a, uint32(h+4)))
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				if o != 0 {
					m.StepsLeft = b - 1
					m.T0[o].(func(*base.Module, int32))(m, l)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				w = *(*int32)(unsafe.Add(a, uint32(n)+4))
				if w != 0 {
					m.StepsLeft = b - 1
					Fn1062(m, l)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = t
			i = 1
		}
	}
	m.StepsLeft = b
	return i
}
func Fn561(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, e, l, n, o, f, p, g, d, q int32
	var h, r, s int64
	_ = o
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -2147483648 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
		e = *(*int32)(unsafe.Add(a, uint32(k)))
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		n = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = c - 1
		o = Fn201(m, b+36, 25335132, l, n)
		a = m.M
		c = m.StepsLeft
		f = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
		h = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	m.StepsLeft = c - 1
	d = Fn1061(m, 12)
	a = m.M
	c = m.StepsLeft
	if d == g {
		m.StepsLeft = c - 1
		Fn193(m, 4, 12)
		a = m.M
		c = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(d))) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25335876
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 48
		m.StepsLeft = c
		return
	}
}
func Fn631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, f, g, n, o, p, q, e, c, h, i, r, s, t, u int32
	var v, j, w, x, y, k, z, A, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25341456
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if d == 0 {
		} else {
			if d&1 != 0 {
				f = d - 1
				g = f << 2
				n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				o = *(*int32)(unsafe.Add(a, uint32(g+n)))
				p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				q = *(*int32)(unsafe.Add(a, uint32(p+g)))
				m.StepsLeft = b - 1
				m.T0[q].(func(*base.Module, int32, int32, int32))(m, 0, l0, o)
				a = m.M
				b = m.StepsLeft
				e = f
			} else {
				e = d
			}
			if d == 1 {
			} else {
				c = e<<2 - 4
				h = e
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					i = 0
					r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
					s = *(*int32)(unsafe.Add(a, uint32(r+c)))
					t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					u = *(*int32)(unsafe.Add(a, uint32(t+c)))
					m.StepsLeft = b - 1
					m.T0[u].(func(*base.Module, int32, int32, int32))(m, i, l0, s)
					a = m.M
					b = m.StepsLeft
					v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
					j = 4
					w = *(*int32)(unsafe.Add(a, uint32(v+c-j)))
					x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					y = *(*int32)(unsafe.Add(a, uint32(x+c-j)))
					m.StepsLeft = b - 1
					m.T0[y].(func(*base.Module, int32, int32, int32))(m, i, l0, w)
					a = m.M
					b = m.StepsLeft
					k = h - 2
					if k != 0 {
						c = c - 8
						h = k
						continue
					}
					break
					break
				}
			}
		}
		m.StepsLeft = b - 1
		Fn806(m, l0+28)
		a = m.M
		b = m.StepsLeft
		z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		m.StepsLeft = b - 1
		Fn1062(m, z)
		a = m.M
		b = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		m.StepsLeft = b - 1
		Fn1062(m, A)
		a = m.M
		b = m.StepsLeft
		B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		m.StepsLeft = b - 1
		Fn1062(m, B)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		m.StepsLeft = b - 1
		Fn1062(m, C)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var i, j, k, l, b, n, F, G, H, I, c, o, e, f, p, q int32
	var r, s, g, t, u, v, w, x, h, y, J, z, A, B, C, D int32
	var E int32
	if l1 == l2 {
		goto a
	}
	i = l2 - l1
	j = i & 3
	k = 0
	if uint32(l1-l2) <= 4294967292 {
		goto b
	}
	v = k
	w = l1
c:
	x = v
	h = w
	y = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*int8)(unsafe.Add(d, uint32(h))))
	z = J + x<<4
	A = z & -268435456
	B = int32(uint32(A)>>24) | A ^ z
	C = 1
	D = y - C
	if D != 0 {
		x = B
		h = h + C
		y = D
		goto d
	}
	E = B
e:
	m.StepsLeft = a
	return E
a:
	m.StepsLeft = a
	return 0
b:
	l = k
	b = l1
	n = i & -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(d, uint32(b+3))))
	G = int32(*(*int8)(unsafe.Add(d, uint32(b+2))))
	H = int32(*(*int8)(unsafe.Add(d, uint32(b+1))))
	I = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	c = 4
	o = I + l<<(uint(c)%32)
	e = 24
	f = 240
	p = H + (int32(uint32(o)>>(uint(e)%32))&f^o)<<(uint(c)%32)
	q = G + (int32(uint32(p)>>(uint(e)%32))&f^p)<<(uint(c)%32)
	r = F + (int32(uint32(q)>>(uint(e)%32))&f^q)<<(uint(c)%32)
	s = r & -268435456
	g = int32(uint32(s)>>(uint(e)%32)) | s ^ r
	t = b + c
	u = n - c
	if u != 0 {
		l = g
		b = t
		n = u
		goto f
	}
	if j == 0 {
		E = g
		goto e
	}
	v = g
	w = t
	goto c
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, x, g, y, p, z, A, i, B, e, C, D, j, q, E int32
	var F, k, l, G, H, r, I, J, s, K, d, L, N, O, P, Q int32
	var R, t, S, c, u, T, U, V, v, W, X int32
	var n, o, h float64
	_ = F
	w = m.G0
	f = w - 16
	m.G0 = f
	if l0 != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	h = float64(0)
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
d:
	x = m.G1
	g = x + 40
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	z = base.AtomicLoad32_8u(m, int32(25946740), p)
	if z&1 != 0 {
		goto b
	}
	A = 25946740
	i = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	C = base.AtomicLoad32_8u(m, A, i)
	if C == i {
		goto e
	}
	r = i
f:
	m.G0 = e + 32
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = I
	J = 25946740
	s = 0
	K = m.G0
	d = K - 48
	m.G0 = d
	L = 1
	base.AtomicStore32_8(m, J, s, L)
	m.StepsLeft = b - 1
	N = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if N == s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = f + 12
	S = m.G0
	c = S - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, c, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	m.StepsLeft = b - 1
	n = Fn1057(m, c, u, u)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto h
	}
i:
	m.G0 = c + 128
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X == l1 {
		h = n
		goto a
	}
	o = float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	h = o
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	D = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto l
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j&2 != 0 {
		goto m
	}
	l = j
n:
	if l != 1 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	H = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto k
	}
	r = base.B2i32(l != 1)
	goto f
m:
	q = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = q | 4
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(E)
	m.StepsLeft = b - 1
	F = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if k&2 != 0 {
		q = k
		goto q
	}
	l = k
	goto n
o:
	G = 2
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(G)
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(P)
	m.StepsLeft = b - 1
	Q = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto s
	}
	if O&4 != 0 {
		goto t
	}
u:
	m.G0 = d + 48
	goto b
t:
	m.StepsLeft = b - 1
	R = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto r
	}
	goto u
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(t))) = T + (l0 + (U - V))
	goto i
v:
	if v != 68 {
		h = n
		goto a
	}
	o = n
	goto c
j:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == l1 {
		goto v
	}
	o = float64(0)
	goto c
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var i, e, f, j, t, k, l, n, o, g, p, b, c, u, q, v int32
	var r, w, x, y, z, A, B, h, s int32
	if l1 == l2 {
		m.StepsLeft = d
		return l1
	}
	i = (l2 - l1) & 7
	if i == 0 {
		g = l1
		p = l3
	} else {
		e = l1
		f = l3
		j = i
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			t = int32(*(*int8)(unsafe.Add(a, uint32(e))))
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			k = f + 4
			l = 1
			n = e + l
			o = j - l
			if o != 0 {
				e = n
				f = k
				j = o
				continue
			}
			break
			break
		}
		g = n
		p = k
	}
	if uint32(l1-l2) <= 4294967288 {
		b = g
		c = p
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			u = int32(*(*int8)(unsafe.Add(a, uint32(b))))
			*(*int32)(unsafe.Add(a, uint32(c))) = u
			q = 4
			v = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
			*(*int32)(unsafe.Add(a, uint32(c+q))) = v
			r = 8
			w = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
			*(*int32)(unsafe.Add(a, uint32(c+r))) = w
			x = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
			*(*int32)(unsafe.Add(a, uint32(c+12))) = x
			y = int32(*(*int8)(unsafe.Add(a, uint32(b+q))))
			*(*int32)(unsafe.Add(a, uint32(c+16))) = y
			z = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
			*(*int32)(unsafe.Add(a, uint32(c+20))) = z
			A = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
			*(*int32)(unsafe.Add(a, uint32(c+24))) = A
			B = int32(*(*int8)(unsafe.Add(a, uint32(b+7))))
			*(*int32)(unsafe.Add(a, uint32(c+28))) = B
			h = b + r
			if h != l2 {
				b = h
				c = c + 32
				continue
			}
			break
			break
		}
		s = h
	} else {
		s = g
	}
	m.StepsLeft = d
	return s
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, e, f, k, z, g, l, n, o, h, p, b, c, A, q, B int32
	var r, C, s, D, t, E, u, F, v, G, w, H, x, i, y int32
	if l1 == l2 {
		m.StepsLeft = d
		return l1
	}
	j = (l2 - l1) & 7
	if j == 0 {
		h = l1
		p = l3
	} else {
		e = l1
		f = l3
		k = j
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
			g = 1
			l = f + g
			n = e + g
			o = k - g
			if o != 0 {
				e = n
				f = l
				k = o
				continue
			}
			break
			break
		}
		h = n
		p = l
	}
	if uint32(l1-l2) <= 4294967288 {
		b = h
		c = p
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
			q = 1
			B = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
			*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(B)
			r = 2
			C = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(C)
			s = 3
			D = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
			*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(D)
			t = 4
			E = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
			*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(E)
			u = 5
			F = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
			*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(F)
			v = 6
			G = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
			*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(G)
			w = 7
			H = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
			*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(H)
			x = 8
			i = b + x
			if i != l2 {
				b = i
				c = c + x
				continue
			}
			break
			break
		}
		y = i
	} else {
		y = h
	}
	m.StepsLeft = d
	return y
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, e, f, k, l, n, g, o, p, q, h, r, c, d, s, t int32
	var u, v, w, x, y, z, A, B, C, D, i, E int32
	if l1 == l2 {
		m.StepsLeft = a
		return l1
	}
	j = (l2 - l1) & 3
	if j == 0 {
		h = l1
		r = l4
	} else {
		e = l1
		f = l4
		k = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = int32(*(*int8)(unsafe.Add(b, uint32(e))))
			if l < 0 {
				n = l3
			} else {
				n = l
			}
			*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(n)
			g = 1
			o = f + g
			p = e + g
			q = k - g
			if q != 0 {
				e = p
				f = o
				k = q
				continue
			}
			break
			break
		}
		h = p
		r = o
	}
	if uint32(l1-l2) <= 4294967292 {
		c = h
		d = r
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			s = int32(*(*int8)(unsafe.Add(b, uint32(c))))
			if s < 0 {
				t = l3
			} else {
				t = s
			}
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(t)
			u = 1
			v = int32(*(*int8)(unsafe.Add(b, uint32(c+u))))
			if v < 0 {
				w = l3
			} else {
				w = v
			}
			*(*uint8)(unsafe.Add(b, uint32(d+u))) = uint8(w)
			x = 2
			y = int32(*(*int8)(unsafe.Add(b, uint32(c+x))))
			if y < 0 {
				z = l3
			} else {
				z = y
			}
			*(*uint8)(unsafe.Add(b, uint32(d+x))) = uint8(z)
			A = 3
			B = int32(*(*int8)(unsafe.Add(b, uint32(c+A))))
			if B < 0 {
				C = l3
			} else {
				C = B
			}
			*(*uint8)(unsafe.Add(b, uint32(d+A))) = uint8(C)
			D = 4
			i = c + D
			if i != l2 {
				c = i
				d = d + D
				continue
			}
			break
			break
		}
		E = i
	} else {
		E = h
	}
	m.StepsLeft = a
	return E
}
func Fn940(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S, bb int32
	var aI, y, T, aJ, aK, U, aL, bc, bd, be, aM, aN, aO, bf, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bg, bh, bi, bj, bk, bl int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[7])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	be = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = be + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bc*3600 + bd*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	bf = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + bf
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb+40))) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25351654
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25351654
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[8]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	aY = aO
	goto ae
}
func Fn941(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, j, k, b, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	d = 53
	j = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	b = 7
	p = base.I32_rem_u_s(k+6, b)
	q = base.I32_div_u_s(j-p+b, b)
	e = k - j
	r = base.I32_rem_u_s(e+369, b)
	f = q + base.B2i32(uint32(r) < 3)
	if f != d {
		goto d
	}
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w - 3 {
	case 0:
		goto e
	case 1:
		a = d
		goto a
	default:
	}
b:
	a = 1
a:
	return a
d:
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s - 4 {
	case 0:
	case 1:
		goto f
	default:
		a = g
		goto a
	}
c:
	return 53
f:
	t = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto c
	}
	if u != 0 {
		a = g
		goto a
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto b
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if base.B2i32(x == 0)|y != 0 {
		a = d
		goto a
	}
	goto b
g:
	i = h - 2000
	goto h
}
func Fn974(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, f, v, q, w, r, g, x, y, s, z, d, A int32
	var t, e, B, u, C, h, c, i, j, D, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = o - 1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = f + v
	q = 0
e:
	if q != 0 {
		k = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = w
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(r-g) < uint32(l1) {
		goto g
	}
	s = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if base.B2i32(l1 == s)|base.B2i32(z < s) != 0 {
		h = l0
		c = l1
		i = l
		j = g
		goto b
	}
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l0+l1)-1))))
	if A == 10 {
		goto i
	}
	t = d - 1
	if l1+t != 0 {
		d = t
		goto h
	}
	h = l0
	c = l1
	i = 0
	j = g
b:
	if c != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = D + c
	k = c + i
a:
	m.StepsLeft = b
	return k
c:
	r = n
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
	goto e
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return y
i:
	e = l1 + d
	B = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	u = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < uint32(e) {
		k = u
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = l0 + e
	c = 0 - d
	i = e
	j = C
	goto b
j:
	base.MemoryCopy(m, j, h, c)
	goto k
}
func Fn1158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, l, n, o, f, p, q, r, s, t, u, g, h, i int32
	var j, d, v, w, x, y int32
	e = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if k == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s-c) <= 3 {
		goto b
	}
	g = c
c:
	h = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if uint32(c) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(c+4) {
		goto e
	}
	f = c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f+p))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 4
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	n = Fn1105(m, e, 4)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = o
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn1106(m, e, 4)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = u
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	j = 2
h:
	d = c<<1 + j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	m.StepsLeft = b
	return 1
g:
	j = i
	goto h
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, e, o, u, v, p, g, h, i, q, w, x, y, z, A int32
	var B, r, C, D, c, s, E, F, G, H, I, j, t, J, K, L int32
	var k, N, O, P, d, l, Q int32
	_, _ = D, N
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	f = l1 | l2
	if n != f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(l3) < uint32(e) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	p = v + e
	if uint32(p) < uint32(l3) {
		goto b
	}
	g = l3 + l4
	h = p
d:
	if uint32(l3) < uint32(e) {
		goto e
	}
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = i
	if uint32(g) < uint32(h) {
		goto g
	}
	q = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = q - i
	m.StepsLeft = b
	return
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+273)))
	if w != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if x != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(z) < uint32(A) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if B == 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	s = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+968))
	if F == 3 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if G != 99 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = I - 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) <= uint32(j) {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(c))) = K - -1048576
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	k = *(*int32)(unsafe.Add(a, uint32(L)+68))
	N = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(k)+1260)), base.Ui32(int32(1))))
	O = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+1276)), uint32(O))
	m.StepsLeft = b - 1
	Fn7353(m, k)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	o = l3 + l4
	if uint32(o) < uint32(e) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	g = o
	h = u + e
	goto d
e:
	i = l3
	goto f
g:
	q = h
	goto h
n:
	P = m.G0
	d = P - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8579281
	l = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, l, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, Q, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = l
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	y = Fn1126(m, l0+160, l0+188)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto n
	}
	goto j
k:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(r)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	D = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+2284)), base.Ui32(r)))
	goto l
m:
	m.StepsLeft = b - 1
	Fn10874(m, j, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, h, o, e, i, p, c, d, q, f, r, s, t, u, v int32
	var w, x, y, z, j, A, k int32
	var l int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = n - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(l1) < uint32(h) {
		goto c
	}
	k = g
d:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	m.StepsLeft = b
	return
c:
	o = m.G1
	e = l1 << 3
	i = h - l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int64)(unsafe.Add(a, uint32(p+e)))
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(l)
	d = c & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	if r == 0 {
		goto a
	}
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(s)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 1 {
		goto f
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, x, c, z)
	a = m.M
	b = m.StepsLeft
a:
	j = i - 1
	if j != 0 {
		e = e + 8
		i = j
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = A - 16
	goto d
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+68))
	w = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if v != w {
		goto a
	}
	goto b
	goto b
}
func Fn1189(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, d, k, w, l, x, n, y, z, A, B, o, p, C, h, i int32
	var D, b, E, F, e, G, H, I, J, K, L, q, N, O, P, Q int32
	var r, s, t, R, u, S, T, U, V, W, j, X, Y, Z, aa, ab int32
	var f, ac, ad, ae, af, ag, g, ah, ai int32
	v = m.G0
	d = v - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(k)+72))
	l = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if x != 0 {
		goto c
	}
	n = k + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, n, 4, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	o = B
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	h = 0
	if p == h {
		g = h
		goto a
	}
	i = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = c - 1
	e = Fn5881(m, l0, 25358736, E, F, i, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if e == i {
		f = i
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&15 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	q = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + q
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P & 15
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	r = 0
	s = b + 32
	t = 20
	m.StepsLeft = c - 1
	R = Fn5466(m, l0, s, b+t, b+q, t, b+16)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto g
	}
	j = r
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j == 0 {
		f = r
		goto b
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	m.G0 = b + 48
	if f == 0 {
		g = h
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(af+56)))
	*(*int32)(unsafe.Add(a, uint32(ag)+872)) = f
	g = f
a:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = d + 16
	m.StepsLeft = c
	return g
c:
	o = l
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	g = 0
	goto a
f:
	f = e
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	W = Fn5880(m, l0, S, int32(uint32(T)>>6)&31, s, U, V, 0)
	a = m.M
	c = m.StepsLeft
	j = W
	goto h
}
func Fn1211(m *base.Module, l0 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, u, d, v, w, W, h, x, y, z, A, B, i, e, C int32
	var X, D, E, f, Y, F, G, H, I, j, k, l, n, o, Z, p int32
	var g, aa, q, r, ab, J, K, ac, ad, L, ae, af, N, ag, ah, ai int32
	var aj, s, ak, al, O, am, an, P, Q, ao, ap, R, aq, ar, S, as int32
	var at, au, av, t, aw, ax, T, ay int32
	_, _, _, _, _ = aa, ak, am, aw, ay
	V = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[13]))))
	m.StepsLeft = b - 1
	u = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if u == V {
		goto e
	}
	ab = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(ab+J))) = u
	K = 8530256
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	if ae < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = af
g:
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ai == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	s = 25925896
	m.StepsLeft = b - 1
	ak = Fn985(m, K, aj, 1, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, s)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	al = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	am = Fn985(m, L, al, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = ah
	*(*int32)(unsafe.Add(a, _consts[15])) = ag
	if base.B2i32(N == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = m.G1
	P = 40
	*(*int32)(unsafe.Add(a, uint32(an+P))) = r
	Q = 8530192
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao+P)))
	m.StepsLeft = b - 1
	R = Fn927(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	if aq < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ar = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	S = ar
m:
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if au == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	av = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	aw = Fn985(m, Q, av, 1, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, t)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	ax = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	ay = Fn985(m, R, ax, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = at
	*(*int32)(unsafe.Add(a, _consts[15])) = as
	if base.B2i32(S == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z == 0 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if B == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = e & 128
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = e & 15
	if D == i {
		k = i
		l = i
		goto a
	}
	E = m.G1
	f = E + 52
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y != F&1073741823 {
		q = 63
		goto b
	}
	if e&3 != 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G - 1
	r = 0
u:
	if r != 0 {
		goto k
	}
	m.StepsLeft = b
	return
q:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto r
s:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x != 0 {
		goto v
	}
w:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	goto w
b:
	r = q
	goto u
a:
	n = c + 4
x:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(o), base.Ui32(k)))
	if o != Z {
		goto x
	}
	p = 0
	if base.B2i32(D == p)|base.B2i32(C == p) == p {
		goto y
	}
z:
	g = 0
	if base.B2i32(X == g)&base.B2i32(g <= o) != 0 {
		q = g
		goto b
	}
	aa = base.AtomicNotify(m, n, int32(0), int32(1))
	q = g
	goto b
d:
	if C != 0 {
		goto A
	}
B:
	H = F << 1 & (e << 29) >> 31 & 2147483647
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	if j == E+124 {
		k = H
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = I
	k = H
	l = f
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 16
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 0
	goto z
f:
	N = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	S = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, w, q, f, g, x, i, y, z, A, B, C, D, E, F, G int32
	var H, b, h, d, r, j, e, s, I, J, t, k, l, n, u, K int32
	var L, N, O, P int32
	var v, o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p-16)))
	q = p + l1<<3
	v = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(v) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(v)
	g = f & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+32))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if A == 1 {
		goto f
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, F, f, H)
	a = m.M
	c = m.StepsLeft
a:
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = o
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if b == 0 {
		goto b
	}
	h = 1
	d = int32(uint32(w)>>21) + l1
	r = *(*int32)(unsafe.Add(a, uint32(b)+188))
	j = l0 | h
	if r != j {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(d) < uint32(e) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+196))
	t = J + e
	if uint32(t) < uint32(d) {
		goto c
	}
	k = d + h
	l = t
i:
	if uint32(d) < uint32(e) {
		goto j
	}
	n = e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	if uint32(k) < uint32(l) {
		goto l
	}
	u = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u - n
b:
	m.StepsLeft = c
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto a
	}
	goto g
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if K != 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if L != 0 {
		goto d
	}
	if r != 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(O) < uint32(P) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
d:
	goto b
h:
	s = d + h
	if uint32(s) < uint32(e) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+196))
	k = s
	l = I + e
	goto i
j:
	n = d
	goto k
l:
	u = l
	goto m
o:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = c - 1
	N = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto o
	}
	goto e
	goto e
}
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k, e, g, z, A, B, C, D, l, E, F, G, n, H, c int32
	var I, o, p, J, K, q, h, r, L, s, N, O, P, Q, d, t int32
	var u, i int32
	var f, v, R, w, S, x, j int64
	y = m.G0
	k = 16
	e = y - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(f == -506806140923))
	v = f & -4294967296
	if v != -515396075520 {
		goto e
	}
	w = f
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	if base.I32_wrap_i64(w) != 0 {
		goto g
	}
	l = 544
h:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(D+l))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S | -489626271744
	i = 1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
d:
	n = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 16
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto c
k:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 525, 527, e+4)
	a = m.M
	b = m.StepsLeft
	i = G
	goto c
e:
	if v != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(f)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 25358648 {
		goto k
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(g+16))))
	w = R
	goto f
g:
	l = 1876
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	r = Fn5683(m, l0, p, c+28)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	p = base.I32_wrap_i64(x)
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto l
	}
	goto j
m:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	s = 0
p:
	switch s {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	s = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, E, i, F, an, o, G, ao, H, I, J, ap, p, K, aq, L int32
	var N, ar, q, as, c, O, P, Q, f, r, R, S, T, j, U, V int32
	var s, at, W, X, Y, t, u, v, Z, aa, ab, au, w, g, x, ac int32
	var k, ad, ae, y, av, aw, af, ag, ax, ay, ah, az, aA, aB, aC, ai int32
	var aD, aE, d, aj, aF, aG, aH, aI, aJ, z, ak, aK, aL, aM, A, aN int32
	var aO, aP, e, B, aQ int32
	var al, aR, aS, aT, C, D, aU, aV, l, n, aW, h int64
	_, _ = aE, aN
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+273)))
	if am != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if J != 0 {
		goto i
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ar != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aA) < uint32(aB) {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if aC == 0 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+968))
	if aG == 3 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if aH != 99 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = aJ - 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ak) <= uint32(z) {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+z<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = aL - -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(A)+1260)), base.Ui32(int32(1))))
	aO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+1276)), uint32(aO))
	m.StepsLeft = b - 1
	Fn7353(m, A)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
p:
	aP = m.G0
	e = aP - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	B = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, B, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, aQ, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = B
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = an
	G = F << 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(E-ao) <= 1048575 {
		goto a
	}
	H = 4
	I = G - H
	if I != 0 {
		o = o + H
		G = I
		goto q
	}
	goto h
i:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+80))
	p = ap
	K = J << 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(E-aq) <= 1048575 {
		goto a
	}
	L = 4
	N = K - L
	if N != 0 {
		p = p + L
		K = N
		goto r
	}
	goto j
k:
	q = l1 + 28
	as = m.G0
	c = as - 32
	m.G0 = c
	O = -2
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = P * -480352335
	if uint32(Q) <= 1 {
		goto s
	}
	f = Q & O
t:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto u
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_wrap_i64(al) & 255
	S = int32(uint32(f) >> (uint(R) % 32))
	T = 2
	j = r + S<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	U = 32 - R
	V = j + int32(1)<<(uint(U)%32)<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto v
	}
	if s&-2 != f {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if at != P {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	h = aS
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	if base.I32_wrap_i64(h) == 0 {
		goto d
	}
	ag = 1
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(h)>>32)))))
	if uint32(ag) < uint32(ax) {
		ah = ag
		goto w
	}
d:
	m.StepsLeft = b - 1
	ay = Fn1536(m, l1, c+8, q)
	a = m.M
	b = m.StepsLeft
	ah = ay
w:
	m.G0 = c + 32
	if ah == 0 {
		goto p
	}
	goto l
s:
	f = O
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto d
v:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	h = aR
	goto c
b:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	X = -1
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = j
	t = s
	u = 1
	v = r
	Z = W
	aa = S
	C = al
	D = aT
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = c + 8
	if Z != 0 {
		w = ab
		g = v
		l = C
		n = D
		x = 1
		goto e
	}
	if t == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = t | 1
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = c + 24
	g = au
	l = aV
	n = D
	x = 0
e:
	ac = (u + aa) & int32(int64(X<<(uint(U)%32))^int64(X))
	k = g + ac<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	if g != 0 {
		goto z
	}
	ad = 0
A:
	ae = k + ad<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y != 0 {
		goto B
	}
	af = w
C:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(af)))
	h = aW
	goto c
y:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	w = ab
	g = v
	l = C
	n = aU
	x = 1
	goto e
z:
	ad = int32(1) << (uint(32-base.I32_wrap_i64(l)&255) % 32)
	goto A
f:
	Y = k
	t = y
	u = u + 1
	v = g
	Z = x
	aa = ac
	C = l
	D = n
	goto x
B:
	if y&-2 != f {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != aw {
		goto f
	}
	af = c + 24
	goto C
m:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(ai)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	aE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aD)+2284)), base.Ui32(ai)))
	goto n
o:
	m.StepsLeft = b - 1
	Fn10874(m, z, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i int64
	var aa, ab, u, d, ac, ad, ae, af, v, ag, ah, ai, aj, ak, al, w int32
	var x, y, z, k, am, an, ao, ap, l, aq, A, e, ar, as, at, au int32
	var B, av, C, aw, ax, ay, az, aA, aB, D, E, F, G, j, aC, aD int32
	var aE, aF, aG, n, aH, H, f, aI, aJ, aK, aL, I, aM, aN, aO, aP int32
	var aQ, aR, J, K, L, N, o, aS, aT, aU, aV, p, aW, aX, O, g int32
	var aY, aZ, a0, a1, P, a2, a3, a4, a5, a6, a7, Q, R, S, T, q int32
	var a8, a9, ba, bb, r, bc, U, h, bd, be, bf, bg, V, bh, bi, bj int32
	var bk, bl, bm, W, X, Y, Z, s, bn, bo, bp, bq, t int32
	_, _, _, _, _ = ab, aq, aH, aX, bc
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	i = c & -4294967296
	if i != -532575944704 {
		goto f
	}
	bc = 8480040
	U = l1 + 4
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if bd == 1 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bk-h) <= 3 {
		goto h
	}
	W = h
i:
	X = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = X
	if uint32(h) <= uint32(X) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i != -515396075520 {
		goto k
	}
	if base.I32_wrap_i64(c) != 0 {
		goto l
	}
	aq = 8505038
	A = l1 + 4
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ar == 1 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(az-e) <= 4 {
		goto n
	}
	D = e
o:
	E = D + 5
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	if uint32(e) <= uint32(E) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint64(c) <= 18446743536838639615 {
		goto r
	}
	if base.B2i32(i != -506806140928)&base.B2i32(i != -523986010112) == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8583396
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != -489626271744 {
		goto q
	}
	m.StepsLeft = b - 1
	aa = Fn1448(m, l0, l1, base.I32_wrap_i64(c))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aa
l:
	ab = 8500503
	u = l1 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ac == 1 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aj-d) <= 3 {
		goto u
	}
	w = d
v:
	x = w + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	if uint32(d) <= uint32(x) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return l
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ad) < uint32(d+4) {
		goto x
	}
	v = d
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(v+ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ai + 4
	l = 1
	goto a
x:
	m.StepsLeft = b - 1
	ae = Fn1105(m, u, 4)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		v = af
		goto y
	}
	l = 0
	goto a
u:
	m.StepsLeft = b - 1
	ak = Fn1106(m, u, 4)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		w = al
		goto v
	}
	l = 0
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != 0 {
		goto z
	}
	z = 2
A:
	k = d<<1 + z
	am = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ap)
	l = 1
	goto a
z:
	z = y
	goto A
b:
	m.StepsLeft = b
	return n
m:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(as) < uint32(e+5) {
		goto B
	}
	B = e
C:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = B + av
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ay + 5
	n = 1
	goto b
B:
	m.StepsLeft = b - 1
	at = Fn1105(m, A, 5)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		B = au
		goto C
	}
	n = 0
	goto b
n:
	m.StepsLeft = b - 1
	aA = Fn1106(m, A, 5)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		D = aB
		goto o
	}
	n = 0
	goto b
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto D
	}
	G = 2
E:
	j = e<<1 + G
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aG)
	n = 1
	goto b
D:
	G = F
	goto E
r:
	if base.B2i32(uint64(c&9223372036854775807) <= 9218868437227405311)|base.B2i32(18446743528248705023 < uint64(c)) != 0 {
		m.StepsLeft = b - 1
		aW = Fn1798(m, l2, l1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aW
	}
	aH = 8480040
	H = l1 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if aI == 1 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aP-f) <= 3 {
		goto G
	}
	J = f
H:
	K = J + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K
	if uint32(f) <= uint32(K) {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return p
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aJ) < uint32(f+4) {
		goto J
	}
	I = f
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(I+aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aO + 4
	p = 1
	goto c
J:
	m.StepsLeft = b - 1
	aK = Fn1105(m, H, 4)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		I = aL
		goto K
	}
	p = 0
	goto c
G:
	m.StepsLeft = b - 1
	aQ = Fn1106(m, H, 4)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		J = aR
		goto H
	}
	p = 0
	goto c
I:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if L != 0 {
		goto L
	}
	N = 2
M:
	o = f<<1 + N
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aV)
	p = 1
	goto c
L:
	N = L
	goto M
s:
	aX = 8480040
	O = l1 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if aY == 1 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(a5-g) <= 3 {
		goto O
	}
	Q = g
P:
	R = Q + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = R
	if uint32(g) <= uint32(R) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return r
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aZ) < uint32(g+4) {
		goto R
	}
	P = g
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(P+a2))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a4 + 4
	r = 1
	goto d
R:
	m.StepsLeft = b - 1
	a0 = Fn1105(m, O, 4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		P = a1
		goto S
	}
	r = 0
	goto d
O:
	m.StepsLeft = b - 1
	a6 = Fn1106(m, O, 4)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		Q = a7
		goto P
	}
	r = 0
	goto d
Q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != 0 {
		goto T
	}
	T = 2
U:
	q = g<<1 + T
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bb)
	r = 1
	goto d
T:
	T = S
	goto U
e:
	m.StepsLeft = b
	return t
g:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(be) < uint32(h+4) {
		goto V
	}
	V = h
W:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(V+bh))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bj + 4
	t = 1
	goto e
V:
	m.StepsLeft = b - 1
	bf = Fn1105(m, U, 4)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		V = bg
		goto W
	}
	t = 0
	goto e
h:
	m.StepsLeft = b - 1
	bl = Fn1106(m, U, 4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		W = bm
		goto i
	}
	t = 0
	goto e
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != 0 {
		goto X
	}
	Z = 2
Y:
	s = h<<1 + Z
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bq)
	t = 1
	goto e
X:
	Z = Y
	goto Y
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p int32
	_, _, _, _, _ = s, v, y, B, E
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+24))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+24))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+24))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+24))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+24))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, j, g, k, h, l, r, s, t, n, o, p, c, d int32
	var u, v, w, x, y, z, A, B, C, D, E, F, q int32
	_, _, _, _, _ = t, w, z, C, F
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(e)+8))
		if i == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(e)+4))
			j = i << 2
			g = j - 4
			k = 12
			if g&k != k {
				h = f
				l = 0 - (int32(uint32(g)>>2)+1)&3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					r = *(*int32)(unsafe.Add(b, uint32(l1)))
					s = *(*int32)(unsafe.Add(b, uint32(r)+12))
					m.StepsLeft = a - 1
					t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 8413418)
					b = m.M
					a = m.StepsLeft
					n = h + 4
					o = l + 1
					if o != 0 {
						h = n
						l = o
						continue
					}
					break
					break
				}
				p = n
			} else {
				p = f
			}
			if uint32(g) < 12 {
			} else {
				c = p
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = 8413418
					u = *(*int32)(unsafe.Add(b, uint32(l1)))
					v = *(*int32)(unsafe.Add(b, uint32(u)+12))
					m.StepsLeft = a - 1
					w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
					b = m.M
					a = m.StepsLeft
					x = *(*int32)(unsafe.Add(b, uint32(l1)))
					y = *(*int32)(unsafe.Add(b, uint32(x)+12))
					m.StepsLeft = a - 1
					z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
					b = m.M
					a = m.StepsLeft
					A = *(*int32)(unsafe.Add(b, uint32(l1)))
					B = *(*int32)(unsafe.Add(b, uint32(A)+12))
					m.StepsLeft = a - 1
					C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
					b = m.M
					a = m.StepsLeft
					D = *(*int32)(unsafe.Add(b, uint32(l1)))
					E = *(*int32)(unsafe.Add(b, uint32(D)+12))
					m.StepsLeft = a - 1
					F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
					b = m.M
					a = m.StepsLeft
					q = c + 16
					if q != f+j {
						c = q
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, j, g, k, h, l, r, s, t, n, o, p, c, d int32
	var u, v, w, x, y, z, A, B, C, D, E, F, q int32
	_, _, _, _, _ = t, w, z, C, F
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(e)+4))
		if i == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(e)))
			j = i << 2
			g = j - 4
			k = 12
			if g&k != k {
				h = f
				l = 0 - (int32(uint32(g)>>2)+1)&3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					r = *(*int32)(unsafe.Add(b, uint32(l1)))
					s = *(*int32)(unsafe.Add(b, uint32(r)+12))
					m.StepsLeft = a - 1
					t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 8413418)
					b = m.M
					a = m.StepsLeft
					n = h + 4
					o = l + 1
					if o != 0 {
						h = n
						l = o
						continue
					}
					break
					break
				}
				p = n
			} else {
				p = f
			}
			if uint32(g) < 12 {
			} else {
				c = p
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = 8413418
					u = *(*int32)(unsafe.Add(b, uint32(l1)))
					v = *(*int32)(unsafe.Add(b, uint32(u)+12))
					m.StepsLeft = a - 1
					w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
					b = m.M
					a = m.StepsLeft
					x = *(*int32)(unsafe.Add(b, uint32(l1)))
					y = *(*int32)(unsafe.Add(b, uint32(x)+12))
					m.StepsLeft = a - 1
					z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
					b = m.M
					a = m.StepsLeft
					A = *(*int32)(unsafe.Add(b, uint32(l1)))
					B = *(*int32)(unsafe.Add(b, uint32(A)+12))
					m.StepsLeft = a - 1
					C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
					b = m.M
					a = m.StepsLeft
					D = *(*int32)(unsafe.Add(b, uint32(l1)))
					E = *(*int32)(unsafe.Add(b, uint32(D)+12))
					m.StepsLeft = a - 1
					F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
					b = m.M
					a = m.StepsLeft
					q = c + 16
					if q != f+j {
						c = q
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, f, A, B, C, o, D, E, F, g, G, H, I, J, K int32
	var p, h, L, N, O, q, P, Q, R, S, T, c, U, r, s, V int32
	var W, t, i, u, X, v, Y, Z, aa, ab, e, w, x, j, k, ac int32
	var ad, ae int32
	var l, y, n int64
	_, _, _ = E, H, ac
	z = m.G0
	d = z - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	p = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(l == -506806140923))
	if l&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(l)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25377296 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if R&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	S = Fn5044(m, l0, 801, 803, d)
	a = m.M
	b = m.StepsLeft
	j = S
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	A = 8506844
	B = 8424855
	C = d + 12
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(D) <= uint32(o) {
		goto j
	}
k:
	E = 4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = F + o*40
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(B))
	H = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(C))
	I = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(G))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	K = J + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(K))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	T = m.G0
	c = T - 32
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	r = U - 16
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	j = 0
	goto d
g:
	if l1 != 0 {
		goto n
	}
	q = 8637704
o:
	m.StepsLeft = b - 1
	P = Fn1601(m, h, l0, q, l2)
	a = m.M
	b = m.StepsLeft
	j = P
	goto d
n:
	q = p
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, c+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto q
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	s = base.I32_wrap_i64(y)
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto p
	}
	goto m
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int64)(unsafe.Add(a, uint32(X-8)))
	if 18446743528248705024 <= uint64(n) {
		goto s
	}
	v = 0
t:
	switch v {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto r
w:
	e = 8477382
	goto a
x:
	e = 8534366
	goto a
y:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto a
z:
	e = 8411591
	goto a
B:
	e = 8479425
	goto a
A:
	e = 8493787
	goto a
u:
	e = 8480040
	goto a
v:
	e = 8529440
	goto a
s:
	v = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto t
h:
	ac = 8
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	ae = ad - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(ae))
	goto i
}
func Fn1767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, K, u, g, L, n, N, e, o, O, P, Q, R, S int32
	var v, h, w, T, U, x, y, z, V, A, W, X, Y, B, C, D int32
	var p, Z, aa, E, F, ab, G, q, ac, ad, ae, af, i, ag, f, d int32
	var k, ah, r, ai, aj, ak, al, am, an, ao, ap, aq, ar, s, t, as int32
	var j, at, au, av, l, aw, ax, H int32
	I = m.G0
	c = I - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J+48)))
	u = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if u == 0 {
		goto f
	}
	H = u
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return H
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	n = c + 4
	N = m.G0
	e = N - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	if o == g {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if o != R {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn5435(m, l0, n)
	a = m.M
	b = m.StepsLeft
	p = S
h:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	if p == 0 {
		l = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	if E == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ac = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c+28)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		l = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	i = af + 32
	ag = m.G0
	f = ag - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	k = d & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ai == 0 {
		goto b
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aj)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ak == 1 {
		goto j
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, d, ar)
	a = m.M
	b = m.StepsLeft
b:
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if t == 0 {
		goto e
	}
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, t, t+128, f+8, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = av
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	H = l
	goto g
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 45 {
		goto o
	}
	h = v
p:
	if base.B2i32(28 <= uint32(h))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(h)%32))&1 == 0) != 0 {
		goto n
	}
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[33])))
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25377512, T, o, U, w)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		goto q
	}
	B = w
	C = z
	D = y
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	p = B
	goto h
o:
	h = 2
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	A = 0
	m.StepsLeft = b - 1
	W = Fn1633(m, l0, h, base.B2i32(V != A), e+12, A)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = W
	C = Y
	D = X
	goto r
i:
	F = 0
	ab = m.G0
	G = 16
	q = ab - G
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8424234, 1, F)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + G
	l = g
	goto c
j:
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	if am != ao {
		goto b
	}
	goto k
e:
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if at != 1 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if i == au {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, j+128, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	as = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if as != 0 {
		goto a
	}
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto a
}
func Fn1819(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, d, N, O, c, s, g, e, t, P, f, u, v, h, w int32
	var i, k, x, y, l, Q, z, A, B, C, n, j, o, R, D, E int32
	var F, G, H, S, T, I, J, U, V, W, p int32
	var q, K, X int64
	L = m.G0
	r = 16
	d = L - r
	m.G0 = d
	q = *(*int64)(unsafe.Add(a, uint32(l0+r)))
	if base.B2i32(q&32 == 0) == 0 {
		goto e
	}
	if q&64 == 0 {
		p = 0
		goto b
	}
	if q&8 == 0 {
		goto f
	}
	c = d + 4
	s = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	K = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	if K&-4294967296 == -489626271744 {
		goto g
	}
	g = 0
h:
	e = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if t != 0 {
		e = t
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+396))
	if P == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+392))
	u = -2
	v = g * -480352335
	if uint32(v) <= 1 {
		goto j
	}
	h = v & u
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	i = int32(uint32(h) >> (uint(w) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(f+i<<2)))
	if k == 0 {
		goto a
	}
	x = 32 - w
	if f != 0 {
		goto l
	}
	y = 0
m:
	l = f + y<<2
	if h == k&-2 {
		goto n
	}
o:
	z = -1
	A = int32(int64(z<<(uint(x)%32)) ^ int64(z))
	B = A & (i + 1)
	C = *(*int32)(unsafe.Add(a, uint32(f+B<<2)))
	if C == 0 {
		goto a
	}
	n = 2
	j = B
	o = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == o&-2 {
		goto q
	}
c:
	D = (n + j) & A
	E = *(*int32)(unsafe.Add(a, uint32(f+D<<2)))
	if E != 0 {
		n = n + 1
		j = D
		o = E
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if T == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(s)+376))
	U = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if uint32(U) <= uint32(I) {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(J)+88))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+I*36)+1)))
	p = int32(uint32(W) >> 7)
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
t:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+41)))
	p = int32(uint32(O) >> 7)
	goto b
g:
	g = base.I32_wrap_i64(K)
	goto h
j:
	h = u
	goto k
l:
	y = int32(1) << (uint(x) % 32)
	goto m
d:
	if uint32(G) < 2 {
		goto a
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(H)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(H)
	X = *(*int64)(unsafe.Add(a, uint32(l+F*12)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	goto r
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l+i*12)))
	if Q == g {
		F = i
		G = k
		goto d
	}
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l+j*12)))
	if R == g {
		F = j
		G = o
		goto d
	}
	goto c
	goto c
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, j, g, k, h, l, r, s, t, n, o, p, c, d int32
	var u, v, w, x, y, z, A, B, C, D, E, F, q int32
	_, _, _, _, _ = t, w, z, C, F
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(e)+4))
		if i == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(e)))
			j = i << 2
			g = j - 4
			k = 12
			if g&k != k {
				h = f
				l = 0 - (int32(uint32(g)>>2)+1)&3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					r = *(*int32)(unsafe.Add(b, uint32(l1)))
					s = *(*int32)(unsafe.Add(b, uint32(r)+24))
					m.StepsLeft = a - 1
					t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 8413418)
					b = m.M
					a = m.StepsLeft
					n = h + 4
					o = l + 1
					if o != 0 {
						h = n
						l = o
						continue
					}
					break
					break
				}
				p = n
			} else {
				p = f
			}
			if uint32(g) < 12 {
			} else {
				c = p
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = 8413418
					u = *(*int32)(unsafe.Add(b, uint32(l1)))
					v = *(*int32)(unsafe.Add(b, uint32(u)+24))
					m.StepsLeft = a - 1
					w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
					b = m.M
					a = m.StepsLeft
					x = *(*int32)(unsafe.Add(b, uint32(l1)))
					y = *(*int32)(unsafe.Add(b, uint32(x)+24))
					m.StepsLeft = a - 1
					z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
					b = m.M
					a = m.StepsLeft
					A = *(*int32)(unsafe.Add(b, uint32(l1)))
					B = *(*int32)(unsafe.Add(b, uint32(A)+24))
					m.StepsLeft = a - 1
					C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
					b = m.M
					a = m.StepsLeft
					D = *(*int32)(unsafe.Add(b, uint32(l1)))
					E = *(*int32)(unsafe.Add(b, uint32(D)+24))
					m.StepsLeft = a - 1
					F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
					b = m.M
					a = m.StepsLeft
					q = c + 16
					if q != f+j {
						c = q
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, n, o, p, q, r, s, i, c, j, t, u int32
	var v, k, w, x, y, z, A, B, C, D, E, l int32
	_, _, _, _, _, _ = p, s, v, y, B, E
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		f = e << 3
		g = 8
		h = f - g
		if h&g == 0 {
			n = *(*int32)(unsafe.Add(b, uint32(l1)))
			o = *(*int32)(unsafe.Add(b, uint32(n)+24))
			m.StepsLeft = a - 1
			p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8537679)
			b = m.M
			a = m.StepsLeft
			q = *(*int32)(unsafe.Add(b, uint32(l1)))
			r = *(*int32)(unsafe.Add(b, uint32(q)+24))
			m.StepsLeft = a - 1
			s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+4, 8538488)
			b = m.M
			a = m.StepsLeft
			i = d + 8
		} else {
			i = d
		}
		if h == 0 {
		} else {
			c = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				j = 8537679
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+24))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, j)
				b = m.M
				a = m.StepsLeft
				k = 8538488
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+24))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, k)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+24))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, j)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+24))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, k)
				b = m.M
				a = m.StepsLeft
				l = c + 16
				if l != d+f {
					c = l
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p int32
	_, _, _, _, _ = s, v, y, B, E
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+12))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+12))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+12))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+12))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+12))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f int64
	var g, h, k, i int32
	var l, a, j, d float64
	c = *(*int64)(unsafe.Add(e, uint32(l1)))
	f = c & -4294967296
	if f == -541165879296 {
		goto c
	}
	if uint64(c) < 18446743528248705024 {
		goto d
	}
	if f != -489626271744 {
		goto b
	}
	g = *(*int32)(unsafe.Add(e, uint32(base.I32_wrap_i64(c))))
	if g&2048 == 0 {
		goto b
	}
	d = base.F64_convert_i32_u(int32(uint32(g) >> 16))
a:
	*(*float64)(unsafe.Add(e, uint32(l2))) = d
	i = 1
e:
	m.StepsLeft = b
	return i
c:
	d = base.F64_convert_i32_s(base.I32_wrap_i64(c))
	goto a
d:
	a = base.F64_reinterpret_i64(c)
f:
	if base.F64_eq(a, float64(0)) != 0 {
		d = float64(0)
		goto a
	}
	if base.F64_eq(a, a) != 0 {
		goto g
	}
	j = float64(0)
h:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		d = j
		goto a
	}
	d = base.F64_add(base.F64_trunc(a), float64(0))
	goto a
b:
	h = 0
	m.StepsLeft = b - 1
	k = Fn1672(m, l0, l1, l2)
	e = m.M
	b = m.StepsLeft
	if k == h {
		i = h
		goto e
	}
	l = *(*float64)(unsafe.Add(e, uint32(l2)))
	a = l
	goto f
g:
	j = a
	goto h
}
func Fn2023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, f, K, c, g, L, k, s, N, t, u, O, l int32
	var P, h, v, n, w, x, Q, R, y, S, T, U, V, d, W, o int32
	var z, A, X, B, Y, p, C, D, Z, aa, E, F, ab, i, q, G int32
	var ac, r, ad, e, ae int32
	j = l1
	if uint32(j&65535) <= 255 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1312)))
	if K != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ad = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = ad
c:
	if e == 0 {
		goto g
	}
	ae = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ae))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	m.StepsLeft = b
	return e
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	J = *(*int32)(unsafe.Add(a, uint32(I+j&255<<2)+uint32(_consts[36])))
	m.StepsLeft = b
	return J
f:
	c = f + 1448
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	s = k + 24
	if uint32(s) <= uint32(L) {
		goto h
	}
	l = 2
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	v = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if v == 99 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, T+832, v)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(P+U))))
	if V != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	z = o + 8
	A = o + 24
	if uint32(A) <= uint32(W) {
		goto j
	}
	m.StepsLeft = b - 1
	Y = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if Y != 99 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	C = p + 8
	D = p + 24
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Z) < uint32(D) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = l | c
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	if E != 200 {
		i = C
		goto b
	}
	F = C
k:
	q = d
	G = F
l:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = c
	r = G
d:
	e = r
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = c | 2
	N = *(*int32)(unsafe.Add(a, uint32(f)+1464))
	t = N + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1464)) = t
	u = k + 8
	if t != 200 {
		e = u
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+1456)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = c
	e = u
	goto c
b:
	r = i
	goto d
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	w = n + 8
	x = n + 24
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(Q) < uint32(x) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = l | c
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = R + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	if y != 200 {
		i = w
		goto b
	}
	q = h
	G = w
	goto l
m:
	r = 0
	goto d
a:
	m.StepsLeft = b - 1
	ab = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	i = ab
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(o))) = l | c
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = X + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	if B == 200 {
		F = z
		goto k
	}
	i = z
	goto b
g:
	m.StepsLeft = b
	return 0
}
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e, v int64
	_, _, _, _ = h, n, q, t
	d = m.G0
	c = d + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if j == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(c)+24))
		v = *(*int64)(unsafe.Add(a, uint32(c)+48))
		if e == v {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, l2)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, e, q, f, r, g, h, s, i, j, k, d, t int32
	var u, v, w, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn1018(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(c-5) < 4294967294 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 77 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	e = p - 48
	if 9 < uint32(e&255) {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	f = q - 48
	if 9 < uint32(f&255) {
		goto a
	}
	if c != 4 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if r != 76 {
		goto a
	}
d:
	g = f + e*10
	h = 255
	s = base.B2i32(c == 4)
	i = g & h
	j = 0
	if base.B2i32(243 <= uint32((g-14)&h))&base.B2i32(s&base.B2i32(i == 13) == j) == j {
		goto a
	}
	if c == 4 {
		goto e
	}
	k = 0
f:
	d = k + i
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+236))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = base.B2i32(13 < uint32(d))
	if 13 < uint32(d) {
		goto g
	}
	l = -1
h:
	m.StepsLeft = a - 1
	Fn8970(m, l0, 2, d+l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn8970(m, l0, 22, w)
	b = m.M
	a = m.StepsLeft
	goto c
e:
	k = 13
	goto f
g:
	l = -14
	goto h
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, d, e, l, n, o, p, f, g, q, r, h, s int32
	var t, u, v int32
	var w int64
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w | -498216206336
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = b + 28
	e = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, e, d, l4)
	a = m.M
	c = m.StepsLeft
	h = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	m.G0 = b + 32
	m.StepsLeft = c
	return h
a:
	m.StepsLeft = c - 1
	r = Fn6978(m, l0, l1, e, d, l4)
	a = m.M
	c = m.StepsLeft
	h = r
	goto b
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, q, d, k, B, C, D, r, E, e, s, F, l, t, c, g int32
	var f, h, G, n, H, I, J, K, L, N, O, P, Q, R, i, o int32
	var S, u, v, T, p, U, V, w, W, x, X, Y, y, j int32
	var Z, z int64
	A = m.G0
	q = 16
	d = A - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + q
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(Z == -506806140923))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(k)+72))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+920))
	if D != 0 {
		goto c
	}
	r = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	m.StepsLeft = b - 1
	s = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if s == r {
		goto d
	}
	c = s
e:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 42949672960
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	m.StepsLeft = b - 1
	Fn2303(m, c+100, e+12)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if f == g {
		goto a
	}
	h = f & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if H == 0 {
		goto a
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if J == 1 {
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, P, f, R)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = -1
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	m.StepsLeft = b - 1
	Fn2303(m, c+116, e+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	o = c
h:
	m.G0 = e + 16
	if o == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+72))
	u = *(*int32)(unsafe.Add(a, uint32(S+56)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+920))
	*(*int32)(unsafe.Add(a, uint32(u)+920)) = o
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn6637(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
c:
	p = 0
	U = *(*int32)(unsafe.Add(a, uint32(k)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	w = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if w == p {
		j = p
		goto b
	}
	m.StepsLeft = b - 1
	W = Fn2301(m, l0, d+4, 8457377)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		j = p
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	if x != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	y = Y
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(y) | -489626271744
	j = 1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	l = 0
	m.StepsLeft = b - 1
	t = Fn5610(m, F, l, 128, l, l0)
	a = m.M
	b = m.StepsLeft
	if t == l {
		o = r
		goto h
	}
	c = t
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto a
	}
	goto g
i:
	j = 0
	goto b
j:
	y = x
	goto k
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, r, d, j, s, k, e, n, f, t, o, p, g, u int32
	var q, c int32
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l&16 == 0 {
		goto c
	}
	d = h
	j = l
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if j&64 != 0 {
		goto e
	}
	k = s
f:
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if j&1024 != 0 {
		goto g
	}
	p = -1
	if e == 0 {
		c = p
		goto a
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(g+k))))
	if u == 36 {
		goto i
	}
	q = g + 2
	if e<<1 != q {
		g = q
		goto h
	}
	c = p
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(c) | -541165879296
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	i = Fn5955(m, h, l0)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		r = *(*int32)(unsafe.Add(b, uint32(i)))
		d = i
		j = r
		goto d
	}
	m.StepsLeft = a
	return 0
e:
	k = d + 8
	goto f
g:
	n = -1
	if e == 0 {
		c = n
		goto a
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f+k))))
	if t == 36 {
		goto k
	}
	o = f + 1
	if e != o {
		f = o
		goto j
	}
	c = n
	goto a
k:
	c = f
	goto a
i:
	c = g >> 1
	goto a
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, c, e, f, d, n, o, p, q, h, i int32
	var j, k int64
	l = m.G0
	g = 16
	c = l - g
	m.G0 = c
	if l1 != 0 {
		e = l2 + g
	} else {
		e = 8637704
	}
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	k = j & -4294967296
	if k != -485331304448 {
		m.StepsLeft = b - 1
		f = Fn6416(m, l0, 1, e, 25355324)
		a = m.M
		b = m.StepsLeft
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8479331
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			m.StepsLeft = b - 1
			Fn11038(m, l0, 53, c, 3)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	} else {
		d = base.I32_wrap_i64(j)
		n = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if n == -2 {
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			p = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+32))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
			if q == 1 {
				h = d
			} else {
				h = o
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			m.StepsLeft = b - 1
			Fn3402(m, l0, i)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -489626271744
		} else {
			*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(k == -485331304448)
}
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, d, e, p, q, f, g, h, i, j, c, r, s, k, l int32
	var t int32
	n = 1
	if l1 != n {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 1 {
		k = n
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	if 1073741823 < uint32(g) {
		goto e
	}
	h = 1
	i = g << (uint(h) % 32)
	j = f
	c = i | base.B2i32(i != h<<(uint(0-base.I32_clz(i-h))%32))
b:
	m.StepsLeft = a - 1
	r = Fn1064(m, j, c)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	s = 1
g:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a - 1
	l = Fn1061(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	m.StepsLeft = a
	return 1
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = o + l1
	if base.B2i32(uint32(d) < uint32(o))|base.B2i32(1073741823 < uint32(d)) != 0 {
		s = 0
		goto g
	}
	e = 1
	p = e << (uint(0-base.I32_clz(d-e)) % 32)
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q != e {
		j = q
		c = p
		goto b
	}
	k = p
	goto a
d:
	j = f
	c = 1
	goto b
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, l, int32(1), t)
	goto j
}
func Fn2612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, i, c, u, j, v, k, d, q, w, f, e, r, l, g, s int32
	var n, t, o, x, h int32
	p = 0
	if 2147483631 < uint32(l1) {
		h = p
	} else {
		i = l1 + 16
		m.StepsLeft = b - 1
		c = Fn1061(m, i)
		a = m.M
		b = m.StepsLeft
		if c == 0 {
			h = p
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + c
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
			u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			j = u + i
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
			v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			if uint32(v) < uint32(j) {
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if k != 0 {
				d = *(*int32)(unsafe.Add(a, uint32(k)))
				*(*int32)(unsafe.Add(a, uint32(k))) = c
				if d != 0 {
					if d != 0 {
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
						q = *(*int32)(unsafe.Add(a, uint32(d)))
						*(*int32)(unsafe.Add(a, uint32(d))) = 0
						if q != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, q)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, d)
						a = m.M
						b = m.StepsLeft
					} else {
					}
				} else {
				}
				w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				l = w
			} else {
				f = l0 + 8
				e = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(f))) = c
				if e == 0 {
					l = f
				} else {
					if e != 0 {
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
						r = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(e))) = 0
						if r != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, r)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, e)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					l = f
				}
			}
			g = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
			s = 0
			n = *(*int32)(unsafe.Add(a, uint32(g)+4))
			t = (s-n)&7 + n
			o = l1 + t
			x = *(*int32)(unsafe.Add(a, uint32(g)+8))
			if base.B2i32(uint32(x) < uint32(o))|base.B2i32(uint32(o) < uint32(n)) != 0 {
				h = s
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
				h = t
			}
		}
	}
	m.StepsLeft = b
	return h
}
func Fn2626(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, j, n, d, o, p, e, f, g, h, q, r, i, s, t, b int32
	var u, k, v, w int32
	var x int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = *(*int64)(unsafe.Add(a, uint32(l0+l<<5+628)))
	if l1 == 536870925 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(o) <= 23 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 24
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(q) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	r = Fn2611(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = r
f:
	if i != 0 {
		b = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(t)
	m.StepsLeft = c
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = n + 1
	goto d
b:
	u = 1030
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(u)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = x
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	w = v & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
	m.StepsLeft = c
	return b
e:
	m.StepsLeft = c - 1
	p = Fn2612(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = p
	goto f
}
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, l, d, n, o, e, f, g, h, p, q, i, r, s, b, t int32
	var u, v, k int32
	var w int64
	if l1 == 536870925 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(n) <= 23 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 24
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(p) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	q = Fn2611(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = q
f:
	if i != 0 {
		b = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+73)) = uint8(s)
	m.StepsLeft = c
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = l + 1
	goto d
b:
	t = 1030
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	v = u & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(v)
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = w
	m.StepsLeft = c
	return b
e:
	m.StepsLeft = c - 1
	o = Fn2612(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = o
	goto f
}
func Fn2637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, g, n, h, o, p, q, r, s, t, u, v, w, x int32
	var d, i, j, k, y, z, A, B, c int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch l {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	d = v + (w - x)
e:
	i = 1
	j = 952
	k = l0 + j
	m.StepsLeft = b - 1
	y = Fn11131(m, k, l1, d, j, 928)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		c = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	if z != A {
		c = i
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn3264(m, k, l1, d)
	a = m.M
	b = m.StepsLeft
	c = B
a:
	m.StepsLeft = b
	return c
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = u
	goto e
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+784))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return 1
c:
	e = 1
	f = 952
	g = l0 + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h = *(*int32)(unsafe.Add(a, uint32(l0+n<<5+628)))
	m.StepsLeft = b - 1
	o = Fn11131(m, g, l1, h, f, 928)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	if p != q {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3264(m, g, l1, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return r
}
func Fn2640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, i, j, k, l, n, c, o, p, q, r, s, d, t int32
	var g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	d = *(*int32)(unsafe.Add(a, uint32(s+e<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e - 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if t == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
a:
	base.MemoryFill(m, d, int32(0), int32(393))
	m.StepsLeft = b
	return d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i) < uint32(f) {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(k) < uint32(f) {
		goto g
	}
b:
	m.StepsLeft = b - 1
	c = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		base.MemoryFill(m, c, int32(0), int32(400))
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(o+p<<2))) = c
		q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + 1
		m.StepsLeft = b
		return c
	}
c:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(r)
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	j = Fn11123(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	n = Fn11123(m, l0+140, f-l, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, e, o, p, q, g, h, i, r, j, k, s, t, l int32
	var u, f int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn2649(m, l0, c, l1, 1, c, c)
	a = m.M
	b = m.StepsLeft
	if e == c {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e + 12
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q + 1
	g = l0 + 948
	h = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn3324(m, g, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		f = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	l = t
c:
	if l&255 != 14 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn3326(m, g, 96, l3)
	a = m.M
	b = m.StepsLeft
	f = u
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = h - i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = (r + i) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(k)
	l = k
	goto c
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	goto a
}
func Fn2672(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, l, n, o, d, p, q, e, f, g, h, r, s, i, t, u int32
	var c, v, w, x, k int32
	var y, z int64
	j = l0 + 628
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(j+l<<5))))
	m.StepsLeft = b - 1
	n = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto c
	}
	k = 0
d:
	m.StepsLeft = b
	return k
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = *(*int64)(unsafe.Add(a, uint32(j+o<<5)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(p) <= 15 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(r) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, d, 16)
	a = m.M
	b = m.StepsLeft
	i = s
f:
	if i != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(u)
	m.StepsLeft = b
	return 0
b:
	v = 1072
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	x = w & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = z&-4294967296 | y
	k = c
	goto d
e:
	m.StepsLeft = b - 1
	q = Fn2612(m, d, 16)
	a = m.M
	b = m.StepsLeft
	i = q
	goto f
}
func Fn2723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, n, o, p, q, d, r, s, g, t, u, v, h, w int32
	var x, e, y, i, j, z, A, k, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if l != 1 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if n&4 == 0 {
		d = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if o&7 != 1 {
		d = c
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+164)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = q
a:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if g == t {
		goto b
	}
	h = g
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(w+h<<2))) = s
	x = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = x + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j&4096 != 0 {
		goto d
	}
	k = j
e:
	if k&2048 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	u = Fn11120(m, l1+116, 8)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		h = v
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z | 4096
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B | 2048
	goto g
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, i, o, p, q, r, s, t, d, j, g, k, e, f, u int32
	var v, l, w, h int32
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	i = c + 4
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		r = *(*int32)(unsafe.Add(b, uint32(l0)))
		s = *(*int32)(unsafe.Add(b, uint32(r)+8))
		m.StepsLeft = a - 1
		t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn6544(m, t, i, l1, l3, l4)
		b = m.M
		a = m.StepsLeft
		d = 0
	} else {
		d = l1
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	if j != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if d != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		k = *(*int32)(unsafe.Add(b, uint32(d)+4))
		if k != 0 {
			e = g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				f = *(*int32)(unsafe.Add(b, uint32(e)))
				*(*int32)(unsafe.Add(b, uint32(e))) = 0
				if f != 0 {
					u = int32(*(*uint8)(unsafe.Add(b, uint32(f)+28)))
					if u&1 != 0 {
						v = *(*int32)(unsafe.Add(b, uint32(f)))
						m.StepsLeft = a - 1
						Fn1062(m, v)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					m.StepsLeft = a - 1
					Fn1062(m, f)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				l = e + 4
				if uint32(l) < uint32(g+k<<2) {
					e = l
					continue
				}
				break
				break
			}
			w = *(*int32)(unsafe.Add(b, uint32(d)))
			h = w
		} else {
			h = g
		}
		if d+12 != h {
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return
}
func Fn2774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, g, n, h, o, p, q, r, s, t, u, v, w, x int32
	var d, i, j, k, y, z, A, B, c int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch l {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	d = v + (w - x)
e:
	i = 1
	j = 940
	k = l0 + j
	m.StepsLeft = b - 1
	y = Fn11131(m, k, l1, d, j, 916)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		c = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	if z != A {
		c = i
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn3264(m, k, l1, d)
	a = m.M
	b = m.StepsLeft
	c = B
a:
	m.StepsLeft = b
	return c
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = u
	goto e
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+784))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return 1
c:
	e = 1
	f = 940
	g = l0 + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h = *(*int32)(unsafe.Add(a, uint32(l0+n<<5+628)))
	m.StepsLeft = b - 1
	o = Fn11131(m, g, l1, h, f, 916)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	if p != q {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3264(m, g, l1, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return r
}
func Fn2797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, c, s, t, u, v, d, i, e, w, x, j, k, h, l int32
	var n, o, p, y, q, f int32
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	t = *(*int32)(unsafe.Add(b, uint32(l0+s<<5+628)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	u = Fn2809(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	if u == g {
		f = g
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(v)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
e:
	p = 0
	m.StepsLeft = a - 1
	Fn2623(m, l0, t, 295, p)
	b = m.M
	a = m.StepsLeft
	f = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	y = Fn2784(m, l0)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto f
	}
	q = 0
g:
	f = q
	goto a
c:
	if d != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = a - 1
	Fn11114(m, l0, 238, k, 1)
	b = m.M
	a = m.StepsLeft
	f = k
	goto a
h:
	e = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w == 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j != 0 {
		e = j
		goto j
	}
	goto i
k:
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if x == i {
		goto b
	}
	goto l
d:
	h = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if int32(1)<<(uint(l)%32)&212488 != 0 {
		goto n
	}
	n = 0
o:
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if o != 0 {
		h = o
		goto m
	}
	goto e
n:
	n = base.B2i32(uint32(l) <= 17)
	goto o
f:
	q = 5
	goto g
}
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, f, g, p, h, i, q, r, j, k, s, t, u int32
	var l, e int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = b - 1
	o = Fn2780(m, l0, c, l2, 1, c)
	a = m.M
	b = m.StepsLeft
	if o == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn3341(m, l0+936, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		e = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	j = r
c:
	if j&255 != 12 {
		goto d
	}
	if l1 == 35 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
	l = 23
h:
	e = l
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f - g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h = (p + g) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(i)
	j = i
	goto c
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 181, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = c
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464383
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, d, 1)
	a = m.M
	b = m.StepsLeft
	e = c
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+33)))
	if t&2 == 0 {
		goto i
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(u)
	goto f
g:
	l = 24
	goto h
}
func Fn2837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, e, o, p, q, g, h, i, r, j, k, s, t, l int32
	var u, f int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn2838(m, l0, c, l1, 1, c, c)
	a = m.M
	b = m.StepsLeft
	if e == c {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e + 12
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q + 1
	g = l0 + 948
	h = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn3351(m, g, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		f = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	l = t
c:
	if l&255 != 14 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn3353(m, g, 96, l3)
	a = m.M
	b = m.StepsLeft
	f = u
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = h - i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = (r + i) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(k)
	l = k
	goto c
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	goto a
}
func Fn2860(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, l, n, o, d, p, q, e, f, g, h, r, s, i, t, u int32
	var c, v, w, x, k int32
	var y, z int64
	j = l0 + 628
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(j+l<<5))))
	m.StepsLeft = b - 1
	n = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto c
	}
	k = 0
d:
	m.StepsLeft = b
	return k
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = *(*int64)(unsafe.Add(a, uint32(j+o<<5)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(p) <= 15 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(r) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, d, 16)
	a = m.M
	b = m.StepsLeft
	i = s
f:
	if i != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(u)
	m.StepsLeft = b
	return 0
b:
	v = 1072
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	x = w & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = z&-4294967296 | y
	k = c
	goto d
e:
	m.StepsLeft = b - 1
	q = Fn2612(m, d, 16)
	a = m.M
	b = m.StepsLeft
	i = q
	goto f
}
func Fn2923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, c, s, t, u, v, d, i, e, w, x, j, k, h, l int32
	var n, o, p, y, q, f int32
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	t = *(*int32)(unsafe.Add(b, uint32(l0+s<<5+628)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	u = Fn2933(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	if u == g {
		f = g
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(v)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
e:
	p = 0
	m.StepsLeft = a - 1
	Fn2623(m, l0, t, 295, p)
	b = m.M
	a = m.StepsLeft
	f = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	y = Fn2910(m, l0)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto f
	}
	q = 0
g:
	f = q
	goto a
c:
	if d != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = a - 1
	Fn11114(m, l0, 238, k, 1)
	b = m.M
	a = m.StepsLeft
	f = k
	goto a
h:
	e = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w == 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j != 0 {
		e = j
		goto j
	}
	goto i
k:
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if x == i {
		goto b
	}
	goto l
d:
	h = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if int32(1)<<(uint(l)%32)&212488 != 0 {
		goto n
	}
	n = 0
o:
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if o != 0 {
		h = o
		goto m
	}
	goto e
n:
	n = base.B2i32(uint32(l) <= 17)
	goto o
f:
	q = 5
	goto g
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, f, g, p, h, i, q, r, j, k, s, t, u int32
	var l, e int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = b - 1
	o = Fn2906(m, l0, c, l2, 1, c)
	a = m.M
	b = m.StepsLeft
	if o == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn3359(m, l0+936, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		e = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	j = r
c:
	if j&255 != 12 {
		goto d
	}
	if l1 == 35 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
	l = 23
h:
	e = l
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f - g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h = (p + g) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(i)
	j = i
	goto c
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 181, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = c
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464383
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, d, 1)
	a = m.M
	b = m.StepsLeft
	e = c
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+33)))
	if t&2 == 0 {
		goto i
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(u)
	goto f
g:
	l = 24
	goto h
}
func Fn2956(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, u, v, f, l, g, n, w, h, x, y, i, o, z int32
	var p, A, q, r, s, B, C, d, D, E, e, F int32
	var t int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	f = j - 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(f) < uint32(l) {
		goto c
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	D = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = D
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+80))
	m.StepsLeft = b
	return v
d:
	E = m.G0
	e = E - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b - 1
	F = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+76))
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	t = *(*int64)(unsafe.Add(a, uint32(w+f<<3)))
	h = base.I32_wrap_i64(t)
	if uint32(n) <= uint32(h) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+80))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+h*20)+18)))
	if y&4 == 0 {
		goto e
	}
	q = g
	r = n
f:
	s = base.I32_wrap_i64(int64(uint64(t) >> 32))
	if uint32(r) <= uint32(s) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+80))
	m.StepsLeft = b
	return B + s*20
e:
	i = h - 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(o) <= uint32(i) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+i<<2)))))
	A = *(*int32)(unsafe.Add(a, uint32(p)+76))
	q = p
	r = A
	goto f
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, e, k, d, f, g, l, n, o, p, q, r, h, s int32
	i = m.G0
	b = i - 48
	m.G0 = b
	if l1 != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	if j == 0 {
		goto b
	}
	e = l0 + 440
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = b + 20
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = c - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, d, g, b+8)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if !(3 <= uint32(s)) {
		m.G0 = b + 48
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = l1 + 4
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6544(m, r, g, 0, l2, b+16)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
	goto g
}
func Fn2968(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, n, o, p, e, f, g, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if d != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+368))
		n = *(*int32)(unsafe.Add(a, uint32(c)+140))
		o = *(*int32)(unsafe.Add(a, uint32(c)+144))
		*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = d
		p = *(*int32)(unsafe.Add(a, uint32(c)+144))
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if e != l0+328 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if f != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if g != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if h != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if i != 16 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if j != 16 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if k != l0+108 {
		m.StepsLeft = b - 1
		Fn1062(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != l0+28 {
		m.StepsLeft = b - 1
		Fn1062(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, d, q, r, s, i, t, u, v, e, w, x, y, z, A int32
	var B, f, C, D, E, g, F, G, j, H, k, l, I, J, K, L int32
	var n, o, h int32
	_, _, _ = u, x, C
	p = m.G0
	b = p - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		q = 8502797
		r = 0
		s = b + 4
		i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if uint32(t) <= uint32(i) {
			m.StepsLeft = c - 1
			Fn5250(m, d)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		u = 4
		v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
		e = v + i*40
		w = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(q))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(r))
		x = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(s))
		y = 917505
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(y))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(w))
		z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
		A = z + 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(A))
	} else {
	}
	m.StepsLeft = c - 1
	B = Fn3236(m, l0, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		C = 8
		D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
		E = D - 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(E))
	} else {
	}
	g = 0
	if B == g {
		h = g
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		m.StepsLeft = c - 1
		G = Fn6904(m, F, l0)
		a = m.M
		c = m.StepsLeft
		if G == 0 {
			h = g
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			H = *(*int32)(unsafe.Add(a, uint32(l3)))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 4
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
			k = l0 + 16
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
			if I|J == 0 {
				m.StepsLeft = c - 1
				Fn2504(m, l0, b+12)
				a = m.M
				c = m.StepsLeft
				K = *(*int32)(unsafe.Add(a, uint32(b)+4))
				L = *(*int32)(unsafe.Add(a, uint32(b)+8))
				n = L
				o = K
			} else {
				n = j
				o = k
			}
			*(*int32)(unsafe.Add(a, uint32(o))) = n
			h = 1
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return h
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, j, k, l, n, o, p, h, q, r, i, s int32
	var t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if c == -1 {
		goto a
	}
	f = c + 5
	if f < c {
		goto b
	}
	if e != f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 1
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = d + 5
	if g < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(n-d) <= 4 {
		goto d
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 151
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(r)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(s) < uint32(i) {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(t+d)+1)) = l
	m.StepsLeft = b
	return 1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+74)) = uint8(k)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	o = Fn11124(m, l0+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = p + 5
		goto e
	}
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	goto g
}
func Fn3037(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, e, f, g, r, s, t, h, k, u, v, i, l, w, x int32
	var n, o, p, y, j, z, c, A int32
	d = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch q - d {
	case 0:
		goto b
	case 1:
		j = d
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	A = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = A
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return j
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if uint32(r) <= uint32(e) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+80))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+e*20)+18)))
	if t&4 == 0 {
		goto f
	}
	i = g
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if uint32(w) <= uint32(l) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+104))
	n = x + l*20
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if int32(1)<<(uint(o)%32)&12800 != 0 {
		goto h
	}
	p = 0
i:
	if p != 0 {
		j = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	j = int32(uint32(y&2) >> 1)
	goto a
f:
	h = e - 1
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(k) <= uint32(h) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+h<<2)))))
	i = v
	goto g
h:
	p = base.B2i32(uint32(o) <= 13)
	goto i
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, j, k, l, n, o, f, p, q, r, g, h int32
	var d int64
	e = m.G0
	b = e + -64
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if i != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + -52
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	f = 25396552
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	m.StepsLeft = c - 1
	p = Fn3236(m, l0, l1, l2, e+-44)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto e
	}
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return p
g:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if uint32(n) <= uint32(j) {
		goto g
	}
	goto b
c:
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto d
e:
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
	goto f
}
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, p, i, j, k, q, l, e, r, s, t, n, f, u, v int32
	var w, x, y, c, z, o, A, d, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+400))
	h = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if uint32(l2) < uint32(h) {
		goto a
	}
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	z = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	B = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = B
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(g)+152))
	i = p + l2*20
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if uint32(j) <= 13 {
		goto c
	}
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	l = int32(uint32(q&2) >> 1)
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if r == e {
		goto f
	}
	n = e
g:
	f = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+320)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	*(*int32)(unsafe.Add(a, uint32(u+f<<2-4))) = l2 | 1610612736
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+364)))
	if v == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
c:
	k = 1
	if k<<(uint(j)%32)&12800 != 0 {
		l = k
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	s = Fn1084(m, l1+312, 1)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+320))
		n = t
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = w
	goto i
}
func Fn3110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, o, i, c, f, j, d, e, p, q, k, r, g, s int32
	var t, u, v int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if l&4 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if h == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
			o = n & 251
			*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(o)
		}
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if j != 0 {
			d = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = 0
				if e != 0 {
					p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
					if p&1 != 0 {
						q = *(*int32)(unsafe.Add(a, uint32(e)))
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				k = d + 4
				if uint32(k) < uint32(f+j<<2) {
					d = k
					continue
				}
				break
				break
			}
			r = *(*int32)(unsafe.Add(a, uint32(c)))
			g = r
		} else {
			g = f
		}
		if c+12 != g {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&1 != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b - 1
		Fn1062(m, t)
		a = m.M
		b = m.StepsLeft
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		v = u & 254
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(v)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return l0
}
func Fn3127(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, t, B, C, D, E, F, G, u, H, I, J, k, K, L int32
	var N, O, l, P, e, Q, n, v, d, o, w, R, S, T, U, V int32
	var x, W, X, Y, p, Z, g, aa, ab, ac, y, ad, f, q, z, ae int32
	var af, ag, ah, ai, A, aj, ak, al, r, s, am, h, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = i + 3
	if t < 0 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(E-i) <= 2 {
		goto d
	}
	u = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = 189
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+184))
	k = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = k
	K = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(K) < uint32(k) {
		goto f
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint16)(unsafe.Add(a, uint32(L+i)+1)) = uint16(D)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if N == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+74)) = uint8(C)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	F = Fn11124(m, c+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(c)+20))
		u = G + 3
		goto e
	}
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = k
	goto g
h:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(O)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(l)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	e = l0 + 16
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if Q == l {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return j
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(n)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(v)
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = o + v
	if w < n {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o == T {
		goto l
	}
	x = w
m:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = 228
	*(*uint8)(unsafe.Add(a, uint32(W+o))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	p = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(Z) < uint32(p) {
		goto n
	}
o:
	g = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ab = Fn3005(m, aa, 29, g, 6)
	a = m.M
	b = m.StepsLeft
	if ab == g {
		h = g
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if ac == 0 {
		goto j
	}
	y = 0
	m.StepsLeft = b - 1
	ad = Fn3129(m, l0+20, y)
	a = m.M
	b = m.StepsLeft
	if ad == y {
		h = g
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = q + 1
	if z < 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q == ag {
		goto q
	}
	A = z
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = 226
	*(*uint8)(unsafe.Add(a, uint32(aj+q))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(f)+184))
	r = 1
	s = al - r
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = s
	am = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(s) <= uint32(am) {
		h = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = s
	h = r
b:
	j = h
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(S)
	j = 0
	goto a
l:
	m.StepsLeft = b - 1
	U = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(d)+20))
		x = V + 1
		goto m
	}
	j = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = p
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+74)) = uint8(af)
	j = 0
	goto a
q:
	m.StepsLeft = b - 1
	ah = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		h = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = ai + 1
	goto r
}
func Fn3220(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, e, f, n, o, p, g, j, q, r, h, k, s, t, u int32
	var v, w, i, x, c, y int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch l {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		i = 12
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	y = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = y
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return i & 255
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	i = w
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if uint32(n) <= uint32(d) {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+80))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+d*20)+18)))
	if p&4 == 0 {
		goto g
	}
	h = f
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if uint32(s) <= uint32(k) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+104))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+k*20)+16)))
	i = u
	goto a
g:
	g = d - 1
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(j) <= uint32(g) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+g<<2)))))
	h = r
	goto h
}
func Fn3235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Y, d, s, Z, f, aa, j, t, u, v, ab, w, ac, ad, g int32
	var k, x, y, z, ae, A, af, ag, h, l, B, C, D, ah, E, ai int32
	var n, F, G, c, o, H, aj, ak, I, J, K, L, N, O, P, Q int32
	var R, S, p, T, al, am, q, U, V, W, an, X int32
	var i, e int64
	r = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = i
	Y = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	d = l0 + 20
	s = 512
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			t = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			u = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = t
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if v != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, v)
				a = m.M
				b = m.StepsLeft
				ab = *(*int32)(unsafe.Add(a, uint32(d)))
				w = ab
			} else {
				w = u
			}
			if w == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, j)
			a = m.M
			b = m.StepsLeft
			ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if ac != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		g = l0 + 28
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			x = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			y = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			z = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if z != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, z)
				a = m.M
				b = m.StepsLeft
				ae = *(*int32)(unsafe.Add(a, uint32(g)))
				A = ae
			} else {
				A = y
			}
			if A == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, k)
			a = m.M
			b = m.StepsLeft
			af = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if af != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag != 0 {
		h = l0 + 36
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			l = *(*int32)(unsafe.Add(a, uint32(h)))
			B = 0
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			C = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = B
			D = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = C
			if D != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, D)
				a = m.M
				b = m.StepsLeft
				ah = *(*int32)(unsafe.Add(a, uint32(h)))
				E = ah
			} else {
				E = C
			}
			if E == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, l)
			a = m.M
			b = m.StepsLeft
			ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
			if ai != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	m.G0 = f + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = F
	e = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)+292))
		if o == 0 {
		} else {
			H = 1
			aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(H)))
			if aj != H {
			} else {
				m.StepsLeft = b - 1
				ak = Fn2132(m, o)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, ak)
				a = m.M
				b = m.StepsLeft
			}
		}
		m.StepsLeft = b - 1
		Fn3245(m, c+288)
		a = m.M
		b = m.StepsLeft
		I = *(*int32)(unsafe.Add(a, uint32(c)+272))
		if I != 4 {
			m.StepsLeft = b - 1
			Fn1062(m, I)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		J = *(*int32)(unsafe.Add(a, uint32(c)+256))
		if J != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, J)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		K = *(*int32)(unsafe.Add(a, uint32(c)+224))
		if K != 16 {
			m.StepsLeft = b - 1
			Fn1062(m, K)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		L = *(*int32)(unsafe.Add(a, uint32(c)+212))
		if L != 16 {
			m.StepsLeft = b - 1
			Fn1062(m, L)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		N = *(*int32)(unsafe.Add(a, uint32(c)+200))
		if N != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, N)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		O = *(*int32)(unsafe.Add(a, uint32(c)+184))
		if O != c+196 {
			m.StepsLeft = b - 1
			Fn1062(m, O)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		P = *(*int32)(unsafe.Add(a, uint32(c)+152))
		if P != c+164 {
			m.StepsLeft = b - 1
			Fn1062(m, P)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
		if Q != c+120 {
			m.StepsLeft = b - 1
			Fn1062(m, Q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		R = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if R != 36 {
			m.StepsLeft = b - 1
			Fn1062(m, R)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		S = *(*int32)(unsafe.Add(a, uint32(c)+64))
		if S != c+76 {
			m.StepsLeft = b - 1
			Fn1062(m, S)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)+60))
		if p == 0 {
		} else {
			T = 1
			al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(T)))
			if al != T {
			} else {
				m.StepsLeft = b - 1
				am = Fn1119(m, p)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, am)
				a = m.M
				b = m.StepsLeft
			}
		}
		q = c + 8
		m.StepsLeft = b - 1
		Fn2610(m, q)
		a = m.M
		b = m.StepsLeft
		U = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		if U != 0 {
			m.StepsLeft = b - 1
			Fn2133(m, U)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		V = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		if V != 0 {
			m.StepsLeft = b - 1
			Fn2133(m, V)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		W = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		if W != 0 {
			m.StepsLeft = b - 1
			Fn2133(m, W)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
		an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		X = an
	} else {
		X = G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, l0, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
}
func Fn3267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, C, ao, D, E, F, ap, G, h, j, k, H, p, aq, f int32
	var I, J, q, ar, K, as, r, L, at, N, s, au, O, P, Q, R int32
	var t, av, S, aw, T, U, V, d, ax, W, ay, u, az, aA, v, aB int32
	var X, i, l, n, Y, w, aC, g, Z, aa, x, aD, ab, aE, y, ac int32
	var aF, ad, z, aG, ae, af, ag, ah, A, aH, ai, aI, aj, ak, al, e int32
	var aJ, am, aK, B, aL, aM, o int32
	an = m.G0
	c = an - 16
	m.G0 = c
	C = l1 - 1114112
	if uint32(C) <= 4293918719 {
		goto j
	}
	ao = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ao)
	D = l1&1023 | -9216
	E = c + 12
k:
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(D)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == ap {
		goto l
	}
	W = F
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint16)(unsafe.Add(a, uint32(ay+W<<(uint(u)%32)))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = aA + u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if uint32(C) < 4293918720 {
		o = u
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB == v {
		goto n
	}
	am = v
o:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = 1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	*(*uint16)(unsafe.Add(a, uint32(aK+am<<(uint(B)%32)))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM + B
	o = B
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
j:
	D = l1
	E = c + 14
	goto k
l:
	G = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == l0+16 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto q
	}
	if 536870911 < uint32(j) {
		goto r
	}
	k = 1
	H = j << 2
	f = j<<(uint(k)%32) | base.B2i32(uint32(k) < uint32(k<<(uint(0-base.I32_clz(H-k))%32)-H))
d:
	if l0+16 == h {
		goto s
	}
	P = 1
	Q = f << (uint(P) % 32)
	m.StepsLeft = b - 1
	R = Fn1064(m, h, Q)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		U = R
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 == 0 {
		goto t
	}
	S = t & -2
	aw = *(*int32)(unsafe.Add(a, uint32(S)+112))
	m.StepsLeft = b - 1
	T = Fn5610(m, aw, 2, Q, h, S)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		U = T
		goto e
	}
	d = 0
a:
	if d == 0 {
		o = G
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = ax
	goto m
r:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto u
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(aq)
	d = 0
	goto a
p:
	f = 64
	goto d
q:
	f = 1
	goto d
u:
	m.StepsLeft = b - 1
	Fn6732(m, p&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
f:
	d = V
	goto a
s:
	I = f << 1
	m.StepsLeft = b - 1
	J = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto v
	}
	N = h
	s = J
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = au << 1
	if O != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	d = 1
	goto a
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto z
	}
	K = q & -2
	as = *(*int32)(unsafe.Add(a, uint32(K)+112))
	r = 0
	m.StepsLeft = b - 1
	L = Fn5610(m, as, r, I, r, K)
	a = m.M
	b = m.StepsLeft
	if L == r {
		V = G
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = at
	s = L
	goto w
z:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(ar)
	d = 0
	goto a
x:
	base.MemoryCopy(m, s, N, O)
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = P
	goto f
t:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(av)
	d = 0
	goto a
n:
	X = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == l0+16 {
		goto A
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto B
	}
	if 536870911 < uint32(l) {
		goto C
	}
	n = 1
	Y = l << 2
	g = l<<(uint(n)%32) | base.B2i32(uint32(n) < uint32(n<<(uint(0-base.I32_clz(Y-n))%32)-Y))
g:
	if l0+16 == i {
		goto D
	}
	af = 1
	ag = g << (uint(af) % 32)
	m.StepsLeft = b - 1
	ah = Fn1064(m, i, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		ak = ah
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A&1 == 0 {
		goto E
	}
	ai = A & -2
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	m.StepsLeft = b - 1
	aj = Fn5610(m, aI, 2, ag, i, ai)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		ak = aj
		goto h
	}
	e = 0
b:
	if e == 0 {
		o = X
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = aJ
	goto o
C:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&1 != 0 {
		goto F
	}
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(aC)
	e = 0
	goto b
A:
	g = 64
	goto g
B:
	g = 1
	goto g
F:
	m.StepsLeft = b - 1
	Fn6732(m, w&-2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
i:
	e = al
	goto b
D:
	Z = g << 1
	m.StepsLeft = b - 1
	aa = Fn1061(m, Z)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto G
	}
	ad = i
	z = aa
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = aG << 1
	if ae != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	e = 1
	goto b
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto K
	}
	ab = x & -2
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	y = 0
	m.StepsLeft = b - 1
	ac = Fn5610(m, aE, y, Z, y, ab)
	a = m.M
	b = m.StepsLeft
	if ac == y {
		al = X
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = aF
	z = ac
	goto H
K:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(aD)
	e = 0
	goto b
I:
	base.MemoryCopy(m, z, ad, ae)
	goto J
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	al = af
	goto i
E:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+73)) = uint8(aH)
	e = 0
	goto b
}
func Fn3286(m *base.Module, l0 int32) {
	g := m.StepsLeft
	a := m.M
	var Q, c, d, h, R, k, S, l, x, n, y, z, A, b, B, e int32
	var C, D, f, T, E, i, o, p, q, F, G, H, I, r, J, K int32
	var s, L, N, t, j, u, U, O, V, W, P, X, v, w int32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(h) <= uint32(d) {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if R != 35 {
		goto a
	}
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = k
	if uint32(k) < uint32(h) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
a:
	m.G0 = c + 16
	m.StepsLeft = g
	return
h:
	l = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l
	if uint32(h) <= uint32(l) {
		goto a
	}
	x = l0 + 88
	n = l
	y = h
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch z - 10 {
	case 0, 3:
		goto a
	default:
	}
	if 0 <= base.I32_extend8_s(z) {
		goto j
	}
	b = c + 8
	B = 0
	e = *(*int32)(unsafe.Add(a, uint32(x)+12))
	C = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(C) <= uint32(e) {
		goto k
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = D & 255
	if 0 <= D {
		goto l
	}
	E = f & 224
	if E == 192 {
		goto m
	}
	if f&240 == 224 {
		goto n
	}
	if f&248 != 240 {
		goto b
	}
	i = 3
	o = 65536
	p = B
	q = 7
d:
	F = e + 1
	if C-F < i {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if -65 < G {
		goto b
	}
	H = f & q
	I = H << 6
	r = I | G&63
	if E == 192 {
		goto o
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < J {
		goto b
	}
	K = r << 6
	s = K | J&63
	if p != 0 {
		goto p
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < L {
		goto b
	}
	N = s << 6
	t = s
	j = N | L&63
	u = N
e:
	if base.B2i32(t&32736 == 864)|base.B2i32(1114111 < uint32(u)) != 0 {
		goto b
	}
	if uint32(o) <= uint32(j) {
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if O == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&-2 == 8232 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = W + O
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = P
	X = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = P
	w = X
r:
	if uint32(v) < uint32(w) {
		n = v
		y = w
		goto i
	}
	goto a
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 33 {
		goto h
	}
	goto g
j:
	A = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = A
	v = A
	w = y
	goto r
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto c
l:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	U = i + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(U)
	goto c
m:
	i = 1
	o = 128
	p = B
	q = 31
	goto d
n:
	i = 2
	o = 2048
	p = 1
	q = 15
	goto d
o:
	t = H
	j = r
	u = I
	goto e
p:
	t = r
	j = s
	u = K
	goto e
}
func Fn3384(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, K, at, L, au, h, av, y, N, O, P, aw, Q, ax, ay int32
	var i, z, R, S, T, az, U, aA, aB, j, A, V, W, X, aC, Y int32
	var aD, B, c, aE, k, aF, l, Z, aa, ab, aG, ac, aH, aI, aJ, aK int32
	var n, o, ad, ae, af, aL, ag, aM, aN, aO, aP, p, q, ah, ai, aj int32
	var aQ, ak, aR, aS, aT, e, al, f, am, g, an, ao, C, r, aU, D int32
	var s, t, E, u, v, aV, F, aW, G, w, ap, aq, x, aX, ar, as int32
	var H int32
	var I int64
	_ = aV
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		C = J
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	at = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	L = 8192
	au = m.G0
	h = au - 16
	m.G0 = h
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != 0 {
		goto d
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aB != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	m.G0 = h + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if c == 0 {
		C = d
		goto a
	}
	aE = m.G0
	k = aE - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aF != 0 {
		goto e
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK != 0 {
		goto n
	}
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aP != 0 {
		goto p
	}
q:
	m.G0 = k + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if e != 0 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if f != 0 {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if g != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		C = ao
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aU == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8615460
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b
	return K
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if P != 0 {
		goto y
	}
	Q = O
z:
	if Q == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, y)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax != 0 {
		goto d
	}
	goto h
y:
	m.StepsLeft = b - 1
	Fn2133(m, P)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aw
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto B
i:
	i = d + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if T != 0 {
		goto D
	}
	U = S
E:
	if U == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, z)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA != 0 {
		goto C
	}
	goto j
D:
	m.StepsLeft = b - 1
	Fn2133(m, T)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	U = az
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto G
k:
	j = d + 16
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if X != 0 {
		goto I
	}
	Y = W
J:
	if Y == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, A)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD != 0 {
		goto H
	}
	goto l
I:
	m.StepsLeft = b - 1
	Fn2133(m, X)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = aC
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto L
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if ab != 0 {
		goto M
	}
	ac = aa
N:
	if ac == 0 {
		goto O
	}
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH + (l - aI)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, l)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aJ != 0 {
		goto e
	}
	goto m
M:
	m.StepsLeft = b - 1
	Fn2133(m, ab)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aG
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto P
n:
	n = c + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if af != 0 {
		goto R
	}
	ag = ae
S:
	if ag == 0 {
		goto T
	}
U:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM + (o - aN)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, o)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto Q
	}
	goto o
R:
	m.StepsLeft = b - 1
	Fn2133(m, af)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = aL
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto U
p:
	p = c + 16
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if aj != 0 {
		goto W
	}
	ak = ai
X:
	if ak == 0 {
		goto Y
	}
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aR + (q - aS)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, q)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aT != 0 {
		goto V
	}
	goto q
W:
	m.StepsLeft = b - 1
	Fn2133(m, aj)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = aQ
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto Z
r:
	if e != 0 {
		goto aa
	}
ab:
	goto s
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if al != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2133(m, al)
	a = m.M
	b = m.StepsLeft
	goto ad
t:
	if f != 0 {
		goto ae
	}
af:
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if am != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2133(m, am)
	a = m.M
	b = m.StepsLeft
	goto ah
v:
	if g != 0 {
		goto ai
	}
aj:
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if an != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2133(m, an)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto am
c:
	m.StepsLeft = b - 1
	Fn2610(m, H)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		H = w
		goto c
	}
	aq = 0
	x = ap
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ar = aX + (aq - x) - 16
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as != 0 {
		aq = ar
		x = as
		goto an
	}
	if ar == 0 {
		H = w
		goto c
	}
	m.StepsLeft = b - 1
	Fn3386(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D == 0 {
		H = r
		goto c
	}
	s = D + 16
	t = D
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(E == 0)&base.B2i32(uint32(u) <= uint32(s)) != 0 {
		goto f
	}
	v = (0-s)&7 + s
	aV = base.B2i32(uint32(u) < uint32(v+72))
	if uint32(u) < uint32(v+72) {
		goto ap
	}
	F = v
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 25952916
	if uint32(u) < uint32(v+72) {
		goto ar
	}
	G = t
as:
	if G != 0 {
		s = F + 72
		t = G
		goto ao
	}
	goto f
ap:
	F = E + 16
	goto aq
ar:
	G = E
	goto as
}
func Fn3385(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, u, o, p, v, q, r, ac, w, ad, x, d, A, B, s int32
	var ae, C, D, af, y, E, t, F, ag, G, z, H, I, J, ah, ai int32
	var e, f, K, L, N, aj, O, ak, al, am, c, an, g, ao, h, P int32
	var Q, R, ap, S, aq, ar, as, at, i, j, T, U, V, au, W, av int32
	var aw, ax, ay, k, l, X, Y, Z, az, aa, aA, aB, aC int32
	_ = ac
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8615460
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
b:
	an = m.G0
	g = an - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao != 0 {
		goto d
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at != 0 {
		goto h
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ay != 0 {
		goto j
	}
k:
	m.G0 = g + 16
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		c = d
		goto b
	}
	B = 0
	s = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	C = ae + (B - s) - 16
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if D != 0 {
		B = C
		s = D
		goto l
	}
	if C == 0 {
		c = d
		goto b
	}
	af = m.G0
	y = af - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != 0 {
		goto o
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai != 0 {
		goto q
	}
r:
	m.G0 = y + 16
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		c = n
		goto b
	}
	o = u + 16
	p = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if base.B2i32(v == 0)&base.B2i32(uint32(q) <= uint32(o)) != 0 {
		goto e
	}
	r = (0-o)&7 + o
	ac = base.B2i32(uint32(q) < uint32(r+72))
	if uint32(q) < uint32(r+72) {
		goto t
	}
	w = r
u:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 25952916
	if uint32(q) < uint32(r+72) {
		goto v
	}
	x = p
w:
	if x != 0 {
		o = w + 72
		p = x
		goto s
	}
	goto e
t:
	w = v + 16
	goto u
v:
	x = v
	goto w
m:
	t = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + 16
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 0 {
		t = F
		goto x
	}
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != 0 {
		goto y
	}
	I = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	if J == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2133(m, J)
	a = m.M
	b = m.StepsLeft
c:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto p
y:
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = G
	if H == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2133(m, H)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	e = d + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if N != 0 {
		goto A
	}
	O = L
B:
	if O == 0 {
		goto C
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+36))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak + (f - al)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, f)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if am != 0 {
		goto z
	}
	goto r
A:
	m.StepsLeft = b - 1
	Fn2133(m, N)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aj
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto D
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if R != 0 {
		goto E
	}
	S = Q
F:
	if S == 0 {
		goto G
	}
H:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq + (h - ar)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, h)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 0 {
		goto d
	}
	goto g
E:
	m.StepsLeft = b - 1
	Fn2133(m, R)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	S = ap
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto H
h:
	i = c + 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if V != 0 {
		goto J
	}
	W = U
K:
	if W == 0 {
		goto L
	}
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av + (j - aw)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, j)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto I
	}
	goto i
J:
	m.StepsLeft = b - 1
	Fn2133(m, V)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	W = au
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto M
j:
	k = c + 16
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Z != 0 {
		goto O
	}
	aa = Y
P:
	if aa == 0 {
		goto Q
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + (l - aB)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, l)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC != 0 {
		goto N
	}
	goto k
O:
	m.StepsLeft = b - 1
	Fn2133(m, Z)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = az
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto R
}
func Fn3482(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, i, j, g, k, l, n, o, d, p, q, e, r int32
	h = m.G0
	b = h - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+3252))
	if base.B2i32(f == 4)|base.B2i32(f == 35) == 0 {
		goto a
	}
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372036854775807
	m.StepsLeft = c - 1
	Fn3488(m, l0, e, b, 25)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8615565
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612407
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	if i != 6 {
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+3238)) = uint8(q)
		goto b
	}
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j+172)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if g != l {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+112))
	o = *(*int32)(unsafe.Add(a, uint32(n)+968))
	if o != 0 {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372036854775807
	m.StepsLeft = c - 1
	Fn3488(m, l0, d, b, 16)
	a = m.M
	c = m.StepsLeft
	goto c
}
func Fn3529(m *base.Module, l0 int32, l1 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, w, d, i, x, y, z, V, j, W, k, A, X, l, e int32
	var B, Y, C, D, f, Z, E, F, G, H, n, o, p, I, q, aa int32
	var r, g, ab, s, t, ac, J, K, ad, ae, L, af, ag, N, ah, ai int32
	var aj, ak, u, al, am, O, an, ao, P, Q, ap, aq, R, ar, as, S int32
	var at, au, av, aw, v, ax, ay, T, az int32
	_, _, _, _, _, _ = W, ab, al, an, ax, az
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	w = Fn1044(m, c+5352)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto d
	}
	ac = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(ac+J))) = w
	K = 8530256
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	if af < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ag = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = ag
f:
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aj == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ak = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	al = Fn985(m, K, ak, 1, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, u)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	am = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	an = Fn985(m, L, am, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = ai
	*(*int32)(unsafe.Add(a, _consts[15])) = ah
	if base.B2i32(N == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ao = m.G1
	P = 40
	*(*int32)(unsafe.Add(a, uint32(ao+P))) = t
	Q = 8530192
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+P)))
	m.StepsLeft = b - 1
	R = Fn927(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
	if ar < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	as = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	S = as
l:
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if av == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aw = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	ax = Fn985(m, Q, aw, 1, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, v)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	ay = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	az = Fn985(m, R, ay, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = au
	*(*int32)(unsafe.Add(a, _consts[15])) = at
	if base.B2i32(S == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l1 & -4096
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i&2 == 0 {
		goto p
	}
	j = i
q:
	W = base.B2i32(h == 2)
	if h == 2 {
		goto r
	}
	k = 8
s:
	if j&k == 0 {
		goto t
	}
u:
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	B = e & 128
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	C = e & 15
	if C == l {
		o = l
		p = l
		goto a
	}
	D = m.G1
	f = D + 52
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if Z != E&1073741823 {
		s = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = F - 1
	t = 0
v:
	if t != 0 {
		goto j
	}
	m.StepsLeft = b
	return
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)+3456))
	y = i | 2
	if x != 0 {
		goto w
	}
	z = y
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+3456)) = d
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = V
	goto q
w:
	z = int32(uint32(x)>>8)&16777200 | y&15
	goto x
r:
	k = 4
	goto s
t:
	if h == 2 {
		goto y
	}
	A = -9
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j&A | k
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3460)) = uint8(X)
	goto u
y:
	A = -5
	goto z
b:
	t = s
	goto v
a:
	I = c + 5356
A:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(q), base.Ui32(o)))
	if q != aa {
		goto A
	}
	r = 0
	if base.B2i32(C == r)|base.B2i32(B == r) == r {
		goto B
	}
C:
	g = 0
	if base.B2i32(Y == g)&base.B2i32(g <= q) != 0 {
		s = g
		goto b
	}
	ab = base.AtomicNotify(m, I, int32(0), int32(1))
	s = g
	goto b
c:
	if B != 0 {
		goto D
	}
E:
	G = E << 1 & (e << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	if n == D+124 {
		o = G
		p = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n-4))) = H
	o = G
	p = f
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 5368
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = 0
	goto C
e:
	N = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	S = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn3538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, P, Q, p, q, r, s, R, S, t, u, v, T, w, U, V int32
	var i, c, x, d, y, z, W, A, X, B, C, f, g, D, E, Y int32
	var Z, F, aa, G, ab, j, h, H, I, e, k, J, K, L, ac, l int32
	var ad, n, N, ae, O, af, ag int32
	_, _, _ = S, U, ad
	o = l1 & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	p = int32(uint32(l1) >> 3)
	q = int32(1) << (uint(p) % 32)
	r = o - -64
	s = r + int32(uint32(l1)>>6)&16380 - 256
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if q&R != 0 {
		goto a
	}
	if Q == 2 {
		goto c
	}
	t = 1
	u = p&131071 + t
	v = r + int32(uint32(u)>>3)&32764 - 256
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	w = t << (uint(u) % 32)
	if T&w != 0 {
		goto a
	}
	U = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(w)))
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(V) < uint32(i+1) {
		goto e
	}
	F = i
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(aa+F<<2))) = l1 | G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ab + G
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	S = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(q)))
	goto d
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = h + 5352
	m.StepsLeft = b - 1
	I = Fn1044(m, H)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto h
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(af+40))) = I
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0 + 36
	x = 1
	d = x << (uint(0-base.I32_clz(i)) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == y {
		f = d
		g = x
		goto b
	}
	z = 0
	if 1073741823 < uint32(d) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	A = Fn1064(m, W, d<<2)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(B) {
		goto k
	}
	C = d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	f = d
	g = 1
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = f - D
	if E != 0 {
		goto m
	}
n:
	if g == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = Z
	goto f
i:
	f = y
	g = z
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = X
	g = z
	goto b
k:
	C = B
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, Y+D<<2, int32(159), E)
	goto n
o:
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(ag+40))) = O
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1 & -4096
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k&2 == 0 {
		goto p
	}
	l = k
q:
	ad = base.B2i32(j == 2)
	if j == 2 {
		goto r
	}
	n = 8
s:
	if l&n == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	O = Fn1046(m, H)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto o
	}
	goto a
p:
	J = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	K = k | 2
	if J != 0 {
		goto v
	}
	L = K
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+3456)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = ac
	goto q
v:
	L = int32(uint32(J)>>8)&16777200 | K&15
	goto w
r:
	n = 4
	goto s
t:
	if j == 2 {
		goto x
	}
	N = -9
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l&N | n
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3460)) = uint8(ae)
	goto u
x:
	N = -5
	goto y
}
func Fn3593(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, t, j, d, u, v, w, x, k, y, z, A, e, B int32
	var C, D, E, F, l, n, h, G, H, o, I, J, p, K, L, N int32
	var O, q, i, P, Q, R, r, S, f, T int32
	_, _, _ = z, C, P
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g)
	t = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if j != 0 {
		goto b
	}
	n = g
c:
	h = l0 & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0&-8-8)))
	o = H & -4
e:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if J != 1 {
		goto f
	}
	q = n
g:
	if q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto a
	}
	P = 8
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	R = Q - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(R))
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if d != 0 {
		goto h
	}
i:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(l)
	n = l
	goto c
h:
	u = 8495374
	v = 0
	w = 8
	x = c + w
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(y) <= uint32(k) {
		goto j
	}
k:
	z = 4
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = A + k*40
	B = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(v))
	C = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(x))
	D = 2031617
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(D))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(B))
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	F = E + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(F))
	goto i
j:
	m.StepsLeft = b - 1
	Fn5250(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	r = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.StepsLeft = b - 1
	T = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = T
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = h + 32
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(p)+3444))
	if K == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+3440))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn3524(m, N, l0)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	q = O
	goto g
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, u, g, h, i, j, v, w, d, k, l, n, o, p int32
	var x, y, q, r, s, z, t, A int32
	_, _ = y, A
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == e {
		goto a
	}
	f = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto c
	}
	i = base.B2i32(g == 3)
d:
	if i != 1 {
		goto a
	}
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == j {
		goto e
	}
	d = j
	k = e
f:
	l = int32(uint32(c) >> 3)
	n = int32(1) << (uint(l) % 32)
	o = f - -64
	p = o + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if n&x != 0 {
		goto b
	}
	if h == 2 {
		goto g
	}
	q = 1
	r = l&131071 + q
	s = o + int32(uint32(r)>>3)&32764 - 256
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	t = q << (uint(r) % 32)
	if z&t != 0 {
		goto b
	}
	A = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t)))
h:
	m.StepsLeft = b - 1
	Fn3549(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
a:
	m.StepsLeft = b
	return 1
c:
	i = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	k = w
	goto f
g:
	y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(n)))
	goto h
}
func Fn3807(m *base.Module, l0 int32, l1 int32) {
	var T uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, t, U, u, v, f, V, w, x, y, z, h, i, j int32
	var k, l, W, n, g, X, o, p, Y, q, A, Z, aa, ab, ac, B int32
	var ad, C, ae, D, E, F, af, ag, G, ah, H, ai, I, J, aj, ak int32
	var K, al, am, L, an, ao, ap, aq, r, ar, as, N, at, au, O, P int32
	var av, aw, Q, ax, ay, R, az, aA, aB, aC, s, aD, aE, S, aF int32
	_, _, _, _, _ = X, ar, at, aD, aF
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	t = e & 128
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = e & 15
	if u == d {
		i = d
		j = d
		goto a
	}
	v = m.G1
	f = v + 52
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V != w&1073741823 {
		o = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x - 1
	p = 0
d:
	if p == 0 {
		goto e
	}
	ai = m.G1
	I = 40
	*(*int32)(unsafe.Add(a, uint32(ai+I))) = p
	J = 8530192
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+I)))
	m.StepsLeft = b - 1
	K = Fn927(m, ak)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	if al < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	am = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	L = am
g:
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ap == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aq = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	r = 25925896
	m.StepsLeft = b - 1
	ar = Fn985(m, J, aq, 1, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, r)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	as = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	at = Fn985(m, K, as, 1, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = ao
	*(*int32)(unsafe.Add(a, _consts[15])) = an
	if base.B2i32(L == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	au = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(au+O))) = H
	P = 8530256
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
	if ax < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = ay
m:
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aB == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aC = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	s = 25925896
	m.StepsLeft = b - 1
	aD = Fn985(m, P, aC, 1, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, s)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	aE = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	aF = Fn985(m, Q, aE, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = aA
	*(*int32)(unsafe.Add(a, _consts[15])) = az
	if base.B2i32(R == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = o
	goto d
a:
	k = c + 4
q:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	W = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(l), base.Ui32(i)))
	if l != W {
		goto q
	}
	n = 0
	if base.B2i32(u == n)|base.B2i32(t == n) == n {
		goto r
	}
s:
	g = 0
	if base.B2i32(U == g)&base.B2i32(g <= l) != 0 {
		o = g
		goto b
	}
	X = base.AtomicNotify(m, k, int32(0), int32(1))
	o = g
	goto b
c:
	if t != 0 {
		goto t
	}
u:
	y = w << 1 & (e << 29) >> 31 & 2147483647
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	if h == v+124 {
		i = y
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = z
	i = y
	j = f
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto s
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = 1
	F = ae + D>>(uint(E)%32)
	if D&E != 0 {
		goto x
	}
	G = C
y:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	H = Fn1044(m, ah)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto k
	}
	m.StepsLeft = b
	return
v:
	q = 0
	A = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+q)))
	ab = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+324))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	B = A + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) < uint32(ad) {
		q = q + 4
		A = B
		goto z
	}
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+C)))
	G = ag
	goto y
f:
	L = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	R = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, d, s, i, e, f, j, k, l, t, u, v, n int32
	var w, c, x, y, g, h, z, A int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o != 0 {
		goto b
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(r)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = d + s<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	e = d
	f = i
c:
	j = 1
	if e == f {
		g = f
		h = j
		goto a
	}
	k = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l, l1)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 0 {
		goto e
	}
	if n == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = w + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != x {
		k = c
		goto d
	}
	g = c
	h = j
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == g {
		goto g
	}
h:
	m.StepsLeft = b
	return h
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = q
	f = p
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if n == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = y
	h = 0
	goto a
g:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(A)
	goto h
}
func Fn3861(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, o, z, p, e, f, q, A, c, g, B, j, C, D, E int32
	var F, G, H, I, J, K, d, h, L, k, N, O, P, Q, R, S int32
	var T, U, V, r, s, W, X, Y, t, u, Z, aa, ab, v, w, x int32
	var ac, l, ad, ae, af, n, ag, ah, ai int32
	var aj int64
	_, _, _ = ab, af, ai
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto d
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t == 0 {
		goto h
	}
	w = t << 2
	if 12 <= uint32(w) {
		goto i
	}
	l = 4
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if int32(uint32(l)>>(uint(32-ae)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn3862(m, l0+32, l)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != 4 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	y = m.G1
	o = y + 172
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = int32(1) << (uint(32-z) % 32)
	e = i
	f = i + p<<2
	q = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(A) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if c == 0 {
		goto b
	}
	g = c & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if C == 0 {
		goto b
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E == 1 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, I, c, K)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto a
	}
	h = d & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if N == 0 {
		goto a
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if P == 1 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, T, d, V)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = q - 1
	if r != 0 {
		e = e + 4
		f = f + 8
		q = r
		goto m
	}
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+68))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != H {
		goto b
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != S {
		goto a
	}
	goto q
f:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Y)
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto r
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aj&-256 + 286
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+48)), base.Ui32(int32(12)<<(uint(32-aa)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	x = 1
	ac = base.I32_div_u_s(w|2, int32(3))
	l = x << (uint(0-base.I32_clz(ac-x)) % 32)
	goto j
k:
	if n != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 4
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ag)+48)), base.Ui32(ah<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn3957(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, e, g, l, n, o, p, d, q, r, h, s, t, u int32
	var v, w, x int32
	var j, y, k, z int64
	_, _, _, _ = o, r, u, x
	f = m.G0
	c = f + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = 2
	m.StepsLeft = a - 1
	l = Fn3887(m, e, 8629139, g)
	b = m.M
	a = m.StepsLeft
	j = *(*int64)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	n = Fn3887(m, l, base.I32_wrap_i64(j), base.I32_wrap_i64(int64(uint64(j)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn3887(m, n, 8629114, g)
	b = m.M
	a = m.StepsLeft
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	y = int64(*(*uint16)(unsafe.Add(b, uint32(p)+2)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = y
	d = f + -32
	m.StepsLeft = a - 1
	Fn11037(m, d, f+-48, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn3887(m, e, d, q)
	b = m.M
	a = m.StepsLeft
	h = 2
	m.StepsLeft = a - 1
	s = Fn3887(m, e, 8629139, h)
	b = m.M
	a = m.StepsLeft
	k = *(*int64)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	t = Fn3887(m, s, base.I32_wrap_i64(k), base.I32_wrap_i64(int64(uint64(k)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn3887(m, t, 8629114, h)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	z = int64(*(*uint32)(unsafe.Add(b, uint32(v)+4)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = z
	m.StepsLeft = a - 1
	Fn11037(m, d, c, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	w = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn3887(m, e, d, w)
	b = m.M
	a = m.StepsLeft
	m.G0 = c - -64
	m.StepsLeft = a
	return
}
func Fn3992(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, q, r, g, i, j, k, s, t, l, u, d, n, v, b, o int32
	var h int32
	var e, p int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(q) <= 87 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = (0-i)&7 + i
	k = j + 88
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(s) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	if j != 0 {
		b = j
		goto b
	}
a:
	m.StepsLeft = c - 1
	t = Fn2611(m, f, 88)
	a = m.M
	c = m.StepsLeft
	l = t
d:
	if l != 0 {
		b = l
		goto b
	}
	u = m.G0
	d = u - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	n = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, n, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, v, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = -2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = e
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	r = Fn2612(m, f, 88)
	a = m.M
	c = m.StepsLeft
	l = r
	goto d
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, e, p, q, f, g, h, i, r, s, j, t, d, k, u int32
	var b, v, l int32
	n = l4
	o = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 67 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 68
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(r) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		b = h
		goto b
	}
a:
	m.StepsLeft = c - 1
	s = Fn2611(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = s
d:
	if j != 0 {
		b = j
		goto b
	}
	t = m.G0
	d = t - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	k = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, u, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	q = Fn2612(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = q
	goto d
}
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, e, p, q, f, g, h, i, r, s, j, t, d, k, u int32
	var b, v, l int32
	n = l5
	o = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 67 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 68
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(r) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		b = h
		goto b
	}
a:
	m.StepsLeft = c - 1
	s = Fn2611(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = s
d:
	if j != 0 {
		b = j
		goto b
	}
	t = m.G0
	d = t - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	k = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, u, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	q = Fn2612(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = q
	goto d
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, p, q, h, i, j, k, r, s, l, f, t, d, n, u int32
	var v, e, o, w int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if uint32(l1) < 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = m.G0
	e = v - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8398187
	o = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, w, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = o
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = m.G0
	d = t - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	n = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, u, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = l1 << 2
	if c < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(p) < uint32(c) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = (0-i)&7 + i
	k = j + c
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(r) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	if j != 0 {
		f = j
		goto f
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, g, c)
	a = m.M
	b = m.StepsLeft
	l = s
g:
	if l == 0 {
		goto c
	}
	f = l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + l1<<2
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + c
	m.StepsLeft = b
	return l0
e:
	m.StepsLeft = b - 1
	q = Fn2612(m, g, c)
	a = m.M
	b = m.StepsLeft
	l = q
	goto g
h:
	base.MemoryFill(m, f, int32(0), c)
	goto i
}
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, j, d, s, t, C, g, D, E, F, G, k, e, u, v, w int32
	var H, I, J, x, h, K, L, i, l, n, o, N, O, p, c, y int32
	var q, z, A, P, Q, R, S, T, U, V, W, X, Y, f, Z, aa int32
	var ab, ac, ad, ae, r int32
	_ = T
	B = m.G0
	j = B - 32
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d <= 65534 {
		goto e
	}
	t = d
f:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(C)
	g = t
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(base.B2i32(G == k))
	e = j + 12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	v = F << (uint(k) % 32)
	w = E<<(uint(k)%32) + 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	if u != 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(K) <= 59 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = (0-l)&7 + l
	o = n + 60
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(N) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if n != 0 {
		c = n
		goto j
	}
a:
	m.StepsLeft = b - 1
	O = Fn2611(m, h, 60)
	a = m.M
	b = m.StepsLeft
	p = O
k:
	if p == 0 {
		goto l
	}
	c = p
j:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407728
	q = c
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4053(m, A, q)
	a = m.M
	b = m.StepsLeft
b:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if P == 1 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	f = Fn4075(m, X, l1, Y)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto p
	}
c:
	m.StepsLeft = b - 1
	ae = Fn4100(m, e, l1, f)
	a = m.M
	b = m.StepsLeft
	r = ae
d:
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(D)
	m.G0 = j + 32
	m.StepsLeft = b
	return r
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d + 2
	g = s
	goto g
e:
	s = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	if d != 65534 {
		goto q
	}
	t = 65535
	goto f
l:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	I = Fn4005(m, d, g, v, w, l2, H)
	a = m.M
	b = m.StepsLeft
	q = I
	goto m
i:
	m.StepsLeft = b - 1
	L = Fn2612(m, h, 60)
	a = m.M
	b = m.StepsLeft
	p = L
	goto k
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = b - 1
	S = Fn4127(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn3887(m, S, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn4070(m, V, W)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac != 0 {
		r = f
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if ad != 0 {
		r = f
		goto d
	}
	goto c
	goto c
}
func Fn4280(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, c, av, Y, Z, p, q, aw, ax, r, D, E, F int32
	var ay, az, g, aA, aa, aB, G, ab, ac, h, H, s, t, aC, aD, u int32
	var I, J, K, aE, aF, i, ad, ae, j, aG, af, L, ag, aH, v, aI int32
	var aJ, e, N, aK, aL, ah, aM, d, ai, w, x, aN, aO, y, O, P int32
	var Q, aP, aQ, k, aR, aj, aS, R, ak, al, l, S, z, A, aT, aU int32
	var B, T, U, V, aV, aW, n, am, an, o, aX, ao, W, ap, aY, C int32
	var aZ, a0, f, X, a1, a2, aq int32
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4274(m, l0+104)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ah == aM {
		goto q
	}
	ao = ah
r:
	W = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	if W != 0 {
		goto s
	}
	ap = 0
	aY = m.G0
	C = aY - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	m.StepsLeft = b - 1
	aZ = Fn10873(m, 8584077, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = aZ
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(aq-4))) = l1
	m.StepsLeft = b
	return
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == Y {
		goto t
	}
	af = Y
u:
	L = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	if L != 0 {
		goto v
	}
	ag = 0
	aH = m.G0
	v = aH - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	m.StepsLeft = b - 1
	aI = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = aI
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = aL + L<<2
	goto c
w:
	aJ = m.G0
	e = aJ - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8487058
	N = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, N, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, aK, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = N
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != c+16 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aw) <= 63 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = (0-D)&7 + D
	F = E - -64
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(ay) < uint32(F))|base.B2i32(uint32(F) < uint32(D)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	if E != 0 {
		g = E
		goto e
	}
d:
	m.StepsLeft = b - 1
	az = Fn2611(m, q, 64)
	a = m.M
	b = m.StepsLeft
	g = az
e:
	if g == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aA << 2
	if aa != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	j = 1
a:
	if j == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = aG
	goto u
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = h << 2
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(aC) < uint32(s) {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = (0-I)&7 + I
	K = J + s
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(aE) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	if J != 0 {
		i = J
		goto h
	}
g:
	m.StepsLeft = b - 1
	aF = Fn2611(m, t, s)
	a = m.M
	b = m.StepsLeft
	i = aF
h:
	if i == 0 {
		goto D
	}
	if H == 0 {
		goto i
	}
	if uint32(h) < uint32(H) {
		goto E
	}
	ad = H
F:
	ae = ad << 2
	if ae == 0 {
		goto i
	}
	base.MemoryCopy(m, i, Z, ae)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = 1
	goto a
G:
	G = 1
	ab = 3
	ac = p << (uint(ab) % 32)
	h = p<<(uint(G)%32) | base.B2i32(uint32(ab) < uint32(G<<(uint(0-base.I32_clz(ac-G))%32)-ac))
	goto f
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		h = 1
		goto f
	}
	if uint32(p) <= 268435455 {
		goto G
	}
	j = 0
	goto a
y:
	m.StepsLeft = b - 1
	ax = Fn2612(m, q, 64)
	a = m.M
	b = m.StepsLeft
	g = ax
	goto e
z:
	j = 0
	goto a
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, g, aB, aa)
	goto B
C:
	m.StepsLeft = b - 1
	aD = Fn2612(m, t, s)
	a = m.M
	b = m.StepsLeft
	i = aD
	goto h
D:
	j = 0
	goto a
E:
	ad = h
	goto F
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = a2 + W<<2
	goto c
H:
	a0 = m.G0
	f = a0 - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8487058
	X = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, X, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, a1, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = X
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = l0 + 8
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != l0+24 {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(aN) <= 63 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)+4))
	P = (0-O)&7 + O
	Q = P - -64
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(aP) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	if P != 0 {
		k = P
		goto k
	}
j:
	m.StepsLeft = b - 1
	aQ = Fn2611(m, x, 64)
	a = m.M
	b = m.StepsLeft
	k = aQ
k:
	if k == 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = aR << 2
	if aj != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	o = 1
b:
	if o == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = aX
	goto r
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = l << 2
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(aT) < uint32(z) {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	U = (0-T)&7 + T
	V = U + z
	aV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(aV) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	if U != 0 {
		n = U
		goto n
	}
m:
	m.StepsLeft = b - 1
	aW = Fn2611(m, A, z)
	a = m.M
	b = m.StepsLeft
	n = aW
n:
	if n == 0 {
		goto O
	}
	if S == 0 {
		goto o
	}
	if uint32(l) < uint32(S) {
		goto P
	}
	am = S
Q:
	an = am << 2
	if an == 0 {
		goto o
	}
	base.MemoryCopy(m, n, ai, an)
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = 1
	goto b
R:
	R = 1
	ak = 3
	al = w << (uint(ak) % 32)
	l = w<<(uint(R)%32) | base.B2i32(uint32(ak) < uint32(R<<(uint(0-base.I32_clz(al-R))%32)-al))
	goto l
I:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		l = 1
		goto l
	}
	if uint32(w) <= 268435455 {
		goto R
	}
	o = 0
	goto b
J:
	m.StepsLeft = b - 1
	aO = Fn2612(m, x, 64)
	a = m.M
	b = m.StepsLeft
	k = aO
	goto k
K:
	o = 0
	goto b
L:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, k, aS, aj)
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn2612(m, A, z)
	a = m.M
	b = m.StepsLeft
	n = aU
	goto n
O:
	o = 0
	goto b
P:
	am = l
	goto Q
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, e, j, r, s, t, k, l, n, o int32
	var p, q, u int64
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
		if g != 0 {
			i = h
			e = f
			j = g
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				p = *(*int64)(unsafe.Add(a, uint32(e)))
				if 18446743571198377984 <= uint64(p) {
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398092
					*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
					r = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(r)
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
					m.StepsLeft = c - 1
					Fn3522(m, d+-40, d+-16, d+-52)
					a = m.M
					c = m.StepsLeft
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					if s == 0 {
					} else {
						q = *(*int64)(unsafe.Add(a, uint32(b)+24))
						u = *(*int64)(unsafe.Add(a, uint32(b)+48))
						if q == u {
						} else {
							*(*int64)(unsafe.Add(a, uint32(e))) = q
						}
					}
					t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					k = t
				} else {
					k = i
				}
				l = 1
				n = k + l
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
				o = j - l
				if o != 0 {
					i = n
					e = e + 8
					j = o
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn4373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p int32
	_, _, _, _, _ = s, v, y, B, E
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+4))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+4))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+4))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+4))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+4))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, v, w, G, x, p, q, H, d, I, J, y, z int32
	var K, L, N, j, O, P, k, Q, r, R, A, B, S, g, T, e int32
	var h, l, U, s, V, W, X, Y, Z, aa, ab, ac, ad, ae, t, af int32
	var i, ag, ah, ai, aj, ak, al, am, n, an int32
	var ao, C, ap, o, f, u int64
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(E) < uint32(F) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G0
	n = am - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	m.StepsLeft = b - 1
	an = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = an
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	v = 0
	m.StepsLeft = b - 1
	ao = Fn4943(m, l2, c, v)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	w = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	G = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + x
	p = c + 24
	q = c + 8
	H = m.G0
	d = H - x
	m.G0 = d
	C = *(*int64)(unsafe.Add(a, uint32(p)))
	if C&-4294967296 != -541165879296 {
		goto g
	}
	o = C
h:
	if o&-4294967296 == -493921239040 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = o&4294967295 ^ -536870912001
	k = 1
c:
	m.G0 = d + 16
	if k != 0 {
		goto j
	}
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	m.G0 = c + 32
	m.StepsLeft = b
	return k
g:
	m.StepsLeft = b - 1
	I = Fn1810(m, l1, p)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		k = v
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	o = ap
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 32
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	y = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	z = d + 12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K&8 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	N = Fn5362(m, l1, z, 1)
	a = m.M
	b = m.StepsLeft
	j = N
m:
	if j != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	k = base.B2i32(j != 0)
	goto c
l:
	m.StepsLeft = b - 1
	L = Fn5363(m, l1, z, 0)
	a = m.M
	b = m.StepsLeft
	j = L
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(j) | -493921239040
	goto o
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = Q - 1
	R = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	A = *(*int32)(unsafe.Add(a, uint32(R)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B) <= uint32(r) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	g = S + r<<3
	T = m.G0
	e = T - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	l = h & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if V == 0 {
		goto b
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(W)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if X == 1 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ac, h, ae)
	a = m.M
	b = m.StepsLeft
b:
	u = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = u
	if uint64(u) < 18446743571198377984 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if t == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	goto k
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if Z != ab {
		goto b
	}
	goto q
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ag != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ah {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if af != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, l, H, I, J, K, L, g, N, q, h, O, r int32
	var w, P, x, y, Q, R, S, c, T, n, z, U, s, V, A, B int32
	var W, i, X, e, j, o, Y, t, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, aj, k, ak, al, C, am, p, an int32
	var D, f, v int64
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(F) < uint32(G) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = m.G0
	p = am - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	m.StepsLeft = b - 1
	an = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = an
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return C
e:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(z) | -489626271744
	U = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	s = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	A = *(*int32)(unsafe.Add(a, uint32(V)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B) <= uint32(s) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	i = W + s<<3
	X = m.G0
	e = X - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(f)
	o = j & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if Y != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if Z == 0 {
		goto b
	}
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aa)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ab == 1 {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, j, ai)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = v
	if uint64(v) < 18446743571198377984 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if u == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, u, u, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	C = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if D&-4294967296 != -541165879296 {
		goto n
	}
	l = base.I32_wrap_i64(D)
	if l < 0 {
		goto o
	}
	if uint32(l&65535) <= 255 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1312)))
	if N != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	S = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	c = S
c:
	if c == 0 {
		goto r
	}
	T = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(T))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	n = c
g:
	if n != 0 {
		z = n
		goto e
	}
	C = 0
	goto d
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	z = I
	goto e
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	L = *(*int32)(unsafe.Add(a, uint32(K+l&255<<2)+uint32(_consts[36])))
	n = L
	goto g
q:
	q = g + 1448
	h = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	w = r + 24
	if !(uint32(w) <= uint32(O)) {
		m.StepsLeft = b - 1
		R = Fn3395(m, l1, 2, 44, 16, q)
		a = m.M
		b = m.StepsLeft
		c = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(r))) = q | 2
	P = *(*int32)(unsafe.Add(a, uint32(g)+1464))
	x = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1464)) = x
	y = r + 8
	if x != 200 {
		c = y
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1456)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = q
	c = y
	goto c
r:
	n = 0
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	if ad != af {
		goto b
	}
	goto k
f:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ak != 1 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == al {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if aj != 0 {
		goto a
	}
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, p, w, x, y, k, z, q, r, A, f, B, d int32
	var g, i, C, l, D, E, F, G, H, I, J, K, L, N, n, O int32
	var h, P, Q, R, j, S int32
	var s, T, e, o int64
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(u) < uint32(v) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G0
	j = R - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.StepsLeft = b - 1
	S = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = S
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8607696
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if s&-4294967296 != -541165879296 {
		goto g
	}
	p = base.I32_wrap_i64(s)
	if 8 <= uint32(p) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(x+p<<2)+2112)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T | -489626271744
	y = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = y - 1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(r) <= uint32(k) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	f = A + k<<3
	B = m.G0
	d = B - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if D == 0 {
		goto b
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(E)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if F == 1 {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, K, g, N)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if n == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, n, n, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+68))
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if H != J {
		goto b
	}
	goto i
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if P != 1 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == Q {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if O != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ac, f, ad, ae, af, ag, c, E, ah, ai, F, aj, G, ak, al int32
	var am, an, H, I, ao, ap, J, K, aq, ar, as, at, p, q, r, au int32
	var d, L, av, aw, N, ax, O, ay, az, aA, aB, P, Q, aC, aD, R int32
	var S, aE, aF, aG, aH, s, t, u, aI, e, T, aJ, aK, U, aL, V int32
	var aM, aN, aO, aP, W, X, aQ, aR, Y, Z, aS, aT, aU, aV, v, w int32
	var x, l, aW, y, aX, aa, ab, aY, i, aZ, g, j, n, a0, z, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, A, bb, k, bc, bd, B, be int32
	var o, bf int32
	var bg, h, C int64
	D = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ad) < uint32(ae) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G0
	o = be - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if bg&-4294967296 != -498216206336 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch af {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		B = D
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return B
c:
	if l == 0 {
		B = D
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l) | -498216206336
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	y = aW - 1
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(ab) <= uint32(y) {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = aY + y<<3
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(h)
	n = j & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a0 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if a1 == 0 {
		goto b
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if a3 == 1 {
		goto o
	}
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, j, ba)
	a = m.M
	b = m.StepsLeft
b:
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i))) = C
	if uint64(C) < 18446743571198377984 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if A == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(h) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, A, A, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	B = 1
	goto d
n:
	aI = m.G0
	e = aI - 32
	m.G0 = e
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+56)))
	U = *(*int32)(unsafe.Add(a, uint32(aK)+784))
	if U != 0 {
		goto s
	}
	V = T + 72
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	aO = Fn6698(m, l1, V, aN+1536)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto t
	}
	W = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+784))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + 20
	if Y == 0 {
		goto u
	}
	Z = e + 28
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	aS = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	aT = Fn6850(m, l1, 25515448, Z, e+4)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = aT
	w = aV
	x = aU
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.G0 = e + 32
	l = v
	goto c
m:
	au = m.G0
	d = au - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	av = *(*int32)(unsafe.Add(a, uint32(L)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av+56)))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+780))
	if N != 0 {
		goto w
	}
	O = L + 72
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	aA = Fn6696(m, l1, O, az+1732)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto x
	}
	P = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+780))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	if R == 0 {
		goto y
	}
	S = d + 28
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	aE = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	aF = Fn6850(m, l1, 25515472, S, d+4)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = aF
	t = aH
	u = aG
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	m.G0 = d + 32
	l = s
	goto c
l:
	ag = m.G0
	c = ag - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(E)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+776))
	if F != 0 {
		goto A
	}
	G = E + 72
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	am = Fn6694(m, l1, G, al+60)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto B
	}
	H = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+776))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	if J == 0 {
		goto C
	}
	K = c + 28
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	m.StepsLeft = b - 1
	ar = Fn6850(m, l1, 25515400, K, c+4)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = ar
	q = at
	r = as
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	m.G0 = c + 32
	l = p
	goto c
C:
	p = 0
	q = I
	r = H
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 12
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	K = c + 28
	goto D
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	p = 0
	q = an
	r = l1 + 12
	goto h
y:
	s = 0
	t = Q
	u = P
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + 12
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	S = d + 28
	goto z
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	s = 0
	t = aB
	u = l1 + 12
	goto g
u:
	v = 0
	w = X
	x = W
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1 + 12
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	Z = e + 28
	goto v
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + 20
	v = 0
	w = aP
	x = l1 + 12
	goto f
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto b
	}
	goto p
e:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bc != 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == bd {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if bb != 0 {
		goto a
	}
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, i, ar, as, at, w, n, au, x, o, av, y, I, J, aw, K int32
	var L, ax, ay, az, d, N, aA, O, P, e, Q, aB, aC, R, aD, aE int32
	var S, T, U, V, W, h, aF, aG, z, p, aH, A, q, aI, B, X int32
	var Y, aJ, Z, aa, aK, aL, aM, f, ab, aN, ac, ad, g, ae, aO, aP int32
	var af, aQ, aR, ag, ah, ai, aj, ak, C, D, al, aS, E, aT, am, an int32
	var aU, r, aV, j, s, u, aW, F, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, t, a8, a9, ao, ba, v, bb int32
	var c, ap, k, l, H int64
	_, _ = aA, aN
	aq = m.G0
	i = aq - 16
	m.G0 = i
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ar) < uint32(as) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = m.G0
	v = ba - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	m.StepsLeft = b - 1
	bb = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bb
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return ao
f:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(al) | -493921239040
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	E = aS - 1
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	am = *(*int32)(unsafe.Add(a, uint32(aT)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(an) <= uint32(E) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	r = aU + E<<3
	aV = m.G0
	j = aV - 16
	m.G0 = j
	l = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(l) < 18446743571198377984 {
		goto b
	}
	s = base.I32_wrap_i64(l)
	u = s & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if aW != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if aX == 0 {
		goto b
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if aZ == 1 {
		goto l
	}
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, a4, s, a6)
	a = m.M
	b = m.StepsLeft
b:
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(r))) = H
	if uint64(H) < 18446743571198377984 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H)&-1048576)))
	if G == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(l) {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, G, G, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	ao = 1
	goto e
j:
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4955(m, l2, i)
	a = m.M
	b = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at == 1 {
		goto p
	}
	z = 0
	if c == 0 {
		goto q
	}
	aN = base.B2i32(uint64(c) < 4294967296)
	if uint64(c) < 4294967296 {
		goto r
	}
	ac = 2
s:
	ad = 0
	m.StepsLeft = b - 1
	g = Fn5350(m, l1, ac, ad, z)
	a = m.M
	b = m.StepsLeft
	if g == ad {
		ak = z
		goto t
	}
	ae = g + 8
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aP) < 3 {
		goto u
	}
	af = aO
v:
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(c)
	if uint64(c) < 4294967296 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aR) < 3 {
		goto x
	}
	ag = aQ
y:
	ah = ag
	ai = base.I32_wrap_i64(int64(uint64(c) >> 32))
	aj = g
z:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai
	ak = aj
t:
	C = ak
h:
	D = C
A:
	if D != 0 {
		al = D
		goto f
	}
	ao = 0
	goto e
p:
	ap = c >> 63
	k = c ^ ap - ap
	w = 0
	if k == 0 {
		goto B
	}
	aA = base.B2i32(uint64(k) < 4294967296)
	if uint64(k) < 4294967296 {
		goto C
	}
	O = 2
D:
	P = 0
	m.StepsLeft = b - 1
	e = Fn5350(m, l1, O, P, w)
	a = m.M
	b = m.StepsLeft
	if e == P {
		W = w
		goto E
	}
	Q = e + 8
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aC) < 3 {
		goto F
	}
	R = aB
G:
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(k)
	if uint64(k) < 4294967296 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aE) < 3 {
		goto I
	}
	S = aD
J:
	T = S
	U = base.I32_wrap_i64(int64(uint64(k) >> 32))
	V = e
K:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = U
	W = V
E:
	h = W
i:
	if base.B2i32(h == 0)|base.B2i32(0 <= c) != 0 {
		D = h
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = aF | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(aG))
	al = h
	goto f
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if uint32(w) < uint32(au) {
		goto L
	}
	m.StepsLeft = b - 1
	az = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = az
c:
	if d == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	N = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(N))
	T = d
	U = N
	V = d
	goto K
L:
	x = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	I = y + 24
	if !(uint32(I) <= uint32(av)) {
		m.StepsLeft = b - 1
		ay = Fn3395(m, l1, 1, 42, 16, x)
		a = m.M
		b = m.StepsLeft
		d = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = x | J
	aw = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	K = aw + J
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = K
	L = y + 8
	if K != 200 {
		d = L
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = x
	d = L
	goto c
M:
	h = 0
	goto i
C:
	O = 1
	goto D
F:
	R = Q
	goto G
H:
	h = e
	goto i
I:
	S = Q
	goto J
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if uint32(z) < uint32(aH) {
		goto N
	}
	m.StepsLeft = b - 1
	aM = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = aM
d:
	if f == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ab))
	ah = f
	ai = ab
	aj = f
	goto z
N:
	A = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	X = B + 24
	if !(uint32(X) <= uint32(aI)) {
		m.StepsLeft = b - 1
		aL = Fn3395(m, l1, 1, 42, 16, A)
		a = m.M
		b = m.StepsLeft
		f = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = A | Y
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	Z = aJ + Y
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = Z
	aa = B + 8
	if Z != 200 {
		f = aa
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = A
	f = aa
	goto d
O:
	C = 0
	goto h
r:
	ac = 1
	goto s
u:
	af = ae
	goto v
w:
	C = g
	goto h
x:
	ag = ae
	goto y
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a1 != a3 {
		goto b
	}
	goto m
g:
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if a8 != 1 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if r == a9 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1413(m, t, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if a7 != 0 {
		goto a
	}
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, c, o, e, i, f, g, j, k, d, p, q, r, s int32
	var l int64
	h = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	if l2 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616483
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609656
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2 + l3
	e = o + l2
	i = 0
	f = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 1
	j = e + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d = int32(int64(int32(uint32(k)>>(uint(g)%32))<<(uint(f)%32)) | int64(i))
	if k&g != 0 {
		e = j
		i = d
		f = f + 7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406537, c)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(p) {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn4375(m, l0, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + 1
	goto b
}
func Fn4770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, n, g, o, p, q, h, r, s, c, t, u, v int32
	var i, w, x, y, z, A, j, d int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == k {
		goto a
	}
	g = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 102
	*(*uint8)(unsafe.Add(a, uint32(g+o))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == c {
		goto d
	}
	i = c
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l1), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = s
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = n
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	u = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = v
	goto e
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, r, i, D, e, E, F, G, f, j, H, k, I, J, s, K int32
	var t, L, l, N, O, u, v, P, n, Q, R, S, w, c, T, x int32
	var o, h, U, V, y, W, z, p, X, Y, A, Z, aa, B, ab, g int32
	var q, C int64
	b = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(b)
	m.StepsLeft = d - 1
	E = Fn6859(m, r, l1, l2, e+12, e+4)
	a = m.M
	d = m.StepsLeft
	if E == b {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch F {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = b
	}
a:
	m.G0 = e + 16
	if c != 2 {
		g = b
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if T == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	o = int32(uint32(x) >> 8)
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = int32(uint32(V)>>6) & 31
	if uint32(o) < uint32(y) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = W + (o-y)<<3
g:
	C = *(*int64)(unsafe.Add(a, uint32(z)))
	if C&-4294967296 != -498216206336 {
		g = b
		goto b
	}
	p = base.I32_wrap_i64(C)
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(A != 25515568)&base.B2i32(A != 25515592) != 0 {
		g = b
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if Z&96 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p+24)))
	B = aa
i:
	if B != l3 {
		g = b
		goto b
	}
	m.StepsLeft = d - 1
	ab = Fn4767(m, l0, h, l2, x, l6)
	a = m.M
	d = m.StepsLeft
	g = ab
b:
	m.StepsLeft = d
	return g
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 197 {
		c = b
		goto a
	}
	n = l1
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	Q = Fn4766(m, r, n, l2)
	a = m.M
	d = m.StepsLeft
	if Q == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if w != 0 {
		n = w
		goto j
	}
	c = 1
	goto a
d:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_extend_i32_u(f) | 4294967296
	if f&24 == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i != 0 {
		goto l
	}
	if f&8 == 0 {
		c = b
		goto a
	}
m:
	k = int32(uint32(f) >> 8)
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	s = int32(uint32(J)>>6) & 31
	if uint32(k) < uint32(s) {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = K + (k-s)<<3
o:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		c = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(u != 25515568)&base.B2i32(u != 25515592) != 0 {
		c = b
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if q&7 == 3 {
		c = b
		goto a
	}
	if q&224 == 0 {
		goto p
	}
	if uint32(base.I32_wrap_i64(q)) <= 24641535 {
		goto q
	}
	v = 0
r:
	c = v
	goto a
k:
	c = 2
	goto a
l:
	if f&8 == 0 {
		c = b
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H != 197 {
		goto m
	}
	c = b
	goto a
n:
	t = j + k<<3 + 16
	goto o
p:
	c = 3
	goto a
q:
	v = 4
	goto r
f:
	z = h + o<<3 + 16
	goto g
h:
	B = 0
	goto i
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, o, z, A, g, p, B, h, e, q, f, i, r, C int32
	var s, D, t, j, k, u, E, v, l, w, F, x, n, G int32
	_ = G
	y = m.G0
	c = y - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	A = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	g = 16
	p = c + g
	B = m.G0
	h = B - g
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	m.StepsLeft = b - 1
	e = Fn996(m, l3, l4, 8573204, p)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + g
	if base.B2i32(e < 0)|base.B2i32(uint32(l4) <= uint32(e)) != 0 {
		goto a
	}
	if 0 < o {
		goto b
	}
	l = e
c:
	w = 0
	F = m.G0
	x = 16
	n = F - x
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	m.StepsLeft = b - 1
	G = Fn996(m, l+l3, l4-l, 8539784, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + x
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	q = 8
	f = e
	i = d + q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	C = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	s = l4 - f
	D = m.G0
	t = 16
	j = D - t
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	m.StepsLeft = b - 1
	k = Fn996(m, f+l3, s, 8452464, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + t
	if base.B2i32(k < 0)|base.B2i32(uint32(s) <= uint32(k)) != 0 {
		goto a
	}
	u = f + k
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))))
	v = i + E&127 + 2
	if uint32(v) < uint32(d+o+q) {
		f = u
		i = v
		goto d
	}
	l = u
	goto c
}
func Fn4935(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, F, G, H, o, I, f, p, g, J, K, L, h, N int32
	var O, c, P, Q, q, R, d, S, T, U, r, s, t, u, v, w int32
	var x, V, y, i, W, j, z, k, X, Y, Z, l, aa, ab, e, ac int32
	var ad, A, ae, n, af, B, ag, C int32
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 7 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p = f & 3
	if 2 <= uint32(p) {
		goto f
	}
	h = f & -4
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if N&1 != 0 {
		goto g
	}
	c = h
h:
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if P&1 != 0 {
		goto i
	}
	q = c
j:
	R = *(*int32)(unsafe.Add(a, uint32(q+32)))
	d = R
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 7 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&3 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(u)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(v) < uint32(x) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(x+V) < uint32(v) {
		goto a
	}
	i = 0
c:
	if i != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(W)+12))
	z = j & 3
	if 2 <= uint32(z) {
		goto m
	}
	l = j & -4
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if aa&1 != 0 {
		goto n
	}
	e = l
o:
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ac&1 != 0 {
		goto p
	}
	A = e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(A+32)))
	n = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = af&-4 + 28
r:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ag
s:
	m.G0 = b + 16
	return C
t:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(F)+120))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	C = H
	goto s
u:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if p == 3 {
		goto u
	}
	g = f & -4
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if K&1 == J {
		d = g
		goto b
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	d = L & -8
	goto b
g:
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	c = O & -8
	goto h
i:
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	q = Q & -8
	goto j
v:
	y = *(*int32)(unsafe.Add(a, uint32(s)+28))
	i = base.B2i32(y == 0) | base.B2i32(r != y)
	goto c
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(T)+120))
	r = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&3 == 0 {
		goto v
	}
	i = 1
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = o
	goto r
m:
	if z == 3 {
		goto t
	}
	k = j & -4
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if Y&1 == X {
		n = k
		goto d
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	n = Z & -8
	goto d
n:
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	e = ab & -8
	goto o
p:
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	A = ad & -8
	goto q
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, c, w, d, f, x, k, y, l, g, z, A, n, o, B int32
	var C, p, D, q, r, E, F, h, G, H, e, I, J, K, s, L int32
	var N, O, P, i, Q, t, R, S, T, U, u int32
	var V int64
	v = m.G0
	j = 16
	c = v - j
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(w+j)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto a
	}
	k = f - -64
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-256)))))
	l = int32(uint32(d) >> 3)
	if int32(uint32(y)>>(uint(l)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if z != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == 1 {
		goto a
	}
	q = 1
	r = l&131071 + q
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(F)>>(uint(r)%32))&q == E {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(K+16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(V)
	s = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + s
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	m.StepsLeft = b - 1
	N = Fn6883(m, l1, c+s, l3)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto c
	}
	t = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = t
	if i != 0 {
		goto e
	}
f:
	if N != 0 {
		goto g
	}
	u = 0
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = 7
	o = d & n
	if o == n {
		goto i
	}
	p = o
j:
	m.StepsLeft = b - 1
	Fn3508(m, A, d&-8, p)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[11])))
	p = C
	goto j
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = Q
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = R - 1
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	U = Fn1079(m, T, l1, l3)
	a = m.M
	b = m.StepsLeft
	u = U
	goto h
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, g, b, q, e, r, h, f, s, i, t, j, k, l, n, u int32
	var o, d, v, w int32
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(q+g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if i == 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j&128 == 0 {
		goto e
	}
b:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
	d = o
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	m.G0 = b + 16
	m.StepsLeft = c
	return d
c:
	h = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, h, 1)
	a = m.M
	c = m.StepsLeft
	d = h
	goto a
d:
	m.StepsLeft = c - 1
	t = Fn5031(m, l1, b+12, l3)
	a = m.M
	c = m.StepsLeft
	d = t
	goto a
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = 31
	m.StepsLeft = c - 1
	u = Fn5878(m, l1, b+12, j|128, i, int32(uint32(l)>>6)&(l<<27>>(uint(n)%32))&n)
	a = m.M
	c = m.StepsLeft
	if u == k {
		d = k
		goto a
	}
	goto b
	goto b
}
func Fn5120(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, D, l, E, F, G, H, I, J, b, f, K, n, L, o, p int32
	var N, O, P, q, r, Q, R, s, S, t, u, T, U, g, V, d int32
	var W, v, h, w, x, y, i, X, Y, z, Z, aa, A, ab, ac, ad int32
	var ae, B, j, af, ag, ah, C, e int32
	_ = af
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if D&48 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if E != 25437567 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+672))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if G == I {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if J != 0 {
		e = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
		e = b
		goto a
	}
	f = b & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K != 0 {
		e = b
		goto a
	}
	n = f - -64
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(b)>>6)&16380-256)))))
	o = int32(uint32(b) >> 3)
	if int32(uint32(L)>>(uint(o)%32))&1 != 0 {
		e = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if N != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == 1 {
		e = b
		goto a
	}
	t = 1
	u = o&131071 + t
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(u)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(u)%32))&t == T {
		e = b
		goto a
	}
	g = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	W = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if v != 0 {
		goto g
	}
	y = g
h:
	i = b & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b&-8-8)))
	z = Y & -4
j:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa != 1 {
		goto k
	}
	B = y
l:
	if B == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	af = 8
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ah = ag - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ah))
b:
	m.G0 = d + 16
	e = b
a:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c
	return l0
d:
	m.StepsLeft = c
	return l0
e:
	m.StepsLeft = c
	return l0
f:
	O = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = 7
	r = b & q
	if r == q {
		goto m
	}
	s = r
n:
	m.StepsLeft = c - 1
	Fn3508(m, P, b&-8, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return b
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[11])))
	s = R
	goto n
g:
	h = *(*int32)(unsafe.Add(a, uint32(v)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if h != 0 {
		goto o
	}
p:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(x)
	y = x
	goto h
o:
	w = 0
	m.StepsLeft = c - 1
	Fn1154(m, h, 8495374, w, d+8, 31, w)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	C = 0
	m.StepsLeft = c - 1
	Fn10874(m, C, C)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = i + 32
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+3444))
	if ab == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)+3440))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = c - 1
	Fn3524(m, ad, b)
	a = m.M
	c = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	B = ae
	goto l
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, l, e, f, B, C, g, n, o, D, E, F, p, G, c, H int32
	var q, r, I, J, s, h, t, K, u, L, N, O, P, d, v, w int32
	var i int32
	var j, x, y, z, k int64
	A = m.G0
	l = 16
	e = A - l
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + l
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 0
	if base.B2i32(base.B2i32(g == 25454080)|base.B2i32(g == 25454032) == n)&base.B2i32(g != 25454056) == n {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 2963, 2964, e+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
c:
	p = e + 4
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	q = H - 16
	z = *(*int64)(unsafe.Add(a, uint32(q)))
	if z&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(f+24)))
	o = base.I32_wrap_i64(x)
	if o < 0 {
		goto h
	}
	y = x&4294967295 | -541165879296
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	i = 1
	goto d
h:
	y = base.I64_reinterpret_f64(base.F64_convert_i32_u(o))
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	r = base.I32_wrap_i64(z)
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	u = 0
n:
	switch u {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	d = 8477382
	goto a
r:
	d = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto a
t:
	d = 8411591
	goto a
v:
	d = 8479425
	goto a
u:
	d = 8493787
	goto a
o:
	d = 8480040
	goto a
p:
	d = 8529440
	goto a
m:
	u = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn5300(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var c, i, e, o, f, j, p, q, r, s, k, g, t, u, v, w int32
	var l, n, x, y, d, z int32
	_, _, _ = r, v, z
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_wrap_i64(h)
	i = c + 20
	e = base.I32_wrap_i64(int64(uint64(h) >> 32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		f = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = 0
		if base.B2i32(i == f)|base.B2i32(f == j) == j {
			p = *(*int32)(unsafe.Add(a, uint32(c)+4))
			q = *(*int32)(unsafe.Add(a, uint32(c)+16))
			r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(q<<2)))
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + 1
	} else {
		k = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if base.B2i32(i == g)|base.B2i32(g == k) != 0 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(c)+4))
			u = *(*int32)(unsafe.Add(a, uint32(c)+16))
			v = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(u<<2)))
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 1
	n = w - l
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		d = l << (uint(32-x) % 32)
	} else {
		d = 0
	}
	if base.B2i32(uint32(d) < 5)|base.B2i32(uint32(int32(uint32(d)>>2)) < uint32(n)) == 0 {
		m.StepsLeft = b - 1
		z = Fn5309(m, l0, int32(uint32(d)>>1), 0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, A, W, c, B, p, X, Y, Z, aa, ab, ac, k, ad, C, D int32
	var ae, af, ag, ah, E, ai, aj, F, ak, al, am, e, an, ao, G, ap int32
	var q, r, aq, ar, as, H, at, au, g, l, av, aw, ax, ay, I, az int32
	var i, aA, aB, aC, aD, aE, aF, d, J, s, aG, aH, aI, aJ, aK, aL int32
	var n, aM, K, t, aN, aO, aP, L, aQ, aR, aS, f, aT, aU, N, aV int32
	var u, v, aW, aX, aY, O, aZ, a0, h, o, a1, a2, a3, a4, P, a5 int32
	var j, a6, a7, a8, a9, ba, bb, Q, bc int32
	var w, bd, x, be, bf, R, S, bg, bh, y, bi, z, bj, bk, T, U int64
	var bl, bm int64
	switch l1 - 4 {
	case 0:
		goto f
	case 1, 5:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606721
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	bc = Fn5340(m, l0, l2, 2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return bc
c:
	m.StepsLeft = b
	return Q
f:
	m.StepsLeft = b - 1
	bb = Fn5340(m, l0, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	Q = bb
	goto c
j:
	m.StepsLeft = b - 1
	ba = Fn5340(m, l0, l2, 1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ba
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aE+56))) = -541165879292
	aF = m.G0
	d = aF - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(J - -64)))
	if y&-4294967296 != -532575944704 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, J, 6, d+8)
	a = m.M
	b = m.StepsLeft
	z = y
m:
	n = base.I32_wrap_i64(z)
	if n == 0 {
		goto n
	}
	bj = *(*int64)(unsafe.Add(a, uint32(n+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(bj)
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(K+76))))
	if bk<<32 != -498216206336 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	aN = Fn1950(m, l0, d+16, l3, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	L = aN
q:
	m.G0 = d + 32
	if L == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	if aR == 5 {
		goto s
	}
	aS = m.G0
	f = aS - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	N = f + 8
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = aV
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int64)(unsafe.Add(a, uint32(u - -64)))
	if U&-4294967296 == -532575944704 {
		goto d
	}
	v = base.I32_wrap_i64(U)
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25454256 {
		goto u
	}
	h = v
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	o = 0
	if h == o {
		j = o
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	switch a1 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	a4 = Fn5343(m, l0, l2, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		j = o
		goto a
	}
y:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if a5 != 5 {
		u = P
		goto t
	}
z:
	j = 1
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	m.G0 = f + 32
	m.StepsLeft = b
	return j
h:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(V+56))) = -541165879292
	A = 1
	W = m.G0
	c = W - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(B - -64)))
	if w&-4294967296 != -532575944704 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, B, 6, c)
	a = m.M
	b = m.StepsLeft
	x = w
C:
	k = base.I32_wrap_i64(x)
	if k == 0 {
		goto D
	}
	be = *(*int64)(unsafe.Add(a, uint32(k+32)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(be)
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(C+76))))
	if bf<<32 != -498216206336 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	D = Fn6690(m, l0, l3, A)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(D) | -498216206336
	m.StepsLeft = b - 1
	af = Fn1951(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	E = af
H:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	F = E
I:
	m.G0 = c + 32
	if F == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	if al == 5 {
		Q = A
		goto c
	}
	am = m.G0
	e = am - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	G = e + 8
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int64)(unsafe.Add(a, uint32(q - -64)))
	if S&-4294967296 == -532575944704 {
		goto e
	}
	r = base.I32_wrap_i64(S)
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 25454256 {
		goto L
	}
	g = r
M:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	l = 0
	if g == l {
		i = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	switch av - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	m.StepsLeft = b - 1
	ay = Fn5343(m, l0, l2, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		i = l
		goto b
	}
P:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if az != 5 {
		q = I
		goto K
	}
Q:
	i = 1
b:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = e + 32
	m.StepsLeft = b
	return i
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.StepsLeft = b - 1
	bd = Fn5406(m, p, l0)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	x = bd
	goto C
A:
	p = base.I32_wrap_i64(w)
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 25454256 {
		goto R
	}
	goto B
D:
	F = 0
	goto I
E:
	R = -532575944704
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn1121(m, k, 1, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn1121(m, k, 2, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = x&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, C, 7, c)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	E = 0
	goto H
J:
	m.StepsLeft = b
	return 0
S:
	*(*int64)(unsafe.Add(a, uint32(q+56))) = -541165879290
	goto Q
e:
	goto S
L:
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H-12)))
	if at == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	g = au
	goto M
O:
	bh = *(*int64)(unsafe.Add(a, uint32(g+24)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bh
	m.StepsLeft = b - 1
	ax = Fn5341(m, l0, l2, G)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto P
	}
	i = l
	goto b
N:
	bg = *(*int64)(unsafe.Add(a, uint32(g+24)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
	m.StepsLeft = b - 1
	aw = Fn5345(m, l0, l2, G)
	a = m.M
	b = m.StepsLeft
	i = aw
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	m.StepsLeft = b - 1
	bi = Fn5406(m, s, l0)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	z = bi
	goto m
k:
	s = base.I32_wrap_i64(y)
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 25454256 {
		goto T
	}
	goto l
n:
	L = 0
	goto q
o:
	T = -532575944704
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	t = d + 24
	m.StepsLeft = b - 1
	Fn1121(m, n, 1, t)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	m.StepsLeft = b - 1
	Fn1121(m, n, 2, t)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, K, 7, t)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 1
U:
	*(*int64)(unsafe.Add(a, uint32(u+56))) = -541165879290
	goto z
d:
	goto U
u:
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if aZ == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	h = a0
	goto v
x:
	bm = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	m.StepsLeft = b - 1
	a3 = Fn5341(m, l0, l2, N)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto y
	}
	j = o
	goto a
w:
	bl = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	m.StepsLeft = b - 1
	a2 = Fn5345(m, l0, l2, N)
	a = m.M
	b = m.StepsLeft
	j = a2
	goto a
}
func Fn5364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, f, J, c, g, K, j, s, t, L, u, v, N, k, O int32
	var h, w, l, x, y, P, Q, z, R, S, T, U, d, V, n, A int32
	var B, W, C, X, o, D, E, Y, Z, F, G, aa, i, p, H, ab int32
	var q, ac, e, ad, ae, af, ag int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if I == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae&8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ag = Fn5362(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ag
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1313)))
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = ac
c:
	if e == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ad = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ad))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967297
	m.StepsLeft = b
	return e
g:
	c = f + 1424
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = j + 24
	if uint32(s) <= uint32(K) {
		goto i
	}
	k = 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	w = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if w == 99 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, S+832, w)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(O+T))))
	if U != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	A = n + 8
	B = n + 24
	if uint32(B) <= uint32(V) {
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if X != 99 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	D = o + 8
	E = o + 24
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Y) < uint32(E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = k | c
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 200 {
		i = D
		goto b
	}
	G = D
l:
	p = d
	H = G
m:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = c
	q = H
d:
	e = q
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c | t
	L = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	u = L + t
	*(*int32)(unsafe.Add(a, uint32(f)+1440)) = u
	v = j + 8
	if u != 200 {
		e = v
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+1432)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = c
	e = v
	goto c
b:
	q = i
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	x = l + 8
	y = l + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(P) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = k | c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if z != 200 {
		i = x
		goto b
	}
	p = h
	H = x
	goto m
n:
	q = 0
	goto d
a:
	m.StepsLeft = b - 1
	aa = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(n))) = k | c
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if C == 200 {
		G = A
		goto l
	}
	i = A
	goto b
h:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	af = Fn5363(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return af
}
func Fn5365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, f, J, c, g, K, j, s, t, L, u, v, N, k, O int32
	var h, w, l, x, y, P, Q, z, R, S, T, U, d, V, n, A int32
	var B, W, C, X, o, D, E, Y, Z, F, G, aa, i, p, H, ab int32
	var q, ac, e, ad, ae, af, ag int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if I == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae&8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ag = Fn5363(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ag
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1313)))
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = ac
c:
	if e == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ad = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ad))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967297
	m.StepsLeft = b
	return e
g:
	c = f + 1424
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = j + 24
	if uint32(s) <= uint32(K) {
		goto i
	}
	k = 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	w = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if w == 99 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, S+832, w)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(O+T))))
	if U != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	A = n + 8
	B = n + 24
	if uint32(B) <= uint32(V) {
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if X != 99 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	D = o + 8
	E = o + 24
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Y) < uint32(E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = k | c
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 200 {
		i = D
		goto b
	}
	G = D
l:
	p = d
	H = G
m:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = c
	q = H
d:
	e = q
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c | t
	L = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	u = L + t
	*(*int32)(unsafe.Add(a, uint32(f)+1440)) = u
	v = j + 8
	if u != 200 {
		e = v
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+1432)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = c
	e = v
	goto c
b:
	q = i
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	x = l + 8
	y = l + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(P) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = k | c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if z != 200 {
		i = x
		goto b
	}
	p = h
	H = x
	goto m
n:
	q = 0
	goto d
a:
	m.StepsLeft = b - 1
	aa = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(n))) = k | c
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if C == 200 {
		G = A
		goto l
	}
	i = A
	goto b
h:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	af = Fn5362(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return af
}
func Fn5420(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aL, e, l, d, aM, aN, E, F, aO, aP, b, G, H, aQ, I, aR int32
	var J, n, o, K, p, L, N, aS, aT, O, P, Q, R, S, q, T int32
	var U, h, V, W, i, r, X, Y, s, Z, aa, ab, t, ac, u, v int32
	var w, aU, ad, ae, af, ag, ah, aV, ai, aj, aW, aX, ak, f, aY, al int32
	var aZ, a0, am, a1, g, an, x, ao, j, ap, aq, ar, as, y, at, au int32
	var av, a2, aw, ax, ay, az, aA, z, A, B, aB, a3, aC, aD, aE, C int32
	var D, aF, a4, a5, aG, aH, a6, a7, k, a8, aI, a9, ba, aJ, aK int32
	_ = a8
	aL = m.G0
	e = aL - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+108))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aN + E
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if F != 0 {
		goto d
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	b = d + 120
	G = e + 8
	H = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = 32 - J
	o = int32(1) << (uint(n) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto f
	}
	p = H
g:
	if uint32(int32(uint32(p*3)>>2)) <= uint32(I+aR) {
		goto h
	}
	Q = J
	R = n
	S = o
	q = K
i:
	T = -2
	U = aQ * -480352335
	if uint32(U) <= 1 {
		goto j
	}
	h = U & T
k:
	V = int32(uint32(h) >> (uint(Q) % 32))
	W = 2
	i = q + V<<(uint(W)%32)
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(r) < uint32(W) {
		goto l
	}
	Y = -1
	s = 1
	Z = i
	aa = V
	ab = r
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | t
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = (s + aa) & int32(int64(Y<<(uint(R)%32))^int64(Y))
	v = ac + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		s = s + t
		Z = v
		aa = u
		ab = w
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ad = 2
	ae = v
	af = w
	ag = ac + int32(1)<<(uint(32-aU)%32)<<(uint(ad)%32) + u<<(uint(ad)%32)
n:
	ah = 1
	if af == ah {
		goto o
	}
	aj = h
p:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aj
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 1
	ak = ah
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aY - al
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if a0 == al {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if aI == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, a9, ba)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	aK = 0
u:
	m.G0 = e + 16
	m.StepsLeft = c
	return aK
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aJ)
	aK = aJ
	goto u
d:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, aO, l)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	p = o
	goto g
h:
	L = 2
	if uint32(I) < uint32(int32(uint32(p)>>(uint(L)%32))) {
		goto v
	}
	N = o
w:
	m.StepsLeft = c - 1
	aS = Fn1135(m, b, N)
	a = m.M
	c = m.StepsLeft
	if aS == 2 {
		ak = H
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = 32 - O
	Q = O
	R = P
	S = int32(1) << (uint(P) % 32)
	q = aT
	goto i
v:
	N = L << (uint(n) % 32)
	goto w
j:
	h = T
	goto k
l:
	if q != 0 {
		goto x
	}
	X = 0
y:
	ae = i
	af = r
	ag = i + X<<2
	goto n
x:
	X = S
	goto y
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV - ai
	aj = h | ai
	goto p
s:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(am)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == am {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = -2
	x = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ao = x * -480352335
	if uint32(ao) <= 1 {
		goto z
	}
	j = ao & an
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = int32(uint32(j) >> (uint(ap) % 32))
	ar = aq << 2
	as = g + ar
	y = *(*int32)(unsafe.Add(a, uint32(as)))
	if y == 0 {
		goto a
	}
	at = 32 - ap
	if g != 0 {
		goto B
	}
	au = 0
C:
	av = g + au<<2
	if j == y&-2 {
		goto D
	}
E:
	aw = -1
	ax = int32(int64(aw<<(uint(at)%32)) ^ int64(aw))
	ay = ax & (aq + 1)
	az = g + ay<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto a
	}
	z = 2
	A = aA
	B = ay
	aB = az
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == A&-2 {
		goto G
	}
H:
	aC = (z + B) & ax
	aD = g + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		z = z + 1
		A = aE
		B = aC
		aB = aD
		goto F
	}
a:
	goto t
z:
	j = an
	goto A
B:
	au = int32(1) << (uint(at) % 32)
	goto C
c:
	if uint32(C) < 2 {
		goto a
	}
	if C&1 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = 1
	aH = a5 - aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a7 != 0 {
		goto K
	}
	k = 0
L:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(aH)) != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	a8 = Fn1135(m, b, int32(uint32(k)>>1))
	a = m.M
	c = m.StepsLeft
	goto a
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar+av)))
	if a2 == x {
		C = y
		D = as
		goto c
	}
	goto E
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(av+B<<2)))
	if a3 == x {
		C = A
		D = aB
		goto c
	}
	goto H
I:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4 + aF
	goto J
K:
	k = aG << (uint(32-a6) % 32)
	goto L
}
func Fn5424(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, r, S, s, c, T, f, t, j, u, g, v, w, x, y int32
	var k, z, A, B, U, C, D, E, F, G, l, n, o, H, V, I int32
	var J, K, p, q, L, W, X, N, O, Y, Z, h, aa, e, P, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, Q, aj int32
	_, _ = aa, af
	R = m.G0
	d = R - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	c = r + 120
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == s {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = -2
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = j * -480352335
	if uint32(u) <= 1 {
		goto g
	}
	g = u & t
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = int32(uint32(g) >> (uint(v) % 32))
	x = w << 2
	y = f + x
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		goto a
	}
	z = 32 - v
	if f != 0 {
		goto i
	}
	A = 0
j:
	B = f + A<<2
	if g == k&-2 {
		goto k
	}
l:
	C = -1
	D = int32(int64(C<<(uint(z)%32)) ^ int64(C))
	E = D & (w + 1)
	F = f + E<<2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto a
	}
	l = 2
	n = G
	o = E
	H = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == n&-2 {
		goto n
	}
o:
	I = (l + o) & D
	J = f + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		l = l + 1
		n = K
		o = I
		H = J
		goto m
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if P == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	ab = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	ac = m.T0[P].(func(*base.Module, int32, int32) int32)(m, ab, d+12)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if i != 0 {
		goto p
	}
q:
	if ac != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+160))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if ag != ah+ai {
		goto b
	}
	Q = 1
	m.StepsLeft = b - 1
	aj = Fn11036(m, e+168, Q, Q)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto e
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	g = t
	goto h
i:
	A = int32(1) << (uint(z) % 32)
	goto j
c:
	if uint32(p) < 2 {
		goto a
	}
	if p&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = 1
	O = X - N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != 0 {
		goto t
	}
	h = 0
u:
	if base.B2i32(uint32(h) < 5)|base.B2i32(uint32(int32(uint32(h)>>2)) < uint32(O)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn1135(m, c, int32(uint32(h)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(x+B)))
	if U == j {
		p = k
		q = y
		goto c
	}
	goto l
n:
	V = *(*int32)(unsafe.Add(a, uint32(B+o<<2)))
	if V == j {
		p = n
		q = H
		goto c
	}
	goto o
r:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + L
	goto s
t:
	h = N << (uint(32-Y) % 32)
	goto u
p:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, h, i, n, b, o, p, q, j, f, k, l, g, r int32
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e&1 == 0 {
		goto c
	}
d:
	b = d | 4
a:
	if l4&28 != 4 {
		goto e
	}
	f = b
f:
	if l4&1 != 0 {
		g = f
		goto b
	}
	k = f | 8192
	if l4&4 != 0 {
		goto g
	}
	l = k
h:
	if l4&8 == 0 {
		g = l
		goto b
	}
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = g | l4<<3&16
	m.StepsLeft = c - 1
	r = Fn5461(m, l0, l1, l2, l3, l4&255|l5<<8)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return r
c:
	h = e & 6
	if h != 0 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if n&2 == 0 {
		b = d
		goto a
	}
	goto d
i:
	if h != 4 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e&-8)+4))
	if base.B2i32(9 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&769 == 0) != 0 {
		b = d
		goto a
	}
	b = d | 8
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+1476))
	if e == q {
		goto j
	}
	j = b | 512
k:
	f = j
	goto f
j:
	j = b
	goto k
g:
	l = f
	goto h
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p int32
	_, _, _, _, _ = s, v, y, B, E
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+44))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+44))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+44))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+44))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+44))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn5496(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, o, b, p, j, k, e, q, f, c, g, r, s, l, n, t int32
	var u, v, w, x, y, h int32
	i = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(p)+88))
	k = *(*int32)(unsafe.Add(a, uint32(j)+248))
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = i
	if k == i {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+1100))
		if 1 < q {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(e)+160))
			*(*int32)(unsafe.Add(a, uint32(e)+160)) = f + 1
			c = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = *(*int32)(unsafe.Add(a, uint32(c)+84))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1304)))
			if r != 0 {
				h = f
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+1100))
				if s == 4 {
					h = f
				} else {
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(l)
					n = 12
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + n
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
					t = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 4
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
					u = *(*int32)(unsafe.Add(a, uint32(c)+88))
					m.StepsLeft = d - 1
					Fn5501(m, u, c, b+n)
					a = m.M
					d = m.StepsLeft
					v = *(*int32)(unsafe.Add(a, uint32(b)+4))
					w = *(*int32)(unsafe.Add(a, uint32(b)+8))
					*(*int32)(unsafe.Add(a, uint32(v))) = w
					x = 0
					*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(x)
					y = *(*int32)(unsafe.Add(a, uint32(e)+160))
					h = y - l
				}
			}
			*(*int32)(unsafe.Add(a, uint32(e)+160)) = h
		}
	}
	m.G0 = b + 16
	m.StepsLeft = d
	return
}
func Fn5587(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, n, i, j, c, e, k, o, f, p, q, r, l, s, t int32
	var u, g, v, w int32
	_, _ = r, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25457236
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		i = 32 - n
		j = int32(1) << (uint(i) % 32)
		c = j<<2 + d + 16
		e = d
		k = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if uint32(o) < 2 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c-8)))
				if base.B2i32(f == c+4)|base.B2i32(f == 0) != 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c-12)))
					q = *(*int32)(unsafe.Add(a, uint32(c)))
					r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(q<<2)))
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				}
			}
			l = k - 1
			if l != 0 {
				c = c + 28
				e = e + 4
				k = l
				continue
			}
			break
			break
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		t = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(int32(32)<<(uint(i)%32))))
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if g == l0+4 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(v))) = g
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5603(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, o, z, p, e, f, q, A, c, g, B, j, C, D, E int32
	var F, G, H, I, J, K, d, h, L, k, N, O, P, Q, R, S int32
	var T, U, V, r, s, W, X, Y, t, u, Z, aa, ab, v, w, x int32
	var ac, l, ad, ae, af, n, ag, ah, ai int32
	var aj int64
	_, _, _ = ab, af, ai
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto d
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t == 0 {
		goto h
	}
	w = t << 2
	if 12 <= uint32(w) {
		goto i
	}
	l = 4
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if int32(uint32(l)>>(uint(32-ae)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn2497(m, l0+32, l, 0)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != 4 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	y = m.G1
	o = y + 172
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = int32(1) << (uint(32-z) % 32)
	e = i
	f = i + p<<2
	q = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(A) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if c == 0 {
		goto b
	}
	g = c & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if C == 0 {
		goto b
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E == 1 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, I, c, K)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto a
	}
	h = d & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if N == 0 {
		goto a
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if P == 1 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, T, d, V)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = q - 1
	if r != 0 {
		e = e + 4
		f = f + 8
		q = r
		goto m
	}
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+68))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != H {
		goto b
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != S {
		goto a
	}
	goto q
f:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Y)
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto r
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aj&-256 + 286
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+48)), base.Ui32(int32(12)<<(uint(32-aa)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	x = 1
	ac = base.I32_div_u_s(w|2, int32(3))
	l = x << (uint(0-base.I32_clz(ac-x)) % 32)
	goto j
k:
	if n != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 4
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ag)+48)), base.Ui32(ah<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn5640(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, q, r, s, f, k, l, t, u, v, w, x, y, n, z int32
	var A, d, o, B, C, D, E, F, g, p, G, H, I, h, J, K int32
	var L, e, i, N int32
	_, _ = A, J
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = base.I64_extend_i32_u(l1) | -489626271744
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if j != l0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch q {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if t != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if u != 0 {
		goto a
	}
	if j != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(b)+172))
	x = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(w) < uint32(x) {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if y == 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	o = *(*int32)(unsafe.Add(a, uint32(d)+144))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+968))
	if C == 3 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if D != 99 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = F - 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) <= uint32(g) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = H - -1048576
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(I)+68))
	J = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(h)+1260)), base.Ui32(int32(1))))
	K = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+1276)), uint32(K))
	m.StepsLeft = c - 1
	Fn7353(m, h)
	a = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c
	return
k:
	L = m.G0
	e = L - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	i = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, i, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, N, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = i
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	k = 1
	if uint32(f) <= uint32(k) {
		goto l
	}
	l = f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	m.StepsLeft = c
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = s
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = r + 1
	goto b
l:
	l = k
	goto m
f:
	m.StepsLeft = c - 1
	v = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		goto k
	}
	goto g
h:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(n)
	z = *(*int32)(unsafe.Add(a, uint32(b)+252))
	A = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+2284)), base.Ui32(n)))
	goto i
j:
	m.StepsLeft = c - 1
	Fn10874(m, g, p)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, f, c, g, h, i, j, d, k, l, n, o, r, p, e, s int32
	var t int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch q - 1 {
	case 0:
		goto d
	case 1, 2, 3, 6:
		goto e
	case 4, 5:
		p = 16777216
		goto f
	case 7:
		goto g
	default:
	}
a:
	p = 0
f:
	m.StepsLeft = b
	return p
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b
	return t
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if r != 0 {
		goto a
	}
	e = o
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = c
	goto b
j:
	c = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(g) <= 14 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		c = i
		goto m
	}
	goto k
n:
	h = int32(1) << (uint(g) % 32)
	if h&19871 != 0 {
		goto l
	}
	if h&12384 != 0 {
		goto a
	}
	goto o
p:
	e = d
	goto b
h:
	d = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(k) <= 14 {
		goto r
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		d = n
		goto q
	}
	goto i
r:
	l = int32(1) << (uint(k) % 32)
	if l&19871 != 0 {
		goto p
	}
	if l&12384 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, h, e, l, i, f, n, d, o, p, q, r, s int32
	var t int64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	g = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + g
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(t)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	h = c + g
	m.StepsLeft = b - 1
	e = Fn5121(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == e {
		d = e
		goto a
	}
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	f = Fn5121(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != f {
		i = f
		goto d
	}
	d = f
a:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(s == 25457472)) | -515396075520
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(d != 0)
e:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
	goto b
}
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, h, e, n, i, f, o, d, p, q, r, s, j int32
	var t int64
	k = m.G0
	c = k - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	g = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + g
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(t)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	h = c + g
	m.StepsLeft = b - 1
	e = Fn5121(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == e {
		d = e
		goto a
	}
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	f = Fn5121(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != f {
		i = f
		goto d
	}
	d = f
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(25493792 <= uint32(j))&base.B2i32(uint32(j) < 25494656)) | -515396075520
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(d != 0)
e:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
	goto b
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var l, n, o int64
	e = m.G0
	b = e - 32
	m.G0 = b
	if l1 != 0 {
		l = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(l)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
		if l1 == 1 {
			*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			n = *(*int64)(unsafe.Add(a, uint32(l2)+24))
			*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(n)
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
			g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
			m.StepsLeft = c - 1
			d = Fn2323(m, l0, b+28, b+16, b+7)
			a = m.M
			c = m.StepsLeft
			if d != 0 {
				o = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
				*(*int64)(unsafe.Add(a, uint32(l2))) = o | -515396075520
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)+8))
			i = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			j = *(*int32)(unsafe.Add(a, uint32(b)+20))
			k = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(j))) = k
			m.G0 = b + 32
			m.StepsLeft = c
			return d
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, e, h, f, d, i, j, k, l int32
	var n, o int64
	g = m.G0
	b = g - 32
	m.G0 = b
	if l1 != 0 {
		n = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(n)
		e = l0 + 24
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = b + 20
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
		if l1 == 1 {
			*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			o = *(*int64)(unsafe.Add(a, uint32(l2)+24))
			*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(o)
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
			m.StepsLeft = c - 1
			d = Fn2019(m, l0, b+28, b+16, 2147483647)
			a = m.M
			c = m.StepsLeft
			if d != 0 {
				*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(i))) = j
			k = *(*int32)(unsafe.Add(a, uint32(b)+20))
			l = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			m.G0 = b + 32
			m.StepsLeft = c
			return base.B2i32(d != 0)
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, j, g, e, k, l, n, o int32
	var p, q, f int64
	var h float64
	i = m.G0
	b = i - 32
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(p)
	d = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if uint32(l1) <= 2 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(f) < 18446743528248705024 {
		goto d
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
e:
	m.StepsLeft = c - 1
	e = Fn2019(m, l0, b+28, b+16, base.I32_trunc_sat_f64_u(h))
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + 32
	m.StepsLeft = c
	return base.B2i32(e != 0)
a:
	goto c
d:
	h = base.F64_reinterpret_i64(f)
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
	goto g
}
func Fn5873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, d, h, e, i, p, j, q, r, s, t, k, u, v int32
	var w, g, l, x, n, y, z, A int32
	_, _, _ = s, w, A
	f = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d != 1 {
		goto b
	}
	l = f
c:
	x = *(*int32)(unsafe.Add(a, uint32(h+l<<2)))
	n = x & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = h
	i = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	j = p & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	k = t & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		goto g
	}
h:
	g = i + 2
	if d&-2 != g {
		e = e + 8
		i = g
		goto d
	}
	if d&1 == 0 {
		goto a
	}
	l = g
	goto c
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn5907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, e, r, s, c, k, f, l, n, t, o, u, v int32
	var w, p, q, x, g int32
	_, _ = v, w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if i != 0 {
		d = h
		j = i << 2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
			if r&1 != 0 {
				s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
				c = s & -8
			} else {
				c = e
			}
			k = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if k&3 != 1 {
			} else {
				f = k & -4
				if f == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(f)+8))
					if l != 0 {
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					n = c & -1048576
					t = *(*int32)(unsafe.Add(a, uint32(n)))
					if t == 0 {
						o = *(*int32)(unsafe.Add(a, uint32(n)+32))
						u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						if u == 5 {
							v = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(24))))
						} else {
						}
						w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(24))))
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			p = 4
			q = j - p
			if q != 0 {
				d = d + p
				j = q
				continue
			}
			break
			break
		}
		x = *(*int32)(unsafe.Add(a, uint32(l0)+288))
		g = x
	} else {
		g = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	if g != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 4
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, e, f, z, A, h, B, C, D, g, E, F, G, o, H int32
	var c, I, p, q, J, K, r, i, s, L, t, N, O, P, Q, d int32
	var u, v, j int32
	var k, w, x, l int64
	y = m.G0
	n = 16
	e = y - n
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + n
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(h != 25489032)&base.B2i32(h != 25489056) == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 3423, 3424, e+4)
	a = m.M
	b = m.StepsLeft
	j = G
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
c:
	o = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 16
	x = *(*int64)(unsafe.Add(a, uint32(p)))
	if x&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	j = 0
	goto d
e:
	if h == 25489056 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+24)))
	g = D
i:
	if g < 0 {
		goto j
	}
	w = base.I64_extend_i32_u(g) | -541165879296
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	j = 1
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(f+16)))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	g = C
	goto i
j:
	w = base.I64_reinterpret_f64(base.F64_convert_i32_u(g))
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(x)
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto l
	}
	goto g
m:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(l) {
		goto o
	}
	t = 0
p:
	switch t {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	t = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto p
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, o, l, p, n, q, d int32
	if uint32(l2) <= 2 {
		goto c
	}
	if uint32(l2) < 1073741823 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = o + l
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, l)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = p - 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn5977(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = q
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if n != 0 {
		d = n
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 == 1 {
		goto e
	}
	if base.I32_extend8_s(c) < 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if g == 255 {
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if h < 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	if i == 255 {
		goto a
	}
	j = f + g<<8 + i<<2
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto a
	}
	d = k
	goto b
e:
	j = f + c<<2 + 16384
	goto f
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, o, l, p, n, q, d int32
	if uint32(l2) <= 2 {
		goto c
	}
	if uint32(l2) < 1073741823 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = o + l
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, l)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = p - 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn5978(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	d = q
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if n != 0 {
		d = n
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 == 1 {
		goto e
	}
	if base.I32_extend8_s(c) < 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if g == 255 {
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if h < 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	if i == 255 {
		goto a
	}
	j = f + g<<8 + i<<2
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto a
	}
	d = k
	goto b
e:
	j = f + c<<2 + 16384
	goto f
}
func Fn5993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, z, c, A, r, P, d, g, Q, s, R, t, h, S, B int32
	var C, u, D, E, i, T, F, U, G, e, f, v, j, w, x, V int32
	var H, W, I, X, k, l, J, Y, K, Z, aa, ab, ac, ad, ae, af int32
	var n, y, ag, o, L, ah, N, ai, p int32
	q = 0
	O = m.G0
	z = 16
	c = O - z
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A&z == q {
		goto f
	}
	d = l1
	g = A
g:
	if g&1024 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k + 1
	m.StepsLeft = b - 1
	J = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto i
	}
	o = J
	L = g
j:
	if k != 0 {
		goto k
	}
l:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(o+k))) = uint8(ai)
	p = o
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
f:
	m.StepsLeft = b - 1
	r = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		p = q
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	d = r
	g = P
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&64 != 0 {
		goto m
	}
	s = Q
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + R<<(uint(t)%32)
	h = c + 4
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = S - B
	u = int32(uint32(C) >> (uint(t) % 32))
	D = u + t
	m.StepsLeft = b - 1
	E = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto o
	}
	e = C
	f = E
	v = B
p:
	if v != 0 {
		goto q
	}
	j = 2
r:
	if uint32(e) <= 31 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn320(m, j, int32(uint32(e)>>1), f, u)
	a = m.M
	b = m.StepsLeft
d:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(W)
	I = f
t:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = I
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = X
	goto a
m:
	s = d + 8
	goto n
o:
	i = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	F = Fn5610(m, T, i, D, i, l0)
	a = m.M
	b = m.StepsLeft
	if F == i {
		I = i
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	e = U - G
	f = F
	v = G
	goto p
q:
	j = v
	goto r
s:
	if uint32(e) < 2 {
		goto d
	}
	w = j
	x = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(V)
	H = w + 2
	if uint32(H) < uint32(j+e&30) {
		w = H
		x = x + 1
		goto u
	}
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = 0
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+968))
	if ac != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, Y+832)
	a = m.M
	b = m.StepsLeft
	switch K {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if y == 0 {
		p = q
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
	L = ag
	goto j
e:
	goto y
b:
	y = 0
	goto e
c:
	if n != 0 {
		y = n
		goto e
	}
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	af = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	n = af
	goto c
x:
	m.StepsLeft = b - 1
	ae = Fn1064(m, K, l)
	a = m.M
	b = m.StepsLeft
	n = ae
	goto c
w:
	m.StepsLeft = b - 1
	ad = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	n = ad
	goto c
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L&64 != 0 {
		goto z
	}
	N = ah
A:
	base.MemoryCopy(m, o, N, k)
	goto l
z:
	N = d + 8
	goto A
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, D, E, f, q, F, c, r, s, t, u, G, n, H int32
	var v, I, J, w, K, x, y, L, e, N, z, O, P, A, g, o int32
	var B, i, j, Q, R, C, S, p, T, U, V, W int32
	var h int64
	k = m.G0
	d = k + -64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[56])))
	if l1 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= E {
		goto d
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+55)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	F = m.G0
	c = F - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 184
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = r + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s != 0 {
		goto e
	}
f:
	n = 1
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0+n<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = H
	v = c + 12
	I = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	J = Fn6541(m, v, l, 1, k+-56, I)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if w != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3107(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 128
	if J != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	y = 8637602
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, l3, y)
	a = m.M
	b = m.StepsLeft
	e = k + -56
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if N&4 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if z == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	P = O & 251
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(P)
c:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	if g != 0 {
		goto l
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if T&1 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
p:
	m.G0 = d - -64
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8618754
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn11038(m, l0, l, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto p
e:
	t = 2
	u = *(*int32)(unsafe.Add(a, uint32(r)+568))
	if u == 0 {
		n = t
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+296))
	if G != u {
		n = t
		goto b
	}
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn3111(m, v, w, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		y = x
		goto k
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B != 0 {
		goto q
	}
	p = o
r:
	if g+12 != p {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
q:
	i = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if j != 0 {
		goto v
	}
w:
	C = i + 4
	if uint32(C) < uint32(o+B<<2) {
		i = C
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	p = S
	goto r
v:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if Q&1 != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto y
s:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto t
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	W = V & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(W)
	goto o
}
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, h, l, i, q, d, e, r, f, j, n, o, s, t, u int32
	var k, g, v int32
	_ = u
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if c != 0 {
		goto c
	}
	h = 0
d:
	l = c + h<<2
	i = l + h<<3
	if c == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(q) {
		f = l
		j = c
		goto a
	}
	d = h<<2 + c + 8
	e = c + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(d) {
		f = d
		j = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(r) < 2 {
		d = d + 8
		e = e + 4
		goto f
	}
	f = d
	j = e
a:
	if f != i {
		goto g
	}
b:
	m.StepsLeft = a
	return
c:
	h = int32(1) << (uint(32-p) % 32)
	goto d
e:
	f = l
	j = 0
	goto a
g:
	n = f
	o = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+12))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, n, 8397233)
	b = m.M
	a = m.StepsLeft
	k = o + 4
	g = n + 8
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(g) {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(v) < 2 {
		k = k + 4
		g = g + 8
		goto i
	}
j:
	if g != i {
		n = g
		o = k
		goto h
	}
	goto b
	goto b
}
func Fn6123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, l, e, f, B, C, n, g, D, E, F, o, G, c, H, p int32
	var q, I, J, r, h, s, K, t, L, N, O, P, d, u, v, i int32
	var j, w, x, y, z, k int64
	A = m.G0
	l = 16
	e = A - l
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + l
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 3513, 3517, e+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
c:
	o = e + 4
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	z = *(*int64)(unsafe.Add(a, uint32(p)))
	if z&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
e:
	w = *(*int64)(unsafe.Add(a, uint32(f+32)))
	g = base.I32_wrap_i64(w)
	if g != 0 {
		goto h
	}
	y = -541165879296
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	i = 1
	goto d
h:
	if g < 0 {
		goto j
	}
	x = w&4294967295 | -541165879296
k:
	y = x
	goto i
j:
	x = base.I64_reinterpret_f64(base.F64_convert_i32_u(g))
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(z)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto l
	}
	goto g
m:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto o
	}
	t = 0
p:
	switch t {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto p
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3518, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8397707
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6128(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3521, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8476295
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6132(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3522, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8480220
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6134(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3523, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8498150
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6136(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3524, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8476137
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6138(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3525, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8498158
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6140(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3526, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8504574
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6142(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3527, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8520976
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6144(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3528, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8447864
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6149(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3529, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8527892
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6151(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, n, C, D, E, g, F, G, H, I, J int32
	var o, K, L, p, N, O, P, Q, R, c, S, q, r, T, U, s int32
	var h, t, V, u, W, X, Y, Z, e, v, w, i, j, aa, ab, ac int32
	var k, x, l int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 3513, 3530, d)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	z = 8507046
	A = 8488466
	B = d + 12
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(n) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + n*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	i = 0
	goto d
g:
	m.StepsLeft = b - 1
	N = Fn6153(m, l0, d)
	a = m.M
	b = m.StepsLeft
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(l) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ac))
	goto i
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 28, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494080, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494080, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 1
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+240))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 30, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494128, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494128, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 2
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+248))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 31, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494152, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494152, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 2
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+256))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 32, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494176, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494176, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 4
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+264))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 33, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494200, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494200, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 4
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+272))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 34, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494224, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494224, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 4
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+280))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 35, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494248, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494248, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 8
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+288))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 36, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+292))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494272, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494272, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 1
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+296))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 37, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494296, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494296, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 8
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+304))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 38, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494320, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494320, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 8
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+312))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 39, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494344, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494344, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 2
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, v, ah, w, x, y, z, A, ai, aj, ak, al, c, B, am int32
	var C, an, D, ao, ap, aq, ar, E, k, F, G, as, H, I, J, K int32
	var at, au, av, L, N, O, aw, ax, l, n, o, d, f, ay, h, az int32
	var aA, P, p, aB, aC, q, aD, Q, R, aE, S, r, T, U, V, W int32
	var aF, aG, X, Y, Z, aH, aI, aa, aJ, g, aK, ab, ac, j, aL, s int32
	var i, t, aM, aN, ad, ae, aO, aP, aQ, aR, aS, aT, u int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v != 0 {
		goto g
	}
	al = m.G0
	c = al - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(B)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+232))
	if an != 0 {
		goto h
	}
	D = B + 72
	m.StepsLeft = b - 1
	ao = Fn6632(m, l0, D, 29, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = ar
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	H = Fn5881(m, l0, 25494104, as, k, 4, 8192)
	a = m.M
	b = m.StepsLeft
	I = 20
	J = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn1633(m, l0, 9, 0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = at
	N = av
	O = au
m:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = L
	n = ax
	o = aw
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	d = l
c:
	if d != 0 {
		goto n
	}
	Z = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto p
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = 4
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25494104, ah, v, w, 8192)
	a = m.M
	b = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	if x != 0 {
		A = 0
		m.StepsLeft = b - 1
		ai = Fn1633(m, l0, 9, A, e+12, A)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		d = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = 0
	goto c
h:
	E = C
	goto j
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	l = 0
	n = ap
	o = l0 + 12
	goto b
k:
	l = 0
	n = G
	o = F
	goto b
l:
	L = 0
	N = K
	O = J
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -515396075520
	T = 0
	m.StepsLeft = b - 1
	Fn1206(m, d, T, h+8)
	a = m.M
	b = m.StepsLeft
	U = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(U)
	V = l3 * 1
	if V == T {
		goto a
	}
	base.MemoryFill(m, U, int32(0), V)
a:
	X = 1
r:
	m.G0 = h + 16
	if X != 0 {
		goto s
	}
	Y = 0
t:
	Z = Y
	goto o
u:
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aG = Fn5308(m, aF+104, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if aG == W {
		X = W
		goto r
	}
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(P != 25489032)&base.B2i32(P != 25489056) == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(f) | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, d, 0, h+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|base.B2i32(q == 25454056) != 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD != 0 {
		goto y
	}
	Q = 24
z:
	R = p + Q
A:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(R + l2)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(base.B2i32(r == 25454080)|base.B2i32(r == 25454032) == 0)&base.B2i32(r != 25454056) != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(f+32)))
	if base.B2i32(af&-4294967296 == -498216206336)&base.B2i32(af&4294967295 != 0) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, f, 2, h+8)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto w
x:
	R = p
	goto A
y:
	Q = 96
	goto z
s:
	Y = d
	goto t
p:
	aa = 0
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+248))
	*(*int32)(unsafe.Add(a, uint32(ab)+248)) = aa
	if ac == aa {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < aL {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = s + 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	if aM != 0 {
		u = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if aN == 4 {
		u = s
		goto f
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(ad)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aP, i, g+ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(j)+160))
	u = aT - ad
f:
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = u
e:
	m.G0 = g + 16
	goto d
	goto d
}
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, y, z, k, A, B, C, D, b, l, E, F, n, G, H int32
	var I, J, K, L, N, O, P, d, o, p, q, f, Q, r, R, s int32
	var S, e, g, T, h, U int32
	var t, u, v, V, i, w, x int64
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j != 0 {
		goto c
	}
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y-16))))
	if z&8 != 0 {
		b = c
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if t&-4294967296 == -515396075520 {
		b = c
		goto a
	}
	k = base.I32_wrap_i64(t)
	if k == 0 {
		b = c
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if base.B2i32(u&8 == 0) == 0 {
		goto d
	}
	if u&16 == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A != 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if B != 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if C != 0 {
		b = 1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	b = base.B2i32(D != 0)
a:
	l = b
e:
	if l != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E-16))))
	if F&8 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 25489056 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n+16)))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494656 <= uint32(d)) != 0 {
		goto f
	}
	o = 25494368
	if uint32(d) < uint32(o) {
		goto g
	}
	p = o
h:
	if uint32(d) < 25494080 {
		goto i
	}
	q = p
j:
	f = base.I32_div_s(d-q, int32(24))
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(f)%32))&1 == 0) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[57])))
	r = Q
l:
	R = base.I32_div_u_s(L-N, r)
	s = R
m:
	if uint32(s) <= uint32(l1) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g != 0 {
		goto n
	}
	x = 0
o:
	*(*int64)(unsafe.Add(a, uint32(S+l1<<3))) = x
	return
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = j
	goto m
d:
	l = 1
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 1
	goto l
g:
	p = 25494080
	goto h
i:
	q = 25493792
	goto j
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(g) < 3 {
		goto p
	}
	h = T
q:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	if g != 1 {
		goto r
	}
	i = v
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&8 != 0 {
		goto t
	}
	w = i
u:
	x = w
	goto o
p:
	h = e + 8
	goto q
r:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	i = V<<32 | v
	goto s
t:
	w = 0 - i
	goto u
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, k, e, l, B, C, f, n, o, p, q, D, E, F, G, r int32
	var H, c, I, s, t, J, K, u, g, v, L, w, N, O, P, Q int32
	var d, x, y, h int32
	var i, z, j int64
	A = m.G0
	k = 16
	e = A - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 25493792
	o = 25494368
	if uint32(f) < uint32(o) {
		goto e
	}
	p = o
f:
	if uint32(f) < 25494080 {
		goto g
	}
	q = p
h:
	if base.B2i32(uint32(f) < uint32(n))|base.B2i32(25494656 <= uint32(f))|base.B2i32(f-q != 24) == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 3532, 3533, e+4)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	r = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	p = 25494080
	goto f
g:
	q = n
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn6373(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	h = D
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, c+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	t = base.I32_wrap_i64(z)
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	w = 0
p:
	switch w {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	w = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn6375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, k, e, l, B, C, f, n, o, p, q, D, E, F, G, r int32
	var H, c, I, s, t, J, K, u, g, v, L, w, N, O, P, Q int32
	var d, x, y, h int32
	var i, z, j int64
	A = m.G0
	k = 16
	e = A - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 25493792
	o = 25494368
	if uint32(f) < uint32(o) {
		goto e
	}
	p = o
f:
	if uint32(f) < 25494080 {
		goto g
	}
	q = p
h:
	if base.B2i32(uint32(f) < uint32(n))|base.B2i32(25494656 <= uint32(f))|base.B2i32(f-q != 24) == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 3532, 3534, e+4)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	r = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	p = 25494080
	goto f
g:
	q = n
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn6376(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	h = D
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, c+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	t = base.I32_wrap_i64(z)
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	w = 0
p:
	switch w {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	w = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, k, e, l, B, C, f, n, o, p, q, D, E, F, G, r int32
	var H, c, I, s, t, J, K, u, g, v, L, w, N, O, P, Q int32
	var d, x, y, h int32
	var i, z, j int64
	A = m.G0
	k = 16
	e = A - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 25493792
	o = 25494368
	if uint32(f) < uint32(o) {
		goto e
	}
	p = o
f:
	if uint32(f) < 25494080 {
		goto g
	}
	q = p
h:
	if base.B2i32(uint32(f) < uint32(n))|base.B2i32(25494656 <= uint32(f))|base.B2i32(f-q != 24) == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 3532, 3535, e+4)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	r = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	p = 25494080
	goto f
g:
	q = n
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn6378(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	h = D
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, c+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	t = base.I32_wrap_i64(z)
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	w = 0
p:
	switch w {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	w = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, k, e, l, B, C, f, n, o, p, q, D, E, F, G, r int32
	var H, c, I, s, t, J, K, u, g, v, L, w, N, O, P, Q int32
	var d, x, y, h int32
	var i, z, j int64
	A = m.G0
	k = 16
	e = A - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	n = 25493792
	o = 25494368
	if uint32(f) < uint32(o) {
		goto e
	}
	p = o
f:
	if uint32(f) < 25494080 {
		goto g
	}
	q = p
h:
	if base.B2i32(uint32(f) < uint32(n))|base.B2i32(25494656 <= uint32(f))|base.B2i32(f-q != 24) == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 3532, 3536, e+4)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	r = e + 4
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	p = 25494080
	goto f
g:
	q = n
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn6380(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	h = D
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, c+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	t = base.I32_wrap_i64(z)
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	w = 0
p:
	switch w {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	d = 8477382
	goto a
t:
	d = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto a
v:
	d = 8411591
	goto a
x:
	d = 8479425
	goto a
w:
	d = 8493787
	goto a
q:
	d = 8480040
	goto a
r:
	d = 8529440
	goto a
o:
	w = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, N, r, b, O, P, Q, h, e, R, S, g, s, T, U, t int32
	var u, V, j, v, i, w, k, l, x, y, z, A, W, B, C, D int32
	var E, n, o, p, F, X, G, H, I, q, Y, f, Z, aa, J, ab int32
	var ac, ad, K, ae, af, ag, L int32
	var ah int64
	d = 0
	N = m.G0
	r = 32
	b = N - r
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O+r)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	h = Q + 104
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if R == d {
		f = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if S == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = e & 7
	if s != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 192
	if U&t == t {
		goto e
	}
	u = 20
f:
	V = *(*int32)(unsafe.Add(a, uint32(e+u)))
	j = V
b:
	v = j * -1640531527
	if uint32(v) <= 1 {
		goto g
	}
	i = v & -2
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = int32(uint32(i) >> (uint(w) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if l == 0 {
		f = d
		goto a
	}
	x = 32 - w
	if g != 0 {
		goto i
	}
	y = 0
j:
	z = g + y<<2
	if i == l&-2 {
		goto k
	}
l:
	B = -1
	C = int32(int64(B<<(uint(x)%32)) ^ int64(B))
	D = C & (k + 1)
	E = *(*int32)(unsafe.Add(a, uint32(g+D<<2)))
	if E == 0 {
		f = d
		goto a
	}
	n = 2
	o = E
	p = D
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == o&-2 {
		goto n
	}
o:
	G = (n + p) & C
	H = *(*int32)(unsafe.Add(a, uint32(g+G<<2)))
	if H != 0 {
		n = n + 1
		o = H
		p = G
		goto m
	}
	f = d
a:
	if f != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	m.StepsLeft = c - 1
	K = Fn6997(m, l0, b+16, l2, l4)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	L = K
s:
	m.G0 = b + 32
	m.StepsLeft = c
	return L
t:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if s != 4 {
		j = e * -1640531527
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	j = T
	goto b
e:
	u = 28
	goto f
g:
	i = -2
	goto h
i:
	y = int32(1) << (uint(x) % 32)
	goto j
c:
	if uint32(I) < 2 {
		f = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Y
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ah | 4294967296
	f = 1
	goto a
k:
	A = z + k*12
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W == e {
		I = l
		q = A
		goto c
	}
	goto l
n:
	F = z + p*12
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == e {
		I = o
		q = F
		goto c
	}
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aa == 0 {
		goto t
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(J)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	L = J
	goto s
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	goto r
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, o, d, y, z, h, A, p, i, q, B, r, C, D, s, e int32
	var g, b, t, f, u, E, F, v, j, k, l, w, G, H, I, J int32
	var K, L, N int32
	var O, n int64
	x = m.G0
	o = 32
	d = x - o
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y+o)))
	h = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if h == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == 0 {
		goto c
	}
	p = h + 8
	if p != 0 {
		goto e
	}
	i = 4
f:
	if i != 0 {
		goto g
	}
	q = 4
h:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 8
	r = B & -8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	if uint32((C-5)&255) < 2 {
		goto i
	}
	s = 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	m.StepsLeft = c - 1
	e = Fn6491(m, l0, d+28, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = d + 32
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = p
	goto f
g:
	q = i
	goto h
i:
	s = r
	goto j
k:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O | -498216206336
	g = 4
	n = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(e+48))) = n
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if b == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if t != e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(g) < uint32(f) {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v = F + f
	if uint32(v) < uint32(g) {
		goto b
	}
	j = 5
	k = v
n:
	if uint32(g) < uint32(f) {
		goto o
	}
	l = f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	if uint32(j) < uint32(k) {
		goto q
	}
	w = j
r:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = w - l
s:
	goto l
t:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if G != 1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if H != 0 {
		goto a
	}
	if t != 0 {
		goto u
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(J) < uint32(K) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
	goto a
m:
	u = 5
	if uint32(u) < uint32(f) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = u
	k = E + f
	goto n
o:
	l = g
	goto p
q:
	w = k
	goto r
u:
	m.StepsLeft = c - 1
	I = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if I == 0 {
		goto t
	}
	goto d
	goto d
}
func Fn6554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, o, h, e, p, q, r, i, j, s, t, f, u int32
	var v, w, d, x, y int32
	var k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	g = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	e = c + g
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if i != 0 {
		goto d
	}
b:
	m.StepsLeft = b - 1
	s = Fn7006(m, l0, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto c
	}
	d = 0
a:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	f = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if u != f {
		d = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if base.B2i32(k != -515396075519)&base.B2i32(k&-4294967296 != -502511173632) != 0 {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6552(m, l0, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = w
	goto a
e:
	m.StepsLeft = b - 1
	t = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto c
	}
	d = 0
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6602(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, b, h, i, j, k, l, n, o, p, e, q, r, s int32
	var t, u, v, c, w, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch f - 1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	return int32(uint32(x) >> 7)
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	return v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if g != 1 {
		goto d
	}
	switch d {
	case 0, 7:
		goto e
	default:
	}
d:
	e = l0 + 44
	switch d {
	case 0, 1:
		c = e
		goto a
	default:
	case 7:
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	return t
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if !(uint32(i) <= uint32(h)) {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+368))
		return j
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch k {
	case 0, 1:
		c = b
		goto a
	default:
	case 7:
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	return p
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)+120))
	c = n + 20
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	c = r + 20
	goto a
}
func Fn6658(m *base.Module, l0 int32, l1 int32) {
	var P uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, u, Q, v, w, f, R, x, y, z, A, i, j, k int32
	var l, n, S, o, g, T, p, q, U, r, B, V, W, X, Y, C int32
	var Z, h, aa, ab, ac, ad, D, ae, af, ag, ah, E, F, ai, aj, G int32
	var ak, al, H, am, an, ao, ap, s, aq, ar, I, as, at, J, K, au int32
	var av, L, aw, ax, N, ay, az, aA, aB, t, aC, aD, O, aE int32
	_, _, _, _, _, _, _ = T, ac, ag, aq, as, aC, aE
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	u = e & 128
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = e & 15
	if v == d {
		j = d
		k = d
		goto a
	}
	w = m.G1
	f = w + 52
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R != x&1073741823 {
		p = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y - 1
	q = 0
d:
	if q == 0 {
		goto e
	}
	ah = m.G1
	E = 40
	*(*int32)(unsafe.Add(a, uint32(ah+E))) = q
	F = 8530192
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+E)))
	m.StepsLeft = b - 1
	G = Fn927(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	if ak < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	H = al
g:
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	an = *(*int32)(unsafe.Add(a, _consts[16]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ao == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ap = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	s = 25925896
	m.StepsLeft = b - 1
	aq = Fn985(m, F, ap, 1, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, s)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	ar = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	I = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, G, ar, 1, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = an
	*(*int32)(unsafe.Add(a, _consts[15])) = am
	if base.B2i32(H == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	at = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(at+J))) = D
	K = 8530256
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, av)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	if aw < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ax = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = ax
m:
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aA == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aB = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	aC = Fn985(m, K, aB, 1, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, t)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	aD = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	aE = Fn985(m, L, aD, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = az
	*(*int32)(unsafe.Add(a, _consts[15])) = ay
	if base.B2i32(N == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = p
	goto d
a:
	l = c + 4
q:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(n), base.Ui32(j)))
	if n != S {
		goto q
	}
	o = 0
	if base.B2i32(v == o)|base.B2i32(u == o) == o {
		goto r
	}
s:
	g = 0
	if base.B2i32(Q == g)&base.B2i32(g <= n) != 0 {
		p = g
		goto b
	}
	T = base.AtomicNotify(m, l, int32(0), int32(1))
	p = g
	goto b
c:
	if u != 0 {
		goto t
	}
u:
	z = x << 1 & (e << 29) >> 31 & 2147483647
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	if i == w+124 {
		j = z
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = A
	j = z
	k = f
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto s
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = Fn1044(m, ad)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	r = 0
	B = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V+r)))
	X = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+324))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	C = B + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(C) < uint32(Z) {
		r = r + 4
		B = C
		goto z
	}
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto y
f:
	H = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	N = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn6716(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, B, k, C, D, E, F, G, l, H, n, o, p, I, J int32
	var q, K, r, s, f, g, L, d, N, t, h, u, v, w, i, O int32
	var P, x, Q, R, y, S, T, U, V, z, j, W, X, Y, A int32
	_ = W
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if C != 0 {
		goto c
	}
	l = e - -64
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-256)))))
	n = int32(uint32(c) >> 3)
	if int32(uint32(H)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	o = 1
	p = n&131071 + o
	I = 0
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(p)>>3)&32764-256)))))
	if int32(uint32(J)>>(uint(p)%32))&o == I {
		goto a
	}
	q = 7
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[11])))
	if uint32(q) <= uint32(r) {
		goto d
	}
	s = r
e:
	f = c | s
	g = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if t != 0 {
		goto f
	}
	w = g
g:
	i = f & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(f&-8-8)))
	x = P & -4
i:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 1 {
		goto j
	}
	z = w
k:
	if z == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	W = 8
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	Y = X - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(Y))
b:
	m.G0 = d + 16
a:
	m.StepsLeft = b
	return l0
c:
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, E, c, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
d:
	s = q
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(t)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if h != 0 {
		goto l
	}
m:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(v)
	w = v
	goto g
l:
	u = 0
	m.StepsLeft = b - 1
	Fn1154(m, h, 8495374, u, d+8, 31, u)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	A = 0
	m.StepsLeft = b - 1
	Fn10874(m, A, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = i + 32
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)+3444))
	if S == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+3440))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn3524(m, U, f)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	z = V
	goto k
}
func Fn6734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, t, d, g, u, h, i, j, e, v, k, l, n, w, o int32
	var p, q, f, x, r, s, y int32
	var A, B int64
	z = m.G0
	c = z - 48
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6416(m, l0, l2, l1, 25355324)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	if base.B2i32(g == 0)|base.B2i32(g != u) != 0 {
		k = g
		l = u
		goto b
	}
	h = d + 1
	i = 8529441
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto b
	}
	v = 1
	if e == j {
		h = h + v
		i = i + v
		goto e
	}
	k = e
	l = j
b:
	if k-l != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	Fn11038(m, l0, 19, c+16, 3)
	b = m.M
	a = m.StepsLeft
h:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return
d:
	A = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+4)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8428180
	if A<<32 == -532575944704 {
		goto i
	}
	t = 8529440
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn11038(m, l0, 16, c, 1)
	b = m.M
	a = m.StepsLeft
	goto a
i:
	t = 8480040
	goto j
k:
	B = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+4)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	if B<<32 == -532575944704 {
		goto l
	}
	y = 8529440
m:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = y
	m.StepsLeft = a - 1
	Fn11038(m, l0, 53, c+32, 3)
	b = m.M
	a = m.StepsLeft
	goto h
f:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(n == 0)|base.B2i32(n != w) != 0 {
		r = n
		s = w
		goto c
	}
	o = d + 1
	p = 8480041
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	x = 1
	if f == q {
		o = o + x
		p = p + x
		goto n
	}
	r = f
	s = q
c:
	if r-s != 0 {
		goto k
	}
	goto g
l:
	y = 8480040
	goto m
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, g, r, h, i, s, t, u, j, v, k, d, w, e, x int32
	var l, y, z, A, n, B, C, o, D, E, F, p, G, c int32
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = k + 72
	w = *(*int32)(unsafe.Add(a, uint32(k)+72))
	e = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if l2 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if C != 0 {
		goto d
	}
	o = 0
	m.StepsLeft = b - 1
	D = Fn6632(m, l0, d, 67, 1)
	a = m.M
	b = m.StepsLeft
	if D == o {
		c = o
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	p = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(p)+540))
	c = G
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	m.StepsLeft = b
	return base.B2i32(c != 0)
b:
	if l2 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	q = *(*int32)(unsafe.Add(a, uint32(f)+72))
	g = *(*int32)(unsafe.Add(a, uint32(q+56)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+520))
	if r != 0 {
		goto g
	}
	h = 0
	i = f + 72
	m.StepsLeft = b - 1
	s = Fn6632(m, l0, i, 65, 1)
	a = m.M
	b = m.StepsLeft
	if s == h {
		c = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t+56)))
	j = u
h:
	v = *(*int32)(unsafe.Add(a, uint32(j)+524))
	c = v
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b
	return 1
g:
	j = g
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if x != 0 {
		goto i
	}
	l = 0
	m.StepsLeft = b - 1
	y = Fn6632(m, l0, d, 66, 1)
	a = m.M
	b = m.StepsLeft
	if y == l {
		c = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z+56)))
	n = A
j:
	B = *(*int32)(unsafe.Add(a, uint32(n)+532))
	c = B
	goto a
i:
	n = e
	goto j
d:
	p = e
	goto e
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, K, d, L, N, c, b, O, P, Q, i, p, q, r, R, S int32
	var T, s, U, t, V, W, j, X, Y, Z, aa, u, v, e, w, x int32
	var y, z, A, ab, B, k, l, ac, ad, C, ae, D, h int32
	var E, af, ag, ah, ai, aj, F, ak, G, H, al, am int64
	var n float32
	var o, I, J float64
	g = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(g)
	m.StepsLeft = f - 1
	L = Fn6859(m, l0, l1, l2, d+12, d)
	a = m.M
	f = m.StepsLeft
	if L == g {
		h = g
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N == 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	c = base.I32_wrap_i64(E)
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch base.I32_wrap_i64(int64(uint64(E)>>32))&255 - 3 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c&24 != 0 {
		h = g
		goto b
	}
	l = int32(uint32(c) >> 8)
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	C = int32(uint32(ad)>>6) & 31
	if uint32(l) < uint32(C) {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = ae + (l-C)<<3
j:
	am = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = am
d:
	h = 1
b:
	m.G0 = d + 16
	m.StepsLeft = f
	return h
f:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	goto d
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = 25494368
	if uint32(i) < uint32(p) {
		goto k
	}
	q = p
l:
	if uint32(i) < 25494080 {
		goto m
	}
	r = q
n:
	R = base.I32_div_s(i-r, int32(24))
	switch R {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9, 10:
		B = 0
		goto e
	case 11:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int64)(unsafe.Add(a, uint32(O+c<<3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
	goto d
c:
	h = k
	goto b
e:
	k = B
	goto c
a:
	B = 1
	goto e
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b+40)))
	al = int64(*(*int8)(unsafe.Add(a, uint32(ab+c))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = al&4294967295 | -541165879296
	goto a
x:
	aa = *(*int32)(unsafe.Add(a, uint32(b+40)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aa+c<<1))))
	v = u << 16 & -2147483648
	e = u & 32767
	if e != 0 {
		goto y
	}
	A = v
z:
	G = base.I64_extend_i32_u(A) << 32
	J = base.F64_reinterpret_i64(G)
	if base.F64_ne(J, J) != 0 {
		goto A
	}
	H = G
B:
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	goto a
w:
	Z = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(Z+c))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak | -541165879296
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
	o = *(*float64)(unsafe.Add(a, uint32(Y+c<<3)))
	if base.F64_ne(o, o) != 0 {
		goto C
	}
	I = o
D:
	*(*float64)(unsafe.Add(a, uint32(l3))) = I
	goto a
u:
	X = *(*int32)(unsafe.Add(a, uint32(b+40)))
	n = *(*float32)(unsafe.Add(a, uint32(X+c<<2)))
	if base.F32_eq(n, n) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
t:
	W = *(*int32)(unsafe.Add(a, uint32(b+40)))
	j = *(*int32)(unsafe.Add(a, uint32(W+c<<2)))
	if j < 0 {
		goto F
	}
	F = base.I64_extend_i32_u(j) | -541165879296
G:
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(V+c<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj | -541165879296
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(b+40)))
	t = 1
	ai = int64(*(*uint16)(unsafe.Add(a, uint32(U+c<<(uint(t)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ai | -541165879296
	k = t
	goto c
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+40)))
	s = 1
	ah = int64(*(*int16)(unsafe.Add(a, uint32(T+c<<(uint(s)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah&4294967295 | -541165879296
	k = s
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(S+c))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag | -541165879296
	goto a
k:
	q = 25494080
	goto l
m:
	r = 25493792
	goto n
F:
	F = base.I64_reinterpret_f64(base.F64_convert_i32_u(j))
	goto G
E:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_promote_f32(n)
	goto a
C:
	I = math.Float64frombits(uint64(0x7ff8000000000000))
	goto D
y:
	w = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(e)))%32)) | int64(v))
	if uint32(e) <= 1023 {
		goto H
	}
	y = w
	z = e
I:
	A = y + z<<10
	goto z
H:
	x = base.I32_clz(e) - 21
	y = w - x<<20
	z = e << (uint(x) % 32)
	goto I
A:
	H = 9221120237041090560
	goto B
i:
	D = b + l<<3 + 16
	goto j
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, c, d, h, e, l, n, i, o, p, q, r, s, C, t int32
	var u, D, v, E, j, k, F, G, w, x, H, I, J, y, K, z int32
	var L, g, N, O int32
	var A int64
	f = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l1) | -515396075520
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_wrap_i64(int64(uint64(A) >> 32))
	e = base.I32_wrap_i64(A)
	if uint32(e) <= 2 {
		goto d
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+160))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = C + t
	u = 0
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, u)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = D - t
	k = u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	if k == 0 {
		g = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	w = Fn1835(m, G, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		g = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if x == H {
		goto f
	}
	y = x
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(K+y<<2))) = w
	z = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = L + z
	g = z
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 32
	m.StepsLeft = b
	return g
c:
	k = j
	goto e
a:
	m.StepsLeft = b - 1
	E = Fn5977(m, d, h, e, f)
	a = m.M
	b = m.StepsLeft
	j = E
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	if v != 0 {
		j = v
		goto c
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if e == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 1 {
		goto i
	}
	if base.I32_extend8_s(i) < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))))
	if o == 255 {
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if p < 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))))
	if q == 255 {
		goto a
	}
	r = n + o<<8 + q<<2
j:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto a
	}
	j = s
	goto c
i:
	r = n + i<<2 + 16384
	goto j
f:
	m.StepsLeft = b - 1
	I = Fn11117(m, l0+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		g = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	y = J
	goto g
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, c, d, g, e, i, q, h, r, s, Q, t, R, S, T int32
	var n, o, u, v, p, w, x, U, y, z, A, j, V, B, C, D int32
	var E, F, G, W, X, H, Y, I, Z, aa, k, ab, ac, J, K, ad int32
	var ae, af, L, ag, N, ah, l, ai, aj int32
	var O int64
	f = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l1) | -515396075520
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	g = base.I32_wrap_i64(int64(uint64(O) >> 32))
	e = base.I32_wrap_i64(O)
	if g != 0 {
		goto e
	}
	i = 2
f:
	if uint32(e) <= 15 {
		goto g
	}
	m.StepsLeft = b - 1
	W = Fn330(m, i, e)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto b
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+160))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = X + H
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = Y - H
	I = f
h:
	k = I
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	if k == 0 {
		l = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn1835(m, ac, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		l = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if K == ad {
		goto i
	}
	L = K
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(ag+L<<2))) = J
	N = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ah + N
	l = N
c:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c + 32
	m.StepsLeft = b
	return l
e:
	i = g
	goto f
b:
	m.StepsLeft = b - 1
	aa = Fn5975(m, d, g, e, f)
	a = m.M
	b = m.StepsLeft
	k = aa
	goto d
a:
	m.StepsLeft = b - 1
	Z = Fn5976(m, d, g, e, f)
	a = m.M
	b = m.StepsLeft
	k = Z
	goto d
g:
	if e == 0 {
		goto b
	}
	q = e & 3
	if 4 <= uint32(e) {
		goto k
	}
	u = f
	v = f
l:
	p = i + v<<1
	w = u
	x = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	y = U | w
	z = x - 1
	if z != 0 {
		p = p + 2
		w = y
		x = z
		goto m
	}
	A = y
n:
	if uint32(A&65535) <= 255 {
		goto b
	}
	if 2 < uint32(e) {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	V = *(*int32)(unsafe.Add(a, uint32(d)+112))
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	if e == 1 {
		goto o
	}
	if 127 < uint32(j) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	if C == 255 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 127 < uint32(D) {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[55]))))
	if E == 255 {
		goto a
	}
	F = B + C<<8 + E<<2
p:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		I = G
		goto h
	}
	goto a
k:
	h = i
	r = f
	s = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	t = 4
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h+t))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	n = Q | (R | (S | (T | r)))
	o = s + t
	if e&12 != o {
		h = h + 8
		r = n
		s = o
		goto q
	}
	if q == 0 {
		A = n
		goto n
	}
	u = n
	v = o
	goto l
o:
	if 255 < uint32(j) {
		goto a
	}
	F = B + j<<2 + 16384
	goto p
i:
	m.StepsLeft = b - 1
	ae = Fn11117(m, l0+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		l = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	L = af
	goto j
}
func Fn6956(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, i, n, f, c, d, o, g, p, q, r, s, t, u int32
	var v, w, x, j, y, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25516892
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	h = e
c:
	if h != 4 {
		goto d
	}
e:
	m.StepsLeft = b
	return l0
b:
	n = m.G1
	f = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if p == 0 {
		goto a
	}
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(q)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if r == 1 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, v, c, x)
	a = m.M
	b = m.StepsLeft
a:
	j = f + 4
	if uint32(j) < uint32(e+i<<2) {
		f = j
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = y
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	u = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if t != u {
		goto a
	}
	goto h
d:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, d, e, f, g, l, h, n, o, p, q, r, i int32
	var s int64
	_ = r
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	d = 1
	if l4&d != 0 {
		goto a
	}
	e = 68
b:
	if l4&4 != 0 {
		goto c
	}
	f = 3
d:
	if l4&2 != 0 {
		goto e
	}
	g = 48
f:
	l = l4<<6&512 | (e | f | g)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(l)
	h = b + 4
	m.StepsLeft = c - 1
	n = Fn7000(m, l0, l1, l2, b+24, h)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if n != 0 {
		goto g
	}
h:
	i = 0
i:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
a:
	e = 76
	goto b
c:
	f = 1
	goto d
e:
	g = 16
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		i = d
		goto i
	}
	m.StepsLeft = c - 1
	r = Fn1070(m, h, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn7003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, f, q, g, r, h, i, s, j, t, d, u, e, v, k int32
	var l, n, w, o, x int32
	c = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(q) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(v)
	o = l
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = x - 1
	m.G0 = c
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b - 1
	w = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	o = w
	goto k
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(r) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(s)+568))
	if j == 0 {
		d = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if t != j {
		d = i
		goto a
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(u) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn7036(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, i, n, f, c, d, o, g, p, q, r, s, t, u int32
	var v, w, x, j, y, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25516892
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	h = e
c:
	if h != 4 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	n = m.G1
	f = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if p == 0 {
		goto a
	}
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(q)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if r == 1 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, v, c, x)
	a = m.M
	b = m.StepsLeft
a:
	j = f + 4
	if uint32(j) < uint32(e+i<<2) {
		f = j
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = y
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	u = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if t != u {
		goto a
	}
	goto h
d:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, g, k, q, r, s, l, n, o, c, d, t int32
	var u, v, w, x, y, z, A, B, C, D, E, p int32
	_, _, _, _, _ = s, v, y, B, E
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		i = h << 2
		f = i - 4
		j = 12
		if f&j != j {
			g = e
			k = 0 - (int32(uint32(f)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = *(*int32)(unsafe.Add(b, uint32(l1)))
				r = *(*int32)(unsafe.Add(b, uint32(q)+24))
				m.StepsLeft = a - 1
				s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				l = g + 4
				n = k + 1
				if n != 0 {
					g = l
					k = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = e
		}
		if uint32(f) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+24))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+24))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+24))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, d)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+24))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				p = c + 16
				if p != e+i {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, n, o, p, q, r, s, i, c, j, t, u int32
	var v, k, w, x, y, z, A, B, C, D, E, l int32
	_, _, _, _, _, _ = p, s, v, y, B, E
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		f = e << 3
		g = 8
		h = f - g
		if h&g == 0 {
			n = *(*int32)(unsafe.Add(b, uint32(l1)))
			o = *(*int32)(unsafe.Add(b, uint32(n)+12))
			m.StepsLeft = a - 1
			p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8538971)
			b = m.M
			a = m.StepsLeft
			q = *(*int32)(unsafe.Add(b, uint32(l1)))
			r = *(*int32)(unsafe.Add(b, uint32(q)+24))
			m.StepsLeft = a - 1
			s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+4, 8538844)
			b = m.M
			a = m.StepsLeft
			i = d + 8
		} else {
			i = d
		}
		if h == 0 {
		} else {
			c = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				j = 8538971
				t = *(*int32)(unsafe.Add(b, uint32(l1)))
				u = *(*int32)(unsafe.Add(b, uint32(t)+12))
				m.StepsLeft = a - 1
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, j)
				b = m.M
				a = m.StepsLeft
				k = 8538844
				w = *(*int32)(unsafe.Add(b, uint32(l1)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+24))
				m.StepsLeft = a - 1
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, k)
				b = m.M
				a = m.StepsLeft
				z = *(*int32)(unsafe.Add(b, uint32(l1)))
				A = *(*int32)(unsafe.Add(b, uint32(z)+12))
				m.StepsLeft = a - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, j)
				b = m.M
				a = m.StepsLeft
				C = *(*int32)(unsafe.Add(b, uint32(l1)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+24))
				m.StepsLeft = a - 1
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, k)
				b = m.M
				a = m.StepsLeft
				l = c + 16
				if l != d+f {
					c = l
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7141(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, e, r, d, s, h, t, u, v, w, i, x, y, z int32
	var A, f, B, j, k, C, l int32
	var n, o, p, D, E, F int64
	q = m.G0
	c = q - 32
	m.G0 = c
	g = 16
	e = c + g
	r = m.G0
	d = r - g
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	h = Fn918(m, s, 1, d+8)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		t = m.G1
		*(*int32)(unsafe.Add(a, uint32(t+40))) = h
	} else {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
		n = *(*int64)(unsafe.Add(a, uint32(d)+8))
		o = 1000000000
		p = base.I64_div_u_s(n, o)
		*(*int64)(unsafe.Add(a, uint32(e))) = p
		D = n - p*o
		*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(D)
	}
	m.G0 = d + 16
	E = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E + F*1000000000
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, _consts[61]))
		if v == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, _consts[62]))
			if w == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, _consts[63]))
				if i == 0 {
				} else {
					x = *(*int32)(unsafe.Add(a, _consts[64]))
					y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
					if y < 3 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
						A = *(*int32)(unsafe.Add(a, uint32(z)+8))
						f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
						B = *(*int32)(unsafe.Add(a, uint32(f)+40))
						j = *(*int32)(unsafe.Add(a, uint32(f)+8))
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
						*(*int32)(unsafe.Add(a, uint32(c))) = f & 16777215
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = B - j
						if A != 0 {
							k = 8492437
						} else {
							k = 8509898
						}
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
						m.StepsLeft = b - 1
						Fn2034(m, 25936688, i, 3, 8588538, c)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2920)))
	if C != 0 {
		*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = l0 + 984
		*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = l
		m.StepsLeft = b - 1
		Fn2613(m, l0+1044, l)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn4353(m, l0+1064)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn7170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, B, k, C, D, E, F, G, H, l, I, n, o, p, J int32
	var K, q, L, r, s, f, g, N, d, O, t, h, u, v, w, i int32
	var P, Q, x, R, S, y, T, U, V, W, z, j, X, Y, Z, A int32
	var aa int32
	_ = X
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if C != 0 {
		goto c
	}
	l = e - -64
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-256)))))
	n = int32(uint32(c) >> 3)
	if int32(uint32(I)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	o = 1
	p = n&131071 + o
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(p)>>3)&32764-256)))))
	if int32(uint32(K)>>(uint(p)%32))&o == J {
		goto a
	}
	q = 7
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[11])))
	if uint32(q) <= uint32(r) {
		goto d
	}
	s = r
e:
	f = c | s
	g = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	O = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if t != 0 {
		goto f
	}
	w = g
g:
	i = f & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f&-8-8)))
	x = Q & -4
i:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != 1 {
		goto j
	}
	z = w
k:
	if z == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	X = 8
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	Z = Y - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(Z))
b:
	m.G0 = d + 16
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return aa
c:
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, E, c, G)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return H
d:
	s = q
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(t)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if h != 0 {
		goto l
	}
m:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(v)
	w = v
	goto g
l:
	u = 0
	m.StepsLeft = b - 1
	Fn1154(m, h, 8495374, u, d+8, 31, u)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	A = 0
	m.StepsLeft = b - 1
	Fn10874(m, A, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = i + 32
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)+3444))
	if T == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+3440))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn3524(m, V, f)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	z = W
	goto k
}
func Fn7230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, o, c, I, J, K, p, k, L, i, g, N, l, h, O, n int32
	var q, r, P, s, t, Q, R, S, d, u, T, v, w, e, x, U int32
	var V, y, W, X, z, A, B, C, D, j, Y, E, Z, aa int32
	var f, F, G int64
	_ = T
	H = m.G0
	o = 16
	c = H - o
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I-8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	p = *(*int32)(unsafe.Add(a, uint32(J+o)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+96))
	f = base.I64_extend_i32_u(k)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	switch L {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = c + 16
	m.StepsLeft = b
	return E
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Y-16))) = G
	E = 1
	goto b
e:
	if k < 0 {
		goto g
	}
	F = f | -541165879296
h:
	G = F
	goto c
i:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	E = i
	goto b
f:
	i = 0
	if f == 0 {
		goto j
	}
	T = base.B2i32(uint64(f) < 4294967296)
	if uint64(f) < 4294967296 {
		goto k
	}
	v = 2
l:
	w = 0
	m.StepsLeft = b - 1
	e = Fn5350(m, l0, v, w, i)
	a = m.M
	b = m.StepsLeft
	if e == w {
		D = i
		goto m
	}
	x = e + 8
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(V) < 3 {
		goto n
	}
	y = U
o:
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(f)
	if uint64(f) < 4294967296 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(X) < 3 {
		goto q
	}
	z = W
r:
	A = z
	B = base.I32_wrap_i64(int64(uint64(f) >> 32))
	C = e
s:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	D = C
m:
	j = D
d:
	if j == 0 {
		goto i
	}
	G = base.I64_extend_i32_u(j) | -493921239040
	goto c
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1313)))
	if uint32(i) < uint32(N) {
		goto t
	}
	m.StepsLeft = b - 1
	S = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = S
a:
	if d == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(u))
	A = d
	B = u
	C = d
	goto s
t:
	l = g + 1424
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	q = n + 24
	if !(uint32(q) <= uint32(O)) {
		m.StepsLeft = b - 1
		R = Fn3395(m, l0, 1, 42, 16, l)
		a = m.M
		b = m.StepsLeft
		d = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = l | r
	P = *(*int32)(unsafe.Add(a, uint32(g)+1440))
	s = P + r
	*(*int32)(unsafe.Add(a, uint32(g)+1440)) = s
	t = n + 8
	if s != 200 {
		d = t
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1432)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = l
	d = t
	goto a
u:
	j = 0
	goto d
k:
	v = 1
	goto l
n:
	y = x
	goto o
p:
	j = e
	goto d
q:
	z = x
	goto r
g:
	F = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto h
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, e, h, d, i, q, r, s, t, j, u, v, w int32
	var x, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = p
	h = g << 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto a
	}
	i = 1
	switch d&(d<<(uint(i)%32)^-1)&3 - i {
	case 0:
		goto a
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8413418)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto g
	}
	j = 0
h:
	f = j
i:
	if d == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
a:
	l = 4
	n = h - l
	if n != 0 {
		e = e + l
		h = n
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d & -4
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8413418)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto j
	}
	k = 0
k:
	f = k
	goto i
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = t
	goto h
j:
	k = x | 2
	goto k
}
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, H, b, e, d, t, u, h, i, v, w, j, k, l, n, o int32
	var g, x, y, p, q, z, f, I, J, A, B, K, L, r, C, D int32
	var E, F, G int32
	s = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	m.StepsLeft = c - 1
	e = Fn1018(m, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if e != 0 {
		goto d
	}
	A = s
	B = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if e != 0 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	D = 1
	if r == D {
		goto l
	}
	E = r
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	F = 1
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G != 1 {
		goto o
	}
p:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
d:
	d = b + 4
	t = 1
	if e != t {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 1 {
		p = t
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto r
	}
	if 1073741823 < uint32(k) {
		goto s
	}
	l = 1
	n = k << (uint(l) % 32)
	o = j
	g = n | base.B2i32(n != l<<(uint(0-base.I32_clz(n-l))%32))
c:
	m.StepsLeft = c - 1
	x = Fn1064(m, o, g)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = 1
u:
	f = y
a:
	if f == 0 {
		F = 0
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = I + e
	B = J
	goto e
b:
	m.StepsLeft = c - 1
	q = Fn1061(m, p)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	f = 1
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = u + e
	if base.B2i32(uint32(h) < uint32(u))|base.B2i32(1073741823 < uint32(h)) != 0 {
		y = 0
		goto u
	}
	i = 1
	v = i << (uint(0-base.I32_clz(h-i)) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != i {
		o = w
		g = v
		goto c
	}
	p = v
	goto b
r:
	o = j
	g = 1
	goto c
s:
	f = 0
	goto a
t:
	f = 0
	goto a
v:
	f = 0
	goto a
w:
	base.MemoryCopy(m, q, int32(1), z)
	goto x
f:
	base.MemoryCopy(m, B, l0, e)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	goto i
j:
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
	goto k
l:
	E = D
	goto m
o:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto p
}
func Fn7365(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, f, k, W, v, g, w, X, l, x, d, Y, Z, c, aa, e int32
	var y, n, z, h, A, B, C, D, o, E, F, G, ab, H, I, J int32
	var K, L, p, q, r, N, ac, O, P, Q, s, t, R, ad, ae, S int32
	var T, af, ag, i, ah, U, ai, j, u, aj, ak int32
	_ = ah
	V = m.G0
	f = V - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		goto d
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ai != 0 {
		goto b
	}
	j = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == j {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return l0
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	v = int32(1) << (uint(32-W) % 32)
	g = k
	w = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(X) < 2 {
		goto a
	}
	l = g + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Y != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if Z == l {
		goto g
	}
	c = d + 128
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = -2
	n = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = n * -480352335
	if uint32(z) <= 1 {
		goto h
	}
	h = z & y
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(uint32(h) >> (uint(A) % 32))
	C = B << 2
	D = e + C
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		goto a
	}
	E = 32 - A
	if e != 0 {
		goto j
	}
	F = 0
k:
	G = e + F<<2
	if h == o&-2 {
		goto l
	}
m:
	H = -1
	I = int32(int64(H<<(uint(E)%32)) ^ int64(H))
	J = I & (B + 1)
	K = e + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	p = 2
	q = L
	r = J
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q&-2 {
		goto o
	}
p:
	O = (p + r) & I
	P = e + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		p = p + 1
		q = Q
		r = O
		N = P
		goto n
	}
a:
	U = w - 1
	if U != 0 {
		g = g + 4
		w = U
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
h:
	h = y
	goto i
j:
	F = int32(1) << (uint(E) % 32)
	goto k
c:
	if uint32(s) < 2 {
		goto a
	}
	if s&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 1
	T = ae - S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto s
	}
	i = 0
t:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(T)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(C+G)))
	if ab == n {
		s = o
		t = D
		goto c
	}
	goto m
o:
	ac = *(*int32)(unsafe.Add(a, uint32(G+r<<2)))
	if ac == n {
		s = q
		t = N
		goto c
	}
	goto p
q:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + R
	goto r
s:
	i = S << (uint(32-af) % 32)
	goto t
}
func Fn7380(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, j, V, u, g, v, W, k, w, d, X, Y, c, Z, e int32
	var x, l, y, h, z, A, B, C, n, D, E, F, aa, G, H, I int32
	var J, K, o, p, q, L, ab, N, O, P, r, s, Q, ac, ad, R int32
	var S, ae, af, i, ag, T, ah, t, ai, aj int32
	_ = ag
	U = m.G0
	f = U - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto d
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ah != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == l0+4 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aj
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	u = int32(1) << (uint(32-V) % 32)
	g = j
	v = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(W) < 2 {
		goto a
	}
	k = g + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if X != 1 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if Y == k {
		goto g
	}
	c = d + 128
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = -2
	l = *(*int32)(unsafe.Add(a, uint32(f+12)))
	y = l * -480352335
	if uint32(y) <= 1 {
		goto h
	}
	h = y & x
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(uint32(h) >> (uint(z) % 32))
	B = A << 2
	C = e + B
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	if n == 0 {
		goto a
	}
	D = 32 - z
	if e != 0 {
		goto j
	}
	E = 0
k:
	F = e + E<<2
	if h == n&-2 {
		goto l
	}
m:
	G = -1
	H = int32(int64(G<<(uint(D)%32)) ^ int64(G))
	I = H & (A + 1)
	J = e + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto a
	}
	o = 2
	p = K
	q = I
	L = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p&-2 {
		goto o
	}
p:
	N = (o + q) & H
	O = e + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		o = o + 1
		p = P
		q = N
		L = O
		goto n
	}
a:
	T = v - 1
	if T != 0 {
		g = g + 4
		v = T
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
h:
	h = x
	goto i
j:
	E = int32(1) << (uint(D) % 32)
	goto k
c:
	if uint32(r) < 2 {
		goto a
	}
	if r&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	S = ad - R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != 0 {
		goto s
	}
	i = 0
t:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(S)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(B+F)))
	if aa == l {
		r = n
		s = C
		goto c
	}
	goto m
o:
	ab = *(*int32)(unsafe.Add(a, uint32(F+q<<2)))
	if ab == l {
		r = p
		s = L
		goto c
	}
	goto p
q:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac + Q
	goto r
s:
	i = R << (uint(32-ae) % 32)
	goto t
}
func Fn7415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, L, N, O, u, P, v, w, o, x, Q, y, p, e, z int32
	var R, S, f, T, d, A, q, U, V, j, B, C, D, g, r, E int32
	var s, W, X, k, F, G, H, c, t, Y, l, Z int32
	var n, I, J, aa, K int64
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(h) < uint32(l2) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l2
	if l2 != 0 {
		goto b
	}
	t = 1
c:
	m.StepsLeft = b
	return t
e:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	m.StepsLeft = b - 1
	Z = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 0
	p = y
	e = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(z) <= uint32(e) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = S + p
	T = m.G0
	d = T - 32
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == q {
		goto g
	}
	g = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	E = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	n = base.I64_extend_i32_u(r)
	switch r - 99 {
	case 0, 1:
		goto h
	default:
	case 6, 17:
		goto i
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto j
	case 12, 13:
		goto k
	case 25, 26, 27, 28:
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X + E - W
	k = 0
	m.StepsLeft = b - 1
	F = Fn5132(m, 8452102, d+16)
	a = m.M
	b = m.StepsLeft
	if F == k {
		c = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if H == 0 {
		c = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	c = k
a:
	m.G0 = d + 32
	if c == 0 {
		t = c
		goto c
	}
	if e != l2-1 {
		p = p + 8
		e = e + 1
		goto f
	}
	t = c
	goto c
d:
	i = l2 - h
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(L-h) < uint32(i) {
		goto m
	}
	u = h
n:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = 3
	w = P + u<<(uint(v)%32)
	o = w
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 510
	x = o + 8
	if uint32(x) < uint32(w+i<<(uint(v)%32)) {
		o = x
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Q + i
	goto b
m:
	m.StepsLeft = b - 1
	N = Fn11044(m, l3, i, 32)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		u = O
		goto n
	}
	m.StepsLeft = b
	return 0
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(d))) = V + A - U
	j = 0
	m.StepsLeft = b - 1
	B = Fn5132(m, 8452102, d)
	a = m.M
	b = m.StepsLeft
	if B == j {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if D == 0 {
		c = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	c = j
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(f))) = n << 1
	c = g
	goto a
j:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = n<<(uint(K)%64) | K
	c = g
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 510
	m.StepsLeft = b - 1
	s = Fn7080(m, l0, R, base.B2i32(r == 99), d+24)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		c = s
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	c = s
	goto a
i:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = n<<(uint(J)%64) | J
	c = g
	goto a
k:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = n<<(uint(I)%64) | I
	c = g
	goto a
}
func Fn7465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var c, i, p, j, q, r, s, e, t, u, f, k, d, l, n, v int32
	var g, o int32
	_, _ = r, s
	h = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if h&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(h)
		if c == 0 {
		} else {
			i = l1 & -1048576
			p = *(*int32)(unsafe.Add(a, uint32(i)))
			if p == 0 {
				j = *(*int32)(unsafe.Add(a, uint32(i)+32))
				q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if q == 5 {
					r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+56)), base.Ui32(int32(1238))))
				} else {
				}
				s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(int32(1238))))
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)+28))
			if e != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(e)))
				u = *(*int32)(unsafe.Add(a, uint32(t)+4))
				m.StepsLeft = b - 1
				m.T0[u].(func(*base.Module, int32))(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+16))
			k = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if k != 0 {
				d = f
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if l != 0 {
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					n = d + 8
					if uint32(n) < uint32(f+k<<3) {
						d = n
						continue
					}
					break
					break
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+16))
				g = v
			} else {
				g = f
			}
			if g != 8 {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
			if o != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, j, k, g, l, r, s, t, n, o, p, c, d int32
	var u, v, w, x, y, z, A, B, C, D, E, F, q int32
	_, _, _, _, _ = t, w, z, C, F
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = h << 3
		f = i - 8
		j = 24
		if f&j != j {
			k = 3
			g = e
			l = 0 - (int32(uint32(f)>>(uint(k)%32))+1)&k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				r = *(*int32)(unsafe.Add(b, uint32(l1)))
				s = *(*int32)(unsafe.Add(b, uint32(r)+24))
				m.StepsLeft = a - 1
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+4, 8507228)
				b = m.M
				a = m.StepsLeft
				n = g + 8
				o = l + 1
				if o != 0 {
					g = n
					l = o
					continue
				}
				break
				break
			}
			p = n
		} else {
			p = e
		}
		if uint32(f) < 24 {
		} else {
			c = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8507228
				u = *(*int32)(unsafe.Add(b, uint32(l1)))
				v = *(*int32)(unsafe.Add(b, uint32(u)+24))
				m.StepsLeft = a - 1
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, d)
				b = m.M
				a = m.StepsLeft
				x = *(*int32)(unsafe.Add(b, uint32(l1)))
				y = *(*int32)(unsafe.Add(b, uint32(x)+24))
				m.StepsLeft = a - 1
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, d)
				b = m.M
				a = m.StepsLeft
				A = *(*int32)(unsafe.Add(b, uint32(l1)))
				B = *(*int32)(unsafe.Add(b, uint32(A)+24))
				m.StepsLeft = a - 1
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+20, d)
				b = m.M
				a = m.StepsLeft
				D = *(*int32)(unsafe.Add(b, uint32(l1)))
				E = *(*int32)(unsafe.Add(b, uint32(D)+24))
				m.StepsLeft = a - 1
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, d)
				b = m.M
				a = m.StepsLeft
				q = c + 32
				if q != e+i {
					c = q
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	e := m.M
	var f int64
	var g, h, i, n, a, c, d, j, k, l int32
	if uint32(l1) < 4 {
		goto c
	}
	*(*int32)(unsafe.Add(e, _consts[9])) = 8601426
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int64)(unsafe.Add(e, uint32(l0)))
	g = base.I32_wrap_i64(f)
	if g == 0 {
		goto a
	}
	h = base.I32_wrap_i64(int64(uint64(f) >> 32))
	i = h + g<<1
	n = base.I32_wrap_i64(int64(base.Ui64(int64(30118131752501323)) >> (uint(base.I64_extend_i32_u(l1<<4)) % 64)))
	a = h
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = a + 2
	j = int32(*(*uint16)(unsafe.Add(e, uint32(a))))
	if j == 39 {
		goto d
	}
	k = 1
	if c&k == 0 {
		goto e
	}
	l = k
f:
	if uint32(d) < uint32(i) {
		a = d
		c = l
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	switch j - 72 {
	case 0, 3, 32, 34, 35:
		goto g
	default:
	}
h:
	if uint32(d) < uint32(i) {
		a = d
		c = 0
		goto b
	}
	goto a
d:
	l = c ^ 1
	goto f
g:
	*(*uint16)(unsafe.Add(e, uint32(a))) = uint16(n)
	goto h
}
func Fn7568(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, i, n, d, g, j int64
	var k, l float64
	var e, f, h, o, b int32
	a = *(*int64)(unsafe.Add(c, uint32(l0)))
	if uint64(a) <= 18446743536838639615 {
		goto b
	}
	e = 0
	if a&-4294967296 != -493921239040 {
		b = e
		goto a
	}
	f = base.I32_wrap_i64(a)
	h = *(*int32)(unsafe.Add(c, uint32(f)+4))
	if 2 < uint32(h) {
		b = e
		goto a
	}
	if h == 0 {
		goto c
	}
	i = int64(*(*uint32)(unsafe.Add(c, uint32(f)+8)))
	if h == 2 {
		goto d
	}
	d = i
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if o&8 != 0 {
		goto f
	}
	if d < 0 {
		b = e
		goto a
	}
	g = d
g:
	if 18014398509481982 < uint64(g+9007199254740991) {
		b = e
		goto a
	}
	j = g
h:
	l = base.F64_convert_i64_s(j)
i:
	*(*float64)(unsafe.Add(c, uint32(l1))) = l
	b = 1
a:
	return b
b:
	if uint64(a) < 18446743528248705024 {
		goto j
	}
	k = base.F64_convert_i32_s(base.I32_wrap_i64(a))
k:
	l = k
	goto i
j:
	k = base.F64_reinterpret_i64(a)
	goto k
c:
	j = 0
	goto h
d:
	n = int64(*(*uint32)(unsafe.Add(c, uint32(f)+12)))
	d = n<<32 | i
	goto e
f:
	if 9223372036854775808 < uint64(d) {
		b = e
		goto a
	}
	g = 0 - d
	goto g
}
func Fn7592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, e, bX, as, N, at, au, k, A, W, bY, B, K, H, bZ, av int32
	var aw, O, X, b0, ax, ay, b1, az, P, Y, b2, aA, aB, aC, w, i int32
	var b3, b4, b5, b6, b7, aD, S, aE, j, c, aF, b8, b9, ca, aG, cb int32
	var cc, cd, aH, aI, aJ, ce, aK, T, aL, x, cf, aM, cg, aN, y, C int32
	var Z, ch, h, L, l, ci, aO, aP, aa, ab, ac, cj, aQ, ad, aR, aS int32
	var ae, af, aT, ck, aU, aV, aW, aX, aY, aZ, o, p, cl, a0, cm, a1 int32
	var cn, a2, co, a3, cp, cq, cr, cs, a4, a5, ct, a6, ag, ah, ai, cu int32
	var a7, aj, a8, a9, ak, al, ba, cv, bb, bc, bd, be, bf, bg, q, r int32
	var cw, bh, cx, bi, cy, bj, cz, bk, cA, cB, cC, cD, bl, bm, bn, z int32
	var g, cE, cF, cG, cH, cI, bo, bp, am, bq, an, br, bs, ao, ap, bt int32
	var cJ, bu, bv, bw, bx, by, bz, s, t, cK, bA, cL, bB, cM, bC, cN int32
	var bD, cO, cP, cQ, cR, bE, bF, f, d, bG, cS, cT, cU, cV, bH, bI int32
	var cW, cX, bJ, bK, bL, cY, cZ, c0, c1, bM, bN, n, c2, bO, c3, c4 int32
	var bP, c5 int32
	var c6, Q, U, u, D, aq, bQ, I, E, c7, bR, bS, c8, R, V, v int64
	var F, ar, bT, J, G, c9, bU, bV int64
	_, _ = b8, cc
	bW = m.G0
	e = bW - 80
	m.G0 = e
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as&64 != 0 {
		goto j
	}
	N = bX
k:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if as&1024 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = at
	if N != 0 {
		goto m
	}
	aN = 2
n:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aN
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c8
	y = e + 52
	C = e + 24
	Z = 0
	ch = m.G0
	h = ch - 16
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	R = *(*int64)(unsafe.Add(a, uint32(C)))
	V = int64(uint64(R) >> 32)
	L = base.I32_wrap_i64(V)
	l = base.I32_wrap_i64(R)
	if V != 2 {
		goto o
	}
	if uint64(R) < 8589934592 {
		goto e
	}
	aa = 2
p:
	ab = aa << 1
	ac = Z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ac+l))))
	if 26 <= uint32((cj-97)&65535) {
		goto e
	}
	aQ = ac + 2
	if ab != aQ {
		ac = aQ
		goto q
	}
	ad = ab - 2
	aR = 14
	if ad&aR == aR {
		goto r
	}
	aS = 1
	ae = l
	af = h
	aT = 0 - (int32(uint32(ad)>>(uint(aS)%32))+aS)&7
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ck)
	aU = 1
	aV = af + aU
	aW = ae + 2
	aX = aT + aU
	if aX != 0 {
		ae = aW
		af = aV
		aT = aX
		goto s
	}
	aY = aW
	aZ = aV
t:
	if 14 <= uint32(ad) {
		goto u
	}
v:
	a5 = aa + base.B2i32(V != 2)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = L - a5
	bn = a5
w:
	*(*int32)(unsafe.Add(a, uint32(C))) = l + bn<<1
	v = *(*int64)(unsafe.Add(a, uint32(C)))
	F = int64(uint64(v) >> 32)
	z = base.I32_wrap_i64(F)
	g = base.I32_wrap_i64(v)
	if v&-4294967296 != 17179869184 {
		goto x
	}
y:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((cF-65)&65535) {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((cG-97)&65535) {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 25 < uint32((cH-97)&65535) {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if 25 < uint32((cI-97)&65535) {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	bo = h | 3
	bp = 4
	if uint32(bp) <= uint32(z) {
		goto z
	}
	am = z
A:
	bq = am << 1
	an = bq - 2
	br = 14
	if an&br == br {
		goto B
	}
	bs = 1
	ao = g
	ap = bo
	bt = (int32(uint32(an)>>(uint(bs)%32)) + bs) & 7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cJ)
	bu = 1
	bv = ap + bu
	bw = ao + 2
	bx = bt - bu
	if bx != 0 {
		ao = bw
		ap = bv
		bt = bx
		goto C
	}
	by = bw
	bz = bv
D:
	if 14 <= uint32(an) {
		goto E
	}
F:
	bF = am + base.B2i32(F != 4)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z - bF
	*(*int32)(unsafe.Add(a, uint32(C))) = g + bF<<1
	ar = *(*int64)(unsafe.Add(a, uint32(C)))
	bT = int64(uint64(ar) >> 32)
	f = base.I32_wrap_i64(ar)
	d = base.I32_wrap_i64(bT)
	J = ar
	G = bT
c:
	if G != 2 {
		goto G
	}
H:
	if uint32(d) < 2 {
		n = d
		goto a
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 25 < uint32((cS-65)&65535) {
		n = d
		goto a
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 25 < uint32((cT-65)&65535) {
		n = d
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cV)
	bH = d - 2
	if uint32(bH) <= uint32(d) {
		goto I
	}
	bI = 0
J:
	n = bI - base.B2i32(d != 2)
a:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(c2)
	c9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(y))) = c9
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+17)) = uint16(bO)
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(bO)
g:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if c4 == 0 {
		goto K
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+60)))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(bP)
	bV = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bV
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bV
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bP)
	m.StepsLeft = b - 1
	c5 = Fn7591(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 80
	m.StepsLeft = b
	return c5
j:
	N = l1 + 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = at
	if N != 0 {
		goto L
	}
	au = 1
M:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = au
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = c6
	k = e + 52
	A = e + 32
	W = 0
	bY = m.G0
	B = bY - 16
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	Q = *(*int64)(unsafe.Add(a, uint32(A)))
	U = int64(uint64(Q) >> 32)
	K = base.I32_wrap_i64(U)
	H = base.I32_wrap_i64(Q)
	if U != 2 {
		goto N
	}
	if uint64(Q) < 8589934592 {
		goto f
	}
	O = 2
O:
	X = W
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+X))))
	if 26 <= uint32((b0-97)&255) {
		goto f
	}
	ax = X + 1
	if ax != O {
		X = ax
		goto P
	}
	if O != 0 {
		goto Q
	}
R:
	ay = O + base.B2i32(U != 2)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = K - ay
	aC = ay
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = H + aC
	u = *(*int64)(unsafe.Add(a, uint32(A)))
	D = int64(uint64(u) >> 32)
	w = base.I32_wrap_i64(D)
	i = base.I32_wrap_i64(u)
	if u&-4294967296 != 17179869184 {
		goto T
	}
U:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 25 < uint32((b4-65)&255) {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 25 < uint32((b5-97)&255) {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if 25 < uint32((b6-97)&255) {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if 25 < uint32((b7-97)&255) {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	aD = 4
	if uint32(aD) <= uint32(w) {
		goto V
	}
	S = w
W:
	if S != 0 {
		goto X
	}
Y:
	aE = S + base.B2i32(D != 4)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w - aE
	*(*int32)(unsafe.Add(a, uint32(A))) = i + aE
	aq = *(*int64)(unsafe.Add(a, uint32(A)))
	bQ = int64(uint64(aq) >> 32)
	j = base.I32_wrap_i64(aq)
	c = base.I32_wrap_i64(bQ)
	I = aq
	E = bQ
d:
	if E != 2 {
		goto Z
	}
aa:
	b8 = base.B2i32(uint32(c) < 2)
	if uint32(c) < 2 {
		x = c
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((b9-65)&255) {
		x = c
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 26 <= uint32((ca-65)&255) {
		x = c
		goto b
	}
	if uint32(c) < 2 {
		goto ab
	}
	aG = 2
ac:
	T = aG
	aL = 2
ad:
	if T != 0 {
		goto ae
	}
af:
	x = c - T - base.B2i32(aL != c)
b:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(cf)
	c7 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(k))) = c7
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(aM)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(aM)
h:
	goto g
L:
	au = N
	goto M
f:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(k))) = bS
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(k))) = bR
	goto h
ag:
	if U != 3 {
		goto ah
	}
ai:
	az = 3
	if uint32(az) <= uint32(K) {
		goto aj
	}
	P = K
ak:
	Y = W
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+Y))))
	if uint32((b2-97)&255) < 26 {
		goto am
	}
	goto f
N:
	if uint64(Q) < 12884901888 {
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if bZ != 45 {
		goto ag
	}
	av = 2
	if uint32(av) <= uint32(K) {
		goto an
	}
	aw = K
ao:
	O = aw
	goto O
an:
	aw = av
	goto ao
Q:
	base.MemoryCopy(m, B, H, O)
	goto R
ah:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	if b1 != 45 {
		goto i
	}
	goto ai
aj:
	P = az
	goto ak
ap:
	if P != 0 {
		goto aq
	}
ar:
	aB = P + base.B2i32(17179869183 < uint64(Q))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = K - aB
	aC = aB
	goto S
am:
	aA = Y + 1
	if aA != P {
		Y = aA
		goto al
	}
	goto ap
aq:
	base.MemoryCopy(m, B, H, P)
	goto ar
T:
	if uint64(u) < 21474836480 {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b3 != 45 {
		j = i
		c = w
		I = u
		E = D
		goto d
	}
	goto U
V:
	S = aD
	goto W
X:
	base.MemoryCopy(m, B|3, i, S)
	goto Y
as:
	if E != 3 {
		goto at
	}
au:
	cc = base.B2i32(uint32(c) < 3)
	if uint32(c) < 3 {
		x = c
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aH = 48
	aI = 255
	aJ = 9
	if base.B2i32(uint32(aJ) < uint32((cd-aH)&aI))|base.B2i32(uint32(aJ) < uint32((aF-aH)&aI)) != 0 {
		x = c
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((ce-48)&255) {
		x = c
		goto b
	}
	if uint32(c) < 3 {
		goto av
	}
	aK = 3
aw:
	T = aK
	aL = 3
	goto ad
Z:
	if uint64(I) < 12884901888 {
		x = c
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if aF != 45 {
		goto as
	}
	goto aa
ab:
	aG = c
	goto ac
at:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if cb != 45 {
		x = c
		goto b
	}
	goto au
av:
	aK = c
	goto aw
ae:
	base.MemoryCopy(m, B|7, j, T)
	goto af
m:
	aN = N
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(y))) = bU
	goto g
ax:
	if V != 3 {
		goto ay
	}
az:
	a6 = 3
	if uint32(a6) <= uint32(L) {
		goto aA
	}
	ag = L
aB:
	ah = ag << 1
	ai = Z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ai+l))))
	if 26 <= uint32((cu-97)&65535) {
		goto e
	}
	a7 = ai + 2
	if ah != a7 {
		ai = a7
		goto aC
	}
	aj = ah - 2
	a8 = 14
	if aj&a8 == a8 {
		goto aD
	}
	a9 = 1
	ak = l
	al = h
	ba = (int32(uint32(aj)>>(uint(a9)%32)) + a9) & 7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cv)
	bb = 1
	bc = al + bb
	bd = ak + 2
	be = ba - bb
	if be != 0 {
		ak = bd
		al = bc
		ba = be
		goto aE
	}
	bf = bd
	bg = bc
aF:
	if 14 <= uint32(aj) {
		goto aG
	}
aH:
	bm = ag + base.B2i32(17179869183 < uint64(R))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = L - bm
	bn = bm
	goto w
o:
	if uint64(R) < 12884901888 {
		goto e
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if ci != 45 {
		goto ax
	}
	aO = 2
	if uint32(aO) <= uint32(L) {
		goto aI
	}
	aP = L
aJ:
	aa = aP
	goto p
aI:
	aP = aO
	goto aJ
r:
	aY = l
	aZ = h
	goto t
u:
	o = aY
	p = aZ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cl)
	a0 = 2
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o+a0))))
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(cm)
	a1 = 4
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	*(*uint8)(unsafe.Add(a, uint32(p+a0))) = uint8(cn)
	a2 = 6
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o+a2))))
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(co)
	a3 = 8
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o+a3))))
	*(*uint8)(unsafe.Add(a, uint32(p+a1))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	*(*uint8)(unsafe.Add(a, uint32(p+5))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	*(*uint8)(unsafe.Add(a, uint32(p+a2))) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(o+14))))
	*(*uint8)(unsafe.Add(a, uint32(p+7))) = uint8(cs)
	a4 = o + 16
	if a4 != l+ab {
		o = a4
		p = p + a3
		goto aK
	}
	goto v
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ct != 45 {
		goto e
	}
	goto az
aA:
	ag = a6
	goto aB
aD:
	bf = l
	bg = h
	goto aF
aG:
	q = bf
	r = bg
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cw)
	bh = 2
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q+bh))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(cx)
	bi = 4
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(q+bi))))
	*(*uint8)(unsafe.Add(a, uint32(r+bh))) = uint8(cy)
	bj = 6
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(q+bj))))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(cz)
	bk = 8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(q+bk))))
	*(*uint8)(unsafe.Add(a, uint32(r+bi))) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	*(*uint8)(unsafe.Add(a, uint32(r+5))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	*(*uint8)(unsafe.Add(a, uint32(r+bj))) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	*(*uint8)(unsafe.Add(a, uint32(r+7))) = uint8(cD)
	bl = q + 16
	if bl != l+ah {
		q = bl
		r = r + bk
		goto aL
	}
	goto aH
x:
	if uint64(v) < 21474836480 {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if cE != 45 {
		f = g
		d = z
		J = v
		G = F
		goto c
	}
	goto y
z:
	am = bp
	goto A
B:
	by = g
	bz = bo
	goto D
E:
	s = by
	t = bz
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cK)
	bA = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(s+bA))))
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(cL)
	bB = 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s+bB))))
	*(*uint8)(unsafe.Add(a, uint32(t+bA))) = uint8(cM)
	bC = 6
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(s+bC))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(cN)
	bD = 8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(s+bD))))
	*(*uint8)(unsafe.Add(a, uint32(t+bB))) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(s+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	*(*uint8)(unsafe.Add(a, uint32(t+bC))) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s+14))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(cR)
	bE = s + 16
	if bE != g+bq {
		s = bE
		t = t + bD
		goto aM
	}
	goto F
aN:
	if G != 3 {
		goto aO
	}
	if uint32(d) < 3 {
		n = d
		goto a
	}
aP:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	bJ = 48
	bK = 65535
	bL = 9
	if base.B2i32(uint32(bL) < uint32((cX-bJ)&bK))|base.B2i32(uint32(bL) < uint32((bG-bJ)&bK)) != 0 {
		n = d
		goto a
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((cY-48)&65535) {
		n = d
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(c1)
	bM = d - 3
	if uint32(bM) <= uint32(d) {
		goto aQ
	}
	bN = 0
aR:
	n = bN - base.B2i32(d != 3)
	goto a
G:
	if uint64(J) < 12884901888 {
		n = d
		goto a
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bG != 45 {
		goto aN
	}
	goto H
I:
	bI = bH
	goto J
aO:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if cW != 45 {
		n = d
		goto a
	}
	if 2 < uint32(d) {
		goto aP
	}
	n = d
	goto a
aQ:
	bN = bM
	goto aR
K:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, g, O, P, Q, q, R, r, i, f, s, t, j, u, v int32
	var w, x, y, S, z, A, T, B, U, k, l, C, V, W, X, D int32
	var Y, c, Z, E, F, aa, ab, G, n, H, ac, I, ad, ae, af, ag int32
	var e, J, K, h int32
	var o, L, p int64
	N = m.G0
	d = N - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	g = base.I32_wrap_i64(o)
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25529704 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if W&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	X = Fn5044(m, l0, 4092, 4111, d+8)
	a = m.M
	b = m.StepsLeft
	h = X
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
f:
	D = d + 8
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	E = Z - 16
	L = *(*int64)(unsafe.Add(a, uint32(E)))
	if L&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, E, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	h = 0
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(g+24)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 4 <= uint32(R) {
		goto j
	}
	C = q
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -489626271744
	h = 1
	goto c
j:
	m.StepsLeft = b - 1
	Fn7643(m, d+23, g)
	a = m.M
	b = m.StepsLeft
	r = 0
	i = d + 24
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if uint32(f) <= 2 {
		goto l
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = S + z
	A = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, A)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = T - z
	l = A
m:
	if l == 0 {
		h = r
		goto c
	}
	C = l
	goto k
e:
	l = k
	goto m
b:
	m.StepsLeft = b - 1
	U = Fn5977(m, l0, i, f, r)
	a = m.M
	b = m.StepsLeft
	k = U
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if B != 0 {
		k = B
		goto e
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto o
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	if u == 255 {
		goto b
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if v < 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[55]))))
	if w == 255 {
		goto b
	}
	x = t + u<<8 + w<<2
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto b
	}
	k = y
	goto e
o:
	x = t + j<<2 + 16384
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	H = Fn5683(m, l0, F, c+28)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto r
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	if J == K {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	F = base.I32_wrap_i64(L)
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	G = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(G == 25515568)|base.B2i32(G == 25515592) != 0 {
		goto q
	}
	goto i
r:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	p = *(*int64)(unsafe.Add(a, uint32(ac-8)))
	if 18446743528248705024 <= uint64(p) {
		goto t
	}
	I = 0
u:
	switch I {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto s
x:
	e = 8477382
	goto a
y:
	e = 8534366
	goto a
z:
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	goto a
A:
	e = 8411591
	goto a
C:
	e = 8479425
	goto a
B:
	e = 8493787
	goto a
v:
	e = 8480040
	goto a
w:
	e = 8529440
	goto a
t:
	I = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto u
}
func Fn7666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, h, N, O, P, f, q, i, r, s, j, t, u, v, w int32
	var x, Q, y, z, R, A, S, k, l, T, U, V, B, W, c, X int32
	var C, D, Y, Z, E, n, F, aa, G, ab, ac, ad, ae, e, H, I int32
	var g int32
	var o, J, K, p int64
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	h = base.I32_wrap_i64(o)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25529704 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if U&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	V = Fn5044(m, l0, 4092, 4112, d+12)
	a = m.M
	b = m.StepsLeft
	g = V
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
f:
	B = d + 12
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	C = X - 16
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	if K&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	g = 0
	goto c
g:
	m.StepsLeft = b - 1
	Fn7644(m, d+27, h)
	a = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if f != 0 {
		goto j
	}
	J = -523986010112
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
	g = 1
	goto c
j:
	q = 0
	i = d + 28
	if uint32(f) <= 2 {
		goto l
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Q + y
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, z)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = R - y
	l = z
m:
	if l == 0 {
		g = q
		goto c
	}
	J = base.I64_extend_i32_u(l) | -489626271744
	goto k
e:
	l = k
	goto m
b:
	m.StepsLeft = b - 1
	S = Fn5977(m, l0, i, f, q)
	a = m.M
	b = m.StepsLeft
	k = S
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	if A != 0 {
		k = A
		goto e
	}
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto o
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	if t == 255 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if u < 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[55]))))
	if v == 255 {
		goto b
	}
	w = s + t<<8 + v<<2
p:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto b
	}
	k = x
	goto e
o:
	w = s + j<<2 + 16384
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, c+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if H == I {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	D = base.I32_wrap_i64(K)
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto q
	}
	goto i
r:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	p = *(*int64)(unsafe.Add(a, uint32(aa-8)))
	if 18446743528248705024 <= uint64(p) {
		goto t
	}
	G = 0
u:
	switch G {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto s
x:
	e = 8477382
	goto a
y:
	e = 8534366
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = ae
	goto a
A:
	e = 8411591
	goto a
C:
	e = 8479425
	goto a
B:
	e = 8493787
	goto a
v:
	e = 8480040
	goto a
w:
	e = 8529440
	goto a
t:
	G = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto u
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, q, d, h, N, O, P, f, r, i, s, t, j, u, v, w int32
	var x, y, Q, z, A, R, B, S, k, l, T, U, V, W, c, X int32
	var C, D, Y, Z, E, n, F, aa, G, ab, ac, ad, ae, e, H, I int32
	var g int32
	var o, J, K, p int64
	L = m.G0
	q = 16
	d = L - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + q
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	h = base.I32_wrap_i64(o)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25529704 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if U&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	V = Fn5044(m, l0, 4092, 4113, d)
	a = m.M
	b = m.StepsLeft
	g = V
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
f:
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	C = X - 16
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	if K&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	g = 0
	goto c
g:
	m.StepsLeft = b - 1
	Fn7642(m, d+12, h)
	a = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if f != 0 {
		goto j
	}
	J = -523986010112
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
	g = 1
	goto c
j:
	r = 0
	i = d + 13
	if uint32(f) <= 2 {
		goto l
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Q + z
	A = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, A)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = R - z
	l = A
m:
	if l == 0 {
		g = r
		goto c
	}
	J = base.I64_extend_i32_u(l) | -489626271744
	goto k
e:
	l = k
	goto m
b:
	m.StepsLeft = b - 1
	S = Fn5977(m, l0, i, f, r)
	a = m.M
	b = m.StepsLeft
	k = S
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if B != 0 {
		k = B
		goto e
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto o
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	if u == 255 {
		goto b
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if v < 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[55]))))
	if w == 255 {
		goto b
	}
	x = t + u<<8 + w<<2
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto b
	}
	k = y
	goto e
o:
	x = t + j<<2 + 16384
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, c+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if H == I {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	D = base.I32_wrap_i64(K)
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto q
	}
	goto i
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int64)(unsafe.Add(a, uint32(aa-8)))
	if 18446743528248705024 <= uint64(p) {
		goto t
	}
	G = 0
u:
	switch G {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto s
x:
	e = 8477382
	goto a
y:
	e = 8534366
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = ae
	goto a
A:
	e = 8411591
	goto a
C:
	e = 8479425
	goto a
B:
	e = 8493787
	goto a
v:
	e = 8480040
	goto a
w:
	e = 8529440
	goto a
t:
	G = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto u
}
func Fn7706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var d, i, k, j, l, n, o, c, p, e, q, r, f, g, s, t int32
	_, _ = n, o
	h = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if h&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(h)
		if d == 0 {
		} else {
			i = l1 & -1048576
			k = *(*int32)(unsafe.Add(a, uint32(i)))
			if k == 0 {
				j = *(*int32)(unsafe.Add(a, uint32(i)+32))
				l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if l == 5 {
					n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+56)), base.Ui32(int32(8188))))
				} else {
				}
				o = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(int32(8188))))
			} else {
			}
			c = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if c != 0 {
				p = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if p != 1179796564 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25894396
					e = *(*int32)(unsafe.Add(a, uint32(c)+16))
					if e != 0 {
						q = *(*int32)(unsafe.Add(a, uint32(e)))
						r = *(*int32)(unsafe.Add(a, uint32(q)+4))
						m.StepsLeft = b - 1
						m.T0[r].(func(*base.Module, int32))(m, e)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					f = 0
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
					*(*int32)(unsafe.Add(a, uint32(c))) = f
					if c == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, c)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if g != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(g)))
				t = *(*int32)(unsafe.Add(a, uint32(s)+4))
				m.StepsLeft = b - 1
				m.T0[t].(func(*base.Module, int32))(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, f, b, k, l, n, g, h, o, i, d, p, q, r, s int32
	var t int64
	e = 0
	j = m.G0
	f = 48
	b = j - f
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(k+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(t)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if l1 != 0 {
		g = l2 + 16
	} else {
		g = 8637704
	}
	h = b + 24
	m.StepsLeft = c - 1
	o = Fn7571(m, l0, g, h)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		d = e
	} else {
		m.StepsLeft = c - 1
		i = Fn7697(m, l0, b+44, h)
		a = m.M
		c = m.StepsLeft
		if i == 0 {
			d = e
		} else {
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -489626271744
			d = 1
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	m.G0 = b + 48
	m.StepsLeft = c
	return d
}
func Fn7824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, f, p, h int32
	var q, r, s, t, u, v, w, x, y, z float64
	var i, j, d, g, k, l, n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	s = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	t = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	u = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	v = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	m.StepsLeft = b - 1
	Fn7823(m, c, q, r, s, t, u, v)
	a = m.M
	b = m.StepsLeft
	w = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	i = base.I64_trunc_sat_f64_s(w) * 86400
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	d = j + i
	e = base.B2i32(i < 0) ^ base.B2i32(d < j)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1000000000 <= f {
		goto b
	}
	if e == 0 {
		n = d
		h = f
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_trunc_sat_f64_s(x)
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_trunc_sat_f64_s(y)
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_s(z)
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	g = d + 1
	p = base.B2i32(g < d)
	if e|p != 0 {
		goto c
	}
	if g < d {
		goto d
	}
	k = g
e:
	if e != 0 {
		goto f
	}
	l = k
g:
	n = l
	h = f - 1000000000
	goto a
d:
	k = 0
	goto e
f:
	l = 1
	goto g
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, e, b, k, l, f int32
	var n, o, p, q, r, s, t float64
	var g, h, i, u, v, w int64
	d = 0
	j = m.G0
	e = 80
	b = j - e
	m.G0 = b
	base.MemoryFill(m, b, d, e)
	m.StepsLeft = c - 1
	k = Fn7825(m, l0, l1+32, l2, b)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto a
	}
	f = d
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return f
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*float64)(unsafe.Add(a, uint32(b)+24))
	g = base.I64_trunc_sat_f64_s(n)
	h = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	i = g + h
	if base.B2i32(g < 0) != base.B2i32(i < h) {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(l3)+72)) = o
	p = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(l3)+64)) = p
	q = *(*float64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(l3)+56)) = q
	r = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(l3)+48)) = r
	s = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(l3)+40)) = s
	t = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(l3)+24)) = base.F64_convert_i64_s(i)
	*(*float64)(unsafe.Add(a, uint32(l3)+16)) = base.F64_convert_i64_s(w)
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = base.F64_convert_i64_s(v)
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s(u)
	m.StepsLeft = c - 1
	l = Fn7827(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	f = l
	goto b
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, i, X, Y, Z, j, x, aa, g, k, y, l, z, A, n int32
	var B, o, C, h, p, f, D, E, ab, q, F, ac, ad, ae, G, af int32
	var c, ag, H, I, ah, ai, J, r, K, aj, L, ak, al, am, an, e int32
	var N, O, s int32
	var t, ao, u, P, Q, R, S, T, v, U, V, w int64
	var ap float64
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	i = base.I32_wrap_i64(t)
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 25536296 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, 4250, 4262, d+4)
	a = m.M
	b = m.StepsLeft
	s = ae
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
c:
	G = d + 4
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ag - 16
	V = *(*int64)(unsafe.Add(a, uint32(H)))
	if V&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, H, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	s = 0
	goto d
g:
	ao = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(ao)
	j = 16
	ap = *(*float64)(unsafe.Add(a, uint32(i+j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_trunc_sat_f64_s(ap)
	x = d + j
	aa = m.G0
	g = aa - j
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	u = *(*int64)(unsafe.Add(a, uint32(x)))
	y = base.B2i32(0 < k) & base.B2i32(u < 0)
	if y != 0 {
		goto j
	}
	l = k
k:
	z = l >> 31
	A = l ^ z - z
	P = u + base.I64_extend_i32_u(y)
	Q = P >> 63
	R = P ^ Q - Q
	S = 1000000000
	T = R & 4294967295 * S
	n = A + base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	v = 32
	B = base.I32_wrap_i64(int64(uint64(T)>>(uint(v)%64))) + base.B2i32(uint32(n) < uint32(A))
	U = int64(uint64(R)>>(uint(v)%64)) * S
	o = B + base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	C = base.I32_wrap_i64(int64(uint64(U)>>(uint(v)%64))) + base.B2i32(uint32(o) < uint32(B))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	if C != 0 {
		h = 3
		goto e
	}
	if o != 0 {
		h = 2
		goto e
	}
	h = base.B2i32(n != 0)
e:
	p = 0
	m.StepsLeft = b - 1
	f = Fn5350(m, l0, h, base.I32_wrap_i64(int64(uint64(u)>>63)), p)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f == p)|base.B2i32(h == p) != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(D) <= uint32(h-1) {
		goto l
	}
	E = h << 2
	if E == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) < 3 {
		goto m
	}
	q = ab
n:
	if q != 0 {
		goto o
	}
	F = 4
p:
	base.MemoryCopy(m, F, g+4, E)
f:
	m.G0 = g + 16
	if f != 0 {
		goto q
	}
r:
	s = base.B2i32(f != 0)
	goto d
j:
	l = k - 1000000000
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = f + 8
	goto n
o:
	F = q
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(f) | -493921239040
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	K = Fn5683(m, l0, I, c+28)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto t
	}
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	if N == O {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	I = base.I32_wrap_i64(V)
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(J == 25515568)|base.B2i32(J == 25515592) != 0 {
		goto s
	}
	goto i
t:
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	w = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(w) {
		goto v
	}
	L = 0
w:
	switch L {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto x
	case 6:
		goto y
	case 8:
		goto z
	case 10:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto u
z:
	e = 8477382
	goto a
A:
	e = 8534366
	goto a
B:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto a
C:
	e = 8411591
	goto a
E:
	e = 8479425
	goto a
D:
	e = 8493787
	goto a
x:
	e = 8480040
	goto a
y:
	e = 8529440
	goto a
v:
	L = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto w
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var au, d, q, r, s, t, av, c, b, u, v, w, aw, ax, ay, x int32
	var j, az, aA, aB, y, aC, aD, k, aE, z, A, B, C, aF, aG, l int32
	var aH, D, E, F, G, aI, aJ, n, aK, H, I, J, o, aL, K, L int32
	var N, O, aM, aN, h, aO, P, Q, R, aP, S, T, U, V, aQ, aR int32
	var p, aS, W, X, Y, i, aT, Z, aa, ab, aU, ac, ad, ae, af, aV int32
	var aW, g, aX, ag, ah, ai, aY, aj, ak, al, aZ, am, an, ao, ap, a0 int32
	var a1, e, aq, ar, as int32
	var at, a2 int64
	au = m.G0
	d = au - 32
	m.G0 = d
	q = 1
	at = base.I64_extend_i32_u(l1)
	if at <= l2-base.I64_extend_i32_u(l3^q) {
		goto b
	}
c:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	s = d + 27
	t = d + 16
	if l1 < r {
		goto d
	}
	c = l1
	b = t
e:
	u = s - b
	if u <= 9 {
		goto f
	}
g:
	if uint32(c) <= 999999 {
		goto h
	}
	if uint32(c) <= 99999999 {
		goto i
	}
	p = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto j
	}
	g = 1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aX)
	ag = c - p*100000000
	ah = 1000000
	ai = base.I32_div_u_s(ag, ah)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aY)
	aj = ag - ai*ah
	ak = 10000
	al = base.I32_div_u_s(aj, ak)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aZ)
	am = aj - al*ak
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32((am-ap*ao)&an<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(a1)
	e = b + 10
a:
	aq = e
k:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(d))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = f - 1
	Fn11038(m, l0, 540, d, 1)
	a = m.M
	f = m.StepsLeft
	as = ar
l:
	m.G0 = d + 32
	m.StepsLeft = f
	return as
b:
	a2 = base.I64_rem_s(l2, at)
	if a2 == 0 {
		as = q
		goto l
	}
	goto c
d:
	av = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(av)
	c = 0 - l1
	b = t | 1
	goto e
f:
	v = 1
	w = int32(uint32((32-base.I32_clz(c|v))*1233) >> 12)
	aw = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[65])))
	if u < w-base.B2i32(uint32(c) < uint32(aw))+v {
		aq = s
		goto k
	}
	goto g
h:
	if uint32(c) <= 9999 {
		goto m
	}
	k = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto n
	}
	l = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aH)
	D = c - k*10000
	E = 65535
	F = 100
	G = base.I32_div_u_s(D&E, F)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((D-G*F)&E<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aJ)
	e = b + 6
	goto a
m:
	if uint32(c) <= 99 {
		goto o
	}
	x = c & 65535
	j = base.I32_div_u_s(x, int32(100))
	if uint32(c) <= 999 {
		goto p
	}
	y = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(y)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((c-j*100)&65535<<(uint(y)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aD)
	e = b + 4
	goto a
o:
	if !(uint32(c) <= 9) {
		ay = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
		e = b + 2
		goto a
	}
	ax = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	e = b + 1
	goto a
p:
	az = j | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
	aA = base.I32_rem_u_s(x, int32(100))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aB)
	e = b + 3
	goto a
n:
	aE = k | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	z = base.I32_rem_u_s(c, int32(10000))
	A = 100
	B = base.I32_div_u_s(z, A)
	C = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((z-B*A)&65535<<(uint(C)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aG)
	e = b + 5
	goto a
i:
	n = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		h = 1
		aO = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aO)
		P = c - n*1000000
		Q = 10000
		R = base.I32_div_u_s(P, Q)
		aP = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aP)
		S = P - R*Q
		T = 65535
		U = 100
		V = base.I32_div_u_s(S&T, U)
		aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32((S-V*U)&T<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aR)
		e = b + 8
		goto a
	}
	aK = n + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	H = base.I32_rem_u_s(c, int32(1000000))
	I = 10000
	J = base.I32_div_u_s(H, I)
	o = 1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aL)
	K = H - J*I
	L = 65535
	N = 100
	O = base.I32_div_u_s(K&L, N)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((K-O*N)&L<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aN)
	e = b + 7
	goto a
j:
	aS = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aS)
	W = base.I32_rem_u_s(c, int32(100000000))
	X = 1000000
	Y = base.I32_div_u_s(W, X)
	i = 1
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aT)
	Z = W - Y*X
	aa = 10000
	ab = base.I32_div_u_s(Z, aa)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aU)
	ac = Z - ab*aa
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(ac&ad, ae)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((ac-af*ae)&ad<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(aW)
	e = b + 9
	goto a
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var at, d, q, au, r, s, t, av, c, b, u, v, w, aw, ax, ay int32
	var x, j, az, aA, aB, y, aC, aD, k, aE, z, A, B, C, aF, aG int32
	var l, aH, D, E, F, G, aI, aJ, n, aK, H, I, J, o, aL, K int32
	var L, N, O, aM, aN, h, aO, P, Q, R, aP, S, T, U, V, aQ int32
	var aR, p, aS, W, X, Y, i, aT, Z, aa, ab, aU, ac, ad, ae, af int32
	var aV, aW, g, aX, ag, ah, ai, aY, aj, ak, al, aZ, am, an, ao, ap int32
	var a0, a1, e, aq, ar, as int32
	at = m.G0
	d = at - 32
	m.G0 = d
	q = 1
	if uint64(base.I64_extend_i32_u(l1)) <= uint64(base.I64_extend_i32_u(l2)-base.I64_extend_i32_u(l3^q)) {
		goto b
	}
c:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	s = d + 27
	t = d + 16
	if l1 < r {
		goto d
	}
	c = l1
	b = t
e:
	u = s - b
	if u <= 9 {
		goto f
	}
g:
	if uint32(c) <= 999999 {
		goto h
	}
	if uint32(c) <= 99999999 {
		goto i
	}
	p = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto j
	}
	g = 1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aX)
	ag = c - p*100000000
	ah = 1000000
	ai = base.I32_div_u_s(ag, ah)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aY)
	aj = ag - ai*ah
	ak = 10000
	al = base.I32_div_u_s(aj, ak)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aZ)
	am = aj - al*ak
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32((am-ap*ao)&an<<(uint(g)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(a1)
	e = b + 10
a:
	aq = e
k:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(d))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = f - 1
	Fn11038(m, l0, 540, d, 1)
	a = m.M
	f = m.StepsLeft
	as = ar
l:
	m.G0 = d + 32
	m.StepsLeft = f
	return as
b:
	au = base.I32_rem_u_s(l2, l1)
	if au == 0 {
		as = q
		goto l
	}
	goto c
d:
	av = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(av)
	c = 0 - l1
	b = t | 1
	goto e
f:
	v = 1
	w = int32(uint32((32-base.I32_clz(c|v))*1233) >> 12)
	aw = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[65])))
	if u < w-base.B2i32(uint32(c) < uint32(aw))+v {
		aq = s
		goto k
	}
	goto g
h:
	if uint32(c) <= 9999 {
		goto m
	}
	k = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto n
	}
	l = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aH)
	D = c - k*10000
	E = 65535
	F = 100
	G = base.I32_div_u_s(D&E, F)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((D-G*F)&E<<(uint(l)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aJ)
	e = b + 6
	goto a
m:
	if uint32(c) <= 99 {
		goto o
	}
	x = c & 65535
	j = base.I32_div_u_s(x, int32(100))
	if uint32(c) <= 999 {
		goto p
	}
	y = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(y)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((c-j*100)&65535<<(uint(y)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aD)
	e = b + 4
	goto a
o:
	if !(uint32(c) <= 9) {
		ay = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
		e = b + 2
		goto a
	}
	ax = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	e = b + 1
	goto a
p:
	az = j | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
	aA = base.I32_rem_u_s(x, int32(100))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aB)
	e = b + 3
	goto a
n:
	aE = k | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	z = base.I32_rem_u_s(c, int32(10000))
	A = 100
	B = base.I32_div_u_s(z, A)
	C = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((z-B*A)&65535<<(uint(C)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aG)
	e = b + 5
	goto a
i:
	n = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		h = 1
		aO = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aO)
		P = c - n*1000000
		Q = 10000
		R = base.I32_div_u_s(P, Q)
		aP = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aP)
		S = P - R*Q
		T = 65535
		U = 100
		V = base.I32_div_u_s(S&T, U)
		aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32((S-V*U)&T<<(uint(h)%32))+uint32(_consts[66]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aR)
		e = b + 8
		goto a
	}
	aK = n + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	H = base.I32_rem_u_s(c, int32(1000000))
	I = 10000
	J = base.I32_div_u_s(H, I)
	o = 1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aL)
	K = H - J*I
	L = 65535
	N = 100
	O = base.I32_div_u_s(K&L, N)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((K-O*N)&L<<(uint(o)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aN)
	e = b + 7
	goto a
j:
	aS = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aS)
	W = base.I32_rem_u_s(c, int32(100000000))
	X = 1000000
	Y = base.I32_div_u_s(W, X)
	i = 1
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aT)
	Z = W - Y*X
	aa = 10000
	ab = base.I32_div_u_s(Z, aa)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aU)
	ac = Z - ab*aa
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(ac&ad, ae)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((ac-af*ae)&ad<<(uint(i)%32))+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(aW)
	e = b + 9
	goto a
}
func Fn8064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, j, c, z, p, q, b, A, B, e, h, k, r, s, t, C int32
	var D, E, F, G, H, u, I, v, l, J, f, K, L, N, i, n int32
	var O, P int32
	var g, Q, R, S, T, U, V, w, x, W int64
	var y float64
	o = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 25538884
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if l1 != 0 {
		goto e
	}
	p = 8637704
f:
	if uint32(l1) <= 1 {
		goto g
	}
	q = l2 + 24
h:
	b = j + -48
	m.StepsLeft = d - 1
	A = Fn8065(m, l0, p, q, b)
	a = m.M
	d = m.StepsLeft
	if A == 0 {
		n = o
		goto c
	}
	B = m.G0
	e = B - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h+271820) < 547580 {
		goto a
	}
	if h < 0 {
		goto i
	}
	if h != 275760 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 9 {
		goto j
	}
	if u < 10 {
		goto a
	}
b:
	v = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, v)
	a = m.M
	d = m.StepsLeft
	i = v
d:
	m.G0 = e + 16
	if i == 0 {
		n = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	n = 1
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	m.G0 = c - -64
	m.StepsLeft = d
	return n
e:
	p = l2 + 16
	goto f
g:
	q = 8637704
	goto h
a:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	J = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	f = Fn6851(m, l0, 25540488, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if f == l {
		i = l
		goto d
	}
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	S = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	T = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(K|(L<<8|N<<12)) | -541165879296
	w = Q | (U<<36 | V<<42 | T<<30 | S<<20 | R<<10)
	y = base.F64_reinterpret_i64(w)
	if base.F64_ne(y, y) != 0 {
		goto k
	}
	x = w
l:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = x
	W = *(*int64)(unsafe.Add(a, uint32(j+-8)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = W
	i = f
	goto d
i:
	if h != -271821 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(k == 4)&base.B2i32(r == 19) == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if H != 0 {
		goto a
	}
	goto b
m:
	s = 4
	if k == s {
		goto n
	}
	t = base.B2i32(s < k)
o:
	if t != 0 {
		goto a
	}
	goto b
n:
	t = base.B2i32(19 < r)
	goto o
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= I {
		goto b
	}
	goto a
k:
	x = 9221120237041090560
	goto l
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, K, d, L, j, N, b, O, y, z, r, P, k, Q, A, B int32
	var s, R, S, C, D, T, U, l, E, V, F, W, g, n, X, Y int32
	var t, G, Z, u, H, aa, ab, ac, I, ad, e, o, p, q, ae, af int32
	var ag, ah, ai, v, aj, f, h, w, ak, al, am, an, x int32
	var ao, ap, J, aq int64
	i = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == i {
		goto g
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	G = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	u = d + 28
	H = d + 16
	m.StepsLeft = c - 1
	aa = Fn8287(m, l0, l1, u, H)
	a = m.M
	c = m.StepsLeft
	if aa == t {
		w = i
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	I = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	ad = m.G0
	e = ad - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(I+936)+32))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if p == q {
		h = o
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ae != af {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag&8 != 0 {
		goto h
	}
d:
	m.StepsLeft = c - 1
	ai = Fn5958(m, q, p)
	a = m.M
	c = m.StepsLeft
	if ai != 0 {
		h = o
		goto b
	}
a:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	aj = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	f = Fn6850(m, l0, 25541144, 8637760, e)
	a = m.M
	c = m.StepsLeft
	if f == v {
		h = v
		goto b
	}
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	J = -489626271744
	*(*int64)(unsafe.Add(a, uint32(e))) = ap | J
	m.StepsLeft = c - 1
	Fn1206(m, f, 0, e)
	a = m.M
	c = m.StepsLeft
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	*(*int64)(unsafe.Add(a, uint32(e))) = aq | J
	m.StepsLeft = c - 1
	Fn1206(m, f, 1, e)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f+32))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = c - 1
	Fn1585(m, I+968, e)
	a = m.M
	c = m.StepsLeft
	h = f
b:
	m.G0 = e + 16
	if h == 0 {
		w = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	w = 1
c:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	x = w
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return x
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G0
	b = N - 32
	m.G0 = b
	O = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(O)
	if 0 <= j {
		goto i
	}
	y = 45
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	z = j >> 31
	r = j ^ z - z
	P = base.I32_div_u_s(r, int32(600))
	k = 48
	Q = P + k
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(Q)
	A = 60
	B = base.I32_div_u_s(r, A)
	s = 10
	R = base.I32_rem_u_s(B, s)
	S = R | k
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(S)
	C = r - B*A
	D = base.I32_div_u_s(C&255, s)
	T = D | k
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(T)
	U = C - D*s | k
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(U)
	l = 0
	m.StepsLeft = c - 1
	E = Fn5977(m, l0, b, 6, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 24
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	if E == l {
		n = l
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	g = Fn6850(m, l0, 25541144, 8637760, b)
	a = m.M
	c = m.StepsLeft
	if g == F {
		n = l
		goto f
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, g, 0, b)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b))) = -523986010112
	m.StepsLeft = c - 1
	Fn1206(m, g, 1, b)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = base.I64_extend_i32_u(j) | -541165879296
	n = g
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = b + 32
	if n == 0 {
		x = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	x = 1
	goto e
i:
	y = 43
	goto j
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah&8 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, i, X, Y, Z, j, x, aa, f, k, y, l, z, A, n int32
	var B, o, C, g, p, h, D, E, ab, q, F, ac, ad, ae, G, af int32
	var c, ag, H, I, ah, ai, J, r, K, aj, L, ak, al, am, an, e int32
	var N, O, s int32
	var t, ao, u, P, Q, R, S, T, v, U, V, w int64
	var ap float64
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	i = base.I32_wrap_i64(t)
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 25542440 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, 4600, 4635, d+4)
	a = m.M
	b = m.StepsLeft
	s = ae
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
e:
	s = 0
	goto d
c:
	G = d + 4
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ag - 16
	V = *(*int64)(unsafe.Add(a, uint32(H)))
	if V&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, H, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	goto e
h:
	ao = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(ao)
	j = 16
	ap = *(*float64)(unsafe.Add(a, uint32(i+j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_trunc_sat_f64_s(ap)
	x = d + j
	aa = m.G0
	f = aa - j
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	u = *(*int64)(unsafe.Add(a, uint32(x)))
	y = base.B2i32(0 < k) & base.B2i32(u < 0)
	if y != 0 {
		goto k
	}
	l = k
l:
	z = l >> 31
	A = l ^ z - z
	P = u + base.I64_extend_i32_u(y)
	Q = P >> 63
	R = P ^ Q - Q
	S = 1000000000
	T = R & 4294967295 * S
	n = A + base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	v = 32
	B = base.I32_wrap_i64(int64(uint64(T)>>(uint(v)%64))) + base.B2i32(uint32(n) < uint32(A))
	U = int64(uint64(R)>>(uint(v)%64)) * S
	o = B + base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	C = base.I32_wrap_i64(int64(uint64(U)>>(uint(v)%64))) + base.B2i32(uint32(o) < uint32(B))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	if C != 0 {
		g = 3
		goto f
	}
	if o != 0 {
		g = 2
		goto f
	}
	g = base.B2i32(n != 0)
f:
	p = 0
	m.StepsLeft = b - 1
	h = Fn5350(m, l0, g, base.I32_wrap_i64(int64(uint64(u)>>63)), p)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(h == p)|base.B2i32(g == p) != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(D) <= uint32(g-1) {
		goto m
	}
	E = g << 2
	if E == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) < 3 {
		goto n
	}
	q = ab
o:
	if q != 0 {
		goto p
	}
	F = 4
q:
	base.MemoryCopy(m, F, f+4, E)
g:
	m.G0 = f + 16
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -493921239040
	s = 1
	goto d
k:
	l = k - 1000000000
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = h + 8
	goto o
p:
	F = q
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	K = Fn5683(m, l0, I, c+28)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	if N == O {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	I = base.I32_wrap_i64(V)
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(J == 25515568)|base.B2i32(J == 25515592) != 0 {
		goto r
	}
	goto j
s:
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	w = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(w) {
		goto u
	}
	L = 0
v:
	switch L {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 10:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto t
y:
	e = 8477382
	goto a
z:
	e = 8534366
	goto a
A:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto a
B:
	e = 8411591
	goto a
D:
	e = 8479425
	goto a
C:
	e = 8493787
	goto a
w:
	e = 8480040
	goto a
x:
	e = 8529440
	goto a
u:
	L = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto v
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, i, o, e, j, f, p, d, g, k, h, l, q, r, s int32
	var t int64
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	if l1 == 0 {
		i = *(*int32)(unsafe.Add(b, _consts[67]))
		if i == 0 {
			*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
			m.StepsLeft = a - 1
			o = Fn8475(m, c+28)
			b = m.M
			a = m.StepsLeft
			e = o
		} else {
			e = i
		}
		if l0 == e {
		} else {
			j = 4
			f = l0 + j
			p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			if p != 2 {
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
				if d == 0 {
				} else {
					g = *(*int32)(unsafe.Add(b, uint32(d)+8))
					k = 0
					if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
						m.StepsLeft = a - 1
						Fn1062(m, g)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					h = *(*int32)(unsafe.Add(b, uint32(d)+4))
					l = 0
					if base.B2i32(h == l)|base.B2i32(h == 25542640) == l {
						m.StepsLeft = a - 1
						Fn1062(m, h)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					if d == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, d)
						b = m.M
						a = m.StepsLeft
					}
				}
			}
			q = 0
			*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(q)
			m.StepsLeft = a - 1
			Fn8478(m, f, e+j)
			b = m.M
			a = m.StepsLeft
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
		m.StepsLeft = a - 1
		r = Fn1018(m, l1)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = r
		t = *(*int64)(unsafe.Add(b, uint32(c)+20))
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
		m.StepsLeft = a - 1
		s = Fn8479(m, l0, c+8, l2)
		b = m.M
		a = m.StepsLeft
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return l0
}
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, k, u, v, e, w, l, f, n, g, x, h, o, i, c int32
	var p, q, y, z, r, s, j int32
	_ = y
	t = m.G0
	d = t - 16
	m.G0 = d
	if l4 <= 0 {
		goto a
	}
	k = l4 << 2
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, l3, int32(255), k)
a:
	if l2 == 0 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l2 + (v ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if e <= 29 {
		goto f
	}
	if 2147483637 < uint32(e) {
		goto b
	}
	l = (e<<1 + 21) & -16
	m.StepsLeft = b - 1
	f = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	g = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(l-g) >> (uint(n) % 32))
c:
	if l2 < 2 {
		goto d
	}
	h = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 1
	i = h + o
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1+h<<(uint(o)%32)))))
	if 257 <= uint32(c) {
		goto h
	}
	if c < l4 {
		goto i
	}
j:
	j = i
k:
	if j < l2 {
		h = j
		goto g
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	goto d
f:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	goto c
b:
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
h:
	p = l1 + i<<1
	q = c - 256
	m.StepsLeft = b - 1
	y = Fn8749(m, l0, p, 0, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	j = q + i
	goto k
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto l
	}
	s = r >> 5
m:
	*(*int32)(unsafe.Add(a, uint32(l3+c<<2))) = s
	goto j
l:
	s = z
	goto m
}
func Fn8569(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, p, i, j, f, k, d, l, q, n, o int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if 0 < g {
		c = e + 12
		h = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			if p&1 == 0 {
			} else {
				i = *(*int32)(unsafe.Add(b, uint32(c-8)))
				if i == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, i)
					b = m.M
					a = m.StepsLeft
				}
			}
			j = h - 1
			if j != 0 {
				c = c + 16
				h = j
				continue
			}
			break
			break
		}
	} else {
	}
	if e != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if 0 < k {
		d = f + 12
		l = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if q&1 == 0 {
			} else {
				n = *(*int32)(unsafe.Add(b, uint32(d-8)))
				if n == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, n)
					b = m.M
					a = m.StepsLeft
				}
			}
			o = l - 1
			if o != 0 {
				d = d + 16
				l = o
				continue
			}
			break
			break
		}
	} else {
	}
	if f != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8591(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, r, d, e, j, s, f, k, g, t, h, l, n, o, p int32
	var u, i, v int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	if l0 == 25542640 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+49)))
	if v == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
e:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q == 0 {
		goto g
	}
h:
	d = c
	e = -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 12
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = d + e*j + j
	k = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = k + 1
	if s <= g {
		i = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	h = f + 12
	if t < 0 {
		f = h
		k = g
		goto j
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(h-4)))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(h-8)))
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = u
	e = g
	goto i
b:
	if i != 25542640 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto f
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r == 0 {
		i = c
		goto b
	}
	goto h
k:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	goto l
}
func Fn8648(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, p, d, i, j, f, k, l, q, r, n, s, e, o, t int32
	var g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == p {
		goto d
	}
e:
	m.StepsLeft = b - 1
	e = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(t+o<<2))) = e
	g = e
a:
	m.StepsLeft = b
	return g
d:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		g = h
		goto a
	}
	i = d << 2
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		g = h
		goto a
	}
	f = j
k:
	if c <= 0 {
		goto b
	}
	if uint32(c) < uint32(d) {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, q, l)
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
h:
	d = 32
	goto i
j:
	f = 25542640
	goto k
l:
	k = c
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, b, f, g, c, k, r, h, l, s, t, i, j, n, o int32
	var u, p, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if d < 0 {
		goto d
	}
	b = d >> 5
e:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto a
	}
	g = 1
	if d&g|base.B2i32(l2 < 0) != 0 {
		e = g
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto f
	}
	k = l2
g:
	if k != 0 {
		e = g
		goto b
	}
	if base.B2i32(l2 < b)|base.B2i32(b <= 0) != 0 {
		i = c
		j = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&2 != 0 {
		goto h
	}
	h = r
i:
	if h == c {
		i = c
		j = f
		goto c
	}
	l = b << 1
	if l != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = t
	j = s
c:
	n = 0
	if base.B2i32(b < n)|base.B2i32(n < j) != 0 {
		goto a
	}
	if uint32(b) < uint32(l2) {
		goto l
	}
	if l2 == b {
		goto m
	}
	p = 15
n:
	e = p
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
a:
	return b
d:
	b = q
	goto e
f:
	k = 0
	goto g
h:
	h = l0 + 6
	goto i
j:
	base.MemoryCopy(m, c, h, l)
	goto k
l:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(i+b<<1))) = uint16(o)
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == -124 {
		e = o
		goto b
	}
	goto a
m:
	p = -124
	goto n
}
func Fn8776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, O, aM, t, aN, aO, P, B, Q, u, R, S, C, T, U, V int32
	var e, c, n, W, k, v, D, f, X, E, w, Y, Z, aa, ab, ac int32
	var F, aP, aQ, aR, ad, ae, af, G, ag, d, ah, ai, aj, ak, H, al int32
	var am, an, ao, I, ap, aq, ar, as, at, J, l, au, x, aS, aT, av int32
	var K, aw, o, g, y, ax, aU, ay, az, aA, L, aB, aC, aD, aE, h int32
	var aV, aW, aF, aX, N, aG, aH, i, p, aY, aZ, a0, a1, j, q, r int32
	var z, aI, a2, aJ, aK, s, aL int32
	A = l1
	O = 0
	aM = m.G0
	t = aM - 16
	m.G0 = t
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	P = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	*(*uint16)(unsafe.Add(b, uint32(t)+14)) = uint16(A)
	if P&2 != 0 {
		goto o
	}
	B = aN
p:
	Q = base.I32_extend16_s(P)
	if Q < 0 {
		goto q
	}
	u = Q >> 5
r:
	if l2 < u {
		goto s
	}
	R = u
t:
	S = 0
	if S <= l2 {
		goto u
	}
	C = S
v:
	T = u - C
	if l3 < T {
		goto w
	}
	U = T
x:
	V = 0
	if V <= l3 {
		goto y
	}
	e = V
z:
	if e <= 0 {
		s = O
		goto g
	}
	c = B + C<<1
	if A&63488 == 55296 {
		goto A
	}
	z = c
	aI = e << 1
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(z))))
	if A == a2 {
		goto C
	}
	aJ = 2
	aK = aI - aJ
	if aK != 0 {
		z = z + aJ
		aI = aK
		goto B
	}
	s = O
g:
	m.G0 = t + 16
	if s != 0 {
		goto D
	}
	aL = -1
E:
	m.StepsLeft = a
	return aL
o:
	B = l0 + 6
	goto p
q:
	u = aO
	goto r
s:
	R = l2
	goto t
u:
	C = R
	goto v
w:
	U = l3
	goto x
y:
	e = U
	goto z
A:
	n = t + 14
	W = 1
	if base.B2i32(n == 0)|0 != 0 {
		q = c
		goto d
	}
	if base.B2i32(c == 0)|base.B2i32(e < -1) != 0 {
		goto a
	}
	if e&W < 0 {
		goto F
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if base.B2i32(d&-2048 == 55296)|0 == 0 {
		goto G
	}
	if e < 0 {
		goto H
	}
	if e < W {
		goto a
	}
	aG = e << 1
	if aG == 0 {
		goto a
	}
	aH = c + aG
	i = c
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = i + 2
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if aY != d {
		goto i
	}
	if base.B2i32(d&64512 != 56320)|base.B2i32(c == i) == 0 {
		goto J
	}
K:
	if p == aH {
		j = i
		goto b
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(p-2))))
	if a0&-1024 != 55296 {
		j = i
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if a1&64512 != 56320 {
		j = i
		goto b
	}
i:
	if p != aH-2+2 {
		i = p
		goto I
	}
a:
	j = 0
b:
	r = j
f:
	s = r
	goto g
d:
	r = q
	goto f
F:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if k == 0 {
		q = c
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	D = int32(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
	if D|base.B2i32(k&63488 == 55296) == 0 {
		goto L
	}
	if v&65535 == 0 {
		goto a
	}
	f = c
	X = v
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = f + 2
	if X&65535 != k {
		goto h
	}
	if D != 0 {
		goto N
	}
	F = E
O:
	if base.B2i32(k&64512 != 56320)|base.B2i32(c == f) == 0 {
		goto P
	}
Q:
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(F-2))))
	if aQ&64512 != 55296 {
		j = f
		goto b
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if aR&64512 != 56320 {
		j = f
		goto b
	}
h:
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if ad != 0 {
		f = E
		X = ad
		goto M
	}
	goto a
R:
	ae = c
	af = v
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af&65535 == 0 {
		goto a
	}
	G = ae + 2
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if ag != k {
		ae = G
		af = ag
		goto S
	}
	j = G
	goto b
L:
	if v&65535 != k {
		goto R
	}
	q = c
	goto d
N:
	w = 2
	Y = D
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(f+w))))
	if Z == 0 {
		goto a
	}
	if Z != Y&65535 {
		goto h
	}
	aa = 2
	ab = w + aa
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(n+w+aa))))
	if ac != 0 {
		w = ab
		Y = ac
		goto T
	}
	F = f + ab
	goto O
P:
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if aP&64512 == 55296 {
		goto h
	}
	goto Q
G:
	if e < 0 {
		goto U
	}
	if e == 0 {
		goto a
	}
	y = c
	ax = e << 1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	if d == aU {
		q = y
		goto d
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		y = y + ay
		ax = az
		goto V
	}
	goto a
U:
	if d&63488 != 55296 {
		goto W
	}
	am = 0
	if c == am {
		g = am
		goto c
	}
	an = 0
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ao == an {
		g = an
		goto c
	}
	I = c + 2
	if ao == d {
		goto X
	}
	ar = 0
	as = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if as == ar {
		g = ar
		goto c
	}
	at = as
	J = d & 56320
Y:
	l = c
	au = at
	x = I
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != d {
		goto j
	}
	if J == 55296 {
		goto aa
	}
	if J != 56320 {
		g = x
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if aS&64512 == 55296 {
		goto j
	}
	g = x
c:
	r = g
	goto f
e:
	g = o
	goto c
W:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ah == d {
		o = c
		goto e
	}
	ai = c
	aj = ah
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0
	if aj == ak {
		g = ak
		goto c
	}
	H = ai + 2
	al = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	if al != d {
		ai = H
		aj = al
		goto ab
	}
	o = H
	goto e
X:
	ap = 55296
	if d&56320 != ap {
		o = c
		goto e
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if aq&64512 == 56320 {
		at = aq
		J = ap
		goto Y
	}
	o = c
	goto e
ac:
	g = 0
	goto c
k:
	aw = 2
	if K != 0 {
		l = l + aw
		au = K
		x = x + aw
		goto Z
	}
	goto ac
aa:
	av = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	if av&64512 == 56320 {
		K = av
		goto k
	}
	o = l + 2
	goto e
j:
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	K = aT
	goto k
H:
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aA == 0 {
		goto a
	}
	L = c + 2
	if aA == d {
		goto ad
	}
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if aB != 0 {
		aD = aB
		goto l
	}
	goto a
l:
	aE = aD
	h = L
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE&65535 != d {
		goto m
	}
	if base.B2i32(d&64512 != 56320) == 0 {
		goto af
	}
ag:
	aW = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if aW&64512 != 55296 {
		goto ah
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(h+2))))
	if aF&64512 == 56320 {
		N = aF
		goto n
	}
	r = h
	goto f
ai:
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if aC&64512 != 56320 {
		j = c
		goto b
	}
	aD = aC
	goto l
ad:
	if d&64512 == 55296 {
		goto ai
	}
	q = c
	goto d
n:
	if N&65535 != 0 {
		aE = N
		h = h + 2
		goto ae
	}
	goto a
m:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(h+2))))
	N = aX
	goto n
af:
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if aV&64512 == 55296 {
		goto m
	}
	goto ag
ah:
	r = h
	goto f
J:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(i-2))))
	if aZ&64512 == 55296 {
		goto i
	}
	goto K
C:
	s = z
	goto g
D:
	aL = (s - B) >> 1
	goto E
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, e, h, i, j, b, k, f int32
	c = -26
	d = 37
	if base.B2i32(uint32(l1-97) < uint32(c))&base.B2i32(uint32(l1-65) <= uint32(d))|base.B2i32(uint32(l1-65345) < uint32(c))&base.B2i32(uint32(l1-65313) <= uint32(d)) != 0 {
		f = 1
	} else {
		if uint32(l1) <= 55295 {
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[68]))))
			b = l1&31 + g<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					e = 640
				} else {
					e = 0
				}
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+e)+uint32(_consts[68]))))
				b = l1&31 + h<<2
			} else {
				if 1114111 < uint32(l1) {
					b = 4756
				} else {
					i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[69]))))
					j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+i<<1)+uint32(_consts[68]))))
					b = l1&31 + j<<2
				}
			}
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[68]))))
		f = base.B2i32(k&31 == 9)
	}
	return f
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, D, ai, c, e, aj, p, E, r, F, ak, al, d, i, G, s int32
	var am, H, an, ao, ap, aq, t, ar, j, k, as, f, h, n, I, J int32
	var u, K, v, L, w, at, N, au, av, O, P, Q, R, x, aw, ax int32
	var S, T, y, U, ay, V, W, X, Y, Z, z, az, aa, ab, aA, g int32
	var A, aB, aC, aD, q, o, B, aE, ac, aF, aG, aH, ad, aI, C, ae int32
	var aJ, af, l, ag, aK, aL int32
	if l3 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ah {
		goto d
	}
	if l0 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if D == ai-1 {
		goto h
	}
	c = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(e) >> 28) {
	case 0, 6:
		goto i
	case 1, 7, 14:
		goto j
	case 2, 4, 5:
		goto k
	case 3:
		goto l
	case 8, 9:
		goto m
	default:
	}
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto d
l:
	m.StepsLeft = b - 1
	aL = Fn8843(m, l0, e, c, l1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aL
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = aD + 20
	o = -1
	if c < 0 {
		l = o
		goto b
	}
	B = e & 268435455
	switch int32(uint32(e)>>28) - 8 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		l = o
	}
b:
	ag = l
p:
	m.StepsLeft = b - 1
	aK = Fn8843(m, l0, ag, c, l1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aK
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = as + 20
	h = -1
	if c < 0 {
		g = h
		goto a
	}
	n = e & 268435455
	switch int32(uint32(e)>>28) - 2 {
	case 0:
		goto q
	default:
		g = h
	case 2:
		goto r
	case 3:
		goto s
	}
a:
	A = g
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aC = Fn8843(m, l0, A, aB, l1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aC
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = aj + 20
	E = 0
	if e&-268435456 == 1610612736 {
		goto t
	}
	if 268435455 < uint32(e) {
		j = E
		k = E
		goto c
	}
	if e != 0 {
		goto u
	}
	t = 25856192
v:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	j = t + 4
	k = ar
c:
	if l1 != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return j
t:
	r = e & 268435455
	F = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if r < F {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = al + (r-F)<<1
z:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if i&64512 != 56320 {
		goto A
	}
	if uint32(i) <= 57326 {
		goto B
	}
	if uint32(i) <= 57342 {
		goto C
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	j = d + 6
	k = ao | ap<<16
	goto c
y:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+24))
	d = ak + r<<1
	goto z
A:
	if i != 0 {
		goto D
	}
	H = d
E:
	j = d
	k = (H - d) >> 1
	goto c
D:
	G = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G + 2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if am != 0 {
		G = s
		goto F
	}
	H = s
	goto E
B:
	j = d + 2
	k = i & 1023
	goto c
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	j = d + 4
	k = an | i<<16 + 537985024
	goto c
u:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t = aq + e<<2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto x
r:
	if n == 0 {
		g = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = W + n<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y <= c {
		g = h
		goto a
	}
	Z = X + 4
	if l2 != 0 {
		goto G
	}
H:
	ab = 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z+Y<<(uint(ab)%32)+c<<(uint(ab)%32))))
	g = aA
	goto a
s:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = av + n<<1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32(P) <= uint32(c) {
		g = h
		goto a
	}
	Q = O + 2
	if l2 != 0 {
		goto I
	}
J:
	T = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Q+c<<(uint(T)%32)+P<<(uint(T)%32)))))
	U = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if U <= y {
		goto K
	}
	V = y
L:
	A = V | 1610612736
	goto e
q:
	if n == 0 {
		g = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I + n<<2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if uint32(u) <= uint32(c) {
		g = h
		goto a
	}
	K = J + 2
	v = 1
	if l2 != 0 {
		goto M
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(K+u<<(uint(v)%32)+(u^-1)&v<<(uint(v)%32)+c<<2)))
	A = au
	goto e
M:
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(K+c<<1))))
	if w < L {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = at + w - L
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	goto N
O:
	N = w + I
	goto P
I:
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Q+c<<1))))
	if x < R {
		goto Q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = ax + x - R
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	goto J
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = aw + x
	goto R
K:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	V = ay + (y - U)
	goto L
G:
	z = *(*int32)(unsafe.Add(a, uint32(Z+c<<2)))
	if 0 <= z {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = az + z&2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	goto H
S:
	aa = z + W
	goto T
o:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ad = aH + B<<1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32(aI) <= uint32(c) {
		l = o
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ad+c<<1)+2)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ae <= C {
		goto U
	}
	af = C
V:
	l = af | 1610612736
	goto b
n:
	if B == 0 {
		l = o
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ac = aE + B<<2
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aF <= c {
		l = o
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac+c<<2)+4))
	ag = aG
	goto p
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	af = aJ + (C - ae)
	goto V
}
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, f, g, s, k, c, l, h, i, t, u, j, e, n, o int32
	var p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q+o<<2))) = l1
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n
	p = n + 1
	q = e
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= -2 {
		goto a
	}
	f = d + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < g {
		goto f
	}
	if 1073741824 <= g {
		goto a
	}
	k = g << 1
	if f < k {
		goto g
	}
	c = f
h:
	if 536870912 <= uint32(c) {
		goto a
	}
	l = c << 2
	h = 25542640
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == h {
		goto i
	}
	if c == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	u = Fn1064(m, i, l)
	a = m.M
	b = m.StepsLeft
	j = u
k:
	if j != 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = d
	p = f
	q = s
	goto c
g:
	c = k
	goto h
i:
	if c == 0 {
		e = h
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	j = t
	goto k
j:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	e = h
	goto b
}
func Fn8972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, g, q, r, s, h, i, j, e, t, k, f, u, v, w int32
	var x, y, z, l, A, B, n, o, c int32
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < p {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&1 == 0 {
		goto c
	}
	k = g
	f = d
d:
	if k&2 == 0 {
		goto e
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+136))
	m.StepsLeft = b - 1
	n = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = n + l
	if base.B2i32(n < 0) == base.B2i32(o < l) {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
a:
	m.StepsLeft = b
	return c
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&20 == 4 {
		goto f
	}
	i = -12
g:
	j = i&h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < t {
		c = e
		goto a
	}
	k = j
	f = e
	goto d
f:
	i = -10
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < w {
		c = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = x | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < z {
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn8994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, h, t, u, v, e, i, w, x, j, k, l, n, f, o int32
	var p, y, z, q, A, B, C, c, D, r, g int32
	d = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < s {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		g = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		c = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&1 == 0 {
		goto c
	}
	o = e
	p = i
d:
	if p&2 != 0 {
		c = o
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+128))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		c = q
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = A | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = C
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = 0
	g = base.B2i32(D != r) & base.B2i32(c <= r)
b:
	m.StepsLeft = b
	return g
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		c = j
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if k&20 == 4 {
		goto e
	}
	l = -12
f:
	n = l&k | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(n)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		c = f
		goto a
	}
	o = f
	p = n
	goto d
e:
	l = -10
	goto f
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, d, G, H, e, I, k, w, J, n, o, K, g, p, x int32
	var q, y, L, N, O, P, f, Q, h, R, c, S, T, z, A, U int32
	var r, V, W, X, i, s, B, t, C, j int32
	var Y, Z, aa int64
	var D, l, E, u float64
	_ = P
	v = 0
	F = m.G0
	d = F - 48
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < G {
		j = v
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25543456
	e = d + 12
	I = m.G0
	k = I - 32
	m.G0 = k
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if w == 0 {
		goto e
	}
	n = w
f:
	if e == n {
		goto g
	}
	o = d + 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 2 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = 0
	if base.B2i32(p == x)|base.B2i32(p == 25542640) == x {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = 0
	if base.B2i32(q == y)|base.B2i32(q == 25542640) == y {
		goto j
	}
k:
	if g == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
c:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(L)
	m.StepsLeft = b - 1
	Fn8478(m, o, n+4)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = k + 32
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+44))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X != 2 {
		j = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if i == 0 {
		j = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = 0
	if base.B2i32(s == B)|base.B2i32(s == 25542640) == B {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = 0
	if base.B2i32(t == C)|base.B2i32(t == 25542640) == C {
		goto p
	}
q:
	if i == 25542640 {
		j = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = f
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return j
e:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	m.StepsLeft = b - 1
	J = Fn8475(m, k+28)
	a = m.M
	b = m.StepsLeft
	n = J
	goto f
h:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	Q = m.G0
	h = Q - 16
	m.G0 = h
	m.StepsLeft = b - 1
	R = Fn10589(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8957(m, f, R, e, l3)
	a = m.M
	b = m.StepsLeft
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+248)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(c))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, h)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	Z = base.I64_div_s(Y, int64(1000))
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < T {
		goto b
	}
	D = float64(1.838821689216e+17)
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	l = base.F64_convert_i64_s(Z + aa*1000)
	if base.F64_gt(l, D) != 0 {
		goto r
	}
	E = float64(-1.84303902528e+17)
	if base.F64_lt(l, E) != 0 {
		goto s
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	r = U
	u = l
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = u
	V = r&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(V)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(W)
b:
	m.G0 = h + 16
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
r:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if z&16 != 0 {
		r = z
		u = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if A&16 != 0 {
		r = A
		u = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, A, B, C, d, D, h, q, E, j, k int32
	var F, e, l, r, n, s, G, H, I, J, K, L, i, N, f, o int32
	var t, p, u, g int32
	_ = J
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		g = 0
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		A = *(*int32)(unsafe.Add(a, uint32(z)+40))
		m.StepsLeft = b - 1
		B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25543456
		d = c + 12
		D = m.G0
		h = D - 32
		m.G0 = h
		q = *(*int32)(unsafe.Add(a, _consts[67]))
		if q == 0 {
			*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
			m.StepsLeft = b - 1
			E = Fn8475(m, h+28)
			a = m.M
			b = m.StepsLeft
			j = E
		} else {
			j = q
		}
		if d == j {
		} else {
			k = c + 16
			F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			if F != 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if e == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(e)+8))
					r = 0
					if base.B2i32(l == r)|base.B2i32(l == 25542640) == r {
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					n = *(*int32)(unsafe.Add(a, uint32(e)+4))
					s = 0
					if base.B2i32(n == s)|base.B2i32(n == 25542640) == s {
						m.StepsLeft = b - 1
						Fn1062(m, n)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if e == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, e)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			G = 0
			*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(G)
			m.StepsLeft = b - 1
			Fn8478(m, k, j+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = h + 32
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		I = *(*int32)(unsafe.Add(a, uint32(H)+48))
		m.StepsLeft = b - 1
		J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, d)
		a = m.M
		b = m.StepsLeft
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		L = *(*int32)(unsafe.Add(a, uint32(K)+28))
		m.StepsLeft = b - 1
		i = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, B, l2, l3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d))) = 25543456
		N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if N != 2 {
			g = i
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)+28))
			if f == 0 {
				g = i
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(f)+8))
				t = 0
				if base.B2i32(o == t)|base.B2i32(o == 25542640) == t {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				p = *(*int32)(unsafe.Add(a, uint32(f)+4))
				u = 0
				if base.B2i32(p == u)|base.B2i32(p == 25542640) == u {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if f == 25542640 {
					g = i
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
					g = i
				}
			}
		}
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return g
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k, z, l, A, c, d, B, e, n, C, o, D, p, q, f int32
	var g, h, r, s, t, i, u, j, E, F, G, v, H, w, I, x int32
	var J int32
	_ = E
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if k&1 != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if l&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = base.I32_extend16_s(k)
	if c < 0 {
		goto e
	}
	d = c >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(l)
	if e < 0 {
		goto g
	}
	n = e >> 5
h:
	if d != n {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c&2 != 0 {
		goto i
	}
	o = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto k
	}
	p = D
l:
	q = d << 1
	f = 0
	if q == f {
		j = f
		goto c
	}
	g = o
	h = p
	r = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto n
	}
	j = s - t
c:
	if j != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	E = Fn8750(m, l3, l0+8, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l3
a:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if F&4 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	v = G - 4
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	w = H - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	x = I - 4
	if x == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
b:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	m.StepsLeft = b
	return l3
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if z&1 != 0 {
		goto o
	}
	goto a
e:
	d = A
	goto f
g:
	n = B
	goto h
i:
	o = l0 + 14
	goto j
k:
	p = l1 + 6
	goto l
n:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto m
	}
	j = f
	goto c
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, g, c, h, i, j, k, p, q, r, s, f, l, n, t int32
	var u, e int32
	d = 0
	if l1 == d {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g == 0 {
		goto d
	}
	j = g
e:
	k = 0
	m.StepsLeft = b - 1
	Fn8934(m, j, l1, k, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < p {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		e = d
		goto a
	}
	f = l0
	l = l1
	n = 16
f:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t+n)))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	e = l
a:
	m.StepsLeft = b
	return e
b:
	f = l1
	l = d
	n = 4
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b - 1
	Fn8930(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	if l1 != 0 {
		goto b
	}
	e = d
	goto a
d:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto h
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	m.StepsLeft = b - 1
	i = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	j = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, e, d, f, w, j, k, l, g, x, n, o, y, p int32
	var q, z, r, s, t, h, A, B, C, u int32
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < v {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e <= 0 {
		goto a
	}
	d = 0
	f = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= d {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(w+f)))
	if l1 != j {
		goto b
	}
	k = e - 1
	if uint32(d) < uint32(k) {
		goto e
	}
	s = k
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(h)))
		C = *(*int32)(unsafe.Add(a, uint32(B)+4))
		m.StepsLeft = b - 1
		m.T0[C].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
b:
	u = d + 1
	if e != u {
		d = u
		f = f + 4
		goto d
	}
	goto a
e:
	l = d
	g = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = x + g
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(n+o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	p = 1
	q = l + p
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = z - p
	if q < r {
		l = q
		g = g + o
		goto i
	}
	s = r
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn9072(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, n, i, f, j, e, k, l, o, p, g, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863168
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if h != 0 {
			d = h
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				n = *(*int32)(unsafe.Add(a, uint32(d)+64))
				*(*int32)(unsafe.Add(a, uint32(d)+64)) = n - 1
				i = *(*int32)(unsafe.Add(a, uint32(d)+8))
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = 0
		if base.B2i32(f == j)|base.B2i32(f == 25542640) == j {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(c)+16))
		k = 0
		if base.B2i32(e == 25542640)|base.B2i32(e == k)|base.B2i32(e == c+20) == k {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = 0
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		o = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(o != 19700503) != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if p != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9091(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, d, n, o, e, p, f, q, g, r, s, h, t, i int32
	var u, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863468
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n&4 == d {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		e = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		f = p - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			g = q - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862516
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r&4 == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = s - 4
		t = *(*int32)(unsafe.Add(a, uint32(h)))
		i = t - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = u - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, t, u, v, f, w, x, e, c, y, g, h, i int32
	var j, k, l, z, A, B, n, C, o, D, p, E int32
	_ = z
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if r&1 == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+36))
		m.StepsLeft = b - 1
		u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		v = 47
		*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(v)
		f = 0
		m.StepsLeft = b - 1
		w = Fn8749(m, u, d+14, f, 1)
		a = m.M
		b = m.StepsLeft
		x = *(*int32)(unsafe.Add(a, uint32(l0)+208))
		e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+204)))
		if e < f {
			c = x
		} else {
			c = e >> 5
		}
		if c == 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+216))
			if e&2 != 0 {
				g = l0 + 206
			} else {
				g = y
			}
			h = c >> 31 & c
			i = c - h
			if c < i {
				j = c
			} else {
				j = i
			}
			k = 0
			if k <= c {
				l = j
			} else {
				l = k
			}
			m.StepsLeft = b - 1
			z = Fn8749(m, w, g, h, l)
			a = m.M
			b = m.StepsLeft
		}
	} else {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		if A&4 == 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			n = B - 4
			C = *(*int32)(unsafe.Add(a, uint32(n)))
			o = C - 1
			*(*int32)(unsafe.Add(a, uint32(n))) = o
			if o != 0 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				p = D - 4
				if p == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		E = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return l1
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, n, u, e, o, v, w, c, h, i, p, j, k, g int32
	var q, l, x, y, f, z, r int32
	s = m.G0
	d = s - 32
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 5111
	*(*int32)(unsafe.Add(a, _consts[71])) = 1363
	m.StepsLeft = b - 1
	e = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	m.StepsLeft = b - 1
	Fn8594(m, d+28, r, d+16, d+12, 0, l3)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r = u
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25866080
	o = 0
	v = 3
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w <= o {
		goto h
	}
i:
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z <= 0 {
		r = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25866080
	if f != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	i = h * 12
	if i == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto n
	}
	k = j
o:
	g = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	q = g + 12
	if uint32(q) < uint32(i+k) {
		g = q
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(h), float32(0.5)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < y {
		goto d
	}
	f = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	f = 0
	goto c
d:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
m:
	p = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	k = p
	goto o
j:
	m.StepsLeft = b - 1
	Fn8591(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var dy, e, dz, i, ap, j, k, l, f, aq, n, o, dA, dB, dC, ar int32
	var dD, as, dE, b, g, dF, at, au, av, p, aw, ax, ay, az, q, aA int32
	var aB, aC, aD, r, aE, aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN int32
	var aO, aP, u, aQ, aR, aS, aT, v, aU, aV, aW, aX, w, aY, aZ, a0 int32
	var a1, x, a2, a3, a4, a5, y, a6, a7, a8, a9, z, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, B, bi, bj, bk, bl, C, bm, bn, bo, bp, D int32
	var bq, br, bs, bt, E, bu, bv, bw, bx, F, by, bz, bA, bB, G, bC int32
	var bD, bE, bF, H, bG, bH, bI, bJ, I, bK, bL, bM, bN, J, bO, bP int32
	var bQ, bR, K, bS, L, dG, bT, bU, bV, N, bW, bX, bY, dH, dI, dJ int32
	var O, P, dK, bZ, dL, b0, dM, c, h, dN, b1, b2, b3, Q, b4, b5 int32
	var b6, b7, R, b8, b9, ca, cb, S, cc, cd, ce, cf, T, cg, ch, ci int32
	var cj, U, ck, cl, cm, cn, V, co, cp, cq, cr, W, cs, ct, cu, cv int32
	var X, cw, cx, cy, cz, Y, cA, cB, cC, cD, Z, cE, cF, cG, cH, aa int32
	var cI, cJ, cK, cL, ab, cM, cN, cO, cP, ac, cQ, cR, cS, cT, ad, cU int32
	var cV, cW, cX, ae, cY, cZ, c0, c1, af, c2, c3, c4, c5, ag, c6, c7 int32
	var c8, c9, ah, da, db, dc, dd, ai, de, df, dg, dh, aj, di, dj, dk int32
	var dl, ak, dm, dn, do, dp, al, dq, am, dO, dr, ds, dt, an, du, dv int32
	var dw, dP, dQ, dR, dS, ao, dx, dT int32
	dy = m.G0
	e = dy - 16
	m.G0 = e
	dz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dz {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(i == 0)|base.B2i32(i != ap) != 0 {
		n = i
		o = ap
		goto b
	}
	j = l1 + 1
	k = 8576856
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		n = f
		o = l
		goto b
	}
	aq = 1
	if f == l {
		j = j + aq
		k = k + aq
		goto d
	}
	n = f
	o = l
b:
	if n-o == 0 {
		goto e
	}
	m.StepsLeft = d - 1
	Fn8997(m, l0, l1, l2)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = d
	return
e:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dA&8 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 12
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if ar == 127 {
		goto h
	}
	O = ar
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	P = O + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(P)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bZ = dK & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bZ)
	if P&255 == 127 {
		goto j
	}
	ao = P
	dx = bZ
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(ao)
	dT = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dT)
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+128))
	m.StepsLeft = d - 1
	m.T0[dC].(func(*base.Module, int32, int32))(m, l0, e+12)
	a = m.M
	d = m.StepsLeft
	goto g
h:
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dD)
	as = 24
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(dE)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dF = base.B2i32(base.I32_extend8_s(g) <= b)
	at = 127
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	av = base.I32_extend8_s(au)
	if base.I32_extend8_s(g) <= b {
		goto m
	}
	p = g
n:
	aw = base.B2i32(b < av) & base.B2i32(av < base.I32_extend8_s(p))
	if aw != 0 {
		goto o
	}
	ax = 0 - (dF | base.B2i32(g == at))
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	az = base.I32_extend8_s(ay)
	if aw != 0 {
		goto q
	}
	q = p
r:
	aA = base.B2i32(b < az) & base.B2i32(az < base.I32_extend8_s(q))
	if aA != 0 {
		goto s
	}
	aB = ax
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	aD = base.I32_extend8_s(aC)
	if aA != 0 {
		goto u
	}
	r = q
v:
	aE = base.B2i32(b < aD) & base.B2i32(aD < base.I32_extend8_s(r))
	if aE != 0 {
		goto w
	}
	aF = aB
x:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	aH = base.I32_extend8_s(aG)
	if aE != 0 {
		goto y
	}
	s = r
z:
	aI = base.B2i32(b < aH) & base.B2i32(aH < base.I32_extend8_s(s))
	if aI != 0 {
		goto A
	}
	aJ = aF
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	aL = base.I32_extend8_s(aK)
	if aI != 0 {
		goto C
	}
	t = s
D:
	aM = base.B2i32(b < aL) & base.B2i32(aL < base.I32_extend8_s(t))
	if aM != 0 {
		goto E
	}
	aN = aJ
F:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	aP = base.I32_extend8_s(aO)
	if aM != 0 {
		goto G
	}
	u = t
H:
	aQ = base.B2i32(b < aP) & base.B2i32(aP < base.I32_extend8_s(u))
	if aQ != 0 {
		goto I
	}
	aR = aN
J:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	aT = base.I32_extend8_s(aS)
	if aQ != 0 {
		goto K
	}
	v = u
L:
	aU = base.B2i32(b < aT) & base.B2i32(aT < base.I32_extend8_s(v))
	if aU != 0 {
		goto M
	}
	aV = aR
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	aX = base.I32_extend8_s(aW)
	if aU != 0 {
		goto O
	}
	w = v
P:
	aY = base.B2i32(b < aX) & base.B2i32(aX < base.I32_extend8_s(w))
	if aY != 0 {
		goto Q
	}
	aZ = aV
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	a1 = base.I32_extend8_s(a0)
	if aY != 0 {
		goto S
	}
	x = w
T:
	a2 = base.B2i32(b < a1) & base.B2i32(a1 < base.I32_extend8_s(x))
	if a2 != 0 {
		goto U
	}
	a3 = aZ
V:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	a5 = base.I32_extend8_s(a4)
	if a2 != 0 {
		goto W
	}
	y = x
X:
	a6 = base.B2i32(b < a5) & base.B2i32(a5 < base.I32_extend8_s(y))
	if a6 != 0 {
		goto Y
	}
	a7 = a3
Z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	a9 = base.I32_extend8_s(a8)
	if a6 != 0 {
		goto aa
	}
	z = y
ab:
	ba = base.B2i32(b < a9) & base.B2i32(a9 < base.I32_extend8_s(z))
	if ba != 0 {
		goto ac
	}
	bb = a7
ad:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	bd = base.I32_extend8_s(bc)
	if ba != 0 {
		goto ae
	}
	A = z
af:
	be = base.B2i32(b < bd) & base.B2i32(bd < base.I32_extend8_s(A))
	if be != 0 {
		goto ag
	}
	bf = bb
ah:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	bh = base.I32_extend8_s(bg)
	if be != 0 {
		goto ai
	}
	B = A
aj:
	bi = base.B2i32(b < bh) & base.B2i32(bh < base.I32_extend8_s(B))
	if bi != 0 {
		goto ak
	}
	bj = bf
al:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	bl = base.I32_extend8_s(bk)
	if bi != 0 {
		goto am
	}
	C = B
an:
	bm = base.B2i32(b < bl) & base.B2i32(bl < base.I32_extend8_s(C))
	if bm != 0 {
		goto ao
	}
	bn = bj
ap:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	bp = base.I32_extend8_s(bo)
	if bm != 0 {
		goto aq
	}
	D = C
ar:
	bq = base.B2i32(b < bp) & base.B2i32(bp < base.I32_extend8_s(D))
	if bq != 0 {
		goto as
	}
	br = bn
at:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	bt = base.I32_extend8_s(bs)
	if bq != 0 {
		goto au
	}
	E = D
av:
	bu = base.B2i32(b < bt) & base.B2i32(bt < base.I32_extend8_s(E))
	if bu != 0 {
		goto aw
	}
	bv = br
ax:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	bx = base.I32_extend8_s(bw)
	if bu != 0 {
		goto ay
	}
	F = E
az:
	by = base.B2i32(b < bx) & base.B2i32(bx < base.I32_extend8_s(F))
	if by != 0 {
		goto aA
	}
	bz = bv
aB:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	bB = base.I32_extend8_s(bA)
	if by != 0 {
		goto aC
	}
	G = F
aD:
	bC = base.B2i32(b < bB) & base.B2i32(bB < base.I32_extend8_s(G))
	if bC != 0 {
		goto aE
	}
	bD = bz
aF:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	bF = base.I32_extend8_s(bE)
	if bC != 0 {
		goto aG
	}
	H = G
aH:
	bG = base.B2i32(b < bF) & base.B2i32(bF < base.I32_extend8_s(H))
	if bG != 0 {
		goto aI
	}
	bH = bD
aJ:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	bJ = base.I32_extend8_s(bI)
	if bG != 0 {
		goto aK
	}
	I = H
aL:
	bK = base.B2i32(b < bJ) & base.B2i32(bJ < base.I32_extend8_s(I))
	if bK != 0 {
		goto aM
	}
	bL = bH
aN:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	bN = base.I32_extend8_s(bM)
	if bK != 0 {
		goto aO
	}
	J = I
aP:
	bO = base.B2i32(b < bN) & base.B2i32(bN < base.I32_extend8_s(J))
	if bO != 0 {
		goto aQ
	}
	bP = bL
aR:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bR = base.I32_extend8_s(bQ)
	if bO != 0 {
		goto aS
	}
	K = J
aT:
	bS = base.B2i32(b < bR) & base.B2i32(bR < base.I32_extend8_s(K))
	if bS != 0 {
		goto aU
	}
	L = bP
aV:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bT = base.I32_extend8_s(dG)
	if bS != 0 {
		goto aW
	}
	bU = K
aX:
	if bT < base.I32_extend8_s(bU) {
		goto aY
	}
	bV = L
aZ:
	if b < bT {
		goto a0
	}
	N = L
a1:
	if 0 <= N {
		goto a2
	}
a3:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dI = dH + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	O = dJ
	goto i
m:
	p = at
	goto n
o:
	ax = 1
	goto p
q:
	q = au
	goto r
s:
	aB = 2
	goto t
u:
	r = ay
	goto v
w:
	aF = 3
	goto x
y:
	s = aC
	goto z
A:
	aJ = 4
	goto B
C:
	t = aG
	goto D
E:
	aN = 5
	goto F
G:
	u = aK
	goto H
I:
	aR = 6
	goto J
K:
	v = aO
	goto L
M:
	aV = 7
	goto N
O:
	w = aS
	goto P
Q:
	aZ = 8
	goto R
S:
	x = aW
	goto T
U:
	a3 = 9
	goto V
W:
	y = a0
	goto X
Y:
	a7 = 10
	goto Z
aa:
	z = a4
	goto ab
ac:
	bb = 11
	goto ad
ae:
	A = a8
	goto af
ag:
	bf = 12
	goto ah
ai:
	B = bc
	goto aj
ak:
	bj = 13
	goto al
am:
	C = bg
	goto an
ao:
	bn = 14
	goto ap
aq:
	D = bk
	goto ar
as:
	br = 15
	goto at
au:
	E = bo
	goto av
aw:
	bv = 16
	goto ax
ay:
	F = bs
	goto az
aA:
	bz = 17
	goto aB
aC:
	G = bw
	goto aD
aE:
	bD = 18
	goto aF
aG:
	H = bA
	goto aH
aI:
	bH = 19
	goto aJ
aK:
	I = bE
	goto aL
aM:
	bL = 20
	goto aN
aO:
	J = bI
	goto aP
aQ:
	bP = 21
	goto aR
aS:
	K = bM
	goto aT
aU:
	L = 22
	goto aV
aW:
	bU = bQ
	goto aX
aY:
	bV = 23
	goto aZ
a0:
	N = bV
	goto a1
a2:
	bW = 1
	bX = b + bW
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(N+(l0+100)))) = uint8(bX)
	bY = as - bW
	if bY != 0 {
		as = bY
		goto l
	}
	goto a3
j:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dL)
	b0 = 24
a4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(dM)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dN = base.B2i32(base.I32_extend8_s(h) <= c)
	b1 = 127
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	b3 = base.I32_extend8_s(b2)
	if base.I32_extend8_s(h) <= c {
		goto a5
	}
	Q = h
a6:
	b4 = base.B2i32(c < b3) & base.B2i32(b3 < base.I32_extend8_s(Q))
	if b4 != 0 {
		goto a7
	}
	b5 = 0 - (dN | base.B2i32(h == b1))
a8:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	b7 = base.I32_extend8_s(b6)
	if b4 != 0 {
		goto a9
	}
	R = Q
ba:
	b8 = base.B2i32(c < b7) & base.B2i32(b7 < base.I32_extend8_s(R))
	if b8 != 0 {
		goto bb
	}
	b9 = b5
bc:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	cb = base.I32_extend8_s(ca)
	if b8 != 0 {
		goto bd
	}
	S = R
be:
	cc = base.B2i32(c < cb) & base.B2i32(cb < base.I32_extend8_s(S))
	if cc != 0 {
		goto bf
	}
	cd = b9
bg:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	cf = base.I32_extend8_s(ce)
	if cc != 0 {
		goto bh
	}
	T = S
bi:
	cg = base.B2i32(c < cf) & base.B2i32(cf < base.I32_extend8_s(T))
	if cg != 0 {
		goto bj
	}
	ch = cd
bk:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	cj = base.I32_extend8_s(ci)
	if cg != 0 {
		goto bl
	}
	U = T
bm:
	ck = base.B2i32(c < cj) & base.B2i32(cj < base.I32_extend8_s(U))
	if ck != 0 {
		goto bn
	}
	cl = ch
bo:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	cn = base.I32_extend8_s(cm)
	if ck != 0 {
		goto bp
	}
	V = U
bq:
	co = base.B2i32(c < cn) & base.B2i32(cn < base.I32_extend8_s(V))
	if co != 0 {
		goto br
	}
	cp = cl
bs:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	cr = base.I32_extend8_s(cq)
	if co != 0 {
		goto bt
	}
	W = V
bu:
	cs = base.B2i32(c < cr) & base.B2i32(cr < base.I32_extend8_s(W))
	if cs != 0 {
		goto bv
	}
	ct = cp
bw:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	cv = base.I32_extend8_s(cu)
	if cs != 0 {
		goto bx
	}
	X = W
by:
	cw = base.B2i32(c < cv) & base.B2i32(cv < base.I32_extend8_s(X))
	if cw != 0 {
		goto bz
	}
	cx = ct
bA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	cz = base.I32_extend8_s(cy)
	if cw != 0 {
		goto bB
	}
	Y = X
bC:
	cA = base.B2i32(c < cz) & base.B2i32(cz < base.I32_extend8_s(Y))
	if cA != 0 {
		goto bD
	}
	cB = cx
bE:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	cD = base.I32_extend8_s(cC)
	if cA != 0 {
		goto bF
	}
	Z = Y
bG:
	cE = base.B2i32(c < cD) & base.B2i32(cD < base.I32_extend8_s(Z))
	if cE != 0 {
		goto bH
	}
	cF = cB
bI:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	cH = base.I32_extend8_s(cG)
	if cE != 0 {
		goto bJ
	}
	aa = Z
bK:
	cI = base.B2i32(c < cH) & base.B2i32(cH < base.I32_extend8_s(aa))
	if cI != 0 {
		goto bL
	}
	cJ = cF
bM:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	cL = base.I32_extend8_s(cK)
	if cI != 0 {
		goto bN
	}
	ab = aa
bO:
	cM = base.B2i32(c < cL) & base.B2i32(cL < base.I32_extend8_s(ab))
	if cM != 0 {
		goto bP
	}
	cN = cJ
bQ:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cP = base.I32_extend8_s(cO)
	if cM != 0 {
		goto bR
	}
	ac = ab
bS:
	cQ = base.B2i32(c < cP) & base.B2i32(cP < base.I32_extend8_s(ac))
	if cQ != 0 {
		goto bT
	}
	cR = cN
bU:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	cT = base.I32_extend8_s(cS)
	if cQ != 0 {
		goto bV
	}
	ad = ac
bW:
	cU = base.B2i32(c < cT) & base.B2i32(cT < base.I32_extend8_s(ad))
	if cU != 0 {
		goto bX
	}
	cV = cR
bY:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	cX = base.I32_extend8_s(cW)
	if cU != 0 {
		goto bZ
	}
	ae = ad
b0:
	cY = base.B2i32(c < cX) & base.B2i32(cX < base.I32_extend8_s(ae))
	if cY != 0 {
		goto b1
	}
	cZ = cV
b2:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	c1 = base.I32_extend8_s(c0)
	if cY != 0 {
		goto b3
	}
	af = ae
b4:
	c2 = base.B2i32(c < c1) & base.B2i32(c1 < base.I32_extend8_s(af))
	if c2 != 0 {
		goto b5
	}
	c3 = cZ
b6:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	c5 = base.I32_extend8_s(c4)
	if c2 != 0 {
		goto b7
	}
	ag = af
b8:
	c6 = base.B2i32(c < c5) & base.B2i32(c5 < base.I32_extend8_s(ag))
	if c6 != 0 {
		goto b9
	}
	c7 = c3
ca:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	c9 = base.I32_extend8_s(c8)
	if c6 != 0 {
		goto cb
	}
	ah = ag
cc:
	da = base.B2i32(c < c9) & base.B2i32(c9 < base.I32_extend8_s(ah))
	if da != 0 {
		goto cd
	}
	db = c7
ce:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	dd = base.I32_extend8_s(dc)
	if da != 0 {
		goto cf
	}
	ai = ah
cg:
	de = base.B2i32(c < dd) & base.B2i32(dd < base.I32_extend8_s(ai))
	if de != 0 {
		goto ch
	}
	df = db
ci:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	dh = base.I32_extend8_s(dg)
	if de != 0 {
		goto cj
	}
	aj = ai
ck:
	di = base.B2i32(c < dh) & base.B2i32(dh < base.I32_extend8_s(aj))
	if di != 0 {
		goto cl
	}
	dj = df
cm:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	dl = base.I32_extend8_s(dk)
	if di != 0 {
		goto cn
	}
	ak = aj
co:
	dm = base.B2i32(c < dl) & base.B2i32(dl < base.I32_extend8_s(ak))
	if dm != 0 {
		goto cp
	}
	dn = dj
cq:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	dp = base.I32_extend8_s(do)
	if dm != 0 {
		goto cr
	}
	al = ak
cs:
	dq = base.B2i32(c < dp) & base.B2i32(dp < base.I32_extend8_s(al))
	if dq != 0 {
		goto ct
	}
	am = dn
cu:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	dr = base.I32_extend8_s(dO)
	if dq != 0 {
		goto cv
	}
	ds = al
cw:
	if dr < base.I32_extend8_s(ds) {
		goto cx
	}
	dt = am
cy:
	if c < dr {
		goto cz
	}
	an = am
cA:
	if 0 <= an {
		goto cB
	}
c:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dQ = dP + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dQ)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ao = dR
	dx = dS & -12
	goto k
a5:
	Q = b1
	goto a6
a7:
	b5 = 1
	goto a8
a9:
	R = b2
	goto ba
bb:
	b9 = 2
	goto bc
bd:
	S = b6
	goto be
bf:
	cd = 3
	goto bg
bh:
	T = ca
	goto bi
bj:
	ch = 4
	goto bk
bl:
	U = ce
	goto bm
bn:
	cl = 5
	goto bo
bp:
	V = ci
	goto bq
br:
	cp = 6
	goto bs
bt:
	W = cm
	goto bu
bv:
	ct = 7
	goto bw
bx:
	X = cq
	goto by
bz:
	cx = 8
	goto bA
bB:
	Y = cu
	goto bC
bD:
	cB = 9
	goto bE
bF:
	Z = cy
	goto bG
bH:
	cF = 10
	goto bI
bJ:
	aa = cC
	goto bK
bL:
	cJ = 11
	goto bM
bN:
	ab = cG
	goto bO
bP:
	cN = 12
	goto bQ
bR:
	ac = cK
	goto bS
bT:
	cR = 13
	goto bU
bV:
	ad = cO
	goto bW
bX:
	cV = 14
	goto bY
bZ:
	ae = cS
	goto b0
b1:
	cZ = 15
	goto b2
b3:
	af = cW
	goto b4
b5:
	c3 = 16
	goto b6
b7:
	ag = c0
	goto b8
b9:
	c7 = 17
	goto ca
cb:
	ah = c4
	goto cc
cd:
	db = 18
	goto ce
cf:
	ai = c8
	goto cg
ch:
	df = 19
	goto ci
cj:
	aj = dc
	goto ck
cl:
	dj = 20
	goto cm
cn:
	ak = dg
	goto co
cp:
	dn = 21
	goto cq
cr:
	al = dk
	goto cs
ct:
	am = 22
	goto cu
cv:
	ds = do
	goto cw
cx:
	dt = 23
	goto cy
cz:
	an = dt
	goto cA
cB:
	du = 1
	dv = c + du
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(an+(l0+100)))) = uint8(dv)
	dw = b0 - du
	if dw != 0 {
		b0 = dw
		goto a4
	}
	goto c
	goto c
}
func Fn9222(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, g, o, h, p, c, d, i, e, j int32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868164
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if k&4 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		f = l - 4
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		g = n - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			h = o - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868564
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+8))
			i = 0
			if base.B2i32(d == i)|base.B2i32(d == 25542640) == i {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)+4))
			j = 0
			if base.B2i32(e == j)|base.B2i32(e == 25542640) == j {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, s, E, h, c, d, t, F, u, e, v, G, i, j, H, k int32
	var w, I, x, J, y, z, l, n, o, A, B, C, p, D, q, f int32
	var g int32
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = r
	c = r
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + E
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if t&1 != 0 {
		goto d
	}
	u = 0
	e = c + s
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if v&1 != 0 {
		g = u
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = base.I32_extend16_s(t)
	if i < 0 {
		goto e
	}
	j = i >> 5
f:
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	k = base.I32_extend16_s(v)
	if k < 0 {
		goto g
	}
	w = k >> 5
h:
	if j != w {
		g = u
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i&2 != 0 {
		goto i
	}
	x = I
j:
	J = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if k&2 != 0 {
		goto k
	}
	y = J
l:
	z = j << 1
	l = 0
	if z == l {
		q = l
		goto b
	}
	n = x
	o = y
	A = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto n
	}
	q = B - C
b:
	f = base.B2i32(q == 0)
o:
	if 7 < uint32(h) {
		g = f
		goto a
	}
	if f != 0 {
		h = h + 1
		c = c - -64
		goto c
	}
	g = f
a:
	m.StepsLeft = b
	return g
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+s+4))))
	f = F & 1
	goto o
e:
	j = G
	goto f
g:
	w = H
	goto h
i:
	x = d + 6
	goto j
k:
	y = e + 6
	goto l
n:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto m
	}
	q = l
	goto b
}
func Fn9300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, e, p, f, q, g, d, r, s, t, u, h int32
	var v, i, w, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25870796
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if n&4 == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		e = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		f = p - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			g = q - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(h)))
		i = v - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = w - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, i, f, j, o, d, g, k, h, l int32
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if n != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if c == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+8))
			i = 0
			if base.B2i32(e == i)|base.B2i32(e == 25542640) == i {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+4))
			j = 0
			if base.B2i32(f == j)|base.B2i32(f == 25542640) == j {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(d)+8))
			k = 0
			if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(d)+4))
			l = 0
			if base.B2i32(h == l)|base.B2i32(h == 25542640) == l {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if d == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, d, o, f, p, g, q, r, s, h, i, t, u, v int32
	var w, x, y, j, z, k, A, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= 0 {
		goto b
	}
	l = 0
c:
	m.StepsLeft = b
	return l
b:
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if e < c {
		goto d
	}
	d = 19
e:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	f = l0 + 100
	p = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if p < o {
		goto f
	}
	g = d
g:
	switch g - 2 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16:
		goto h
	case 15:
		goto i
	case 17:
		goto j
	default:
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if q <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch r {
	case 0:
		goto k
	case 1:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = A
	goto c
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, v, l1)
	a = m.M
	b = m.StepsLeft
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z <= j {
		goto m
	}
	k = j
n:
	m.StepsLeft = b
	return k
j:
	if 0 < e {
		goto l
	}
	m.StepsLeft = b
	return 1970
d:
	d = 1
	goto e
f:
	g = 17
	goto g
a:
	if c <= 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return t
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if h < c {
		goto p
	}
	i = h
q:
	m.StepsLeft = b
	return i
p:
	i = 1 - s
	goto q
o:
	m.StepsLeft = b
	return 1970
m:
	k = y
	goto n
}
func Fn9475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, i, b, j, s, k, l, c, n, o, t, u, d, e, p int32
	var v, f, q, g int32
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < r {
		g = h
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if base.B2i32(b < i)|base.B2i32(b < j) == 0 {
		goto c
	}
	if j <= 0 {
		goto d
	}
	k = l0 + 4
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < n {
		goto b
	}
	o = l - n
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t <= o {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(u+o<<2)))
	if d != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
a:
	return g
c:
	if !(b <= 0) {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		return s
	}
	return 1970
f:
	if d == -2147483391 {
		goto g
	}
	e = d>>16 - 1
h:
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= p {
		goto i
	}
	f = v
j:
	q = f + e
	if base.B2i32(e < p) == base.B2i32(q < f) {
		g = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	g = 0
	goto a
d:
	k = 25956796
	goto e
g:
	e = -2
	goto h
i:
	f = 1
	goto j
}
func Fn9508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, e, j, k, p, f, l, q, g, n, r, o, s int32
	var t, u int32
	if l0 != l1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+52))
			h = 0
			if base.B2i32(d == h)|base.B2i32(d == 25542640) == h {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if 0 < i {
				e = 0
				j = i
				k = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					p = *(*int32)(unsafe.Add(a, uint32(c)+8))
					f = *(*int32)(unsafe.Add(a, uint32(p+e)))
					l = 0
					if base.B2i32(f == l)|base.B2i32(f == 25542640) == l {
						m.StepsLeft = b - 1
						Fn1062(m, f)
						a = m.M
						b = m.StepsLeft
						q = *(*int32)(unsafe.Add(a, uint32(c)+4))
						g = q
					} else {
						g = j
					}
					n = k + 1
					if n < g {
						e = e + 4
						j = g
						k = n
						continue
					}
					break
					break
				}
			} else {
			}
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
			if r == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if o == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				}
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(t)
		u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, o, F, G, H, I, J, p, q, r, s, t, u, K, d, L int32
	var e, v, w, x, y, z, A, N, f, O, g, h, B, C, i, j int32
	var k, c, D, l, n int32
	if l0 == l1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 4
	F = *(*int32)(unsafe.Add(a, uint32(E-o)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H-o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if G != J {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto f
	}
	s = -1
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if t < 0 {
		d = s
		goto a
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if u < 0 {
		d = s
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[75])))
	d = K + u
a:
	L = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[76])))
	e = L
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != 0 {
		goto h
	}
	y = -1
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if z < 0 {
		f = y
		goto b
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if A < 0 {
		f = y
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[75])))
	f = N + A
b:
	O = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[76])))
	g = O
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(h == 0)|base.B2i32(h != B) != 0 {
		l = h
		n = B
		goto c
	}
	C = 1
	i = e + C
	j = g + C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto c
	}
	D = 1
	if c == k {
		i = i + D
		j = j + D
		goto j
	}
	l = c
	n = k
c:
	m.StepsLeft = b
	return base.B2i32(l-n == 0)
d:
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if q != 0 {
		goto k
	}
	r = 8637602
l:
	e = r
	goto g
k:
	r = q
	goto l
h:
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if w != 0 {
		goto m
	}
	x = 8637602
n:
	g = x
	goto i
m:
	x = w
	goto n
}
func Fn9516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, r, h, s, d, i, j, k, t, l, e, u, v, w, n int32
	var o, p int32
	var f, x, q int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= g {
		goto b
	}
	i = g + c - 1
	if i < l1 {
		goto a
	}
	j = 1
	k = i - l1 + j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == j {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = -1
	o = c - k
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x & (q<<(uint(base.I64_extend_i32_u(o<<2))%64) ^ q)
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	m.StepsLeft = b - 1
	Fn9517(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 1 {
		goto e
	}
f:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 25542640 {
		goto g
	}
h:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(s)
	goto f
g:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto h
c:
	l = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = w - k
	if n < e {
		l = e
		goto i
	}
	p = n
	goto d
}
func Fn9536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, s, t, c, e, I, u, v, J, k, K, L, w, l int32
	var N, d, h, f, x, n, o, y, O, z, A, P, p, B, Q, R int32
	var C, D, S, T, g, U, i, q, E, F, V, W int32
	var X, r, Y, Z int64
	j = l1
	if j == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < s {
		goto d
	}
	t = 0
e:
	c = t + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 0 {
		d = e
		goto a
	}
	if c+e < 16 {
		C = e
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	u = 1
	v = 40
	m.StepsLeft = b - 1
	J = Fn1063(m, u, v)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = J
	if e <= 0 {
		d = e
		goto a
	}
	k = 0
	r = X
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = base.I32_wrap_i64(r) & 15
	*(*uint8)(unsafe.Add(a, uint32(K+k))) = uint8(L)
	w = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w < l {
		k = w
		r = int64(uint64(r) >> 4)
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 1 {
		C = l
		goto b
	}
	d = l
a:
	h = c + d
	if h != 0 {
		goto g
	}
	p = d
h:
	if p != 0 {
		goto i
	}
j:
	if c != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + D
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S - c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 1 {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(j) | Z&-16
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + c
p:
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H + 1
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = s
	goto e
b:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y << (uint(base.I64_extend_i32_u(c<<2)) % 64)
	D = C
	goto m
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f < h {
		goto q
	}
	A = d
r:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(P)
	p = A
	goto h
q:
	x = h << 1
	m.StepsLeft = b - 1
	n = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f != 0 {
		goto s
	}
t:
	y = h - f
	if y != 0 {
		goto u
	}
v:
	if o != 25542640 {
		goto w
	}
	z = d
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	A = z
	goto r
s:
	base.MemoryCopy(m, n, o, f)
	goto t
u:
	base.MemoryFill(m, f+n, int32(0), y)
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = O
	goto x
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryCopy(m, B+c, B, p)
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryFill(m, Q, int32(0), c)
	goto l
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < g {
		goto y
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto z
	}
A:
	E = 1 - g
	if E != 0 {
		goto B
	}
C:
	if q != 25542640 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	F = i
F:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(j)
	goto o
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = U
	goto F
z:
	base.MemoryCopy(m, i, q, g)
	goto A
B:
	base.MemoryFill(m, i+g, int32(0), E)
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn9578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, s, t, e, j, k, l, f, n, u, g, o, v, h int32
	var p, w, q int32
	var r int64
	d = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + -44
	m.StepsLeft = b - 1
	s = Fn9569(m, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if base.B2i32(e == d)|base.B2i32(e == 25542640) == d {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < j {
		k = 0
		l = k
		f = k
		n = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			u = *(*int32)(unsafe.Add(a, uint32(c)+8))
			g = *(*int32)(unsafe.Add(a, uint32(u+f)))
			o = 0
			if base.B2i32(g == o)|base.B2i32(g == 25542640) == o {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				h = v
			} else {
				h = n
			}
			p = l + 1
			if p < h {
				l = p
				f = f + 4
				n = h
				continue
			}
			break
			break
		}
	} else {
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if q == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return t
}
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, h, i, e, f, u, j, d, k, v, g, l, w int32
	var n, o, p, q int32
	m.StepsLeft = c - 1
	b = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		h = *(*int32)(unsafe.Add(a, uint32(t+l1<<3)))
		i = h >> 31
		e = s + (h ^ i - i) + l2 + 1
		f = 0
		if l4 != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l4)+4))
			j = u
		} else {
			j = f
		}
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b))) = 25883508
		if d < l3 {
			k = 32
			v = base.I32_div_s(l3-k, k)
			g = e
			l = f
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				n = w + l*37
				o = g + v + 1
				if uint32(o) < uint32(e+l3) {
					g = o
					l = n
					continue
				}
				break
				break
			}
			p = n
		} else {
			p = f
		}
		q = 37
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = (l3*q+j)*q - 1835437561 + p
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn9658(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, p, d, e, h, f, g, q, i, r, j, s, k, t, l int32
	var n int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25884888
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25884864
	c = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if c != 0 {
		o = *(*int32)(unsafe.Add(b, uint32(c)))
		p = *(*int32)(unsafe.Add(b, uint32(o)+4))
		m.StepsLeft = a - 1
		m.T0[p].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn9547(m, l0+24)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
	} else {
		e = d - 4
		h = *(*int32)(unsafe.Add(b, uint32(e)))
		if h != 0 {
			f = h << 6
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = f + d
				*(*int32)(unsafe.Add(b, uint32(g+-64))) = 25837860
				q = int32(*(*uint8)(unsafe.Add(b, uint32(g-60))))
				if q&4 == 0 {
				} else {
					i = g - 48
					r = *(*int32)(unsafe.Add(b, uint32(i)))
					j = r - 4
					s = *(*int32)(unsafe.Add(b, uint32(j)))
					k = s - 1
					*(*int32)(unsafe.Add(b, uint32(j))) = k
					if k != 0 {
					} else {
						t = *(*int32)(unsafe.Add(b, uint32(i)))
						l = t - 4
						if l == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, l)
							b = m.M
							a = m.StepsLeft
						}
					}
				}
				n = f + -64
				if n != 0 {
					f = n
					continue
				}
				break
				break
			}
		} else {
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, p, q, d, e, i, f, g, r, j, s, k, t, l, u int32
	var n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25884888
	h = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 25884864
	c = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if c != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	Fn9547(m, l0+20)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
	} else {
		e = d - 4
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		if i != 0 {
			f = i << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				g = f + d
				*(*int32)(unsafe.Add(a, uint32(g+-64))) = 25837860
				r = int32(*(*uint8)(unsafe.Add(a, uint32(g-60))))
				if r&4 == 0 {
				} else {
					j = g - 48
					s = *(*int32)(unsafe.Add(a, uint32(j)))
					k = s - 4
					t = *(*int32)(unsafe.Add(a, uint32(k)))
					l = t - 1
					*(*int32)(unsafe.Add(a, uint32(k))) = l
					if l != 0 {
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(j)))
						n = u - 4
						if n == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, n)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				o = f + -64
				if o != 0 {
					f = o
					continue
				}
				break
				break
			}
		} else {
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return h
}
func Fn9660(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, p, q, e, f, i, g, h, r, j, s, k, t, l, u int32
	var n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25884888
	c = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(c))) = 25884864
	d = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	if d != 0 {
		p = *(*int32)(unsafe.Add(b, uint32(d)))
		q = *(*int32)(unsafe.Add(b, uint32(p)+4))
		m.StepsLeft = a - 1
		m.T0[q].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn9547(m, l0+20)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
	} else {
		f = e - 4
		i = *(*int32)(unsafe.Add(b, uint32(f)))
		if i != 0 {
			g = i << 6
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = g + e
				*(*int32)(unsafe.Add(b, uint32(h+-64))) = 25837860
				r = int32(*(*uint8)(unsafe.Add(b, uint32(h-60))))
				if r&4 == 0 {
				} else {
					j = h - 48
					s = *(*int32)(unsafe.Add(b, uint32(j)))
					k = s - 4
					t = *(*int32)(unsafe.Add(b, uint32(k)))
					l = t - 1
					*(*int32)(unsafe.Add(b, uint32(k))) = l
					if l != 0 {
					} else {
						u = *(*int32)(unsafe.Add(b, uint32(j)))
						n = u - 4
						if n == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, n)
							b = m.M
							a = m.StepsLeft
						}
					}
				}
				o = g + -64
				if o != 0 {
					g = o
					continue
				}
				break
				break
			}
		} else {
		}
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		}
	}
	if c != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9676(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, k, l, n, o, e, p, f, q, g, r, s, h, t, i int32
	var u, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885352
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			l = *(*int32)(unsafe.Add(a, uint32(k)+4))
			m.StepsLeft = c - 1
			m.T0[l].(func(*base.Module, int32))(m, d)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25837860
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
		if n&4 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = o - 4
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			f = p - 1
			*(*int32)(unsafe.Add(a, uint32(e))) = f
			if f != 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)+92))
				g = q - 4
				if g == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, g)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25837860
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		if r&4 == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+24))
			h = s - 4
			t = *(*int32)(unsafe.Add(a, uint32(h)))
			i = t - 1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+24))
				j = u - 4
				if j == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, j)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		if b == 25542640 {
		} else {
			m.StepsLeft = c - 1
			Fn1062(m, b)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.StepsLeft = c
	return l0
}
func Fn9677(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, l, n, o, e, p, f, q, g, r, s, h, t, i int32
	var u, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885352
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)+140))
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			l = *(*int32)(unsafe.Add(a, uint32(k)+4))
			m.StepsLeft = b - 1
			m.T0[l].(func(*base.Module, int32))(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
		if n&4 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c)+92))
			e = o - 4
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			f = p - 1
			*(*int32)(unsafe.Add(a, uint32(e))) = f
			if f != 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)+92))
				g = q - 4
				if g == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if r&4 == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(c)+24))
			h = s - 4
			t = *(*int32)(unsafe.Add(a, uint32(h)))
			i = t - 1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)+24))
				j = u - 4
				if j == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9780(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, k, e, f, l, g, n, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887356
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if j == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+400)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if k == 1 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879664
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if l == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n != 1 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if i == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, d, n, o, c, y, p, q, z, f, r, A, e int32
	var s, t, g, h, u, v, w, x, B int32
	_ = B
	i = 1536
	if l2&i == i {
		d = 384
	} else {
		if l2&1024 != 0 {
			d = 224
		} else {
			j = 768
			if l2&j == j {
				d = 368
			} else {
				if l2&512 != 0 {
					k = 376
				} else {
					k = 216
				}
				if l2&256 != 0 {
					l = 208
				} else {
					l = k
				}
				d = l
			}
		}
	}
	n = d + l1
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == c {
		y = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
		m.StepsLeft = b
		return
	}
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	q = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if f&p != 0 {
		r = l1 + 10
	} else {
		r = z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f < 0 {
		e = A
	} else {
		e = f >> 5
	}
	if c < e {
		s = c
	} else {
		s = e
	}
	t = 0
	if t <= c {
		g = s
	} else {
		g = t
	}
	h = o - c
	u = e - g
	if h < u {
		v = h
	} else {
		v = u
	}
	w = 0
	if w <= h {
		x = v
	} else {
		x = w
	}
	m.StepsLeft = b - 1
	B = Fn8759(m, l0, q, q, r, g, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9833(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, k, e, f, l, n, g, o, h, p, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25888192
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if j == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25882208
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if k == 1 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = f
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&4 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = n - 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		h = o - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			i = p - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var u, i, c, v, j, d, k, l, w, e, n, f, o, x, p, g int32
	var q, h, r, s, y, t int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if i&2 != 0 {
		goto a
	}
	c = u
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = base.I32_extend16_s(i)
	if j < 0 {
		goto c
	}
	d = j >> 5
d:
	k = l3 + 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(b, uint32(l+l1<<3)))
	e = l1
	n = w
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = k + n
	if uint32(o) < uint32(d) {
		goto f
	}
	p = 65535
g:
	g = l + 8 + e<<3
	q = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = q + 1
	if l2 <= h {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	s = r + k
	if uint32(s) < uint32(d) {
		goto j
	}
	t = 65535
k:
	if p&65535 == t&65535 {
		g = g + 8
		q = h
		goto h
	}
	e = h
	n = r
	f = f + 1
	goto e
a:
	c = l0 + 14
	goto b
c:
	d = v
	goto d
i:
	m.StepsLeft = a
	return f + 1
f:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(c+o<<1))))
	p = x
	goto g
j:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(c+s<<1))))
	t = y
	goto k
}
func Fn9867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var v, i, c, w, j, d, k, l, x, e, f, n, o, y, p, g int32
	var q, r, s, z, t, h, u int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if i&2 != 0 {
		c = l0 + 14
	} else {
		c = v
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = base.I32_extend16_s(i)
	if j < 0 {
		d = w
	} else {
		d = j >> 5
	}
	k = l2 + 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(b, uint32(l+l1<<3)))
	e = l1
	f = l3
	n = x
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		o = k + n
		if uint32(o) < uint32(d) {
			y = int32(*(*uint16)(unsafe.Add(b, uint32(c+o<<1))))
			p = y
		} else {
			p = 65535
		}
		g = l + 8 + e<<3
		q = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			r = *(*int32)(unsafe.Add(b, uint32(g)))
			s = r + k
			if uint32(s) < uint32(d) {
				z = int32(*(*uint16)(unsafe.Add(b, uint32(c+s<<1))))
				t = z
			} else {
				t = 65535
			}
			h = q + 1
			if p&65535 == t&65535 {
				g = g + 8
				q = h
				continue
			}
			break
			break
		}
		u = 1
		if u < f {
			e = h
			f = f - u
			n = r
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return h
}
func Fn9885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, x, X, Y, Z, aa, c, ab, ac, j, y, z, A, ad, k int32
	var ae, B, af, ag, C, ah, l, ai, aj, ak, al, am, an, ao, e, ap int32
	var D, E, F, aq, G, ar, n, as, H, I, J, o, g, p, at, q int32
	var au, av, K, aw, h, L, r, ax, ay, az, N, aA, O, P, Q, R int32
	var s, aB, t, aC, aD, aE, u, S, aF, T int32
	var U, V, aG, v, f float64
	var aH, aI, w, i, aJ int64
	_ = an
	W = m.G0
	d = W - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, x, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Z {
		goto c
	}
	aa = m.G0
	c = aa - 80
	m.G0 = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if ab != 0 {
		goto f
	}
g:
	m.G0 = c + 80
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aG = Fn9525(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10796(m, d, am, aG, l2+96, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn9504(m, l2+336, l0+4)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao <= 0 {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < O {
		goto j
	}
k:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aF == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(U, float64(0)) != 0 {
		goto l
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	af = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ag == 1 {
		goto m
	}
n:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = w
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, c+32, ai, aj)
	a = m.M
	b = m.StepsLeft
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al + ac
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 18
	j = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	V = base.F64_abs(U)
	y = 0
	z = c + 28
	A = c + 24
	m.StepsLeft = b - 1
	ad = Fn10887(m, V, y, y, c+16, z, A)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	k = 0
	m.StepsLeft = b - 1
	Fn10875(m, V, k, k, c+8, z, A)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(j+ae))) = uint8(k)
	goto d
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if C != 25542640 {
		goto o
	}
p:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(ah)
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto p
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if e <= ap {
		goto q
	}
	if e <= 0 {
		goto a
	}
	D = e << 3
	if D == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	E = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto a
	}
	F = E
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if aq == 0 {
		n = e
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if G == 25542640 {
		n = e
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	n = ar
e:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = F
	H = n
t:
	if H <= 0 {
		goto a
	}
	I = l1 + 8
	J = 0
	o = J
	g = J
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(at+p)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+32))
	switch au - 1 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto i
a:
	goto x
q:
	H = e
	goto t
r:
	F = 25542640
	goto s
b:
	N = g + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if N < aA {
		o = o + 8
		g = N
		p = p + 4
		goto u
	}
	goto a
w:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(az+o))) = aJ
	goto b
v:
	v = *(*float64)(unsafe.Add(a, uint32(q)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if av == 1 {
		goto y
	}
z:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(I))) = i
	*(*uint16)(unsafe.Add(a, uint32(I)+8)) = uint16(h)
	if base.I64_reinterpret_f64(v) < i {
		goto A
	}
	r = h
	f = v
B:
	if base.F64_ne(f, f) != 0 {
		goto C
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto D
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = g
	goto b
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if K != 25542640 {
		goto G
	}
H:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(aw)
	goto z
G:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto H
A:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(L)
	r = L
	f = base.F64_neg(v)
	goto B
C:
	ax = r | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = g
	goto b
D:
	ay = r | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = g
	goto b
E:
	m.StepsLeft = b - 1
	Fn9530(m, l1, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	goto F
j:
	P = 0
	Q = O
	R = P
	s = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aB+s)))
	if t != 0 {
		goto J
	}
	u = Q
K:
	S = R + 1
	if S < u {
		Q = u
		R = S
		s = s + 4
		goto I
	}
	goto k
J:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
	goto K
}
func Fn9886(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, f, t, u, T, c, g, h, v, i, w, x, U, j, y int32
	var V, k, z, W, A, X, Y, B, Z, C, aa, D, E, F, l, G int32
	var H, ab, d, ac, n, I, ad, J, ae, o, K, af, L, N, O, p int32
	var P, Q, ag, q, ah, ai, aj, r, R, ak, S int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25891228
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e < s {
		f = e
		t = s
		u = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			c = *(*int32)(unsafe.Add(a, uint32(T+f)))
			if c != 0 {
				g = 0
				h = *(*int32)(unsafe.Add(a, uint32(c)+228))
				if base.B2i32(h == g)|base.B2i32(h == 25542640) == g {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+180))
				if 0 < v {
					i = 0
					w = v
					x = g
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						U = *(*int32)(unsafe.Add(a, uint32(c)+184))
						j = *(*int32)(unsafe.Add(a, uint32(U+i)))
						y = 0
						if base.B2i32(j == y)|base.B2i32(j == 25542640) == y {
							m.StepsLeft = b - 1
							Fn1062(m, j)
							a = m.M
							b = m.StepsLeft
							V = *(*int32)(unsafe.Add(a, uint32(c)+180))
							k = V
						} else {
							k = w
						}
						z = x + 1
						if z < k {
							i = i + 4
							w = k
							x = z
							continue
						}
						break
						break
					}
				} else {
				}
				W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
				if W == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(c)+184))
					if A == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, A)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25837860
				X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
				if X&4 == 0 {
				} else {
					Y = *(*int32)(unsafe.Add(a, uint32(c)+128))
					B = Y - 4
					Z = *(*int32)(unsafe.Add(a, uint32(B)))
					C = Z - 1
					*(*int32)(unsafe.Add(a, uint32(B))) = C
					if C != 0 {
					} else {
						aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
						D = aa - 4
						if D == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, D)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				m.StepsLeft = b - 1
				Fn9882(m, c+56)
				a = m.M
				b = m.StepsLeft
				E = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if 0 < E {
					F = 0
					l = F
					G = E
					H = F
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
						d = *(*int32)(unsafe.Add(a, uint32(ab+l)))
						if d != 0 {
							m.StepsLeft = b - 1
							Fn9883(m, d+8)
							a = m.M
							b = m.StepsLeft
							if d != 25542640 {
								m.StepsLeft = b - 1
								Fn1062(m, d)
								a = m.M
								b = m.StepsLeft
							} else {
							}
							ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
							n = ac
						} else {
							n = G
						}
						I = H + 1
						if I < n {
							l = l + 4
							G = n
							H = I
							continue
						}
						break
						break
					}
				} else {
				}
				ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
				if ad == 0 {
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if J == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, J)
						a = m.M
						b = m.StepsLeft
					}
				}
				if c != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				o = ae
			} else {
				o = t
			}
			K = u + 1
			if K < o {
				f = f + 4
				t = o
				u = K
				continue
			}
			break
			break
		}
	} else {
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if af == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if L == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, L)
			a = m.M
			b = m.StepsLeft
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < N {
		O = 0
		p = O
		P = O
		Q = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			q = *(*int32)(unsafe.Add(a, uint32(ag+p)))
			if q != 0 {
				ah = *(*int32)(unsafe.Add(a, uint32(q)))
				ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
				m.StepsLeft = b - 1
				m.T0[ai].(func(*base.Module, int32))(m, q)
				a = m.M
				b = m.StepsLeft
				aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				r = aj
			} else {
				r = Q
			}
			R = P + 1
			if R < r {
				p = p + 4
				P = R
				Q = r
				continue
			}
			break
			break
		}
	} else {
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if S == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, S)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10010(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, d, l, n, e, o, p, f, q, r, s, t, g, u int32
	var h, v, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894064
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = t - 4
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		h = u - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			i = v - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10011(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, d, l, n, e, o, p, f, q, r, s, t, g, u int32
	var h, v, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894064
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = t - 4
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		h = u - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			i = v - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10133(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, l, h, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, i, e, f, j, g, k, E, F, G, H, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	n = *(*int32)(unsafe.Add(a, uint32(l-h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p-h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if o != r {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if s != t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if u != v {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if w != x {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if y != z {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if A != B {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if C != D {
		b = c
		goto a
	}
	i = 98
	e = l1 + i
	f = l0 + i
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		goto d
	}
	k = 2
	if j == g {
		e = e + k
		f = f + k
		goto c
	}
d:
	if j != g {
		b = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if E != F {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	b = base.B2i32(G == H)
a:
	m.StepsLeft = d
	return b
b:
	m.StepsLeft = d
	return 1
}
func Fn10182(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, l, x, n, y, o, z, c, f, p, g, q, A, d, h int32
	var r, i, s, B, e, j, t, k, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25896136
	m.StepsLeft = b - 1
	Fn10180(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		l = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(l)))
		n = x - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			o = y - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if z != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			p = 0
			if base.B2i32(f == p)|base.B2i32(f == 25542640) == p {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			q = 0
			if base.B2i32(g == q)|base.B2i32(g == 25542640) == q {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if A != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			r = 0
			if base.B2i32(h == r)|base.B2i32(h == 25542640) == r {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			s = 0
			if base.B2i32(i == s)|base.B2i32(i == 25542640) == s {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if d == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			t = 0
			if base.B2i32(j == t)|base.B2i32(j == 25542640) == t {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			u = 0
			if base.B2i32(k == u)|base.B2i32(k == 25542640) == u {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10217(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, d, n, o, p, h, e, q, r, g, s, t, i, u, v int32
	var j, w, k, x, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+80))
		d = *(*int32)(unsafe.Add(a, uint32(b)+84))
		if f != d {
			if d != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				o = *(*int32)(unsafe.Add(a, uint32(n)+4))
				m.StepsLeft = c - 1
				m.T0[o].(func(*base.Module, int32))(m, d)
				a = m.M
				c = m.StepsLeft
				p = *(*int32)(unsafe.Add(a, uint32(b)+80))
				h = p
			} else {
				h = f
			}
			*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
			e = h
		} else {
			e = f
		}
		if e != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			r = *(*int32)(unsafe.Add(a, uint32(q)+4))
			m.StepsLeft = c - 1
			m.T0[r].(func(*base.Module, int32))(m, e)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if g != 0 {
			s = *(*int32)(unsafe.Add(a, uint32(g)))
			t = *(*int32)(unsafe.Add(a, uint32(s)+4))
			m.StepsLeft = c - 1
			m.T0[t].(func(*base.Module, int32))(m, g)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
		i = 0
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
		u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		if u&4 == i {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+32))
			j = v - 4
			w = *(*int32)(unsafe.Add(a, uint32(j)))
			k = w - 1
			*(*int32)(unsafe.Add(a, uint32(j))) = k
			if k != 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b)+32))
				l = x - 4
				if l == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, l)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		if b == 25542640 {
		} else {
			m.StepsLeft = c - 1
			Fn1062(m, b)
			a = m.M
			c = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return
}
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, h, l, n, c, i, e, o, p, q, j int32
	var f, r, d, s float64
	var t int64
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == 0 {
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	l = Fn10225(m, g, l1, l2, h, l4, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if n == h {
		goto c
	}
	c = l8
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = float64(0)
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i != 6 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn899(m, e, 25838104, 25879644, 0)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		c = e + 8
		goto d
	}
	d = f
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+44))
	m.StepsLeft = a - 1
	s = m.T0[q].(func(*base.Module, int32, float64, float64) float64)(m, l0, d, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9332(m, l8)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l8)+8)) = s
	j = 1
	*(*int32)(unsafe.Add(b, uint32(l8)+24)) = j
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	k = Fn10237(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 1
f:
	r = *(*float64)(unsafe.Add(b, uint32(c)+8))
	d = r
	goto a
g:
	t = *(*int64)(unsafe.Add(b, uint32(c)+8))
	d = base.F64_convert_i64_s(t)
	goto a
e:
	switch i - 1 {
	case 0:
		goto f
	case 1, 4:
		goto g
	default:
		d = f
		goto a
	}
}
func Fn10294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, f, k, l, n, o, p, q, r, d, s, t, g int32
	var h, u, v, w int32
	_ = w
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto a
	}
	d = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	t = Fn9976(m, s, l2)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if g != 0 {
		d = g
		goto d
	}
a:
	h = 25893106
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	u = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = 25893088
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 264
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	goto b
e:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	w = Fn8750(m, l0, d+4, 0)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn10308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, p, q, b, d, r, k, s, e, t, g, l, n, u, h int32
	var o, v, w, x, y, z, A, B, C, D, E int32
	var i, F int64
	var G float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f&64 != 0 {
		goto c
	}
	if f&128 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p|l2&16 != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if q&1 == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn9332(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 1
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn9332(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 9221120237041090560
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 1
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn9332(m, l1)
	a = m.M
	c = m.StepsLeft
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	if f&j == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 9218868437227405312
		m.StepsLeft = c
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -4503599627370496
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c - 1
	b = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn9337(m, l1, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
e:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25882208
	if b != l0 {
		goto g
	}
h:
	goto f
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if r == 1 {
		goto i
	}
j:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 1 {
		goto k
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = G
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k != 25542640 {
		goto l
	}
m:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(s)
	goto j
l:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto n
	}
	h = e
	o = d
o:
	if h == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryCopy(m, o, v, h)
	goto b
n:
	l = 1
	m.StepsLeft = c - 1
	n = Fn1063(m, l, g)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = u
	o = n
	goto o
}
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, F, o, p, G, q, c, r, H, x, g, y, d, z int32
	var I, A, J, K, s, h, i, L, t, u, N, v, e, w, O, B int32
	var j, C, k, D, E int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if o < 0 {
		goto f
	}
	p = o >> 5
g:
	if uint32(p) <= uint32(n) {
		g = 65535
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o&2 != 0 {
		goto h
	}
	q = G
i:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(q+n<<1))))
	if c&64512 != 55296 {
		g = c
		goto a
	}
	r = n + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H <= r {
		g = c
		goto a
	}
	if r == p {
		d = c
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(q+r<<1))))
	if x&64512 != 56320 {
		d = c
		goto b
	}
	d = c<<10 + x - 56613888
b:
	z = base.B2i32(l == d)
	if l == d {
		s = z
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if I&1 == 0 {
		s = z
		goto e
	}
	A = 1
	m.StepsLeft = b - 1
	J = Fn8555(m, d, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn8555(m, l, A)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(J == K)
e:
	if s != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return 0
a:
	if g&63488 == 55296 {
		goto l
	}
	y = g
m:
	d = y
	goto b
f:
	p = F
	goto g
h:
	q = f + 6
	goto i
l:
	y = -1
	goto m
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if t < 0 {
		goto n
	}
	u = t >> 5
o:
	if uint32(u) <= uint32(h) {
		j = 65535
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t&2 != 0 {
		goto p
	}
	v = N
q:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(v+h<<1))))
	if e&64512 != 55296 {
		j = e
		goto c
	}
	w = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O <= w {
		j = e
		goto c
	}
	if w == u {
		k = e
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<1))))
	if B&64512 != 56320 {
		k = e
		goto d
	}
	k = e<<10 + B - 56613888
d:
	if uint32(k) < 65536 {
		goto r
	}
	D = 2
s:
	E = D + h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = E
	goto k
c:
	if j&63488 == 55296 {
		goto t
	}
	C = j
u:
	k = C
	goto d
n:
	u = L
	goto o
p:
	v = i + 6
	goto q
t:
	C = -1
	goto u
r:
	D = 1
	goto s
}
func Fn10413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, d, t, e, u, G, i, f, v, H, j, k, I, l, w int32
	var J, x, K, y, z, n, o, p, A, B, C, q, D, r, E, s int32
	var F, c int32
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= 0) != 0 {
		c = 1
		goto a
	}
	g = l2 << 6
	h = l0
	d = l1
	t = l2 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = h + g
	u = int32(*(*uint16)(unsafe.Add(b, uint32(e-60))))
	if u&1 != 0 {
		goto d
	}
	i = 0
	f = d + g
	v = int32(*(*uint16)(unsafe.Add(b, uint32(f-60))))
	if v&1 != 0 {
		c = i
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(e-56)))
	j = base.I32_extend16_s(u)
	if j < 0 {
		goto e
	}
	k = j >> 5
f:
	I = *(*int32)(unsafe.Add(b, uint32(f-56)))
	l = base.I32_extend16_s(v)
	if l < 0 {
		goto g
	}
	w = l >> 5
h:
	if k != w {
		c = i
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if j&2 != 0 {
		goto i
	}
	x = J
j:
	K = *(*int32)(unsafe.Add(b, uint32(f-48)))
	if l&2 != 0 {
		goto k
	}
	y = K
l:
	z = k << 1
	n = 0
	if z == n {
		r = n
		goto b
	}
	o = x
	p = y
	A = z
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B == C {
		goto n
	}
	r = B - C
b:
	if r != 0 {
		c = i
		goto a
	}
o:
	E = -64
	s = 1
	F = t - s
	if uint32(s) < uint32(F) {
		h = h + E
		d = d + E
		t = F
		goto c
	}
	c = s
a:
	m.StepsLeft = a
	return c
d:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d+g-60))))
	if G&1 != 0 {
		goto o
	}
	m.StepsLeft = a
	return 0
e:
	k = H
	goto f
g:
	w = I
	goto h
i:
	x = e - 58
	goto j
k:
	y = f - 58
	goto l
n:
	q = 1
	D = A - q
	if D != 0 {
		o = o + q
		p = p + q
		A = D
		goto m
	}
	r = n
	goto b
}
func Fn10439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, d, p, q, e, r, s, f, t, u, g, h, v, w int32
	var i, x, j, y, k int32
	var l int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903012
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		m.StepsLeft = b - 1
		m.T0[o].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+4))
		m.StepsLeft = b - 1
		m.T0[u].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = l0 + 120
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = l
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == h {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(i)))
		j = x - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			k = y - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10441(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, d, p, q, e, r, s, f, t, u, g, h, v, w int32
	var i, x, j, y, k int32
	var l int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903012
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		m.StepsLeft = b - 1
		m.T0[o].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+4))
		m.StepsLeft = b - 1
		m.T0[u].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = l0 + 120
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = l
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == h {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(i)))
		j = x - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			k = y - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, bO, h, d, W, g, q, i, bP, e, j, bQ, r, bR, X, Y int32
	var s, bS, t, k, bT, Z, aa, bU, ab, bV, u, l, ac, bW, ad, bX int32
	var bY, f, bZ, v, n, ae, b0, b1, b2, af, b3, ag, b4, b, o, b5 int32
	var ah, ai, aj, w, ak, al, am, an, x, ao, ap, aq, ar, y, as, at int32
	var au, av, z, aw, ax, ay, az, A, aA, aB, aC, aD, B, aE, aF, aG int32
	var aH, C, aI, aJ, aK, aL, D, aM, aN, aO, aP, E, aQ, aR, aS, aT int32
	var F, aU, aV, aW, aX, G, aY, aZ, a0, a1, H, a2, a3, a4, a5, I int32
	var a6, a7, a8, a9, J, ba, bb, bc, bd, K, be, bf, bg, bh, L, bi int32
	var bj, bk, bl, N, bm, bn, bo, bp, O, bq, br, bs, bt, P, bu, bv int32
	var bw, bx, Q, by, bz, bA, bB, R, bC, bD, bE, bF, S, bG, T, b6 int32
	var bH, bI, bJ, U, bK, bL, bM, b7, b8, b9, V, ca, cb, cc, bN int32
	_, _ = bU, bZ
	p = 0
	bO = m.G0
	h = bO - 16
	m.G0 = h
	if l3 <= p {
		goto b
	}
	d = l2
	W = -1
	g = p
	q = p
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = 0
	bP = m.G0
	e = bP - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j&17 != 0 {
		r = i
		goto c
	}
	if j&2 != 0 {
		r = l0 + 6
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = bQ
c:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < 0 {
		goto g
	}
	X = j >> 5
h:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = base.I32_extend16_s(Y)
	if Y&17 != 0 {
		t = i
		goto d
	}
	if s&2 != 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = bS
d:
	k = 0
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s < k {
		goto j
	}
	Z = s >> 5
k:
	aa = 0
	m.StepsLeft = c - 1
	bU = Fn8901(m, r+l1<<1, X-l1, t, Z, aa, e+12, e+8)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < aa {
		goto l
	}
	l = u >> 5
m:
	if ab != l {
		goto n
	}
o:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bY
a:
	m.G0 = e + 16
	bZ = base.B2i32(g < f)
	if g < f {
		goto p
	}
	v = g
q:
	if g < f {
		goto r
	}
	n = W
s:
	ae = q + 1
	if l3 != ae {
		d = d - -64
		W = n
		g = v
		q = ae
		goto f
	}
	if n < 0 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+140)))
	if b0&8 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = n * 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+124)))
	if af == 127 {
		goto v
	}
	V = af
w:
	*(*uint8)(unsafe.Add(a, uint32(l4)+102)) = uint8(V)
	ca = V + 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+124)) = uint8(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+140)))
	cc = cb & 244
	*(*uint8)(unsafe.Add(a, uint32(l4)+140)) = uint8(cc)
	bN = l1 + v
x:
	m.G0 = h + 16
	m.StepsLeft = c
	return bN
b:
	bN = 0 - l1
	goto x
g:
	X = bR
	goto h
i:
	t = d + 6
	goto d
j:
	Z = bT
	goto k
l:
	l = bV
	goto m
n:
	if l == 0 {
		f = k
		goto a
	}
	ac = l - 1
	if ab != ac {
		f = k
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 != 0 {
		goto y
	}
	ad = bW
z:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1+ad))))
	if bX != 46 {
		f = k
		goto a
	}
	goto o
y:
	ad = d + 6
	goto z
p:
	v = f
	goto q
r:
	n = q
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	m.StepsLeft = c - 1
	m.T0[b2].(func(*base.Module, int32, int32))(m, l4, h+12)
	a = m.M
	c = m.StepsLeft
	goto u
v:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+124)) = uint8(b3)
	ag = 24
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+124)))
	b = base.I32_extend8_s(b4)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+100)))
	b5 = base.B2i32(base.I32_extend8_s(o) <= b)
	ah = 127
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+101)))
	aj = base.I32_extend8_s(ai)
	if base.I32_extend8_s(o) <= b {
		goto B
	}
	w = o
C:
	ak = base.B2i32(b < aj) & base.B2i32(aj < base.I32_extend8_s(w))
	if ak != 0 {
		goto D
	}
	al = 0 - (b5 | base.B2i32(o == ah))
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+102)))
	an = base.I32_extend8_s(am)
	if ak != 0 {
		goto F
	}
	x = w
G:
	ao = base.B2i32(b < an) & base.B2i32(an < base.I32_extend8_s(x))
	if ao != 0 {
		goto H
	}
	ap = al
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+103)))
	ar = base.I32_extend8_s(aq)
	if ao != 0 {
		goto J
	}
	y = x
K:
	as = base.B2i32(b < ar) & base.B2i32(ar < base.I32_extend8_s(y))
	if as != 0 {
		goto L
	}
	at = ap
M:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+104)))
	av = base.I32_extend8_s(au)
	if as != 0 {
		goto N
	}
	z = y
O:
	aw = base.B2i32(b < av) & base.B2i32(av < base.I32_extend8_s(z))
	if aw != 0 {
		goto P
	}
	ax = at
Q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+105)))
	az = base.I32_extend8_s(ay)
	if aw != 0 {
		goto R
	}
	A = z
S:
	aA = base.B2i32(b < az) & base.B2i32(az < base.I32_extend8_s(A))
	if aA != 0 {
		goto T
	}
	aB = ax
U:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+106)))
	aD = base.I32_extend8_s(aC)
	if aA != 0 {
		goto V
	}
	B = A
W:
	aE = base.B2i32(b < aD) & base.B2i32(aD < base.I32_extend8_s(B))
	if aE != 0 {
		goto X
	}
	aF = aB
Y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+107)))
	aH = base.I32_extend8_s(aG)
	if aE != 0 {
		goto Z
	}
	C = B
aa:
	aI = base.B2i32(b < aH) & base.B2i32(aH < base.I32_extend8_s(C))
	if aI != 0 {
		goto ab
	}
	aJ = aF
ac:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+108)))
	aL = base.I32_extend8_s(aK)
	if aI != 0 {
		goto ad
	}
	D = C
ae:
	aM = base.B2i32(b < aL) & base.B2i32(aL < base.I32_extend8_s(D))
	if aM != 0 {
		goto af
	}
	aN = aJ
ag:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+109)))
	aP = base.I32_extend8_s(aO)
	if aM != 0 {
		goto ah
	}
	E = D
ai:
	aQ = base.B2i32(b < aP) & base.B2i32(aP < base.I32_extend8_s(E))
	if aQ != 0 {
		goto aj
	}
	aR = aN
ak:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+110)))
	aT = base.I32_extend8_s(aS)
	if aQ != 0 {
		goto al
	}
	F = E
am:
	aU = base.B2i32(b < aT) & base.B2i32(aT < base.I32_extend8_s(F))
	if aU != 0 {
		goto an
	}
	aV = aR
ao:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+111)))
	aX = base.I32_extend8_s(aW)
	if aU != 0 {
		goto ap
	}
	G = F
aq:
	aY = base.B2i32(b < aX) & base.B2i32(aX < base.I32_extend8_s(G))
	if aY != 0 {
		goto ar
	}
	aZ = aV
as:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+112)))
	a1 = base.I32_extend8_s(a0)
	if aY != 0 {
		goto at
	}
	H = G
au:
	a2 = base.B2i32(b < a1) & base.B2i32(a1 < base.I32_extend8_s(H))
	if a2 != 0 {
		goto av
	}
	a3 = aZ
aw:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+113)))
	a5 = base.I32_extend8_s(a4)
	if a2 != 0 {
		goto ax
	}
	I = H
ay:
	a6 = base.B2i32(b < a5) & base.B2i32(a5 < base.I32_extend8_s(I))
	if a6 != 0 {
		goto az
	}
	a7 = a3
aA:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+114)))
	a9 = base.I32_extend8_s(a8)
	if a6 != 0 {
		goto aB
	}
	J = I
aC:
	ba = base.B2i32(b < a9) & base.B2i32(a9 < base.I32_extend8_s(J))
	if ba != 0 {
		goto aD
	}
	bb = a7
aE:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+115)))
	bd = base.I32_extend8_s(bc)
	if ba != 0 {
		goto aF
	}
	K = J
aG:
	be = base.B2i32(b < bd) & base.B2i32(bd < base.I32_extend8_s(K))
	if be != 0 {
		goto aH
	}
	bf = bb
aI:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+116)))
	bh = base.I32_extend8_s(bg)
	if be != 0 {
		goto aJ
	}
	L = K
aK:
	bi = base.B2i32(b < bh) & base.B2i32(bh < base.I32_extend8_s(L))
	if bi != 0 {
		goto aL
	}
	bj = bf
aM:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+117)))
	bl = base.I32_extend8_s(bk)
	if bi != 0 {
		goto aN
	}
	N = L
aO:
	bm = base.B2i32(b < bl) & base.B2i32(bl < base.I32_extend8_s(N))
	if bm != 0 {
		goto aP
	}
	bn = bj
aQ:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+118)))
	bp = base.I32_extend8_s(bo)
	if bm != 0 {
		goto aR
	}
	O = N
aS:
	bq = base.B2i32(b < bp) & base.B2i32(bp < base.I32_extend8_s(O))
	if bq != 0 {
		goto aT
	}
	br = bn
aU:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+119)))
	bt = base.I32_extend8_s(bs)
	if bq != 0 {
		goto aV
	}
	P = O
aW:
	bu = base.B2i32(b < bt) & base.B2i32(bt < base.I32_extend8_s(P))
	if bu != 0 {
		goto aX
	}
	bv = br
aY:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+120)))
	bx = base.I32_extend8_s(bw)
	if bu != 0 {
		goto aZ
	}
	Q = P
a0:
	by = base.B2i32(b < bx) & base.B2i32(bx < base.I32_extend8_s(Q))
	if by != 0 {
		goto a1
	}
	bz = bv
a2:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+121)))
	bB = base.I32_extend8_s(bA)
	if by != 0 {
		goto a3
	}
	R = Q
a4:
	bC = base.B2i32(b < bB) & base.B2i32(bB < base.I32_extend8_s(R))
	if bC != 0 {
		goto a5
	}
	bD = bz
a6:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+122)))
	bF = base.I32_extend8_s(bE)
	if bC != 0 {
		goto a7
	}
	S = R
a8:
	bG = base.B2i32(b < bF) & base.B2i32(bF < base.I32_extend8_s(S))
	if bG != 0 {
		goto a9
	}
	T = bD
ba:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+123)))
	bH = base.I32_extend8_s(b6)
	if bG != 0 {
		goto bb
	}
	bI = S
bc:
	if bH < base.I32_extend8_s(bI) {
		goto bd
	}
	bJ = T
be:
	if b < bH {
		goto bf
	}
	U = T
bg:
	if 0 <= U {
		goto bh
	}
e:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+124)))
	b8 = b7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+124)) = uint8(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+124)))
	V = b9
	goto w
B:
	w = ah
	goto C
D:
	al = 1
	goto E
F:
	x = ai
	goto G
H:
	ap = 2
	goto I
J:
	y = am
	goto K
L:
	at = 3
	goto M
N:
	z = aq
	goto O
P:
	ax = 4
	goto Q
R:
	A = au
	goto S
T:
	aB = 5
	goto U
V:
	B = ay
	goto W
X:
	aF = 6
	goto Y
Z:
	C = aC
	goto aa
ab:
	aJ = 7
	goto ac
ad:
	D = aG
	goto ae
af:
	aN = 8
	goto ag
ah:
	E = aK
	goto ai
aj:
	aR = 9
	goto ak
al:
	F = aO
	goto am
an:
	aV = 10
	goto ao
ap:
	G = aS
	goto aq
ar:
	aZ = 11
	goto as
at:
	H = aW
	goto au
av:
	a3 = 12
	goto aw
ax:
	I = a0
	goto ay
az:
	a7 = 13
	goto aA
aB:
	J = a4
	goto aC
aD:
	bb = 14
	goto aE
aF:
	K = a8
	goto aG
aH:
	bf = 15
	goto aI
aJ:
	L = bc
	goto aK
aL:
	bj = 16
	goto aM
aN:
	N = bg
	goto aO
aP:
	bn = 17
	goto aQ
aR:
	O = bk
	goto aS
aT:
	br = 18
	goto aU
aV:
	P = bo
	goto aW
aX:
	bv = 19
	goto aY
aZ:
	Q = bs
	goto a0
a1:
	bz = 20
	goto a2
a3:
	R = bw
	goto a4
a5:
	bD = 21
	goto a6
a7:
	S = bA
	goto a8
a9:
	T = 22
	goto ba
bb:
	bI = bE
	goto bc
bd:
	bJ = 23
	goto be
bf:
	U = bJ
	goto bg
bh:
	bK = 1
	bL = b + bK
	*(*uint8)(unsafe.Add(a, uint32(l4)+124)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(U+(l4+100)))) = uint8(bL)
	bM = ag - bK
	if bM != 0 {
		ag = bM
		goto A
	}
	goto e
	goto e
}
func Fn10527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, f, u, g, v, h, w, x, d, c, y int32
	var i, j, k, l, n, o, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if r != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&4 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = t - 4
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = v - 4
	if h == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
a:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
e:
	m.StepsLeft = b
	return l1
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+124)))
	if d < 0 {
		goto f
	}
	c = d >> 5
g:
	if c == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if d&2 != 0 {
		goto h
	}
	i = y
i:
	j = c >> 31 & c
	k = c - j
	if c < k {
		goto j
	}
	l = k
k:
	n = 0
	if n <= c {
		goto l
	}
	o = n
m:
	m.StepsLeft = b - 1
	z = Fn8749(m, l1, i, j, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return z
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if q == 0 {
		goto c
	}
	goto b
f:
	c = x
	goto g
h:
	i = l0 + 126
	goto i
j:
	l = c
	goto k
l:
	o = l
	goto m
}
func Fn10565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, l, aa, t, u, ab, v, e, w, ac, A, n, B, b, C, ad int32
	var ae, D, af, ag, ah, h, i, E, F, c, o, G, H, I, ai, J int32
	var aj, ak, x, K, L, N, al, O, am, an, p, f, ao, P, ap, aq int32
	var ar, j, k, Q, R, d, q, S, T, U, as, V, at, au, y, W int32
	var X, Y, av, Z, aw, ax, r, g, z int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if t < 0 {
		goto n
	}
	u = t >> 5
o:
	if uint32(u) <= uint32(s) {
		n = 65535
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if t&2 != 0 {
		goto p
	}
	v = ab
q:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(v+s<<1))))
	if e&64512 != 55296 {
		n = e
		goto g
	}
	w = s + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac <= w {
		n = e
		goto g
	}
	if w == u {
		b = e
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<1))))
	if A&64512 != 56320 {
		b = e
		goto h
	}
	b = e<<10 + A - 56613888
h:
	C = base.B2i32(l1 == b)
	if l1 == b {
		z = C
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ad&1 == 0 {
		z = C
		goto i
	}
	if uint32(b) <= 55295 {
		goto r
	}
	if uint32(b) <= 65535 {
		goto s
	}
	if 1114111 < uint32(b) {
		h = 3596
		goto c
	}
	if 919551 < uint32(b) {
		h = 13540
		goto c
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[77]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ag<<1)+uint32(_consts[78]))))
	h = b&31 + ah<<2
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[78]))))
	if i&8 == 0 {
		goto t
	}
	E = int32(uint32(i)>>3) & 8190
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))))
	if 0 <= F {
		goto j
	}
	if b == 73 {
		goto u
	}
	if b != 304 {
		goto j
	}
	f = 105
a:
	if uint32(l1) <= 55295 {
		goto v
	}
	if uint32(l1) <= 65535 {
		goto w
	}
	if 1114111 < uint32(l1) {
		j = 3596
		goto d
	}
	if 919551 < uint32(l1) {
		j = 13540
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[77]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aq<<1)+uint32(_consts[78]))))
	j = l1&31 + ar<<2
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[78]))))
	if k&8 == 0 {
		goto x
	}
	Q = int32(uint32(k)>>3) & 8190
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q)+uint32(_consts[79]))))
	if 0 <= R {
		goto k
	}
	if l1 == 73 {
		goto y
	}
	if l1 != 304 {
		goto k
	}
	g = 105
b:
	z = base.B2i32(f == g)
i:
	return z
g:
	if n&63488 == 55296 {
		goto z
	}
	B = n
A:
	b = B
	goto h
n:
	u = aa
	goto o
p:
	v = l + 6
	goto q
z:
	B = -1
	goto A
e:
	f = p
	goto a
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[78]))))
	h = b&31 + ae<<2
	goto c
s:
	if uint32(b) < 56320 {
		goto B
	}
	D = 0
C:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+D)+uint32(_consts[78]))))
	h = b&31 + af<<2
	goto c
B:
	D = 640
	goto C
t:
	if i&2 == 0 {
		p = b
		goto e
	}
	f = b + base.I32_extend16_s(i)>>7
	goto a
j:
	c = F & 65535
	if c&512 != 0 {
		p = b
		goto e
	}
	o = E + 25593970
	if c&16 != 0 {
		goto D
	}
	G = 0
E:
	if G == 0 {
		goto F
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[80]))))
	I = 0
	if c&256 == I {
		goto G
	}
	J = o + H<<2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	x = aj<<16 | ak
H:
	if c&1024 != 0 {
		goto I
	}
	K = x
J:
	f = b + K
	goto a
u:
	f = 305
	goto a
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(L)%32))^int64(int32(-1)))&c)+uint32(_consts[80]))))
	if c&256 == 0 {
		goto K
	}
	O = o + N<<2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	p = am<<16 | an
	goto e
L:
	if c&1 == 0 {
		p = b
		goto e
	}
	L = 0
	goto l
D:
	G = i & 2
	goto E
F:
	if c&2 == 0 {
		goto L
	}
	L = 1
	goto l
G:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(o+H<<1))))
	x = ai
	goto H
I:
	K = I - x
	goto J
K:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(o+N<<1))))
	f = al
	goto a
f:
	g = r
	goto b
v:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[78]))))
	j = l1&31 + ao<<2
	goto d
w:
	if uint32(l1) < 56320 {
		goto M
	}
	P = 0
N:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+P)+uint32(_consts[78]))))
	j = l1&31 + ap<<2
	goto d
M:
	P = 640
	goto N
x:
	if k&2 == 0 {
		r = l1
		goto f
	}
	g = l1 + base.I32_extend16_s(k)>>7
	goto b
k:
	d = R & 65535
	if d&512 != 0 {
		r = l1
		goto f
	}
	q = Q + 25593970
	if d&16 != 0 {
		goto O
	}
	S = 0
P:
	if S == 0 {
		goto Q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[80]))))
	U = 0
	if d&256 == U {
		goto R
	}
	V = q + T<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	y = at<<16 | au
S:
	if d&1024 != 0 {
		goto T
	}
	W = y
U:
	g = l1 + W
	goto b
y:
	g = 305
	goto b
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(X)%32))^int64(int32(-1)))&d)+uint32(_consts[80]))))
	if d&256 == 0 {
		goto V
	}
	Z = q + Y<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	r = aw<<16 | ax
	goto f
W:
	if d&1 == 0 {
		r = l1
		goto f
	}
	X = 0
	goto m
O:
	S = k & 2
	goto P
Q:
	if d&2 == 0 {
		goto W
	}
	X = 1
	goto m
R:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q+T<<1))))
	y = as
	goto S
T:
	W = U - y
	goto U
V:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+Y<<1))))
	g = av
	goto b
}
func Fn10602(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, h, d, i, e, f, l, n int32
	var j, o int64
	m.StepsLeft = c - 1
	b = Fn1061(m, 124)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 25906384
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+116))
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = h << 2
	if d == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn1061(m, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	m.StepsLeft = c
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	m.StepsLeft = c
	return b
c:
	i = 25542640
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	f = i
	goto e
f:
	base.MemoryCopy(m, f, g, d)
	goto g
}
func Fn10627(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, k, l, B, e, C, D, n, o, p, q, i, c, E int32
	var g, F, r, G, H, s, I, t, J, u, f, K, L, N, O, P int32
	var j, Q, R, v, S, w, T, x, U, y int32
	var h int64
	_, _ = F, K
	z = m.G0
	d = z - 80
	m.G0 = d
	if l0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25906960
		A = 232
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(A)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8
		*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
		k = d + 12
		m.StepsLeft = b - 1
		l = Fn10583(m, k, d+76)
		a = m.M
		b = m.StepsLeft
		if l != 0 {
			j = l
		} else {
			B = m.G0
			e = B - 80
			m.G0 = e
			m.StepsLeft = b - 1
			C = Fn10585(m, k, e+76, e+72, e+68, e - -64)
			a = m.M
			b = m.StepsLeft
			if C == 0 {
				f = 0
			} else {
				D = 2
				*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(D)
				*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
				n = *(*int32)(unsafe.Add(a, uint32(e)+72))
				o = *(*int32)(unsafe.Add(a, uint32(e)+68))
				p = *(*int32)(unsafe.Add(a, uint32(e)+64))
				q = *(*int32)(unsafe.Add(a, uint32(e)+76))
				m.StepsLeft = b - 1
				i = Fn10586(m, n, o, p, int32(uint32(q)>>31), e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				c = Fn1061(m, 136)
				a = m.M
				b = m.StepsLeft
				if c != 0 {
					E = 2
					*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(E)
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
					*(*int32)(unsafe.Add(a, uint32(c))) = 25906288
					g = 0
					m.StepsLeft = b - 1
					F = Fn8750(m, c+4, i, g)
					a = m.M
					b = m.StepsLeft
					h = 0
					*(*int64)(unsafe.Add(a, uint32(c)+88)) = h
					*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(g)
					*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(c))) = 25903012
					*(*int64)(unsafe.Add(a, uint32(c)+72)) = h
					*(*int64)(unsafe.Add(a, uint32(c)+79)) = h
					*(*int64)(unsafe.Add(a, uint32(c)+120)) = h
					*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(g)
					*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3600000
					*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967297
					*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g)
					*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
					r = 60
					*(*int32)(unsafe.Add(a, uint32(c)+96)) = q * ((n*r+o)*r + p) * 1000
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
				G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
				if G&4 == 0 {
					f = c
				} else {
					H = *(*int32)(unsafe.Add(a, uint32(i)+16))
					s = H - 4
					I = *(*int32)(unsafe.Add(a, uint32(s)))
					t = I - 1
					*(*int32)(unsafe.Add(a, uint32(s))) = t
					if t != 0 {
						f = c
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(i)+16))
						u = J - 4
						if u == 25542640 {
							f = c
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, u)
							a = m.M
							b = m.StepsLeft
							f = c
						}
					}
				}
			}
			m.G0 = e + 80
			if f != 0 {
				j = f
			} else {
				m.StepsLeft = b - 1
				K = Fn10578(m)
				a = m.M
				b = m.StepsLeft
				L = 25957880
				N = *(*int32)(unsafe.Add(a, _consts[81]))
				O = *(*int32)(unsafe.Add(a, uint32(N)+48))
				m.StepsLeft = b - 1
				P = m.T0[O].(func(*base.Module, int32) int32)(m, L)
				a = m.M
				b = m.StepsLeft
				j = P
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25837860
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		if Q&4 == 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(d)+28))
			v = R - 4
			S = *(*int32)(unsafe.Add(a, uint32(v)))
			w = S - 1
			*(*int32)(unsafe.Add(a, uint32(v))) = w
			if w != 0 {
			} else {
				T = *(*int32)(unsafe.Add(a, uint32(d)+28))
				x = T - 4
				if x == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, x)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25906960
		y = j
	} else {
		m.StepsLeft = b - 1
		U = Fn10824(m, l0)
		a = m.M
		b = m.StepsLeft
		y = U
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return y
}
func Fn10708(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, i, j, d, b, k, l, f, n, g int32
	var h int64
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= e {
		goto a
	}
	g = e
b:
	m.StepsLeft = c
	return g
a:
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	if j == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	b = Fn1061(m, 124)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 25907680
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	g = b
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	m.StepsLeft = c - 1
	Fn10822(m)
	a = m.M
	c = m.StepsLeft
	goto d
e:
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
		k = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(k)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = h
		*(*int32)(unsafe.Add(a, uint32(b))) = 25907680
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
		m.StepsLeft = c
		return b
	}
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c
	return 0
}
func Fn10712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, i, B, j, C, k, D, E, l, n, F, o, p int32
	var G, e, f, g, H, q, I, r, J, s, K, L, t, N, u, O int32
	var v, h, w, P, d, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if z&4 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	i = A - 4
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = C - 4
	if k == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(E) < 32 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	n = Fn10703(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	if n == l {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(base.I32_popcnt(l2) != 1)|base.B2i32(0 < F) != 0 {
		goto a
	}
	o = base.I32_ctz(l2)
	if 6 < uint32(o) {
		goto a
	}
	p = 2
	G = *(*int32)(unsafe.Add(a, uint32(o<<(uint(p)%32))+uint32(_consts[84])))
	e = *(*int32)(unsafe.Add(a, uint32(n+G<<(uint(p)%32))))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if f&16 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
f:
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g == 0 {
		goto g
	}
	if f&4 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	t = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	v = O - 4
	if v == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
c:
	h = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+h))))
	if P != 0 {
		h = w
		goto h
	}
	d = (w - 2) >> 1
	if d <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	x = 65512
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = d + 1
	goto e
g:
	if f&4 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	q = H - 4
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = J - 4
	if s == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
d:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(K)
	goto e
i:
	x = d<<5 | 8
	goto j
}
func Fn10713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, i, B, j, C, k, D, E, l, n, F, o, p int32
	var G, e, f, g, H, q, I, r, J, s, K, L, t, N, u, O int32
	var v, h, w, P, d, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if z&4 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	i = A - 4
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = C - 4
	if k == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(E) < 32 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	n = Fn10702(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	if n == l {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(base.I32_popcnt(l2) != 1)|base.B2i32(0 < F) != 0 {
		goto a
	}
	o = base.I32_ctz(l2)
	if 6 < uint32(o) {
		goto a
	}
	p = 2
	G = *(*int32)(unsafe.Add(a, uint32(o<<(uint(p)%32))+uint32(_consts[84])))
	e = *(*int32)(unsafe.Add(a, uint32(n+G<<(uint(p)%32))))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if f&16 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
f:
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g == 0 {
		goto g
	}
	if f&4 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	t = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	v = O - 4
	if v == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
c:
	h = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+h))))
	if P != 0 {
		h = w
		goto h
	}
	d = (w - 2) >> 1
	if d <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	x = 65512
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = d + 1
	goto e
g:
	if f&4 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	q = H - 4
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = J - 4
	if s == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
d:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(K)
	goto e
i:
	x = d<<5 | 8
	goto j
}
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, j, C, k, D, l, E, F, n, o, G, e, p int32
	var q, f, g, h, H, r, I, s, J, t, K, L, u, N, v, O int32
	var w, i, x, P, d, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if A&4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j = B - 4
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = D - 4
	if l == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
b:
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(F) < 32 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	m.StepsLeft = b - 1
	o = Fn10735(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	if o == n {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < G {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e == 0 {
		goto a
	}
	p = l2 - 16
	if p != 0 {
		goto f
	}
	q = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if g&16 == 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
f:
	if p != 16 {
		goto a
	}
	q = e + 4
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == 0 {
		goto i
	}
	if g&4 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	u = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	w = O - 4
	if w == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	i = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = i + 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h+i))))
	if P != 0 {
		i = x
		goto j
	}
	d = (x - 2) >> 1
	if d <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	y = 65512
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = d + 1
	goto e
i:
	if g&4 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = H - 4
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	t = J - 4
	if t == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
d:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(K)
	goto e
k:
	y = d<<5 | 8
	goto l
}
func Fn10755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, f, i, j, k, l, n, d, e, o, g, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k-f)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j != n {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if d != e {
		goto d
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if I != J {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	b = base.B2i32(K == L)
a:
	return b
c:
	return 1
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 4
	p = *(*int32)(unsafe.Add(a, uint32(o-g)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r-g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q != t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u != v {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != x {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != z {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != B {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if C != D {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != F {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	H = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if G != H {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, h, k, i, e, f, l, n, g int32
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = l0 + 88
	if base.B2i32(c == 25542640)|base.B2i32(c == j)|base.B2i32(c == d) == j {
		goto c
	}
d:
	if 33 <= l2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	e = d
	f = l2 << 3
a:
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l2
	l = 0
	m.StepsLeft = b - 1
	Fn8607(m, e, l2, 8, 5165, l, 1, l3)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= l {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if base.B2i32(g == 25542640)|base.B2i32(g == 0)|base.B2i32(g == d) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
h:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	h = l2 << 3
	if h == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	if i != 0 {
		e = i
		f = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
i:
	k = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k
	e = k
	f = 0
	goto a
f:
	base.MemoryCopy(m, e, l1, f)
	goto g
}
func Fn10807(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, e, d, z, A, c, B, n, C, D, E, o, p, f, F int32
	var q, k, r, g, s, G, H, t, h, I, u, l, v, i, w, x int32
	var J, K int32
	j = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	m.StepsLeft = b - 1
	d = Fn8848(m, j, j, 8433777, 2, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25909408
	z = 8433783
	A = m.G0
	c = A - 144
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < B {
		goto a
	}
	n = c + 32
	base.MemoryFill(m, n, int32(0), int32(112))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if C != 0 {
		goto c
	}
	o = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, o, c+12, e+8, l1)
	a = m.M
	b = m.StepsLeft
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = 0
	if base.B2i32(k == r)|base.B2i32(k == 25542640) == r {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = 0
	if base.B2i32(g == 25542640)|base.B2i32(g == s)|base.B2i32(g == c+52) == s {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if G != 19700503 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if H != 19641227 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+32)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 144
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = 0
	if base.B2i32(l == v)|base.B2i32(l == 25542640) == v {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	if base.B2i32(i == 25542640)|base.B2i32(i == w)|base.B2i32(i == d+20) == w {
		goto p
	}
q:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	J = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(J != 19700503) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if K != 19641227 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	D = Fn8850(m, d, z, n, l1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < E {
		goto e
	}
	o = D
	goto d
f:
	f = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = F - 1
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q != 0 {
		f = q
		goto r
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	h = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = I - 1
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if u != 0 {
		h = u
		goto s
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn10828(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, b, i, d int32
	var j, a, k, l, g, h, o, p, e, f int64
	n = m.G0
	b = n - 16
	m.G0 = b
	j = base.I64_reinterpret_f64(l1)
	a = j & 9223372036854775807
	if 9214364837600034816 <= uint64(a-4503599627370496) {
		if uint64(a) <= 9218868437227405311 {
			if base.B2i32(a == 0) == 0 {
				k = 0
				i = base.I32_wrap_i64(base.I64_clz(a))
				d = i + 49
				if d&64 == 0 {
					if d == 0 {
						g = a
						h = k
					} else {
						l = base.I64_extend_i32_u(d)
						g = a << (uint(l) % 64)
						h = k<<(uint(l)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(0-d))%64))
					}
				} else {
					g = 0
					h = a << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = g
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = h
				o = *(*int64)(unsafe.Add(c, uint32(b)))
				p = *(*int64)(unsafe.Add(c, uint32(b)+8))
				e = o
				f = p ^ 281474976710656 | base.I64_extend_i32_u(15372-i)<<48
			} else {
				e = 0
				f = 0
			}
		} else {
			e = a << 60
			f = int64(uint64(a)>>4) | 9223090561878065152
		}
	} else {
		e = a << 60
		f = int64(uint64(a)>>4) + 4323455642275676160
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = e
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f | j&int64(-9223372036854775807-1)
	m.G0 = b + 16
	return
}
func Fn10838(m *base.Module, l0 float64) float64 {
	ab := m.M
	var ac, y, P, ad, q, ae, af, z, ag, g, ah, Q, ai, r, aj, ak int32
	var A, al, h, am, s, R, an, ao, S, ap, t, aq, ar, k, T int32
	var u, aT, as, B, b, at, au, av, l, U, n, C, D, E, aw, d float64
	var V, ax, v, aU, ay, F, c, az, aA, aB, o, W, p, G, H, I float64
	var aC, e, aD, aE, a, X, aV, aF, aG, J, aH, K, i, aI, aJ, aK float64
	var aL, w, x, aM, L, j, aN, aO, aP, f, N, aQ, aR float64
	var Y, Z, O, aa, aS int64
	ac = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0)) >> 32))
	y = ac & 2147483647
	if 2146435072 <= uint32(y) {
		goto i
	}
	if base.B2i32(uint32(y) < 1043333120)&base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(1)) != 0 {
		goto j
	}
	if 1102053377 <= uint32(y) {
		goto k
	}
	if 1073741825 <= uint32(y) {
		goto l
	}
	aD = base.F64_mul(l0, l0)
	aE = float64(1)
	a = base.F64_add(base.F64_abs(l0), base.F64_div(aD, base.F64_add(base.F64_sqrt(base.F64_add(aD, aE)), aE)))
	X = float64(0)
	O = base.I64_reinterpret_f64(a)
	s = base.I32_wrap_i64(int64(uint64(O) >> 32))
	if s <= 1071284857 {
		goto m
	}
	if uint64(O) < 9218868437227405312 {
		goto n
	}
	f = base.F64_add(a, a)
a:
	N = f
d:
	if 0 < ac {
		goto o
	}
	aQ = base.F64_neg(N)
p:
	aR = aQ
q:
	return aR
i:
	return base.F64_add(l0, l0)
j:
	aR = l0
	goto q
k:
	u = base.F64_abs(l0)
	Y = base.I64_reinterpret_f64(u)
	P = base.I32_wrap_i64(int64(uint64(Y) >> 32))
	if P <= 1048575 {
		goto r
	}
	B = u
	ad = 0
	q = P
s:
	if 2146435072 <= q {
		goto t
	}
	ae = 20
	af = 1048575
	z = q & af
	ag = z + 614244
	g = q>>(uint(ae)%32) + ad + int32(uint32(ag)>>(uint(ae)%32)) - 1023
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(B)&4294967295|base.I64_extend_i32_u(ag&1048576|z^1072693248)<<32), float64(-1))
	ah = 2
	if uint32((q+ah)&af) <= uint32(ah) {
		goto u
	}
	l = base.F64_div(b, base.F64_add(b, float64(2)))
	U = base.F64_mul(l, l)
	n = base.F64_mul(U, U)
	C = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(U, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	D = base.F64_convert_i32_s(g)
	if 0 < z-398458|(440401-z) {
		goto v
	}
	if g == 0 {
		goto w
	}
	aw = base.F64_sub(base.F64_mul(D, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_sub(b, C)), base.F64_mul(D, float64(-1.9082149292705877e-10))), b))
x:
	d = aw
b:
	N = base.F64_add(d, float64(0.6931471805599453))
	goto d
r:
	if base.I32_wrap_i64(Y)|P&2147483647 == 0 {
		goto y
	}
	if Y < 0 {
		goto z
	}
	as = base.F64_mul(u, float64(1.8014398509481984e+16))
	B = as
	ad = -54
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(as)) >> 32))
	goto s
y:
	aT = *(*float64)(unsafe.Add(ab, _consts[86]))
	d = base.F64_div(float64(-1.8014398509481984e+16), aT)
	goto b
z:
	d = base.F64_div(base.F64_sub(u, u), float64(0))
	goto b
t:
	d = base.F64_add(B, B)
	goto b
u:
	if base.F64_eq(b, float64(0)) != 0 {
		goto A
	}
	au = base.F64_mul(base.F64_mul(b, b), base.F64_add(base.F64_mul(b, float64(-0.3333333333333333)), float64(0.5)))
	if g == 0 {
		goto B
	}
	av = base.F64_convert_i32_s(g)
	d = base.F64_sub(base.F64_mul(av, float64(0.6931471803691238)), base.F64_sub(base.F64_add(au, base.F64_mul(av, float64(-1.9082149292705877e-10))), b))
	goto b
A:
	if g == 0 {
		aw = float64(0)
		goto x
	}
	at = base.F64_convert_i32_s(g)
	d = base.F64_add(base.F64_mul(at, float64(0.6931471803691238)), base.F64_mul(at, float64(1.9082149292705877e-10)))
	goto b
B:
	d = base.F64_sub(b, au)
	goto b
v:
	E = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	if g != 0 {
		d = base.F64_sub(base.F64_mul(D, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(E, base.F64_add(base.F64_mul(D, float64(1.9082149292705877e-10)), base.F64_mul(l, base.F64_add(E, C)))), b))
		goto b
	}
	d = base.F64_add(b, base.F64_sub(base.F64_mul(l, base.F64_add(E, C)), E))
	goto b
w:
	d = base.F64_sub(b, base.F64_mul(l, base.F64_sub(b, C)))
	goto b
l:
	V = base.F64_abs(l0)
	ax = float64(1)
	v = base.F64_add(base.F64_add(V, V), base.F64_div(ax, base.F64_add(V, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), ax)))))
	Z = base.I64_reinterpret_f64(v)
	Q = base.I32_wrap_i64(int64(uint64(Z) >> 32))
	if Q <= 1048575 {
		goto C
	}
	F = v
	ai = 0
	r = Q
D:
	if 2146435072 <= r {
		goto E
	}
	aj = 20
	ak = 1048575
	A = r & ak
	al = A + 614244
	h = r>>(uint(aj)%32) + ai + int32(uint32(al)>>(uint(aj)%32)) - 1023
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(F)&4294967295|base.I64_extend_i32_u(al&1048576|A^1072693248)<<32), float64(-1))
	am = 2
	if uint32((r+am)&ak) <= uint32(am) {
		goto F
	}
	o = base.F64_div(c, base.F64_add(c, float64(2)))
	W = base.F64_mul(o, o)
	p = base.F64_mul(W, W)
	G = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(W, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	H = base.F64_convert_i32_s(h)
	if 0 < A-398458|(440401-A) {
		goto G
	}
	if h == 0 {
		goto H
	}
	aC = base.F64_sub(base.F64_mul(H, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_sub(c, G)), base.F64_mul(H, float64(-1.9082149292705877e-10))), c))
I:
	e = aC
c:
	N = e
	goto d
C:
	if base.I32_wrap_i64(Z)|Q&2147483647 == 0 {
		goto J
	}
	if Z < 0 {
		goto K
	}
	ay = base.F64_mul(v, float64(1.8014398509481984e+16))
	F = ay
	ai = -54
	r = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ay)) >> 32))
	goto D
J:
	aU = *(*float64)(unsafe.Add(ab, _consts[86]))
	e = base.F64_div(float64(-1.8014398509481984e+16), aU)
	goto c
K:
	e = base.F64_div(base.F64_sub(v, v), float64(0))
	goto c
E:
	e = base.F64_add(F, F)
	goto c
F:
	if base.F64_eq(c, float64(0)) != 0 {
		goto L
	}
	aA = base.F64_mul(base.F64_mul(c, c), base.F64_add(base.F64_mul(c, float64(-0.3333333333333333)), float64(0.5)))
	if h == 0 {
		goto M
	}
	aB = base.F64_convert_i32_s(h)
	e = base.F64_sub(base.F64_mul(aB, float64(0.6931471803691238)), base.F64_sub(base.F64_add(aA, base.F64_mul(aB, float64(-1.9082149292705877e-10))), c))
	goto c
L:
	if h == 0 {
		aC = float64(0)
		goto I
	}
	az = base.F64_convert_i32_s(h)
	e = base.F64_add(base.F64_mul(az, float64(0.6931471803691238)), base.F64_mul(az, float64(1.9082149292705877e-10)))
	goto c
M:
	e = base.F64_sub(c, aA)
	goto c
G:
	I = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	if h != 0 {
		e = base.F64_sub(base.F64_mul(H, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(I, base.F64_add(base.F64_mul(H, float64(1.9082149292705877e-10)), base.F64_mul(o, base.F64_add(I, G)))), c))
		goto c
	}
	e = base.F64_add(c, base.F64_sub(base.F64_mul(o, base.F64_add(I, G)), I))
	goto c
H:
	e = base.F64_sub(c, base.F64_mul(o, base.F64_sub(c, G)))
	goto c
e:
	f = aP
	goto a
f:
	L = base.F64_div(w, base.F64_add(w, float64(2)))
	j = base.F64_mul(L, L)
	aN = base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if T == 0 {
		goto N
	}
	aO = base.F64_convert_i32_s(T)
	aP = base.F64_sub(base.F64_mul(aO, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(x, base.F64_add(base.F64_add(aM, base.F64_mul(aO, float64(1.9082149292705877e-10))), base.F64_mul(L, base.F64_add(x, aN)))), w))
	goto e
g:
	t = ap & 1048575
	if uint32(t) <= 434333 {
		goto O
	}
	aq = int32(uint32(1048576-t) >> 2)
	ar = t | 1071644672
	k = S - 1022
P:
	i = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(ar)<<32|aS&4294967295), float64(-1))
	aI = base.F64_mul(i, base.F64_mul(i, float64(0.5)))
	if aq != 0 {
		w = i
		T = k
		x = aI
		aM = K
		goto f
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto Q
	}
	aK = base.F64_mul(aI, base.F64_add(base.F64_mul(i, float64(-0.6666666666666666)), float64(1)))
	if k == 0 {
		goto R
	}
	aL = base.F64_convert_i32_s(k)
	f = base.F64_sub(base.F64_mul(aL, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(aK, base.F64_add(K, base.F64_mul(aL, float64(1.9082149292705877e-10)))), i))
	goto a
S:
	S = int32(uint32(s) >> 20)
	ap = s
	K = X
	aS = O
	goto g
h:
	aG = float64(1)
	J = base.F64_add(a, aG)
	aa = base.I64_reinterpret_f64(J)
	ao = base.I32_wrap_i64(aa >> 52)
	if 1023 < ao {
		goto T
	}
	aH = base.F64_sub(a, base.F64_add(J, float64(-1)))
U:
	S = ao
	ap = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	K = base.F64_div(aH, J)
	aS = aa
	goto g
n:
	if 4845873199050653695 < uint64(O) {
		goto S
	}
	goto h
V:
	if 3218259651 < uint32(s-1) {
		goto h
	}
	w = a
	T = 0
	x = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	aM = X
	goto f
m:
	R = s & 2147483647
	if 1072693248 <= uint32(R) {
		goto W
	}
	if 1042284543 < uint32(R) {
		goto V
	}
	an = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == an)|base.B2i32(1016070144 <= uint32(R)) == an {
		goto X
	}
	f = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto a
W:
	if base.F64_eq(a, float64(-1)) == 0 {
		aF = base.F64_sub(a, a)
		f = base.F64_div(aF, aF)
		goto a
	}
	aV = *(*float64)(unsafe.Add(ab, _consts[87]))
	f = base.F64_div(float64(-1.8014398509481984e+16), aV)
	goto a
X:
	f = a
	goto a
T:
	aH = base.F64_add(base.F64_sub(a, J), aG)
	goto U
O:
	aq = t
	ar = t | 1072693248
	k = S - 1023
	goto P
Q:
	if k == 0 {
		aP = X
		goto e
	}
	aJ = base.F64_convert_i32_s(k)
	f = base.F64_add(base.F64_mul(aJ, float64(0.6931471803691238)), base.F64_add(K, base.F64_mul(aJ, float64(1.9082149292705877e-10))))
	goto a
R:
	f = base.F64_sub(i, aK)
	goto a
N:
	f = base.F64_sub(w, base.F64_sub(x, base.F64_mul(L, base.F64_add(x, aN))))
	goto a
o:
	aQ = N
	goto p
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var P, b, p, Q, q, R, r, S, T, U, V, s, t, u, v, w int32
	var x, y, h, W, e, j, z, A, X, c, B, f, g, C, D, E int32
	var Y, Z, F, k, aa, ab, ac, G, H, I, J, ad, K, ae, af, ag int32
	var i, ah, ai, aj, L, N, O, ak, al, l, n, o int32
	P = m.G0
	b = P - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+72))
	q = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+488))
	if R != 0 {
		goto g
	}
	r = p + 72
	m.StepsLeft = d - 1
	S = Fn6632(m, l0, r, 61, 1)
	a = m.M
	d = m.StepsLeft
	if S == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	s = V
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if t == 0 {
		goto j
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	y = 16
	h = b + y
	W = m.G0
	e = W - y
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z == x {
		goto k
	}
	c = z
l:
	switch c {
	case 0, 9, 10, 11:
		goto m
	case 1:
		goto n
	case 2, 3, 4:
		f = 0
		g = c
		goto a
	case 5, 6, 7:
		goto o
	default:
	case 13, 14, 15:
		goto p
	case 17, 18, 19:
		goto q
	case 21, 22, 23:
		goto r
	case 25, 26, 27:
		B = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = b + 32
	m.StepsLeft = d
	return l
g:
	s = q
	goto i
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	l = 0
	n = T
	o = l0 + 12
	goto b
j:
	l = 0
	n = v
	o = u
	goto b
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = O
	n = al
	o = ak
	goto b
a:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == C {
		k = C
		goto e
	}
	E = 0
	Y = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if Y == E {
		k = E
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if Z&128 != 0 {
		goto t
	}
	F = 1
u:
	k = F
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = d - 1
	G = Fn5881(m, l0, l1, aa, ab, f, ac)
	a = m.M
	d = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	if G != 0 {
		goto v
	}
	L = I
	N = H
	O = w
w:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	m.G0 = e + 16
	goto s
o:
	f = 2
	g = c
	goto a
d:
	f = 16
	g = B
	goto a
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(A) {
		B = 25
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[88]))))
	c = X
	goto l
r:
	f = 12
	g = c
	goto a
q:
	f = 8
	g = c
	goto a
n:
	f = 7
	g = c
	goto a
p:
	f = 6
	g = c
	goto a
m:
	f = 4
	g = c
	goto a
t:
	F = 2
	goto u
v:
	J = 1
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		i = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ae == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if af&16 == 0 {
		i = J
		goto c
	}
f:
	if j == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = ag & 1
c:
	m.StepsLeft = d - 1
	ah = Fn1633(m, l0, (g+k)&255, i, e+12, j)
	a = m.M
	d = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = aj
	N = ai
	O = ah
	goto w
x:
	i = 0
	goto c
}
func Fn10944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, l, e, f, y, z, A, B, C, D, E, F, n, G, c, H int32
	var o, p, I, J, q, g, r, K, s, L, N, O, P, d, t, u int32
	var h int32
	var i, j, v, w, k int64
	var Q float64
	x = m.G0
	l = 16
	e = x - l
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + l
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == l5 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, l4, l3, e+4)
	a = m.M
	b = m.StepsLeft
	h = F
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	n = e + 4
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(o)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(f+24)))
	C = base.I32_div_s(B, int32(1000000))
	Q = *(*float64)(unsafe.Add(a, uint32(f+16)))
	j = base.I64_extend_i32_s(C) + base.I64_trunc_sat_f64_s(Q)*1000
	if uint64(j+2147483648) < 4294967296 {
		goto h
	}
	v = base.I64_reinterpret_f64(base.F64_convert_i64_s(j))
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	h = 1
	goto d
h:
	v = j&4294967295 | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	r = Fn5683(m, l0, p, c+28)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	s = 0
n:
	switch s {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	d = 8477382
	goto a
r:
	d = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto a
t:
	d = 8411591
	goto a
v:
	d = 8479425
	goto a
u:
	d = 8493787
	goto a
o:
	d = 8480040
	goto a
p:
	d = 8529440
	goto a
m:
	s = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, g, j, p, q, r, k, l, n, c, d, s, t int32
	var u, v, w, x, y, z, A, B, C, D, o int32
	_, _, _, _, _ = r, u, x, A, D
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = h << (uint(l6) % 32)
		f = i - l5
		if f&l3 != l3 {
			g = e
			j = 0 - (int32(uint32(f)>>(uint(l6)%32))+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = *(*int32)(unsafe.Add(b, uint32(l1)))
				q = *(*int32)(unsafe.Add(b, uint32(p)+12))
				m.StepsLeft = a - 1
				r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8413418)
				b = m.M
				a = m.StepsLeft
				k = g + l5
				l = j + 1
				if l != 0 {
					g = k
					j = l
					continue
				}
				break
				break
			}
			n = k
		} else {
			n = e
		}
		if uint32(f) < uint32(l3) {
		} else {
			c = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8413418
				s = *(*int32)(unsafe.Add(b, uint32(l1)))
				t = *(*int32)(unsafe.Add(b, uint32(s)+12))
				m.StepsLeft = a - 1
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, d)
				b = m.M
				a = m.StepsLeft
				v = *(*int32)(unsafe.Add(b, uint32(l1)))
				w = *(*int32)(unsafe.Add(b, uint32(v)+12))
				m.StepsLeft = a - 1
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+l5, d)
				b = m.M
				a = m.StepsLeft
				y = *(*int32)(unsafe.Add(b, uint32(l1)))
				z = *(*int32)(unsafe.Add(b, uint32(y)+12))
				m.StepsLeft = a - 1
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+l4, d)
				b = m.M
				a = m.StepsLeft
				B = *(*int32)(unsafe.Add(b, uint32(l1)))
				C = *(*int32)(unsafe.Add(b, uint32(B)+12))
				m.StepsLeft = a - 1
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+l3, d)
				b = m.M
				a = m.StepsLeft
				o = c + l2
				if o != int32(int64(e)+int64(i)) {
					c = o
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn11088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, q, l, e, g, h, i, d, c, j, n, o, p int32
	if l1 != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == l0+12 {
		d = e
		c = l2
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		d = e
		c = 1
		goto a
	}
	if 1073741823 < uint32(g) {
		goto c
	}
	h = 1
	i = g << (uint(h) % 32)
	d = e
	c = i | base.B2i32(i != h<<(uint(0-base.I32_clz(i-h))%32))
a:
	if l0+12 == d {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn1064(m, d, c)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
f:
	p = 1
g:
	m.StepsLeft = a
	return p
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = l1 + k
	if base.B2i32(uint32(f) < uint32(k))|base.B2i32(1073741823 < uint32(f)) != 0 {
		p = 0
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = 1
	d = q
	c = l << (uint(0-base.I32_clz(f-l)) % 32)
	goto a
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	j = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	goto f
h:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, j, d, n)
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, q, r, O, P, s, t, u, Q, v, R, S, i, c int32
	var w, d, x, y, T, z, U, A, B, f, g, C, D, V, W, E int32
	var X, Y, j, h, F, G, e, k, H, I, J, Z, l, aa, n, K int32
	var ab, L, ac, ad int32
	_, _, _ = P, R, aa
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = int32(uint32(l1) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = l1&-1048576 | 64
	r = q + int32(uint32(l1)>>6)&16380 - 256
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if p&O != 0 {
		goto a
	}
	if N == 2 {
		goto c
	}
	s = 1
	t = o&131071 + s
	u = q + int32(uint32(t)>>3)&32764 - 256
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	v = s << (uint(t) % 32)
	if Q&v != 0 {
		goto a
	}
	R = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v)))
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(S) < uint32(i+1) {
		goto e
	}
	E = i
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(X+E<<2))) = l1 | l2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Y + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	P = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(p)))
	goto d
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = h + 5352
	m.StepsLeft = b - 1
	G = Fn1044(m, F)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto h
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac+40))) = G
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0 + 36
	w = 1
	d = w << (uint(0-base.I32_clz(i)) % 32)
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == x {
		f = d
		g = w
		goto b
	}
	y = 0
	if 1073741823 < uint32(d) {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn1064(m, T, d<<2)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(A) {
		goto k
	}
	B = d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	f = d
	g = 1
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = f - C
	if D != 0 {
		goto m
	}
n:
	if g == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = W
	goto f
i:
	f = x
	g = y
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = U
	g = y
	goto b
k:
	B = A
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, V+C<<2, int32(159), D)
	goto n
o:
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(ad+40))) = L
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1 & -4096
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k&2 == 0 {
		goto p
	}
	l = k
q:
	aa = base.B2i32(j == 2)
	if j == 2 {
		goto r
	}
	n = 8
s:
	if l&n == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	L = Fn1046(m, F)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto o
	}
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	I = k | 2
	if H != 0 {
		goto v
	}
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+3456)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = Z
	goto q
v:
	J = int32(uint32(H)>>8)&16777200 | I&15
	goto w
r:
	n = 4
	goto s
t:
	if j == 2 {
		goto x
	}
	K = -9
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l&K | n
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3460)) = uint8(ab)
	goto u
x:
	K = -5
	goto y
}
func Fn11175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, l, n, o, g, p, q, h, r, s, c, t, u, v int32
	var i, w, x, y, z, A, j, d int32
	k = l3
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == l {
		goto a
	}
	g = f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(k)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == c {
		goto d
	}
	i = c
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = s
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	u = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = v
	goto e
}
