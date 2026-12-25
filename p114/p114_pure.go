//go:build !arm64 && !amd64

package p114

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p113"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, k, i, W, X, Y, p, aD, u, aE, aF, D, E, aG, aH, Z int32
	var q, aI, aJ, aa, r, aK, f, aL, aM, aN, aO, aP, aQ, s, ab, ac int32
	var aR, aS, g, aT, j, n, v, ad, aU, w, aV, ae, aW, x, y, aX int32
	var aY, aZ, a0, a1, z, a2, a3, c, a4, e, a5, F, l, a6, a7, G int32
	var af, ag, a8, a9, ah, ai, aj, H, I, ba, bb, A, bc, bd, J, be int32
	var ak, bf, o, bg, bh, bi, bj, al, K, am, L, bk, bl, an, bm, N int32
	var O, P, bn, ao, bo, bp, bq, ap, h, d, br, bs, bt, bu, bv, aq int32
	var ar, bw, as, at, bx, B, by, au, bz, av, bA, bB, Q, aw, ax, ay int32
	var bC, bD int32
	var R, t, C, az, bE, bF, bG, bH, bI, S, T, aA, U, bJ, aB, aC int64
	_, _, _, _, _, _ = aI, aK, bk, bl, by, bH
	V = 0
	R = 0
	k = m.G0
	i = k + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l0
	W = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = W
	X = l0
	Y = W
	t = R
	C = R
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(X) {
		goto c
	}
	p = k + -16
	aD = m.G0
	u = aD - 16
	m.G0 = u
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(aF) <= uint32(aE) {
		E = 0
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn33(m, p, u+8)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		E = D
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bE = int64(uint64(az) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(bE)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = base.I32_wrap_i64(az) & 7
	E = D
d:
	m.G0 = u + 16
	if E == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+56))
	switch aG - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	f = k + -16
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch aL {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 5:
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = aQ
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	ab = s
o:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ac) < uint32(ab) {
		goto p
	}
q:
	S = t
	T = C
e:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+48))
	X = aS
	Y = aR
	t = S
	C = T
	goto h
r:
	g = k + -28
	aT = m.G0
	j = aT - 32
	m.G0 = j
	n = base.I32_wrap_i64(C)
	if n != 0 {
		goto s
	}
t:
	ad = 8393586
	m.StepsLeft = b - 1
	aU = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, ad, aU)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = j + 32
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	h = k + -40
	d = k + -52
	br = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ap <= br {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, d, bt, bu)
	a = m.M
	b = m.StepsLeft
w:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if aq < 0 {
		goto x
	}
	ar = aq
y:
	if ar != 0 {
		goto z
	}
A:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if bA < 0 {
		goto B
	}
C:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aw == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aB = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(Q)<<32
E:
	aC = aB
F:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay != 0 {
		goto G
	}
H:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bC < 0 {
		goto I
	}
J:
	m.G0 = i - -64
	m.StepsLeft = b
	return aC
c:
	goto r
j:
	aJ = m.G0
	aa = 16
	r = aJ - aa
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	m.StepsLeft = b - 1
	aK = Fn33(m, k+-16, r+8)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + aa
	S = bG
	T = C
	goto e
i:
	aH = m.G0
	Z = 16
	q = aH - Z
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	m.StepsLeft = b - 1
	aI = Fn33(m, k+-16, q+8)
	a = m.M
	b = m.StepsLeft
	bF = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + Z
	S = t
	T = bF
	goto e
n:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aP + 4
	goto b
m:
	m.StepsLeft = b - 1
	bI = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aO + base.I32_wrap_i64(bI)
	goto b
l:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aN + 8
	goto b
k:
	m.StepsLeft = b - 1
	bH = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aM
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	goto q
K:
	if t == 0 {
		w = V
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))+16))
	if aA&-4294967296 != -498216206336 {
		w = V
		goto f
	}
	w = base.I32_wrap_i64(aA)
f:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v + 12
	aV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j + 20
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aV
	if w == 0 {
		goto L
	}
	x = j + 12
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	z = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+792))
	*(*int32)(unsafe.Add(a, uint32(z)+792)) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = a3
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = m.G0
	e = a4 - 16
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	F = a5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	l = Fn5120(m, F)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto N
	}
O:
	if l != 0 {
		goto P
	}
	af = 124
Q:
	ag = 0
	m.StepsLeft = b - 1
	Fn1069(m, c, af, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	o = ag
a:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = e + 16
	if o == 0 {
		goto R
	}
	an = 8393788
	m.StepsLeft = b - 1
	bm = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, an, bm)
	a = m.M
	b = m.StepsLeft
S:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+88))
	P = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = P
	if P != 0 {
		goto T
	}
	ao = 0
U:
	*(*int32)(unsafe.Add(a, uint32(N)+84)) = ao
	if O != 0 {
		goto V
	}
g:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	goto u
s:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != 0 {
		goto K
	}
	goto t
L:
	ae = 8393663
	m.StepsLeft = b - 1
	aW = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, ae, aW)
	a = m.M
	b = m.StepsLeft
	goto g
N:
	if F != l {
		F = l
		goto M
	}
	goto O
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	U = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if U&7 == 4 {
		goto X
	}
	if base.B2i32(U&128 == 0) == 0 {
		goto Y
	}
	if base.B2i32(U&64 == 0) == 0 {
		goto Z
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	A = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+792))
	*(*int32)(unsafe.Add(a, uint32(A)+792)) = bc + H
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	bd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bd
	m.StepsLeft = b - 1
	Fn5281(m, c, e+12)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = I
	if I != 0 {
		goto aa
	}
	ak = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ak
	if J == 0 {
		o = H
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = bf - 1
	o = H
	goto a
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(G == 25454080)|base.B2i32(G == 25454032)|base.B2i32(G == 25454056) != 0 {
		goto W
	}
	af = 624
	goto Q
X:
	ah = 0
	m.StepsLeft = b - 1
	Fn1069(m, c, 417, ah)
	a = m.M
	b = m.StepsLeft
	o = ah
	goto a
Y:
	ai = 0
	m.StepsLeft = b - 1
	Fn1069(m, c, 603, ai)
	a = m.M
	b = m.StepsLeft
	o = ai
	goto a
Z:
	aj = 0
	m.StepsLeft = b - 1
	Fn1069(m, c, 604, aj)
	a = m.M
	b = m.StepsLeft
	o = aj
	goto a
aa:
	be = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ak = be
	goto ab
R:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = m.G0
	al = 16
	K = bj - al
	m.G0 = K
	m.StepsLeft = b - 1
	am = Fn40(m, g, 8627935)
	a = m.M
	b = m.StepsLeft
	L = K + 4
	m.StepsLeft = b - 1
	Fn84(m, L, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, L, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bk = Fn610(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bl = Fn612(m, am, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + al
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ao = bn
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = bo - 1
	goto g
v:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	bJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	goto w
x:
	ar = bv
	goto y
z:
	m.StepsLeft = b - 1
	Fn34(m, h, 1, 2)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if as < 0 {
		goto ac
	}
	at = as
ad:
	m.StepsLeft = b - 1
	Fn35(m, h, base.I64_extend_i32_u(at))
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	by = base.B2i32(B < 0)
	if B < 0 {
		goto ae
	}
	au = d
af:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B < 0 {
		goto ag
	}
	av = B
ah:
	m.StepsLeft = b - 1
	Fn46(m, h, au, av)
	a = m.M
	b = m.StepsLeft
	goto A
ac:
	at = bw
	goto ad
ae:
	au = bx
	goto af
ag:
	av = bz
	goto ah
B:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	if Q == 0 {
		aB = 0
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	aC = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto H
I:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, b, c int32
	d = 0
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if e < d {
		b = e
		c = d
	} else {
		*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(e)
		f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		if f < 0 {
			b = f
			c = 1
		} else {
			*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(f)
			g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			if g < 0 {
				b = g
				c = 2
			} else {
				*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(g)
				h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				if h < 0 {
					b = h
					c = 3
				} else {
					*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(h)
					i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					if i < 0 {
						b = i
						c = 4
					} else {
						*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(i)
						j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						if j < 0 {
							b = j
							c = 5
						} else {
							*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(j)
							k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							if k < 0 {
								b = k
								c = 6
							} else {
								*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(k)
								l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								if l < 0 {
									b = l
									c = 7
								} else {
									*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(l)
									n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
									if n < 0 {
										b = n
										c = 8
									} else {
										*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(n)
										o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
										if o < 0 {
											b = o
											c = 9
										} else {
											*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(o)
											p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
											if p < 0 {
												b = p
												c = 10
											} else {
												*(*uint16)(unsafe.Add(a, uint32(l2)+20)) = uint16(p)
												q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
												if q < 0 {
													b = q
													c = 11
												} else {
													*(*uint16)(unsafe.Add(a, uint32(l2)+22)) = uint16(q)
													r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+12)))
													if r < 0 {
														b = r
														c = 12
													} else {
														*(*uint16)(unsafe.Add(a, uint32(l2)+24)) = uint16(r)
														s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+13)))
														if s < 0 {
															b = s
															c = 13
														} else {
															*(*uint16)(unsafe.Add(a, uint32(l2)+26)) = uint16(s)
															t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+14)))
															if t < 0 {
																b = t
																c = 14
															} else {
																*(*uint16)(unsafe.Add(a, uint32(l2)+28)) = uint16(t)
																u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+15)))
																if u < 0 {
																	b = u
																	c = 15
																} else {
																	*(*uint16)(unsafe.Add(a, uint32(l2)+30)) = uint16(u)
																	b = 0
																	c = d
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
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	return
}
func Fn379(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, f, g, c, h, z, A, B, i, j, C int32
	var D, E, F, G, H, k, l, d, n, I, J, K, o, L, N, O int32
	var P, p, q, e, r, Q, R, S, s, T int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	switch w - 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if F != 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto n
	}
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if T != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = g + 8
	h = f
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if z == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
g:
	i = h - 1
	if i != 0 {
		c = c + 16
		h = i
		goto t
	}
	j = g
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = y
	goto f
l:
	d = k + 8
	n = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
h:
	o = n - 1
	if o != 0 {
		d = d + 16
		n = o
		goto u
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	e = p
	r = q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if R == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
i:
	s = r - 1
	if s != 0 {
		e = e + 16
		r = s
		goto v
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn441(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, aa, r, c, ab, s, z, ac, ad, A, B, ae, t, C, u int32
	var D, af, l, ag, ah, h, E, F, G, H, I, ai, i, aj, v, J int32
	var K, ak, L, al, j, w, d, e, k, n, o, N, x, f, O, P int32
	var Q, R, S, T, U, p, V, q, am, an, y, W, X, Y, ao int32
	_, _ = aa, aj
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	aa = base.B2i32(10 < uint32(g))
	if 10 < uint32(g) {
		goto h
	}
	r = g
i:
	if r == 0 {
		goto a
	}
	c = l0 + 116
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(g) {
		goto j
	}
	s = c
k:
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if z&1073741312 != 55296 {
		goto a
	}
	if r != 1 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(ad)
	if 10 < uint32(g) {
		goto m
	}
	A = 196
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, ac, z)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if B == ae {
		goto a
	}
	t = l0 + 120
	C = l0 + 196
	u = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	af = *(*int32)(unsafe.Add(a, uint32(D)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag+int32(uint32(l)>>5)&6))))
	h = *(*int32)(unsafe.Add(a, uint32(af+(l&63+ah)<<2)))
	if h&1073741568 == 55552 {
		goto p
	}
	E = h & 1073741312
	if E == 55296 {
		goto q
	}
	F = 0
r:
	G = F | l
	if E != 55296 {
		goto s
	}
	H = G
t:
	m.StepsLeft = b - 1
	Fn419(m, l0, H, h)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I != ai {
		u = I
		goto o
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn444(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	r = Z
	goto i
j:
	s = ab
	goto k
m:
	A = 120
	goto n
s:
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto u
	}
	v = C
v:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 10 < uint32(i) {
		goto w
	}
	K = 10
x:
	if J != K {
		goto y
	}
	al = m.G0
	j = al - 16
	m.G0 = j
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(d) {
		goto z
	}
	e = d
A:
	if e == -1 {
		goto f
	}
	if e != 0 {
		goto B
	}
	k = 0
C:
	if k == -1 {
		goto f
	}
	n = k + 1
	if uint32(n) < uint32(e) {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 10
	if uint32(d) <= uint32(N) {
		goto E
	}
	x = d
F:
	if 10 <= uint32(k) {
		goto G
	}
	if 11 <= uint32(d) {
		goto H
	}
d:
	m.G0 = j + 16
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	y = t
	W = am
	X = an
I:
	Y = X + W<<3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Y))) = G
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
	goto a
p:
	H = l | -16777216
	goto t
q:
	F = h << 24
	goto r
u:
	v = t
	goto v
w:
	K = i
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(i) {
		goto J
	}
	L = c
K:
	y = v
	W = J
	X = L
	goto I
J:
	L = ak
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto d
g:
	V = d << 3
	if V == 0 {
		q = p
		goto b
	}
	base.MemoryCopy(m, p, c, V)
	q = p
	goto b
H:
	T = w << 3
	if T != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	U = x << 3
	if base.B2i32(536870911 < uint32(d))|base.B2i32(2147483645 <= uint32(U)) == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, j+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = w
	goto A
B:
	k = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto C
E:
	x = N
	goto F
G:
	if d == n {
		goto d
	}
	if 536870910 < uint32(k) {
		goto e
	}
	f = n << 3
	if 2147483644 < uint32(f) {
		goto e
	}
	if uint32(d) < 11 {
		goto O
	}
	if 536870911 < uint32(d) {
		goto e
	}
	if uint32(x<<3) < 2147483645 {
		goto P
	}
e:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	S = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		p = S
		goto g
	}
	goto c
P:
	if f == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	R = Fn1064(m, o, f)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto c
	}
	q = R
	goto b
O:
	if f == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto c
	}
	p = O
	goto g
R:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn10868(m, 4, P)
	a = m.M
	b = m.StepsLeft
	if Q == P {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	q = Q
	goto b
L:
	base.MemoryCopy(m, c, o, T)
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn548(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, B, b, j, o, C, p, q, D, E, F, e, r, g, k, s int32
	var h, i, G, H, l, t, u, v, I, n int32
	var w, f, x, y, z, A int64
	d = l1
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if 128 <= uint32(d) {
		j = d&63 | -128
		o = int32(uint32(d) >> 6)
		if uint32(d) < 2048 {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
			C = o | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
			e = 2
		} else {
			p = int32(uint32(d) >> 12)
			q = o&63 | -128
			if uint32(d) <= 65535 {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(q)
				D = p | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(D)
				e = 3
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(q)
				E = p&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(E)
				F = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(F)
				e = 4
			}
		}
	} else {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	}
	r = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = 4294967295
	f = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(w) <= uint64(f) {
		x = w
	} else {
		x = f
	}
	s = k - base.I32_wrap_i64(x)
	if uint32(s) <= uint32(k) {
		h = s
	} else {
		h = 0
	}
	if uint32(h) < uint32(e) {
		i = h
	} else {
		i = e
	}
	if i != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		y = base.I64_extend_i32_u(k)
		if uint64(f) < uint64(y) {
			z = f
		} else {
			z = y
		}
		base.MemoryCopy(m, G+base.I32_wrap_i64(z), b+12, i)
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f + base.I64_extend_i32_u(i)
	if uint32(e) <= uint32(h) {
		n = r
	} else {
		A = *(*int64)(unsafe.Add(a, _consts[0]))
		if A&255 == 4 {
			n = r
		} else {
			H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if H == 3 {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				t = *(*int32)(unsafe.Add(a, uint32(l)))
				u = *(*int32)(unsafe.Add(a, uint32(l+4)))
				v = *(*int32)(unsafe.Add(a, uint32(u)))
				if v != 0 {
					m.StepsLeft = c - 1
					m.T0[v].(func(*base.Module, int32))(m, t)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				I = *(*int32)(unsafe.Add(a, uint32(u)+4))
				if I != 0 {
					m.StepsLeft = c - 1
					Fn1062(m, t)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				m.StepsLeft = c - 1
				Fn1062(m, l)
				a = m.M
				c = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = A
			n = 1
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return n
}
func Fn551(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var c, j, a, f, g, k, h, i, l, n, o, e, p int32
	c = l1
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	if 128 <= uint32(c) {
		f = c&63 | -128
		g = int32(uint32(c) >> 6)
		if uint32(c) < 2048 {
			*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(f)
			k = g | 192
			*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(k)
			e = 2
		} else {
			h = int32(uint32(c) >> 12)
			i = g&63 | -128
			if uint32(c) <= 65535 {
				*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(i)
				l = h | 224
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(l)
				e = 3
			} else {
				*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(i)
				n = h&63 | -128
				*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(n)
				o = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(o)
				e = 4
			}
		}
	} else {
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		e = 1
	}
	m.StepsLeft = d - 1
	p = Fn550(m, l0, a+12, e)
	b = m.M
	d = m.StepsLeft
	m.G0 = a + 16
	m.StepsLeft = d
	return p
}
func Fn572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, H, g, h, I, i, r, J, K, j, k, s, L, l int32
	var t, u, N, d, v, w, x, y, z, A, n, O, P, B, C, Q int32
	var e, f, D, E, F, R, o, S, p int32
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 == 0 {
		if q&67108864 == 0 {
			d = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
			if 1000 <= uint32(d) {
				v = 10000
				w = base.I32_div_u_s(d, v)
				x = d - w*v
				y = 65535
				z = 100
				A = base.I32_div_u_s(x&y, z)
				n = 1
				O = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(n)%32))+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(O)
				P = int32(*(*uint16)(unsafe.Add(a, uint32((x-A*z)&y<<(uint(n)%32))+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(P)
				e = w
				f = n
			} else {
				if uint32(d) < 10 {
					e = d
					f = 5
				} else {
					B = 100
					C = base.I32_div_u_s(d, B)
					Q = int32(*(*uint16)(unsafe.Add(a, uint32((d-C*B)&65535<<1)+uint32(_consts[1]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(Q)
					e = C
					f = 3
				}
			}
			if e != 0 {
				D = 0
			} else {
				D = d
			}
			if D == 0 {
				E = 1
				F = f - E
				R = int32(*(*uint8)(unsafe.Add(a, uint32(e<<(uint(E)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(a, uint32(F+(c+7)))) = uint8(R)
				o = F
			} else {
				o = f
			}
			m.StepsLeft = b - 1
			S = Fn255(m, l1, 1, 0, c+7+o, 5-o)
			a = m.M
			b = m.StepsLeft
			p = S
		} else {
			H = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
			g = 5
			h = H
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				I = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[3]))))
				*(*uint8)(unsafe.Add(a, uint32(g+c+10))) = uint8(I)
				i = g - 1
				r = int32(uint32(h)>>4) & 4095
				if r != 0 {
					g = i
					h = r
					continue
				}
				break
				break
			}
			m.StepsLeft = b - 1
			J = Fn255(m, l1, 25338920, 2, i+c+11, 5-i)
			a = m.M
			b = m.StepsLeft
			p = J
		}
	} else {
		K = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
		j = 5
		k = K
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			s = 1
			L = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[4]))))
			*(*uint8)(unsafe.Add(a, uint32(j+c+s))) = uint8(L)
			l = j - s
			t = int32(uint32(k)>>4) & 4095
			if t != 0 {
				j = l
				k = t
				continue
			}
			break
			break
		}
		u = 2
		m.StepsLeft = b - 1
		N = Fn255(m, l1, 25338920, u, l+c+u, 5-l)
		a = m.M
		b = m.StepsLeft
		p = N
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return p
}
func Fn673(m *base.Module, l0 int32, l1 int32) int32 {
	var k uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, at, V, au, av, d, t, aw, ax, u, ay, az, aA, aB, aC int32
	var v, aD, aE, aF, W, w, x, aG, aH, aI, o, j, p, h, aJ, aK int32
	var y, z, aL, X, aM, Y, A, aN, Z, aO, B, aa, ab, ac, ad, C int32
	var D, l, e, E, aP, aQ, F, aR, aS, aT, aU, aV, G, aW, aX, aY int32
	var ae, H, I, aZ, a0, a1, q, af, ag, n, ah, ai, aj, ak, a2, a3 int32
	var al, a4, f, J, a5, a6, K, a7, a8, a9, ba, bb, L, bc, bd, be int32
	var am, N, O, bf, bg, bh, r, bi, s, P, i, Q, bj, bk, R, S int32
	var bl, an, bm, ao, T, bn, ap, bo, U, aq, ar, bp, g int32
	var bq int64
	_, _, _, _, _, _, _, _ = aC, aI, aM, aV, a1, bb, bh, bm
	as = m.G0
	c = as - 32
	m.G0 = c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if at == 1 {
		goto k
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if av == 1 {
		goto l
	}
	ac = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad <= ac {
		goto m
	}
	C = ad
n:
	D = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if 0 <= E {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F != aR {
		goto r
	}
	m.StepsLeft = b - 1
	aT = Fn986(m, e)
	a = m.M
	b = m.StepsLeft
	q = aT
d:
	if q == -1 {
		g = l
		goto a
	}
	af = c + 24
	*(*uint8)(unsafe.Add(a, uint32(af+D))) = uint8(q)
	ag = D + 1
	if C != ag {
		D = ag
		goto o
	}
	n = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bq = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = c + 24
	ak = n + aj
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	m.StepsLeft = b - 1
	al = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ai, ah, aj, ak, c+16, c+23, af, c+12)
	a = m.M
	b = m.StepsLeft
	if al != 1 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(a4))) = bq
	if n == 8 {
		g = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if 0 <= J {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != a7 {
		goto w
	}
	m.StepsLeft = b - 1
	a9 = Fn986(m, f)
	a = m.M
	b = m.StepsLeft
	r = a9
e:
	if r == -1 {
		g = l
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(r)
	n = n + 1
	goto s
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == 0 {
		g = V
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	g = V
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if 0 <= t {
		goto x
	}
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != ay {
		goto z
	}
	m.StepsLeft = b - 1
	aA = Fn986(m, d)
	a = m.M
	b = m.StepsLeft
	o = aA
f:
	if o == -1 {
		g = -1
		goto a
	}
	j = o & 255
	if l1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	g = j
	goto a
g:
	aB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if aB != 0 {
		goto B
	}
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != aD {
		goto D
	}
	m.StepsLeft = b - 1
	aF = Fn986(m, d)
	a = m.M
	b = m.StepsLeft
	W = aF
E:
	w = d + 68
F:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = 0
	aH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(x), base.Ui32(aG)))
	if x != aH {
		goto F
	}
	if x&1073741824 != 0 {
		goto G
	}
H:
	o = W
	goto f
x:
	if t == 0 {
		goto g
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+52)+20))
	if ax != t&1073741823 {
		goto g
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	o = az
	goto f
B:
	m.StepsLeft = b - 1
	aC = Fn1027(m, d)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = aE
	goto E
G:
	aI = base.AtomicNotify(m, w, int32(0), int32(1))
	goto H
A:
	p = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == p {
		B = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aJ < 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aK = Fn1027(m, h)
	a = m.M
	b = m.StepsLeft
	y = aK
J:
	z = 0
	aL = base.B2i32(y == z)
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X == z {
		goto K
	}
	A = X
L:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if uint32(aN-8) < uint32(A) {
		goto M
	}
N:
	if y == z {
		B = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn1028(m, h)
	a = m.M
	b = m.StepsLeft
	aa = -1
O:
	if aa == -1 {
		goto P
	}
	ab = j
Q:
	g = ab
	goto a
b:
	aa = B
	goto O
I:
	y = 0
	goto J
M:
	Z = A - 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(j)
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aO & -17
	if aL == 0 {
		goto R
	}
S:
	B = j & 255
	goto b
K:
	m.StepsLeft = b - 1
	aM = Fn980(m, h)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y == 0 {
		goto N
	}
	A = Y
	goto L
R:
	m.StepsLeft = b - 1
	Fn1028(m, h)
	a = m.M
	b = m.StepsLeft
	goto S
P:
	ab = p
	goto Q
m:
	C = ac
	goto n
h:
	aU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if aU != 0 {
		goto T
	}
U:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != aW {
		goto V
	}
	m.StepsLeft = b - 1
	aY = Fn986(m, e)
	a = m.M
	b = m.StepsLeft
	ae = aY
W:
	H = e + 68
X:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = 0
	a0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(I), base.Ui32(aZ)))
	if I != a0 {
		goto X
	}
	if I&1073741824 != 0 {
		goto Y
	}
Z:
	q = ae
	goto d
p:
	if E == 0 {
		goto h
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+52)+20))
	if aQ != E&1073741823 {
		goto h
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	q = aS
	goto d
T:
	m.StepsLeft = b - 1
	aV = Fn1027(m, e)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ae = aX
	goto W
Y:
	a1 = base.AtomicNotify(m, H, int32(0), int32(1))
	goto Z
i:
	if l1 == 0 {
		goto aa
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	g = ar
	goto a
ab:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bi)
	goto i
t:
	switch al - 2 {
	case 0:
		g = l
		goto a
	case 1:
		goto ab
	default:
		goto i
	}
j:
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if ba != 0 {
		goto ac
	}
ad:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L != bc {
		goto ae
	}
	m.StepsLeft = b - 1
	be = Fn986(m, f)
	a = m.M
	b = m.StepsLeft
	am = be
af:
	N = f + 68
ag:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bf = 0
	bg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O), base.Ui32(bf)))
	if O != bg {
		goto ag
	}
	if O&1073741824 != 0 {
		goto ah
	}
ai:
	r = am
	goto e
u:
	if J == 0 {
		goto j
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+52)+20))
	if a6 != J&1073741823 {
		goto j
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	r = a8
	goto e
ac:
	m.StepsLeft = b - 1
	bb = Fn1027(m, f)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	am = bd
	goto af
ah:
	bh = base.AtomicNotify(m, N, int32(0), int32(1))
	goto ai
aj:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	g = bp
	goto a
aa:
	s = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s <= 0 {
		goto aj
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+23+s))))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = -1
	if P == Q {
		U = Q
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bj < 0 {
		goto al
	}
	m.StepsLeft = b - 1
	bk = Fn1027(m, i)
	a = m.M
	b = m.StepsLeft
	R = bk
am:
	S = 0
	bl = base.B2i32(R == S)
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an == S {
		goto an
	}
	T = an
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if uint32(bn-8) < uint32(T) {
		goto ap
	}
aq:
	if R == S {
		U = Q
		goto c
	}
	m.StepsLeft = b - 1
	Fn1028(m, i)
	a = m.M
	b = m.StepsLeft
	aq = -1
ar:
	if aq != -1 {
		s = s - 1
		goto ak
	}
	g = l
	goto a
c:
	aq = U
	goto ar
al:
	R = 0
	goto am
ap:
	ap = T - 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(P)
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bo & -17
	if bl == 0 {
		goto as
	}
at:
	U = P & 255
	goto c
an:
	m.StepsLeft = b - 1
	bm = Fn980(m, i)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ao == 0 {
		goto aq
	}
	T = ao
	goto ao
as:
	m.StepsLeft = b - 1
	Fn1028(m, i)
	a = m.M
	b = m.StepsLeft
	goto at
}
func Fn988(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, aF, w, aG, aH, aI, aJ, P, Q, aK, aL, aM, aN, R, aO int32
	var aP, f, S, d, x, y, z, aQ, aR, aS, T, A, U, V, W, B int32
	var aT, X, Y, Z, aU, aa, aV, k, e, o, ab, ac, aW, aX, ad, i int32
	var C, ae, l, p, D, E, aY, aZ, a0, af, a1, ag, ah, q, ai, F int32
	var aj, r, ak, al, a2, am, an, g, G, a3, a4, ao, a5, a6, j, H int32
	var ap, n, s, I, J, a7, a8, a9, aq, ba, ar, as, t, at, K, au int32
	var u, av, aw, bb, ax, ay, h, az, bc, aA, bd, be, L, N, bf, aB int32
	var bg, aC, O, bh, aD, bi, bj, v int32
	_ = bg
	aE = m.G0
	c = aE - 32
	m.G0 = c
	aF = m.G1
	w = aF + 52
	aG = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aH <= 0 {
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = aP
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == S {
		goto s
	}
	d = c + 28
	x = S - f
	if f == 0 {
		goto t
	}
	if x == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = base.I32_extend8_s(y)
	if 0 <= z {
		goto u
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+52)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto v
	}
	T = y - 194
	if 50 < uint32(T) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[5])))
	U = 6
	if base.B2i32(A<<(uint(x*U-U)%32) < 0)&base.B2i32(uint32(x) <= 3) != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	W = int32(uint32(V) >> 3)
	if 7 < uint32(W-16|(W+A>>26)) {
		goto a
	}
	B = V - 128 | A<<6
	if 0 <= B {
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	X = aT - 128
	if 63 < uint32(X) {
		goto a
	}
	Y = B << 6
	Z = X | Y
	if 0 <= Y {
		goto x
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aa = aU - 128
	if 63 < uint32(aa) {
		goto a
	}
	if d == 0 {
		k = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa | Z<<6
	e = 4
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != -1 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if o == aW {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aX)
z:
	i = c + 28
	C = c + 15
	ae = c + 16
	if ae != 0 {
		goto A
	}
	l = 25950260
B:
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto C
	}
	if p != 0 {
		goto D
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = base.I32_extend8_s(D)
	if 0 <= E {
		goto E
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+52)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto F
	}
	af = D - 194
	if 50 < uint32(af) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[5])))
	an = a1
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	g = -2
d:
	switch g + 2 {
	case 0:
		goto k
	case 1:
		v = g
		goto h
	default:
	}
l:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = bj
h:
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = aG
	m.G0 = c + 32
	m.StepsLeft = b
	return v
q:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aI < 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aJ = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	P = aJ
I:
	Q = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aK == Q {
		goto J
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aO == 0 {
		goto L
	}
M:
	if base.B2i32(P == Q) == 0 {
		goto N
	}
O:
	goto r
H:
	P = 0
	goto I
J:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+52)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto P
	}
	R = 25352632
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = R
	goto K
P:
	R = 25352656
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	goto M
N:
	m.StepsLeft = b - 1
	Fn1028(m, l0)
	a = m.M
	b = m.StepsLeft
	goto O
m:
	v = -1
	goto h
j:
	m.StepsLeft = b - 1
	ad = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ad)
	if ad < 0 {
		goto m
	}
	goto z
s:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	goto j
t:
	e = 0
	goto b
c:
	e = k
	goto b
a:
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(aV+40))) = 25
	k = -1
	goto c
u:
	if d != 0 {
		goto R
	}
S:
	e = base.B2i32(z != 0)
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	goto S
v:
	if d == 0 {
		k = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z & 57343
	e = 1
	goto b
w:
	if d == 0 {
		k = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	e = 2
	goto b
x:
	if d == 0 {
		k = 3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	e = 3
	goto b
y:
	ab = 1
	if uint32(e) <= uint32(ab) {
		goto T
	}
	ac = e
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + ac
	goto l
T:
	ac = ab
	goto U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G != a3 {
		goto V
	}
	m.StepsLeft = b - 1
	ao = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ao)
	if 0 <= ao {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 | 32
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6+40))) = 25
	goto m
A:
	l = ae
	goto B
o:
	g = am
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a2+40))) = 25
	am = -1
	goto o
C:
	if p != 0 {
		goto f
	}
	g = 0
	goto d
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = int32(uint32(ag) >> 3)
	if 7 < uint32(ah-16|(p>>26+ah)) {
		goto f
	}
	q = 0
	ai = p
	F = c + 16
	aj = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = aj&255 - 128 | ai<<6
	if 0 <= r {
		goto X
	}
	if q == 0 {
		an = r
		goto G
	}
	ak = 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if al < -64 {
		q = q - ak
		ai = r
		F = F + ak
		aj = al
		goto W
	}
	goto f
E:
	if i != 0 {
		goto Y
	}
Z:
	g = base.B2i32(E != 0)
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	goto Z
F:
	if i == 0 {
		am = 1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E & 57343
	g = 1
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if i != 0 {
		goto aa
	}
ab:
	g = 1 - q
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	goto ab
ac:
	az = -1
	if h != az {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc | 32
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aA == -1 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bd < 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	be = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	L = be
ae:
	N = 0
	bf = base.B2i32(L == N)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aB == N {
		goto af
	}
	O = aB
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bh-8) < uint32(O) {
		goto ah
	}
ai:
	if L == N {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1028(m, l0)
	a = m.M
	b = m.StepsLeft
aj:
	v = az
	goto h
n:
	j = c + 28
	H = c + 15
	ap = c + 16
	if ap != 0 {
		goto ak
	}
	n = 25950260
al:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto am
	}
	if s != 0 {
		goto an
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = base.I32_extend8_s(I)
	if 0 <= J {
		goto ao
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+52)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		goto ap
	}
	aq = I - 194
	if 50 < uint32(aq) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[5])))
	ay = ba
aq:
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	h = -2
e:
	if h == -2 {
		goto k
	}
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(a4)
	goto n
ak:
	n = ap
	goto al
p:
	h = ax
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb+40))) = 25
	ax = -1
	goto p
am:
	if s != 0 {
		goto g
	}
	h = 0
	goto e
an:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(uint32(ar) >> 3)
	if 7 < uint32(as-16|(s>>26+as)) {
		goto g
	}
	t = 0
	at = s
	K = c + 16
	au = ar
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = au&255 - 128 | at<<6
	if 0 <= u {
		goto as
	}
	if t == 0 {
		ay = u
		goto aq
	}
	av = 1
	aw = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if aw < -64 {
		t = t - av
		at = u
		K = K + av
		au = aw
		goto ar
	}
	goto g
ao:
	if j != 0 {
		goto at
	}
au:
	h = base.B2i32(J != 0)
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	goto au
ap:
	if j == 0 {
		ax = 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J & 57343
	h = 1
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if j != 0 {
		goto av
	}
aw:
	h = 1 - t
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	goto aw
i:
	goto aj
ad:
	L = 0
	goto ae
ah:
	aD = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aA)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi & -17
	if bf == 0 {
		goto ax
	}
ay:
	goto i
af:
	m.StepsLeft = b - 1
	bg = Fn980(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC == 0 {
		goto ai
	}
	O = aC
	goto ag
ax:
	m.StepsLeft = b - 1
	Fn1028(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ay
}
func Fn1045(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, k, z, d, c, l, n, b, g, A, o, h, p, B, C, q int32
	var r, D, s, E, t, F, u, v, i, w, x, j, e, f int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y&15 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = c & 1073741823
	n = m.G1
	b = n + 52
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != g {
		goto c
	}
	if d&8 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	t = c & 1073741824
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F == 0 {
		v = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if d&4 != 0 {
		goto h
	}
	u = 10
i:
	f = u
b:
	return f
f:
	k = 10
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(int32(0)), base.Ui32(k)))
	return z & k
a:
	f = e
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	w = n + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = l0 + 16
	if i != w {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	if v == j {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = 62
	goto a
c:
	h = 10
	if d&4 != 0 {
		goto l
	}
	p = c
m:
	if p|l != 0 {
		e = h
		goto a
	}
	if d&128 != 0 {
		goto n
	}
	r = g
o:
	D = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(c), base.Ui32(r|c&1073741824)))
	if c != D {
		goto p
	}
	if d&8 == 0 {
		v = c
		goto e
	}
	t = c
	goto g
d:
	if d&3 != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(o) {
		f = 6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	f = 0
	goto b
l:
	p = 0
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 16
	if C != 0 {
		goto s
	}
	q = g
t:
	r = q
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -12
	goto r
s:
	q = g | -2147483648
	goto t
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	s = 12
	if d&s != s {
		e = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		e = h
		goto a
	}
	f = 56
	goto b
h:
	u = 56
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(i-4))) = x
	goto k
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, D, h, E, F, G, H, I, c, i, p, J, K, L int32
	var N, O, q, r, s, P, Q, R, S, T, t, u, U, V, v, W int32
	var X, Y, Z, w, aa, x, j, n, k, o, ab, ac, ad, ae, e, af int32
	var ag, ah, ai, aj, ak, al, y, z, am, an, ao, ap, aq, ar, as, at int32
	var au, av, A, aw, l, ax, B, d int32
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(C)
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g&7 != 0 {
		d = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	E = *(*int32)(unsafe.Add(a, uint32(h)+2112))
	if g == E {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+736))
	if g == H {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	x = 33032
	if aa&x != x {
		d = f
		goto a
	}
	j = 25354144
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if n != 0 {
		goto g
	}
h:
	j = j + 8
	goto f
a:
	m.StepsLeft = b
	return d
d:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(F)
	m.StepsLeft = b - 1
	G = Fn6838(m, l0, l1, l2, 8637704, 14)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return G
e:
	I = m.G0
	c = I - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i+56)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1036)))
	if J == 0 {
		goto i
	}
	w = 1
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
i:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+6)))
	if O&2 != 0 {
		goto k
	}
	s = i
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(s) | -498216206336
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+736))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	t = 8
	m.StepsLeft = b - 1
	u = Fn6838(m, l0, l1, c+28, c+t, t)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if u != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	w = u
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)+840))
	if q != 0 {
		goto o
	}
	r = i
p:
	s = r
	goto l
o:
	r = q
	goto p
m:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(v)
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	*(*uint8)(unsafe.Add(a, uint32(X)+1036)) = uint8(v)
	goto n
q:
	m.StepsLeft = b - 1
	af = Fn6631(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		d = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+45)))
	if ah == 0 {
		goto r
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[7])))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if am&128 != 0 {
		d = f
		goto a
	}
b:
	if e == 47 {
		goto t
	}
u:
	if uint32(e) < 97 {
		goto v
	}
	aw = m.G0
	l = aw - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	m.StepsLeft = b - 1
	ax = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ax
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto q
g:
	if n == 97 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+ad)))
	if ae == g {
		e = n
		goto c
	}
	goto h
w:
	k = 25354928
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if o != 0 {
		goto y
	}
z:
	k = k + 8
	goto x
y:
	if o == 97 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+ab)))
	if ac == g {
		e = o
		goto c
	}
	goto z
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+1900))
	if ai == al {
		d = f
		goto a
	}
	goto s
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+43)))
	if ar != 1 {
		d = f
		goto a
	}
	goto u
A:
	if A == 0 {
		d = 0
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(B)
	d = B
	goto a
v:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as+56)))
	au = *(*int32)(unsafe.Add(a, uint32(at+e<<3)))
	if au != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	av = Fn6632(m, l0, l1, e, 1)
	a = m.M
	b = m.StepsLeft
	A = av
C:
	goto A
B:
	A = 1
	goto C
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, g, h, A, i, B, C, D, E, F, G, H, I, J, K, b int32
	var s, f, t, L, N, u, j, k, l, v, O, P, Q, R, S, T int32
	var w, U, V, d, x, W, X, Y, Z, aa, n, y, ab, ac, ad, o int32
	var ae, af, ag, e, p, ah int32
	var z, q int64
	_, _ = V, ae
	r = l0 + l1<<3 + 16
	z = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(z) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(z)
	h = g & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if D == 1 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, I, g, K)
	a = m.M
	c = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(r))) = q
	if uint64(q) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if s != l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l1) < uint32(f) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	u = N + f
	if uint32(u) < uint32(l1) {
		goto c
	}
	j = l1 + 1
	k = u
h:
	if uint32(l1) < uint32(f) {
		goto i
	}
	l = f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	if uint32(j) < uint32(k) {
		goto k
	}
	v = j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v - l
	m.StepsLeft = c
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto b
	}
	goto f
m:
	ag = m.G0
	e = ag - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	p = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, p, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, ah, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = p
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if O != 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if P != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(R) < uint32(S) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if T == 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	x = *(*int32)(unsafe.Add(a, uint32(d)+144))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X == 3 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if Y != 99 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = aa - 1
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(y) <= uint32(n) {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = ac - -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o)+1260)), base.Ui32(int32(1))))
	af = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+1276)), uint32(af))
	m.StepsLeft = c - 1
	Fn7353(m, o)
	a = m.M
	c = m.StepsLeft
d:
	goto a
g:
	t = l1 + 1
	if uint32(t) < uint32(f) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = t
	k = L + f
	goto h
i:
	l = l1
	goto j
k:
	v = k
	goto l
n:
	m.StepsLeft = c - 1
	Q = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto m
	}
	goto o
p:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(w)
	U = *(*int32)(unsafe.Add(a, uint32(b)+252))
	V = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+2284)), base.Ui32(w)))
	goto q
r:
	m.StepsLeft = c - 1
	Fn10874(m, n, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, l, y, z, L, A, f, g, n, B, C, o, d, N, D, O int32
	var P, e, c, h, E, p, Q, q, r, R, S, T, U, V, W, X int32
	var Y, i, s, Z, t, F, aa, G, j, H, u, ab, v, ac, ad, ae int32
	var af, ag, ah, ai, aj, k, w, I, J, K int32
	if l1 != 1 {
		goto l
	}
	A = 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == l0+A {
		e = A
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto m
	}
	if 268435455 < uint32(g) {
		goto b
	}
	n = 1
	B = 3
	C = g << (uint(B) % 32)
	e = g<<(uint(n)%32) | base.B2i32(uint32(B) < uint32(n<<(uint(0-base.I32_clz(C-n))%32)-C))
	c = f
a:
	if l0+16 == c {
		goto n
	}
	j = e << 2
	m.StepsLeft = b - 1
	H = Fn1064(m, c, j)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		I = H
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&1 == 0 {
		goto o
	}
	v = u & -2
	ac = *(*int32)(unsafe.Add(a, uint32(v)+112))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+968))
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ac+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 != 0 {
		goto s
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = x + l1
	if base.B2i32(uint32(l) < uint32(x))|base.B2i32(268435455 < uint32(l)) != 0 {
		goto b
	}
	y = 2
	z = (0 - base.I32_clz(l<<(uint(y)%32)-1)) & 31
	if uint32(z) < uint32(y) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(uint32(int32(1)<<(uint(z)%32)) >> 2)
	c = L
	goto a
m:
	e = 1
	c = f
	goto a
s:
	d = o & -2
	if d != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return 0
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+160))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = N + D
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = O - D
	goto u
h:
	m.StepsLeft = b
	return K
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = 1
	goto h
n:
	h = e << 2
	m.StepsLeft = b - 1
	E = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto v
	}
	t = E
	F = c
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = aa << 2
	if G != 0 {
		goto x
	}
y:
	J = t
	goto i
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 == 0 {
		goto z
	}
	q = 0
	r = p & -2
	R = *(*int32)(unsafe.Add(a, uint32(r)+112))
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, R+832)
	a = m.M
	b = m.StepsLeft
	switch q {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(Q)
	m.StepsLeft = b
	return 0
D:
	if s == 0 {
		K = q
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = s
	F = Z
	goto w
j:
	goto D
d:
	s = 0
	goto j
e:
	if i != 0 {
		s = i
		goto j
	}
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, r)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	m.StepsLeft = b - 1
	Y = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	i = Y
	goto e
C:
	m.StepsLeft = b - 1
	X = Fn1064(m, q, h)
	a = m.M
	b = m.StepsLeft
	i = X
	goto e
B:
	m.StepsLeft = b - 1
	W = Fn1063(m, h, 1)
	a = m.M
	b = m.StepsLeft
	i = W
	goto e
x:
	base.MemoryCopy(m, t, F, G)
	goto y
g:
	J = I
	goto i
o:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(ab)
	m.StepsLeft = b
	return 0
E:
	if w != 0 {
		I = w
		goto g
	}
	m.StepsLeft = b
	return 0
k:
	goto E
c:
	w = 0
	goto k
f:
	if k != 0 {
		w = k
		goto k
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	m.StepsLeft = b - 1
	aj = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	k = aj
	goto f
r:
	m.StepsLeft = b - 1
	ai = Fn1064(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = ai
	goto f
q:
	m.StepsLeft = b - 1
	ah = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	k = ah
	goto f
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, J, K, L, az, d, N, e, aA, aB, aC, O, P, aD, Q int32
	var aE, aF, aG, R, S, T, o, g, U, aH, V, W, h, aI, X, Y int32
	var Z, aa, p, q, r, s, t, aJ, u, i, aK, v, w, f, x, j int32
	var ab, aL, ac, ad, k, aM, ae, af, ag, ah, y, z, A, B, C, aN int32
	var D, l, aO, E, F, aP, ai, G, aj, aQ, aR, aS, aT, ak, aU, al int32
	var am, aV, an, ao, aW, aX, ap, aY, aZ, aq, a0, a1, a2, a3, H, a4 int32
	var a5, ar, a6, as, a7, at, au, a8, a9, av, ba, bb, aw, bc, bd, be int32
	var bf, I, bg, bh, ax, bi int32
	_, _, _, _, _, _, _, _ = aC, aG, aK, aO, a4, a6, bg, bi
	ay = m.G0
	c = ay - 32
	m.G0 = c
	J = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	K = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	m.StepsLeft = b - 1
	L = Fn1044(m, J)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto h
	}
	am = L
i:
	aV = m.G1
	an = 40
	*(*int32)(unsafe.Add(a, uint32(aV+an))) = am
	ao = 8530256
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW+an)))
	m.StepsLeft = b - 1
	ap = Fn927(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	if aY < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aZ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aq = aZ
k:
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a3 = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	a4 = Fn985(m, ao, a3, 1, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, H)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	a5 = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	a6 = Fn985(m, ap, a5, 1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = a1
	*(*int32)(unsafe.Add(a, _consts[13])) = a0
	if base.B2i32(aq == 0) == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G1
	at = 40
	*(*int32)(unsafe.Add(a, uint32(a7+at))) = as
	au = 8530192
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+at)))
	m.StepsLeft = b - 1
	av = Fn927(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	if ba < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bb = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aw = bb
p:
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	bd = *(*int32)(unsafe.Add(a, _consts[14]))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if be == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	bf = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	I = 25925896
	m.StepsLeft = b - 1
	bg = Fn985(m, au, bf, 1, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, I)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	bh = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	ax = 25925896
	m.StepsLeft = b - 1
	bi = Fn985(m, av, bh, 1, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bd
	*(*int32)(unsafe.Add(a, _consts[13])) = bc
	if base.B2i32(aw == 0) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 0
	d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[11]))))
	m.StepsLeft = b - 1
	N = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if N != az {
		am = N
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = 1
	m.StepsLeft = b - 1
	Fn5424(m, Q)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if R != 0 {
		goto w
	}
x:
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if S != 0 {
		goto y
	}
z:
	T = e
A:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	o = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	U = g & 128
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = g & 15
	if V == o {
		q = o
		r = o
		goto a
	}
	W = m.G1
	h = W + 52
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != X&1073741823 {
		v = 63
		goto b
	}
	if g&3 != 1 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y - 1
	w = 0
B:
	if w != 0 {
		as = w
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 0
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = j & 128
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = j & 15
	if ac == x {
		z = x
		A = x
		goto c
	}
	ad = m.G1
	k = ad + 52
	aM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aM != ae&1073741823 {
		E = 63
		goto d
	}
	if j&3 != 1 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af - 1
	F = 0
C:
	if F != 0 {
		as = F
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aP != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != al {
		goto F
	}
G:
	m.G0 = c + 32
	m.StepsLeft = b
	return
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	T = l0
	goto A
u:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	goto z
b:
	w = v
	goto B
a:
	s = d + 4
H:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t), base.Ui32(q)))
	if t != aJ {
		goto H
	}
	u = 0
	if base.B2i32(V == u)|base.B2i32(U == u) == u {
		goto I
	}
J:
	i = 0
	if base.B2i32(aH == i)&base.B2i32(i <= t) != 0 {
		v = i
		goto b
	}
	aK = base.AtomicNotify(m, s, int32(0), int32(1))
	v = i
	goto b
f:
	if U != 0 {
		goto K
	}
L:
	Z = X << 1 & (g << 29) >> 31 & 2147483647
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	if p == W+124 {
		q = Z
		r = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p-4))) = aa
	q = Z
	r = h
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = 0
	goto J
d:
	F = E
	goto C
c:
	B = f + 4
M:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(C), base.Ui32(z)))
	if C != aN {
		goto M
	}
	D = 0
	if base.B2i32(ac == D)|base.B2i32(ab == D) == D {
		goto N
	}
O:
	l = 0
	if base.B2i32(aL == l)&base.B2i32(l <= C) != 0 {
		E = l
		goto d
	}
	aO = base.AtomicNotify(m, B, int32(0), int32(1))
	E = l
	goto d
g:
	if ab != 0 {
		goto P
	}
Q:
	ag = ae << 1 & (j << 29) >> 31 & 2147483647
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	if y == ad+124 {
		z = ag
		A = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y-4))) = ah
	z = ag
	A = k
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = f + 16
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = 0
	goto O
D:
	ai = 0
	G = ai
	aj = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+G)))
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+324))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	ak = aj + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ak) < uint32(aU) {
		G = G + 4
		aj = ak
		goto R
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto G
j:
	aq = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	aw = 0
	goto p
r:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn1341(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, G, i, H, I, J, e, s, K, t, L, N, O, P, Q int32
	var R, c, l, S, u, T, v, w, U, V, x, y, W, X, f, d int32
	var z, Y, Z, n, j, o, k, p, aa, ab, A, ac, ad, B, ae, q int32
	var C, D, E, r int32
	var F int64
	if l1&-4294967296 != -498216206336 {
		goto b
	}
	g = base.I32_wrap_i64(l1)
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(25493792 <= uint32(i))&base.B2i32(uint32(i) < 25494656) != 0 {
		k = g
		p = h
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if H&48 != 0 {
		n = g
		j = i
		o = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 25437567 {
		n = g
		j = i
		o = h
		goto f
	}
	e = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if K&48 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if L != 25437567 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+672))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if O == Q {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if R != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		f = c
		goto a
	}
	l = c & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != 0 {
		f = c
		goto a
	}
	u = l - -64
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(c)>>6)&16380-256)))))
	v = int32(uint32(c) >> 3)
	if int32(uint32(T)>>(uint(v)%32))&1 != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if U != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if V == 1 {
		f = c
		goto a
	}
	x = 1
	y = v&131071 + x
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(X)>>(uint(y)%32))&x == W {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	d = f
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = d
	j = Z
	o = z
f:
	if uint32(j) < 25493792 {
		goto b
	}
	if uint32(j) < 25494656 {
		k = n
		p = o
		goto e
	}
b:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 636, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
e:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa-16))))
	if ab&8 != 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if F&-4294967296 == -515396075520 {
		goto d
	}
	A = base.I32_wrap_i64(F)
	if A == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A+40))))
	if ac&8 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
d:
	if l3 == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(uint32(B) < 25494080)|base.B2i32(25494368 <= uint32(B)) == 0 {
		m.StepsLeft = b - 1
		Fn11038(m, l0, 603, 0, 1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return 0
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	C = 25494368
	if uint32(q) < uint32(C) {
		goto q
	}
	D = C
r:
	if uint32(q) < 25494080 {
		goto s
	}
	E = D
t:
	r = base.I32_div_s(q-E, int32(24))
	if l2 != 0 {
		goto u
	}
	if base.B2i32(uint32(r) < 6)|base.B2i32(uint32(r-9) < 2) != 0 {
		goto g
	}
	goto b
q:
	D = 25494080
	goto r
s:
	E = 25493792
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	m.StepsLeft = b
	return 1
u:
	switch r - 4 {
	case 0, 5:
		goto g
	default:
		goto b
	}
}
func Fn1390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, i, q, g, j, A, k, B, C, D, E, F, G, H, I int32
	var J, K, c, r, L, N, O, l, s, t, P, Q, R, S, T, U int32
	var u, V, W, e, v, X, Y, Z, aa, ab, n, w, ac, ad, ae, o int32
	var af, ag, h, ah, f, p, ai int32
	var x, y int64
	_, _ = W, af
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(z+16)))
	if x&-4294967296 == -523986010112 {
		goto e
	}
	h = base.I32_wrap_i64(x)
b:
	m.StepsLeft = b
	return h
f:
	ah = m.G0
	f = ah - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	p = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, p, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, ai, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = p
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	d = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = i + 16
	y = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(y) < 18446743571198377984 {
		goto a
	}
	g = base.I32_wrap_i64(y)
	j = g & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if B == 0 {
		goto a
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D == 1 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, I, g, K)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(d) | -498216206336
	c = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if c == 0 {
		h = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if r != i {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if P != 1 {
		h = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if Q != 0 {
		h = d
		goto b
	}
	if r != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = i
	S = *(*int32)(unsafe.Add(a, uint32(c)+172))
	T = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(S) < uint32(T) {
		h = d
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if U == 0 {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)+256))
	v = *(*int32)(unsafe.Add(a, uint32(e)+144))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+968))
	if Y == 3 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if Z != 99 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = ab - 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(w) <= uint32(n) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = ad - -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	o = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	af = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o)+1260)), base.Ui32(int32(1))))
	ag = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+1276)), uint32(ag))
	m.StepsLeft = b - 1
	Fn7353(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return d
g:
	m.StepsLeft = b
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto a
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	s = 1
	if uint32(l) <= uint32(s) {
		goto r
	}
	t = l
s:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = t
	m.StepsLeft = b
	return d
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+196))
	l = O
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+196))
	l = N + 1
	goto d
r:
	t = s
	goto s
m:
	m.StepsLeft = b - 1
	R = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto f
	}
	goto n
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(u)
	V = *(*int32)(unsafe.Add(a, uint32(c)+252))
	W = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(V)+2284)), base.Ui32(u)))
	goto p
q:
	m.StepsLeft = b - 1
	Fn10874(m, n, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, k, p, B, C, D, E, F, e, q, G, r, H, I, J int32
	var K, L, N, c, l, O, s, P, t, u, Q, R, v, w, S, T int32
	var g, d, x, U, V, W, y, z, X, Y, Z, aa, f, n, o int32
	var j, ab, i, ac int64
	A = m.G0
	h = A - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 25361976 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if D&48 != 0 {
		i = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H != 25437567 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if N != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		g = c
		goto b
	}
	s = l - -64
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(P)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if Q != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if R == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(T)>>(uint(w)%32))&v == S {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25361976 {
		n = d
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ab
d:
	y = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(n - -64)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	o = 1
	goto e
g:
	n = k
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
o:
	x = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, x, 1)
	a = m.M
	b = m.StepsLeft
	o = x
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8399323
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	o = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, l, n, d, o, E, F, G, f, p, q, H, c, r, h int32
	var s, g, t, u, v, w, j, x, y, z, A, i, k, B int32
	var C int64
	D = m.G0
	e = D - 16
	m.G0 = e
	l = l0 - -64
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto c
	}
d:
	d = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if o != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if E == 0 {
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if C == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	f = base.I32_wrap_i64(C)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	p = G * 24
	q = 32 - F
	m.StepsLeft = b - 1
	H = Fn3700(m, e+12, l0, int32(int64(p)+int64(int32(4)<<(uint(q)%32)))+16)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = c + p
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto b
	}
	s = 0
	if h != 1 {
		goto g
	}
	x = s
h:
	y = c + x*24
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c + (z - f)
b:
	A = r + 16
	i = A
	k = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		goto j
	}
k:
	if int32(uint32(k)>>(uint(q)%32)) == 0 {
		i = i + 4
		k = k + 1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(c)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(n+48))) = base.I64_extend_i32_u(l)
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(o+48))) = base.I64_extend_i32_u(l0 + 72)
	goto f
g:
	g = c + 40
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = g - 24
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto o
	}
p:
	j = t + 2
	if h&-2 != j {
		g = g + 48
		t = j
		goto l
	}
	if h&1 == 0 {
		goto b
	}
	x = j
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(u))) = c + (v - f)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + (w - f)
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = c + (B - f)
	goto k
}
func Fn1640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, l, n, d, o, F, G, H, f, p, q, r, I, c, s int32
	var h, t, g, u, v, w, x, j, y, z, A, B, i, k, C int32
	var D int64
	E = m.G0
	e = E - 16
	m.G0 = e
	l = l0 - -64
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto c
	}
d:
	d = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if o != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if F == 0 {
		goto a
	}
	D = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if D == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	f = base.I32_wrap_i64(D)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	p = 4
	q = H << (uint(p) % 32)
	r = 32 - G
	m.StepsLeft = b - 1
	I = Fn3700(m, e+12, l0, int32(int64(q)+int64(p<<(uint(r)%32)))+16)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = c + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto b
	}
	t = 0
	if h != 1 {
		goto g
	}
	y = t
h:
	z = c + y<<4
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c + (A - f)
b:
	B = s + 16
	i = B
	k = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != 0 {
		goto j
	}
k:
	if int32(uint32(k)>>(uint(r)%32)) == 0 {
		i = i + 4
		k = k + 1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(c)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(n+48))) = base.I64_extend_i32_u(l)
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(o+48))) = base.I64_extend_i32_u(l0 + 72)
	goto f
g:
	g = c + 24
	u = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = g - 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		goto o
	}
p:
	j = u + 2
	if h&-2 != j {
		g = g + 32
		u = j
		goto l
	}
	if h&1 == 0 {
		goto b
	}
	y = j
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(v))) = c + (w - f)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + (x - f)
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = c + (C - f)
	goto k
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, G, c, H, d, n, r, s, t, u, o, v, h, I, e, p int32
	var w, x, y, z, q, A, i, B int32
	var j, C, J, f, D, k, E, K, g, F int64
	l = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	C = j & -4294967296
	if C == -523986010112 {
		h = l
		goto a
	}
	if C == -541165879296 {
		h = base.I32_wrap_i64(j)
		goto a
	}
	if 18446743528248705024 <= uint64(j) {
		goto d
	}
	f = j
e:
	d = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(d) < 1023)|base.B2i32(1106 < uint32(d)) != 0 {
		h = 0
		goto a
	}
	n = (d - 1023) & 65535
	r = 52
	if 1076 <= uint32(d) {
		goto f
	}
	D = int64(uint64(f) >> (uint(base.I64_extend_i32_u(r-n)) % 64))
g:
	s = base.I32_wrap_i64(D)
	t = 1
	u = t << (uint(n) % 32)
	if uint32(d) < 1055 {
		goto h
	}
	o = s
i:
	if f < 0 {
		goto j
	}
	v = o
k:
	h = v
a:
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	E = k & -4294967296
	if E == -523986010112 {
		i = l
		goto b
	}
	if E == -541165879296 {
		goto l
	}
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	g = k
n:
	e = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1106 < uint32(e)) != 0 {
		i = l
		goto b
	}
	p = (e - 1023) & 65535
	w = 52
	if 1076 <= uint32(e) {
		goto o
	}
	F = int64(uint64(g) >> (uint(base.I64_extend_i32_u(w-p)) % 64))
p:
	x = base.I32_wrap_i64(F)
	y = 1
	z = y << (uint(p) % 32)
	if uint32(e) < 1055 {
		goto q
	}
	q = x
r:
	if g < 0 {
		goto s
	}
	A = q
t:
	i = A
b:
	*(*int64)(unsafe.Add(b, uint32(l3))) = base.I64_extend_i32_u(h*i) | -541165879296
	B = 1
u:
	m.G0 = c + 16
	m.StepsLeft = a
	return B
c:
	B = 0
	goto u
d:
	m.StepsLeft = a - 1
	H = Fn1672(m, l0, l1, c+8)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(b, uint32(c)+8))
	f = J
	goto e
f:
	D = f << (uint(base.I64_extend_i32_u(n-r)) % 64)
	goto g
h:
	o = int32(int64(s&(u-t)) + int64(u))
	goto i
j:
	v = 0 - o
	goto k
l:
	i = base.I32_wrap_i64(k)
	goto b
m:
	m.StepsLeft = a - 1
	I = Fn1672(m, l0, l2, c+8)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(b, uint32(c)+8))
	g = K
	goto n
o:
	F = g << (uint(base.I64_extend_i32_u(p-w)) % 64)
	goto p
q:
	q = int32(int64(x&(z-y)) + int64(z))
	goto r
s:
	A = 0 - q
	goto t
}
func Fn1720(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, i, d, n, j, x, o, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, y, p, z, f, ak, al, c, am, g, A, q, B, k, C, D int32
	var E, F, r, G, H, I, an, J, K, L, N, O, s, t, u, P int32
	var ao, Q, R, S, v, w, T, ap, aq, U, V, ar, as, l, at, e int32
	var W, h, au, av, X, aw, ax, ay, Y, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	_ = at
	Z = m.G0
	i = Z - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	n = l0 + 4
	j = d & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x == 0 {
		goto f
	}
	f = x
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ak != 1 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if n == al {
		goto h
	}
	c = f + 128
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -2
	q = *(*int32)(unsafe.Add(a, uint32(i+12)))
	B = q * -480352335
	if uint32(B) <= 1 {
		goto i
	}
	k = B & A
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(uint32(k) >> (uint(C) % 32))
	E = D << 2
	F = g + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	if r == 0 {
		goto a
	}
	G = 32 - C
	if g != 0 {
		goto k
	}
	H = 0
l:
	I = g + H<<2
	if k == r&-2 {
		goto m
	}
n:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = g + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	s = 2
	t = O
	u = L
	P = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == t&-2 {
		goto p
	}
q:
	Q = (s + u) & K
	R = g + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		s = s + 1
		t = S
		u = Q
		P = R
		goto o
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e & 7 {
	case 0, 4:
		goto r
	default:
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		p = d
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ac == 1 {
		goto s
	}
t:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, d, aj)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y == 0 {
		goto a
	}
	p = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if z == 0 {
		goto a
	}
	f = z
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		p = d
		goto c
	}
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
i:
	k = A
	goto j
k:
	H = int32(1) << (uint(G) % 32)
	goto l
d:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
v:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 1
	V = aq - U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if as != 0 {
		goto w
	}
	l = 0
x:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
m:
	an = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if an == q {
		v = r
		w = F
		goto d
	}
	goto n
p:
	ao = *(*int32)(unsafe.Add(a, uint32(I+u<<2)))
	if ao == q {
		v = t
		w = P
		goto d
	}
	goto q
u:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap + T
	goto v
w:
	l = U << (uint(32-ar) % 32)
	goto x
r:
	W = e & -8
	h = e & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(W-8)))
	X = av & -4
z:
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if ax == 0 {
		goto b
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ay)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if az == 1 {
		goto A
	}
e:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aE, W, aG)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	X = h + 32
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+172)))
	if aB != aD {
		goto b
	}
	goto e
	goto e
}
func Fn1747(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, p, B, ae, C, i, j, d, k, D, q, af, ag, ah, ai int32
	var aj, ak, al, am, an, E, r, F, f, ao, ap, c, aq, g, G, s int32
	var H, l, I, J, K, L, t, N, O, P, ar, Q, R, S, T, U int32
	var u, v, w, V, as, W, X, Y, x, y, Z, at, au, aa, ab, av int32
	var aw, n, ax, e, o, ay, z, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var ac, aI, A int32
	_ = ax
	ad = m.G0
	h = ad - 16
	m.G0 = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto e
	}
	A = p
f:
	if A != 8 {
		goto g
	}
h:
	m.G0 = h + 16
	m.StepsLeft = b
	return
e:
	ae = m.G1
	C = ae + 172
	i = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i + 4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto a
	}
	k = d & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == 0 {
		goto j
	}
	f = D
k:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ao != 1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if ap == j {
		goto l
	}
	c = f + 32
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = -2
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	H = s * -480352335
	if uint32(H) <= 1 {
		goto m
	}
	l = H & G
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(uint32(l) >> (uint(I) % 32))
	K = J << 2
	L = g + K
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t == 0 {
		goto a
	}
	N = 32 - I
	if g != 0 {
		goto o
	}
	O = 0
p:
	P = g + O<<2
	if l == t&-2 {
		goto q
	}
r:
	Q = -1
	R = int32(int64(Q<<(uint(N)%32)) ^ int64(Q))
	S = R & (J + 1)
	T = g + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto a
	}
	u = 2
	v = U
	w = S
	V = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v&-2 {
		goto t
	}
u:
	W = (u + w) & R
	X = g + W<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		u = u + 1
		v = Y
		w = W
		V = X
		goto s
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		goto b
	}
	o = e & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+32))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if az == 0 {
		goto b
	}
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aA)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aB == 1 {
		goto v
	}
w:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aF, e, aH)
	a = m.M
	b = m.StepsLeft
b:
	ac = i + 8
	if uint32(ac) < uint32(p+B<<3) {
		i = ac
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = aI
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if af == 0 {
		goto a
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		r = d
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ah == 1 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, al, d, an)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == 0 {
		goto a
	}
	r = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if F == 0 {
		goto a
	}
	f = F
	goto k
x:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj != ak {
		r = d
		goto c
	}
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 0
	goto a
m:
	l = G
	goto n
o:
	O = int32(1) << (uint(N) % 32)
	goto p
d:
	if uint32(x) < 2 {
		goto a
	}
	if x&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
A:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = 1
	ab = au - aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto B
	}
	n = 0
C:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ab)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn1135(m, c, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ar = *(*int32)(unsafe.Add(a, uint32(K+P)))
	if ar == s {
		x = t
		y = L
		goto d
	}
	goto r
t:
	as = *(*int32)(unsafe.Add(a, uint32(P+w<<2)))
	if as == s {
		x = v
		y = V
		goto d
	}
	goto u
z:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + Z
	goto A
B:
	n = aa << (uint(32-av) % 32)
	goto C
v:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != aE {
		goto b
	}
	goto w
g:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aD, e, A, o, aE, b, d, B, C, D, E, aF, aG, aH, F int32
	var p, aI, aJ, aK, G, aL, aM, q, aN, H, I, J, K, aO, aP, r int32
	var aQ, L, N, O, P, aR, aS, s, aT, Q, R, S, t, aU, T, U int32
	var V, W, aV, aW, j, aX, X, Y, Z, aY, aa, ab, ac, ad, aZ, a0 int32
	var u, a1, ae, af, ag, k, a2, ah, ai, aj, a3, ak, al, am, an, a4 int32
	var a5, i, a6, ao, ap, aq, a7, ar, as, at, a8, au, av, aw, ax, a9 int32
	var ba, f, ay, bb, bc, bd, v, be, h, bf, bg, w, az, bh, bi, x int32
	var y, bj, bk, aA, bl, z, bm, bn, g, bo, bp, bq, br, bs, bt, aB int32
	var bu, bv, bw, aC int32
	var l int64
	_ = bi
	n = 0
	aD = m.G0
	e = aD - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == n)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == n)|base.F64_ne(l2, base.F64_trunc(l2))) == n {
		goto e
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	bc = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bc&1 != 0 {
		goto b
	}
	bd = 25959620
	v = 0
	be = m.G0
	h = be - 32
	m.G0 = h
	bf = base.AtomicLoad32_8u(m, bd, v)
	if bf == v {
		goto f
	}
	aA = v
g:
	m.G0 = h + 32
	if aA == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	bl = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(bl)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	z = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = z
	bm = 25959620
	bn = m.G0
	g = bn - 48
	m.G0 = g
	bo = 1
	base.AtomicStore32_8(m, bm, z, bo)
	m.StepsLeft = c - 1
	bp = Fn1044(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bp == z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8399959, g+32)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 48
	m.StepsLeft = c
	return aC
e:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	o = base.I32_trunc_sat_f64_s(l2)
	if o < A {
		goto i
	}
	b = e
	d = o
j:
	B = e + 12
	C = B - b
	if C <= 9 {
		goto k
	}
l:
	if uint32(d) <= 999999 {
		goto m
	}
	if uint32(d) <= 99999999 {
		goto n
	}
	u = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto o
	}
	i = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(i)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a6)
	ao = d - u*100000000
	ap = 1000000
	aq = base.I32_div_u_s(ao, ap)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(i)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a7)
	ar = ao - aq*ap
	as = 10000
	at = base.I32_div_u_s(ar, as)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(i)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a8)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(i)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(i)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ba)
	f = b + 10
a:
	ay = f
p:
	m.StepsLeft = c - 1
	bb = Fn3173(m, l1, l0, e, ay-e)
	a = m.M
	c = m.StepsLeft
	aC = bb
	goto c
i:
	aE = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aE)
	b = e | 1
	d = 0 - o
	goto j
k:
	D = 1
	E = int32(uint32((32-base.I32_clz(d|D))*1233) >> 12)
	aF = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[18])))
	if C < E-base.B2i32(uint32(d) < uint32(aF))+D {
		ay = B
		goto p
	}
	goto l
m:
	if uint32(d) <= 9999 {
		goto q
	}
	q = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto r
	}
	r = 1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(r)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aQ)
	L = d - q*10000
	N = 65535
	O = 100
	P = base.I32_div_u_s(L&N, O)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(r)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((L-P*O)&N<<(uint(r)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aS)
	f = b + 6
	goto a
q:
	if uint32(d) <= 99 {
		goto s
	}
	F = d & 65535
	p = base.I32_div_u_s(F, int32(100))
	if uint32(d) <= 999 {
		goto t
	}
	G = 1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(G)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((d-p*100)&65535<<(uint(G)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aM)
	f = b + 4
	goto a
s:
	if !(uint32(d) <= 9) {
		aH = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[19]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aH)
		f = b + 2
		goto a
	}
	aG = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	f = b + 1
	goto a
t:
	aI = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	aJ = base.I32_rem_u_s(F, int32(100))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aK)
	f = b + 3
	goto a
r:
	aN = q | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	H = base.I32_rem_u_s(d, int32(10000))
	I = 100
	J = base.I32_div_u_s(H, I)
	K = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(K)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((H-J*I)&65535<<(uint(K)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aP)
	f = b + 5
	goto a
n:
	s = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		j = 1
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(j)%32))+uint32(_consts[19]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aX)
		X = d - s*1000000
		Y = 10000
		Z = base.I32_div_u_s(X, Y)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(j)%32))+uint32(_consts[19]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aY)
		aa = X - Z*Y
		ab = 65535
		ac = 100
		ad = base.I32_div_u_s(aa&ab, ac)
		aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(j)%32))+uint32(_consts[19]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aZ)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(j)%32))+uint32(_consts[19]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a0)
		f = b + 8
		goto a
	}
	aT = s + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	Q = base.I32_rem_u_s(d, int32(1000000))
	R = 10000
	S = base.I32_div_u_s(Q, R)
	t = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(t)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aU)
	T = Q - S*R
	U = 65535
	V = 100
	W = base.I32_div_u_s(T&U, V)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(t)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((T-W*V)&U<<(uint(t)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aW)
	f = b + 7
	goto a
o:
	a1 = u | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	ae = base.I32_rem_u_s(d, int32(100000000))
	af = 1000000
	ag = base.I32_div_u_s(ae, af)
	k = 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(k)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(a2)
	ah = ae - ag*af
	ai = 10000
	aj = base.I32_div_u_s(ah, ai)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(k)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(a3)
	ak = ah - aj*ai
	al = 65535
	am = 100
	an = base.I32_div_u_s(ak&al, am)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(k)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(k)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(a5)
	f = b + 9
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e
	m.StepsLeft = c - 1
	Fn10886(m, l2, e+36)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+bu))) = uint8(bv)
	m.StepsLeft = c - 1
	bw = Fn3173(m, l1, l0, e, aB)
	a = m.M
	c = m.StepsLeft
	aC = bw
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = c - 1
	Fn897(m, 8399932, h)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = c - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = c - 1
	bg = Fn1044(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bg != 0 {
		goto v
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if w&2 != 0 {
		goto w
	}
	y = w
x:
	if y != 1 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	bk = Fn1046(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bk != 0 {
		goto u
	}
	aA = base.B2i32(y != 1)
	goto g
w:
	az = w
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = az | 4
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bh)
	m.StepsLeft = c - 1
	bi = Fn1040(m, 25948500, 25948476)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if x&2 != 0 {
		az = x
		goto A
	}
	y = x
	goto x
y:
	bj = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bj)
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8408540, g)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8399932, g+16)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	br = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(br)
	m.StepsLeft = c - 1
	bs = Fn1046(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bs != 0 {
		goto C
	}
	if bq&4 != 0 {
		goto D
	}
d:
	m.G0 = g + 48
	goto b
D:
	m.StepsLeft = c - 1
	bt = Fn1033(m, 25948500)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		goto B
	}
	goto d
	goto d
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, b, f, g, w, l, x, y, i, e, j, n, o, p, q, h int32
	var r, z, s, c, A, B, C, D, E, F, G, H int32
	var t int64
	var I, u, k float64
	_ = z
	v = m.G0
	b = v - 48
	m.G0 = b
	if uint32(l1) <= uint32(l0) {
		e = l0
		goto b
	}
	f = l0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(g) <= 127 {
		goto f
	}
	if g == 160 {
		goto c
	}
	l = 6
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(l)%32)))+uint32(_consts[28]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g&63|x<<(uint(l)%32))+uint32(_consts[29]))))
	if y != 1 {
		e = f
		goto b
	}
c:
	i = f + 2
	if uint32(i) < uint32(l1) {
		f = i
		goto e
	}
	e = i
b:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(j)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	n = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	o = (l1 - e) >> 1
	m.StepsLeft = d - 1
	I = Fn10900(m, b+8, e, o, b+n)
	a = m.M
	d = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j < p {
		goto g
	}
	if uint32(o) < 8 {
		goto a
	}
	q = 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if h == 43 {
		goto h
	}
	r = 0
i:
	z = base.B2i32(h == 45)
	if h == 45 {
		goto j
	}
	s = r
k:
	c = e + s
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(A != 73)|base.B2i32(uint32(l1-c) < 16) != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if B != 110 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if C != 102 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 105 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if E != 110 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if F != 105 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if G != 116 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if H != 121 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 16
	if h == 45 {
		goto l
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
m:
	k = u
d:
	m.G0 = b + 48
	m.StepsLeft = d
	return k
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	if w != 0 {
		goto c
	}
	e = f
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + p<<1
	k = I
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	k = float64(0)
	goto d
h:
	r = q
	goto i
j:
	s = q
	goto k
l:
	u = math.Float64frombits(uint64(0xfff0000000000000))
	goto m
}
func Fn1918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, h, ad, y, d, z, e, i, A, o, ae, af, ag, ah, ai, aj int32
	var ak, al, am, B, c, an, ao, ap, f, C, p, D, j, E, F, G int32
	var H, q, I, J, K, aq, L, N, O, P, Q, r, s, t, R, ar int32
	var S, T, U, u, v, V, as, at, W, X, au, av, k, aw, g, l int32
	var ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, Y, Z int32
	var n, aa, x, ab int64
	_ = aw
	ac = m.G0
	h = ac - 16
	m.G0 = h
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return
f:
	ad = m.G1
	y = ad + 172
	d = l0 + 8
	z = l1 * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(n)
	i = e & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto i
	}
	c = A
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if an != 1 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ao == d {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = -2
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	D = p * -480352335
	if uint32(D) <= 1 {
		goto l
	}
	j = D & C
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = int32(uint32(j) >> (uint(E) % 32))
	G = F << 2
	H = f + G
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	if q == 0 {
		goto a
	}
	I = 32 - E
	if f != 0 {
		goto n
	}
	J = 0
o:
	K = f + J<<2
	if j == q&-2 {
		goto p
	}
q:
	L = -1
	N = int32(int64(L<<(uint(I)%32)) ^ int64(L))
	O = N & (F + 1)
	P = f + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	r = 2
	s = Q
	t = O
	R = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto s
	}
t:
	S = (r + t) & N
	T = f + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		r = r + 1
		s = U
		t = S
		R = T
		goto r
	}
a:
	ab = *(*int64)(unsafe.Add(a, uint32(d-8)))
	if uint64(ab) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(ab)
	l = g & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if ay == 0 {
		goto b
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aA == 1 {
		goto u
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aE, g, aG)
	a = m.M
	b = m.StepsLeft
b:
	Y = 24
	Z = z - Y
	if Z != 0 {
		d = d + Y
		z = Z
		goto h
	}
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ae == 0 {
		goto a
	}
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(af)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		x = n
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ag == 1 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, ak, e, am)
	a = m.M
	b = m.StepsLeft
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(aa) < 18446743571198377984 {
		goto a
	}
	x = aa
d:
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if B == 0 {
		goto a
	}
	c = B
	goto j
v:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != aj {
		x = n
		goto d
	}
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
l:
	j = C
	goto m
n:
	J = int32(1) << (uint(I) % 32)
	goto o
e:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 1
	X = at - W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto z
	}
	k = 0
A:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(X)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(G+K)))
	if aq == p {
		u = q
		v = H
		goto e
	}
	goto q
s:
	ar = *(*int32)(unsafe.Add(a, uint32(K+t<<2)))
	if ar == p {
		u = s
		v = R
		goto e
	}
	goto t
x:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + V
	goto y
z:
	k = W << (uint(32-au) % 32)
	goto A
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC != aD {
		goto b
	}
	goto c
	goto c
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, F, c, G, s, e, l, H, I, J, K, L, N, g, O, b int32
	var P, j, Q, t, u, v, R, S, T, n, U, V, W, X, Y, w int32
	var k, x, o, Z, aa, ab, ac, p, q, h, y, r, ad, z, ae, af int32
	var A, ag, i, ah, ai int32
	var B, aj, ak, C, D, al, am, E int64
	f = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25378180
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	e = c + 20
	l = c + 16
	if l5 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if H&64 != 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if I&2 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+832)))
	if K&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = *(*int32)(unsafe.Add(a, uint32(L)+548))
	if N == 0 {
		goto g
	}
b:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	P = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	m.StepsLeft = d - 1
	j = Fn6851(m, l0, 25380976, 8637760, b+16)
	a = m.M
	d = m.StepsLeft
	if j == g {
		goto h
	}
	t = j + 16
	*(*int64)(unsafe.Add(a, uint32(t))) = -541165879296
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if u&512 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	o = t
k:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(g|Z) | -541165879288
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = ab
	q = aa
	h = ac
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	m.G0 = b + 32
	if h == 0 {
		i = f
		goto a
	}
	y = 16
	r = h + y
	aj = *(*int64)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = ad + y
	ak = *(*int64)(unsafe.Add(a, uint32(z)))
	C = aj&4294967231 | ak&64
	D = -541165879296
	*(*int64)(unsafe.Add(a, uint32(r))) = C | D
	al = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(r))) = al&128 | C&4294967167 | D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = d - 1
	ae = Fn1969(m, l0, l, l2, l3, e)
	a = m.M
	d = m.StepsLeft
	if ae == 0 {
		i = f
		goto a
	}
	am = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	E = am | -498216206336
l:
	*(*int64)(unsafe.Add(a, uint32(l4))) = E
	i = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = c + 32
	m.StepsLeft = d
	return i
e:
	E = -523986010112
	goto l
f:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	ag = Fn1969(m, l0, l, l2, l3, e)
	a = m.M
	d = m.StepsLeft
	if ag == A {
		i = f
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	af = Fn1969(m, l0, l, l2, l3, e)
	a = m.M
	d = m.StepsLeft
	if af != 0 {
		goto e
	}
	i = f
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	p = Q
	q = l0 + 12
	h = g
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	m.StepsLeft = d - 1
	V = Fn1962(m, l0, b+24)
	a = m.M
	d = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	w = 0
	if V != 0 {
		goto m
	}
	k = w
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if k == 0 {
		p = x
		q = n
		h = w
		goto d
	}
	o = k + 16
	goto k
i:
	if u&1024 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+832)))
	if R&1 != 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+961)))
	if S != 0 {
		goto c
	}
	goto j
m:
	k = W
	goto n
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, D, i, E, f, F, n, G, H, g, o, p, I, J, K int32
	var L, N, c, q, r, j, s, t, O, h, u, v, P, Q, R, S int32
	var w, x, T, U, y, V, k, W, z, l, A, X, Y, B, C, Z int32
	var aa int32
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	if l1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e) <= 1073741822 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = c + 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 1
	s = r + l2<<(uint(j)%32)
	t = r + l1<<(uint(j)%32)
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if O != j {
		k = t
		goto c
	}
	h = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(u) <= 255 {
		goto j
	}
	m.StepsLeft = b - 1
	V = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		k = h
		goto c
	}
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if uint32(H) < uint32(e) {
		goto l
	}
m:
	if uint32(i) < uint32(e) {
		goto n
	}
	g = i
o:
	o = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if I == 1 {
		goto p
	}
	if uint32(g) <= uint32(p) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	N = Fn1106(m, o, g-L)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto b
	}
	goto a
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	i = e + D
	E = base.B2i32(uint32(i) < uint32(e))
	if E == 0 {
		goto k
	}
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)+160))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = F + n
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = G - n
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = e
	goto m
n:
	g = 0
	goto o
p:
	if uint32(g) <= uint32(p) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	K = Fn1105(m, o, g-J)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	goto a
d:
	m.StepsLeft = b
	return 1
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = s - k
	l = int32(uint32(z) >> 1)
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(l+A) {
		goto q
	}
	B = A
r:
	C = z & -2
	if C != 0 {
		goto s
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa + l
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == P {
		goto u
	}
	w = u
	x = v
v:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(x+T))) = uint8(w)
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U + 1
	y = h + 2
	if uint32(y) < uint32(s) {
		h = y
		goto i
	}
	goto d
u:
	m.StepsLeft = b - 1
	Q = Fn1105(m, q, 1)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = R
	x = S
	goto v
q:
	m.StepsLeft = b - 1
	X = Fn1106(m, q, l)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = Y
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, Z+B<<1, k, C)
	goto t
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, g, P, p, w, x, q, Q, e, f, R, d, i, S, y, z int32
	var r, T, A, B, U, C, D, s, V, E, F, t, j, G, u, k int32
	var l, W, c, X, Y, n, h, Z, aa, v, ab, ac, H, ad, I, o int32
	var J int32
	var K, ae, af, L, N int64
	O = m.G0
	g = O - 16
	m.G0 = g
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 == 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w&8 == 0 {
		goto h
	}
	e = w
	f = p
i:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -523986010112
	if e&512 == 0 {
		u = f
		goto c
	}
	if e&2048 != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e&64 != 0 {
		goto k
	}
	d = R
l:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e&1024 != 0 {
		goto m
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	C = (U + 208) & 255
	if uint32(i) < 2 {
		j = C
		goto a
	}
	D = C
	s = d + 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	E = D*10 + (V+208)&255
	F = s + 2
	if uint32(F) < uint32(d+i<<1) {
		D = E
		s = F
		goto n
	}
	t = E
o:
	if t < 0 {
		u = f
		goto c
	}
	j = t
a:
	G = 1
	u = j<<(uint(G)%32) | G
c:
	k = g + 8
	l = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	m.StepsLeft = b - 1
	X = Fn6859(m, l0, P, u, c+12, c)
	a = m.M
	b = m.StepsLeft
	if X == l {
		o = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y == 0 {
		goto p
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	n = base.I32_wrap_i64(K)
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch base.I32_wrap_i64(int64(uint64(K)>>32))&255 - 3 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if n&24 != 0 {
		o = l
		goto b
	}
	v = int32(uint32(n) >> 8)
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	H = int32(uint32(ac)>>6) & 31
	if uint32(v) < uint32(H) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = ad + (v-H)<<3
t:
	af = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
d:
	o = 1
b:
	m.G0 = c + 16
	if o != 0 {
		goto u
	}
e:
	N = -523986010112
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
	J = 1
w:
	m.G0 = g + 16
	m.StepsLeft = b
	return J
h:
	x = 0
	m.StepsLeft = b - 1
	q = Fn6706(m, l0, p)
	a = m.M
	b = m.StepsLeft
	if q == x {
		J = x
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	e = Q
	f = q
	goto i
j:
	j = int32(uint32(e) >> 16)
	goto a
k:
	d = f + 8
	goto l
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	y = (S - 48) & 255
	if uint32(i) < 2 {
		j = y
		goto a
	}
	z = y
	r = d + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = z*10 + (T-48)&255
	B = r + 1
	if uint32(B) < uint32(d+i) {
		z = A
		r = B
		goto x
	}
	t = A
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(k))) = -523986010112
	goto d
r:
	m.StepsLeft = b - 1
	aa = Fn6155(m, h, n, k)
	a = m.M
	b = m.StepsLeft
	o = aa
	goto b
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int64)(unsafe.Add(a, uint32(Z+n<<3)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ae
	goto d
s:
	I = h + v<<3 + 16
	goto t
u:
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if L&-4294967296 == -489626271744 {
		N = L
		goto v
	}
	goto e
	goto e
}
func Fn2561(m *base.Module, l0 int32, l1 int32) {
	var E uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, F, k, r, l, G, f, g, H, h, n, o, u, v, e int32
	var d, w, I, J, K, L, N, O, P, p, Q, R, s, x, y, z int32
	var S, A, B, C, i, T, D, U, V, j, q, W int32
	t = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if c != 0 {
		goto d
	}
	k = t
e:
	r = c + k<<2
	l = r + k<<3
	if c == 0 {
		h = r
		n = t
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(G) {
		goto f
	}
	f = c + 4
	g = k<<2 + c + 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(g) {
		h = g
		n = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(H) < 2 {
		f = f + 4
		g = g + 8
		goto g
	}
	h = g
	n = f
b:
	if h != l {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	k = int32(1) << (uint(32-F) % 32)
	goto e
f:
	h = r
	n = c
	goto b
h:
	o = h
	u = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		i = 6
		goto a
	}
	d = e
k:
	E++
	if E&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if I&48 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 25437567 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+672))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N == P {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if p == 0 {
		i = 6
		goto a
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if Q&1 != 0 {
		goto l
	}
	s = p
m:
	if s != 0 {
		d = s
		goto k
	}
	i = 6
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != 0 {
		goto n
	}
	D = 6
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, T, e, i, D)
	a = m.M
	b = m.StepsLeft
	j = o + 8
	q = u + 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(j) {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(W) < 2 {
		j = j + 8
		q = q + 4
		goto p
	}
q:
	if j != l {
		o = j
		u = q
		goto j
	}
	goto i
c:
	if d == e {
		i = 6
		goto a
	}
	x = 7
	y = e & x
	if y == x {
		goto r
	}
	C = y
s:
	i = C | d
	goto a
l:
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	s = R & -8
	goto m
r:
	z = 7
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[9])))
	if uint32(z) <= uint32(A) {
		goto t
	}
	B = A
u:
	C = B
	goto s
t:
	B = z
	goto u
n:
	D = v
	goto o
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, V, W, e, y, z, A, k, B, C, j, l, n, o, p int32
	var X, D, E, q, F, r, G, H, s, t, u, I, Y, v, J, w int32
	var K, x, L, N, O, f, g, h, P, Q, i, R, Z, aa, S, T int32
	var ab int32
	var U int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if V != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ab)
	m.StepsLeft = b
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		f = c
		g = c
		h = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	z = 32 - y
	if e != 0 {
		goto f
	}
	A = 0
g:
	k = e + A<<2
	B = -2
	C = l2 * -1640531527
	if uint32(C) <= 1 {
		goto h
	}
	j = C & B
i:
	l = int32(uint32(j) >> (uint(y) % 32))
	n = k + l<<4
	o = e + l<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		f = n
		g = o
		h = c
		goto a
	}
	if j == p&-2 {
		goto j
	}
k:
	D = -1
	E = int32(int64(D<<(uint(z)%32)) ^ int64(D))
	q = E & (l + 1)
	F = k + q<<4
	r = e + q<<2
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		f = F
		g = r
		h = c
		goto a
	}
	H = q
	s = F
	t = 2
	u = G
	I = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == u&-2 {
		goto m
	}
n:
	v = (H + t) & E
	J = k + v<<4
	w = e + v<<2
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K != 0 {
		H = v
		s = J
		t = t + 1
		u = K
		I = w
		goto l
	}
	f = J
	g = w
	h = c
a:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
f:
	A = int32(1) << (uint(z) % 32)
	goto g
h:
	j = B
	goto i
b:
	if 1 < uint32(L) {
		goto o
	}
	O = 0
p:
	f = x
	g = N
	h = O
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2 == X {
		x = n
		L = p
		N = o
		goto b
	}
	goto k
m:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2 == Y {
		x = s
		L = u
		N = I
		goto b
	}
	goto n
o:
	O = x
	goto p
d:
	i = d + 8
	R = Q << 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == l2 {
		goto r
	}
	S = 16
	T = R - S
	if T != 0 {
		i = i + S
		R = T
		goto q
	}
	goto e
r:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn2625(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, D, ag, ah, ai, b, aj, ak, E, e, I, d, al, i, j, J int32
	var K, am, f, g, an, k, l, ao, ap, L, aq, n, ar, as, at, au int32
	var av, aw, o, ax, ay, az, aA, aB, p, q, aC, N, aD, O, P, aE int32
	var Q, aF, F, R, S, T, aG, aH, aI, U, G, V, aJ, W, aK, aL int32
	var aM, aN, aO, r, s, aP, aQ, t, aR, aS, aT, aU, aV, aW, u, aX int32
	var aY, aZ, a0, a1, v, w, a2, a3, a4, X, Y, a5, Z, a6, aa, H int32
	var ab, ac, ad, a7, a8, a9, ba, bb, x, y, bc, bd, z, be, bf, bg int32
	var bh, bi, bj, A, bk, bl, bm, bn, bo, B, C, bp, h int32
	var ae int64
	af = m.G0
	D = af - 48
	m.G0 = D
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	b = D + 12
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l1 == aj {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	E = base.B2i32(l0+60 == l1) & base.B2i32(ak != 0)
t:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if I != 0 {
		goto u
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ap)
	L = e + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + aq<<4
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(E)
	if E != 0 {
		goto a
	}
	n = base.B2i32(I == 0)
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n&1 != 0 {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if au == av {
		goto a
	}
y:
	m.StepsLeft = c - 1
	aw = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if o == 1 {
		goto z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ay == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = az + 16
	q = aA + 4
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if uint32(aB) <= uint32(p) {
		n = o
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aC) <= 1 {
		p = p + 16
		q = q + 4
		goto B
	}
	n = o
	goto e
s:
	E = 1
	goto t
C:
	if base.B2i32(ag|ai&4096 != 0) == 0 {
		goto k
	}
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if a3 == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z != a6 {
		aa = Z
		H = 0
		goto l
	}
	h = 0
b:
	m.G0 = D + 48
	m.StepsLeft = c
	return h
u:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d != 0 {
		goto F
	}
	i = 0
G:
	j = d + i<<2
	J = j + i<<4
	K = 0
	if d == K {
		k = K
		l = j
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(am) {
		goto H
	}
	f = i<<2 + d + 16
	g = d + 4
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(J) <= uint32(f) {
		k = g
		l = f
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(an) < 2 {
		f = f + 16
		g = g + 4
		goto I
	}
	k = g
	l = f
f:
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = 0
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = 0
	goto v
F:
	i = int32(1) << (uint(32-al) % 32)
	goto G
H:
	k = d
	l = j
	goto f
a:
	goto C
A:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto J
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar != as {
		goto y
	}
	goto a
z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + 16
	n = o
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if N == 0 {
		goto K
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == aE {
		h = O
		goto b
	}
	F = O
	R = P
L:
	if F != 0 {
		goto M
	}
	S = R
N:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if 19 < uint32(T) {
		goto o
	}
	if int32(1)<<(uint(T)%32)&937487 != 0 {
		goto p
	}
	if N != 0 {
		goto O
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aH == 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	U = 0
	G = aI
Q:
	if G != 0 {
		goto R
	}
	V = U
S:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+13)))
	if aJ == 0 {
		goto p
	}
	goto n
T:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != aF {
		F = Q
		R = 0
		goto L
	}
	h = 0
	goto b
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aD != 0 {
		goto T
	}
	goto m
M:
	S = F
	goto N
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if W == 1 {
		goto U
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aL == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aM + 16
	s = aN + 4
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if uint32(aO) <= uint32(r) {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aP) < 2 {
		r = r + 16
		s = s + 4
		goto V
	}
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if aQ != 0 {
		goto c
	}
	t = W
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t&1 != 0 {
		goto W
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aT == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU == aV {
		goto c
	}
X:
	m.StepsLeft = c - 1
	aW = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if aW != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if u == 1 {
		goto Y
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aY == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aZ + 16
	w = a0 + 4
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if uint32(a1) <= uint32(v) {
		t = u
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a2) <= 1 {
		v = v + 16
		w = w + 4
		goto Z
	}
	t = u
	goto h
P:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = aG
	G = 0
	goto Q
R:
	V = G
	goto S
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 16
	goto q
c:
	goto k
W:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR != aS {
		goto X
	}
	goto c
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + 16
	t = u
	goto h
l:
	if H != 0 {
		goto aa
	}
	ab = aa
ab:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+12)))
	if 19 < uint32(ac) {
		goto o
	}
	if int32(1)<<(uint(ac)%32)&937487 == 0 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ad == 1 {
		goto ac
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a8 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a9 + 16
	y = ba + 4
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if uint32(bb) <= uint32(x) {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bc) < 2 {
		x = x + 16
		y = y + 4
		goto ad
	}
r:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bd != 0 {
		goto d
	}
	z = ad
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if z&1 != 0 {
		goto ae
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bg == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh == bi {
		goto d
	}
af:
	m.StepsLeft = c - 1
	bj = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if bj != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if A == 1 {
		goto ag
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bl == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = bm + 16
	C = bn + 4
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if uint32(bo) <= uint32(B) {
		z = A
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bp) <= 1 {
		B = B + 16
		C = C + 4
		goto ah
	}
	z = A
	goto j
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a4 == 0 {
		goto m
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y == a5 {
		h = X
		goto b
	}
	aa = X
	H = Y
	goto l
aa:
	ab = H
	goto ab
i:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + 16
	goto r
d:
	goto D
ae:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be != bf {
		goto af
	}
	goto d
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + 16
	z = A
	goto j
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, r, s, v, w, x, y, z, A, t, d, B, C, e, i, j int32
	var k, D, E, l, f, F, G, g, n, o, p, H, I, q, b, h int32
	var J, K, L, N, O int32
	var P, Q int64
	u = l4
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if r != 1099 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if x != 0 {
		goto a
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	z = y | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(z)
a:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if A != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(F) <= 35 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = (0-n)&7 + n
	p = o + 36
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(H) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	if o == 0 {
		goto b
	}
	b = o
	h = 0
c:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	J = 1102
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	L = K & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P | Q<<32
	m.StepsLeft = c
	return b
h:
	if r != 1047 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s)+69)))
	if v&24 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if w == 0 {
		goto d
	}
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(O)
	m.StepsLeft = c
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(B) <= 35 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = (0-i)&7 + i
	k = j + 36
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(D) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	if j != 0 {
		b = j
		h = t
		goto c
	}
f:
	m.StepsLeft = c - 1
	E = Fn2611(m, d, 36)
	a = m.M
	c = m.StepsLeft
	l = E
l:
	if l != 0 {
		b = l
		h = t
		goto c
	}
	goto e
k:
	m.StepsLeft = c - 1
	C = Fn2612(m, d, 36)
	a = m.M
	c = m.StepsLeft
	l = C
	goto l
g:
	if q != 0 {
		b = q
		h = 0
		goto c
	}
	goto e
j:
	m.StepsLeft = c - 1
	G = Fn2612(m, f, 36)
	a = m.M
	c = m.StepsLeft
	q = G
	goto g
b:
	m.StepsLeft = c - 1
	I = Fn2611(m, f, 36)
	a = m.M
	c = m.StepsLeft
	q = I
	goto g
}
func Fn2745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, q, i, j, r, s, A, e, B, t, u, v, d, w, C, x int32
	var D, k, f, E, F, g, l, n, o, G, H, p, I, J, c, K int32
	var y, L, N, O, h, P int32
	var Q int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = l0 + z<<5
	i = *(*int32)(unsafe.Add(a, uint32(q+640)))
	if i&-268435456 != 268435456 {
		goto a
	}
	j = i & 268435455
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+276))
	if uint32(s) <= uint32(j) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+272))
	e = *(*int32)(unsafe.Add(a, uint32(A+j<<2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B&1 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		goto a
	}
	u = 12
	v = e + t<<1 + u
	d = e + u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = d + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = C & 64512
	if x != 55296 {
		goto g
	}
	if v == w {
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if D&64512 != 56320 {
		goto b
	}
	k = d + 4
h:
	if uint32(k) < uint32(v) {
		d = k
		goto f
	}
a:
	Q = *(*int64)(unsafe.Add(a, uint32(q+628)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(E) <= 23 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = (0-l)&7 + l
	o = n + 24
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(G) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	if n != 0 {
		c = n
		goto d
	}
c:
	m.StepsLeft = b - 1
	H = Fn2611(m, f, 24)
	a = m.M
	b = m.StepsLeft
	p = H
j:
	if p != 0 {
		c = p
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
e:
	O = m.G0
	h = O - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = P
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if x != 56320 {
		k = w
		goto h
	}
	goto b
d:
	K = 1036
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	N = L & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(N)
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b - 1
	F = Fn2612(m, f, 24)
	a = m.M
	b = m.StepsLeft
	p = F
	goto j
}
func Fn2799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, h, y, z, i, A, d, B, C, D, j, k, l, E int32
	var n, o, F, G, p, e, H, q, r, I, s, t, J, K, u, L int32
	var g, N, O, P, Q, R, v, S, f int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if y&1 == 0 {
		goto b
	}
c:
	i = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn2739(m, l0, d+4, 286, d+12)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 3 <= uint32(D) {
		goto d
	}
	m.G0 = d + 16
	if C == 0 {
		f = i
		goto a
	}
e:
	j = l0 + 936
	k = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if k != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	F = Fn3341(m, j, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	p = G
h:
	if p == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 271, 0, 1)
	a = m.M
	b = m.StepsLeft
g:
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	if z&64 == 0 {
		goto e
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 0
	m.StepsLeft = b - 1
	H = Fn2780(m, l0, e, l1, 1, e)
	a = m.M
	b = m.StepsLeft
	if H == e {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn3341(m, j, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		f = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	u = K
k:
	if u != 16 {
		goto l
	}
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(L)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.StepsLeft = b - 1
	O = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if O == 0 {
		f = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S | 4096
	f = 1
	goto a
f:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = (E + l) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(o)
	p = o
	goto h
j:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = q - r
	I = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	s = (I + r) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
	u = t
	goto k
l:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 266, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
}
func Fn2800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, r, s, G, V, W, X, ar, as, t, Y, H, I, Z, at, au int32
	var av, aa, aw, ax, ay, az, aA, J, f, ab, c, g, d, k, aB, l int32
	var aC, n, aD, u, aE, v, ac, w, K, ad, ae, x, L, aF, N, y int32
	var O, P, af, ag, h, i, e, o, aG, p, aH, q, aI, z, aJ, A int32
	var ah, B, Q, ai, aj, C, R, aK, S, D, T, U, ak, aL, al, am int32
	var an, E, aM, aN, ao, aO, F, aP, ap, j int32
	_, _ = aF, aK
	aq = m.G0
	r = aq - 16
	m.G0 = r
	s = l0 + 624
	G = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = s + G<<5
	W = l0 + 936
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn3341(m, W, r+15, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	az = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = aA
	f = az
	ab = ay + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (J - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return j
i:
	j = 0
	goto a
l:
	ap = 0
	m.StepsLeft = b - 1
	Fn11114(m, W, 134, ap, 1)
	a = m.M
	b = m.StepsLeft
	j = ap
	goto a
m:
	aO = m.G0
	F = aO - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = 0
	m.StepsLeft = b - 1
	aM = Fn2780(m, l0, E, l1, 1, E)
	a = m.M
	b = m.StepsLeft
	if aM == E {
		j = E
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto o
	}
	ao = 0
p:
	j = ao
	goto a
b:
	an = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 242, an, 1)
	a = m.M
	b = m.StepsLeft
	j = an
	goto a
q:
	am = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 246, am, 1)
	a = m.M
	b = m.StepsLeft
	j = am
	goto a
c:
	switch al & 255 {
	case 0, 2, 14:
		goto q
	case 1:
		goto b
	default:
		goto n
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = ar - as
	Y = t + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(H) <= uint32(Y) {
		goto l
	}
	if uint32(H) <= uint32(t) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(Z+t<<2)))
	if uint32(I) < uint32(at) {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+Y<<2)))
	if !(uint32(au) <= uint32(I)) {
		av = int32(*(*uint8)(unsafe.Add(a, uint32(s+(G+1)&3<<5))))
		al = av
		goto c
	}
r:
	aa = (G + 1) & 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s+aa<<5))))
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(aw)
	J = aa
	f = I
	ab = X
	goto j
d:
	ag = s + J<<5
	h = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	if uint32(aB) <= uint32(f) {
		goto x
	}
	v = 0
y:
	ac = d - 2
	if uint32(ac) <= uint32(v) {
		goto z
	}
	w = v
	K = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = int32(uint32(K-w)>>(uint(ad)%32)) + w
	x = ae + ad
	if uint32(d) <= uint32(x) {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	aF = base.B2i32(uint32(f) < uint32(L))
	if uint32(f) < uint32(L) {
		goto B
	}
	N = K
C:
	if uint32(f) < uint32(L) {
		goto D
	}
	y = x
E:
	if uint32(y) < uint32(N) {
		w = y
		K = N
		goto A
	}
	O = y
F:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = O
	P = O
e:
	af = P
	goto d
x:
	l = g + 1
	if uint32(d) <= uint32(l) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(f) < uint32(aC) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = l
	n = g + 2
	if uint32(d) <= uint32(n) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(f) < uint32(aD) {
		P = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k+u<<2)))
	if uint32(f) < uint32(aE) {
		P = n
		goto e
	}
	v = u
	goto y
G:
	af = g
	goto d
z:
	O = v
	goto F
B:
	N = ae
	goto C
D:
	y = w
	goto E
f:
	if af != ak {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	al = aL
	goto c
H:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(o+i<<2)))
	if uint32(aG) <= uint32(h) {
		goto L
	}
	A = 0
M:
	ah = e - 2
	if uint32(ah) <= uint32(A) {
		goto N
	}
	B = A
	Q = ah
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = int32(uint32(Q-B)>>(uint(ai)%32)) + B
	C = aj + ai
	if uint32(e) <= uint32(C) {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+C<<2)))
	aK = base.B2i32(uint32(h) < uint32(R))
	if uint32(h) < uint32(R) {
		goto P
	}
	S = Q
Q:
	if uint32(h) < uint32(R) {
		goto R
	}
	D = C
S:
	if uint32(D) < uint32(S) {
		B = D
		Q = S
		goto O
	}
	T = D
T:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = T
	U = T
g:
	ak = U
	goto f
L:
	p = i + 1
	if uint32(e) <= uint32(p) {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	if uint32(h) < uint32(aH) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	q = i + 2
	if uint32(e) <= uint32(q) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o+q<<2)))
	if uint32(h) < uint32(aI) {
		U = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o+z<<2)))
	if uint32(h) < uint32(aJ) {
		U = q
		goto g
	}
	A = z
	goto M
U:
	ak = i
	goto f
N:
	T = A
	goto T
P:
	S = aj
	goto Q
R:
	D = B
	goto S
o:
	ao = 6
	goto p
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, t, u, v, W, w, x, y, X, z, A, B, Y, Z, e int32
	var C, D, aa, E, F, o, ab, ac, i, G, H, ad, d, I, J, K int32
	var j, k, ae, af, l, p, L, N, ag, ah, ai, q, aj, f, O, P int32
	var ak, al, Q, R, g, r, am, S, an, ao, ap, aq, ar, h, as, T int32
	var at, U, s, au, n, av, aw int32
	V = m.G0
	c = V - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	u = int32(uint32(t)>>1) & 3
	if u != 2 {
		goto j
	}
k:
	w = l0 + 936
	x = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if x != 0 {
		goto l
	}
	B = 0
	m.StepsLeft = b - 1
	Y = Fn3341(m, w, c+15, B)
	a = m.M
	b = m.StepsLeft
	if Y == B {
		n = 0
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = Z
m:
	if e != 101 {
		i = e
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if C != 0 {
		goto n
	}
	o = 0
	m.StepsLeft = b - 1
	ab = Fn3341(m, w, c+15, o)
	a = m.M
	b = m.StepsLeft
	if ab == o {
		n = o
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = ac
e:
	G = base.B2i32(e == 101)
	if uint32((i-56)&255) < 16 {
		goto f
	}
	H = i & 255
	if uint32(H-73) < 6 {
		goto f
	}
	if H != 17 {
		goto o
	}
f:
	ad = m.G0
	d = ad - 32
	m.G0 = d
	I = l0 + 624
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = J << 5
	j = I + K
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((k-17)&255) <= 1 {
		goto p
	}
	m.StepsLeft = b - 1
	al = Fn3364(m, k&255)
	a = m.M
	b = m.StepsLeft
	Q = k
	R = K
	g = al
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0+R+628)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if an&1 == 0 {
		goto r
	}
g:
	if g == 536871040 {
		goto s
	}
	if g != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8432773
	m.StepsLeft = b - 1
	ap = Fn2688(m, l0, r, 171, d)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto c
	}
	h = 536870925
d:
	m.G0 = d + 32
	if h != 0 {
		U = h
		goto i
	}
	n = 0
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aw = av&249 | u<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(aw)
	m.G0 = c + 16
	m.StepsLeft = b
	return n
j:
	if l2 != 0 {
		goto t
	}
	v = 0
u:
	W = t&249 | v
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(W)
	goto k
t:
	v = 2
	goto u
l:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = x - y
	X = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = (X + y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(A)
	e = A
	goto m
n:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = C - D
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = (aa + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(F)
	i = F
	goto e
i:
	s = 0
	m.StepsLeft = b - 1
	au = Fn2807(m, l0, 10, l1, s, G, U, s, base.B2i32(e == 101), l2, s)
	a = m.M
	b = m.StepsLeft
	n = au
	goto b
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = as + T
	at = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (at - T) & 3
	U = 0
	goto i
v:
	m.StepsLeft = b - 1
	Fn10874(m, p, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l&-268435456 == 268435456 {
		goto w
	}
	q = l & -268238848
	if q != 537001984 {
		goto x
	}
	f = 2
a:
	if f != af-ae {
		goto y
	}
	O = k
z:
	P = J << 5
	ak = *(*int32)(unsafe.Add(a, uint32(I+P)+16))
	Q = O
	R = P
	g = ak
	goto q
w:
	p = l & 268435455
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+276))
	if uint32(N) <= uint32(p) {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L)+272))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+p<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ai
	goto a
A:
	f = 3
	goto a
x:
	if q == 536936448 {
		f = 1
		goto a
	}
	if q != 536870912 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l&65535*12)+uint32(_consts[31])))
	f = aj
	goto a
y:
	O = 126
	goto z
c:
	h = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8482065
	m.StepsLeft = b - 1
	ar = Fn2688(m, l0, r, 171, d+16)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		h = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aq = Fn2679(m, l0, g, r, G, Q&255)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto c
	}
	h = g
	goto d
r:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(S)+33)))
	if ao&64 == 0 {
		goto h
	}
	goto g
	goto g
}
func Fn2925(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, h, y, z, i, A, d, B, C, D, j, k, l, E int32
	var n, o, F, G, p, e, H, q, r, I, s, t, J, K, u, L int32
	var g, N, O, P, Q, R, v, S, f int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if y&1 == 0 {
		goto b
	}
c:
	i = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn2739(m, l0, d+4, 286, d+12)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 3 <= uint32(D) {
		goto d
	}
	m.G0 = d + 16
	if C == 0 {
		f = i
		goto a
	}
e:
	j = l0 + 936
	k = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if k != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	F = Fn3359(m, j, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	p = G
h:
	if p == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 271, 0, 1)
	a = m.M
	b = m.StepsLeft
g:
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	if z&64 == 0 {
		goto e
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 0
	m.StepsLeft = b - 1
	H = Fn2906(m, l0, e, l1, 1, e)
	a = m.M
	b = m.StepsLeft
	if H == e {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn3359(m, j, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		f = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	u = K
k:
	if u != 16 {
		goto l
	}
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(L)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.StepsLeft = b - 1
	O = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if O == 0 {
		f = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S | 4096
	f = 1
	goto a
f:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = (E + l) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(o)
	p = o
	goto h
j:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = q - r
	I = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	s = (I + r) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
	u = t
	goto k
l:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 266, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
}
func Fn2926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, r, s, G, V, W, X, ar, as, t, Y, H, I, Z, at, au int32
	var av, aa, aw, ax, ay, az, aA, J, f, ab, c, g, d, k, aB, l int32
	var aC, n, aD, u, aE, v, ac, w, K, ad, ae, x, L, aF, N, y int32
	var O, P, af, ag, h, i, e, o, aG, p, aH, q, aI, z, aJ, A int32
	var ah, B, Q, ai, aj, C, R, aK, S, D, T, U, ak, aL, al, am int32
	var an, E, aM, aN, ao, aO, F, aP, ap, j int32
	_, _ = aF, aK
	aq = m.G0
	r = aq - 16
	m.G0 = r
	s = l0 + 624
	G = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = s + G<<5
	W = l0 + 936
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn3359(m, W, r+15, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	az = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = aA
	f = az
	ab = ay + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (J - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return j
i:
	j = 0
	goto a
l:
	ap = 0
	m.StepsLeft = b - 1
	Fn11114(m, W, 134, ap, 1)
	a = m.M
	b = m.StepsLeft
	j = ap
	goto a
m:
	aO = m.G0
	F = aO - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = 0
	m.StepsLeft = b - 1
	aM = Fn2906(m, l0, E, l1, 1, E)
	a = m.M
	b = m.StepsLeft
	if aM == E {
		j = E
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto o
	}
	ao = 0
p:
	j = ao
	goto a
b:
	an = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 242, an, 1)
	a = m.M
	b = m.StepsLeft
	j = an
	goto a
q:
	am = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 246, am, 1)
	a = m.M
	b = m.StepsLeft
	j = am
	goto a
c:
	switch al & 255 {
	case 0, 2, 14:
		goto q
	case 1:
		goto b
	default:
		goto n
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = ar - as
	Y = t + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(H) <= uint32(Y) {
		goto l
	}
	if uint32(H) <= uint32(t) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(Z+t<<2)))
	if uint32(I) < uint32(at) {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+Y<<2)))
	if !(uint32(au) <= uint32(I)) {
		av = int32(*(*uint8)(unsafe.Add(a, uint32(s+(G+1)&3<<5))))
		al = av
		goto c
	}
r:
	aa = (G + 1) & 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s+aa<<5))))
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(aw)
	J = aa
	f = I
	ab = X
	goto j
d:
	ag = s + J<<5
	h = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	if uint32(aB) <= uint32(f) {
		goto x
	}
	v = 0
y:
	ac = d - 2
	if uint32(ac) <= uint32(v) {
		goto z
	}
	w = v
	K = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = int32(uint32(K-w)>>(uint(ad)%32)) + w
	x = ae + ad
	if uint32(d) <= uint32(x) {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	aF = base.B2i32(uint32(f) < uint32(L))
	if uint32(f) < uint32(L) {
		goto B
	}
	N = K
C:
	if uint32(f) < uint32(L) {
		goto D
	}
	y = x
E:
	if uint32(y) < uint32(N) {
		w = y
		K = N
		goto A
	}
	O = y
F:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = O
	P = O
e:
	af = P
	goto d
x:
	l = g + 1
	if uint32(d) <= uint32(l) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(f) < uint32(aC) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = l
	n = g + 2
	if uint32(d) <= uint32(n) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(f) < uint32(aD) {
		P = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k+u<<2)))
	if uint32(f) < uint32(aE) {
		P = n
		goto e
	}
	v = u
	goto y
G:
	af = g
	goto d
z:
	O = v
	goto F
B:
	N = ae
	goto C
D:
	y = w
	goto E
f:
	if af != ak {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	al = aL
	goto c
H:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(o+i<<2)))
	if uint32(aG) <= uint32(h) {
		goto L
	}
	A = 0
M:
	ah = e - 2
	if uint32(ah) <= uint32(A) {
		goto N
	}
	B = A
	Q = ah
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = int32(uint32(Q-B)>>(uint(ai)%32)) + B
	C = aj + ai
	if uint32(e) <= uint32(C) {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+C<<2)))
	aK = base.B2i32(uint32(h) < uint32(R))
	if uint32(h) < uint32(R) {
		goto P
	}
	S = Q
Q:
	if uint32(h) < uint32(R) {
		goto R
	}
	D = C
S:
	if uint32(D) < uint32(S) {
		B = D
		Q = S
		goto O
	}
	T = D
T:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = T
	U = T
g:
	ak = U
	goto f
L:
	p = i + 1
	if uint32(e) <= uint32(p) {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	if uint32(h) < uint32(aH) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	q = i + 2
	if uint32(e) <= uint32(q) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o+q<<2)))
	if uint32(h) < uint32(aI) {
		U = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o+z<<2)))
	if uint32(h) < uint32(aJ) {
		U = q
		goto g
	}
	A = z
	goto M
U:
	ak = i
	goto f
N:
	T = A
	goto T
P:
	S = aj
	goto Q
R:
	D = B
	goto S
o:
	ao = 6
	goto p
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, t, u, v, W, w, x, y, X, z, A, B, Y, Z, e int32
	var C, D, aa, E, F, o, ab, ac, i, G, H, ad, d, I, J, K int32
	var j, k, ae, af, l, p, L, N, ag, ah, ai, q, aj, f, O, P int32
	var ak, al, Q, R, g, r, am, S, an, ao, ap, aq, ar, h, as, T int32
	var at, U, s, au, n, av, aw int32
	V = m.G0
	c = V - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	u = int32(uint32(t)>>1) & 3
	if u != 2 {
		goto j
	}
k:
	w = l0 + 936
	x = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if x != 0 {
		goto l
	}
	B = 0
	m.StepsLeft = b - 1
	Y = Fn3359(m, w, c+15, B)
	a = m.M
	b = m.StepsLeft
	if Y == B {
		n = 0
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = Z
m:
	if e != 101 {
		i = e
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if C != 0 {
		goto n
	}
	o = 0
	m.StepsLeft = b - 1
	ab = Fn3359(m, w, c+15, o)
	a = m.M
	b = m.StepsLeft
	if ab == o {
		n = o
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = ac
e:
	G = base.B2i32(e == 101)
	if uint32((i-56)&255) < 16 {
		goto f
	}
	H = i & 255
	if uint32(H-73) < 6 {
		goto f
	}
	if H != 17 {
		goto o
	}
f:
	ad = m.G0
	d = ad - 32
	m.G0 = d
	I = l0 + 624
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = J << 5
	j = I + K
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((k-17)&255) <= 1 {
		goto p
	}
	m.StepsLeft = b - 1
	al = Fn3364(m, k&255)
	a = m.M
	b = m.StepsLeft
	Q = k
	R = K
	g = al
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0+R+628)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if an&1 == 0 {
		goto r
	}
g:
	if g == 536871040 {
		goto s
	}
	if g != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8432773
	m.StepsLeft = b - 1
	ap = Fn2688(m, l0, r, 171, d)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto c
	}
	h = 536870925
d:
	m.G0 = d + 32
	if h != 0 {
		U = h
		goto i
	}
	n = 0
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aw = av&249 | u<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(aw)
	m.G0 = c + 16
	m.StepsLeft = b
	return n
j:
	if l2 != 0 {
		goto t
	}
	v = 0
u:
	W = t&249 | v
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(W)
	goto k
t:
	v = 2
	goto u
l:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = x - y
	X = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = (X + y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(A)
	e = A
	goto m
n:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = C - D
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = (aa + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(F)
	i = F
	goto e
i:
	s = 0
	m.StepsLeft = b - 1
	au = Fn2931(m, l0, 10, l1, s, G, U, s, base.B2i32(e == 101), l2, s)
	a = m.M
	b = m.StepsLeft
	n = au
	goto b
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = as + T
	at = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (at - T) & 3
	U = 0
	goto i
v:
	m.StepsLeft = b - 1
	Fn10874(m, p, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l&-268435456 == 268435456 {
		goto w
	}
	q = l & -268238848
	if q != 537001984 {
		goto x
	}
	f = 2
a:
	if f != af-ae {
		goto y
	}
	O = k
z:
	P = J << 5
	ak = *(*int32)(unsafe.Add(a, uint32(I+P)+16))
	Q = O
	R = P
	g = ak
	goto q
w:
	p = l & 268435455
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+276))
	if uint32(N) <= uint32(p) {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L)+272))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+p<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ai
	goto a
A:
	f = 3
	goto a
x:
	if q == 536936448 {
		f = 1
		goto a
	}
	if q != 536870912 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l&65535*12)+uint32(_consts[31])))
	f = aj
	goto a
y:
	O = 126
	goto z
c:
	h = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8482065
	m.StepsLeft = b - 1
	ar = Fn2688(m, l0, r, 171, d+16)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		h = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aq = Fn2679(m, l0, g, r, G, Q&255)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto c
	}
	h = g
	goto d
r:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(S)+33)))
	if ao&64 == 0 {
		goto h
	}
	goto g
	goto g
}
func Fn3102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, f, g, n, h, x, y, z, o, A, B, C, i, D int32
	var d, e, p, E, F, G, q, H, I, r, J, K, s, L, t, j int32
	var u, N, O, P, v, Q, R, S, k, T, U, V int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto b
	}
	c = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == f {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = g + 1
	if n < 0 {
		goto a
	}
	h = l1 + 12
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == x {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = 177
	*(*uint8)(unsafe.Add(a, uint32(A+g))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	i = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(D) < uint32(i) {
		goto g
	}
h:
	if uint32(c) < uint32(f) {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = j + 1
	if u < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == N {
		goto k
	}
	v = u
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = 226
	*(*uint8)(unsafe.Add(a, uint32(Q+j))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	k = S - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = k
	T = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(T) < uint32(k) {
		goto m
	}
n:
	m.StepsLeft = b
	return 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(l)+52))
	c = w
	goto c
d:
	m.StepsLeft = b
	return 1
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+74)) = uint8(V)
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	y = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		o = z + 1
		goto f
	}
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = i
	goto h
i:
	d = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = e + 4
	if p < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(E-e) <= 3 {
		goto p
	}
	q = p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 178
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(I)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(J) < uint32(r) {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = K + e
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(d)
	L = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(L)
	t = d + 1
	if f != t {
		d = t
		goto o
	}
	goto j
p:
	m.StepsLeft = b - 1
	F = Fn11124(m, h, 4, 128)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		q = G + 4
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = r
	goto s
k:
	m.StepsLeft = b - 1
	O = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		v = P + 1
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = k
	goto n
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, f, n, J, an, ao, r, A, ap, aq, ar, B, K, k, as, c int32
	var at, au, s, C, av, aw, ax, ay, az, aA, aB, L, aC, N, o, O int32
	var aD, P, t, aE, aF, aG, aH, aI, aJ, aK, aL, u, aM, v, Q, aN int32
	var aO, aP, aQ, aR, aS, R, aT, S, aU, g, aV, aW, aX, T, U, aY int32
	var aZ, a0, V, W, a1, X, D, E, a2, d, a3, a4, w, F, a5, a6 int32
	var a7, a8, a9, ba, bb, Y, bc, Z, p, aa, bd, ab, x, be, bf, bg int32
	var bh, bi, bj, bk, bl, y, bm, z, ac, bn, bo, bp, bq, br, bs, ad int32
	var bt, ae, bu, h, bv, G, af, ag, e, bw, bx, H, by, I, bz, bA int32
	var bB, bC, bD, l, bE, bF, bG, bH, bI, ah, q, i, ai, bJ, bK, bL int32
	var aj, bM, bN, ak, al, bO, bP, bQ, j int32
	am = m.G0
	f = am - 16
	m.G0 = f
	n = 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if an&n != 0 {
		j = n
		goto e
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(J)+33)))
	if ao&64 != 0 {
		j = n
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
		j = n
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if A == 0 {
		j = n
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ap == l0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	X = A << 2
	D = a1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+60))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+69)))
	if a4&24 != 0 {
		goto m
	}
	w = a3
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if F == a6 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2725(m, d+4, F, w)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if a7 == 1 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(bb) < 2 {
		goto a
	}
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y != 0 {
		goto q
	}
	Z = bc
r:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	if int32(1)<<(uint(p)%32)&17416 != 0 {
		goto s
	}
	aa = 0
t:
	if aa != 0 {
		goto a
	}
	if 2 <= uint32(p) {
		goto u
	}
v:
	h = 0
b:
	*(*uint8)(unsafe.Add(a, uint32(f+6))) = uint8(h)
	m.G0 = d + 32
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if bv == 1 {
		goto w
	}
x:
	ak = 4
	al = X - ak
	if al != 0 {
		X = al
		D = D + ak
		goto l
	}
	j = 1
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
f:
	j = 0
	goto e
k:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	B = ar
	K = A << 2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	as = m.G0
	c = as - 32
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(k)+60))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+69)))
	if au&24 != 0 {
		goto z
	}
	s = at
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if C == aw {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2725(m, c+4, C, s)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ax == 1 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(aB) < 2 {
		goto c
	}
C:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto D
	}
	N = aC
E:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	if int32(1)<<(uint(o)%32)&17416 != 0 {
		goto F
	}
	O = 0
G:
	if O != 0 {
		goto c
	}
	if 2 <= uint32(o) {
		goto H
	}
I:
	g = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(f+7))) = uint8(g)
	m.G0 = c + 32
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if aV == 1 {
		goto J
	}
K:
	V = 4
	W = K - V
	if W != 0 {
		B = B + V
		K = W
		goto y
	}
	j = 1
	goto e
z:
	s = 0
	goto A
L:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if t&257 != 1 {
		u = t
		goto g
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P)+33)))
	if aE&64 != 0 {
		u = t
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aF != aG {
		u = t
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn3225(m, c+4, aH+304, s)
	a = m.M
	b = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI != 0 {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	u = aL
g:
	if u&4 == 0 {
		goto O
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if aM == 0 {
		goto L
	}
	v = 1
	Q = l1 + 60
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if Q == aN {
		g = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn2618(m, c+4, Q, s)
	a = m.M
	b = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aO == 1 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aQ == 0 {
		g = v
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(aS) < 2 {
		g = v
		goto d
	}
Q:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		goto R
	}
	S = aT
S:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	g = base.B2i32(1 < uint32(aU))
	goto d
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if ay != 0 {
		goto C
	}
	goto c
D:
	N = L
	goto E
F:
	O = base.B2i32(uint32(o) <= 14)
	goto G
H:
	if o == 15 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(o == 13)&base.B2i32(C == aD) != 0 {
		goto c
	}
	goto I
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aJ) < 5 {
		g = 0
		goto d
	}
	goto N
O:
	g = 1
	goto d
P:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aP != 0 {
		goto Q
	}
	g = v
	goto d
R:
	S = R
	goto S
J:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+60))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(k)+68)))
	if aX&6144 != 0 {
		goto T
	}
	T = aW
U:
	U = 14
	m.StepsLeft = b - 1
	aY = Fn3158(m, l1, T, l2, U, -1, f+U, f+8)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto f
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+88)))
	a0 = aZ | 4
	*(*uint16)(unsafe.Add(a, uint32(k)+88)) = uint16(a0)
	goto K
T:
	T = 0
	goto U
V:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+73)) = uint8(bQ)
	goto f
m:
	w = 0
	goto n
W:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if x&257 != 1 {
		y = x
		goto h
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if be&64 != 0 {
		y = x
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if bf != bg {
		y = x
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn3225(m, d+4, bh+304, w)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bi != 0 {
		goto X
	}
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	y = bl
h:
	if y&4 == 0 {
		goto Z
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if bm == 0 {
		goto W
	}
	z = 1
	ac = l1 + 60
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ac == bn {
		h = z
		goto b
	}
	m.StepsLeft = b - 1
	Fn2618(m, d+4, ac, w)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bo == 1 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bq == 0 {
		h = z
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bs) < 2 {
		h = z
		goto b
	}
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != 0 {
		goto ac
	}
	ae = bt
ad:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	h = base.B2i32(1 < uint32(bu))
	goto b
o:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if a8 != 0 {
		goto p
	}
	goto a
q:
	Z = Y
	goto r
s:
	aa = base.B2i32(uint32(p) <= 14)
	goto t
u:
	if p == 15 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(p == 13)&base.B2i32(F == bd) != 0 {
		goto a
	}
	goto v
X:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bj) < 5 {
		h = 0
		goto b
	}
	goto Y
Z:
	h = 1
	goto b
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bp != 0 {
		goto ab
	}
	h = z
	goto b
ac:
	ae = ad
	goto ad
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if af == 0 {
		goto ae
	}
	i = af
af:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ai == bJ {
		goto ag
	}
	aj = ai
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bM+aj<<2))) = E
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bN + 1
	goto x
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = ag + 560
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if H == 0 {
		goto ai
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(bI+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = H - 1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	q = ah
i:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = q
	if q == 0 {
		goto f
	}
	i = q
	goto af
ai:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bz) < uint32(I) {
		goto aj
	}
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(bB) < uint32(I) {
		goto al
	}
am:
	m.StepsLeft = b - 1
	l = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		*(*int64)(unsafe.Add(a, uint32(l)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(l))) = l + 12
		bE = *(*int32)(unsafe.Add(a, uint32(e)))
		bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(bE+bF<<2))) = l
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG + 1
		q = l
		goto i
	}
j:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+73)) = uint8(bH)
	q = 0
	goto i
aj:
	m.StepsLeft = b - 1
	bA = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto j
	}
	goto ak
al:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	bD = Fn2953(m, ag+700, I-bC)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto j
	}
	goto am
ag:
	m.StepsLeft = b - 1
	bK = Fn11123(m, i, 1, 32)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = bL
	goto ah
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, A, n, bD, aE, aF, i, bE, B, O, C, bF, o, p, bG, D int32
	var q, aG, r, bH, bI, c, s, P, bJ, e, g, bK, aH, aI, t, aJ int32
	var E, aK, Q, aL, R, aM, aN, S, bL, bM, aO, T, aP, U, V, aQ int32
	var aR, bN, j, W, X, Y, Z, aS, aT, aa, bO, aU, aV, aW, aX, u int32
	var bP, bQ, aY, aZ, a0, bR, a1, a2, ab, ac, a3, bS, a4, ad, ae, af int32
	var a5, a6, ag, F, v, bT, a7, w, ah, a8, bU, bV, d, x, ai, bW int32
	var f, h, bX, a9, ba, y, bb, G, bc, aj, bd, ak, be, bf, al, bY int32
	var bZ, bg, am, bh, an, ao, bi, bj, b0, k, ap, aq, ar, as, bk, bl int32
	var at, b1, bm, bn, bo, bp, z, b2, b3, bq, br, bs, b4, bt, bu, au int32
	var av, bv, b5, bw, aw, ax, ay, bx, by, az, bz, l int32
	var bA, b6, b7, b8, aA, aB, b9, ca, H, I, cb, J, bB, cc, cd, ce int64
	var aC, aD, cf, cg, K, L, ch, N int64
	bC = m.G0
	A = bC - 32
	m.G0 = A
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if bD != 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		goto p
	}
	w = n + 20
	ah = a7<<4 - 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 4
	bU = *(*int32)(unsafe.Add(a, uint32(w-a8)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = A + a8
	x = *(*int32)(unsafe.Add(a, uint32(w-12)))
	ai = 0
	bW = m.G0
	f = bW - 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bX != 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = bn << 4
	if bn != 0 {
		goto s
	}
t:
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(b4)
	bt = bo + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bt
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
g:
	by = 0
	m.StepsLeft = b - 1
	az = Fn2726(m, l0, l1, d, x, bV, bU, by)
	a = m.M
	b = m.StepsLeft
	if az == by {
		l = az
		goto a
	}
	bz = 16
	if ah != 0 {
		w = w + bz
		ah = ah - bz
		goto q
	}
	l = az
a:
	m.G0 = A + 32
	m.StepsLeft = b
	return l
o:
	aE = 1
	aF = 0
	i = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i != 0 {
		goto u
	}
	B = aF
v:
	O = i + B<<2
	C = O + B<<4
	if i == 0 {
		D = aF
		q = O
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(bF) {
		goto w
	}
	o = B<<2 + i + 16
	p = i + 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(o) {
		D = p
		q = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bG) <= 1 {
		o = o + 16
		p = p + 4
		goto x
	}
	D = p
	q = o
b:
	if q == C {
		l = aE
		goto a
	}
	aG = D
	r = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	c = A + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	P = 0
	bJ = m.G0
	e = bJ - 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if bK != 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = aV << 4
	if aV != 0 {
		goto A
	}
B:
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bR)
	a1 = aW + g + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
h:
	a6 = 0
	m.StepsLeft = b - 1
	ag = Fn2726(m, l0, l1, c, s, bI, bH, a6)
	a = m.M
	b = m.StepsLeft
	if ag == a6 {
		l = ag
		goto a
	}
	F = aG + 4
	v = r + 16
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(v) {
		goto D
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bT) < 2 {
		F = F + 4
		v = v + 16
		goto C
	}
D:
	if v != C {
		aG = F
		r = v
		goto y
	}
	l = ag
	goto a
u:
	B = aE << (uint(32-bE) % 32)
	goto v
w:
	D = i
	q = O
	goto b
c:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	goto h
d:
	ab = base.I32_wrap_i64(int64(uint64(J) >> 32))
	ac = base.I32_wrap_i64(J)
	if ac == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1 < uint32(bS) {
		goto F
	}
	a4 = 0
G:
	ad = ac
	ae = ab
	af = a4
	goto c
z:
	aH = -2
	aI = s * -1640531527
	if uint32(aI) <= 1 {
		goto H
	}
	t = aI & aH
I:
	aJ = 0
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E == aJ {
		ad = P
		ae = P
		af = aJ
		goto c
	}
	bA = *(*int64)(unsafe.Add(a, uint32(g)))
	aK = base.I32_wrap_i64(bA) & 255
	Q = int32(uint32(t) >> (uint(aK) % 32))
	aL = 2
	R = E + Q<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	aM = 32 - aK
	aN = E + int32(1)<<(uint(aM)%32)<<(uint(aL)%32) + Q<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto J
	}
	if S&-2 != t {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if s != bL {
		goto i
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	J = b7
	goto d
H:
	t = aH
	goto I
J:
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	J = b6
	goto d
i:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bM)
	aO = -1
	b8 = *(*int64)(unsafe.Add(a, uint32(e)))
	T = E
	aP = Q
	U = 1
	V = S
	aQ = R
	aR = P
	aA = bA
	aB = b8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR != 0 {
		j = T
		W = e
		H = aA
		I = aB
		X = 1
		goto j
	}
	if V == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V | 1
	ca = *(*int64)(unsafe.Add(a, uint32(g)))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = bN
	W = e + 8
	H = ca
	I = aB
	X = 0
j:
	Y = (aP + U) & int32(int64(aO<<(uint(aM)%32))^int64(aO))
	Z = j + Y<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	if j != 0 {
		goto M
	}
	aS = 0
N:
	aT = j + aS<<2 + Y<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto O
	}
	aU = W
P:
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	cb = *(*int64)(unsafe.Add(a, uint32(aU)))
	J = cb
	goto d
L:
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j = T
	W = e
	H = aA
	I = b9
	X = 1
	goto j
M:
	aS = int32(1) << (uint(32-base.I32_wrap_i64(H)&255) % 32)
	goto N
k:
	T = j
	aP = Y
	U = U + 1
	V = aa
	aQ = Z
	aR = X
	aA = H
	aB = I
	goto K
O:
	if aa&-2 != t {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if s != bO {
		goto k
	}
	aU = e + 8
	goto P
A:
	aX = aW
	u = g + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP == s {
		goto R
	}
	aZ = 16
	a0 = aX - aZ
	if a0 != 0 {
		aX = a0
		u = u + aZ
		goto Q
	}
	goto B
R:
	bQ = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	goto h
E:
	a3 = 0
	ad = a3
	ae = ab
	af = a3
	goto c
F:
	a4 = ac
	goto G
p:
	l = 1
	goto a
e:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	goto g
f:
	au = base.I32_wrap_i64(int64(uint64(N) >> 32))
	av = base.I32_wrap_i64(N)
	if av == 0 {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1 < uint32(b5) {
		goto T
	}
	bw = 0
U:
	aw = av
	ax = au
	ay = bw
	goto e
r:
	a9 = -2
	ba = x * -1640531527
	if uint32(ba) <= 1 {
		goto V
	}
	y = ba & a9
W:
	bb = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G == bb {
		aw = ai
		ax = ai
		ay = bb
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(h)))
	bc = base.I32_wrap_i64(bB) & 255
	aj = int32(uint32(y) >> (uint(bc) % 32))
	bd = 2
	ak = G + aj<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	be = 32 - bc
	bf = G + int32(1)<<(uint(be)%32)<<(uint(bd)%32) + aj<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bf
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto X
	}
	if al&-2 != y {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if x != bY {
		goto l
	}
	cd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	N = cd
	goto f
V:
	y = a9
	goto W
X:
	cc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	N = cc
	goto f
l:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bZ)
	bg = -1
	ce = *(*int64)(unsafe.Add(a, uint32(f)))
	am = G
	bh = aj
	an = 1
	ao = al
	bi = ak
	bj = ai
	aC = bB
	aD = ce
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		k = am
		ap = f
		K = aC
		L = aD
		aq = 1
		goto m
	}
	if ao == 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao | 1
	cg = *(*int64)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = b0
	ap = f + 8
	K = cg
	L = aD
	aq = 0
m:
	ar = (bh + an) & int32(int64(bg<<(uint(be)%32))^int64(bg))
	as = k + ar<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	if k != 0 {
		goto aa
	}
	bk = 0
ab:
	bl = k + bk<<2 + ar<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto ac
	}
	bm = ap
ad:
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	ch = *(*int64)(unsafe.Add(a, uint32(bm)))
	N = ch
	goto f
Z:
	cf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	k = am
	ap = f
	K = aC
	L = cf
	aq = 1
	goto m
aa:
	bk = int32(1) << (uint(32-base.I32_wrap_i64(K)&255) % 32)
	goto ab
n:
	am = k
	bh = ar
	an = an + 1
	ao = at
	bi = as
	bj = aq
	aC = K
	aD = L
	goto Y
ac:
	if at&-2 != y {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if x != b1 {
		goto n
	}
	bm = f + 8
	goto ad
s:
	bp = bo
	z = h + 8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b2 == x {
		goto af
	}
	br = 16
	bs = bp - br
	if bs != 0 {
		bp = bs
		z = z + br
		goto ae
	}
	goto t
af:
	b3 = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	goto g
S:
	bv = 0
	aw = bv
	ax = au
	ay = bv
	goto e
T:
	bw = av
	goto U
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, q, g, aH, aI, h, R, r, S, T, U, V, W, aJ, X, Y int32
	var Z, aa, s, t, ab, ac, aK, ad, ae, u, af, aL, aM, aN, aO, aP int32
	var aQ, b, ag, v, w, aR, d, e, aS, j, ah, k, ai, x, aj, y int32
	var ak, al, z, aT, aU, am, A, an, B, C, ao, ap, aV, f, D, E int32
	var F, G, aq, ar, H, aW, as, at, au, av, i, aX, aY, aw, ax, ay int32
	var aZ, az, aA, I, J, aB, a0, aC, K, L, N, aD, aE, O, a1, l int32
	var aF, a2, a3, a4, P, Q, a5, a6, n, o, a7, p int64
	aG = m.G0
	q = aG - 32
	m.G0 = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aI == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	r = int32(base.Ui32(int32(2107560900)) >> (uint(R) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(h+r<<2)))
	if S == 0 {
		goto a
	}
	T = 32 - R
	if h != 0 {
		goto l
	}
	U = 0
m:
	V = h + U<<2
	if S&-2 == 2107560900 {
		goto n
	}
o:
	X = -1
	Y = int32(int64(X<<(uint(T)%32)) ^ int64(X))
	Z = Y & (r + 1)
	aa = *(*int32)(unsafe.Add(a, uint32(h+Z<<2)))
	if aa == 0 {
		goto a
	}
	s = 2
	t = Z
	ab = aa
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ab&-2 == 2107560900 {
		goto q
	}
r:
	ad = (s + t) & Y
	ae = *(*int32)(unsafe.Add(a, uint32(h+ad<<2)))
	if ae != 0 {
		s = s + 1
		t = ad
		ab = ae
		goto p
	}
a:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if aO&16 != 0 {
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	if aP&7 == 3 {
		goto b
	}
	l = 1
c:
	m.G0 = q + 32
	m.StepsLeft = c
	return l
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aQ == 0 {
		goto s
	}
	b = q + 4
	ag = l0 + 60
	v = 536871021
	w = 0
	aR = m.G0
	d = aR - 16
	e = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if aS != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = at << 4
	if at != 0 {
		goto u
	}
v:
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aZ)
	az = au + e + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
f:
	aE = 0
	m.StepsLeft = c - 1
	O = Fn2726(m, ag, l0, b, 536871021, 3, -1, aE)
	a = m.M
	c = m.StepsLeft
	if O == aE {
		l = O
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a1 | 131072
	l = O
	goto c
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if aH&2 != 0 {
		goto b
	}
	l = 1
	goto c
l:
	U = int32(1) << (uint(T) % 32)
	goto m
g:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+af<<3-8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aN) <= uint32(aM) {
		goto b
	}
	goto a
n:
	W = V + r*84
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == 536871021 {
		u = W
		goto g
	}
	goto o
q:
	ac = V + t*84
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aK == 536871021 {
		u = ac
		goto g
	}
	goto r
d:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	goto f
e:
	I = base.I32_wrap_i64(int64(uint64(p) >> 32))
	J = base.I32_wrap_i64(p)
	if J == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1 < uint32(a0) {
		goto x
	}
	aC = 0
y:
	K = J
	L = I
	N = aC
	goto d
t:
	j = 2107560900
	ah = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == ah {
		K = w
		L = w
		N = ah
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	ai = base.I32_wrap_i64(aF) & 255
	x = int32(uint32(j) >> (uint(ai) % 32))
	aj = 2
	y = k + x<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	ak = 32 - ai
	al = k + int32(1)<<(uint(ak)%32)<<(uint(aj)%32) + x<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto z
	}
	if z&-2 != j {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if v != aT {
		goto h
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = a3
	goto e
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = a2
	goto e
h:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	am = -1
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	A = k
	an = x
	B = 1
	C = z
	ao = y
	ap = w
	P = aF
	Q = a4
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ap != 0 {
		f = A
		D = d
		n = P
		o = Q
		E = 1
		goto i
	}
	if C == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = C | 1
	a6 = *(*int64)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = aV
	D = d + 8
	n = a6
	o = Q
	E = 0
i:
	F = (an + B) & int32(int64(am<<(uint(ak)%32))^int64(am))
	G = f + F<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if f != 0 {
		goto C
	}
	aq = 0
D:
	ar = f + aq<<2 + F<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto E
	}
	as = D
F:
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(as)))
	p = a7
	goto e
B:
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	f = A
	D = d
	n = P
	o = a5
	E = 1
	goto i
C:
	aq = int32(1) << (uint(32-base.I32_wrap_i64(n)&255) % 32)
	goto D
j:
	A = f
	an = F
	B = B + 1
	C = H
	ao = G
	ap = E
	P = n
	Q = o
	goto A
E:
	if H&-2 != j {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v != aW {
		goto j
	}
	as = d + 8
	goto F
u:
	av = au
	i = e + 8
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == v {
		goto H
	}
	ax = 16
	ay = av - ax
	if ay != 0 {
		av = ay
		i = i + ax
		goto G
	}
	goto v
H:
	aY = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto f
w:
	aB = 0
	K = aB
	L = I
	N = aB
	goto d
x:
	aC = J
	goto y
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, q, i, aH, aI, g, R, r, S, T, U, V, W, aJ, X, Y int32
	var Z, aa, s, t, ab, ac, aK, ad, ae, u, af, aL, aM, aN, aO, aP int32
	var b, ag, v, w, aQ, d, e, aR, j, ah, k, ai, x, aj, y, ak int32
	var al, z, aS, aT, am, A, an, B, C, ao, ap, aU, f, D, E, F int32
	var G, aq, ar, H, aV, as, at, au, av, h, aW, aX, aw, ax, ay, aY int32
	var az, aA, I, J, aB, aZ, aC, K, L, N, aD, aE, O, a0, l int32
	var aF, a1, a2, a3, P, Q, a4, a5, n, o, a6, p int64
	aG = m.G0
	q = aG - 32
	m.G0 = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aI == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	r = int32(base.Ui32(int32(79752416)) >> (uint(R) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	if S == 0 {
		goto a
	}
	T = 32 - R
	if g != 0 {
		goto l
	}
	U = 0
m:
	V = g + U<<2
	if S&-2 == 79752416 {
		goto n
	}
o:
	X = -1
	Y = int32(int64(X<<(uint(T)%32)) ^ int64(X))
	Z = Y & (r + 1)
	aa = *(*int32)(unsafe.Add(a, uint32(g+Z<<2)))
	if aa == 0 {
		goto a
	}
	s = 2
	t = Z
	ab = aa
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ab&-2 == 79752416 {
		goto q
	}
r:
	ad = (s + t) & Y
	ae = *(*int32)(unsafe.Add(a, uint32(g+ad<<2)))
	if ae != 0 {
		s = s + 1
		t = ad
		ab = ae
		goto p
	}
a:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if aO&16 != 0 {
		goto b
	}
	l = 1
c:
	m.G0 = q + 32
	m.StepsLeft = c
	return l
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aP == 0 {
		goto s
	}
	b = q + 4
	ag = l0 + 60
	v = 536871017
	w = 0
	aQ = m.G0
	d = aQ - 16
	e = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if aR != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = at << 4
	if at != 0 {
		goto u
	}
v:
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aY)
	az = au + e + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
f:
	aE = 0
	m.StepsLeft = c - 1
	O = Fn2726(m, ag, l0, b, 536871017, 3, -1, aE)
	a = m.M
	c = m.StepsLeft
	if O == aE {
		l = O
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a0 | 536870912
	l = O
	goto c
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if aH&32 != 0 {
		goto b
	}
	l = 1
	goto c
l:
	U = int32(1) << (uint(T) % 32)
	goto m
g:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+af<<3-8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aN) <= uint32(aM) {
		goto b
	}
	goto a
n:
	W = V + r*84
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == 536871017 {
		u = W
		goto g
	}
	goto o
q:
	ac = V + t*84
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aK == 536871017 {
		u = ac
		goto g
	}
	goto r
d:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	goto f
e:
	I = base.I32_wrap_i64(int64(uint64(p) >> 32))
	J = base.I32_wrap_i64(p)
	if J == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1 < uint32(aZ) {
		goto x
	}
	aC = 0
y:
	K = J
	L = I
	N = aC
	goto d
t:
	j = 79752416
	ah = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == ah {
		K = w
		L = w
		N = ah
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	ai = base.I32_wrap_i64(aF) & 255
	x = int32(uint32(j) >> (uint(ai) % 32))
	aj = 2
	y = k + x<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	ak = 32 - ai
	al = k + int32(1)<<(uint(ak)%32)<<(uint(aj)%32) + x<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto z
	}
	if z&-2 != j {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	if v != aS {
		goto h
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = a2
	goto e
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = a1
	goto e
h:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aT)
	am = -1
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	A = k
	an = x
	B = 1
	C = z
	ao = y
	ap = w
	P = aF
	Q = a3
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ap != 0 {
		f = A
		D = d
		n = P
		o = Q
		E = 1
		goto i
	}
	if C == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = C | 1
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = aU
	D = d + 8
	n = a5
	o = Q
	E = 0
i:
	F = (an + B) & int32(int64(am<<(uint(ak)%32))^int64(am))
	G = f + F<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if f != 0 {
		goto C
	}
	aq = 0
D:
	ar = f + aq<<2 + F<<4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto E
	}
	as = D
F:
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(as)))
	p = a6
	goto e
B:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	f = A
	D = d
	n = P
	o = a4
	E = 1
	goto i
C:
	aq = int32(1) << (uint(32-base.I32_wrap_i64(n)&255) % 32)
	goto D
j:
	A = f
	an = F
	B = B + 1
	C = H
	ao = G
	ap = E
	P = n
	Q = o
	goto A
E:
	if H&-2 != j {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v != aV {
		goto j
	}
	as = d + 8
	goto F
u:
	av = au
	h = e + 8
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == v {
		goto H
	}
	ax = 16
	ay = av - ax
	if ay != 0 {
		av = ay
		h = h + ax
		goto G
	}
	goto v
H:
	aX = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto f
w:
	aB = 0
	K = aB
	L = I
	N = aB
	goto d
x:
	aC = J
	goto y
}
func Fn3376(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, d, aC, e, aD, I, aE, aF, T, o, aG, aH, aI, aJ, aK int32
	var aL, U, V, aM, aN, l, aO, W, aP, aQ, aR, aS, aT, aU, p, g int32
	var J, X, aV, aW, aX, aY, aZ, Y, a0, a1, a2, K, a3, c, Z, a4 int32
	var n, a5, a6, aa, q, a7, a8, a9, ba, bb, bc, bd, be, L, r, bf int32
	var s, ab, ac, bg, t, ad, ae, N, u, af, ag, bh, ah, bi, ai, bj int32
	var bk, v, bl, bm, bn, bo, w, h, O, aj, bp, bq, br, bs, bt, ak int32
	var bu, bv, bw, P, bx, f, by, j, bz, bA, al, x, bB, bC, bD, bE int32
	var bF, bG, y, am, bH, z, an, ao, bI, A, ap, aq, Q, B, ar, as int32
	var C, at, R, D, au, av, bJ, E, aw, ax, S, F, ay, az, G, k int32
	var bK, aA, H, bL, bM, bN, bO, bP int32
	i = 0
	aB = m.G0
	d = aB - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	e = d + 8
	aD = m.G0
	I = aD - 16
	m.G0 = I
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE != 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if aF == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if T != 0 {
		goto j
	}
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aL)
f:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aM = Fn2990(m, V, 154, d+12)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		p = U
		goto d
	}
	m.StepsLeft = b - 1
	aN = Fn2991(m, V, I+12)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		p = U
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO
	W = 1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aP != 0 {
		p = W
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if aQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l + 424
	aR = *(*int32)(unsafe.Add(a, uint32(l)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+424)) = d + 28
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT
	p = W
d:
	m.G0 = I + 16
	if p == 0 {
		k = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = J + 1
	if X < 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if J == aX {
		goto n
	}
	Y = X
o:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = 167
	*(*uint8)(unsafe.Add(a, uint32(a0+J))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	K = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = K
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(a3) < uint32(K) {
		goto p
	}
q:
	c = d + 8
	Z = 0
	a4 = m.G0
	n = a4 - 16
	m.G0 = n
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a5 != 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if a6 == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto r
	}
s:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bc)
g:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	be = Fn2990(m, bd, 153, d+16)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		w = Z
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != -1 {
		goto t
	}
	ah = L
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+184)) = bi
	ai = 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bj != 0 {
		w = ai
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bk != 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v + 424
	bl = *(*int32)(unsafe.Add(a, uint32(v)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(v)+424)) = d + 28
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	w = ai
e:
	m.G0 = n + 16
	if w == 0 {
		k = i
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aj = O + 1
	if aj < 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if O == br {
		goto x
	}
	ak = aj
y:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ak
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bv = 226
	*(*uint8)(unsafe.Add(a, uint32(bu+O))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(h)+184))
	P = bw - 1
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = P
	bx = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(bx) < uint32(P) {
		goto z
	}
A:
	f = d + 8
	by = m.G0
	j = by - 16
	m.G0 = j
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bz != 0 {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if bA == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if al != 0 {
		goto B
	}
C:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bG)
h:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y == -1 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	m.StepsLeft = b - 1
	bH = Fn2991(m, am, j+8)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = z - y
	ao = 0
	if base.B2i32(an < z)^base.B2i32(ao < y) == ao {
		goto E
	}
b:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if bK != 0 {
		goto F
	}
G:
	m.G0 = d + 48
	m.StepsLeft = b
	return k
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+140))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+144))
	*(*int32)(unsafe.Add(a, uint32(aG+aH<<2))) = T
	aI = *(*int32)(unsafe.Add(a, uint32(o)+144))
	*(*int32)(unsafe.Add(a, uint32(o)+144)) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+74)) = uint8(aW)
	k = i
	goto a
n:
	m.StepsLeft = b - 1
	aY = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		k = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = aZ + 1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = K
	goto q
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(a7+a8<<2))) = aa
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto s
v:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -1
	m.StepsLeft = b - 1
	bf = Fn2991(m, L, n+12)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		w = Z
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = s - r
	ac = 0
	if base.B2i32(ab < s)^base.B2i32(ac < r) == ac {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = bh
	goto u
I:
	bg = *(*int32)(unsafe.Add(a, uint32(L)+16))
	t = r
	ad = ab
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = t + (bg + 1)
	N = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if N == 0 {
		goto K
	}
	u = t + N
	if base.B2i32(N < 0) != base.B2i32(u < t) {
		goto H
	}
	af = s - u
	ag = 0
	if base.B2i32(af < s)^base.B2i32(ag < u) == ag {
		t = u
		ad = af
		goto L
	}
	goto J
w:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+74)) = uint8(bq)
	k = i
	goto a
x:
	m.StepsLeft = b - 1
	bs = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		k = i
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ak = bt + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = P
	goto A
M:
	k = G
	goto a
B:
	x = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+140))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(bB+bC<<2))) = al
	bD = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto C
c:
	m.G0 = j + 16
	goto M
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C == -1 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	m.StepsLeft = b - 1
	R = Fn2991(m, at, j+12)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		G = R
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = D - C
	av = 0
	if base.B2i32(au < D)^base.B2i32(av < C) == av {
		goto O
	}
P:
	goto b
D:
	G = 0
	goto c
E:
	bI = *(*int32)(unsafe.Add(a, uint32(am)+16))
	A = y
	ap = an
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = A + (bI + 1)
	Q = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if Q == 0 {
		goto i
	}
	B = A + Q
	if base.B2i32(Q < 0) != base.B2i32(B < A) {
		goto b
	}
	ar = z - B
	as = 0
	if base.B2i32(ar < z)^base.B2i32(as < B) == as {
		A = B
		ap = ar
		goto Q
	}
	goto b
N:
	G = 1
	goto c
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	E = C
	aw = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = E + (bJ + 1)
	S = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if S == 0 {
		G = R
		goto c
	}
	F = E + S
	if base.B2i32(S < 0) != base.B2i32(F < E) {
		goto b
	}
	ay = D - F
	az = 0
	if base.B2i32(ay < D)^base.B2i32(az < F) == az {
		E = F
		aw = ay
		goto R
	}
	goto P
F:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aA != 0 {
		goto S
	}
T:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	goto G
S:
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+140))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(bL+bM<<2))) = aA
	bN = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = bN + 1
	goto T
}
func Fn3451(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, y, z, A, B int64
	var f, C, i, n, P, s, Q, R, S, T, U, V, W, X, Y, Z int32
	var c, D, o, aa, ab, E, t, F, G, H, ac, ad, ae, af, ag, g int32
	var I, j, p, ah, u, ai, aj, ak, al, am, an, ao, ap, aq, ar, d int32
	var J, as, at, au, v, K, L, av, aw, ax, ay, az, N, k, q, aA int32
	var w, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, O, l, r, aL, x int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	e = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if e&-4294967296 != -523986010112 {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	h = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	f = base.I32_wrap_i64(e)
	if f&1 == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f&-2)+8)) = h
m:
	g = base.I32_wrap_i64(h)
	if g&1 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(g&-2))) = e
o:
	N = l0 + 16
	A = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(A) < 18446743571198377984 {
		goto c
	}
	k = base.I32_wrap_i64(A)
	q = k & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if aA != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aB == 0 {
		goto c
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aD == 1 {
		goto p
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, k, aK)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(N))) = -523986010112
	O = l0 + 24
	B = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(B) < 18446743571198377984 {
		goto d
	}
	l = base.I32_wrap_i64(B)
	r = l & -1048576
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if aL != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if aM == 0 {
		goto d
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if aO == 1 {
		goto r
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aT, l, aV)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(O))) = -523986010112
	goto k
l:
	C = f + 24
	y = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(y) < 18446743571198377984 {
		goto e
	}
	i = base.I32_wrap_i64(y)
	n = i & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if Q == 0 {
		goto e
	}
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(R)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if S == 1 {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, X, i, Z)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(C))) = h
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if c == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if D != f {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(o) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+196))
	E = ab + o
	if E == 0 {
		goto g
	}
	t = E
v:
	F = base.B2i32(o != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	G = 2
	if uint32(t) <= uint32(G) {
		goto w
	}
	H = t
x:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = H - F
y:
	goto m
s:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+68))
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if U != W {
		goto e
	}
	goto t
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto y
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ad != 0 {
		goto a
	}
	if D != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
	af = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(af) < uint32(ag) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	if o != 2 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = aa + 2
	goto v
w:
	H = G
	goto x
A:
	m.StepsLeft = b - 1
	ae = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto z
	}
	goto B
n:
	I = g + 16
	z = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(z) < 18446743571198377984 {
		goto f
	}
	j = base.I32_wrap_i64(z)
	p = j & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ai == 0 {
		goto f
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aj)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ak == 1 {
		goto C
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, j, ar)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(I))) = e
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if J != g {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch as {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
E:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if av != 1 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aw != 0 {
		goto b
	}
	if J != 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(d)+172))
	az = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ay) < uint32(az) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
b:
	goto o
C:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	if am != ao {
		goto f
	}
	goto D
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	K = 1
	if uint32(v) <= uint32(K) {
		goto K
	}
	L = v
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = L
	goto b
F:
	au = *(*int32)(unsafe.Add(a, uint32(d)+196))
	v = au
	goto i
G:
	at = *(*int32)(unsafe.Add(a, uint32(d)+196))
	v = at + 1
	goto i
K:
	L = K
	goto L
H:
	m.StepsLeft = b - 1
	ax = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto J
	}
	goto I
p:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto c
	}
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aQ != aS {
		goto d
	}
	goto h
	goto h
}
func Fn3725(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, d, j, t, k, e, L, u, v, w, x, f, y, z, A int32
	var l, B, C, D, n, g, h, E, N, o, F, G, H, i, I, J int32
	var O, p, q, r, K int32
	s = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != l0+12 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn1061(m, 64)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t == 0 {
		goto b
	}
	k = j
	e = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = L
	u = 4
	v = e + u
	if uint32(v) < uint32(c+t<<2) {
		k = k + u
		e = v
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	if y != 0 {
		goto g
	}
h:
	z = f + 4
	if uint32(z) < uint32(x+w<<2) {
		f = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
i:
	K = 1
j:
	m.StepsLeft = a
	return K
a:
	m.StepsLeft = a - 1
	Fn1062(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	goto i
k:
	l = 1
	B = 0
	C = 3
	D = d << (uint(C) % 32)
	n = d<<(uint(l)%32) | base.B2i32(uint32(C) < uint32(l<<(uint(B-base.I32_clz(D-l))%32)-D))
	m.StepsLeft = a - 1
	g = Fn1061(m, n<<2)
	b = m.M
	a = m.StepsLeft
	if g == B {
		K = s
		goto j
	}
	h = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = h + c
	N = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(E))) = 0
	*(*int32)(unsafe.Add(b, uint32(h+g))) = N
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	G = o + F<<2
	H = h + 4
	if uint32(c+H) < uint32(G) {
		h = H
		goto l
	}
	if F == 0 {
		goto m
	}
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	if I != 0 {
		goto o
	}
p:
	J = i + 4
	if uint32(J) < uint32(G) {
		i = J
		goto n
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = O
	q = g
	r = n
	goto a
q:
	m.StepsLeft = a - 1
	A = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		p = c
		q = A
		r = 1
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto q
	}
	if uint32(d) < 268435456 {
		goto k
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn1062(m, y)
	b = m.M
	a = m.StepsLeft
	goto h
m:
	p = o
	q = g
	r = n
	goto a
o:
	m.StepsLeft = a - 1
	Fn1062(m, I)
	b = m.M
	a = m.StepsLeft
	goto p
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, h, k, t, aw, F, d, G, e, ax, u, l, v, n, i, H int32
	var I, J, K, L, o, N, ay, w, O, P, Q, az, aA, R, S, aB int32
	var aC, T, x, p, U, V, j, W, X, Y, Z, c, aa, ab, ac, y int32
	var q, aD, r, aE, aF, s, z, A, B, aG, aH, C, f, aI, aJ, aK int32
	var ad, aL, ae, aM, aN, af, ag, ah, ai, aj, ak, aO, aP, D, E, aQ int32
	var aR, aS, g, aT, al, aU, am, aV, an, aW, ao, ap, aX, aq, aY, ar int32
	var aZ, as, a0, at, a1, au, a2 int32
	var a3 int64
	av = m.G0
	h = av - 16
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = k + 24
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aw-F) < uint32(t) {
		goto f
	}
	R = k
	S = F
g:
	aB = 38
	*(*uint8)(unsafe.Add(a, uint32(S+R))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = aC + 4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	if l2 != 0 {
		goto h
	}
	x = l0 + 72
i:
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p&1 != 0 {
		goto j
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = T << (uint(ai) % 32)
	if uint32(p) < 4294967294 {
		goto k
	}
	aj = 0
l:
	ak = aj
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aO+aP+4))) = ak
	D = -8
	E = 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aS + D
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	if aT != 0 {
		goto o
	}
	al = 0
p:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	am = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	if aV != 0 {
		goto q
	}
	an = am
r:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	if aW != 0 {
		goto s
	}
	ao = 0
t:
	ap = 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+ap))))
	if aX != 0 {
		goto u
	}
	aq = 0
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	if aY != 0 {
		goto w
	}
	ar = 0
x:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+18))))
	if aZ != 0 {
		goto y
	}
	as = 0
z:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+19))))
	if a0 != 0 {
		goto A
	}
	at = 0
B:
	a1 = al | base.B2i32(aU != am) | an | ao | aq | ar | as | at
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+E))) = uint8(a1)
	au = D + 8
	if uint32(au) < 120 {
		D = au
		E = E + 1
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a2 + 24
	m.G0 = h + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 32
	G = 1024
	if uint32(t) < uint32(G) {
		e = G
		goto b
	}
	if uint32(t) <= 1048576 {
		e = int32(1) << (uint(0-base.I32_clz(k+23)) % 32)
		goto b
	}
	e = (k + 1048599) & -1048576
b:
	ax = m.G0
	u = ax - 32
	m.G0 = u
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = l - v
	if uint32(n) < uint32(e) {
		goto C
	}
	if uint32(n) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + v
a:
	m.G0 = u + 32
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = az
	S = aA
	goto g
D:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	i = e - n
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(i) <= uint32(H-l) {
		goto E
	}
	if e < 0 {
		goto D
	}
	I = H - v
	J = I << 1
	if uint32(e) < uint32(J) {
		goto F
	}
	K = e
G:
	if 1073741823 <= uint32(I) {
		goto H
	}
	L = K
I:
	m.StepsLeft = b - 1
	o = Fn3894(m, u+12, L, n, l0+48)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if i != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N + i
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = ay + (w - O)
	Q = O - w
	if Q != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
	goto a
E:
	if i != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l + i
	goto a
N:
	base.MemoryFill(m, l, int32(0), i)
	goto O
F:
	K = J
	goto G
H:
	L = 2147483647
	goto I
J:
	base.MemoryFill(m, N, int32(0), i)
	goto K
L:
	base.MemoryCopy(m, P, w, Q)
	goto M
h:
	x = l2
	goto i
j:
	U = int32(uint32(p) >> 1)
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	V = h + 8
	j = l0 + 56
	W = h + 4
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if X == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z < aa {
		goto Q
	}
	if Z <= aa {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac != 0 {
		c = ac
		goto c
	}
	y = c
	q = c + 4
d:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(aE) <= 23 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = (0-z)&7 + z
	B = A + 24
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(aG) < uint32(B))|base.B2i32(uint32(B) < uint32(z)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = B
	if A != 0 {
		f = A
		goto T
	}
e:
	m.StepsLeft = b - 1
	aH = Fn2611(m, r, 24)
	a = m.M
	b = m.StepsLeft
	C = aH
U:
	if C == 0 {
		goto V
	}
	f = C
T:
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ad != 0 {
		goto W
	}
	ae = f
X:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aM, ae)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aN + af
	ag = f
	ah = af
Y:
	*(*uint8)(unsafe.Add(a, uint32(V)+4)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(V))) = ag
	ak = U
	goto m
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Y = l0 + 60
	y = Y
	q = Y
	goto d
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		c = ab
		goto c
	}
	y = c
	q = c
	goto d
R:
	ag = c
	ah = 0
	goto Y
S:
	m.StepsLeft = b - 1
	aF = Fn2612(m, r, 24)
	a = m.M
	b = m.StepsLeft
	C = aF
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = aL
	goto X
k:
	aj = int32(uint32(p) >> (uint(ai) % 32))
	goto l
o:
	al = 2
	goto p
q:
	an = 4
	goto r
s:
	ao = 8
	goto t
u:
	aq = ap
	goto v
w:
	ar = 32
	goto x
y:
	as = 64
	goto z
A:
	at = -128
	goto B
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, e, j, y, z, c, A, k, B, C, f, l, D, g int32
	var n, E, o, p, F, G, h, q, H, I, d, J, r, K, L, s int32
	var N, O, t, P, Q, R int32
	var u, v int64
	i = 0
	if i < l3 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 < x {
		goto f
	}
g:
	if l2 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if C == 1 {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = base.I32_div_s(l3-2, l)
	if 0 < l {
		goto i
	}
j:
	if l2 != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if Q != 1 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if R != 1 {
		goto a
	}
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w&1 == 0 {
		goto h
	}
	goto e
f:
	e = l2 << 2
	j = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(z+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 128 {
		goto m
	}
n:
	k = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k < B {
		e = e + 4
		j = k
		goto l
	}
	goto g
m:
	u = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 128
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	goto n
i:
	g = 0
	n = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	o = E + g
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 < G {
		goto p
	}
q:
	if l2 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if L != 0 {
		goto k
	}
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, s, l1, l2, D, l4, l5)
	a = m.M
	b = m.StepsLeft
	t = n + 1
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < P {
		g = g + 8
		n = t
		goto o
	}
	goto j
p:
	h = l2 << 2
	q = l2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = *(*int32)(unsafe.Add(a, uint32(I+h)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 3
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != 128 {
		goto s
	}
t:
	r = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < K {
		h = h + 4
		q = r
		goto r
	}
	goto q
s:
	v = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 128
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	goto t
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, j, e, y, z, A, B, k, C, d, l, D, E, n, c int32
	var o, p, q, r, F, G, s, t, H, I, J, u, f, K, L, N int32
	var g, v, h, O, P, Q, R, S, T, w, U, V, W, X, Y, Z int32
	_, _ = A, B
	x = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if x == 1 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if C != l0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if l0 != n {
		goto f
	}
	f = l
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+84))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto h
	}
	g = f
i:
	if uint32(g-32768) < 4294901761 {
		goto j
	}
	v = g
k:
	h = v
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, d, h)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+188))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, d, Q+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	y = Fn3887(m, e, 8628560, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn3887(m, y, 8520889, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn3887(m, z, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn3986(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
l:
	m.StepsLeft = b - 1
	B = Fn3887(m, e, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, j, l2)
	a = m.M
	b = m.StepsLeft
	goto m
b:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if T != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(w&3 != 2)|w&4 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if X == 0 {
		goto n
	}
a:
	m.StepsLeft = b - 1
	Y = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Y
f:
	c = n
	o = l
	p = 102
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p - 1
	if q == 0 {
		goto p
	}
	r = -2147483648
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	s = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if s == r {
		h = r
		goto c
	}
	t = o + s
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if u != l0 {
		c = u
		o = t
		p = q
		goto o
	}
	f = t
	goto g
p:
	h = -2147483648
	goto c
h:
	g = 0 - f
	goto i
j:
	v = -2147483648
	goto k
n:
	m.StepsLeft = b - 1
	Z = Fn3990(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Z
}
func Fn4044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, l, b, n, e, o, p, f, q, g, r, s, t, u, v, h int32
	var w, i, x, y, z, A, B, C int32
	var j, k, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	d = 0
	l = m.G0
	b = l - 192
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	f = 100
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	k = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	r = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	h = *(*int32)(unsafe.Add(a, uint32(v+l2<<3)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = c - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, h, y, b+96)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 192
	m.StepsLeft = c
	return C
}
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, c, C, D, n, o, E, F, G, p, x, H, q, I, J int32
	var K, L, r, N, y, z, O, g, P, e, h, j, Q, s, R, S int32
	var T, U, V, W, X, Y, Z, aa, t, ab, i, ac, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, k, al int32
	var am, an, l, f, v int64
	var A, ao, B float64
	w = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(C) < uint32(D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G0
	k = ak - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = al
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = d + -40
	m.StepsLeft = b - 1
	Fn4698(m, n, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn4943(m, l2, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	o = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) <= uint32(F) {
		goto g
	}
	p = d + -56
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	an = Fn4943(m, l2, p, x)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	q = d + -48
	m.StepsLeft = b - 1
	I = Fn5192(m, l1, d+-16, d+-32, q)
	a = m.M
	b = m.StepsLeft
	if I == x {
		u = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J == 1 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(z) <= uint32(r) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	g = O + r<<3
	P = m.G0
	e = P - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if R == 0 {
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(S)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if T == 1 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, h, aa)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	if uint64(v) < 18446743571198377984 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if t == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	u = 1
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c - -64
	m.StepsLeft = b
	return u
h:
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(l) <= 18446743536838639615 {
		goto n
	}
	m.StepsLeft = b - 1
	K = Fn1672(m, l1, q, d+-8)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		u = w
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+56))
	B = ao
o:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_promote_f32(base.F32_demote_f64(B))
	goto i
n:
	if uint64(l) < 18446743528248705024 {
		goto p
	}
	A = base.F64_convert_i32_s(base.I32_wrap_i64(l))
q:
	B = A
	goto o
p:
	A = base.F64_reinterpret_i64(l)
	goto q
j:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if V != X {
		goto b
	}
	goto k
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ad {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if ab != 0 {
		goto a
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, c, C, D, n, o, E, F, G, p, x, H, q, I, J int32
	var K, L, r, N, y, z, O, g, P, e, h, j, Q, s, R, S int32
	var T, U, V, W, X, Y, Z, aa, t, ab, i, ac, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, k, al int32
	var am, an, l, f, v int64
	var A, ao, B float64
	w = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(C) < uint32(D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G0
	k = ak - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = al
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = d + -40
	m.StepsLeft = b - 1
	Fn4698(m, n, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn4943(m, l2, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	o = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) <= uint32(F) {
		goto g
	}
	p = d + -56
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	an = Fn4943(m, l2, p, x)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	q = d + -48
	m.StepsLeft = b - 1
	I = Fn5193(m, l1, d+-16, d+-32, q)
	a = m.M
	b = m.StepsLeft
	if I == x {
		u = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J == 1 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(z) <= uint32(r) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	g = O + r<<3
	P = m.G0
	e = P - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if R == 0 {
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(S)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if T == 1 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, h, aa)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	if uint64(v) < 18446743571198377984 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if t == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	u = 1
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c - -64
	m.StepsLeft = b
	return u
h:
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(l) <= 18446743536838639615 {
		goto n
	}
	m.StepsLeft = b - 1
	K = Fn1672(m, l1, q, d+-8)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		u = w
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+56))
	B = ao
o:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_promote_f32(base.F32_demote_f64(B))
	goto i
n:
	if uint64(l) < 18446743528248705024 {
		goto p
	}
	A = base.F64_convert_i32_s(base.I32_wrap_i64(l))
q:
	B = A
	goto o
p:
	A = base.F64_reinterpret_i64(l)
	goto q
j:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if V != X {
		goto b
	}
	goto k
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ad {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if ab != 0 {
		goto a
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, c, C, D, n, o, E, F, G, p, x, H, q, I, J int32
	var K, L, r, N, y, z, O, g, P, e, h, j, Q, s, R, S int32
	var T, U, V, W, X, Y, Z, aa, t, ab, i, ac, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, k, al int32
	var am, an, l, f, v int64
	var A, ao, B float64
	w = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(C) < uint32(D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G0
	k = ak - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = al
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = d + -40
	m.StepsLeft = b - 1
	Fn4698(m, n, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn4943(m, l2, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	o = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) <= uint32(F) {
		goto g
	}
	p = d + -56
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	an = Fn4943(m, l2, p, x)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	q = d + -48
	m.StepsLeft = b - 1
	I = Fn5195(m, l1, d+-16, d+-32, q)
	a = m.M
	b = m.StepsLeft
	if I == x {
		u = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J == 1 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(z) <= uint32(r) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	g = O + r<<3
	P = m.G0
	e = P - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if R == 0 {
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(S)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if T == 1 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, h, aa)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	if uint64(v) < 18446743571198377984 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if t == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	u = 1
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c - -64
	m.StepsLeft = b
	return u
h:
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(l) <= 18446743536838639615 {
		goto n
	}
	m.StepsLeft = b - 1
	K = Fn1672(m, l1, q, d+-8)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		u = w
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+56))
	B = ao
o:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_promote_f32(base.F32_demote_f64(B))
	goto i
n:
	if uint64(l) < 18446743528248705024 {
		goto p
	}
	A = base.F64_convert_i32_s(base.I32_wrap_i64(l))
q:
	B = A
	goto o
p:
	A = base.F64_reinterpret_i64(l)
	goto q
j:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if V != X {
		goto b
	}
	goto k
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ad {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if ab != 0 {
		goto a
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, f, j, C, D, E, s, F, t, u, G, H, I int32
	var k, J, o, K, v, w, L, g, N, d, h, l, O, p, P, Q int32
	var R, S, T, U, V, W, X, Y, q, Z, i, aa, ab, ac, ad, ae int32
	var af, ag, n, ah int32
	var x, y, e, r int64
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) < uint32(B) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G0
	n = ag - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if x&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(x)
	j = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(E) <= uint32(D) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if y&-4294967296 != -493921239040 {
		goto f
	}
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	t = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	u = c + 28
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	I = Fn5374(m, l1, s, u)
	a = m.M
	b = m.StepsLeft
	k = I
j:
	if k != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(k != 0)
i:
	m.StepsLeft = b - 1
	H = Fn5375(m, l1, s, u)
	a = m.M
	b = m.StepsLeft
	k = H
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(k) | -493921239040
	J = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(w) <= uint32(o) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	g = L + o<<3
	N = m.G0
	d = N - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	l = h & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if P == 0 {
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R == 1 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, W, h, Y)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
		goto b
	}
	goto n
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ab {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if Z != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, f, j, C, D, E, s, F, t, u, G, H, I int32
	var k, J, o, K, v, w, L, g, N, d, h, l, O, p, P, Q int32
	var R, S, T, U, V, W, X, Y, q, Z, i, aa, ab, ac, ad, ae int32
	var af, ag, n, ah int32
	var x, y, e, r int64
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) < uint32(B) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G0
	n = ag - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if x&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(x)
	j = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(E) <= uint32(D) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if y&-4294967296 != -493921239040 {
		goto f
	}
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	t = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	u = c + 28
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	I = Fn5375(m, l1, s, u)
	a = m.M
	b = m.StepsLeft
	k = I
j:
	if k != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(k != 0)
i:
	m.StepsLeft = b - 1
	H = Fn5374(m, l1, s, u)
	a = m.M
	b = m.StepsLeft
	k = H
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(k) | -493921239040
	J = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(w) <= uint32(o) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	g = L + o<<3
	N = m.G0
	d = N - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	l = h & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if P == 0 {
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R == 1 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, W, h, Y)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
		goto b
	}
	goto n
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ab {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if Z != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, c, bd, be, p, bf, bg, ar, P, bh, as, bi, Q, R, at, bj int32
	var bk, bl, bm, bn, bo, j, q, bp, S, r, bq, T, au, av, br, aw int32
	var ax, bs, bt, bu, f, ay, s, bv, U, t, bw, V, az, aA, bx, aB int32
	var aC, by, bz, bA, d, bB, aD, F, W, u, aE, bC, bD, v, bE, bF int32
	var aF, X, bG, aG, bH, Y, Z, aH, bI, bJ, bK, bL, bM, bN, k, w int32
	var bO, aa, x, bP, ab, aI, aJ, bQ, aK, aL, bR, bS, bT, g, aM, y int32
	var bU, ac, z, bV, ad, aN, aO, bW, aP, aQ, bX, bY, bZ, e, b0, aR int32
	var G, ae, b1, af, H, I, J, b2, aS, K, L, b3, b4, i, aT, aU int32
	var b5, b6, ag, aV, b7, ah, aW, ai, aX, aj, aY, aZ, a0, a1, b8, A int32
	var b9, ak, B, ca, al, a2, a3, cb, a4, a5, cc, cd, ce, h, a6, cf int32
	var l, cg, am, ch, a7, a8, ci, C, cj, n, D, N, ck, an, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, ao, cv, E, cw, cx, ap, cy, cz int32
	var cA, cB, a9, ba, bb, cC, O, cD int32
	var cE, cF, o, aq int64
	_ = b6
	bc = m.G0
	c = bc - 48
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(bd) < uint32(be) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cC = m.G0
	O = cC - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(O))) = am
	m.StepsLeft = b - 1
	cD = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = cD
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bf&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	cE = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	W = base.I32_wrap_i64(cE)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	u = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	if W == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(bD) <= uint32(bC) {
		goto r
	}
	v = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, v, l2)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bE&380 == 12 {
		goto v
	}
	m.StepsLeft = b - 1
	cF = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	ae = base.I32_wrap_i64(cF)
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b1
	af = 0
	if ae == af {
		ap = af
		goto m
	}
	H = c + 28
	I = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = 8
	K = b2 & aS
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if int32(uint32(K^b3&aS)>>3) == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if i != aT {
		goto y
	}
	aU = i<<2 - 4
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b6 = base.B2i32(uint32(i) < 3)
	if uint32(i) < 3 {
		goto z
	}
	ag = b5
A:
	if ag != 0 {
		goto B
	}
	aV = 4
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(i) < 3 {
		goto D
	}
	ah = b7
E:
	if ah != 0 {
		goto F
	}
	aW = 4
G:
	ai = aU + aV
	aX = i + 1
	aj = aW + aU
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX - 1
	if aY == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a1 = 4
	if aZ == a0 {
		ai = ai - a1
		aX = aY
		aj = aj - a1
		goto H
	}
	if uint32(aZ) < uint32(a0) {
		goto n
	}
J:
	m.StepsLeft = b - 1
	b8 = Fn5356(m, l1, I, H, base.B2i32(K == 0))
	a = m.M
	b = m.StepsLeft
	l = b8
c:
	if l == 0 {
		ap = af
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(l) | -493921239040
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	am = cg - 1
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if uint32(a8) <= uint32(am) {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = ci + am<<3
	cj = m.G0
	n = cj - 16
	m.G0 = n
	o = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	D = base.I32_wrap_i64(o)
	N = D & -1048576
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if ck != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(N)+32))
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if cl == 0 {
		goto b
	}
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(cm)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if cn == 1 {
		goto K
	}
L:
	cs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, cs, D, cu)
	a = m.M
	b = m.StepsLeft
b:
	aq = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(C))) = aq
	if uint64(aq) < 18446743571198377984 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&-1048576)))
	if ao == 0 {
		goto o
	}
	if 18446743571198377984 <= uint64(o) {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	m.StepsLeft = b - 1
	Fn1422(m, ao, ao, n+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = n + 16
	ap = 1
m:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = cA
	ba = ap
	bb = cB
O:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb
	m.G0 = c + 48
	m.StepsLeft = b
	return ba
s:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	switch bg&383 - 12 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2, 3:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if bv != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bA = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = bA
e:
	if d == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	bB = int32(uint32(j)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bB))
	aD = j >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j ^ aD - aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	F = d
f:
	W = F
	goto t
R:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bm-bn)))
	j = bo
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto d
Q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if at != 1 {
		goto Y
	}
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(int32(uint32(bh-as)>>3)) <= uint32(ar) {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P+as+ar<<3)))
	j = bi
	goto d
Z:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if int32(uint32(bj)>>(uint(Q)%32))&1 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if at == 2 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
S:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1313)))
	if bp != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bu = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = bu
g:
	if f == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ay = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ay))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	F = f
	goto f
aa:
	S = q + 1424
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	au = T + 24
	if !(uint32(au) <= uint32(bq)) {
		m.StepsLeft = b - 1
		bt = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		f = bt
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	av = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | av
	br = *(*int32)(unsafe.Add(a, uint32(q)+1440))
	aw = br + av
	*(*int32)(unsafe.Add(a, uint32(q)+1440)) = aw
	ax = T + 8
	if aw != 200 {
		f = ax
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+1432)) = bs
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = S
	f = ax
	goto g
ab:
	F = 0
	goto f
T:
	U = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	az = V + 24
	if !(uint32(az) <= uint32(bw)) {
		m.StepsLeft = b - 1
		bz = Fn3395(m, l1, 1, 42, 16, U)
		a = m.M
		b = m.StepsLeft
		d = bz
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aA
	bx = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	aB = bx + aA
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = aB
	aC = V + 8
	if aB != 200 {
		d = aC
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = by
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = U
	d = aC
	goto e
U:
	F = 0
	goto f
u:
	a9 = u
	ba = 0
	bb = aE
	goto O
v:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	switch bF&383 - 12 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2, 3:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k == 0 {
		goto af
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if bU != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bZ = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bZ
i:
	if e == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	b0 = int32(uint32(k)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(b0))
	aR = k >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k ^ aR - aR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	G = e
j:
	ae = G
	goto w
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bL-bM)))
	k = bN
	goto h
ai:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	k = bK
	goto h
ad:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if aH != 1 {
		goto al
	}
	if Y == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(int32(uint32(bG-aG)>>3)) <= uint32(aF) {
		goto aj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X+aG+aF<<3)))
	k = bH
	goto h
am:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if int32(uint32(bI)>>(uint(Y)%32))&1 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if aH == 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1313)))
	if bO != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bT = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bT
k:
	if g == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aM))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	G = g
	goto j
an:
	aa = w + 1424
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = ab + 24
	if !(uint32(aI) <= uint32(bP)) {
		m.StepsLeft = b - 1
		bS = Fn3395(m, l1, 1, 42, 16, aa)
		a = m.M
		b = m.StepsLeft
		g = bS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+1440))
	aK = bQ + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+1440)) = aK
	aL = ab + 8
	if aK != 200 {
		g = aL
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1432)) = bR
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = aa
	g = aL
	goto k
ao:
	G = 0
	goto j
ag:
	ac = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	aN = ad + 24
	if !(uint32(aN) <= uint32(bV)) {
		m.StepsLeft = b - 1
		bY = Fn3395(m, l1, 1, 42, 16, ac)
		a = m.M
		b = m.StepsLeft
		e = bY
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aO
	bW = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	aP = bW + aO
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = aP
	aQ = ad + 8
	if aP != 200 {
		e = aQ
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = bX
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = ac
	e = aQ
	goto i
ah:
	G = 0
	goto j
x:
	m.StepsLeft = b - 1
	b4 = Fn5354(m, l1, H, I, base.B2i32(K != 0))
	a = m.M
	b = m.StepsLeft
	l = b4
	goto c
n:
	m.StepsLeft = b - 1
	cf = Fn5356(m, l1, H, I, base.B2i32(K != 0))
	a = m.M
	b = m.StepsLeft
	l = cf
	goto c
I:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1313)))
	if b9 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	ce = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	h = ce
l:
	if h == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	a6 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(a6))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a6
	l = h
	goto c
y:
	if i-aT < 0 {
		goto J
	}
	goto n
z:
	ag = J + 8
	goto A
B:
	aV = ag
	goto C
D:
	ah = L + 8
	goto E
F:
	aW = ah
	goto G
ap:
	ak = A + 1424
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	a2 = al + 24
	if !(uint32(a2) <= uint32(ca)) {
		m.StepsLeft = b - 1
		cd = Fn3395(m, l1, 1, 42, 16, ak)
		a = m.M
		b = m.StepsLeft
		h = cd
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a3
	cb = *(*int32)(unsafe.Add(a, uint32(A)+1440))
	a4 = cb + a3
	*(*int32)(unsafe.Add(a, uint32(A)+1440)) = a4
	a5 = al + 8
	if a4 != 200 {
		h = a5
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1432)) = cc
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = ak
	h = a5
	goto l
aq:
	l = 0
	goto c
K:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+68))
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq+172)))
	if cp != cr {
		goto b
	}
	goto L
o:
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if cw != 1 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if C == cx {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, E, n+12)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	cv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if cv != 0 {
		goto a
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 0
	goto a
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, be, bf, p, bg, bh, ar, P, bi, as, bj, Q, R, at, bk int32
	var bl, bm, bn, bo, bp, j, q, bq, S, r, br, T, au, av, bs, aw int32
	var ax, bt, bu, bv, f, ay, s, bw, U, t, bx, V, az, aA, by, aB int32
	var aC, bz, bA, bB, d, bC, aD, F, W, u, aE, bD, bE, v, bF, bG int32
	var aF, X, bH, aG, bI, Y, Z, aH, bJ, bK, bL, bM, bN, bO, k, w int32
	var bP, aa, x, bQ, ab, aI, aJ, bR, aK, aL, bS, bT, bU, g, aM, y int32
	var bV, ac, z, bW, ad, aN, aO, bX, aP, aQ, bY, bZ, b0, e, b1, aR int32
	var G, ae, b2, af, H, I, J, b3, aS, K, aT, L, b4, b5, i, aU int32
	var aV, b6, b7, ag, aW, b8, ah, aX, ai, aY, aj, aZ, a0, a1, a2, b9 int32
	var A, ca, ak, B, cb, al, a3, a4, cc, a5, a6, cd, ce, cf, h, a7 int32
	var cg, l, ch, am, ci, a8, a9, cj, C, ck, n, D, N, cl, an, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, ao, cw, E, cx, cy, ap, cz int32
	var cA, cB, cC, ba, bb, bc, cD, O, cE int32
	var cF, cG, o, aq int64
	_ = b7
	bd = m.G0
	c = bd - 48
	m.G0 = c
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(be) < uint32(bf) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = m.G0
	O = cD - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(O))) = am
	m.StepsLeft = b - 1
	cE = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = cE
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bg&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	cF = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	W = base.I32_wrap_i64(cF)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	u = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	if W == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(bE) <= uint32(bD) {
		goto r
	}
	v = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, v, l2)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bF&380 == 12 {
		goto v
	}
	m.StepsLeft = b - 1
	cG = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	ae = base.I32_wrap_i64(cG)
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	af = 0
	if ae == af {
		ap = af
		goto m
	}
	H = c + 28
	I = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = 8
	K = b3 & aS
	aT = 3
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if int32(uint32(K)>>(uint(aT)%32)) != int32(uint32(b4&aS)>>(uint(aT)%32)) {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if i != aU {
		goto y
	}
	aV = i<<2 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b7 = base.B2i32(uint32(i) < 3)
	if uint32(i) < 3 {
		goto z
	}
	ag = b6
A:
	if ag != 0 {
		goto B
	}
	aW = 4
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(i) < 3 {
		goto D
	}
	ah = b8
E:
	if ah != 0 {
		goto F
	}
	aX = 4
G:
	ai = aV + aW
	aY = i + 1
	aj = aX + aV
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - 1
	if aZ == 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = 4
	if a0 == a1 {
		ai = ai - a2
		aY = aZ
		aj = aj - a2
		goto H
	}
	if uint32(a0) < uint32(a1) {
		goto n
	}
J:
	m.StepsLeft = b - 1
	b9 = Fn5356(m, l1, I, H, base.B2i32(K == 0))
	a = m.M
	b = m.StepsLeft
	l = b9
c:
	if l == 0 {
		ap = af
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(l) | -493921239040
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	am = ch - 1
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if uint32(a9) <= uint32(am) {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a8)))
	C = cj + am<<3
	ck = m.G0
	n = ck - 16
	m.G0 = n
	o = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	D = base.I32_wrap_i64(o)
	N = D & -1048576
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if cl != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(N)+32))
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if cm == 0 {
		goto b
	}
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(cn)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if co == 1 {
		goto K
	}
L:
	ct = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, ct, D, cv)
	a = m.M
	b = m.StepsLeft
b:
	aq = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(C))) = aq
	if uint64(aq) < 18446743571198377984 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&-1048576)))
	if ao == 0 {
		goto o
	}
	if 18446743571198377984 <= uint64(o) {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	m.StepsLeft = b - 1
	Fn1422(m, ao, ao, n+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = n + 16
	ap = 1
m:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = cB
	bb = ap
	bc = cC
O:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	m.G0 = c + 48
	m.StepsLeft = b
	return bb
s:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	switch bh&383 - 12 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2, 3:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if bw != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bB = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = bB
e:
	if d == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	bC = int32(uint32(j)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bC))
	aD = j >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j ^ aD - aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	F = d
f:
	W = F
	goto t
R:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bn-bo)))
	j = bp
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	j = bm
	goto d
Q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if at != 1 {
		goto Y
	}
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+4))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(int32(uint32(bi-as)>>3)) <= uint32(ar) {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P+as+ar<<3)))
	j = bj
	goto d
Z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if int32(uint32(bk)>>(uint(Q)%32))&1 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if at == 2 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
S:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1313)))
	if bq != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = bv
g:
	if f == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ay = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ay))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	F = f
	goto f
aa:
	S = q + 1424
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	au = T + 24
	if !(uint32(au) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		f = bu
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	av = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | av
	bs = *(*int32)(unsafe.Add(a, uint32(q)+1440))
	aw = bs + av
	*(*int32)(unsafe.Add(a, uint32(q)+1440)) = aw
	ax = T + 8
	if aw != 200 {
		f = ax
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = S
	f = ax
	goto g
ab:
	F = 0
	goto f
T:
	U = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	az = V + 24
	if !(uint32(az) <= uint32(bx)) {
		m.StepsLeft = b - 1
		bA = Fn3395(m, l1, 1, 42, 16, U)
		a = m.M
		b = m.StepsLeft
		d = bA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aA
	by = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	aB = by + aA
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = aB
	aC = V + 8
	if aB != 200 {
		d = aC
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = U
	d = aC
	goto e
U:
	F = 0
	goto f
u:
	ba = u
	bb = 0
	bc = aE
	goto O
v:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	switch bG&383 - 12 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2, 3:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k == 0 {
		goto af
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if bV != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	b0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = b0
i:
	if e == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	b1 = int32(uint32(k)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(b1))
	aR = k >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k ^ aR - aR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	G = e
j:
	ae = G
	goto w
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bM-bN)))
	k = bO
	goto h
ai:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	k = bL
	goto h
ad:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if aH != 1 {
		goto al
	}
	if Y == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(int32(uint32(bH-aG)>>3)) <= uint32(aF) {
		goto aj
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X+aG+aF<<3)))
	k = bI
	goto h
am:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if int32(uint32(bJ)>>(uint(Y)%32))&1 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if aH == 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1313)))
	if bP != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bU = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bU
k:
	if g == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aM))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	G = g
	goto j
an:
	aa = w + 1424
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = ab + 24
	if !(uint32(aI) <= uint32(bQ)) {
		m.StepsLeft = b - 1
		bT = Fn3395(m, l1, 1, 42, 16, aa)
		a = m.M
		b = m.StepsLeft
		g = bT
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aJ
	bR = *(*int32)(unsafe.Add(a, uint32(w)+1440))
	aK = bR + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+1440)) = aK
	aL = ab + 8
	if aK != 200 {
		g = aL
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1432)) = bS
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = aa
	g = aL
	goto k
ao:
	G = 0
	goto j
ag:
	ac = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	aN = ad + 24
	if !(uint32(aN) <= uint32(bW)) {
		m.StepsLeft = b - 1
		bZ = Fn3395(m, l1, 1, 42, 16, ac)
		a = m.M
		b = m.StepsLeft
		e = bZ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aO
	bX = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	aP = bX + aO
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = aP
	aQ = ad + 8
	if aP != 200 {
		e = aQ
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = bY
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = ac
	e = aQ
	goto i
ah:
	G = 0
	goto j
x:
	m.StepsLeft = b - 1
	b5 = Fn5354(m, l1, H, I, base.B2i32(K != 0))
	a = m.M
	b = m.StepsLeft
	l = b5
	goto c
n:
	m.StepsLeft = b - 1
	cg = Fn5356(m, l1, H, I, base.B2i32(K != 0))
	a = m.M
	b = m.StepsLeft
	l = cg
	goto c
I:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1313)))
	if ca != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cf = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	h = cf
l:
	if h == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	a7 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(a7))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a7
	l = h
	goto c
y:
	if i-aU < 0 {
		goto J
	}
	goto n
z:
	ag = J + 8
	goto A
B:
	aW = ag
	goto C
D:
	ah = L + 8
	goto E
F:
	aX = ah
	goto G
ap:
	ak = A + 1424
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	a3 = al + 24
	if !(uint32(a3) <= uint32(cb)) {
		m.StepsLeft = b - 1
		ce = Fn3395(m, l1, 1, 42, 16, ak)
		a = m.M
		b = m.StepsLeft
		h = ce
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a4
	cc = *(*int32)(unsafe.Add(a, uint32(A)+1440))
	a5 = cc + a4
	*(*int32)(unsafe.Add(a, uint32(A)+1440)) = a5
	a6 = al + 8
	if a5 != 200 {
		h = a6
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1432)) = cd
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = ak
	h = a6
	goto l
aq:
	l = 0
	goto c
K:
	cp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	if cq != cs {
		goto b
	}
	goto L
o:
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if cx != 1 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if C == cy {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, E, n+12)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	cw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if cw != 0 {
		goto a
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 0
	goto a
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5370(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5371(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5372(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5373(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5376(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5378(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, aK, l, aL, aM, ab, E, aN, ac, aO, F, G, ad, aP int32
	var aQ, aR, aS, aT, aU, h, n, aV, H, o, aW, I, ae, af, aX, ag int32
	var ah, aY, aZ, a0, f, ai, p, a1, J, q, a2, K, aj, ak, a3, al int32
	var am, a4, a5, a6, d, a7, an, A, L, r, ao, a8, a9, s, ba, bb int32
	var ap, N, bc, aq, bd, O, P, ar, be, bf, bg, bh, bi, bj, i, t int32
	var bk, Q, u, bl, R, as, at, bm, au, av, bn, bo, bp, g, aw, v int32
	var bq, S, w, br, T, ax, ay, bs, az, aA, bt, bu, bv, e, bw, aB int32
	var B, U, bx, V, aC, by, W, bz, aD, aE, bA, x, bB, j, y, C int32
	var bC, X, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, z, bO int32
	var bP, Z, bQ, bR, bS, bT, aF, aG, aH, bU, D, bV int32
	var bW, bX, k, aa int64
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G0
	D = bU - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aL&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	bW = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	L = base.I32_wrap_i64(bW)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	if L == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a9) <= uint32(a8) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ba&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	U = base.I32_wrap_i64(bX)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	V = 0
	if U == V {
		Z = V
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn5377(m, l1, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		Z = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(aC) | -493921239040
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	W = by - 1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aE) <= uint32(W) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bA + W<<3
	bB = m.G0
	j = bB - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	C = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if bC != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if bD == 0 {
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if bF == 1 {
		goto u
	}
v:
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if Y == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	Z = 1
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bS
	aG = Z
	aH = bT
y:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aM&383 - 12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a6 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a6
d:
	if d == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a7 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	an = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ an - an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	L = A
	goto q
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS-aT)))
	h = aU
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto c
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ad != 1 {
		goto I
	}
	if F == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aN-ac)>>3)) <= uint32(ab) {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E+ac+ab<<3)))
	h = aO
	goto c
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if int32(uint32(aP)>>(uint(F)%32))&1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ad == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aV != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a0
f:
	if f == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	A = f
	goto e
K:
	H = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = I + 24
	if !(uint32(ae) <= uint32(aW)) {
		m.StepsLeft = b - 1
		aZ = Fn3395(m, l1, 1, 42, 16, H)
		a = m.M
		b = m.StepsLeft
		f = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af
	aX = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ag = aX + af
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ag
	ah = I + 8
	if ag != 200 {
		f = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = H
	f = ah
	goto f
L:
	A = 0
	goto e
D:
	J = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = K + 24
	if !(uint32(aj) <= uint32(a2)) {
		m.StepsLeft = b - 1
		a5 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		d = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ak
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	al = a3 + ak
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = al
	am = K + 8
	if al != 200 {
		d = am
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = J
	d = am
	goto d
E:
	A = 0
	goto e
r:
	aF = r
	aG = 0
	aH = ao
	goto y
s:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bb&383 - 12 {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bq != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bv
h:
	if e == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bw = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bw))
	aB = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aB - aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	U = B
	goto t
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	i = bj
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto g
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 1 {
		goto V
	}
	if O == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(int32(uint32(bc-aq)>>3)) <= uint32(ap) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N+aq+ap<<3)))
	i = bd
	goto g
W:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if int32(uint32(be)>>(uint(O)%32))&1 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ar == 2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bk != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bp = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bp
j:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	B = g
	goto i
X:
	Q = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	as = R + 24
	if !(uint32(as) <= uint32(bl)) {
		m.StepsLeft = b - 1
		bo = Fn3395(m, l1, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		g = bo
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at
	bm = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	au = bm + at
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = au
	av = R + 8
	if au != 200 {
		g = av
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = Q
	g = av
	goto j
Y:
	B = 0
	goto i
Q:
	S = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = T + 24
	if !(uint32(ax) <= uint32(br)) {
		m.StepsLeft = b - 1
		bu = Fn3395(m, l1, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		e = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ay
	bs = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	az = bs + ay
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = az
	aA = T + 8
	if az != 200 {
		e = aA
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = S
	e = aA
	goto h
R:
	B = 0
	goto i
u:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto b
	}
	goto v
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bO != 1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bP {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bN != 0 {
		goto a
	}
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, o, H, u, v, w, x, k, I, f, J, K, L int32
	var y, z, p, N, A, O, g, P, q, Q, B, C, R, h, S, d int32
	var i, l, T, r, U, V, W, X, Y, Z, aa, ab, ac, ad, s, ae int32
	var j, af, ag, ah, ai, aj, n, ak int32
	var D, e, t int64
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(F) < uint32(G) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G0
	n = aj - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = b - 1
	ak = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8618718
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	if uint64(D) <= 18446743571198377983 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 20
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	u = base.I32_wrap_i64(D) & -8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	v = c + 28
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if k == f {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+792))
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = y
	m.StepsLeft = b - 1
	z = Fn1633(m, l1, x, w, v, y+1496)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k
	if k != 0 {
		goto i
	}
	A = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = A
	if p == 0 {
		g = z
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+792))
	*(*int32)(unsafe.Add(a, uint32(p)+792)) = O - 1
	g = z
c:
	if g != 0 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(g != 0)
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	m.StepsLeft = b - 1
	K = Fn1633(m, l1, x, w, v, J+1496)
	a = m.M
	b = m.StepsLeft
	g = K
	goto c
i:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = N
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(g) | -498216206336
	P = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = P - 1
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	B = *(*int32)(unsafe.Add(a, uint32(Q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(C) <= uint32(q) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	h = R + q<<3
	S = m.G0
	d = S - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(e)
	l = i & -1048576
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if U == 0 {
		goto b
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(V)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if W == 1 {
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, ab, i, ad)
	a = m.M
	b = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, s, s, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if Y != aa {
		goto b
	}
	goto n
d:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == ag {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if ae != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, c, g, h, d, s, o, t, i, u, v, w, x, y, j int32
	var z, A, B, C, D, k, E, F, G, H, I, l, J, K, L, e int32
	var p int32
	var q, r, N int64
	n = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	g = n
	h = l2 + 8
	d = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	switch o - 4 {
	case 0:
		goto e
	default:
		e = d
	case 2:
		goto f
	case 5:
		goto g
	case 11:
		goto h
	case 13:
		goto i
	}
a:
	if uint32(o) < 13 {
		goto j
	}
	p = 8
k:
	g = p + g
	h = h + 1
	d = e
	goto d
i:
	m.G0 = c - -64
	m.StepsLeft = b
	return (d ^ -1) & 1
b:
	e = 1
	goto a
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	l = l1 + I + g
	q = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(q) < 18446743571198377984 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500813
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -4
	m.StepsLeft = b - 1
	Fn3522(m, f+-40, f+-16, f+-52)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if K == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	N = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if r == N {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = r
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if L != 0 {
		e = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = -523986010112
	goto b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	k = l1 + D + g
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == 0 {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, 8409406)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto b
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	j = l1 + y + g
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, 8425767)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto b
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	i = l1 + t + g
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 8508795)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto b
j:
	p = 4
	goto k
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, C, b, D, n, E, d, g, F, o, G, p, h, H, I, q int32
	var r, J, K, s, L, t, u, N, O, i, P, Q, e, R, S, T int32
	var v, U, w, V, W, j, x, y, X, Y, f, Z, aa, k, ab, z int32
	var ac, ad, ae, af, ag, A, B, ah, ai int32
	l = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if d == l {
		goto a
	}
	g = d & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 0 {
		goto a
	}
	o = g - -64
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(d)>>6)&16380-256)))))
	p = int32(uint32(d) >> 3)
	if int32(uint32(G)>>(uint(p)%32))&1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if H != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == 1 {
		goto a
	}
	t = 1
	u = p&131071 + t
	N = 0
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(u)>>3)&32764-256)))))
	if int32(uint32(O)>>(uint(u)%32))&t == N {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + 12
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	w = b + 44
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(j == 25515568)|base.B2i32(j == 25515592) == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Y = Fn6755(m, l1, w, l3)
	a = m.M
	c = m.StepsLeft
	f = Y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if i != 0 {
		goto e
	}
	z = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = z
	if k != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
	B = 0
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = b + 48
	m.StepsLeft = c
	return B
c:
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = 7
	r = d & q
	if r == q {
		goto k
	}
	s = r
l:
	m.StepsLeft = c - 1
	Fn3508(m, I, d&-8, s)
	a = m.M
	c = m.StepsLeft
	goto a
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[9])))
	s = K
	goto l
d:
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if y != 0 {
		m.StepsLeft = c - 1
		X = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, w, l3)
		a = m.M
		c = m.StepsLeft
		f = X
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8471581
	m.StepsLeft = c - 1
	Fn11038(m, l1, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = ab
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+792))
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = ac - 1
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = c - 1
	af = Fn6433(m, ae, l1, b+32)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if af != 0 {
		goto n
	}
	A = 0
o:
	B = A
	goto j
n:
	A = ag
	goto o
}
func Fn5068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, i, u, j, v, k, l, w, n, x, f, y, g, z int32
	var o, p, q, A, d, B, C, r, D, E, h, F, G, H, I, J int32
	var K, L, N, e, O int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = base.B2i32(uint32(u) <= uint32(i))
	if j == 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto i
	}
j:
	f = 1
d:
	if j == 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1304)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(o)
	p = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, p, o)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(q < 2)|base.B2i32(q == 3) == 0 {
		goto m
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(z)
	e = p
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = O - 1
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25436380
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto o
	}
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	h = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, 25513652, r, r, c+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	if h != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if F&1 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < G {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if H != 0 {
		goto c
	}
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if I != 1 {
		e = 0
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn1143(m, l0, l1, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = J
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(v) < uint32(c) {
		goto e
	}
	goto h
i:
	l = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(w)+568))
	if n == 0 {
		f = l
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+296))
	if x != n {
		f = l
		goto d
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0+92+f<<2)))
	if uint32(y) < uint32(c) {
		goto e
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto n
c:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+140))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e = N
	goto a
o:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	goto c
b:
	if h != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, j, B, C, k, d, D, E, l, K, n, o, p, f int32
	var c, F, q, L, r, e, N, G, O, P, s, t, Q, R, S, T int32
	var U, V, W, X, g, u, Y, H, v, I, w, Z, aa, ab, ac, ad int32
	var ae, af, ag, h, x, J, y int32
	z = 1
	if l1 != z {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 1 {
		goto n
	}
	d = z
	D = l0 + 4
o:
	m.StepsLeft = b - 1
	E = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		H = 1
		v = E
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto p
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(K)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return y
h:
	y = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto h
q:
	w = q & -2
	Z = *(*int32)(unsafe.Add(a, uint32(w)+112))
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+968))
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, Z+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto h
p:
	s = 0
	t = l & -2
	Q = *(*int32)(unsafe.Add(a, uint32(t)+112))
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+968))
	if U != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, Q+832)
	a = m.M
	b = m.StepsLeft
	switch s {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 != 0 {
		goto z
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	F = Fn1064(m, f, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		J = F
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto q
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(L)
	m.StepsLeft = b
	return 0
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		f = k
		c = 1
		goto d
	}
	if 1073741823 < uint32(n) {
		goto j
	}
	o = 1
	p = n << (uint(o) % 32)
	f = k
	c = p | base.B2i32(p != o<<(uint(0-base.I32_clz(p-o))%32))
	goto d
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = A + l1
	if base.B2i32(uint32(i) < uint32(A))|base.B2i32(1073741823 < uint32(i)) != 0 {
		goto j
	}
	j = 1
	B = j << (uint(0-base.I32_clz(i-j)) % 32)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != j {
		f = C
		c = B
		goto d
	}
	d = B
	D = l0 + 4
	goto o
z:
	e = r & -2
	if e != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return 0
A:
	N = *(*int32)(unsafe.Add(a, uint32(e)+160))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = N + G
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = O - G
	goto B
C:
	if u == 0 {
		y = s
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	H = Y
	v = u
	goto g
k:
	goto C
c:
	u = 0
	goto k
e:
	if g != 0 {
		u = g
		goto k
	}
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, t)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	m.StepsLeft = b - 1
	X = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	g = X
	goto e
y:
	m.StepsLeft = b - 1
	W = Fn1064(m, s, d)
	a = m.M
	b = m.StepsLeft
	g = W
	goto e
x:
	m.StepsLeft = b - 1
	V = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	g = V
	goto e
u:
	base.MemoryCopy(m, v, H, I)
	goto v
D:
	if x == 0 {
		y = 0
		goto a
	}
	J = x
	goto i
l:
	goto D
b:
	x = 0
	goto l
f:
	if h != 0 {
		x = h
		goto l
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	m.StepsLeft = b - 1
	ag = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	h = ag
	goto f
t:
	m.StepsLeft = b - 1
	af = Fn1064(m, f, c)
	a = m.M
	b = m.StepsLeft
	h = af
	goto f
s:
	m.StepsLeft = b - 1
	ae = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = ae
	goto f
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, O, P, s, Q, R, S, T, i, t, u, d, U, V, g int32
	var W, X, Y, v, w, h, k, Z, e, aa, j, x, ab, ac, ad, y int32
	var ae, z, af, A, ag, B, C, D, E, ah, ai, F, G, H, l, aj int32
	var ak, al, I, am, J, an, ao, ap, aq, ar, K, as, at, au, f, av int32
	var aw, n, ax, ay, az, aA, o, p, q int32
	var r, L int64
	N = m.G0
	b = N - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	if r&-4294967296 == -498216206336 {
		goto f
	}
	if r&-17179869184 == -532575944704 {
		goto g
	}
	m.StepsLeft = c - 1
	T = Fn6871(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	i = T
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if i == 0 {
		goto i
	}
	d = b + 28
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	g = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if v != 0 {
		goto j
	}
k:
	h = b + 4
	k = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(k)
	m.StepsLeft = c - 1
	aa = Fn6997(m, l0, d, g, e+8)
	a = m.M
	c = m.StepsLeft
	if aa == k {
		f = k
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if x == 0 {
		goto l
	}
	A = 1
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	switch base.I32_wrap_i64(int64(uint64(L)>>32))&255 - 3 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	l = base.I32_wrap_i64(L)
b:
	if l&1 == 0 {
		goto o
	}
	if x == 4 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if I != 0 {
		goto q
	}
	J = 0
r:
	m.StepsLeft = c - 1
	an = Fn7018(m, l0, J, d, g, h)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		f = 0
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao != 0 {
		f = 1
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ap == 3 {
		goto s
	}
	K = 0
	m.StepsLeft = c - 1
	as = Fn5900(m, l0, d, g)
	a = m.M
	c = m.StepsLeft
	if as == K {
		f = K
		goto a
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = c - 1
	au = Fn6704(m, l0, d, at)
	a = m.M
	c = m.StepsLeft
	f = au
a:
	m.G0 = e + 16
	if f != 0 {
		goto c
	}
	n = 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = n
	p = aA
	q = az
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return o
f:
	i = base.I32_wrap_i64(r)
	goto h
g:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	m.StepsLeft = c - 1
	Fn6735(m, l0, l1, -1, b+28)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	o = 0
	p = S
	q = l0 + 12
	goto e
i:
	o = 0
	p = u
	q = t
	goto e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(aw == 0))
	n = 1
	goto d
u:
	m.StepsLeft = c - 1
	av = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, g, b+4)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto c
	}
	n = 0
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != 0 {
		goto u
	}
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if y != 0 {
		goto v
	}
	z = 0
w:
	m.StepsLeft = c - 1
	af = Fn7018(m, l0, z, d, g, h)
	a = m.M
	c = m.StepsLeft
	f = af
	goto a
v:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = ae
	goto w
n:
	E = 7
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(F) < 25494368 {
		goto x
	}
	G = E
y:
	if uint32(F) < 25494080 {
		goto z
	}
	H = G
A:
	l = H
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ag-16)))
	if B&32 != 0 {
		goto B
	}
	C = 7
C:
	if B&64 != 0 {
		goto D
	}
	D = C
E:
	l = D
	goto b
B:
	C = 6
	goto C
D:
	D = 2
	goto E
x:
	G = 2
	goto y
z:
	H = E
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	f = A
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	f = A
	goto a
q:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = am
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = c - 1
	Fn1165(m, aq, ar)
	a = m.M
	c = m.StepsLeft
	goto t
}
func Fn5239(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, y, f, o, d, p, z, q, A, B, g, h, r, i, C int32
	var D, E, j, F, G, e, H, I, s, J, k, K, t, L, N, u int32
	var v, w, l, O, P, x int32
	var Q int64
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(f-8))) = 4294967296
	o = 12
	d = f - o
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 48
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	p = f - 16
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	z = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = d
	q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	A = *(*int32)(unsafe.Add(a, uint32(q)+60))
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	r = h & 3
	if 2 <= uint32(r) {
		goto b
	}
	j = h & -4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if F&1 != 0 {
		goto c
	}
	e = j
d:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if H&1 != 0 {
		goto e
	}
	s = e
f:
	J = *(*int32)(unsafe.Add(a, uint32(s+32)))
	k = J
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)+56))
	t = int32(uint32(K) >> 7)
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L+18))))
	u = N - 1
	v = t - u
	if uint32(v) <= uint32(t) {
		goto g
	}
	w = 0
h:
	m.StepsLeft = b - 1
	l = Fn1191(m, c, w, g+u<<3+72, 0)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = A
	if l != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
l:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if r == 3 {
		goto l
	}
	i = h & -4
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if D&1 == C {
		k = i
		goto a
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	k = E & -8
	goto a
c:
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	e = G & -8
	goto d
e:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	s = I & -8
	goto f
g:
	w = v
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(B+72))) = base.I64_extend_i32_u(l) | -498216206336
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Q = *(*int64)(unsafe.Add(a, uint32(x)+72))
	*(*int64)(unsafe.Add(a, uint32(x)+72)) = -523986010112
	m.StepsLeft = b
	return Q
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, j, p, q, G, r, s, t, e, c, f, u, v, H, I int32
	var w, x, J, K, g, h, L, y, N, O, P, z, A, B, C, k int32
	var l, Q, R, D, S, n, T, U, V int32
	var E, F, W, X, o, Y, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d&1 != 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(b+16)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+1004))
	if V == d {
		goto g
	}
	if o&8 != 0 {
		goto a
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	i = Y | -498216206336
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = i
a:
	return 1
h:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = int32(uint32(d) >> 1)
	E = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(E))>>5)) <= uint32(j) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+24)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto j
	}
k:
	r = p + j<<3
	s = r + 16
	F = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if F&-4294967296 != -506806140928 {
		n = s
		goto c
	}
	t = base.I32_wrap_i64(F)
	if uint32(t) < 15 {
		n = s
		goto c
	}
	if E&16 == 0 {
		goto i
	}
	e = t - 14
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = 48
	if u&v == v {
		goto l
	}
	w = 1023
	x = int32(uint32(u)>>11) & w
	if x != w {
		l = x
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h == 0 {
		k = g
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = L&15 - 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N&8 != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+y<<2)+44))
	z = P
n:
	A = int32(uint32(z) >> 8)
	if A == 16777215 {
		k = g
		goto e
	}
	B = A + 1
	if uint32(g) < uint32(B) {
		goto o
	}
	C = g
p:
	k = C
e:
	l = k
d:
	if uint32(l) <= uint32(e) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	D = int32(uint32(R)>>6) & 31
	if uint32(e) < uint32(D) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = S + (e-D)<<3
c:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	i = X
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(d)>>4)&268435452)))
	if int32(uint32(G)>>(uint(j)%32))&1 != 0 {
		goto a
	}
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H-12)))
	l = I
	goto d
m:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h+y<<1)+36)))
	z = O
	goto n
o:
	C = B
	goto p
q:
	W = *(*int64)(unsafe.Add(a, uint32(c+e<<3+16)))
	i = W
	goto b
g:
	if base.I32_wrap_i64(o)&1 != 0 {
		goto a
	}
	i = int64(uint64(o)>>5)&134217727 | -541165879296
	goto b
}
func Fn5314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, f, q, F, r, G, H, I, J, K, L, c, j, N int32
	var s, O, t, u, P, Q, v, w, R, S, g, e, T, U, k, x int32
	var y, V, W, z, A, B, l, n, X, Y, i, Z, aa, o, ab, C int32
	var ac, h, ad, ae int32
	var p int64
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = E
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if F&48 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if G != 25437567 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+672))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if I == K {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if L != 0 {
		g = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		g = c
		goto a
	}
	j = c & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N != 0 {
		g = c
		goto a
	}
	s = j - -64
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(O)>>(uint(t)%32))&1 != 0 {
		g = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if P != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Q == 1 {
		g = c
		goto a
	}
	v = 1
	w = t&131071 + v
	R = 0
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(S)>>(uint(w)%32))&v == R {
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
a:
	e = g
c:
	if e != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
	x = 124
l:
	y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, x, y, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	h = y
b:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = d + 16
	m.StepsLeft = b
	return h
e:
	e = f
	goto c
f:
	e = f
	goto c
g:
	e = f
	goto c
h:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto c
i:
	if f != e {
		f = e
		goto d
	}
	goto j
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = *(*int64)(unsafe.Add(a, uint32(e+40)))
	if p&7 == 4 {
		goto n
	}
	if base.B2i32(p&128 == 0) == 0 {
		goto o
	}
	if base.B2i32(p&64 == 0) == 0 {
		goto p
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = Z + l
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = i
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aa
	m.StepsLeft = b - 1
	Fn5281(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = n
	if n != 0 {
		goto q
	}
	C = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	if o == 0 {
		h = l
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+792))
	*(*int32)(unsafe.Add(a, uint32(o)+792)) = ac - 1
	h = l
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(k == 25454080)|base.B2i32(k == 25454032)|base.B2i32(k == 25454056) != 0 {
		goto m
	}
	x = 624
	goto l
n:
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 417, z, 1)
	a = m.M
	b = m.StepsLeft
	h = z
	goto b
o:
	A = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, A, 1)
	a = m.M
	b = m.StepsLeft
	h = A
	goto b
p:
	B = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, B, 1)
	a = m.M
	b = m.StepsLeft
	h = B
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = ab
	goto r
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, f, ae, af, F, j, c, G, g, H, ag, ah, I, p, q, r int32
	var J, ai, aj, ak, al, am, s, an, ao, t, ap, K, L, aq, N, u int32
	var k, O, l, o, ar, v, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var d, P, h, Q, aC, aD, R, w, x, y, S, aE, aF, aG, aH, aI int32
	var n, e, T, i, U, aJ, aK, V, z, A, B, W, aL, aM, aN, aO int32
	var aP, X, Y, Z, aQ, aR, aa int32
	var C, ab, ac, D, E int64
	ad = m.G0
	f = ad - 16
	m.G0 = f
	if l2 != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -515396075520
	n = 0
	E = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = E
	if uint64(E) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if T != l0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(n) < uint32(i) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+196))
	V = aK + i
	if uint32(V) < uint32(n) {
		goto f
	}
	z = 1
	A = V
l:
	if uint32(n) < uint32(i) {
		goto m
	}
	B = i
n:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	if uint32(z) < uint32(A) {
		goto o
	}
	W = z
p:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = W - B
q:
	X = l0 + 48
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = base.I64_extend_i32_u(X)
	Y = l4 * l5
	if Y == 0 {
		goto e
	}
	base.MemoryFill(m, X, int32(0), Y)
e:
	aa = 1
r:
	m.G0 = f + 16
	m.StepsLeft = b
	return aa
s:
	Z = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	aR = Fn5308(m, aQ+104, l1, l2, l0)
	a = m.M
	b = m.StepsLeft
	if aR == Z {
		aa = Z
		goto r
	}
	goto e
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.B2i32(F != 25489032)&base.B2i32(F != 25489056) == 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(l2) | -498216206336
	j = 0
	C = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = C
	if uint64(C) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if G != l0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(j) < uint32(g) {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+196))
	I = ah + g
	if uint32(I) < uint32(j) {
		goto g
	}
	p = 1
	q = I
w:
	if uint32(j) < uint32(g) {
		goto x
	}
	r = g
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = r
	if uint32(p) < uint32(q) {
		goto z
	}
	J = p
A:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = J - r
B:
	s = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.B2i32(t == 25454080)|base.B2i32(t == 25454032)|base.B2i32(t == 25454056) != 0 {
		goto C
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap != 0 {
		goto D
	}
	K = 24
E:
	L = s + K
F:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = base.I64_extend_i32_u(L + l3)
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(base.B2i32(u == 25454080)|base.B2i32(u == 25454032) == 0)&base.B2i32(u != 25454056) != 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2+32)))
	if base.B2i32(ab&-4294967296 == -498216206336)&base.B2i32(ab&4294967295 != 0) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(l0) | -498216206336
	k = 2
	O = l2 + 32
	ac = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(ac) < 18446743571198377984 {
		goto d
	}
	l = base.I32_wrap_i64(ac)
	o = l & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+32))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if as == 0 {
		goto d
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(at)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if au == 1 {
		goto G
	}
H:
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, az, l, aB)
	a = m.M
	b = m.StepsLeft
d:
	D = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(O))) = D
	if uint64(D) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if P != l2 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(k) < uint32(h) {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+196))
	R = aD + h
	if uint32(R) < uint32(k) {
		goto h
	}
	w = 3
	x = R
J:
	if uint32(k) < uint32(h) {
		goto K
	}
	y = h
L:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = y
	if uint32(w) < uint32(x) {
		goto M
	}
	S = w
N:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = S - y
O:
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25516600
	goto u
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto B
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ai != 1 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if aj != 0 {
		goto b
	}
	if G != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	al = *(*int32)(unsafe.Add(a, uint32(c)+172))
	am = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(al) < uint32(am) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	H = 1
	if uint32(H) < uint32(g) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+196))
	p = H
	q = ag + g
	goto w
x:
	r = j
	goto y
z:
	J = q
	goto A
Q:
	m.StepsLeft = b - 1
	ak = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto P
	}
	goto R
C:
	L = s
	goto F
D:
	K = 96
	goto E
G:
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+68))
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	if aw != ay {
		goto d
	}
	goto H
S:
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aE != 1 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if aF != 0 {
		goto c
	}
	if P != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l2
	aH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aH) < uint32(aI) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	Q = 3
	if uint32(Q) < uint32(h) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+196))
	w = Q
	x = aC + h
	goto J
K:
	y = k
	goto L
M:
	S = x
	goto N
T:
	m.StepsLeft = b - 1
	aG = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto S
	}
	goto U
V:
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aL != 1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if aM != 0 {
		goto a
	}
	if T != 0 {
		goto W
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aO) < uint32(aP) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	U = 1
	if uint32(U) < uint32(i) {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	z = U
	A = aJ + i
	goto l
m:
	B = n
	goto n
o:
	W = A
	goto p
W:
	m.StepsLeft = b - 1
	aN = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto V
	}
	goto i
	goto i
}
func Fn5350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, I, aA, k, aB, d, l, aC, t, J, K, aD, L, N, aE, u int32
	var aF, n, O, v, P, Q, aG, aH, R, aI, aJ, aK, aL, e, aM, w int32
	var S, T, aN, U, aO, x, V, W, aP, aQ, X, Y, aR, p, y, Z int32
	var aS, z, aT, c, aa, aU, A, f, i, aV, ab, ac, aW, ad, ae, aX int32
	var af, ag, g, B, q, aY, aZ, j, ah, ai, aj, o, C, ak, al, am int32
	var an, ao, ap, a0, D, aq, a1, a2, r, a3, ar, a4, as, a5, a6, a7 int32
	var E, a8, h, at, a9, au, F, av, ba, aw, G, ax, s, H, ay int32
	_, _, _, _, _ = a1, a2, a5, a6, a7
	if 32769 <= uint32(l1) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1313)))
	if uint32(l3) < uint32(aB) {
		goto k
	}
	m.StepsLeft = b - 1
	aT = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aT
c:
	if c != 0 {
		goto l
	}
m:
	ay = 0
n:
	m.StepsLeft = b
	return ay
j:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = az + I
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, 0, I)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aA - 1
	m.StepsLeft = b
	return 0
k:
	d = k + 1424
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	J = t + 24
	if uint32(J) <= uint32(aC) {
		goto o
	}
	u = 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	O = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if O == 99 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aJ+832, O)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, _consts[33]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aK))))
	if aL != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	S = w + 8
	T = w + 24
	if uint32(T) <= uint32(aM) {
		goto q
	}
	m.StepsLeft = b - 1
	aO = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if aO != 99 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	V = x + 8
	W = x + 24
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aP) < uint32(W) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(x))) = u | d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	if X != 200 {
		p = V
		goto b
	}
	Y = V
r:
	y = e
	Z = Y
s:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = d
	z = Z
h:
	c = z
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	K = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = d | K
	aD = *(*int32)(unsafe.Add(a, uint32(k)+1440))
	L = aD + K
	*(*int32)(unsafe.Add(a, uint32(k)+1440)) = L
	N = t + 8
	if L != 200 {
		c = N
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1432)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = d
	c = N
	goto c
b:
	z = p
	goto h
p:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	P = v + 8
	Q = v + 24
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(aG) < uint32(Q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(v))) = u | d
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	if R != 200 {
		p = P
		goto b
	}
	y = n
	Z = P
	goto s
t:
	z = 0
	goto h
a:
	m.StepsLeft = b - 1
	aR = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	p = aR
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = u | d
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	if U == 200 {
		Y = S
		goto r
	}
	p = S
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l2 != 0 {
		goto u
	}
	aa = 0
v:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if uint32(l1) < 3 {
		ay = c
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	f = (l1<<2 + 7) & 524280
	if base.B2i32(A == 0)|base.B2i32(1024 < uint32(f)) != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = ab + f
	if uint32(aV) < uint32(ac) {
		goto w
	}
	af = ab
	ag = ac
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	m.StepsLeft = b
	return c
u:
	aa = 8
	goto v
d:
	g = aU + 996
	B = 0
	q = base.B2i32(A != B)
	if 1044481 <= uint32(f) {
		goto y
	}
	if uint32(f) <= 4080 {
		goto z
	}
	j = (f + 4095) & 2093056
	ah = 28 - base.I32_clz(j-1)
	m.StepsLeft = b - 1
	ai = Fn3409(m, g, j, ah, 16, q)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto A
	}
	o = ai
B:
	C = o & -1048576
	ak = int32(uint32(o)>>15) & 28
	al = C | ak
	am = 1
	an = 12
	ao = int32(uint32(o) >> (uint(an) % 32))
	ap = am << (uint(ao) % 32)
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+52))
	*(*int32)(unsafe.Add(a, uint32(al)+52)) = int32(int64(ap) | int64(a0))
	D = ao&255 + int32(uint32(j)>>(uint(an)%32)) - am
	aq = int32(uint32(D) >> 5)
	if uint32(D) < 256 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10874(m, aq, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	aW = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if aW != 99 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = ad + f
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aX) < uint32(ae) {
		goto d
	}
	af = ad
	ag = ae
	goto x
e:
	if s != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(H))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	goto m
y:
	m.StepsLeft = b - 1
	aY = Fn3407(m, g, f, q, 0)
	a = m.M
	b = m.StepsLeft
	s = aY
	goto e
z:
	m.StepsLeft = b - 1
	aZ = Fn3408(m, g, f, q, 0)
	a = m.M
	b = m.StepsLeft
	s = aZ
	goto e
i:
	s = ax
	goto e
A:
	m.StepsLeft = b - 1
	aj = Fn3410(m, g, j, ah, q)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		ax = B
		goto i
	}
	o = aj
	goto B
f:
	ax = o
	goto i
C:
	a1 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C+aq<<2)+84)), base.Ui32(int32(1)<<(uint(D)%32))))
	if A != B {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = 48
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+48))))
	a7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(as)+48)), base.Ui32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+136))
	if a8 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	au = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if au == -1 {
		goto F
	}
	F = au
G:
	if uint32(F) <= uint32(at) {
		goto H
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+72))))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aw == -1 {
		goto I
	}
	G = aw
J:
	if uint32(av) < uint32(G) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, E, h, 29, av, G)
	a = m.M
	b = m.StepsLeft
g:
	goto f
E:
	a2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C+ak)+116)), base.Ui32(ap)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	ar = a3 + j
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = ar
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(ar) <= uint32(a4<<3) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3683(m, r+4992)
	a = m.M
	b = m.StepsLeft
	goto f
F:
	F = a9
	goto G
H:
	m.StepsLeft = b - 1
	Fn3485(m, E, h, 5, at, F)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	G = ba
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b
	return c
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ab, z, k, l, ac, ad, f, A, B, ae, af, o, C, ag, p int32
	var D, q, E, r, F, G, H, I, ah, g, ai, c, h, aj, s, J int32
	var K, ak, L, N, al, t, am, i, O, u, P, Q, an, ao, R, ap int32
	var aq, ar, as, d, at, v, S, T, au, U, av, w, V, W, aw, ax int32
	var X, Y, ay, n, x, Z, az, y, aA, e, aa, aB int32
	_ = af
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	z = 8
	k = ab & z
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if int32(uint32(k^ac&z)>>3) == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f != A {
		goto g
	}
	B = f<<2 - 4
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = base.B2i32(uint32(f) < 3)
	if uint32(f) < 3 {
		goto h
	}
	o = ae
i:
	if o != 0 {
		goto j
	}
	C = 4
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(f) < 3 {
		goto l
	}
	p = ag
m:
	if p != 0 {
		goto n
	}
	D = 4
o:
	q = B + C
	E = f + 1
	r = D + B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E - 1
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = 4
	if G == H {
		q = q - I
		E = F
		r = r - I
		goto p
	}
	if uint32(G) < uint32(H) {
		goto d
	}
r:
	m.StepsLeft = b - 1
	ah = Fn5356(m, l0, l2, l1, base.B2i32(k == 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ah
f:
	m.StepsLeft = b - 1
	ad = Fn5354(m, l0, l1, l2, base.B2i32(k != 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ad
d:
	m.StepsLeft = b - 1
	aB = Fn5356(m, l0, l1, l2, base.B2i32(k != 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aB
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1313)))
	if ai != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aA = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = aA
c:
	if e == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	aa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	m.StepsLeft = b
	return e
g:
	if f-A < 0 {
		goto r
	}
	goto d
h:
	o = j + 8
	goto i
j:
	C = o
	goto k
l:
	p = l + 8
	goto m
n:
	D = p
	goto o
s:
	c = g + 1424
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	J = s + 24
	if uint32(J) <= uint32(aj) {
		goto u
	}
	t = 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	O = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if O == 99 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aq+832, O)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, _consts[33]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(am+ar))))
	if as != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = v + 8
	T = v + 24
	if uint32(T) <= uint32(at) {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if av != 99 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	V = w + 8
	W = w + 24
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aw) < uint32(W) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int32)(unsafe.Add(a, uint32(w))) = t | c
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	if X != 200 {
		n = V
		goto b
	}
	Y = V
x:
	x = d
	Z = Y
y:
	az = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = c
	y = Z
e:
	e = y
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c | K
	ak = *(*int32)(unsafe.Add(a, uint32(g)+1440))
	L = ak + K
	*(*int32)(unsafe.Add(a, uint32(g)+1440)) = L
	N = s + 8
	if L != 200 {
		e = N
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1432)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = c
	e = N
	goto c
b:
	y = n
	goto e
v:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	P = u + 8
	Q = u + 24
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(an) < uint32(Q) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = t | c
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if R != 200 {
		n = P
		goto b
	}
	x = i
	Z = P
	goto y
z:
	y = 0
	goto e
a:
	m.StepsLeft = b - 1
	ay = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	n = ay
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(v))) = t | c
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	if U == 200 {
		Y = S
		goto x
	}
	n = S
	goto b
t:
	m.StepsLeft = b
	return 0
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, z, k, A, l, ad, ae, f, B, C, af, ag, o, D, ah int32
	var p, E, q, F, r, G, H, I, J, ai, g, aj, c, h, ak, s int32
	var K, L, al, N, O, am, t, an, i, P, u, Q, R, ao, ap, S int32
	var aq, ar, as, at, d, au, v, T, U, av, V, aw, w, W, X, ax int32
	var ay, Y, Z, az, n, x, aa, aA, y, aB, e, ab, aC int32
	_ = ag
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	z = 8
	k = ac & z
	A = 3
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if int32(uint32(k)>>(uint(A)%32)) != int32(uint32(ad&z)>>(uint(A)%32)) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f != B {
		goto g
	}
	C = f<<2 - 4
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = base.B2i32(uint32(f) < 3)
	if uint32(f) < 3 {
		goto h
	}
	o = af
i:
	if o != 0 {
		goto j
	}
	D = 4
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(f) < 3 {
		goto l
	}
	p = ah
m:
	if p != 0 {
		goto n
	}
	E = 4
o:
	q = C + D
	F = f + 1
	r = E + C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = 4
	if H == I {
		q = q - J
		F = G
		r = r - J
		goto p
	}
	if uint32(H) < uint32(I) {
		goto d
	}
r:
	m.StepsLeft = b - 1
	ai = Fn5356(m, l0, l2, l1, base.B2i32(k == 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ai
f:
	m.StepsLeft = b - 1
	ae = Fn5354(m, l0, l1, l2, base.B2i32(k != 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ae
d:
	m.StepsLeft = b - 1
	aC = Fn5356(m, l0, l1, l2, base.B2i32(k != 0))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aC
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1313)))
	if aj != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aB = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = aB
c:
	if e == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ab))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	m.StepsLeft = b
	return e
g:
	if f-B < 0 {
		goto r
	}
	goto d
h:
	o = j + 8
	goto i
j:
	D = o
	goto k
l:
	p = l + 8
	goto m
n:
	E = p
	goto o
s:
	c = g + 1424
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	K = s + 24
	if uint32(K) <= uint32(ak) {
		goto u
	}
	t = 1
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	P = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if P == 99 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ar+832, P)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[33]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(an+as))))
	if at != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	T = v + 8
	U = v + 24
	if uint32(U) <= uint32(au) {
		goto w
	}
	m.StepsLeft = b - 1
	aw = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if aw != 99 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	W = w + 8
	X = w + 24
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ax) < uint32(X) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(w))) = t | c
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if Y != 200 {
		n = W
		goto b
	}
	Z = W
x:
	x = d
	aa = Z
y:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = c
	y = aa
e:
	e = y
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	L = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c | L
	al = *(*int32)(unsafe.Add(a, uint32(g)+1440))
	N = al + L
	*(*int32)(unsafe.Add(a, uint32(g)+1440)) = N
	O = s + 8
	if N != 200 {
		e = O
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1432)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = c
	e = O
	goto c
b:
	y = n
	goto e
v:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = u + 8
	R = u + 24
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ao) < uint32(R) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(u))) = t | c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	if S != 200 {
		n = Q
		goto b
	}
	x = i
	aa = Q
	goto y
z:
	y = 0
	goto e
a:
	m.StepsLeft = b - 1
	az = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	n = az
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(v))) = t | c
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	if V == 200 {
		Z = T
		goto x
	}
	n = T
	goto b
t:
	m.StepsLeft = b
	return 0
}
func Fn5425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, y, z, o, A, B, C, p, D, E, q, r, d, F, i int32
	var e, j, f, s, G, H, g, h, I, J, t, u, v, w, K, x int32
	var L, c, k, N int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5426(m, l0)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if o == A {
		goto e
	}
	p = o
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(E+p<<2))) = D
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	d = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F|base.B2i32(d == q) != 0 {
		goto a
	}
	i = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if j != i {
		goto g
	}
	if e == 4 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 4
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = e
	f = e
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = G
	if r == s {
		goto a
	}
	g = f
	h = f + d<<2 - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	t = 4
	u = g + t
	v = h - t
	if uint32(u) < uint32(v) {
		g = u
		h = v
		goto i
	}
a:
	w = 1
	m.StepsLeft = b - 1
	K = Fn11036(m, l0+152, w, w)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, _consts[36]))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return l ^ 1
j:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G0
	c = L - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8466597
	k = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, k, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, N, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = k
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b - 1
	B = Fn3781(m, l0+140)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = C
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	goto h
g:
	if e != 4 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	f = i
	goto b
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, k, r, y, s, b, f, z, e, i, A, B, j, l, n, o int32
	var C, D, p, E, F, c, g, t, G, H, I, u, h, J, K, L int32
	var v, w, N, O, q, P, Q, R int32
	_ = z
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l2) < uint32(k) {
		goto e
	}
	r = k
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto g
	}
	s = 0
h:
	if k != 0 {
		goto i
	}
	b = 0
j:
	f = l2 - b
	z = base.B2i32(l2 == b)
	if l2 == b {
		c = 0
		g = 0
		goto b
	}
	e = f + (0-f)&7 + 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(A) < uint32(e) {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = (0-l)&7 + l
	o = n + e
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(C) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	if n != 0 {
		c = n
		g = e
		goto b
	}
c:
	m.StepsLeft = d - 1
	D = Fn2611(m, i, e)
	a = m.M
	d = m.StepsLeft
	p = D
l:
	if p != 0 {
		c = p
		g = e
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E == 0 {
		F = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(F)
		m.StepsLeft = d
		return
	}
a:
	m.StepsLeft = d
	return
e:
	r = l2
	goto f
g:
	s = r
	goto h
i:
	b = s
	goto j
b:
	if b != 0 {
		goto m
	}
	u = l1
n:
	if l2 == b {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c != h+J+8 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K + g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = L
o:
	if f != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R - f
	goto a
k:
	m.StepsLeft = d - 1
	B = Fn2612(m, i, e)
	a = m.M
	d = m.StepsLeft
	p = B
	goto l
m:
	if b != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I - b
	u = l1 + b
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, t+G-H+8, l1, b)
	goto s
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = g - 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == v {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	q = c
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto u
p:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, q+P-Q+8, u, f)
	goto q
}
func Fn5503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, f, d, r, G, H, s, t, I, J, K, e, j, L, u int32
	var v, w, x, k, y, z, l, n, o, h, A, p, q, i, N, B int32
	var O, P, C, D, Q, R, E int32
	var F, S int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if f == 0 {
		goto e
	}
	u = g + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(k == 0)|base.B2i32(k != y) != 0 {
		p = k
		q = y
		goto b
	}
	z = 1
	l = w + z
	n = x + z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h == 0 {
		p = h
		q = o
		goto b
	}
	A = 1
	if h == o {
		l = l + A
		n = n + A
		goto g
	}
	p = h
	q = o
b:
	if p-q != 0 {
		goto h
	}
	C = u
i:
	D = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	E = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return Q
d:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	d = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 86400
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 3
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = F
	S = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = S
	G = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = F
	m.StepsLeft = b - 1
	Fn6460(m, d)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	s = H - r
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = d
	if t == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6462(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if J != 0 {
		goto a
	}
o:
	K = m.G0
	e = K - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8469150
	j = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, j, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, L, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = j
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 0
	goto o
m:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 3
	i = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = c
	if i == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	B = N - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O + 1
	m.StepsLeft = b - 1
	Fn6460(m, f)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	C = P
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn5529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, P, x, g, Q, R, S, T, e, U, V, W, y, j, k, X int32
	var Y, Z, aa, z, o, ab, ac, A, ad, B, h, ae, af, ag, ah, C int32
	var p, D, ai, E, aj, F, ak, q, al, G, H, am, an, ao, ap, c int32
	var aq, ar, as, at, r, s, au, av, aw, I, i, ax, ay, az, aA, aB int32
	var aC, aD, J, t, aE, aF, K, aG, L, N, aH, aI, aJ, aK, u, v int32
	var aL, aM, aN, w, aO, aP, aQ, aR, aS, aT, aU, O, f, aV, l, aW int32
	var aX, n, aY int32
	var aZ, a0, a1 int64
	d = 0
	P = m.G0
	x = 16
	g = P - x
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+388))
	T = m.G0
	e = T - x
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	V = *(*int32)(unsafe.Add(a, uint32(U)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V+56)))
	y = W + 488
	j = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if j == d {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+236))
	m.StepsLeft = b - 1
	Fn6986(m, e+8, j, Z)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aa == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z&24 != 0 {
		goto c
	}
	o = int32(uint32(z) >> 8)
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	A = int32(uint32(ac)>>6) & 31
	if uint32(A) <= uint32(o) {
		goto f
	}
	B = j + o<<3 + 16
g:
	h = 0
	aZ = *(*int64)(unsafe.Add(a, uint32(B)))
	if aZ != base.I64_extend_i32_u(k)|-498216206336 {
		c = h
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	Fn6986(m, e+8, k, ag|4)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ah == 0 {
		c = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C&8 == 0 {
		c = h
		goto a
	}
	p = int32(uint32(C) >> 8)
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = int32(uint32(ai)>>6) & 31
	if uint32(p) < uint32(E) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = aj + (p-E)<<3
i:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		c = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(al)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 25515568)&base.B2i32(H != 25515592) != 0 {
		c = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if an != ao {
		c = h
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn5690(m, q, S)
	a = m.M
	b = m.StepsLeft
	c = ap
a:
	m.G0 = e + 16
	if c == 0 {
		f = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	as = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+492))
	r = -48
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	if 97 <= uint32(s) {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	av = *(*int32)(unsafe.Add(a, uint32(au)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av+56)))
	I = aw + s<<3
	i = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i != 0 {
		goto l
	}
m:
	N = r + 4
	if N != 0 {
		r = N
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+488))
	u = -48
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	if 97 <= uint32(v) {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+56)))
	w = *(*int32)(unsafe.Add(a, uint32(aN+v<<3)))
	if w != 0 {
		goto p
	}
d:
	O = u + 4
	if O != 0 {
		u = O
		goto n
	}
	f = 1
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
o:
	aX = m.G0
	n = aX - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	m.StepsLeft = b - 1
	aY = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = aY
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G0
	l = aV - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 1
	goto a
f:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = ad + (o-A)<<3
	goto g
c:
	c = 0
	goto a
h:
	F = k + p<<3 + 16
	goto i
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az != at {
		f = d
		goto b
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+236))
	m.StepsLeft = b - 1
	Fn6986(m, g+8, i, aC)
	a = m.M
	b = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aD == 0 {
		f = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J&24 != 0 {
		f = d
		goto b
	}
	t = int32(uint32(J) >> 8)
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	K = int32(uint32(aF)>>6) & 31
	if uint32(t) < uint32(K) {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = aG + (t-K)<<3
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(L)))
	if a1 != a0|-498216206336 {
		f = d
		goto b
	}
	goto m
q:
	L = i + t<<3 + 16
	goto r
p:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ != aK {
		f = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[39])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = b - 1
	Fn6986(m, g+8, w, aT|4)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aU != 0 {
		f = d
		goto b
	}
	goto d
	goto d
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, u, g, c, W, X, v, w, h, Y, Z, x, aa, ab, ac, ad int32
	var f, y, k, ae, af, z, ag, ah, ai, aj, ak, al, am, an, ao, i int32
	var A, B, C, l, ap, D, aq, j, ar, as, n, E, F, G, o, at int32
	var p, au, av, aw, H, ax, d, ay, I, J, az, aA, K, q, L, aB int32
	var N, aC, aD, aE, aF, e, O, P, r int32
	var s, Q, R, S, T, U, t int64
	V = m.G0
	u = 16
	g = V - u
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2 + u
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(s == -506806140923))
	if s&-4294967296 != -498216206336 {
		goto e
	}
	c = base.I32_wrap_i64(s)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(uint32(v) < 25493792)|base.B2i32(25494656 <= uint32(v)) == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if av&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aw = Fn5044(m, l0, 3513, 3516, g+4)
	a = m.M
	b = m.StepsLeft
	r = aw
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
h:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = g + 4
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ay - 16
	U = *(*int64)(unsafe.Add(a, uint32(I)))
	if U&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, 1, I, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 32
	r = 0
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if w != 0 {
		j = w
		goto c
	}
	h = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y-16))))
	if Z&8 != 0 {
		f = h
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if Q&-4294967296 == -515396075520 {
		f = h
		goto b
	}
	x = base.I32_wrap_i64(Q)
	if x == 0 {
		f = h
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if base.B2i32(R&8 == 0) == 0 {
		goto k
	}
	if R&16 == 0 {
		f = h
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aa != 0 {
		f = h
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if ab != 0 {
		f = h
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if ac != 0 {
		f = 1
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	f = base.B2i32(ad != 0)
b:
	y = f
l:
	if y != 0 {
		T = -541165879296
		goto m
	}
	k = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae-16))))
	if af&8 == k {
		j = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 25489056 {
		j = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aj == 0 {
		j = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z+16)))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	am = *(*int32)(unsafe.Add(a, uint32(c+32)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto n
	}
	A = 25494368
	if uint32(i) < uint32(A) {
		goto o
	}
	B = A
p:
	if uint32(i) < 25494080 {
		goto q
	}
	C = B
r:
	l = base.I32_div_s(i-C, int32(24))
	if base.B2i32(14 < uint32(l))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(l)%32))&1 == 0) != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[41])))
	D = ap
t:
	aq = base.I32_div_u_s(al-am, D)
	j = aq
c:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	E = 25494368
	if uint32(n) < uint32(E) {
		goto u
	}
	F = E
v:
	if uint32(n) < 25494080 {
		goto w
	}
	G = F
x:
	o = base.I32_div_s(n-G, int32(24))
	if base.B2i32(14 < uint32(o))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(o)%32))&1 == 0) != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[42])))
	p = at * j
	if p < 0 {
		goto y
	}
	S = base.I64_extend_i32_u(p) | -541165879296
z:
	T = S
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = T
	r = 1
	goto f
k:
	y = 1
	goto l
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = 1
	goto t
o:
	B = 25494080
	goto p
q:
	C = 25493792
	goto r
u:
	F = 25494080
	goto v
w:
	G = 25493792
	goto x
y:
	S = base.I64_reinterpret_f64(base.F64_convert_i32_u(p))
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	L = Fn5683(m, l0, J, d+28)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto B
	}
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	if O == P {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	J = base.I32_wrap_i64(U)
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(K == 25515568)|base.B2i32(K == 25515592) != 0 {
		goto A
	}
	goto j
B:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int64)(unsafe.Add(a, uint32(aB-8)))
	if 18446743528248705024 <= uint64(t) {
		goto D
	}
	N = 0
E:
	switch N {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto C
H:
	e = 8477382
	goto a
I:
	e = 8534366
	goto a
J:
	aC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto a
K:
	e = 8411591
	goto a
M:
	e = 8479425
	goto a
L:
	e = 8493787
	goto a
F:
	e = 8480040
	goto a
G:
	e = 8529440
	goto a
D:
	N = base.I32_wrap_i64(int64(uint64(t)>>32)) & 15
	goto E
}
func Fn6411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ao, d, ap, C, aq, ar, as, D, at, au, e, i, E, F, G, r int32
	var H, k, l, I, J, s, t, av, n, o, K, aw, L, u, N, O int32
	var ax, P, ay, az, aA, Q, aB, p, R, v, aC, S, aD, T, U, aE int32
	var aF, aG, aH, V, j, W, X, aI, Y, f, aJ, b, aK, Z, aa, ab int32
	var ac, aL, w, ad, aM, ae, aN, x, af, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, g, ag, aX, aY, aZ, ah, a0, a1, ai, a2, h, a3, a4, a5 int32
	var a6, aj, ak, al, y, a7, z, am, A, a8, B, an, a9, ba int32
	var bb, bc, q, bd, be int64
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ap&1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if ar&128 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	m.StepsLeft = c - 1
	Fn7027(m, d+8, as+2448, d+28)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if e == 0 {
		goto a
	}
	if l4&16 != 0 {
		goto b
	}
	i = int32(uint32(l4) >> 12)
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(i) < uint32(E) {
		goto g
	}
	l = i + 1
	I = l << 2
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	t = Fn1064(m, J, I)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = t
	o = av
i:
	if l == o {
		goto f
	}
	K = (l - o) << 2
	if K == 0 {
		goto f
	}
	base.MemoryFill(m, n+o<<2, int32(0), K)
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	aw = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	L = n
	u = int32(uint32(l4)>>7) & 30
	N = aw
j:
	O = i << 2
	*(*int32)(unsafe.Add(a, uint32(L+O))) = N & int32(int64(int32(3)<<(uint(u)%32))^int64(int32(-1)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	P = ax + O
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(int64(ay) | int64(int32(1)<<(uint(u)%32)))
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if l4&16 == 0 {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if U&16384 != 0 {
		goto m
	}
	V = U
n:
	if V&2048 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = j & 7
	if W == 0 {
		goto o
	}
	X = 1
	if j&X != 0 {
		q = base.I64_extend_i32_u(int32(uint32(j)>>(uint(X)%32))) | -541165879296
		goto e
	}
	if W != 4 {
		q = -523986010112
		goto e
	}
	q = base.I64_extend_i32_u(j&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	Y = 8500780
	f = 0
	aJ = m.G0
	b = aJ - 48
	m.G0 = b
	m.StepsLeft = c - 1
	aK = Fn1018(m, Y)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Z = Fn5980(m, l0, Y, aK, f)
	a = m.M
	c = m.StepsLeft
	aa = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if Z != 0 {
		goto p
	}
	aj = ab
	ak = aa
	al = f
q:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	m.G0 = b + 48
	if al == 0 {
		goto r
	}
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
d:
	m.G0 = d + 32
	m.StepsLeft = c
	return
b:
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az & int32(int64(int32(3)<<(uint(k)%32))^int64(int32(-1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aA + G
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = int32(int64(aB) | int64(int32(2)<<(uint(k)%32)))
	m.StepsLeft = c - 1
	Fn7019(m, e, l0, l4, 8394721)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = i << 2
	r = F + G
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	k = int32(uint32(l4)>>7) & 30
	switch int32(uint32(H)>>(uint(k)%32)) & 3 {
	case 0:
		L = F
		u = k
		N = H
		goto j
	case 1:
		goto t
	default:
		goto b
	}
h:
	m.StepsLeft = c - 1
	s = Fn1061(m, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		n = s
		o = E
		goto i
	}
	goto b
k:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	v = int32(uint32(l4) >> 8)
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = int32(uint32(aC)>>6) & 31
	if uint32(v) < uint32(S) {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = aD + (v-S)<<3
v:
	bc = *(*int64)(unsafe.Add(a, uint32(T)))
	if bb == bc {
		goto d
	}
	goto l
u:
	T = p + v<<3 + 16
	goto v
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn6409(m, l0, p, aE)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	V = aH
	goto n
o:
	q = base.I64_extend_i32_u(j) | -489626271744
	goto e
p:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	aL = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	w = b + 32
	m.StepsLeft = c - 1
	ad = Fn5436(m, l0, 8637760, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	if ad == ac {
		h = f
		goto c
	}
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd | -489626271744
	ae = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	x = b + 16
	af = b + 40
	m.StepsLeft = c - 1
	aO = Fn5491(m, l0, x, 8523187, af)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aO == 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be | -498216206336
	m.StepsLeft = c - 1
	aS = Fn5491(m, l0, x, 8428180, af)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aS == 0 {
		h = f
		goto c
	}
	m.StepsLeft = c - 1
	aV = Fn5491(m, l0, x, 8536946, d+16)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		h = f
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = *(*int32)(unsafe.Add(a, uint32(aW)+748))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ag == aX {
		goto w
	}
	ah = ag
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a0+ah<<2))) = a1
	ai = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a2 + ai
	h = ai
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = a6
	ak = a5
	al = h
	goto q
y:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	h = f
	goto c
w:
	m.StepsLeft = c - 1
	aY = Fn1539(m, g+16)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ah = aZ
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	y = l0 + 1104
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if y == a7 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	A = l0 + 1128
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if A == a8 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto s
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = z + 3936
	am = *(*int32)(unsafe.Add(a, uint32(z)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+3940)) = y
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = B + 3816
	an = *(*int32)(unsafe.Add(a, uint32(B)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+3820)) = A
	goto C
}
func Fn6458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, x, y, d, z, i, I, J, q, K, A, r, s, c, e, t int32
	var B, C, L, N, O, f, u, v, w, D, E, g, P, h, Q, R int32
	var S, F, T, j, U, G, V, k, W, X, l, Y, Z, n, aa, ab int32
	var o, ac, ad, p, ae int32
	var af, ag, ah, ai, aj int64
	H = m.G0
	x = H - 32
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto c
	}
	F = 0
	T = m.G0
	j = T - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	m.StepsLeft = b - 1
	U = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = U
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G0
	p = ad - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	m.StepsLeft = b - 1
	ae = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	m.StepsLeft = b - 1
	ac = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = m.G0
	n = Z - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	m.StepsLeft = b - 1
	aa = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = aa
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = m.G0
	l = X - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	m.StepsLeft = b - 1
	Y = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = 0
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = W
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 12
	i = d + y*z - z
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(K+q*12-8)))
	A = 1
	r = q - A
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	s = A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = s << 1
	if uint32(r) <= uint32(c) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) <= uint32(c) {
		goto g
	}
	t = c - 1
	if uint32(e) <= uint32(t) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = 12
	L = *(*int32)(unsafe.Add(a, uint32(B+c*C)))
	N = *(*int32)(unsafe.Add(a, uint32(B+t*C)))
	if uint32(L) <= uint32(N) {
		goto a
	}
	f = e
	u = c | 1
j:
	v = s - 1
	if uint32(f) <= uint32(v) {
		goto e
	}
	w = u - 1
	if uint32(f) <= uint32(w) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 12
	g = D + v*E
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = D + w*E
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Q) <= uint32(P) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	s = u
	goto i
k:
	m.G0 = x + 32
	m.StepsLeft = b
	return
b:
	goto k
a:
	if uint32(r) < uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = O
	u = c
	goto j
}
func Fn6489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, r, h, i, A, j, B, C, D, E, F, G, H, I, J, K int32
	var b, s, g, t, L, N, u, k, l, n, v, O, P, Q, R, S int32
	var T, w, U, V, e, x, W, X, Y, Z, aa, o, y, ab, ac, ad int32
	var p, ae, af, ag, f, q, ah int32
	var z int64
	_, _ = V, ae
	if l1 == 2 {
		goto e
	}
	d = 3
f:
	r = l0 + d<<3 + 16
	z = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(z)
	i = h & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if B == 0 {
		goto a
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if D == 1 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, I, h, K)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(l2) | -498216206336
	b = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if b == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if s != l0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(d) < uint32(g) {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	u = N + g
	if uint32(u) < uint32(d) {
		goto c
	}
	k = d + 1
	l = u
j:
	if uint32(d) < uint32(g) {
		goto k
	}
	n = g
l:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	if uint32(k) < uint32(l) {
		goto m
	}
	v = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v - n
	m.StepsLeft = c
	return
e:
	d = 4
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto a
	}
	goto h
o:
	ag = m.G0
	f = ag - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	q = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, q, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, ah, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = q
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = c
	return
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if O != 1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if P != 0 {
		goto b
	}
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(R) < uint32(S) {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if T == 0 {
		goto r
	}
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+256))
	x = *(*int32)(unsafe.Add(a, uint32(e)+144))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X == 3 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if Y != 99 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = aa - 1
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(y) <= uint32(o) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = ac - -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	p = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p)+1260)), base.Ui32(int32(1))))
	af = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+1276)), uint32(af))
	m.StepsLeft = c - 1
	Fn7353(m, p)
	a = m.M
	c = m.StepsLeft
d:
	goto b
i:
	t = d + 1
	if uint32(t) < uint32(g) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	k = t
	l = L + g
	goto j
k:
	n = d
	goto l
m:
	v = l
	goto n
p:
	m.StepsLeft = c - 1
	Q = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto o
	}
	goto q
r:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(w)
	U = *(*int32)(unsafe.Add(a, uint32(b)+252))
	V = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+2284)), base.Ui32(w)))
	goto s
t:
	m.StepsLeft = c - 1
	Fn10874(m, o, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6530(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aM, b, C, aN, D, aO, aP, aQ, aR, E, F, aS, G, p, aT, f int32
	var t, H, I, aU, d, J, i, j, K, L, N, aV, aW, O, u, aX int32
	var aY, aZ, P, Q, R, S, a0, T, a1, a2, a3, q, a4, a5, a6, U int32
	var V, W, a7, a8, X, a9, Y, ba, Z, bb, bc, bd, be, aa, ab, ac int32
	var ad, ae, n, af, ag, bf, ah, v, bg, g, w, bh, bi, bj, bk, bl int32
	var ai, o, aj, bm, bn, ak, al, am, bo, an, bp, bq, br, ao, ap, aq int32
	var ar, as, at, au, r, bs, h, x, av, aw, bt, e, ax, k, l, ay int32
	var az, aA, bu, bv, aB, y, bw, bx, by, aC, aD, aE, aF, bz, aG, bA int32
	var bB, bC, s, bD, bE, bF, aH, aI, aJ, aK, bG, bH, z, A, B, aL int32
	aM = m.G0
	b = aM - 32
	m.G0 = b
	C = l1 - 12
	if C == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+96))
	if ba != 0 {
		goto p
	}
	Z = X + 72
	m.StepsLeft = c - 1
	bb = Fn6632(m, l0, Z, 12, 1)
	a = m.M
	c = m.StepsLeft
	if bb == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+56)))
	aa = be
r:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	if ab == 0 {
		goto s
	}
	ae = b + 12
	n = C * 24
	af = n + 25499616
	if af == 25377512 {
		goto t
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	au = 16
	r = b + au
	bs = m.G0
	h = bs - au
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if av == at {
		goto u
	}
	e = av
v:
	switch e {
	case 0, 9, 10, 11:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		k = 0
		l = e
		goto a
	case 5, 6, 7:
		goto y
	default:
	case 13, 14, 15:
		goto z
	case 17, 18, 19:
		goto A
	case 21, 22, 23:
		goto B
	case 25, 26, 27:
		ax = e
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return aL
o:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + D
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	aS = 25499616
	G = 16
	p = b + G
	aT = m.G0
	f = aT - G
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if H == F {
		goto C
	}
	d = H
D:
	switch d {
	case 0, 9, 10, 11:
		goto E
	case 1:
		goto F
	case 2, 3, 4:
		i = 0
		j = d
		goto b
	case 5, 6, 7:
		goto G
	default:
	case 13, 14, 15:
		goto H
	case 17, 18, 19:
		goto I
	case 21, 22, 23:
		goto J
	case 25, 26, 27:
		J = d
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	aL = W
	goto g
b:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if L == K {
		u = K
		goto i
	}
	N = 0
	aV = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if aV == N {
		u = N
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aW&128 != 0 {
		goto L
	}
	O = 1
M:
	u = O
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(b+D)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = c - 1
	P = Fn5881(m, l0, aS, aX, aY, i, aZ)
	a = m.M
	c = m.StepsLeft
	Q = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	if P != 0 {
		goto N
	}
	U = R
	V = Q
	W = E
O:
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	m.G0 = f + 16
	goto K
G:
	i = 2
	j = d
	goto b
h:
	i = 16
	j = J
	goto b
C:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if 16 < uint32(I) {
		J = 25
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[46]))))
	d = aU
	goto D
J:
	i = 12
	j = d
	goto b
I:
	i = 8
	j = d
	goto b
F:
	i = 7
	j = d
	goto b
H:
	i = 6
	j = d
	goto b
E:
	i = 4
	j = d
	goto b
L:
	O = 2
	goto M
N:
	S = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a0 != 0 {
		q = S
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if a1 == 0 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a2&16 == 0 {
		q = S
		goto c
	}
j:
	if t == 0 {
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	q = a3 & 1
c:
	m.StepsLeft = c - 1
	a4 = Fn1633(m, l0, (j+u)&255, q, f+12, t)
	a = m.M
	c = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = a6
	V = a5
	W = a4
	goto O
P:
	q = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	aL = z
	goto g
p:
	aa = Y
	goto r
q:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	z = 0
	A = bc
	B = l0 + 12
	goto d
s:
	z = 0
	A = ad
	B = ac
	goto d
k:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = aK
	A = bH
	B = bG
	goto d
t:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bf = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	ah = 16
	v = b + ah
	bg = m.G0
	g = bg - ah
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if w == ag {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if w != bk {
		goto l
	}
	m.StepsLeft = c - 1
	bl = Fn5435(m, l0, v)
	a = m.M
	c = m.StepsLeft
	ar = bl
Q:
	m.G0 = g + 16
	aK = ar
	goto k
R:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ai == 45 {
		goto S
	}
	o = ai
T:
	if base.B2i32(28 <= uint32(o))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(o)%32))&1 == 0) != 0 {
		goto R
	}
	aj = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[47])))
	m.StepsLeft = c - 1
	ak = Fn5881(m, l0, 25377512, bm, w, bn, aj)
	a = m.M
	c = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	if ak != 0 {
		goto U
	}
	ao = aj
	ap = am
	aq = al
V:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	ar = ao
	goto Q
S:
	o = 2
	goto T
U:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	an = 0
	m.StepsLeft = c - 1
	bp = Fn1633(m, l0, o, base.B2i32(bo != an), g+12, an)
	a = m.M
	c = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = bp
	ap = br
	aq = bq
	goto V
W:
	aK = aJ
	goto k
a:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	if az == ay {
		y = ay
		goto m
	}
	aA = 0
	bu = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if bu == aA {
		y = aA
		goto m
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))))
	if bv&128 != 0 {
		goto X
	}
	aB = 1
Y:
	y = aB
m:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	aC = Fn5881(m, l0, af, bw, bx, k, by)
	a = m.M
	c = m.StepsLeft
	aD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	if aC != 0 {
		goto Z
	}
	aH = aE
	aI = aD
	aJ = as
aa:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	m.G0 = h + 16
	goto W
y:
	k = 2
	l = e
	goto a
f:
	k = 16
	l = ax
	goto a
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))))
	if 16 < uint32(aw) {
		ax = 25
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[46]))))
	e = bt
	goto v
B:
	k = 12
	l = e
	goto a
A:
	k = 8
	l = e
	goto a
x:
	k = 7
	l = e
	goto a
z:
	k = 6
	l = e
	goto a
w:
	k = 4
	l = e
	goto a
X:
	aB = 2
	goto Y
Z:
	aF = 1
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if bz != 0 {
		s = aF
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	if aG == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if bA == 0 {
		goto n
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))))
	if bB&16 == 0 {
		s = aF
		goto e
	}
n:
	if x == 0 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s = bC & 1
e:
	m.StepsLeft = c - 1
	bD = Fn1633(m, l0, (l+y)&255, s, h+12, x)
	a = m.M
	c = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = bF
	aI = bE
	aJ = bD
	goto aa
ab:
	s = 0
	goto e
}
func Fn6630(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, h, j, c, e, s, t, k, u, v, w, l, x, y, z int32
	var A, B, C, D, E, F, n, i, o, d, f, G, H, p, I, J int32
	var K, q, L, N, O, P, Q, R, S, T, U int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r&1 != 0 {
		goto d
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	if o != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d-8)))
	p = H & -4
h:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if J == 0 {
		goto a
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if L == 1 {
		goto i
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
a:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U - 1
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	if j != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto b
	}
	e = c & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-8)))
	k = t & -4
m:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if v == 0 {
		goto b
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(w)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if x == 1 {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, C, c, E)
	a = m.M
	b = m.StepsLeft
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + 1
	goto a
j:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	k = e + 32
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if z != B {
		goto b
	}
	goto o
e:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	p = f + 32
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto a
	}
	goto c
	goto c
}
func Fn6649(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var e, D, s, b, p, d, t, u, v, w, x, y, q, g, E, F int32
	var G, h, i, z, j, r, k, l, H, I, n, o, J, K, A, B int32
	var C, c int32
	_ = D
	e = 0
	D = base.B2i32(l1 == 2)
	if l1 == 2 {
		goto d
	}
	s = 160
e:
	b = l0 + s
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) <= 1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if l1 == 2 {
		goto g
	}
	if 20 < uint32(t) {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(d) {
		goto h
	}
	y = d
i:
	q = 2
	g = y
b:
	if g == 0 {
		c = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+q<<2)+16))
	if uint32(g) <= uint32(E) {
		c = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == G {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h+p<<2-4)))
	z = p - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if z != 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		c = i
		goto a
	}
	r = 4
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != r {
		goto j
	}
	if k == 4 {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if j == 1 {
		c = i
		goto a
	}
	n = l
	o = l + j<<2 - 4
l:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	A = 4
	B = n + A
	C = o - A
	if uint32(B) < uint32(C) {
		n = B
		o = C
		goto l
	}
	c = i
a:
	m.StepsLeft = f
	return c
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8609046
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 184
	goto e
g:
	u = 3
	if uint32(t) < 21 {
		q = u
		g = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i32_u(d), float64(3))))
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(d) {
		goto m
	}
	w = d
n:
	q = u
	g = w
	goto b
m:
	w = v
	goto n
h:
	y = x
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	goto k
j:
	if k != 4 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	l = r
	goto c
}
func Fn6666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, s, t, u, P, v, e, o, w, i, Q, c, x, R, S int32
	var T, U, V, y, W, z, A, X, Y, B, Z, p, aa, C, D, E int32
	var ab, F, f, q, G, j, ac, d, H, ad, ae, af, ag, ah, I, ai int32
	var J, K, aj, ak, L, al, r, N, am, k, an, ao, l, ap, O, aq int32
	var n, ar int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, S, T, U, V, W, X, ac, ae, af, ag, ah, ai, aj
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != h-1 {
		goto c
	}
	C = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		goto e
	}
	E = D - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ab + E<<2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
e:
	O = 0
	aq = m.G0
	n = aq - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	m.StepsLeft = b - 1
	ar = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ar
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G0
	l = ao - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	m.StepsLeft = b - 1
	ap = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = ap
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = 0
	am = m.G0
	k = am - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	m.StepsLeft = b - 1
	an = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = an
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto i
	}
	if uint32(h) <= uint32(g) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 2
	u = s + h<<(uint(t)%32) - 4
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = s + g<<(uint(t)%32)
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if e != 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = aa
	goto d
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		goto l
	}
	p = o
m:
	if e+20 != p {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	i = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Q = Fn5928(m, i+4)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto a
	}
	x = 1
	R = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(x)))
	if R != x {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	z = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y+40))) = z
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = Z
	goto m
a:
	B = i + 8
	if uint32(B) < uint32(o+w<<3) {
		i = B
		goto p
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	if uint32(y) <= 2 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto r
v:
	m.StepsLeft = b - 1
	W = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto w
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(A) {
		goto x
	}
	m.StepsLeft = b - 1
	X = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
y:
	goto u
x:
	if uint32(A) < 11 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto o
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != 0 {
		goto z
	}
	r = q
A:
	if f+20 != r {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
z:
	j = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ac = Fn5928(m, j+4)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto b
	}
	H = 1
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(H)))
	if ad != H {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if I != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	J = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto G
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak+40))) = J
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
H:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = al
	goto A
b:
	L = j + 8
	if uint32(L) < uint32(q+G<<3) {
		j = L
		goto D
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	if uint32(I) <= 2 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto F
J:
	m.StepsLeft = b - 1
	ai = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto K
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(K) {
		goto L
	}
	m.StepsLeft = b - 1
	aj = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
M:
	goto I
L:
	if uint32(K) < 11 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn6758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, h, i, s, t, j, e, k, u, l, v, w, x, y int32
	var d, n, o, p int32
	var q, f int64
	r = m.G0
	c = r - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g - 16
	q = *(*int64)(unsafe.Add(a, uint32(h)))
	if q&-4294967296 == -498216206336 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	e = Fn6416(m, l0, 1, h, 25355324)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn11038(m, l0, 12, c+16, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	k = Fn5683(m, l0, i, c+28)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	if o == p {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	i = base.I32_wrap_i64(q)
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(j == 25515568)|base.B2i32(j == 25515592) != 0 {
		goto e
	}
	goto d
f:
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	f = *(*int64)(unsafe.Add(a, uint32(g-8)))
	if 18446743528248705024 <= uint64(f) {
		goto h
	}
	l = 0
i:
	switch l {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 10:
		goto m
	case 12:
		goto n
	case 13:
		goto o
	case 14:
		goto p
	case 15:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	n = 3
	m.StepsLeft = b - 1
	Fn11038(m, l0, n, c, n)
	a = m.M
	b = m.StepsLeft
	goto g
l:
	d = 8477382
	goto a
m:
	d = 8534366
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto a
o:
	d = 8411591
	goto a
q:
	d = 8479425
	goto a
p:
	d = 8493787
	goto a
j:
	d = 8480040
	goto a
k:
	d = 8529440
	goto a
h:
	l = base.I32_wrap_i64(int64(uint64(f)>>32)) & 15
	goto i
}
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, l, V, W, X, h, Y, Z, w, aa, ab, x, e, y, d int32
	var ac, f, z, ad, g, A, B, i, C, j, n, D, E, o, ae, F int32
	var G, H, I, p, k, q, af, J, K, L, N, O, ag, ah, P, ai int32
	var aj, Q, ak, r, al, am, an, ao, s, t, u, v, ap, R, aq int32
	var S, ar, T int64
	U = m.G0
	b = U - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aa&8 != 0 {
		goto e
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	s = ab
	t = l0 + 24
	u = 0
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	if l != 0 {
		goto g
	}
	R = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	if v != 0 {
		goto i
	}
j:
	m.G0 = b + 48
	m.StepsLeft = c
	return u
k:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
l:
	x = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	e = base.I32_wrap_i64(S)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if e == 0 {
		goto m
	}
	d = b + 32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = ac
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if z != 0 {
		f = z
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+396))
	if ad == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+392))
	A = -2
	B = e * -480352335
	if uint32(B) <= 1 {
		goto o
	}
	i = B & A
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	j = int32(uint32(i) >> (uint(C) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(g+j<<2)))
	if n == 0 {
		goto a
	}
	D = 32 - C
	if g != 0 {
		goto q
	}
	E = 0
r:
	o = g + E<<2
	if i == n&-2 {
		goto s
	}
t:
	F = -1
	G = int32(int64(F<<(uint(D)%32)) ^ int64(F))
	H = G & (j + 1)
	I = *(*int32)(unsafe.Add(a, uint32(g+H<<2)))
	if I == 0 {
		goto a
	}
	p = 2
	k = H
	q = I
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == q&-2 {
		goto v
	}
w:
	J = (p + k) & G
	K = *(*int32)(unsafe.Add(a, uint32(g+J<<2)))
	if K != 0 {
		p = p + 1
		k = J
		q = K
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ah == 0 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+376))
	aj = *(*int32)(unsafe.Add(a, uint32(P)+372))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	m.StepsLeft = c - 1
	Q = Fn3242(m, ai, l0, aj+8, b, l1)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+41)))
	if al&236 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = am | 16384
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ao
	t = an
	u = Q
	goto b
e:
	S = *(*int64)(unsafe.Add(a, uint32(w+48)))
	if S&-4294967296 == -489626271744 {
		goto l
	}
	goto f
m:
	s = y
	t = x
	u = 0
	goto b
o:
	i = A
	goto p
q:
	E = int32(1) << (uint(D) % 32)
	goto r
d:
	if uint32(N) < 2 {
		goto a
	}
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(O)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(O)
	ar = *(*int64)(unsafe.Add(a, uint32(o+L*12)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	goto x
s:
	ae = *(*int32)(unsafe.Add(a, uint32(o+j*12)))
	if ae == e {
		L = j
		N = n
		goto d
	}
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(o+k*12)))
	if af == e {
		L = k
		N = q
		goto d
	}
	goto w
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = ap
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(v)+792))
	*(*int32)(unsafe.Add(a, uint32(v)+792)) = aq - 1
	goto j
}
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, u, V, W, X, Y, Z, v, w, aa, x, ab, ac, ad, y int32
	var z, A, B, f, C, k, ae, af, ag, i, d, D, g, E, ah, ai int32
	var F, l, n, o, G, aj, ak, al, am, an, ao, ap, H, aq, j, e int32
	var I, h, J, ar, as, K, p, q, r, L, at, au, av, aw, ax, ay int32
	var az, N int32
	var aA, O, aB, P, aC, Q, R, s, aD, S, T, t int64
	U = m.G0
	c = U - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	v = int32(uint32(V)>>3) & 1
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if w == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v != 0 {
		goto i
	}
	y = 4
j:
	z = 0
	m.StepsLeft = b - 1
	A = Fn5881(m, l0, Y, ad, w, y, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	if A == z {
		goto f
	}
k:
	B = 0
	m.StepsLeft = b - 1
	f = Fn3237(m, l0, v, B, c+16)
	a = m.M
	b = m.StepsLeft
	if f == B {
		goto f
	}
	C = 16
	k = f + C
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int64(*(*uint16)(unsafe.Add(a, uint32(ae+18))))
	O = aA << 16
	aB = int64(*(*uint16)(unsafe.Add(a, uint32(k))))
	P = -541165879296
	*(*int64)(unsafe.Add(a, uint32(k))) = O | aB | P
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int64(*(*uint16)(unsafe.Add(a, uint32(af+C))))
	*(*int64)(unsafe.Add(a, uint32(k))) = O | aC | P
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if Q&-4294967296 == -523986010112 {
		goto c
	}
	R = Q & 4294967295
	if R == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R | -489626271744
	i = 3
	s = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = s
	if uint64(s) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if D != f {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(i) < uint32(g) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+196))
	F = ai + g
	if uint32(F) < uint32(i) {
		goto d
	}
	l = 4
	n = F
m:
	if uint32(i) < uint32(g) {
		goto n
	}
	o = g
o:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	if uint32(l) < uint32(n) {
		goto p
	}
	G = l
q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = G - o
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	H = 32
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(aq+H))))
	*(*int64)(unsafe.Add(a, uint32(f+H))) = aD
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	if S == 0 {
		goto r
	}
	T = S | -498216206336
s:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	j = 1
	t = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = t
	if uint64(t) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if I != f {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(j) < uint32(h) {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = as + h
	if uint32(K) < uint32(j) {
		goto e
	}
	p = 2
	q = K
u:
	if uint32(j) < uint32(h) {
		goto v
	}
	r = h
w:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	if uint32(p) < uint32(q) {
		goto x
	}
	L = p
y:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = L - r
z:
	N = f
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return N
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	N = 0
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	goto k
i:
	y = 7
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
	goto c
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ak != 0 {
		goto a
	}
	if D != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = i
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
l:
	E = 4
	if uint32(E) < uint32(g) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+196))
	l = E
	n = ah + g
	goto m
n:
	o = i
	goto o
p:
	G = n
	goto q
C:
	m.StepsLeft = b - 1
	al = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto B
	}
	goto D
r:
	T = -532575944704
	goto s
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto z
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if at != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if au != 0 {
		goto b
	}
	if I != 0 {
		goto F
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aw) < uint32(ax) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	J = 2
	if uint32(J) < uint32(h) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+196))
	p = J
	q = ar + h
	goto u
v:
	r = j
	goto w
x:
	L = q
	goto y
F:
	m.StepsLeft = b - 1
	av = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto E
	}
	goto g
	goto g
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var z, c, h, j, k, A, b, l, d, e, n, o, p, B, C, q int32
	var i, D, E, F, r, s, t, u, G, v, H, I, J, g, K, L int32
	var N, w, x, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if j == 45 {
		goto f
	}
	b = j
g:
	switch b {
	case 0, 9, 10, 11:
		goto h
	case 1:
		goto i
	case 2, 3, 4:
		d = 0
		e = b
		goto a
	case 5, 6, 7:
		goto j
	default:
	case 13, 14, 15:
		goto k
	case 17, 18, 19:
		goto l
	case 21, 22, 23:
		goto m
	case 25, 26, 27:
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == n {
		i = n
		goto d
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if B == p {
		i = p
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if C&128 != 0 {
		goto n
	}
	q = 1
o:
	i = q
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = f - 1
	r = Fn5881(m, l0, l1, D, E, d, F)
	a = m.M
	f = m.StepsLeft
	s = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if r != 0 {
		goto p
	}
	w = t
	x = s
	y = 0
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.G0 = c + 16
	m.StepsLeft = f
	return y
j:
	d = 2
	e = b
	goto a
c:
	d = 16
	e = l
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(k) {
		l = 25
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[46]))))
	b = A
	goto g
m:
	d = 12
	e = b
	goto a
l:
	d = 8
	e = b
	goto a
i:
	d = 7
	e = b
	goto a
k:
	d = 6
	e = b
	goto a
h:
	d = 4
	e = b
	goto a
n:
	q = 2
	goto o
p:
	u = 1
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 0 {
		g = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if H == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if I&16 == 0 {
		g = u
		goto b
	}
e:
	if h == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = J & 1
b:
	m.StepsLeft = f - 1
	K = Fn1633(m, l0, (e+i)&255, g, c+12, h)
	a = m.M
	f = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = N
	x = L
	y = K
	goto q
r:
	g = 0
	goto b
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, b, t, L, l, f, N, u, O, h, n, v, P, Q, R, S int32
	var w, d, g, T, e, i, U, x, y, o, V, z, A, W, B, C int32
	var p, X, D, E, q, j, F, k, G, Y, Z, aa, ab, ac, r, ad int32
	var ae, af, H, ag, ah, ai, aj, ak, al, am, I, an, ao, ap, aq, ar int32
	var as, at, au, av, J, aw, s int32
	K = m.G0
	b = K - 48
	m.G0 = b
	t = 1
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L == 0 {
		s = t
		goto c
	}
	l = b + 44
	f = l2
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	O = m.G0
	h = O - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = n - 1
	if uint32(v) <= 14 {
		goto i
	}
	m.StepsLeft = c - 1
	S = Fn1018(m, n)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	w = 0
	m.StepsLeft = c - 1
	d = Fn6707(m, l0, n, S, h+8)
	a = m.M
	c = m.StepsLeft
	if d == w {
		G = w
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&512 == 0 {
		k = d
		goto a
	}
	if g&2048 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&64 != 0 {
		goto l
	}
	e = T
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&1024 != 0 {
		goto n
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	B = (W + 208) & 255
	if uint32(i) < 2 {
		j = B
		goto b
	}
	C = B
	p = e + 2
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	D = C*10 + (X+208)&255
	E = p + 2
	if uint32(E) < uint32(e+i<<1) {
		C = D
		p = E
		goto o
	}
	q = D
p:
	if q < 0 {
		k = d
		goto a
	}
	j = q
b:
	F = 1
	k = j<<(uint(F)%32) | F
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	G = 1
j:
	m.G0 = h + 16
	if G != 0 {
		goto q
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
s:
	s = 0
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return s
t:
	s = t
	goto c
d:
	J = f + 20
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw != 0 {
		f = J
		goto h
	}
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(I) | -498216206336
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f+14))))
	m.StepsLeft = c - 1
	ar = Fn6838(m, l0, l1, l, b+24, aq&64511)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if ar != 0 {
		goto d
	}
	goto s
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	R = *(*int32)(unsafe.Add(a, uint32(Q+v<<2)))
	k = R | 4
	goto a
k:
	j = int32(uint32(g) >> 16)
	goto b
l:
	e = d + 8
	goto m
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = (U - 48) & 255
	if uint32(i) < 2 {
		j = x
		goto b
	}
	y = x
	o = e + 1
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	z = y*10 + (V-48)&255
	A = o + 1
	if uint32(A) < uint32(e+i) {
		y = z
		o = A
		goto v
	}
	q = z
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+45)))
	if ae == 0 {
		goto w
	}
e:
	if ac&-33554432 != -1610612736 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+184))
	if r != ak {
		goto f
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	goto d
f:
	m.StepsLeft = c - 1
	I = Fn1092(m, l0, f, l)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto u
	}
	goto r
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+1832))
	if r == ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)+1900))
	if r == ah {
		goto g
	}
	goto e
	goto e
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, Q, R, S, T, r, U, V, f, g, h, e, k, s, t int32
	var u, l, v, w, x, W, X, y, z, n, A, B, C, D, Y, E int32
	var d, i, F, G, Z, o, p, j, H, I, aa, ab, J, K, L, N int32
	var O, q int32
	_ = V
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	R = Fn1018(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5930(m, c+12, l2, R+1)
	b = m.M
	a = m.StepsLeft
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if S == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	r = Fn5928(m, l0+60)
	b = m.M
	a = m.StepsLeft
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(r))) = U
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	V = Fn5928(m, c+12)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(r)))
	if f != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return base.B2i32(f != 0)
b:
	T = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+73)) = uint8(T)
	goto c
d:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = 0
	e = *(*int32)(unsafe.Add(b, uint32(f)+4))
	k = e & -4
	if k != 0 {
		goto f
	}
	d = h
	i = h
g:
	if uint32(e) <= uint32(d) {
		q = i
		goto a
	}
	F = 1
	G = d + F
	if (e-d)&F != 0 {
		goto h
	}
	o = d
	p = i
i:
	if G == e {
		q = p
		goto a
	}
	j = o + g
	H = p
	I = e - o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(j+1))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	J = 5
	K = -1640531527
	L = (aa ^ base.I32_rotl((ab^base.I32_rotl(H, J))*K, J)) * K
	N = 2
	O = I - N
	if O != 0 {
		j = j + N
		H = L
		I = O
		goto j
	}
	q = L
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = q
	goto e
f:
	s = int32(uint32(k-1) >> 2)
	if s == 0 {
		goto k
	}
	t = 1
	u = s + t
	l = 0
	v = h
	w = u & 2147483646
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = l + g
	W = *(*int32)(unsafe.Add(b, uint32(x+4)))
	X = *(*int32)(unsafe.Add(b, uint32(x)))
	y = 5
	z = -1640531527
	n = (W ^ base.I32_rotl((X^base.I32_rotl(v, y))*z, y)) * z
	A = l + 8
	B = w - 2
	if B != 0 {
		l = A
		v = n
		w = B
		goto l
	}
	if u&t == 0 {
		E = n
		goto m
	}
	C = A
	D = n
n:
	Y = *(*int32)(unsafe.Add(b, uint32(C+g)))
	E = (Y ^ base.I32_rotl(D, int32(5))) * -1640531527
m:
	d = (k-1)&-4 + 4
	i = E
	goto g
k:
	C = 0
	D = h
	goto n
h:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	o = G
	p = (Z ^ base.I32_rotl(i, int32(5))) * -1640531527
	goto i
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, d, z, R, S, A, T, B, l, U, V, W, X, b, n, Y int32
	var C, D, Z, aa, E, ab, ac, ad, ae, af, ag, ah, ai, h, o, aj int32
	var f, ak, al, g, am, p, F, an, q, ao, r, G, ap, s, H, I int32
	var aq, ar, t, as, at, au, c, u, v, av, J, K, aw, ax, L, ay int32
	var az, aA, aB, aC, aD, aE, i, N, aF, aG, aH, aI, aJ, aK, w, aL int32
	var aM, aN, aO int32
	var O, P, j, aP, x, aQ, k, aR, y, aS int64
	_, _ = Y, ab
	Q = m.G0
	d = Q - 48
	m.G0 = d
	z = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(S+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	if O&-4294967296 != -523986010112 {
		A = base.I32_wrap_i64(O)
	} else {
		A = 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(T+32)))
	if P&-4294967296 == -523986010112 {
		B = 3
	} else {
		B = base.I32_wrap_i64(P)
	}
	m.StepsLeft = e - 1
	l = Fn6963(m, l0, d+28, B&255)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	if l == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
		if V <= 1 {
			W = 8637704
			X = m.G0
			b = X - 96
			m.G0 = b
			n = *(*int32)(unsafe.Add(a, uint32(l2)))
			j = *(*int64)(unsafe.Add(a, uint32(n+16)))
			if base.I32_wrap_i64(j)&1 != 0 {
			} else {
				if base.B2i32(j&8 == 0) == 0 {
					if j&16 != 0 {
					} else {
						*(*int64)(unsafe.Add(a, uint32(n+16))) = j&4294967278 | -541165879280
						m.StepsLeft = e - 1
						Y = Fn1950(m, l0, l2, W, 2, 25355320)
						a = m.M
						e = m.StepsLeft
					}
				} else {
					C = 32
					aP = *(*int64)(unsafe.Add(a, uint32(n+C)))
					D = l0 + 52
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
					*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
					Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
					x = -523986010112
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
					*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
					aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
					*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
					*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
					*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
					E = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(E)
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
					*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
					aQ = *(*int64)(unsafe.Add(a, _consts[49]))
					*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
					m.StepsLeft = e - 1
					ab = Fn5157(m, l0, b+C, 8637704, b+40, b+16, E)
					a = m.M
					e = m.StepsLeft
					ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
					ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
					*(*int32)(unsafe.Add(a, uint32(ac))) = ad
					ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
					af = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(ae))) = af
					ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
					ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
					*(*int32)(unsafe.Add(a, uint32(ag))) = ah
				}
			}
			m.G0 = b + 96
			w = 0
		} else {
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
			*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
			*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
			h = 0
			o = d + 40
			aj = m.G0
			f = aj - 16
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
			ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
			m.StepsLeft = e - 1
			al = Fn6741(m, l0, o)
			a = m.M
			e = m.StepsLeft
			if al == h {
				t = h
			} else {
				g = l0 + 1128
				am = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
				if g == am {
					*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = p + 3816
					F = *(*int32)(unsafe.Add(a, uint32(p)+3820))
					*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = F
					*(*int32)(unsafe.Add(a, uint32(F))) = g
					*(*int32)(unsafe.Add(a, uint32(p)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
				an = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
				q = l0 + 1104
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
				if q == ao {
					*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
					r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = r + 3936
					G = *(*int32)(unsafe.Add(a, uint32(r)+3940))
					*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = G
					*(*int32)(unsafe.Add(a, uint32(G))) = q
					*(*int32)(unsafe.Add(a, uint32(r)+3940)) = q
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
				ap = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
				if g == ap {
					*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = s + 3816
					H = *(*int32)(unsafe.Add(a, uint32(s)+3820))
					*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = H
					*(*int32)(unsafe.Add(a, uint32(H))) = g
					*(*int32)(unsafe.Add(a, uint32(s)+3820)) = g
				} else {
				}
				I = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = I
				aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
				if aq == I {
					t = 1
				} else {
					m.StepsLeft = e - 1
					ar = Fn5615(m, l0)
					a = m.M
					e = m.StepsLeft
					t = ar
				}
			}
			as = *(*int32)(unsafe.Add(a, uint32(f)+4))
			at = *(*int32)(unsafe.Add(a, uint32(f)+8))
			*(*int32)(unsafe.Add(a, uint32(as))) = at
			m.G0 = f + 16
			if t != 0 {
				au = m.G0
				c = au - 96
				m.G0 = c
				u = 1
				v = *(*int32)(unsafe.Add(a, uint32(l2)))
				k = *(*int64)(unsafe.Add(a, uint32(v+16)))
				if base.I32_wrap_i64(k)&u != 0 {
					i = u
				} else {
					if base.B2i32(k&8 == 0) == 0 {
						if k&16 != 0 {
							i = u
						} else {
							*(*int64)(unsafe.Add(a, uint32(v+16))) = k&4294967278 | -541165879280
							m.StepsLeft = e - 1
							av = Fn1950(m, l0, l2, o, 2, 25355320)
							a = m.M
							e = m.StepsLeft
							i = av
						}
					} else {
						J = 32
						aR = *(*int64)(unsafe.Add(a, uint32(v+J)))
						K = l0 + 52
						*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
						*(*int64)(unsafe.Add(a, uint32(c)+32)) = aR
						aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
						y = -523986010112
						*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
						*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
						ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
						*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 60
						*(*int64)(unsafe.Add(a, uint32(c)+80)) = y
						*(*int64)(unsafe.Add(a, uint32(c)+72)) = y
						*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25362028
						*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 56
						L = 0
						*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(L)
						*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
						*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 88
						*(*int32)(unsafe.Add(a, uint32(c)+64)) = ax
						aS = *(*int64)(unsafe.Add(a, uint32(o)))
						*(*int64)(unsafe.Add(a, uint32(c)+88)) = aS
						m.StepsLeft = e - 1
						ay = Fn5157(m, l0, c+J, 8637704, c+40, c+16, L)
						a = m.M
						e = m.StepsLeft
						az = *(*int32)(unsafe.Add(a, uint32(c)+60))
						aA = *(*int32)(unsafe.Add(a, uint32(c)+64))
						*(*int32)(unsafe.Add(a, uint32(az))) = aA
						aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
						aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
						*(*int32)(unsafe.Add(a, uint32(aB))) = aC
						aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
						aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
						*(*int32)(unsafe.Add(a, uint32(aD))) = aE
						i = ay
					}
				}
				m.G0 = c + 96
				N = i
			} else {
				N = h
			}
			aF = *(*int32)(unsafe.Add(a, uint32(d)+32))
			aG = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(aF))) = aG
			w = N
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
		aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aH
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(l) | -498216206336
		m.StepsLeft = e - 1
		aI = Fn1963(m, l0, l2, d+40)
		a = m.M
		e = m.StepsLeft
		aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
		aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
		w = aI
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = d + 48
	m.StepsLeft = e
	return w
}
func Fn7086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, G, l, n, o, p, q, r, H, h, d, s, I, t, e int32
	var u, J, v, f, w, K, x, g, y, L, z, i, A, N, O, P int32
	var B, C, Q, R, D, S, T, E, U, V, W, X, j, Y, Z, F int32
	var aa int32
	_, _ = Y, aa
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
	} else {
		k = 1
		G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(k)))
		if G != k {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if l != 1 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	if n != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if o != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, p)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if q != 1 {
		m.StepsLeft = b - 1
		Fn1062(m, q)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	if 128 < H {
		h = 28
	} else {
		h = 0
	}
	if h == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d == 0 {
		} else {
			s = 1
			I = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(s)))
			if I != s {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if t != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, t)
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
		e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if e == 0 {
		} else {
			u = 1
			J = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(u)))
			if J != u {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if v != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, v)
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
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if f == 0 {
		} else {
			w = 1
			K = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(w)))
			if K != w {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(f)+4))
				if x != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, x)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			}
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if g == 0 {
		} else {
			y = 1
			L = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(y)))
			if L != y {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(g)+4))
				if z != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, z)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if i == 0 {
		} else {
			A = 1
			N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(A)))
			if N != A {
			} else {
				m.StepsLeft = b - 1
				O = Fn7071(m, i)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			}
		}
		m.StepsLeft = b
		return l0
	}
	P = m.G1
	B = 40
	*(*int32)(unsafe.Add(a, uint32(P+B))) = h
	C = 8529987
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+B)))
	m.StepsLeft = b - 1
	D = Fn927(m, R)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	if S < 0 {
		E = 0
	} else {
		m.StepsLeft = b - 1
		T = Fn1027(m, 25925896)
		a = m.M
		b = m.StepsLeft
		E = T
	}
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if W == 0 {
	} else {
		m.StepsLeft = b - 1
		X = Fn1018(m, C)
		a = m.M
		b = m.StepsLeft
		j = 25925896
		m.StepsLeft = b - 1
		Y = Fn985(m, C, X, 1, j)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn976(m, 58, j)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn976(m, 32, j)
		a = m.M
		b = m.StepsLeft
	}
	m.StepsLeft = b - 1
	Z = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	F = 25925896
	m.StepsLeft = b - 1
	aa = Fn985(m, D, Z, 1, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = V
	*(*int32)(unsafe.Add(a, _consts[13])) = U
	if base.B2i32(E == 0) == 0 {
		m.StepsLeft = b - 1
		Fn1028(m, 25925896)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, c, V, aV, aW, h, A, W, X, aX, f, Y, l, n, Z int32
	var aa, ab, aY, aZ, ac, B, a0, a1, a2, ad, ae, af, ag, a3, ah, a4 int32
	var a5, a6, y, a7, a8, a9, ai, aj, p, ba, ak, C, D, al, am, an int32
	var ao, t, u, bb, ap, v, d, aq, r, ar, bc, bd, as, E, F, G int32
	var at, be, bf, bg, bh, bi, bj, bk, bl, q, au, av, bm, i, bn, bo int32
	var bp, bq, aw, ax, br, ay, az, H, j, bs, bt, I, bu, bv, bw, aA int32
	var aB, bx, J, by, bz, bA, aC, z, bB, aD, K, aE, L, aF, N, aG int32
	var bC, aH, aI, aJ, aK, g, bD, o, bE, bF, bG, bH, bI, bJ, bK, aL int32
	var bL, bM, bN, bO, bP, O, bQ, bR, bS, k, w, e, aM, s, aN, bT int32
	var bU, aO, P, Q, R, aP, bV, bW, bX, bY, bZ, b0, S, b1, b2 int32
	var aQ, aR, T, aS, aT, U int64
	_, _, _, _, _, _, _ = bk, bn, bo, bp, bB, bL, bQ
	x = 0
	aU = m.G0
	c = aU - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	V = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aV = 25520440
	aW = m.G0
	h = aW - 16
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == V {
		goto r
	}
	f = W
s:
	switch f {
	case 0, 9, 10, 11:
		goto t
	case 1:
		goto u
	case 2, 3, 4:
		l = 0
		n = f
		goto a
	case 5, 6, 7:
		goto v
	default:
	case 13, 14, 15:
		goto w
	case 17, 18, 19:
		goto x
	case 21, 22, 23:
		goto y
	case 25, 26, 27:
		Y = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	if p == 0 {
		S = x
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	C = base.I32_wrap_i64(aQ)
	D = *(*int32)(unsafe.Add(a, uint32(C+28)))
	al = 1
	am = 0
	if D == am {
		t = am
		goto k
	}
	aR = base.I64_extend_i32_u(D) * base.I64_extend_i32_u(al)
	an = base.I32_wrap_i64(aR)
	if uint32(D|al) < 65536 {
		t = an
		goto k
	}
	if base.I32_wrap_i64(int64(uint64(aR)>>32)) != 0 {
		goto A
	}
	ao = an
B:
	t = ao
k:
	m.StepsLeft = b - 1
	u = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto l
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u-4))))
	ap = 0
	if base.B2i32(bb&3 == ap)|base.B2i32(t == ap) != 0 {
		goto l
	}
	base.MemoryFill(m, u, int32(0), t)
l:
	if u == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ak) | -498216206336
	v = 0
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = T
	if uint64(T) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(T)&-1048576)))
	if d == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aq != p {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(v) < uint32(r) {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+196))
	as = bd + r
	if uint32(as) < uint32(v) {
		goto e
	}
	E = 1
	F = as
E:
	if uint32(v) < uint32(r) {
		goto F
	}
	G = r
G:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = G
	if uint32(E) < uint32(F) {
		goto H
	}
	at = E
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = at - G
J:
	bj = 0
	bk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(int32(1))))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(bl+24))) = aQ & 4294967295
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if au == bj {
		k = q
		goto d
	}
	av = q & -1048576
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if bm != 0 {
		k = q
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(av)+32))
	bn = 48
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(au)))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bq) < uint32(aw) {
		k = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if br != 0 {
		k = q
		goto d
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if az == -1 {
		goto K
	}
	H = az
L:
	if uint32(ay) < uint32(H) {
		k = q
		goto d
	}
	j = ax + 832
	bs = 5
	bt = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bt+172)))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+968))
	if bv != 0 {
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(aA)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(ay) | base.I64_extend_i32_u(H)<<32
	if bw == aB {
		goto M
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(bN)
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bO != 99 {
		goto f
	}
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(bs))
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(bP)+68))
	bQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(2))))
	bR = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(bR))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
f:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = bS
d:
	*(*int64)(unsafe.Add(a, uint32(q+32))) = base.I64_extend_i32_u(u)
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	if aS == 0 {
		goto O
	}
	aT = aS | -498216206336
P:
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	w = 3
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k+40))) = U
	if uint64(U) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(U)&-1048576)))
	if e == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aM != k {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(w) < uint32(s) {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aO = bU + s
	if uint32(aO) < uint32(w) {
		goto g
	}
	P = 4
	Q = aO
R:
	if uint32(w) < uint32(s) {
		goto S
	}
	R = s
T:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = R
	if uint32(P) < uint32(Q) {
		goto U
	}
	aP = P
V:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aP - R
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = b0
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	m.G0 = c + 32
	m.StepsLeft = b
	return S
a:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[52]))
	if aa == Z {
		B = Z
		goto m
	}
	ab = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aY == ab {
		B = ab
		goto m
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aZ&128 != 0 {
		goto X
	}
	ac = 1
Y:
	B = ac
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ad = Fn5881(m, l0, aV, a0, a1, l, a2)
	a = m.M
	b = m.StepsLeft
	ae = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	if ad != 0 {
		goto Z
	}
	ai = af
	aj = ae
	p = x
aa:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	m.G0 = h + 16
	goto z
v:
	l = 2
	n = f
	goto a
i:
	l = 16
	n = Y
	goto a
r:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if 16 < uint32(X) {
		Y = 25
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[46]))))
	f = aX
	goto s
y:
	l = 12
	n = f
	goto a
x:
	l = 8
	n = f
	goto a
u:
	l = 7
	n = f
	goto a
w:
	l = 6
	n = f
	goto a
t:
	l = 4
	n = f
	goto a
X:
	ac = 2
	goto Y
Z:
	ag = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 0 {
		y = ag
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if a4 == 0 {
		goto n
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if a5&16 == 0 {
		y = ag
		goto h
	}
n:
	if A == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	y = a6 & 1
h:
	m.StepsLeft = b - 1
	a7 = Fn1633(m, l0, (n+B)&255, y, h+12, A)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = a9
	aj = a8
	p = a7
	goto aa
ab:
	y = 0
	goto h
A:
	ao = -1
	goto B
C:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	S = x
	goto j
ac:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto J
e:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if be != 1 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if bf != 0 {
		goto b
	}
	if aq != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = p
	bh = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bh) < uint32(bi) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
D:
	ar = 1
	if uint32(ar) < uint32(r) {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+196))
	E = ar
	F = bc + r
	goto E
F:
	G = v
	goto G
H:
	at = F
	goto I
ad:
	m.StepsLeft = b - 1
	bg = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto ac
	}
	goto ae
K:
	H = aw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(bx)+68))
	if J != I {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+968))
	if bz&-2 == 2 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)+112))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+3668)) = uint8(aC)
	z = *(*int32)(unsafe.Add(a, uint32(J)+112))
	bB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+944))
	if aD == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+940))
	aE = aD << 2
	L = aE - 4
	aF = 28
	if L&aF != aF {
		goto af
	}
	aK = K
ag:
	if uint32(L) < 28 {
		goto p
	}
	g = aK
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+2316)) = uint8(o)
	bE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(bE)+2316)) = uint8(o)
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(bF)+2316)) = uint8(o)
	bG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(bG)+2316)) = uint8(o)
	bH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(bH)+2316)) = uint8(o)
	bI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+2316)) = uint8(o)
	bJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2316)) = uint8(o)
	bK = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2316)) = uint8(o)
	aL = g + 32
	if aL != K+aE {
		g = aL
		goto ah
	}
p:
	bL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(int32(1))))
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bM == 99 {
		goto N
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
af:
	N = K
	aG = 0 - (int32(uint32(L)>>2)+1)&7
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+2316)) = uint8(aH)
	aI = N + 4
	aJ = aG + aH
	if aJ != 0 {
		N = aI
		aG = aJ
		goto ai
	}
	aK = aI
	goto ag
O:
	aT = -532575944704
	goto P
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto W
g:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bV != 1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if bW != 0 {
		goto c
	}
	if aM != 0 {
		goto ak
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = k
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bY) < uint32(bZ) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
Q:
	aN = 4
	if uint32(aN) < uint32(s) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+196))
	P = aN
	Q = bT + s
	goto R
S:
	R = w
	goto T
U:
	aP = Q
	goto V
ak:
	m.StepsLeft = b - 1
	bX = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto aj
	}
	goto q
	goto q
}
func Fn7195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, j, ad, f, r, B, e, c, C, k, l, ae, s, af, ag, ah int32
	var ai, aj, ak, al, am, an, D, g, n, o, h, ao, ap, d, aq, i int32
	var E, t, F, p, G, H, I, J, u, K, L, N, ar, O, P, Q int32
	var R, S, v, w, x, T, as, U, V, W, y, z, X, at, au, Y int32
	var Z, av, aw, q, ax, aa, ay, A, ab int32
	_ = ax
	ac = m.G0
	j = ac - 16
	m.G0 = j
	if uint32(l0) < uint32(l1) {
		goto e
	}
f:
	m.G0 = j + 16
	m.StepsLeft = b
	return
e:
	ad = m.G1
	f = l0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B != 0 {
		goto h
	}
	A = r
i:
	if A != 4 {
		goto j
	}
k:
	ab = f + 12
	if uint32(ab) < uint32(l1) {
		f = ab
		goto g
	}
	goto f
h:
	e = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto a
	}
	C = 1
	k = c & (c<<(uint(C)%32) ^ -1) & 3
	switch k - C {
	case 0:
		n = c
		o = k
		goto b
	default:
	case 2:
		goto m
	}
	l = c & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae != 0 {
		n = c
		o = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if af == 0 {
		n = c
		o = k
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		g = c
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ah == 1 {
		goto n
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, al, c&-4, an)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == 0 {
		goto a
	}
	g = D
c:
	n = g
	o = g & (g<<1 ^ -1) & 3
b:
	switch o - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ao != 1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if ap == e {
		goto q
	}
	d = h + 200
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = -2
	t = *(*int32)(unsafe.Add(a, uint32(j+12)))
	F = t * -480352335
	if uint32(F) <= 1 {
		goto r
	}
	p = F & E
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(uint32(p) >> (uint(G) % 32))
	I = H << 2
	J = i + I
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	if u == 0 {
		goto a
	}
	K = 32 - G
	if i != 0 {
		goto t
	}
	L = 0
u:
	N = i + L<<2
	if p == u&-2 {
		goto v
	}
w:
	O = -1
	P = int32(int64(O<<(uint(K)%32)) ^ int64(O))
	Q = P & (H + 1)
	R = i + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto a
	}
	v = 2
	w = S
	x = Q
	T = R
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == w&-2 {
		goto y
	}
z:
	U = (v + x) & P
	V = i + U<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		v = v + 1
		w = W
		x = U
		T = V
		goto x
	}
a:
	aa = e + 4
	if uint32(aa) < uint32(r+B<<2) {
		e = aa
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ay
	goto i
m:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if aj != ak {
		g = c
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = 0
	goto a
r:
	p = E
	goto s
t:
	L = int32(1) << (uint(K) % 32)
	goto u
d:
	if uint32(y) < 2 {
		goto a
	}
	if y&1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
B:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = 1
	Z = au - Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw != 0 {
		goto C
	}
	q = 0
D:
	if base.B2i32(uint32(q) < 5)|base.B2i32(uint32(int32(uint32(q)>>2)) < uint32(Z)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn1135(m, d, int32(uint32(q)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(I+N)))
	if ar == t {
		y = u
		z = J
		goto d
	}
	goto w
y:
	as = *(*int32)(unsafe.Add(a, uint32(N+x<<2)))
	if as == t {
		y = w
		z = T
		goto d
	}
	goto z
A:
	X = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = at + X
	goto B
C:
	q = Y << (uint(32-av) % 32)
	goto D
j:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn7274(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, W, n, o, p, d, q, r, X, j, s, t, Y, u, v int32
	var w, x, y, z, A, B, Z, aa, ab, ac, C, h, D, ad, ae, af int32
	var ag, E, F, ah, ai, aj, ak, G, k, H, e, I, J, al, l, K int32
	var L, am, N, O, P, Q, R, S int32
	var T, U, an, f, ao, V, ap, g int64
	i = m.G0
	b = i + -64
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	n = base.I32_wrap_i64(T)
	switch n&3 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
e:
	d = i + -56
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	r = base.I32_wrap_i64(U)
	switch r&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 510
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(n&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == o {
		goto b
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == z {
		goto b
	}
	A = y
	B = z
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 3 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if 237 < uint64(ao&510) {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = ab + ac
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
		goto a
	}
	D = 1
	switch h&(h<<(uint(D)%32)^-1)&3 - D {
	case 0:
		goto a
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = c - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l1, i+-4, 8521049)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		goto t
	}
	E = 0
u:
	k = E
v:
	if h == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = k
a:
	H = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if H == B {
		goto b
	}
	e = i + -56
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	J = base.I32_wrap_i64(V)
	switch J&3 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	goto f
y:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967298
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 8589934592
	goto c
A:
	m.StepsLeft = c - 1
	Fn10874(m, j, t)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if q == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	if uint64(f&510) < 238 {
		goto C
	}
	w = int32(uint32(base.I32_wrap_i64(f)) >> 1)
D:
	switch w&255 - 111 {
	case 0, 16:
		x = 4
		goto h
	default:
	case 13, 14, 15:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = int64(uint64(U) >> 2)
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = X + (q ^ -1)
	s = r & -4
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(j) {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	an = *(*int64)(unsafe.Add(a, uint32(Y+j<<3)))
	f = an
	goto g
B:
	if uint64(f&510) < 238 {
		goto F
	}
	u = int32(uint32(base.I32_wrap_i64(f)) >> 1)
G:
	switch u&255 - 111 {
	case 0, 16:
		goto z
	default:
	case 13, 14:
		goto y
	case 15:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	goto c
F:
	u = 111
	goto G
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + v
	goto f
E:
	x = 8
	goto h
C:
	w = 111
	goto D
r:
	F = -4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h & F
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = c - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l1, i+F, 8521049)
	a = m.M
	c = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj != 0 {
		goto I
	}
	G = 0
J:
	k = G
	goto v
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
t:
	E = ag
	goto u
I:
	G = ak | 2
	goto J
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R != S {
		A = R
		B = S
		goto q
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	goto i
K:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967298
	goto d
L:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 8589934592
	goto d
M:
	m.StepsLeft = c - 1
	Fn10874(m, l, L)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if I == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	if uint64(g&510) < 238 {
		goto O
	}
	P = int32(uint32(base.I32_wrap_i64(g)) >> 1)
P:
	switch P&255 - 111 {
	case 0, 16:
		Q = 4
		goto k
	default:
	case 13, 14, 15:
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = int64(uint64(V) >> 2)
	goto j
x:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = al + (I ^ -1)
	K = J & -4
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(L) <= uint32(l) {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	ap = *(*int64)(unsafe.Add(a, uint32(am+l<<3)))
	g = ap
	goto j
N:
	if uint64(g&510) < 238 {
		goto R
	}
	N = int32(uint32(base.I32_wrap_i64(g)) >> 1)
S:
	switch N&255 - 111 {
	case 0, 16:
		goto L
	default:
	case 13, 14:
		goto K
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	goto d
R:
	N = 111
	goto S
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q + O
	goto i
Q:
	Q = 8
	goto k
O:
	P = 111
	goto P
}
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, f, p, q, F, G, r, s, H, I, J, t, u, K, c int32
	var e, L, d, g, N, v, k, w, O, x, y, P, z, l, A, Q int32
	var B, C, n, h, D, o, R, i int32
	j = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	p = l3 << 3
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(q)+72))
	G = *(*int32)(unsafe.Add(a, uint32(F+56)))
	r = *(*int32)(unsafe.Add(a, uint32(p+G)))
	if r == j {
		goto d
	}
	u = r
e:
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(u) | -498216206336
	m.StepsLeft = b - 1
	K = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	c = Fn6707(m, l0, l2, K, f+8)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&512 == 0 {
		o = c
		goto c
	}
	if e&2048 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e&64 != 0 {
		goto h
	}
	d = L
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&1024 != 0 {
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	z = (P + 208) & 255
	if uint32(g) < 2 {
		h = z
		goto a
	}
	l = d + 2
	A = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	B = A*10 + (Q+208)&255
	C = l + 2
	if uint32(C) < uint32(d+g<<1) {
		l = C
		A = B
		goto k
	}
	n = B
l:
	if n < 0 {
		o = c
		goto c
	}
	h = n
a:
	D = 1
	o = h<<(uint(D)%32) | D
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	m.StepsLeft = b - 1
	R = Fn6838(m, l0, l1, l5, l4, 0)
	a = m.M
	b = m.StepsLeft
	i = R
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
d:
	s = q + 72
	m.StepsLeft = b - 1
	H = Fn6632(m, l0, s, l3, 1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		i = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(I+56)))
	t = *(*int32)(unsafe.Add(a, uint32(p+J)))
	if t == 0 {
		i = j
		goto b
	}
	u = t
	goto e
f:
	i = 0
	goto b
g:
	h = int32(uint32(e) >> 16)
	goto a
h:
	d = c + 8
	goto i
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = (N - 48) & 255
	if uint32(g) < 2 {
		h = v
		goto a
	}
	k = d + 1
	w = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = w*10 + (O-48)&255
	y = k + 1
	if uint32(y) < uint32(d+g) {
		k = y
		w = x
		goto m
	}
	n = x
	goto l
}
func Fn7375(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, F, j, f, g, k, G, d, l, H, I, J, n, K, c, o int32
	var L, p, q, r, s, t, u, v, w, N, x, y, h, O, z, P int32
	var A, B, Q, R, C, S, T, D, U, V, W, X, i, Y, Z, E int32
	var aa int32
	_, _, _ = O, Y, aa
	e = *(*int32)(unsafe.Add(b, _consts[54]))
	if e != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[56]))
	O = base.B2i32(128 < h)
	if 128 < h {
		goto f
	}
	z = 0
g:
	if 128 < h {
		goto h
	}
	m.StepsLeft = a
	return
d:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	j = int32(1) << (uint(32-F) % 32)
	f = e + j<<2
	g = e
	k = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(G) < 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d == 0 {
		goto a
	}
	l = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(l)))
	if H != l {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if I == 1 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n != 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if K != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
a:
	x = 4
	y = k + 1
	if y != j {
		f = f + x
		g = g + x
		k = y
		goto i
	}
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto e
j:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+4)) = uint8(J)
	m.StepsLeft = a - 1
	Fn3820(m, d)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn1062(m, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	goto m
n:
	c = d + 192
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c-161))))
	switch L - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	w = o + 1
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(w) < uint32(N) {
		c = c + 312
		o = w
		goto p
	}
	goto o
c:
	m.StepsLeft = a - 1
	Fn1062(m, v)
	b = m.M
	a = m.StepsLeft
	goto b
r:
	r = *(*int32)(unsafe.Add(b, uint32(c-108)))
	if r != 4 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(b, uint32(c-128)))
	if s != c-116 {
		goto u
	}
v:
	t = *(*int32)(unsafe.Add(b, uint32(c-148)))
	if t != c-136 {
		goto w
	}
x:
	u = *(*int32)(unsafe.Add(b, uint32(c-160)))
	if u == 16 {
		goto b
	}
	v = u
	goto c
q:
	p = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if p != c {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(b, uint32(c-160)))
	if q != c-144 {
		v = q
		goto c
	}
	goto b
y:
	m.StepsLeft = a - 1
	Fn1062(m, p)
	b = m.M
	a = m.StepsLeft
	goto z
s:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
	goto t
u:
	m.StepsLeft = a - 1
	Fn1062(m, s)
	b = m.M
	a = m.StepsLeft
	goto v
w:
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
	goto x
f:
	z = 28
	goto g
h:
	P = m.G1
	A = 40
	*(*int32)(unsafe.Add(b, uint32(P+A))) = z
	B = 8529987
	Q = m.G1
	R = *(*int32)(unsafe.Add(b, uint32(Q+A)))
	m.StepsLeft = a - 1
	C = Fn927(m, R)
	b = m.M
	a = m.StepsLeft
	S = *(*int32)(unsafe.Add(b, _consts[12]))
	if S < 0 {
		goto A
	}
	m.StepsLeft = a - 1
	T = Fn1027(m, 25925896)
	b = m.M
	a = m.StepsLeft
	D = T
B:
	U = *(*int32)(unsafe.Add(b, _consts[13]))
	V = *(*int32)(unsafe.Add(b, _consts[14]))
	W = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if W == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	X = Fn1018(m, B)
	b = m.M
	a = m.StepsLeft
	i = 25925896
	m.StepsLeft = a - 1
	Y = Fn985(m, B, X, 1, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 58, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 32, i)
	b = m.M
	a = m.StepsLeft
C:
	m.StepsLeft = a - 1
	Z = Fn1018(m, C)
	b = m.M
	a = m.StepsLeft
	E = 25925896
	m.StepsLeft = a - 1
	aa = Fn985(m, C, Z, 1, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 10, E)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[14])) = V
	*(*int32)(unsafe.Add(b, _consts[13])) = U
	if base.B2i32(D == 0) == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(b, _consts[8])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
A:
	D = 0
	goto B
D:
	m.StepsLeft = a - 1
	Fn1028(m, 25925896)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn7400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, h, i, j, k, p, N, l, G, O, P, Q, H int32
	var R, S, T, n, I, U, V, W, J, X, e, o, K, Y, Z, aa int32
	var L, ab int32
	f = 8400095
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == c {
		e = f
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	r = c + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = q & 255
	if 0 <= q {
		goto c
	}
	if g == r {
		e = f
		goto a
	}
	t = s & 127
	u = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	v = c + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = u & 255
	if 0 <= u {
		goto d
	}
	if v == g {
		e = f
		goto a
	}
	x = w<<7&16256 | t
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	z = c + 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	A = y & 255
	if 0 <= y {
		goto e
	}
	if z == g {
		e = f
		goto a
	}
	B = A<<14&2080768 | x
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	D = c + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	E = C & 255
	if 0 <= C {
		goto f
	}
	if D == g {
		e = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 5
	if 15 < uint32(F) {
		e = f
		goto a
	}
	k = E<<21&266338304 | F<<28 | B
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if uint32(T) <= uint32(k) {
		goto i
	}
	m.StepsLeft = b
	return 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if K != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	L = Y + Z - aa
k:
	m.StepsLeft = b - 1
	ab = Fn7050(m, o, L, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ab
b:
	k = int32(int64(i<<(uint(h)%32)) | int64(j))
	goto g
c:
	h = 0
	i = s
	j = 0
	goto b
d:
	h = 7
	i = w
	j = t
	goto b
e:
	h = 14
	i = A
	j = x
	goto b
f:
	h = 21
	i = E
	j = B
	goto b
l:
	e = 8516815
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+176)))
	if N == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if uint32(S) <= uint32(k) {
		goto l
	}
	m.StepsLeft = b
	return 1
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if G != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	H = O + P - Q
o:
	m.StepsLeft = b - 1
	R = Fn7050(m, l, H, 8471742)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return R
n:
	H = G
	goto o
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if I != 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	J = U + V - W
q:
	m.StepsLeft = b - 1
	X = Fn7050(m, n, J, 8466230)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return X
p:
	J = I
	goto q
j:
	L = K
	goto k
}
func Fn7412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, q, e, r, O, P, i, Q, s, j, t, u, v, R, h int32
	var w, S, T, k, x, U, y, l, z, A, B, V, W, n, C, X int32
	var D, o, E, F, G, H, I, J, Y, f, p, Z, aa, ab, K, L int32
	var N, d int32
	g = m.G0
	c = g + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = q - e
	if 1073741825 <= uint32(r) {
		goto c
	}
	if 4 <= uint32(r) {
		goto d
	}
	w = e
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8463797
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w + T - S
	k = 0
	x = g + -16
	U = m.G0
	y = 16
	l = U - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	m.StepsLeft = b - 1
	z = Fn5133(m, 8452102, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + y
	if z == 0 {
		d = k
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if B == 0 {
		d = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	d = k
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8496400
	*(*int32)(unsafe.Add(a, uint32(c))) = e + P - O
	i = 0
	Q = m.G0
	s = 16
	j = Q - s
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	m.StepsLeft = b - 1
	t = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + s
	if t == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if v == 0 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	d = i
	goto a
f:
	if uint32(q-h) <= 3 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 8
	I = 1
	if H == I {
		d = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	J = g + -48
	Y = m.G0
	f = Y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	m.StepsLeft = b - 1
	p = Fn5133(m, 8401544, J)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto h
	}
i:
	m.G0 = f + 16
	d = 0
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	h = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if R == 1836278016 {
		goto f
	}
	w = h
	goto e
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8475432
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + W - V
	n = 0
	C = g + -32
	X = m.G0
	D = 16
	o = X - D
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	m.StepsLeft = b - 1
	E = Fn5133(m, 8452102, C)
	a = m.M
	b = m.StepsLeft
	m.G0 = o + D
	if E == 0 {
		d = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if G == 0 {
		d = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	d = n
	goto a
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + ab - Z
	m.StepsLeft = b - 1
	K = Fn5132(m, 8452102, f)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if N == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, t int64
	var c, u, v, d, w, e, f, i, j, p, x, y, q, z, A, B int32
	var g, h, k, l, r, C, D, s, E, F int32
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = n & -4294967296
	if o != -498216206336 {
		goto g
	}
	c = base.I32_wrap_i64(n)
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(base.B2i32(d == 25520512)|base.B2i32(d == 25520464) == 0)&base.B2i32(d != 25520488) != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == l1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		goto h
	}
i:
	j = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == j {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p != 0 {
		j = p
		goto j
	}
c:
	if base.B2i32(d != 25515568)&base.B2i32(d != 25515592) != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if t&7 != 6 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == l1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		goto k
	}
d:
	l = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == l {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if r != 0 {
		l = r
		goto l
	}
b:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 401, 0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	m.StepsLeft = b
	return 1
e:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if o != -532575944704 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b
	return 1
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != e {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != l1 {
		goto f
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(z) <= uint32(q) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+q<<2)+12))
	if A != i {
		goto c
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto m
	}
	goto i
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != g {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D != l1 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(E) <= uint32(s) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+s<<2)+12))
	if F == k {
		goto a
	}
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, G, c, H, I, J, e, t, f, u, k, v, l, w, n int32
	var K, g, x, q, L, o, r, y, z, A, N, O, B, P, Q, R int32
	var S, T, U, V, W, X, Y, C, i, Z, aa, D, ab, ac, j, ad int32
	var E, ae, af, s int32
	var ag, p int64
	var h float64
	F = m.G0
	d = F - 48
	m.G0 = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch G {
	case 0:
		goto e
	case 1:
		c = 2
		goto a
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return s
a:
	H = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[57])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 10
	goto a
s:
	c = 17
	goto a
r:
	c = 16
	goto a
q:
	c = 3
	goto a
p:
	c = 15
	goto a
o:
	c = 14
	goto a
n:
	c = 12
	goto a
m:
	c = 7
	goto a
l:
	c = 11
	goto a
k:
	c = 1
	goto a
j:
	c = 6
	goto a
i:
	c = 5
	goto a
h:
	c = 9
	goto a
g:
	c = 8
	goto a
e:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag | -541165879296
	s = 1
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = k >> 31
	if 300001 <= uint32(k^v-v) {
		goto v
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, W, X, f)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Y == 0 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Z = Fn11149(m, i, 24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(Z) | -541165879296
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	D = 1
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(D)))
	if ab == D {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if f == 0 {
		s = j
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	E = 1
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ad))), base.Ui32(E)))
	if ae == E {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	s = j
	goto b
C:
	u = 4
	m.StepsLeft = b - 1
	Fn193(m, u, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == t {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto u
v:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	l = 0
	w = 16
	n = d + w
	h = base.F64_convert_i32_s(k)
	K = m.G0
	g = K - w
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto D
	}
	Q = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Q&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	S = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(S)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, h, g+4)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(V)
E:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
D:
	x = d + 47
	q = base.I32_trunc_sat_f64_s(h)
	if 0 <= q {
		goto F
	}
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(L)
	o = 0 - q
	r = d + 17
G:
	y = x - r
	if y <= 9 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	O = Fn622(m, r, o)
	a = m.M
	b = m.StepsLeft
	B = O
J:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(P)
	goto E
F:
	o = q
	r = n
	goto G
H:
	z = 1
	A = int32(uint32((32-base.I32_clz(o|z))*1233) >> 12)
	N = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[18])))
	if y < A-base.B2i32(uint32(o) < uint32(N))+z {
		B = x
		goto J
	}
	goto I
w:
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, C, 1)
	a = m.M
	b = m.StepsLeft
	j = C
	goto c
x:
	j = 0
	goto c
y:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn349(m, ac)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, af)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, c, K, L, N, e, u, f, v, k, w, l, x, n int32
	var O, g, y, r, P, o, s, z, A, B, Q, R, C, S, T, U int32
	var V, W, X, Y, Z, aa, ab, D, i, ac, E, p, F, ad, ae, af int32
	var ag, G, ah, ai, j, aj, H, ak, al, t int32
	var am, q int64
	var h float64
	I = m.G0
	d = I - 48
	m.G0 = d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch J {
	case 0:
		goto e
	case 1:
		c = 2
		goto a
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return t
a:
	K = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[57])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 10
	goto a
s:
	c = 17
	goto a
r:
	c = 16
	goto a
q:
	c = 3
	goto a
p:
	c = 15
	goto a
o:
	c = 14
	goto a
n:
	c = 12
	goto a
m:
	c = 7
	goto a
l:
	c = 11
	goto a
k:
	c = 1
	goto a
j:
	c = 6
	goto a
i:
	c = 5
	goto a
h:
	c = 9
	goto a
g:
	c = 8
	goto a
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = am | -541165879296
	t = 1
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, Z, aa, f)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ab == 0 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto x
	}
	ac = m.G0
	E = 16
	p = ac - E
	m.G0 = p
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	m.StepsLeft = b - 1
	Fn347(m, p+3, ad, ae, i)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	m.G0 = p + E
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(af) | -541165879296
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = 1
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(G)))
	if ah == G {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if f == 0 {
		t = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 1
	ak = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(H)))
	if ak == H {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	t = j
	goto b
C:
	v = 4
	m.StepsLeft = b - 1
	Fn193(m, v, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == u {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto u
v:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	l = 0
	x = 16
	n = d + x
	h = base.F64_convert_i32_s(k)
	O = m.G0
	g = O - x
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto D
	}
	T = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if T&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	V = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, h, g+4)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(W+X))) = uint8(Y)
E:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
D:
	y = d + 47
	r = base.I32_trunc_sat_f64_s(h)
	if 0 <= r {
		goto F
	}
	P = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
	o = 0 - r
	s = d + 17
G:
	z = y - s
	if z <= 9 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	R = Fn622(m, s, o)
	a = m.M
	b = m.StepsLeft
	C = R
J:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(S)
	goto E
F:
	o = r
	s = n
	goto G
H:
	A = 1
	B = int32(uint32((32-base.I32_clz(o|A))*1233) >> 12)
	Q = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[18])))
	if z < B-base.B2i32(uint32(o) < uint32(Q))+A {
		C = y
		goto J
	}
	goto I
w:
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, D, 1)
	a = m.M
	b = m.StepsLeft
	j = D
	goto c
x:
	j = 0
	goto c
y:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn349(m, ai)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, al)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, c, N, O, P, f, u, g, v, k, w, l, x, n int32
	var Q, h, y, q, R, o, r, z, A, B, S, T, C, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, D, e, E, F, ae, G, af, H, ag int32
	var s, ah, ai, I, aj, ak, j, al, J, am, an, t int32
	var ao, p int64
	var i float64
	K = m.G0
	d = K - 48
	m.G0 = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch L {
	case 0:
		goto g
	case 1:
		c = 2
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return t
a:
	N = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[57])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	m.StepsLeft = b - 1
	f = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = 10
	goto a
u:
	c = 17
	goto a
t:
	c = 16
	goto a
s:
	c = 3
	goto a
r:
	c = 15
	goto a
q:
	c = 14
	goto a
p:
	c = 12
	goto a
o:
	c = 7
	goto a
n:
	c = 11
	goto a
m:
	c = 1
	goto a
l:
	c = 6
	goto a
k:
	c = 5
	goto a
j:
	c = 9
	goto a
i:
	c = 8
	goto a
g:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao | -541165879296
	t = 1
	goto b
w:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto x
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, ab, ac, g)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ad == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != ae {
		goto d
	}
	G = 9
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E+G))))
	H = int32(1) << (uint(F) % 32)
	if H&63669 != 0 {
		s = G
		goto e
	}
	if H&1610 != 0 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if af != ag {
		goto d
	}
	s = 13
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(ah) | -541165879296
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = 1
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ai))), base.Ui32(I)))
	if aj == I {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if g == 0 {
		t = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(J)))
	if am == J {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	t = j
	goto b
F:
	v = 4
	m.StepsLeft = b - 1
	Fn193(m, v, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.StepsLeft = b - 1
	g = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if g == u {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto w
x:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	l = 0
	x = 16
	n = d + x
	i = base.F64_convert_i32_s(k)
	Q = m.G0
	h = Q - x
	m.G0 = h
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == l)|base.F64_ne(i, base.F64_trunc(i))) == l {
		goto G
	}
	V = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if V&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	X = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(X)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, i, h+4)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z))) = uint8(aa)
H:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
G:
	y = d + 47
	q = base.I32_trunc_sat_f64_s(i)
	if 0 <= q {
		goto I
	}
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	o = 0 - q
	r = d + 17
J:
	z = y - r
	if z <= 9 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	T = Fn622(m, r, o)
	a = m.M
	b = m.StepsLeft
	C = T
M:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	goto H
I:
	o = q
	r = n
	goto J
K:
	A = 1
	B = int32(uint32((32-base.I32_clz(o|A))*1233) >> 12)
	S = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[18])))
	if z < B-base.B2i32(uint32(o) < uint32(S))+A {
		C = y
		goto M
	}
	goto L
y:
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, D, 1)
	a = m.M
	b = m.StepsLeft
	j = D
	goto c
z:
	j = 0
	goto c
d:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	s = 13
	goto e
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn349(m, ak)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, an)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, c, N, O, P, f, u, g, v, k, w, l, x, n int32
	var Q, h, y, r, R, o, s, z, A, B, S, T, C, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, D, e, E, F, ae, af, G, ag, ah int32
	var ai, aj, H, p, ak, I, al, am, j, an, J, ao, ap, t int32
	var q int64
	var i float64
	K = m.G0
	d = K - 48
	m.G0 = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch L {
	case 0:
		goto g
	case 1:
		c = 2
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return t
a:
	N = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[57])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	m.StepsLeft = b - 1
	f = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = 10
	goto a
u:
	c = 17
	goto a
t:
	c = 16
	goto a
s:
	c = 3
	goto a
r:
	c = 15
	goto a
q:
	c = 14
	goto a
p:
	c = 12
	goto a
o:
	c = 7
	goto a
n:
	c = 11
	goto a
m:
	c = 1
	goto a
l:
	c = 6
	goto a
k:
	c = 5
	goto a
j:
	c = 9
	goto a
i:
	c = 8
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -541165879284
	t = 1
	goto b
w:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = k >> 31
	if 300001 <= uint32(k^w-w) {
		goto x
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, ab, ac, g)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ad == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != ae {
		goto e
	}
	switch F - 1 {
	case 0, 2:
		goto A
	case 1, 3:
		goto B
	default:
	case 5:
		goto C
	case 7:
		goto D
	}
E:
	p = 12
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(p) | -541165879296
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = 1
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(I)))
	if al == I {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	j = 1
d:
	if g == 0 {
		t = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(an))), base.Ui32(J)))
	if ao == J {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	t = j
	goto b
J:
	v = 4
	m.StepsLeft = b - 1
	Fn193(m, v, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.StepsLeft = b - 1
	g = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if g == u {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto w
x:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	l = 0
	x = 16
	n = d + x
	i = base.F64_convert_i32_s(k)
	Q = m.G0
	h = Q - x
	m.G0 = h
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == l)|base.F64_ne(i, base.F64_trunc(i))) == l {
		goto K
	}
	V = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if V&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	X = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(X)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, i, h+4)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z))) = uint8(aa)
L:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto d
K:
	y = d + 47
	r = base.I32_trunc_sat_f64_s(i)
	if 0 <= r {
		goto M
	}
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	o = 0 - r
	s = d + 17
N:
	z = y - s
	if z <= 9 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	T = Fn622(m, s, o)
	a = m.M
	b = m.StepsLeft
	C = T
Q:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	goto L
M:
	o = r
	s = n
	goto N
O:
	A = 1
	B = int32(uint32((32-base.I32_clz(o|A))*1233) >> 12)
	S = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[18])))
	if z < B-base.B2i32(uint32(o) < uint32(S))+A {
		C = y
		goto Q
	}
	goto P
y:
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, D, 1)
	a = m.M
	b = m.StepsLeft
	j = D
	goto d
z:
	j = 0
	goto d
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ai<<3&8|int32(uint32(aj)>>5) != 0 {
		goto R
	}
	H = 12
S:
	p = H
	goto c
e:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ag != ah {
		goto e
	}
	goto E
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 6 < uint32(af) {
		goto T
	}
	G = 12
U:
	p = G
	goto c
B:
	p = 13
	goto c
T:
	G = 13
	goto U
R:
	H = 13
	goto S
F:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn349(m, am)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, ap)
	a = m.M
	b = m.StepsLeft
	goto I
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C int32
	var D int64
	switch l1 {
	case 0:
		e = *(*float64)(unsafe.Add(a, uint32(l2)+40))
		*(*float64)(unsafe.Add(a, uint32(l0)+40)) = e
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = r | 1
		return
	case 1:
		B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = C | 2
		return
	case 2:
		b = *(*float64)(unsafe.Add(a, uint32(l2)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l | 4
		return
	case 3:
		f = *(*float64)(unsafe.Add(a, uint32(l2)+48))
		*(*float64)(unsafe.Add(a, uint32(l0)+48)) = f
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = s | 8
		return
	case 4:
		j = *(*float64)(unsafe.Add(a, uint32(l2)+80))
		*(*float64)(unsafe.Add(a, uint32(l0)+80)) = j
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = w | 16
		return
	case 5:
		i = *(*float64)(unsafe.Add(a, uint32(l2)+72))
		*(*float64)(unsafe.Add(a, uint32(l0)+72)) = i
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = v | 32
		return
	case 6:
		g = *(*float64)(unsafe.Add(a, uint32(l2)+56))
		*(*float64)(unsafe.Add(a, uint32(l0)+56)) = g
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = t | 64
		return
	case 7:
		d = *(*float64)(unsafe.Add(a, uint32(l2)+24))
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = d
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = o | 128
		return
	case 8:
		p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = q | 256
		return
	case 9:
		k = *(*float64)(unsafe.Add(a, uint32(l2)+88))
		*(*float64)(unsafe.Add(a, uint32(l0)+88)) = k
		x = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = x | 512
		return
	case 10:
		D = *(*int64)(unsafe.Add(a, uint32(l2)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = D
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = y | 1024
		return
	case 11:
		h = *(*float64)(unsafe.Add(a, uint32(l2)+64))
		*(*float64)(unsafe.Add(a, uint32(l0)+64)) = h
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = u | 2048
		return
	case 12:
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z | 4096
		A = *(*int32)(unsafe.Add(a, uint32(l2)+104))
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
		return
	case 13:
		c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = n | 8192
		return
	default:
		*(*int32)(unsafe.Add(a, _consts[8])) = 8605528
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn7918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, b int64
	var p, c int32
	var q, r, s, t, u, v, w, x, y, z float64
	d = -515396075520
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	e = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if uint64(e) < 18446743528248705024 {
		q = base.F64_reinterpret_i64(e)
	} else {
		q = base.F64_convert_i32_s(base.I32_wrap_i64(e))
	}
	if base.F64_ne(q, float64(0)) != 0 {
		b = d
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(c+24)))
		if uint64(f) < 18446743528248705024 {
			r = base.F64_reinterpret_i64(f)
		} else {
			r = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		}
		if base.F64_ne(r, float64(0)) != 0 {
			b = d
		} else {
			g = *(*int64)(unsafe.Add(a, uint32(c+32)))
			if uint64(g) < 18446743528248705024 {
				s = base.F64_reinterpret_i64(g)
			} else {
				s = base.F64_convert_i32_s(base.I32_wrap_i64(g))
			}
			if base.F64_ne(s, float64(0)) != 0 {
				b = d
			} else {
				h = *(*int64)(unsafe.Add(a, uint32(c+40)))
				if uint64(h) < 18446743528248705024 {
					t = base.F64_reinterpret_i64(h)
				} else {
					t = base.F64_convert_i32_s(base.I32_wrap_i64(h))
				}
				if base.F64_ne(t, float64(0)) != 0 {
					b = d
				} else {
					i = *(*int64)(unsafe.Add(a, uint32(c+48)))
					if uint64(i) < 18446743528248705024 {
						u = base.F64_reinterpret_i64(i)
					} else {
						u = base.F64_convert_i32_s(base.I32_wrap_i64(i))
					}
					if base.F64_ne(u, float64(0)) != 0 {
						b = d
					} else {
						j = *(*int64)(unsafe.Add(a, uint32(c+56)))
						if uint64(j) < 18446743528248705024 {
							v = base.F64_reinterpret_i64(j)
						} else {
							v = base.F64_convert_i32_s(base.I32_wrap_i64(j))
						}
						if base.F64_ne(v, float64(0)) != 0 {
							b = d
						} else {
							k = *(*int64)(unsafe.Add(a, uint32(c - -64)))
							if uint64(k) < 18446743528248705024 {
								w = base.F64_reinterpret_i64(k)
							} else {
								w = base.F64_convert_i32_s(base.I32_wrap_i64(k))
							}
							if base.F64_ne(w, float64(0)) != 0 {
								b = d
							} else {
								l = *(*int64)(unsafe.Add(a, uint32(c+72)))
								if uint64(l) < 18446743528248705024 {
									x = base.F64_reinterpret_i64(l)
								} else {
									x = base.F64_convert_i32_s(base.I32_wrap_i64(l))
								}
								if base.F64_ne(x, float64(0)) != 0 {
									b = d
								} else {
									n = *(*int64)(unsafe.Add(a, uint32(c+80)))
									if uint64(n) < 18446743528248705024 {
										y = base.F64_reinterpret_i64(n)
									} else {
										y = base.F64_convert_i32_s(base.I32_wrap_i64(n))
									}
									if base.F64_ne(y, float64(0)) != 0 {
										b = d
									} else {
										o = *(*int64)(unsafe.Add(a, uint32(c+88)))
										if uint64(o) < 18446743528248705024 {
											z = base.F64_reinterpret_i64(o)
										} else {
											z = base.F64_convert_i32_s(base.I32_wrap_i64(o))
										}
										b = base.I64_extend_i32_u(base.F64_eq(z, float64(0))) | -515396075520
									}
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int64)(unsafe.Add(a, uint32(p-16))) = b
	return 1
}
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, o, u, H, g, h, I, e, v, p, J, i, q, w, x int32
	var y, K, L, z, N, O, P, Q, R, S, T, A, r, U, j, f int32
	var k, l, B, s, C, n, D int64
	var E, V, d, t, F float64
	G = m.G0
	c = G - 48
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	o = 8637704
d:
	k = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(k) <= 18446743536838639615 {
		goto e
	}
	u = 0
	m.StepsLeft = b - 1
	H = Fn1672(m, l0, o, c+40)
	a = m.M
	b = m.StepsLeft
	if H == u {
		f = u
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+40))
	d = V
f:
	t = float64(0)
	if base.F64_eq(d, t) != 0 {
		goto g
	}
	F = base.F64_add(base.F64_trunc(d), t)
h:
	if base.B2i32(uint64(base.I64_reinterpret_f64(d)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(F, d) == 0 {
		goto i
	}
	if base.F64_le(base.F64_abs(d), float64(8.64e+15)) == 0 {
		goto j
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	j = Fn6851(m, l0, 25536296, 8637760, c+8)
	a = m.M
	b = m.StepsLeft
	if j == r {
		f = r
		goto a
	}
	B = base.I64_trunc_sat_f64_s(d)
	s = 1000
	C = base.I64_div_s(B, s)
	n = B - C*s
	*(*float64)(unsafe.Add(a, uint32(j+16))) = base.F64_convert_i64_s(n>>63 + C)
	if n < 0 {
		goto k
	}
	D = n
l:
	*(*int64)(unsafe.Add(a, uint32(j+24))) = D*1000000&4294967232 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	f = 1
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
c:
	o = l2 + 16
	goto d
e:
	if uint64(k) < 18446743528248705024 {
		goto m
	}
	E = base.F64_convert_i32_s(base.I32_wrap_i64(k))
n:
	d = E
	goto f
m:
	E = base.F64_reinterpret_i64(k)
	goto n
g:
	F = t
	goto h
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	g = 0
	h = c + 8
	I = m.G0
	e = I - 16
	m.G0 = e
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == g)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == g)|base.F64_ne(d, base.F64_trunc(d))) == g {
		goto o
	}
	O = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if O&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 6
	*(*int64)(unsafe.Add(a, _consts[21])) = 94489280506
	Q = 101
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(Q)
	*(*int32)(unsafe.Add(a, _consts[23])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[24])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[25])) = 9
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	m.StepsLeft = b - 1
	Fn10886(m, d, e+4)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(R+S))) = uint8(T)
p:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn11038(m, l0, 731, c, 1)
	a = m.M
	b = m.StepsLeft
	f = g
	goto a
o:
	v = c + 39
	p = base.I32_trunc_sat_f64_s(d)
	if 0 <= p {
		goto q
	}
	J = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(J)
	i = 0 - p
	q = c + 9
r:
	w = v - q
	if w <= 9 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	L = Fn622(m, q, i)
	a = m.M
	b = m.StepsLeft
	z = L
u:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(N)
	goto p
q:
	i = p
	q = h
	goto r
s:
	x = 1
	y = int32(uint32((32-base.I32_clz(i|x))*1233) >> 12)
	K = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[18])))
	if w < y-base.B2i32(uint32(i) < uint32(K))+x {
		z = v
		goto u
	}
	goto t
j:
	A = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 730, A, 1)
	a = m.M
	b = m.StepsLeft
	f = A
	goto a
k:
	D = n + s
	goto l
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, b, o, f, G, H, I, p, q, r, J, s, t, u, K, h int32
	var L, N, O, P, Q, R, S, T, U, V, W, v, X, d, Y, w int32
	var x, Z, aa, y, i, z, ab, A, ac, ad, ae, af, e, B, C, j int32
	var k, ag, ah, D, l, g, E, n int64
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(k)
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 25536320 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if V&48 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	W = Fn5044(m, l0, 4263, 4273, b+4)
	a = m.M
	c = m.StepsLeft
	j = W
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return j
d:
	v = b + 4
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 16
	E = *(*int64)(unsafe.Add(a, uint32(w)))
	if E&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	i = Fn6416(m, l0, 1, w, 25355324)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto e
f:
	p = 16
	ag = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	q = 56
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	s = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + p | s
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + q | s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if l1 != 0 {
		goto i
	}
	t = 8637704
j:
	m.StepsLeft = c - 1
	u = Fn7953(m, l0, t, 8637704, b+32)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	j = u
	goto e
i:
	t = o
	goto j
k:
	l = -515396075520
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = base.I32_wrap_i64(ag)
	if K != h>>12 {
		g = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L != int32(uint32(h)>>8)&15 {
		g = l
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != h&255 {
		g = l
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	g = base.I64_extend_i32_u(base.B2i32(O == P)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	z = Fn5683(m, l0, x, d+28)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	if B == C {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	x = base.I32_wrap_i64(E)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(y == 25515568)|base.B2i32(y == 25515592) != 0 {
		goto m
	}
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int64)(unsafe.Add(a, uint32(ab-8)))
	if 18446743528248705024 <= uint64(n) {
		goto p
	}
	A = 0
q:
	switch A {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto o
t:
	e = 8477382
	goto a
u:
	e = 8534366
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto a
w:
	e = 8411591
	goto a
y:
	e = 8479425
	goto a
x:
	e = 8493787
	goto a
r:
	e = 8480040
	goto a
s:
	e = 8529440
	goto a
p:
	A = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto q
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, f, i, j, k, s, t, u, v, w, x, l, y, n int32
	var g, z, d, A, B, C, h int32
	var D, E, F, G, H, I, o, p, J int64
	var q float64
	r = m.G0
	c = r - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e+271820) < 547580 {
		goto a
	}
	if e < 0 {
		goto d
	}
	if e != 275760 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 9 {
		goto e
	}
	if l < 10 {
		goto a
	}
b:
	n = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 755, n, 1)
	a = m.M
	b = m.StepsLeft
	h = n
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	d = Fn6851(m, l0, 25540488, 8637760, c)
	a = m.M
	b = m.StepsLeft
	if d == g {
		h = g
		goto c
	}
	D = int64(*(*int32)(unsafe.Add(a, uint32(l1)+32)))
	E = int64(*(*int32)(unsafe.Add(a, uint32(l1)+28)))
	F = int64(*(*int32)(unsafe.Add(a, uint32(l1)+24)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(A|(B<<8|C<<12)) | -541165879296
	o = D | (H<<36 | I<<42 | G<<30 | F<<20 | E<<10)
	q = base.F64_reinterpret_i64(o)
	if base.F64_ne(q, q) != 0 {
		goto f
	}
	p = o
g:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = p
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = J
	h = d
	goto c
d:
	if e != -271821 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(f == 4)&base.B2i32(i == 19) == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if x != 0 {
		goto a
	}
	goto b
h:
	j = 4
	if f == j {
		goto i
	}
	k = base.B2i32(j < f)
j:
	if k != 0 {
		goto a
	}
	goto b
i:
	k = base.B2i32(19 < i)
	goto j
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 14 <= y {
		goto b
	}
	goto a
f:
	p = 9221120237041090560
	goto g
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, b, l, j, Q, R, S, n, T, v, U, w, d, V, g, k int32
	var o, x, y, z, W, X, Y, Z, aa, ab, A, ac, B, p, ad, h int32
	var ae, af, ag, i, C, ah, ai, aj, ak, al, am, e, an, D, E, ao int32
	var ap, F, q, G, aq, H, ar, as, at, au, f, I, J, r int32
	var s, av, t, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, K, L, aG int64
	var N, u int64
	var O float64
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	l = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(s == -506806140923))
	if s&-4294967296 != -498216206336 {
		goto e
	}
	j = base.I32_wrap_i64(s)
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 25540488 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ak&48 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	al = Fn5044(m, l0, 4400, 4402, b)
	a = m.M
	c = m.StepsLeft
	r = al
f:
	m.G0 = b + 96
	m.StepsLeft = c
	return r
e:
	am = m.G0
	e = am - 32
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	D = an - 16
	N = *(*int64)(unsafe.Add(a, uint32(D)))
	if N&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = e + 32
	r = 0
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(j+16)))
	av = *(*int64)(unsafe.Add(a, uint32(j+32)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	if l1 == 0 {
		goto g
	}
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	if aw<<32 == -523986010112 {
		goto g
	}
	v = 0
	m.StepsLeft = c - 1
	U = Fn8035(m, l0, l, 8637704, b+48)
	a = m.M
	c = m.StepsLeft
	if U == v {
		C = v
		goto l
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n & 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(n)>>8) & 15
	w = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n >> (uint(w) % 32)
	ax = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	d = b + w
	V = m.G0
	g = V - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k+271820) < 547580 {
		goto a
	}
	if k < 0 {
		goto m
	}
	if k != 275760 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 9 {
		goto n
	}
	if A < 10 {
		goto a
	}
c:
	B = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 755, B)
	a = m.M
	c = m.StepsLeft
	i = B
h:
	m.G0 = g + 16
	if i != 0 {
		goto o
	}
p:
	C = base.B2i32(i != 0)
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	r = C
	goto f
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25540488, 8637760, g)
	a = m.M
	c = m.StepsLeft
	if h == p {
		i = p
		goto h
	}
	aA = int64(*(*int32)(unsafe.Add(a, uint32(d)+32)))
	aB = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	aC = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(ae|(af<<8|ag<<12)) | -541165879296
	K = aA | (aE<<36 | aF<<42 | aD<<30 | aC<<20 | aB<<10)
	O = base.F64_reinterpret_i64(K)
	if base.F64_ne(O, O) != 0 {
		goto q
	}
	L = K
r:
	*(*int64)(unsafe.Add(a, uint32(h+24))) = L
	aG = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = aG
	i = h
	goto h
m:
	if k != -271821 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(o == 4)&base.B2i32(x == 19) == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ab != 0 {
		goto a
	}
	goto c
s:
	y = 4
	if o == y {
		goto t
	}
	z = base.B2i32(y < o)
u:
	if z != 0 {
		goto a
	}
	goto c
t:
	z = base.B2i32(19 < x)
	goto u
n:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= ac {
		goto c
	}
	goto a
q:
	L = 9221120237041090560
	goto r
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = c - 1
	G = Fn5683(m, l0, E, e+28)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if I == J {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto d
j:
	E = base.I32_wrap_i64(N)
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto v
	}
	goto k
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int64)(unsafe.Add(a, uint32(aq-8)))
	if 18446743528248705024 <= uint64(u) {
		goto y
	}
	H = 0
z:
	switch H {
	case 0, 2:
		f = 8463970
		goto b
	default:
	case 4:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	c = m.StepsLeft
	goto x
C:
	f = 8477382
	goto b
D:
	f = 8534366
	goto b
E:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto b
F:
	f = 8411591
	goto b
H:
	f = 8479425
	goto b
G:
	f = 8493787
	goto b
A:
	f = 8480040
	goto b
B:
	f = 8529440
	goto b
y:
	H = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto z
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, b, o, f, G, H, I, p, q, r, J, s, t, u, K, h int32
	var L, N, O, P, Q, R, S, T, U, V, W, v, X, d, Y, w int32
	var x, Z, aa, y, i, z, ab, A, ac, ad, ae, af, e, B, C, j int32
	var k, ag, ah, D, l, g, E, n int64
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(k)
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 25540512 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if V&48 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	W = Fn5044(m, l0, 4438, 4440, b+4)
	a = m.M
	c = m.StepsLeft
	j = W
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return j
d:
	v = b + 4
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 16
	E = *(*int64)(unsafe.Add(a, uint32(w)))
	if E&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	i = Fn6416(m, l0, 1, w, 25355324)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto e
f:
	p = 16
	ag = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	q = 56
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	s = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + p | s
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536136
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + q | s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if l1 != 0 {
		goto i
	}
	t = 8637704
j:
	m.StepsLeft = c - 1
	u = Fn8147(m, l0, t, 8637704, b+32)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	j = u
	goto e
i:
	t = o
	goto j
k:
	l = -515396075520
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = base.I32_wrap_i64(ag)
	if K != h>>12 {
		g = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L != int32(uint32(h)>>8)&15 {
		g = l
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != h&255 {
		g = l
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	g = base.I64_extend_i32_u(base.B2i32(O == P)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	z = Fn5683(m, l0, x, d+28)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	if B == C {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	x = base.I32_wrap_i64(E)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(y == 25515568)|base.B2i32(y == 25515592) != 0 {
		goto m
	}
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int64)(unsafe.Add(a, uint32(ab-8)))
	if 18446743528248705024 <= uint64(n) {
		goto p
	}
	A = 0
q:
	switch A {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto o
t:
	e = 8477382
	goto a
u:
	e = 8534366
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto a
w:
	e = 8411591
	goto a
y:
	e = 8479425
	goto a
x:
	e = 8493787
	goto a
r:
	e = 8480040
	goto a
s:
	e = 8529440
	goto a
p:
	A = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto q
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, b, o, f, G, H, I, p, q, r, J, s, t, u, K, h int32
	var L, N, O, P, Q, R, S, T, U, V, W, v, X, d, Y, w int32
	var x, Z, aa, y, i, z, ab, A, ac, ad, ae, af, e, B, C, j int32
	var k, ag, ah, D, l, g, E, n int64
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(k)
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 25540536 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if V&48 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	W = Fn5044(m, l0, 4465, 4471, b+4)
	a = m.M
	c = m.StepsLeft
	j = W
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return j
d:
	v = b + 4
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 16
	E = *(*int64)(unsafe.Add(a, uint32(w)))
	if E&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	i = Fn6416(m, l0, 1, w, 25355324)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto e
f:
	p = 16
	ag = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	q = 56
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	s = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + p | s
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + q | s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if l1 != 0 {
		goto i
	}
	t = 8637704
j:
	m.StepsLeft = c - 1
	u = Fn8205(m, l0, t, 8637704, b+32)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	j = u
	goto e
i:
	t = o
	goto j
k:
	l = -515396075520
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = base.I32_wrap_i64(ag)
	if K != h>>12 {
		g = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L != int32(uint32(h)>>8)&15 {
		g = l
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != h&255 {
		g = l
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	g = base.I64_extend_i32_u(base.B2i32(O == P)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	z = Fn5683(m, l0, x, d+28)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	if B == C {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	x = base.I32_wrap_i64(E)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(y == 25515568)|base.B2i32(y == 25515592) != 0 {
		goto m
	}
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int64)(unsafe.Add(a, uint32(ab-8)))
	if 18446743528248705024 <= uint64(n) {
		goto p
	}
	A = 0
q:
	switch A {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto o
t:
	e = 8477382
	goto a
u:
	e = 8534366
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto a
w:
	e = 8411591
	goto a
y:
	e = 8479425
	goto a
x:
	e = 8493787
	goto a
r:
	e = 8480040
	goto a
s:
	e = 8529440
	goto a
p:
	A = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto q
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aK, c, C, k, D, E, F, aL, aM, aN, aO, G, b, e, H, I int32
	var J, K, L, aP, aQ, aR, N, l, O, P, aS, aT, aU, Q, n, R int32
	var aV, aW, aX, aY, S, o, T, U, V, W, aZ, a0, a1, X, p, Y int32
	var Z, a2, a3, a4, q, aa, a5, a6, a7, a8, ab, r, ac, ad, ae, af int32
	var a9, ba, bb, ag, s, ah, ai, bc, bd, be, f, aj, bf, bg, bh, t int32
	var ak, bi, bj, bk, bl, al, u, i, v, am, an, ao, bm, bn, bo, ap int32
	var bp, aq, ar, bq, br, bs, bt, as, w, x, j, y, z, A, at, B int32
	var au, av, aw, bu, bv, bw, ax, ay, bx, az, aA, aB, by, aC, aD, bz int32
	var bA, bB, bC, g, bD, aE, aF, bE, aG, bF, bG, bH, h, bI, aH, aI int32
	var aJ int32
	var bJ int64
	aK = m.G0
	c = aK - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25954168
	C = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 137438953473
	k = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | D
	m.StepsLeft = d - 1
	Fn8295(m, c+C, l1)
	a = m.M
	d = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aL == D {
		goto e
	}
	aN = 84
	*(*uint16)(unsafe.Add(a, uint32(F+E<<1))) = uint16(aN)
f:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO + G
	b = c + 8
	e = l1 + 12
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = base.I32_div_s(H, int32(10))
	J = I + 48
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == G {
		goto g
	}
	aQ = J & 255
	*(*uint16)(unsafe.Add(a, uint32(L+K<<1))) = uint16(aQ)
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 1
	l = aR + N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	O = H - I*10 + 48
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == N {
		goto i
	}
	aT = O & 255
	*(*uint16)(unsafe.Add(a, uint32(P+l<<1))) = uint16(aT)
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 1
	n = aU + Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == Q {
		goto k
	}
	aX = 58
	*(*uint16)(unsafe.Add(a, uint32(R+n<<1))) = uint16(aX)
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = 1
	o = aY + S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = base.I32_div_s(T, int32(10))
	V = U + 48
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == S {
		goto m
	}
	a0 = V & 255
	*(*uint16)(unsafe.Add(a, uint32(W+o<<1))) = uint16(a0)
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = 1
	p = a1 + X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Y = T - U*10 + 48
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == X {
		goto o
	}
	a3 = Y & 255
	*(*uint16)(unsafe.Add(a, uint32(Z+p<<1))) = uint16(a3)
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if l3&255 == 254 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 == 1 {
		goto q
	}
	a7 = 58
	*(*uint16)(unsafe.Add(a, uint32(aa+q<<1))) = uint16(a7)
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = 1
	r = a8 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = base.I32_div_s(ac, int32(10))
	ae = ad + 48
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == ab {
		goto s
	}
	ba = ae & 255
	*(*uint16)(unsafe.Add(a, uint32(af+r<<1))) = uint16(ba)
t:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = 1
	s = bb + ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	ah = ac - ad*10 + 48
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == ag {
		goto u
	}
	bd = ah & 255
	*(*uint16)(unsafe.Add(a, uint32(ai+s<<1))) = uint16(bd)
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = be + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aj = l3 & 255
	if aj == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = bf + (bg*1000 + bh*1000000)
	if aj == 255 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq == 1 {
		goto x
	}
	bs = 46
	*(*uint16)(unsafe.Add(a, uint32(ar+f<<1))) = uint16(bs)
y:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = bt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	x = t
	y = 100000000
	A = as
	B = 0
	w = x
	j = y
	z = A
	at = B
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	au = base.I32_div_s(w, j)
	av = au + 48
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 1 {
		goto A
	}
	bv = av & 255
	*(*uint16)(unsafe.Add(a, uint32(aw+z<<1))) = uint16(bv)
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = 1
	ay = bw + ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	bx = base.I32_div_s(j, int32(10))
	az = at + ax
	aA = 255
	if uint32(az&aA) < uint32(l3&aA) {
		x = w - j*au
		y = bx
		A = ay
		B = az
		w = x
		j = y
		z = A
		at = B
		goto z
	}
a:
	aB = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = d - 1
	by = Fn8299(m, b, bJ, l4)
	a = m.M
	d = m.StepsLeft
	if by == aB {
		h = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aC == aD {
		goto C
	}
	if 1073741823 <= uint32(aC-aD) {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bF == 1 {
		goto E
	}
	m.StepsLeft = d - 1
	bH = Fn5138(m, c+8, aG, 0)
	a = m.M
	d = m.StepsLeft
	h = bH
b:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch bI - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	m.G0 = c + 128
	m.StepsLeft = d
	return h
e:
	aM = 84
	*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(aM)
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(K+L))) = uint8(J)
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(l+P))) = uint8(O)
	goto j
k:
	aW = 58
	*(*uint8)(unsafe.Add(a, uint32(n+R))) = uint8(aW)
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(o+W))) = uint8(V)
	goto n
o:
	*(*uint8)(unsafe.Add(a, uint32(p+Z))) = uint8(Y)
	goto p
q:
	a6 = 58
	*(*uint8)(unsafe.Add(a, uint32(q+aa))) = uint8(a6)
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(r+af))) = uint8(ae)
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(s+ai))) = uint8(ah)
	goto v
w:
	if t == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bi == 1 {
		goto H
	}
	bk = 46
	*(*uint16)(unsafe.Add(a, uint32(ak+f<<1))) = uint16(bk)
I:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = bl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	u = t
	i = 100000000
	v = al
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	am = base.I32_div_s(u, i)
	an = am + 48
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm == 1 {
		goto K
	}
	bn = an & 255
	*(*uint16)(unsafe.Add(a, uint32(ao+v<<1))) = uint16(bn)
L:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	bp = base.I32_div_s(i, int32(10))
	aq = u - i*am
	if aq != 0 {
		u = aq
		i = bp
		v = ap
		goto J
	}
	goto a
H:
	bj = 46
	*(*uint8)(unsafe.Add(a, uint32(ak+f))) = uint8(bj)
	goto I
K:
	*(*uint8)(unsafe.Add(a, uint32(v+ao))) = uint8(an)
	goto L
x:
	br = 46
	*(*uint8)(unsafe.Add(a, uint32(f+ar))) = uint8(br)
	goto y
A:
	*(*uint8)(unsafe.Add(a, uint32(z+aw))) = uint8(av)
	goto B
C:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+448))
	h = bC
	goto b
D:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+160))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = bD + aE
	aF = 0
	m.StepsLeft = d - 1
	Fn11038(m, g, 129, aF, aE)
	a = m.M
	d = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = bE - 1
	h = aF
	goto b
E:
	m.StepsLeft = d - 1
	bG = Fn5137(m, c+8, aG, 0)
	a = m.M
	d = m.StepsLeft
	h = bG
	goto b
d:
	m.StepsLeft = d - 1
	Fn1062(m, aJ)
	a = m.M
	d = m.StepsLeft
	goto c
G:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aI == k {
		goto c
	}
	aJ = aI
	goto d
F:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aH != k {
		aJ = aH
		goto d
	}
	goto c
	goto c
}
func Fn8336(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, y, b, z, g, p, q, A, B, C, r, D, s, E, t, e int32
	var h, c, u, f, v, F, G, w, j, k, l, x, H, I, J, K int32
	var L, N, O, n, P, Q, R, S int32
	var T, U, V, W, X, Y, o int64
	var Z float64
	i = 0
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(z-8)))
	T = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	Z = *(*float64)(unsafe.Add(a, uint32(g+16)))
	p = 24
	U = *(*int64)(unsafe.Add(a, uint32(g+p)))
	V = *(*int64)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(V)
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(U)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	q = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + p | 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != 0 {
		goto e
	}
	r = 8637704
f:
	m.StepsLeft = d - 1
	D = Fn8288(m, l0, r, b+20)
	a = m.M
	d = m.StepsLeft
	if D == 0 {
		n = i
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	E = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	t = b + 80
	m.StepsLeft = d - 1
	e = Fn6851(m, l0, 25542440, 8637760, t)
	a = m.M
	d = m.StepsLeft
	if e == s {
		n = i
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(e+16))) = base.F64_convert_i64_s(W)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = X | -541165879296
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y | -498216206336
	h = 2
	o = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = o
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if u != e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(h) < uint32(f) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = G + f
	if uint32(w) < uint32(h) {
		goto b
	}
	j = 3
	k = w
h:
	if uint32(h) < uint32(f) {
		goto i
	}
	l = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l
	if uint32(j) < uint32(k) {
		goto k
	}
	x = j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = x - l
m:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+64)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(N) | -539018395648
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(O-16))) = base.I64_extend_i32_u(e) | -498216206336
	n = 1
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = b + 96
	m.StepsLeft = d
	return n
e:
	r = B
	goto f
n:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto m
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if H != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if I != 0 {
		goto a
	}
	if u != 0 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	K = *(*int32)(unsafe.Add(a, uint32(c)+172))
	L = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(K) < uint32(L) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, c, 21)
	a = m.M
	d = m.StepsLeft
	goto a
g:
	v = 3
	if uint32(v) < uint32(f) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+196))
	j = v
	k = F + f
	goto h
i:
	l = h
	goto j
k:
	x = k
	goto l
o:
	m.StepsLeft = d - 1
	J = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if J == 0 {
		goto n
	}
	goto d
	goto d
}
func Fn8338(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, z, b, A, g, p, q, B, r, C, D, s, E, t, F, u int32
	var e, h, c, v, f, w, G, H, x, i, j, k, y, I, J, K int32
	var L, N, O, P, l, Q, R, S, T int32
	var U, V, W, X, Y, Z, n int64
	var aa float64
	o = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(A-8)))
	U = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	aa = *(*float64)(unsafe.Add(a, uint32(g+16)))
	p = 24
	V = *(*int64)(unsafe.Add(a, uint32(g+p)))
	W = *(*int64)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(W)
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	q = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U&4294967295 | -541165879296
	r = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b))) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + p | r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 0 {
		goto e
	}
	s = 8637704
f:
	m.StepsLeft = d - 1
	E = Fn7778(m, l0, s, b+16)
	a = m.M
	d = m.StepsLeft
	if E == 0 {
		l = o
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	F = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = b + 80
	m.StepsLeft = d - 1
	e = Fn6851(m, l0, 25542440, 8637760, u)
	a = m.M
	d = m.StepsLeft
	if e == t {
		l = o
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(e+16))) = base.F64_convert_i64_s(X)
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = Y | -541165879296
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z | -498216206336
	h = 2
	n = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = n
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if v != e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(h) < uint32(f) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+196))
	x = H + f
	if uint32(x) < uint32(h) {
		goto b
	}
	i = 3
	j = x
h:
	if uint32(h) < uint32(f) {
		goto i
	}
	k = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k
	if uint32(i) < uint32(j) {
		goto k
	}
	y = i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = y - k
m:
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(O) | -539018395648
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(P-16))) = base.I64_extend_i32_u(e) | -498216206336
	l = 1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	m.G0 = b + 96
	m.StepsLeft = d
	return l
e:
	s = C
	goto f
n:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto m
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if I != 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if J != 0 {
		goto a
	}
	if v != 0 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	L = *(*int32)(unsafe.Add(a, uint32(c)+172))
	N = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(L) < uint32(N) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, c, 21)
	a = m.M
	d = m.StepsLeft
	goto a
g:
	w = 3
	if uint32(w) < uint32(f) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+196))
	i = w
	j = G + f
	goto h
i:
	k = h
	goto j
k:
	y = j
	goto l
o:
	m.StepsLeft = d - 1
	K = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if K == 0 {
		goto n
	}
	goto d
	goto d
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, y, b, z, f, o, A, B, C, p, i, D, c, j, E, k int32
	var q, F, l, r, s, G, t, n, H, u, g, I, v, J, w, K int32
	var x, e int32
	_ = C
	h = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < z {
		e = h
		goto a
	}
	f = 0
	if base.B2i32(l2 == f)&base.B2i32(f < l3)|(base.B2i32(l0 == f)|base.B2i32(l1 == f)|base.B2i32(l3 < f)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if l2 != 0 {
		goto f
	}
	o = 2
g:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(o)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.StepsLeft = d - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, b+16)
	a = m.M
	d = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	i = base.I32_extend16_s(p)
	if p&1 != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i < 0 {
		goto i
	}
	c = i >> 5
j:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	if l2 == 0 {
		goto k
	}
l:
	if base.B2i32(l3 < c)|base.B2i32(c <= 0) != 0 {
		l = j
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i&2 != 0 {
		goto m
	}
	k = E
n:
	if k == l2 {
		l = j
		goto c
	}
	q = c << 1
	if q != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = F
c:
	r = 0
	if base.B2i32(c < r)|base.B2i32(r < l) != 0 {
		goto b
	}
	if uint32(c) < uint32(l3) {
		goto q
	}
	if l3 == c {
		goto r
	}
	t = 15
s:
	n = t
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	u = H
	g = c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if u&4 == 0 {
		e = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		e = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = K - 4
	if x == 25542640 {
		e = g
		goto a
	}
	m.StepsLeft = d - 1
	Fn1062(m, x)
	a = m.M
	d = m.StepsLeft
	e = g
a:
	m.G0 = b + 80
	m.StepsLeft = d
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = h
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	o = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	u = i
	g = h
	goto t
i:
	c = D
	goto j
k:
	if l3 != 0 {
		n = 1
		goto d
	}
	goto l
m:
	k = b + 22
	goto n
o:
	base.MemoryCopy(m, l2, k, q)
	goto p
q:
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))) = uint16(s)
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G == -124 {
		n = s
		goto d
	}
	goto b
r:
	t = -124
	goto s
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, a, p, q, i, r, s, e, t, j, k, b, u, l, v, w int32
	var x, f, y, n, o, h int32
	g = 0
	if l0 == g {
		goto e
	}
	m.StepsLeft = c - 1
	a = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	d = m.M
	c = m.StepsLeft
	if a < 0 {
		h = g
		goto c
	}
	if 55296 <= uint32(a) {
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[60]))))
	e = a&31 + s<<2
a:
	t = int32(*(*uint16)(unsafe.Add(d, uint32(e<<1)+uint32(_consts[60]))))
	j = t & 7
	if 4 <= uint32(j) {
		goto d
	}
	o = j
g:
	h = base.B2i32(o != 0)
c:
	m.StepsLeft = c
	return h
e:
	m.StepsLeft = c
	return 0
f:
	if 65536 <= uint32(a) {
		goto h
	}
	if uint32(a) < 56320 {
		goto i
	}
	i = 0
j:
	r = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(a)>>4)&268435454+i)+uint32(_consts[60]))))
	e = a&31 + r<<2
	goto a
h:
	if 1114111 < uint32(a) {
		e = 3596
		goto a
	}
	if 919551 < uint32(a) {
		e = 13540
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[61]))))
	q = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[60]))))
	e = a&31 + q<<2
	goto a
i:
	i = 640
	goto j
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 0
	m.StepsLeft = c - 1
	b = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, k)
	d = m.M
	c = m.StepsLeft
	if b < k {
		h = g
		goto c
	}
	if uint32(b) <= 55295 {
		goto k
	}
	if uint32(b) <= 65535 {
		goto l
	}
	if 1114111 < uint32(b) {
		f = 3596
		goto b
	}
	if 919551 < uint32(b) {
		f = 13540
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[61]))))
	x = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(b)>>4)&126+w<<1)+uint32(_consts[60]))))
	f = b&31 + x<<2
b:
	y = int32(*(*uint16)(unsafe.Add(d, uint32(f<<1)+uint32(_consts[60]))))
	n = y & 7
	if 3 < uint32(n) {
		goto d
	}
	o = n
	goto g
k:
	u = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[60]))))
	f = b&31 + u<<2
	goto b
l:
	if uint32(b) < 56320 {
		goto m
	}
	l = 0
n:
	v = int32(*(*uint16)(unsafe.Add(d, uint32(int32(uint32(b)>>4)&268435454+l)+uint32(_consts[60]))))
	f = b&31 + v<<2
	goto b
m:
	l = 640
	goto n
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, c, d, n, L, e, z, A, o, B, p, N, f, C, D, q int32
	var E, r, g, h, s, F, i, O, j, G, t, k, H, u, I, J int32
	var v, P, w, l, x, Q, R, K, S int32
	y = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	w = P
b:
	m.StepsLeft = a
	return w
a:
	x = n + l<<3
	if l+1 < d {
		goto d
	}
	K = -1
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = K
	S = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a
	return c + S
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto f
	}
	n = c + 4
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = e + 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e+(c+L)))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e+l1))))
	if o == 0 {
		goto h
	}
	if o == A {
		e = z
		goto g
	}
h:
	if o == A {
		l = 0
		goto a
	}
	B = 1
	p = d - B
	N = *(*int32)(unsafe.Add(b, uint32(n+p<<3)))
	f = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = f + 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f+(c+N)))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f+l1))))
	if q == 0 {
		goto j
	}
	if D == q {
		f = C
		goto i
	}
j:
	if D != q {
		goto k
	}
	if 0 < d {
		l = p
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
k:
	if d < 3 {
		w = y
		goto b
	}
	E = 1
	r = p
	g = C - E
	h = z - B
	s = E
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < g {
		goto m
	}
	F = g
n:
	i = int32(uint32(r+s) >> 1)
	O = *(*int32)(unsafe.Add(b, uint32(n+i<<3)))
	j = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = j + 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j+(c+O)))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j+l1))))
	if k == 0 {
		goto p
	}
	if t == k {
		j = G
		goto o
	}
p:
	H = G - 1
	if uint32(k) < uint32(t) {
		goto q
	}
	if t == k {
		goto r
	}
	u = r
	I = g
	J = H
	v = i + 1
s:
	if v < u {
		r = u
		g = I
		h = J
		s = v
		goto l
	}
	w = y
	goto b
m:
	F = h
	goto n
q:
	u = i
	I = H
	J = h
	v = s
	goto s
r:
	l = i
	goto a
d:
	Q = *(*int32)(unsafe.Add(b, uint32(x)+12))
	R = *(*int32)(unsafe.Add(b, uint32(x)+4))
	K = Q - R
	goto e
}
func Fn8710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var G, H, I, u, v, p, w, x, e, J, c, K, y, z, A, i int32
	var q, L, j, k, B, g, r, f, N, d, O, C, l, D, E, s int32
	var P, n, o, F, h, t int32
	_, _ = L, P
	if uint32(l1) <= 255 {
		goto d
	}
	if uint32(l1) <= 2047 {
		goto e
	}
	if base.B2i32(l1&-8192 != 57344)&base.B2i32(55296 <= uint32(l1)) == 0 {
		goto f
	}
	if 1114111 < uint32(l1) {
		t = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	N = *(*int32)(unsafe.Add(a, uint32(r+f<<2)))
	if l1 < N {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if d <= f {
		h = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+d<<2-4)))
	if O <= l1 {
		h = d
		goto a
	}
	C = (d + f) >> 1
	if C == f {
		h = d
		goto a
	}
	l = C
	D = d
	E = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+l<<2)))
	P = base.B2i32(l1 < s)
	if l1 < s {
		goto i
	}
	n = l
j:
	if l1 < s {
		goto k
	}
	o = D
l:
	F = (n + o) >> 1
	if n != F {
		l = F
		D = o
		E = n
		goto h
	}
	h = o
a:
	t = h & 1
c:
	m.StepsLeft = b
	return base.I32_extend8_s(t)
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+4)))
	m.StepsLeft = b
	return base.I32_extend8_s(G)
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0+l1&63<<2)+264))
	m.StepsLeft = b
	return base.I32_extend8_s(int32(uint32(H)>>(uint(int32(uint32(l1)>>6))%32)) & 1)
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>4)&252)+520))
	u = int32(uint32(l1) >> 12)
	v = int32(uint32(I)>>(uint(u)%32)) & 65537
	if uint32(v) <= 1 {
		t = v
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	w = 2
	x = l0 + u<<(uint(w)%32)
	e = *(*int32)(unsafe.Add(a, uint32(x)+776))
	J = *(*int32)(unsafe.Add(a, uint32(p+e<<(uint(w)%32))))
	if l1 < J {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)+780))
	if c <= e {
		g = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+c<<2-4)))
	if K <= l1 {
		g = c
		goto b
	}
	y = (e + c) >> 1
	if y == e {
		g = c
		goto b
	}
	z = e
	A = c
	i = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	L = base.B2i32(l1 < q)
	if l1 < q {
		goto o
	}
	j = i
p:
	if l1 < q {
		goto q
	}
	k = A
r:
	B = (j + k) >> 1
	if j != B {
		z = j
		A = k
		i = B
		goto n
	}
	g = k
b:
	m.StepsLeft = b
	return base.I32_extend8_s(g & 1)
m:
	g = e
	goto b
o:
	j = z
	goto p
q:
	k = i
	goto r
g:
	h = f
	goto a
i:
	n = E
	goto j
k:
	o = l
	goto l
}
func Fn8798(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ae, aQ, aR, af, J, ag, ah, K, L, ai, aS, aj, i, ak, al, N int32
	var am, t, an, f, ao, aT, ap, aU, n, O, o, aq, u, ar, aV, j int32
	var P, aW, aX, aY, b, as, at, aZ, Q, au, v, w, a0, a1, a2, R int32
	var av, x, S, y, aw, g, ax, a3, ay, a4, p, T, q, az, z, aA int32
	var a5, k, U, a6, a7, a8, c, aB, aC, a9, V, aD, A, B, ba, bb int32
	var bc, W, aE, C, bd, D, aF, h, aG, be, aH, bf, r, X, s, aI int32
	var E, aJ, bg, l, Y, bh, bi, bj, d, aK, aL, bk, Z, aM, F, G int32
	var bl, bm, bn, aa, aN, H, ab, aO, bo, I, bp, ac, ad, aP int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae <= 0 {
		goto o
	}
	aP = 0
p:
	m.StepsLeft = e
	return aP
o:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aQ == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	if ac <= 0 {
		ad = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ad = ac
h:
	aP = base.B2i32(ad <= 0)
	goto p
q:
	aR = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(aR)
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < af {
		goto r
	}
	J = 0
	m.StepsLeft = e - 1
	ag = Fn8614(m, J, 8403854, 8407461, 4863, J, l0)
	a = m.M
	e = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[63])) = ag
	if J < ah {
		I = ah
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ai = 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aS != 0 {
		goto s
	}
	aj = L
t:
	i = K + aj&65535
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak <= 11 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = ak << 2
	t = N - am
	if 16 <= t {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = S - N
	if 16 <= y {
		goto x
	}
y:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = bd - S
	if 16 <= D {
		goto z
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, _consts[65])) = 4864
	*(*int32)(unsafe.Add(a, _consts[66])) = int32(uint32(ab) >> 24)
	aO = 255
	*(*int32)(unsafe.Add(a, _consts[67])) = int32(uint32(ab)>>16) & aO
	*(*int32)(unsafe.Add(a, _consts[68])) = int32(uint32(ab)>>8) & aO
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = bo
d:
	*(*int32)(unsafe.Add(a, _consts[64])) = I
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = bp
	goto h
r:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	I = af
	goto d
s:
	aj = L<<(uint(ai)%32) | int32(uint32(L)>>(uint(ai)%32))
	goto t
u:
	al = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	I = al
	goto d
v:
	an = -1
	f = am + i
	ao = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT <= ao {
		goto B
	}
	av = ao
C:
	x = av
e:
	*(*int32)(unsafe.Add(a, _consts[69])) = x
	goto w
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	x = 0
	goto e
B:
	ap = 0
	if f&3|(ap|base.B2i32(t <= 0)|ap) != 0 {
		goto D
	}
	if uint32(t) <= 15 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU != 1416784179 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if n&56 != 0 {
		goto a
	}
	O = int32(uint32(n)>>6) & 3
	if 1 < uint32(O) {
		goto a
	}
	o = n & 7
	aq = 0
	if base.B2i32(3 <= uint32(o))|base.B2i32(base.B2i32(base.B2i32(an != o)&0 == aq)&(base.B2i32(an == O)|1) == aq) != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	ar = u<<1 + 16
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	j = aV | n<<4&983040
	switch o {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	P = j + ar
i:
	if uint32(t) < uint32(P) {
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	m.StepsLeft = e - 1
	b = Fn1061(m, 40)
	a = m.M
	e = m.StepsLeft
	if b == 0 {
		goto G
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(O)
	at = aW << 9
	aZ = int32(uint32(at+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(as)
	Q = n<<8&983040 | aX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(aY)
	au = f + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	v = au + u<<1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if uint32(Q) < uint32(j) {
		goto H
	}
	w = j - 2
I:
	switch o - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<1))))
	R = a0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	av = b
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = 0
	goto e
F:
	P = j<<2 + ar
	goto i
E:
	P = (j+u)<<1 + 16
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	x = 0
	goto e
H:
	w = Q
	goto I
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	R = a2
	goto j
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(v+w<<2)))
	R = a1
	goto j
x:
	aw = -1
	g = i + N
	ax = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 <= ax {
		goto L
	}
	aE = ax
M:
	C = aE
f:
	*(*int32)(unsafe.Add(a, _consts[70])) = C
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	C = 0
	goto f
L:
	ay = 0
	if g&3|(ay|base.B2i32(y <= 0)|ay) != 0 {
		goto N
	}
	if uint32(y) <= 15 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 != 1416784179 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if p&56 != 0 {
		goto b
	}
	T = int32(uint32(p)>>6) & 3
	if 1 < uint32(T) {
		goto b
	}
	q = p & 7
	az = 0
	if base.B2i32(3 <= uint32(q))|base.B2i32(base.B2i32(base.B2i32(aw != q)&0 == az)&(base.B2i32(aw == T)|1) == az) != 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	aA = z<<1 + 16
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	k = a5 | p<<4&983040
	switch q {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	U = k + aA
k:
	if uint32(y) < uint32(U) {
		goto b
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	m.StepsLeft = e - 1
	c = Fn1061(m, 40)
	a = m.M
	e = m.StepsLeft
	if c == 0 {
		goto Q
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(T)
	aC = a6 << 9
	a9 = int32(uint32(aC+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aB)
	V = p<<8&983040 | a7
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(a8)
	aD = g + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	A = aD + z<<1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	if uint32(V) < uint32(k) {
		goto R
	}
	B = k - 2
S:
	switch q - 1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(A+B<<1))))
	W = ba
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	aE = c
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	C = 0
	goto f
P:
	U = k<<2 + aA
	goto k
O:
	U = (k+z)<<1 + 16
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	C = 0
	goto f
R:
	B = V
	goto S
U:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B+A))))
	W = bc
	goto l
T:
	bb = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	W = bb
	goto l
z:
	aF = -1
	h = S + i
	aG = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be <= aG {
		goto V
	}
	aN = aG
W:
	H = aN
g:
	*(*int32)(unsafe.Add(a, _consts[71])) = H
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	H = 0
	goto g
V:
	aH = 0
	if h&3|(aH|base.B2i32(D <= 0)|aH) != 0 {
		goto X
	}
	if uint32(D) <= 15 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf != 1416784179 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if r&56 != 0 {
		goto c
	}
	X = int32(uint32(r)>>6) & 3
	if 1 < uint32(X) {
		goto c
	}
	s = r & 7
	aI = 0
	if base.B2i32(3 <= uint32(s))|base.B2i32(base.B2i32(base.B2i32(aF != s)&0 == aI)&(base.B2i32(aF == X)|1) == aI) != 0 {
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	aJ = E<<1 + 16
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	l = bg | r<<4&983040
	switch s {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	Y = l + aJ
m:
	if uint32(D) < uint32(Y) {
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	m.StepsLeft = e - 1
	d = Fn1061(m, 40)
	a = m.M
	e = m.StepsLeft
	if d == 0 {
		goto aa
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(X)
	aL = bh << 9
	bk = int32(uint32(aL+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aK)
	Z = r<<8&983040 | bi
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(bj)
	aM = h + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	F = aM + E<<1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if uint32(Z) < uint32(l) {
		goto ab
	}
	G = l - 2
ac:
	switch s - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(F+G<<1))))
	aa = bl
n:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	aN = d
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H = 0
	goto g
Z:
	Y = l<<2 + aJ
	goto m
Y:
	Y = (l+E)<<1 + 16
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	H = 0
	goto g
ab:
	G = Z
	goto ac
ae:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(G+F))))
	aa = bn
	goto n
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	aa = bm
	goto n
}
func Fn8892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, k, l, e, n, f, o, g, E, p, F, G, q, r, s int32
	var t, h, H, I, u, v, i, w, J, x, y, z, A, B, j, K int32
	var C, D, L, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
c:
	if d == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y + d<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A <= l2 {
		b = c
		goto a
	}
	B = z + 4
	if l3 != 0 {
		goto e
	}
f:
	D = 2
	L = *(*int32)(unsafe.Add(a, uint32(B+A<<(uint(D)%32)+l2<<(uint(D)%32))))
	b = L
	goto a
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = G + d<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(r) <= uint32(l2) {
		b = c
		goto a
	}
	s = q + 2
	if l3 != 0 {
		goto g
	}
h:
	v = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<(uint(v)%32)+r<<(uint(v)%32)))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= i {
		goto i
	}
	x = i
j:
	return x | 1610612736
b:
	if d == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k + d<<2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(e) <= uint32(l2) {
		b = c
		goto a
	}
	n = l + 2
	f = 1
	if l3 != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(n+e<<(uint(f)%32)+(e^-1)&f<<(uint(f)%32)+l2<<2)))
	return F
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(n+l2<<1))))
	if g < o {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = E + g - o
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto l
m:
	p = g + k
	goto n
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<1))))
	if h < t {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = I + h - t
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	goto h
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = H + h
	goto p
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J + (i - w)
	goto j
e:
	j = *(*int32)(unsafe.Add(a, uint32(B+l2<<2)))
	if 0 <= j {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = K + j&2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto f
q:
	C = j + y
	goto r
}
func Fn9002(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, q, d, r, s, t, g, u, v, h, w, i, x, y int32
	var j, k, z, A, B, C, D, l, E, F, G, H, I, J, n, K int32
	var L, N, O, P, Q, R, S, T, o int32
	var e float64
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= f {
		goto e
	}
	o = f
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
e:
	e = base.F64_add(l1, l2)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn899(m, d, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn899(m, d, 25906504, 25903152, 0)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn899(m, d, 25906504, 25894152, 0)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	u = Fn899(m, d, 25906504, 25910016, g)
	a = m.M
	b = m.StepsLeft
	if u == g {
		goto c
	}
a:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if v&7 == 1 {
		goto g
	}
	h = 4
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if w&224 == 32 {
		goto i
	}
	i = 12
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, d, e, h, i, c+12, c+8, l3)
	a = m.M
	b = m.StepsLeft
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = S + T
	goto f
c:
	j = c + 12
	k = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, e, 1, j, k, l3)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if B&224 != 32 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(C+D)), float64(-2.16e+07)), l, c+4, c, l3)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = G + H - (I + J)
	if l <= n {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(e, base.F64_convert_i32_s(n)), 1, j, k, l3)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	h = 12
	goto h
i:
	i = 4
	goto j
d:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if N&7 != 1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_sub(e, base.F64_convert_i32_s(O+P)), 0, c+12, c+8, l3)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, E, d, c, g, l, n, o, e, p, F, q, r, f, h int32
	var G, s, t, u, v, i, H, I, w, J, K, L, x, N, y, O int32
	var z, A, P, B, Q, C, R, D, S, T int32
	_, _ = H, J
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	if j&1 == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
d:
	T = d & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(T)
	m.StepsLeft = b
	return 1
e:
	k = l0 + 200
	E = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	d = base.I32_extend16_s(j)
	if d < 0 {
		goto g
	}
	c = d >> 5
h:
	g = c & (c >> 31)
	l = c - g
	if c < l {
		goto i
	}
	n = l
j:
	o = 0
	if o <= c {
		goto k
	}
	e = o
l:
	if e <= 0 {
		goto a
	}
	p = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if d&2 != 0 {
		goto m
	}
	q = F
n:
	r = 2
	f = r - (g+e)<<1
	h = e << (uint(p) % 32)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+(g<<(uint(p)%32)+q-r)))))
	if G != 95 {
		goto p
	}
	if f == 2 {
		goto a
	}
	u = 0
	v = (u - f) >> 1
	if v <= u {
		goto d
	}
	i = 0
	m.StepsLeft = b - 1
	H = Fn8759(m, k, v, 2147483647, i, i, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if I&1 == 0 {
		goto q
	}
	if 0 < c {
		goto d
	}
	if d&4 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	B = P - 4
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Q - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	D = R - 4
	if D == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
b:
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = 0
	goto f
g:
	c = E
	goto h
i:
	n = c
	goto j
k:
	e = n
	goto l
m:
	q = l0 + 206
	goto n
p:
	s = 2
	t = h - s
	if t != 0 {
		f = f + s
		h = t
		goto o
	}
	goto a
q:
	w = 0
	m.StepsLeft = b - 1
	J = Fn8750(m, k, l0+136, w)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if K&4 == w {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	x = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	y = N - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	z = O - 4
	if z == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
c:
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	m.StepsLeft = b
	return A
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, aa, k, ab, H, ac, ad, ae, af, ag, ah, n, z, ai, aj, o int32
	var A, ak, al, p, B, am, h, q, I, J, C, K, D int32
	var E, L, N, r, O, P, c, an, s, t, ao, ap, aq, ar, i, as float64
	var u, v, at, au, av, aw, j, Q, R, S, l, ax, ay, az, aA, w float64
	var f, g, d, F, e, T, U, aB, aC, V, W, G, x, X, Y float64
	var Z int64
	y = 0
	aa = m.G0
	k = aa - 16
	m.G0 = k
	ab = *(*int32)(unsafe.Add(b, uint32(l2)))
	if y < ab {
		D = y
		goto e
	}
	E = base.F64_mul(base.F64_convert_i32_s(l1), float64(8.64e+07))
	if l0 != 0 {
		goto h
	}
	L = base.F64_add(E, float64(-2.88e+07))
i:
	N = base.F64_mul(base.F64_add(base.F64_div(base.F64_add(L, float64(2.1086676e+14)), float64(8.64e+07)), float64(-2.4478915e+06)), float64(0.017202791632524146))
	r = float64(6.283185307179586)
	O = base.F64_add(base.F64_add(base.F64_sub(N, base.F64_mul(base.F64_floor(base.F64_div(N, r)), r)), float64(4.87650757829735)), float64(-4.935239984568769))
	P = base.F64_sub(O, base.F64_mul(base.F64_floor(base.F64_div(O, r)), r))
	c = P
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = m.G0
	n = ah - 16
	m.G0 = n
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto k
	}
	if 2146435072 <= uint32(z) {
		i = base.F64_sub(c, c)
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn1572(m, c, n)
	b = m.M
	a = m.StepsLeft
	s = *(*float64)(unsafe.Add(b, uint32(n)+8))
	t = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ai&3 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	ao = Fn1571(m, t, s)
	b = m.M
	a = m.StepsLeft
	i = ao
a:
	m.G0 = n + 16
	aj = m.G0
	o = aj - 16
	m.G0 = o
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto o
	}
	if 2146435072 <= uint32(A) {
		goto p
	}
	m.StepsLeft = a - 1
	ak = Fn1572(m, c, o)
	b = m.M
	a = m.StepsLeft
	u = *(*float64)(unsafe.Add(b, uint32(o)+8))
	v = *(*float64)(unsafe.Add(b, uint32(o)))
	switch ak&3 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = a - 1
	at = Fn1573(m, v, u, 1)
	b = m.M
	a = m.StepsLeft
	j = at
b:
	m.G0 = o + 16
	Q = float64(0.016713)
	R = base.F64_sub(base.F64_sub(c, base.F64_mul(j, Q)), P)
	S = base.F64_sub(c, base.F64_div(R, base.F64_sub(float64(1), base.F64_mul(i, Q))))
	if base.F64_gt(base.F64_abs(R), float64(1e-05)) != 0 {
		c = S
		goto j
	}
	l = base.F64_mul(S, float64(0.5))
	al = m.G0
	p = al - 16
	m.G0 = p
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto t
	}
	if 2146435072 <= uint32(B) {
		goto u
	}
	m.StepsLeft = a - 1
	am = Fn1572(m, l, p)
	b = m.M
	a = m.StepsLeft
	ay = *(*float64)(unsafe.Add(b, uint32(p)))
	az = *(*float64)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	aA = Fn1582(m, ay, az, am&1)
	b = m.M
	a = m.StepsLeft
	w = aA
d:
	m.G0 = p + 16
	f = base.F64_mul(w, float64(1.016855026112798))
	Z = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto v
	}
	if uint32(h) <= 1071382527 {
		goto w
	}
	g = base.F64_abs(f)
	if uint32(h) <= 1072889855 {
		goto x
	}
	if uint32(h) <= 1073971199 {
		goto y
	}
	d = base.F64_div(float64(-1), g)
	q = 3
c:
	F = base.F64_mul(d, d)
	e = base.F64_mul(F, F)
	T = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	U = base.F64_mul(F, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto z
	}
	I = q << 3
	aB = *(*float64)(unsafe.Add(b, uint32(I)+uint32(_consts[72])))
	aC = *(*float64)(unsafe.Add(b, uint32(I)+uint32(_consts[73])))
	V = base.F64_sub(aB, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(T, U)), aC), d))
	if Z < 0 {
		goto A
	}
	W = V
B:
	G = W
f:
	x = G
g:
	X = base.F64_add(base.F64_add(x, x), float64(4.935239984568769))
	Y = float64(6.283185307179586)
	J = 12
	C = base.I32_rem_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_sub(X, base.F64_mul(base.F64_floor(base.F64_div(X, Y)), Y)), float64(6)), float64(3.141592653589793)))+2, J)
	if C <= 0 {
		goto C
	}
	K = C
D:
	D = K
e:
	m.G0 = k + 16
	m.StepsLeft = a
	return D
h:
	H = 0
	ac = *(*int32)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+24))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, E, H, k+12, k+8, l2)
	b = m.M
	a = m.StepsLeft
	ae = *(*int32)(unsafe.Add(b, uint32(l2)))
	if H < ae {
		D = y
		goto e
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(k)+12))
	L = base.F64_sub(E, base.F64_convert_i32_s(af+ag))
	goto i
k:
	if uint32(z) < 1044816030 {
		i = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn1571(m, c, float64(0))
	b = m.M
	a = m.StepsLeft
	i = an
	goto a
n:
	m.StepsLeft = a - 1
	ar = Fn1573(m, t, s, 1)
	b = m.M
	a = m.StepsLeft
	i = ar
	goto a
m:
	m.StepsLeft = a - 1
	aq = Fn1571(m, t, s)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(aq)
	goto a
l:
	m.StepsLeft = a - 1
	ap = Fn1573(m, t, s, 1)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(ap)
	goto a
o:
	if uint32(A) < 1045430272 {
		j = c
		goto b
	}
	m.StepsLeft = a - 1
	as = Fn1573(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	j = as
	goto b
p:
	j = base.F64_sub(c, c)
	goto b
s:
	m.StepsLeft = a - 1
	aw = Fn1571(m, v, u)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(aw)
	goto b
r:
	m.StepsLeft = a - 1
	av = Fn1573(m, v, u, 1)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(av)
	goto b
q:
	m.StepsLeft = a - 1
	au = Fn1571(m, v, u)
	b = m.M
	a = m.StepsLeft
	j = au
	goto b
t:
	if uint32(B) < 1044381696 {
		w = l
		goto d
	}
	m.StepsLeft = a - 1
	ax = Fn1582(m, l, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	w = ax
	goto d
u:
	w = base.F64_sub(l, l)
	goto d
v:
	if base.F64_ne(f, f) != 0 {
		G = f
		goto f
	}
	x = base.F64_copysign(float64(1.5707963267948966), f)
	goto g
w:
	if 1044381696 <= uint32(h) {
		d = f
		q = -1
		goto c
	}
	G = f
	goto f
x:
	if !(uint32(h) <= 1072037887) {
		d = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		q = 1
		goto c
	}
	d = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	q = 0
	goto c
y:
	d = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	q = 2
	goto c
z:
	x = base.F64_sub(d, base.F64_mul(d, base.F64_add(T, U)))
	goto g
A:
	W = base.F64_neg(V)
	goto B
C:
	K = C + J
	goto D
}
func Fn9261(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, J, f, l, K, h, e, z, n, g, A, b, o, B, L, C int32
	var N, O, P, p, Q, t, D, u, R, S, T, i, E, j, k, F int32
	var c, v, G, U, H, V, W, X, q, Y, w, I, r, x, s, Z int32
	_ = Z
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if y&1 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_extend16_s(y)
	if f < 0 {
		goto i
	}
	l = f >> 5
j:
	if l <= 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f&2 != 0 {
		goto k
	}
	h = K
l:
	e = l
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = 1
	n = e - z
	g = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<(uint(z)%32)))))
	if g&64512 == 56320 {
		goto n
	}
	if g == 32 {
		u = n
		goto o
	}
	b = g
	o = n
b:
	B = 1
	if uint32(b) <= 55295 {
		goto p
	}
	if uint32(b) <= 65535 {
		goto q
	}
	if 1114111 < uint32(b) {
		p = 4756
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[74]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+O<<1)+uint32(_consts[75]))))
	p = b&31 + P<<2
c:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[75]))))
	if B<<(uint(Q)%32)&28672 != 0 {
		goto r
	}
	if 22 < uint32(b-9) {
		t = 0
		goto e
	}
	t = base.B2i32(uint32(b-28) < 4294967282)
e:
	D = t
s:
	if D == 0 {
		goto t
	}
	u = o
o:
	if 0 < u {
		e = u
		goto m
	}
	R = f & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(R)
	m.StepsLeft = d
	return
a:
	m.StepsLeft = d
	return
i:
	l = J
	goto j
k:
	h = l0 + 6
	goto l
t:
	if l <= e {
		goto f
	}
	if uint32(e) <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	T = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
f:
	i = 0
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	E = 1
	j = i + E
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<(uint(E)%32)))))
	if base.B2i32(j == e)|base.B2i32(k&64512 != 55296) == 0 {
		goto w
	}
	if k == 32 {
		r = j
		goto x
	}
	c = k
	v = j
g:
	G = 1
	if uint32(c) <= 55295 {
		goto y
	}
	if uint32(c) <= 65535 {
		goto z
	}
	if 1114111 < uint32(c) {
		q = 4756
		goto d
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[74]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+W<<1)+uint32(_consts[75]))))
	q = c&31 + X<<2
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[75]))))
	if G<<(uint(Y)%32)&28672 != 0 {
		goto A
	}
	if 22 < uint32(c-9) {
		w = 0
		goto h
	}
	w = base.B2i32(uint32(c-28) < 4294967282)
h:
	I = w
B:
	if I == 0 {
		x = i
		goto C
	}
	r = v
x:
	if r < e {
		i = r
		goto v
	}
	x = r
C:
	if x <= 0 {
		goto a
	}
	s = 0
	m.StepsLeft = d - 1
	Z = Fn8759(m, l0, s, x, s, s, s)
	a = m.M
	d = m.StepsLeft
	goto a
n:
	if e == 1 {
		goto D
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h-4+e<<1))))
	if A&64512 != 55296 {
		b = g
		o = n
		goto b
	}
	b = g + A<<10 - 56613888
	o = e - 2
	goto b
D:
	b = g
	o = 0
	goto b
p:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[75]))))
	p = b&31 + L<<2
	goto c
q:
	if uint32(b) < 56320 {
		goto E
	}
	C = 0
F:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+C)+uint32(_consts[75]))))
	p = b&31 + N<<2
	goto c
E:
	C = 640
	goto F
r:
	if base.B2i32(base.B2i32(b == 160)|base.B2i32(b == 8239) == 0)&base.B2i32(b != 8199) != 0 {
		t = B
		goto e
	}
	D = 0
	goto s
u:
	S = f&30 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	goto f
w:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(h+j<<1))))
	if F&64512 != 56320 {
		c = k
		v = j
		goto g
	}
	c = k<<10 + F - 56613888
	v = i + 2
	goto g
y:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[75]))))
	q = c&31 + U<<2
	goto d
z:
	if uint32(c) < 56320 {
		goto G
	}
	H = 0
H:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+H)+uint32(_consts[75]))))
	q = c&31 + V<<2
	goto d
G:
	H = 640
	goto H
A:
	if base.B2i32(base.B2i32(c == 160)|base.B2i32(c == 8239) == 0)&base.B2i32(c != 8199) != 0 {
		w = G
		goto h
	}
	I = 0
	goto B
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var di, e, dj, dk, u, bk, v, w, x, f, bl, y, z, A, bm, B int32
	var C, D, g, bn, E, F, G, bo, H, I, J, h, bp, K, L, N int32
	var bq, O, P, Q, i, br, R, S, T, bs, U, V, W, j, bt, X int32
	var Y, Z, bu, aa, ab, ac, k, bv, ad, ae, af, bw, ag, ah, ai, l int32
	var bx, aj, ak, al, by, am, an, ao, n, bz, ap, aq, ar, bA, as, at int32
	var au, o, bB, av, aw, ax, bC, ay, az, aA, p, bD, aB, aC, aD, bE int32
	var aE, aF, aG, q, bF, aH, aI, aJ, bG, aK, aL, aM, r, bH, aN, aO int32
	var aP, bI, aQ, aR, aS, s, bJ, aT, aU, d, dl, dm, dn, bK, do, bL int32
	var dp, c, t, dq, bM, bN, bO, aV, bP, bQ, bR, bS, aW, bT, bU, bV int32
	var bW, aX, bX, bY, bZ, b0, aY, b1, b2, b3, b4, aZ, b5, b6, b7, b8 int32
	var a0, b9, ca, cb, cc, a1, cd, ce, cf, cg, a2, ch, ci, cj, ck, a3 int32
	var cl, cm, cn, co, a4, cp, cq, cr, cs, a5, ct, cu, cv, cw, a6, cx int32
	var cy, cz, cA, a7, cB, cC, cD, cE, a8, cF, cG, cH, cI, a9, cJ, cK int32
	var cL, cM, ba, cN, cO, cP, cQ, bb, cR, cS, cT, cU, bc, cV, cW, cX int32
	var cY, bd, cZ, c0, c1, c2, be, c3, c4, c5, c6, bf, c7, c8, c9, da int32
	var bg, db, bh, dr, dc, dd, de, bi, df, dg, dh, ds, dt, du, bj, dv int32
	var dw, dx int32
	di = m.G0
	e = di - 16
	m.G0 = e
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dj {
		goto b
	}
	m.StepsLeft = b - 1
	dk = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(dk-3) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(u == 0)|base.B2i32(u != bk) != 0 {
		y = u
		z = bk
		goto d
	}
	v = l1 + 1
	w = 8578497
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if f == 0 {
		y = f
		z = x
		goto d
	}
	bl = 1
	if f == x {
		v = v + bl
		w = w + bl
		goto r
	}
	y = f
	z = x
d:
	if y-z == 0 {
		goto s
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if base.B2i32(A == 0)|base.B2i32(A != bm) != 0 {
		E = A
		F = bm
		goto e
	}
	B = l1 + 1
	C = 8578220
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if g == 0 {
		E = g
		F = D
		goto e
	}
	bn = 1
	if g == D {
		B = B + bn
		C = C + bn
		goto t
	}
	E = g
	F = D
e:
	if E-F == 0 {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if base.B2i32(G == 0)|base.B2i32(G != bo) != 0 {
		K = G
		L = bo
		goto f
	}
	H = l1 + 1
	I = 8576872
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if h == 0 {
		K = h
		L = J
		goto f
	}
	bp = 1
	if h == J {
		H = H + bp
		I = I + bp
		goto v
	}
	K = h
	L = J
f:
	if K-L == 0 {
		goto w
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if base.B2i32(N == 0)|base.B2i32(N != bq) != 0 {
		R = N
		S = bq
		goto g
	}
	O = l1 + 1
	P = 8576568
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if i == 0 {
		R = i
		S = Q
		goto g
	}
	br = 1
	if i == Q {
		O = O + br
		P = P + br
		goto x
	}
	R = i
	S = Q
g:
	if R-S == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if base.B2i32(T == 0)|base.B2i32(T != bs) != 0 {
		X = T
		Y = bs
		goto h
	}
	U = l1 + 1
	V = 8574978
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if j == 0 {
		X = j
		Y = W
		goto h
	}
	bt = 1
	if j == W {
		U = U + bt
		V = V + bt
		goto z
	}
	X = j
	Y = W
h:
	if X-Y == 0 {
		goto A
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(Z == 0)|base.B2i32(Z != bu) != 0 {
		ad = Z
		ae = bu
		goto i
	}
	aa = l1 + 1
	ab = 8557754
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if k == 0 {
		ad = k
		ae = ac
		goto i
	}
	bv = 1
	if k == ac {
		aa = aa + bv
		ab = ab + bv
		goto B
	}
	ad = k
	ae = ac
i:
	if ad-ae == 0 {
		goto C
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if base.B2i32(af == 0)|base.B2i32(af != bw) != 0 {
		aj = af
		ak = bw
		goto j
	}
	ag = l1 + 1
	ah = 8574910
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if l == 0 {
		aj = l
		ak = ai
		goto j
	}
	bx = 1
	if l == ai {
		ag = ag + bx
		ah = ah + bx
		goto D
	}
	aj = l
	ak = ai
j:
	if aj-ak == 0 {
		goto E
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if base.B2i32(al == 0)|base.B2i32(al != by) != 0 {
		ap = al
		aq = by
		goto k
	}
	am = l1 + 1
	an = 8574504
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if n == 0 {
		ap = n
		aq = ao
		goto k
	}
	bz = 1
	if n == ao {
		am = am + bz
		an = an + bz
		goto F
	}
	ap = n
	aq = ao
k:
	if ap-aq == 0 {
		goto G
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if base.B2i32(ar == 0)|base.B2i32(ar != bA) != 0 {
		av = ar
		aw = bA
		goto l
	}
	as = l1 + 1
	at = 8574361
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if o == 0 {
		av = o
		aw = au
		goto l
	}
	bB = 1
	if o == au {
		as = as + bB
		at = at + bB
		goto H
	}
	av = o
	aw = au
l:
	if av-aw == 0 {
		goto I
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if base.B2i32(ax == 0)|base.B2i32(ax != bC) != 0 {
		aB = ax
		aC = bC
		goto m
	}
	ay = l1 + 1
	az = 8573672
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if p == 0 {
		aB = p
		aC = aA
		goto m
	}
	bD = 1
	if p == aA {
		ay = ay + bD
		az = az + bD
		goto J
	}
	aB = p
	aC = aA
m:
	if aB-aC == 0 {
		goto K
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(aD == 0)|base.B2i32(aD != bE) != 0 {
		aH = aD
		aI = bE
		goto n
	}
	aE = l1 + 1
	aF = 8578923
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if q == 0 {
		aH = q
		aI = aG
		goto n
	}
	bF = 1
	if q == aG {
		aE = aE + bF
		aF = aF + bF
		goto L
	}
	aH = q
	aI = aG
n:
	if aH-aI == 0 {
		goto M
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(aJ == 0)|base.B2i32(aJ != bG) != 0 {
		aN = aJ
		aO = bG
		goto o
	}
	aK = l1 + 1
	aL = 8578476
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if r == 0 {
		aN = r
		aO = aM
		goto o
	}
	bH = 1
	if r == aM {
		aK = aK + bH
		aL = aL + bH
		goto N
	}
	aN = r
	aO = aM
o:
	if aN-aO == 0 {
		goto O
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if base.B2i32(aP == 0)|base.B2i32(aP != bI) != 0 {
		aT = aP
		aU = bI
		goto p
	}
	aQ = l1 + 1
	aR = 8578146
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if s == 0 {
		aT = s
		aU = aS
		goto p
	}
	bJ = 1
	if s == aS {
		aQ = aQ + bJ
		aR = aR + bJ
		goto P
	}
	aT = s
	aU = aS
p:
	if aT-aU != 0 {
		goto c
	}
	d = 12
a:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dl&8 != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if bK == 127 {
		goto S
	}
	bj = bK
T:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(bj)
	dv = bj + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dx = dw & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dx)
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
s:
	d = 0
	goto a
u:
	d = 1
	goto a
w:
	d = 2
	goto a
y:
	d = 3
	goto a
A:
	d = 4
	goto a
C:
	d = 5
	goto a
E:
	d = 6
	goto a
G:
	d = 7
	goto a
I:
	d = 8
	goto a
K:
	d = 9
	goto a
M:
	d = 10
	goto a
O:
	d = 11
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+128))
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int32, int32))(m, l0, e+12)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(do)
	bL = 24
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(dp)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dq = base.B2i32(base.I32_extend8_s(t) <= c)
	bM = 127
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	bO = base.I32_extend8_s(bN)
	if base.I32_extend8_s(t) <= c {
		goto V
	}
	aV = t
W:
	bP = base.B2i32(c < bO) & base.B2i32(bO < base.I32_extend8_s(aV))
	if bP != 0 {
		goto X
	}
	bQ = 0 - (dq | base.B2i32(t == bM))
Y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	bS = base.I32_extend8_s(bR)
	if bP != 0 {
		goto Z
	}
	aW = aV
aa:
	bT = base.B2i32(c < bS) & base.B2i32(bS < base.I32_extend8_s(aW))
	if bT != 0 {
		goto ab
	}
	bU = bQ
ac:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	bW = base.I32_extend8_s(bV)
	if bT != 0 {
		goto ad
	}
	aX = aW
ae:
	bX = base.B2i32(c < bW) & base.B2i32(bW < base.I32_extend8_s(aX))
	if bX != 0 {
		goto af
	}
	bY = bU
ag:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	b0 = base.I32_extend8_s(bZ)
	if bX != 0 {
		goto ah
	}
	aY = aX
ai:
	b1 = base.B2i32(c < b0) & base.B2i32(b0 < base.I32_extend8_s(aY))
	if b1 != 0 {
		goto aj
	}
	b2 = bY
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	b4 = base.I32_extend8_s(b3)
	if b1 != 0 {
		goto al
	}
	aZ = aY
am:
	b5 = base.B2i32(c < b4) & base.B2i32(b4 < base.I32_extend8_s(aZ))
	if b5 != 0 {
		goto an
	}
	b6 = b2
ao:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	b8 = base.I32_extend8_s(b7)
	if b5 != 0 {
		goto ap
	}
	a0 = aZ
aq:
	b9 = base.B2i32(c < b8) & base.B2i32(b8 < base.I32_extend8_s(a0))
	if b9 != 0 {
		goto ar
	}
	ca = b6
as:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	cc = base.I32_extend8_s(cb)
	if b9 != 0 {
		goto at
	}
	a1 = a0
au:
	cd = base.B2i32(c < cc) & base.B2i32(cc < base.I32_extend8_s(a1))
	if cd != 0 {
		goto av
	}
	ce = ca
aw:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	cg = base.I32_extend8_s(cf)
	if cd != 0 {
		goto ax
	}
	a2 = a1
ay:
	ch = base.B2i32(c < cg) & base.B2i32(cg < base.I32_extend8_s(a2))
	if ch != 0 {
		goto az
	}
	ci = ce
aA:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	ck = base.I32_extend8_s(cj)
	if ch != 0 {
		goto aB
	}
	a3 = a2
aC:
	cl = base.B2i32(c < ck) & base.B2i32(ck < base.I32_extend8_s(a3))
	if cl != 0 {
		goto aD
	}
	cm = ci
aE:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	co = base.I32_extend8_s(cn)
	if cl != 0 {
		goto aF
	}
	a4 = a3
aG:
	cp = base.B2i32(c < co) & base.B2i32(co < base.I32_extend8_s(a4))
	if cp != 0 {
		goto aH
	}
	cq = cm
aI:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	cs = base.I32_extend8_s(cr)
	if cp != 0 {
		goto aJ
	}
	a5 = a4
aK:
	ct = base.B2i32(c < cs) & base.B2i32(cs < base.I32_extend8_s(a5))
	if ct != 0 {
		goto aL
	}
	cu = cq
aM:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	cw = base.I32_extend8_s(cv)
	if ct != 0 {
		goto aN
	}
	a6 = a5
aO:
	cx = base.B2i32(c < cw) & base.B2i32(cw < base.I32_extend8_s(a6))
	if cx != 0 {
		goto aP
	}
	cy = cu
aQ:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cA = base.I32_extend8_s(cz)
	if cx != 0 {
		goto aR
	}
	a7 = a6
aS:
	cB = base.B2i32(c < cA) & base.B2i32(cA < base.I32_extend8_s(a7))
	if cB != 0 {
		goto aT
	}
	cC = cy
aU:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	cE = base.I32_extend8_s(cD)
	if cB != 0 {
		goto aV
	}
	a8 = a7
aW:
	cF = base.B2i32(c < cE) & base.B2i32(cE < base.I32_extend8_s(a8))
	if cF != 0 {
		goto aX
	}
	cG = cC
aY:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	cI = base.I32_extend8_s(cH)
	if cF != 0 {
		goto aZ
	}
	a9 = a8
a0:
	cJ = base.B2i32(c < cI) & base.B2i32(cI < base.I32_extend8_s(a9))
	if cJ != 0 {
		goto a1
	}
	cK = cG
a2:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	cM = base.I32_extend8_s(cL)
	if cJ != 0 {
		goto a3
	}
	ba = a9
a4:
	cN = base.B2i32(c < cM) & base.B2i32(cM < base.I32_extend8_s(ba))
	if cN != 0 {
		goto a5
	}
	cO = cK
a6:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	cQ = base.I32_extend8_s(cP)
	if cN != 0 {
		goto a7
	}
	bb = ba
a8:
	cR = base.B2i32(c < cQ) & base.B2i32(cQ < base.I32_extend8_s(bb))
	if cR != 0 {
		goto a9
	}
	cS = cO
ba:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	cU = base.I32_extend8_s(cT)
	if cR != 0 {
		goto bb
	}
	bc = bb
bc:
	cV = base.B2i32(c < cU) & base.B2i32(cU < base.I32_extend8_s(bc))
	if cV != 0 {
		goto bd
	}
	cW = cS
be:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	cY = base.I32_extend8_s(cX)
	if cV != 0 {
		goto bf
	}
	bd = bc
bg:
	cZ = base.B2i32(c < cY) & base.B2i32(cY < base.I32_extend8_s(bd))
	if cZ != 0 {
		goto bh
	}
	c0 = cW
bi:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	c2 = base.I32_extend8_s(c1)
	if cZ != 0 {
		goto bj
	}
	be = bd
bk:
	c3 = base.B2i32(c < c2) & base.B2i32(c2 < base.I32_extend8_s(be))
	if c3 != 0 {
		goto bl
	}
	c4 = c0
bm:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	c6 = base.I32_extend8_s(c5)
	if c3 != 0 {
		goto bn
	}
	bf = be
bo:
	c7 = base.B2i32(c < c6) & base.B2i32(c6 < base.I32_extend8_s(bf))
	if c7 != 0 {
		goto bp
	}
	c8 = c4
bq:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	da = base.I32_extend8_s(c9)
	if c7 != 0 {
		goto br
	}
	bg = bf
bs:
	db = base.B2i32(c < da) & base.B2i32(da < base.I32_extend8_s(bg))
	if db != 0 {
		goto bt
	}
	bh = c8
bu:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	dc = base.I32_extend8_s(dr)
	if db != 0 {
		goto bv
	}
	dd = bg
bw:
	if dc < base.I32_extend8_s(dd) {
		goto bx
	}
	de = bh
by:
	if c < dc {
		goto bz
	}
	bi = bh
bA:
	if 0 <= bi {
		goto bB
	}
q:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dt = ds + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dt)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bj = du
	goto T
V:
	aV = bM
	goto W
X:
	bQ = 1
	goto Y
Z:
	aW = bN
	goto aa
ab:
	bU = 2
	goto ac
ad:
	aX = bR
	goto ae
af:
	bY = 3
	goto ag
ah:
	aY = bV
	goto ai
aj:
	b2 = 4
	goto ak
al:
	aZ = bZ
	goto am
an:
	b6 = 5
	goto ao
ap:
	a0 = b3
	goto aq
ar:
	ca = 6
	goto as
at:
	a1 = b7
	goto au
av:
	ce = 7
	goto aw
ax:
	a2 = cb
	goto ay
az:
	ci = 8
	goto aA
aB:
	a3 = cf
	goto aC
aD:
	cm = 9
	goto aE
aF:
	a4 = cj
	goto aG
aH:
	cq = 10
	goto aI
aJ:
	a5 = cn
	goto aK
aL:
	cu = 11
	goto aM
aN:
	a6 = cr
	goto aO
aP:
	cy = 12
	goto aQ
aR:
	a7 = cv
	goto aS
aT:
	cC = 13
	goto aU
aV:
	a8 = cz
	goto aW
aX:
	cG = 14
	goto aY
aZ:
	a9 = cD
	goto a0
a1:
	cK = 15
	goto a2
a3:
	ba = cH
	goto a4
a5:
	cO = 16
	goto a6
a7:
	bb = cL
	goto a8
a9:
	cS = 17
	goto ba
bb:
	bc = cP
	goto bc
bd:
	cW = 18
	goto be
bf:
	bd = cT
	goto bg
bh:
	c0 = 19
	goto bi
bj:
	be = cX
	goto bk
bl:
	c4 = 20
	goto bm
bn:
	bf = c1
	goto bo
bp:
	c8 = 21
	goto bq
br:
	bg = c5
	goto bs
bt:
	bh = 22
	goto bu
bv:
	dd = c9
	goto bw
bx:
	de = 23
	goto by
bz:
	bi = de
	goto bA
bB:
	df = 1
	dg = c + df
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(bi+(l0+100)))) = uint8(dg)
	dh = bL - df
	if dh != 0 {
		bL = dh
		goto U
	}
	goto q
	goto q
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	i := m.M
	var C, j, D, k, E, d, l, b, e, c, n, F, G, o, H, I int32
	var f, J, p, K, a, L, N, q, g, r, s int32
	var t, u, v, w float64
	var x, h, y, z, A, O, B int64
	C = *(*int32)(unsafe.Add(i, uint32(l4)))
	if C <= 0 {
		goto b
	}
	B = 0
c:
	return B
d:
	*(*int32)(unsafe.Add(i, uint32(l4))) = 1
	return 0
b:
	if 12 <= uint32(l2) {
		goto e
	}
	b = l1
	e = l2
f:
	c = b + 78
	n = c & 3
	if n == 0 {
		goto g
	}
h:
	t = float64(30)
	x = 24
i:
	h = base.I64_extend_i32_s(b) + 77
	y = h * 365
	if -77 <= b {
		goto j
	}
	f = -78 - b
	J = base.I32_div_u_s(f, int32(400))
	p = -1
	K = base.I32_div_u_s(f, int32(100))
	z = y + base.I64_extend_i32_s(J^p-int32(uint32(f)>>2)+1721422)
	A = base.I64_extend_i32_s(K ^ p)
k:
	if e == 12 {
		goto l
	}
	a = e + 1
m:
	if 7 < a {
		goto n
	}
	u = math.Float64frombits(uint64(0x8000000000000000))
o:
	if n != 0 {
		g = 0
		goto a
	}
	L = base.I32_rem_s(c, int32(100))
	if L != 0 {
		g = 12
		goto a
	}
	N = base.I32_rem_s(c, int32(400))
	if N != 0 {
		goto p
	}
	q = 12
q:
	g = q
a:
	O = int64(*(*int16)(unsafe.Add(i, uint32(g<<1)+uint32(_consts[89]))))
	v = base.F64_add(base.F64_convert_i64_s(O+(z+x-A)), float64(-0.5))
	r = 7
	if r <= a {
		goto r
	}
	s = a
s:
	if a != 1 {
		goto t
	}
	w = v
u:
	B = base.I64_trunc_sat_f64_s(w)
	goto c
e:
	j = 12
	D = base.I32_div_u_s(l2, j)
	k = -1
	E = base.I32_div_u_s(l2^k, j)
	if 0 <= l2 {
		goto v
	}
	d = E ^ k
w:
	l = d + l1
	if base.B2i32(d < 0) != base.B2i32(l < l1) {
		goto d
	}
	b = l
	e = d*-12 + l2
	goto f
v:
	d = D
	goto w
g:
	F = base.I32_rem_s(c, int32(400))
	G = base.I32_rem_s(c, int32(100))
	if base.B2i32(F == 0)|G != 0 {
		t = float64(31)
		x = 23
		goto i
	}
	goto h
j:
	o = base.I32_wrap_i64(h)
	H = base.I32_div_u_s(o, int32(400))
	I = base.I32_div_u_s(o, int32(100))
	z = base.I64_extend_i32_u(H) + (y + int64(uint64(h)>>2)&1073741823) + 1721423
	A = base.I64_extend_i32_u(I)
	goto k
l:
	a = 1
	goto m
n:
	u = base.F64_convert_i32_u(a*30 - 210)
	goto o
p:
	q = 0
	goto q
r:
	s = r
	goto s
t:
	w = base.F64_add(u, base.F64_add(base.F64_add(t, v), base.F64_convert_i32_s(s*31-62)))
	goto u
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, d, h, S, i, n, g, t, u, o, p, v, T, q, w int32
	var U, x, e, V, f, y, z, r, A, B, W, X, C, Y, j, Z int32
	var D, E, aa, F, ab, G, ac, H, I, J, ad, s, K, ae, af, ag int32
	var L, N, O, ah, k, l, ai, P, Q int32
	var aj, ak int64
	R = m.G0
	c = R - 96
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto k
	}
	H = -1
	I = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if I < 0 {
		s = H
		goto b
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if J < 0 {
		s = H
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[90])))
	s = ad + J
b:
	K = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[91])))
	m.StepsLeft = b - 1
	ae = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, _consts[92]))
	if ag != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l2)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[93])) = N
	if N <= 0 {
		goto c
	}
n:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	k = 25883410
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 45
	m.StepsLeft = b - 1
	Fn9570(m, l0, c+8, l2)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ai == l {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 96
	m.StepsLeft = b
	return
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	i = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if i != 0 {
		goto o
	}
	n = 8637602
p:
	m.StepsLeft = b - 1
	g = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto q
	}
r:
	if i != 0 {
		goto a
	}
s:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aj
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T <= 0 {
		goto g
	}
	q = 0
	w = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(U+q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == V {
		goto u
	}
v:
	m.StepsLeft = b - 1
	j = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ac+G<<2))) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	goto f
h:
	if g != 0 {
		goto x
	}
y:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(v)
	if i == v {
		goto a
	}
	goto s
o:
	n = i
	goto p
q:
	t = g + 1
	if t == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	if o != 0 {
		p = o
		goto h
	}
	goto r
z:
	u = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	p = u
	goto h
x:
	base.MemoryCopy(m, p, n, g)
	goto y
u:
	if e == 8 {
		goto A
	}
	f = e << 1
B:
	if f <= 0 {
		goto a
	}
	y = f << 2
	if y == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto a
	}
	r = z
D:
	if e <= 0 {
		goto i
	}
	if uint32(e) < uint32(f) {
		goto E
	}
	A = f
F:
	B = A << 2
	if B == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, r, W, B)
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if X == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
j:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	goto v
A:
	f = 32
	goto B
C:
	r = 25542640
	goto D
E:
	A = e
	goto F
w:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	ak = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + E
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aa+D<<2))) = j
	F = w + E
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab <= F {
		goto g
	}
	q = q + 4
	w = F
	goto t
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	k = 25883410
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ah = *(*int32)(unsafe.Add(a, _consts[94]))
	k = ah
	goto d
m:
	L = *(*int32)(unsafe.Add(a, _consts[93]))
	if L <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	goto n
}
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, ag, g, ah, ai, n, r, H, o, p, I, J, aj, K, s, L int32
	var ak, i, b, t, al, am, an, N, ao, ap, aq, ar, as, O, P, f int32
	var Q, at, j, u, q, k, v, w, x, au, av, R, S, y, z, A int32
	var aw, ax, T, U, B, C, V, ay, az, aA, aB, W, h, D, d, aC int32
	var X, Y, aD, e, E, l, Z, aE, aa, aF, aG, F, aH, aI, aJ, aK int32
	var aL, ab, ac, aM, aN, aO, aP, ad, aQ, aR int32
	var G, ae int64
	_, _ = aH, aK
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < af {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < ag {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != ah {
		goto n
	}
	if g != 0 {
		goto o
	}
	n = 1024
p:
	if 536870911 < uint32(n) {
		goto q
	}
	r = n << 3
r:
	if r == 0 {
		goto s
	}
	m.StepsLeft = c - 1
	H = Fn1061(m, r)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto t
	}
	o = H
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g <= 0 {
		goto d
	}
	I = g << 3
	if I == 0 {
		goto d
	}
	base.MemoryCopy(m, o, p, I)
d:
	J = 0
	if base.B2i32(p == J)|base.B2i32(p == 25542640) == J {
		goto v
	}
	K = g
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	s = K
	L = o
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = int64(uint64(G) >> 32)
	i = base.I32_wrap_i64(ae)
	if 65536 <= i {
		goto y
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i < 256 {
		goto z
	}
	al = base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(G) >> 40)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	an = Fn8438(m, b, am+2, 0, l3)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		goto A
	}
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = t ^ -1
	P = as
C:
	f = P + 2
	Q = 0
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q < at {
		B = Q
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f <= j {
		B = 1
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = u + 1
	k = f + j
	if base.B2i32(k <= f)|base.B2i32(k <= 0) != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	v = Fn1061(m, k)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		goto e
	}
	if u < 0 {
		goto f
	}
	if q < j {
		goto D
	}
	w = j
E:
	if w < k {
		goto F
	}
	x = k
G:
	if x == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, v, au, x)
f:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if av == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
g:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	C = S
h:
	if C != 0 {
		goto H
	}
I:
	W = L + s<<3
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(W))) = O
	h = base.I32_wrap_i64(G)
	D = m.G0
	d = D + -64
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aC {
		goto a
	}
	X = 0
	if h|base.B2i32(i == X) != 0 {
		goto J
	}
	Y = X
K:
	if Y == 0 {
		goto L
	}
	if i < 0 {
		goto M
	}
	e = i
N:
	if e <= 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = E + l
	if Z == h {
		goto O
	}
	if base.B2i32(uint32(h) < uint32(E))|base.B2i32(uint32(Z) <= uint32(h)) != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < aG-l {
		goto i
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D + -47
	m.StepsLeft = c - 1
	aH = Fn8440(m, D+-56, h, e, l3)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = c - 1
	aK = Fn8440(m, b, aI, aJ, l3)
	a = m.M
	c = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aL == F {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d - -64
c:
	m.StepsLeft = c
	return l0
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = c
	return l0
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 30
	m.StepsLeft = c
	return l0
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = g
	L = ai
	goto x
o:
	n = g << 2
	goto p
q:
	r = -1
	goto r
s:
	o = 25542640
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = aj
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	m.StepsLeft = c
	return l0
z:
	O = t
	P = t
	goto C
A:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(N+ao))) = uint8(al)
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+aq))) = uint8(ar)
	goto B
b:
	C = B
	goto h
e:
	if f <= 0 {
		goto j
	}
	m.StepsLeft = c - 1
	y = Fn1061(m, f)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto j
	}
	if u < 0 {
		goto k
	}
	if q < j {
		goto P
	}
	z = j
Q:
	if z < f {
		goto R
	}
	A = f
S:
	if A == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, y, aw, A)
k:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ax == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
l:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	C = U
	goto h
D:
	w = q
	goto E
F:
	x = w
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	B = 0
	goto b
P:
	z = q
	goto Q
R:
	A = z
	goto S
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(V+ay))) = uint8(ae)
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(az+aA))) = uint8(aB)
	goto I
J:
	Y = base.B2i32(-1 <= i)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
M:
	m.StepsLeft = c - 1
	aD = Fn1018(m, h)
	a = m.M
	c = m.StepsLeft
	e = aD
	goto N
O:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if !(aE-l <= e) {
		aa = e + l
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
		aF = 0
		*(*uint8)(unsafe.Add(a, uint32(aa+E))) = uint8(aF)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
i:
	ac = 0
	m.StepsLeft = c - 1
	aM = Fn8438(m, b, e+l+1, ac, l3)
	a = m.M
	c = m.StepsLeft
	if aM == ac {
		goto a
	}
	if e != 0 {
		goto T
	}
U:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = aP + e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+ad))) = uint8(aR)
	goto a
T:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, aN+aO, h, e)
	goto U
}
func Fn9684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, c, g, e, v, h, f, i, j, k, w, x, l, y, n int32
	var z, A, B, o, C, p, D, q, E, F, r, G, s, H, t int32
	_, _, _, _ = w, x, y, z
	u = m.G0
	d = u - 144
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn1061(m, 280)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
	} else {
		g = 2
		*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(g)
		e = 25837860
		*(*int32)(unsafe.Add(a, uint32(d)+80)) = e
		v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		h = 8
		f = 0
		m.StepsLeft = b - 1
		i = Fn8750(m, d+80, l0+h, f)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
		j = 76
		m.StepsLeft = b - 1
		k = Fn8750(m, d+12, l0+j, f)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = 25885808
		m.StepsLeft = b - 1
		w = Fn8750(m, c+h, i, f)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
		m.StepsLeft = b - 1
		x = Fn8750(m, c+j, k, f)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+148)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+140)) = v
		*(*int32)(unsafe.Add(a, uint32(c))) = 25885668
		l = 148
		m.StepsLeft = b - 1
		y = Fn8750(m, c+l, l0+l, f)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+216)) = e
		n = 216
		m.StepsLeft = b - 1
		z = Fn8750(m, c+n, l0+n, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(k))) = e
		A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		if A&4 == f {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(d)+28))
			o = B - 4
			C = *(*int32)(unsafe.Add(a, uint32(o)))
			p = C - 1
			*(*int32)(unsafe.Add(a, uint32(o))) = p
			if p != 0 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(d)+28))
				q = D - 4
				if q == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
		E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
		if E&4 == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(d)+96))
			r = F - 4
			G = *(*int32)(unsafe.Add(a, uint32(r)))
			s = G - 1
			*(*int32)(unsafe.Add(a, uint32(r))) = s
			if s != 0 {
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(d)+96))
				t = H - 4
				if t == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return c
}
func Fn9798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, j, F, c, h, G, H, d, I, J, K, g, i, k int32
	var L, N, O, f, l, P, Q, R, S, T, U, V int32
	_, _, _, _, _, _, _, _, _, _ = q, t, w, z, C, D, J, Q, S, V
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	switch l2 + 10 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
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
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	V = Fn8750(m, l0, U+388, 0)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	S = Fn8749(m, l0, 25887776, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	Q = Fn8749(m, l0, 25887776, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	j = 12
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = l1 + 56
	G = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	H = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[95])))
	m.StepsLeft = b - 1
	d = Fn8567(m, h, G, H, c+j, e+j)
	a = m.M
	b = m.StepsLeft
	if d == h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if d == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 <= g {
		goto p
	}
q:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
r:
	m.G0 = c + 16
	goto a
g:
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+188)))
	if B&1 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	D = Fn8749(m, l0, l1+56, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	m.StepsLeft = b - 1
	Fn9799(m, l0, l1, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	z = Fn8750(m, l0, y+772, 0)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	w = Fn8750(m, l0, v+196, 0)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	t = Fn8750(m, l0, s+1796, 0)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	q = Fn8750(m, l0, p+452, 0)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	m.StepsLeft = b - 1
	C = Fn8750(m, l0, l1+184, 0)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	J = Fn8749(m, l0, h, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto r
o:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(K)
	goto b
c:
	if f <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	l = 65512
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	goto b
p:
	if g == -1 {
		goto v
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<1))))
	if N == 0 {
		f = g
		goto c
	}
	goto q
v:
	i = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = i + 2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+d))))
	if L != 0 {
		i = k
		goto w
	}
	f = (k - 2) >> 1
	goto c
t:
	l = f<<5 | 8
	goto u
}
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, D, E, c, F, G, f, i, o, g, h, p, q, H, r int32
	var j, s, I, J, t, k, u, K, v, w, x, y, L, N, l, d int32
	var O, z, A, B, P, Q, R, n int32
	_, _ = L, P
	C = m.G0
	e = C - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 < E {
		n = 30
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != F {
		goto d
	}
	if c != 0 {
		goto e
	}
	f = 1024
f:
	if 536870911 < uint32(f) {
		goto g
	}
	i = f << 3
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto j
	}
	g = o
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c <= 0 {
		goto c
	}
	p = c << 3
	if p == 0 {
		goto c
	}
	base.MemoryCopy(m, g, h, p)
c:
	q = 0
	if base.B2i32(h == q)|base.B2i32(h == 25542640) == q {
		goto l
	}
	r = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	j = r
	s = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto o
	}
	k = t >> 5
p:
	if 65535 < k {
		n = 8
		goto b
	}
	u = s + j<<3
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if v < 0 {
		goto q
	}
	w = v >> 5
r:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(k)
	x = l0 + 8
	y = 0
	m.StepsLeft = b - 1
	L = Fn8749(m, x, e+14, y, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < y {
		goto s
	}
	d = l >> 5
t:
	if d != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if R&1 == 0 {
		goto a
	}
j:
	n = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = c
	s = G
	goto n
e:
	f = c << 2
	goto f
g:
	i = -1
	goto h
i:
	g = 25542640
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = H
	goto m
o:
	k = J
	goto p
q:
	w = K
	goto r
s:
	d = N
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto w
	}
	z = O
x:
	A = 0
	if A < d {
		goto y
	}
	B = A
z:
	m.StepsLeft = b - 1
	P = Fn8749(m, x, z, d>>31&d, B)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	z = l1 + 6
	goto x
y:
	B = d
	goto z
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, y, V, z, W, f, A, e, o, B, C, X, Y, D, Z, E int32
	var d, aa, c, ab, F, ac, p, G, ad, ae, H, q, af, ag, ah, I int32
	var J, g, r, K, s, ai, aj, ak, t, al, h, i, L, am, N, O int32
	var j, u, an, k, l, P, n, v int32
	var Q, R, w, S, T, ao, x int64
	_, _, _, _ = ae, af, ah, an
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		x = 0
		goto b
	}
	if uint32(l2) < 12 {
		goto d
	}
	y = 12
	V = base.I32_div_u_s(l2, y)
	z = -1
	W = base.I32_div_u_s(l2^z, y)
	if 0 <= l2 {
		goto e
	}
	f = W ^ z
f:
	A = l1 + f
	if base.B2i32(f < 0) != base.B2i32(A < l1) {
		goto g
	}
	e = A
	o = f*-12 + l2
h:
	Q = base.I64_extend_i32_s(e) - 1
	B = e << 3
	C = B + 21
	if 0 <= C {
		goto i
	}
	Y = base.I32_div_u_s(-22-B, int32(33))
	D = Y ^ -1
j:
	R = Q*365 + base.I64_extend_i32_s(D)
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if Z != 0 {
		goto k
	}
	E = 0
l:
	if E < e {
		goto m
	}
	S = R
n:
	T = S + 1948319
	if o == 0 {
		x = T
		goto b
	}
	ao = int64(*(*int16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[97]))))
	x = T + ao
b:
	m.StepsLeft = b
	return x
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return 0
d:
	e = l1
	o = l2
	goto h
e:
	f = V
	goto f
i:
	X = base.I32_div_u_s(C, int32(33))
	D = X
	goto j
k:
	E = 1502
	goto l
m:
	d = base.I32_wrap_i64(Q)
	aa = m.G0
	c = aa - 160
	m.G0 = c
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if ab == 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	m.G0 = c + 160
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if J == 0 {
		goto q
	}
	s = J
r:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	b = m.StepsLeft
	v = ak
c:
	S = R - base.I64_extend_i32_u(base.B2i32(v != 0))
	goto n
s:
	if 1114112 < e {
		v = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if d < al {
		n = 0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = h - 1
	L = 2
	if base.B2i32(h == L)|base.B2i32(h < L) != 0 {
		n = i
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+h<<2-8)))
	if am <= d {
		n = i
		goto a
	}
	N = i
	O = 0
	j = int32(uint32(i) >> 1)
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+j<<2)))
	an = base.B2i32(d < u)
	if d < u {
		goto u
	}
	k = j
v:
	if d < u {
		goto w
	}
	l = N
x:
	P = int32(uint32(k+l) >> 1)
	if k != P {
		N = l
		O = k
		j = P
		goto t
	}
	n = l
a:
	v = n & 1
	goto c
o:
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(F)
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(F)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4785074604081152
	p = -156
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = c + 8
	ad = int32(*(*int16)(unsafe.Add(a, uint32(p)+uint32(_consts[100]))))
	m.StepsLeft = b - 1
	ae = Fn8669(m, G, ad)
	a = m.M
	b = m.StepsLeft
	H = p + 2
	if H != 0 {
		p = H
		goto y
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	ag = Fn8705(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[101])) = 1363
	*(*int32)(unsafe.Add(a, _consts[99])) = ag
	*(*int32)(unsafe.Add(a, _consts[102])) = 5798
	m.StepsLeft = b - 1
	ah = Fn8674(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto p
z:
	m.StepsLeft = b - 1
	af = Fn8671(m, q, G)
	a = m.M
	b = m.StepsLeft
	goto A
q:
	g = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if r == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if K == 0 {
		g = r + 4
		goto B
	}
	s = K
	goto r
u:
	k = O
	goto v
w:
	l = j
	goto x
}
func Fn10305(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, g, D, h, s, E, d, i, c, F, G, H, j, t, I, k int32
	var l, u, v, w, x, y, z, n, e, o, A, J, p, q, B, C int32
	var f int32
	_ = J
	r = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	g = base.I32_extend16_s(r)
	if r&17 != 0 {
		h = 0
		goto b
	}
	if g&2 != 0 {
		h = l0 + 6
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = D
b:
	s = -2
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g < 0 {
		goto e
	}
	d = g >> 5
f:
	if d <= 0 {
		f = s
		goto a
	}
	i = h
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if uint32(c) <= 255 {
		goto h
	}
	if uint32(c) < 8206 {
		goto c
	}
	if uint32(c) <= 12336 {
		goto i
	}
	if 264 < uint32((c+706)&65535) {
		goto c
	}
	j = base.B2i32(uint32((c+443)&65535) < 65275)
d:
	if j != 0 {
		f = s
		goto a
	}
c:
	t = i + 2
	if uint32(t) < uint32(h+d<<1) {
		i = t
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g&2 != 0 {
		goto j
	}
	k = I
k:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if l == 48 {
		goto l
	}
	if 8 < uint32((l-49)&65535) {
		f = -1
		goto a
	}
	w = l - 48
	if d == 1 {
		f = w
		goto a
	}
	x = 0
	y = w
m:
	z = x
	n = k + 2
	e = y
	o = d - 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto o
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if 9 < uint32((A-48)&65535) {
		goto p
	}
	J = base.B2i32(214748363 < e)
	if 214748363 < e {
		goto q
	}
	p = e*10 + A - 48
r:
	if 214748363 < e {
		goto s
	}
	q = z
t:
	B = o - 1
	if B != 0 {
		z = q
		n = n + 2
		e = p
		o = B
		goto n
	}
	if q&255 != 0 {
		goto u
	}
	C = p
v:
	f = C
a:
	m.StepsLeft = a
	return f
e:
	d = E
	goto f
h:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[103]))))
	j = F & 1
	goto d
i:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c+-8192)>>5))+uint32(_consts[104]))))
	H = *(*int32)(unsafe.Add(b, uint32(G<<2)+uint32(_consts[105])))
	j = int32(uint32(H)>>(uint(c)%32)) & 1
	goto d
j:
	k = l0 + 6
	goto k
l:
	u = 1
	v = 0
	if d != u {
		x = u
		y = v
		goto m
	}
	f = v
	goto a
o:
	m.StepsLeft = a
	return -1
p:
	m.StepsLeft = a
	return -1
q:
	p = e
	goto r
s:
	q = 1
	goto t
u:
	C = -2
	goto v
}
func Fn10313(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, f, z, h, A, i, B, j, C, k, l, n, o int32
	var p, q, r, s, D, E, t, F, u, G, v, H, I, w, J, x int32
	var K, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25900324
	c = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if c == 0 {
	} else {
		d = c - 4
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if g != 0 {
			e = g << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = e + c
				*(*int32)(unsafe.Add(a, uint32(f+-64))) = 25837860
				z = int32(*(*uint8)(unsafe.Add(a, uint32(f-60))))
				if z&4 == 0 {
				} else {
					h = f - 48
					A = *(*int32)(unsafe.Add(a, uint32(h)))
					i = A - 4
					B = *(*int32)(unsafe.Add(a, uint32(i)))
					j = B - 1
					*(*int32)(unsafe.Add(a, uint32(i))) = j
					if j != 0 {
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(h)))
						k = C - 4
						if k == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, k)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				l = e + -64
				if l != 0 {
					e = l
					continue
				}
				break
				break
			}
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if n == 0 {
	} else {
		m.StepsLeft = b - 1
		o = Fn8674(m, n)
		a = m.M
		b = m.StepsLeft
		if o == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, o)
			a = m.M
			b = m.StepsLeft
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if p == 0 {
	} else {
		m.StepsLeft = b - 1
		q = Fn8674(m, p)
		a = m.M
		b = m.StepsLeft
		if q == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if r == 0 {
	} else {
		m.StepsLeft = b - 1
		s = Fn8674(m, r)
		a = m.M
		b = m.StepsLeft
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if D&4 == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		t = E - 4
		F = *(*int32)(unsafe.Add(a, uint32(t)))
		u = F - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			v = G - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H&4 == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		w = I - 4
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		x = J - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			y = K - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, S, c, d, k, w, T, x, g, y, z, h, e, l, A, U int32
	var B, i, C, D, f, E, F, n, G, H, I, J, K, o, p, q int32
	var L, N, O, r, P, s, j, t, V, Q, u, W, R int32
	v = 0
	S = m.G0
	c = S - 144
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == v {
		goto e
	}
	k = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = k + 2
	T = int32(*(*uint16)(unsafe.Add(b, uint32(k+d))))
	if T != 0 {
		k = w
		goto f
	}
	x = 1
	g = (w - 2) >> (uint(x) % 32)
	if g <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = g
	y = 65512
h:
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = g + x
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = d
	z = g
	h = y
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e != 0 {
		goto j
	}
	D = c + 12
	f = 2
k:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if h&1 != 0 {
		goto l
	}
	E = 0
	if f&1 != 0 {
		j = E
		goto a
	}
	F = base.I32_extend16_s(h)
	if F < 0 {
		goto m
	}
	n = F >> 5
n:
	G = base.I32_extend16_s(f)
	if G < 0 {
		goto o
	}
	H = G >> 5
p:
	if n != H {
		j = E
		goto a
	}
	if h&2 != 0 {
		goto q
	}
	I = d
r:
	if f&2 != 0 {
		goto s
	}
	J = e
t:
	K = n << 1
	o = 0
	if K == o {
		s = o
		goto b
	}
	p = I
	q = J
	L = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if N == O {
		goto v
	}
	s = N - O
b:
	j = base.B2i32(s == 0)
a:
	if f&4 == 0 {
		goto c
	}
	t = e - 4
	V = *(*int32)(unsafe.Add(b, uint32(t)))
	Q = V - 1
	*(*int32)(unsafe.Add(b, uint32(t))) = Q
	if Q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
c:
	if h&4 == 0 {
		goto d
	}
	u = d - 4
	W = *(*int32)(unsafe.Add(b, uint32(u)))
	R = W - 1
	*(*int32)(unsafe.Add(b, uint32(u))) = R
	if R != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1062(m, u)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = c + 144
	m.StepsLeft = a
	return j
e:
	z = v
	h = 2
	goto i
g:
	y = g<<5 | 8
	goto h
j:
	l = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = l + 2
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l+e))))
	if U != 0 {
		l = A
		goto w
	}
	B = 1
	i = (A - 2) >> (uint(B) % 32)
	if i <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	C = 65512
y:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i + B
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = e
	D = i
	f = C
	goto k
x:
	C = i<<5 | 8
	goto y
l:
	j = f & 1
	goto a
m:
	n = z
	goto n
o:
	H = D
	goto p
q:
	I = c + 86
	goto r
s:
	J = c + 22
	goto t
v:
	r = 1
	P = L - r
	if P != 0 {
		p = p + r
		q = q + r
		L = P
		goto u
	}
	s = o
	goto b
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, l, n, j, g, o, h, p, x, q, r, s, c, d, e int32
	var t, i, u, y, v, z, w int32
	_ = z
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	k = 1
	if uint32(l3) <= uint32(k) {
		goto d
	}
	f = l3
e:
	l = f << 6
	if 67108863 < uint32(l3) {
		goto f
	}
	n = l | 4
g:
	m.StepsLeft = b - 1
	j = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	g = j + 4
	o = f & 7
	if o != 0 {
		goto h
	}
	s = g
i:
	if 7 <= uint32((f-1)&67108863) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if 0 < l3 {
		goto l
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
d:
	f = k
	goto e
f:
	n = -1
	goto g
h:
	h = g
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(x)
	q = h - -64
	r = p - 1
	if r != 0 {
		h = q
		p = r
		goto m
	}
	s = q
	goto i
j:
	c = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+448))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(e)
	t = c + 512
	if t != g+l {
		c = t
		goto n
	}
	goto k
l:
	i = 0
	u = l3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 1
	m.StepsLeft = b - 1
	z = Fn8750(m, y+i, i+l2, v)
	a = m.M
	b = m.StepsLeft
	w = u - v
	if w != 0 {
		i = i - -64
		u = w
		goto o
	}
	goto b
	goto b
}
func Fn10493(m *base.Module, l0 int32, l1 float64, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, d, k, l, v, g, w, f, x, y, z, A, b, n, B, C int32
	var D, o, p, q, h, E, i, r, F, G, H, I, J, K, L, e int32
	var s, t, j float64
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d == 0 {
		goto b
	}
	s = float64(1.838821689216e+17)
	if base.F64_gt(l1, s) != 0 {
		goto f
	}
	t = float64(-1.84303902528e+17)
	if base.F64_lt(l1, t) != 0 {
		goto g
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	g = v
	j = l1
d:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = j
	w = g&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(w)
	f = 0
	base.MemoryFill(m, d+4, f, int32(120))
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < y {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+328)) = l1
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&1 == 0 {
		goto i
	}
	i = f
	r = n
j:
	if r&2 == 0 {
		goto k
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = e
c:
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = c
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = c
	return
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if k&16 != 0 {
		g = k
		j = s
		goto d
	}
	goto b
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if l&16 != 0 {
		g = l
		j = t
		goto d
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+124))
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < D {
		e = f
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if o&20 == 4 {
		goto l
	}
	p = -12
m:
	q = p&o | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(q)
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < E {
		e = h
		goto a
	}
	i = h
	r = q
	goto j
l:
	p = -10
	goto m
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+128))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		e = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	J = I | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		e = i
		goto a
	}
	goto e
	goto e
}
func Fn10495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, g, L, r, s, N, h, t, i, u, j, k, O, v, c int32
	var w, x, y, z, P, Q, A, B, l, R, C, d, S, D, n, T int32
	var o, E, U, F, V, e, f, G, H, W, I, X, p, J int32
	_ = W
	q = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q < L {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if r&1 != 0 {
		goto d
	}
	s = r & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(s)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h < 0 {
		goto f
	}
	t = h >> 5
g:
	if t <= 0 {
		goto b
	}
	i = 6
	u = h
	j = 1
	k = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto i
	}
	v = O
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+v))))
	if j != 0 {
		goto k
	}
	w = c
l:
	x = base.B2i32(c == 39)
	y = base.B2i32(j == 0)
	if x|y != 0 {
		e = x & y
		f = w
		goto a
	}
	z = 1
	if 127 < uint32(c) {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	if P == 0 {
		e = z
		f = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	B = base.I32_extend16_s(A)
	if B < 0 {
		goto n
	}
	l = B >> 5
o:
	if l <= 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if A&2 != 0 {
		goto p
	}
	C = R
q:
	d = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+C))))
	if c != S {
		goto s
	}
	if d == -2 {
		goto c
	}
	n = 1
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if o < 0 {
		goto t
	}
	E = o >> 5
u:
	if uint32(E) <= uint32(d>>(uint(n)%32)) {
		e = n
		f = 65535
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o&2 != 0 {
		goto v
	}
	F = U
w:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(F+d))))
	e = n
	f = V
a:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(f)
	G = 0
	H = 1
	m.StepsLeft = b - 1
	W = Fn8749(m, l1, g+14, G, H)
	a = m.M
	b = m.StepsLeft
	I = k + H
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < G {
		goto x
	}
	J = p >> 5
y:
	if I < J {
		u = p
		j = e
		k = I
		goto h
	}
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	s = 2
	goto e
f:
	t = N
	goto g
i:
	v = l0 + i
	goto j
k:
	w = 39
	goto l
m:
	e = z
	f = c
	goto a
n:
	l = Q
	goto o
p:
	C = l2 + i
	goto q
s:
	D = d + 2
	if l<<1 != D {
		d = D
		goto r
	}
	goto c
t:
	E = T
	goto u
v:
	F = l3 + i
	goto w
x:
	J = X
	goto y
}
func Fn10539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, i, y, j, z, f, A, k, l, B, C, D, E, F int32
	var n, o, G, H, p, I, J, K, d, L, q, N, g, O, r, P int32
	var Q, R, S, T, h, s, t, U, u, V, v, W, w int32
	_, _, _ = D, K, R
	x = m.G0
	b = x - 80
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if 32 <= uint32(e) {
		i = 0
		y = *(*int32)(unsafe.Add(a, uint32(l4)))
		if i < y {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			if e&17 != 0 {
				f = i
			} else {
				if e&2 != 0 {
					f = l3 + 6
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
					f = z
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			k = base.I32_extend16_s(e)
			if k < 0 {
				l = A
			} else {
				l = k >> 5
			}
			B = *(*int32)(unsafe.Add(a, uint32(j)))
			C = *(*int32)(unsafe.Add(a, uint32(B)+20))
			m.StepsLeft = c - 1
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, j, f, l)
			a = m.M
			c = m.StepsLeft
			E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
			if n < 0 {
				o = F
			} else {
				o = n >> 5
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + o
		}
	} else {
		G = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
		*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
		H = *(*int32)(unsafe.Add(a, uint32(l4)))
		if 0 < H {
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967295
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25872676
			p = 0
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
			I = *(*int32)(unsafe.Add(a, uint32(l1)))
			J = *(*int32)(unsafe.Add(a, uint32(I)+20))
			m.StepsLeft = c - 1
			K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, b, b - -64, l4)
			a = m.M
			c = m.StepsLeft
			d = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
			L = *(*int32)(unsafe.Add(a, uint32(l4)))
			if L <= p {
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				if d&17 != 0 {
					g = 0
				} else {
					if d&2 != 0 {
						g = b + 6
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(b)+16))
						g = N
					}
				}
				O = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d < 0 {
					r = O
				} else {
					r = d >> 5
				}
				P = *(*int32)(unsafe.Add(a, uint32(q)))
				Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
				m.StepsLeft = c - 1
				R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, q, g, r)
				a = m.M
				c = m.StepsLeft
				S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				T = *(*int32)(unsafe.Add(a, uint32(b)+8))
				h = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
				if h < 0 {
					s = T
				} else {
					s = h >> 5
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + s
				t = h
			} else {
				t = d
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
			if t&4 == 0 {
			} else {
				U = *(*int32)(unsafe.Add(a, uint32(b)+16))
				u = U - 4
				V = *(*int32)(unsafe.Add(a, uint32(u)))
				v = V - 1
				*(*int32)(unsafe.Add(a, uint32(u))) = v
				if v != 0 {
				} else {
					W = *(*int32)(unsafe.Add(a, uint32(b)+16))
					w = W - 4
					if w == 25542640 {
					} else {
						m.StepsLeft = c - 1
						Fn1062(m, w)
						a = m.M
						c = m.StepsLeft
					}
				}
			}
		}
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return
}
func Fn10586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, h, p, q, i, j, k, l, r, s, t, u, v, w, x int32
	var d, e, f, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var g, n, L, N, O, P, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _, _, _, _ = r, u, y, B, D, F, I, L, O, Q, T, W
	o = m.G0
	c = o - 16
	m.G0 = c
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l4)+4)))
	if h&1 != 0 {
		p = 2
		*(*uint16)(unsafe.Add(b, uint32(l4)+4)) = uint16(p)
		k = 0
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(l4)+8))
		i = base.I32_extend16_s(h)
		if i < 0 {
			j = q
		} else {
			j = i >> 5
		}
		k = j
	}
	l = 0
	m.StepsLeft = a - 1
	r = Fn8759(m, l4, 0, k, 25906428, l, 3)
	b = m.M
	a = m.StepsLeft
	if l0|l1|l2 == l {
	} else {
		if l3 != 0 {
			s = 45
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(s)
		} else {
			t = 43
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(t)
		}
		m.StepsLeft = a - 1
		u = Fn8749(m, l4, c+14, 0, 1)
		b = m.M
		a = m.StepsLeft
		if l0 <= 9 {
			v = 48
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(v)
		} else {
			w = base.I32_div_u_s(l0, int32(10))
			x = w + 48
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(x)
		}
		d = c + 14
		e = 0
		f = 1
		m.StepsLeft = a - 1
		y = Fn8749(m, l4, d, e, f)
		b = m.M
		a = m.StepsLeft
		z = base.I32_rem_s(l0, int32(10))
		A = z + 48
		*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(A)
		m.StepsLeft = a - 1
		B = Fn8749(m, l4, d, e, f)
		b = m.M
		a = m.StepsLeft
		C = 58
		*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(C)
		m.StepsLeft = a - 1
		D = Fn8749(m, l4, d, e, f)
		b = m.M
		a = m.StepsLeft
		if l1 <= 9 {
			E = 48
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(E)
			m.StepsLeft = a - 1
			F = Fn8749(m, l4, d, 0, 1)
			b = m.M
			a = m.StepsLeft
		} else {
			G = base.I32_div_u_s(l1, int32(10))
			H = G + 48
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(H)
			m.StepsLeft = a - 1
			I = Fn8749(m, l4, c+14, 0, 1)
			b = m.M
			a = m.StepsLeft
		}
		J = base.I32_rem_s(l1, int32(10))
		K = J + 48
		*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(K)
		g = c + 14
		n = 0
		m.StepsLeft = a - 1
		L = Fn8749(m, l4, g, n, 1)
		b = m.M
		a = m.StepsLeft
		if l2 == n {
		} else {
			N = 58
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(N)
			m.StepsLeft = a - 1
			O = Fn8749(m, l4, g, 0, 1)
			b = m.M
			a = m.StepsLeft
			if l2 <= 9 {
				P = 48
				*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(P)
				m.StepsLeft = a - 1
				Q = Fn8749(m, l4, g, 0, 1)
				b = m.M
				a = m.StepsLeft
			} else {
				R = base.I32_div_u_s(l2, int32(10))
				S = R + 48
				*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(S)
				m.StepsLeft = a - 1
				T = Fn8749(m, l4, c+14, 0, 1)
				b = m.M
				a = m.StepsLeft
			}
			U = base.I32_rem_s(l2, int32(10))
			V = U + 48
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(V)
			m.StepsLeft = a - 1
			W = Fn8749(m, l4, c+14, 0, 1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l4
}
func Fn10642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, c, i, H, d, I, j, s, e, J, K, L, N, f, k int32
	var l, O, t, P, Q, R, S, u, T, v, n, w, g, U, h, x int32
	var V, y, o, z, W, p, A, B, C, q, D, X, E, Y, F int32
	_, _ = L, T
	r = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == r {
	} else {
		I = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
		if I == 0 {
		} else {
			j = d + 2
			s = r
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = s + 1
				J = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
				if J != 0 {
					j = j + 2
					s = e
					continue
				}
				break
				break
			}
			if e == 0 {
			} else {
				if e < 0 {
					K = 1
					*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(K)
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
				} else {
					m.StepsLeft = b - 1
					L = Fn8749(m, c+12, d, 0, e)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	N = 38
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(N)
	f = 1
	k = c + 78
	l = 0
	m.StepsLeft = b - 1
	O = Fn8749(m, c+12, k, l, f)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	P = Fn8749(m, O, t, l, -1)
	a = m.M
	b = m.StepsLeft
	Q = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(Q)
	m.StepsLeft = b - 1
	R = Fn8749(m, P, k, l, f)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S != 0 {
		u = 76
	} else {
		u = 83
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(u)
	m.StepsLeft = b - 1
	T = Fn8749(m, R, k, 0, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	n = base.I32_extend16_s(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v&2 != 0 {
		g = c + 18
	} else {
		g = w
	}
	if g == 0 {
		q = f
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if n < 0 {
			h = U
		} else {
			h = n >> 5
		}
		x = 32
		V = base.I32_div_s(h-x, x)
		if h <= 0 {
			q = f
		} else {
			y = 1
			o = g
			z = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				W = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				p = W + z*37
				A = o + (V<<(uint(y)%32) + 2)
				if uint32(A) < uint32(g+h<<(uint(y)%32)) {
					o = A
					z = p
					continue
				}
				break
				break
			}
			B = 1
			if uint32(p) <= uint32(B) {
				C = B
			} else {
				C = p
			}
			q = C
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if n&4 == 0 {
	} else {
		D = w - 4
		X = *(*int32)(unsafe.Add(a, uint32(D)))
		E = X - 1
		*(*int32)(unsafe.Add(a, uint32(D))) = E
		if E != 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
			F = Y - 4
			if F == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return q
}
func Fn10848(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var e, v, w, b, x, i, j, y, k, n, g, z, o, p, h, A int32
	var B, q, r, l, s, t, u, c, C, D, d int32
	_ = z
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != l0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		d = e
		goto a
	default:
	}
	if i == 666 {
		goto b
	}
	if i != 42 {
		d = e
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k < j {
		goto c
	}
	g = k
d:
	z = base.B2i32(g == 2)
	if g == 2 {
		goto e
	}
	o = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if g == 2 {
		goto g
	}
	p = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == h {
		goto i
	}
	q = h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 0
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 25921752
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 25921732
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 25921712
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	l = r
k:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	s = b + l
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(s+152))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(s+148))) = uint16(t)
	u = l + 8
	if u != 1144 {
		l = u
		goto k
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 0
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	d = h
a:
	m.StepsLeft = f
	return d
c:
	n = 0 - k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = n
	goto d
e:
	o = 57
	goto f
g:
	p = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	q = B
	goto j
}
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, b, H, I, l, t, u, J, i, K, v, L, w, j, g, x int32
	var h, k, N, n, O, P, Q, R, S, T, U, V, W, X, c, y int32
	var f, z, Y, Z, A, o, p, q, B, aa, ab, ac, ad, ae, r, af int32
	var ag, ah, ai, aj, ak, C int32
	var D, E, e, al, F, s int64
	G = m.G0
	b = G - 128
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(H+16)))
	E = D & -4294967296
	if E != -489626271744 {
		goto f
	}
	C = 1
g:
	m.G0 = b + 128
	m.StepsLeft = d
	return C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	l = 0
	if E != -523986010112 {
		goto h
	}
	t = l
i:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25524844
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = e
	u = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524864
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = al
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(K)
	v = b + 20
	m.StepsLeft = d - 1
	L = Fn7593(m, l0, l2, b+116, b+76, i, i, v)
	a = m.M
	d = m.StepsLeft
	if L == i {
		r = l
		goto d
	}
	m.StepsLeft = d - 1
	w = Fn7588(m, v, l0)
	a = m.M
	d = m.StepsLeft
	if w == 0 {
		r = l
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(w) | -489626271744
	g = 0
	x = j + 16
	F = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(F) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(F)
	k = h & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+32))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if O == 0 {
		goto b
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(P)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if Q == 1 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[9])))
	m.StepsLeft = d - 1
	Fn3508(m, V, h, X)
	a = m.M
	d = m.StepsLeft
b:
	s = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(x))) = s
	if uint64(s) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if y != j {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(g) < uint32(f) {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = Z + f
	if uint32(A) < uint32(g) {
		goto c
	}
	o = 1
	p = A
m:
	if uint32(g) < uint32(f) {
		goto n
	}
	q = f
o:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	if uint32(o) < uint32(p) {
		goto p
	}
	B = o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B - q
r:
	r = 1
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	C = r
	goto g
h:
	t = base.I32_wrap_i64(D)
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if S != U {
		goto b
	}
	goto k
s:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto r
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ab != 0 {
		goto a
	}
	if y != 0 {
		goto t
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ad) < uint32(ae) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, c, 21)
	a = m.M
	d = m.StepsLeft
	goto a
l:
	z = 1
	if uint32(z) < uint32(f) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = z
	p = Y + f
	goto m
n:
	q = g
	goto o
p:
	B = p
	goto q
t:
	m.StepsLeft = d - 1
	ac = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if ac == 0 {
		goto s
	}
	goto e
	goto e
}
func Fn11036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c uint32
	a := m.StepsLeft
	b := m.M
	var s, S, T, e, G, U, d, V, W, j, X, f, H, Y, t, Z int32
	var aa, u, ab, I, ac, ad, ae, af, ag, o, v, k, w, p, ah, ai int32
	var J, x, q, l, K, L, n, r, y, N, z, aj, ak, al, O, g int32
	var h, am, i, P, an, A, ao, ap, B, aq, Q, ar, as, at, R, C int32
	var D, au, av, aw, ax, E, F, ay, az int32
	_, _, _, _, _, _, _, _, _, _ = W, Z, ab, ad, al, ao, aq, as, aw, az
	s = 0
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	if S == s {
		goto g
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ax != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return 0
g:
	T = m.G0
	e = T - 16
	m.G0 = e
	G = 0
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = G
	U = 32
	d = l0 + U
	V = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(l0)+32)), base.Ui32(G), base.Ui32(int32(1))))
	if V != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	v = 0
	if base.B2i32(l2 == v)|base.B2i32(o == v) != 0 {
		n = o
		r = s
		y = base.B2i32(o != v)
		goto c
	}
	k = o
	w = l2
	p = s
l:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(k)+8)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	if ah != 0 {
		goto m
	}
	if p != 0 {
		goto n
	}
	J = k
o:
	x = w - 1
	q = J
p:
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	K = 0
	L = base.B2i32(l != K)
	if x == K {
		n = l
		r = q
		y = L
		goto c
	}
	if l != 0 {
		k = l
		w = x
		p = q
		goto l
	}
	n = l
	r = q
	y = L
c:
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n
s:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	aj = 0
	ak = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(z), base.Ui32(aj)))
	if z != ak {
		goto s
	}
	if z == 2 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if O != 0 {
		goto v
	}
w:
	if r == 0 {
		goto d
	}
	C = r + 12
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	au = 0
	av = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(C))), base.Ui32(D), base.Ui32(au)))
	if D != av {
		goto x
	}
	if D != 2 {
		goto d
	}
	aw = base.AtomicNotify(m, C, int32(0), int32(1))
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
j:
	W = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(int32(1)), base.Ui32(int32(2))))
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 2
	X = m.G0
	f = X - 16
	m.G0 = f
	H = -100
z:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(d)))
	if Y != j {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = t
	Z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(f)+12)), base.Ui32(t), base.Ui32(t)))
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	if aa != j {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = u
	ab = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(f)+12)), base.Ui32(u), base.Ui32(u)))
	I = H + 2
	if I != 0 {
		H = I
		goto z
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if j == ac {
		goto e
	}
a:
	m.G0 = f + 16
	af = 0
	ag = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(af), base.Ui32(int32(2))))
	if ag != 0 {
		goto y
	}
	goto k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&3 == 0 {
		goto A
	}
B:
	ae = *(*int32)(unsafe.Add(b, uint32(d)))
	if ae == j {
		goto e
	}
	goto a
A:
	ad = base.AtomicWait32(m, d, int32(0), j, int64(-1))
	goto B
m:
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = e + 12
	ai = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = ai + 1
	x = w
	q = p
	goto p
n:
	J = p
	goto o
q:
	N = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if N != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = 0
	goto r
C:
	*(*int32)(unsafe.Add(b, uint32(N))) = 0
	goto D
t:
	al = base.AtomicNotify(m, d, int32(0), int32(1))
	goto u
v:
	g = O
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = e + 12
	am = m.G0
	i = am - 16
	m.G0 = i
	P = -100
F:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(h)))
	if an != g {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = A
	ao = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(i)+12)), base.Ui32(A), base.Ui32(A)))
	ap = *(*int32)(unsafe.Add(b, uint32(h)))
	if ap != g {
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = B
	aq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(i)+12)), base.Ui32(B), base.Ui32(B)))
	Q = P + 2
	if Q != 0 {
		P = Q
		goto F
	}
	ar = *(*int32)(unsafe.Add(b, uint32(h)))
	if g == ar {
		goto f
	}
b:
	m.G0 = i + 16
	R = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if R != 0 {
		g = R
		goto E
	}
	goto w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h&3 == 0 {
		goto G
	}
H:
	at = *(*int32)(unsafe.Add(b, uint32(h)))
	if at == g {
		goto f
	}
	goto b
G:
	as = base.AtomicWait32(m, h, int32(0), g, int64(-1))
	goto H
h:
	E = l0 + 8
I:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	ay = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(E))), base.Ui32(F), base.Ui32(F+1)))
	if F != ay {
		goto I
	}
	az = base.AtomicNotify(m, E, int32(0), l1)
	goto i
}
func Fn11042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, l, z, A, B, n, o, C, d, D, p, L, e, q, E int32
	var f, g, h, F, r, c, N, G, O, P, s, Q, H, R, S, T int32
	var U, V, W, X, i, t, Y, u, I, Z, J, v, aa, w, ab, ac int32
	var ad, ae, af, ag, ah, ai, j, x, K int32
	k = 1
	if l1 != k {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != l6 {
		goto m
	}
	o = k
	C = l0 + 4
n:
	d = o << (uint(l2) % 32)
	m.StepsLeft = b - 1
	D = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		u = D
		I = l6
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto o
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(L)
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	m.StepsLeft = b
	return 1
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 == 0 {
		goto q
	}
	w = v & -2
	ab = *(*int32)(unsafe.Add(a, uint32(w)+112))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+968))
	if af != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ab+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = Z << (uint(l2) % 32)
	if J != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return 1
o:
	s = p & -2
	Q = *(*int32)(unsafe.Add(a, uint32(s)+112))
	H = 0
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+968))
	if U != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, Q+832)
	a = m.M
	b = m.StepsLeft
	switch H {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 != 0 {
		goto z
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(P)
	goto a
e:
	h = g << (uint(l2) % 32)
	m.StepsLeft = b - 1
	F = Fn1064(m, f, h)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	K = F
	goto i
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		f = n
		g = k
		goto e
	}
	if uint32(l5) < uint32(e) {
		goto d
	}
	q = 1
	E = e << (uint(l4) % 32)
	f = n
	g = e<<(uint(q)%32) | base.B2i32(uint32(l3) < uint32(q<<(uint(0-base.I32_clz(E-q))%32)-E))
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = y + l1
	if base.B2i32(uint32(l) < uint32(y))|base.B2i32(uint32(l5) < uint32(l)) != 0 {
		goto d
	}
	z = (0 - base.I32_clz(l<<(uint(l2)%32)-1)) & 31
	if uint32(z) <= uint32(l7) {
		goto d
	}
	A = int32(uint32(int32(1)<<(uint(z)%32)) >> (uint(l2) % 32))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != l6 {
		f = B
		g = A
		goto e
	}
	o = A
	C = l0 + 4
	goto n
z:
	c = r & -2
	if c != 0 {
		goto A
	}
B:
	goto a
A:
	N = *(*int32)(unsafe.Add(a, uint32(c)+160))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = N + G
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = O - G
	goto B
C:
	if t == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	u = t
	I = Y
	goto h
j:
	goto C
c:
	t = 0
	goto j
f:
	if i != 0 {
		t = i
		goto j
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	m.StepsLeft = b - 1
	X = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	i = X
	goto f
y:
	m.StepsLeft = b - 1
	W = Fn1064(m, H, d)
	a = m.M
	b = m.StepsLeft
	i = W
	goto f
x:
	m.StepsLeft = b - 1
	V = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	i = V
	goto f
u:
	base.MemoryCopy(m, u, I, J)
	goto v
q:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(aa)
	goto a
D:
	if x != 0 {
		K = x
		goto i
	}
	goto a
k:
	goto D
b:
	x = 0
	goto k
g:
	if j != 0 {
		x = j
		goto k
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	m.StepsLeft = b - 1
	ai = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	j = ai
	goto g
t:
	m.StepsLeft = b - 1
	ah = Fn1064(m, f, h)
	a = m.M
	b = m.StepsLeft
	j = ah
	goto g
s:
	m.StepsLeft = b - 1
	ag = Fn1063(m, h, 1)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto g
}
func Fn11069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, k, p, B, C, D, E, F, e, q, G, r, H, I, J int32
	var K, L, N, c, l, O, s, P, t, u, Q, R, v, w, S, T int32
	var g, d, x, U, V, W, y, z, X, Y, Z, aa, f, n, o int32
	var j, ab, i, ac int64
	A = m.G0
	h = A - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 25361976 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if D&48 != 0 {
		i = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H != 25437567 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if N != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		g = c
		goto b
	}
	s = l - -64
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(P)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if Q != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if R == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(T)>>(uint(w)%32))&v == S {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25361976 {
		n = d
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = ab
d:
	y = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(l2+n)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	o = 1
	goto e
g:
	n = k
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
o:
	x = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, x, 1)
	a = m.M
	b = m.StepsLeft
	o = x
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	o = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
}
func Fn11165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, e, c, A, k, l, n, f, o, t, u, v, w, B, d int32
	var p, x, j, y, q, r, s, g, h int32
	_ = A
	z = m.G0
	i = z - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = base.B2i32(2 < uint32(c))
	if 2 < uint32(c) {
		goto d
	}
	k = c
e:
	if uint32(k) <= uint32(l2) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = i + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	g = -2147483647
	h = s
	goto a
d:
	k = e
	goto e
f:
	if 2 < uint32(c) {
		goto g
	}
	l = 2
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 <= uint32(l2) {
		goto i
	}
	t = -2147483647
	if uint32(c) < 3 {
		q = t
		goto c
	}
	u = e << 2
	if u != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	v = l << 2
	if base.B2i32(uint32(v) < 2147483645)&base.B2i32(uint32(c) <= 1073741823) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = 8
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i + w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+w) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = c
	goto h
c:
	g = q
	h = e
	goto a
l:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	q = t
	goto c
m:
	if 2147483644 < uint32(f) {
		goto n
	}
	if 3 <= uint32(c) {
		goto o
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto p
	}
q:
	g = 4
	h = f
	goto a
i:
	if l2 == c {
		q = -2147483647
		goto c
	}
	f = l2 << 2
	o = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	g = o
	h = f
	goto a
j:
	base.MemoryCopy(m, l1, n, u)
	goto k
n:
	g = o
	h = f
	goto a
p:
	y = c << 2
	if y == 0 {
		r = j
		s = e
		goto b
	}
	base.MemoryCopy(m, j, l1, y)
	r = j
	s = e
	goto b
o:
	p = l << 2
	if base.B2i32(1073741823 < uint32(c))|base.B2i32(2147483645 <= uint32(p)) != 0 {
		g = o
		h = p
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn1064(m, n, f)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto q
	}
	r = x
	s = p
	goto b
}
