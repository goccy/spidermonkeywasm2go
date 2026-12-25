//go:build !arm64 && !amd64

package p122

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p121"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, C, X, Y, Z, aa, D, E, ab, F, o, G, H, I int64
	var ac, c, J, K, L, N, g, ad, p, ae, af, u, v, ag, ah, O int32
	var i, ai, d, aj, ak, al, am, an, ao, j, P, Q, ap, aq, ar, w int32
	var q, k, r, as, at, au, av, aw, s, ax, ay, l, az, x, h, aA int32
	var R, aB, f, aC, aD, aE, y, z, A, aF, S, aG, T, e, B, U int32
	var V, W int32
	_, _ = Z, ai
	n = 0
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	J = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	K = l0
	L = J
	t = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) <= uint32(K) {
		goto b
	}
	N = 16
	g = c + N
	ad = m.G0
	p = ad - N
	m.G0 = p
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(af) <= uint32(ae) {
		v = 0
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn33(m, g, p+8)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		v = u
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(p)+8))
	X = int64(uint64(C) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(X)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = base.I32_wrap_i64(C) & 7
	v = u
c:
	m.G0 = p + 16
	if v == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ag == 1 {
		goto f
	}
	d = c + 16
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch aj {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	case 5:
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = ao
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	P = j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Q) < uint32(P) {
		goto l
	}
m:
	D = t
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = aq
	L = ap
	t = D
	goto e
o:
	ar = m.G0
	w = ar - 16
	m.G0 = w
	q = base.I32_wrap_i64(t)
	if q == 0 {
		o = n
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	if k == 0 {
		o = n
		goto d
	}
	r = w + 8
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	au = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = ay
	l = *(*int32)(unsafe.Add(a, uint32(q)))
	az = m.G0
	x = 16
	h = az - x
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aA = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aA)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	m.StepsLeft = b - 1
	R = Fn6851(m, l, 8637608, 8637760, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + x
	aB = m.G0
	f = aB - x
	m.G0 = f
	if R != 0 {
		goto p
	}
	F = E
q:
	m.G0 = f + 16
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+88))
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = A
	if A != 0 {
		goto r
	}
	S = 0
s:
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = S
	if z != 0 {
		goto t
	}
u:
	o = F
d:
	m.G0 = w + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = G
	e = c + 4
	if base.B2i32(o == G) == T {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	H = base.I64_extend_i32_u(U) | base.I64_extend_i32_u(B)<<32
y:
	I = H
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W != 0 {
		goto A
	}
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
b:
	goto o
f:
	ah = m.G0
	O = 16
	i = ah - O
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn33(m, g, i+8)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + O
	D = Y
	goto n
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	j = an + 4
	goto a
i:
	m.StepsLeft = b - 1
	aa = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	j = am + base.I32_wrap_i64(aa)
	goto a
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	j = al + 8
	goto a
g:
	m.StepsLeft = b - 1
	Z = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ak
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 52
	aC = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aC
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(R) | -498216206336
	m.StepsLeft = b - 1
	ab = Fn81(m, l, f+8)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	F = ab
	goto q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	S = aF
	goto s
t:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+792))
	*(*int32)(unsafe.Add(a, uint32(z)+792)) = aG - 1
	goto u
v:
	m.StepsLeft = b - 1
	Fn34(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, e, o)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	if B == 0 {
		H = 0
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	I = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto B
}
func Fn200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, c, n, e, f, g, o, p, q, h, r, s, t, u, v, F int32
	var G, w, d, i, x, y, z, A, H, j, k, B, C, D, I, l int32
	var J int32
	E = m.G0
	c = E - 16
	m.G0 = c
	n = 10
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1000 <= uint32(e) {
		f = e
		g = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			o = c + 6 + g
			p = 4
			q = 10000
			h = base.I32_div_u_s(f, q)
			r = f - h*q
			s = 65535
			t = 100
			u = base.I32_div_u_s(r&s, t)
			v = 1
			F = int32(*(*uint16)(unsafe.Add(b, uint32(u<<(uint(v)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(b, uint32(o-p))) = uint16(F)
			G = int32(*(*uint16)(unsafe.Add(b, uint32((r-u*t)&s<<(uint(v)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(b, uint32(o-2))) = uint16(G)
			w = g - p
			if 9999999 < uint32(f) {
				f = h
				g = w
				continue
			}
			break
			break
		}
		d = h
		i = w
	} else {
		d = e
		i = n
	}
	if 9 < uint32(d) {
		x = i - 2
		y = 65535
		z = 100
		A = base.I32_div_u_s(d&y, z)
		H = int32(*(*uint16)(unsafe.Add(b, uint32((d-A*z)&y<<1)+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(b, uint32(x+(c+6)))) = uint16(H)
		j = A
		k = x
	} else {
		j = d
		k = i
	}
	if j != 0 {
		B = 0
	} else {
		B = e
	}
	if B == 0 {
		C = 1
		D = k - C
		I = int32(*(*uint8)(unsafe.Add(b, uint32(j<<(uint(C)%32))+uint32(_consts[1]))))
		*(*uint8)(unsafe.Add(b, uint32(D+(c+6)))) = uint8(I)
		l = D
	} else {
		l = k
	}
	m.StepsLeft = a - 1
	J = Fn255(m, l1, 1, 0, c+6+l, 10-l)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return J
}
func Fn312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, b, c int32
	d = 0
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if e < d {
		b = e
		c = d
	} else {
		f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		if f < 0 {
			b = f
			c = 1
		} else {
			g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			if g < 0 {
				b = g
				c = 2
			} else {
				h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				if h < 0 {
					b = h
					c = 3
				} else {
					i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					if i < 0 {
						b = i
						c = 4
					} else {
						j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						if j < 0 {
							b = j
							c = 5
						} else {
							k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							if k < 0 {
								b = k
								c = 6
							} else {
								l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								if l < 0 {
									b = l
									c = 7
								} else {
									n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
									if n < 0 {
										b = n
										c = 8
									} else {
										o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
										if o < 0 {
											b = o
											c = 9
										} else {
											p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
											if p < 0 {
												b = p
												c = 10
											} else {
												q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
												if q < 0 {
													b = q
													c = 11
												} else {
													r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+12)))
													if r < 0 {
														b = r
														c = 12
													} else {
														s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+13)))
														if s < 0 {
															b = s
															c = 13
														} else {
															t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+14)))
															if t < 0 {
																b = t
																c = 14
															} else {
																u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+15)))
																v = u >> 31
																b = v & u
																c = v & 15
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	return
}
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, g, l, f, u, v, e, h, n, o, w, p, i, j, x, y int32
	var z, A, B, q, C, c, k, r, D, s, t, E, F, G int32
	b = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 128 {
		f = 1
		goto b
	}
	if uint32(b) < 2048 {
		f = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto c
	}
	l = 4
d:
	f = l
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(u-g) < uint32(f) {
		goto e
	}
	q = g
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = q + C
	if 128 <= uint32(b) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + f
	m.StepsLeft = d
	return 0
c:
	l = 3
	goto d
e:
	v = m.G0
	e = v - 16
	m.G0 = e
	h = g + f
	if uint32(h) < uint32(f) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	if uint32(p) < uint32(h) {
		goto i
	}
	i = p
j:
	if uint32(i) <= 8 {
		goto k
	}
	j = i
l:
	m.StepsLeft = d - 1
	Fn196(m, e+4, o, w, j)
	a = m.M
	d = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = B
	goto f
h:
	n = 0
	m.StepsLeft = d - 1
	Fn191(m, n, n)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = h
	goto j
k:
	j = 8
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = d - 1
	Fn191(m, y, z)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = b&63 | -128
	r = int32(uint32(b) >> 6)
	if uint32(b) < 2048 {
		goto n
	}
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if uint32(b) <= 65535 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	F = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(F)
	G = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	goto a
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	D = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
	E = s | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, e, C, d, D, h, j, E, i, F, k, r, s, l, f int32
	var t, n, o, u, v, w, G, g, p, x, y, z, A, q, H, I int32
	var J int32
	_, _ = C, F
	m.StepsLeft = b - 1
	c = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	C = base.B2i32(e < 0)
	if e < 0 {
		goto b
	}
	d = e
c:
	if uint32(l1) <= uint32(d) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn169(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return l0
b:
	d = B
	goto c
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < 0 {
		goto e
	}
	h = 10
f:
	if uint32(h-d) < uint32(c) {
		goto g
	}
	if c != 0 {
		goto h
	}
i:
	goto a
e:
	h = D&2147483647 - 1
	goto f
g:
	j = h + (c + d - h)
	if uint32(j) < 2147483639 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	F = base.B2i32(i < 0)
	if i < 0 {
		goto l
	}
	k = 10
m:
	r = k << 1
	if uint32(r) < uint32(j) {
		goto n
	}
	s = r
o:
	if 1073741811 < uint32(k) {
		goto p
	}
	l = s&2147483640 + 8
q:
	m.StepsLeft = b - 1
	f = Fn909(m, l)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < 0 {
		goto r
	}
	n = l0
s:
	if l1 != 0 {
		goto t
	}
u:
	if c != 0 {
		goto v
	}
w:
	o = d - l1
	u = 0
	if base.B2i32(o == u)|base.B2i32(d == l1) == u {
		goto x
	}
y:
	v = l1 + c + o
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f+v))) = uint8(w)
	if i < w {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l | -2147483648
	goto k
l:
	k = E&2147483647 - 1
	goto m
n:
	s = j
	goto o
p:
	l = 2147483640
	goto q
r:
	n = t
	goto s
t:
	base.MemoryCopy(m, f, n, l1)
	goto u
v:
	base.MemoryCopy(m, f+l1, l2, c)
	goto w
x:
	base.MemoryCopy(m, f+l1+c, n+l1, o)
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto A
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < 0 {
		goto B
	}
	g = l0
C:
	if l1 != d {
		goto D
	}
	A = l2
E:
	if c != 0 {
		goto F
	}
G:
	q = c + d
	H = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if H < 0 {
		goto H
	}
	I = q & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(I)
I:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(q+g))) = uint8(J)
	goto i
B:
	g = G
	goto C
D:
	p = l1 + g
	x = d - l1
	if x != 0 {
		goto J
	}
K:
	if uint32(l2) < uint32(g+d) {
		goto L
	}
	y = 0
M:
	if uint32(p) <= uint32(l2) {
		goto N
	}
	z = 0
O:
	A = l2 + z
	goto E
J:
	base.MemoryCopy(m, c+p, p, x)
	goto K
L:
	y = c
	goto M
N:
	z = y
	goto O
F:
	base.MemoryCopy(m, l1+g, A, c)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto I
}
func Fn679(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, p, b, q, r, g, s, j, k, f, l, t, u, v, h, w int32
	var i, x, y, n, z, o, A, B, C, e int32
	d = l1
	p = m.G0
	b = p - 32
	m.G0 = b
	if d == -1 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q == 1 {
		goto d
	}
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = b + 23
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = c - 1
	h = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l, t, f, k, b+12, b+24, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == f {
		goto a
	}
	if h == 3 {
		goto f
	}
	if 1 < uint32(h) {
		goto a
	}
	n = b + 24
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = z - n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	B = Fn985(m, n, 1, o, A)
	a = m.M
	c = m.StepsLeft
	if B != o {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 1 {
		f = C
		goto e
	}
	e = d
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
c:
	e = 0
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	g = 1
	m.StepsLeft = c - 1
	s = Fn985(m, b+24, g, g, r)
	a = m.M
	c = m.StepsLeft
	if s != g {
		goto g
	}
	j = d
h:
	e = j
	goto b
g:
	j = -1
	goto h
i:
	e = -1
	goto b
a:
	goto i
f:
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	y = Fn985(m, f, i, i, x)
	a = m.M
	c = m.StepsLeft
	if y == i {
		e = d
		goto b
	}
	goto a
	goto a
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, d, n, e, o, p, q, r, f, c, g, s, t, h, u, v int32
	var i, w, x, j, y, k, z int32
	if l1 == l2 {
		m.StepsLeft = a
		return l1
	}
	l = (l2 - l1) & 3
	if l == 0 {
		f = l1
	} else {
		d = l1
		n = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if uint32((e-123)&255) < 230 {
				o = e
			} else {
				o = e & 95
			}
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(o)
			p = 1
			q = d + p
			r = n - p
			if r != 0 {
				d = q
				n = r
				continue
			}
			break
			break
		}
		f = q
	}
	if uint32(l1-l2) <= 4294967292 {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			if uint32((g-123)&255) < 230 {
				s = g
			} else {
				s = g & 95
			}
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(s)
			t = c + 1
			h = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
			if uint32((h-123)&255) < 230 {
				u = h
			} else {
				u = h & 95
			}
			*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(u)
			v = c + 2
			i = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
			if uint32((i-123)&255) < 230 {
				w = i
			} else {
				w = i & 95
			}
			*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(w)
			x = c + 3
			j = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
			if uint32((j-123)&255) < 230 {
				y = j
			} else {
				y = j & 95
			}
			*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(y)
			k = c + 4
			if k != l2 {
				c = k
				continue
			}
			break
			break
		}
		z = k
	} else {
		z = f
	}
	m.StepsLeft = a
	return z
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, d, n, e, o, p, q, r, f, c, g, s, t, h, u, v int32
	var i, w, x, j, y, k, z int32
	if l1 == l2 {
		m.StepsLeft = a
		return l1
	}
	l = (l2 - l1) & 3
	if l == 0 {
		f = l1
	} else {
		d = l1
		n = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if uint32((e-91)&255) < 230 {
				o = e
			} else {
				o = e | 32
			}
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(o)
			p = 1
			q = d + p
			r = n - p
			if r != 0 {
				d = q
				n = r
				continue
			}
			break
			break
		}
		f = q
	}
	if uint32(l1-l2) <= 4294967292 {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			if uint32((g-91)&255) < 230 {
				s = g
			} else {
				s = g | 32
			}
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(s)
			t = c + 1
			h = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
			if uint32((h-91)&255) < 230 {
				u = h
			} else {
				u = h | 32
			}
			*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(u)
			v = c + 2
			i = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
			if uint32((i-91)&255) < 230 {
				w = i
			} else {
				w = i | 32
			}
			*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(w)
			x = c + 3
			j = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
			if uint32((j-91)&255) < 230 {
				y = j
			} else {
				y = j | 32
			}
			*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(y)
			k = c + 4
			if k != l2 {
				c = k
				continue
			}
			break
			break
		}
		z = k
	} else {
		z = f
	}
	m.StepsLeft = a
	return z
}
func Fn963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, h, i, j, k, l, e, f, n, o, p, c, d, q, r, s int32
	var t, u, g int32
	a = l1
	if l0 != 0 {
		goto a
	}
	g = 1
b:
	return g
a:
	if uint32(a) <= 127 {
		goto c
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(b, uint32(h+52)+92))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		goto d
	}
	if uint32(a) <= 2047 {
		goto e
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto f
	}
	if uint32(a-65536) <= 1048575 {
		goto g
	}
h:
	u = m.G1
	*(*int32)(unsafe.Add(b, uint32(u+40))) = 25
	g = -1
	goto b
c:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
d:
	if a&-128 != 57216 {
		goto h
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
e:
	k = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(k)
	l = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(l)
	return 2
f:
	e = 63
	f = 128
	n = a&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(n)
	o = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(p)
	return 3
g:
	c = 63
	d = 128
	q = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(q)
	r = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(r)
	s = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(s)
	t = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(t)
	return 4
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var L uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, N, O, p, P, f, t, Q, u, v, w, e, x, R, y, S int32
	var z, A, B, c, C, D, E, q, T, F, U, G, j, V, W, H int32
	var X, g, Y, I, k, Z, J, aa, l, n, o, d, ab, h, r, s int32
	var ac, ad, ae, K, af int32
	_ = ae
	i = 0
	N = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if N < i {
		goto d
	}
	O = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(O+52)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if p == P&-1073741825 {
		goto e
	}
	f = l3 + 68
	t = 0
	Q = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(t), base.Ui32(p)))
	if Q == t {
		goto c
	}
	u = 0
	v = p | 1073741824
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(u), base.Ui32(v)))
	if w == u {
		goto c
	}
	e = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&1073741824 == 0 {
		goto g
	}
	y = e
h:
	m.StepsLeft = b - 1
	Fn1032(m, f, 0, y)
	a = m.M
	b = m.StepsLeft
i:
	S = 0
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(S), base.Ui32(v)))
	if z != 0 {
		e = z
		goto f
	}
c:
	A = 1
j:
	B = A
k:
	c = l1 * l2
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if C != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = D - 1 | D
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E&8 != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = q
	T = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = q + T
	F = 0
n:
	if F != 0 {
		h = i
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = U
o:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(G-j) < uint32(c) {
		goto p
	}
	if c == 0 {
		l = l0
		n = j
		o = i
		d = c
		goto b
	}
	H = 0
	X = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if X < H {
		l = l0
		n = j
		o = i
		d = c
		goto b
	}
	g = H
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+(l0+c)-1))))
	if Y == 10 {
		goto r
	}
	I = g - 1
	if c+I != 0 {
		g = I
		goto q
	}
	l = l0
	n = j
	o = 0
	d = c
b:
	if d != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ab + d
	h = d + o
a:
	if base.B2i32(B == 0) == 0 {
		goto u
	}
v:
	if c == h {
		goto w
	}
	af = base.I32_div_u_s(h, l1)
	m.StepsLeft = b
	return af
d:
	B = 0
	goto k
e:
	A = 0
	goto j
g:
	x = e | 1073741824
	R = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(e), base.Ui32(x)))
	if e != R {
		goto i
	}
	y = x
	goto h
l:
	G = C
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = E | 32
	F = -1
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	h = W
	goto a
r:
	k = g + c
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	J = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, k)
	a = m.M
	b = m.StepsLeft
	if uint32(J) < uint32(k) {
		h = J
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	l = l0 + k
	n = aa
	o = k
	d = 0 - g
	goto b
s:
	base.MemoryCopy(m, n, l, d)
	goto t
u:
	r = l3 + 68
x:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = 0
	ad = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(s), base.Ui32(ac)))
	if s != ad {
		goto x
	}
	if s&1073741824 != 0 {
		goto y
	}
z:
	goto v
y:
	ae = base.AtomicNotify(m, r, int32(0), int32(1))
	goto z
w:
	if l1 != 0 {
		goto A
	}
	K = 0
B:
	m.StepsLeft = b
	return K
A:
	K = l2
	goto B
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	var O uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, P, h, Q, i, R, S, T, j, U, g, v, V, w, x int32
	var y, f, z, W, A, X, B, C, k, l, Y, Z, aa, ab, D, E int32
	var ac, ad, ae, af, F, ag, ah, ai, aj, ak, G, n, d, al, am, an int32
	var ao, ap, H, I, aq, ar, as, o, p, at, au, av, aw, ax, J, e int32
	var q, ay, K, L, az, N, r, s, aA, aB, aC, t int32
	_, _ = aj, aC
	b = l0
	u = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	Q = m.G1
	i = Q + 52
	R = *(*int32)(unsafe.Add(a, uint32(i)+92))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if S < u {
		goto g
	}
	T = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(T+52)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if j == U&-1073741825 {
		goto h
	}
	g = l1 + 68
	v = 0
	V = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(v), base.Ui32(j)))
	if V == v {
		goto b
	}
	w = 0
	x = j | 1073741824
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(w), base.Ui32(x)))
	if y == w {
		goto b
	}
	f = y
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f&1073741824 == 0 {
		goto j
	}
	A = f
k:
	m.StepsLeft = c - 1
	Fn1032(m, g, 0, A)
	a = m.M
	c = m.StepsLeft
l:
	X = 0
	B = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(X), base.Ui32(x)))
	if B != 0 {
		f = B
		goto i
	}
b:
	C = 1
m:
	k = C
n:
	l = 0
	Y = base.B2i32(k == l)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Z <= l {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai == 0 {
		goto q
	}
	G = u
r:
	n = -1
	if base.B2i32(b == n)|G != 0 {
		goto c
	}
	d = h + 12
	if d != 0 {
		goto s
	}
	J = 1
t:
	e = J
a:
	if e < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(ay+e-8) <= uint32(q) {
		goto u
	}
c:
	if Y == 0 {
		N = n
		goto d
	}
	t = n
e:
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = R
	m.G0 = h + 16
	m.StepsLeft = c
	return t
g:
	k = 0
	goto n
h:
	C = 0
	goto m
j:
	z = f | 1073741824
	W = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(f), base.Ui32(z)))
	if f != W {
		goto l
	}
	A = z
	goto k
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if aa < 0 {
		goto v
	}
	m.StepsLeft = c - 1
	ab = Fn1027(m, l1)
	a = m.M
	c = m.StepsLeft
	D = ab
w:
	E = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if ac == E {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ag == 0 {
		goto z
	}
A:
	if base.B2i32(D == E) == 0 {
		goto B
	}
C:
	goto p
v:
	D = 0
	goto w
x:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+52)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto D
	}
	F = 25352632
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = F
	goto y
D:
	F = 25352656
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 1
	goto A
B:
	m.StepsLeft = c - 1
	Fn1028(m, l1)
	a = m.M
	c = m.StepsLeft
	goto C
q:
	m.StepsLeft = c - 1
	aj = Fn980(m, l1)
	a = m.M
	c = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = base.B2i32(ak == 0)
	goto r
d:
	r = l1 + 68
F:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = 0
	aB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(s), base.Ui32(aA)))
	if s != aB {
		goto F
	}
	if s&1073741824 != 0 {
		goto G
	}
H:
	t = N
	goto e
u:
	if uint32(b) <= 127 {
		goto I
	}
	L = q - e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, L, h+12, e)
f:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = az & -17
	if k == l {
		t = b
		goto e
	}
	N = b
	goto d
s:
	if uint32(b) <= 127 {
		goto J
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+52)+92))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto K
	}
	if uint32(b) <= 2047 {
		goto L
	}
	if base.B2i32(b&-8192 != 57344)&base.B2i32(55296 <= uint32(b)) == 0 {
		goto M
	}
	if uint32(b-65536) <= 1048575 {
		goto N
	}
O:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax+40))) = 25
	J = -1
	goto t
J:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	e = 1
	goto a
K:
	if b&-128 != 57216 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	e = 1
	goto a
L:
	ao = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ao)
	ap = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	e = 2
	goto a
M:
	H = 63
	I = 128
	aq = b&H | I
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aq)
	ar = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ar)
	as = int32(uint32(b)>>6)&H | I
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(as)
	e = 3
	goto a
N:
	o = 63
	p = 128
	at = b&o | p
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(at)
	au = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(au)
	av = int32(uint32(b)>>6)&o | p
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(av)
	aw = int32(uint32(b)>>12)&o | p
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aw)
	e = 4
	goto a
I:
	K = q - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b)
	goto f
G:
	aC = base.AtomicNotify(m, r, int32(0), int32(1))
	goto H
}
func Fn1043(m *base.Module, l0 int32) int32 {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, u, J, v, K, L, N, O, w, x, g, k, P, y int32
	var l, z, A, n, B, h, C, Q, D, R, S, i, j, T, d, U int32
	var V, W, e, E, X, Y, o, Z, aa, ab, p, ac, F, q, ad, ae int32
	var af, ag, r, ah, ai, aj, s, G, t int32
	_, _, _, _, _, _ = T, V, Z, ac, af, aj
	H = m.G0
	c = H - 16
	m.G0 = c
	I = 1
	u = c + 12
	J = m.G1
	v = J + 52
	if u != 0 {
		goto h
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(I)
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) <= 2 {
		goto m
	}
c:
	S = m.G0
	i = S - 16
	m.G0 = i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	T = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i)+12)), base.Ui32(j), base.Ui32(j)))
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == j {
		goto d
	}
	U = 25948576
	V = 25952368
	W = m.G0
	e = W - 16
	m.G0 = e
	E = -100
n:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y != d {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	Z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+12)), base.Ui32(o), base.Ui32(o)))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if ab != d {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	ac = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+12)), base.Ui32(p), base.Ui32(p)))
	F = E + 2
	if F != 0 {
		E = F
		goto n
	}
a:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(q), base.Ui32(q+1)))
	if q != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == ae {
		goto f
	}
b:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(r), base.Ui32(r-1)))
	if r != ah {
		goto b
	}
e:
	m.G0 = e + 16
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	if ai == 0 {
		goto d
	}
	aj = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
d:
	m.G0 = i + 16
	s = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == s {
		t = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	t = s
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	goto i
j:
	N = 0
	O = m.G1
	*(*uint8)(unsafe.Add(a, uint32(O+52)+36)) = uint8(N)
	goto k
o:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	x = l0 + 28
	g = 0
	k = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(g == 28)|base.B2i32(g == 73) == 0 {
		goto q
	}
	h = g
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) <= 2 {
		goto s
	}
t:
	if base.B2i32(h == 28)|base.B2i32(h == 73) != 0 {
		t = h
		goto g
	}
	goto c
q:
	if 3 <= k {
		goto o
	}
	P = m.G0
	y = P - 16
	m.G0 = y
	m.StepsLeft = b - 1
	l = Fn1031(m, x, k, -1)
	a = m.M
	b = m.StepsLeft
	z = 0 - l
	if l&-17 == -27 {
		goto u
	}
	A = 0
v:
	if l != -73 {
		goto w
	}
	n = z
x:
	m.G0 = y + 16
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if B != 0 {
		g = n
		k = B
		goto p
	}
	h = n
	goto r
u:
	A = z
	goto v
w:
	n = A
	goto x
s:
	Q = m.G1
	*(*uint8)(unsafe.Add(a, uint32(Q+52)+36)) = uint8(C)
	goto t
m:
	R = m.G1
	*(*uint8)(unsafe.Add(a, uint32(R+52)+36)) = uint8(D)
	goto c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = base.AtomicWait32(m, U, int32(0), d, int64(-1))
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag == d {
		goto f
	}
	goto b
	goto b
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, g, P, Q, R, l, S, T, U, n, V, W, o, h, X, c int32
	var i, p, Y, Z, aa, ab, ac, q, r, s, ad, ae, af, ag, ah, t int32
	var u, ai, aj, v, ak, al, am, an, w, ao, ap, aq, ar, x, as, at int32
	var au, y, av, aw, j, d, ax, ay, az, aA, z, A, aB, aC, aD, aE int32
	var aF, aG, aH, B, aI, C, aJ, aK, aL, D, aM, aN, E, aO, F, aP int32
	var aQ, k, e, aR, aS, aT, aU, G, H, aV, aW, aX, aY, aZ, a0, a1 int32
	var I, a2, J, a3, a4, a5, K, a6, a7, L, a8, N, a9, ba, f int32
	O = m.G0
	g = O - 16
	m.G0 = g
	if l3 != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+2112))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l == S {
		goto j
	}
	n = l
k:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(V+n<<2))) = R
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W + o
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(h)
	X = m.G0
	c = X - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i+56)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1036)))
	if Y == h {
		goto l
	}
	w = o
m:
	m.G0 = c + 32
	if w == 0 {
		f = h
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ao == 1 {
		goto n
	}
o:
	j = 25354144
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if d == 0 {
		goto a
	}
	if d != 97 {
		goto q
	}
	E = 1
r:
	if E == 0 {
		f = h
		goto c
	}
	k = 25354928
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if e == 0 {
		goto b
	}
	if e != 97 {
		goto t
	}
	L = 1
u:
	f = L
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
i:
	f = 1
	goto c
j:
	m.StepsLeft = b - 1
	T = Fn1084(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		n = U
		goto k
	}
	f = 0
	goto c
l:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if ac&2 != 0 {
		goto v
	}
	s = i
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(s) | -498216206336
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+736))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	t = 8
	m.StepsLeft = b - 1
	u = Fn6838(m, l0, l1, c+28, c+t, t)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if u != 0 {
		goto x
	}
y:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	w = u
	goto m
v:
	q = *(*int32)(unsafe.Add(a, uint32(p)+840))
	if q != 0 {
		goto z
	}
	r = i
A:
	s = r
	goto w
z:
	r = q
	goto A
x:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(g+15))) = uint8(v)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	*(*uint8)(unsafe.Add(a, uint32(al)+1036)) = uint8(v)
	goto y
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+736))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x == as {
		goto B
	}
	y = x
C:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(av+y<<2))) = ar
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aw + 1
	goto o
B:
	m.StepsLeft = b - 1
	at = Fn1084(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		f = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = au
	goto C
D:
	m.StepsLeft = b - 1
	Fn10874(m, d, 97)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto D
a:
	j = j + 8
	goto p
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aP+F<<2))) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aQ + 1
	goto a
F:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = aO
	goto d
q:
	if 97 <= uint32(d) {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+d<<3)))
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn6631(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[5])))
	if z == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != 0 {
		goto G
	}
H:
	if d != 47 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+43)))
	if aG != 1 {
		goto a
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+45)))
	if aK == 0 {
		goto I
	}
J:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if D != aM {
		F = D
		goto d
	}
	m.StepsLeft = b - 1
	aN = Fn1084(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto F
	}
	E = 0
	goto r
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+28)))
	if aB&128 != 0 {
		goto a
	}
	goto H
I:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+1900))
	if C == aL {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn10874(m, e, 97)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto K
b:
	k = k + 8
	goto s
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(a9+N<<2))) = J
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ba + 1
	goto b
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = a8
	goto f
t:
	if 97 <= uint32(e) {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e<<3)))
	if aT != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn6631(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[5])))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H != 0 {
		goto N
	}
O:
	if e != 47 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+43)))
	if a0 != 1 {
		goto b
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(I+a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+45)))
	if a4 == 0 {
		goto P
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if K != a6 {
		N = K
		goto f
	}
	m.StepsLeft = b - 1
	a7 = Fn1084(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto M
	}
	L = 0
	goto u
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+28)))
	if aV&128 != 0 {
		goto b
	}
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+1900))
	if J == a5 {
		goto b
	}
	goto h
	goto h
}
func Fn1136(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, r, s, t, h, i, u, n, v, w, x, o, y, z, d int32
	var p, e, j, A, B, C, k, l, D, q, E, F, G, H, I, b int32
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if r&16 == 0 {
		b = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s&4 != 0 {
		b = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(25493792 <= uint32(h))&base.B2i32(uint32(h) < 25494656) != 0 {
		b = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if n == 0 {
		b = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	x = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, w, 1, l0)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		b = f
		goto a
	}
b:
	o = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = 0
	e = base.B2i32(d != p)
	if d == p {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if A&16 == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if B&4 != 0 {
		b = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(25493792 <= uint32(k))&base.B2i32(uint32(k) < 25494656) != 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if D == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if q == 0 {
		b = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	G = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, F, 1, d)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		b = e
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H-12)))
	if I == 0 {
		o = d
		goto d
	}
	b = e
a:
	m.StepsLeft = c
	return b
}
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, Q, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 500, c+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 4
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1237(m, l0, c+28, c+4, c+19)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, Q, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 502, c+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 4
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1244(m, l0, c+28, c+4, c+18)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, Q, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 503, c+4)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 4
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1249(m, l0, c+28, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q | -541165879296
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 518, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1281(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 519, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1284(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, 520, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1287(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn1394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, e, f, j, p, g, q, k, r, s, t, l, u, h, i int32
	var c int32
	var n int64
	o = m.G0
	d = o - 16
	m.G0 = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n&-4294967296 != -498216206336 {
		goto b
	}
	e = 1
	f = base.I32_wrap_i64(n)
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(g == 25515568)|base.B2i32(g == 25515592) != 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if q&48 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if u != 0 {
		c = e
		goto a
	}
b:
	h = 0
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == h {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	Fn11038(m, l0, 12, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	c = h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+132))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, k, f)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	c = e
	goto a
}
func Fn1439(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i int64
	var e, j, f, k, g, l, h, n, s, t, u, o, p, q, c, d int32
	var v, w, x, y, z, A, B, C, D, E, F, G, r int32
	_, _, _, _, _ = u, x, A, D, G
	i = *(*int64)(unsafe.Add(b, uint32(l1+32)))
	if i&-4294967296 == -523986010112 {
	} else {
		e = base.I32_wrap_i64(i)
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(e)+4))
			if j == 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(e)))
				k = j << 2
				g = k - 4
				l = 12
				if g&l != l {
					h = f
					n = 0 - (int32(uint32(g)>>2)+1)&3
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						s = *(*int32)(unsafe.Add(b, uint32(l0)))
						t = *(*int32)(unsafe.Add(b, uint32(s)+12))
						m.StepsLeft = a - 1
						u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 8413418)
						b = m.M
						a = m.StepsLeft
						o = h + 4
						p = n + 1
						if p != 0 {
							h = o
							n = p
							continue
						}
						break
						break
					}
					q = o
				} else {
					q = f
				}
				if uint32(g) < 12 {
				} else {
					c = q
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						d = 8413418
						v = *(*int32)(unsafe.Add(b, uint32(l0)))
						w = *(*int32)(unsafe.Add(b, uint32(v)+12))
						m.StepsLeft = a - 1
						x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, d)
						b = m.M
						a = m.StepsLeft
						y = *(*int32)(unsafe.Add(b, uint32(l0)))
						z = *(*int32)(unsafe.Add(b, uint32(y)+12))
						m.StepsLeft = a - 1
						A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, d)
						b = m.M
						a = m.StepsLeft
						B = *(*int32)(unsafe.Add(b, uint32(l0)))
						C = *(*int32)(unsafe.Add(b, uint32(B)+12))
						m.StepsLeft = a - 1
						D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, d)
						b = m.M
						a = m.StepsLeft
						E = *(*int32)(unsafe.Add(b, uint32(l0)))
						F = *(*int32)(unsafe.Add(b, uint32(E)+12))
						m.StepsLeft = a - 1
						G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, d)
						b = m.M
						a = m.StepsLeft
						r = c + 16
						if r != f+k {
							c = r
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, f, C, D, E, p, F, G, H, g, I, J, K, L, N int32
	var q, i, O, P, Q, r, j, R, S, T, s, U, c, V, t, u int32
	var W, X, v, k, w, Y, x, Z, aa, ab, ac, e, y, z, h, l int32
	var ad, ae, af int32
	var n, ag, A, o int64
	_, _, _ = G, J, ad
	B = m.G0
	d = B - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	q = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(n)
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25377296 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if S&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn5044(m, l0, 801, 804, d+12)
	a = m.M
	b = m.StepsLeft
	h = T
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		goto h
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
e:
	C = 8506844
	D = 8449631
	E = d + 24
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(p) {
		goto j
	}
k:
	G = 4
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = H + p*40
	I = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(D))
	J = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(E))
	K = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(I))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	N = L + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(N))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
d:
	s = d + 12
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V - 16
	A = *(*int64)(unsafe.Add(a, uint32(t)))
	if A&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, t, 25355324)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	h = 0
	goto b
g:
	if l1 != 0 {
		goto n
	}
	r = 8637704
o:
	m.StepsLeft = b - 1
	j = Fn1604(m, i, l0, r, d+31)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		h = j
		goto b
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag | -515396075520
	h = j
	goto b
n:
	r = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	w = Fn5683(m, l0, u, c+28)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto q
	}
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	u = base.I32_wrap_i64(A)
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(v == 25515568)|base.B2i32(v == 25515592) != 0 {
		goto p
	}
	goto m
q:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	o = *(*int64)(unsafe.Add(a, uint32(Y-8)))
	if 18446743528248705024 <= uint64(o) {
		goto s
	}
	x = 0
t:
	switch x {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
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
	x = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
h:
	ad = 8
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	af = ae - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(af))
	goto i
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, f, C, D, E, p, F, G, H, g, I, J, K, L, N int32
	var q, i, O, P, Q, r, j, R, S, T, s, U, c, V, t, u int32
	var W, X, v, k, w, Y, x, Z, aa, ab, ac, e, y, z, h, l int32
	var ad, ae, af int32
	var n, ag, A, o int64
	_, _, _ = G, J, ad
	B = m.G0
	d = B - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	q = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(n)
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25377296 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if S&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn5044(m, l0, 801, 806, d+12)
	a = m.M
	b = m.StepsLeft
	h = T
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		goto h
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
e:
	C = 8506844
	D = 8502333
	E = d + 24
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(p) {
		goto j
	}
k:
	G = 4
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = H + p*40
	I = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(D))
	J = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(E))
	K = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(I))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	N = L + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(N))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
d:
	s = d + 12
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V - 16
	A = *(*int64)(unsafe.Add(a, uint32(t)))
	if A&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, t, 25355324)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	h = 0
	goto b
g:
	if l1 != 0 {
		goto n
	}
	r = 8637704
o:
	m.StepsLeft = b - 1
	j = Fn1610(m, i, l0, r, d+31)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		h = j
		goto b
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag | -515396075520
	h = j
	goto b
n:
	r = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	w = Fn5683(m, l0, u, c+28)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto q
	}
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	u = base.I32_wrap_i64(A)
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(v == 25515568)|base.B2i32(v == 25515592) != 0 {
		goto p
	}
	goto m
q:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	o = *(*int64)(unsafe.Add(a, uint32(Y-8)))
	if 18446743528248705024 <= uint64(o) {
		goto s
	}
	x = 0
t:
	switch x {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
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
	x = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
h:
	ad = 8
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	af = ae - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(af))
	goto i
}
func Fn1643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, f, C, D, E, p, F, G, H, g, I, J, K, L, N int32
	var q, i, O, P, Q, r, j, R, S, T, s, U, c, V, t, u int32
	var W, X, v, k, w, Y, x, Z, aa, ab, ac, e, y, z, h, l int32
	var ad, ae, af int32
	var n, ag, A, o int64
	_, _, _ = G, J, ad
	B = m.G0
	d = B - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	q = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(n)
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25377320 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if S&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn5044(m, l0, 814, 816, d+12)
	a = m.M
	b = m.StepsLeft
	h = T
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		goto h
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
e:
	C = 8506455
	D = 8449631
	E = d + 24
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(p) {
		goto j
	}
k:
	G = 4
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = H + p*40
	I = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(D))
	J = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(E))
	K = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(I))
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	N = L + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(N))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
d:
	s = d + 12
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V - 16
	A = *(*int64)(unsafe.Add(a, uint32(t)))
	if A&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, t, 25355324)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	h = 0
	goto b
g:
	if l1 != 0 {
		goto n
	}
	r = 8637704
o:
	m.StepsLeft = b - 1
	j = Fn1644(m, i, l0, r, d+31)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		h = j
		goto b
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag | -515396075520
	h = j
	goto b
n:
	r = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	w = Fn5683(m, l0, u, c+28)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto q
	}
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	u = base.I32_wrap_i64(A)
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(v == 25515568)|base.B2i32(v == 25515592) != 0 {
		goto p
	}
	goto m
q:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	o = *(*int64)(unsafe.Add(a, uint32(Y-8)))
	if 18446743528248705024 <= uint64(o) {
		goto s
	}
	x = 0
t:
	switch x {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = w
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
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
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
	x = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
h:
	ad = 8
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	af = ae - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(af))
	goto i
}
func Fn1696(m *base.Module, l0 float64) float64 {
	var f int64
	var g, d, h, i, l int32
	var e, b, a, j, c, k float64
	f = base.I64_reinterpret_f64(l0)
	g = base.I32_wrap_i64(int64(uint64(f) >> 32))
	d = g & 2147483647
	if 2146435072 <= uint32(d) {
		goto b
	}
	if uint32(d) <= 1048575 {
		goto c
	}
	h = d
	i = 715094163
d:
	l = base.I32_div_u_s(h, int32(3))
	e = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+i|g&-2147483648) << 32)
	b = base.F64_mul(base.F64_mul(e, e), base.F64_div(e, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), e))&-1073741824 + 2147483648)
	j = base.F64_div(l0, base.F64_mul(a, a))
	c = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(j, a), base.F64_add(base.F64_add(a, a), j)), a), a)
a:
	if base.F64_ne(c, c) != 0 {
		goto e
	}
	k = c
f:
	return k
b:
	c = base.F64_add(l0, l0)
	goto a
c:
	if d|base.I32_wrap_i64(f) == 0 {
		c = l0
		goto a
	}
	h = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16))))>>32)) & 2147483647
	i = 696219795
	goto d
e:
	k = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
}
func Fn1808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var s, d, t, f, g, e int32
	var h, i, j, k, l, n, o, p, q int64
	var a, r float64
	s = m.G0
	d = s - 16
	m.G0 = d
	h = *(*int64)(unsafe.Add(c, uint32(l1)))
	i = h & -4294967296
	if i == -498216206336 {
		goto b
	}
	k = h
	l = i
c:
	if base.B2i32(l == -493921239040)|base.B2i32(uint64(k) < 18446743536838639616) != 0 {
		e = 1
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn1672(m, l0, l1, d+8)
	c = m.M
	b = m.StepsLeft
	if f == 0 {
		e = f
		goto a
	}
	a = *(*float64)(unsafe.Add(c, uint32(d)+8))
	n = base.I64_reinterpret_f64(a)
	o = n & 9223372036854775807
	p = 9218868437227405312
	g = 0
	if base.B2i32(n == int64(-9223372036854775807-1))|base.B2i32(o == p)|base.B2i32(uint64(p) < uint64(o))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == g)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == g)|base.F64_ne(a, base.F64_trunc(a))) == g {
		goto d
	}
	if base.F64_ne(a, a) != 0 {
		goto e
	}
	r = a
f:
	q = base.I64_reinterpret_f64(r)
g:
	*(*int64)(unsafe.Add(c, uint32(l1))) = q
	e = f
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	t = Fn6869(m, l0, 4, l1)
	c = m.M
	b = m.StepsLeft
	if t == 0 {
		e = 0
		goto a
	}
	j = *(*int64)(unsafe.Add(c, uint32(l1)))
	k = j
	l = j & -4294967296
	goto c
d:
	q = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	goto g
e:
	r = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
}
func Fn1821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, k, l, n, o, f, p, q, r, s, t, g, h, i, j int32
	var c, u, v, w, x, y, z, A, B int32
	var C int64
	e = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if k == 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r-d) <= 7 {
		goto b
	}
	g = d
c:
	h = g + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if uint32(d) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(d+8) {
		goto e
	}
	f = d
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f+p))) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + 8
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	n = Fn1105(m, e, 8)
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
	s = Fn1106(m, e, 8)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = t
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
	c = d<<1 + j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(B)
	m.StepsLeft = b
	return 1
g:
	j = i
	goto h
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, g, h, o, B, p, c, e, C, q, i, j, r, D, s int32
	var t, u, k, v, E, w, x, F, y, G, H, I, z, l int32
	var n, f int64
	A = m.G0
	d = A - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1 == 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	o = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = o
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B&16 == o {
		goto e
	}
	c = h
f:
	n = -536870912002
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 256 < uint32(e) {
		f = n
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q&64 != 0 {
		goto g
	}
	i = C
h:
	if q&1024 != 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
k:
	x = 0
l:
	if x != 0 {
		f = n
		goto a
	}
m:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if F&16 == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	I = Fn2007(m, g, c, 0)
	b = m.M
	a = m.StepsLeft
	z = I
o:
	f = base.I64_extend_i32_u(z) | -541165879296
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = f
	l = 1
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return l
e:
	m.StepsLeft = a - 1
	p = Fn5955(m, h, l0)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		l = 0
		goto b
	}
	c = p
	goto f
g:
	i = c + 8
	goto h
i:
	if e != 0 {
		goto p
	}
q:
	u = 0
r:
	if u == 0 {
		goto m
	}
	f = n
	goto a
p:
	j = i
	r = e
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch D - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		u = 1
		goto r
	default:
	}
	s = 1
	t = r - s
	if t != 0 {
		j = j + s
		r = t
		goto s
	}
	goto q
j:
	k = i
	v = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	switch E - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		x = 1
		goto l
	default:
	}
	w = v - 1
	if w != 0 {
		k = k + 2
		v = w
		goto t
	}
	goto k
n:
	y = 0
	m.StepsLeft = a - 1
	G = Fn2014(m, l0, g, c, d+12)
	b = m.M
	a = m.StepsLeft
	if G == y {
		l = y
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = H
	goto o
}
func Fn2197(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, n, f, g, o, p, h, q, i, j, k, l, r, s int32
	var t, u int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != l0+12 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1061(m, 128)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	j = Fn1061(m, i<<3)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a
	return 1
i:
	h = 1
	q = d << 4
	i = d<<(uint(h)%32) | base.B2i32(7 < uint32(h<<(uint(0-base.I32_clz(q-h))%32)-q))
	goto a
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		i = 1
		goto a
	}
	if uint32(d) <= 134217727 {
		goto i
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	f = e
	g = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(f))) = t
	o = 8
	p = g + o
	if uint32(p) < uint32(c+n<<3) {
		f = f + o
		g = p
		goto j
	}
	goto f
g:
	m.StepsLeft = a
	return 0
h:
	k = c
	l = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(l))) = u
	r = 8
	s = k + r
	if uint32(s) < uint32(c+d<<3) {
		k = s
		l = l + r
		goto k
	}
	goto b
	goto b
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, o, e, h, C, D, E, i, j, F, G, H, p, k, I, J int32
	var K, q, L, c, N, r, s, O, P, t, l, u, Q, v, R, S int32
	var T, U, d, w, x, f int32
	var g, y, V, z, A, n int64
	B = m.G0
	o = 16
	e = B - o
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + o
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(g == -506806140923))
	y = g & -4294967296
	if y != -485331304448 {
		goto e
	}
	z = g
f:
	i = 1
	j = base.I32_wrap_i64(z)
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if H == i {
		goto g
	}
	p = F
h:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	f = i
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	q = e + 4
	L = m.G0
	c = L - 32
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 16
	A = *(*int64)(unsafe.Add(a, uint32(r)))
	if A&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	l = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	f = 0
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if J&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn5044(m, l0, 1296, 1297, e+4)
	a = m.M
	b = m.StepsLeft
	f = K
	goto b
e:
	if y != -498216206336 {
		goto d
	}
	h = base.I32_wrap_i64(g)
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 25394840 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(h+16)))
	z = V
	goto f
g:
	p = j
	goto h
i:
	m.StepsLeft = b - 1
	Fn3402(m, l0, k)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(k) | -489626271744
	f = i
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, c+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	if w == x {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	s = base.I32_wrap_i64(A)
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto m
	}
	goto k
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	n = *(*int64)(unsafe.Add(a, uint32(Q-8)))
	if 18446743528248705024 <= uint64(n) {
		goto p
	}
	v = 0
q:
	switch v {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto o
t:
	d = 8477382
	goto a
u:
	d = 8534366
	goto a
v:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto a
w:
	d = 8411591
	goto a
y:
	d = 8479425
	goto a
x:
	d = 8493787
	goto a
r:
	d = 8480040
	goto a
s:
	d = 8529440
	goto a
p:
	v = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto q
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, f, z, A, B, C, l, n, o, D, E, F, G, H int32
	var p, I, d, J, q, r, K, L, s, g, t, N, u, O, P, Q int32
	var R, e, v, w, h int32
	var i, S, x, j int64
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	k = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 25394792 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 1301, 1305, c+8)
	a = m.M
	b = m.StepsLeft
	h = H
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	p = c + 8
	I = m.G0
	d = I - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	if l1 != 0 {
		goto h
	}
	l = 8637704
i:
	if uint32(l1) <= 1 {
		goto j
	}
	n = l2 + 24
k:
	m.StepsLeft = b - 1
	o = Fn2370(m, l0, c+28, l, n)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	h = o
	goto d
h:
	l = k
	goto i
j:
	n = 8637704
	goto k
l:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	r = base.I32_wrap_i64(x)
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(j) {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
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
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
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
	u = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto r
}
func Fn2450(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var d, i, j, f, k, c, s, t, u, v, l, w, n, x, y, z int32
	var A, e, o, p, g, q, B, r, C, D, E int32
	_, _, _, _, _ = v, y, z, D, E
	h = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if h&-4294967296 == -523986010112 {
		goto a
	}
	d = base.I32_wrap_i64(h)
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto c
	}
	j = i
	f = d + 16
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c != 0 {
		goto e
	}
	e = j
f:
	o = k + 1
	if uint32(o) < uint32(e) {
		j = e
		f = f + 4
		k = o
		goto d
	}
	p = e<<2 + 16
	if p == 0 {
		goto b
	}
	g = p
g:
	q = l1 & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 5 {
		goto h
	}
i:
	E = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(g)))
b:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	g = 16
	goto g
e:
	m.StepsLeft = b - 1
	Fn2451(m, c, l0)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	l = s & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = A
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 5 {
		goto l
	}
m:
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(int32(20))))
	goto k
l:
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+56)), base.Ui32(int32(20))))
	goto m
h:
	D = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(g)))
	goto i
}
func Fn2451(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, i, u, v, w, j, x, y, z, A, K, L, N, O, f int32
	var d, n, k, B, o, P, Q, R, S, T, U, V, W, X, Y, C int32
	var p, D, g, Z, aa, e, q, l, E, r, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, F, s, G, h, al, am, H, an, I, ao, ap, aq int32
	var J int32
	_, _ = ap, aq
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	c = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = i
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = w
k:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
o:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	O = m.G0
	f = O - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	n = c + 12
	k = d & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto p
	}
	g = B
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if Z != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if n == aa {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1413(m, g+128, f+8)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto b
	}
	q = c + 4
	l = e & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E == 0 {
		goto s
	}
	h = E
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if al != 1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if q == am {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, h+128, f+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	H = N & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if an == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		c = J
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = j
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = z
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(k)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if P == 0 {
		goto a
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		p = d
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if R == 1 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, W, d, Y)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == 0 {
		goto a
	}
	p = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if D == 0 {
		goto a
	}
	g = D
	goto q
x:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
		p = d
		goto c
	}
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
s:
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		s = e
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ad == 1 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, e, ak)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F == 0 {
		goto b
	}
	s = F
d:
	G = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if G == 0 {
		goto b
	}
	h = G
	goto t
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		s = e
		goto d
	}
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto b
v:
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ao == 5 {
		goto B
	}
C:
	aq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+48)), base.Ui32(int32(32))))
	goto w
B:
	ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+56)), base.Ui32(int32(32))))
	goto C
}
func Fn2476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aQ, aa, f, ab, ac, ad, j, o, s, aR, aS, aT, ae, t int32
	var aU, u, I, p, i, v, aV, aW, J, K, aX, aY, w, aZ, x, a0 int32
	var y, L, k, z, a1, N, O, af, ag, P, ah, ai, A, B, a2, e int32
	var C, a3, aj, a4, a5, a6, a7, a8, a9, ak, ba, al, am, an, bb, bc int32
	var ao, bd, ap, aq, be, ar, bf, bg, bh, D, bi, c, as, Q, R, at int32
	var bj, g, E, au, bk, bl, bm, bn, bo, av, bp, aw, ax, ay, bq, br int32
	var az, bs, aA, aB, S, bt, aC, q, bu, bv, bw, T, aD, U, bx, by int32
	var bz, V, bA, bB, F, bC, bD, aE, bE, bF, l, bG, bH, bI, bJ, G int32
	var bK, d, aF, W, X, aG, bL, h, H, aH, bM, bN, bO, bP, bQ, aI int32
	var bR, aJ, aK, aL, bS, bT, aM, bU, aN, aO, Y, bV, aP, r, bW, bX int32
	var bY int32
	_, _, _, _ = aT, aX, aY, a1
	n = l1 & -4
	switch l1&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	l = bw
d:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	bK = m.G0
	d = bK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G == 0 {
		goto a
	}
	aF = G & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(aF)))
	if W != 0 {
		goto l
	}
	h = G
	H = aF
m:
	aH = *(*int32)(unsafe.Add(a, uint32(H)+32))
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if bM != 0 {
		goto n
	}
	aI = H - -64
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(h)>>6)&16380-256)))))
	aJ = int32(uint32(h) >> 3)
	if int32(uint32(bR)>>(uint(aJ)%32))&1 != 0 {
		goto a
	}
	aK = 1
	aL = aJ&131071 + aK
	bS = 0
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(aL)>>3)&32764-256)))))
	if int32(uint32(bT)>>(uint(aL)%32))&aK == bS {
		goto a
	}
	aM = 7
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[7])))
	if uint32(aM) <= uint32(aN) {
		goto o
	}
	aO = aN
p:
	m.StepsLeft = b - 1
	Fn3593(m, h|aO)
	a = m.M
	b = m.StepsLeft
a:
	Y = d + 4
	m.StepsLeft = b - 1
	bV = Fn2477(m, l0+16, Y)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(aP&-1048576)))
	if r == 0 {
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	if bW != 1 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if Y == bX {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, r+128, d+12)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = d + 16
	if bV == 0 {
		goto r
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	m.StepsLeft = b
	return base.B2i32(bY&8 == 0)
j:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	l = bF
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(n)+60))
	aD = T & 3
	if 2 <= uint32(aD) {
		goto s
	}
	V = T & -4
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if bA&1 != 0 {
		goto t
	}
	F = V
u:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bC&1 != 0 {
		goto v
	}
	aE = F
w:
	bE = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	l = bE
	goto d
k:
	Z = 0
	aQ = m.G0
	aa = 32
	f = aQ - aa
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	ac = n + aa
	m.StepsLeft = b - 1
	ad = Fn7352(m, ab, f+8)
	a = m.M
	b = m.StepsLeft
	if ad == Z {
		A = ac
		goto h
	}
	j = ab
	o = ad
	s = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+24)))
	if uint32((aS-1)&255) < 2 {
		A = s
		goto h
	}
	aT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+280)), base.Ui32(int32(1))))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+276))))
	t = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if t != 0 {
		goto y
	}
z:
	aX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+280)), base.Ui32(int32(1))))
f:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn7352(m, ah, f+8)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		j = ah
		o = ai
		s = P
		goto x
	}
	A = P
h:
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.G0 = f + 32
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if a2 == 0 {
		goto A
	}
	e = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if e == 0 {
		goto c
	}
	C = e & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if a4 != 0 {
		goto B
	}
	ak = C - -64
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(e)>>6)&16380-256)))))
	al = int32(uint32(e) >> 3)
	if int32(uint32(ba)>>(uint(al)%32))&1 != 0 {
		goto c
	}
	am = 1
	an = al&131071 + am
	bb = 0
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(an)>>3)&32764-256)))))
	if int32(uint32(bc)>>(uint(an)%32))&am == bb {
		goto c
	}
	ao = 7
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[7])))
	if uint32(ao) <= uint32(ap) {
		goto C
	}
	aq = ap
D:
	m.StepsLeft = b - 1
	Fn3593(m, e|aq)
	a = m.M
	b = m.StepsLeft
c:
	be = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ar = be
E:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	bi = m.G0
	c = bi - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if D == 0 {
		goto b
	}
	as = D & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	if Q != 0 {
		goto F
	}
	g = D
	E = as
G:
	au = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if bk != 0 {
		goto H
	}
	av = E - -64
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(g)>>6)&16380-256)))))
	aw = int32(uint32(g) >> 3)
	if int32(uint32(bp)>>(uint(aw)%32))&1 != 0 {
		goto b
	}
	ax = 1
	ay = aw&131071 + ax
	bq = 0
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(ay)>>3)&32764-256)))))
	if int32(uint32(br)>>(uint(ay)%32))&ax == bq {
		goto b
	}
	az = 7
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[7])))
	if uint32(az) <= uint32(aA) {
		goto I
	}
	aB = aA
J:
	m.StepsLeft = b - 1
	Fn3593(m, g|aB)
	a = m.M
	b = m.StepsLeft
b:
	S = c + 4
	m.StepsLeft = b - 1
	bt = Fn2477(m, l0+16, S)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(aC&-1048576)))
	if q == 0 {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	if bu != 1 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if S == bv {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, c+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
L:
	m.StepsLeft = b - 1
	Fn10874(m, k, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, p, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+280)), base.Ui32(int32(1))))
	w = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if w == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = j - aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+128))
	y = 0
	L = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(L-y)>>1) + y
	if uint32(w) <= uint32(k) {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(a0+k<<2)))
	if z != x {
		goto P
	}
	af = 12
	m.StepsLeft = b - 1
	Fn7090(m, f+af, i+104, k, i+84)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if uint32(af) < uint32(ag) {
		goto f
	}
	if int32(1)<<(uint(ag)%32)&4246 != 0 {
		A = s
		goto h
	}
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = 0
	I = t
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(uint32(I-u)>>1) + u
	if uint32(t) <= uint32(p) {
		goto M
	}
	i = *(*int32)(unsafe.Add(a, uint32(aU+p<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aV = base.B2i32(uint32(j) < uint32(v))
	if aV == 0 {
		goto R
	}
S:
	if uint32(j) < uint32(v) {
		goto T
	}
	J = I
U:
	if uint32(j) < uint32(v) {
		goto V
	}
	K = p + 1
W:
	if J != K {
		u = K
		I = J
		goto Q
	}
	goto z
R:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(j) < uint32(v+aW) {
		goto N
	}
	goto S
T:
	J = p
	goto U
V:
	K = u
	goto W
P:
	a1 = base.B2i32(uint32(x) < uint32(z))
	if uint32(x) < uint32(z) {
		goto X
	}
	N = L
Y:
	if uint32(x) < uint32(z) {
		goto Z
	}
	O = k + 1
aa:
	if N != O {
		y = O
		L = N
		goto O
	}
	goto f
X:
	N = k
	goto Y
Z:
	O = y
	goto aa
A:
	m.StepsLeft = b
	return 0
B:
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, a6, e, a8)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ar = a9
	goto E
C:
	aq = ao
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4
	m.StepsLeft = b - 1
	Fn1422(m, Q, Q+128, c+8, 20)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R == 0 {
		goto b
	}
	at = R & -1048576
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if bj != 0 {
		goto b
	}
	g = R
	E = at
	goto G
H:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bl)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bm, g, bo)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	aB = az
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto g
ab:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aD == 3 {
		goto ab
	}
	U = T & -4
	bx = 0
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if by&1 == bx {
		l = U
		goto d
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	l = bz & -8
	goto d
t:
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	F = bB & -8
	goto u
v:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	aE = bD & -8
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 4
	m.StepsLeft = b - 1
	Fn1422(m, W, W+128, d+8, 20)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto a
	}
	aG = X & -1048576
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bL != 0 {
		goto a
	}
	h = X
	H = aG
	goto m
n:
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bN)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bO, h, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	aO = aM
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	goto e
r:
	m.StepsLeft = b
	return 0
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, e, r, K, h, aN, aO, c, aP, i, L, s, N, l, O, P int32
	var Q, R, t, S, T, U, aQ, V, W, X, Y, Z, u, v, w, aa int32
	var aR, ab, ac, ad, x, y, ae, aS, aT, af, ag, aU, aV, n, aW, z int32
	var f, aX, g, ah, aY, ai, o, aj, aZ, A, ak, a0, al, am, an, a1 int32
	var B, ao, a2, ap, aq, a3, a4, a5, a6, a7, a8, C, j, a9, ba, d int32
	var bb, k, ar, D, as, p, at, au, av, aw, E, ax, ay, az, bc, aA int32
	var aB, aC, aD, aE, F, G, H, aF, bd, aG, aH, aI, I, J, aJ, be int32
	var bf, aK, aL, bg, bh, q, bi int32
	_, _ = aW, bi
	aM = m.G0
	e = aM - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if r != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	C = a8
g:
	if C == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if a9 != 1 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if l0 == ba {
		goto h
	}
	d = j + 128
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = -2
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	as = D * -480352335
	if uint32(as) <= 1 {
		goto i
	}
	p = as & ar
j:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = int32(uint32(p) >> (uint(at) % 32))
	av = au << 2
	aw = k + av
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	if E == 0 {
		goto a
	}
	ax = 32 - at
	if k != 0 {
		goto k
	}
	ay = 0
l:
	az = k + ay<<2
	if p == E&-2 {
		goto m
	}
n:
	aA = -1
	aB = int32(int64(aA<<(uint(ax)%32)) ^ int64(aA))
	aC = aB & (au + 1)
	aD = k + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		goto a
	}
	F = 2
	G = aE
	H = aC
	aF = aD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == G&-2 {
		goto p
	}
q:
	aG = (F + H) & aB
	aH = k + aG<<2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		F = F + 1
		G = aI
		H = aG
		aF = aH
		goto o
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	K = r & -1048576
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aN != 1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if l1 == aO {
		goto r
	}
	c = h + 128
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = -2
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = s * -480352335
	if uint32(N) <= 1 {
		goto s
	}
	l = N & L
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(uint32(l) >> (uint(O) % 32))
	Q = P << 2
	R = i + Q
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	if t == 0 {
		goto b
	}
	S = 32 - O
	if i != 0 {
		goto u
	}
	T = 0
v:
	U = i + T<<2
	if l == t&-2 {
		goto w
	}
x:
	V = -1
	W = int32(int64(V<<(uint(S)%32)) ^ int64(V))
	X = W & (P + 1)
	Y = i + X<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto b
	}
	u = 2
	v = Z
	w = X
	aa = Y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v&-2 {
		goto z
	}
A:
	ab = (u + w) & W
	ac = i + ab<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		u = u + 1
		v = ad
		w = ab
		aa = ac
		goto y
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	if f == 0 {
		C = z
		goto g
	}
	if z != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	g = f + 128
	ah = e + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aY != 1 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+256))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aj != 0 {
		goto D
	}
E:
	an = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if an != 0 {
		goto F
	}
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if a3 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(a6) < uint32(a7) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto b
s:
	l = L
	goto t
u:
	T = int32(1) << (uint(S) % 32)
	goto v
d:
	if uint32(x) < 2 {
		goto b
	}
	if x&1 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
K:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = 1
	ag = aT - af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 0 {
		goto L
	}
	n = 0
M:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ag)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn1135(m, c, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+U)))
	if aQ == s {
		x = t
		y = R
		goto d
	}
	goto x
z:
	aR = *(*int32)(unsafe.Add(a, uint32(U+w<<2)))
	if aR == s {
		x = v
		y = aa
		goto d
	}
	goto A
J:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS + ae
	goto K
L:
	n = af << (uint(32-aU) % 32)
	goto M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if aX != 0 {
		goto a
	}
	goto C
N:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	A = aZ
	ak = aj << 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(ai-a0) <= 1048575 {
		goto c
	}
	al = 4
	am = ak - al
	if am != 0 {
		A = A + al
		ak = am
		goto O
	}
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+80))
	B = a1
	ao = an << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ai-a2) <= 1048575 {
		goto c
	}
	ap = 4
	aq = ao - ap
	if aq != 0 {
		B = B + ap
		ao = aq
		goto P
	}
	goto G
H:
	m.StepsLeft = b - 1
	a4 = Fn1535(m, g, f+156)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto N
	}
	goto I
h:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto a
i:
	p = ar
	goto j
k:
	ay = int32(1) << (uint(ax) % 32)
	goto l
e:
	if uint32(I) < 2 {
		goto a
	}
	if I&1 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
R:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = 1
	aL = bf - aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 0 {
		goto S
	}
	q = 0
T:
	if base.B2i32(uint32(q) < 5)|base.B2i32(uint32(int32(uint32(q)>>2)) < uint32(aL)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bi = Fn1135(m, d, int32(uint32(q)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
m:
	bc = *(*int32)(unsafe.Add(a, uint32(av+az)))
	if bc == D {
		I = E
		J = aw
		goto e
	}
	goto n
p:
	bd = *(*int32)(unsafe.Add(a, uint32(az+H<<2)))
	if bd == D {
		I = G
		J = aF
		goto e
	}
	goto q
Q:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be + aJ
	goto R
S:
	q = aK << (uint(32-bg) % 32)
	goto T
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, g, p, h, q, r, e, s, t, f, i, j, k, u, v int32
	var l, w, x, c, y, z, A, n int32
	var B, C int64
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o + g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (p - g) & 3
	m.StepsLeft = b - 1
	h = Fn2649(m, l0, d, l1, g, d, l2)
	a = m.M
	b = m.StepsLeft
	if h == d {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		n = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = *(*int64)(unsafe.Add(a, uint32(l0+r<<5+628)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(s) <= 19 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = (0-i)&7 + i
	k = j + 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(u) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	if j != 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b - 1
	v = Fn2611(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = v
e:
	if l != 0 {
		c = l
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(x)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return n
c:
	y = 1002
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	A = z & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = B&-4294967296 | C
	n = c
	goto a
d:
	m.StepsLeft = b - 1
	t = Fn2612(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = t
	goto e
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, e, f, g, h, l, n, i, o, p, b, q, r, s int32
	var t, u, v int32
	var w, x, y int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(j) <= 23 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 24
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(l) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	n = Fn2611(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = n
d:
	if i != 0 {
		b = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(p)
	b = 0
b:
	if l2 != 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	t = 1070
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	v = u & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(v)
	y = *(*int64)(unsafe.Add(a, uint32(l3)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn2612(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = k
	goto d
e:
	if b != 0 {
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
		x = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
		q = 1070
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(q)
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		s = r & 248
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(s)
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = w | x<<32
		goto g
	}
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c
	return 0
}
func Fn2768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, l, n, o, p, f, q, g, r, s, t, u, v, w, h int32
	var i, j, k, c, x, y, z, A, B, C, D int32
	e = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(u-d) <= 6 {
		goto b
	}
	h = d
c:
	i = h + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(d) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(d+7) {
		goto e
	}
	f = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+3))
	*(*int32)(unsafe.Add(a, uint32(g)+3)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + 7
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	o = Fn1105(m, e, 7)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = p
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn1106(m, e, 7)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = w
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto g
	}
	k = 2
h:
	c = d<<1 + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(D)
	m.StepsLeft = b
	return 1
g:
	k = j
	goto h
}
func Fn2796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, w, x, y, z, f, j, i, k, l, n, o, d, p int32
	var q, r, s, e, A, B, C, t, u, g int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	x = *(*int32)(unsafe.Add(b, uint32(l0+w<<5+628)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	m.StepsLeft = a - 1
	y = Fn2809(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	if y == h {
		g = h
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(z)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	o = 0
	d = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if int32(1)<<(uint(p)%32)&212480 != 0 {
		goto f
	}
	q = 0
g:
	if q == 0 {
		goto h
	}
	s = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if e == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if A != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if B != j {
		s = e
		goto i
	}
k:
	m.StepsLeft = a - 1
	C = Fn2784(m, l0)
	b = m.M
	a = m.StepsLeft
	g = C
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	u = 0
	m.StepsLeft = a - 1
	Fn2623(m, l0, x, 156, u)
	b = m.M
	a = m.StepsLeft
	g = u
	goto b
d:
	t = 0
	m.StepsLeft = a - 1
	Fn11114(m, l0, 238, t, 1)
	b = m.M
	a = m.StepsLeft
	g = t
	goto b
e:
	if f == 0 {
		goto a
	}
	i = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if int32(1)<<(uint(k)%32)&212480 != 0 {
		goto m
	}
	l = 0
n:
	if l != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if n != 0 {
		i = n
		goto l
	}
	goto a
m:
	l = base.B2i32(uint32(k) <= 17)
	goto n
f:
	q = base.B2i32(uint32(p) <= 17)
	goto g
h:
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r != 0 {
		d = r
		goto c
	}
	if o != 0 {
		goto d
	}
	goto a
j:
	o = 1
	d = e
	goto c
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, g, p, h, q, r, e, s, t, f, i, j, k, u, v int32
	var l, w, x, c, y, z, A, n int32
	var B, C int64
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o + g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (p - g) & 3
	m.StepsLeft = b - 1
	h = Fn2838(m, l0, d, l1, g, d, l2)
	a = m.M
	b = m.StepsLeft
	if h == d {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		n = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = *(*int64)(unsafe.Add(a, uint32(l0+r<<5+628)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(s) <= 19 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = (0-i)&7 + i
	k = j + 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(u) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	if j != 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b - 1
	v = Fn2611(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = v
e:
	if l != 0 {
		c = l
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(x)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return n
c:
	y = 1002
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	A = z & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = B&-4294967296 | C
	n = c
	goto a
d:
	m.StepsLeft = b - 1
	t = Fn2612(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = t
	goto e
}
func Fn2922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, w, x, y, z, f, j, i, k, l, n, o, d, p int32
	var q, r, s, e, A, B, C, t, u, g int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	x = *(*int32)(unsafe.Add(b, uint32(l0+w<<5+628)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	m.StepsLeft = a - 1
	y = Fn2933(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	if y == h {
		g = h
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(z)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	o = 0
	d = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if int32(1)<<(uint(p)%32)&212480 != 0 {
		goto f
	}
	q = 0
g:
	if q == 0 {
		goto h
	}
	s = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if e == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if A != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if B != j {
		s = e
		goto i
	}
k:
	m.StepsLeft = a - 1
	C = Fn2910(m, l0)
	b = m.M
	a = m.StepsLeft
	g = C
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	u = 0
	m.StepsLeft = a - 1
	Fn2623(m, l0, x, 156, u)
	b = m.M
	a = m.StepsLeft
	g = u
	goto b
d:
	t = 0
	m.StepsLeft = a - 1
	Fn11114(m, l0, 238, t, 1)
	b = m.M
	a = m.StepsLeft
	g = t
	goto b
e:
	if f == 0 {
		goto a
	}
	i = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if int32(1)<<(uint(k)%32)&212480 != 0 {
		goto m
	}
	l = 0
n:
	if l != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if n != 0 {
		i = n
		goto l
	}
	goto a
m:
	l = base.B2i32(uint32(k) <= 17)
	goto n
f:
	q = base.B2i32(uint32(p) <= 17)
	goto g
h:
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r != 0 {
		d = r
		goto c
	}
	if o != 0 {
		goto d
	}
	goto a
j:
	o = 1
	d = e
	goto c
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, c, p, A, B, C, D, E, q, h, F, G, H, I, i int32
	var r, s, t, J, j, f, K, L, k, N, l, u, v, d, n, w int32
	var x, O, P, Q, R, S, T, y, U, V, z, W, X, g int32
	e = l1
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = c + 5
	if p < o {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C-c) <= 4 {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	h = e << 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
	if F&1 != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(H+c))) = uint8(e)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != -1 {
		goto i
	}
	s = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c+I)+1)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	t = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	if 0 <= t {
		f = t
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(J+c)+1)))
	if uint32(e-131) < 3 {
		goto k
	}
	if e == 227 {
		f = j
		goto b
	}
	f = j + 2
b:
	K = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = K + (L - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	N = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(N) < uint32(k) {
		goto l
	}
m:
	l = 1
c:
	if l == 0 {
		g = o
		goto a
	}
	u = (e + 115) & 255
	if uint32(u) < 31 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if n != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = d
	x = d + 5
	if x < 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(R-d) <= 4 {
		goto s
	}
	y = x
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = 151
	*(*uint8)(unsafe.Add(a, uint32(U+d))) = uint8(V)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(W) < uint32(z) {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(X+d)+1)) = Q
	m.StepsLeft = b
	return 1
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return g
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+74)) = uint8(B)
	l = 0
	goto c
e:
	m.StepsLeft = b - 1
	D = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = E + 5
		goto f
	}
	l = 0
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = G + 1
	goto h
k:
	f = j + 3
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = i - c
	if base.B2i32(r < i) != base.B2i32(0 < c) {
		goto x
	}
	s = r
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = k
	goto m
n:
	v = 1
	if int32(base.Ui32(int32(1832390657))>>(uint(u)%32))&v != 0 {
		g = v
		goto a
	}
	goto o
p:
	w = n + 5
	if w < n {
		goto w
	}
	if d == w {
		g = 1
		goto a
	}
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	S = Fn11124(m, l0+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		g = 0
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = T + 5
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = z
	goto v
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, d, j, p, q, r, s, t, k, f, u, v, w, g int32
	var l, x, h, e, y, z, i, A int32
	c = l1
	n = l2
	o = l3
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = d + 3
	if j < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(r-d) <= 2 {
		goto c
	}
	k = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	f = c << 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))))
	if u&1 != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = w + d
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	l = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	if 0 <= l {
		e = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(x+d)+1)))
	if 3 <= uint32(c-131) {
		goto g
	}
	e = h + 3
a:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = y + (z - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(A) < uint32(i) {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(q)
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn11124(m, l0+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = t + 3
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = v + 1
	goto f
g:
	if c == 227 {
		e = h
		goto a
	}
	e = h + 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	goto i
}
func Fn3038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, x, y, z, h, o, A, B, i, p, C, j, k, l int32
	var q, D, r, s, E, F, n, t, G, u, H, v, w, I, J, K int32
	var c, L, N, d, O int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if uint32(e) < uint32(x) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	O = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = O
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	L = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = L
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(g)+80))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+e*20)+18)))
	if z&4 == 0 {
		goto e
	}
	i = g
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if uint32(C) <= uint32(p) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if uint32(q) <= uint32(j) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+104))
	r = 20
	s = *(*int32)(unsafe.Add(a, uint32(D+p*r)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l)+80))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+j*r)+18)))
	if F&4 != 0 {
		goto g
	}
	n = j - 1
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(t) <= uint32(n) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+n<<2)))))
	H = *(*int32)(unsafe.Add(a, uint32(u)+76))
	v = u
	w = H
h:
	if uint32(w) <= uint32(s) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+80))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I+s*20)+16)))
	m.StepsLeft = b
	return J
e:
	h = e - 1
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(o) <= uint32(h) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+h<<2)))))
	i = B
	goto f
g:
	v = l
	w = q
	goto h
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Y, c, Z, l, d, h, g, aa, ab, i, w, x, j, y, n int32
	var o, z, A, B, C, ac, D, E, F, G, p, q, r, H, ad, I int32
	var J, K, k, L, ae, N, O, P, Q, R, s, S, af, T, ag, U int32
	var ah, ai, V, aj, ak, t, W, al, am, an, ao, ap, X, aq, ar, as int32
	var u, v, at, e int32
	var au, av, aw int64
	f = 0
	Y = m.G0
	c = Y - 48
	m.G0 = c
	m.StepsLeft = b - 1
	Z = Fn3011(m, l0, 88, l2)
	a = m.M
	b = m.StepsLeft
	if Z == f {
		e = f
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	d = c + 32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if aa != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == 0 {
		goto b
	}
	k = g + 8
	L = K << 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == l1 {
		R = k
		s = l
		goto c
	}
	N = 16
	O = L - N
	if O != 0 {
		k = k + N
		L = O
		goto g
	}
b:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	U = 0
	if base.B2i32(ag == U)|base.B2i32(l1 == 536871015) == U {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ai != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, h, l0, l1)
	a = m.M
	b = m.StepsLeft
j:
	V = c + 4
	m.StepsLeft = b - 1
	aj = Fn3142(m, V)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn3143(m, V)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = t + 1
	if W < 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == an {
		goto l
	}
	X = W
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 226
	*(*uint8)(unsafe.Add(a, uint32(aq+t))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	u = 1
	v = as - u
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(v) <= uint32(at) {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = v
	e = u
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
c:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(S)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(S)
	if s != 0 {
		goto n
	}
	T = R
o:
	au = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	goto d
e:
	if uint32(P) < 2 {
		goto b
	}
	R = 0
	s = Q
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = -2
	x = l1 * -1640531527
	if uint32(x) <= 1 {
		goto p
	}
	j = x & w
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(uint32(j) >> (uint(y) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	if o == 0 {
		goto b
	}
	z = 32 - y
	if i != 0 {
		goto r
	}
	A = 0
s:
	B = i + A<<2
	if j == o&-2 {
		goto t
	}
u:
	D = -1
	E = int32(int64(D<<(uint(z)%32)) ^ int64(D))
	F = E & (n + 1)
	G = *(*int32)(unsafe.Add(a, uint32(i+F<<2)))
	if G == 0 {
		goto b
	}
	p = 2
	q = F
	r = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == r&-2 {
		goto w
	}
x:
	I = (p + q) & E
	J = *(*int32)(unsafe.Add(a, uint32(i+I<<2)))
	if J != 0 {
		p = p + 1
		q = I
		r = J
		goto v
	}
	goto b
p:
	j = w
	goto q
r:
	A = int32(1) << (uint(z) % 32)
	goto s
t:
	C = B + n<<4
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == ac {
		P = o
		Q = C
		goto e
	}
	goto u
w:
	H = B + q<<4
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if l1 == ad {
		P = r
		Q = H
		goto e
	}
	goto x
n:
	T = s
	goto o
h:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	av = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	goto d
i:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+74)) = uint8(am)
	e = f
	goto a
l:
	m.StepsLeft = b - 1
	ao = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		e = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = ap + 1
	goto m
}
func Fn3067(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, e, h, c, i, o, p, q, d, j, k, r, s, l, f int32
	var t, u, v, w, x, y, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g != l0+140 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if n == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h
		if e == h {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(e)+12))
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
			if c != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if i != c+44 {
					m.StepsLeft = b - 1
					Fn1062(m, i)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				p = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(o))) = p
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if q == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j
		if d == j {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(d)+32))
			if k != d+44 {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			s = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(r))) = s
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		t = *(*int32)(unsafe.Add(a, uint32(f)+140))
		u = *(*int32)(unsafe.Add(a, uint32(f)+144))
		*(*int32)(unsafe.Add(a, uint32(t+u<<2))) = l
		v = *(*int32)(unsafe.Add(a, uint32(f)+144))
		*(*int32)(unsafe.Add(a, uint32(f)+144)) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.StepsLeft = b
	return
}
func Fn3075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, ai, c, d, h, f, aj, ak, i, D, E, k, F, q, r int32
	var G, H, I, J, al, K, L, N, O, s, t, u, P, am, Q, R int32
	var S, l, T, an, U, V, W, X, Y, v, Z, ao, aa, ap, ab, aq int32
	var ar, g, ac, as, n, ad, at, au, av, aw, ax, ae, w, ay, az, aA int32
	var af, aB, x, o, aC, aD, y, aE, z, aF, A, ag, aG, aH, aI, aJ int32
	var aK, ah, aL, aM, aN, B, C, aO, e int32
	var aP, aQ, aR int64
	j = l2
	p = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	d = c + 32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if aj != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == 0 {
		goto a
	}
	l = f + 8
	T = S << 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an == l1 {
		Y = l
		v = p
		goto d
	}
	U = 16
	V = T - U
	if V != 0 {
		l = l + U
		T = V
		goto i
	}
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	ab = 0
	if base.B2i32(ap == ab)|base.B2i32(l1 == 536871015) == ab {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ar != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, h, l0, l1)
	a = m.M
	b = m.StepsLeft
l:
	g = 0
	ac = c + 4
	m.StepsLeft = b - 1
	as = Fn3142(m, ac)
	a = m.M
	b = m.StepsLeft
	if as == g {
		e = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = n + 1
	if ad < 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == av {
		goto n
	}
	ae = ad
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	w = j << 3
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))))
	if ay&1 != 0 {
		goto p
	}
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aA+n))) = uint8(j)
	af = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))))
	if 0 <= af {
		o = af
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aB+n)+1)))
	if 3 <= uint32(j-131) {
		goto r
	}
	o = x + 3
c:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	y = aC + (aD - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aE) < uint32(y) {
		goto s
	}
t:
	z = 1
f:
	if z == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn3143(m, ac)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = A + 1
	if ag < 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == aI {
		goto v
	}
	ah = ag
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 226
	*(*uint8)(unsafe.Add(a, uint32(aL+A))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	B = 1
	C = aN - B
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(C) <= uint32(aO) {
		e = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = C
	e = B
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
d:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(Z)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(Z)
	if v != 0 {
		goto x
	}
	aa = Y
y:
	aP = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	goto e
g:
	if uint32(W) < 2 {
		goto a
	}
	Y = 0
	v = X
	goto d
h:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ak == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = -2
	E = l1 * -1640531527
	if uint32(E) <= 1 {
		goto z
	}
	k = E & D
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(uint32(k) >> (uint(F) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	if r == 0 {
		goto a
	}
	G = 32 - F
	if i != 0 {
		goto B
	}
	H = 0
C:
	I = i + H<<2
	if k == r&-2 {
		goto D
	}
E:
	K = -1
	L = int32(int64(K<<(uint(G)%32)) ^ int64(K))
	N = L & (q + 1)
	O = *(*int32)(unsafe.Add(a, uint32(i+N<<2)))
	if O == 0 {
		goto a
	}
	s = 2
	t = N
	u = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == u&-2 {
		goto G
	}
H:
	Q = (s + t) & L
	R = *(*int32)(unsafe.Add(a, uint32(i+Q<<2)))
	if R != 0 {
		s = s + 1
		t = Q
		u = R
		goto F
	}
	goto a
z:
	k = D
	goto A
B:
	H = int32(1) << (uint(G) % 32)
	goto C
D:
	J = I + q<<4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if l1 == al {
		W = r
		X = J
		goto g
	}
	goto E
G:
	P = I + t<<4
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if l1 == am {
		W = u
		X = P
		goto g
	}
	goto H
x:
	aa = v
	goto y
j:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	aQ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	goto e
k:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR
	goto l
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+74)) = uint8(au)
	z = 0
	goto f
n:
	m.StepsLeft = b - 1
	aw = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ae = ax + 1
		goto o
	}
	z = 0
	goto f
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = az + 1
	goto q
r:
	if j == 227 {
		o = x
		goto c
	}
	o = x + 2
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = y
	goto t
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+74)) = uint8(aH)
	e = g
	goto b
v:
	m.StepsLeft = b - 1
	aJ = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		e = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = aK + 1
	goto w
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, c, ag, y, l, n, z, ah, A, B, C, D, f, ai, aj int32
	var h, E, F, i, G, o, p, H, I, J, K, ak, L, N, O, P int32
	var q, r, s, Q, al, R, S, T, j, U, am, V, W, X, Y, Z int32
	var t, aa, ab, an, ao, u, ap, aq, ar, d, v, ac, as, at, au, av int32
	var aw, ad, ax, ay, az, w, x, aA, g int32
	var k, ae, aB int64
	e = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(ag)+420))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != l {
		goto e
	}
	C = e
f:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if ai != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto a
	}
	j = f + 8
	U = T << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am == l1 {
		Z = j
		t = e
		goto c
	}
	V = 16
	W = U - V
	if W != 0 {
		j = j + V
		U = W
		goto h
	}
a:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ao != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = y
	z = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	A = z + ah
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B != l {
		n = B
		z = A
		goto j
	}
	C = A
	goto f
c:
	if t != 0 {
		goto k
	}
	aa = Z
l:
	k = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if k&255 == 6 {
		goto m
	}
	ae = k
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ab)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(ab)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	goto a
d:
	if uint32(X) <= 1 {
		goto a
	}
	Z = 0
	t = Y
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aj == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = -2
	F = l1 * -1640531527
	if uint32(F) <= 1 {
		goto o
	}
	i = F & E
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = int32(uint32(i) >> (uint(G) % 32))
	p = *(*int32)(unsafe.Add(a, uint32(h+o<<2)))
	if p == 0 {
		goto a
	}
	H = 32 - G
	if h != 0 {
		goto q
	}
	I = 0
r:
	J = h + I<<2
	if i == p&-2 {
		goto s
	}
t:
	L = -1
	N = int32(int64(L<<(uint(H)%32)) ^ int64(L))
	O = N & (o + 1)
	P = *(*int32)(unsafe.Add(a, uint32(h+O<<2)))
	if P == 0 {
		goto a
	}
	q = 2
	r = O
	s = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s&-2 {
		goto v
	}
w:
	R = (q + r) & N
	S = *(*int32)(unsafe.Add(a, uint32(h+R<<2)))
	if S != 0 {
		q = q + 1
		r = R
		s = S
		goto u
	}
	goto a
o:
	i = E
	goto p
q:
	I = int32(1) << (uint(H) % 32)
	goto r
s:
	K = J + o<<4
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 == ak {
		X = p
		Y = K
		goto d
	}
	goto t
v:
	Q = J + r<<4
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l1 == al {
		X = s
		Y = Q
		goto d
	}
	goto w
k:
	aa = t
	goto l
m:
	ae = k&72057589743025920 | base.I64_extend_i32_u(C+int32(uint32(base.I32_wrap_i64(k))>>16))&65535<<16 | 6
	goto n
i:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aB
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	m.StepsLeft = b - 1
	aq = Fn3142(m, c)
	a = m.M
	b = m.StepsLeft
	if aq == u {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn3143(m, c)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		g = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = v + 1
	if ac < 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v == au {
		goto y
	}
	ad = ac
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = 226
	*(*uint8)(unsafe.Add(a, uint32(ax+v))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+184))
	w = 1
	x = az - w
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(x) <= uint32(aA) {
		g = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	g = w
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
x:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+74)) = uint8(at)
	g = e
	goto b
y:
	m.StepsLeft = b - 1
	av = Fn11124(m, d+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		g = e
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = aw + 1
	goto z
}
func Fn3131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, i, j, k, l, n, e, o, f, p, q, g, b, r, s int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if h == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 424
		i = *(*int32)(unsafe.Add(a, uint32(d)+424))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+424)) = l0 + 4
		j = *(*int32)(unsafe.Add(a, uint32(d)+4))
		k = *(*int32)(unsafe.Add(a, uint32(j)+80))
		l = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
		if n != 0 {
			*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 420
			o = *(*int32)(unsafe.Add(a, uint32(e)+420))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
			f = l0 + 24
			*(*int32)(unsafe.Add(a, uint32(e)+420)) = f
			p = *(*int32)(unsafe.Add(a, uint32(e)+4))
			q = *(*int32)(unsafe.Add(a, uint32(p)+80))
			g = 1
			*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = -1
			*(*int64)(unsafe.Add(a, uint32(l0)+76)) = -4294967296
			b = 0
			*(*uint16)(unsafe.Add(a, uint32(l0)+74)) = uint16(b)
			*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(g)
			*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(b)
			*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(b)
			*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(b)
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
			*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
			r = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.StepsLeft = c - 1
			s = Fn3100(m, f, r, l1, l2, l3)
			a = m.M
			c = m.StepsLeft
			m.StepsLeft = c
			return s
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, k, t, u, g, v, e, h, w, d, l, x, y int32
	var z, A, B, n, C, o, p, D, E, F, i, G, H int32
	var j, I, J, K, f int64
	_, _, _, _, _, _, _ = w, y, z, A, B, C, D
	m.StepsLeft = b - 1
	c = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	k = 1
	t = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[11])), base.Ui32(k)))
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + k
	g = c + 20
	v = m.G0
	e = v - 32
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	J = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	K = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = f
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4294967296
	w = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(int32(1))))
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if d != 0 {
		goto c
	}
	i = c
d:
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	H = Fn6907(m, i, l1, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return H
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(r)
	goto b
c:
	l = 1
	x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(l)))
	if x == l {
		goto f
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = F
	goto d
f:
	m.StepsLeft = b - 1
	y = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if n != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	o = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto j
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(E+40))) = o
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	if uint32(n) <= 2 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto i
l:
	m.StepsLeft = b - 1
	C = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto m
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(p) {
		goto n
	}
	m.StepsLeft = b - 1
	D = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
o:
	goto k
n:
	if uint32(p) < 11 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn3246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, P, e, p, Q, q, c, R, S, r, T, f, s, U, V, g int32
	var t, W, X, h, u, v, w, x, Y, y, Z, z, aa, i, A, B int32
	var d, ab, ac, C, ad, j, D, ae, af, k, E, ag, ah, l, F, G int32
	var H, I, ai, aj, J, K, ak, al, L, am, an, N, ao, ap, aq, ar int32
	var n, as, at, O, au int32
	_, _ = as, au
	o = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z != 8 {
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if 128 < aa {
		goto k
	}
	i = 0
l:
	if i == 0 {
		goto m
	}
	aj = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(aj+J))) = i
	K = 8529987
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	if am < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	an = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = an
o:
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if aq == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ar = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	n = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, K, ar, 1, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, n)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	at = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	au = Fn985(m, L, at, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ap
	*(*int32)(unsafe.Add(a, _consts[13])) = ao
	if base.B2i32(N == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = o
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 0
	c = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(Q+e))), base.Ui32(q)))
	if c == q {
		goto a
	}
	R = 0
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if S == R {
		goto s
	}
	r = 1
	T = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(r)))
	if T != r {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if f == 0 {
		goto b
	}
	s = 1
	U = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(s)))
	if U != s {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn2132(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn3245(m, c+148)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g == 0 {
		goto c
	}
	t = 1
	W = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(t)))
	if W != t {
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
c:
	h = c + 20
	m.StepsLeft = b - 1
	Fn2610(m, h)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if u != 0 {
		goto u
	}
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if v != 0 {
		goto w
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if w != 0 {
		goto y
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if x != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
a:
	y = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) < uint32(Z) {
		e = e + 4
		p = y
		goto t
	}
	goto h
u:
	m.StepsLeft = b - 1
	Fn2133(m, u)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	Fn2133(m, v)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn2133(m, w)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Y = Fn2131(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto B
i:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto j
C:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = 28
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		goto D
	}
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 4 {
		goto F
	}
G:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	ab = 0
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ac == ab {
		goto C
	}
	C = 1
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(C)))
	if ad != C {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if j == 0 {
		goto e
	}
	D = 1
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(D)))
	if ae != D {
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn2132(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn3245(m, d+148)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if k == 0 {
		goto f
	}
	E = 1
	ag = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(E)))
	if ag != E {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn1119(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
f:
	l = d + 20
	m.StepsLeft = b - 1
	Fn2610(m, l)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	if F != 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	if G != 0 {
		goto J
	}
K:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if H != 0 {
		goto L
	}
M:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if I != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return l0
D:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn2133(m, F)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn2133(m, G)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn2133(m, H)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	ai = Fn2131(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto O
n:
	N = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn3389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, K, aP, L, aQ, i, aR, C, N, O, P, aS, Q, aT, aU int32
	var j, D, R, S, T, aV, U, aW, aX, k, E, V, W, X, aY, Y int32
	var aZ, F, d, a0, l, a1, n, Z, aa, ab, a2, ac, a3, a4, a5, a6 int32
	var o, p, ad, ae, af, a7, ag, a8, a9, ba, bb, q, r, ah, ai, aj int32
	var bc, ak, bd, be, bf, f, al, g, am, h, an, ao, c, ap, aq, A int32
	var bg, ar, as, bh, G, at, B, au, bi, av, H, aw, ax, ay, bj, bk int32
	var s, t, az, aA, aB, bl, aC, bm, bn, bo, bp, u, bq, v, aD, aE int32
	var aF, br, aG, bs, bt, bu, bv, w, x, aH, aI, aJ, bw, aK, bx, by int32
	var bz, bA, y, z, aL, aM, aN, bB, aO, bC, bD, bE int32
	var I int64
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		c = J
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aP
	L = 8192
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != 0 {
		goto c
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aU != 0 {
		goto i
	}
j:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aX != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	m.G0 = i + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if d == 0 {
		c = e
		goto a
	}
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 != 0 {
		goto d
	}
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 0 {
		goto n
	}
o:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bb != 0 {
		goto p
	}
q:
	m.G0 = l + 16
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if f != 0 {
		goto r
	}
s:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	if g != 0 {
		goto t
	}
u:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if h != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		c = ao
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto e
	}
	aq = 0
	A = ap
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ar = bg + (aq - A) - 16
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as != 0 {
		aq = ar
		A = as
		goto x
	}
	if ar == 0 {
		goto e
	}
	bh = m.G0
	G = bh - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 0 {
		goto y
	}
z:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bi != 0 {
		goto A
	}
B:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bk != 0 {
		goto C
	}
D:
	m.G0 = G + 16
	m.StepsLeft = b
	return 1
g:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b
	return K
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if P != 0 {
		goto E
	}
	Q = O
F:
	if Q == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, C)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aT != 0 {
		goto c
	}
	goto h
E:
	m.StepsLeft = b - 1
	Fn2133(m, P)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aS
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto H
i:
	j = e + 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if T != 0 {
		goto J
	}
	U = S
K:
	if U == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, D)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aW != 0 {
		goto I
	}
	goto j
J:
	m.StepsLeft = b - 1
	Fn2133(m, T)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aV
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto M
k:
	k = e + 16
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if X != 0 {
		goto O
	}
	Y = W
P:
	if Y == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, E)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aZ != 0 {
		goto N
	}
	goto l
O:
	m.StepsLeft = b - 1
	Fn2133(m, X)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = aY
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto R
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if ab != 0 {
		goto S
	}
	ac = aa
T:
	if ac == 0 {
		goto U
	}
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a3 + (n - a4)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, n)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5 != 0 {
		goto d
	}
	goto m
S:
	m.StepsLeft = b - 1
	Fn2133(m, ab)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = a2
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto V
n:
	o = d + 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if af != 0 {
		goto X
	}
	ag = ae
Y:
	if ag == 0 {
		goto Z
	}
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + (p - a9)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, p)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba != 0 {
		goto W
	}
	goto o
X:
	m.StepsLeft = b - 1
	Fn2133(m, af)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = a7
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto aa
p:
	q = d + 16
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if aj != 0 {
		goto ac
	}
	ak = ai
ad:
	if ak == 0 {
		goto ae
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bd + (r - be)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, r)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bf != 0 {
		goto ab
	}
	goto q
ac:
	m.StepsLeft = b - 1
	Fn2133(m, aj)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bc
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto af
r:
	if f != 0 {
		goto ag
	}
ah:
	goto s
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if al != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2133(m, al)
	a = m.M
	b = m.StepsLeft
	goto aj
t:
	if g != 0 {
		goto ak
	}
al:
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if am != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn2133(m, am)
	a = m.M
	b = m.StepsLeft
	goto an
v:
	if h != 0 {
		goto ao
	}
ap:
	goto w
ao:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if an != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2133(m, an)
	a = m.M
	b = m.StepsLeft
	goto ar
e:
	bp = m.G0
	u = bp - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq != 0 {
		goto f
	}
as:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != 0 {
		goto at
	}
au:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bA != 0 {
		goto av
	}
aw:
	m.G0 = u + 16
	m.StepsLeft = b
	return 1
y:
	B = at
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 16
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if au != 0 {
		B = au
		goto ax
	}
	goto z
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H != 0 {
		goto ay
	}
	ax = c + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = av
	if ay == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2133(m, ay)
	a = m.M
	b = m.StepsLeft
b:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto B
ay:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if aw == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2133(m, aw)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	s = c + 8
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aB != 0 {
		goto aA
	}
	aC = aA
aB:
	if aC == 0 {
		goto aC
	}
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm + (t - bn)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, t)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != 0 {
		goto az
	}
	goto D
aA:
	m.StepsLeft = b - 1
	Fn2133(m, aB)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = bl
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aD
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aF != 0 {
		goto aE
	}
	aG = aE
aF:
	if aG == 0 {
		goto aG
	}
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs + (v - bt)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, v)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bu != 0 {
		goto f
	}
	goto as
aE:
	m.StepsLeft = b - 1
	Fn2133(m, aF)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = br
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto aH
at:
	w = c + 8
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aJ != 0 {
		goto aJ
	}
	aK = aI
aK:
	if aK == 0 {
		goto aL
	}
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx + (x - by)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, x)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz != 0 {
		goto aI
	}
	goto au
aJ:
	m.StepsLeft = b - 1
	Fn2133(m, aJ)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = bw
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aM
av:
	y = c + 16
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aN != 0 {
		goto aO
	}
	aO = aM
aP:
	if aO == 0 {
		goto aQ
	}
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bC + (z - bD)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, z)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bE != 0 {
		goto aN
	}
	goto aw
aO:
	m.StepsLeft = b - 1
	Fn2133(m, aN)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = bB
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto aR
}
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, o, p, e, q, f, r, s, g, h, x, y, z, d, A int32
	var i, j, B, t, k, u, v, l, C, D, E, n, F int32
	if uint32(l1) < 18 {
		goto d
	}
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	m.StepsLeft = b - 1
	A = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = A
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto e
	}
	l = l0 + 76
	C = *(*int32)(unsafe.Add(a, uint32(v)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C&-2)+157)))
	if D != 0 {
		n = l
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E | k
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	t = i
	k = j
	u = B & (j ^ -1)
	goto a
d:
	c = l0 + l1<<2
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == l2 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	q = -2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e&q)+12)) = f | e&r
	*(*int32)(unsafe.Add(a, uint32(f&q)+16)) = e | f&r
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto h
	}
	g = int32(1) << (uint(l1) % 32)
	h = l0 + 72
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s)+157)))
	if x == 0 {
		i = h
		j = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	t = h
	k = g
	u = int32(int64(y) | int64(g))
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o&1 != 0 {
		goto i
	}
	p = o & -2
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto g
i:
	p = 0
	goto j
h:
	i = l0 + 72
	j = int32(1) << (uint(l1) % 32)
	goto c
b:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F & (k ^ -1)
	m.StepsLeft = b
	return
e:
	n = l0 + 76
	goto b
}
func Fn3460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, e, ax, ay, az, l, P, x, Q, r, R, S, T, U, y int32
	var V, W, X, aA, Y, Z, aa, ab, ac, z, A, B, ad, aB, ae, af int32
	var ag, C, D, ah, aC, aD, ai, aj, aE, aF, s, aG, aH, h, n, t int32
	var aI, E, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, F, aT, o, aU int32
	var aV, i, ak, p, u, aW, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, c, al, v, a7, a8, am, H, an, ao, ap, a9, ba, bb, bc, bd int32
	var j, aq, q, w, be, I, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var d, ar, bp, bq, br, J, as, at, bs, bt, bu, bv, bw int32
	var K, k, L, N, O, bx, f, au, av int64
	_ = aG
	aw = m.G0
	g = aw - 16
	m.G0 = g
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	if uint64(K) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ax != 1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l1 == ay {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = -2
	x = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Q = x * -480352335
	if uint32(Q) <= 1 {
		goto n
	}
	r = Q & P
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = int32(uint32(r) >> (uint(R) % 32))
	T = S << 2
	U = l + T
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	if y == 0 {
		goto a
	}
	V = 32 - R
	if l != 0 {
		goto p
	}
	W = 0
q:
	X = l + W<<2
	if r == y&-2 {
		goto r
	}
s:
	Y = -1
	Z = int32(int64(Y<<(uint(V)%32)) ^ int64(Y))
	aa = Z & (S + 1)
	ab = l + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto a
	}
	z = 2
	A = ac
	B = aa
	ad = ab
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == A&-2 {
		goto u
	}
v:
	ae = (z + B) & Z
	af = l + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		z = z + 1
		A = ag
		B = ae
		ad = af
		goto t
	}
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	aH = m.G0
	h = aH - 16
	m.G0 = h
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(k) < 18446743571198377984 {
		goto e
	}
	n = base.I32_wrap_i64(k)
	t = n & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if aI != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if aJ == 0 {
		goto e
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aK)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aL == 1 {
		goto w
	}
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aQ, n, aS)
	a = m.M
	b = m.StepsLeft
e:
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	if uint64(L) < 18446743571198377984 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if F == 0 {
		goto i
	}
	if 18446743571198377984 <= uint64(k) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	m.StepsLeft = b - 1
	Fn1422(m, F, F, h+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h + 16
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = base.I64_extend_i32_u(l1 + 9)
	if N != O {
		goto A
	}
B:
	m.G0 = g + 16
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
n:
	r = P
	goto o
p:
	W = int32(1) << (uint(V) % 32)
	goto q
j:
	if uint32(C) < 2 {
		goto a
	}
	if C&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
D:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = 1
	aj = aD - ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 0 {
		goto E
	}
	s = 0
F:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(aj)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn1135(m, e, int32(uint32(s)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(T+X)))
	if aA == x {
		C = y
		D = U
		goto j
	}
	goto s
u:
	aB = *(*int32)(unsafe.Add(a, uint32(X+B<<2)))
	if aB == x {
		C = A
		D = ad
		goto j
	}
	goto v
C:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ah
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC + ah
	goto D
E:
	s = ai << (uint(32-aE) % 32)
	goto F
w:
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	if aN != aP {
		goto e
	}
	goto x
i:
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if aU != 1 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if l0 == aV {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1413(m, o, h+12)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if aT != 0 {
		goto b
	}
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	f = base.I64_extend_i32_u(l0 + 9)
	i = base.I32_wrap_i64(N)
	if i&1 == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(i&-2)+8)) = f
I:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&1 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(j&-2))) = f
K:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = O
	goto B
H:
	ak = i + 24
	au = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(au) < 18446743571198377984 {
		goto f
	}
	p = base.I32_wrap_i64(au)
	u = p & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if aW != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aX == 0 {
		goto f
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto f
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aZ == 1 {
		goto L
	}
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, a4, p, a6)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(ak))) = f
	if uint64(f) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if c == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if al != i {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(v) {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	am = a8 + v
	if am == 0 {
		goto h
	}
	H = am
O:
	an = base.B2i32(v != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = an
	ao = 2
	if uint32(H) <= uint32(ao) {
		goto P
	}
	ap = H
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ap - an
R:
	goto I
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a1 != a3 {
		goto f
	}
	goto M
S:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto R
h:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if a9 != 1 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if ba != 0 {
		goto c
	}
	if al != 0 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bc) < uint32(bd) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto c
N:
	if v != 2 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = a7 + 2
	goto O
P:
	ap = ao
	goto Q
T:
	m.StepsLeft = b - 1
	bb = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto S
	}
	goto U
J:
	aq = j + 16
	av = *(*int64)(unsafe.Add(a, uint32(aq)))
	if uint64(av) < 18446743571198377984 {
		goto g
	}
	q = base.I32_wrap_i64(av)
	w = q & -1048576
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if be != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bf == 0 {
		goto g
	}
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bg)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bh == 1 {
		goto V
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bm, q, bo)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(aq))) = f
	if uint64(f) < 18446743571198377984 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if d == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ar != j {
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch bp {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
X:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bt != 0 {
		goto d
	}
	if ar != 0 {
		goto aa
	}
k:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bv) < uint32(bw) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
d:
	goto K
V:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk+172)))
	if bj != bl {
		goto g
	}
	goto W
ab:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	as = 1
	if uint32(J) <= uint32(as) {
		goto ac
	}
	at = J
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = at
	goto d
Y:
	br = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = br
	goto l
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = bq + 1
	goto l
ac:
	at = as
	goto ad
aa:
	m.StepsLeft = b - 1
	bu = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto ab
	}
	goto k
	goto k
}
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
	var T uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, u, v, w, V, d, h, e, x, W, y, z, f, X, A int32
	var B, C, D, i, j, k, l, n, Y, o, g, Z, p, q, aa, E int32
	var F, r, ab, ac, ad, ae, G, af, H, ag, I, J, ah, ai, K, aj int32
	var ak, L, al, am, an, ao, s, ap, aq, N, ar, as, O, P, at, au int32
	var Q, av, aw, R, ax, ay, az, aA, t, aB, aC, S, aD int32
	var aE, aF int64
	_, _, _, _, _ = Z, ap, ar, aB, aD
	U = m.G0
	c = U - 48
	m.G0 = c
	u = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	v = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	m.StepsLeft = b - 1
	w = Fn1044(m, u)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto d
	}
	ag = m.G1
	I = 40
	*(*int32)(unsafe.Add(a, uint32(ag+I))) = w
	J = 8530256
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+I)))
	m.StepsLeft = b - 1
	K = Fn927(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	if aj < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ak = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	L = ak
f:
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if an == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	s = 25925896
	m.StepsLeft = b - 1
	ap = Fn985(m, J, ao, 1, s)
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
g:
	m.StepsLeft = b - 1
	aq = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	ar = Fn985(m, K, aq, 1, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = am
	*(*int32)(unsafe.Add(a, _consts[13])) = al
	if base.B2i32(L == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	as = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(as+O))) = q
	P = 8530192
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	if av < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = aw
l:
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if az == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aA = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	aB = Fn985(m, P, aA, 1, t)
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
m:
	m.StepsLeft = b - 1
	aC = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	aD = Fn985(m, Q, aC, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ay
	*(*int32)(unsafe.Add(a, _consts[13])) = ax
	if base.B2i32(R == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	m.StepsLeft = b - 1
	V = Fn3478(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	x = e & 128
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = e & 15
	if y == h {
		j = h
		k = h
		goto a
	}
	z = m.G1
	f = z + 52
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != A&1073741823 {
		p = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B - 1
	q = 0
p:
	if q != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v != H {
		goto s
	}
t:
	m.G0 = c + 48
	m.StepsLeft = b
	return V
b:
	q = p
	goto p
a:
	l = d + 4
u:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(n), base.Ui32(j)))
	if n != Y {
		goto u
	}
	o = 0
	if base.B2i32(y == o)|base.B2i32(x == o) == o {
		goto v
	}
w:
	g = 0
	if base.B2i32(W == g)&base.B2i32(g <= n) != 0 {
		p = g
		goto b
	}
	Z = base.AtomicNotify(m, l, int32(0), int32(1))
	p = g
	goto b
c:
	if x != 0 {
		goto x
	}
y:
	C = A << 1 & (e << 29) >> 31 & 2147483647
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	if i == z+124 {
		j = C
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = D
	j = C
	k = f
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d + 16
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto w
q:
	E = 0
	F = E
	r = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+r)))
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+324))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	G = F + 1
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(G) < uint32(af) {
		F = G
		r = r + 4
		goto z
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto t
e:
	L = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	R = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn3483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, aG, aH, aI, K, aJ, k, L, j, N, aK, O, p, aL, aM, q int32
	var aN, aO, aP, P, Q, aQ, r, aR, aS, aT, R, l, aU, S, s, T int32
	var t, U, u, V, aV, W, X, Y, Z, d, aW, g, aX, aY, aZ, a0 int32
	var a1, a2, a3, aa, a4, a5, a6, a7, a8, v, a9, ba, bb, c, bc, ab int32
	var bd, ac, w, be, bf, x, bg, bh, bi, ad, ae, bj, y, bk, bl, bm int32
	var af, n, bn, ag, z, ah, A, ai, B, aj, bo, ak, al, am, an, e int32
	var bp, h, bq, br, bs, bt, bu, bv, bw, ao, bx, by, bz, bA, bB, C int32
	var bC, bD, ap, bE, aq, D, bF, bG, E, bH, bI, bJ, ar, as, bK, F int32
	var bL, bM, bN, at, o, bO, au, G, av, H, aw, I, ax, bP, ay, az int32
	var aA, aB, f, bQ, i, bR, bS, bT, bU, bV, bW, bX, aC, bY, bZ, b0 int32
	var b1, b2, J, b3, b4, aD, aE, b5 int32
	var b6 int64
	_, _, _, _, _, _, _, _, _, _, _ = aI, aU, a4, a9, bn, bx, bC, bO, bY, b3, b5
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+160))
	if aH == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+3216))
	*(*int64)(unsafe.Add(a, uint32(l0)+3216)) = b6 + 1
	m.StepsLeft = b - 1
	Fn3484(m, l0, 0, l1, 63)
	a = m.M
	b = m.StepsLeft
	aI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if K != 0 {
		goto l
	}
m:
	b5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	goto k
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = aJ
	L = K << 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(k)))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+20))))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+36))
	O = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if O == -1 {
		goto o
	}
	p = O
p:
	if uint32(p) <= uint32(N) {
		goto q
	}
	c = j
r:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ac == -1 {
		goto s
	}
	w = ac
t:
	if uint32(w) <= uint32(ab) {
		goto u
	}
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+72))))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aq == -1 {
		goto v
	}
	D = aq
w:
	if uint32(ap) < uint32(D) {
		goto a
	}
	bF = 29
	bG = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2349)) = uint16(ar)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2348)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2351)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(l0)+2340)) = base.I64_extend_i32_u(ap) | base.I64_extend_i32_u(D)<<32
	if bJ == as {
		goto x
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2316)) = uint8(b0)
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if b1 != 99 {
		goto a
	}
y:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196)), uint32(bF))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J)+1260)), base.Ui32(int32(2))))
	b4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+1276)), uint32(b4))
	m.StepsLeft = b - 1
	Fn7353(m, J)
	a = m.M
	b = m.StepsLeft
a:
	aD = 4
	aE = L - aD
	if aE != 0 {
		k = k + aD
		L = aE
		goto n
	}
	goto m
o:
	p = aK
	goto p
q:
	aL = 6
	aM = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2349)) = uint16(P)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2348)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2351)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(l0)+2340)) = base.I64_extend_i32_u(N) | base.I64_extend_i32_u(p)<<32
	if aP == Q {
		goto z
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(a6)
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if a7 != 99 {
		goto b
	}
A:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196)), uint32(aL))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	a9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(v)+1260)), base.Ui32(int32(2))))
	ba = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+1276)), uint32(ba))
	m.StepsLeft = b - 1
	Fn7353(m, v)
	a = m.M
	b = m.StepsLeft
b:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	c = bb
	goto r
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	if r != q {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+968))
	if aS&-2 == 2 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+112))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+3668)) = uint8(R)
	l = *(*int32)(unsafe.Add(a, uint32(r)+112))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+944))
	if S == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+940))
	T = S << 2
	t = T - 4
	U = 28
	if t&U != U {
		goto B
	}
	Z = s
C:
	if uint32(t) < 28 {
		goto e
	}
	d = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+2316)) = uint8(g)
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(aX)+2316)) = uint8(g)
	aY = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+2316)) = uint8(g)
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2316)) = uint8(g)
	a0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(a0)+2316)) = uint8(g)
	a1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+2316)) = uint8(g)
	a2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(a2)+2316)) = uint8(g)
	a3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2316)) = uint8(g)
	aa = d + 32
	if aa != s+T {
		d = aa
		goto D
	}
e:
	a4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(int32(1))))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if a5 == 99 {
		goto A
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
B:
	u = s
	V = 0 - (int32(uint32(t)>>2)+1)&7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+2316)) = uint8(W)
	X = u + 4
	Y = V + W
	if Y != 0 {
		u = X
		V = Y
		goto E
	}
	Z = X
	goto C
s:
	w = bd
	goto t
u:
	be = 5
	bf = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+968))
	if bh != 0 {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2349)) = uint16(ad)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2348)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2351)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(l0)+2340)) = base.I64_extend_i32_u(ab) | base.I64_extend_i32_u(w)<<32
	if bi == ae {
		goto F
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2316)) = uint8(bz)
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if bA != 99 {
		goto c
	}
G:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196)), uint32(be))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C)+1260)), base.Ui32(int32(2))))
	bD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+1276)), uint32(bD))
	m.StepsLeft = b - 1
	Fn7353(m, C)
	a = m.M
	b = m.StepsLeft
c:
	goto a
F:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	if y != x {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+968))
	if bl&-2 == 2 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+112))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+3668)) = uint8(af)
	n = *(*int32)(unsafe.Add(a, uint32(y)+112))
	bn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+4020)), base.Ui32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+944))
	if ag == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+940))
	ah = ag << 2
	A = ah - 4
	ai = 28
	if A&ai != ai {
		goto H
	}
	an = z
I:
	if uint32(A) < 28 {
		goto g
	}
	e = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+2316)) = uint8(h)
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2316)) = uint8(h)
	br = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(br)+2316)) = uint8(h)
	bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bs)+2316)) = uint8(h)
	bt = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(h)
	bu = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(h)
	bv = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2316)) = uint8(h)
	bw = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2316)) = uint8(h)
	ao = e + 32
	if ao != z+ah {
		e = ao
		goto J
	}
g:
	bx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+4020)), base.Ui32(int32(1))))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if by == 99 {
		goto G
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
H:
	B = z
	aj = 0 - (int32(uint32(A)>>2)+1)&7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(bo)+2316)) = uint8(ak)
	al = B + 4
	am = aj + ak
	if am != 0 {
		B = al
		aj = am
		goto K
	}
	an = al
	goto I
v:
	D = bE
	goto w
x:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	if F != E {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+968))
	if bM&-2 == 2 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+112))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+3668)) = uint8(at)
	o = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+944))
	if au == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+940))
	av = au << 2
	H = av - 4
	aw = 28
	if H&aw != aw {
		goto L
	}
	aB = G
M:
	if uint32(H) < 28 {
		goto i
	}
	f = aB
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(i)
	bR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(i)
	bS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(i)
	bT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(i)
	bU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(i)
	bV = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(i)
	bW = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(i)
	bX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(i)
	aC = f + 32
	if aC != G+av {
		f = aC
		goto N
	}
i:
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(int32(1))))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if bZ == 99 {
		goto y
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
L:
	I = G
	ax = 0 - (int32(uint32(H)>>2)+1)&7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(ay)
	az = I + 4
	aA = ax + ay
	if aA != 0 {
		I = az
		ax = aA
		goto O
	}
	aB = az
	goto M
}
func Fn3504(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, V, j, W, X, k, u, v, l, n, w, x, Y, Z int32
	var y, z, A, B, C, aa, ab, ac, ad, ae, af, ag, D, f, ah, E int32
	var F, d, ai, aj, o, G, H, p, ak, al, e, I, am, c, J, q int32
	var an, K, g, h, L, ao, N, O, ap, P, Q, i, R, S, aq, ar int32
	var as, T, U int32
	var at, au, av, aw int64
	_, _ = ah, ar
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = 4096
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if V == t {
		l = s
		n = t
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn1064(m, s, 16384)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	k = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(u) <= uint32(k) {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	l = j
	n = 4096
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = n - w
	if x != 0 {
		goto i
	}
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if Y == 2 {
		goto c
	}
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(Z)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if z|A != 0 {
		goto k
	}
	B = 0
	if y&1 == B {
		goto c
	}
	C = B
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A
	at = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	au = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = au
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = at
	aa = C & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aa)
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if ab == 1 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(D)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	E = *(*int32)(unsafe.Add(a, uint32(f)+944))
	F = E << 2
	d = *(*int32)(unsafe.Add(a, uint32(f)+940))
	if E == D {
		e = d
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		e = d
		goto d
	}
	o = F - 4
	G = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	H = 4
	p = G + H
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if al == 0 {
		o = o - H
		G = p
		goto o
	}
	e = p
d:
	I = F + d
	if e == I {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	c = am
	J = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if q != 0 {
		goto q
	}
	P = 0
r:
	*(*int64)(unsafe.Add(a, uint32(c)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = Q
	aw = *(*int64)(unsafe.Add(a, uint32(c)+1832))
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = aw&-256 + 286
	i = J + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == I {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = i + 4
	aq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aq == 0 {
		i = S
		goto s
	}
	c = R
	J = S - 4
	goto p
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = W
	n = X
	goto b
g:
	v = k
	goto h
i:
	base.MemoryFill(m, l+w<<2, int32(159), x)
	goto j
k:
	C = y ^ 1
	goto l
t:
	m.StepsLeft = b
	return
m:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(ac)
	av = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	goto n
a:
	ar = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if U != 4 {
		goto u
	}
v:
	goto t
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	K = int32(1) << (uint(32-an) % 32)
	g = q
	h = q + K<<2 + 16
	L = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ao) < 2 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if h == N {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	O = L - 1
	if O != 0 {
		g = g + 4
		h = h + 24
		L = O
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	P = ap
	goto r
u:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	goto v
}
func Fn3569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, i, t, g, P, j, Q, R, S, u, v, T, U int32
	var V, W, X, c, w, Y, x, d, e, k, y, z, l, n, Z, A int32
	var B, C, D, o, E, F, G, H, p, h, aa, I, J, K, L, f int32
	var ab, N, ac, ad, ae, af int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	i = int32(1) << (uint(s) % 32)
	t = q - -64
	g = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if i&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if S&i != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	X = int32(int64(W) | int64(i))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(X))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == Y {
		goto h
	}
	N = w
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac+N<<2))) = l1 | 7
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 1
a:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(af)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11147(m, R, l1, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ae)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = ab
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	h = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)))
	*(*int32)(unsafe.Add(a, uint32(h+p))) = aa
	I = h + 4
	if uint32(d+I) < uint32(d+e<<2) {
		h = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3572(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, i, t, g, P, j, Q, R, S, u, v, T, U int32
	var V, W, X, c, w, Y, x, d, e, k, y, z, l, n, Z, A int32
	var B, C, D, o, E, F, G, H, p, h, aa, I, J, K, L, f int32
	var ab, N, ac, ad, ae, af int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	i = int32(1) << (uint(s) % 32)
	t = q - -64
	g = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if i&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if S&i != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	X = int32(int64(W) | int64(i))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(X))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == Y {
		goto h
	}
	N = w
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac+N<<2))) = l1 | 7
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 1
a:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(af)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11147(m, R, l1, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ae)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = ab
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	h = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)))
	*(*int32)(unsafe.Add(a, uint32(h+p))) = aa
	I = h + 4
	if uint32(d+I) < uint32(d+e<<2) {
		h = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3574(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, i, t, g, P, j, Q, R, S, u, v, T, U int32
	var V, W, X, c, w, Y, x, d, e, k, y, z, l, n, Z, A int32
	var B, C, D, o, E, F, G, H, p, h, aa, I, J, K, L, f int32
	var ab, N, ac, ad, ae, af int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	i = int32(1) << (uint(s) % 32)
	t = q - -64
	g = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if i&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if S&i != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	X = int32(int64(W) | int64(i))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(X))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == Y {
		goto h
	}
	N = w
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac+N<<2))) = l1 | 4
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 1
a:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(af)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn3534(m, R, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ae)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = ab
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	h = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)))
	*(*int32)(unsafe.Add(a, uint32(h+p))) = aa
	I = h + 4
	if uint32(d+I) < uint32(d+e<<2) {
		h = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ae, w, x, j, y, h, af, k, ag, d, l, ah, ai, z, A int32
	var aj, ak, B, C, D, n, al, am, an, ao, E, F, o, ap, G, aq int32
	var ar, as, at, p, H, au, av, I, aw, J, ax, ay, K, L, az, aA int32
	var aB, aC, aD, c, N, aE, O, e, f, q, P, Q, r, s, aF, R int32
	var S, T, U, t, V, W, X, Y, u, i, aG, Z, aa, ab, ac, g int32
	var aH, ad, aI, aJ, aK, aL int32
	_, _, _ = am, aq, aB
	v = l1 & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(v)+32))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if w == 1 {
		goto d
	}
	x = int32(uint32(l1) >> 3)
	j = int32(1) << (uint(x) % 32)
	y = v - -64
	h = y + int32(uint32(l1)>>6)&16380 - 256
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if j&af != 0 {
		goto d
	}
	if int32(1)<<(uint(w)%32)&12 != 0 {
		goto i
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if ay&j != 0 {
		goto b
	}
	K = 1
	L = x&131071 + K
	az = 0
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(L)>>3)&32764-256)))))
	if int32(uint32(aA)>>(uint(L)%32))&K == az {
		goto b
	}
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	aD = int32(int64(aC) | int64(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(aD))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == aE {
		goto j
	}
	ad = N
k:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aI+ad<<2))) = l1 | 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 1
b:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aL)
d:
	m.StepsLeft = b
	return
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = l1 & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != ai {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if z != 1 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aj != 1 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if int32(1)<<(uint(ak)%32)&140 == 0 {
		goto a
	}
e:
	B = int32(uint32(l1) >> 3)
	C = int32(1) << (uint(B) % 32)
	D = l - -64
	n = D + int32(uint32(l1)>>6)&16380 - 256
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if C&al != 0 {
		goto a
	}
	if z == 2 {
		goto l
	}
	E = 1
	F = B&131071 + E
	o = D + int32(uint32(F)>>3)&32764 - 256
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	G = E << (uint(F) % 32)
	if ap&G != 0 {
		goto a
	}
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	as = int32(int64(ar) | int64(G))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(as))
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(at) < uint32(p+1) {
		goto n
	}
	I = p
o:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = 2
	*(*int32)(unsafe.Add(a, uint32(aw+I<<(uint(J)%32)))) = l1 | J
	ax = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ax + 1
p:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = ag
	goto b
a:
	goto p
l:
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ao = int32(int64(an) | int64(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(ao))
	goto m
q:
	m.StepsLeft = b - 1
	Fn3529(m, d, l1)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	H = 0
	m.StepsLeft = b - 1
	au = Fn3528(m, d+36, int32(1)<<(uint(H-base.I32_clz(p))%32))
	a = m.M
	b = m.StepsLeft
	if au == H {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+48))
	I = av
	goto o
r:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aK)
	goto b
j:
	O = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 4 {
		goto s
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		goto u
	}
f:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	g = T
c:
	if g == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = aH
	goto k
g:
	g = ac
	goto c
h:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ac = 1
	goto g
v:
	t = 1
	V = 0
	W = 3
	X = f << (uint(W) % 32)
	Y = f<<(uint(t)%32) | base.B2i32(uint32(W) < uint32(t<<(uint(V-base.I32_clz(X-t))%32)-X))
	m.StepsLeft = b - 1
	u = Fn1061(m, Y<<2)
	a = m.M
	b = m.StepsLeft
	if u == V {
		ac = O
		goto g
	}
	i = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(i+u))) = aG
	Z = i + 4
	if uint32(e+Z) < uint32(e+f<<2) {
		i = Z
		goto w
	}
	aa = u
	ab = Y
	goto h
x:
	m.StepsLeft = b - 1
	U = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		aa = U
		ab = 1
		goto h
	}
	g = 0
	goto c
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto x
	}
	if uint32(f) < 268435456 {
		goto v
	}
	g = 0
	goto c
t:
	g = 0
	goto c
u:
	Q = 4
	r = q
	s = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	R = 4
	S = s + R
	if uint32(S) < uint32(P<<2+Q) {
		r = r + R
		s = S
		goto y
	}
	goto f
	goto f
}
func Fn3583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, h, t, i, P, j, Q, R, S, u, v, T, U int32
	var V, c, w, W, x, d, e, k, y, z, l, n, X, A, B, C int32
	var D, o, E, F, G, H, p, g, Y, I, J, K, L, f, Z, N int32
	var aa, ab, ac, ad int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	h = int32(1) << (uint(s) % 32)
	t = q - -64
	i = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if h&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if S&h != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == W {
		goto h
	}
	N = w
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aa+N<<2))) = l1 | 7
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + 1
a:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ad)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11148(m, R, l1, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ac)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = Z
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	g = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+g)))
	*(*int32)(unsafe.Add(a, uint32(g+p))) = Y
	I = g + 4
	if uint32(d+I) < uint32(d+e<<2) {
		g = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, t, u, j, v, k, ae, l, af, d, w, ag, ah, x int32
	var y, z, A, ai, aj, B, C, D, ak, E, al, am, n, F, an, ao int32
	var G, ap, H, aq, ar, I, J, as, at, au, c, K, av, L, e, f int32
	var o, N, O, p, q, aw, P, Q, R, S, r, T, U, V, W, s int32
	var h, ax, X, Y, Z, aa, g, ay, ab, az, aA, aB, aC int32
	_, _, _ = aj, al, au
	i = l1 & -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+32))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if t == 1 {
		goto d
	}
	u = int32(uint32(l1) >> 3)
	j = int32(1) << (uint(u) % 32)
	v = i - -64
	k = v + int32(uint32(l1)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if j&ae != 0 {
		goto d
	}
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if ar&j != 0 {
		goto a
	}
	I = 1
	J = u&131071 + I
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(J)>>3)&32764-256)))))
	if int32(uint32(at)>>(uint(J)%32))&I == as {
		goto a
	}
	au = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == av {
		goto i
	}
	ab = K
j:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(az+ab<<2))) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA + 1
a:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aC)
d:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(l)+104))
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = l1 & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	x = int32(uint32(l1) >> 3)
	y = int32(1) << (uint(x) % 32)
	z = w - -64
	A = z + int32(uint32(l1)>>6)&16380 - 256
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if y&ai != 0 {
		goto b
	}
	if ah == 2 {
		goto k
	}
	B = 1
	C = x&131071 + B
	D = z + int32(uint32(C)>>3)&32764 - 256
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	E = B << (uint(C) % 32)
	if ak&E != 0 {
		goto b
	}
	al = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E)))
l:
	am = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(am) < uint32(n+1) {
		goto m
	}
	G = n
n:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(ap+G<<2))) = l1 | H
	aq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq + H
o:
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = af
	goto a
b:
	goto o
k:
	aj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(y)))
	goto l
p:
	m.StepsLeft = b - 1
	Fn3529(m, d, l1)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	F = 0
	m.StepsLeft = b - 1
	an = Fn3528(m, d+36, int32(1)<<(uint(F-base.I32_clz(n))%32))
	a = m.M
	b = m.StepsLeft
	if an == F {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+48))
	G = ao
	goto n
q:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aB)
	goto a
i:
	L = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 4 {
		goto r
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto t
	}
e:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	g = R
c:
	if g == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = ay
	goto j
f:
	g = aa
	goto c
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aa = 1
	goto f
u:
	r = 1
	T = 0
	U = 3
	V = f << (uint(U) % 32)
	W = f<<(uint(r)%32) | base.B2i32(uint32(U) < uint32(r<<(uint(T-base.I32_clz(V-r))%32)-V))
	m.StepsLeft = b - 1
	s = Fn1061(m, W<<2)
	a = m.M
	b = m.StepsLeft
	if s == T {
		aa = L
		goto f
	}
	h = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+h)))
	*(*int32)(unsafe.Add(a, uint32(h+s))) = ax
	X = h + 4
	if uint32(e+X) < uint32(e+f<<2) {
		h = X
		goto v
	}
	Y = s
	Z = W
	goto g
w:
	m.StepsLeft = b - 1
	S = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		Y = S
		Z = 1
		goto g
	}
	g = 0
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto w
	}
	if uint32(f) < 268435456 {
		goto u
	}
	g = 0
	goto c
s:
	g = 0
	goto c
t:
	O = 4
	p = o
	q = O
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	P = 4
	Q = q + P
	if uint32(Q) < uint32(N<<2+O) {
		p = p + P
		q = Q
		goto x
	}
	goto e
	goto e
}
func Fn3586(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, h, t, i, P, j, Q, R, S, u, v, T, U int32
	var V, c, w, W, x, d, e, k, y, z, l, n, X, A, B, C int32
	var D, o, E, F, G, H, p, g, Y, I, J, K, L, f, Z, N int32
	var aa, ab, ac, ad int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	h = int32(1) << (uint(s) % 32)
	t = q - -64
	i = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if h&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if S&h != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == W {
		goto h
	}
	N = w
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aa+N<<2))) = l1 | 7
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + 1
a:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ad)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11148(m, R, l1, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ac)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = Z
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	g = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+g)))
	*(*int32)(unsafe.Add(a, uint32(g+p))) = Y
	I = g + 4
	if uint32(d+I) < uint32(d+e<<2) {
		g = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, O, r, s, h, t, i, P, j, Q, R, S, u, v, T, U int32
	var V, c, w, W, x, d, e, k, y, z, l, n, X, A, B, C int32
	var D, o, E, F, G, H, p, g, Y, I, J, K, L, f, Z, N int32
	var aa, ab, ac, ad int32
	_ = V
	q = l1 & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if r == 1 {
		goto c
	}
	s = int32(uint32(l1) >> 3)
	h = int32(1) << (uint(s) % 32)
	t = q - -64
	i = t + int32(uint32(l1)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if h&P != 0 {
		goto c
	}
	if int32(1)<<(uint(r)%32)&12 != 0 {
		goto g
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if S&h != 0 {
		goto a
	}
	u = 1
	v = s&131071 + u
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(v)%32))&u == T {
		goto a
	}
	V = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == W {
		goto h
	}
	N = w
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aa+N<<2))) = l1 | 4
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + 1
a:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ad)
c:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn3546(m, R, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Q
	goto a
j:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ac)
	goto a
h:
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto m
	}
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = C
b:
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = Z
	goto i
e:
	f = L
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = 1
	goto e
n:
	o = 1
	E = 0
	F = 3
	G = e << (uint(F) % 32)
	H = e<<(uint(o)%32) | base.B2i32(uint32(F) < uint32(o<<(uint(E-base.I32_clz(G-o))%32)-G))
	m.StepsLeft = b - 1
	p = Fn1061(m, H<<2)
	a = m.M
	b = m.StepsLeft
	if p == E {
		L = x
		goto e
	}
	g = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+g)))
	*(*int32)(unsafe.Add(a, uint32(g+p))) = Y
	I = g + 4
	if uint32(d+I) < uint32(d+e<<2) {
		g = I
		goto o
	}
	J = p
	K = H
	goto f
p:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		J = D
		K = 1
		goto f
	}
	f = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto p
	}
	if uint32(e) < 268435456 {
		goto n
	}
	f = 0
	goto b
l:
	f = 0
	goto b
m:
	z = 4
	l = k
	n = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	A = 4
	B = n + A
	if uint32(B) < uint32(y<<2+z) {
		l = l + A
		n = B
		goto q
	}
	goto d
	goto d
}
func Fn3617(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, f, l, n, g, h, A, o, p, q, r, i, s, t int32
	var u, v, j, e, B, w, x, y, z int32
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 4 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto f
	}
a:
	q = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return z
c:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	z = 1
	goto b
g:
	i = 1
	s = 0
	t = 3
	u = d << (uint(t) % 32)
	v = d<<(uint(i)%32) | base.B2i32(uint32(t) < uint32(i<<(uint(s-base.I32_clz(u-i))%32)-u))
	m.StepsLeft = a - 1
	j = Fn1061(m, v<<2)
	b = m.M
	a = m.StepsLeft
	if j == s {
		z = k
		goto b
	}
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(c+e)))
	*(*int32)(unsafe.Add(b, uint32(e+j))) = B
	w = e + 4
	if uint32(c+w) < uint32(c+d<<2) {
		e = w
		goto h
	}
	x = j
	y = v
	goto c
i:
	m.StepsLeft = a - 1
	r = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		x = r
		y = 1
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	if uint32(d) < 268435456 {
		goto g
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	n = 4
	g = f
	h = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(g))) = A
	o = 4
	p = h + o
	if uint32(p) < uint32(l<<2+n) {
		g = g + o
		h = p
		goto j
	}
	goto a
	goto a
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, v, e, b, d, w, j, x, k, y, l, z, n, o, A, f int32
	var p, q, g, B, r, C, D, E, F, h, G, s, H, I, t, u int32
	i = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == i {
		goto a
	}
	d = b & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if y == 2 {
		goto d
	}
	l = base.B2i32(k == 3)
e:
	if l != 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if z != 0 {
		f = j
		p = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == o {
		f = l0
		p = n
		goto b
	}
	t = l0
	u = n
f:
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = u
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return 1
d:
	l = base.B2i32(int32(1)<<(uint(k)%32)&140 != j)
	goto e
b:
	q = int32(1) << (uint(int32(uint32(b)>>3)) % 32)
	g = d + int32(uint32(b)>>6)&16380 - 192
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if q&B != 0 {
		goto c
	}
	r = 0
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	D = int32(int64(C) | int64(q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(D))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == r {
		goto g
	}
	h = r
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= uint32(G) {
		goto i
	}
j:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 0
c:
	if f == 0 {
		goto a
	}
	t = f
	u = p
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = F
	h = l0
	goto h
i:
	s = 8
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, e+s, l0, b+s, 8538090)
	a = m.M
	c = m.StepsLeft
	goto j
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, X, k, l, n, o, Y, Z, f, p, q, r, s, t int32
	var aa, ab, u, v, w, ac, x, ad, ae, d, y, af, ag, z, A, B int32
	var C, ah, ai, D, E, F, aj, G, ak, al, g, H, am, an, I, ao int32
	var J, ap, e, K, aq, ar, L, N, O, P, as, at, Q, R, S, au int32
	var T, av, aw, h, U, ax, ay, V, az, W, aA int32
	_, _, _, _, _, _ = ab, ad, ai, ak, at, av
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == i {
		goto d
	}
	j = c & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(j)+32))
	k = *(*int32)(unsafe.Add(a, uint32(X)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if l == 2 {
		goto e
	}
	n = base.B2i32(k == 3)
f:
	if n != 1 {
		goto d
	}
	o = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y == o {
		goto g
	}
	f = o
	p = i
h:
	q = int32(uint32(c) >> 3)
	r = int32(1) << (uint(q) % 32)
	s = j - -64
	t = s + int32(uint32(c)>>6)&16380 - 256
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if r&aa != 0 {
		goto a
	}
	if l == 2 {
		goto i
	}
	u = 1
	v = q&131071 + u
	w = s + int32(uint32(v)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	x = u << (uint(v) % 32)
	if ac&x != 0 {
		goto a
	}
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(x)))
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) < 2 {
		goto a
	}
	K = e & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	L = int32(uint32(e) >> 3)
	N = int32(1) << (uint(L) % 32)
	O = K - -64
	P = O + int32(uint32(e)>>6)&16380 - 256
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if N&as != 0 {
		goto b
	}
	if ar == 2 {
		goto m
	}
	Q = 1
	R = L&131071 + Q
	S = O + int32(uint32(R)>>3)&32764 - 256
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	T = Q << (uint(R) % 32)
	if au&T != 0 {
		goto b
	}
	av = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T)))
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aw) < uint32(h+1) {
		goto o
	}
	V = h
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(az+V<<2))) = e | W
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA + W
a:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = p
d:
	m.StepsLeft = b
	return 1
e:
	n = base.B2i32(int32(1)<<(uint(k)%32)&140 != 0)
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	p = Z
	goto h
i:
	ab = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(r)))
	goto j
k:
	y = d & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af != 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	z = int32(uint32(d) >> 3)
	A = int32(1) << (uint(z) % 32)
	B = y - -64
	C = B + int32(uint32(d)>>6)&16380 - 256
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if A&ah != 0 {
		goto c
	}
	if ag == 2 {
		goto q
	}
	D = 1
	E = z&131071 + D
	F = B + int32(uint32(E)>>3)&32764 - 256
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	G = D << (uint(E) % 32)
	if aj&G != 0 {
		goto c
	}
	ak = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G)))
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(al) < uint32(g+1) {
		goto s
	}
	I = g
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(ao+I<<2))) = d | J
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ap + J
u:
	goto l
c:
	goto u
q:
	ai = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(A)))
	goto r
v:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	H = 0
	m.StepsLeft = b - 1
	am = Fn3528(m, l0+36, int32(1)<<(uint(H-base.I32_clz(g))%32))
	a = m.M
	b = m.StepsLeft
	if am == H {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = an
	goto t
b:
	goto a
m:
	at = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(N)))
	goto n
w:
	m.StepsLeft = b - 1
	Fn3529(m, l0, e)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	U = 0
	m.StepsLeft = b - 1
	ax = Fn3528(m, l0+36, int32(1)<<(uint(U-base.I32_clz(h))%32))
	a = m.M
	b = m.StepsLeft
	if ax == U {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = ay
	goto p
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, e, b, d, w, i, x, j, y, k, z, l, n, A, f int32
	var o, p, q, B, r, C, D, E, g, F, s, G, H, t, u int32
	_ = C
	h = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == h {
		goto a
	}
	d = b & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	j = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if y == 2 {
		goto d
	}
	k = base.B2i32(j == 3)
e:
	if k != 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if z != 0 {
		f = i
		o = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == n {
		f = l0
		o = l
		goto b
	}
	t = l0
	u = l
f:
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = u
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return 1
d:
	k = base.B2i32(int32(1)<<(uint(j)%32)&140 != i)
	goto e
b:
	p = int32(1) << (uint(int32(uint32(b)>>3)) % 32)
	q = d + int32(uint32(b)>>6)&16380 - 192
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if p&B != 0 {
		goto c
	}
	r = 0
	C = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(p)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D == r {
		goto g
	}
	g = r
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= uint32(F) {
		goto i
	}
j:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
c:
	if f == 0 {
		goto a
	}
	t = f
	u = o
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	g = l0
	goto h
i:
	s = 8
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, e+s, l0, b+s, 8538090)
	a = m.M
	c = m.StepsLeft
	goto j
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, X, k, l, n, o, Y, Z, f, p, q, r, s, t int32
	var aa, ab, u, v, w, ac, x, ad, ae, d, y, af, ag, z, A, B int32
	var C, ah, ai, D, E, F, aj, G, ak, al, g, H, am, an, I, ao int32
	var J, ap, e, K, aq, ar, L, N, O, P, as, at, Q, R, S, au int32
	var T, av, aw, h, U, ax, ay, V, az, W, aA int32
	_, _, _, _, _, _ = ab, ad, ai, ak, at, av
	i = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == i {
		goto d
	}
	j = c & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(j)+32))
	k = *(*int32)(unsafe.Add(a, uint32(X)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if l == 2 {
		goto e
	}
	n = base.B2i32(k == 3)
f:
	if n != 1 {
		goto d
	}
	o = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y == o {
		goto g
	}
	f = o
	p = i
h:
	q = int32(uint32(c) >> 3)
	r = int32(1) << (uint(q) % 32)
	s = j - -64
	t = s + int32(uint32(c)>>6)&16380 - 256
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if r&aa != 0 {
		goto a
	}
	if l == 2 {
		goto i
	}
	u = 1
	v = q&131071 + u
	w = s + int32(uint32(v)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	x = u << (uint(v) % 32)
	if ac&x != 0 {
		goto a
	}
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(x)))
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) < 2 {
		goto a
	}
	K = e & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	L = int32(uint32(e) >> 3)
	N = int32(1) << (uint(L) % 32)
	O = K - -64
	P = O + int32(uint32(e)>>6)&16380 - 256
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if N&as != 0 {
		goto b
	}
	if ar == 2 {
		goto m
	}
	Q = 1
	R = L&131071 + Q
	S = O + int32(uint32(R)>>3)&32764 - 256
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	T = Q << (uint(R) % 32)
	if au&T != 0 {
		goto b
	}
	av = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T)))
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aw) < uint32(h+1) {
		goto o
	}
	V = h
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(az+V<<2))) = e | W
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA + W
a:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = p
d:
	m.StepsLeft = b
	return 1
e:
	n = base.B2i32(int32(1)<<(uint(k)%32)&140 != 0)
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	p = Z
	goto h
i:
	ab = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(r)))
	goto j
k:
	y = d & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af != 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	z = int32(uint32(d) >> 3)
	A = int32(1) << (uint(z) % 32)
	B = y - -64
	C = B + int32(uint32(d)>>6)&16380 - 256
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if A&ah != 0 {
		goto c
	}
	if ag == 2 {
		goto q
	}
	D = 1
	E = z&131071 + D
	F = B + int32(uint32(E)>>3)&32764 - 256
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	G = D << (uint(E) % 32)
	if aj&G != 0 {
		goto c
	}
	ak = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G)))
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(al) < uint32(g+1) {
		goto s
	}
	I = g
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(ao+I<<2))) = d | J
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ap + J
u:
	goto l
c:
	goto u
q:
	ai = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(A)))
	goto r
v:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	H = 0
	m.StepsLeft = b - 1
	am = Fn3528(m, l0+36, int32(1)<<(uint(H-base.I32_clz(g))%32))
	a = m.M
	b = m.StepsLeft
	if am == H {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = an
	goto t
b:
	goto a
m:
	at = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(N)))
	goto n
w:
	m.StepsLeft = b - 1
	Fn3529(m, l0, e)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	U = 0
	m.StepsLeft = b - 1
	ax = Fn3528(m, l0+36, int32(1)<<(uint(U-base.I32_clz(h))%32))
	a = m.M
	b = m.StepsLeft
	if ax == U {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = ay
	goto p
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, e, b, d, w, i, x, j, y, k, z, l, n, A, f int32
	var o, p, q, B, r, C, D, E, g, F, s, G, H, t, u int32
	_ = C
	h = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	b = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if b == h {
		goto a
	}
	d = b & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	j = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if y == 2 {
		goto d
	}
	k = base.B2i32(j == 3)
e:
	if k != 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if z != 0 {
		f = i
		o = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == n {
		f = l0
		o = l
		goto b
	}
	t = l0
	u = l
f:
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = u
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return 1
d:
	k = base.B2i32(int32(1)<<(uint(j)%32)&140 != i)
	goto e
b:
	p = int32(1) << (uint(int32(uint32(b)>>3)) % 32)
	q = d + int32(uint32(b)>>6)&16380 - 192
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if p&B != 0 {
		goto c
	}
	r = 0
	C = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(p)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D == r {
		goto g
	}
	g = r
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= uint32(F) {
		goto i
	}
j:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
c:
	if f == 0 {
		goto a
	}
	t = f
	u = o
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	g = l0
	goto h
i:
	s = 8
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, e+s, l0, b+s, 8538090)
	a = m.M
	c = m.StepsLeft
	goto j
}
func Fn3793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, H, I int64
	var c, J, p, K, q, L, N, O, P, Q, R, r, S, T, U, h int32
	var s, j, V, W, g, X, Y, Z, e, n, t, aa, u, ab, v, w int32
	var ac, ad, ae, x, f, k, y, af, z, ag, ah, A, B, C, d, ai int32
	var aj, D, ak, E, al, F, am, an, ao, o, ap, aq, G, ar int32
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(i) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(i)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
	if J != 4 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&1 != 0 {
		goto e
	}
	l = i & -4294967296
	if l != -502511173632 {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn3791(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(T) | -502511173632
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	K = 0
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(q&-8) | i&-4294967296
	L = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if L == K {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(N)
	m.StepsLeft = b
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(c-8)))
	h = U & -4
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = (s+1)&16777215 | s&-16777216
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if V != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1309)))
	if W != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(g)+152))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+9)))
	if uint32(c&1048575|Y<<20) <= uint32(X) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Z&-536870912 == 1073741824 {
		goto h
	}
	e = j + 1568
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	t = n + 24
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(t) <= uint32(aa) {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	m.StepsLeft = b - 1
	x = Fn3392(m, ae, 1, 16, e)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		d = x
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(j)+560))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(k) < uint32(y) {
		goto k
	}
	if k == 0 {
		goto l
	}
	z = f + y
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ah)
m:
	A = f + k
	if A != 0 {
		d = A
		goto b
	}
l:
	B = 0
	m.StepsLeft = b - 1
	C = Fn3394(m, j+208, 42, B)
	a = m.M
	b = m.StepsLeft
	if C == B {
		goto n
	}
	d = C
b:
	ai = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if ai != 0 {
		goto o
	}
p:
	H = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	D = 16
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ak) < 3 {
		o = D
		goto d
	}
	E = d + 8
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = al << 2
	m.StepsLeft = b - 1
	am = Fn3700(m, E, d, F)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		o = D
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	o = F + 16
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ap + o
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq + G
	ar = d | G
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ar))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(d) | -493921239040
	goto a
f:
	if l == -489626271744 {
		m.StepsLeft = b - 1
		S = Fn3786(m, l0, c)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(S) | -489626271744
		m.StepsLeft = b
		return
	}
	if l != -498216206336 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25377512 {
		goto q
	}
	m.StepsLeft = b - 1
	R = Fn3784(m, l0, c)
	a = m.M
	b = m.StepsLeft
	r = R
r:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(r) | -498216206336
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Q = Fn3783(m, l0, c)
	a = m.M
	b = m.StepsLeft
	r = Q
	goto r
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8572203)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	u = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = e | u
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = ab + u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	w = n + 8
	if v != 200 {
		d = w
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = e
	d = w
	goto b
k:
	af = k + 16
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	goto m
o:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aj)
	goto p
}
func Fn3794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, g, h, o, i, j, p, q, r, s, t, u, e, v, w int32
	var k, l, x, y, z, f, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
	if n == 4 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto b
	}
	g = 1
	switch c&(c<<(uint(g)%32)^-1)&3 - g {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&1 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 25377512 {
		goto i
	}
	m.StepsLeft = b - 1
	u = Fn3784(m, l0, c)
	a = m.M
	b = m.StepsLeft
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
f:
	e = c & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn3786(m, l0, e)
	a = m.M
	b = m.StepsLeft
	f = z
c:
	d = f | 2
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 0
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	j = i & -8
	p = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if p == o {
		d = j
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(q)
	d = j
	goto a
i:
	m.StepsLeft = b - 1
	t = Fn3783(m, l0, c)
	a = m.M
	b = m.StepsLeft
	d = t
	goto a
j:
	w = 0
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	l = k & -8
	x = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if x == w {
		f = l
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(y)
	f = l
	goto c
}
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, k, c, d, l, E, n, f, o, F, h, p, G, q, r int32
	var s, H, i, t, I, u, v, J, K, L, N, O, w, x, y, P int32
	var Q, R, S, z, A, B, g, C, j int32
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	k = l0 + 12
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	d = c + 128
	l = e + 12
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if E != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if s != 0 {
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(N) < uint32(O) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 20)
	a = m.M
	b = m.StepsLeft
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = w
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(x)
	y = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x<<(uint(P)%32)&12 != 0 {
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R != 0 {
		goto j
	}
	A = 1740
k:
	B = A + l2
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(j&-2)+4)) = j&1 | l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = F
	p = o << 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(n-G) <= 1048575 {
		goto a
	}
	q = 4
	r = p - q
	if r != 0 {
		h = h + q
		p = r
		goto o
	}
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(f)+80))
	i = H
	t = s << 2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(n-I) <= 1048575 {
		goto a
	}
	u = 4
	v = t - u
	if v != 0 {
		i = i + u
		t = v
		goto p
	}
	goto e
f:
	m.StepsLeft = b - 1
	K = Fn1535(m, d, c+156)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto n
	}
	goto g
h:
	Q = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(Q))
	goto i
j:
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if S&255 != 0 {
		goto q
	}
	z = 1744
r:
	A = z
	goto k
q:
	z = 1748
	goto r
l:
	C = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	goto m
}
func Fn3871(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, e, u, v, k, w, x, y, l, z, A, B, C, D int32
	var E, F, G, H, f, d, I, h, n, J, i, K, L, N, o, O int32
	var P, p, g, q, Q, r, s int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == j {
		goto a
	}
	e = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c-8)))
	k = v & -4
c:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if x == 0 {
		goto a
	}
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(y)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if z == 1 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, E, c, G)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	k = e + 32
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if B != D {
		goto a
	}
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if d != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r != 16 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 16 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
n:
	h = 32
	n = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = J + h
	K = *(*int32)(unsafe.Add(a, uint32(i-24)))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(i-16)))
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	o = n + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(o) < uint32(O) {
		h = h + 40
		n = o
		goto r
	}
	goto o
p:
	g = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Q = Fn3870(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		g = q
		goto s
	}
	goto q
j:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn3872(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, q, b, r, j, s, k, g, l, n, o, t, h, p, u, i int32
	var v, w, f, x, d, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q&1 != 0 {
		d = e
		goto a
	}
	b = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto e
	}
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == b {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
b:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x&1 == 0 {
		b = f
		goto d
	}
	d = f
a:
	if l0 == d {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y&1 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
c:
	m.StepsLeft = c
	return
e:
	g = b + 16
	l = k
	n = 0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if o != 0 {
		goto h
	}
	h = l
i:
	p = n + 1
	if uint32(p) < uint32(h) {
		g = g + 4
		l = h
		n = p
		goto g
	}
	goto f
h:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = t
	goto i
}
func Fn3893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, k, g, l, h, e, t, c, u, v, w, d, x, n, E, i int32
	var F, G, j, o, p, q, H, I, r, f, y, z, J, s, A, B int32
	var C int32
	var K int64
	D = m.G0
	k = D - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g - l
	if uint32(h) < uint32(l1) {
		goto d
	}
	if uint32(h) <= uint32(l1) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + l
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l1 - h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(t-g) {
		goto f
	}
	if l1 < 0 {
		goto e
	}
	c = k + 12
	u = t - l
	v = u << 1
	if uint32(l1) < uint32(v) {
		goto g
	}
	w = l1
h:
	if 1073741823 <= uint32(u) {
		goto i
	}
	d = w
j:
	x = l0 + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if d == n {
		f = n
		goto b
	}
	if d < 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(F) < uint32(d) {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = (0-o)&7 + o
	q = p + d
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(H) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	if p != 0 {
		f = p
		goto b
	}
c:
	m.StepsLeft = b - 1
	I = Fn2611(m, i, d)
	a = m.M
	b = m.StepsLeft
	r = I
m:
	if r == 0 {
		goto n
	}
	f = r
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	y = h + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + e
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = J + (s - A)
	C = A - s
	if C != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
f:
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + e
	goto a
s:
	base.MemoryFill(m, g, int32(0), e)
	goto t
g:
	w = v
	goto h
i:
	d = 2147483647
	goto j
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	G = Fn2612(m, i, d)
	a = m.M
	b = m.StepsLeft
	r = G
	goto m
o:
	base.MemoryFill(m, z, int32(0), e)
	goto p
q:
	base.MemoryCopy(m, B, s, C)
	goto r
}
func Fn4027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, r, e, i, s, j, k, t, u, f, l, v, w, c int32
	var x, n, y, z, o, A, B, p, C, D int32
	var q int64
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = base.I32_div_s(l3-1, h)
	if g < h {
		goto c
	}
d:
	if l2 != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if D != 1 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
a:
	m.StepsLeft = b
	return
c:
	e = 0
	i = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s + e
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 < u {
		goto g
	}
h:
	if l2 != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if z != 0 {
		goto e
	}
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, o, l1, l2, r, l4, l5)
	a = m.M
	b = m.StepsLeft
	p = i + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p < C {
		e = e + 8
		i = p
		goto f
	}
	goto d
g:
	f = l2 << 2
	l = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	c = *(*int32)(unsafe.Add(a, uint32(w+f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 128 {
		goto j
	}
k:
	n = l + 1
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < y {
		f = f + 4
		l = n
		goto i
	}
	goto h
j:
	q = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 128
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	goto k
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, h, ai, aj, i, r, s, t, ak, al, u, e, j, am, T int32
	var an, U, V, v, w, W, ao, ap, x, aq, X, y, Y, ar, Z, z int32
	var as, aa, k, at, au, l, A, B, C, av, aw, D, c, ab, E, n int32
	var ax, ay, o, F, G, H, az, aA, I, d, p, aB, aC, q, J, K int32
	var L, aD, aE, N, ac, O, ad, P, aF, ae, af, aG, Q, aH, f, R int32
	var aI, aJ, g, S, aK int32
	ag = l2
	ah = l4
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ai) <= 15 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = (0-r)&7 + r
	t = s + 16
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(ak) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	if s != 0 {
		e = s
		goto g
	}
a:
	m.StepsLeft = b - 1
	al = Fn2611(m, h, 16)
	a = m.M
	b = m.StepsLeft
	u = al
h:
	if u == 0 {
		goto i
	}
	e = u
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 25409020
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == j {
		goto j
	}
	y = j
k:
	if y&21 != 4 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < Y {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y | 16
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(at) <= 51 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = (0-A)&7 + A
	C = B + 52
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(av) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	if B != 0 {
		c = B
		goto o
	}
c:
	m.StepsLeft = b - 1
	aw = Fn2611(m, k, 52)
	a = m.M
	b = m.StepsLeft
	D = aw
p:
	if D == 0 {
		goto q
	}
	c = D
o:
	ab = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407456
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(ax) <= 11 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = (0-F)&7 + F
	H = G + 12
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(az) < uint32(H))|base.B2i32(uint32(H) < uint32(F)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	if G != 0 {
		d = G
		goto s
	}
d:
	m.StepsLeft = b - 1
	aA = Fn2611(m, n, 12)
	a = m.M
	b = m.StepsLeft
	I = aA
t:
	if I == 0 {
		goto u
	}
	d = I
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(aB) <= 11 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = (0-J)&7 + J
	L = K + 12
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(aD) < uint32(L))|base.B2i32(uint32(L) < uint32(J)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	if K != 0 {
		ac = K
		goto w
	}
e:
	m.StepsLeft = b - 1
	aE = Fn2611(m, p, 12)
	a = m.M
	b = m.StepsLeft
	N = aE
x:
	if N == 0 {
		goto y
	}
	ac = N
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O < ad {
		goto z
	}
	P = 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn3979(m, d, ad<<(uint(P)%32)|P, aF)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae + P
	af = ae
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aG + af*12
	*(*int32)(unsafe.Add(a, uint32(Q))) = -1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1
	m.StepsLeft = b
	return c
q:
	aJ = m.G0
	g = aJ - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	S = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, S, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aK, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = S
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G0
	f = aH - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8402548
	R = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, R, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aI, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	aj = Fn2612(m, h, 16)
	a = m.M
	b = m.StepsLeft
	u = aj
	goto h
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < T {
		goto B
	}
	U = 1
	V = T<<(uint(U)%32) | U
	m.StepsLeft = b - 1
	v = Fn4037(m, l0, V)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < w {
		goto C
	}
	x = w
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(v+x<<3))) = 4785070309113856
E:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = aq ^ 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	y = X
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(an))) = 4785070309113856
	goto E
C:
	W = w << 3
	if W != 0 {
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = ap
	goto D
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, v, ao, W)
	goto G
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Y
	z = ar
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(as) < 65536 {
		goto b
	}
	aa = Z - 1
	if aa != 0 {
		Z = aa
		z = z + 8
		goto H
	}
	goto m
n:
	m.StepsLeft = b - 1
	au = Fn2612(m, k, 52)
	a = m.M
	b = m.StepsLeft
	D = au
	goto p
y:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	ay = Fn2612(m, n, 12)
	a = m.M
	b = m.StepsLeft
	I = ay
	goto t
v:
	m.StepsLeft = b - 1
	aC = Fn2612(m, p, 12)
	a = m.M
	b = m.StepsLeft
	N = aC
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + 1
	af = O
	goto A
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, s, t, g, i, j, u, v, k, w, x, y, e, z int32
	var A, B, l, n, C, f, o, p, D, E, F, q, r int32
	if base.B2i32(l0 == 0)|base.B2i32(100 < l1) != 0 {
		goto a
	}
	c = l0
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = h - 1
	if h <= 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+36))
	m.StepsLeft = a - 1
	g = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)+64))
	if 9 < uint32(i) {
		goto b
	}
	if base.B2i32(int32(1)<<(uint(i)%32)&863 == 0)|base.B2i32(99 < d) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+40))
	if j != 0 {
		c = j
		d = d + 1
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+32))
	m.StepsLeft = a - 1
	k = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+40))
	m.StepsLeft = a - 1
	e = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+48))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+40))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if n == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l)))
	f = C
	o = n << 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if p != 0 {
		goto i
	}
c:
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	F = Fn4041(m, E, d+1, l2)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
b:
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(k)+40))
	m.StepsLeft = a
	return base.B2i32(w == 0)
d:
	q = 8
	r = o - q
	if r != 0 {
		f = f + q
		o = r
		goto h
	}
	goto a
i:
	D = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if D != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn4066(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, c, o, b, e, g, i, p, j, k, q, l, r, h, s, n int32
	var t, u, v, w, x, y, z, A, B int32
	f = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(o)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(i) <= uint32(g) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(f) <= uint32(p) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if n&3 != 0 {
		goto b
	}
	t = n | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = d - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	d = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	x = w&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(B)
c:
	m.G0 = f
	m.StepsLeft = d
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j != 0 {
		goto f
	}
g:
	h = 1
d:
	if uint32(i) <= uint32(g) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+92+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if uint32(s) < uint32(f) {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto b
f:
	k = 2
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = *(*int32)(unsafe.Add(a, uint32(q)+568))
	if l == 0 {
		h = k
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if r != l {
		h = k
		goto d
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	goto i
}
func Fn4084(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, f, l, g, h, n, o, p, i, q, r, s, j, e int32
	var t, u, v, w int32
	var x, y int64
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != l0+12 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn1061(m, 128)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
f:
	w = 1
g:
	m.StepsLeft = a
	return w
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	goto f
h:
	i = 1
	q = 0
	r = d << 4
	s = d<<(uint(i)%32) | base.B2i32(7 < uint32(i<<(uint(q-base.I32_clz(r-i))%32)-r))
	m.StepsLeft = a - 1
	j = Fn1061(m, s<<3)
	b = m.M
	a = m.StepsLeft
	if j == q {
		w = k
		goto g
	}
	e = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int64)(unsafe.Add(b, uint32(e+c)))
	*(*int64)(unsafe.Add(b, uint32(e+j))) = y
	t = e + 8
	if uint32(c+t) < uint32(c+d<<3) {
		e = t
		goto i
	}
	u = s
	v = j
	goto b
j:
	m.StepsLeft = a - 1
	p = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		u = 1
		v = p
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto j
	}
	if uint32(d) < 134217728 {
		goto h
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	g = f
	h = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(g))) = x
	n = 8
	o = h + n
	if uint32(o) < uint32(c+l<<3) {
		g = g + n
		h = o
		goto k
	}
	goto a
	goto a
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, g, A, B, h, k, l, n, C, D, o, E, d, p, F int32
	var c, G, q, H, x, i, I, J, j, r, s, t, K, L, u, f int32
	var N, v, w, O, y, P int32
	z = m.G0
	e = z - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(A) <= 47 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = (0-k)&7 + k
	n = l + 48
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(C) < uint32(n))|base.B2i32(uint32(n) < uint32(k)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	if l != 0 {
		c = l
		goto b
	}
a:
	m.StepsLeft = b - 1
	D = Fn2611(m, g, 48)
	a = m.M
	b = m.StepsLeft
	o = D
e:
	if o != 0 {
		c = o
		goto b
	}
	E = m.G0
	d = E - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	p = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, p, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, F, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = p
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407544
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(I) <= 11 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = (0-r)&7 + r
	t = s + 12
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(K) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	if s != 0 {
		f = s
		goto g
	}
c:
	m.StepsLeft = b - 1
	L = Fn2611(m, i, 12)
	a = m.M
	b = m.StepsLeft
	u = L
h:
	if u == 0 {
		goto i
	}
	f = u
g:
	N = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = *(*int32)(unsafe.Add(a, uint32(e+12)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w < v {
		goto j
	}
	y = 0
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	m.G0 = e + 16
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	B = Fn2612(m, g, 48)
	a = m.M
	b = m.StepsLeft
	o = B
	goto e
i:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	J = Fn2612(m, i, 12)
	a = m.M
	b = m.StepsLeft
	u = J
	goto h
j:
	m.StepsLeft = b - 1
	O = Fn4037(m, N, v)
	a = m.M
	b = m.StepsLeft
	y = O
	goto k
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, x, d, X, Y, i, Z, aa, ab, K, y, p, at, au, ac, av int32
	var t, z, aw, A, c, ax, f, B, L, ay, az, n, N, aA, u, aB int32
	var aC, ad, j, aD, aE, r, O, C, aF, aG, ae, af, k, P, aH, v int32
	var aI, aJ, ag, l, aK, aL, s, Q, D, aM, aN, ah, aO, q, aP, E int32
	var e, F, R, G, ai, S, aQ, w, aj, ak, aR, g, al, am, an, T int32
	var H, o, aS, aT, ao, aU, ap, aV, aW, aq, aX, U, aY, aZ, a0, a1 int32
	var V, a2, a3, a4, a5, a6, a7, a8, ar, a9, ba, bb, bc, bd, W, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, h, bn, I, J, bo int32
	var bp, bq, br, bs, bt, bu int64
	_, _, _, _, _ = aQ, a6, ba, bi, bl
	as = m.G0
	x = as - 16
	m.G0 = x
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto j
	}
	i = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(Z) {
		goto k
	}
	if uint32(l1) <= uint32(Z) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab != 0 {
		i = ab
		goto c
	}
	K = i
	y = i + 4
d:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(au)))
	if ac != 0 {
		goto m
	}
	t = p
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = base.B2i32(z == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aw)
	if z == t {
		goto a
	}
	A = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ax != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == c {
		goto p
	}
	if B == 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if aG != 0 {
		goto e
	}
	ae = B
q:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(z == f))
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(af)
	if f != z {
		A = f
		goto o
	}
a:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN + ah
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO + ah
b:
	q = l0 + 4
	aP = m.G0
	E = aP - 16
	m.G0 = E
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if e == 0 {
		goto f
	}
	F = e + 4
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R == 0 {
		goto r
	}
	G = R
	ai = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aQ = base.B2i32(uint32(S) < uint32(l1))
	if uint32(S) < uint32(l1) {
		goto t
	}
	w = G
u:
	if uint32(S) < uint32(l1) {
		goto v
	}
	aj = 0
w:
	ak = *(*int32)(unsafe.Add(a, uint32(G+aj)))
	if ak != 0 {
		G = ak
		ai = w
		goto s
	}
	if w != F {
		goto x
	}
y:
	g = R
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(al) {
		goto z
	}
	if uint32(l1) <= uint32(al) {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 0 {
		g = an
		goto g
	}
	T = g
	H = g + 4
h:
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ao != 0 {
		goto C
	}
	ap = o
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aV, ap)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW + aq
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX + aq
	U = o
i:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if aZ == 1 {
		goto E
	}
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(a8)
	ar = 1
	m.StepsLeft = b - 1
	a9 = Fn3887(m, a7, E+15, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn658(m, a9, aY)
	a = m.M
	b = m.StepsLeft
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bb != ar {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bd = Fn3887(m, bc, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	W = 1
	m.StepsLeft = b - 1
	be = Fn3887(m, bd, 8578998, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bf = Fn3887(m, be, 8573190, W)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	bh = Fn658(m, bf, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn3887(m, bh, 8478658, W)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = E + 16
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = 37
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(bk)
	m.StepsLeft = b - 1
	bl = Fn3887(m, bj, x+15, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + 16
	m.StepsLeft = b
	return 0
l:
	bm = m.G0
	h = bm + -64
	m.G0 = h
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bn)
	bp = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bu
	I = 24
	J = 32
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(bo)
	if uint32(I) < 16 {
		goto H
	}
	if 17 < uint32(J) {
		I = int32(uint32(I) >> 4)
		J = J - 1
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = d + 4
	K = Y
	y = Y
	goto d
k:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != 0 {
		i = aa
		goto c
	}
	K = i
	y = i
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	t = av
	goto n
I:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != A {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto K
	}
	v = f
L:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if aI == c {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = k
	l = aJ
O:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aK)
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aL)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	if Q != 0 {
		goto P
	}
Q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == l {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto I
p:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L == 0 {
		goto T
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	if ay == 0 {
		ae = L
		goto q
	}
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == A {
		goto U
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N != 0 {
		goto V
	}
	u = f
W:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == c {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = n
	j = aC
Z:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(aD)
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aE)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto aa
	}
ab:
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == j {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
ad:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
U:
	ad = c
	j = f
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aA
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	goto ad
J:
	ag = c
	l = f
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aH
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	goto S
B:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = F
	H = F
	goto h
t:
	w = ai
	goto u
v:
	aj = 4
	goto w
x:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aR) <= uint32(l1) {
		U = w
		goto i
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am != 0 {
		g = am
		goto g
	}
	T = g
	H = g
	goto h
A:
	U = g
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = aU
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	a1 = Fn3887(m, a0, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	a2 = Fn3887(m, a1, 8578743, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a3 = Fn3887(m, a2, 8573190, V)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	a5 = Fn658(m, a3, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8478658, V)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn4234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, t, l, u, n, f, g, o, p, h, i, v, w, x int32
	var q, y, z, A, c, k, B int32
	var r, s int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != j {
		goto c
	}
d:
	m.StepsLeft = b
	return
e:
	A = m.G0
	c = A - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8487027
	k = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, k, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, B, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = t + e<<3
	u = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if u+1 != l1 {
		goto b
	}
	n = -2
	f = l - 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == n {
		goto f
	}
	switch j + 3 {
	case 0:
		h = n
		i = l1
		goto a
	case 1:
		goto g
	default:
	}
	if d < g {
		goto h
	}
	o = g
i:
	if g == -1 {
		goto j
	}
	p = o
k:
	h = p
	i = l1
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(i)<<32
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == e {
		goto l
	}
	q = e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(y+q<<3))) = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(l1)<<32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + 1
	goto d
f:
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	h = base.I32_wrap_i64(r)
	i = base.I32_wrap_i64(int64(uint64(r) >> 32))
	goto a
g:
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	h = base.I32_wrap_i64(s)
	i = base.I32_wrap_i64(int64(uint64(s) >> 32))
	goto a
h:
	o = d
	goto i
j:
	p = d
	goto k
l:
	m.StepsLeft = b - 1
	w = Fn4247(m, l0+32, 1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = x
	goto m
}
func Fn4282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, aE, aF, aG, aH, e, aI, aJ, aK, H, aL, aM, aN, r, aO, aP int32
	var s, I, J, K, aQ, aR, L, h, ai, aS, aT, aU, aj, N, ak, aV int32
	var al, aW, c, am, t, u, aX, aY, v, O, P, Q, aZ, a0, i, a1 int32
	var an, a2, R, ao, ap, j, S, w, x, a3, a4, y, T, U, V, a5 int32
	var a6, k, aq, ar, l, a7, as, W, at, a8, z, a9, ba, f, X, bb int32
	var bc, au, bd, d, av, A, B, be, bf, C, Y, Z, aa, bg, bh, n int32
	var bi, aw, bj, ab, ax, ay, o, ac, D, E, bk, bl, F, ad, ae, af int32
	var bm, bn, p, az, aA, q, bo, aB, ag, aC, bp, G, bq, br, g, ah int32
	var bs, bt int32
	if l1 == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+144))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aG = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aG)
		m.StepsLeft = b
		return
	}
p:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aH)
	e = l0 + 104
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4274(m, e)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if au == bd {
		goto r
	}
	aB = au
s:
	ag = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	if ag != 0 {
		goto t
	}
	aC = 0
	bp = m.G0
	G = bp - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	m.StepsLeft = b - 1
	bq = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bq
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto u
	}
v:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if al == aW {
		goto w
	}
	as = al
x:
	W = as + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = W
	if W != 0 {
		goto y
	}
	at = 0
	a8 = m.G0
	z = a8 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(aO) <= 11 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = (0-I)&7 + I
	K = J + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(aQ) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	if J != 0 {
		h = J
		goto B
	}
c:
	m.StepsLeft = b - 1
	aR = Fn2611(m, r, 12)
	a = m.M
	b = m.StepsLeft
	L = aR
C:
	if L == 0 {
		goto z
	}
	h = L
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ai == aS {
		goto D
	}
	aj = ai
E:
	N = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	if N != 0 {
		goto F
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn10874(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	aP = Fn2612(m, r, 12)
	a = m.M
	b = m.StepsLeft
	L = aP
	goto C
F:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(aV+N<<2-4))) = h
	goto v
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	aT = Fn4275(m, l0+120)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aj = aU
	goto E
y:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(bc+W<<2-4))) = l1
	m.StepsLeft = b
	return
H:
	ba = m.G0
	f = ba - 1056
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
	bb = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, bb, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = X
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c = l0 + 120
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != l0+136 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(aX) <= 63 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	P = (0-O)&7 + O
	Q = P - -64
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(aZ) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	if P != 0 {
		i = P
		goto e
	}
d:
	m.StepsLeft = b - 1
	a0 = Fn2611(m, u, 64)
	a = m.M
	b = m.StepsLeft
	i = a0
e:
	if i == 0 {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = a1 << 2
	if an != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	l = 1
a:
	if l == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	as = a7
	goto x
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = j << 2
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(a3) < uint32(w) {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+4))
	U = (0-T)&7 + T
	V = U + w
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(a5) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = V
	if U != 0 {
		k = U
		goto h
	}
g:
	m.StepsLeft = b - 1
	a6 = Fn2611(m, x, w)
	a = m.M
	b = m.StepsLeft
	k = a6
h:
	if k == 0 {
		goto O
	}
	if S == 0 {
		goto i
	}
	if uint32(j) < uint32(S) {
		goto P
	}
	aq = S
Q:
	ar = aq << 2
	if ar == 0 {
		goto i
	}
	base.MemoryCopy(m, k, am, ar)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = 1
	goto a
R:
	R = 1
	ao = 3
	ap = t << (uint(ao) % 32)
	j = t<<(uint(R)%32) | base.B2i32(uint32(ao) < uint32(R<<(uint(0-base.I32_clz(ap-R))%32)-ap))
	goto f
I:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		j = 1
		goto f
	}
	if uint32(t) <= 268435455 {
		goto R
	}
	l = 0
	goto a
J:
	m.StepsLeft = b - 1
	aY = Fn2612(m, u, 64)
	a = m.M
	b = m.StepsLeft
	i = aY
	goto e
K:
	l = 0
	goto a
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, i, a2, an)
	goto M
N:
	m.StepsLeft = b - 1
	a4 = Fn2612(m, x, w)
	a = m.M
	b = m.StepsLeft
	k = a4
	goto h
O:
	l = 0
	goto a
P:
	aq = j
	goto Q
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bt+ag<<2-4))) = l1
	m.StepsLeft = b
	return
S:
	br = m.G0
	g = br - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8487058
	ah = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, ah, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, bs, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d = l0 + 8
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != l0+24 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(be) <= 63 {
		goto U
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = (0-Y)&7 + Y
	aa = Z - -64
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(uint32(bg) < uint32(aa))|base.B2i32(uint32(aa) < uint32(Y)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	if Z != 0 {
		n = Z
		goto k
	}
j:
	m.StepsLeft = b - 1
	bh = Fn2611(m, B, 64)
	a = m.M
	b = m.StepsLeft
	n = bh
k:
	if n == 0 {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = bi << 2
	if aw != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	q = 1
b:
	if q == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = bo
	goto s
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = o << 2
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(bk) < uint32(D) {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ae = (0-ad)&7 + ad
	af = ae + D
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(bm) < uint32(af))|base.B2i32(uint32(af) < uint32(ad)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	if ae != 0 {
		p = ae
		goto n
	}
m:
	m.StepsLeft = b - 1
	bn = Fn2611(m, E, D)
	a = m.M
	b = m.StepsLeft
	p = bn
n:
	if p == 0 {
		goto Z
	}
	if ac == 0 {
		goto o
	}
	if uint32(o) < uint32(ac) {
		goto aa
	}
	az = ac
ab:
	aA = az << 2
	if aA == 0 {
		goto o
	}
	base.MemoryCopy(m, p, av, aA)
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	q = 1
	goto b
ac:
	ab = 1
	ax = 3
	ay = A << (uint(ax) % 32)
	o = A<<(uint(ab)%32) | base.B2i32(uint32(ax) < uint32(ab<<(uint(0-base.I32_clz(ay-ab))%32)-ay))
	goto l
T:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		o = 1
		goto l
	}
	if uint32(A) <= 268435455 {
		goto ac
	}
	q = 0
	goto b
U:
	m.StepsLeft = b - 1
	bf = Fn2612(m, B, 64)
	a = m.M
	b = m.StepsLeft
	n = bf
	goto k
V:
	q = 0
	goto b
W:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, n, bj, aw)
	goto X
Y:
	m.StepsLeft = b - 1
	bl = Fn2612(m, E, D)
	a = m.M
	b = m.StepsLeft
	p = bl
	goto n
Z:
	q = 0
	goto b
aa:
	az = o
	goto ab
}
func Fn4288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, t, l, u, n, f, g, o, p, h, i, v, w, x int32
	var q, y, z, A, c, k, B int32
	var r, s int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if l1 != j {
		goto c
	}
d:
	m.StepsLeft = b
	return
e:
	A = m.G0
	c = A - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8487027
	k = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, k, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, B, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	l = t + e<<3
	u = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if u+1 != l1 {
		goto b
	}
	n = -2
	f = l - 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == n {
		goto f
	}
	switch j + 3 {
	case 0:
		h = n
		i = l1
		goto a
	case 1:
		goto g
	default:
	}
	if d < g {
		goto h
	}
	o = g
i:
	if g == -1 {
		goto j
	}
	p = o
k:
	h = p
	i = l1
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(i)<<32
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if v == e {
		goto l
	}
	q = e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(y+q<<3))) = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(l1)<<32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = z + 1
	goto d
f:
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	h = base.I32_wrap_i64(r)
	i = base.I32_wrap_i64(int64(uint64(r) >> 32))
	goto a
g:
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	h = base.I32_wrap_i64(s)
	i = base.I32_wrap_i64(int64(uint64(s) >> 32))
	goto a
h:
	o = d
	goto i
j:
	p = d
	goto k
l:
	m.StepsLeft = b - 1
	w = Fn4247(m, l0+188, 1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	q = x
	goto m
}
func Fn4292(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, U, V, W, k, X, Y, l, v, w, x, Z, aa, y, f, K int32
	var ab, c, L, n, o, ac, ad, p, z, A, B, ae, af, g, ag, N int32
	var ah, C, O, P, h, D, q, r, ai, aj, s, E, F, G, ak, al int32
	var i, Q, R, j, am, S, H, T, an, t, ao, ap, d, I, aq, ar int32
	var as, e, J, at int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
k:
	as = m.G0
	e = as - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	J = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, J, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, at, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = J
	base.Wasm_trap_unreachable()
	for {
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(X) <= 11 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = (0-v)&7 + v
	x = w + 12
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(Z) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	if w != 0 {
		f = w
		goto m
	}
b:
	m.StepsLeft = b - 1
	aa = Fn2611(m, k, 12)
	a = m.M
	b = m.StepsLeft
	y = aa
n:
	if y == 0 {
		goto k
	}
	f = y
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == ab {
		goto o
	}
	S = K
p:
	H = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	if H != 0 {
		goto q
	}
	T = 0
	an = m.G0
	t = an - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	m.StepsLeft = b - 1
	ao = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ao
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Y = Fn2612(m, k, 12)
	a = m.M
	b = m.StepsLeft
	y = Y
	goto n
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(ar+H<<2-4))) = f
	goto j
r:
	ap = m.G0
	d = ap - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8487058
	I = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, I, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aq, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = I
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c = l0 + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != l0+32 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(ac) <= 63 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = (0-z)&7 + z
	B = A - -64
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(ae) < uint32(B))|base.B2i32(uint32(B) < uint32(z)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	if A != 0 {
		g = A
		goto d
	}
c:
	m.StepsLeft = b - 1
	af = Fn2611(m, o, 64)
	a = m.M
	b = m.StepsLeft
	g = af
d:
	if g == 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = ag << 2
	if N != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	j = 1
a:
	if j == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = am
	goto p
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = h << 2
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(ai) < uint32(q) {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	F = (0-E)&7 + E
	G = F + q
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(ak) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	if F != 0 {
		i = F
		goto g
	}
f:
	m.StepsLeft = b - 1
	al = Fn2611(m, r, q)
	a = m.M
	b = m.StepsLeft
	i = al
g:
	if i == 0 {
		goto y
	}
	if D == 0 {
		goto h
	}
	if uint32(h) < uint32(D) {
		goto z
	}
	Q = D
A:
	R = Q << 2
	if R == 0 {
		goto h
	}
	base.MemoryCopy(m, i, L, R)
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = 1
	goto a
B:
	C = 1
	O = 3
	P = n << (uint(O) % 32)
	h = n<<(uint(C)%32) | base.B2i32(uint32(O) < uint32(C<<(uint(0-base.I32_clz(P-C))%32)-P))
	goto e
s:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		h = 1
		goto e
	}
	if uint32(n) <= 268435455 {
		goto B
	}
	j = 0
	goto a
t:
	m.StepsLeft = b - 1
	ad = Fn2612(m, o, 64)
	a = m.M
	b = m.StepsLeft
	g = ad
	goto d
u:
	j = 0
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, g, ah, N)
	goto w
x:
	m.StepsLeft = b - 1
	aj = Fn2612(m, r, q)
	a = m.M
	b = m.StepsLeft
	i = aj
	goto g
y:
	j = 0
	goto a
z:
	Q = h
	goto A
}
func Fn4334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, e, n, o, f, p, q, r, g, s, t, u int32
	var v, w, x, y, z, h, i, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn4980(m, j&-4, l1)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 2 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	e = d & -1048576
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = o & -4
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if q == 0 {
		goto a
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(r)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if s == 1 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, x, d, z)
	a = m.M
	b = m.StepsLeft
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = l + 996
	if c&1048575 == h {
		goto g
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c&-1048576|int32(uint32(c)>>17)&4)+192))))
	if int32(uint32(A)>>(uint(int32(uint32(c)>>14))%32))&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3417(m, i, c)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	f = e + 32
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+68))
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if u != w {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn3416(m, i, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, s, A, o, B, t, u, C, f, D, d, g, k int32
	var E, p, F, G, H, I, J, K, L, N, O, P, q, Q, h, R int32
	var S, T, l, U int32
	var n, v, e, r int64
	var i, j, w float64
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(y) < uint32(z) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	l = T - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	U = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = U
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(n) {
		goto f
	}
	if uint64(n) < 18446743528248705024 {
		goto g
	}
	i = base.F64_convert_i32_s(base.I32_wrap_i64(n))
h:
	j = base.F64_abs(i)
	s = 0
	if base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|base.F64_ne(j, base.F64_trunc(j)) == s {
		goto i
	}
	if base.F64_ne(i, i) != 0 {
		goto j
	}
	w = j
k:
	v = base.I64_reinterpret_f64(w)
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	A = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = A - 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(o) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	f = C + o<<3
	D = m.G0
	d = D - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	k = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if H == 1 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, N, g, P)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	if uint64(r) < 18446743571198377984 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, q, q, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
g:
	i = base.F64_reinterpret_i64(n)
	goto h
i:
	v = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto l
j:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto k
m:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto b
	}
	goto n
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if R != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == S {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if Q != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, r, A, B, C, n, D, s, t, E, f, F, d int32
	var g, j, G, o, H, I, J, K, L, N, O, P, Q, R, p, S int32
	var h, T, U, u, V, W, X, k, Y int32
	var i, e, q int64
	var v, Z, l, w float64
	x = m.G0
	c = x - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(y) < uint32(z) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G0
	k = X - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	Y = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = Y
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, r, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4943(m, l2, r, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 52
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	if uint64(i) <= 18446743536838639615 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn1672(m, l1, c+24, c+32)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		u = 0
		goto g
	}
	Z = *(*float64)(unsafe.Add(a, uint32(c)+32))
	l = Z
h:
	if base.F64_ne(l, l) != 0 {
		goto i
	}
	w = l
j:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = w
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(n) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	f = E + n<<3
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	j = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J == 1 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, P, g, R)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	u = 1
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = c + 48
	m.StepsLeft = b
	return u
f:
	if uint64(i) < 18446743528248705024 {
		goto o
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(i))
p:
	l = v
	goto h
o:
	v = base.F64_reinterpret_i64(i)
	goto p
i:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == U {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if S != 0 {
		goto a
	}
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, k, y, r, z, l, A, n, B, s, t, C, f int32
	var D, d, g, i, E, o, F, G, H, I, J, K, L, N, O, P int32
	var p, Q, h, R, S, T, U, V, j, W int32
	var u, e, q int64
	v = m.G0
	c = v - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	j = V - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, k, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4943(m, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	if u&-4294967296 != -498216206336 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	r = base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	z = *(*int32)(unsafe.Add(a, uint32(r+24)))
	m.StepsLeft = b - 1
	l = Fn6056(m, l1, c+28, z)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto g
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(l != 0)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l) | -498216206336
	A = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = A - 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(B)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(n) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	f = C + n<<3
	D = m.G0
	d = D - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if H == 1 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, N, g, P)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto b
	}
	goto j
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if R != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == S {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if Q != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, n, g, o, e, h, l, p, q, f, r, s, t, u, v int32
	var w, x, i, j, k, y, z int32
	d = m.G0
	b = d + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	m.StepsLeft = c - 1
	e = Fn6493(m, l0, d+-36)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -56
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+832)))
		if p&1 == 0 {
			i = g
			j = h
			k = e
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l)+656))
			if q == 0 {
				i = g
				j = h
				k = e
			} else {
				m.StepsLeft = c - 1
				f = Fn6497(m, d+-32, l0, l1|1, l2)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn6512(m, l0, f)
				a = m.M
				c = m.StepsLeft
				r = *(*int32)(unsafe.Add(a, uint32(f)+16))
				s = *(*int32)(unsafe.Add(a, uint32(f)+20))
				*(*int32)(unsafe.Add(a, uint32(r))) = s
				t = *(*int32)(unsafe.Add(a, uint32(f)+4))
				u = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(t))) = u
				v = *(*int32)(unsafe.Add(a, uint32(b)+8))
				w = *(*int32)(unsafe.Add(a, uint32(b)+12))
				x = *(*int32)(unsafe.Add(a, uint32(b)+16))
				i = v
				j = w
				k = x
			}
		}
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	} else {
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b - -64
	m.StepsLeft = c
	return base.B2i32(e != 0)
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, j, c, k, d, l, n, C, D, E, o, F, G int32
	var H, p, I, J, e, K, L, N, q, O, P, Q, R, S, r, f int32
	var T, g, U, V, W, s, t, u, X, Y, Z, v, aa, ab, ac, w int32
	var ad, ae, h, af, ag, ah, x, ai, y, aj, ak, al int32
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l2, z, 4, i, 20)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if j != 0 {
		goto a
	}
b:
	t = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == X {
		goto c
	}
	v = u
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = 62
	*(*uint8)(unsafe.Add(a, uint32(v+aa))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	h = w
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af == h {
		goto f
	}
	x = h
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+ai))) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + y
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al + 1
	m.StepsLeft = b
	return
a:
	c = j
	k = l2
	d = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= 3 {
		goto j
	}
	m.StepsLeft = b - 1
	T = Fn11177(m, l0, k, 0, 103)
	a = m.M
	b = m.StepsLeft
	g = T
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, g, U, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	s = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if s != 0 {
		c = s
		k = g
		d = d + 1
		goto i
	}
	goto b
j:
	l = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == C {
		goto l
	}
	o = n
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 102
	*(*uint8)(unsafe.Add(a, uint32(o+F))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	e = p
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == e {
		goto o
	}
	q = e
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(q+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f + r
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(c), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	g = f
	goto k
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = J
	goto n
l:
	m.StepsLeft = b - 1
	D = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = E
	goto m
s:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	goto q
o:
	m.StepsLeft = b - 1
	L = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = N
	goto p
t:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = ae
	goto e
c:
	m.StepsLeft = b - 1
	Y = Fn11088(m, t, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = Z
	goto d
u:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ak)
	goto h
f:
	m.StepsLeft = b - 1
	ag = Fn11088(m, t, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = ah
	goto g
}
func Fn4752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, n, o, p, g, q, r, s, h, t, u, e, v, w, x int32
	var i, y, z, A, B, C, j, c, k, D, E, F, l, G, H, I int32
	var J int32
	d = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == n {
		goto a
	}
	g = f
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 105
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	e = h
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == e {
		goto d
	}
	i = e
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, c)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == D {
		goto g
	}
	l = k
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
	m.StepsLeft = b
	return c
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = u
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p
	goto b
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	goto f
d:
	m.StepsLeft = b - 1
	w = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = x
	goto e
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	E = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = F
	goto h
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, n, o, p, f, q, r, s, g, t, u, d, v, w int32
	var x, h, y, z, A, B, C, i, j, D, E, F, k, G, H, I int32
	l = l2
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == n {
		goto a
	}
	f = e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 241
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == d {
		goto d
	}
	h = d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + i
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == D {
		goto g
	}
	k = j
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+G))) = uint8(l)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
	m.StepsLeft = b
	return
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = u
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
	goto b
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	goto f
d:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = x
	goto e
k:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	E = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = F
	goto h
}
func Fn4824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, f, o, p, q, g, r, s, t, h, u, v, e, w, x int32
	var y, i, z, A, B, C, D, j, c, k, E, F, G, l, H, I int32
	var J int32
	n = l1
	d = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == o {
		goto a
	}
	g = f
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 107
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	e = h
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == e {
		goto d
	}
	i = e
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, c)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == E {
		goto g
	}
	l = k
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(n)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
	m.StepsLeft = b
	return c
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = v
	goto c
a:
	m.StepsLeft = b - 1
	p = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = q
	goto b
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C)
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = y
	goto e
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto h
}
func Fn4836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, f, o, p, q, g, r, s, t, h, u, v, e, w, x int32
	var y, i, z, A, B, C, D, j, c, k, E, F, G, l, H, I int32
	var J int32
	n = l1
	d = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == o {
		goto a
	}
	g = f
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 108
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	e = h
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == e {
		goto d
	}
	i = e
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == E {
		goto g
	}
	l = k
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(n)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
	m.StepsLeft = b
	return c
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = v
	goto c
a:
	m.StepsLeft = b - 1
	p = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = q
	goto b
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C)
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = y
	goto e
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto h
}
func Fn4839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, o, p, q, h, r, s, t, i, u, v, d, w, x, y int32
	var j, z, k, A, l, B, C, e, D, E, F, G, n, H, I, J int32
	var K, f int32
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	h = g
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 67
	*(*uint8)(unsafe.Add(a, uint32(h+r))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	d = i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == d {
		goto d
	}
	j = d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(k)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = A + k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	e = l
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == e {
		goto g
	}
	n = e
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(n+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = v
	goto c
a:
	m.StepsLeft = b - 1
	p = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = q
	goto b
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = y
	goto e
l:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	goto i
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = G
	goto h
}
func Fn4879(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, w, x, y, b, z, h, i, d, A, j, B, C, D, k, E int32
	var F, G, l, H, I, f, J, K, L, n, N, O, P, Q, R, o int32
	var e, p, S, T, U, q, V, W, X, r, Y, Z, aa, s, ab, ac int32
	var ad, t, ae, af, g, ag, ah, ai, u, aj, ak, al, am, an int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if int32(1)<<(uint(h)%32)&121 != 0 {
		goto b
	}
	i = 0
c:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = c
	return y
b:
	i = base.B2i32(uint32(h) <= 6)
	goto c
d:
	d = b + 16
	A = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == B {
		goto e
	}
	k = j
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 107
	*(*uint8)(unsafe.Add(a, uint32(k+E))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	f = l
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == f {
		goto h
	}
	n = f
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(n+N))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 1
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R + o
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e + o
	m.StepsLeft = c - 1
	Fn4706(m, b, e)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == S {
		goto k
	}
	q = p
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(q+V))) = uint8(A)
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W + 1
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == Y {
		goto n
	}
	s = r
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ab))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	g = t
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == g {
		goto q
	}
	u = g
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aj))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 1
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return e
t:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = I
	goto g
e:
	m.StepsLeft = c - 1
	C = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = D
	goto f
u:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Q)
	goto j
h:
	m.StepsLeft = c - 1
	K = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if K == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = L
	goto i
v:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(X)
	goto m
k:
	m.StepsLeft = c - 1
	T = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = U
	goto l
w:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = af
	goto p
n:
	m.StepsLeft = c - 1
	Z = Fn11088(m, d, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = aa
	goto o
x:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(am)
	goto s
q:
	m.StepsLeft = c - 1
	ah = Fn11088(m, d, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = ai
	goto r
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, g, s, d, h, t, i, e, f, u, j, v int32
	var w, k, l int32
	var n, x, y int64
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(p)+548))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int64)(unsafe.Add(a, uint32(r+24)))
	if n&-4294967296 == -523986010112 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))+60))
	if g != 0 {
		goto c
	}
	d = 0
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = x
	if d != 0 {
		goto e
	}
	h = 8572989
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	t = m.G0
	i = 16
	e = t - i
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	m.StepsLeft = b - 1
	f = Fn5133(m, 8406462, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + i
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(u)+552))
	if j != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v&-4)+28))
	y = *(*int64)(unsafe.Add(a, uint32(w)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	k = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	m.StepsLeft = b - 1
	Fn4917(m, l0, c+24, l2, l3)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != l {
		goto i
	}
j:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	d = s
	goto d
e:
	h = d
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, 13, 8503452, f)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn4932(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, c, o, f, p, q, r, g, s, t, d, u, v, k, w int32
	var h, x, y, z, i, A, B, e, C, D, l, E, j int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = b & 3
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 1 {
		goto b
	}
	if 2 <= uint32(c) {
		goto c
	}
	i = b & -4
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if A&1 != 0 {
		goto d
	}
	e = i
e:
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if C&1 != 0 {
		goto f
	}
	l = e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l+32)))
	j = E
a:
	return j
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if 2 <= uint32(c) {
		goto i
	}
	g = b & -4
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if s&1 != 0 {
		goto j
	}
	d = g
k:
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if u&1 != 0 {
		goto l
	}
	k = d
m:
	w = *(*int32)(unsafe.Add(a, uint32(k+32)))
	return w
n:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if c == 3 {
		goto n
	}
	f = b & -4
	p = 0
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if q&1 == p {
		j = f
		goto a
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	return r & -8
j:
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	d = t & -8
	goto k
l:
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	k = v & -8
	goto m
c:
	if c == 3 {
		goto h
	}
	h = b & -4
	x = 0
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if y&1 == x {
		j = h
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	return z & -8
d:
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	e = B & -8
	goto e
f:
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	l = D & -8
	goto g
}
func Fn4945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, ae, af, ag, c, G, ah, H, q, I, ai, u, J, aj, K int32
	var L, N, ak, v, O, al, P, Q, am, an, ao, ap, aq, w, f, g int32
	var R, ar, S, r, T, as, x, U, at, V, W, X, au, y, Y, av int32
	var Z, aa, aw, ax, ay, az, aA, aB, aC, aD, k, l, ab, aE, h, n int32
	var s, aF, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, A, aQ, o int32
	var aR, aS, ac, aT, i, d, t, aU, B, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, C, D, a5, p, a6, a7 int32
	var a8, E, j, F int64
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ag)
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a8
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	if uint64(E) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 24
	G = e + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ah != 1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+256))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I != 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if N != 0 {
		goto k
	}
l:
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ap) < uint32(aq) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 19)
	a = m.M
	b = m.StepsLeft
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 32
	g = f + 128
	R = e + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ar != 1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+256))
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if T != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if X != 0 {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aw != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(az) < uint32(aA) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 20)
	a = m.M
	b = m.StepsLeft
b:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aC != 0 {
		goto u
	}
v:
	k = l1 + 32
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	l = l1 + 24
	ab = e + 8
	aE = m.G0
	h = aE - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(j) < 18446743571198377984 {
		goto e
	}
	n = base.I32_wrap_i64(j)
	s = n & -1048576
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if aG == 0 {
		goto e
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aH)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aI == 1 {
		goto w
	}
x:
	aN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aN, n, aP)
	a = m.M
	b = m.StepsLeft
e:
	F = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l))) = F
	if uint64(F) < 18446743571198377984 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if A == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(j) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	m.StepsLeft = b - 1
	Fn1422(m, A, A, h+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = h + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	aT = m.G0
	i = aT - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == ac {
		goto f
	}
	t = d & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if aU != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aV == 0 {
		goto f
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if aX == 1 {
		goto A
	}
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, a2, d, a4)
	a = m.M
	b = m.StepsLeft
f:
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if D == 0 {
		goto h
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, D, D+128, i+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = i + 16
	m.G0 = e + 16
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	u = ai
	J = I << 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(H-aj) <= 1048575 {
		goto a
	}
	K = 4
	L = J - K
	if L != 0 {
		u = u + K
		J = L
		goto F
	}
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+80))
	v = ak
	O = N << 2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(H-al) <= 1048575 {
		goto a
	}
	P = 4
	Q = O - P
	if Q != 0 {
		v = v + P
		O = Q
		goto G
	}
	goto l
m:
	m.StepsLeft = b - 1
	an = Fn1535(m, c, c+28)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto E
	}
	goto n
H:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	x = as
	U = T << 2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(S-at) <= 1048575 {
		goto b
	}
	V = 4
	W = U - V
	if W != 0 {
		x = x + V
		U = W
		goto I
	}
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(r)+80))
	y = au
	Y = X << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(S-av) <= 1048575 {
		goto b
	}
	Z = 4
	aa = Y - Z
	if aa != 0 {
		y = y + Z
		Y = aa
		goto J
	}
	goto r
s:
	m.StepsLeft = b - 1
	ax = Fn1535(m, g, f+156)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto H
	}
	goto t
u:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(aD)
	goto v
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	if aK != aM {
		goto e
	}
	goto x
g:
	if uint64(j) < 18446743571198377984 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&-1048576)))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if aR != 1 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if l == aS {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1413(m, o, h+12)
	a = m.M
	b = m.StepsLeft
	goto c
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&-1048576)))
	if aQ != 0 {
		goto c
	}
	goto z
K:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto c
A:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if aZ != a1 {
		goto f
	}
	goto B
h:
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if a6 != 1 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if k == a7 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1413(m, p+128, i+12)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if a5 != 0 {
		goto d
	}
	goto D
L:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	goto d
}
func Fn4950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, g, d, l, n, A, B, o, p, h, q, i, C, r, s int32
	var D, e, t, E, F, j, u, G, f, H, I, J, K, L, N, O int32
	var v, w, k, x, P, y int32
	var Q, R int64
	z = m.G0
	c = z - 32
	m.G0 = c
	g = l1 & 7
	if g == 3 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 7 {
		goto f
	}
	v = l0
g:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	switch g - 5 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8615868
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return y
e:
	d = c + 12
	l = m.G0
	n = l + -64
	m.G0 = n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 7 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(D)+120))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	switch t {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = int32(uint32(l1)>>3) & 255
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if u != 1 {
		goto o
	}
	if j == 0 {
		goto p
	}
	G = m.G0
	f = G - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	m.StepsLeft = b - 1
	H = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = H
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	B = Fn4935(m, l0)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto q
	}
	s = o
r:
	m.StepsLeft = b - 1
	Fn4487(m, l+-56, B, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	p = Fn4935(m, l0)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(h) < uint32(i) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(i+C) < uint32(h) {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn4922(m, p, h-i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	s = r
	goto r
a:
	m.G0 = n - -64
	goto n
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(F)
	R = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	goto a
l:
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	goto a
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	y = K
	goto b
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if int32(uint32(I)>>(uint(j)%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if u == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(N)+120))
	v = O + 20
	goto g
d:
	if g == 5 {
		goto t
	}
	x = w + k + 16
u:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P
	goto b
i:
	k = int32(uint32(l1) >> 3)
	goto d
h:
	k = int32(uint32(l1)>>3) & 536870908
	goto d
t:
	x = w - k
	goto u
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, g, h, i, j, k, l, n int32
	var o, e, p, q, f, r int64
	_ = i
	c = m.G0
	b = c + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = d - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	o = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if k == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == p {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if n == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		r = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == r {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, h, q, i, r, e, s, t, j, u, v, w, x, y, f int32
	var g, z, A, k, B, C, D, l, E, F, n, G, o, H, I, c int32
	_ = w
	p = m.G0
	d = p - 16
	m.G0 = d
	h = l1 & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(q) < 6 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32, int32, int32))(m, d+8, e, l0+24, 8505847)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, e, j, 8521935)
	a = m.M
	b = m.StepsLeft
b:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = y & -256
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&3 == 0 {
		goto d
	}
e:
	c = 0
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(c))
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	H = *(*int32)(unsafe.Add(a, uint32(o)+44))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	c = I
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if n != 0 {
		o = n
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if G != 0 {
		c = 8
		goto a
	}
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l != 0 {
		o = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+776))
	B = *(*int32)(unsafe.Add(a, uint32(k)+252))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+112))
	c = C + D
	goto a
}
func Fn4980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, j, k, s, e, t, u, l, v, w, x, g, y, f int32
	var h, z, A, n, B, C, D, o, E, F, p, G, q, H, I, c int32
	_ = x
	r = m.G0
	d = r - 16
	m.G0 = d
	i = l1 & -1048576
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j) < 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+32))
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, d+8, e, l0+24, 8505847)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, e, l, 8521935)
	a = m.M
	b = m.StepsLeft
b:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = y & -256
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&3 == g {
		goto d
	}
e:
	c = 0
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(c))
	m.G0 = d + 16
	m.StepsLeft = b
	return j
c:
	H = *(*int32)(unsafe.Add(a, uint32(q)+44))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	c = I
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if h != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if p != 0 {
		q = p
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if G != 0 {
		c = 8
		goto a
	}
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if o != 0 {
		q = o
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(A)+776))
	B = *(*int32)(unsafe.Add(a, uint32(n)+252))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(n)+112))
	c = C + D
	goto a
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var Q, e, d, b, R, f, u, S, T, U, V, v, w, x, W, X int32
	var Y, Z, k, aa, ab, ac, y, i, c, ad, z, ae, A, B, C, af int32
	var D, ag, E, F, l, ah, ai, aj, ak, G, al, am, n, an, j, H int32
	var ao, ap, o, h, aq, ar, p, as, I, at, J, q, r, s, au, av int32
	var K, L, N, aw, ax, ay, az, t, aA int32
	var aB, O, aC, P int64
	Q = m.G0
	e = Q - 32
	m.G0 = e
	if l3 == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d != 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = az
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(t)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay & -4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3
a:
	m.G0 = e + 32
	m.StepsLeft = g
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	b = e + 16
	R = m.G0
	f = R - 32
	m.G0 = f
	if d == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*uint16)(unsafe.Add(a, uint32(b)+9)) = uint16(k)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = Y & -4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
b:
	m.G0 = f + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if ab != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto b
k:
	m.StepsLeft = g - 1
	Fn4999(m, f+16, l1, l2, u)
	a = m.M
	g = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	aB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	O = int64(uint64(aB) >> 32)
	if O != 2 {
		goto m
	}
	m.StepsLeft = g - 1
	Fn4997(m, f+8, d)
	a = m.M
	g = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = U
	w = V
n:
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+9)) = uint16(x)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(x)
	goto b
m:
	v = d
	w = base.I32_wrap_i64(O)
	goto n
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ac
	aC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	P = int64(uint64(aC) >> 32)
	if P != 2 {
		goto o
	}
	y = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch i&3 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(N)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(N)
	goto a
o:
	K = l3
	L = base.I32_wrap_i64(P)
	goto e
s:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = au
	L = av
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	r = q
	s = 2
	goto c
g:
	r = l3
	s = J
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i&-4 | 1
	J = 2
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i | 3
	J = 1
	goto g
r:
	c = i & -4
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch ad&3 - 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	switch aj&3 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = 3
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i | D
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = -4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag&E | 2
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = F & E
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F&D | ah
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	r = l
	s = 1
	goto c
u:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c | z
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae&A | z
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = B & A
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = B&3 | af
	q = C
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = -4
	H = *(*int32)(unsafe.Add(a, uint32(an&j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ao&j | 1
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ap & j
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq & j
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ar&p | o
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	I = h | as&p
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = I
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = at | I&p
	q = h
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c | 1
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = am | 3
	goto d
v:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c | G
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = al&-4 | G
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c | 2
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ak&-4 | 1
	goto d
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, i, j, e, t, u, v, f, w, x int32
	var g, y, z, A, k, l, B, C, D, d, E, F, h int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	j = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + j
	e = c + j
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if f != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5002(m, l1, l2, e)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		d = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = x
f:
	if g != 0 {
		goto g
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(D)
	d = 1
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	h = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	h = 0
	goto b
d:
	h = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = f
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if k == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l != 0 {
		m.StepsLeft = b - 1
		B = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, e, l3, l4)
		a = m.M
		b = m.StepsLeft
		d = B
		goto a
	}
h:
	m.StepsLeft = b - 1
	C = Fn7006(m, l1, e, l3, l4)
	a = m.M
	b = m.StepsLeft
	d = C
	goto a
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, d, y, c, f, z, l, A, n, g, B, C, o, p, D int32
	var E, q, F, r, s, G, H, I, h, i, J, K, e, L, N, O int32
	var P, t, Q, u, j, R, v, S, T, U, V, W, X, w int32
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(y+k)))
	if c == 0 {
		goto a
	}
	f = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		goto a
	}
	l = f - -64
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-256)))))
	n = int32(uint32(c) >> 3)
	if int32(uint32(A)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if B != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == 1 {
		goto a
	}
	r = 1
	s = n&131071 + r
	G = 0
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(H)>>(uint(s)%32))&r == G {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = L + h
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	t = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if t == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	u = h
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if i != 0 {
		goto e
	}
	v = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = v
	if j != 0 {
		goto g
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if u != 0 {
		goto i
	}
	w = 0
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
b:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = 7
	p = c & o
	if p == o {
		goto k
	}
	q = p
l:
	m.StepsLeft = b - 1
	Fn3508(m, C, c&-8, q)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[7])))
	q = E
	goto l
c:
	m.StepsLeft = b - 1
	Q = Fn5002(m, l1, d+12, l3)
	a = m.M
	b = m.StepsLeft
	u = Q
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = R
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = S - 1
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	X = Fn6436(m, W, l1, l3)
	a = m.M
	b = m.StepsLeft
	w = X
	goto j
}
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, j, c, C, d, f, D, k, E, l, g, F, G, n, o, H int32
	var I, p, J, q, r, K, L, s, h, N, O, e, P, Q, R, t int32
	var u, v, w, S, T, U, V, W, x, y, z, i, X, A, Y int32
	B = m.G0
	j = 16
	c = B - j
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(C+j)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != 0 {
		goto a
	}
	k = f - -64
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-256)))))
	l = int32(uint32(d) >> 3)
	if int32(uint32(E)>>(uint(l)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if F != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J == 1 {
		goto a
	}
	q = 1
	r = l&131071 + q
	K = 0
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(L)>>(uint(r)%32))&q == K {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	s = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = P + s
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(R+16)))
	u = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if S&48 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(W&2 == 0))
	x = v
	y = s
	z = u
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto e
	}
	A = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = A
	if i != 0 {
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return y
b:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = 7
	o = d & n
	if o == n {
		goto i
	}
	p = o
j:
	m.StepsLeft = b - 1
	Fn3508(m, G, d&-8, p)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[7])))
	p = I
	goto j
c:
	m.StepsLeft = b - 1
	T = Fn5034(m, l1, c+12, l3)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = V
	y = T
	z = U
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = X
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = Y - 1
	goto h
}
func Fn5112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, f, w, V, x, J, l, K, n, t, W, y, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d, L, g, N, ah, ai, O, z, A int32
	var B, P, aj, ak, al, am, an, ao, Q, o, ap, h, p, u, aq, C int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, D, aB, q, aC, aD, aE int32
	var e, aF, i, r, v, aG, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, F, aR, s, aS, aT, aU, aV, R, S, aW, aX int32
	var T, G, j, H, aY, k, I int64
	U = m.G0
	c = U - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = c + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	J = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if J != 0 {
		goto j
	}
	R = w
	S = x
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	l = 4
	K = f + 48
	T = *(*int64)(unsafe.Add(a, uint32(K)))
	if uint64(T) < 18446743571198377984 {
		goto d
	}
	n = base.I32_wrap_i64(T)
	t = n & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if W != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if X == 0 {
		goto d
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if Z == 1 {
		goto l
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ae, n, ag)
	a = m.M
	b = m.StepsLeft
d:
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(K))) = G
	if uint64(G) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)&-1048576)))
	if d == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if L != f {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(l) < uint32(g) {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+196))
	O = ai + g
	if uint32(O) < uint32(l) {
		goto g
	}
	z = 5
	A = O
o:
	if uint32(l) < uint32(g) {
		goto p
	}
	B = g
q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	if uint32(z) < uint32(A) {
		goto r
	}
	P = z
s:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = P - B
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	Q = 16
	o = ao + Q
	ap = m.G0
	h = ap - Q
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(j) < 18446743571198377984 {
		goto e
	}
	p = base.I32_wrap_i64(j)
	u = p & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if aq != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if ar == 0 {
		goto e
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(as)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if at == 1 {
		goto u
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(C)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ay, p, aA)
	a = m.M
	b = m.StepsLeft
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o))) = H
	if uint64(H) < 18446743571198377984 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H)&-1048576)))
	if D == 0 {
		goto h
	}
	if 18446743571198377984 <= uint64(j) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, D, D, h+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h + 16
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	e = aE + 24
	aY = *(*int64)(unsafe.Add(a, uint32(e)))
	if 18446743571198377984 <= uint64(aY) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = -532575944704
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = aV
	S = aU
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		goto d
	}
	goto m
A:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto t
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ak != 0 {
		goto a
	}
	if L != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	am = *(*int32)(unsafe.Add(a, uint32(d)+172))
	an = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(am) < uint32(an) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	N = 5
	if uint32(N) < uint32(g) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = N
	A = ah + g
	goto o
p:
	B = l
	goto q
r:
	P = A
	goto s
B:
	m.StepsLeft = b - 1
	al = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto A
	}
	goto C
u:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+68))
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+172)))
	if av != ax {
		goto e
	}
	goto v
h:
	if uint64(j) < 18446743571198377984 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&-1048576)))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if aC != 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if o == aD {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1413(m, q, h+12)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&-1048576)))
	if aB != 0 {
		goto b
	}
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	goto b
y:
	aF = m.G0
	i = aF - 16
	m.G0 = i
	k = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(k) < 18446743571198377984 {
		goto f
	}
	r = base.I32_wrap_i64(k)
	v = r & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if aG != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if aH == 0 {
		goto f
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aJ == 1 {
		goto E
	}
F:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aO, r, aQ)
	a = m.M
	b = m.StepsLeft
f:
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	if uint64(I) < 18446743571198377984 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if F == 0 {
		goto i
	}
	if 18446743571198377984 <= uint64(k) {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, F, F, i+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = i + 16
	goto z
E:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		goto f
	}
	goto F
i:
	if uint64(k) < 18446743571198377984 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if aS != 1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if e == aT {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1413(m, s, i+12)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if aR != 0 {
		goto c
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	goto c
}
func Fn5161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E int64
	var p, d, i, F, G, H, q, I, e, r, J, K, L, N, O, P int32
	var c, j, Q, s, R, t, k, S, T, u, v, U, V, w, W, x int32
	var y, X, Y, z, Z, f, aa, l, ab, ac, ad, A, ae, n, af, B int32
	var ag, ah, ai, C, D, aj, ak, o, al, g int32
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18446743528248705024 <= uint64(h) {
		goto f
	}
	p = 0
g:
	switch p {
	case 0, 2:
		g = 4
		goto b
	default:
	case 4:
		goto h
	case 6:
		goto i
	case 8:
		goto j
	case 12:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 15:
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	m.StepsLeft = b - 1
	al = Fn10873(m, 8399843, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = al
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return g
m:
	g = 3
	goto b
n:
	m.StepsLeft = b
	return 6
l:
	m.StepsLeft = b
	return 7
j:
	m.StepsLeft = b
	return 5
k:
	d = base.I32_wrap_i64(h)
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if F&48 != 0 {
		l = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 25437567 {
		l = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if I&48 != 0 {
		f = d
		goto c
	}
	e = d
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 25437567 {
		f = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+672))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N == P {
		f = e
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		goto a
	}
	j = c & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto a
	}
	s = j - -64
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(R)>>(uint(t)%32))&1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if S != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W == 1 {
		goto a
	}
	x = 1
	y = t&131071 + x
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(y)%32))&x == X {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if Z&48 == 0 {
		e = c
		r = z
		goto o
	}
	f = c
c:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	l = aa
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&64 != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(n == 25515568)|base.B2i32(n == 25515592) != 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if af&48 == 0 {
		goto r
	}
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D == 0 {
		g = C
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aj == 0 {
		g = C
		goto b
	}
e:
	m.StepsLeft = b
	return 2
i:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 1
f:
	p = base.I32_wrap_i64(int64(uint64(h)>>32)) & 15
	goto g
p:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = 7
	v = c & u
	if v == u {
		goto s
	}
	w = v
t:
	m.StepsLeft = b - 1
	Fn3508(m, T, c&-8, w)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[7])))
	w = V
	goto t
q:
	m.StepsLeft = b
	return 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+132))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, B, d)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
}
func Fn5174(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, e, n, i, o, j, g, h, p, q, f, r, k, c, l, s int32
	var t, u, v, w, x int32
	b = l0
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = n & 48
	if i != 0 {
		f = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 25500332 {
		f = e
		goto b
	}
	j = b + 8
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j+8)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if p&48 != 0 {
		f = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 25500332 {
		j = g + 8
		goto d
	}
	f = h
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if r&1 != 0 {
		m.StepsLeft = d
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 0
	if base.B2i32(base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584))) == l)&base.B2i32(c != 25511464) == l {
		goto e
	}
	if i != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 25500332 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b = u
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b = s
	goto a
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if v&2 != 0 {
		b = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	b = x
	goto a
}
func Fn5251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, v, Y, o, Z, p, c, f, aa, w, x, ab, y, z, ac, A int32
	var B, i, d, j, ad, ae, g, C, D, E, h, q, F, G, H, I int32
	var J, K, af, r, L, ag, ah, k, ai, N, aj, O, ak, al, am, s int32
	var an, e, P, ao, Q, t, R, ap, S, u, T, l, n, U, aq, V int32
	var ar, as, W int32
	var at int64
	_, _, _, _, _ = ag, ah, ak, al, am
	X = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	if v == 0 {
		goto f
	}
	W = v
g:
	m.StepsLeft = b
	return W
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	o = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = int32(uint32(int32(uint32(Z)>>5)+31)>>3) & 33554428
	c = (p + 7) & 67108856
	if base.B2i32(o == 0)|base.B2i32(1024 < uint32(c)) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = w + c
	if uint32(aa) < uint32(x) {
		goto h
	}
	A = w
	B = x
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	n = A
j:
	if p != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	U = l0 + 24
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	V = l0 + 16
	at = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V))) = at&4294967291 | -541165879292
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b
	return as
m:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	W = i
	goto g
a:
	i = 0
	d = Y + 996
	j = base.B2i32(o != i)
	if 1044481 <= uint32(c) {
		goto n
	}
	if uint32(c) <= 4080 {
		goto o
	}
	g = (c + 4095) & 2093056
	C = 28 - base.I32_clz(g-1)
	m.StepsLeft = b - 1
	D = Fn3409(m, d, g, C, 16, j)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto p
	}
	h = D
q:
	q = h & -1048576
	F = int32(uint32(h)>>15) & 28
	G = q | F
	H = 1
	I = 12
	J = int32(uint32(h) >> (uint(I) % 32))
	K = H << (uint(J) % 32)
	af = *(*int32)(unsafe.Add(a, uint32(G)+52))
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = int32(int64(K) | int64(af))
	r = J&255 + int32(uint32(g)>>(uint(I)%32)) - H
	L = int32(uint32(r) >> 5)
	if uint32(r) < 256 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10874(m, L, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	ab = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if ab != 99 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = y + c
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ac) < uint32(z) {
		goto a
	}
	A = y
	B = z
	goto i
b:
	if l == 0 {
		goto m
	}
	n = l
	goto j
n:
	m.StepsLeft = b - 1
	ad = Fn3407(m, d, c, j, 0)
	a = m.M
	b = m.StepsLeft
	l = ad
	goto b
o:
	m.StepsLeft = b - 1
	ae = Fn3408(m, d, c, j, 0)
	a = m.M
	b = m.StepsLeft
	l = ae
	goto b
e:
	l = T
	goto b
p:
	m.StepsLeft = b - 1
	E = Fn3410(m, d, g, C, j)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		T = i
		goto e
	}
	h = E
	goto q
c:
	T = h
	goto e
r:
	ag = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q+L<<2)+84)), base.Ui32(int32(1)<<(uint(r)%32))))
	if o != i {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = 48
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	am = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(O)+48)), base.Ui32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)+136))
	if an != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if Q == -1 {
		goto t
	}
	t = Q
u:
	if uint32(t) <= uint32(P) {
		goto v
	}
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+72))))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+84))
	S = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if S == -1 {
		goto w
	}
	u = S
x:
	if uint32(R) < uint32(u) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, s, e, 29, R, u)
	a = m.M
	b = m.StepsLeft
d:
	goto c
s:
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q+F)+116)), base.Ui32(K)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	N = ai + g
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = N
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if uint32(N) <= uint32(aj<<3) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3683(m, k+4992)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	t = ao
	goto u
v:
	m.StepsLeft = b - 1
	Fn3485(m, s, e, 5, P, t)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	u = ap
	goto x
k:
	base.MemoryFill(m, n, int32(0), p)
	goto l
}
func Fn5263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, n, o, p, q, f, g, r, s, t, u, v, w, x int32
	var y, z, A, B, h, j, i, k, C, D, d, E, F int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 48
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	f = c + 12
	g = c + 3
	m.StepsLeft = b - 1
	r = Fn6849(m, l0, l1, f, g)
	a = m.M
	b = m.StepsLeft
	if r == e {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	u = *(*int32)(unsafe.Add(a, uint32(t)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	m.StepsLeft = b - 1
	v = Fn6849(m, l0, l1, f, g)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y | 4
	m.StepsLeft = b - 1
	z = Fn6849(m, l0, l1, f, g)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if B&-32 == 0 {
		goto b
	}
	h = 1
	j = e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	m.StepsLeft = b - 1
	i = Fn6849(m, l0, l1, f, c+3)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		d = i
		goto a
	}
	k = j + 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if uint32(k) < uint32(int32(uint32(D)>>5)) {
		h = h + 2
		j = k
		goto c
	}
	d = i
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	d = 1
	goto a
}
func Fn5272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, j, b, e, k, l, f, G, H, n, o int32
	var p, g, q, h, r, s, t, u, c, v, w, x, i, y, I, d int64
	var z, A, B, C, D int64
	var E float64
	F = m.G0
	j = 16
	b = F - j
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(e-8)))
	l = k + j
	p = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if p&23 == 20 {
		goto a
	}
	if p&16 == 0 {
		goto b
	}
	n = 32
c:
	C = *(*int64)(unsafe.Add(a, uint32(l+n)))
	o = base.I32_wrap_i64(C)
	if o < 0 {
		goto d
	}
	D = C&4294967295 | -541165879296
e:
	*(*int64)(unsafe.Add(a, uint32(e-16))) = D
f:
	m.G0 = b + 16
	return 1
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f-16))))
	if G == 0 {
		goto h
	}
	g = *(*int64)(unsafe.Add(a, uint32(f-32)))
	q = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	h = base.I64_extend_i32_u(int32(1) << (uint(H) % 32))
	r = 4294967295
	s = h & r
	t = g & r
	u = s * t
	c = 32
	v = int64(uint64(h) >> (uint(c) % 64))
	w = t * v
	x = int64(uint64(g) >> (uint(c) % 64))
	i = w + s*x
	y = u + i<<(uint(c)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(u))) + (v*x + (base.I64_extend_i32_u(base.B2i32(uint64(i) < uint64(w)))<<(uint(c)%64) | int64(uint64(i)>>(uint(c)%64)))) + (g*q + q*h)
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(I == 0) == 0 {
		goto g
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	E = base.F64_convert_i64_u(d)
	z = base.I64_reinterpret_f64(E)
	if base.F64_ne(E, base.F64_convert_i32_s(base.I32_wrap_i64(d))) != 0 {
		goto i
	}
	A = d | -541165879296
j:
	if 2147483647 < uint64(d) {
		goto k
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(e-16))) = B
	goto f
i:
	A = z
	goto j
k:
	B = z
	goto l
b:
	n = 8
	goto c
d:
	D = base.I64_reinterpret_f64(base.F64_convert_i32_u(o))
	goto e
}
func Fn5289(m *base.Module, l0 int32) {
	a := m.M
	var s, t, c, i, j, k, d, u, e, f, b, l, g, h, v, n int32
	var o int32
	var p, q, r int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(uint32(c) < 25493792)|base.B2i32(25494656 <= uint32(c)) == 0 {
		goto b
	}
	e = 1
c:
	f = 16
	b = l0 + f
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	if p&-4294967296 == -515396075520 {
		goto d
	}
	l = base.I32_wrap_i64(p) + f
e:
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
	h = base.I32_wrap_i64(q)
	if uint32(g) < uint32(h) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(h+e*n) <= uint32(g) {
		o = n
		goto a
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	return
a:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(o)
	return
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 25494368
	if uint32(c) < uint32(i) {
		goto i
	}
	j = i
j:
	if uint32(c) < 25494080 {
		goto k
	}
	k = j
l:
	d = base.I32_div_s(c-k, int32(24))
	if base.B2i32(14 < uint32(d))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(d)%32))&1 == 0) != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[34])))
	e = u
	goto c
i:
	j = 25494080
	goto j
k:
	k = 25493792
	goto l
d:
	l = f
	goto e
g:
	o = int32(uint32(g-h) >> (uint(base.I32_ctz(e)) % 32))
	goto a
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, e, l, K, aq, ar, as, s, L, at, au, g, y, N, O, av int32
	var f, P, h, i, Q, R, S, aw, ax, T, z, ay, az, aA, U, V int32
	var W, X, aB, Y, aC, aD, aE, t, aF, aG, aH, Z, aa, u, aI, aJ int32
	var v, n, ab, o, w, aK, A, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, c, ac, j, ad, aV, aW, ae, B, C, D, af, aX, aY, aZ, a0 int32
	var a1, a2, p, ag, q, x, a3, E, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, d, ah, k, ai, be, bf, aj, F, G, H, ak, bg, bh, bi int32
	var bj, bk, r int32
	var al, bl, am, bm, an, I, bn, bo, ao, J int64
	ap = m.G0
	e = ap - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l - -64)))
	if al&-4294967296 != -532575944704 {
		goto n
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(e))) = bo | -498216206336
	p = 6
	ag = l + 64
	ao = *(*int64)(unsafe.Add(a, uint32(ag)))
	if uint64(ao) < 18446743571198377984 {
		goto d
	}
	q = base.I32_wrap_i64(ao)
	x = q & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a3 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(x)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a4 == 0 {
		goto d
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a6 == 1 {
		goto o
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bb, q, bd)
	a = m.M
	b = m.StepsLeft
d:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = J
	if uint64(J) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if d == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ah != l {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(p) < uint32(k) {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aj = bf + k
	if uint32(aj) < uint32(p) {
		goto g
	}
	F = 7
	G = aj
r:
	if uint32(p) < uint32(k) {
		goto s
	}
	H = k
t:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = H
	if uint32(F) < uint32(G) {
		goto u
	}
	ak = F
v:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ak - H
w:
	r = 1
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
n:
	K = base.I32_wrap_i64(al)
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 25454256 {
		bn = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
		m.StepsLeft = b - 1
		a2 = Fn1734(m, K, l0, bn|-498216206336)
		a = m.M
		b = m.StepsLeft
		r = a2
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	at = 25516024
	au = m.G0
	g = au - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == L {
		goto x
	}
	f = N
y:
	switch f {
	case 0, 9, 10, 11:
		goto z
	case 1:
		goto A
	case 2, 3, 4:
		h = 0
		i = f
		goto a
	case 5, 6, 7:
		goto B
	default:
	case 13, 14, 15:
		goto C
	case 17, 18, 19:
		goto D
	case 21, 22, 23:
		goto E
	case 25, 26, 27:
		P = f
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if u == 0 {
		r = s
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(aI - -64))))
	am = -498216206336
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	aJ = Fn4700(m, u, l0, bl|am, bm|am)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		r = s
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(u) | -498216206336
	n = 6
	ab = v + 64
	an = *(*int64)(unsafe.Add(a, uint32(ab)))
	if uint64(an) < 18446743571198377984 {
		goto e
	}
	o = base.I32_wrap_i64(an)
	w = o & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(w)+32))
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aL == 0 {
		goto e
	}
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(aM)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aN == 1 {
		goto G
	}
H:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aS, o, aU)
	a = m.M
	b = m.StepsLeft
e:
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = I
	if uint64(I) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if c == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ac != v {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(n) < uint32(j) {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ae = aW + j
	if uint32(ae) < uint32(n) {
		goto h
	}
	B = 7
	C = ae
J:
	if uint32(n) < uint32(j) {
		goto K
	}
	D = j
L:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = D
	if uint32(B) < uint32(C) {
		goto M
	}
	af = B
N:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = af - D
O:
	r = 1
	goto f
a:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	if R == Q {
		z = Q
		goto k
	}
	S = 0
	aw = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aw == S {
		z = S
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ax&128 != 0 {
		goto P
	}
	T = 1
Q:
	z = T
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = *(*int32)(unsafe.Add(a, _consts[38]))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	U = Fn5881(m, l0, at, ay, az, h, aA)
	a = m.M
	b = m.StepsLeft
	V = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	if U != 0 {
		goto R
	}
	Z = W
	aa = V
	u = s
S:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = g + 16
	goto F
B:
	h = 2
	i = f
	goto a
j:
	h = 16
	i = P
	goto a
x:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if 16 < uint32(O) {
		P = 25
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[39]))))
	f = av
	goto y
E:
	h = 12
	i = f
	goto a
D:
	h = 8
	i = f
	goto a
A:
	h = 7
	i = f
	goto a
C:
	h = 6
	i = f
	goto a
z:
	h = 4
	i = f
	goto a
P:
	T = 2
	goto Q
R:
	X = 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB != 0 {
		t = X
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	if Y == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if aC == 0 {
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aD&16 == 0 {
		t = X
		goto i
	}
l:
	if y == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = aE & 1
i:
	m.StepsLeft = b - 1
	aF = Fn1633(m, l0, (i+z)&255, t, g+12, y)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = aH
	aa = aG
	u = aF
	goto S
T:
	t = 0
	goto i
G:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+68))
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	if aP != aR {
		goto e
	}
	goto H
U:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto O
h:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aX != 1 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if aY != 0 {
		goto c
	}
	if ac != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = v
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(a0) < uint32(a1) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	ad = 7
	if uint32(ad) < uint32(j) {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+196))
	B = ad
	C = aV + j
	goto J
K:
	D = n
	goto L
M:
	af = C
	goto N
V:
	m.StepsLeft = b - 1
	aZ = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto U
	}
	goto W
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	if a8 != ba {
		goto d
	}
	goto p
X:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto w
g:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bg != 1 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if bh != 0 {
		goto b
	}
	if ah != 0 {
		goto Y
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l
	bj = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bj) < uint32(bk) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	ai = 7
	if uint32(ai) < uint32(k) {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+196))
	F = ai
	G = be + k
	goto r
s:
	H = p
	goto t
u:
	ak = G
	goto v
Y:
	m.StepsLeft = b - 1
	bi = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto X
	}
	goto m
	goto m
}
func Fn5349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, y, W, z, A, X, Y, B, l, Z, C, n, aa, f int32
	var p, ab, ac, ad, ae, af, D, h, E, ag, ah, F, G, H, ai, I int32
	var aj, ak, al, J, K, L, q, am, an, ao, N, ap, aq, c, O, ar int32
	var r, i, as, P, at, au, av, aw, ax, ay, s, az, aA, aB, Q, aC int32
	var aD, aE, aF, aG, aH, aI, R, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var S, aS, t, aT, aU, aV, j, aW, g, e, o, aX, u, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, v, w, a8, k, a9, ba, x, bb, bc int32
	var T int32
	U = m.G0
	d = U - 32
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(V+56)))
	W = *(*int32)(unsafe.Add(a, uint32(y)+792))
	if W == 0 {
		goto j
	}
	T = 1
k:
	m.G0 = d + 32
	m.StepsLeft = b
	return T
j:
	z = 12
	A = l0 + z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	C = 16
	n = d + C
	aa = m.G0
	f = aa - C
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(d+z)))
	if p == l {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if p != ae {
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn5435(m, l0, n)
	a = m.M
	b = m.StepsLeft
	q = af
l:
	m.G0 = f + 16
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	if q == 0 {
		x = l
		goto d
	}
	N = d + 24
	ap = 25454832
	aq = m.G0
	c = aq - 48
	m.G0 = c
	O = 1
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	if ar == 0 {
		t = O
		goto e
	}
	r = c + 44
	i = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	m.StepsLeft = b - 1
	at = Fn1091(m, l0, c+12, r)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto n
	}
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
p:
	t = 0
e:
	m.G0 = c + 48
	if t == 0 {
		x = l
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(aT+56)))
	j = aV + 792
	aW = m.G0
	g = aW - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	o = e & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aY == 0 {
		goto b
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if a0 == 1 {
		goto q
	}
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, a5, e, a7)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if w == 0 {
		goto f
	}
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, w, w+128, g+8, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	x = 1
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	T = x
	goto k
u:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if D == 45 {
		goto v
	}
	h = D
w:
	if base.B2i32(28 <= uint32(h))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(h)%32))&1 == 0) != 0 {
		goto u
	}
	E = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[41])))
	m.StepsLeft = b - 1
	F = Fn5881(m, l0, 25377512, ag, p, ah, E)
	a = m.M
	b = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	if F != 0 {
		goto x
	}
	J = E
	K = H
	L = G
y:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	q = J
	goto l
v:
	h = 2
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	I = 0
	m.StepsLeft = b - 1
	aj = Fn1633(m, l0, h, base.B2i32(ai != I), f+12, I)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = aj
	K = al
	L = ak
	goto y
z:
	t = O
	goto e
g:
	S = i + 20
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if aS != 0 {
		i = S
		goto m
	}
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(R) | -498216206336
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i+14))))
	m.StepsLeft = b - 1
	aN = Fn6838(m, l0, N, r, c+24, aM&64511)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aN != 0 {
		goto g
	}
	goto p
n:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+45)))
	if aA == 0 {
		goto B
	}
C:
	if ay&-33554432 != -1610612736 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	if s != aG {
		goto h
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto g
h:
	m.StepsLeft = b - 1
	R = Fn1092(m, l0, i, r)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto A
	}
	goto o
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+1832))
	if s == aC {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+1900))
	if s == aD {
		goto i
	}
	goto C
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto b
	}
	goto r
f:
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if a9 != 1 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if j == ba {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1413(m, k+128, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if a8 != 0 {
		goto a
	}
	goto t
D:
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = 0
	goto a
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, e, f, p, g, h, i, j, k, q, r, s, d, t, u int32
	var v, w, l int32
	var n, x int64
	o = m.G0
	b = o - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n&-4294967296 == -493921239040 {
		goto a
	}
b:
	e = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, e, 1)
	a = m.M
	c = m.StepsLeft
	l = e
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
d:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(n)
	f = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = b + 16
	k = b + 28
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q&i != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	s = Fn5374(m, l0, k, j)
	a = m.M
	c = m.StepsLeft
	d = s
f:
	if d != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	l = base.B2i32(d != 0)
	goto c
a:
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if x<<32 == -493921239040 {
		goto d
	}
	goto b
e:
	m.StepsLeft = c - 1
	r = Fn5375(m, l0, k, j)
	a = m.M
	c = m.StepsLeft
	d = r
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(d) | -493921239040
	goto h
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, e, f, p, g, h, i, j, k, q, r, s, d, t, u int32
	var v, w, l int32
	var n, x int64
	o = m.G0
	b = o - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n&-4294967296 == -493921239040 {
		goto a
	}
b:
	e = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, e, 1)
	a = m.M
	c = m.StepsLeft
	l = e
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
d:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(n)
	f = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = b + 16
	k = b + 28
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q&i != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	s = Fn5375(m, l0, k, j)
	a = m.M
	c = m.StepsLeft
	d = s
f:
	if d != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	l = base.B2i32(d != 0)
	goto c
a:
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if x<<32 == -493921239040 {
		goto d
	}
	goto b
e:
	m.StepsLeft = c - 1
	r = Fn5374(m, l0, k, j)
	a = m.M
	c = m.StepsLeft
	d = r
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(d) | -493921239040
	goto h
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, e, d, j, k, l, g, n, h, o, p, f int32
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e-d) < 6 {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 48 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	switch k - 66 {
	case 0, 32:
		goto c
	default:
	case 13, 45:
		goto d
	case 22, 54:
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	p = Fn5392(m, l0, b, 10, 0, l2, l3)
	a = m.M
	c = m.StepsLeft
	f = p
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 4
	h = 8
	m.StepsLeft = c - 1
	o = Fn5392(m, l0, b+h, h, 0, l2, l3)
	a = m.M
	c = m.StepsLeft
	f = o
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 4
	g = 16
	m.StepsLeft = c - 1
	n = Fn5392(m, l0, b+g, g, 0, l2, l3)
	a = m.M
	c = m.StepsLeft
	f = n
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 4
	m.StepsLeft = c - 1
	l = Fn5392(m, l0, b+24, 2, 0, l2, l3)
	a = m.M
	c = m.StepsLeft
	f = l
	goto a
}
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, f, n, o, y, c, z, A, B, p, i, q, r, k, C int32
	var g, h, s, t, D, d, E, F, G, u, j, v, w, l, H int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if uint32(l6) < uint32(x) {
		goto e
	}
	if uint32(l6) < 16777215 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l7)))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f&1 == 0 {
		goto g
	}
h:
	c = e | 4
a:
	if l5&28 != 4 {
		goto i
	}
	i = c
j:
	if l5&1 != 0 {
		k = i
		goto c
	}
	q = i | 8192
	if l5&4 != 0 {
		goto k
	}
	r = q
l:
	if l5&8 == 0 {
		k = r
		goto c
	}
	k = q
c:
	*(*int32)(unsafe.Add(a, uint32(l7))) = k | l5<<3&16
	m.StepsLeft = b - 1
	C = Fn5461(m, l0, l2, l3, l4, l5&255|l6<<8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return C
g:
	n = f & 6
	if n != 0 {
		goto m
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if y&2 == 0 {
		c = e
		goto a
	}
	goto h
m:
	if n != 4 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f&-8)+4))
	if base.B2i32(9 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&769 == 0) != 0 {
		c = e
		goto a
	}
	c = e | 8
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+1476))
	if f == B {
		goto n
	}
	p = c | 512
o:
	i = p
	goto j
n:
	p = c
	goto o
k:
	r = i
	goto l
f:
	g = *(*int32)(unsafe.Add(a, uint32(l7)))
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h&1 == 0 {
		goto p
	}
q:
	d = g | 4
b:
	if l5&28 != 4 {
		goto r
	}
	j = d
s:
	if l5&1 != 0 {
		l = j
		goto d
	}
	v = j | 8192
	if l5&4 != 0 {
		goto t
	}
	w = v
u:
	if l5&8 == 0 {
		l = w
		goto d
	}
	l = v
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = l | l5<<3&16
	m.StepsLeft = b - 1
	H = Fn5461(m, l0, l2, l3, l4, l5&255|l6<<8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return H
p:
	s = h & 6
	if s != 0 {
		goto v
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if D&2 == 0 {
		d = g
		goto b
	}
	goto q
v:
	if s != 4 {
		d = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h&-8)+4))
	if base.B2i32(9 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&769 == 0) != 0 {
		d = g
		goto b
	}
	d = g | 8
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+1476))
	if h == G {
		goto w
	}
	u = d | 512
x:
	j = u
	goto s
w:
	u = d
	goto x
t:
	w = j
	goto u
}
func Fn5514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, v, w, n, r, c, x, h, o, i, y, d, e, z, j, f int32
	var s, p, A, B, C, D, t, u, k, g, E, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	v = *(*int32)(unsafe.Add(b, uint32(l)+968))
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+84))
	n = *(*int32)(unsafe.Add(b, uint32(w)+1324))
	if n == 0 {
		goto d
	}
	r = 1
	c = *(*int32)(unsafe.Add(b, uint32(n)+48))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n)+40)))
	if c != 0 {
		goto e
	}
	h = 0
f:
	o = c + h<<2
	i = o + h<<3
	if c == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(y) {
		j = c
		f = o
		goto a
	}
	d = h<<2 + c + 8
	e = c + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(d) {
		j = e
		f = d
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(z) < 2 {
		d = d + 8
		e = e + 4
		goto h
	}
	j = e
	f = d
a:
	if f == i {
		q = r
		goto b
	}
	s = j
	p = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	t = *(*int32)(unsafe.Add(b, uint32(D)+4))
	u = base.B2i32(t != l)
	if t == l {
		q = u
		goto b
	}
	k = s + 4
	g = p + 8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(g) {
		goto k
	}
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(E) < 2 {
		k = k + 4
		g = g + 8
		goto j
	}
k:
	if g != i {
		s = k
		p = g
		goto i
	}
	q = u
b:
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
e:
	h = r << (uint(32-x) % 32)
	goto f
g:
	j = 0
	f = o
	goto a
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, d, v, h, f, i, w, j, x, k, e, g, y, l, n, o int32
	var p, q, z, A, B, b int32
	var r, s, t int64
	u = m.G0
	d = u - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn6986(m, d+8, l0, l1)
	a = m.M
	c = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&24 != 0 {
		goto b
	}
	f = int32(uint32(h) >> 8)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = int32(uint32(w)>>6) & 31
	if uint32(j) <= uint32(f) {
		goto c
	}
	k = l0 + f<<3 + 16
d:
	e = 0
	r = *(*int64)(unsafe.Add(a, uint32(k)))
	if r&-4294967296 != -498216206336 {
		b = e
		goto a
	}
	g = base.I32_wrap_i64(r)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 25515568)&base.B2i32(n != 25515592) != 0 {
		b = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if s&8 == 0 {
		b = e
		goto a
	}
	o = base.I32_wrap_i64(s)
	p = 0
	if base.B2i32(o&16 == p)|base.B2i32(o&96 == p) != 0 {
		b = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(g+48)))
	if t&-4294967296 == -489626271744 {
		goto e
	}
	q = 0
f:
	if q != l2 {
		b = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = base.B2i32(A == B)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = x + (f-j)<<3
	goto d
b:
	b = 0
	goto a
e:
	q = base.I32_wrap_i64(t)
	goto f
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, r, s, t, e, u, v, w, x, i, g, j, y, k, z int32
	var l, f, h, A, n, o, B, C, D, E, F, b int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s+56)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+348))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+1636))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, w)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if x == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i&24 != 0 {
		goto b
	}
	g = int32(uint32(i) >> 8)
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(uint32(y)>>6) & 31
	if uint32(k) <= uint32(g) {
		goto d
	}
	l = e + g<<3 + 16
e:
	f = 0
	p = *(*int64)(unsafe.Add(a, uint32(l)))
	if p&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(p)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		b = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if B&96 != 0 {
		b = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if C != 812 {
		b = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = base.B2i32(E == F)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	b = 1
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = z + (g-k)<<3
	goto e
b:
	b = 0
	goto a
}
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, r, s, t, e, u, v, w, x, i, g, j, y, k, z int32
	var l, f, h, A, n, o, B, C, D, E, F, b int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s+56)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+356))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, w)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if x == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i&24 != 0 {
		goto b
	}
	g = int32(uint32(i) >> 8)
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(uint32(y)>>6) & 31
	if uint32(k) <= uint32(g) {
		goto d
	}
	l = e + g<<3 + 16
e:
	f = 0
	p = *(*int64)(unsafe.Add(a, uint32(l)))
	if p&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(p)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		b = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if B&96 != 0 {
		b = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if C != 822 {
		b = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = base.B2i32(E == F)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	b = 1
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = z + (g-k)<<3
	goto e
b:
	b = 0
	goto a
}
func Fn5538(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, r, s, t, e, u, v, w, x, i, g, j, y, k, z int32
	var l, f, h, A, n, o, B, C, D, E, F, b int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s+56)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+340))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+1636))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, w)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if x == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i&24 != 0 {
		goto b
	}
	g = int32(uint32(i) >> 8)
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(uint32(y)>>6) & 31
	if uint32(k) <= uint32(g) {
		goto d
	}
	l = e + g<<3 + 16
e:
	f = 0
	p = *(*int64)(unsafe.Add(a, uint32(l)))
	if p&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(p)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		b = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if B&96 != 0 {
		b = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if C != 1307 {
		b = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = base.B2i32(E == F)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	b = 1
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = z + (g-k)<<3
	goto e
b:
	b = 0
	goto a
}
func Fn5539(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, r, s, t, e, u, v, w, x, i, g, j, y, k, z int32
	var l, f, h, A, n, o, B, C, D, E, F, b int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s+56)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+484))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, w)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if x == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i&24 != 0 {
		goto b
	}
	g = int32(uint32(i) >> 8)
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(uint32(y)>>6) & 31
	if uint32(k) <= uint32(g) {
		goto d
	}
	l = e + g<<3 + 16
e:
	f = 0
	p = *(*int64)(unsafe.Add(a, uint32(l)))
	if p&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(p)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		b = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if B&96 != 0 {
		b = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if C != 1315 {
		b = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = base.B2i32(E == F)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	b = 1
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = z + (g-k)<<3
	goto e
b:
	b = 0
	goto a
}
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, j, f, x, g, k, S, p, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, c, y, e, z, ad, ae, A, q, r, s, B, af, ag, ah int32
	var ai, aj, C, h, l, ak, t, al, am, an, ao, ap, aq, ar, as, at int32
	var au, d, D, n, av, aw, E, u, F, G, H, ax, ay, az, aA, aB int32
	var I, J, i, o, aC, v, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var K, w, L, N, O, P, Q int64
	R = m.G0
	j = R - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = -523986010112
	f = 3
	x = l0 + 40
	K = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(K) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(K)
	k = g & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if T == 0 {
		goto b
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(U)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if V == 1 {
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, g, ac)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(x))) = w
	if uint64(w) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if y != l0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(f) < uint32(e) {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = ae + e
	if uint32(A) < uint32(f) {
		goto f
	}
	q = 4
	r = A
l:
	if uint32(f) < uint32(e) {
		goto m
	}
	s = e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	if uint32(q) < uint32(r) {
		goto o
	}
	B = q
p:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B - s
q:
	C = l0 + 24
	L = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(L) < 18446743571198377984 {
		goto c
	}
	h = base.I32_wrap_i64(L)
	l = h & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if ak != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if al == 0 {
		goto c
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(am)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if an == 1 {
		goto r
	}
s:
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, as, h, au)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(l1) | -489626271744
	d = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if D != l0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(n) {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	E = aw + n
	if E == 0 {
		goto g
	}
	u = E
u:
	F = base.B2i32(n != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = F
	G = 2
	if uint32(u) <= uint32(G) {
		goto v
	}
	H = u
w:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = H - F
x:
	I = l0 + 32
	N = -541165879296
	O = *(*int64)(unsafe.Add(a, uint32(I)))
	if O&-4294967296 != N {
		goto y
	}
	P = O & 4294967040
z:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(l2)&255 | P | -541165879296
	J = l0 + 16
	Q = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(Q) < 18446743571198377984 {
		goto e
	}
	i = base.I32_wrap_i64(Q)
	o = i & -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aD == 0 {
		goto e
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aE)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aF == 1 {
		goto A
	}
h:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aK, i, aM)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(J))) = -541165879296
	m.G0 = j + 16
	m.StepsLeft = b
	return
i:
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if X != Z {
		goto b
	}
	goto j
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto q
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if ag != 0 {
		goto a
	}
	if y != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ai) < uint32(aj) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	z = 4
	if uint32(z) < uint32(e) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+196))
	q = z
	r = ad + e
	goto l
m:
	s = f
	goto n
o:
	B = r
	goto p
C:
	m.StepsLeft = b - 1
	ah = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto B
	}
	goto D
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq+172)))
	if ap != ar {
		goto c
	}
	goto s
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto x
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ax != 1 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if ay != 0 {
		goto d
	}
	if D != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aA) < uint32(aB) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto d
t:
	if n != 2 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+196))
	u = av + 2
	goto u
v:
	H = G
	goto w
F:
	m.StepsLeft = b - 1
	az = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto E
	}
	goto G
y:
	P = N
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if aH != aJ {
		goto e
	}
	goto h
	goto h
}
func Fn5643(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l int64
	var b, n, f, v, w, o, g, p, h, q, r, x, y, z, A, B int32
	var C, s, D, E, d, t, F, G, H, I, J, i, u, K, L, N int32
	var j, O, P, Q, e, k, R int32
	_, _ = E, O
	if l1 != 0 {
		goto d
	}
	l = -532575944704
e:
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = l
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 7 <= uint32(f) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	o = w + f
	if uint32(o) < 6 {
		goto b
	}
	g = o
g:
	p = 6
	if uint32(p) <= uint32(f) {
		goto h
	}
	h = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	q = 7
	if uint32(g) <= uint32(q) {
		goto j
	}
	r = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r - h
	m.StepsLeft = c
	return
d:
	l = base.I64_extend_i32_u(l1) | -498216206336
	goto e
l:
	Q = m.G0
	e = Q - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	k = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	R = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = c - 1
	Fn973(m, R, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if y != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(A) < uint32(B) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if C == 0 {
		goto o
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	t = *(*int32)(unsafe.Add(a, uint32(d)+144))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+968))
	if G == 3 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if H != 99 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = J - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= uint32(i) {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = L - -1048576
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	j = *(*int32)(unsafe.Add(a, uint32(N)+68))
	O = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j)+1260)), base.Ui32(int32(1))))
	P = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+1276)), uint32(P))
	m.StepsLeft = c - 1
	Fn7353(m, j)
	a = m.M
	c = m.StepsLeft
c:
	goto a
f:
	if f != 7 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = v + 7
	goto g
h:
	h = p
	goto i
j:
	r = q
	goto k
m:
	m.StepsLeft = c - 1
	z = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto l
	}
	goto n
o:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(s)
	D = *(*int32)(unsafe.Add(a, uint32(b)+252))
	E = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+2284)), base.Ui32(s)))
	goto p
q:
	m.StepsLeft = c - 1
	Fn10874(m, i, u)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5669(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, aS, aT, ad, aU, ae, z, af, aV, e, ag, A, ah, k, ai, aj int32
	var ak, al, l, am, an, ao, ap, aW, aq, aX, B, aY, aZ, a0, b, a1 int32
	var n, a2, a3, g, o, a4, i, d, f, h, ar, C, a5, D, as, j int32
	var at, p, E, q, F, G, au, av, a6, aw, ax, ay, az, H, aA, I int32
	var J, aB, aC, aD, K, aE, L, N, r, s, t, O, aF, aG, aH, a7 int32
	var aI, P, aJ, aK, aL, Q, R, S, T, U, u, v, aM, aN, aO, V int32
	var W, X, Y, Z, w, x, aP, aQ, aR, aa, ab, ac, a8, a9, ba int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if y == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(ad) {
		goto d
	}
	ae = y + 8
	if ae != 0 {
		goto h
	}
	z = 4
i:
	if z != 0 {
		goto j
	}
	af = 4
k:
	aV = *(*int32)(unsafe.Add(a, uint32(ad<<2+af)))
	e = aV & -8
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch A - 1 {
	case 0:
		goto l
	case 1, 2, 3, 6:
		goto m
	case 4, 5:
		aq = 16777216
		goto n
	case 7:
		goto o
	default:
	}
b:
	aq = 0
n:
	m.StepsLeft = c - 1
	aX = Fn5666(m, l0, A, ag, aq)
	a = m.M
	c = m.StepsLeft
	b = aX
p:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1 == 0 {
		goto q
	}
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(a9) <= uint32(a8) {
		goto s
	}
t:
	m.StepsLeft = c
	return b
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = ae
	goto i
j:
	af = z
	goto k
c:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = c - 1
	a0 = Fn5666(m, l0, A, ag, aZ)
	a = m.M
	c = m.StepsLeft
	b = a0
	goto p
l:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if aW != 0 {
		goto b
	}
	B = ap
	goto c
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
y:
	B = k
	goto c
w:
	k = ah
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if uint32(ai) <= 14 {
		goto A
	}
B:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak != 0 {
		k = ak
		goto z
	}
	goto x
A:
	aj = int32(1) << (uint(ai) % 32)
	if aj&19871 != 0 {
		goto y
	}
	if aj&12384 != 0 {
		goto b
	}
	goto B
C:
	B = l
	goto c
u:
	l = al
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if uint32(am) <= 14 {
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ao != 0 {
		l = ao
		goto D
	}
	goto v
E:
	an = int32(1) << (uint(am) % 32)
	if an&19871 != 0 {
		goto C
	}
	if an&12384 != 0 {
		goto b
	}
	goto F
q:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+12)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+14)))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 24
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934592
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(o)
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if i&16 == o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i&7 == 0 {
		goto G
	}
	as = i & 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&2 == 0 {
		goto H
	}
	aE = i & 8
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if as != 0 {
		goto I
	}
	if aE != 0 {
		goto J
	}
	Y = d
	Z = h + d<<2
	w = L
	x = j
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 3 < uint32(aP) {
		goto a
	}
	if aP&1 != 0 {
		goto L
	}
	if uint32(Y) < uint32(p) {
		aa = w
		ab = x
		goto e
	}
	aR = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	aa = aR
	ab = x
e:
	ac = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	if ac != f {
		Y = ac
		Z = Z + 4
		w = aa
		x = ab
		goto K
	}
a:
	goto r
G:
	ar = d
	C = h + d<<2
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 3 < uint32(a5) {
		goto a
	}
	D = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if D != f {
		ar = D
		C = C + 4
		goto M
	}
	goto a
H:
	if as != 0 {
		goto N
	}
	aA = d
	I = h + d<<2
	J = j
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 3 < uint32(aB) {
		goto a
	}
	if aB&1 != 0 {
		goto P
	}
	aD = J
Q:
	K = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if K != f {
		aA = K
		I = I + 4
		J = aD
		goto O
	}
	goto a
N:
	E = d
	q = h + d<<2
	F = j
	G = at
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 3 < uint32(au) {
		goto a
	}
	if uint32(E) < uint32(p) {
		goto S
	}
	aw = G
	ax = au
T:
	if ax&1 != 0 {
		goto U
	}
	az = F
V:
	H = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if H != f {
		E = H
		q = q + 4
		F = az
		G = aw
		goto R
	}
	goto a
S:
	av = G + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(av)
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = av
	ax = a6
	goto T
U:
	ay = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = ay
	goto V
P:
	aC = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = aC
	goto Q
I:
	N = d
	r = h + d<<2
	s = L
	t = j
	O = at
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 3 < uint32(aF) {
		goto a
	}
	aG = base.B2i32(uint32(p) <= uint32(N))
	if aG == 0 {
		goto X
	}
	aI = O
	P = aF
Y:
	if P&1 != 0 {
		goto Z
	}
	aK = 0
	if base.B2i32(aG == aK)&(base.B2i32(aE == aK)|base.B2i32(uint32(P) < 4)) != 0 {
		Q = s
		R = t
		goto f
	}
	aL = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	Q = aL
	R = t
f:
	S = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if S != f {
		N = S
		r = r + 4
		s = Q
		t = R
		O = aI
		goto W
	}
	goto a
X:
	aH = O + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aH)
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = aH
	P = a7
	goto Y
Z:
	aJ = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Q = s
	R = aJ
	goto f
J:
	T = d
	U = h + d<<2
	u = L
	v = j
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 3 < uint32(aM) {
		goto a
	}
	if aM&1 != 0 {
		goto ab
	}
	if uint32(T) < uint32(p) {
		V = u
		W = v
		goto g
	}
	aO = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	V = aO
	W = v
g:
	X = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X != f {
		T = X
		U = U + 4
		u = V
		v = W
		goto aa
	}
	goto a
ab:
	aN = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	V = u
	W = aN
	goto g
L:
	aQ = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aa = w
	ab = aQ
	goto e
s:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	goto t
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, k, e, z, A, l, B, C, D, E, c, n, F, G, o, p int32
	var H, I, J, K, L, N, O, P, Q, f, q, r, s, i, R, t int32
	var S, g, u, T int32
	var v, w, j, x, h, y int64
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k == 0 {
		goto e
	}
	g = k
f:
	if g < 0 {
		goto g
	}
	x = base.I64_extend_i32_u(g) | -541165879296
h:
	h = x
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = h
	m.StepsLeft = d
	return 1
i:
	if o != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if y&-4294967296 == -515396075520 {
		goto b
	}
	u = base.I32_wrap_i64(y)
	if u == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u+40))))
	if T&8 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	m.StepsLeft = d
	return 1
e:
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z-16))))
	if A&8 != 0 {
		c = e
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if v&-4294967296 == -515396075520 {
		c = e
		goto a
	}
	l = base.I32_wrap_i64(v)
	if l == 0 {
		c = e
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if base.B2i32(w&8 == 0) == 0 {
		goto j
	}
	if w&16 == 0 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if B != 0 {
		c = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if C != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if D != 0 {
		c = 1
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	c = base.B2i32(E != 0)
a:
	n = c
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F-16)))
	o = G & 8
	if n != 0 {
		goto i
	}
	j = -541165879296
	if o == 0 {
		h = j
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 25489056 {
		h = j
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if K == 0 {
		h = j
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(p+16)))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	O = *(*int32)(unsafe.Add(a, uint32(b+32)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(uint32(f) < 25493792)|base.B2i32(25494656 <= uint32(f)) != 0 {
		goto l
	}
	q = 25494368
	if uint32(f) < uint32(q) {
		goto m
	}
	r = q
n:
	if uint32(f) < 25494080 {
		goto o
	}
	s = r
p:
	i = base.I32_div_s(f-s, int32(24))
	if base.B2i32(14 < uint32(i))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(i)%32))&1 == 0) != 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[34])))
	t = R
r:
	S = base.I32_div_u_s(N-O, t)
	g = S
	goto f
j:
	n = 1
	goto k
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = 1
	goto r
m:
	r = 25494080
	goto n
o:
	s = 25493792
	goto p
g:
	x = base.I64_reinterpret_f64(base.F64_convert_i32_u(g))
	goto h
b:
	m.StepsLeft = d - 1
	Fn11038(m, l0, 605, 0, 1)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d
	return 0
}
func Fn5913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, l, b, g, d, h, F, G, H, e, n, I, J, o int32
	var i, p, j, q, r, s, t, c, u, v, w, k, x, K, f, y int64
	var z, A, B, C int64
	var D float64
	E = m.G0
	l = 16
	b = E - l
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	h = *(*int32)(unsafe.Add(a, uint32(d+l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F != 1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	n = 0
	if base.B2i32(base.B2i32(e == 25454080)|base.B2i32(e == 25454032) == n)&base.B2i32(e != 25454056) == n {
		goto c
	}
	if e != 25489056 {
		goto a
	}
d:
	i = *(*int64)(unsafe.Add(a, uint32(h)+72))
	p = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+80)))
	j = base.I64_extend_i32_u(int32(1) << (uint(J) % 32))
	q = 4294967295
	r = j & q
	s = i & q
	t = r * s
	c = 32
	u = int64(uint64(j) >> (uint(c) % 64))
	v = s * u
	w = int64(uint64(i) >> (uint(c) % 64))
	k = v + r*w
	x = t + k<<(uint(c)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(t))) + (u*w + (base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(v)))<<(uint(c)%64) | int64(uint64(k)>>(uint(c)%64)))) + (i*p + p*j)
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if K == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return 1
a:
	B = *(*int64)(unsafe.Add(a, uint32(d+24)))
	o = base.I32_wrap_i64(B)
	if o < 0 {
		goto f
	}
	C = B&4294967295 | -541165879296
g:
	*(*int64)(unsafe.Add(a, uint32(g-16))) = C
	goto b
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+40))))
	if I&16 != 0 {
		goto d
	}
	goto a
e:
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	D = base.F64_convert_i64_u(f)
	y = base.I64_reinterpret_f64(D)
	if base.F64_ne(D, base.F64_convert_i32_s(base.I32_wrap_i64(f))) != 0 {
		goto h
	}
	z = f | -541165879296
i:
	if 2147483647 < uint64(f) {
		goto j
	}
	A = z
k:
	*(*int64)(unsafe.Add(a, uint32(g-16))) = A
	goto b
h:
	z = y
	goto i
j:
	A = y
	goto k
f:
	C = base.I64_reinterpret_f64(base.F64_convert_i32_u(o))
	goto g
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, f, ai, c, g, u, k, v, l, w, aj, A, d, n, B, ak int32
	var C, D, o, p, al, E, am, h, an, F, ao, G, H, I, J, e int32
	var K, i, L, N, O, P, q, j, Q, R, S, T, U, V, W, X int32
	var Y, r, Z, aa, s, ab, x, ap, ac, y, t, ad, ae, af, aq, ag int32
	var z int32
	ah = m.G0
	f = ah - 32
	m.G0 = f
	if l2 != 0 {
		goto e
	}
f:
	z = 1
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return z
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 < 0 {
		goto h
	}
	c = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = l2 << 1
	k = u
	v = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(w) < uint32(l) {
		goto g
	}
	if w == l {
		goto j
	}
	A = w - l
	if uint32(k) < uint32(A) {
		goto k
	}
	d = A
l:
	if d != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(n) < uint32(B) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, n, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, ai, 472, f+16, 1)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 6
	i = l2 * K & K
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(L) <= uint32(N) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if u != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, aj, 472, f, 1)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto b
r:
	base.MemoryFill(m, l1, int32(0), u)
	goto s
k:
	d = k
	goto l
m:
	base.MemoryCopy(m, l1+v, l, d)
	goto n
t:
	J = k - d
	if J != 0 {
		k = J
		v = d + v
		goto i
	}
	goto p
u:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, h, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = ak + n*12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(o) < uint32(D) {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(p) < uint32(o) {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if p != D+al {
		goto x
	}
	if uint32(p-o) < uint32(d) {
		goto w
	}
	E = d + o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am + d
	if E != p {
		goto c
	}
	h = n + 1
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(an) <= uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(F) <= uint32(h) {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = ao + h*12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H + I
	if I == 0 {
		goto u
	}
c:
	goto t
A:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = N - L
	if uint32(i) <= uint32(O) {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(P-q) < uint32(i) {
		goto a
	}
	j = i + q
	Q = P - j
	if uint32(i-O) < uint32(Q) {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(r) < uint32(Z) {
		goto D
	}
	ae = Z
	af = r
E:
	m.StepsLeft = b - 1
	Fn10874(m, af, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto f
d:
	goto a
B:
	m.StepsLeft = b - 1
	Fn2398(m, c, e, i)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	if uint32(j) <= uint32(q) {
		goto a
	}
	R = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(T) < uint32(S) {
		goto A
	}
	U = T - S
	V = j - R
	if uint32(U) < uint32(V) {
		goto G
	}
	W = V
H:
	m.StepsLeft = b - 1
	Fn2398(m, c, e, W)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) < uint32(j) {
		R = X
		goto F
	}
	goto a
G:
	W = U
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	ag = aq + y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag - s
	goto d
D:
	aa = 12
	s = Q
	ab = r
	x = Y*aa - aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = ap + x
	y = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if uint32(s) <= uint32(y) {
		goto I
	}
	t = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) < uint32(ad) {
		s = s - y
		ab = t
		x = x - 12
		goto J
	}
	ae = ad
	af = t
	goto E
}
func Fn6122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, d, C, D, o, E, F, G, H, c, p, g, I, J int32
	var q, K, L, N, O, P, Q, R, S, T, e, r, s, t, h, U int32
	var u, V, f, W, X, i, v, w, x, j, Y, k int32
	var y, z, A, B int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l-8)))
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n != 0 {
		f = n
		goto b
	}
	d = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C-16))))
	if D&8 != 0 {
		c = d
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if y&-4294967296 == -515396075520 {
		c = d
		goto a
	}
	o = base.I32_wrap_i64(y)
	if o == 0 {
		c = d
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(o+40)))
	if base.B2i32(z&8 == 0) == 0 {
		goto c
	}
	if z&16 == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if E != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if F != 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if G != 0 {
		c = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	c = base.B2i32(H != 0)
a:
	p = c
d:
	if p != 0 {
		B = -541165879296
		goto e
	}
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I-16))))
	if J&8 == g {
		f = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 25489056 {
		f = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if O == 0 {
		f = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+16)))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	R = *(*int32)(unsafe.Add(a, uint32(b+32)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(uint32(e) < 25493792)|base.B2i32(25494656 <= uint32(e)) != 0 {
		goto f
	}
	r = 25494368
	if uint32(e) < uint32(r) {
		goto g
	}
	s = r
h:
	if uint32(e) < 25494080 {
		goto i
	}
	t = s
j:
	h = base.I32_div_s(e-t, int32(24))
	if base.B2i32(14 < uint32(h))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(h)%32))&1 == 0) != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[34])))
	u = U
l:
	V = base.I32_div_u_s(Q-R, u)
	f = V
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	v = 25494368
	if uint32(i) < uint32(v) {
		goto m
	}
	w = v
n:
	if uint32(i) < 25494080 {
		goto o
	}
	x = w
p:
	j = base.I32_div_s(i-x, int32(24))
	if base.B2i32(14 < uint32(j))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(j)%32))&1 == 0) != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[42])))
	k = Y * f
	if k < 0 {
		goto r
	}
	A = base.I64_extend_i32_u(k) | -541165879296
s:
	B = A
e:
	*(*int64)(unsafe.Add(a, uint32(l-16))) = B
	return 1
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 1
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = 1
	goto l
g:
	s = 25494080
	goto h
i:
	t = 25493792
	goto j
m:
	w = 25494080
	goto n
o:
	x = 25493792
	goto p
r:
	A = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto s
}
func Fn6312(m *base.Module, l0 int64) int32 {
	var b int64
	var c, a, d, f, g, h, e, i, j, k, l, n int32
	if uint64(l0) < 18446743528248705024 {
		b = l0
	} else {
		b = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(l0)))
	}
	c = base.I32_wrap_i64(int64(uint64(b)>>48)) & 32768
	a = base.I32_wrap_i64(int64(uint64(b) >> 32))
	d = a & 2147483647
	if 2146435072 <= uint32(d) {
		if b&4503599627370495 == 0 {
			f = 0
		} else {
			f = int32(uint32(a)>>10)&511 | 512
		}
		return c | f | 31744
	}
	if 1089470464 <= uint32(d) {
		return c | 31744
	}
	g = base.I32_wrap_i64(b)
	if 1058013184 <= uint32(d) {
		h = int32(uint32(a) >> 10)
		return (h|base.B2i32(a&511|g != 0))&int32(uint32(a)>>9)&1 + (h&2097151 - 1032192 | c)
	}
	if 1046478848 <= uint32(d) {
		e = a&1048575 | 1048576
		i = int32(uint32(d) >> 20)
		j = 1018 - i
		k = int32(uint32(e) >> (uint(1019-i) % 32))
		l = -1
		n = int32(uint32(e)>>(uint(j)%32))&(k|base.B2i32(e&int32(int64(l<<(uint(j)%32))^int64(l))|g != 0))&1 + (k | c)
	} else {
		n = c
	}
	return n
}
func Fn6325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ca, e, cb, cc, cd, ce, f, ag, c, cf, cg, ah, E, ch, ci int32
	var cj, ai, ck, cl, F, cm, aj, ak, al, am, cn, co, G, cp, an, ao int32
	var ap, aq, cq, cr, H, cs, ar, as, at, I, ct, au, av, aw, ax, cu int32
	var cv, w, cw, ay, az, aA, cx, aB, aC, aD, aE, cy, cz, J, cA, aF int32
	var aG, aH, x, cB, aI, aJ, aK, cC, aL, aM, aN, aO, cD, cE, t, cF int32
	var aP, aQ, aR, cG, aS, aT, aU, cH, aV, aW, aX, aY, cI, cJ, h, i int32
	var aZ, q, cK, cL, cM, cN, a0, cO, cP, cQ, cR, cS, a1, K, y, a2 int32
	var a3, a4, L, N, cT, a5, O, a6, P, cU, cV, n, cW, Q, cX, a7 int32
	var cY, cZ, a8, u, c0, c1, a9, c2, ba, c3, c4, c5, bb, z, r, j int32
	var c6, c7, c8, bc, R, A, bd, be, bf, S, T, c9, bg, da, db, dc int32
	var bh, bi, dd, de, o, df, dg, g, U, d, dh, di, bj, V, dj, dk int32
	var dl, bk, dm, dn, W, do, bl, bm, bn, bo, dp, dq, X, dr, bp, bq int32
	var br, bs, ds, dt, Y, du, bt, bu, bv, Z, dv, bw, bx, by, bz, dw int32
	var dx, B, dy, bA, bB, bC, dz, bD, bE, bF, bG, dA, dB, aa, dC, bH int32
	var bI, bJ, C, dD, bK, bL, bM, dE, bN, bO, bP, bQ, dF, dG, v, dH int32
	var bR, bS, bT, dI, bU, bV, bW, dJ, bX, bY, bZ, b0, dK, dL, k, l int32
	var b1, s, dM, dN, dO, dP, b2, dQ, dR, dS, dT, dU, b3, ab, D, b4 int32
	var b5, b6, ac, ad, dV, b7, ae, b8, b9, p int32
	af = 0
	ca = m.G0
	e = ca - 16
	m.G0 = e
	if l2 == af {
		goto l
	}
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cb == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cc = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto g
	}
	p = af
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
l:
	p = 1
	goto c
g:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+40)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(ag)
	c = e + 12
	if uint32(f) <= 999999 {
		goto m
	}
	if uint32(f) <= 99999999 {
		goto n
	}
	J = base.I32_div_u_s(f, int32(100000000))
	if uint32(f) <= 999999999 {
		goto o
	}
	t = 1
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(t)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cF)
	aP = f - J*100000000
	aQ = 1000000
	aR = base.I32_div_u_s(aP, aQ)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(t)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cG)
	aS = aP - aR*aQ
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(t)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cH)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(t)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cI)
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32((aV-aY*aX)&aW<<(uint(t)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cJ)
	h = e + 22
a:
	i = h - c
	aZ = l4 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+104))
	if cK == 1 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(cQ-q) < uint32(i) {
		goto q
	}
	a1 = q
r:
	K = a1 + i
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = K
	if uint32(K) < uint32(q) {
		goto s
	}
	if c != 0 {
		goto t
	}
	y = 1
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a2 != 0 {
		goto v
	}
	a3 = 2
w:
	a4 = q<<1 + a3
	if uint32(i) <= 15 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn315(m, y, i, a4, K-q)
	a = m.M
	b = m.StepsLeft
f:
	O = 1
h:
	if O == 0 {
		goto y
	}
	a6 = 1
	if l2 == a6 {
		p = a6
		goto c
	}
	P = 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cU == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	cV = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		goto i
	}
	p = 0
	goto c
m:
	if uint32(f) <= 9999 {
		goto A
	}
	F = base.I32_div_u_s(f, int32(10000))
	if uint32(f) <= 99999 {
		goto B
	}
	G = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(G)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cp)
	an = f - F*10000
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(G)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(G)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cr)
	h = e + 18
	goto a
A:
	if uint32(f) <= 99 {
		goto C
	}
	ah = f & 65535
	E = base.I32_div_u_s(ah, int32(100))
	if uint32(f) <= 999 {
		goto D
	}
	ai = 1
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(ai)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((f-E*100)&65535<<(uint(ai)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cl)
	h = e + 16
	goto a
C:
	if !(uint32(f) <= 9) {
		cg = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cg)
		h = e + 14
		goto a
	}
	cf = f | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cf)
	h = e + 13
	goto a
D:
	ch = E | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	ci = base.I32_rem_u_s(ah, int32(100))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cj)
	h = e + 15
	goto a
B:
	cm = F | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	aj = base.I32_rem_u_s(f, int32(10000))
	ak = 100
	al = base.I32_div_u_s(aj, ak)
	am = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(am)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32((aj-al*ak)&65535<<(uint(am)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(co)
	h = e + 17
	goto a
n:
	H = base.I32_div_u_s(f, int32(1000000))
	if !(uint32(f) <= 9999999) {
		w = 1
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(H<<(uint(w)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cw)
		ay = f - H*1000000
		az = 10000
		aA = base.I32_div_u_s(ay, az)
		cx = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(w)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cx)
		aB = ay - aA*az
		aC = 65535
		aD = 100
		aE = base.I32_div_u_s(aB&aC, aD)
		cy = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(w)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cy)
		cz = int32(*(*uint16)(unsafe.Add(a, uint32((aB-aE*aD)&aC<<(uint(w)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cz)
		h = e + 20
		goto a
	}
	cs = H + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cs)
	ar = base.I32_rem_u_s(f, int32(1000000))
	as = 10000
	at = base.I32_div_u_s(ar, as)
	I = 1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(I)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ct)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(I)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cu)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(I)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cv)
	h = e + 19
	goto a
o:
	cA = J | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cA)
	aF = base.I32_rem_u_s(f, int32(100000000))
	aG = 1000000
	aH = base.I32_div_u_s(aF, aG)
	x = 1
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(x)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cB)
	aI = aF - aH*aG
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(x)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cC)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(x)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cD)
	cE = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(x)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cE)
	h = e + 21
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cL = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(cL) < uint32(i+q) {
		goto E
	}
	a0 = q
F:
	if i != 0 {
		goto G
	}
H:
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = cP + i
	goto f
E:
	m.StepsLeft = b - 1
	cM = Fn1105(m, aZ, i)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		cN = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		a0 = cN
		goto F
	}
	O = 0
	goto h
G:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	base.MemoryCopy(m, cO+a0, c, i)
	goto H
q:
	m.StepsLeft = b - 1
	cR = Fn1106(m, aZ, i)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		cS = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		a1 = cS
		goto r
	}
	O = 0
	goto h
t:
	y = c
	goto u
v:
	a3 = a2
	goto w
x:
	if c == h {
		goto f
	}
	L = a4
	N = y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(cT)
	a5 = N + 1
	if uint32(a5) < uint32(i+y) {
		L = L + 2
		N = a5
		goto I
	}
	goto f
y:
	p = 0
	goto c
J:
	p = b8
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cW == 0 {
		goto K
	}
	Q = l4 + 4
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+104))
	if cX != 1 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7&1024 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	c4 = Fn5134(m, l4)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		goto j
	}
	o = 0
d:
	if o == 0 {
		p = 0
		goto c
	}
K:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+40)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(dg+P))))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(U)
	d = e + 12
	if uint32(g) <= 999999 {
		goto M
	}
	if uint32(g) <= 99999999 {
		goto N
	}
	aa = base.I32_div_u_s(g, int32(100000000))
	if uint32(g) <= 999999999 {
		goto O
	}
	v = 1
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(v)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dH)
	bR = g - aa*100000000
	bS = 1000000
	bT = base.I32_div_u_s(bR, bS)
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<(uint(v)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(dI)
	bU = bR - bT*bS
	bV = 10000
	bW = base.I32_div_u_s(bU, bV)
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<(uint(v)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dJ)
	bX = bU - bW*bV
	bY = 65535
	bZ = 100
	b0 = base.I32_div_u_s(bX&bY, bZ)
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<(uint(v)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dK)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32((bX-b0*bZ)&bY<<(uint(v)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(dL)
	k = e + 22
b:
	l = k - d
	b1 = l4 + 4
	s = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(l4)+104))
	if dM == 1 {
		goto P
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(dS-s) < uint32(l) {
		goto Q
	}
	b3 = s
R:
	ab = b3 + l
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = ab
	if uint32(ab) < uint32(s) {
		goto S
	}
	if d != 0 {
		goto T
	}
	D = 1
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b4 != 0 {
		goto V
	}
	b5 = 2
W:
	b6 = s<<1 + b5
	if uint32(l) <= 15 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn315(m, D, l, b6, ab-s)
	a = m.M
	b = m.StepsLeft
e:
	ae = 1
k:
	if ae == 0 {
		p = U
		goto c
	}
	b8 = 1
	b9 = P + b8
	if l2 != b9 {
		P = b9
		goto z
	}
	goto J
j:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if bb&64 != 0 {
		goto Y
	}
	z = c5
Z:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bb&1024 != 0 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(da) < uint32(j+r) {
		goto ab
	}
	bh = r
ac:
	bi = j << 1
	if bi != 0 {
		goto ad
	}
ae:
	de = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = de + j
af:
	o = 1
	goto d
L:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cZ) < uint32(a8+u) {
		goto ag
	}
	a9 = a8
ah:
	if u != 0 {
		goto ai
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = c3 + u
	o = 1
	goto d
ag:
	m.StepsLeft = b - 1
	c0 = Fn1105(m, Q, u)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		a9 = c1
		goto ah
	}
	o = 0
	goto d
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a7&64 != 0 {
		goto ak
	}
	ba = cY
al:
	base.MemoryCopy(m, c2+a9, ba, u)
	goto aj
ak:
	ba = n + 8
	goto al
Y:
	z = n + 8
	goto Z
am:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(c6-r) < uint32(j) {
		goto an
	}
	bc = r
ao:
	R = bc + j
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = R
	if uint32(R) < uint32(r) {
		goto am
	}
	if z != 0 {
		goto ap
	}
	A = 1
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bd != 0 {
		goto ar
	}
	be = 2
as:
	bf = r<<1 + be
	if uint32(j) <= 15 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn315(m, A, j, bf, R-r)
	a = m.M
	b = m.StepsLeft
	o = 1
	goto d
an:
	m.StepsLeft = b - 1
	c7 = Fn1106(m, Q, j)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		c8 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		bc = c8
		goto ao
	}
	o = 0
	goto d
ap:
	A = z
	goto aq
ar:
	be = bd
	goto as
at:
	if j == 0 {
		goto au
	}
	S = bf
	T = A
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(c9)
	bg = T + 1
	if uint32(bg) < uint32(A+j) {
		S = S + 2
		T = bg
		goto av
	}
	goto af
au:
	o = 1
	goto d
ab:
	m.StepsLeft = b - 1
	db = Fn1106(m, Q, j)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		bh = dc
		goto ac
	}
	o = 0
	goto d
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	base.MemoryCopy(m, dd+bh<<1, z, bi)
	goto ae
M:
	if uint32(g) <= 9999 {
		goto aw
	}
	W = base.I32_div_u_s(g, int32(10000))
	if uint32(g) <= 99999 {
		goto ax
	}
	X = 1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(X)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dr)
	bp = g - W*10000
	bq = 65535
	br = 100
	bs = base.I32_div_u_s(bp&bq, br)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<(uint(X)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32((bp-bs*br)&bq<<(uint(X)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dt)
	k = e + 18
	goto b
aw:
	if uint32(g) <= 99 {
		goto ay
	}
	bj = g & 65535
	V = base.I32_div_u_s(bj, int32(100))
	if uint32(g) <= 999 {
		goto az
	}
	bk = 1
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(bk)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32((g-V*100)&65535<<(uint(bk)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(dn)
	k = e + 16
	goto b
ay:
	if !(uint32(g) <= 9) {
		di = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(di)
		k = e + 14
		goto b
	}
	dh = g | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dh)
	k = e + 13
	goto b
az:
	dj = V | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dj)
	dk = base.I32_rem_u_s(bj, int32(100))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(dl)
	k = e + 15
	goto b
ax:
	do = W | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(do)
	bl = base.I32_rem_u_s(g, int32(10000))
	bm = 100
	bn = base.I32_div_u_s(bl, bm)
	bo = 1
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(bo)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32((bl-bn*bm)&65535<<(uint(bo)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(dq)
	k = e + 17
	goto b
N:
	Y = base.I32_div_u_s(g, int32(1000000))
	if !(uint32(g) <= 9999999) {
		B = 1
		dy = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(B)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dy)
		bA = g - Y*1000000
		bB = 10000
		bC = base.I32_div_u_s(bA, bB)
		dz = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<(uint(B)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(dz)
		bD = bA - bC*bB
		bE = 65535
		bF = 100
		bG = base.I32_div_u_s(bD&bE, bF)
		dA = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<(uint(B)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dA)
		dB = int32(*(*uint16)(unsafe.Add(a, uint32((bD-bG*bF)&bE<<(uint(B)%32))+uint32(_consts[43]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dB)
		k = e + 20
		goto b
	}
	du = Y + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(du)
	bt = base.I32_rem_u_s(g, int32(1000000))
	bu = 10000
	bv = base.I32_div_u_s(bt, bu)
	Z = 1
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(Z)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(dv)
	bw = bt - bv*bu
	bx = 65535
	by = 100
	bz = base.I32_div_u_s(bw&bx, by)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<(uint(Z)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(dw)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32((bw-bz*by)&bx<<(uint(Z)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(dx)
	k = e + 19
	goto b
O:
	dC = aa | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dC)
	bH = base.I32_rem_u_s(g, int32(100000000))
	bI = 1000000
	bJ = base.I32_div_u_s(bH, bI)
	C = 1
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<(uint(C)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(dD)
	bK = bH - bJ*bI
	bL = 10000
	bM = base.I32_div_u_s(bK, bL)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<(uint(C)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(dE)
	bN = bK - bM*bL
	bO = 65535
	bP = 100
	bQ = base.I32_div_u_s(bN&bO, bP)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<(uint(C)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(dF)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32((bN-bQ*bP)&bO<<(uint(C)%32))+uint32(_consts[43]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(dG)
	k = e + 21
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dN = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(dN) < uint32(l+s) {
		goto aA
	}
	b2 = s
aB:
	if l != 0 {
		goto aC
	}
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = dR + l
	goto e
aA:
	m.StepsLeft = b - 1
	dO = Fn1105(m, b1, l)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		dP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		b2 = dP
		goto aB
	}
	ae = 0
	goto k
aC:
	dQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	base.MemoryCopy(m, dQ+b2, d, l)
	goto aD
Q:
	m.StepsLeft = b - 1
	dT = Fn1106(m, b1, l)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		dU = *(*int32)(unsafe.Add(a, uint32(l4)+16))
		b3 = dU
		goto R
	}
	ae = 0
	goto k
T:
	D = d
	goto U
V:
	b5 = b4
	goto W
X:
	if d == k {
		goto e
	}
	ac = b6
	ad = D
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(dV)
	b7 = ad + 1
	if uint32(b7) < uint32(l+D) {
		ac = ac + 2
		ad = b7
		goto aE
	}
	goto e
	goto e
}
func Fn6332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, D, E, l, F, G, H, I, b, n, J, K, o, L, N int32
	var O, P, Q, R, S, T, U, d, p, q, r, g, V, s, W, t int32
	var X, e, h, u, v, w, x, i, y, z int32
	var A, B, j, f, C int64
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k != 0 {
		goto c
	}
	c = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D-16))))
	if E&8 != 0 {
		b = c
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if A&-4294967296 == -515396075520 {
		b = c
		goto a
	}
	l = base.I32_wrap_i64(A)
	if l == 0 {
		b = c
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if base.B2i32(B&8 == 0) == 0 {
		goto d
	}
	if B&16 == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if F != 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G != 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if H != 0 {
		b = 1
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	b = base.B2i32(I != 0)
a:
	n = b
e:
	if n != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J-16))))
	if K&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 25489056 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	S = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494656 <= uint32(d)) != 0 {
		goto f
	}
	p = 25494368
	if uint32(d) < uint32(p) {
		goto g
	}
	q = p
h:
	if uint32(d) < 25494080 {
		goto i
	}
	r = q
j:
	g = base.I32_div_s(d-r, int32(24))
	if base.B2i32(14 < uint32(g))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(g)%32))&1 == 0) != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[34])))
	s = V
l:
	W = base.I32_div_u_s(R-S, s)
	t = W
m:
	if uint32(t) <= uint32(l1) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(j) < 18446743528248705024 {
		goto n
	}
	f = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(j)))
o:
	e = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1082 < uint32(e)) != 0 {
		goto p
	}
	h = (e - 1023) & 65535
	u = 52
	if 1076 <= uint32(e) {
		goto q
	}
	C = int64(uint64(f) >> (uint(base.I64_extend_i32_u(u-h)) % 64))
r:
	v = base.I32_wrap_i64(C)
	w = 1
	x = w << (uint(h) % 32)
	if uint32(e) < 1031 {
		goto s
	}
	i = v
t:
	if f < 0 {
		goto u
	}
	y = i
v:
	z = y
w:
	*(*uint8)(unsafe.Add(a, uint32(X+l1))) = uint8(z)
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = k
	goto m
d:
	n = 1
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 1
	goto l
g:
	q = 25494080
	goto h
i:
	r = 25493792
	goto j
n:
	f = j
	goto o
p:
	z = 0
	goto w
q:
	C = f << (uint(base.I64_extend_i32_u(h-u)) % 64)
	goto r
s:
	i = int32(int64(v&(x-w)) + int64(x))
	goto t
u:
	y = 0 - i
	goto v
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, D, E, l, F, G, H, I, b, n, J, K, o, L, N int32
	var O, P, Q, R, S, T, U, d, p, q, r, g, V, s, W, t int32
	var X, e, h, u, v, w, x, i, y, z int32
	var A, B, j, f, C int64
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k != 0 {
		goto c
	}
	c = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D-16))))
	if E&8 != 0 {
		b = c
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if A&-4294967296 == -515396075520 {
		b = c
		goto a
	}
	l = base.I32_wrap_i64(A)
	if l == 0 {
		b = c
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if base.B2i32(B&8 == 0) == 0 {
		goto d
	}
	if B&16 == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if F != 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G != 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if H != 0 {
		b = 1
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	b = base.B2i32(I != 0)
a:
	n = b
e:
	if n != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J-16))))
	if K&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 25489056 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	S = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494656 <= uint32(d)) != 0 {
		goto f
	}
	p = 25494368
	if uint32(d) < uint32(p) {
		goto g
	}
	q = p
h:
	if uint32(d) < 25494080 {
		goto i
	}
	r = q
j:
	g = base.I32_div_s(d-r, int32(24))
	if base.B2i32(14 < uint32(g))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(g)%32))&1 == 0) != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[34])))
	s = V
l:
	W = base.I32_div_u_s(R-S, s)
	t = W
m:
	if uint32(t) <= uint32(l1) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(j) < 18446743528248705024 {
		goto n
	}
	f = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(j)))
o:
	e = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1090 < uint32(e)) != 0 {
		goto p
	}
	h = (e - 1023) & 65535
	u = 52
	if 1076 <= uint32(e) {
		goto q
	}
	C = int64(uint64(f) >> (uint(base.I64_extend_i32_u(u-h)) % 64))
r:
	v = base.I32_wrap_i64(C)
	w = 1
	x = w << (uint(h) % 32)
	if uint32(e) < 1039 {
		goto s
	}
	i = v
t:
	if f < 0 {
		goto u
	}
	y = i
v:
	z = y
w:
	*(*uint16)(unsafe.Add(a, uint32(X+l1<<1))) = uint16(z)
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = k
	goto m
d:
	n = 1
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 1
	goto l
g:
	q = 25494080
	goto h
i:
	r = 25493792
	goto j
n:
	f = j
	goto o
p:
	z = 0
	goto w
q:
	C = f << (uint(base.I64_extend_i32_u(h-u)) % 64)
	goto r
s:
	i = int32(int64(v&(x-w)) + int64(x))
	goto t
u:
	y = 0 - i
	goto v
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, D, E, l, F, G, H, I, b, n, J, K, o, L, N int32
	var O, P, Q, R, S, T, U, d, p, q, r, g, V, s, W, t int32
	var X, e, h, u, v, w, x, i, y, z int32
	var A, B, j, f, C int64
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if k != 0 {
		goto c
	}
	c = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D-16))))
	if E&8 != 0 {
		b = c
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if A&-4294967296 == -515396075520 {
		b = c
		goto a
	}
	l = base.I32_wrap_i64(A)
	if l == 0 {
		b = c
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if base.B2i32(B&8 == 0) == 0 {
		goto d
	}
	if B&16 == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if F != 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G != 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if H != 0 {
		b = 1
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	b = base.B2i32(I != 0)
a:
	n = b
e:
	if n != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J-16))))
	if K&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 25489056 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	S = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494656 <= uint32(d)) != 0 {
		goto f
	}
	p = 25494368
	if uint32(d) < uint32(p) {
		goto g
	}
	q = p
h:
	if uint32(d) < 25494080 {
		goto i
	}
	r = q
j:
	g = base.I32_div_s(d-r, int32(24))
	if base.B2i32(14 < uint32(g))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(g)%32))&1 == 0) != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[34])))
	s = V
l:
	W = base.I32_div_u_s(R-S, s)
	t = W
m:
	if uint32(t) <= uint32(l1) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(j) < 18446743528248705024 {
		goto n
	}
	f = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(j)))
o:
	e = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1106 < uint32(e)) != 0 {
		goto p
	}
	h = (e - 1023) & 65535
	u = 52
	if 1076 <= uint32(e) {
		goto q
	}
	C = int64(uint64(f) >> (uint(base.I64_extend_i32_u(u-h)) % 64))
r:
	v = base.I32_wrap_i64(C)
	w = 1
	x = w << (uint(h) % 32)
	if uint32(e) < 1055 {
		goto s
	}
	i = v
t:
	if f < 0 {
		goto u
	}
	y = i
v:
	z = y
w:
	*(*int32)(unsafe.Add(a, uint32(X+l1<<2))) = z
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = k
	goto m
d:
	n = 1
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 1
	goto l
g:
	q = 25494080
	goto h
i:
	r = 25493792
	goto j
n:
	f = j
	goto o
p:
	z = 0
	goto w
q:
	C = f << (uint(base.I64_extend_i32_u(h-u)) % 64)
	goto r
s:
	i = int32(int64(v&(x-w)) + int64(x))
	goto t
u:
	y = 0 - i
	goto v
}
func Fn6432(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, t, d, u, e, v, j, w, x, y, z, A, g, k int32
	var B, h, C, D, E, l, F, G, H, n, i, I, J int32
	var o, p, q, K, L, r, N int64
	_, _ = E, I
	s = m.G0
	c = s - 1072
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn926(m, 8550210)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
	} else {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		if t == 0 {
		} else {
			d = c + 48
			u = m.G0
			e = u - 16
			m.G0 = e
			v = *(*int32)(unsafe.Add(a, _consts[44]))
			m.StepsLeft = b - 1
			j = Fn918(m, v, 1, e+8)
			a = m.M
			b = m.StepsLeft
			if j != 0 {
				w = m.G1
				*(*int32)(unsafe.Add(a, uint32(w+40))) = j
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				o = *(*int64)(unsafe.Add(a, uint32(e)+8))
				p = 1000000000
				q = base.I64_div_u_s(o, p)
				*(*int64)(unsafe.Add(a, uint32(d))) = q
				K = o - q*p
				*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(K)
			}
			m.G0 = e + 16
			x = *(*int32)(unsafe.Add(a, uint32(c)+56))
			L = *(*int64)(unsafe.Add(a, uint32(c)+48))
			y = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[45])), base.Ui32(int32(1))))
			z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			*(*int32)(unsafe.Add(a, uint32(c+36))) = y
			*(*int32)(unsafe.Add(a, uint32(c+32))) = z
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
			A = base.I32_div_s(x, int32(1000))
			r = 1000000
			N = base.I64_div_s(base.I64_extend_i32_s(A)+L*r, r)
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
			g = 16
			k = c + g
			B = m.G0
			h = B - g
			m.G0 = h
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
			m.StepsLeft = b - 1
			C = Fn996(m, d, 1024, 8469032, k)
			a = m.M
			b = m.StepsLeft
			m.G0 = h + g
			if 1024 <= uint32(C) {
				D = *(*int32)(unsafe.Add(a, _consts[20]))
				m.StepsLeft = b - 1
				E = Fn985(m, 8635206, 56, 1, D)
				a = m.M
				b = m.StepsLeft
			} else {
				m.StepsLeft = b - 1
				l = Fn972(m, c+48, 8402712)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
				if l != 0 {
					F = 1
					*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
					G = *(*int32)(unsafe.Add(a, _consts[20]))
					H = m.G0
					n = 16
					i = H - n
					m.G0 = i
					*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
					m.StepsLeft = b - 1
					I = Fn1052(m, G, 8636937, c)
					a = m.M
					b = m.StepsLeft
					m.G0 = i + n
				}
				J = 1
				*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(J)
			}
		}
	}
	m.G0 = c + 1072
	m.StepsLeft = b
	return
}
func Fn6445(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, c, s, t, u, f, g, v, w, x, h, i int32
	var j, y, d, z, A, B, k, C, D, E, F, G, H, l, I, n int32
	var J int32
	var K, L int64
	_, _, _, _ = q, x, B, E
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == c {
		goto d
	}
	i = f << 2
	if 12 <= uint32(i) {
		goto e
	}
	d = 4
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(d)>>(uint(32-A)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn1130(m, l1, d, 0)
	a = m.M
	b = m.StepsLeft
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch k {
	case 0, 4:
		goto g
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+48)), base.Ui32(D<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+36)) = 4
i:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(12)<<(uint(32-p)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto j
	}
k:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = L&-256 + 286
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(int32(12)<<(uint(32-w)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
e:
	j = 1
	y = base.I32_div_u_s(i|2, int32(3))
	d = j << (uint(0-base.I32_clz(y-j)) % 32)
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	n = I << 2
	if n == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	base.MemoryCopy(m, int32(4), J, n)
	m.StepsLeft = b
	return
}
func Fn6470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, f, p, q, r, s, t, u, g, c, d, v, h, e int32
	var w, x, i, j, k, z, y int32
	l = 0
	n = 1
	if l1 != n {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 2 {
		j = n
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto e
	}
	if 536870911 < uint32(c) {
		goto f
	}
	d = 1
	v = c << 2
	h = g
	e = c<<(uint(d)%32) | base.B2i32(uint32(d) < uint32(d<<(uint(0-base.I32_clz(v-d))%32)-v))
b:
	w = 1
	m.StepsLeft = a - 1
	x = Fn1064(m, h, e<<(uint(w)%32))
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	i = w
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	k = Fn1061(m, j<<1)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	y = z << 1
	if y != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return 1
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = o + l1
	if base.B2i32(uint32(f) < uint32(o))|base.B2i32(536870911 < uint32(f)) != 0 {
		i = l
		goto c
	}
	p = 0
	q = 1
	r = (p - base.I32_clz(f<<(uint(q)%32)-q)) & 31
	if r == p {
		i = l
		goto c
	}
	s = 1
	t = int32(uint32(s<<(uint(r)%32)) >> (uint(s) % 32))
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u != 2 {
		h = u
		e = t
		goto b
	}
	j = t
	goto a
e:
	h = g
	e = 1
	goto b
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, k, int32(2), y)
	goto j
}
func Fn6479(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, f, l, n, g, h, o, p, q, r, i, s, t, u int32
	var j, e, v, w, x, y int32
	var z, A int64
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 8 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto f
	}
a:
	q = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return y
c:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	y = 1
	goto b
g:
	i = 1
	s = 0
	t = d << 4
	u = d<<(uint(i)%32) | base.B2i32(7 < uint32(i<<(uint(s-base.I32_clz(t-i))%32)-t))
	m.StepsLeft = a - 1
	j = Fn1061(m, u<<3)
	b = m.M
	a = m.StepsLeft
	if j == s {
		y = k
		goto b
	}
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int64)(unsafe.Add(b, uint32(c+e)))
	*(*int64)(unsafe.Add(b, uint32(e+j))) = A
	v = e + 8
	if uint32(c+v) < uint32(c+d<<3) {
		e = v
		goto h
	}
	w = j
	x = u
	goto c
i:
	m.StepsLeft = a - 1
	r = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		w = r
		x = 1
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	if uint32(d) < 134217728 {
		goto g
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	n = 8
	g = f
	h = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(g))) = z
	o = 8
	p = h + o
	if uint32(p) < uint32(l<<3+n) {
		g = g + o
		h = p
		goto j
	}
	goto a
	goto a
}
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, P, t, b, Q, R, S, h, e, T, U, g, u, V, W, v int32
	var w, X, j, x, i, y, k, l, z, A, B, C, Y, D, E, F int32
	var G, n, o, p, H, Z, I, J, K, q, aa, f, ab, ac, r, s int32
	var ad, ae, L, af, N, ag, ah, ai, aj, ak, O int32
	var al, am int64
	d = 0
	P = m.G0
	t = 32
	b = P - t
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+t)))
	S = *(*int32)(unsafe.Add(a, uint32(R+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	h = S + 104
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if T == d {
		f = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if U == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = e & 7
	if u != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 192
	if W&v == v {
		goto e
	}
	w = 20
f:
	X = *(*int32)(unsafe.Add(a, uint32(e+w)))
	j = X
b:
	x = j * -1640531527
	if uint32(x) <= 1 {
		goto g
	}
	i = x & -2
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = int32(uint32(i) >> (uint(y) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if l == 0 {
		f = d
		goto a
	}
	z = 32 - y
	if g != 0 {
		goto i
	}
	A = 0
j:
	B = g + A<<2
	if i == l&-2 {
		goto k
	}
l:
	D = -1
	E = int32(int64(D<<(uint(z)%32)) ^ int64(D))
	F = E & (k + 1)
	G = *(*int32)(unsafe.Add(a, uint32(g+F<<2)))
	if G == 0 {
		f = d
		goto a
	}
	n = 2
	o = G
	p = F
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == o&-2 {
		goto n
	}
o:
	I = (n + p) & E
	J = *(*int32)(unsafe.Add(a, uint32(g+I<<2)))
	if J != 0 {
		n = n + 1
		o = J
		p = I
		goto m
	}
	f = d
a:
	if f != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	m.StepsLeft = c - 1
	ai = Fn6978(m, l0, b+16, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	O = ai
q:
	m.G0 = b + 32
	m.StepsLeft = c
	return O
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u != 4 {
		j = e * -1640531527
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	j = V
	goto b
e:
	w = 28
	goto f
g:
	i = -2
	goto h
i:
	A = int32(1) << (uint(z) % 32)
	goto j
c:
	if uint32(K) < 2 {
		f = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aa
	al = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = al | 4294967296
	f = 1
	goto a
k:
	C = B + k*12
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y == e {
		K = l
		q = C
		goto c
	}
	goto l
n:
	H = B + p*12
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z == e {
		K = o
		q = H
		goto c
	}
	goto o
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ab == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = int32(uint32(ac) >> 8)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	L = int32(uint32(ae)>>6) & 31
	if uint32(r) < uint32(L) {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	N = af + (r-L)<<3
t:
	am = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = am
	O = 1
	goto q
s:
	N = s + r<<3 + 16
	goto t
}
func Fn6505(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, e, o, aC, D, E, f, F, aD, aE, c, aF, g, G, p, H int32
	var j, I, J, K, L, q, N, O, P, aG, Q, R, S, T, U, r int32
	var s, t, V, aH, W, X, Y, u, v, Z, aI, aJ, aa, ab, aK, aL int32
	var k, aM, aN, ac, ad, ae, h, af, aO, aP, d, aQ, i, ag, w, ah int32
	var l, ai, aj, ak, al, x, am, an, ao, aR, ap, aq, ar, as, at, y int32
	var z, A, au, aS, av, aw, ax, B, C, ay, aT, aU, az, aA, aV, aW int32
	var n, aX, aY int32
	_, _ = aM, aX
	aB = m.G0
	e = aB - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aC&1 != 0 {
		goto e
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ae == ac {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if h == 0 {
		goto a
	}
	af = ad + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aO != 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if af == aP {
		goto f
	}
	d = h + 128
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = -2
	w = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = w * -480352335
	if uint32(ah) <= 1 {
		goto g
	}
	l = ah & ag
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = int32(uint32(l) >> (uint(ai) % 32))
	ak = aj << 2
	al = i + ak
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	if x == 0 {
		goto a
	}
	am = 32 - ai
	if i != 0 {
		goto i
	}
	an = 0
j:
	ao = i + an<<2
	if l == x&-2 {
		goto k
	}
l:
	ap = -1
	aq = int32(int64(ap<<(uint(am)%32)) ^ int64(ap))
	ar = aq & (aj + 1)
	as = i + ar<<2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto a
	}
	y = 2
	z = at
	A = ar
	au = as
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == z&-2 {
		goto n
	}
o:
	av = (y + A) & aq
	aw = i + av<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		y = y + 1
		z = ax
		A = av
		au = aw
		goto m
	}
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aY - 1
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if f == 0 {
		goto b
	}
	F = D + 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aD != 1 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if F == aE {
		goto p
	}
	c = f + 128
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = -2
	p = *(*int32)(unsafe.Add(a, uint32(e+8)))
	H = p * -480352335
	if uint32(H) <= 1 {
		goto q
	}
	j = H & G
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(uint32(j) >> (uint(I) % 32))
	K = J << 2
	L = g + K
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if q == 0 {
		goto b
	}
	N = 32 - I
	if g != 0 {
		goto s
	}
	O = 0
t:
	P = g + O<<2
	if j == q&-2 {
		goto u
	}
v:
	Q = -1
	R = int32(int64(Q<<(uint(N)%32)) ^ int64(Q))
	S = R & (J + 1)
	T = g + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto b
	}
	r = 2
	s = U
	t = S
	V = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto x
	}
y:
	W = (r + t) & R
	X = g + W<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		r = r + 1
		s = Y
		t = W
		V = X
		goto w
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aN + 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto b
q:
	j = G
	goto r
s:
	O = int32(1) << (uint(N) % 32)
	goto t
c:
	if uint32(u) < 2 {
		goto b
	}
	if u&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = 1
	ab = aJ - aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL != 0 {
		goto B
	}
	k = 0
C:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(ab)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aG = *(*int32)(unsafe.Add(a, uint32(K+P)))
	if aG == p {
		u = q
		v = L
		goto c
	}
	goto v
x:
	aH = *(*int32)(unsafe.Add(a, uint32(P+t<<2)))
	if aH == p {
		u = s
		v = V
		goto c
	}
	goto y
z:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + Z
	goto A
B:
	k = aa << (uint(32-aK) % 32)
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
g:
	l = ag
	goto h
i:
	an = int32(1) << (uint(am) % 32)
	goto j
d:
	if uint32(B) < 2 {
		goto a
	}
	if B&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
E:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = 1
	aA = aU - az
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW != 0 {
		goto F
	}
	n = 0
G:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(aA)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn1135(m, d, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
k:
	aR = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	if aR == w {
		B = x
		C = al
		goto d
	}
	goto l
n:
	aS = *(*int32)(unsafe.Add(a, uint32(ao+A<<2)))
	if aS == w {
		B = z
		C = au
		goto d
	}
	goto o
D:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT + ay
	goto E
F:
	n = az << (uint(32-aV) % 32)
	goto G
}
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, j, A, k, B, d, l, n, C, D, E, F, G, H, I int32
	var o, J, K, p, L, e, N, q, r, O, P, s, g, t, Q, u int32
	var R, S, T, U, f, v, w, x int32
	var h, y, i int64
	z = m.G0
	c = z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	j = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(h == -506806140923))
	if h&-4294967296 == -498216206336 {
		goto c
	}
	p = c + 12
	L = m.G0
	e = L - 32
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N - 16
	y = *(*int64)(unsafe.Add(a, uint32(q)))
	if y&-4294967296 == -498216206336 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 32
	x = 0
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return x
c:
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	if l1 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+1696))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	m.StepsLeft = b - 1
	G = Fn6838(m, l0, c+32, c+44, j, 1)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	o = G
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	x = o
	goto f
g:
	k = 0
	B = m.G0
	d = B - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	l = d + 96
	m.StepsLeft = b - 1
	Fn1068(m, l, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	n = d + 48
	m.StepsLeft = b - 1
	Fn1068(m, n, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d))) = 8594959
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 144
	o = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, e+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	r = base.I32_wrap_i64(y)
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto i
	}
	goto e
j:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int64)(unsafe.Add(a, uint32(Q-8)))
	if 18446743528248705024 <= uint64(i) {
		goto l
	}
	u = 0
m:
	switch u {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto n
	case 6:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto k
p:
	f = 8477382
	goto a
q:
	f = 8534366
	goto a
r:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	f = U
	goto a
s:
	f = 8411591
	goto a
u:
	f = 8479425
	goto a
t:
	f = 8493787
	goto a
n:
	f = 8480040
	goto a
o:
	f = 8529440
	goto a
l:
	u = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto m
}
func Fn6604(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, t, f, j, g, u, v, w, h, x, y, e, z int32
	var A, k, B, C, D, c, E, F, l, n, i, o, G, H, p int32
	_ = H
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = q
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = f & 3
	if 2 <= uint32(j) {
		goto f
	}
	h = f & -4
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if x&1 != 0 {
		goto g
	}
	e = h
h:
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if z&1 != 0 {
		goto i
	}
	k = e
j:
	B = *(*int32)(unsafe.Add(a, uint32(k+32)))
	c = B
a:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if E&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn6593(m, l0)
	a = m.M
	b = m.StepsLeft
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == l {
		d = l
		goto b
	}
	i = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if base.B2i32(i != o)|base.B2i32(G != o) != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn6593(m, F)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		i = p
		goto k
	}
	d = 0
	goto b
l:
	m.StepsLeft = b
	return
c:
	goto l
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = D
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = s
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if j == 3 {
		goto m
	}
	g = f & -4
	u = 0
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if v&1 == u {
		c = g
		goto a
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	c = w & -8
	goto a
g:
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	e = y & -8
	goto h
i:
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	k = A & -8
	goto j
}
func Fn6635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, o, p, q, r, s, f, g, h, t, u, v, w int32
	var x, i, j, y, z, k, A, B, C, D, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+56)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1036)))
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
		if s&2 != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(e)+840))
			if f != 0 {
				g = f
			} else {
				g = d
			}
			h = g
		} else {
			h = d
		}
		t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
		*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h) | -498216206336
		u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
		w = *(*int32)(unsafe.Add(a, uint32(v)+736))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
		i = 8
		m.StepsLeft = c - 1
		j = Fn6838(m, l0, l1, b+28, b+i, i)
		a = m.M
		c = m.StepsLeft
		y = *(*int32)(unsafe.Add(a, uint32(b)+20))
		z = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if j != 0 {
			k = 1
			*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(k)
			A = *(*int32)(unsafe.Add(a, uint32(l1)))
			B = *(*int32)(unsafe.Add(a, uint32(A+56)))
			*(*uint8)(unsafe.Add(a, uint32(B)+1036)) = uint8(k)
		} else {
		}
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		l = j
	} else {
		l = 1
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return l
}
func Fn6641(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, k, e, l, n, o, p, q, r, s, t, u, v, g int32
	var w, h, x, i, y, z, A int32
	var j int64
	_, _ = z, A
	f = l0 + 56
	j = *(*int64)(unsafe.Add(a, uint32(f)))
	c = base.I32_wrap_i64(j)
	if uint64(j) < 18446743571198377984 {
		goto a
	}
	d = c & -1048576
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	if l == 0 {
		goto a
	}
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(n)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if o == 1 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, t, c, v)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+920))
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 0
	if g != 0 {
		goto f
	}
g:
	h = l0 & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b
	return
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	if c == 0 {
		goto j
	}
	goto e
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if q != s {
		goto b
	}
	goto d
f:
	m.StepsLeft = b - 1
	w = Fn6637(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y == 5 {
		goto k
	}
l:
	A = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(1040))))
	goto i
k:
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+56)), base.Ui32(int32(1040))))
	goto l
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, f, n, o, p, g, q, h, r, i, s, d, j, t int32
	var u, v, k, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2|e&16 == 0 {
		goto a
	}
	if l1&7 == 4 {
		goto c
	}
	if e&64 != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == n {
		goto d
	}
	g = f
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(q+g<<(uint(h)%32)))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i == h {
		goto a
	}
	if uint32(l3) <= 3221225471 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 1
c:
	if e&32 == 0 {
		goto a
	}
	if e&4 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1&-8)+4))
	if l != -3 {
		goto b
	}
	goto a
d:
	m.StepsLeft = b - 1
	o = Fn1084(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)+8))
		g = p
		goto e
	}
	m.StepsLeft = b
	return 0
h:
	if i != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == t {
		goto i
	}
	k = j
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(w+k<<2))) = l3
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x + 1
	goto a
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if s&1 == 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	u = Fn11120(m, d, 16)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+8))
		k = v
		goto j
	}
	m.StepsLeft = b
	return 0
}
func Fn6768(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, h, s, e, t, i, u, v, w, x, j, f, y, k, l int32
	var n, o, z, p, q, g, d, A, B int32
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = *(*int32)(unsafe.Add(a, uint32(h)+72))
	e = *(*int32)(unsafe.Add(a, uint32(s+56)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto b
	}
	i = h + 72
	m.StepsLeft = c - 1
	u = Fn6632(m, l0, i, 2, 1)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w+56)))
	j = x
d:
	f = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if f == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	k = 904
g:
	l = e + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = n
		goto a
	}
	if l1 != 0 {
		goto h
	}
	o = 25515568
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != 0 {
		goto j
	}
	p = 4
k:
	q = 0
	m.StepsLeft = c - 1
	g = Fn5881(m, l0, o, z, f, p, q)
	a = m.M
	c = m.StepsLeft
	if g == q {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	d = g
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 16
	m.StepsLeft = c
	return d
b:
	j = e
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	d = 0
	goto a
e:
	d = 0
	goto a
f:
	k = 908
	goto g
h:
	o = 25515592
	goto i
j:
	p = 7
	goto k
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, e, L, N, r, O, j, P, s, h, t, u, Q, R, S int32
	var T, v, w, U, x, y, V, W, X, Y, z, Z, k, l, g, aa int32
	var ab, ac, ad, ae, A, af, d, ag, B, C, ah, ai, D, n, E, aj int32
	var F, ak, al, am, an, f, G, H, o int32
	var p, i, I, J, q int64
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(p == -506806140923))
	if p&-4294967296 != -498216206336 {
		goto d
	}
	e = base.I32_wrap_i64(p)
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(r != 25515568)&base.B2i32(r != 25515592) == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, 3731, 3733, c+8)
	a = m.M
	b = m.StepsLeft
	o = ae
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	A = c + 8
	af = m.G0
	d = af - 32
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 16
	J = *(*int64)(unsafe.Add(a, uint32(B)))
	if J&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, B, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 32
	o = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	j = 0
	P = m.G0
	s = 16
	h = P - s
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(e+s)))
	if i&7 != 0 {
		g = j
		goto b
	}
	t = base.I32_wrap_i64(i)
	if base.B2i32(t&96 == 0)|t&16 != 0 {
		g = j
		goto b
	}
	if base.B2i32(i&32 == 0) == 0 {
		goto j
	}
	if i&64 == 0 {
		goto k
	}
	if i&8 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	I = *(*int64)(unsafe.Add(a, uint32(e+48)))
	if I&-4294967296 == -489626271744 {
		goto m
	}
	w = 0
n:
	m.StepsLeft = b - 1
	Fn5688(m, h+4, v, w)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if U == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(v)+376))
	V = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if uint32(V) <= uint32(x) {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+88))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+x*36)+1)))
	if X&128 != 0 {
		g = 0
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	z = base.B2i32(Y&32 == 0)
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e+32)))
	k = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if z != 0 {
		l = k
		goto f
	}
	if k&16384 != 0 {
		g = 0
		goto b
	}
	l = k
f:
	g = base.B2i32(l&256 == 0)
b:
	m.G0 = h + 16
	if g == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	o = g
	goto e
p:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e+32)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+41)))
	if R&128 == u {
		z = u
		goto q
	}
	g = j
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(e+32)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	l = T
	goto f
m:
	w = base.I32_wrap_i64(I)
	goto n
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 68, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn5683(m, l0, C, d+28)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	if G == H {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	C = base.I32_wrap_i64(J)
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(D == 25515568)|base.B2i32(D == 25515592) != 0 {
		goto t
	}
	goto i
u:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	q = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(q) {
		goto w
	}
	F = 0
x:
	switch F {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	f = 8477382
	goto a
B:
	f = 8534366
	goto a
C:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto a
D:
	f = 8411591
	goto a
F:
	f = 8479425
	goto a
E:
	f = 8493787
	goto a
y:
	f = 8480040
	goto a
z:
	f = 8529440
	goto a
w:
	F = base.I32_wrap_i64(int64(uint64(q)>>32)) & 15
	goto x
}
func Fn6835(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, d, n, o, p, e, q, r, s, f, t, u, v, g int32
	var h, w, x, i, y, z, A, j, B, C, D int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if l == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[47]))
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		m.StepsLeft = b - 1
		m.T0[o].(func(*base.Module, int32, int32))(m, d, 44)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if 0 < p {
		e = *(*int32)(unsafe.Add(a, _consts[47]))
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+12))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32, int32))(m, e, 32)
		a = m.M
		b = m.StepsLeft
	} else {
		s = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
		if s != 1 {
		} else {
			f = *(*int32)(unsafe.Add(a, _consts[47]))
			t = *(*int32)(unsafe.Add(a, uint32(f)))
			u = *(*int32)(unsafe.Add(a, uint32(t)+12))
			m.StepsLeft = b - 1
			m.T0[u].(func(*base.Module, int32, int32))(m, f, 10)
			a = m.M
			b = m.StepsLeft
			v = *(*int32)(unsafe.Add(a, _consts[50]))
			if v <= 0 {
			} else {
				g = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					h = *(*int32)(unsafe.Add(a, _consts[47]))
					w = *(*int32)(unsafe.Add(a, uint32(h)))
					x = *(*int32)(unsafe.Add(a, uint32(w)))
					m.StepsLeft = b - 1
					m.T0[x].(func(*base.Module, int32, int32, int32))(m, h, 8629912, 2)
					a = m.M
					b = m.StepsLeft
					i = g + 1
					y = *(*int32)(unsafe.Add(a, _consts[50]))
					if i < y {
						g = i
						continue
					}
					break
					break
				}
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn5445(m, z, 8573385, c)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if A == 1 {
		j = *(*int32)(unsafe.Add(a, _consts[47]))
		B = *(*int32)(unsafe.Add(a, uint32(j)))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		m.StepsLeft = b - 1
		m.T0[C].(func(*base.Module, int32, int32, int32))(m, j, 8629913, 1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	D = 0
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(D)
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, e, f, q, r, s, t, g, u, v, w int32
	var x, h, i, y, z, j, A, B, d int32
	var C int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	q = Fn7006(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if s == 0 {
		goto f
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C | -498216206336
	g = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	y = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, g, l2, l3)
	a = m.M
	b = m.StepsLeft
	j = y
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	d = j
	goto a
h:
	m.StepsLeft = b - 1
	r = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto b
	}
	d = 0
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f != 0 {
		goto h
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	d = 1
	goto a
c:
	m.StepsLeft = b - 1
	z = Fn6978(m, l0, l1, g, l2, l3)
	a = m.M
	b = m.StepsLeft
	j = z
	goto g
}
func Fn6882(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, d, q, r, h, i, s, t, u, v, w, j, k, l int32
	var n, x, y, z, e, f, g int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = p + 72
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q+56)))
	h = *(*int32)(unsafe.Add(a, uint32(r+512)))
	if h != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	t = Fn6632(m, l0, d, 64, 1)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v+56)))
	j = *(*int32)(unsafe.Add(a, uint32(w+512)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if j == 0 {
		goto d
	}
	n = b + 12
e:
	m.StepsLeft = c - 1
	x = Fn6881(m, l0, l1, n, 1018)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = x
	f = z
	g = y
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 16
	m.StepsLeft = c
	return e
d:
	e = 0
	f = l
	g = k
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	n = b + i
	goto e
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	e = 0
	f = u
	g = l0 + 12
	goto a
}
func Fn6915(m *base.Module, l0 int32, l1 int32) int32 {
	var ap uint32
	b := m.StepsLeft
	a := m.M
	var N, w, aq, O, P, ar, Q, x, R, as, S, T, U, at, au, c int32
	var av, V, aw, W, d, X, ax, Y, Z, aa, ab, ac, ad, ae, af, y int32
	var ag, f, ah, z, h, n, A, ai, B, aj, ak, i, C, o, j, ay int32
	var p, q, az, aA, D, aB, aC, al, r, E, F, G, k, H, l, aD int32
	var s, t, aE, aF, am, aG, I, J, g, aH, aI, aJ, an, ao, u, K int32
	var v, aK, aL, L, aM, aN, e int32
	N = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if w == N {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ar) <= uint32(P) {
		goto d
	}
	Q = w + 8
	if Q != 0 {
		goto h
	}
	x = 4
i:
	if x != 0 {
		goto j
	}
	R = 4
k:
	as = *(*int32)(unsafe.Add(a, uint32(P<<2+R)))
	S = as & -8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	U = 0
	if base.B2i32(14 < uint32(T))|base.B2i32(int32(1)<<(uint(T)%32)&18433 == U) == U {
		goto l
	}
	c = N
m:
	av = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if av == c {
		e = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if V == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = W
	X = W + 33
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = ax + d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	aa = 2
	ab = int32(uint32(Z)>>(uint(aa)%32)) & 3
	if ab != 0 {
		goto p
	}
	ac = d
q:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = Z & 3
	if ae != 0 {
		goto r
	}
	af = d
s:
	y = *(*int32)(unsafe.Add(a, uint32(af)))
	if ad == y {
		goto t
	}
	ag = 4
	f = (ad - y) >> (uint(ag) % 32)
	ah = d + y
	if ah != 0 {
		goto u
	}
	z = ag
v:
	if z != 0 {
		goto w
	}
	h = 4
x:
	n = l1 - X
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto y
	}
	k = 0
	H = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(H-k)>>1) + k
	if uint32(f) <= uint32(l) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+l<<4)+4))
	if uint32(n) < uint32(aD) {
		goto A
	}
	s = l
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < uint32(k) {
		goto e
	}
	if uint32(f) <= uint32(s) {
		goto b
	}
	t = h + s<<4
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(aE+aF) <= uint32(n) {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG != -1 {
		goto b
	}
e:
	I = l + 1
	J = H
D:
	if uint32(I) < uint32(J) {
		k = I
		H = J
		goto z
	}
	g = 0
f:
	if g == 0 {
		e = c
		goto a
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if aH&1 != 0 {
		goto E
	}
	ao = g
F:
	u = ao
G:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if K == 9 {
		goto H
	}
	if uint32((K-2)&255) < 6 {
		goto g
	}
	switch K - 1 {
	case 0, 7:
		goto g
	default:
		e = c
	}
a:
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = Q
	goto i
j:
	R = x
	goto k
l:
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	c = au
	goto m
n:
	aw = *(*int32)(unsafe.Add(a, 8))
	d = aw
	X = 0
	goto o
p:
	ac = Y - ab<<(uint(aa)%32)
	goto q
r:
	af = Y - ae<<2
	goto s
t:
	g = 0
	goto f
u:
	z = ah
	goto v
w:
	h = z
	goto x
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ai = A + 8
	if ai != 0 {
		goto I
	}
	B = 4
J:
	if B != 0 {
		goto K
	}
	aj = 4
L:
	ak = 0
	i = ak
	C = f
	o = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(uint32(C-i)>>1) + i
	if uint32(f) <= uint32(j) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+j<<4)+4))
	if uint32(n) < uint32(ay) {
		goto N
	}
	p = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(i) {
		r = o
		goto c
	}
	if uint32(f) <= uint32(p) {
		goto b
	}
	q = h + p<<4
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(n) < uint32(az+aA) {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if al != -1 {
		p = al
		goto O
	}
	r = o
c:
	E = j + 1
	F = C
	G = r
Q:
	if uint32(E) < uint32(F) {
		i = E
		C = F
		o = G
		goto M
	}
	g = G
	goto f
I:
	B = ai
	goto J
K:
	aj = B
	goto L
N:
	E = i
	F = j
	G = o
	goto Q
P:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D == -1 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aB) <= uint32(D) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aj+D<<2)))
	r = aC & -8
	goto c
R:
	r = 0
	goto c
A:
	I = k
	J = l
	goto D
C:
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am != -1 {
		s = am
		goto B
	}
	goto e
E:
	aI = 0
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	an = aJ & -8
	if an == aI {
		e = c
		goto a
	}
	ao = an
	goto F
H:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = c
		goto a
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aK&1 != 0 {
		goto S
	}
	L = v
T:
	if L != 0 {
		u = L
		goto G
	}
	e = c
	goto a
S:
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	L = aL & -8
	goto T
g:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	e = aN
	goto a
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, f, D, d, o, p, g, q, h, i, r, s, t, u, E, v int32
	var w, x, y, j, k, l, z, F, A, B, C, n, G, H, I, c int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == b {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = -2
	p = l1 * -480352335
	if uint32(p) <= 1 {
		goto d
	}
	g = p & o
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	h = int32(uint32(g) >> (uint(q) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2)))
	if i == 0 {
		c = b
		goto a
	}
	r = 32 - q
	if d != 0 {
		goto f
	}
	s = 0
g:
	t = d + s<<2
	if g == i&-2 {
		goto h
	}
i:
	v = -1
	w = int32(int64(v<<(uint(r)%32)) ^ int64(v))
	x = w & (h + 1)
	y = *(*int32)(unsafe.Add(a, uint32(d+x<<2)))
	if y == 0 {
		c = b
		goto a
	}
	j = 2
	k = y
	l = x
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if g == k&-2 {
		goto k
	}
b:
	A = (j + l) & w
	B = *(*int32)(unsafe.Add(a, uint32(d+A<<2)))
	if B != 0 {
		j = j + 1
		k = B
		l = A
		goto j
	}
	c = b
a:
	m.StepsLeft = e
	return c
d:
	g = o
	goto e
f:
	s = int32(1) << (uint(r) % 32)
	goto g
c:
	if uint32(C) < 2 {
		c = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(G) <= uint32(l2) {
		c = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H+l2<<2)))
	c = I
	goto a
h:
	u = t + h*20
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E == l1 {
		C = i
		n = u
		goto c
	}
	goto i
k:
	z = t + l*20
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if F == l1 {
		C = k
		n = z
		goto c
	}
	goto b
	goto b
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, g, h, i, j, k, l, n int32
	var o, e, p, q, f, r int64
	_ = i
	c = m.G0
	b = c + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = d - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	o = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if k == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == p {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if n == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		r = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == r {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, k, l, n, o, v, g, w, x, y, p, z, e, A int32
	var d, q, r, h, s, i, B, t, C, j, D, E int32
	_ = E
	f = 0
	u = m.G0
	c = u - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 184
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l != 0 {
		goto c
	}
d:
	g = 1
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0+g<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	y = Fn6541(m, c+12, l1, 3, l2, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if p != 0 {
		goto g
	}
h:
	e = c + 12
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if A != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3108(m, d+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, d+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, d)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if q != d+152 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != d+12 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	h = *(*int32)(unsafe.Add(a, uint32(e)+60))
	s = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if s != 0 {
		goto m
	}
	j = h
n:
	if j != 52 {
		goto o
	}
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if D != 0 {
		goto q
	}
r:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	n = 2
	o = *(*int32)(unsafe.Add(a, uint32(k)+568))
	if o == 0 {
		g = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if v != o {
		g = n
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn3111(m, c+12, p, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	i = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn3110(m, i)
	a = m.M
	b = m.StepsLeft
	t = 52
	if uint32(B+t) < uint32(h+s*52) {
		i = i + t
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+60))
	j = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	E = Fn3110(m, c+16)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn7083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t int64
	var h, i, u, v, w, j, x, y, k, l, n, z, o, c, A, B int32
	var d, p, C, e, f, q, r, D, s int32
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_wrap_i64(g)
	switch h&3 - 1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
d:
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = h & -4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(z) < uint32(o+c) {
		goto e
	}
	d = o
f:
	if c != 0 {
		goto g
	}
	s = d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s + c
	goto d
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == u {
		goto i
	}
	j = i
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x+j<<3))) = int64(uint64(g) >> 2)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y + k
	m.StepsLeft = b
	return k
i:
	m.StepsLeft = b - 1
	v = Fn11044(m, l1, 1, 32)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = w
		goto j
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	A = Fn11044(m, l1, c, 32)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = B
		goto f
	}
	m.StepsLeft = b
	return 0
g:
	p = 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = n
	f = C + d<<(uint(p)%32)
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	q = 8
	r = e + q
	if uint32(r) < uint32(n+c<<(uint(p)%32)) {
		e = r
		f = f + q
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = D
	goto h
}
func Fn7093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, B, d, o, C, i, p, f, q, g, j, r, s, k, D, t int32
	var u, v, w, l, h, n, E, x, y, z, A, F, e int32
	c = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if B == c {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	o = -2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l1 - C
	p = i * -1640531527
	if uint32(p) <= 1 {
		goto e
	}
	f = p & o
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+912)))
	g = int32(uint32(f) >> (uint(q) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if j == 0 {
		e = c
		goto a
	}
	r = 32 - q
	if d != 0 {
		goto g
	}
	s = 0
h:
	k = d + s<<2
	if f == j&-2 {
		goto i
	}
j:
	t = -1
	u = int32(int64(t<<(uint(r)%32)) ^ int64(t))
	v = u & (g + 1)
	w = *(*int32)(unsafe.Add(a, uint32(d+v<<2)))
	if w == 0 {
		e = c
		goto a
	}
	l = 2
	h = v
	n = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == n&-2 {
		goto l
	}
b:
	x = (l + h) & u
	y = *(*int32)(unsafe.Add(a, uint32(d+x<<2)))
	if y != 0 {
		l = l + 1
		h = x
		n = y
		goto k
	}
	e = c
a:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 0
e:
	f = o
	goto f
g:
	s = int32(1) << (uint(r) % 32)
	goto h
c:
	if uint32(A) < 2 {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k+z<<3)+4))
	e = F
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(k+g<<3)))
	if D == i {
		z = g
		A = j
		goto c
	}
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(k+h<<3)))
	if E == i {
		z = h
		A = n
		goto c
	}
	goto b
	goto b
}
func Fn7149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, e, an, ao, ap, f, aq, d, G, ar, j, as, s, H, I, J int32
	var at, K, au, av, k, t, L, N, O, aw, P, ax, ay, l, u, Q int32
	var R, S, az, T, aA, v, i, aB, w, aC, x, aD, aE, c, g, U int32
	var h, V, y, W, z, X, aF, A, B, Y, p, Z, aa, ab, ac, aG int32
	var C, n, D, ad, ae, af, ag, ah, ai, aH, aj, aI, q, aJ int32
	var ak, E, al, o, r, F int64
	am = m.G0
	e = am - 864
	m.G0 = e
	ak = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = e + 512
	an = *(*int32)(unsafe.Add(a, uint32(l1)+3884))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+3960))
	if ao == 0 {
		goto c
	}
	ap = m.G0
	f = ap - 1952
	m.G0 = f
	E = 0
	*(*int64)(unsafe.Add(a, uint32(f)+1896)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+1904)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+1912)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+1936)) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(f)+1944)) = aq
	d = f + 1896
	G = 4096
	ar = m.G0
	j = ar - 16
	m.G0 = j
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != 0 {
		goto a
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av != 0 {
		goto e
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ay != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(f)+1872)) = d
	i = f + 1876
	al = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = al
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = al
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB + 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto k
	}
l:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE+164))) = f + 1864
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+1864)) = o
	c = f + 8
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	r = 4
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, f+104)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = g
	F = 8
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+792)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+804)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = r
	*(*uint16)(unsafe.Add(a, uint32(c)+840)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(c)+828)) = F
	h = f + 852
	*(*int64)(unsafe.Add(a, uint32(h)+460)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h)+468)) = o
	*(*int32)(unsafe.Add(a, uint32(h))) = f + 864
	V = f + 1332
	*(*int32)(unsafe.Add(a, uint32(h)+484)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+480)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+476)) = f + 1324
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 0
	aI = m.G0
	q = aI - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	m.StepsLeft = b - 1
	aJ = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aJ
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)+500))
	W = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if W != 0 {
		goto n
	}
	A = y
o:
	if e+512 != A {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y != 0 {
		goto r
	}
	C = B
s:
	if e+20 != C {
		goto t
	}
u:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	if n != 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if ai != 0 {
		goto x
	}
y:
	m.G0 = e + 864
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn7147(m, l1)
	a = m.M
	b = m.StepsLeft
	goto m
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if J != 0 {
		goto z
	}
	K = I
A:
	if K == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, s)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = b - 1
	Fn2133(m, J)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto C
e:
	k = f + 1904
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if O != 0 {
		goto E
	}
	P = N
F:
	if P == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, t)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ax != 0 {
		goto D
	}
	goto f
E:
	m.StepsLeft = b - 1
	Fn2133(m, O)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	P = aw
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto H
g:
	l = f + 1912
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if S != 0 {
		goto J
	}
	T = R
K:
	if T == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, u)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aA != 0 {
		goto I
	}
	goto h
J:
	m.StepsLeft = b - 1
	Fn2133(m, S)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	T = az
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto M
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	goto l
n:
	z = y
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4367(m, z+4)
	a = m.M
	b = m.StepsLeft
	X = z + 44
	if uint32(X) < uint32(y+W*44) {
		z = X
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+500))
	A = aF
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	p = B
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = p + 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25412812
	aa = p + 56
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	if ab != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn4367(m, Z)
	a = m.M
	b = m.StepsLeft
	ac = p + 60
	if uint32(ac) < uint32(B+Y*60) {
		p = ac
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = aG
	goto s
P:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto Q
t:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	D = 4532
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = D + n
	ae = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if ad-4 != ae {
		goto S
	}
T:
	af = D - 44
	if af != 0 {
		D = af
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != 8 {
		goto U
	}
V:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ah != 8 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto w
S:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto X
x:
	m.StepsLeft = b - 1
	aH = Fn7092(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn7261(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, b, q, h, r, e, s, i, t, c, j, k, u, f, v, w int32
	var x, l, y, n, z, A, B, g, C, D int32
	var o int64
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(q-8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(u)))
	if o&-4294967296 == -498216206336 {
		goto d
	}
a:
	l = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 405, l, 3)
	a = m.M
	d = m.StepsLeft
	g = l
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = b + 32
	m.StepsLeft = d
	return g
c:
	i = 0
	t = m.G0
	c = t - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	j = c + 96
	m.StepsLeft = d - 1
	Fn1068(m, j, c+32)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	k = c + 48
	m.StepsLeft = d - 1
	Fn1068(m, k, c+16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c))) = 8443332
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = d - 1
	Fn1069(m, l0, 2, c)
	a = m.M
	d = m.StepsLeft
	m.G0 = c + 144
	g = i
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	n = 16
	z = *(*int32)(unsafe.Add(a, uint32(h+n)))
	*(*int64)(unsafe.Add(a, uint32(y-n))) = base.I64_extend_i32_u(base.B2i32(f == z)) | -515396075520
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	g = 1
	goto b
d:
	f = base.I32_wrap_i64(o)
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 25520368 {
		goto e
	}
	goto a
	goto a
}
func Fn7334(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, j, Y, u, v, g, w, Z, k, x, d, aa, ab, c, ac int32
	var e, y, l, z, h, A, B, C, D, n, E, F, G, ad, H, I int32
	var J, K, L, o, p, q, N, ae, O, P, Q, r, s, R, af, ag int32
	var S, T, ah, ai, i, aj, U, V, W, ak, al, am, an, ao, ap, t int32
	var aq, ar int32
	_, _, _ = aj, an, ao
	X = m.G0
	f = X - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto d
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ap != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == l0+4 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ar
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = 32 - Y
	v = int32(1) << (uint(u) % 32)
	g = j
	w = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Z) < 2 {
		goto a
	}
	k = g + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if ab == k {
		goto g
	}
	c = d + 128
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = -2
	l = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = l * -480352335
	if uint32(z) <= 1 {
		goto h
	}
	h = z & y
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(uint32(h) >> (uint(A) % 32))
	C = B << 2
	D = e + C
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if n == 0 {
		goto a
	}
	E = 32 - A
	if e != 0 {
		goto j
	}
	F = 0
k:
	G = e + F<<2
	if h == n&-2 {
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
	o = 2
	p = L
	q = J
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p&-2 {
		goto o
	}
p:
	O = (o + q) & I
	P = e + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		o = o + 1
		p = Q
		q = O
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
	V = int32(8) << (uint(u) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+160)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if am == 5 {
		goto q
	}
r:
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+48)), base.Ui32(V)))
	m.StepsLeft = b - 1
	Fn1062(m, j)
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
	if uint32(r) < 2 {
		goto a
	}
	if r&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 1
	T = ag - S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto u
	}
	i = 0
v:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(T)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ad = *(*int32)(unsafe.Add(a, uint32(C+G)))
	if ad == l {
		r = n
		s = D
		goto c
	}
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(G+q<<2)))
	if ae == l {
		r = p
		s = N
		goto c
	}
	goto p
s:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + R
	goto t
u:
	i = S << (uint(32-ah) % 32)
	goto v
q:
	an = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+56)), base.Ui32(V)))
	goto r
}
func Fn7395(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, g, c, h, v, i, w, p, x, q, y, z int32
	var A, r, j, B, s, C, e, D, t, E, f, F int32
	var G, u int64
	k = 0
	l = base.I32_wrap_i64(l1)
	n = 3
	d = l & n
	if d != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	F = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = F
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	D = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = D
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = l0 + 16
	g = l & -4
	c = k
	h = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 2 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = v
i:
	w = base.B2i32(uint32(i) <= uint32(c))
	if uint32(i) <= uint32(c) {
		goto a
	}
	switch d - 1 {
	case 0:
		u = int64(uint64(l1) >> 2)
		goto b
	case 1:
		goto j
	default:
		goto e
	}
k:
	m.StepsLeft = b
	return w
a:
	goto k
h:
	i = d
	goto i
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == y {
		goto l
	}
	r = q
m:
	j = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(B+j<<3-s))) = u
	c = c + 1
	h = h + s
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(p) <= uint32(c) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int64)(unsafe.Add(a, uint32(x+h)))
	u = G
	goto b
l:
	m.StepsLeft = b - 1
	z = Fn11044(m, o, 1, 64)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = A
	goto m
}
func Fn7434(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, f, g, d, h, p, q, r, s, i, t, u, v, w, j int32
	var e int32
	var k, l, n int64
	o = m.G0
	b = o - 16
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = 510
	n = k & l
	if n == l {
		goto a
	}
	f = int32(uint32(base.I32_wrap_i64(k))>>1) & 255
	if 12 <= uint32(f-105) {
		goto b
	}
c:
	if 237 < uint64(n) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	h = 1
	switch d&(d<<(uint(h)%32)^-1)&3 - h {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, 8497485)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto f
	}
	i = 0
g:
	e = i
h:
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	g = f - 100
	if base.B2i32(27 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&251658241 == 0) != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d & -4
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+12, 8497485)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		goto i
	}
	j = 0
j:
	e = j
	goto h
e:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = s
	goto g
i:
	j = w | 2
	goto j
}
func Fn7443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, aD, aE, aF, as, v, l, aG, n, d, L, aH, U int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, V, W, aS, w, aT, aU int32
	var at, x, aV, o, e, N, aW, X, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, Y, Z, a7, y, a8, a9, au, z, ba, p, f, O, bb, aa int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, ab, ac, bm, A, bn, bo int32
	var av, B, bp, q, g, P, bq, ad, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, ae, af, bB, C, bC, bD, aw, D, bE, r, h, Q, bF, ag int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ah, ai, bQ, E, bR, bS int32
	var ax, F, bT, s, i, R, bU, aj, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, ak, al, b5, G, b6, b7, ay, H, b8, t, j, S, b9, am int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, an, ao, ck, I, cl, cm int32
	var az, J, cn, u, k, T, co, ap, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, aq, ar, cz, K, cA, cB int32
	var cC, cD, cE, cF int64
	aA = m.G0
	c = aA - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	Fn5502(m, c+2, aB)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+8))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	cD = *(*int64)(unsafe.Add(a, uint32(c)+2))
	if base.B2i32(base.I64_extend_i32_u(aC^aD)&65535|(cC^cD) == 0) == 0 {
		goto y
	}
z:
	m.G0 = c + 16
	m.StepsLeft = b
	return
y:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aE)
	cE = *(*int64)(unsafe.Add(a, uint32(c)+2))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(l0)+10)) = cF
	aF = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aF)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	v = l0 + 36
	l = c + 12
	aG = m.G0
	n = aG - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == as {
		goto i
	}
	L = d & -1048576
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if aH != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(L)+32))
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if aI == 0 {
		goto i
	}
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aJ)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aK == 1 {
		goto A
	}
B:
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aP, d, aR)
	a = m.M
	b = m.StepsLeft
i:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(V&-1048576)))
	if W == 0 {
		goto q
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	m.StepsLeft = b - 1
	Fn1422(m, W, W+32, n+8, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = n + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	x = l0 + 40
	aV = m.G0
	o = aV - 16
	m.G0 = o
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == at {
		goto j
	}
	N = e & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if aW != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(N)+32))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if aX == 0 {
		goto j
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if aZ == 1 {
		goto E
	}
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, a4, e, a6)
	a = m.M
	b = m.StepsLeft
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if Y == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if Z == 0 {
		goto r
	}
	if e != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Z, Z+128, o+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = o + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	z = l0 + 44
	ba = m.G0
	p = ba - 16
	m.G0 = p
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == au {
		goto k
	}
	O = f & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if bb != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(O)+32))
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if bc == 0 {
		goto k
	}
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bd)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto k
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if be == 1 {
		goto I
	}
J:
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bj, f, bl)
	a = m.M
	b = m.StepsLeft
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	if ab == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if ac == 0 {
		goto s
	}
	if f != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	m.StepsLeft = b - 1
	Fn1422(m, ac, ac+32, p+8, 28)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = p + 16
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	B = l0 + 48
	bp = m.G0
	q = bp - 16
	m.G0 = q
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == av {
		goto l
	}
	P = g & -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(P)+32))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+8))))
	if br == 0 {
		goto l
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bs)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto l
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if bt == 1 {
		goto M
	}
N:
	by = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, by, g, bA)
	a = m.M
	b = m.StepsLeft
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if af == 0 {
		goto t
	}
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	m.StepsLeft = b - 1
	Fn1422(m, af, af+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = q + 16
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	D = l0 + 52
	bE = m.G0
	r = bE - 16
	m.G0 = r
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == aw {
		goto m
	}
	Q = h & -1048576
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if bG == 0 {
		goto m
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bH)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto m
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if bI == 1 {
		goto Q
	}
R:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bN, h, bP)
	a = m.M
	b = m.StepsLeft
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ah
	if ah == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if ai == 0 {
		goto u
	}
	if h != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	m.StepsLeft = b - 1
	Fn1422(m, ai, ai+32, r+8, 28)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = r + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	F = l0 + 56
	bT = m.G0
	s = bT - 16
	m.G0 = s
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == ax {
		goto n
	}
	R = i & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if bU != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R)+32))
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if bV == 0 {
		goto n
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bW)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto n
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if bX == 1 {
		goto U
	}
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, b2, i, b4)
	a = m.M
	b = m.StepsLeft
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)))
	if al == 0 {
		goto v
	}
	if i != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	m.StepsLeft = b - 1
	Fn1422(m, al, al+128, s+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = s + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	H = l0 + 60
	b8 = m.G0
	t = b8 - 16
	m.G0 = t
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == ay {
		goto o
	}
	S = j & -1048576
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b9 != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)+32))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+8))))
	if ca == 0 {
		goto o
	}
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cb)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if cc == 1 {
		goto Y
	}
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ch, j, cj)
	a = m.M
	b = m.StepsLeft
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	if an == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	if ao == 0 {
		goto w
	}
	if j != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	m.StepsLeft = b - 1
	Fn1422(m, ao, ao+128, t+8, 20)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = t + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	J = l0 - -64
	cn = m.G0
	u = cn - 16
	m.G0 = u
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	if k == az {
		goto p
	}
	T = k & -1048576
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if co != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(T)+32))
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if cp == 0 {
		goto p
	}
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(cq)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto p
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if cr == 1 {
		goto ac
	}
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cw, k, cy)
	a = m.M
	b = m.StepsLeft
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	if aq == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if ar == 0 {
		goto x
	}
	if k != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	m.StepsLeft = b - 1
	Fn1422(m, ar, ar+128, u+8, 20)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = u + 16
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	if aM != aO {
		goto i
	}
	goto B
q:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if w == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if aT != 1 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if v == aU {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1413(m, w+32, n+12)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aS = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if aS != 0 {
		goto a
	}
	goto D
ag:
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = 0
	goto a
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a1 != a3 {
		goto j
	}
	goto F
r:
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if a8 != 1 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+156))
	if x == a9 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1413(m, y+128, o+12)
	a = m.M
	b = m.StepsLeft
	goto b
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if a7 != 0 {
		goto b
	}
	goto H
ah:
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = 0
	goto b
I:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+172)))
	if bg != bi {
		goto k
	}
	goto J
s:
	if f == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if bn != 1 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if z == bo {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1413(m, A+32, p+12)
	a = m.M
	b = m.StepsLeft
	goto c
K:
	bm = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if bm != 0 {
		goto c
	}
	goto L
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = 0
	goto c
M:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+68))
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw+172)))
	if bv != bx {
		goto l
	}
	goto N
t:
	if g == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if bC != 1 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if B == bD {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1413(m, C+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto d
O:
	bB = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bB != 0 {
		goto d
	}
	goto P
aj:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto d
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+172)))
	if bK != bM {
		goto m
	}
	goto R
u:
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if bR != 1 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if D == bS {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1413(m, E+32, r+12)
	a = m.M
	b = m.StepsLeft
	goto e
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bQ != 0 {
		goto e
	}
	goto T
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = 0
	goto e
U:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+172)))
	if bZ != b1 {
		goto n
	}
	goto V
v:
	if i == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if G == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if b6 != 1 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+156))
	if F == b7 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1413(m, G+128, s+12)
	a = m.M
	b = m.StepsLeft
	goto f
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if b5 != 0 {
		goto f
	}
	goto X
al:
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = 0
	goto f
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+68))
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+172)))
	if ce != cg {
		goto o
	}
	goto Z
w:
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if cl != 1 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if H == cm {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1413(m, I+128, t+12)
	a = m.M
	b = m.StepsLeft
	goto g
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ck != 0 {
		goto g
	}
	goto ab
am:
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = 0
	goto g
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu+172)))
	if ct != cv {
		goto p
	}
	goto ad
x:
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	if cA != 1 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)+156))
	if J == cB {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1413(m, K+128, u+12)
	a = m.M
	b = m.StepsLeft
	goto h
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cz != 0 {
		goto h
	}
	goto af
an:
	*(*int32)(unsafe.Add(a, uint32(K)+156)) = 0
	goto h
}
func Fn7451(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h int64
	var i, d, c, j, p, k, q, r, s, e, t, u, l, n, v, o int32
	var w, x, y, f, z, A int32
	_, _, _, _ = r, s, x, y
	g = *(*int64)(unsafe.Add(a, uint32(l1+80)))
	i = base.I32_wrap_i64(g)
	if g&-4294967296 != -523986010112 {
		d = i
	} else {
		d = 0
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1+72)))
	if h&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(h)
		if c == 0 {
		} else {
			j = l1 & -1048576
			p = *(*int32)(unsafe.Add(a, uint32(j)))
			if p == 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j)+32))
				q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if q == 5 {
					r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+56)), base.Ui32(int32(72440))))
				} else {
				}
				s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(int32(72440))))
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if e != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(e)))
				u = *(*int32)(unsafe.Add(a, uint32(t)+4))
				m.StepsLeft = b - 1
				m.T0[u].(func(*base.Module, int32))(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if l != c+16 {
				m.StepsLeft = b - 1
				Fn1062(m, l)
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
	if d != 0 {
		n = l1 & -1048576
		v = *(*int32)(unsafe.Add(a, uint32(n)))
		if v == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(n)+32))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if w == 5 {
				x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(175646))))
			} else {
			}
			y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(175646))))
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(i)))
		if f != 0 {
			z = *(*int32)(unsafe.Add(a, uint32(f)))
			A = *(*int32)(unsafe.Add(a, uint32(z)+4))
			m.StepsLeft = b - 1
			m.T0[A].(func(*base.Module, int32))(m, f)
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
	m.StepsLeft = b
	return
}
func Fn7561(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f int64
	var g, h, d, c, e, i, j, k, l, n, q, r, o, s, t, p int32
	var u, v int32
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_wrap_i64(int64(uint64(f) >> 32))
	h = g + base.I32_wrap_i64(f)<<1
	d = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(h) {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
a:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(v)
	m.StepsLeft = b
	return
f:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(p)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(p)
	m.StepsLeft = b
	return
g:
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(s)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
h:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(r)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
b:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(n)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto a
i:
	switch i - 72 {
	case 0:
		goto g
	default:
		d = c + 2
		goto c
	case 3:
		goto b
	case 32:
		goto h
	case 35:
		goto f
	}
d:
	c = d
	e = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i == 39 {
		goto k
	}
	j = 1
	if e&j == 0 {
		goto i
	}
	k = j
l:
	l = c + 2
	if uint32(l) < uint32(h) {
		c = l
		e = k
		goto j
	}
	goto e
k:
	k = e ^ 1
	goto l
	goto b
}
func Fn7661(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, i, b, o, p, q, d, r, s, t, e, u, v, f, w, x int32
	var g, j, y, z int32
	var k, l, h int64
	n = m.G0
	i = 32
	b = n - i
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	k = *(*int64)(unsafe.Add(a, uint32(p+i)))
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	if k&-4294967296 != l {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = -515396075520
	g = r - 16
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	j = 1
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 32
	m.StepsLeft = c
	return j
e:
	m.StepsLeft = c - 1
	Fn7638(m, b+20, d, 8476096)
	a = m.M
	c = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if s == 0 {
		goto f
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	f = Fn5972(m, l0, d, u, v, e)
	a = m.M
	c = m.StepsLeft
	if f == e {
		j = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(f) | -489626271744
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = base.I64_extend_i32_u(base.B2i32(w == 0)) | -515396075520
	g = x - 16
	goto a
b:
	d = base.I32_wrap_i64(k)
	if d != 0 {
		goto e
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = -515396075520
	g = t - 16
	goto a
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, h, i, j, n, o, f, p, e, q, r, s, k, g int32
	var t int64
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d+271820) < 547580 {
		goto a
	}
	if d < 0 {
		goto d
	}
	if d != 275760 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 9 {
		goto e
	}
	j = base.B2i32(i < 10)
f:
	if j != 0 {
		goto a
	}
b:
	k = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, k, 1)
	a = m.M
	b = m.StepsLeft
	g = k
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	e = Fn6851(m, l0, 25536320, 8637760, c)
	a = m.M
	b = m.StepsLeft
	if e == f {
		g = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(q|(r<<8|s<<12)) | -541165879296
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = t
	g = e
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 14 <= o {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n <= 18 {
		goto b
	}
	goto a
d:
	if d != -271821 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 4 {
		goto g
	}
	j = base.B2i32(3 < h)
	goto f
}
func Fn8146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, l, h, i, n, j, o, e, p, q, r, f, s, t int32
	var k, u int64
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + -56 | 4
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536136
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l1 != 0 {
		h = l2 + 16
	} else {
		h = 8637704
	}
	if uint32(l1) <= 1 {
		i = 8637704
	} else {
		i = l2 + 24
	}
	m.StepsLeft = c - 1
	n = Fn8147(m, l0, h, i, d+-40)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		f = g
	} else {
		j = 0
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
		o = 45
		*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
		m.StepsLeft = c - 1
		e = Fn6851(m, l0, 25540512, 8637760, d+-16)
		a = m.M
		c = m.StepsLeft
		if e == j {
			f = g
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			q = *(*int32)(unsafe.Add(a, uint32(b)+28))
			r = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(p|(q<<8|r<<12)) | -541165879296
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(e+24))) = u
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
			f = 1
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	m.G0 = b - -64
	m.StepsLeft = c
	return f
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, l, h, i, n, j, o, e, p, q, r, f, s, t int32
	var k, u int64
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + -56 | 4
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l1 != 0 {
		h = l2 + 16
	} else {
		h = 8637704
	}
	if uint32(l1) <= 1 {
		i = 8637704
	} else {
		i = l2 + 24
	}
	m.StepsLeft = c - 1
	n = Fn8205(m, l0, h, i, d+-40)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		f = g
	} else {
		j = 0
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
		o = 45
		*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
		m.StepsLeft = c - 1
		e = Fn6851(m, l0, 25540536, 8637760, d+-16)
		a = m.M
		c = m.StepsLeft
		if e == j {
			f = g
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			q = *(*int32)(unsafe.Add(a, uint32(b)+28))
			r = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(p|(q<<8|r<<12)) | -541165879296
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(e+24))) = u
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
			f = 1
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	m.G0 = b - -64
	m.StepsLeft = c
	return f
}
func Fn8356(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, f, b, j, d, g, e, h, k, l, n, o, p, q, r int32
	var s, t, u int64
	var v float64
	i = m.G0
	f = 80
	b = i - f
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(j-8)))
	s = int64(*(*int8)(unsafe.Add(a, uint32(d+40))))
	g = 16
	v = *(*float64)(unsafe.Add(a, uint32(d+g)))
	e = 24
	t = *(*int64)(unsafe.Add(a, uint32(d+e)))
	h = *(*int32)(unsafe.Add(a, uint32(d+32)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + e | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(t)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(v)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s&4294967295 | -541165879296
	u = *(*int64)(unsafe.Add(a, uint32(h+g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + e
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(u)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	m.StepsLeft = c - 1
	n = Fn7462(m, l0, l1, 0, b+20)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	m.G0 = b + f
	m.StepsLeft = c
	return n
}
func Fn8389(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8393(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+88)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8395(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8397(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8399(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ad, b, ae, s, g, t, af, u, c, v, w, j, x, i, k, ag int32
	var l, y, n, z, A, B, C, D, E, F, G, o, ah, ai, H, I int32
	var aj, ak, al, am int32
	var an, ao, ap, J, aq, K, L, N, p, O, P, h, q, Q, R, S int64
	var r, d, T, e, U, V, W, X, Y, Z, aa, ab, ar, ac, as int64
	var at float64
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	g = *(*int32)(unsafe.Add(a, uint32(ae-s)))
	an = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	at = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ao = *(*int64)(unsafe.Add(a, uint32(g+32)))
	t = 24
	ap = *(*int64)(unsafe.Add(a, uint32(g+t)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + s | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	J = base.I64_trunc_sat_f64_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an&4294967295 | -541165879296
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = f - 1
	u = Fn8290(m, l0, b+t, b+104)
	a = m.M
	f = m.StepsLeft
	if u != 0 {
		goto b
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 128
	m.StepsLeft = f
	return u
b:
	c = b + 68
	v = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	p = K - N*L
	w = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = x + j
	if base.B2i32(j < 0) == base.B2i32(i < x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+100)))
	*(*int64)(unsafe.Add(a, uint32(ak-16))) = as | -541165879296
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = w + 1000000000
	goto e
f:
	O = p>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	h = P + O
	k = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	S = h
	l = i
i:
	y = 1000000
	n = base.I32_div_s(l, y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = l - n*y
	A = 1000
	B = base.I32_div_s(z, A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z - B*A
	r = 1000
	d = base.I64_extend_i32_s(n) + S*r
	T = base.I64_div_s(d, r)
	e = 63
	U = 60
	V = base.I64_rem_s((d-T*r)>>(uint(e)%64)+T, U)
	C = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(e)%64))&C + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(d, W)
	Y = base.I64_rem_s((d-X*W)>>(uint(e)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(e)%64))&C + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(d, Z)
	ab = base.I64_rem_s((d-aa*Z)>>(uint(e)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(e)%64))&24 + base.I32_wrap_i64(ab)
	ar = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	D = 3
	E = base.I32_wrap_i64(ar)<<2 | D
	F = 146097
	G = base.I32_div_u_s(E, F)
	ac = base.I64_extend_i32_u(E-G*F|D) * 2939745
	o = base.I32_wrap_i64(ac)
	ah = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = G*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ah - 1468000
	ai = base.I32_div_u_s(o, int32(11758980))
	H = ai*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(H)>>16) + I
	aj = base.I32_div_u_s(H&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	goto g
h:
	q = h + 1
	ag = base.B2i32(q < h)
	if k|ag != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	Q = q
m:
	if k != 0 {
		goto n
	}
	R = Q
o:
	S = R
	l = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	I = -11
	goto k
}
func Fn8413(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ab, b, ac, g, ad, s, c, t, u, j, v, i, k, ae, l, w int32
	var n, x, y, z, A, B, C, D, E, o, af, ag, F, G, ah, ai int32
	var aj, ak int32
	var al, am, an, H, ao, I, J, K, p, L, N, h, q, O, P, Q int64
	var r, d, R, e, S, T, U, V, W, X, Y, Z, ap, aa int64
	var aq float64
	ab = m.G0
	b = ab - 128
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	al = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	aq = *(*float64)(unsafe.Add(a, uint32(g+16)))
	am = *(*int64)(unsafe.Add(a, uint32(g+32)))
	an = *(*int64)(unsafe.Add(a, uint32(g+24)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(an)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(am)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	H = base.I64_trunc_sat_f64_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al&4294967295 | -541165879296
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	m.StepsLeft = f - 1
	s = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	f = m.StepsLeft
	if s != 0 {
		goto b
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	m.G0 = b + 128
	m.StepsLeft = f
	return s
b:
	c = b + 12
	t = b + 112
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	J = 1000000000
	K = base.I64_div_s(I, J)
	p = I - K*J
	u = base.I32_wrap_i64(p)
	if p < 0 {
		goto d
	}
	j = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = v + j
	if base.B2i32(j < 0) == base.B2i32(i < v) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ai-16))) = -541165879289
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = u + 1000000000
	goto e
f:
	L = p>>63 + K
	N = *(*int64)(unsafe.Add(a, uint32(t)))
	h = N + L
	k = base.B2i32(L < 0) ^ base.B2i32(h < N)
	if 1000000000 <= i {
		goto h
	}
	if k != 0 {
		goto a
	}
	Q = h
	l = i
i:
	w = 1000000
	n = base.I32_div_s(l, w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	x = l - n*w
	y = 1000
	z = base.I32_div_s(x, y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x - z*y
	r = 1000
	d = base.I64_extend_i32_s(n) + Q*r
	R = base.I64_div_s(d, r)
	e = 63
	S = 60
	T = base.I64_rem_s((d-R*r)>>(uint(e)%64)+R, S)
	A = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(T>>(uint(e)%64))&A + base.I32_wrap_i64(T)
	U = 60000
	V = base.I64_div_s(d, U)
	W = base.I64_rem_s((d-V*U)>>(uint(e)%64)+V, S)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(W>>(uint(e)%64))&A + base.I32_wrap_i64(W)
	X = 3600000
	Y = base.I64_div_s(d, X)
	Z = base.I64_rem_s((d-Y*X)>>(uint(e)%64)+Y, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(Z>>(uint(e)%64))&24 + base.I32_wrap_i64(Z)
	ap = base.I64_div_u_s(d+46387767571200000, int64(86400000))
	B = 3
	C = base.I32_wrap_i64(ap)<<2 | B
	D = 146097
	E = base.I32_div_u_s(C, D)
	aa = base.I64_extend_i32_u(C-E*D|B) * 2939745
	o = base.I32_wrap_i64(aa)
	af = base.B2i32(3598247879 < uint32(o))
	*(*int32)(unsafe.Add(a, uint32(c))) = E*100 + base.I32_wrap_i64(int64(uint64(aa)>>32)) + af - 1468000
	ag = base.I32_div_u_s(o, int32(11758980))
	F = ag*2141 + 132377
	if 3598247879 < uint32(o) {
		goto j
	}
	G = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(F)>>16) + G
	ah = base.I32_div_u_s(F&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah + 1
	goto g
h:
	q = h + 1
	ae = base.B2i32(q < h)
	if k|ae != 0 {
		goto a
	}
	if q < h {
		goto l
	}
	O = q
m:
	if k != 0 {
		goto n
	}
	P = O
o:
	Q = P
	l = i - 1000000000
	goto i
l:
	O = 0
	goto m
n:
	P = 1
	goto o
j:
	G = -11
	goto k
}
func Fn8486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, k, e, f, i, g, j, l, n, o, p, q, r, s int32
	var t, u int32
	var v, w, x, y, z int64
	if l0 == l1 {
		goto a
	}
	h = 4
	d = l1 + h
	c = l0 + h
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = 0
	if base.B2i32(f == i)|base.B2i32(f == 25542640) == i {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = 0
	if base.B2i32(g == j)|base.B2i32(g == 25542640) == j {
		goto e
	}
f:
	if e == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
b:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch n {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	w = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = r
	v = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = v
	s = *(*int32)(unsafe.Add(a, uint32(l1)+17))
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = s
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+23))
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = u
	m.StepsLeft = b
	return l0
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, n, b, e, f, k, g, h, d, l, i, o, p int32
	j = l3
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n <= 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn1061(m, 52)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1056964608
	e = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = e * 12
	if f == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	g = Fn1061(m, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto f
	}
	h = g
g:
	d = h
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	l = d + 12
	if uint32(l) < uint32(f+h) {
		d = l
		goto h
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(e), float32(0.5)))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < p {
		goto a
	}
	m.StepsLeft = c
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
e:
	k = 25542640
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	h = k
	goto g
}
func Fn8661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, g, F, h, s, t, k, u, v, G, H, w, I, b, l, f int32
	var j, n, d, J, x, y, K, e, o, i, z, L, A, N, O, p int32
	var P, Q, R, S, T, B, C, U, V, W, X, D, Y, Z, E, aa int32
	var q int32
	_, _ = P, S
	r = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == F {
		goto f
	}
g:
	m.StepsLeft = c - 1
	b = Fn1061(m, 56)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+E<<2))) = b
	q = b
b:
	m.StepsLeft = c
	return q
f:
	if g == 8 {
		goto j
	}
	h = g << 1
k:
	if h <= 0 {
		q = r
		goto b
	}
	s = h << 2
	if s == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	t = Fn1061(m, s)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		q = r
		goto b
	}
	k = t
m:
	if g <= 0 {
		goto c
	}
	if uint32(g) < uint32(h) {
		goto n
	}
	u = h
o:
	v = u << 2
	if v == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, k, G, v)
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if H == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
d:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto g
j:
	h = 32
	goto k
l:
	k = 25542640
	goto m
n:
	u = g
	goto o
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	n = m.G0
	d = n + -64
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < J {
		goto a
	}
	x = 0
	if f|base.B2i32(j == x) != 0 {
		goto p
	}
	y = x
q:
	if y == 0 {
		goto r
	}
	if j < 0 {
		goto s
	}
	e = j
t:
	if e <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = o + i
	if z == f {
		goto u
	}
	if base.B2i32(uint32(f) < uint32(o))|base.B2i32(uint32(z) <= uint32(f)) != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < O-i {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n + -47
	m.StepsLeft = c - 1
	P = Fn8440(m, n+-56, f, e, l2)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = c - 1
	S = Fn8440(m, b, Q, R, l2)
	a = m.M
	c = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T == p {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d - -64
	goto i
p:
	y = base.B2i32(-1 <= j)
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
s:
	m.StepsLeft = c - 1
	K = Fn1018(m, f)
	a = m.M
	c = m.StepsLeft
	e = K
	goto t
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if !(L-i <= e) {
		A = e + i
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
		N = 0
		*(*uint8)(unsafe.Add(a, uint32(A+o))) = uint8(N)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
e:
	C = 0
	m.StepsLeft = c - 1
	U = Fn8438(m, b, e+i+1, C, l2)
	a = m.M
	c = m.StepsLeft
	if U == C {
		goto a
	}
	if e != 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = X + e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+D))) = uint8(Z)
	goto a
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, V+W, f, e)
	goto w
}
func Fn8674(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, f, p, q, g, h, r, s, c, i, l, n, d, o, t int32
	var j int32
	_ = t
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = l0 + 52
	if base.B2i32(e == k)|base.B2i32(e == 25542640) == 0 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f != 0 {
		p = *(*int32)(unsafe.Add(b, uint32(f)))
		q = *(*int32)(unsafe.Add(b, uint32(p)+4))
		m.StepsLeft = a - 1
		m.T0[q].(func(*base.Module, int32))(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if base.B2i32(g == k)|base.B2i32(g == 25542640) == 0 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if h != 0 {
		r = *(*int32)(unsafe.Add(b, uint32(h)))
		s = *(*int32)(unsafe.Add(b, uint32(r)+4))
		m.StepsLeft = a - 1
		m.T0[s].(func(*base.Module, int32))(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(c)+156))
		l = c + 4
		if base.B2i32(i == 0)|base.B2i32(i == l) != 0 {
		} else {
			m.StepsLeft = a - 1
			n = Fn8674(m, i)
			b = m.M
			a = m.StepsLeft
			if n == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, n)
				b = m.M
				a = m.StepsLeft
			}
		}
		d = *(*int32)(unsafe.Add(b, uint32(c)+164))
		o = 0
		if base.B2i32(d == 25542640)|base.B2i32(d == o)|base.B2i32(d == c+192) == o {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		t = Fn8674(m, l)
		b = m.M
		a = m.StepsLeft
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j != 0 {
		if j != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, j)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int64)(unsafe.Add(b, uint32(l0)+36)) = 0
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn8712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, e, f, n, d, g, o, p, q, h, r, i, s, j int32
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if l1 == 0 {
		l = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(l)
	} else {
		if -1 <= l2 {
			if l2 == -1 {
				e = 0
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					f = e + 2
					n = int32(*(*uint16)(unsafe.Add(a, uint32(l1+e))))
					if n != 0 {
						e = f
						continue
					}
					break
					break
				}
				d = (f - 2) >> 1
			} else {
				d = l2
			}
			if d <= 1023 {
				g = d<<5 | 8
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
				g = 65512
			}
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
			*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(g)
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.B2i32(l2 == -1) + d
		} else {
			o = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(o)
			*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
		}
	}
	m.StepsLeft = c - 1
	Fn8693(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+32))
		h = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(h)))
		i = r - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+32))
			j = s - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = c - 1
				Fn1062(m, j)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.G0 = b + 80
	m.StepsLeft = c
	return
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var o, D, g, f, p, q, h, r, s, t, b, i, u, E, d, F int32
	var j, k, G, v, w, l, n, x, y, z, A, B, C, e int32
	o = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if o&1 != 0 {
		e = 255
		goto a
	}
	D = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	g = base.I32_extend16_s(o)
	if g < 0 {
		goto b
	}
	f = g >> 5
c:
	if l1 < f {
		goto d
	}
	p = f
e:
	q = 0
	if q <= l1 {
		goto f
	}
	h = q
g:
	r = f - h
	if l2 < r {
		goto h
	}
	s = r
i:
	t = 0
	if t <= l2 {
		goto j
	}
	b = t
k:
	if l3 == 0 {
		goto l
	}
	if l4 < 0 {
		goto m
	}
	d = l4
n:
	F = base.B2i32(b < d)
	j = base.B2i32(d < b) - F
	if b < d {
		goto o
	}
	k = d
p:
	if k <= 0 {
		e = j
		goto a
	}
	G = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g&2 != 0 {
		goto q
	}
	v = G
r:
	w = h<<1 + v
	if w == l3 {
		e = j
		goto a
	}
	l = l3
	n = w
	x = k + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint16)(unsafe.Add(c, uint32(n))))
	z = int32(*(*uint16)(unsafe.Add(c, uint32(l))))
	if y == z {
		goto t
	}
	e = int32(uint32(y-z)>>15) | 1
a:
	m.StepsLeft = a
	return base.I32_extend8_s(e)
b:
	f = D
	goto c
d:
	p = l1
	goto e
f:
	h = p
	goto g
h:
	s = l2
	goto i
j:
	b = s
	goto k
l:
	m.StepsLeft = a
	return base.I32_extend8_s(base.B2i32(b != 0))
m:
	i = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = i + 2
	E = int32(*(*uint16)(unsafe.Add(c, uint32(l3+i))))
	if E != 0 {
		i = u
		goto u
	}
	d = (u - 2) >> 1
	goto n
o:
	k = b
	goto p
q:
	v = l0 + 6
	goto r
t:
	A = 2
	B = 1
	C = x - B
	if B < C {
		l = l + A
		n = n + A
		x = C
		goto s
	}
	e = j
	goto a
}
func Fn8774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, g, e, c, h, i, d, j, k, l, f, n, o, p, b int32
	var q, r, z, s, t, u, v, w int32
	x = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	e = base.I32_extend16_s(g)
	if e < 0 {
		goto b
	}
	c = e >> 5
c:
	if l2 < c {
		goto d
	}
	h = c
e:
	i = 0
	if i <= l2 {
		goto f
	}
	d = i
g:
	if g&17 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	q = l0 + 4
	r = l1 + d<<1 + 6
j:
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(z)
	s = 0
	u = s
	v = s
	w = r
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x-16)+12)) = w
	return
b:
	c = y
	goto c
d:
	h = l2
	goto e
f:
	d = h
	goto g
l:
	if uint32(b) <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	t = 65512
n:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = b
	v = f
	w = f
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	l = l0 + 4
	f = k + d<<1
	n = c - d
	if l3 < n {
		goto o
	}
	o = n
p:
	p = 0
	if p <= l3 {
		goto q
	}
	b = p
r:
	if 0 <= b {
		goto l
	}
	q = l
	r = f
	goto j
h:
	if e&2 != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != 0 {
		k = j
		goto a
	}
	goto i
s:
	k = l1 + 6
	goto a
o:
	o = l3
	goto p
q:
	b = o
	goto r
m:
	t = b<<5 | 8
	goto n
}
func Fn8784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, c, D, g, n, e, E, o, p, h, q, r, s, t, f int32
	var u, v, i, F, w, x, j, y, z, A, k, B, C, G int32
	_ = G
	if l2 <= l1 {
	} else {
		l = l2 - l1
		m.StepsLeft = a - 1
		d = Fn1061(m, l<<1)
		b = m.M
		a = m.StepsLeft
		if d == 0 {
		} else {
			c = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
			if 0 <= l1 {
				D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
				if c < 0 {
					g = D
				} else {
					g = c >> 5
				}
				if l1 < g {
					n = l1
				} else {
					n = g
				}
				e = n
			} else {
				e = 0
			}
			if l2 < 0 {
				E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
				r = c >> 5
				s = E
				t = 0
			} else {
				o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
				p = c >> 5
				if c < 0 {
					h = o
				} else {
					h = p
				}
				if l2 < h {
					q = l2
				} else {
					q = h
				}
				r = p
				s = o
				t = q
			}
			if c < 0 {
				f = s
			} else {
				f = r
			}
			if e < f {
				u = e
			} else {
				u = f
			}
			v = 0
			if v <= e {
				i = u
			} else {
				i = v
			}
			F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			if c&2 != 0 {
				w = l0 + 6
			} else {
				w = F
			}
			x = i<<1 + w
			if x == d {
			} else {
				j = t - e
				y = f - i
				if j < y {
					z = j
				} else {
					z = y
				}
				A = 0
				if A <= j {
					k = z
				} else {
					k = A
				}
				if k <= 0 {
				} else {
					B = k << 1
					if B == 0 {
					} else {
						base.MemoryCopy(m, d, x, B)
					}
				}
			}
			C = 0
			m.StepsLeft = a - 1
			G = Fn8759(m, l0, l3, C, d, C, l)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn8794(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, A, c, n, o, B, e, p, j, q, g, C, h, r, D, s int32
	var k, t, E, l, u, v, w, d, x, F, y, G, z, f int32
	i = 0
	A = m.G0
	c = A + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == i {
		f = i
	} else {
		*(*int32)(unsafe.Add(b, uint32(c))) = 25837860
		o = 2
		*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(o)
		m.StepsLeft = a - 1
		B = Fn8750(m, c, n, 0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		e = Fn8793(m, B)
		b = m.M
		a = m.StepsLeft
		p = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
		j = base.I32_extend16_s(p)
		q = *(*int32)(unsafe.Add(b, uint32(e)+16))
		if p&o != 0 {
			g = e + 6
		} else {
			g = q
		}
		if g == 0 {
			d = 1
		} else {
			C = *(*int32)(unsafe.Add(b, uint32(e)+8))
			if j < 0 {
				h = C
			} else {
				h = j >> 5
			}
			r = 32
			D = base.I32_div_s(h-r, r)
			if h <= 0 {
				d = 1
			} else {
				s = 1
				k = g
				t = i
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					E = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
					l = E + t*37
					u = k + (D<<(uint(s)%32) + 2)
					if uint32(u) < uint32(g+h<<(uint(s)%32)) {
						k = u
						t = l
						continue
					}
					break
					break
				}
				v = 1
				if uint32(l) <= uint32(v) {
					w = v
				} else {
					w = l
				}
				d = w
			}
		}
		*(*int32)(unsafe.Add(b, uint32(e))) = 25837860
		if j&4 == 0 {
			f = d
		} else {
			x = q - 4
			F = *(*int32)(unsafe.Add(b, uint32(x)))
			y = F - 1
			*(*int32)(unsafe.Add(b, uint32(x))) = y
			if y != 0 {
				f = d
			} else {
				G = *(*int32)(unsafe.Add(b, uint32(e)+16))
				z = G - 4
				if z == 25542640 {
					f = d
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, z)
					b = m.M
					a = m.StepsLeft
					f = d
				}
			}
		}
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return f
}
func Fn8796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, f, l, n, o, c, p int32
	if l1 <= 4095 {
		if 75 < uint32(l1) {
			m.StepsLeft = a
			return 0
		}
		d = l1 * 12
		g = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[54])))
		m.StepsLeft = a - 1
		h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d+25838144, l0, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return h
	}
	if uint32(l1) <= 4122 {
		e = l1 * 20
		i = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[55])))
		m.StepsLeft = a - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e+25757136, l0, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return j
	}
	if l1 != 8192 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l0) <= 55295 {
		k = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[56]))))
		c = l0&31 + k<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				f = 640
			} else {
				f = 0
			}
			l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+f)+uint32(_consts[56]))))
			c = l0&31 + l<<2
		} else {
			if 1114111 < uint32(l0) {
				c = 4756
			} else {
				n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[57]))))
				o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+n<<1)+uint32(_consts[56]))))
				c = l0&31 + o<<2
			}
		}
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[56]))))
	m.StepsLeft = a
	return int32(1) << (uint(p) % 32)
}
func Fn8800(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, g, h, i, d int32
	var f int64
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if e != 0 {
			if e != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
		} else {
		}
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if j != 0 {
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			f = 0
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
			*(*int64)(unsafe.Add(a, uint32(c))) = f
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
		}
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[60]))
	if h != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	if i != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	*(*int32)(unsafe.Add(a, _consts[64])) = d
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(d)
	m.StepsLeft = b
	return 1
}
func Fn8809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, q, e, f, g, r, h, i, j, k, s, l, n, o, p, t int32
	var b, u, c int32
	if 55296 <= uint32(l1) {
		goto c
	}
	h = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[56]))))
	j = 31
	k = l1 & j
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<3+k<<(uint(h)%32))+uint32(_consts[56]))))
	if s&j == 12 {
		c = h
		goto a
	}
	b = i<<2 + k
b:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[56]))))
	c = base.B2i32(int32(1)<<(uint(u)%32)&-323586 != 0)
a:
	return c
d:
	if uint32(l1) < 56320 {
		goto e
	}
	l = 0
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+l)+uint32(_consts[56]))))
	o = 31
	p = l1 & o
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n<<3+p<<1)+uint32(_consts[56]))))
	if t&o == 12 {
		c = 1
		goto a
	}
	b = n<<2 + p
	goto b
c:
	if uint32(l1) < 65536 {
		goto d
	}
	if 1114111 < uint32(l1) {
		b = 4756
		goto b
	}
	d = 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[57]))))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+q<<(uint(d)%32))+uint32(_consts[56]))))
	f = 31
	g = l1 & f
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e<<3+g<<(uint(d)%32))+uint32(_consts[56]))))
	if r&f == 12 {
		c = d
		goto a
	}
	b = e<<2 + g
	goto b
e:
	l = 640
	goto f
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aC, j, aD, aE, k, L, u, N, p, l, v, aF, O, aG, aH int32
	var aI, P, aJ, w, Q, aK, R, h, S, T, aL, aM, aN, U, aO, V int32
	var aP, aQ, W, X, q, aR, Y, x, Z, r, aa, ab, c, y, z, ac int32
	var A, aS, B, C, aT, ad, aU, ae, af, s, aV, ag, t, aW, ah, n int32
	var ai, aX, d, i, g, o, aj, ak, D, al, E, am, F, aY, an, aZ int32
	var a0, ao, ap, aq, ar, G, a1, a2, as, at, H, au, a3, av, aw, ax int32
	var ay, az, I, a4, aA, aB, a5, f, J, a6, a7, a8, a9, ba, e int32
	_ = aU
	K = 0
	aC = m.G0
	j = aC - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	if l3 == K {
		e = l2
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aD {
		e = l2
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 < 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aE <= l1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = int32(uint32(k) >> 28)
	if 14 < uint32(L) {
		e = l2
		goto a
	}
	u = int32(1) << (uint(L) % 32)
	if u&16579 == 0 {
		goto i
	}
	U = 0
	if base.B2i32(l0 == U)|base.B2i32(l2 == l0) != 0 {
		n = l2
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aO {
		n = l2
		goto d
	}
	if l2 == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if aP == 19700503 {
		goto k
	}
	W = 1
l:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = 0
	if base.B2i32(x == Z)|base.B2i32(x == 25542640) == Z {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aa = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == aa)|base.B2i32(r == l2+20) == aa {
		goto q
	}
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ab
	c = l2
	y = W
s:
	base.MemoryCopy(m, c, l0, int32(112))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == z {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = A
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aS)
	B = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	if 63 <= A {
		goto t
	}
	ad = B
u:
	m.StepsLeft = b - 1
	aU = Fn1016(m, ad, ac)
	a = m.M
	b = m.StepsLeft
f:
	if y != 0 {
		goto v
	}
	ae = 19641227
w:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ae
	if y != 0 {
		goto x
	}
	af = 19700503
y:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		n = c
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = aV + 1
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ag == 0 {
		n = c
		goto d
	}
	t = ag
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = aW + 1
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ah != 0 {
		t = ah
		goto z
	}
	n = c
d:
	ai = n
A:
	e = ai
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	e = l2
	goto a
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = aX + 20
	i = j + 12
	g = -1
	if l1 < 0 {
		f = g
		goto b
	}
	o = k & 268435455
	switch int32(uint32(k)>>28) - 2 {
	case 0:
		goto C
	default:
		f = g
	case 2:
		goto D
	case 3:
		goto E
	}
b:
	J = f
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ba = Fn8846(m, a6, J, a7, l1, a8, a9, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto a
i:
	if u&52 != 0 {
		goto B
	}
	if u&768 == 0 {
		e = l2
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = N + 20
	l = -1
	if l1 < 0 {
		h = l
		goto c
	}
	v = k & 268435455
	switch int32(uint32(k)>>28) - 8 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		h = l
	}
c:
	S = h
H:
	T = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	aN = Fn8846(m, N, S, T, l1, aL, aM, T, l2, l3)
	a = m.M
	b = m.StepsLeft
	e = aN
	goto a
G:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	P = aI + v<<1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if uint32(aJ) <= uint32(l1) {
		h = l
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P+l1<<1)+2)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if Q <= w {
		goto I
	}
	R = w
J:
	h = R | 1610612736
	goto c
F:
	if v == 0 {
		h = l
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = aF + v<<2
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	if aG <= l1 {
		h = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O+l1<<2)+4))
	S = aH
	goto H
I:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	R = aK + (w - Q)
	goto J
j:
	m.StepsLeft = b - 1
	V = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		c = V
		y = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	ai = 0
	goto A
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	W = base.B2i32(aQ != 19641227)
	goto l
m:
	q = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aR - 1
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if Y != 0 {
		q = Y
		goto K
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto r
t:
	m.StepsLeft = b - 1
	C = Fn1061(m, A+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if C != 0 {
		m.StepsLeft = b - 1
		aT = Fn1016(m, C, B)
		a = m.M
		b = m.StepsLeft
		ad = aT
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto f
v:
	ae = 0
	goto w
x:
	af = 0
	goto y
D:
	if o == 0 {
		f = g
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = aw + o<<2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay <= l1 {
		f = g
		goto b
	}
	az = ax + 4
	if i != 0 {
		goto L
	}
M:
	aB = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(az+ay<<(uint(aB)%32)+l1<<(uint(aB)%32))))
	f = a5
	goto b
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = a0 + o<<1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if uint32(ap) <= uint32(l1) {
		f = g
		goto b
	}
	aq = ao + 2
	if i != 0 {
		goto N
	}
O:
	at = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aq+l1<<(uint(at)%32)+ap<<(uint(at)%32)))))
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if au <= H {
		goto P
	}
	av = H
Q:
	J = av | 1610612736
	goto g
C:
	if o == 0 {
		f = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = aj + o<<2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(D) <= uint32(l1) {
		f = g
		goto b
	}
	al = ak + 2
	E = 1
	if i != 0 {
		goto R
	}
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(al+D<<(uint(E)%32)+(D^-1)&E<<(uint(E)%32)+l1<<2)))
	J = aZ
	goto g
R:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(al+l1<<1))))
	if F < am {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = aY + F - am
U:
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto S
T:
	an = F + aj
	goto U
N:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aq+l1<<1))))
	if G < ar {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = a2 + G - ar
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	goto O
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = a1 + G
	goto W
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = a3 + (H - au)
	goto Q
L:
	I = *(*int32)(unsafe.Add(a, uint32(az+l1<<2)))
	if 0 <= I {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = a4 + I&2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	goto M
X:
	aA = I + aw
	goto Y
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, p, q, r, h, i, d, s, j, f, k, e, l int32
	var t, u int32
	n = m.G0
	c = n - 144
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	g = c + 32
	base.MemoryFill(m, g, int32(0), int32(112))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto c
	}
	h = l0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, h, c+12, l2, l3)
	a = m.M
	b = m.StepsLeft
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = 0
	if base.B2i32(f == k)|base.B2i32(f == 25542640) == k {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l = 0
	if base.B2i32(e == 25542640)|base.B2i32(e == l)|base.B2i32(e == c+52) == l {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if t != 19700503 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if u != 19641227 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+32)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
c:
	m.StepsLeft = b - 1
	q = Fn8850(m, l0, l1, g, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto e
	}
	h = q
	goto d
f:
	d = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s - 1
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		d = j
		goto l
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn8855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, o, u, p, v, I, q, h, J, e, f, w, k, K int32
	var L, r, N, O, x, y, s, z, d, P, Q, A, R, B, S, l int32
	var T, U, C, D, t, V, W, X, E, F, i, j, n, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, g int32
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	if l3 == 0 {
		g = l2
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < H {
		g = l2
		goto a
	}
	if l0 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(o&-268435456 != 536870912)&base.B2i32(o&-536870912 != 1073741824) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	g = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = l2
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = c + 8
	m.StepsLeft = b - 1
	v = Fn8891(m, u+20, o, c+4, p)
	a = m.M
	b = m.StepsLeft
	if v == -1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ah = Fn8846(m, u, v, ae, -1, af, ag, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	g = ah
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	g = l2
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if I == 0 {
		goto e
	}
	q = c + 12
	h = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	k = 2
	if f == h {
		i = k
		j = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if K == 0 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if O != 0 {
		x = h
		goto f
	}
	i = k
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	n = j
c:
	m.G0 = e + 16
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ad = Fn8846(m, n, Z, aa, -1, ab, ac, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	g = ad
	goto a
f:
	y = f
	s = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if d == 0 {
		i = k
		j = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if P != 0 {
		z = d
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	A = Fn8891(m, d+20, Q, e+8, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A == -1 {
		y = d
		s = s + 1
		goto k
	}
	if s == 0 {
		n = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	if B == 0 {
		goto m
	}
	l = B
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	switch T {
	case 0:
		t = 8637602
		goto d
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if r == -1 {
		i = k
		j = h
		goto b
	}
	n = f
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	r = Fn8891(m, f+20, L, e+8, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if N == 0 {
		goto q
	}
	if r != -1 {
		n = f
		goto c
	}
	x = 1
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	S = Fn8475(m, e+12)
	a = m.M
	b = m.StepsLeft
	l = S
	goto n
d:
	m.StepsLeft = b - 1
	V = Fn1015(m, R, t)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto r
	}
	F = -127
s:
	i = F
	j = d
	goto b
o:
	t = l + 19
	goto d
p:
	U = *(*int32)(unsafe.Add(a, uint32(l)+28))
	C = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if C != 0 {
		goto t
	}
	D = 8637602
u:
	t = D
	goto d
t:
	D = C
	goto u
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = Fn1015(m, W, 8409831)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto v
	}
	E = -127
w:
	F = E
	goto s
v:
	E = -128
	goto w
}
func Fn9044(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, g, i, h, j, k, l, e, n, o, f, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25543456
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
		if r != 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+88))
			if d == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(d)+8))
				i = 0
				if base.B2i32(g == i)|base.B2i32(g == 25542640) == i {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				h = *(*int32)(unsafe.Add(a, uint32(d)+4))
				j = 0
				if base.B2i32(h == j)|base.B2i32(h == 25542640) == j {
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
		k = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if k != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, k)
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
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e == l {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		if n != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, n)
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
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == o {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(f)))
		if p != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, p)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if f == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b
	return
}
func Fn9080(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, h, i, e, j, s, k, t, u, f, l, n, g, c, v int32
	var w, o, x, p, y, q int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 25857440
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863332
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if r == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		if h <= 0 {
		} else {
			i = h
			e = d
			j = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
				k = *(*int32)(unsafe.Add(a, uint32(s+e)))
				if k != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
					m.StepsLeft = b - 1
					m.T0[t].(func(*base.Module, int32))(m, k)
					a = m.M
					b = m.StepsLeft
					u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
					f = u
				} else {
					f = i
				}
				l = j + 1
				if l < f {
					i = f
					e = e + 4
					j = l
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(c == 25542640)|base.B2i32(c == g)|base.B2i32(c == l0+68) == g {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		o = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(o)))
		p = x - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			q = y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, h, i, e, j, s, k, t, u, f, l, n, g, c, v int32
	var w, o, x, p, y, q int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 25857440
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863332
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if r == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		if h <= 0 {
		} else {
			i = h
			e = d
			j = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
				k = *(*int32)(unsafe.Add(a, uint32(s+e)))
				if k != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
					m.StepsLeft = b - 1
					m.T0[t].(func(*base.Module, int32))(m, k)
					a = m.M
					b = m.StepsLeft
					u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
					f = u
				} else {
					f = i
				}
				l = j + 1
				if l < f {
					i = f
					e = e + 4
					j = l
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(c == 25542640)|base.B2i32(c == g)|base.B2i32(c == l0+68) == g {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		o = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(o)))
		p = x - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			q = y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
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
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, k, c, v, l, w, n, x, f, d, g, o, y, h int32
	var z, A, B, C, D, E, p, F, e, q, r, s, i, G int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+228))
	m.StepsLeft = b - 1
	k = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	c = l1 - k
	if base.B2i32(j-k < j) != base.B2i32(c < l1) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		m.StepsLeft = b
		return
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= 0 {
		l = 1461
		w = base.I32_div_u_s(c, l)
		n = -1
		x = base.I32_div_u_s(c^n, l)
		if 0 <= c {
			f = w
		} else {
			f = x ^ n
		}
		d = f*-1461 + c
		g = 365
		o = base.I32_div_s(d, g)
		y = base.I32_div_s(d, int32(-1460))
		h = o + f<<2 + y
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		A = *(*int32)(unsafe.Add(a, uint32(z)+232))
		m.StepsLeft = b - 1
		B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, h)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		D = *(*int32)(unsafe.Add(a, uint32(C)+236))
		m.StepsLeft = b - 1
		E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, h)
		a = m.M
		b = m.StepsLeft
		p = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
		*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
		F = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(F)
		if d == 1460 {
			e = g
		} else {
			e = d - o*g
		}
		q = 30
		r = base.I32_div_s(base.I32_extend16_s(e), q)
		s = base.I32_extend16_s(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = s
		G = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(G)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e + i
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_extend16_s(e - r*q + i)
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, I, p, e, c, i, g, J, j, r, A, s, B, K, L, N int32
	var O, P, Q, R, S, T, U, k, t, C, u, D, f, v, d, l int32
	var h, V, n, w, E, x, F, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, o, y, G, z, H int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	q = 0
	I = m.G0
	p = I - 48
	m.G0 = p
	e = l0 + 4
	m.StepsLeft = b - 1
	c = Fn8485(m, p+12, l2, q, q, q)
	a = m.M
	b = m.StepsLeft
	if e == c {
		goto a
	}
	i = c + 4
	g = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if j == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = 0
	if base.B2i32(r == A)|base.B2i32(r == 25542640) == A {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = 0
	if base.B2i32(s == B)|base.B2i32(s == 25542640) == B {
		goto k
	}
l:
	if j == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
b:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch L {
	case 0:
		goto a
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25543456
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	C = 0
	if base.B2i32(t == C)|base.B2i32(t == 25542640) == C {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = 0
	if base.B2i32(u == D)|base.B2i32(u == 25542640) == D {
		goto q
	}
r:
	if k == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	f = l0 + 40
	v = 0
	m.StepsLeft = b - 1
	d = Fn8485(m, p+12, l1, v, v, v)
	a = m.M
	b = m.StepsLeft
	if f == d {
		goto d
	}
	l = d + 4
	h = l0 + 44
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if V != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if n == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = 0
	if base.B2i32(w == E)|base.B2i32(w == 25542640) == E {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = 0
	if base.B2i32(x == F)|base.B2i32(x == 25542640) == F {
		goto u
	}
v:
	if n == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch X {
	case 0:
		goto d
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto g
i:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	ah = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+13))
	*(*int32)(unsafe.Add(a, uint32(e)+13)) = Q
	ag = *(*int64)(unsafe.Add(a, uint32(c)+5))
	*(*int64)(unsafe.Add(a, uint32(e)+5)) = ag
	R = *(*int32)(unsafe.Add(a, uint32(c)+17))
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = R
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+23))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = T
	goto g
o:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25543456
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = 0
	if base.B2i32(y == G)|base.B2i32(y == 25542640) == G {
		goto y
	}
z:
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = 0
	if base.B2i32(z == H)|base.B2i32(z == 25542640) == H {
		goto A
	}
B:
	if o == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = p + 48
	m.StepsLeft = b
	return
d:
	goto h
s:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	am = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ap
	goto d
x:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Y
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+13))
	*(*int32)(unsafe.Add(a, uint32(f)+13)) = ab
	al = *(*int64)(unsafe.Add(a, uint32(d)+5))
	*(*int64)(unsafe.Add(a, uint32(f)+5)) = al
	ac = *(*int32)(unsafe.Add(a, uint32(d)+17))
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = ac
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+23))
	*(*int32)(unsafe.Add(a, uint32(f)+23)) = ae
	goto h
y:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aL, C, D, E, F, o, G, H, I, J, p, c, f, K, g int32
	var L, aM, N, aN, h, O, P, aO, Q, R, S, aP, T, q, r, U int32
	var aQ, V, aR, i, W, X, aS, Y, Z, aa, aT, ab, s, t, ac, aU int32
	var u, v, ad, ae, aV, aW, w int32
	var x, af, ag, ah, y, ai, aj, ak, al, am, an, aX, aY, z, ao, ap int64
	var d, l, aq, ar, as, at, au, av, aw, ax, j, ay, az, aA, aZ, a0 int64
	var A, aB, aC, e, n, aD, aE, aF, aG, aH, aI, aJ, aK, k int64
	B = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B < aL {
		w = B
		goto e
	}
	if l2 < 0 {
		goto k
	}
	if uint32(l2) < 13 {
		c = l1
		f = l2
		goto f
	}
	G = l1
	H = l2
	y = base.I64_extend_i32_s(l1)*12 + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.I64_rem_s(y, int64(19))
	I = G + 1
	aj = 12
	if ai < 0 {
		goto m
	}
	ak = aj
n:
	if ai < ak {
		goto o
	}
	J = -13
p:
	p = J + H
	if 12 < uint32(p) {
		G = I
		H = p
		y = y + aj
		goto l
	}
	c = I
	f = p
f:
	K = 1
	if uint32(f-K) <= uint32(K) {
		goto q
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f*3)+uint32(_consts[70]))))
	w = aW
e:
	m.StepsLeft = b
	return w
k:
	C = l1
	D = l2
	x = base.I64_extend_i32_s(l1)*12 + 5
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = base.I64_rem_s(x, int64(19))
	ag = 12
	E = C - 1
	if af < 0 {
		goto s
	}
	ah = ag
t:
	if af < ah {
		goto u
	}
	F = 13
v:
	o = F + D
	if o < 0 {
		C = E
		D = o
		x = x - ag
		goto r
	}
	c = E
	f = o
	goto f
s:
	ah = -7
	goto t
u:
	F = 12
	goto v
m:
	ak = -7
	goto n
o:
	J = -12
	goto p
q:
	g = c + 1
	L = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 5345
	*(*int32)(unsafe.Add(a, _consts[68])) = 1363
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L < aM {
		q = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	if N != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 5111
	m.StepsLeft = b - 1
	h = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
y:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = Q
	r = Q
g:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 5345
	*(*int32)(unsafe.Add(a, _consts[68])) = 1363
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U < aQ {
		s = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	if V != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 5111
	m.StepsLeft = b - 1
	i = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
B:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = Y
	t = Y
h:
	ac = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < aU {
		w = ac
		goto e
	}
	u = r - t
	if 380 < u {
		goto C
	}
	v = u
D:
	if v == 355 {
		goto E
	}
	ad = 1
F:
	if v != 353 {
		goto G
	}
	ae = 0
H:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(f*3+ae)+uint32(_consts[70]))))
	m.StepsLeft = b
	return aV
a:
	r = q
	goto g
i:
	m.StepsLeft = b - 1
	S = Fn8593(m, R, g)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aP <= 0 {
		goto I
	}
J:
	q = 0
	goto a
w:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	R = aN
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25866080
	O = 0
	m.StepsLeft = b - 1
	P = Fn8588(m, 5112, 4746, O, 3, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[69])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO <= O {
		R = P
		goto i
	}
	m.StepsLeft = b - 1
	Fn9166(m, h)
	a = m.M
	b = m.StepsLeft
	goto y
I:
	if S != 0 {
		q = S
		goto a
	}
	al = base.I64_extend_i32_s(g)
	am = al * 235
	an = 19
	aX = base.I64_div_u_s(am-234, an)
	aY = base.I64_div_u_s(233-am, an)
	if 0 < g {
		goto K
	}
	z = aY ^ -1
L:
	ao = z*13753 + 12084
	ap = base.I64_div_s(ao, int64(25920))
	d = ap + z*29
	l = base.I64_rem_s(d, int64(7))
	if base.B2i32(6 < uint64(l))|base.B2i32(int64(1)<<(uint(l)%64)&84 == 0) == 0 {
		goto M
	}
	aq = ao - ap*25920
	if base.B2i32(l != 1)|base.B2i32(aq < 16405) == 0 {
		goto N
	}
	if base.B2i32(l != 0)|base.B2i32(aq < 23270) != 0 {
		j = d
		goto c
	}
	av = 12
	aw = base.I64_rem_s(base.I64_extend_i32_s(g-1)*av+17, int64(19))
	if aw < 0 {
		goto O
	}
	ax = av
P:
	j = d + base.I64_extend_i32_u(base.B2i32(ax <= aw))
c:
	if uint64(j+2147483648) <= 4294967295 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto J
K:
	z = aX
	goto L
M:
	j = d + 1
	goto c
N:
	ar = 12
	as = base.I64_rem_s(al*ar+17, int64(19))
	if as < 0 {
		goto R
	}
	at = ar
S:
	if as < at {
		goto T
	}
	au = d
U:
	j = au
	goto c
R:
	at = -7
	goto S
T:
	au = d + 2
	goto U
O:
	ax = -7
	goto P
Q:
	T = base.I32_wrap_i64(j)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, g, T, l3)
	a = m.M
	b = m.StepsLeft
	r = T
	goto g
b:
	t = s
	goto h
j:
	m.StepsLeft = b - 1
	aa = Fn8593(m, Z, c)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT <= 0 {
		goto V
	}
W:
	s = 0
	goto b
z:
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Z = aR
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25866080
	W = 0
	m.StepsLeft = b - 1
	X = Fn8588(m, 5112, 4746, W, 3, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[69])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aS <= W {
		Z = X
		goto j
	}
	m.StepsLeft = b - 1
	Fn9166(m, i)
	a = m.M
	b = m.StepsLeft
	goto B
V:
	if aa != 0 {
		s = aa
		goto b
	}
	ay = base.I64_extend_i32_s(c)
	az = ay * 235
	aA = 19
	aZ = base.I64_div_u_s(az-234, aA)
	a0 = base.I64_div_u_s(233-az, aA)
	if 0 < c {
		goto X
	}
	A = a0 ^ -1
Y:
	aB = A*13753 + 12084
	aC = base.I64_div_s(aB, int64(25920))
	e = aC + A*29
	n = base.I64_rem_s(e, int64(7))
	if base.B2i32(6 < uint64(n))|base.B2i32(int64(1)<<(uint(n)%64)&84 == 0) == 0 {
		goto Z
	}
	aD = aB - aC*25920
	if base.B2i32(n != 1)|base.B2i32(aD < 16405) == 0 {
		goto aa
	}
	if base.B2i32(n != 0)|base.B2i32(aD < 23270) != 0 {
		k = e
		goto d
	}
	aI = 12
	aJ = base.I64_rem_s(base.I64_extend_i32_s(c-1)*aI+17, int64(19))
	if aJ < 0 {
		goto ab
	}
	aK = aI
ac:
	k = e + base.I64_extend_i32_u(base.B2i32(aK <= aJ))
d:
	if uint64(k+2147483648) <= 4294967295 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto W
X:
	A = aZ
	goto Y
Z:
	k = e + 1
	goto d
aa:
	aE = 12
	aF = base.I64_rem_s(ay*aE+17, int64(19))
	if aF < 0 {
		goto ae
	}
	aG = aE
af:
	if aF < aG {
		goto ag
	}
	aH = e
ah:
	k = aH
	goto d
ae:
	aG = -7
	goto af
ag:
	aH = e + 2
	goto ah
ab:
	aK = -7
	goto ac
ad:
	ab = base.I32_wrap_i64(k)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, c, ab, l3)
	a = m.M
	b = m.StepsLeft
	t = ab
	goto h
C:
	v = u - 30
	goto D
E:
	ad = 2
	goto F
G:
	ae = ad
	goto H
}
func Fn9433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, f, y, z, g, A, h, i, j, k, B, l, C, D, n int32
	var E, F, G, o, H, d, p, q, r, s, t, u, v, w, c int32
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < x {
		c = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&1 == 0 {
		goto b
	}
	l = f
c:
	if l&2 == 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 1397 <= d {
		goto f
	}
	t = 1396 - d
	u = 67
	v = base.I32_div_u_s(t, u)
	w = v<<1 - base.B2i32(uint32(t-v*u) < 34) + 2
g:
	c = w + d + 579
a:
	m.StepsLeft = b
	return c
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+124))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	g = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < A {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&20 == 4 {
		goto h
	}
	i = -12
i:
	j = i&h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < B {
		c = k
		goto a
	}
	l = j
	goto c
h:
	i = -10
	goto i
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+128))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < E {
		c = n
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	G = F | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(G)
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < H {
		c = o
		goto a
	}
	goto e
f:
	p = d - 1397
	q = 67
	r = base.I32_div_u_s(p, q)
	if 32 < uint32(p-r*q) {
		goto j
	}
	s = 0
k:
	w = s - r<<1
	goto g
j:
	s = -1
	goto k
}
func Fn9565(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, c int32
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	if d != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if e != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	if f != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	if g != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	if h != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if i != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	if j != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	m.StepsLeft = b
	return 1
}
func Fn9567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, q, f, r, s, g, t, h, i, u, j, k int32
	var l, n, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p < 0 {
		goto c
	}
d:
	e = 0
	if base.B2i32(p <= e)|base.B2i32(e <= o) == e {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 2
	s = *(*int32)(unsafe.Add(a, uint32(q+f<<(uint(r)%32))))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(q+g<<(uint(r)%32))))
	if s < t {
		goto f
	}
	h = 1
	if t < s {
		b = h
		goto a
	}
	if f < g {
		goto g
	}
	if g < f {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = i + 51
	if uint32(u) < 4294967288 {
		goto h
	}
	j = i*3 + 180
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = k + 59
	if uint32(l) < 8 {
		goto j
	}
	n = k - 30
k:
	if j < n {
		b = h
		goto a
	}
	if n < j {
		b = -1
		goto a
	}
	v = base.B2i32(4294967287 < uint32(u))
	if v == 0 {
		goto l
	}
b:
	b = 0 - v&base.B2i32(7 < uint32(l))
a:
	return b
c:
	if 0 < o {
		b = 1
		goto a
	}
	goto d
e:
	return -1
f:
	return -1
g:
	return -1
h:
	j = i - 30
	goto i
j:
	n = k*3 + 180
	goto k
l:
	if uint32(l) < 8 {
		b = 1
		goto a
	}
	goto b
	goto b
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, j, q, r, e, f, g, i, d, k, h, l, n, o, s int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(p+l1<<3)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = e + l3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= g {
		goto d
	}
	i = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = i << 1
	if d <= f {
		i = d
		goto e
	}
	if i == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		h = k
		goto b
	}
	if c != 25542640 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if l3 == 0 {
		goto a
	}
	o = j >> 31
	base.MemoryCopy(m, n+(l-f), r+(j^o-o)+l2+1, l3)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return s
d:
	l = g
	n = c
	goto c
b:
	if e != 0 {
		goto i
	}
j:
	if c != 25542640 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	l = d
	n = h
	goto c
f:
	h = 25542640
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	base.MemoryCopy(m, h+(d-e), c+(g-e), e)
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn9845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 212
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	u = Fn9840(m, l2+96, l1, l0+4, l3)
	a = m.M
	b = m.StepsLeft
	c = 0 - u
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 192
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = v + c
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = d
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+132)) = uint8(w)
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto f
	}
	goto e
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if q != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if r == 3 {
		s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
		t = int32(*(*int16)(unsafe.Add(a, uint32(l2)+108)))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = s - t
		c = 0
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn9841(m, l2+96, l1, l3)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, l, c, z, d, e, A, n, o, p, B, q, r, f, s, t int32
	var h, i, g, j, u, C, v, D, w, E, x, y int32
	k = 3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l+l1<<(uint(k)%32))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if d < 0 {
		goto a
	}
	e = d >> 5
b:
	if uint32(e) <= uint32(c) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = d & 2
	if o != 0 {
		goto d
	}
	p = n
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	q = o
	r = n
	f = B
f:
	s = l3 + 1
	if s < f {
		goto g
	}
	t = s
h:
	if q != 0 {
		goto i
	}
	h = r
j:
	i = h + (c+l3)<<1 + 4
	g = l3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = g + 1
	if f <= j {
		goto l
	}
	u = 65535
	if uint32(g+(c+2)) < uint32(e) {
		goto m
	}
	v = u
n:
	D = *(*int32)(unsafe.Add(a, uint32(l+l2<<(uint(k)%32))))
	w = g + D + 2
	if uint32(w) < uint32(e) {
		goto o
	}
	x = u
p:
	y = 65535
	if v&y == x&y {
		i = i + 2
		g = j
		goto k
	}
	m.StepsLeft = b
	return j
a:
	e = z
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = d & 2
	r = A
	f = 65535
	goto f
d:
	p = l0 + 14
	goto e
g:
	t = f
	goto h
i:
	h = l0 + 14
	goto j
l:
	m.StepsLeft = b
	return t
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	v = C
	goto n
o:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h+w<<1))))
	x = E
	goto p
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e, j, i, k, l, n, o, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	f = d + l2
	g = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if f <= g {
		goto c
	}
	h = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = h << 1
	if e <= f {
		h = e
		goto d
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn1061(m, h<<2)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto f
	}
	i = j
g:
	if d <= 0 {
		goto b
	}
	k = d << 1
	if k == 0 {
		goto b
	}
	l = 1
	base.MemoryCopy(m, i+(e-d)<<(uint(l)%32), c+(g-d)<<(uint(l)%32), k)
b:
	if c != 25542640 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = i
	n = i
	o = e
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = f
	if l2 <= 0 {
		goto a
	}
	p = l2 << 1
	if p != 0 {
		base.MemoryCopy(m, n+(o-f)<<1, l1, p)
		q = *(*int32)(unsafe.Add(b, uint32(l0)+92))
		m.StepsLeft = a
		return q
	}
a:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a
	return r
f:
	if c != 25542640 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 0
	goto a
c:
	n = c
	o = g
	goto j
e:
	i = 25542640
	goto g
h:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
k:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto l
}
func Fn9884(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, e, p, y, c, f, q, g, r, h, s, i, t, j int32
	var u, k, v, z, l, w, A, x int32
	d = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d < n {
		o = n
		e = d
		p = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = *(*int32)(unsafe.Add(b, uint32(y+e)))
			if c != 0 {
				f = *(*int32)(unsafe.Add(b, uint32(c)+24))
				q = 0
				if base.B2i32(f == q)|base.B2i32(f == 25542640) == q {
					m.StepsLeft = a - 1
					Fn1062(m, f)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				g = *(*int32)(unsafe.Add(b, uint32(c)+20))
				r = 0
				if base.B2i32(g == r)|base.B2i32(g == 25542640) == r {
					m.StepsLeft = a - 1
					Fn1062(m, g)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				h = *(*int32)(unsafe.Add(b, uint32(c)+16))
				s = 0
				if base.B2i32(h == s)|base.B2i32(h == 25542640) == s {
					m.StepsLeft = a - 1
					Fn1062(m, h)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				i = *(*int32)(unsafe.Add(b, uint32(c)+12))
				t = 0
				if base.B2i32(i == t)|base.B2i32(i == 25542640) == t {
					m.StepsLeft = a - 1
					Fn1062(m, i)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				j = *(*int32)(unsafe.Add(b, uint32(c)+8))
				u = 0
				if base.B2i32(j == u)|base.B2i32(j == 25542640) == u {
					m.StepsLeft = a - 1
					Fn1062(m, j)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				k = *(*int32)(unsafe.Add(b, uint32(c)+4))
				v = 0
				if base.B2i32(k == v)|base.B2i32(k == 25542640) == v {
					m.StepsLeft = a - 1
					Fn1062(m, k)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				if c != 25542640 {
					m.StepsLeft = a - 1
					Fn1062(m, c)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				z = *(*int32)(unsafe.Add(b, uint32(l0)))
				l = z
			} else {
				l = o
			}
			w = p + 1
			if w < l {
				o = l
				e = e + 4
				p = w
				continue
			}
			break
			break
		}
	} else {
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if A == 0 {
	} else {
		x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if x == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, x)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var o, C, h, b, p, q, r, s, d, g, i, t, D, e, E, j int32
	var k, F, u, v, w, l, n, x, y, z, A, B, f int32
	o = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if o&1 != 0 {
		f = 255
		goto a
	}
	C = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	h = base.I32_extend16_s(o)
	if h < 0 {
		goto b
	}
	b = h >> 5
c:
	p = b & (b >> 31)
	q = b - p
	if b < q {
		goto d
	}
	r = q
e:
	s = 0
	if s <= b {
		goto f
	}
	d = s
g:
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	if g == 0 {
		goto h
	}
	if l2 < 0 {
		goto i
	}
	e = l2
j:
	E = base.B2i32(d < e)
	j = base.B2i32(e < d) - E
	if d < e {
		goto k
	}
	k = e
l:
	if k <= 0 {
		f = j
		goto a
	}
	F = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if h&2 != 0 {
		goto m
	}
	u = F
n:
	v = p<<1 + u
	if v == g {
		f = j
		goto a
	}
	w = k + 1
	l = v
	n = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint16)(unsafe.Add(c, uint32(l))))
	y = int32(*(*uint16)(unsafe.Add(c, uint32(n))))
	if x == y {
		goto p
	}
	f = int32(uint32(x-y)>>15) | 1
a:
	m.StepsLeft = a
	return base.I32_extend8_s(f)
b:
	b = C
	goto c
d:
	r = b
	goto e
f:
	d = r
	goto g
h:
	m.StepsLeft = a
	return base.I32_extend8_s(base.B2i32(d != 0))
i:
	i = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = i + 2
	D = int32(*(*uint16)(unsafe.Add(c, uint32(i+g))))
	if D != 0 {
		i = t
		goto q
	}
	e = (t - 2) >> 1
	goto j
k:
	k = d
	goto l
m:
	u = l0 + 6
	goto n
p:
	z = 2
	A = 1
	B = w - A
	if A < B {
		w = B
		l = l + z
		n = n + z
		goto o
	}
	f = j
	goto a
}
func Fn9995(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, h, i, e, j, s, k, t, u, f, l, n, g, c, v int32
	var w, o, x, p, y, q int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25857440
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893320
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if r == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if h <= 0 {
		} else {
			i = h
			e = d
			j = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
				k = *(*int32)(unsafe.Add(a, uint32(s+e)))
				if k != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
					m.StepsLeft = b - 1
					m.T0[t].(func(*base.Module, int32))(m, k)
					a = m.M
					b = m.StepsLeft
					u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
					f = u
				} else {
					f = i
				}
				l = j + 1
				if l < f {
					i = f
					e = e + 4
					j = l
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if n != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(c == 25542640)|base.B2i32(c == g)|base.B2i32(c == l0+68) == g {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		o = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(o)))
		p = x - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			q = y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9996(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, h, i, e, j, s, k, t, u, f, l, n, g, c, v int32
	var w, o, x, p, y, q int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25857440
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893320
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if r == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if h <= 0 {
		} else {
			i = h
			e = d
			j = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
				k = *(*int32)(unsafe.Add(a, uint32(s+e)))
				if k != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
					m.StepsLeft = b - 1
					m.T0[t].(func(*base.Module, int32))(m, k)
					a = m.M
					b = m.StepsLeft
					u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
					f = u
				} else {
					f = i
				}
				l = j + 1
				if l < f {
					i = f
					e = e + 4
					j = l
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if n != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(c == 25542640)|base.B2i32(c == g)|base.B2i32(c == l0+68) == g {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		o = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(o)))
		p = x - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			q = y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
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
func Fn10072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, n, E, o, p, g, F, q, r, s, f, d, t int32
	var h, i, u, v, j, k, w, x, y, l, G, H, I, J, K, z int32
	var A, L, e, N int32
	_, _ = E, N
	B = m.G0
	c = B - 48
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	o = l1
d:
	p = c + 42
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	if F <= 0 {
		e = p
		goto a
	}
	q = 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))))
	if r <= q {
		goto e
	}
	s = r
f:
	f = o
	d = p
	t = g
	h = 0
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(f == 0)&base.B2i32(uint32(s&255) <= uint32(i&255)) != 0 {
		e = d
		goto a
	}
	if h&255 != 3 {
		j = d
		k = h + 1
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[83]))))
	if u == 0 {
		j = d
		k = 4
		goto b
	}
	v = d - 2
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(u)
	j = v
	k = 1
b:
	w = c + 8
	x = 10
	y = base.I32_div_s(f, x)
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f - y*x
	l = j - 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[84]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	J = H + I
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = base.I32_extend8_s(i + 1)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[81]))))
	if z < L {
		f = K
		d = l
		t = A
		h = k
		i = z
		goto g
	}
	e = l
a:
	m.StepsLeft = b - 1
	N = Fn8749(m, l3, e, 0, 13-(e-(c+16))>>1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(D)
	n = 0
	m.StepsLeft = b - 1
	E = Fn8749(m, l3, c+16, n, 1)
	a = m.M
	b = m.StepsLeft
	o = n - l1
	goto d
e:
	s = q
	goto f
}
func Fn10221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, D, E, r, F, s, G, e, f, H, g, t, I, u int32
	var J, v, w, h, i, j, x, y, z, k, A, l, n, o, K, L int32
	var N, p, q, O, P, Q, c int32
	var R, S int64
	d = 0
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	if R != S {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != C {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if D != E {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if r&1 != 0 {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if s&1 != 0 {
		c = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = base.I32_extend16_s(r)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = base.I32_extend16_s(s)
	if g < 0 {
		goto g
	}
	t = g >> 5
h:
	if f != t {
		c = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e&2 != 0 {
		goto i
	}
	u = I
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g&2 != 0 {
		goto k
	}
	v = J
l:
	w = f << 1
	h = 0
	if w == h {
		l = h
		goto c
	}
	i = u
	j = v
	x = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if y == z {
		goto n
	}
	l = y - z
c:
	if l != 0 {
		c = d
		goto b
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o != 0 {
		goto p
	}
	if n != 0 {
		goto a
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		goto r
	}
	if p != 0 {
		goto a
	}
	c = 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if F&1 != 0 {
		goto o
	}
	goto a
e:
	f = G
	goto f
g:
	t = H
	goto h
i:
	u = l0 + 22
	goto j
k:
	v = l1 + 22
	goto l
n:
	k = 1
	A = x - k
	if A != 0 {
		i = i + k
		j = j + k
		x = A
		goto m
	}
	l = h
	goto c
p:
	if n == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, o, n)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto a
	}
	goto q
r:
	if p == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Q
}
func Fn10326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, e, f, g, p, q, r, h, s, i, t, j, u, v int32
	var w, x, k, y, l, z, n int32
	_ = v
	o = m.G0
	c = o + -64
	m.G0 = c
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d)
	e = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25898948
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if l1&32768 != 0 {
		f = d
	} else {
		f = 1
	}
	m.StepsLeft = b - 1
	g = Fn8579(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	m.StepsLeft = b - 1
	p = Fn8680(m, g, c)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if q&4 == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			h = r - 4
			s = *(*int32)(unsafe.Add(a, uint32(h)))
			i = s - 1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				j = t - 4
				if j == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		u = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
		m.StepsLeft = b - 1
		v = Fn8750(m, l0+4, c, 0)
		a = m.M
		b = m.StepsLeft
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&4 == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)+16))
		k = x - 4
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		l = y - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(c)+16))
			n = z - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25898992
	m.G0 = c - -64
	m.StepsLeft = b
	return l0
}
func Fn10358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, ak, c, al, e, v, G, am, H, j, k, an, I, J, l int32
	var w, K, L, ao, x, N, O, ap, P, aq, g, r, y, ar, Q, s int32
	var R, n, as, d, at, f, z, S, au, T, o, p, av, U, V, q int32
	var A, W, X, aw, B, Y, Z, ax, aa, ay, h, t, C, az, ab, u int32
	var ac, aA, ad, aB, ae, aC, af, aD, ag, aE, ah, aF, ai, aG, aj, aH int32
	var aI, aJ, D, aK, aL, E, aM, aN int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = l1 + 72
	ak = m.G0
	c = ak - 80
	m.G0 = c
	if F == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = 2
	w = 0
j:
	K = 0
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if L&1 != 0 {
		g = K
		r = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = base.I32_extend16_s(L)
	if x < 0 {
		goto k
	}
	N = x >> 5
l:
	if w != N {
		g = K
		r = l
		goto a
	}
	if l&2 != 0 {
		goto m
	}
	O = e
n:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if x&2 != 0 {
		goto o
	}
	P = ap
p:
	m.StepsLeft = b - 1
	aq = Fn1011(m, O, P, w<<1)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(aq == 0)
	r = l
a:
	if r&4 == 0 {
		s = g
		goto b
	}
	y = e - 4
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = ar - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	if Q != 0 {
		s = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	s = g
b:
	m.G0 = c + 80
	if s == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1 + 136
	as = m.G0
	d = as - 80
	m.G0 = d
	if R == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	q = 2
	A = 0
s:
	W = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if X&1 != 0 {
		h = W
		t = q
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = base.I32_extend16_s(X)
	if B < 0 {
		goto t
	}
	Y = B >> 5
u:
	if A != Y {
		h = W
		t = q
		goto d
	}
	if q&2 != 0 {
		goto v
	}
	Z = f
w:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if B&2 != 0 {
		goto x
	}
	aa = ax
y:
	m.StepsLeft = b - 1
	ay = Fn1011(m, Z, aa, A<<1)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(ay == 0)
	t = q
d:
	if t&4 == 0 {
		u = h
		goto e
	}
	C = f - 4
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = az - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		u = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	u = h
e:
	m.G0 = d + 80
	if u == 0 {
		goto c
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+76)))
	if ac&1 != 0 {
		goto z
	}
A:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+140)))
	if ag&1 != 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aI | aJ
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 0 {
		goto D
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, E, l1)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	s = al & 1
	goto b
i:
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = v + 2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(v+e))))
	if am != 0 {
		v = G
		goto F
	}
	H = 1
	j = (G - 2) >> (uint(H) % 32)
	if j <= 1023 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = 65512
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j + H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if k&1 != 0 {
		goto I
	}
	I = base.I32_extend16_s(k)
	if I < 0 {
		goto J
	}
	J = I >> 5
K:
	l = k
	w = J
	goto j
G:
	k = j<<5 | 8
	goto H
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	g = an & 1
	r = k
	goto a
J:
	J = j
	goto K
k:
	N = ao
	goto l
m:
	O = c + 22
	goto n
o:
	P = l1 + 78
	goto p
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	u = at & 1
	goto e
r:
	z = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = z + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z+f))))
	if au != 0 {
		z = S
		goto L
	}
	T = 1
	o = (S - 2) >> (uint(T) % 32)
	if o <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	p = 65512
N:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o + T
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if p&1 != 0 {
		goto O
	}
	U = base.I32_extend16_s(p)
	if U < 0 {
		goto P
	}
	V = U >> 5
Q:
	q = p
	A = V
	goto s
M:
	p = o<<5 | 8
	goto N
O:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	h = av & 1
	t = p
	goto d
P:
	V = o
	goto Q
t:
	Y = aw
	goto u
v:
	Z = d + 22
	goto w
x:
	aa = l1 + 142
	goto y
z:
	if ac&4 == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ad = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aB - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	af = aC - 4
	if af == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
f:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(aD)
	goto A
B:
	if ag&4 == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	ah = aE - 4
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aF - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	aj = aG - 4
	if aj == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
g:
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+140)) = uint16(aH)
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, D, l1)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn10452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if e != o {
		b = c
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if r != s {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if t != u {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if v != w {
		b = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
	if x != y {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if z != A {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if D != E {
		b = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if F != G {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if H != I {
		b = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+86)))
	if J != K {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if L != N {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if O != P {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b = base.B2i32(Q == R)
a:
	return b
b:
	return 1
c:
	return 0
d:
	return 1
}
func Fn10465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, i, o, p, c, q, j, f, g, r, k, s, t, l, u int32
	var v, h, w, x, y, z, A, B, d, C, D int32
	m.StepsLeft = b - 1
	e = Fn11024(m, l0, l1, 25895896)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	if j == 0 {
		goto b
	}
c:
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto a
	}
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn899(m, c, 25896052, 25895488, l)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+92))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
a:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto h
	}
	g = e
i:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != 0 {
		goto j
	}
	k = 4
k:
	s = *(*int32)(unsafe.Add(a, uint32(r+k)))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	g = f
	goto i
j:
	k = 12
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+264))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, h, 0)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 25895696
	m.StepsLeft = b
	return d
}
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, b, e, v, i, w, n, o, j, x, k, f, y, p, q int32
	var z, r, A, l, g, s, B, t, C, D, h int32
	_ = z
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e&17 != 0 {
		i = d
		goto b
	}
	if e&2 != 0 {
		i = l0 + 6
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < 0 {
		goto d
	}
	n = e >> 5
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	j = base.I32_extend16_s(o)
	if o&17 != 0 {
		k = d
		goto c
	}
	if j&2 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = x
c:
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < f {
		goto g
	}
	p = j >> 5
h:
	q = 0
	m.StepsLeft = c - 1
	z = Fn8901(m, i+l1<<1, n-l1, k, p, q, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < q {
		goto i
	}
	g = l >> 5
j:
	if r != g {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = D
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return h
d:
	n = w
	goto e
f:
	k = l2 + 6
	goto c
g:
	p = y
	goto h
i:
	g = A
	goto j
k:
	if g == 0 {
		h = f
		goto a
	}
	s = g - 1
	if r != s {
		h = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l&2 != 0 {
		goto m
	}
	t = B
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+t))))
	if C != 46 {
		h = f
		goto a
	}
	goto l
m:
	t = l2 + 6
	goto n
}
func Fn10568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var w, ak, x, D, al, y, o, p, am, E, q, an, F, G, H, f int32
	var z, A, I, ao, J, ap, b, aq, c, K, ar, L, as, at, au, i int32
	var j, N, O, d, r, P, Q, R, av, S, aw, ax, B, T, U, V int32
	var ay, W, az, aA, s, g, aB, X, aC, aD, aE, k, l, Y, Z, e int32
	var t, aa, ab, ac, aF, ad, aG, aH, C, ae, af, ag, aI, ah, aJ, aK int32
	var u, h, ai, aj, v int32
	w = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = ak - x
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < w {
		goto l
	}
	o = y >> 5
m:
	if D < o {
		goto n
	}
	p = o
o:
	if p <= 0 {
		v = w
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto p
	}
	E = am
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	G = base.I32_extend16_s(F)
	if G < 0 {
		goto r
	}
	H = G >> 5
s:
	f = w
	z = E
	A = x << 1
t:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	I = 65535
	if uint32(f+x) < uint32(H) {
		goto u
	}
	b = I
v:
	if uint32(f) < uint32(o) {
		goto w
	}
	c = I
x:
	K = 0
	if base.B2i32(l2 == K)|base.B2i32(b == c) == K {
		goto y
	}
	if b != c {
		v = f
		goto g
	}
z:
	ai = 2
	aj = f + 1
	if p != aj {
		f = aj
		z = z + ai
		A = A + ai
		goto t
	}
	v = p
g:
	m.StepsLeft = n
	return v
l:
	o = al
	goto m
n:
	p = D
	goto o
p:
	E = l1 + 6
	goto q
r:
	H = an
	goto s
u:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if F&2 != 0 {
		goto A
	}
	J = ao
B:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(J+A))))
	b = ap
	goto v
A:
	J = q + 6
	goto B
w:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	c = aq
	goto x
y:
	if uint32(b) <= 55295 {
		goto C
	}
	if uint32(b) <= 65535 {
		goto D
	}
	if 1114111 < uint32(b) {
		i = 3596
		goto c
	}
	if 919551 < uint32(b) {
		i = 13540
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[86]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+at<<1)+uint32(_consts[87]))))
	i = b&31 + au<<2
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[87]))))
	if j&8 == 0 {
		goto E
	}
	N = int32(uint32(j)>>3) & 8190
	O = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[88]))))
	if 0 <= O {
		goto h
	}
	if b == 73 {
		goto F
	}
	if b != 304 {
		goto h
	}
	g = 105
a:
	if uint32(c) <= 55295 {
		goto G
	}
	if uint32(c) <= 65535 {
		goto H
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto d
	}
	if 919551 < uint32(c) {
		k = 13540
		goto d
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[86]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aD<<1)+uint32(_consts[87]))))
	k = c&31 + aE<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[87]))))
	if l&8 == 0 {
		goto I
	}
	Y = int32(uint32(l)>>3) & 8190
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+uint32(_consts[88]))))
	if 0 <= Z {
		goto i
	}
	if c == 73 {
		goto J
	}
	if c != 304 {
		goto i
	}
	h = 105
b:
	if g == h {
		goto z
	}
	v = f
	goto g
e:
	g = s
	goto a
C:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[87]))))
	i = b&31 + ar<<2
	goto c
D:
	if uint32(b) < 56320 {
		goto K
	}
	L = 0
L:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[87]))))
	i = b&31 + as<<2
	goto c
K:
	L = 640
	goto L
E:
	if j&2 == 0 {
		s = b
		goto e
	}
	g = b + base.I32_extend16_s(j)>>7
	goto a
h:
	d = O & 65535
	if d&512 != 0 {
		s = b
		goto e
	}
	r = N + 25593970
	if d&16 != 0 {
		goto M
	}
	P = 0
N:
	if P == 0 {
		goto O
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[89]))))
	R = 0
	if d&256 == R {
		goto P
	}
	S = r + Q<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	B = aw<<16 | ax
Q:
	if d&1024 != 0 {
		goto R
	}
	T = B
S:
	g = b + T
	goto a
F:
	g = 305
	goto a
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[89]))))
	if d&256 == 0 {
		goto T
	}
	W = r + V<<2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	s = az<<16 | aA
	goto e
U:
	if d&1 == 0 {
		s = b
		goto e
	}
	U = 0
	goto j
M:
	P = j & 2
	goto N
O:
	if d&2 == 0 {
		goto U
	}
	U = 1
	goto j
P:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(r+Q<<1))))
	B = av
	goto Q
R:
	T = R - B
	goto S
T:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(r+V<<1))))
	g = ay
	goto a
f:
	h = u
	goto b
G:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[87]))))
	k = c&31 + aB<<2
	goto d
H:
	if uint32(c) < 56320 {
		goto V
	}
	X = 0
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+X)+uint32(_consts[87]))))
	k = c&31 + aC<<2
	goto d
V:
	X = 640
	goto W
I:
	if l&2 == 0 {
		u = c
		goto f
	}
	h = c + base.I32_extend16_s(l)>>7
	goto b
i:
	e = Z & 65535
	if e&512 != 0 {
		u = c
		goto f
	}
	t = Y + 25593970
	if e&16 != 0 {
		goto X
	}
	aa = 0
Y:
	if aa == 0 {
		goto Z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[89]))))
	ac = 0
	if e&256 == ac {
		goto aa
	}
	ad = t + ab<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	C = aG<<16 | aH
ab:
	if e&1024 != 0 {
		goto ac
	}
	ae = C
ad:
	h = c + ae
	goto b
J:
	h = 305
	goto b
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[89]))))
	if e&256 == 0 {
		goto ae
	}
	ah = t + ag<<2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	u = aJ<<16 | aK
	goto f
af:
	if e&1 == 0 {
		u = c
		goto f
	}
	af = 0
	goto k
X:
	aa = l & 2
	goto Y
Z:
	if e&2 == 0 {
		goto af
	}
	af = 1
	goto k
aa:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(t+ab<<1))))
	C = aF
	goto ab
ac:
	ae = ac - C
	goto ad
ae:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(t+ag<<1))))
	h = aI
	goto b
}
func Fn10717(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, i, c, j, k, B, g, l, d, n, o, C, p, q, D, r int32
	var E, e, s, t, F, h, u, f, v, w, G, x, y, z, H, I int32
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < A {
		goto a
	}
	i = l0 + 56
	c = -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 12
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	B = *(*int32)(unsafe.Add(b, uint32(k)+28))
	g = c*j + j
	l = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l + 1
	if B <= d {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	o = g + 12
	C = *(*int32)(unsafe.Add(b, uint32(n+g)))
	if C < 0 {
		g = o
		l = d
		goto e
	}
	p = o + n
	q = *(*int32)(unsafe.Add(b, uint32(p-8)))
	if q == 25907828 {
		c = d
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(p-4)))
	r = 0
	m.StepsLeft = a - 1
	Fn10719(m, q, D, r, i, l1)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E <= r {
		c = d
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	e = -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 12
	t = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(b, uint32(t)+28))
	h = e*s + s
	u = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = u + 1
	if F <= f {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(t)))
	w = h + 12
	G = *(*int32)(unsafe.Add(b, uint32(v+h)))
	if G < 0 {
		h = w
		u = f
		goto f
	}
	x = w + v
	y = *(*int32)(unsafe.Add(b, uint32(x-8)))
	if y == 25907828 {
		e = f
		goto d
	}
	z = 0
	H = *(*int32)(unsafe.Add(b, uint32(x-4)))
	m.StepsLeft = a - 1
	Fn10719(m, y, z, H, i, l1)
	b = m.M
	a = m.StepsLeft
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I <= z {
		e = f
		goto d
	}
	goto a
	goto c
}
func Fn10831(m *base.Module, l0 float64) float64 {
	a := m.M
	var n, P, C, o, bi, ab, Q, i, ac, D, ad, w, bj, bk, ae, af int32
	var ag, p, ah, E, ai, x, bl, bm, aj, ak, al, q, am, F, an, y int32
	var bn, bo, ao, ap, aq, r, ar int32
	var b, as, at, bp, bq, br, au, av, aw, G, H, ax, c, R, ay, j float64
	var az, aA, aB, s, aC, aD, S, aE, aF, aG, aH, g, T, d, aI, aJ float64
	var aK, bs, bt, bu, bv, bw, bx, by, aL, U, aM, aN, bz, t, aO, aP float64
	var z, V, aQ, aR, I, bA, aS, h, aT, e, aU, aV, aW, bB, bC, bD float64
	var bE, bF, bG, bH, aX, W, aY, aZ, bI, u, a0, a1, A, X, a2, a3 float64
	var J, bJ, a4, k, f, a5, a6, a7, bK, bL, bM, bN, bO, bP, bQ, a8 float64
	var Y, a9, ba, bR, v, bb, bc, B, Z, bd, be, K, bS, bf, l, aa float64
	var bg, L, N, O, bh int64
	_, _, _, _, _, _, _ = bi, bj, bk, bl, bm, bn, bo
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 2146435072 <= uint32(n) {
		goto m
	}
	if uint32(n) <= 1071001154 {
		goto n
	}
	if uint32(n) <= 1077280767 {
		goto o
	}
	if uint32(n) <= 1082535489 {
		goto p
	}
	if 1082536910 < uint32(n) {
		aa = math.Float64frombits(uint64(0x7ff0000000000000))
		goto g
	}
	f = base.F64_add(base.F64_abs(l0), float64(-1246.9717778273416))
	a5 = float64(0)
	O = base.I64_reinterpret_f64(f)
	F = base.I32_wrap_i64(int64(uint64(O) >> 63))
	an = base.I32_wrap_i64(int64(uint64(O) >> 32))
	y = an & 2147483647
	if 1082535490 <= uint32(y) {
		goto q
	}
	if uint32(y) < 1071001155 {
		goto r
	}
	if 1072734897 < uint32(y) {
		goto h
	}
	if base.F64_eq(f, float64(1)) != 0 {
		bf = float64(2.718281828459045)
		goto s
	}
	ao = F << 3
	bO = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[90])))
	bP = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	aq = base.B2i32(F == 0) - F
	Y = bO
	a9 = bP
t:
	ba = base.F64_sub(f, a9)
	v = base.F64_sub(ba, Y)
	r = aq
	bb = Y
	bc = ba
u:
	B = base.F64_mul(v, v)
	Z = base.F64_sub(v, base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	bd = base.F64_mul(v, Z)
	if r == 0 {
		goto v
	}
	if -1022 < r {
		goto w
	}
	ar = 2121269248
x:
	be = base.F64_reinterpret_i64(base.I64_extend_i32_u(r<<20+ar) << 32)
	K = base.F64_add(base.F64_sub(bc, base.F64_sub(bb, base.F64_div(bd, base.F64_sub(float64(2), Z)))), float64(1))
	if -1021 <= r {
		goto y
	}
	bS = *(*float64)(unsafe.Add(a, _consts[92]))
	bf = base.F64_mul(base.F64_mul(K, be), bS)
s:
	l = bf
b:
	bh = base.I64_reinterpret_f64(l)
	aa = base.F64_mul(base.F64_reinterpret_i64(bh&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(bh&-4503599627370496+3490289711212134400))
g:
	return aa
m:
	return base.F64_mul(l0, l0)
n:
	b = base.F64_abs(l0)
	bg = base.I64_reinterpret_f64(b)
	P = base.I32_wrap_i64(int64(uint64(bg) >> 32))
	C = P & -2147483648
	o = P & 2147483647
	if 1078159482 <= uint32(o) {
		goto z
	}
	if 1071001155 <= uint32(o) {
		goto A
	}
	if 1016070143 < uint32(o) {
		goto B
	}
	br = *(*float64)(unsafe.Add(a, _consts[93]))
	au = base.F64_add(b, br)
	g = base.F64_sub(b, base.F64_sub(au, au))
a:
	T = base.F64_add(g, float64(1))
	if uint32(n) < 1015021568 {
		aa = T
		goto g
	}
	return base.F64_add(base.F64_div(base.F64_mul(g, g), base.F64_add(T, T)), float64(1))
i:
	g = aH
	goto a
j:
	ay = base.F64_mul(c, float64(0.5))
	j = base.F64_mul(c, ay)
	az = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aA = base.F64_sub(float64(3), base.F64_mul(ay, az))
	aB = base.F64_mul(j, base.F64_div(base.F64_sub(az, aA), base.F64_sub(float64(6), base.F64_mul(c, aA))))
	if i == 0 {
		goto C
	}
	s = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aB, R)), R), j)
	switch i + 1 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
	ac = i << 20
	aD = base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1072693248) << 32)
	if uint32(i-57) <= 4294967237 {
		goto F
	}
	if uint32(i) <= 19 {
		goto G
	}
	aF = base.F64_add(s, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-ac)<<32))
	aG = float64(1)
H:
	aH = base.F64_mul(base.F64_add(base.F64_sub(c, aF), aG), aD)
	goto i
e:
	ax = base.F64_sub(H, G)
	c = ax
	R = base.F64_sub(base.F64_sub(H, ax), G)
	i = Q
	goto j
f:
	if C != 0 {
		goto I
	}
	av = float64(0.5)
J:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), av))
	aw = base.F64_convert_i32_s(ab)
	G = base.F64_mul(aw, float64(1.9082149292705877e-10))
	Q = ab
	H = base.F64_add(b, base.F64_mul(aw, float64(-0.6931471803691238)))
	goto e
z:
	if uint32(o) < 1082535490 {
		goto K
	}
	if 2146435072 <= uint32(o) {
		goto L
	}
	if base.F64_gt(b, float64(709.782712893384)) != 0 {
		bi = 25936976
		bp = *(*float64)(unsafe.Add(a, _consts[93]))
		bq = *(*float64)(unsafe.Add(a, _consts[93]))
		g = base.F64_mul(bp, bq)
		goto a
	}
K:
	if base.F64_lt(base.F64_add(b, float64(1e-300)), float64(0)) == 0 {
		goto f
	}
	if C != 0 {
		aH = float64(-1)
		goto i
	}
	goto f
L:
	if C != 0 {
		goto M
	}
	as = b
N:
	if base.I32_wrap_i64(bg)|P&1048575 != 0 {
		goto O
	}
	at = as
P:
	g = at
	goto a
M:
	as = float64(-1)
	goto N
O:
	at = base.F64_add(b, b)
	goto P
A:
	if 1072734897 < uint32(o) {
		goto f
	}
	if C != 0 {
		G = float64(-1.9082149292705877e-10)
		Q = -1
		H = base.F64_add(b, float64(0.6931471803691238))
		goto e
	}
	G = float64(1.9082149292705877e-10)
	Q = 1
	H = base.F64_add(b, float64(-0.6931471803691238))
	goto e
B:
	c = b
	R = float64(0)
	i = 0
	goto j
I:
	av = float64(-0.5)
	goto J
C:
	g = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aB), j))
	goto a
E:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto Q
	}
	aC = base.F64_sub(c, s)
	g = base.F64_add(base.F64_add(aC, aC), float64(1))
	goto a
D:
	g = base.F64_add(base.F64_mul(base.F64_sub(c, s), float64(0.5)), float64(-0.5))
	goto a
Q:
	g = base.F64_mul(base.F64_sub(s, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
F:
	S = base.F64_add(base.F64_sub(c, s), float64(1))
	if i == 1024 {
		goto R
	}
	aE = base.F64_mul(S, aD)
S:
	g = base.F64_add(aE, float64(-1))
	goto a
R:
	aE = base.F64_mul(base.F64_add(S, S), float64(8.98846567431158e+307))
	goto S
G:
	aF = s
	aG = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(i)%32))) << 32)
	goto H
o:
	d = base.F64_abs(l0)
	aI = float64(0)
	L = base.I64_reinterpret_f64(d)
	D = base.I32_wrap_i64(int64(uint64(L) >> 63))
	ad = base.I32_wrap_i64(int64(uint64(L) >> 32))
	w = ad & 2147483647
	if 1082535490 <= uint32(w) {
		goto T
	}
	if uint32(w) < 1071001155 {
		goto U
	}
	if 1072734897 < uint32(w) {
		goto k
	}
	if base.F64_eq(d, float64(1)) != 0 {
		aS = float64(2.718281828459045)
		goto V
	}
	ae = D << 3
	bw = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[90])))
	bx = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	ag = base.B2i32(D == 0) - D
	U = bw
	aM = bx
W:
	aN = base.F64_sub(d, aM)
	t = base.F64_sub(aN, U)
	p = ag
	aO = U
	aP = aN
X:
	z = base.F64_mul(t, t)
	V = base.F64_sub(t, base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	aQ = base.F64_mul(t, V)
	if p == 0 {
		goto Y
	}
	if -1022 < p {
		goto Z
	}
	ah = 2121269248
aa:
	aR = base.F64_reinterpret_i64(base.I64_extend_i32_u(p<<20+ah) << 32)
	I = base.F64_add(base.F64_sub(aP, base.F64_sub(aO, base.F64_div(aQ, base.F64_sub(float64(2), V)))), float64(1))
	if -1021 <= p {
		goto ab
	}
	bA = *(*float64)(unsafe.Add(a, _consts[92]))
	aS = base.F64_mul(base.F64_mul(I, aR), bA)
V:
	h = aS
c:
	aT = float64(0.5)
	return base.F64_add(base.F64_mul(h, aT), base.F64_div(aT, h))
ac:
	h = base.F64_add(d, float64(1))
	goto c
U:
	if uint32(w) <= 1043333119 {
		goto ad
	}
ae:
	t = d
	p = 0
	aO = aI
	aP = aI
	goto X
k:
	by = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[94])))
	af = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), by))
	aL = base.F64_convert_i32_s(af)
	ag = af
	U = base.F64_mul(aL, float64(1.9082149292705877e-10))
	aM = base.F64_mul(aL, float64(0.6931471803691238))
	goto W
T:
	if 2146435072 <= uint32(w) {
		goto af
	}
	if base.F64_gt(d, float64(709.782712893384)) != 0 {
		goto ag
	}
	if base.F64_lt(d, float64(-745.1332191019411)) == 0 {
		goto k
	}
	bk = 25936968
	bu = *(*float64)(unsafe.Add(a, _consts[92]))
	bv = *(*float64)(unsafe.Add(a, _consts[92]))
	h = base.F64_mul(bu, bv)
	goto c
af:
	if 0 <= L {
		goto ah
	}
	aJ = float64(0)
ai:
	if base.I32_wrap_i64(L)|ad&1048575 != 0 {
		goto aj
	}
	aK = aJ
ak:
	h = aK
	goto c
ah:
	aJ = d
	goto ai
aj:
	aK = base.F64_add(d, d)
	goto ak
ag:
	bj = 25936960
	bs = *(*float64)(unsafe.Add(a, _consts[95]))
	bt = *(*float64)(unsafe.Add(a, _consts[95]))
	h = base.F64_mul(bs, bt)
	goto c
ad:
	bz = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_gt(base.F64_add(d, bz), float64(1)) != 0 {
		goto ac
	}
	goto ae
Y:
	h = base.F64_add(base.F64_sub(t, base.F64_div(aQ, base.F64_add(V, float64(-2)))), float64(1))
	goto c
Z:
	ah = 1072693248
	goto aa
ab:
	if p != 1024 {
		h = base.F64_mul(I, aR)
		goto c
	}
	h = base.F64_mul(base.F64_add(I, I), float64(8.98846567431158e+307))
	goto c
p:
	e = base.F64_abs(l0)
	aU = float64(0)
	N = base.I64_reinterpret_f64(e)
	E = base.I32_wrap_i64(int64(uint64(N) >> 63))
	ai = base.I32_wrap_i64(int64(uint64(N) >> 32))
	x = ai & 2147483647
	if 1082535490 <= uint32(x) {
		goto al
	}
	if uint32(x) < 1071001155 {
		goto am
	}
	if 1072734897 < uint32(x) {
		goto l
	}
	if base.F64_eq(e, float64(1)) != 0 {
		a4 = float64(2.718281828459045)
		goto an
	}
	aj = E << 3
	bF = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	bG = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	al = base.B2i32(E == 0) - E
	W = bF
	aY = bG
ao:
	aZ = base.F64_sub(e, aY)
	u = base.F64_sub(aZ, W)
	q = al
	a0 = W
	a1 = aZ
ap:
	A = base.F64_mul(u, u)
	X = base.F64_sub(u, base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	a2 = base.F64_mul(u, X)
	if q == 0 {
		goto aq
	}
	if -1022 < q {
		goto ar
	}
	am = 2121269248
as:
	a3 = base.F64_reinterpret_i64(base.I64_extend_i32_u(q<<20+am) << 32)
	J = base.F64_add(base.F64_sub(a1, base.F64_sub(a0, base.F64_div(a2, base.F64_sub(float64(2), X)))), float64(1))
	if -1021 <= q {
		goto at
	}
	bJ = *(*float64)(unsafe.Add(a, _consts[92]))
	a4 = base.F64_mul(base.F64_mul(J, a3), bJ)
an:
	k = a4
d:
	return base.F64_mul(k, float64(0.5))
au:
	k = base.F64_add(e, float64(1))
	goto d
am:
	if uint32(x) <= 1043333119 {
		goto av
	}
aw:
	u = e
	q = 0
	a0 = aU
	a1 = aU
	goto ap
l:
	bH = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[94])))
	ak = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), bH))
	aX = base.F64_convert_i32_s(ak)
	al = ak
	W = base.F64_mul(aX, float64(1.9082149292705877e-10))
	aY = base.F64_mul(aX, float64(0.6931471803691238))
	goto ao
al:
	if 2146435072 <= uint32(x) {
		goto ax
	}
	if base.F64_gt(e, float64(709.782712893384)) != 0 {
		goto ay
	}
	if base.F64_lt(e, float64(-745.1332191019411)) == 0 {
		goto l
	}
	bm = 25936968
	bD = *(*float64)(unsafe.Add(a, _consts[92]))
	bE = *(*float64)(unsafe.Add(a, _consts[92]))
	k = base.F64_mul(bD, bE)
	goto d
ax:
	if 0 <= N {
		goto az
	}
	aV = float64(0)
aA:
	if base.I32_wrap_i64(N)|ai&1048575 != 0 {
		goto aB
	}
	aW = aV
aC:
	k = aW
	goto d
az:
	aV = e
	goto aA
aB:
	aW = base.F64_add(e, e)
	goto aC
ay:
	bl = 25936960
	bB = *(*float64)(unsafe.Add(a, _consts[95]))
	bC = *(*float64)(unsafe.Add(a, _consts[95]))
	k = base.F64_mul(bB, bC)
	goto d
av:
	bI = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_gt(base.F64_add(e, bI), float64(1)) != 0 {
		goto au
	}
	goto aw
aq:
	k = base.F64_add(base.F64_sub(u, base.F64_div(a2, base.F64_add(X, float64(-2)))), float64(1))
	goto d
ar:
	am = 1072693248
	goto as
at:
	if q != 1024 {
		k = base.F64_mul(J, a3)
		goto d
	}
	k = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto d
aD:
	l = base.F64_add(f, float64(1))
	goto b
r:
	if uint32(y) <= 1043333119 {
		goto aE
	}
aF:
	v = f
	r = 0
	bb = a5
	bc = a5
	goto u
h:
	bQ = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[94])))
	ap = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), bQ))
	a8 = base.F64_convert_i32_s(ap)
	aq = ap
	Y = base.F64_mul(a8, float64(1.9082149292705877e-10))
	a9 = base.F64_mul(a8, float64(0.6931471803691238))
	goto t
q:
	if 2146435072 <= uint32(y) {
		goto aG
	}
	if base.F64_gt(f, float64(709.782712893384)) != 0 {
		goto aH
	}
	if base.F64_lt(f, float64(-745.1332191019411)) == 0 {
		goto h
	}
	bo = 25936968
	bM = *(*float64)(unsafe.Add(a, _consts[92]))
	bN = *(*float64)(unsafe.Add(a, _consts[92]))
	l = base.F64_mul(bM, bN)
	goto b
aG:
	if 0 <= O {
		goto aI
	}
	a6 = float64(0)
aJ:
	if base.I32_wrap_i64(O)|an&1048575 != 0 {
		goto aK
	}
	a7 = a6
aL:
	l = a7
	goto b
aI:
	a6 = f
	goto aJ
aK:
	a7 = base.F64_add(f, f)
	goto aL
aH:
	bn = 25936960
	bK = *(*float64)(unsafe.Add(a, _consts[95]))
	bL = *(*float64)(unsafe.Add(a, _consts[95]))
	l = base.F64_mul(bK, bL)
	goto b
aE:
	bR = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_gt(base.F64_add(f, bR), float64(1)) != 0 {
		goto aD
	}
	goto aF
v:
	l = base.F64_add(base.F64_sub(v, base.F64_div(bd, base.F64_add(Z, float64(-2)))), float64(1))
	goto b
w:
	ar = 1072693248
	goto x
y:
	if r != 1024 {
		l = base.F64_mul(K, be)
		goto b
	}
	l = base.F64_mul(base.F64_add(K, K), float64(8.98846567431158e+307))
	goto b
}
func Fn10961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, i, as, at, au, av, j, h, k, y, aw, d, ax, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, ay, N, l, O, az int32
	var P, Q, R, n, o, S, T, U, aA, p, V, W, X, Y, Z, aa int32
	var ab, aB, q, aC, ac, r, ad, aD, ae, s, af, t, ag, ah, aE, aF int32
	var aG, ai, aH, c, aI, aj, ak, aJ, aK, al, u, am, aL, an, aM, aN int32
	var aO, aP, f, ao, ap, v int32
	var w, aQ, aR, aq, ar, x int64
	g = m.G0
	e = g + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2 + 16
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(base.B2i32(w == -506806140923))
	if w&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(w)
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == l6 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if aF&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aG = Fn5044(m, l0, l4, l3, g+-56)
	a = m.M
	b = m.StepsLeft
	v = aG
e:
	m.G0 = e - -64
	m.StepsLeft = b
	return v
d:
	ai = g + -56
	aH = m.G0
	c = aH - 32
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aI - 16
	ar = *(*int64)(unsafe.Add(a, uint32(aj)))
	if ar&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	u = Fn6416(m, l0, 1, aj, 25355324)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	v = 0
	goto e
i:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(i+l5))))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -32 | 4
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j & 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j >> 12
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = int32(uint32(j)>>8) & 15
	if aQ == 0 {
		goto l
	}
	aq = -523986010112
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av
	v = 1
	goto e
l:
	h = g + -8
	k = g + -44
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = base.I32_rem_s(d, int32(100))
	if ax != 0 {
		goto n
	}
	z = 15
o:
	A = z & d
	if A != 0 {
		goto p
	}
	B = 25534708
q:
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(aw<<2+B-C)))
	E = d - 1601
	F = 400
	G = base.I32_div_s(E, F)
	H = d * 365
	I = G + H
	J = d - 1969
	K = base.I32_div_s(J, C)
	L = d - 1901
	ay = base.I32_div_s(L, int32(-100))
	N = K + ay
	l = 31
	O = (E - G*F) >> (uint(l) % 32)
	az = base.I32_rem_s(L, int32(100))
	P = int32(uint32(az) >> (uint(l) % 32))
	Q = (J - K<<2) >> (uint(l) % 32)
	R = 7
	n = base.I32_rem_s(y+(I+(D+N))+O+P+Q-719047, R)
	if n < 0 {
		goto r
	}
	o = n
s:
	if o != 0 {
		goto t
	}
	S = 7
u:
	T = y + D - S
	U = T + 10
	aA = base.I32_div_s(U, int32(7))
	if uint32(T+16) <= 12 {
		goto v
	}
	if 6 < uint32(U-371) {
		goto c
	}
	af = 7
	t = base.I32_rem_s(I+N+O+P+Q-719046, af)
	if t < 0 {
		goto w
	}
	ag = t
x:
	switch ag - 3 {
	case 0:
		goto y
	case 1:
		goto c
	default:
	}
z:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = d + ah
f:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+60)))
	aq = aR | -541165879296
	goto m
n:
	z = 3
	goto o
p:
	B = 25534656
	goto q
r:
	o = n + R
	goto s
t:
	S = o
	goto u
v:
	p = d - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	V = 52
	W = d - 1970
	X = base.I32_div_s(W, int32(4))
	Y = d - 1602
	Z = 400
	aa = base.I32_div_s(Y, Z)
	ab = d - 1902
	aB = base.I32_div_s(ab, int32(-100))
	q = 31
	aC = base.I32_rem_s(ab, int32(100))
	ac = 7
	r = base.I32_rem_s(X+(H+aa+aB)+(Y-aa*Z)>>(uint(q)%32)+int32(uint32(aC)>>(uint(q)%32))+(W-X<<2)>>(uint(q)%32)-719411, ac)
	if r < 0 {
		goto A
	}
	ad = r
B:
	switch ad - 3 {
	case 0:
		goto C
	case 1:
		goto g
	default:
		s = V
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	goto f
g:
	s = 53
	goto h
C:
	aD = base.I32_rem_s(p, int32(100))
	if aD != 0 {
		goto D
	}
	ae = 15
E:
	if ae&p != 0 {
		s = V
		goto h
	}
	goto g
A:
	ad = r + ac
	goto B
D:
	ae = 3
	goto E
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	goto f
y:
	if A == 0 {
		goto c
	}
	goto z
w:
	ag = t + af
	goto x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	am = Fn5683(m, l0, ak, c+28)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto G
	}
H:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	if ao == ap {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	ak = base.I32_wrap_i64(ar)
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	al = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(al == 25515568)|base.B2i32(al == 25515592) != 0 {
		goto F
	}
	goto k
G:
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	x = *(*int64)(unsafe.Add(a, uint32(aL-8)))
	if 18446743528248705024 <= uint64(x) {
		goto I
	}
	an = 0
J:
	switch an {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto K
	case 6:
		goto L
	case 8:
		goto M
	case 10:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto H
M:
	f = 8477382
	goto a
N:
	f = 8534366
	goto a
O:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aP
	goto a
P:
	f = 8411591
	goto a
R:
	f = 8479425
	goto a
Q:
	f = 8493787
	goto a
K:
	f = 8480040
	goto a
L:
	f = 8529440
	goto a
I:
	an = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto J
}
func Fn10963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, i, as, at, au, av, j, h, k, y, aw, d, ax, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, ay, N, l, O, az int32
	var P, Q, R, n, o, S, T, U, aA, p, V, W, X, Y, Z, aa int32
	var ab, aB, q, aC, ac, r, ad, aD, ae, s, af, t, ag, ah, aE, aF int32
	var aG, ai, aH, c, aI, aj, ak, aJ, aK, al, u, am, aL, an, aM, aN int32
	var aO, aP, f, ao, ap, v int32
	var w, aQ, aR, aq, ar, x int64
	g = m.G0
	e = g + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2 + 16
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(base.B2i32(w == -506806140923))
	if w&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(w)
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == l6 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if aF&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aG = Fn5044(m, l0, l4, l3, g+-56)
	a = m.M
	b = m.StepsLeft
	v = aG
e:
	m.G0 = e - -64
	m.StepsLeft = b
	return v
d:
	ai = g + -56
	aH = m.G0
	c = aH - 32
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aI - 16
	ar = *(*int64)(unsafe.Add(a, uint32(aj)))
	if ar&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	u = Fn6416(m, l0, 1, aj, 25355324)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	v = 0
	goto e
i:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(i+l5))))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -32 | 4
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j & 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j >> 12
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = int32(uint32(j)>>8) & 15
	if aQ == 0 {
		goto l
	}
	aq = -523986010112
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av
	v = 1
	goto e
l:
	h = g + -8
	k = g + -44
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = base.I32_rem_s(d, int32(100))
	if ax != 0 {
		goto n
	}
	z = 15
o:
	A = z & d
	if A != 0 {
		goto p
	}
	B = 25534708
q:
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(aw<<2+B-C)))
	E = d - 1601
	F = 400
	G = base.I32_div_s(E, F)
	H = d * 365
	I = G + H
	J = d - 1969
	K = base.I32_div_s(J, C)
	L = d - 1901
	ay = base.I32_div_s(L, int32(-100))
	N = K + ay
	l = 31
	O = (E - G*F) >> (uint(l) % 32)
	az = base.I32_rem_s(L, int32(100))
	P = int32(uint32(az) >> (uint(l) % 32))
	Q = (J - K<<2) >> (uint(l) % 32)
	R = 7
	n = base.I32_rem_s(y+(I+(D+N))+O+P+Q-719047, R)
	if n < 0 {
		goto r
	}
	o = n
s:
	if o != 0 {
		goto t
	}
	S = 7
u:
	T = y + D - S
	U = T + 10
	aA = base.I32_div_s(U, int32(7))
	if uint32(T+16) <= 12 {
		goto v
	}
	if 6 < uint32(U-371) {
		goto c
	}
	af = 7
	t = base.I32_rem_s(I+N+O+P+Q-719046, af)
	if t < 0 {
		goto w
	}
	ag = t
x:
	switch ag - 3 {
	case 0:
		goto y
	case 1:
		goto c
	default:
	}
z:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = d + ah
f:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	aq = aR | -541165879296
	goto m
n:
	z = 3
	goto o
p:
	B = 25534656
	goto q
r:
	o = n + R
	goto s
t:
	S = o
	goto u
v:
	p = d - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	V = 52
	W = d - 1970
	X = base.I32_div_s(W, int32(4))
	Y = d - 1602
	Z = 400
	aa = base.I32_div_s(Y, Z)
	ab = d - 1902
	aB = base.I32_div_s(ab, int32(-100))
	q = 31
	aC = base.I32_rem_s(ab, int32(100))
	ac = 7
	r = base.I32_rem_s(X+(H+aa+aB)+(Y-aa*Z)>>(uint(q)%32)+int32(uint32(aC)>>(uint(q)%32))+(W-X<<2)>>(uint(q)%32)-719411, ac)
	if r < 0 {
		goto A
	}
	ad = r
B:
	switch ad - 3 {
	case 0:
		goto C
	case 1:
		goto g
	default:
		s = V
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	goto f
g:
	s = 53
	goto h
C:
	aD = base.I32_rem_s(p, int32(100))
	if aD != 0 {
		goto D
	}
	ae = 15
E:
	if ae&p != 0 {
		s = V
		goto h
	}
	goto g
A:
	ad = r + ac
	goto B
D:
	ae = 3
	goto E
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	goto f
y:
	if A == 0 {
		goto c
	}
	goto z
w:
	ag = t + af
	goto x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	am = Fn5683(m, l0, ak, c+28)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto G
	}
H:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	if ao == ap {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	ak = base.I32_wrap_i64(ar)
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	al = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(al == 25515568)|base.B2i32(al == 25515592) != 0 {
		goto F
	}
	goto k
G:
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	x = *(*int64)(unsafe.Add(a, uint32(aL-8)))
	if 18446743528248705024 <= uint64(x) {
		goto I
	}
	an = 0
J:
	switch an {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto K
	case 6:
		goto L
	case 8:
		goto M
	case 10:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto H
M:
	f = 8477382
	goto a
N:
	f = 8534366
	goto a
O:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aP
	goto a
P:
	f = 8411591
	goto a
R:
	f = 8479425
	goto a
Q:
	f = 8493787
	goto a
K:
	f = 8480040
	goto a
L:
	f = 8529440
	goto a
I:
	an = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto J
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, l3, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1265(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn11059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, l3, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1269(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, l3, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1273(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn11061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, g, l, A, n, B, C, D, E, F, o, G int32
	var d, H, p, q, I, J, r, h, s, K, t, L, N, O, P, e int32
	var u, v, i int32
	var j, w, k int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == l)&base.B2i32(g != 25358416) == l {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 498, l3, c+8)
	a = m.M
	b = m.StepsLeft
	i = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	o = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	n = Fn1277(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	i = n
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn11068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, h, i, n, o, u, p, e, f, g, q, c, d, r, j, v int32
	var s, t, k int32
	if l1 != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == l0+12 {
		c = e
		d = l2
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		c = e
		d = 1
		goto a
	}
	if 536870911 < uint32(f) {
		goto d
	}
	g = 1
	q = f << 2
	c = e
	d = f<<(uint(g)%32) | base.B2i32(uint32(g) < uint32(g<<(uint(0-base.I32_clz(q-g))%32)-q))
a:
	r = d << 1
	if l0+12 == c {
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn1064(m, c, r)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	k = 1
b:
	m.StepsLeft = a
	return k
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = l + l1
	if base.B2i32(uint32(h) < uint32(l))|base.B2i32(536870911 < uint32(h)) != 0 {
		k = 0
		goto b
	}
	i = 0
	n = 1
	o = (i - base.I32_clz(h<<(uint(n)%32)-n)) & 31
	if o == i {
		k = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = 1
	c = u
	d = int32(uint32(p<<(uint(o)%32)) >> (uint(p) % 32))
	goto a
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	j = Fn1061(m, r)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = v << 1
	if s != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, j, c, s)
	goto i
f:
	m.StepsLeft = a
	return 0
}
func Fn11123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, o, u, e, f, h, p, q, c, d, r, i, v int32
	var s, t, j int32
	if l1 != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == l0+12 {
		c = e
		d = l2
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto d
	}
	if 268435455 < uint32(f) {
		goto e
	}
	h = 1
	p = 3
	q = f << (uint(p) % 32)
	c = e
	d = f<<(uint(h)%32) | base.B2i32(uint32(p) < uint32(h<<(uint(0-base.I32_clz(q-h))%32)-q))
a:
	r = d << 2
	if l0+12 == c {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn1064(m, c, r)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
h:
	j = 1
b:
	m.StepsLeft = a
	return j
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = k + l1
	if base.B2i32(uint32(g) < uint32(k))|base.B2i32(268435455 < uint32(g)) != 0 {
		j = 0
		goto b
	}
	l = 0
	n = 2
	o = (l - base.I32_clz(g<<(uint(n)%32)-1)) & 31
	if uint32(o) < uint32(n) {
		j = l
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = u
	d = int32(uint32(int32(1)<<(uint(o)%32)) >> 2)
	goto a
d:
	c = e
	d = 1
	goto a
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	i = Fn1061(m, r)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = v << 2
	if s != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	goto h
i:
	m.StepsLeft = a
	return 0
j:
	base.MemoryCopy(m, i, c, s)
	goto k
g:
	m.StepsLeft = a
	return 0
}
func Fn11125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, s, d, ah, t, ai, u, v, w, f, aj, x, j, k, y, ak int32
	var z, A, al, B, e, am, C, an, D, E, F, g, ao, G, l, n int32
	var H, ap, I, J, h, aq, K, o, i, L, ar, N, O, as, P, at int32
	var Q, c, p, R, au, av, S, T, U, V, W, X, Y, Z, aa, ab int32
	var q, ac, aw, ax, r, ad, ae, af int32
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2664)))
	if ag != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = l2
		s = *(*int32)(unsafe.Add(a, uint32(l0)+2568))
		if s != l0+2580 {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = l0 + 1608
		*(*int32)(unsafe.Add(a, uint32(d))) = 25396200
		ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
		t = *(*int32)(unsafe.Add(a, uint32(ah)+80))
		ai = *(*int32)(unsafe.Add(a, uint32(t)+840))
		*(*int32)(unsafe.Add(a, uint32(t)+840)) = ai - 1
		u = *(*int32)(unsafe.Add(a, uint32(d)+780))
		*(*int32)(unsafe.Add(a, uint32(d)+780)) = 0
		if u != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(d)+776))
		*(*int32)(unsafe.Add(a, uint32(d)+776)) = 0
		if v != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, v)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		w = *(*int32)(unsafe.Add(a, uint32(d)+92))
		if w != l0+1712 {
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(d)+56))
		if f != 0 {
			aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
			x = int32(1) << (uint(32-aj) % 32)
			j = f
			k = x<<2 + f + 8
			y = x
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ak = *(*int32)(unsafe.Add(a, uint32(j)))
				if uint32(ak) < 2 {
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(k)))
					if z == 5 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, z)
						a = m.M
						b = m.StepsLeft
					}
				}
				A = y - 1
				if A != 0 {
					j = j + 4
					k = k + 20
					y = A
					continue
				}
				break
				break
			}
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+552)) = l1
		B = *(*int32)(unsafe.Add(a, uint32(l0)+1500))
		if B != l0+1512 {
			m.StepsLeft = b - 1
			Fn1062(m, B)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		e = l0 + 552
		*(*int32)(unsafe.Add(a, uint32(e))) = 25396200
		am = *(*int32)(unsafe.Add(a, uint32(e)+4))
		C = *(*int32)(unsafe.Add(a, uint32(am)+80))
		an = *(*int32)(unsafe.Add(a, uint32(C)+840))
		*(*int32)(unsafe.Add(a, uint32(C)+840)) = an - 1
		D = *(*int32)(unsafe.Add(a, uint32(e)+780))
		*(*int32)(unsafe.Add(a, uint32(e)+780)) = 0
		if D != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, D)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(e)+776))
		*(*int32)(unsafe.Add(a, uint32(e)+776)) = 0
		if E != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, E)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		F = *(*int32)(unsafe.Add(a, uint32(e)+92))
		if F != l0+656 {
			m.StepsLeft = b - 1
			Fn1062(m, F)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(e)+56))
		if g != 0 {
			ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
			G = int32(1) << (uint(32-ao) % 32)
			l = g
			n = G<<2 + g + 8
			H = G
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ap = *(*int32)(unsafe.Add(a, uint32(l)))
				if uint32(ap) < 2 {
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(n)))
					if I == 5 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, I)
						a = m.M
						b = m.StepsLeft
					}
				}
				J = H - 1
				if J != 0 {
					l = l + 4
					n = n + 20
					H = J
					continue
				}
				break
				break
			}
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if h != 0 {
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+424)))
		K = int32(1) << (uint(32-aq) % 32)
		o = h
		i = K<<2 + h + 20
		L = K
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ar = *(*int32)(unsafe.Add(a, uint32(o)))
			if uint32(ar) < 2 {
			} else {
				N = *(*int32)(unsafe.Add(a, uint32(i-12)))
				if i == N {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, N)
					a = m.M
					b = m.StepsLeft
				}
			}
			O = L - 1
			if O != 0 {
				o = o + 4
				i = i + 84
				L = O
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+384)))
	if as == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+368))
		if P == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, P)
			a = m.M
			b = m.StepsLeft
		}
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	if at == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if Q == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, Q)
			a = m.M
			b = m.StepsLeft
		}
	}
	c = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if p == 0 {
	} else {
		R = 1
		au = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(R)))
		if au != R {
		} else {
			m.StepsLeft = b - 1
			av = Fn2132(m, p)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, av)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b - 1
	Fn3245(m, l0+296)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if S != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, S)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if T != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, T)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if U != 16 {
		m.StepsLeft = b - 1
		Fn1062(m, U)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if V != 16 {
		m.StepsLeft = b - 1
		Fn1062(m, V)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if W != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, W)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if X != l0+204 {
		m.StepsLeft = b - 1
		Fn1062(m, X)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if Y != l0+172 {
		m.StepsLeft = b - 1
		Fn1062(m, Y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if Z != l0+128 {
		m.StepsLeft = b - 1
		Fn1062(m, Z)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aa != 36 {
		m.StepsLeft = b - 1
		Fn1062(m, aa)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ab != l0+84 {
		m.StepsLeft = b - 1
		Fn1062(m, ab)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if q == 0 {
	} else {
		ac = 1
		aw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(ac)))
		if aw != ac {
		} else {
			m.StepsLeft = b - 1
			ax = Fn1119(m, q)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, ax)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = l0 + 16
	m.StepsLeft = b - 1
	Fn2610(m, r)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if ad != 0 {
		m.StepsLeft = b - 1
		Fn2133(m, ad)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if ae != 0 {
		m.StepsLeft = b - 1
		Fn2133(m, ae)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if af != 0 {
		m.StepsLeft = b - 1
		Fn2133(m, af)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn11143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, V, u, v, c, k, h, w, x, W, f, i, j, y, l int32
	var X, e, z, A, n, Y, B, Z, o, C, aa, D, p, ab, E, F int32
	var G, H, q, ac, I, ad, J, K, L, d, ae, N, af, O, ag, P int32
	var Q, R, g, ah, ai, aj, r, S, T, U, ak, al, am int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	v = t + (l1 ^ -1) + int32(uint32(V-u)>>1)
	if v != 0 {
		goto e
	}
f:
	g = l0 - l3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	ai = ah | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(g)+752))
	r = 1
	S = (aj + r) & 3
	*(*int32)(unsafe.Add(a, uint32(g)+752)) = S
	T = g + S<<5
	U = 21
	*(*uint8)(unsafe.Add(a, uint32(T)+624)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(T)+628)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(ak+int32(uint32(al-am)>>(uint(r)%32)))<<32
	m.StepsLeft = b
	return r
e:
	c = l0 + 8
	k = u + (l1-t)<<1
	h = s
	w = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if x != 95 {
		goto h
	}
	Q = h
i:
	R = w - 1
	if R != 0 {
		k = k + 2
		h = Q
		w = R
		goto g
	}
	goto f
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == h {
		goto j
	}
	N = h
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(af+N<<(uint(O)%32)))) = uint16(x)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = ag + O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = P
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == l0+24 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto m
	}
	if 536870911 < uint32(i) {
		goto n
	}
	j = 1
	y = i << 2
	e = i<<(uint(j)%32) | base.B2i32(uint32(j) < uint32(j<<(uint(0-base.I32_clz(y-j))%32)-y))
b:
	if l0+24 == f {
		goto o
	}
	F = 1
	G = e << (uint(F) % 32)
	m.StepsLeft = b - 1
	H = Fn1064(m, f, G)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		K = H
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&1 == 0 {
		goto p
	}
	I = q & -2
	ad = *(*int32)(unsafe.Add(a, uint32(I)+112))
	m.StepsLeft = b - 1
	J = Fn5610(m, ad, 2, G, f, I)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		K = J
		goto c
	}
	d = 0
a:
	if d == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = ae
	goto k
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&1 != 0 {
		goto r
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(X)
	d = 0
	goto a
l:
	e = 64
	goto b
m:
	e = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn6732(m, l&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d:
	d = L
	goto a
o:
	z = e << 1
	m.StepsLeft = b - 1
	A = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto s
	}
	D = f
	p = A
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = ab << 1
	if E != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	d = 1
	goto a
s:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&1 == 0 {
		goto w
	}
	B = n & -2
	Z = *(*int32)(unsafe.Add(a, uint32(B)+112))
	o = 0
	m.StepsLeft = b - 1
	C = Fn5610(m, Z, o, z, o, B)
	a = m.M
	b = m.StepsLeft
	if C == o {
		L = 0
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = aa
	p = C
	goto t
w:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(Y)
	d = 0
	goto a
u:
	base.MemoryCopy(m, p, D, E)
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	L = F
	goto d
p:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(ac)
	d = 0
	goto a
q:
	m.StepsLeft = b
	return 0
}
func Fn11146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, l, f, d, n, h, i, o, p, q, j, k, r, s int32
	var t, u int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+12 {
		f = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto a
	}
	if 134217727 < uint32(e) {
		goto d
	}
	g = 1
	l = e << 4
	f = e<<(uint(g)%32) | base.B2i32(7 < uint32(g<<(uint(0-base.I32_clz(l-g))%32)-l))
a:
	m.StepsLeft = a - 1
	d = Fn1061(m, f<<3)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	h = d
	i = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(h))) = t
	o = 8
	p = i + o
	if uint32(p) < uint32(c+n<<3) {
		h = h + o
		i = p
		goto i
	}
	goto c
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	j = c
	k = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int64)(unsafe.Add(b, uint32(j)))
	*(*int64)(unsafe.Add(b, uint32(k))) = u
	r = 8
	s = j + r
	if uint32(s) < uint32(c+q<<3) {
		j = s
		k = k + r
		goto j
	}
	goto b
	goto b
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, g, j, s, ak, C, d, D, e, al, t, k, u, l, h int32
	var E, F, G, H, I, n, J, am, v, K, L, N, an, ao, O, P int32
	var ap, Q, w, o, R, S, i, T, U, V, W, c, X, Y, Z, x int32
	var p, aq, q, ar, as, r, y, z, A, at, au, B, f, av, aw, ax int32
	var aa, ay, ab, az, aA, ac, ad, ae, af, ag, ah, aB, aC, aD int32
	var aE int64
	ai = l2
	aj = m.G0
	g = aj - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = j + 8
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ak-C) < uint32(s) {
		goto f
	}
	O = j
	P = C
g:
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(ai)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = ap + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l1 != 0 {
		goto h
	}
	w = l0 + 72
i:
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	if o&1 != 0 {
		goto j
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q << (uint(af) % 32)
	if uint32(o) < 4294967294 {
		goto k
	}
	ag = 0
l:
	ah = ag
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aB+aC+4))) = ah
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aD + 8
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 32
	D = 1024
	if uint32(s) < uint32(D) {
		e = D
		goto b
	}
	if uint32(s) <= 1048576 {
		e = int32(1) << (uint(0-base.I32_clz(j+7)) % 32)
		goto b
	}
	e = (j + 1048583) & -1048576
b:
	al = m.G0
	t = al - 32
	m.G0 = t
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = k - u
	if uint32(l) < uint32(e) {
		goto n
	}
	if uint32(l) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + u
a:
	m.G0 = t + 32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = an
	P = ao
	goto g
o:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = e - l
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(h) <= uint32(E-k) {
		goto p
	}
	if e < 0 {
		goto o
	}
	F = E - u
	G = F << 1
	if uint32(e) < uint32(G) {
		goto q
	}
	H = e
r:
	if 1073741823 <= uint32(F) {
		goto s
	}
	I = H
t:
	m.StepsLeft = b - 1
	n = Fn3894(m, t+12, I, l, l0+48)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J + h
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = am + (v - K)
	N = K - v
	if N != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	goto a
p:
	if h != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + h
	goto a
y:
	base.MemoryFill(m, k, int32(0), h)
	goto z
q:
	H = G
	goto r
s:
	I = 2147483647
	goto t
u:
	base.MemoryFill(m, J, int32(0), h)
	goto v
w:
	base.MemoryCopy(m, L, v, N)
	goto x
h:
	w = l1
	goto i
j:
	R = int32(uint32(o) >> 1)
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	S = g + 8
	i = l0 + 56
	T = g + 4
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	c = U
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		goto B
	}
	if W <= X {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != 0 {
		c = Z
		goto c
	}
	x = c
	p = c + 4
d:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(ar) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(at) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	au = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = au
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, az, ab)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA + ac
	ad = f
	ae = ac
J:
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(S))) = ad
	ah = R
	goto m
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = l0 + 60
	x = V
	p = V
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		c = Y
		goto c
	}
	x = c
	p = c
	goto d
C:
	ad = c
	ae = 0
	goto J
D:
	m.StepsLeft = b - 1
	as = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = as
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = ay
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, f, p, q, r, g, s, t, h, u, v, d, w, x int32
	var y, i, z, j, A, k, B, C, e, D, E, F, G, l, H, I int32
	var J int32
	n = l1
	o = l4
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	g = f
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(o)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	d = h
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == d {
		goto d
	}
	i = d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(j)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = A + j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	e = k
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == e {
		goto g
	}
	l = e
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(n)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
i:
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = v
	goto c
a:
	m.StepsLeft = b - 1
	q = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = r
	goto b
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = y
	goto e
l:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	goto i
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto h
}
func Fn11187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, n, f, A, B, g, o, C, p, h, D, E, F, G, H int32
	var q, I, d, J, r, s, K, L, t, i, u, N, v, O, P, Q int32
	var R, e, w, x, j int32
	var k, y, l int64
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	n = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	o = 0
	if base.B2i32(base.B2i32(g == 25454080)|base.B2i32(g == 25454032) == o)&base.B2i32(g != 25454056) == o {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 2963, l3, c+8)
	a = m.M
	b = m.StepsLeft
	j = H
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
c:
	q = c + 8
	I = m.G0
	d = I - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J - 16
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	if l1 != 0 {
		goto h
	}
	p = 8637704
i:
	m.StepsLeft = b - 1
	h = Fn5279(m, l0, c+28, p, l4)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	j = base.B2i32(h != 0)
	goto d
h:
	p = n
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, d+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	s = base.I32_wrap_i64(y)
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto l
	}
	goto g
m:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	l = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(l) {
		goto o
	}
	v = 0
p:
	switch v {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	v = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto p
}
func Fn11193(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, l, f, s, t, n, g, h, o, u, v, w, x, y, z, p int32
	var A, B, d, q, C, D, E, F, G, i, r, H, I, J, j, K int32
	var L, N, e, k, O int32
	_, _ = B, K
	if l1 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0+l5))) = base.I64_extend_i32_u(l1) | -489626271744
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l3) <= uint32(f) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n = t + f
	if uint32(n) < uint32(l4) {
		goto b
	}
	g = n
f:
	if uint32(l4) <= uint32(f) {
		goto g
	}
	h = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	if uint32(g) <= uint32(l3) {
		goto i
	}
	o = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o - h
	m.StepsLeft = c
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0+l5))) = -532575944704
	m.StepsLeft = c
	return
k:
	N = m.G0
	e = N - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	k = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = c - 1
	Fn973(m, O, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if v != 0 {
		goto a
	}
	if l != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(x) < uint32(y) {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if z == 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	q = *(*int32)(unsafe.Add(a, uint32(d)+144))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+968))
	if D == 3 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E != 99 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = G - 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(r) <= uint32(i) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = I - -1048576
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	j = *(*int32)(unsafe.Add(a, uint32(J)+68))
	K = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j)+1260)), base.Ui32(int32(1))))
	L = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+1276)), uint32(L))
	m.StepsLeft = c - 1
	Fn7353(m, j)
	a = m.M
	c = m.StepsLeft
c:
	goto a
e:
	if l3 != f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = s + l3
	goto f
g:
	h = l4
	goto h
i:
	o = l3
	goto j
l:
	m.StepsLeft = c - 1
	w = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto k
	}
	goto m
n:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(p)
	A = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+2284)), base.Ui32(p)))
	goto o
p:
	m.StepsLeft = c - 1
	Fn10874(m, i, r)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, i, r, s, d, t, u, v, e, f, j, w, k int32
	var l, n, x, y, z, A, B, C, D, h, o, E, F, G, H int32
	_, _, _, _ = v, z, D, H
	g = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == g {
		goto a
	}
	i = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, c+4, l1, i, 8461967)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5+d, l4)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	if e != 1 {
		goto b
	}
	o = g
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2+d+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E & -4
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	f = l3 + d
	j = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f-4)))
	k = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w & k
	l = c + 12
	n = 8511596
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, l, n)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A & k
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, l, n)
	a = m.M
	b = m.StepsLeft
	h = j + 2
	if e&-2 != h {
		f = f + 8
		j = h
		goto d
	}
	if e&1 == 0 {
		goto a
	}
	o = h
	goto c
}
