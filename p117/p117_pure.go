//go:build !arm64 && !amd64

package p117

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p116"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn245(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, l, f, n, g, h, i, j, c int32
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 717
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 21664052
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	m.StepsLeft = b - 1
	e = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if e == k {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 807
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 21664808
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == l {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 316
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 22679236
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	m.StepsLeft = b - 1
	g = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if g != n {
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = 19
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = 22688180
		h = 0
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
		i = 39
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
		j = 40
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(h)
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.StepsLeft = b
		return
	}
a:
	goto c
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, d, v, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, e, f, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, w, g, h, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, x, y, z, A, k, p, n int32
	var aL, B, aM, C, aN, aO, q, r, D, s, t, E, aP, F, G, aQ int32
	var i, H, aR, I, o, J, aS, j, l, K, L, aT, aU, N, aV, aW int32
	var aX, O, aY, aZ int32
	var a0 int64
	if uint32(l1) <= uint32(l3) {
		goto b
	}
	aQ = m.G0
	i = aQ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 97
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 21522060
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 21522364
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	aR = m.G0
	I = 16
	o = aR - I
	m.G0 = o
	J = i + 20
	a0 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = a0
	aS = m.G0
	j = aS - I
	m.G0 = j
	l = o + 4
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L&H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335264, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = int32(uint32(l1) >> 5)
	if u != 0 {
		goto d
	}
e:
	if l1&16 != 0 {
		goto f
	}
g:
	x = l1 & 15
	if x == 0 {
		goto a
	}
	y = l1 & 2147483632
	z = l1 & 3
	A = 0
	if 4 <= uint32(x) {
		goto h
	}
	r = A
i:
	D = 1
	s = l2 + (l1<<(uint(D)%32)&2147483616 + r<<(uint(D)%32))
	t = l0 + (r + y)
	E = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aP)
	F = 1
	G = E - F
	if G != 0 {
		s = s + 2
		t = t + F
		E = G
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	c = l0
	d = l2
	v = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(ae)
	e = c + 16
	f = d + 32
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(au)
	w = v - 1
	if w != 0 {
		c = c + 32
		d = d - -64
		v = w
		goto k
	}
	goto e
f:
	g = l0 + l1&2147483616
	h = l2 + l1<<1&2147483584
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(aK)
	goto g
h:
	k = l2 + l1&1073741808<<1
	p = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = p + (l0 + y)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aL)
	B = 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+B))) = uint16(aM)
	C = 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+B))))
	*(*uint16)(unsafe.Add(a, uint32(k+C))) = uint16(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+6))) = uint16(aO)
	q = p + C
	if l1&12 != q {
		k = k + 8
		p = q
		goto l
	}
	if z == 0 {
		goto a
	}
	r = q
	goto i
c:
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = int32(uint32(L) >> 1)
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335236, aU, aV, aW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, d, w, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, e, f, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, x, y, z, g, h, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, A, p, B, C, k int32
	var q, n, aN, D, aO, E, aP, aQ, r, s, F, t, u, G, aR, H int32
	var I, aS, i, J, aT, K, o, L, aU, j, l, N, O, aV, aW, P int32
	var aX, aY, aZ, Q, a0, a1 int32
	var a2 int64
	if uint32(l1) <= uint32(l3) {
		goto b
	}
	aS = m.G0
	i = aS - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 97
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 21522060
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 21522380
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	aT = m.G0
	K = 16
	o = aT - K
	m.G0 = o
	L = i + 20
	a2 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = a2
	aU = m.G0
	j = aU - K
	m.G0 = j
	l = o + 4
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O&J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335264, aZ, a0, a1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = int32(uint32(l1) >> 5)
	if v != 0 {
		goto d
	}
e:
	if l1&16 != 0 {
		goto f
	}
g:
	A = l1 & 15
	if A == 0 {
		goto a
	}
	p = l1 & 1073741808
	B = l1 & 3
	C = 0
	if 4 <= uint32(A) {
		goto h
	}
	s = C
i:
	F = 1
	t = l0 + (l1<<(uint(F)%32)&2147483616 + s<<(uint(F)%32))
	u = l2 + (s + p)
	G = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aR)
	H = 1
	I = G - H
	if I != 0 {
		t = t + 2
		u = u + H
		G = I
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	c = l0
	d = l2
	w = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ag)
	e = c + 32
	f = d + 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(aw)
	x = w - 1
	if x != 0 {
		c = c - -64
		d = d + 32
		w = x
		goto k
	}
	goto e
f:
	y = 4
	z = int32(uint32(l1)>>(uint(y)%32)) & 67108862
	g = l0 + z<<5
	h = l2 + z<<(uint(y)%32)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+30)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aM)
	goto g
h:
	k = l0 + p<<1
	q = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = q + (l2 + p)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aN)
	D = 2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+D))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(aO)
	E = 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+E))))
	*(*uint8)(unsafe.Add(a, uint32(n+D))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aQ)
	r = q + E
	if l1&12 != r {
		k = k + 8
		q = r
		goto l
	}
	if B == 0 {
		goto a
	}
	s = r
	goto i
c:
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = int32(uint32(O) >> 1)
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335236, aW, aX, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, G, H, p, d, I, c, J, q, g, r, s, t, u, v int32
	var K, L, N, i, O, w, x, y, f, z, P, A, B, e, j, k int32
	var l, Q, R, S, T, C, D, n, E, F int32
	_ = L
	o = l5
	h = l6
	G = 0
	H = m.G0
	p = 416
	d = H - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + p
	I = m.G0
	c = I - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(o)
	J = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	if h != 0 {
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(o)
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
	} else {
	}
	q = 16
	g = d + q
	r = d + 12
	s = c + q
	t = 8
	u = c + t
	v = l0 + t
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	L = Fn942(m, s, u, l4, K)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	O = m.G1
	w = O + 52
	x = *(*int32)(unsafe.Add(a, uint32(w)+92))
	if i != 0 {
		if i == -1 {
			y = 25948868
		} else {
			y = i
		}
		*(*int32)(unsafe.Add(a, uint32(w)+92)) = y
	} else {
	}
	if x == 25948868 {
		f = -1
	} else {
		f = x
	}
	m.StepsLeft = b - 1
	z = Fn961(m, g, c+4, (N-g)>>2, u)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		P = m.G1
		if f != 0 {
			if f == -1 {
				A = 25948868
			} else {
				A = f
			}
			*(*int32)(unsafe.Add(a, uint32(P+52)+92)) = A
		} else {
		}
	} else {
	}
	if z == -1 {
		m.StepsLeft = b - 1
		Fn11063(m, 8526628, 8627439)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = g + z<<2
		m.G0 = c + 128
		B = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if g == B {
			F = l1
		} else {
			e = l1
			j = d + 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if e != 0 {
					k = *(*int32)(unsafe.Add(a, uint32(j)))
					l = *(*int32)(unsafe.Add(a, uint32(e)+24))
					Q = *(*int32)(unsafe.Add(a, uint32(e)+28))
					if l == Q {
						R = *(*int32)(unsafe.Add(a, uint32(e)))
						S = *(*int32)(unsafe.Add(a, uint32(R)+52))
						m.StepsLeft = b - 1
						T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, k)
						a = m.M
						b = m.StepsLeft
						C = T
					} else {
						*(*int32)(unsafe.Add(a, uint32(l))) = k
						*(*int32)(unsafe.Add(a, uint32(e)+24)) = l + 4
						C = k
					}
					if C != -1 {
						D = e
					} else {
						D = 0
					}
					n = D
				} else {
					n = 0
				}
				E = j + 4
				if E != B {
					e = n
					j = E
					continue
				}
				break
				break
			}
			F = n
		}
		m.G0 = d + 416
		m.StepsLeft = b
		return F
	}
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	i := m.StepsLeft
	c := m.M
	var n, d, a, b, r, s, o, p, q, t, u, v, j, k, w, x int32
	var y, z, h, l, e, f, g int32
	n = 0
	if uint32(l3) <= uint32(l2) {
		e = n
		f = l2
		g = l5
		goto a
	}
	d = l2
	a = l5
c:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	b = *(*int32)(unsafe.Add(c, uint32(d)))
	if 1114111 < uint32(b) {
		goto d
	}
	if b&-2048 == 55296 {
		goto e
	}
	if uint32(b) <= 127 {
		goto f
	}
	if uint32(b) <= 2047 {
		goto g
	}
	o = l6 - a
	if uint32(b) <= 65535 {
		goto h
	}
	if o < 4 {
		goto i
	}
	j = 63
	k = 128
	w = b&j | k
	*(*uint8)(unsafe.Add(c, uint32(a)+3)) = uint8(w)
	x = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(x)
	y = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(y)
	z = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(z)
	h = a + 4
b:
	l = d + 4
	if uint32(l) < uint32(l3) {
		d = l
		a = h
		goto c
	}
	e = n
	f = l
	g = h
a:
	*(*int32)(unsafe.Add(c, uint32(l7))) = g
	*(*int32)(unsafe.Add(c, uint32(l4))) = f
	m.StepsLeft = i
	return e
d:
	e = 2
	f = d
	g = a
	goto a
e:
	e = 2
	f = d
	g = a
	goto a
f:
	if !(l6-a <= 0) {
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(b)
		h = a + 1
		goto b
	}
	e = 1
	f = d
	g = a
	goto a
g:
	if !(l6-a < 2) {
		r = b&63 | 128
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(r)
		s = int32(uint32(b)>>6) | 192
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(s)
		h = a + 2
		goto b
	}
	e = 1
	f = d
	g = a
	goto a
h:
	if !(o < 3) {
		p = 63
		q = 128
		t = b&p | q
		*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(t)
		u = int32(uint32(b)>>12) | 224
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(u)
		v = int32(uint32(b)>>6)&p | q
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(v)
		h = a + 3
		goto b
	}
	e = 1
	f = d
	g = a
	goto a
i:
	e = 1
	f = d
	g = a
	goto a
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var n uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, o, w, d, P, x, Q, R, i, S, T, U, f, g, p, y int32
	var j, c, z, q, r, s, A, B, C, t, D, u, k, V, E, F int32
	var W, G, H, X, h, e, I, Y, Z, l, aa, ab, ac, J, v, K int32
	var L, N int32
	_, _ = T, ab
	O = m.G0
	o = O - 16
	m.G0 = o
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = l3
	m.StepsLeft = a - 1
	Fn924(m)
	b = m.M
	a = m.StepsLeft
	w = l0 - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = w + 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if P == 47 {
		w = d
		goto f
	}
	m.StepsLeft = a - 1
	Fn1029(m, 25948556)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	if x == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, _consts[1]))
	f = 0
	g = -1
	p = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = U + p<<3
	j = *(*int32)(unsafe.Add(b, uint32(y-8)))
	m.StepsLeft = a - 1
	c = Fn1018(m, j)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(g != -1)&base.B2i32(uint32(c) <= uint32(f)) != 0 {
		h = f
		e = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(c == 0)&base.B2i32(z != 47) != 0 {
		goto b
	}
	q = 0
	if c == q {
		u = q
		goto c
	}
	r = d
	s = j
	A = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if B == C {
		goto j
	}
	u = B - C
c:
	if u != 0 {
		h = f
		e = g
		goto a
	}
	if c != 0 {
		goto k
	}
	G = z
l:
	H = G & 255
	if H == 47 {
		goto b
	}
	if H != 0 {
		h = f
		e = g
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	X = *(*int32)(unsafe.Add(b, uint32(y-4)))
	h = c
	e = X
a:
	I = p - 1
	if I != 0 {
		f = h
		g = e
		p = I
		goto h
	}
	Y = 25948556
	Z = *(*int32)(unsafe.Add(b, _consts[2]))
	if 0 <= Z {
		goto d
	}
m:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, _consts[2]))
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(l), base.Ui32(l+2147483647)))
	if l != aa {
		goto m
	}
	if l == -2147483647 {
		goto d
	}
	ab = base.AtomicNotify(m, Y, int32(0), int32(1))
d:
	if e != -1 {
		goto n
	}
o:
	ac = m.G1
	*(*int32)(unsafe.Add(b, uint32(ac+40))) = 44
	N = -1
p:
	m.G0 = o + 16
	m.StepsLeft = a
	return N
n:
	J = h + d - 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = J + 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if K == 47 {
		J = v
		goto q
	}
	if K != 0 {
		goto r
	}
	L = 8582255
s:
	*(*int32)(unsafe.Add(b, uint32(l2))) = L
	N = e
	goto p
g:
	Q = 25948556
	R = *(*int32)(unsafe.Add(b, _consts[2]))
	if 0 <= R {
		goto e
	}
t:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(i), base.Ui32(i+2147483647)))
	if i != S {
		goto t
	}
	if i == -2147483647 {
		goto e
	}
	T = base.AtomicNotify(m, Q, int32(0), int32(1))
e:
	goto o
j:
	t = 1
	D = A - t
	if D != 0 {
		r = r + t
		s = s + t
		A = D
		goto i
	}
	u = q
	goto c
k:
	k = c
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k+(j-1)))))
	if V != 47 {
		F = k
		goto v
	}
	E = k - 1
	if E != 0 {
		k = E
		goto u
	}
	F = 0
v:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(d+F))))
	G = W
	goto l
r:
	L = v
	goto s
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, L, y, i, r, j, N, z, k, s, l, O, t, n, u, o int32
	var P, A, B, b, c, g, C, Q, p, v, R, D, E, F, G, w int32
	var H, x, e, f, q, I, S, J, K int32
	h = 0
	if base.B2i32(l0&3 == h)|base.B2i32(l2 == h) == h {
		goto d
	}
	b = l0
	c = l2
	g = base.B2i32(l2 != h)
b:
	if g == 0 {
		goto c
	}
	C = l1 & 255
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if base.B2i32(C == Q)|base.B2i32(uint32(c) < 4) == 0 {
		goto e
	}
	H = b
	x = c
f:
	if x == 0 {
		goto c
	}
	e = H
	f = x
a:
	q = e
	I = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(q))))
	if l1&255 == S {
		goto h
	}
	J = 1
	K = I - J
	if K != 0 {
		q = q + J
		I = K
		goto g
	}
c:
	m.StepsLeft = a
	return 0
d:
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if L == l1&255 {
		goto i
	}
	y = 1
	i = l2 - y
	r = 0
	j = l0 + y
	if base.B2i32(j&3 == r)|base.B2i32(i == r) != 0 {
		b = j
		c = i
		g = base.B2i32(i != r)
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if N == l1&255 {
		e = j
		f = i
		goto a
	}
	z = 2
	k = l2 - z
	s = 0
	l = l0 + z
	if base.B2i32(l&3 == s)|base.B2i32(k == s) != 0 {
		b = l
		c = k
		g = base.B2i32(k != s)
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if O == l1&255 {
		e = l
		f = k
		goto a
	}
	t = 3
	n = l2 - t
	u = 0
	o = l0 + t
	if base.B2i32(o&t == u)|base.B2i32(n == u) != 0 {
		b = o
		c = n
		g = base.B2i32(n != u)
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if P == l1&255 {
		e = o
		f = n
		goto a
	}
	A = 4
	B = l2 - A
	b = l0 + A
	c = B
	g = base.B2i32(B != 0)
	goto b
i:
	e = l0
	f = l2
	goto a
e:
	p = b
	v = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(d, uint32(p)))
	D = R ^ C*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		e = p
		f = v
		goto a
	}
	F = 4
	G = p + F
	w = v - F
	if 3 < uint32(w) {
		p = G
		v = w
		goto j
	}
	H = G
	x = w
	goto f
h:
	m.StepsLeft = a
	return q
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, B, e, q, f, r, s, g, t, c, i, u, j, v, w int32
	var x, k, l, y, n, z, h, A, d int32
	o = l1 & 255
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn1018(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B + l0
a:
	m.StepsLeft = a
	return d
b:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	u = -2139062144
	if (16843008-i|i)&u != u {
		n = c
		goto c
	}
	j = c
	v = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v ^ o*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		n = j
		goto c
	}
	k = j + 4
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	y = -2139062144
	if (16843008-l|l)&y == y {
		j = k
		v = l
		goto e
	}
	n = k
c:
	z = n - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = z + 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if A == 0 {
		d = h
		goto a
	}
	if A != l1&255 {
		z = h
		goto f
	}
	d = h
	goto a
g:
	e = l0 + 1
	if e&3 == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(q == 0)|base.B2i32(q == l1&255) != 0 {
		d = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(r == 0)|base.B2i32(r == l1&255) != 0 {
		d = f
		goto a
	}
	s = 3
	g = l0 + s
	if g&s == 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(t == 0)|base.B2i32(t == l1&255) != 0 {
		d = g
		goto a
	}
	c = l0 + 4
	goto b
d:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if p == 0 {
		goto k
	}
	if p != l1&255 {
		goto g
	}
	m.StepsLeft = a
	return l0
k:
	m.StepsLeft = a
	return l0
h:
	c = e
	goto b
i:
	c = f
	goto b
j:
	c = g
	goto b
}
func Fn1016(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, r, s, G, i, t, H, f, g, I, j, J, K, L, N, O int32
	var P, Q, R, S, u, T, v, w, U, V, x, k, h, c, W, d int32
	var l, y, n, e, z, X, Y, A, o, p, q, B, Z, aa, ab, ac int32
	var ad, C int32
	var D, E int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = F - 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(l2) < uint32(s) {
		goto g
	}
	v = r
h:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	w = l2 << 3
	if w != 0 {
		goto i
	}
j:
	if l2 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if V != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = x
	h = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(E) < 18446743571198377984 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if c == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(x-16)))
	d = int32(uint32(W)>>21) + h
	l = l2 - h
	y = *(*int32)(unsafe.Add(a, uint32(c)+188))
	n = l0 | 1
	if y != n {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(d) < uint32(e) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = Y + e
	if uint32(A) < uint32(d) {
		goto c
	}
	o = d + l
	p = A
m:
	if uint32(d) < uint32(e) {
		goto n
	}
	q = e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	if uint32(o) < uint32(p) {
		goto p
	}
	B = o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B - q
r:
	m.StepsLeft = b
	return
g:
	G = m.G1
	i = l2 << 3
	t = s - l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int64)(unsafe.Add(a, uint32(H+i)))
	if uint64(D) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(D)
	g = f & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if J == 0 {
		goto a
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if L == 1 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, f, S)
	a = m.M
	b = m.StepsLeft
a:
	u = t - 1
	if u != 0 {
		i = i + 8
		t = u
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = T - 16
	goto h
t:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if O != P {
		goto a
	}
	goto u
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, U, l1, w)
	goto j
b:
	m.StepsLeft = b
	return
e:
	C = h + 1
	if l2 != C {
		k = k + 8
		h = C
		goto k
	}
	goto b
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if Z != 1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aa != 0 {
		goto d
	}
	if y != 0 {
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ac) < uint32(ad) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
d:
	goto r
l:
	z = d + l
	if uint32(z) < uint32(e) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = z
	p = X + e
	goto m
n:
	q = d
	goto o
p:
	B = p
	goto q
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	ab = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto w
	}
	goto f
	goto f
}
func Fn1203(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, D, r, E, s, t, F, G, n, H, u, I, e, i, v int32
	var f, j, J, o, K, L, N, O, P, Q, R, S, T, U, d, w int32
	var V, W, X, p, x, y, Y, Z, aa, ab, ac, g, h, ad, k, ae int32
	var z, af, ag, ah, ai, aj, ak, al, l, am, an, q, ao, ap int32
	var aq, A, B int64
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(D-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(r+24))))
	if aq == 1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G != 0 {
		goto h
	}
	n = 8637704
i:
	m.StepsLeft = c - 1
	H = Fn1394(m, l0, n)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		q = 0
		goto e
	}
	u = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	A = *(*int64)(unsafe.Add(a, uint32(I+16)))
	if A&-4294967296 == -523986010112 {
		goto j
	}
	g = base.I32_wrap_i64(A)
b:
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	k = 0
	if h == k {
		l = k
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	z = b + 40
	m.StepsLeft = c - 1
	af = Fn1395(m, l0, 1, n, z)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	ai = Fn1173(m, l0, b+16, z)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ai == 0 {
		l = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(al-16))) = -523986010112
	l = 1
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	q = l
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.G0 = b + 48
	m.StepsLeft = c
	return q
g:
	t = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 808, t, 1)
	a = m.M
	c = m.StepsLeft
	q = t
	goto e
h:
	n = F
	goto i
l:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c - 1
	e = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = i + 16
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(B) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(B)
	j = f & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if N == 1 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, S, f, U)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(e) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if d == 0 {
		g = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if w != i {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch V {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Y != 1 {
		g = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if Z != 0 {
		g = e
		goto b
	}
	if w != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = i
	ab = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ab) < uint32(ac) {
		g = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	h = e
	goto c
m:
	h = 0
	goto c
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto a
	}
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	x = 1
	if uint32(p) <= uint32(x) {
		goto u
	}
	y = p
v:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = y
	h = e
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+196))
	p = X
	goto f
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+196))
	p = W + 1
	goto f
u:
	y = x
	goto v
s:
	m.StepsLeft = c - 1
	aa = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto l
	}
	goto t
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	l = k
	goto d
}
func Fn1223(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, g, h, i, j, k, r, d, s, l, t, u, v int32
	var e, w, x, y, z int32
	var f, A, n, B int64
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(p-8)))
	if f&-4294967296 != -493921239040 {
		A = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)+16)))
		n = A
	} else {
		n = f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 12
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		i = g
	} else {
		i = 8637704
	}
	if uint32(h) <= 1 {
		j = 8637704
	} else {
		j = g + 8
	}
	m.StepsLeft = c - 1
	k = Fn7691(m, l0, i, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = 0
	if k == d {
		e = d
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25531660
		B = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B | -493921239040
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
		m.StepsLeft = c - 1
		l = Fn7697(m, l0, b+8, b+40)
		a = m.M
		c = m.StepsLeft
		t = *(*int32)(unsafe.Add(a, uint32(b)+28))
		u = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if l == 0 {
			e = d
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(v-16))) = base.I64_extend_i32_u(l) | -489626271744
			e = 1
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 48
	m.StepsLeft = c
	return e
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, p, f, d, J, K, i, q, j, L, N, r, O, P, Q, R int32
	var S, s, T, t, U, V, W, u, X, c, Y, v, w, Z, aa, x int32
	var k, y, ab, z, ac, ad, ae, af, e, A, B, l int32
	var n, C, h, D, E, F, G, g, H, o int64
	I = m.G0
	p = 16
	f = I - p
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + p
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto e
	}
	d = base.I32_wrap_i64(n)
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	q = 0
	if base.B2i32(base.B2i32(i == 25358440)|base.B2i32(i == 25358528) == q)&base.B2i32(i != 25358416) == q {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if V&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn5044(m, l0, 498, 523, f+4)
	a = m.M
	b = m.StepsLeft
	l = W
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
g:
	l = 0
	goto f
e:
	u = f + 4
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 16
	H = *(*int64)(unsafe.Add(a, uint32(v)))
	if H&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, v, 25355324)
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
	goto g
i:
	C = *(*int64)(unsafe.Add(a, uint32(d+32)))
	j = base.I32_wrap_i64(C)
	if j == 0 {
		goto l
	}
	if j < 0 {
		goto m
	}
	G = C&4294967295 | -541165879296
n:
	g = G
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	l = 1
	goto f
l:
	h = -541165879296
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L-16))))
	if N&8 != 0 {
		g = h
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if D&-4294967296 == -515396075520 {
		g = h
		goto b
	}
	r = base.I32_wrap_i64(D)
	if r == 0 {
		g = h
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(r+40)))
	if E&8 != 0 {
		goto h
	}
	if E&16 == 0 {
		g = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if O != 0 {
		g = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if P != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if Q == 0 {
		g = h
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R-16))))
	if S&8 != 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if F&-4294967296 == -515396075520 {
		goto d
	}
	s = base.I32_wrap_i64(F)
	if s == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s+40))))
	if T&8 != 0 {
		t = 602
		goto o
	}
d:
	t = 605
o:
	m.StepsLeft = b - 1
	Fn1069(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	goto g
m:
	G = base.I64_reinterpret_f64(base.F64_convert_i32_u(j))
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	y = Fn5683(m, l0, w, c+28)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	if A == B {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	w = base.I32_wrap_i64(H)
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(x == 25515568)|base.B2i32(x == 25515592) != 0 {
		goto p
	}
	goto k
q:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	o = *(*int64)(unsafe.Add(a, uint32(ab-8)))
	if 18446743528248705024 <= uint64(o) {
		goto s
	}
	z = 0
t:
	switch z {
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
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = y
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
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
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
	z = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
}
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, d, x, y, z, l, A, B, C, e, D, E, F, G, H int32
	var n, o, p, q, f, g, r, I, J, K, L, s, N, O, h, i int32
	var P, Q, t, j, R, S, T int32
	var u, U, k, v int64
	_, _, _ = B, E, R
	w = m.G0
	b = w - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto c
	}
d:
	u = -515396075520
	n = l2 + 16
	if l1 != 0 {
		goto e
	}
	o = 8637704
f:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	if U<<32 == -498216206336 {
		goto g
	}
	v = u
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	t = 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto j
	}
k:
	m.G0 = b + 32
	m.StepsLeft = c
	return t
c:
	x = 8398765
	y = 8397921
	z = b + 24
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(A) <= uint32(l) {
		goto l
	}
m:
	B = 4
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = C + l*40
	D = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(x))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(y))
	E = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(z))
	F = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(F))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(D))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	H = G + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(H))
	goto d
l:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	t = 0
	goto i
o:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto a
e:
	o = n
	goto f
g:
	if l1 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = 12
	f = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 25358736 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if K&48 != 0 {
		h = g
		i = f
		k = u
		goto b
	}
	m.StepsLeft = c - 1
	L = Fn5065(m, l0, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 2 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = O
	i = N
	k = base.I64_extend_i32_u(base.B2i32(s == 0)) | -515396075520
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	v = k
	goto h
p:
	h = g
	i = f
	k = -515396075519
	goto b
j:
	R = 8
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	T = S - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(T))
	goto k
}
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, g, h, r, i int32
	var e, j, k int64
	var s, c, l, d, n, o, p float64
	q = m.G0
	f = q - 16
	m.G0 = f
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	j = e & -4294967296
	if j == -541165879296 {
		goto f
	}
	if uint64(e) < 18446743528248705024 {
		goto g
	}
	if j != -489626271744 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(e))))
	if g&2048 == 0 {
		goto c
	}
	d = base.F64_convert_i32_u(int32(uint32(g) >> 16))
a:
	n = base.F64_convert_i64_u(l3 - l4)
	if base.F64_gt(d, n) != 0 {
		goto h
	}
	o = d
i:
	if base.F64_lt(d, float64(0)) != 0 {
		goto j
	}
	p = o
k:
	k = base.I64_trunc_sat_f64_u(p)
	*(*int64)(unsafe.Add(b, uint32(l6))) = k
	if uint64(l3+base.I64_extend_i32_u(l5)-k) < 9007199254740992 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11038(m, l0, 595, 0, 1)
	b = m.M
	a = m.StepsLeft
l:
	i = 0
m:
	m.G0 = f + 16
	m.StepsLeft = a
	return i
b:
	i = 1
	goto m
d:
	*(*int64)(unsafe.Add(b, uint32(l6))) = 0
	goto b
e:
	*(*int64)(unsafe.Add(b, uint32(l6))) = l3 - l4
	goto b
f:
	d = base.F64_convert_i32_s(base.I32_wrap_i64(e))
	goto a
g:
	c = base.F64_reinterpret_i64(e)
n:
	if base.F64_eq(c, float64(0)) != 0 {
		d = float64(0)
		goto a
	}
	if base.F64_eq(c, c) != 0 {
		goto o
	}
	l = float64(0)
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		d = l
		goto a
	}
	d = base.F64_add(base.F64_trunc(c), float64(0))
	goto a
c:
	h = 8
	m.StepsLeft = a - 1
	r = Fn1672(m, l0, l1+h, f+h)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto l
	}
	s = *(*float64)(unsafe.Add(b, uint32(f)+8))
	c = s
	goto n
o:
	l = c
	goto p
h:
	o = n
	goto i
j:
	p = float64(0)
	goto k
}
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, D, r, E, s, t, F, G, n, H, u, I, e, i, v int32
	var f, j, J, o, K, L, N, O, P, Q, R, S, T, U, d, w int32
	var V, W, X, p, x, y, Y, Z, aa, ab, ac, g, h, ad, ae, k int32
	var z, af, ag, ah, ai, aj, ak, al, l, am, an, q, ao, ap int32
	var aq, A, B int64
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(D-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(r+24))))
	if aq == 1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G != 0 {
		goto h
	}
	n = 8637704
i:
	m.StepsLeft = c - 1
	H = Fn1394(m, l0, n)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		q = 0
		goto e
	}
	u = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	A = *(*int64)(unsafe.Add(a, uint32(I+16)))
	if A&-4294967296 == -523986010112 {
		goto j
	}
	g = base.I32_wrap_i64(A)
b:
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	if h == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	k = 0
	z = b + 40
	m.StepsLeft = c - 1
	af = Fn1395(m, l0, k, n, z)
	a = m.M
	c = m.StepsLeft
	if af == k {
		goto l
	}
	m.StepsLeft = c - 1
	ai = Fn1173(m, l0, b+16, z)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ai == 0 {
		l = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(al-16))) = -523986010112
	l = 1
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	q = l
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.G0 = b + 48
	m.StepsLeft = c
	return q
g:
	t = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 808, t, 1)
	a = m.M
	c = m.StepsLeft
	q = t
	goto e
h:
	n = F
	goto i
m:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c - 1
	e = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = i + 16
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(B) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(B)
	j = f & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if N == 1 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, S, f, U)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(e) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if d == 0 {
		g = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if w != i {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch V {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Y != 1 {
		g = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if Z != 0 {
		g = e
		goto b
	}
	if w != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = i
	ab = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ab) < uint32(ac) {
		g = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	h = e
	goto c
n:
	h = 0
	goto c
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto a
	}
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	x = 1
	if uint32(p) <= uint32(x) {
		goto v
	}
	y = p
w:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = y
	h = e
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)+196))
	p = X
	goto f
s:
	W = *(*int32)(unsafe.Add(a, uint32(d)+196))
	p = W + 1
	goto f
v:
	y = x
	goto w
t:
	m.StepsLeft = c - 1
	aa = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto m
	}
	goto u
k:
	l = 0
	goto d
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	l = k
	goto d
}
func Fn1432(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, h, n, x, ac, e, d, i, y, o, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, z, p, A, f, am, an, c, ao, g, B, q, C, j int32
	var D, E, F, G, r, H, I, J, ap, K, L, N, O, P, s, t int32
	var u, Q, aq, R, S, T, v, w, U, ar, as, V, W, at, au, k int32
	var av, X, aw, l, Y, ax, Z, aa, ay, az, aA, aB, aC int32
	_, _, _ = av, aB, aC
	ab = m.G0
	h = ab - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto d
	}
	l = n
e:
	Y = 0
	if base.B2i32(l == Y)|base.B2i32(l == l0+16) == Y {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	ac = m.G1
	e = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto a
	}
	i = d & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto i
	}
	f = y
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if an == e {
		goto k
	}
	c = f + 128
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = -2
	q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	C = q * -480352335
	if uint32(C) <= 1 {
		goto l
	}
	j = C & B
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(uint32(j) >> (uint(D) % 32))
	F = E << 2
	G = g + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	if r == 0 {
		goto a
	}
	H = 32 - D
	if g != 0 {
		goto n
	}
	I = 0
o:
	J = g + I<<2
	if j == r&-2 {
		goto p
	}
q:
	K = -1
	L = int32(int64(K<<(uint(H)%32)) ^ int64(K))
	N = L & (E + 1)
	O = g + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto a
	}
	s = 2
	t = P
	u = N
	Q = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == t&-2 {
		goto s
	}
t:
	R = (s + u) & L
	S = g + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		s = s + 1
		t = T
		u = R
		Q = S
		goto r
	}
a:
	X = e + 4
	if uint32(X) < uint32(n+x<<2) {
		e = X
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = aw
	goto e
i:
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ad == 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		p = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if af == 1 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, d, al)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 0 {
		goto a
	}
	p = z
b:
	A = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if A == 0 {
		goto a
	}
	f = A
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ah != ai {
		p = d
		goto b
	}
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
l:
	j = B
	goto m
n:
	I = int32(1) << (uint(H) % 32)
	goto o
c:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
x:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = as - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ap == q {
		v = r
		w = G
		goto c
	}
	goto q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(J+u<<2)))
	if aq == q {
		v = t
		w = Q
		goto c
	}
	goto t
w:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar + U
	goto x
y:
	k = V << (uint(32-at) % 32)
	goto z
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = ax << 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay+160)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if aA == 5 {
		goto A
	}
B:
	aC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32(Z)))
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto g
A:
	aB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+56)), base.Ui32(Z)))
	goto B
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var P, c, p, q, r, g, s, Q, R, t, u, S, h, v, f, w int32
	var x, i, j, y, z, T, A, B, C, D, E, k, F, l, n, G int32
	var H, I, J, U, K, L, N, o, O, d, e int32
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if P == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	q = 32 - p
	if c != 0 {
		goto e
	}
	r = 0
f:
	g = c + r<<2
	s = l2 & 7
	if s != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = 192
	if R&t == t {
		goto h
	}
	u = 20
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2+u)))
	h = S
b:
	v = h * -1640531527
	if uint32(v) <= 1 {
		goto j
	}
	f = v & -2
k:
	w = int32(uint32(f) >> (uint(p) % 32))
	x = w << 2
	i = g + x
	j = x + c
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		d = i
		e = j
		goto a
	}
	if f == y&-2 {
		goto l
	}
m:
	A = -1
	B = int32(int64(A<<(uint(q)%32)) ^ int64(A))
	C = B & (w + 1)
	D = C << 2
	E = g + D
	k = D + c
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == 0 {
		d = E
		e = k
		goto a
	}
	l = 2
	n = E
	G = F
	H = k
	I = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == G&-2 {
		goto o
	}
c:
	K = (l + I) & B
	L = K << 2
	N = g + L
	o = L + c
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != 0 {
		l = l + 1
		n = N
		G = O
		H = o
		I = K
		goto n
	}
	d = N
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
e:
	r = int32(1) << (uint(q) % 32)
	goto f
g:
	if s != 4 {
		h = l2 * -1640531527
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	h = Q
	goto b
h:
	u = 28
	goto i
j:
	f = -2
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(z&-8+z&7<<2)+4))
	if T == l2 {
		d = i
		e = j
		goto a
	}
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(J&-8+J&7<<2)+4))
	if U == l2 {
		d = n
		e = H
		goto a
	}
	goto c
	goto c
}
func Fn1673(m *base.Module, l0 float64) float64 {
	var f int64
	var d, a, e, h, i, j, g, k, l, n, o, b, p, c, q, r int32
	var s, t, u int32
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>48)) & 32768
	a = base.I32_wrap_i64(int64(uint64(f) >> 32))
	e = a & 2147483647
	if 2146435072 <= uint32(e) {
		if f&4503599627370495 == 0 {
			h = 0
		} else {
			h = int32(uint32(a)>>10)&511 | 512
		}
		b = d | h | 31744
	} else {
		if 1089470464 <= uint32(e) {
			b = d | 31744
		} else {
			i = base.I32_wrap_i64(f)
			if 1058013184 <= uint32(e) {
				j = int32(uint32(a) >> 10)
				b = (j|base.B2i32(a&511|i != 0))&int32(uint32(a)>>9)&1 + (j&2097151 - 1032192 | d)
			} else {
				if uint32(e) < 1046478848 {
					b = d
				} else {
					g = a&1048575 | 1048576
					k = int32(uint32(e) >> 20)
					l = 1018 - k
					n = int32(uint32(g) >> (uint(1019-k) % 32))
					o = -1
					b = int32(uint32(g)>>(uint(l)%32))&(n|base.B2i32(g&int32(int64(o<<(uint(l)%32))^int64(o))|i != 0))&1 + (d | n)
				}
			}
		}
	}
	p = b << 16 & -2147483648
	c = b & 32767
	if c != 0 {
		q = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(c)))%32)) | int64(p))
		if uint32(c) <= 1023 {
			r = base.I32_clz(c) - 21
			s = c << (uint(r) % 32)
			t = q - r<<20
		} else {
			s = c
			t = q
		}
		u = t + s<<10
	} else {
		u = p
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(u) << 32)
}
func Fn1744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, u, v, w, x, y, j, c, k, z, A, e, d, f int32
	var l, n, o, H, B, C, p, q, D, E, r, s, I, F, G, t int32
	g = 1
	if l1 != g {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 4 {
		p = g
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	if 268435455 < uint32(c) {
		goto g
	}
	k = 1
	z = 3
	A = c << (uint(z) % 32)
	e = c
	d = j
	f = c<<(uint(k)%32) | base.B2i32(uint32(z) < uint32(k<<(uint(0-base.I32_clz(A-k))%32)-A))
b:
	m.StepsLeft = a - 1
	l = Fn1061(m, f<<2)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
k:
	t = 1
c:
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	q = Fn1061(m, p<<2)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	goto k
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = l1 + h
	if base.B2i32(uint32(i) < uint32(h))|base.B2i32(268435455 < uint32(i)) != 0 {
		t = 0
		goto c
	}
	u = 0
	v = 2
	w = (u - base.I32_clz(i<<(uint(v)%32)-1)) & 31
	if uint32(w) < uint32(v) {
		t = u
		goto c
	}
	x = int32(uint32(int32(1)<<(uint(w)%32)) >> 2)
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y != 4 {
		e = h
		d = y
		f = x
		goto b
	}
	p = x
	goto a
f:
	e = 0
	d = j
	f = g
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	n = d
	o = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(o))) = H
	B = 4
	C = n + B
	if uint32(C) < uint32(d+e<<2) {
		n = C
		o = o + B
		goto n
	}
	goto j
l:
	m.StepsLeft = a
	return 0
m:
	E = 4
	r = E
	s = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(s))) = I
	F = 4
	G = r + F
	if uint32(G) < uint32(D<<2+E) {
		r = G
		s = s + F
		goto o
	}
	goto d
	goto d
}
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, u, v, w, x, y, j, c, k, z, e, d, f, l int32
	var n, o, A, B, p, q, C, D, r, s, E, F, t int32
	var G, H int64
	g = 1
	if l1 != g {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 8 {
		p = g
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	if 134217727 < uint32(c) {
		goto g
	}
	k = 1
	z = c << 4
	e = c
	d = j
	f = c<<(uint(k)%32) | base.B2i32(7 < uint32(k<<(uint(0-base.I32_clz(z-k))%32)-z))
b:
	m.StepsLeft = a - 1
	l = Fn1061(m, f<<3)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
k:
	t = 1
c:
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	q = Fn1061(m, p<<3)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	goto k
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = l1 + h
	if base.B2i32(uint32(i) < uint32(h))|base.B2i32(134217727 < uint32(i)) != 0 {
		t = 0
		goto c
	}
	u = 0
	v = 3
	w = (u - base.I32_clz(i<<(uint(v)%32)-1)) & 31
	if uint32(w) < uint32(v) {
		t = u
		goto c
	}
	x = int32(uint32(int32(1)<<(uint(w)%32)) >> 3)
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y != 8 {
		e = h
		d = y
		f = x
		goto b
	}
	p = x
	goto a
f:
	e = 0
	d = j
	f = g
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	n = d
	o = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(o))) = G
	A = 8
	B = n + A
	if uint32(B) < uint32(d+e<<3) {
		n = B
		o = o + A
		goto n
	}
	goto j
l:
	m.StepsLeft = a
	return 0
m:
	D = 8
	r = D
	s = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int64)(unsafe.Add(b, uint32(r)))
	*(*int64)(unsafe.Add(b, uint32(s))) = H
	E = 8
	F = r + E
	if uint32(F) < uint32(C<<3+D) {
		r = F
		s = s + E
		goto o
	}
	goto d
	goto d
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, f, u, d, v, l, w, n, g, o, x, y, h int32
	var z, i, p, j, A, k, q, B, e, C, D int32
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	f = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		d = 1
		v = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
		if v&d != 0 {
			l = 0
			w = m.G0
			n = 16
			g = w - n
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
			o = 1
			m.StepsLeft = c - 1
			x = Fn6547(m, l0, o, 681, o, l)
			a = m.M
			c = m.StepsLeft
			m.G0 = g + n
			if x != 0 {
				e = d
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
				if y < 2 {
					e = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
					h = l0 + 1104
					z = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
					if h == z {
						*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
						i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
						*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = i + 3936
						p = *(*int32)(unsafe.Add(a, uint32(i)+3940))
						*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = p
						*(*int32)(unsafe.Add(a, uint32(p))) = h
						*(*int32)(unsafe.Add(a, uint32(i)+3940)) = h
					} else {
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
					j = l0 + 1128
					A = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
					if j == A {
						*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
						k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
						*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
						q = *(*int32)(unsafe.Add(a, uint32(k)+3820))
						*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = q
						*(*int32)(unsafe.Add(a, uint32(q))) = j
						*(*int32)(unsafe.Add(a, uint32(k)+3820)) = j
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					e = d
				}
			}
		} else {
			m.StepsLeft = c - 1
			B = Fn1950(m, l0, b+12, l2, 2, 25355320)
			a = m.M
			c = m.StepsLeft
			e = B
		}
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		m.G0 = b + 16
		m.StepsLeft = c
		return e
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, n, P, aj, c, ak, al, am, an, ao, ap, aq, ar, Q, as, R int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, h, p, A, v int32
	var B, aF, q, C, aG, d, aH, r, D, aI, e, s, E, aJ, S, i int32
	var F, T, U, V, G, w, aK, aL, aM, x, H, aN, f, t, u, aO int32
	var W, aP, aQ, I, j, J, X, Y, Z, aa, y, ab, aR, ac, g, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, K int32
	var o, L, a1, k, l, ad, a2, ae int64
	var a3, af, N, a4, ag, O, z, ah float64
	_ = aR
	ai = m.G0
	n = ai - 16
	m.G0 = n
	if l1 == 0 {
		goto m
	}
	P = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(P)))
	if uint64(o) <= 18446743536838639615 {
		goto n
	}
	if o&-4294967296 == -489626271744 {
		goto o
	}
	aj = m.G0
	c = aj - 16
	m.G0 = c
	L = *(*int64)(unsafe.Add(a, uint32(P)))
	if L&-4294967296 == -498216206336 {
		goto p
	}
	k = L
q:
	l = k & -4294967296
	if l != -541165879296 {
		goto r
	}
	m.StepsLeft = b - 1
	ao = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	b = m.StepsLeft
	h = ao
b:
	m.G0 = c + 16
	p = h
s:
	A = 0
	if p == A {
		K = A
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v&2048 != 0 {
		goto t
	}
	if v&16 == 0 {
		goto u
	}
	q = p
	C = v
v:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if C&64 != 0 {
		goto w
	}
	d = aG
x:
	if C&1024 != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = d + aM<<1
	H = n + 8
	aN = m.G0
	f = aN - 48
	m.G0 = f
	if uint32(x) <= uint32(d) {
		j = d
		goto d
	}
	t = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(u) <= 127 {
		goto A
	}
	if u == 160 {
		goto h
	}
	W = 6
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(W)%32)))+uint32(_consts[5]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u&63|aP<<(uint(W)%32))+uint32(_consts[6]))))
	if aQ != 1 {
		j = t
		goto d
	}
h:
	I = t + 2
	if uint32(I) < uint32(x) {
		t = I
		goto z
	}
	j = I
d:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(J)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	X = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	Y = (x - j) >> 1
	m.StepsLeft = b - 1
	a4 = Fn10900(m, f+8, j, Y, f+X)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J < Z {
		goto B
	}
	if uint32(Y) < 8 {
		goto a
	}
	aa = 2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if y == 43 {
		goto C
	}
	ab = 0
D:
	aR = base.B2i32(y == 45)
	if y == 45 {
		goto E
	}
	ac = ab
F:
	g = j + ac
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if base.B2i32(aS != 73)|base.B2i32(uint32(x-g) < 16) != 0 {
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if aT != 110 {
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if aU != 102 {
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if aV != 105 {
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if aW != 110 {
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if aX != 105 {
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if aY != 116 {
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if aZ != 121 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = g + 16
	if y == 45 {
		goto G
	}
	ag = math.Float64frombits(uint64(0x7ff0000000000000))
H:
	O = ag
i:
	m.G0 = f + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a0 == d {
		goto j
	}
	z = O
I:
	if base.F64_eq(z, z) != 0 {
		ah = z
		goto J
	}
j:
	ah = math.Float64frombits(uint64(0x7ff8000000000000))
J:
	*(*float64)(unsafe.Add(a, uint32(l2))) = ah
c:
	K = 1
g:
	m.G0 = n + 16
	m.StepsLeft = b
	return K
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto c
n:
	if base.B2i32(o&9223372036854775807 != 0)|base.B2i32(18446743528248705023 < uint64(o)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	goto c
o:
	p = base.I32_wrap_i64(o)
	goto s
K:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+1300))
	h = aE
	goto b
L:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	h = 0
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	m.StepsLeft = b - 1
	al = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto L
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	k = a1
	goto q
M:
	if uint64(k) <= 18446743528248705023 {
		goto N
	}
	if l <= -493921239041 {
		goto O
	}
	if l != -493921239040 {
		goto P
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b - 1
	au = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	h = au
	goto b
r:
	if l != -489626271744 {
		goto M
	}
	h = base.I32_wrap_i64(k)
	goto b
N:
	m.StepsLeft = b - 1
	ap = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	b = m.StepsLeft
	h = ap
	goto b
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+2112))
	h = az
	goto b
O:
	if l == -532575944704 {
		goto K
	}
	if l != -515396075520 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	if base.I32_wrap_i64(k) != 0 {
		goto Q
	}
	Q = 544
R:
	as = *(*int32)(unsafe.Add(a, uint32(ar+Q)))
	h = as
	goto b
Q:
	Q = 1876
	goto R
P:
	if l != -485331304448 {
		goto k
	}
	R = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, R)
	a = m.M
	b = m.StepsLeft
	h = R
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(int32(uint32(v)>>16)) | -541165879296
	goto c
u:
	m.StepsLeft = b - 1
	B = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		K = A
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	q = B
	C = aF
	goto v
w:
	d = q + 8
	goto x
y:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = d + aH
	D = n + 12
	aI = m.G0
	e = aI - 48
	m.G0 = e
	if uint32(r) <= uint32(d) {
		i = d
		goto e
	}
	s = d
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= E {
		goto T
	}
	if E != -96 {
		i = s
		goto e
	}
U:
	S = s + 1
	if S != r {
		s = S
		goto S
	}
	i = r
e:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(F)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad
	T = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	U = r - i
	m.StepsLeft = b - 1
	a3 = Fn10893(m, e+8, i, U, e+T)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F < V {
		goto V
	}
	if uint32(U) < 8 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = i + (base.B2i32(G == 45) | base.B2i32(G == 43))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(aK != 73)|base.B2i32(uint32(r-w) < 8) != 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(w)))
	if a2 != 8751735898823355977 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = w + 8
	if G == 45 {
		goto W
	}
	af = math.Float64frombits(uint64(0x7ff0000000000000))
X:
	N = af
l:
	m.G0 = e + 48
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aL != d {
		z = N
		goto I
	}
	goto j
T:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))))
	if aJ != 0 {
		goto U
	}
	i = s
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(D))) = i + V
	N = a3
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	N = float64(0)
	goto l
W:
	af = math.Float64frombits(uint64(0xfff0000000000000))
	goto X
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))))
	if aO != 0 {
		goto h
	}
	j = t
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(H))) = j + Z<<1
	O = a4
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	O = float64(0)
	goto i
C:
	ab = aa
	goto D
E:
	ac = aa
	goto F
G:
	ag = math.Float64frombits(uint64(0xfff0000000000000))
	goto H
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, D, j, k, r, f, d, s, e, E, t, F, u, G, v int32
	var H, I, J, K, l, w, L, x, n, g, y, o, z, N, p, O int32
	var h, i, A, P, Q, B, C, R int32
	var S int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	D = base.B2i32(uint32(c) < uint32(c-q))
	if uint32(c) < uint32(c-q) {
		goto c
	}
	j = c
d:
	k = 31
	r = l1 >> (uint(k) % 32)
	f = l1 ^ r - r
	S = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(f|1)^k)<<3)+uint32(_consts[9])))
	d = base.I32_wrap_i64(int64(uint64(S+base.I64_extend_i32_u(f))>>32)) + int32(uint32(l1)>>(uint(k)%32))
	s = 0
	if base.B2i32(uint32(j) <= uint32(j+d))&base.B2i32(D == s) == s {
		goto e
	}
	u = l0 + 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = G - c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if H == 1 {
		goto f
	}
	if uint32(d) <= uint32(v) {
		l = c
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn1106(m, u, d)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	j = 0
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)+160))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = E + t
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = F - t
	goto h
a:
	w = l + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = L + w<<1
	if 100 <= uint32(f) {
		goto i
	}
	h = x
	i = f
j:
	if 10 <= uint32(i) {
		goto k
	}
	B = -2
	C = i | 48
l:
	*(*uint16)(unsafe.Add(a, uint32(h-2))) = uint16(C)
	if l1 < 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = K
	goto a
f:
	if uint32(d) <= uint32(v) {
		l = c
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn1105(m, u, d)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
i:
	n = x
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 100
	o = base.I32_div_u_s(g, y)
	z = (g - o*y) << 1
	N = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(n-2))) = uint16(N)
	p = n - 4
	O = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(O)
	if 9999 < uint32(g) {
		n = p
		g = o
		goto o
	}
	h = p
	i = o
	goto j
k:
	A = i << 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(h-4))) = uint16(P)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[10]))))
	B = -4
	C = Q
	goto l
m:
	R = 45
	*(*uint16)(unsafe.Add(a, uint32(h+B-2))) = uint16(R)
	goto n
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, E, b, F, d, p, q, r, k, s, G, t, H, i, I, e int32
	var l, J, K, L, N, O, u, g, v, P, Q, w, x, y, R, z int32
	var S, T, U, A, B, C, h, V, W, X, n, o, Y, Z, aa, ab int32
	var j int32
	var D, ac int64
	f = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	if l1 == f {
		goto e
	}
	r = l2 + 16
	D = *(*int64)(unsafe.Add(a, uint32(r)))
	if D&-38654705664 != -532575944704 {
		goto f
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(D)
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	H = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	i = b + 32
	I = m.G0
	e = I - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if l == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K+56)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if l != N {
		goto b
	}
	m.StepsLeft = c - 1
	O = Fn5435(m, l0, i)
	a = m.M
	c = m.StepsLeft
	h = O
g:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if h == 0 {
		o = f
		goto c
	}
	if l1 == 1 {
		n = h
		goto d
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	if ac<<32 == -523986010112 {
		n = h
		goto d
	}
	m.StepsLeft = c - 1
	W = Fn1828(m, l0, b+16, l2+24, i)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		o = f
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = X
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(n) | -498216206336
	o = 1
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	j = o
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return j
e:
	F = m.G0
	d = F - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	p = d + 96
	m.StepsLeft = c - 1
	Fn1068(m, p, d+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	q = d + 48
	m.StepsLeft = c - 1
	Fn1068(m, q, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d))) = 8502928
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 144
	j = f
	goto a
f:
	m.StepsLeft = c - 1
	k = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8479870
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	j = f
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if u == 45 {
		goto i
	}
	g = u
j:
	if base.B2i32(28 <= uint32(g))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(g)%32))&1 == 0) != 0 {
		goto h
	}
	v = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	w = Fn5881(m, l0, 25377512, P, l, Q, v)
	a = m.M
	c = m.StepsLeft
	x = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	if w != 0 {
		goto k
	}
	A = v
	B = y
	C = x
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	h = A
	goto g
i:
	g = 2
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	z = 0
	m.StepsLeft = c - 1
	S = Fn1633(m, l0, g, base.B2i32(R != z), e+12, z)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = S
	B = U
	C = T
	goto l
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, j, q, g, F, G, H, r, I, f, s, J, K, L int32
	var N, O, P, d, k, Q, t, R, u, l, S, T, v, w, U, V int32
	var x, W, y, z, X, Y, A, Z, e, aa, ab, ac, B, n, ad, ae int32
	var h, af, ag, ah, ai, aj, o, p, ak, C, al, i, am, an int32
	var ao int64
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25378040
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	j = c + 24
	q = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if I&48 != 0 {
		e = g
		goto b
	}
	f = g
	s = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 25437567 {
		e = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+672))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N == P {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		goto a
	}
	k = d & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 0 {
		goto a
	}
	t = k - -64
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-256)))))
	u = int32(uint32(d) >> 3)
	if int32(uint32(R)>>(uint(u)%32))&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if S != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == 1 {
		goto a
	}
	y = 1
	z = u&131071 + y
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(z)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(z)%32))&y == X {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if Z&48 == 0 {
		f = d
		s = A
		goto f
	}
	e = d
b:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&48 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac != 25436536 {
		goto d
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, B, 1)
	a = m.M
	b = m.StepsLeft
	i = B
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = c + 32
	m.StepsLeft = b
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	H = Fn1950(m, l0, q, j, 1, 25355320)
	a = m.M
	b = m.StepsLeft
	i = H
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	ai = Fn1079(m, ah, l0, j)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto h
	}
	o = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = n
	if n != 0 {
		goto j
	}
	C = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	if p == 0 {
		i = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+792))
	*(*int32)(unsafe.Add(a, uint32(p)+792)) = al - 1
	i = o
	goto c
g:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = 7
	w = d & v
	if w == v {
		goto l
	}
	x = w
m:
	m.StepsLeft = b - 1
	Fn3508(m, T, d&-8, x)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[3])))
	x = V
	goto m
h:
	m.StepsLeft = b - 1
	aj = Fn1950(m, l0, q, j, 1, 25355320)
	a = m.M
	b = m.StepsLeft
	o = aj
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = ak
	goto k
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, h, c, i, d, j, w, x, k, y, e, z, A, l, B, C int32
	var n, o, D, E, p, q, F, G, r, s, H, I, t, f, J, K int32
	var g int32
	var L, N, u, O int64
	v = m.G0
	h = 16
	c = v - h
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i+h)))
	if d&1 == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = c + 8
	m.StepsLeft = b - 1
	B = Fn1079(m, A, l0, l)
	a = m.M
	b = m.StepsLeft
	if B == e {
		f = e
		goto a
	}
	if d&7 != 1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if C == 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	o = Fn6750(m, l0, n, n)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto e
	}
	p = 0
f:
	q = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, p&q, l1, q, F)
	a = m.M
	b = m.StepsLeft
b:
	r = 2
	if d&r != 0 {
		goto g
	}
	s = r
h:
	m.StepsLeft = b - 1
	H = Fn1961(m, l0, l2, l, s)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = I + 16
	O = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = O&4294967291 | -541165879292
	f = 1
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	g = f
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 0
	m.StepsLeft = b - 1
	w = Fn2075(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if w == j {
		g = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x + 16
	L = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = L&4294967291 | -541165879292
	g = 1
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	u = *(*int64)(unsafe.Add(a, uint32(D+24)))
	if u&-4294967296 == -523986010112 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))+104)))
	p = E
	goto f
g:
	s = 1
	goto h
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, g, h, C, n, o, D, p, E, q, r, d, s, F, G int32
	var i, H, I, J, K, j, L, N, t, u, O, P, Q, v, w, x int32
	var R, S, T, U, V, W, X, e int32
	var f, Y, k, Z, aa, l, y, z, A, ab int64
	B = m.G0
	b = B - 96
	m.G0 = b
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.I32_wrap_i64(f)&g != 0 {
		e = g
		goto b
	}
	if base.B2i32(f&8 == 0) == 0 {
		goto d
	}
	n = 32
	Y = *(*int64)(unsafe.Add(a, uint32(h+n)))
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	p = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	r = b + n
	d = b + 40
	s = 16
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(F-s))) = aa
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(G-p))) = l
	if l&-4294967296 != -498216206336 {
		goto c
	}
	i = base.I32_wrap_i64(l)
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+6)))
	if K&2 == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 != -498216206336 {
		goto a
	}
	j = base.I32_wrap_i64(y)
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(t != 25515568)&base.B2i32(t != 25515592) != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if z&96 != 0 {
		goto a
	}
	u = base.I32_wrap_i64(z)
	if u&128|base.B2i32(u&7 == 6) != 0 {
		goto a
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(j+32))))
	if A == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A))+8)))
	if O&14 == 0 {
		goto c
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(i+56)))
	v = *(*int32)(unsafe.Add(a, uint32(Q)+840))
	if v != 0 {
		goto e
	}
	w = i
f:
	*(*int64)(unsafe.Add(a, uint32(P-8))) = base.I64_extend_i32_u(w) | -498216206336
c:
	m.StepsLeft = c - 1
	x = Fn5155(m, l0, d, 0, q)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	e = x
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return e
d:
	if f&16 != 0 {
		e = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h+16))) = f&4294967278 | -541165879280
	m.StepsLeft = c - 1
	C = Fn1950(m, l0, l1, l2, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	e = C
	goto b
e:
	w = v
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int64)(unsafe.Add(a, uint32(R-16)))
	*(*int64)(unsafe.Add(a, uint32(b+s))) = ab
	goto h
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, t, b, f, u, l, v, d, g, n, o, w, x, p, y, z int32
	var h, q, A, B, C, D, i, j, k int32
	var r, s int64
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	f = 8637704
c:
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	if r&-4294967296 != -498216206336 {
		goto d
	}
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	g = base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if g == 0 {
		i = d
		j = n
		k = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if p == 1 {
		goto e
	}
	h = p
f:
	if h != 0 {
		goto g
	}
	s = -532575944704
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	q = 1
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = C
	j = D
	k = q
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	m.G0 = b + 48
	m.StepsLeft = c
	return k
b:
	f = l2 + 16
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	m.StepsLeft = c - 1
	u = Fn6542(m, l0, f, b+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8498410
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if l != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	i = l0 + 12
	j = v
	k = e
	goto a
j:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto k
e:
	m.StepsLeft = c - 1
	y = Fn5002(m, l0, b+44, b+32)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		q = e
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = z
	goto f
g:
	s = base.I64_extend_i32_u(h) | -498216206336
	goto h
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, s, t, P, u, g, Q, R, S, T, U, v, l, V, e int32
	var W, w, X, Y, Z, aa, ab, ac, x, ad, ae, y, af, ag, ah, ai int32
	var z, A, B, f, j, aj, ak, C, al, am, an, D, ao, ap, aq, ar int32
	var as, at, au, av, n, aw, ax, ay, az, aA, aB, E, F, G, aC, aD int32
	var aE, aF, aG, aH, aI, h, H, k, d, I, i, J, aJ, aK, K, o int32
	var p, q, L, aL, aM, aN, aO, aP, N int32
	var r, aQ int64
	O = m.G0
	b = O - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if P&15 == 0 {
		goto f
	}
	h = s
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(H) | -489626271744
	k = 0
	r = *(*int64)(unsafe.Add(a, uint32(b+32)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = r
	if uint64(r) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if I != h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(k) < uint32(i) {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	K = aK + i
	if uint32(K) < uint32(k) {
		goto c
	}
	o = 1
	p = K
i:
	if uint32(k) < uint32(i) {
		goto j
	}
	q = i
k:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	if uint32(o) < uint32(p) {
		goto l
	}
	L = o
m:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = L - q
n:
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = aQ | -541165879296
	N = 1
o:
	m.G0 = b + 48
	m.StepsLeft = c
	return N
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = 20
	g = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 48
	T = *(*int32)(unsafe.Add(a, uint32(S)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	l = 0
	V = m.G0
	e = V - v
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 44
	Y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac & 15
	x = e + 24
	m.StepsLeft = c - 1
	ad = Fn5464(m, l0, x, e+12, b+40, l, 1, e+28)
	a = m.M
	c = m.StepsLeft
	if ad == l {
		n = l
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+28))
	z = 0
	m.StepsLeft = c - 1
	A = Fn5880(m, l0, af, int32(uint32(ag)>>6)&31, x, ah, ai, z)
	a = m.M
	c = m.StepsLeft
	if A == z {
		n = l
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	if f == 0 {
		goto b
	}
	j = f & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f-8)))
	C = ak & -4
q:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	if am == 0 {
		goto b
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ao == 1 {
		goto r
	}
s:
	at = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, at, f, av)
	a = m.M
	c = m.StepsLeft
b:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(A))
	n = 1
d:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	m.G0 = e + 32
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if n == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if E != 0 {
		goto u
	}
	G = F
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	N = 0
	goto o
p:
	C = j + 32
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		goto b
	}
	goto s
u:
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aI
	goto g
t:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	G = aA
	goto v
w:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto n
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aL != 1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if aM != 0 {
		goto a
	}
	if I != 0 {
		goto x
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	aO = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aO) < uint32(aP) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
h:
	J = 1
	if uint32(J) < uint32(i) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	o = J
	p = aJ + i
	goto i
j:
	q = k
	goto k
l:
	L = p
	goto m
x:
	m.StepsLeft = c - 1
	aN = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto w
	}
	goto e
	goto e
}
func Fn2026(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, Z, b, aa, ab, ac, ad, u, ae, af, ag, ah, v, ai, j, aj int32
	var f, p, w, x, ak, e, y, g, h, z, A, B, al, am, C, q int32
	var an, ao, ap, D, E, F, G, aq, H, ar, as, at, n, au, av, aw int32
	var I, J, r, ax, ay, az, k, aA, c, K, L, aB, N, i, aC, aD int32
	var aE, aF, aG, O, aH, aI, aJ, aK, aL, P, Q, R, aM, aN, aO, aP int32
	var aQ, aR, aS, s, S, T, U, t, V, aT, aU, W, X, aV, aW, Y int32
	var o, aX, aY, aZ, a0 int32
	var a1 int64
	l = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(af+56)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	v = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 37383395344385
	ai = 25380952
	j = b + 32
	aj = m.G0
	f = aj - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if w == v {
		goto g
	}
	e = w
h:
	switch e {
	case 0, 9, 10, 11:
		goto i
	case 1:
		goto j
	case 2, 3, 4:
		g = 0
		h = e
		goto a
	case 5, 6, 7:
		goto k
	default:
	case 13, 14, 15:
		goto l
	case 17, 18, 19:
		goto m
	case 21, 22, 23:
		goto n
	case 25, 26, 27:
		y = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if r == 0 {
		o = l
		goto b
	}
	k = b + 40
	aA = m.G0
	c = aA - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aB&15 == 0 {
		goto p
	}
	s = K
q:
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(S) | -489626271744
	m.StepsLeft = d - 1
	Fn1206(m, s, 0, c+32)
	a = m.M
	d = m.StepsLeft
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(S)+4)))
	*(*int64)(unsafe.Add(a, uint32(s+24))) = a1 | -541165879296
	T = 1
r:
	m.G0 = c + 48
	if T == 0 {
		o = l
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if V&16384 != 0 {
		o = U
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = 31
	m.StepsLeft = d - 1
	aV = Fn5878(m, l0, k, V|16384, aU, int32(uint32(W)>>6)&(W<<27>>(uint(X)%32))&X)
	a = m.M
	d = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV != 0 {
		goto s
	}
	Y = 0
t:
	o = Y
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	m.G0 = b + 48
	m.StepsLeft = d
	return o
a:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	if A == z {
		q = z
		goto e
	}
	B = 0
	al = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if al == B {
		q = B
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if am&128 != 0 {
		goto u
	}
	C = 1
v:
	q = C
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = d - 1
	D = Fn5881(m, l0, ai, an, ao, g, ap)
	a = m.M
	d = m.StepsLeft
	E = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	if D != 0 {
		goto w
	}
	I = F
	J = E
	r = l
x:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	m.G0 = f + 16
	goto o
k:
	g = 2
	h = e
	goto a
d:
	g = 16
	h = y
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if 16 < uint32(x) {
		y = 25
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))))
	e = ak
	goto h
n:
	g = 12
	h = e
	goto a
m:
	g = 8
	h = e
	goto a
j:
	g = 7
	h = e
	goto a
l:
	g = 6
	h = e
	goto a
i:
	g = 4
	h = e
	goto a
u:
	C = 2
	goto v
w:
	G = 1
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if aq != 0 {
		n = G
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	if H == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ar == 0 {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if as&16 == 0 {
		n = G
		goto c
	}
f:
	if p == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = at & 1
c:
	m.StepsLeft = d - 1
	au = Fn1633(m, l0, (h+q)&255, n, f+12, p)
	a = m.M
	d = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = aw
	J = av
	r = au
	goto x
y:
	n = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	N = 20
	i = l0 + N
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 48
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG
	O = 0
	m.StepsLeft = d - 1
	aH = Fn5896(m, l0, k, c+40, 1, O)
	a = m.M
	d = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aH == O {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if P != 0 {
		goto A
	}
	R = Q
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	T = 0
	goto r
A:
	m.StepsLeft = d - 1
	Fn5903(m, l0, c+16)
	a = m.M
	d = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	s = aS
	goto q
z:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aK
	goto B
s:
	Y = aW
	goto t
}
func Fn2131(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, aG, H, I, J, K, L, N, w, O, x, P, Q, R, aH int32
	var y, f, S, aI, aJ, aK, aL, T, j, z, U, A, k, V, aM, aN int32
	var aO, aP, W, X, aQ, B, o, v, aR, Y, C, D, Z, aS, l, aa int32
	var aT, aU, aV, aW, ab, ac, E, F, n, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, d, an, aX, aY, aZ, a0, a1, ao, a2, ap, aq, a3, a4 int32
	var c, a5, p, a6, q, ar, as, at, a7, au, a8, a9, ba, bb, r, s int32
	var av, aw, ax, bc, ay, bd, be, bf, bg, t, u, az, aA, aB, bh, aC int32
	var bi, bj, bk, g, aD, h, aE, i, aF int32
	_, _, _, _, _, _ = aY, aZ, a0, a1, a2, a3
	e = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if e == 0 {
		goto h
	}
	G = 1
	aG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(G)))
	if aG != G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if H != 4 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if I != 28 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if J != 28 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if K != 28 {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if L != 28 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N != 28 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O != 0 {
		goto w
	}
	y = w
x:
	if y != 24 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+288)))
	if f == 0 {
		goto a
	}
	switch f&3 - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto a
	default:
	}
	S = 1
	aI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(S)))
	if aI&2147483647 != S {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ == 0 {
		n = f
		goto b
	}
	aK = 0
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if aL < aK {
		n = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if T != 0 {
		E = T
		F = f
		goto c
	}
	n = f
b:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ad != 4 {
		goto C
	}
D:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ae != 0 {
		goto E
	}
F:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if af != 16 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if ag != 16 {
		goto I
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if ah != 8 {
		goto K
	}
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ai != l0+196 {
		goto M
	}
N:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aj != l0+164 {
		goto O
	}
P:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ak != l0+120 {
		goto Q
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if al != 36 {
		goto S
	}
T:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if am != l0+76 {
		goto U
	}
V:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d == 0 {
		goto d
	}
	an = 1
	aX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(an)))
	if aX != an {
		goto d
	}
	m.StepsLeft = b - 1
	aY = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if ao != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	ap = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto Y
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4+40))) = ap
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	x = w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(x+P)))
	if Q != P {
		goto aa
	}
ab:
	R = x + 24
	if uint32(R) < uint32(w+O*24) {
		x = R
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aH
	goto x
aa:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ab
y:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto z
c:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	n = F
	goto b
B:
	o = f & -4
	if o == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v == 0 {
		n = o
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Y = int32(1) << (uint(32-aR) % 32)
	C = v
	D = Y<<2 + v + 4
	Z = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aS) < 2 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if l == 0 {
		goto e
	}
	aa = 1
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(aa)))
	if aT&2147483647 != aa {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aU == 0 {
		goto f
	}
	aV = 0
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if aW < aV {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ab == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
e:
	ac = Z - 1
	if ac != 0 {
		C = C + 4
		D = D + 8
		Z = ac
		goto ac
	}
	E = v
	F = o
	goto c
A:
	j = f & -4
	if j == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if U != 0 {
		goto ad
	}
	B = z
ae:
	if B != 4 {
		E = B
		F = j
		goto c
	}
	n = j
	goto b
ad:
	A = z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	if k == 0 {
		goto i
	}
	V = 1
	aM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(V)))
	if aM&2147483647 != V {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aN == 0 {
		goto g
	}
	aO = 0
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aP < aO {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
i:
	X = A + 4
	if uint32(X) < uint32(z+U<<2) {
		A = X
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	B = aQ
	goto ae
C:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto V
d:
	c = l0 + 8
	a5 = m.G0
	p = a5 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6 != 0 {
		goto j
	}
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		goto ah
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bg != 0 {
		goto aj
	}
ak:
	m.G0 = p + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if g != 0 {
		goto al
	}
am:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if h != 0 {
		goto an
	}
ao:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if i != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return l0
ar:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
W:
	if uint32(ao) <= 2 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto X
as:
	m.StepsLeft = b - 1
	a2 = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto at
Y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(aq) {
		goto au
	}
	m.StepsLeft = b - 1
	a3 = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
av:
	goto ar
au:
	if uint32(aq) < 11 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if at != 0 {
		goto aw
	}
	au = as
ax:
	if au == 0 {
		goto ay
	}
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a8 + (q - a9)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, q)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ba != 0 {
		goto j
	}
	goto ag
aw:
	m.StepsLeft = b - 1
	Fn2133(m, at)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a7
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto az
ah:
	r = l0 + 16
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if ax != 0 {
		goto aB
	}
	ay = aw
aC:
	if ay == 0 {
		goto aD
	}
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + (s - be)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, s)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bf != 0 {
		goto aA
	}
	goto ai
aB:
	m.StepsLeft = b - 1
	Fn2133(m, ax)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = bc
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aE
aj:
	t = l0 + 24
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aB != 0 {
		goto aG
	}
	aC = aA
aH:
	if aC == 0 {
		goto aI
	}
aJ:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bi + (u - bj)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, u)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bk != 0 {
		goto aF
	}
	goto ak
aG:
	m.StepsLeft = b - 1
	Fn2133(m, aB)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = bh
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto aJ
al:
	if g != 0 {
		goto aK
	}
aL:
	goto am
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if aD != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2133(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aN
an:
	if h != 0 {
		goto aO
	}
aP:
	goto ao
aO:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if aE != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2133(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aR
ap:
	if i != 0 {
		goto aS
	}
aT:
	goto aq
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if aF != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2133(m, aF)
	a = m.M
	b = m.StepsLeft
	goto aV
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, w, x, R, f, j, y, S, T, l, U, n, o, g, V, c int32
	var h, W, p, z, X, A, B, Y, Z, C, aa, q, ab, i, D, r int32
	var E, F, ac, ad, G, ae, af, ag, ah, d, ai, s, H, I, aj, J int32
	var ak, t, K, L, al, am, N, O, an, k, u, P, ao, v, ap, e int32
	var aq int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Q&16 != 0 {
		f = l2
		j = l3
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(l3) < uint32(x) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = R
	j = l3 - x
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&16 == 0 {
		goto g
	}
	l = y
h:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l&64 != 0 {
		goto i
	}
	n = U
j:
	if l&1024 == 0 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n+j))))
	C = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+C<<2)+uint32(_consts[19])))
	m.StepsLeft = b
	return aa
f:
	f = w
	j = l3
	goto d
g:
	m.StepsLeft = b - 1
	S = Fn5955(m, f, l1)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(f)))
		l = T
		goto h
	}
	m.StepsLeft = b
	return 0
i:
	n = f + 8
	goto j
a:
	if e == 0 {
		goto m
	}
	aq = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aq))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	m.StepsLeft = b
	return e
n:
	m.StepsLeft = b - 1
	ap = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	e = ap
	goto a
o:
	q = 2
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	D = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if D == 99 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, af+832, D)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ag))))
	if ah != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	H = s + 8
	I = s + 24
	if uint32(I) <= uint32(ai) {
		goto q
	}
	m.StepsLeft = b - 1
	ak = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if ak != 99 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	K = t + 8
	L = t + 24
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(al) < uint32(L) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(t))) = q | c
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = am + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	if N != 200 {
		k = K
		goto c
	}
	O = K
r:
	u = d
	P = O
s:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = c
	v = P
e:
	e = v
	goto a
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n+j<<1))))
	if uint32(o) < 256 {
		C = o
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1312)))
	if V == 0 {
		goto n
	}
	c = g + 1448
	h = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	z = p + 24
	if uint32(W) < uint32(z) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(p))) = c | 2
	X = *(*int32)(unsafe.Add(a, uint32(g)+1464))
	A = X + 1
	*(*int32)(unsafe.Add(a, uint32(g)+1464)) = A
	B = p + 8
	if A != 200 {
		e = B
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1456)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = c
	e = B
	goto a
c:
	v = k
	goto e
p:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	E = r + 8
	F = r + 24
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ac) < uint32(F) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(r))) = q | c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	if G != 200 {
		k = E
		goto c
	}
	u = i
	P = E
	goto s
t:
	v = 0
	goto e
b:
	m.StepsLeft = b - 1
	an = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	k = an
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(s))) = q | c
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	if J == 200 {
		O = H
		goto r
	}
	k = H
	goto c
m:
	m.StepsLeft = b
	return 0
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, h, C, D, l, E, F, i, G, n, d, H, I, f, o int32
	var p, e, g, J, j, K, L, N, O, P, Q, R, S, T, U, q int32
	var k, V, W int32
	var X, r, s, t, u, v, w, x, y, z, A int64
	B = m.G0
	c = B - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	if base.B2i32(l1 == 1)|base.B2i32(uint32(l1) <= 2) != 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	i = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	n = 8637760
	m.StepsLeft = b - 1
	d = Fn5544(m, l0, i, n, n)
	a = m.M
	b = m.StepsLeft
	if d == i {
		k = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = m.G0
	f = I - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -523986010112
	m.StepsLeft = b - 1
	Fn1121(m, d, 3, f+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5546(m, d, H)
	a = m.M
	b = m.StepsLeft
	o = d + 32
	r = -541165879296
	s = *(*int64)(unsafe.Add(a, uint32(o)))
	if s&-4294967296 != r {
		goto f
	}
	t = s & 4294967040
g:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(F)&255 | t | -541165879296
	p = d + 16
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(u) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(u)
	g = e & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if N == 1 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, S, e, U)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(p))) = -541165879296
	m.G0 = f + 16
	q = d + 32
	v = -541165879296
	w = *(*int64)(unsafe.Add(a, uint32(q)))
	if w&-4294967296 != v {
		goto j
	}
	x = w & 4294967039
k:
	y = -541165879296
	if G&1 != 0 {
		goto l
	}
	z = y
m:
	if X == 0 {
		goto n
	}
	A = z
o:
	*(*int64)(unsafe.Add(a, uint32(q))) = x | A
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
	k = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C&8 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	l = Fn6706(m, l0, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if l != 0 {
		goto c
	}
	k = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	goto c
f:
	t = r
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto a
	}
	goto i
j:
	x = v
	goto k
l:
	z = -541165879040
	goto m
n:
	A = y
	goto o
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, z, f, r, W, X, Y, A, Z, g, B, aa, s, C, d, k int32
	var h, l, ab, t, ac, ad, ae, af, ag, ah, ai, aj, ak, al, n, u int32
	var am, D, E, an, o, ao, ap, e, aq, ar, c, as, at, F, G, au int32
	var H, av, aw, ax, I, J, K, ay, az, aA, v, L, i, p, aB, w int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, N, O int32
	var P, aQ, aR, Q, aS, aT, R, aU, aV, S, x, aW, y, aX, aY, T int32
	var j int32
	var aZ, U, a0, a1, q int64
	V = m.G0
	z = 16
	f = V - z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + z
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aZ == -506806140923))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	W = *(*int32)(unsafe.Add(a, uint32(r)+72))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+920))
	if Y != 0 {
		goto e
	}
	A = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	m.StepsLeft = b - 1
	B = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if B == A {
		goto f
	}
	d = B
g:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	U = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = U
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	m.StepsLeft = b - 1
	Fn2303(m, d+100, g+12)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if h == k {
		goto a
	}
	l = h & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if ac == 0 {
		goto a
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ad)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ae == 1 {
		goto h
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, h, al)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = n
	u = d
j:
	m.G0 = g + 16
	if u == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+72))
	D = *(*int32)(unsafe.Add(a, uint32(am+56)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+920))
	*(*int32)(unsafe.Add(a, uint32(D)+920)) = u
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6637(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	o = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	e = *(*int32)(unsafe.Add(a, uint32(ap)+920))
	if e == o {
		j = o
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn2301(m, l0, f+4, 8457417)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		j = o
		goto b
	}
	ar = m.G0
	c = ar - 48
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if as == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at
	F = 24
	G = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + H
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+1856))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	I = Fn5545(m, aw, l0, c+44, ax)
	a = m.M
	b = m.StepsLeft
	J = l0 + H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	if I != 0 {
		goto m
	}
	N = K
	O = J
	P = 0
n:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	Q = P
o:
	m.G0 = c + 48
	if Q == 0 {
		j = o
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if aS == 1 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(R) <= 1 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = aV + R<<3
	x = *(*int32)(unsafe.Add(a, uint32(S-8)))
	if x == -1 {
		goto s
	}
	y = 0
	aX = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aY = *(*int32)(unsafe.Add(a, uint32(S-4)))
	m.StepsLeft = b - 1
	T = Fn5972(m, l0, aX, x, aY-x, y)
	a = m.M
	b = m.StepsLeft
	if T == y {
		j = y
		goto b
	}
	q = base.I64_extend_i32_u(T) | -489626271744
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
	j = 1
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = 0
	m.StepsLeft = b - 1
	C = Fn5610(m, aa, s, 128, s, l0)
	a = m.M
	b = m.StepsLeft
	if C == s {
		u = A
		goto j
	}
	d = C
	goto g
h:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ag != ai {
		goto a
	}
	goto i
k:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 1
	goto o
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	az = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	v = Fn5553(m, l0, c+32, c+20, aA, e)
	a = m.M
	b = m.StepsLeft
	if v != -1 {
		goto u
	}
v:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = aP
	O = aO
	P = base.B2i32(v != -1)
	goto n
u:
	if v != 1 {
		goto t
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = L
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == L {
		goto c
	}
	p = i & -1048576
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aC == 0 {
		goto c
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aD)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aE == 1 {
		goto w
	}
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aJ, i, aL)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aG != aI {
		goto c
	}
	goto x
p:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aT&1 != 0 {
		q = -523986010112
		goto d
	}
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+uint32(_consts[14]))))
	q = a0 | -489626271744
	goto d
s:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14]))))
	q = a1 | -489626271744
	goto d
}
func Fn2375(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, i, j, t, u, k, v, w, x, f, d, e int32
	var y, g, z, A, B, C, D, E, F, G, H, I, h, J, K int32
	var l, n, o int64
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if r&1984 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = s
f:
	l = *(*int64)(unsafe.Add(a, uint32(i)))
	if l&-4294967296 == -523986010112 {
		goto b
	}
	j = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l0, c+4, 8467120)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == k {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if w&1984 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = x
h:
	n = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(n)
	e = d & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if z == 0 {
		goto a
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(A)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B == 1 {
		goto i
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, G, d, I)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(k)
b:
	o = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if o&-4294967296 == -523986010112 {
		goto d
	}
	h = base.I32_wrap_i64(o)
	if h == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, h, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	i = l1 + 16
	goto f
g:
	f = l1 + 16
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto a
	}
	goto c
	goto c
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, e, I, t, u, v, c, f, w, g, h, x, y int32
	var i, z, A, B, j, C, k, l, n, J, D, E, o, K, F, G int32
	var L int32
	var H, N, O, p int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2366(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_wrap_i64(p)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	s = 32 - r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&-4294967296 == -485331304448 {
		I = *(*int32)(unsafe.Add(a, uint32(q)+8))
		u = I
	} else {
		t = -1640531527
		u = (base.I32_wrap_i64(int64(uint64(p)>>32)) ^ base.I32_rotl(q*t, int32(5))) * t
	}
	v = u * -1640531527
	if uint32(v) <= 1 {
		c = -2
	} else {
		c = v & -2
	}
	f = int32(uint32(c) >> (uint(r) % 32))
	w = 2
	g = e + f<<(uint(w)%32)
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(h) < uint32(w) {
		if e != 0 {
			x = int32(1) << (uint(s) % 32)
		} else {
			x = 0
		}
		D = h
		E = g
		o = e + x<<2 + f<<4
	} else {
		y = -1
		i = 1
		z = h
		A = g
		B = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = 1
			*(*int32)(unsafe.Add(a, uint32(A))) = z | j
			C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			k = (i + B) & int32(int64(y<<(uint(s)%32))^int64(y))
			l = C + k<<2
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			if uint32(j) < uint32(n) {
				i = i + j
				z = n
				A = l
				B = k
				continue
			}
			break
			break
		}
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		D = n
		E = l
		o = C + int32(1)<<(uint(32-J)%32)<<2 + k<<4
	}
	if D == 1 {
		K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		F = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K - F
		G = c | F
	} else {
		G = c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(o))) = O
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	m.StepsLeft = b
	return
}
func Fn2457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, o, I, p, J, q, r, s, K, t, c, u, v, w, f, x int32
	var y, e, g, h, z, L, A, B, i, C, D, j, E, k, F, N int32
	var l, G, H, d, O, P, Q int32
	n = l0 & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if I != 4 {
		goto b
	}
	p = n - -64
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l0)>>6)&16380-256)))))
	q = int32(uint32(l0) >> 3)
	if int32(uint32(J)>>(uint(q)%32))&1 != 0 {
		goto b
	}
	r = 1
	s = q&131071 + r
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(K)>>(uint(s)%32))&r == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(o)+1324))
	c = *(*int32)(unsafe.Add(a, uint32(t)+48))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	v = 32 - u
	if c != 0 {
		goto d
	}
	w = 0
e:
	f = c + w<<2
	x = -2
	y = l0 * -480352335
	if uint32(y) <= 1 {
		goto f
	}
	e = y & x
g:
	g = int32(uint32(e) >> (uint(u) % 32))
	h = f + g<<3
	z = *(*int32)(unsafe.Add(a, uint32(c+g<<2)))
	if z == 0 {
		d = h
		goto a
	}
	if e == z&-2 {
		goto h
	}
i:
	A = -1
	B = int32(int64(A<<(uint(v)%32)) ^ int64(A))
	i = B & (g + 1)
	C = f + i<<3
	D = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if D == 0 {
		d = C
		goto a
	}
	j = C
	E = i
	k = 2
	F = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == F&-2 {
		goto k
	}
c:
	l = (E + k) & B
	G = f + l<<3
	H = *(*int32)(unsafe.Add(a, uint32(c+l<<2)))
	if H != 0 {
		j = G
		E = l
		k = k + 1
		F = H
		goto j
	}
	d = G
a:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b
	return base.B2i32(Q != 0)
d:
	w = int32(1) << (uint(v) % 32)
	goto e
f:
	e = x
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == l0 {
		d = h
		goto a
	}
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == l0 {
		d = j
		goto a
	}
	goto c
	goto c
}
func Fn2511(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, d, y, e, f, r, s, j, k, z, t, u, A, B, C int32
	var v, D, E, w, x, g, l, c, n, F, o, G, h, H, I, i int32
	var J int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if p == 3 {
		goto a
	}
	q = l0 + 524
	d = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(d) {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if y != 0 {
		goto d
	}
	e = q + d<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = f
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = s
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = j
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = k
	if k&65535 != j {
		goto e
	}
	t = int32(uint32(k) >> 16)
	u = t + s
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(u)
	A = *(*int32)(unsafe.Add(a, uint32(f+t)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = A
	if u&65535 != 4096 {
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(C)
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v != D {
		goto f
	}
	w = 0
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if uint32(g) <= uint32(x) {
		goto h
	}
	l = g
i:
	c = g
	n = q + g<<3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == 0 {
		goto l
	}
	if c != 3 {
		d = c
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	I = m.G0
	i = I - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	m.StepsLeft = b - 1
	J = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = J
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	m.StepsLeft = b - 1
	H = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = H
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(z)
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = E
	goto g
h:
	l = x
	goto i
l:
	o = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = o
	if o != 3 {
		c = o
		n = n + 8
		goto j
	}
	goto a
	goto a
}
func Fn2628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, s, t, f, h, i, j, u, v, k, w, x, d int32
	var y, l, z, A, B, g, p, C, D, E, F, G, H, I, J, K int32
	var L, N, n, O, o int32
	var P, Q int64
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(l0+r<<5+628)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(s) <= 23 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = (0-h)&7 + h
	j = i + 24
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(u) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if i != 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b - 1
	v = Fn2611(m, e, 24)
	a = m.M
	b = m.StepsLeft
	k = v
g:
	if k != 0 {
		d = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(x)
	o = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
b:
	y = 1030
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = P
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = z & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if B != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&7 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if p != E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+460))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if H == 0 {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(p)+24))
	J = *(*int32)(unsafe.Add(a, uint32(g)+160))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	n = 0
	m.StepsLeft = b - 1
	O = Fn3150(m, L, K, l1, n, J, I, c)
	a = m.M
	b = m.StepsLeft
	if O == n {
		o = n
		goto c
	}
d:
	o = d
	goto c
f:
	m.StepsLeft = b - 1
	t = Fn2612(m, e, 24)
	a = m.M
	b = m.StepsLeft
	k = t
	goto g
}
func Fn2630(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, n, r, f, s, t, g, h, i, j, u, v, k, w, x int32
	var d, y, e, z, A, B, o, C, D, E, p, F, G, H, I, J int32
	var l int32
	var K, L, N int64
	q = m.G0
	b = q - 32
	m.G0 = b
	n = l0 + 628
	r = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = *(*int64)(unsafe.Add(a, uint32(n+r<<5)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(s) <= 23 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = i + 24
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(u) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = c - 1
	v = Fn2611(m, f, 24)
	a = m.M
	c = m.StepsLeft
	k = v
f:
	if k != 0 {
		d = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(x)
	l = 0
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	y = 1032
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = K
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = z & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = *(*int64)(unsafe.Add(a, uint32(n+B<<5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(o)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if C != o {
		goto g
	}
d:
	l = d
	goto c
e:
	m.StepsLeft = c - 1
	t = Fn2612(m, f, 24)
	a = m.M
	c = m.StepsLeft
	k = t
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(p)+160))
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	m.StepsLeft = c - 1
	J = Fn3150(m, E, D, l1, 1, F, H, b)
	a = m.M
	c = m.StepsLeft
	if J == 0 {
		l = e
		goto c
	}
	goto d
	goto d
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, N, O, P, Q, y, o, p, R, z, e, S, T, f, q, U int32
	var j, V, W, X, Y, A, Z, aa, r, ab, ac, B, g, s, ad, C int32
	var ae, D, E, h, af, F, t, ag, G, ah, H, ai, I, d, J, aj int32
	var k, ak, al, l, u, v, w, am, an, x, ao, ap, c, aq, K, ar int32
	var as, at, au, av, aw, L, n int32
	var ax int64
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+20)))
	if Q == 1 {
		goto g
	}
	if l2 == 5 {
		goto h
	}
	y = 1078
i:
	o = 0
	m.StepsLeft = b - 1
	p = Fn2653(m, l0, 0, y, o, o)
	a = m.M
	b = m.StepsLeft
	if p == o {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		n = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 0 {
		goto j
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ax = *(*int64)(unsafe.Add(a, uint32(l0+aj<<5+628)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(ak) <= 19 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = (0-u)&7 + u
	w = v + 20
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(am) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	if v != 0 {
		c = v
		goto e
	}
d:
	m.StepsLeft = b - 1
	an = Fn2611(m, k, 20)
	a = m.M
	b = m.StepsLeft
	x = an
m:
	if x != 0 {
		c = x
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+73)) = uint8(ap)
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return n
h:
	y = 1058
	goto i
j:
	e = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if S == 1148 {
		goto o
	}
	f = e
p:
	q = 0
	U = m.G0
	j = U - 16
	m.G0 = j
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch V - 1023 {
	case 0:
		goto q
	default:
	case 7:
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E == 0 {
		goto a
	}
	h = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch af - 1097 {
	case 0:
		G = h
		goto t
	case 1:
		F = 16
		goto u
	default:
	}
	F = 20
u:
	t = *(*int32)(unsafe.Add(a, uint32(h+F)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ag != 1148 {
		H = t
		goto v
	}
	G = t
t:
	ah = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = ah
v:
	m.StepsLeft = b - 1
	ai = Fn2748(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto w
	}
	d = 0
b:
	m.G0 = j + 16
	if d == 0 {
		n = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		e = J
		goto n
	}
	goto k
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = T
	goto p
a:
	d = 1
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if B == 0 {
		goto a
	}
	g = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if s == 1024 {
		goto f
	}
	if s != 1148 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = ad
A:
	m.StepsLeft = b - 1
	ae = Fn2748(m, l0, C)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto f
	}
	d = 0
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Z = Fn1766(m, Y, A)
	a = m.M
	b = m.StepsLeft
	switch Z {
	case 0:
		d = q
		goto b
	case 1:
		goto a
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	r = Fn3183(m, aa+240, A)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = r
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, j)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
		d = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+73)) = uint8(ac)
	d = q
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D != 0 {
		g = D
		goto x
	}
	goto a
y:
	if s != 1097 {
		C = g
		goto A
	}
	goto z
w:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == 0 {
		goto a
	}
	h = I
	goto s
e:
	aq = 1086
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = ar & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_extend_i32_u(l1) | ax&-4294967296
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)+40))
	m.StepsLeft = b - 1
	aw = Fn1762(m, av, c)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto B
	}
	L = K
C:
	n = L
	goto c
l:
	m.StepsLeft = b - 1
	al = Fn2612(m, k, 20)
	a = m.M
	b = m.StepsLeft
	x = al
	goto m
B:
	L = c
	goto C
}
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, N, O, P, Q, y, o, p, R, z, e, S, T, f, q, U int32
	var j, V, W, X, Y, A, Z, aa, r, ab, ac, B, g, s, ad, C int32
	var ae, D, E, h, af, F, t, ag, G, ah, H, ai, I, d, J, aj int32
	var k, ak, al, l, u, v, w, am, an, x, ao, ap, c, aq, K, ar int32
	var as, at, au, av, aw, L, n int32
	var ax int64
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+20)))
	if Q == 1 {
		goto g
	}
	if l2 == 5 {
		goto h
	}
	y = 1078
i:
	o = 0
	m.StepsLeft = b - 1
	p = Fn2842(m, l0, 0, y, o, o)
	a = m.M
	b = m.StepsLeft
	if p == o {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		n = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 0 {
		goto j
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ax = *(*int64)(unsafe.Add(a, uint32(l0+aj<<5+628)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(ak) <= 19 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = (0-u)&7 + u
	w = v + 20
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(am) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	if v != 0 {
		c = v
		goto e
	}
d:
	m.StepsLeft = b - 1
	an = Fn2611(m, k, 20)
	a = m.M
	b = m.StepsLeft
	x = an
m:
	if x != 0 {
		c = x
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+73)) = uint8(ap)
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return n
h:
	y = 1058
	goto i
j:
	e = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if S == 1148 {
		goto o
	}
	f = e
p:
	q = 0
	U = m.G0
	j = U - 16
	m.G0 = j
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch V - 1023 {
	case 0:
		goto q
	default:
	case 7:
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E == 0 {
		goto a
	}
	h = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch af - 1097 {
	case 0:
		G = h
		goto t
	case 1:
		F = 16
		goto u
	default:
	}
	F = 20
u:
	t = *(*int32)(unsafe.Add(a, uint32(h+F)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ag != 1148 {
		H = t
		goto v
	}
	G = t
t:
	ah = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = ah
v:
	m.StepsLeft = b - 1
	ai = Fn2894(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto w
	}
	d = 0
b:
	m.G0 = j + 16
	if d == 0 {
		n = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		e = J
		goto n
	}
	goto k
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = T
	goto p
a:
	d = 1
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if B == 0 {
		goto a
	}
	g = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if s == 1024 {
		goto f
	}
	if s != 1148 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = ad
A:
	m.StepsLeft = b - 1
	ae = Fn2894(m, l0, C)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto f
	}
	d = 0
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Z = Fn1766(m, Y, A)
	a = m.M
	b = m.StepsLeft
	switch Z {
	case 0:
		d = q
		goto b
	case 1:
		goto a
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	r = Fn3183(m, aa+240, A)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = r
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, j)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
		d = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+73)) = uint8(ac)
	d = q
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D != 0 {
		g = D
		goto x
	}
	goto a
y:
	if s != 1097 {
		C = g
		goto A
	}
	goto z
w:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == 0 {
		goto a
	}
	h = I
	goto s
e:
	aq = 1086
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = ar & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_extend_i32_u(l1) | ax&-4294967296
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)+40))
	m.StepsLeft = b - 1
	aw = Fn1762(m, av, c)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto B
	}
	L = K
C:
	n = L
	goto c
l:
	m.StepsLeft = b - 1
	al = Fn2612(m, k, 20)
	a = m.M
	b = m.StepsLeft
	x = al
	goto m
B:
	L = c
	goto C
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, R int32
	var aa int64
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n<<4
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn2954(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h<<4
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn2987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, f, l, n, c, o, t, u, v, w, x, g, p, h, y int32
	var z, A, q, B, C, D, E, F, i, r, d, G, j, H, I, k int32
	var J int32
	e = l1
	s = m.G0
	f = s - 16
	m.G0 = f
	if e < 0 {
		goto b
	}
	n = l0 + 92
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if 128 <= uint32(e) {
		goto c
	}
	q = c + 1
	if q < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c == D {
		goto e
	}
	i = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
	if uint32(i) <= uint32(c) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(e)
i:
	d = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
g:
	I = m.G0
	k = I - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	m.StepsLeft = b - 1
	J = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = J
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = m.G0
	j = G - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.StepsLeft = b - 1
	H = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = H
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8409645
	l = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l, 133, f)
	a = m.M
	b = m.StepsLeft
	d = l
	goto a
c:
	o = c + 4
	if o < 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(v-c) <= 3 {
		goto l
	}
	g = o
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	if uint32(g) <= uint32(c) {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if p == 0 {
		goto n
	}
	h = p + c
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(e)
	y = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(y)
	z = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(z)
	A = int32(uint32(e)>>24) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(A)
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(u)
	d = 0
	goto a
l:
	m.StepsLeft = b - 1
	w = Fn3002(m, n, 4)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		g = x + 4
		goto m
	}
	d = 0
	goto a
n:
	d = 0
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+74)) = uint8(C)
	d = 0
	goto a
e:
	m.StepsLeft = b - 1
	E = Fn3002(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		i = F + 1
		goto f
	}
	d = 0
	goto a
h:
	d = 0
	goto a
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, aa int32
	var R int32
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n<<4
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn2954(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h<<4
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn3029(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, x, y, Z, l, z, aa, ab, ac, ad, ae, A, af, ag, n int32
	var ah, o, ai, j, d, h, p, e, aj, ak, i, q, B, r, s, C int32
	var D, E, F, al, G, H, I, J, t, u, v, K, am, L, N, O int32
	var k, P, an, Q, R, S, T, U, w, V, ao, W, ap, X, aq, ar int32
	var Y, as, at, f int32
	var au, av, aw int64
	g = m.G0
	c = g + -64
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if base.B2i32(y&4 == 0)|y&67112960 != 0 {
		goto c
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(x)+33)))
	if Z&512 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = l + 1
	if z < 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == ac {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = 192
	*(*uint8)(unsafe.Add(a, uint32(af+l))) = uint8(ag)
	n = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	o = ah + n
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = o
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(o) <= uint32(ai) {
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = o
	f = n
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 536870925
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	d = g + -16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	p = 536870925
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if aj != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == 0 {
		goto a
	}
	k = e + 8
	P = O << 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if an == p {
		U = k
		w = j
		goto d
	}
	Q = 16
	R = P - Q
	if R != 0 {
		k = k + Q
		P = R
		goto k
	}
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	X = 0
	if base.B2i32(ap == X)|0 == X {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ar != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3088(m, g+-40, h, l0, 536870925)
	a = m.M
	b = m.StepsLeft
n:
	Y = 0
	m.StepsLeft = b - 1
	as = Fn3141(m, g+-60)
	a = m.M
	b = m.StepsLeft
	if as == Y {
		f = Y
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn3193(m, g+-32, 536871163)
	a = m.M
	b = m.StepsLeft
	f = at
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+74)) = uint8(ab)
	f = 0
	goto b
h:
	m.StepsLeft = b - 1
	ad = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		A = ae + 1
		goto i
	}
	f = 0
	goto b
d:
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(V)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	if w != 0 {
		goto o
	}
	W = U
p:
	au = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	goto e
f:
	if uint32(S) < 2 {
		goto a
	}
	U = 0
	w = T
	goto d
j:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = 684797540
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(uint32(q) >> (uint(B) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(i+r<<2)))
	if s == 0 {
		goto a
	}
	C = 32 - B
	if i != 0 {
		goto q
	}
	D = 0
r:
	E = i + D<<2
	if q == s&-2 {
		goto s
	}
t:
	G = -1
	H = int32(int64(G<<(uint(C)%32)) ^ int64(G))
	I = H & (r + 1)
	J = *(*int32)(unsafe.Add(a, uint32(i+I<<2)))
	if J == 0 {
		goto a
	}
	t = 2
	u = I
	v = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == v&-2 {
		goto v
	}
w:
	L = (t + u) & H
	N = *(*int32)(unsafe.Add(a, uint32(i+L<<2)))
	if N != 0 {
		t = t + 1
		u = L
		v = N
		goto u
	}
	goto a
q:
	D = int32(1) << (uint(C) % 32)
	goto r
s:
	F = E + r<<4
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == al {
		S = s
		T = F
		goto f
	}
	goto t
v:
	K = E + u<<4
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if p == am {
		S = v
		T = K
		goto f
	}
	goto w
o:
	W = w
	goto p
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	av = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	goto e
m:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	goto n
}
func Fn3080(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, w, x, h, i, j, k, l, n, o, p, q, r, e int32
	var s, y, z, f, t, u, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+292))
		if d == 0 {
		} else {
			g = 1
			w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(g)))
			if w != g {
			} else {
				m.StepsLeft = a - 1
				x = Fn2132(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, x)
				b = m.M
				a = m.StepsLeft
			}
		}
		m.StepsLeft = a - 1
		Fn3245(m, c+288)
		b = m.M
		a = m.StepsLeft
		h = *(*int32)(unsafe.Add(b, uint32(c)+272))
		if h != 4 {
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+256))
		if i != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, i)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		j = *(*int32)(unsafe.Add(b, uint32(c)+224))
		if j != 16 {
			m.StepsLeft = a - 1
			Fn1062(m, j)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		k = *(*int32)(unsafe.Add(b, uint32(c)+212))
		if k != 16 {
			m.StepsLeft = a - 1
			Fn1062(m, k)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		l = *(*int32)(unsafe.Add(b, uint32(c)+200))
		if l != 8 {
			m.StepsLeft = a - 1
			Fn1062(m, l)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(b, uint32(c)+184))
		if n != c+196 {
			m.StepsLeft = a - 1
			Fn1062(m, n)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		o = *(*int32)(unsafe.Add(b, uint32(c)+152))
		if o != c+164 {
			m.StepsLeft = a - 1
			Fn1062(m, o)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		p = *(*int32)(unsafe.Add(b, uint32(c)+108))
		if p != c+120 {
			m.StepsLeft = a - 1
			Fn1062(m, p)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		q = *(*int32)(unsafe.Add(b, uint32(c)+96))
		if q != 36 {
			m.StepsLeft = a - 1
			Fn1062(m, q)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		r = *(*int32)(unsafe.Add(b, uint32(c)+64))
		if r != c+76 {
			m.StepsLeft = a - 1
			Fn1062(m, r)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)+60))
		if e == 0 {
		} else {
			s = 1
			y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(e))), base.Ui32(s)))
			if y != s {
			} else {
				m.StepsLeft = a - 1
				z = Fn1119(m, e)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, z)
				b = m.M
				a = m.StepsLeft
			}
		}
		f = c + 8
		m.StepsLeft = a - 1
		Fn2610(m, f)
		b = m.M
		a = m.StepsLeft
		t = *(*int32)(unsafe.Add(b, uint32(c)+24))
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
		if t != 0 {
			m.StepsLeft = a - 1
			Fn2133(m, t)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		u = *(*int32)(unsafe.Add(b, uint32(c)+16))
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		if u != 0 {
			m.StepsLeft = a - 1
			Fn2133(m, u)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		v = *(*int32)(unsafe.Add(b, uint32(f)))
		*(*int32)(unsafe.Add(b, uint32(f))) = 0
		if v != 0 {
			m.StepsLeft = a - 1
			Fn2133(m, v)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, ab, ac, d, ad, ae, af, ag, ah, ai, H, t, j, I, k, h int32
	var J, aj, ak, al, l, K, L, u, am, v, N, i, O, an, ao, ap int32
	var n, P, aq, ar, as, g, at, b, f, au, Q, av, aw, o, R, ax int32
	var ay, az, aA, aB, S, w, aC, aD, aE, x, T, aF, y, p, aG, aH int32
	var z, aI, A, q, U, aJ, aK, aL, aM, aN, V, B, aO, aP, aQ, W int32
	var aR, C, r, aS, aT, D, aU, E, aV, aW, X, aX, aY, aZ, e, s int32
	var Y, a0, a1, a2, a3, a4, Z, a5, a6, aa, a7, a8, F int32
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	ac = Fn2985(m, ab, l2)
	a = m.M
	c = m.StepsLeft
	if ac == G {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+380)))
	if ad == 0 {
		b = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	if ae&1 != 0 {
		b = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+292))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if af == ag {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+172))
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = t - H
	if base.B2i32(0 < H) == base.B2i32(j < t) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c
	return F
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[24]))))
	if au&64 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = q + 1
	if U < 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == aL {
		goto p
	}
	V = U
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	B = f << 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[25]))))
	if aO&1 != 0 {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(aQ+q))) = uint8(f)
	W = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[26]))))
	if 0 <= W {
		r = W
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aR+q)+1)))
	if 3 <= uint32(f-131) {
		goto t
	}
	r = C + 3
d:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	D = aS + (aT - r)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	aU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aU) < uint32(D) {
		goto u
	}
v:
	E = 1
f:
	if E != 0 {
		goto g
	}
	m.StepsLeft = c
	return 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+296))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if ah == ai {
		b = d
		goto b
	}
	goto l
a:
	if g == 0 {
		F = G
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = at
	goto b
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+74)) = uint8(as)
	g = 0
	goto a
w:
	m.StepsLeft = c - 1
	Fn10874(m, i, n)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = c - 1
	Fn10874(m, h, l)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = d + 92
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = t
	if 16 <= j {
		goto y
	}
	N = j
z:
	i = *(*int32)(unsafe.Add(a, uint32(d)+100))
	O = i + 1
	if O < 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if i == an {
		goto A
	}
	n = O
B:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = n
	if uint32(n) <= uint32(i) {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if P == 0 {
		goto C
	}
	aq = N&15 | 80
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = -1
	g = 1
	goto a
y:
	k = j
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+100))
	J = h + 1
	if J < 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if h == aj {
		goto E
	}
	l = J
F:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = l
	if uint32(l) <= uint32(h) {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if K == 0 {
		goto G
	}
	L = 127
	if uint32(L) <= uint32(k) {
		goto H
	}
	u = k
I:
	am = u | 128
	*(*uint8)(unsafe.Add(a, uint32(K+h))) = uint8(am)
	v = k - u
	if 15 < v {
		k = v
		goto D
	}
	N = v
	goto z
E:
	m.StepsLeft = c - 1
	ak = Fn3002(m, I, 1)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(d)+100))
		l = al + 1
		goto F
	}
	g = 0
	goto a
G:
	g = 0
	goto a
H:
	u = L
	goto I
A:
	m.StepsLeft = c - 1
	ao = Fn3002(m, I, 1)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(d)+100))
		n = ap + 1
		goto B
	}
	g = 0
	goto a
C:
	g = 0
	goto a
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aV&252 == 124 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 13
	F = 1
	goto c
n:
	Q = 255
	av = l1 & Q
	aw = int32(uint32(l1)>>8) & Q
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = o + 3
	if R < 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(az-o) <= 2 {
		goto M
	}
	S = R
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	w = f << 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	if aC&1 != 0 {
		goto O
	}
P:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = aE + o
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(f)
	T = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	if 0 <= T {
		p = T
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aF+o)+1)))
	if 3 <= uint32(f-131) {
		goto Q
	}
	p = y + 3
e:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	z = aG + (aH - p)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	aI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aI) < uint32(z) {
		goto R
	}
S:
	A = 1
i:
	if A != 0 {
		goto g
	}
	m.StepsLeft = c
	return 0
L:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+74)) = uint8(ay)
	A = 0
	goto i
M:
	m.StepsLeft = c - 1
	aA = Fn2959(m, b+12, 3)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
		S = aB + 3
		goto N
	}
	A = 0
	goto i
O:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aD + 1
	goto P
Q:
	if f == 227 {
		p = y
		goto e
	}
	p = y + 2
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	goto S
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+74)) = uint8(aK)
	E = 0
	goto f
p:
	m.StepsLeft = c - 1
	aM = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
		V = aN + 1
		goto q
	}
	E = 0
	goto f
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aP + 1
	goto s
t:
	if f == 227 {
		r = C
		goto d
	}
	r = C + 2
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	goto v
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+396))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	m.StepsLeft = c - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, X, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = s + 5
	if Y < 0 {
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(a2-s) <= 4 {
		goto U
	}
	Z = Y
V:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = 235
	*(*uint8)(unsafe.Add(a, uint32(a5+s))) = uint8(a6)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+184))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(a7) < uint32(aa) {
		goto W
	}
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(a8+s)+1)) = aZ
	goto K
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+74)) = uint8(a1)
	m.StepsLeft = c
	return 0
U:
	m.StepsLeft = c - 1
	a3 = Fn11124(m, e+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if a3 == 0 {
		F = 0
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = a4 + 5
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aa
	goto X
}
func Fn3097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, R int32
	var aa int64
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n<<4
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn2954(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h<<4
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn3204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, as, at, J, au, av, aw, ax, K, L, z, k, c, d, ay int32
	var az, N, O, aA, n, P, Q, R, S, aB, aC, p, q, r, aD, aE int32
	var aF, T, aG, U, s, V, W, X, Y, aH, A, aI, t, B, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, Z, aR, g, aa, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, ab, a0, ac, ad, C, l, e, f, a1, a2, ae, af, a3, o int32
	var ag, ah, ai, aj, a4, a5, u, v, w, a6, a7, a8, ak, a9, al, x int32
	var am, an, ao, ap, ba, D, bb, y, E, bc, bd, be, bf, bg, bh, bi int32
	var bj, aq, bk, h, bl, i, F, bm, bn, bo, ar, bp, j, G, bq int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	switch H {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if H != 2 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = l1 + 4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	switch a0 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bp = m.G0
	j = bp - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8612027
	G = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, G, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	bq = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, bq, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = G
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	switch aa {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if aa != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if I == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch I - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto c
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b
	return base.B2i32(as == at)
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(L)+100))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k&-268435456 == 268435456 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+112))
	B = k & -268238848
	if B != 537001984 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+k&65535<<2)))
	g = aO
a:
	if g == 0 {
		goto n
	}
	m.StepsLeft = b
	return base.B2i32(g == J)
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ax = Fn3176(m, au, av, J, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ax
d:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aR+d<<2))) = p
	g = p
	goto a
v:
	m.StepsLeft = b - 1
	Fn10874(m, d, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, d, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = Z
	goto a
t:
	d = k & 268435455
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) < uint32(ay) {
		goto x
	}
y:
	O = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if uint32(O) <= uint32(d) {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)+32))
	n = *(*int32)(unsafe.Add(a, uint32(aA+d<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P | 4
	Q = n + 12
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if P&1 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aC = Fn6723(m, z, S, Q, R)
	a = m.M
	b = m.StepsLeft
	p = aC
A:
	if p == 0 {
		goto B
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) < uint32(q) {
		goto d
	}
	r = d - q + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aD-q) < uint32(r) {
		goto C
	}
	T = q
D:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	U = 2
	s = aG + T<<(uint(U)%32)
	V = s + r<<(uint(U)%32)
	W = s + 4
	if uint32(W) < uint32(V) {
		goto E
	}
	X = W
F:
	Y = (X+(s^-1))&-4 + 4
	if Y != 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aH + r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	if uint32(A) <= uint32(d) {
		goto v
	}
	goto d
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(az+d<<2)))
	if N != 0 {
		Z = N
		goto e
	}
	goto y
z:
	m.StepsLeft = b - 1
	aB = Fn6722(m, z, S, Q, R)
	a = m.M
	b = m.StepsLeft
	p = aB
	goto A
B:
	g = 0
	goto a
I:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+73)) = uint8(aI)
	g = 0
	goto a
C:
	m.StepsLeft = b - 1
	aE = Fn1587(m, c, r)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aF
	goto D
E:
	X = V
	goto F
G:
	base.MemoryFill(m, s, int32(0), Y)
	goto H
J:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+k&255<<2)+uint32(_consts[30])))
	Z = aQ
	goto e
u:
	if B == 536936448 {
		aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
		aM = *(*int32)(unsafe.Add(a, uint32(aL+k&255<<2)+uint32(_consts[19])))
		g = aM
		goto a
	}
	if B != 536870912 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+k&65535<<2)))
	g = aK
	goto a
p:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return base.B2i32(aX == aY)
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aW = Fn3176(m, aS, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aW
f:
	m.StepsLeft = b
	return base.B2i32(ar == aZ)
m:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ar = bo
	goto f
l:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if bn != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l&-268435456 == 268435456 {
		goto K
	}
	y = *(*int32)(unsafe.Add(a, uint32(C)+112))
	E = l & -268238848
	if E != 537001984 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+l&65535<<2)))
	h = bh
b:
	if h != 0 {
		ar = h
		goto f
	}
	bl = m.G0
	i = bl - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8600972
	F = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, F, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, bm, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = F
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(bk+f<<2))) = u
	h = u
	goto b
M:
	m.StepsLeft = b - 1
	Fn10874(m, f, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn10874(m, f, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = aq
	goto b
K:
	f = l & 268435455
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(f) < uint32(a1) {
		goto O
	}
P:
	af = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if uint32(af) <= uint32(f) {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	o = *(*int32)(unsafe.Add(a, uint32(a3+f<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag | 4
	ah = o + 12
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if ag&1 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a5 = Fn6723(m, C, aj, ah, ai)
	a = m.M
	b = m.StepsLeft
	u = a5
R:
	if u == 0 {
		goto S
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(f) < uint32(v) {
		goto g
	}
	w = f - v + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a6-v) < uint32(w) {
		goto T
	}
	ak = v
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	al = 2
	x = a9 + ak<<(uint(al)%32)
	am = x + w<<(uint(al)%32)
	an = x + 4
	if uint32(an) < uint32(am) {
		goto V
	}
	ao = an
W:
	ap = (ao+(x^-1))&-4 + 4
	if ap != 0 {
		goto X
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = ba + w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	if uint32(D) <= uint32(f) {
		goto M
	}
	goto g
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(a2+f<<2)))
	if ae != 0 {
		aq = ae
		goto h
	}
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn6722(m, C, aj, ah, ai)
	a = m.M
	b = m.StepsLeft
	u = a4
	goto R
S:
	h = 0
	goto b
Z:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+73)) = uint8(bb)
	h = 0
	goto b
T:
	m.StepsLeft = b - 1
	a7 = Fn1587(m, e, w)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = a8
	goto U
V:
	ao = am
	goto W
X:
	base.MemoryFill(m, x, int32(0), ap)
	goto Y
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+l&255<<2)+uint32(_consts[30])))
	aq = bj
	goto h
L:
	if E == 536936448 {
		be = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
		bf = *(*int32)(unsafe.Add(a, uint32(be+l&255<<2)+uint32(_consts[19])))
		h = bf
		goto b
	}
	if E != 536870912 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+l&65535<<2)))
	h = bd
	goto b
}
func Fn3221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, R int32
	var aa int64
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n*12
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn1127(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h*12
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn3222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, R int32
	var aa int64
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n*12
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn1127(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h*12
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, r, s, j, t, P, Q, u, R, S, c, T, U, V, W int32
	var v, X, h, w, g, x, Y, y, k, Z, d, aa, z, ab, A, l int32
	var B, ac, C, n, D, E, ad, ae, af, e, ag, F, o, G, ah, H int32
	var ai, I, p, J, aj, ak, K, L, al, i, q, N, am int32
	var an int64
	_, _ = W, ad
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	r = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if r == 99 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = S + 832
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+68))
	V = *(*int32)(unsafe.Add(a, uint32(U)+160))
	if V == 0 {
		goto e
	}
f:
	if 4 <= uint32(l1) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[31])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(O+ae))))
	if af != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	o = F + 8
	G = o + l3
	if uint32(G) <= uint32(ag) {
		goto h
	}
	m.StepsLeft = b - 1
	ai = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if ai != 99 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	p = I + 8
	J = l3 + p
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aj) < uint32(J) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = l1 | l4
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	K = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = K
	if K != 200 {
		i = p
		goto b
	}
	L = p
i:
	q = e
	N = L
j:
	am = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = l4
	m.StepsLeft = b
	return N
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8593201
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return i
d:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	j = s + 8
	t = j + l3
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(P) < uint32(t) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = l1 | l4
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	u = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = u
	if u != 200 {
		i = j
		goto b
	}
	q = f
	N = j
	goto j
k:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	al = Fn3396(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	i = al
	goto b
e:
	an = *(*int64)(unsafe.Add(a, uint32(c)+3216))
	*(*int64)(unsafe.Add(a, uint32(c)+3216)) = an + 1
	m.StepsLeft = b - 1
	Fn3484(m, c, 0, r, 63)
	a = m.M
	b = m.StepsLeft
	W = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	v = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if v != 0 {
		goto l
	}
m:
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	goto f
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = X
	w = v << 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+20))))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+36))
	y = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if y == -1 {
		goto o
	}
	k = y
p:
	if uint32(k) <= uint32(x) {
		goto q
	}
	d = g
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aa != 0 {
		goto c
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if A == -1 {
		goto s
	}
	l = A
t:
	if uint32(l) <= uint32(z) {
		goto u
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+72))))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	C = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if C == -1 {
		goto v
	}
	n = C
w:
	if uint32(B) < uint32(n) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, c, d, 29, B, n)
	a = m.M
	b = m.StepsLeft
c:
	D = 4
	E = w - D
	if E != 0 {
		h = h + D
		w = E
		goto n
	}
	goto m
o:
	k = Y
	goto p
q:
	m.StepsLeft = b - 1
	Fn3485(m, c, g, 6, x, k)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Z
	goto r
s:
	l = ab
	goto t
u:
	m.StepsLeft = b - 1
	Fn3485(m, c, d, 5, z, l)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	n = ac
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = l1 | l4
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	H = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = H
	if H == 200 {
		L = o
		goto i
	}
	i = o
	goto b
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, s, T, t, e, f, u, g, v, w, U, x, y, V, z int32
	var c, A, B, C, D, d, h, E, i, j, F, G, k, H, I, J int32
	var l, K, n, o, p, W, L, N, q, O, X, P, Q, Y, Z, aa int32
	var R int32
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - t
	f = int32(1) << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	g = r
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(s+T) {
		goto c
	}
	z = t
	c = u
	A = e
	B = f
d:
	C = -2
	D = S * -480352335
	if uint32(D) <= 1 {
		goto e
	}
	d = D & C
f:
	h = int32(uint32(d) >> (uint(z) % 32))
	E = 2
	i = c + h<<(uint(E)%32)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) < uint32(E) {
		goto g
	}
	G = -1
	k = 1
	H = h
	I = i
	J = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J | l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (k + H) & int32(int64(G<<(uint(A)%32))^int64(G))
	o = K + n<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l) < uint32(p) {
		k = k + l
		H = n
		I = o
		J = p
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = o
	N = p
	q = K + int32(1)<<(uint(32-W)%32)<<2 + n<<3
i:
	O = 1
	if N == O {
		goto j
	}
	Q = d
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 1
	R = O
l:
	m.StepsLeft = b
	return R
a:
	g = f
	goto b
c:
	v = 2
	if uint32(s) < uint32(int32(uint32(g)>>(uint(v)%32))) {
		goto m
	}
	w = f
n:
	m.StepsLeft = b - 1
	U = Fn2608(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		R = r
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = x
	c = V
	A = y
	B = int32(1) << (uint(y) % 32)
	goto d
m:
	w = v << (uint(e) % 32)
	goto n
e:
	d = C
	goto f
g:
	if c != 0 {
		goto o
	}
	F = 0
p:
	L = i
	N = j
	q = c + F<<2 + h<<3
	goto i
o:
	F = B
	goto p
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X - P
	Q = d | P
	goto k
}
func Fn3422(m *base.Module, l0 int32, l1 int32) {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, H, l, n, o, at, au, I, av, f, J, K, L, p, N int32
	var O, h, q, r, P, aw, Q, R, s, S, T, U, t, u, V, ax int32
	var v, W, X, g, e, ay, az, c, w, i, Y, aA, Z, aa, j, aB int32
	var ab, ac, ad, ae, x, y, z, A, B, aC, C, k, aD, D, E, aE int32
	var aF, af, ag, aG, aH, aI, F, aJ, ah, ai, aj, aK, aL, ak, al, aM int32
	var aN, aO, am, an, aP, aQ, ao, aR, aS, ap, aT, aU, aV, aW, G, aX int32
	var aY, aq, aZ int32
	_, _, _, _, _, _, _ = aD, aH, aI, aL, aN, aX, aZ
	as = m.G0
	d = as - 16
	m.G0 = d
	if l1&1048575 == 0 {
		goto g
	}
	F = l1 & -1048576
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F|int32(uint32(l1)>>17)&4)+192))))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+152))))
	if int32(uint32(aJ)>>(uint(int32(uint32(l1)>>14))%32))&1 != 0 {
		goto h
	}
	if ah != 0 {
		goto a
	}
	ak = int32(1) << (uint(int32(uint32(l1)>>12)) % 32)
	al = F + int32(uint32(l1)>>15)&28
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+20))))
	if ak&aM != 0 {
		goto a
	}
	aN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(al+20))), base.Ui32(ak)))
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	aO = m.G1
	am = 40
	*(*int32)(unsafe.Add(a, uint32(aO+am))) = E
	an = 8530192
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+am)))
	m.StepsLeft = b - 1
	ao = Fn927(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	if aR < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aS = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ap = aS
k:
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aV == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aW = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	G = 25925896
	m.StepsLeft = b - 1
	aX = Fn985(m, an, aW, 1, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, G)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	aY = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	aq = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ao, aY, 1, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aU
	*(*int32)(unsafe.Add(a, _consts[33])) = aT
	if base.B2i32(ap == 0) == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l + 6328
	o = d + 8
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	if at != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))))
	K = 32 - J
	if f != 0 {
		goto q
	}
	L = 0
r:
	p = f + L<<2
	N = -2
	O = l1 * -480352335
	if uint32(O) <= 1 {
		goto s
	}
	h = O & N
t:
	q = int32(uint32(h) >> (uint(J) % 32))
	r = p + q<<3
	P = *(*int32)(unsafe.Add(a, uint32(f+q<<2)))
	if P == 0 {
		g = r
		goto b
	}
	if h == P&-2 {
		goto u
	}
v:
	Q = -1
	R = int32(int64(Q<<(uint(K)%32)) ^ int64(Q))
	s = R & (q + 1)
	S = p + s<<3
	T = *(*int32)(unsafe.Add(a, uint32(f+s<<2)))
	if T == 0 {
		g = S
		goto b
	}
	U = s
	t = 2
	u = S
	V = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == V&-2 {
		goto x
	}
y:
	v = (U + t) & R
	W = p + v<<3
	X = *(*int32)(unsafe.Add(a, uint32(f+v<<2)))
	if X != 0 {
		U = v
		t = t + 1
		u = W
		V = X
		goto w
	}
	g = W
b:
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if az != 0 {
		goto z
	}
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aE != 0 {
		goto a
	}
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576)+152))))
	if aF != 0 {
		goto e
	}
	af = int32(1) << (uint(int32(uint32(e)>>4)) % 32)
	ag = e&-16384 | int32(uint32(e)>>7)&124
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if af&aG != 0 {
		goto e
	}
	aH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(af)))
e:
	aI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto a
B:
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay+40))) = I
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if au != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.StepsLeft = b - 1
	I = Fn1044(m, n)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto B
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(av)
	goto p
q:
	L = int32(1) << (uint(K) % 32)
	goto r
s:
	h = N
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if aw == l1 {
		g = r
		goto b
	}
	goto v
x:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == l1 {
		g = u
		goto b
	}
	goto y
z:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = i & 128
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = i & 15
	if Z == w {
		y = w
		z = w
		goto c
	}
	aa = m.G1
	j = aa + 52
	aB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB != ab&1073741823 {
		D = 63
		goto d
	}
	if i&3 != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac - 1
	E = 0
D:
	if E != 0 {
		goto i
	}
	goto A
d:
	E = D
	goto D
c:
	A = c + 4
E:
	ar++
	if ar&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	aC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(B), base.Ui32(y)))
	if B != aC {
		goto E
	}
	C = 0
	if base.B2i32(Z == C)|base.B2i32(Y == C) == C {
		goto F
	}
G:
	k = 0
	if base.B2i32(aA == k)&base.B2i32(k <= B) != 0 {
		D = k
		goto d
	}
	aD = base.AtomicNotify(m, A, int32(0), int32(1))
	D = k
	goto d
f:
	if Y != 0 {
		goto H
	}
I:
	ad = ab << 1 & (i << 29) >> 31 & 2147483647
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	if x == aa+124 {
		y = ad
		z = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x-4))) = ae
	y = ad
	z = j
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = c + 16
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = 0
	goto G
h:
	if ah != 0 {
		goto a
	}
	ai = int32(1) << (uint(int32(uint32(l1)>>4)) % 32)
	aj = l1&-16384 | int32(uint32(l1)>>7)&124
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if ai&aK != 0 {
		goto a
	}
	aL = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(ai)))
	goto a
j:
	ap = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn3490(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, e, u, v, w, f, x, j, y, z, h, A, d, i, k, B int32
	var C, b, D, l, E, g, n, F, o, G int32
	var H, p, q, r, s, I, J, K int64
	_ = u
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	u = 25950264
	H = *(*int64)(unsafe.Add(a, _consts[38]))
	p = H*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[38])) = p
	v = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(p)>>33)), int32(100))
	if v == 0 {
		goto b
	}
c:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	h = l0 + 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G0
	f = w - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = c - 1
	j = Fn918(m, x, 1, f+8)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	r = 1000000000
	s = base.I64_div_u_s(q, r)
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	I = q - s*r
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(I)
f:
	m.G0 = f + 16
	J = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = J + K*1000000000
	goto c
e:
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(y+40))) = j
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d + 2872
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	k = *(*int32)(unsafe.Add(a, uint32(d)+2876))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+2876)) = h
	B = *(*int32)(unsafe.Add(a, uint32(d)+2868))
	C = *(*int32)(unsafe.Add(a, uint32(d)+2864))
	if uint32(C) <= uint32(B) {
		goto a
	}
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == i {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	n = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = b
	m.StepsLeft = c - 1
	Fn6647(m, g, l1)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+2868))
	o = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+2868)) = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+2864))
	if uint32(o) < uint32(G) {
		goto g
	}
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return
}
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, f, g, e, h, c, D, E, F, s, t, u, i int32
	var G, H, v, I, J, K, L, w, j, x, y, k, l, z, A, n int32
	var N, O, B, P, Q, R, S, C, o, T int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		o = d
		goto b
	}
	q = p << 2
	r = d + q
	if l3 == 0 {
		goto e
	}
	k = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	if A != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	B = 1
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+4)), base.Ui32(B)))
	if P != B {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+348))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	S = Fn5498(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	C = k + 4
	if uint32(C) < uint32(r) {
		k = C
		goto f
	}
	o = d
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (o - T) >> 2
	m.StepsLeft = b
	return
e:
	f = l2
	g = d
	e = d
	h = q - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+792))
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+837)))
	if F != 0 {
		goto a
	}
	s = 0
	if base.B2i32(h == s)&f == s {
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	w = 0
	j = e + 4
k:
	x = 4
	y = g + x
	if uint32(y) < uint32(r) {
		f = w
		g = y
		e = j
		h = h - x
		goto i
	}
	o = j
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	if u != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if i == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+68))
	v = 1
	I = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+4)), base.Ui32(v)))
	if I != v {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+348))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	L = Fn5498(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	w = f
	j = e
	goto k
l:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
	goto m
g:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, l1, l)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn3509(m *base.Module, l0 int32) {
	var aK uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, g, O, P, Q, e, c, aM, aN, r, aO, aP, R, s, S, T int32
	var U, aQ, aR, V, t, W, X, aS, aT, Y, aU, i, j, aV, Z, u int32
	var aa, ab, aW, aX, ac, aY, v, aZ, d, f, a0, a1, w, a2, a3, ad int32
	var x, ae, af, ag, a4, a5, ah, y, ai, aj, a6, a7, ak, a8, k, l int32
	var a9, al, z, am, an, ba, bb, ao, bc, A, n, bd, be, bf, bg, bh int32
	var bi, h, B, o, ap, bj, aq, ar, p, bk, as, at, au, av, C, D int32
	var E, F, G, bl, H, q, bm, I, J, bn, aw, K, ax, bo, bp, bq int32
	var br, ay, bs, az, bt, aA, aB, bu, bv, aC, bw, bx, aD, by, bz, bA int32
	var bB, L, bC, bD, aE, bE, bF, aF, aG, bG, bH, aH, bI, bJ, aI, bK int32
	var bL, bM, bN, N, bO, bP, aJ, bQ int32
	_, _, _, _, _ = bm, bC, bE, bO, bQ
	aL = m.G0
	g = aL - 32
	m.G0 = g
	O = 25954296
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4294967296
	P = g + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	m.StepsLeft = b - 1
	Q = Fn1044(m, O)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto k
	}
	bt = m.G1
	aA = 40
	*(*int32)(unsafe.Add(a, uint32(bt+aA))) = Q
	aB = 8530256
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu+aA)))
	m.StepsLeft = b - 1
	aC = Fn927(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	if bw < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aD = bx
m:
	by = *(*int32)(unsafe.Add(a, _consts[33]))
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bA == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bB = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	L = 25925896
	m.StepsLeft = b - 1
	bC = Fn985(m, aB, bB, 1, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, L)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	bD = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = 25925896
	m.StepsLeft = b - 1
	bE = Fn985(m, aC, bD, 1, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = bz
	*(*int32)(unsafe.Add(a, _consts[33])) = by
	if base.B2i32(aD == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bF = m.G1
	aF = 40
	*(*int32)(unsafe.Add(a, uint32(bF+aF))) = J
	aG = 8530192
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG+aF)))
	m.StepsLeft = b - 1
	aH = Fn927(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	if bI < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aI = bJ
s:
	bK = *(*int32)(unsafe.Add(a, _consts[33]))
	bL = *(*int32)(unsafe.Add(a, _consts[34]))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bM == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bN = Fn1018(m, aG)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	bO = Fn985(m, aG, bN, 1, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, N)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	bP = Fn1018(m, aH)
	a = m.M
	b = m.StepsLeft
	aJ = 25925896
	m.StepsLeft = b - 1
	bQ = Fn985(m, aH, bP, 1, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = bL
	*(*int32)(unsafe.Add(a, _consts[33])) = bK
	if base.B2i32(aI == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = l0 + 3296
	c = l0 + 3400
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = aM + aN
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	aO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if uint32(aO) < uint32(r) {
		goto w
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aP != 0 {
		goto y
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != 0 {
		goto A
	}
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if Y != 0 {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = l0 + 3408
	j = l0 + 3304
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		goto E
	}
F:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if ac != 0 {
		goto G
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))))
	if aZ != 0 {
		goto I
	}
	d = c
J:
	f = l0 + 3348
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	w = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(a2) < uint32(w) {
		goto K
	}
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a3 != 0 {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5 != 0 {
		goto O
	}
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if ak != 0 {
		goto Q
	}
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	k = l0 + 3356
	l = d + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 != 0 {
		goto S
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if ao != 0 {
		goto U
	}
V:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+3300))
	if n != 0 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+3308))
	if bg != 0 {
		goto a
	}
X:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+3468))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+3484))
	if bh|bi == 0 {
		goto Y
	}
a:
	m.StepsLeft = b - 1
	Fn3513(m, l0+4864, g+12)
	a = m.M
	b = m.StepsLeft
Y:
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	B = 0
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = o & 128
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = o & 15
	if aq == B {
		D = B
		E = B
		goto b
	}
	ar = m.G1
	p = ar + 52
	bk = *(*int32)(unsafe.Add(a, uint32(p)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bk != as&1073741823 {
		I = 63
		goto c
	}
	if o&3 != 1 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if at == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at - 1
	J = 0
Z:
	if J != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bn != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P != az {
		goto ac
	}
ad:
	m.G0 = g + 32
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	goto x
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if s != 0 {
		goto ae
	}
	T = l0 + 3312
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	if U == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2133(m, U)
	a = m.M
	b = m.StepsLeft
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto z
ae:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if S == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2133(m, S)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if t != 0 {
		goto af
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if X == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2133(m, X)
	a = m.M
	b = m.StepsLeft
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto B
af:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if W == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2133(m, W)
	a = m.M
	b = m.StepsLeft
	goto e
C:
	m.StepsLeft = b - 1
	Fn2133(m, Y)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if u != 0 {
		goto ag
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if ab == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2133(m, ab)
	a = m.M
	b = m.StepsLeft
f:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto F
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	if aa == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2133(m, aa)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	m.StepsLeft = b - 1
	Fn2133(m, ac)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	d = e
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = w
	goto L
M:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	if x != 0 {
		goto ah
	}
	af = d + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	if ag == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2133(m, ag)
	a = m.M
	b = m.StepsLeft
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto N
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	if ae == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2133(m, ae)
	a = m.M
	b = m.StepsLeft
	goto g
O:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if y != 0 {
		goto ai
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if aj == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2133(m, aj)
	a = m.M
	b = m.StepsLeft
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto P
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	if ai == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2133(m, ai)
	a = m.M
	b = m.StepsLeft
	goto h
Q:
	m.StepsLeft = b - 1
	Fn2133(m, ak)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if z != 0 {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if an == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2133(m, an)
	a = m.M
	b = m.StepsLeft
i:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto T
aj:
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if am == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2133(m, am)
	a = m.M
	b = m.StepsLeft
	goto i
U:
	m.StepsLeft = b - 1
	Fn2133(m, ao)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd != n {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if be != n+16 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+3308))
	if bf == 0 {
		goto X
	}
	goto a
c:
	J = I
	goto Z
b:
	F = h + 4
ak:
	aK++
	if aK&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G), base.Ui32(D)))
	if G != bl {
		goto ak
	}
	H = 0
	if base.B2i32(aq == H)|base.B2i32(ap == H) == H {
		goto al
	}
am:
	q = 0
	if base.B2i32(bj == q)&base.B2i32(q <= G) != 0 {
		I = q
		goto c
	}
	bm = base.AtomicNotify(m, F, int32(0), int32(1))
	I = q
	goto c
j:
	if ap != 0 {
		goto an
	}
ao:
	au = as << 1 & (o << 29) >> 31 & 2147483647
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = C
	if C == ar+124 {
		D = au
		E = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C-4))) = av
	D = au
	E = p
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = h + 16
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
	goto am
aa:
	aw = 0
	K = aw
	ax = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+K)))
	bq = *(*int32)(unsafe.Add(a, _consts[40]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+324))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, bp)
	a = m.M
	b = m.StepsLeft
	ay = ax + 1
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(ay) < uint32(bs) {
		K = K + 4
		ax = ay
		goto ap
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto ad
l:
	aD = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	aI = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn3534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, j, k, w, x, l, n, o, f, y, z, A int32
	var B, p, q, g, C, r, D, E, F, s, h, G, e, i, H, I int32
	var J, K, L, N, O int32
	_, _, _, _ = z, D, K, O
	t = m.G0
	c = t - 16
	m.G0 = c
	d = l1 & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != v {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if int32(1)<<(uint(x)%32)&140 == 0 {
		goto a
	}
b:
	l = int32(uint32(l1) >> 3)
	n = int32(1) << (uint(l) % 32)
	o = d - -64
	f = o + int32(uint32(l1)>>6)&16380 - 256
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if n&y != 0 {
		goto a
	}
	if j == 2 {
		goto e
	}
	p = 1
	q = l&131071 + p
	g = o + int32(uint32(q)>>3)&32764 - 256
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	r = p << (uint(q) % 32)
	if C&r != 0 {
		goto a
	}
	D = 0
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	F = int32(int64(E) | int64(r))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(F))
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h = 0
	if l1 == h {
		e = h
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	e = l0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if H != 1 {
		goto g
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8470205)
	a = m.M
	b = m.StepsLeft
d:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	z = 0
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	B = int32(int64(A) | int64(n))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(B))
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8479317)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn3543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, r, s, t, g, Z, aa, ab, ac, u, v, h, ad, w, ae int32
	var af, ag, ah, c, x, ai, aj, y, z, A, i, ak, al, am, an, B int32
	var C, j, ao, D, ap, aq, ar, as, k, E, at, au, F, av, G, aw int32
	var d, H, ax, ay, I, J, K, l, az, aA, aB, aC, L, N, n, aD int32
	var O, aE, aF, aG, aH, o, P, aI, aJ, Q, aK, R, aL, aM, f, aN int32
	var S, T, U, p, aO, aP, aQ, aR, V, W, q, aS, X, aT, aU, aV int32
	_, _, _, _, _, _, _, _ = aa, ae, al, ap, aA, aE, aP, aT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(uint32(e) >> 3)
	s = int32(1) << (uint(r) % 32)
	t = e&-1048576 | 64
	g = t + int32(uint32(e)>>6)&16380 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if s&Z != 0 {
		goto a
	}
	if Y == 2 {
		goto e
	}
	u = 1
	v = r&131071 + u
	h = t + int32(uint32(v)>>3)&32764 - 256
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	w = u << (uint(v) % 32)
	if ad&w != 0 {
		goto a
	}
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	ag = int32(int64(af) | int64(w))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ag))
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d) < 2 {
		goto a
	}
	H = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if ax != 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	I = int32(uint32(d) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = H - -64
	l = K + int32(uint32(d)>>6)&16380 - 256
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if J&az != 0 {
		goto b
	}
	if ay == 2 {
		goto i
	}
	L = 1
	N = I&131071 + L
	n = K + int32(uint32(N)>>3)&32764 - 256
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	O = L << (uint(N) % 32)
	if aD&O != 0 {
		goto b
	}
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	aG = int32(int64(aF) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(aG))
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aH) < uint32(o+1) {
		goto k
	}
	Q = o
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(aK+Q<<2))) = d | R
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aL + R
a:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	S = int32(uint32(f) >> 3)
	T = int32(1) << (uint(S) % 32)
	U = f&-1048576 | 64
	p = U + int32(uint32(f)>>6)&16380 - 256
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if T&aO != 0 {
		goto c
	}
	if aN == 2 {
		goto m
	}
	V = 1
	W = S&131071 + V
	q = U + int32(uint32(W)>>3)&32764 - 256
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	X = V << (uint(W) % 32)
	if aS&X != 0 {
		goto c
	}
	aT = 0
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aV = int32(int64(aU) | int64(X))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aV))
n:
	m.StepsLeft = b - 1
	Fn3548(m, l0, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
e:
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	ac = int32(int64(ab) | int64(s))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ac))
	goto f
g:
	x = c & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	y = int32(uint32(c) >> 3)
	z = int32(1) << (uint(y) % 32)
	A = x - -64
	i = A + int32(uint32(c)>>6)&16380 - 256
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if z&ak != 0 {
		goto d
	}
	if aj == 2 {
		goto o
	}
	B = 1
	C = y&131071 + B
	j = A + int32(uint32(C)>>3)&32764 - 256
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	D = B << (uint(C) % 32)
	if ao&D != 0 {
		goto d
	}
	ap = 0
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ar = int32(int64(aq) | int64(D))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ar))
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(as) < uint32(k+1) {
		goto q
	}
	F = k
r:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(av+F<<2))) = c | G
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw + G
s:
	goto h
d:
	goto s
o:
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	an = int32(int64(am) | int64(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(an))
	goto p
t:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	E = 0
	m.StepsLeft = b - 1
	at = Fn3528(m, l0+36, int32(1)<<(uint(E-base.I32_clz(k))%32))
	a = m.M
	b = m.StepsLeft
	if at == E {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = au
	goto r
b:
	goto a
i:
	aA = 0
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	aC = int32(int64(aB) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(aC))
	goto j
u:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	P = 0
	m.StepsLeft = b - 1
	aI = Fn3528(m, l0+36, int32(1)<<(uint(P-base.I32_clz(o))%32))
	a = m.M
	b = m.StepsLeft
	if aI == P {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = aJ
	goto l
m:
	aP = 0
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	aR = int32(int64(aQ) | int64(T))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aR))
	goto n
}
func Fn3557(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, r, s, t, g, Z, aa, ab, ac, u, v, h, ad, w, ae int32
	var af, ag, ah, c, x, ai, aj, y, z, A, i, ak, al, am, an, B int32
	var C, j, ao, D, ap, aq, ar, as, k, E, at, au, F, av, G, aw int32
	var d, H, ax, ay, I, J, K, l, az, aA, aB, aC, L, N, n, aD int32
	var O, aE, aF, aG, aH, o, P, aI, aJ, Q, aK, R, aL, aM, f, aN int32
	var S, T, U, p, aO, aP, aQ, aR, V, W, q, aS, X, aT, aU, aV int32
	_, _, _, _, _, _, _, _ = aa, ae, al, ap, aA, aE, aP, aT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(uint32(e) >> 3)
	s = int32(1) << (uint(r) % 32)
	t = e&-1048576 | 64
	g = t + int32(uint32(e)>>6)&16380 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if s&Z != 0 {
		goto a
	}
	if Y == 2 {
		goto e
	}
	u = 1
	v = r&131071 + u
	h = t + int32(uint32(v)>>3)&32764 - 256
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	w = u << (uint(v) % 32)
	if ad&w != 0 {
		goto a
	}
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	ag = int32(int64(af) | int64(w))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ag))
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d) < 2 {
		goto a
	}
	H = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if ax != 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	I = int32(uint32(d) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = H - -64
	l = K + int32(uint32(d)>>6)&16380 - 256
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if J&az != 0 {
		goto b
	}
	if ay == 2 {
		goto i
	}
	L = 1
	N = I&131071 + L
	n = K + int32(uint32(N)>>3)&32764 - 256
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	O = L << (uint(N) % 32)
	if aD&O != 0 {
		goto b
	}
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	aG = int32(int64(aF) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(aG))
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aH) < uint32(o+1) {
		goto k
	}
	Q = o
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(aK+Q<<2))) = d | R
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aL + R
a:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	S = int32(uint32(f) >> 3)
	T = int32(1) << (uint(S) % 32)
	U = f&-1048576 | 64
	p = U + int32(uint32(f)>>6)&16380 - 256
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if T&aO != 0 {
		goto c
	}
	if aN == 2 {
		goto m
	}
	V = 1
	W = S&131071 + V
	q = U + int32(uint32(W)>>3)&32764 - 256
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	X = V << (uint(W) % 32)
	if aS&X != 0 {
		goto c
	}
	aT = 0
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aV = int32(int64(aU) | int64(X))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aV))
n:
	m.StepsLeft = b - 1
	Fn3558(m, l0, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
e:
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	ac = int32(int64(ab) | int64(s))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ac))
	goto f
g:
	x = c & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	y = int32(uint32(c) >> 3)
	z = int32(1) << (uint(y) % 32)
	A = x - -64
	i = A + int32(uint32(c)>>6)&16380 - 256
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if z&ak != 0 {
		goto d
	}
	if aj == 2 {
		goto o
	}
	B = 1
	C = y&131071 + B
	j = A + int32(uint32(C)>>3)&32764 - 256
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	D = B << (uint(C) % 32)
	if ao&D != 0 {
		goto d
	}
	ap = 0
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ar = int32(int64(aq) | int64(D))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ar))
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(as) < uint32(k+1) {
		goto q
	}
	F = k
r:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(av+F<<2))) = c | G
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw + G
s:
	goto h
d:
	goto s
o:
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	an = int32(int64(am) | int64(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(an))
	goto p
t:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	E = 0
	m.StepsLeft = b - 1
	at = Fn3528(m, l0+36, int32(1)<<(uint(E-base.I32_clz(k))%32))
	a = m.M
	b = m.StepsLeft
	if at == E {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = au
	goto r
b:
	goto a
i:
	aA = 0
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	aC = int32(int64(aB) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(aC))
	goto j
u:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	P = 0
	m.StepsLeft = b - 1
	aI = Fn3528(m, l0+36, int32(1)<<(uint(P-base.I32_clz(o))%32))
	a = m.M
	b = m.StepsLeft
	if aI == P {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = aJ
	goto l
m:
	aP = 0
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	aR = int32(int64(aQ) | int64(T))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aR))
	goto n
}
func Fn3570(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, t, u, e, j, d, X, v, k, Y, Z, w, aa, ab, x int32
	var y, z, ac, A, l, B, ad, ae, af, ag, C, D, ah, ai, aj, ak int32
	var al, c, E, am, F, f, g, n, G, H, o, p, an, I, J, K int32
	var L, q, N, O, P, Q, r, i, ao, R, S, T, U, h, ap, V int32
	var aq, ar, as, at int32
	_, _ = ad, aj
	s = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	t = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if t == 1 {
		goto c
	}
	u = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(u) % 32)
	j = s - -64
	d = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if e&X != 0 {
		goto c
	}
	v = u & 131071
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ag&e != 0 {
		goto a
	}
	C = 1
	D = v + C
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(D)%32))&C == ah {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	al = int32(int64(ak) | int64(e))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(al))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == am {
		goto i
	}
	V = E
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+V<<2))) = l1 | 7
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar + 1
a:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(at)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ab&e != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	l = d
	B = e
l:
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	af = ae | B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(af))
	m.StepsLeft = b - 1
	Fn3540(m, w, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	x = 1
	y = v + x
	z = j + int32(uint32(y)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	A = x << (uint(y) % 32)
	if ac&A != 0 {
		goto d
	}
	l = z
	B = A
	goto l
m:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(as)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	h = K
b:
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = ap
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	q = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(q)%32) | base.B2i32(uint32(O) < uint32(q<<(uint(N-base.I32_clz(P-q))%32)-P))
	m.StepsLeft = b - 1
	r = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if r == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+r))) = ao
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = r
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	o = n
	p = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	I = 4
	J = p + I
	if uint32(J) < uint32(G<<2+H) {
		o = o + I
		p = J
		goto t
	}
	goto e
	goto e
}
func Fn3573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aq, A, B, f, n, d, ar, C, o, as, at, e, au, av, D int32
	var E, F, aw, G, p, H, ax, ay, az, aA, g, I, J, K, q, aB int32
	var aC, aD, aE, L, N, r, aF, O, aG, aH, aI, aJ, P, Q, aK, h int32
	var aL, R, S, T, s, aM, aN, aO, aP, U, V, t, aQ, W, aR, aS int32
	var aT, aU, X, Y, aV, aW, aX, aY, aZ, c, Z, a0, aa, i, j, u int32
	var ab, ac, v, w, a1, ad, ae, af, ag, x, ah, ai, aj, ak, y, l int32
	var a2, al, am, an, ao, k, a3, ap, a4, a5, a6, a7 int32
	_, _, _, _, _, _ = ax, aC, aG, aN, aR, aX
	z = l1 & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	A = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if A == 1 {
		goto e
	}
	B = int32(uint32(l1) >> 3)
	f = int32(1) << (uint(B) % 32)
	n = z - -64
	d = n + int32(uint32(l1)>>6)&16380 - 256
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if f&ar != 0 {
		goto e
	}
	C = B & 131071
	if int32(1)<<(uint(A)%32)&12 != 0 {
		goto i
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if aU&f != 0 {
		goto b
	}
	X = 1
	Y = C + X
	aV = 0
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(aW)>>(uint(Y)%32))&X == aV {
		goto b
	}
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	aZ = int32(int64(aY) | int64(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aZ))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == a0 {
		goto j
	}
	ap = Z
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a4+ap<<2))) = l1 | 5
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5 + 1
b:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(a7)
e:
	m.StepsLeft = b
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(o)+104))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = at
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if av&f != 0 {
		goto a
	}
	if au != 2 {
		goto l
	}
	p = d
	H = f
m:
	ax = 0
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	az = ay | H
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(az))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(uint32(g) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = g&-1048576 | 64
	q = K + int32(uint32(g)>>6)&16380 - 256
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if J&aB != 0 {
		goto d
	}
	if aA == 2 {
		goto n
	}
	L = 1
	N = I&131071 + L
	r = K + int32(uint32(N)>>3)&32764 - 256
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	O = L << (uint(N) % 32)
	if aF&O != 0 {
		goto d
	}
	aG = 0
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aI = int32(int64(aH) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aI))
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if P != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(Q) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3530(m, e, Q)
	a = m.M
	b = m.StepsLeft
d:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aK&16 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	R = int32(uint32(h) >> 3)
	S = int32(1) << (uint(R) % 32)
	T = h&-1048576 | 64
	s = T + int32(uint32(h)>>6)&16380 - 256
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if S&aM != 0 {
		goto a
	}
	if aL == 2 {
		goto r
	}
	U = 1
	V = R&131071 + U
	t = T + int32(uint32(V)>>3)&32764 - 256
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	W = U << (uint(V) % 32)
	if aQ&W != 0 {
		goto a
	}
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aT = int32(int64(aS) | int64(W))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aT))
s:
	m.StepsLeft = b - 1
	Fn3548(m, e, h)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = as
	goto b
l:
	D = 1
	E = C + D
	F = n + int32(uint32(E)>>3)&32764 - 256
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	G = D << (uint(E) % 32)
	if aw&G != 0 {
		goto a
	}
	p = F
	H = G
	goto m
n:
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aE = int32(int64(aD) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aE))
	goto o
p:
	m.StepsLeft = b - 1
	Fn3530(m, e, P)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	aP = int32(int64(aO) | int64(S))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(aP))
	goto s
t:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a6)
	goto b
j:
	aa = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 4 {
		goto u
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 0 {
		goto w
	}
f:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	k = af
c:
	if k == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = a3
	goto k
g:
	k = ao
	goto c
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	ao = 1
	goto g
x:
	x = 1
	ah = 0
	ai = 3
	aj = j << (uint(ai) % 32)
	ak = j<<(uint(x)%32) | base.B2i32(uint32(ai) < uint32(x<<(uint(ah-base.I32_clz(aj-x))%32)-aj))
	m.StepsLeft = b - 1
	y = Fn1061(m, ak<<2)
	a = m.M
	b = m.StepsLeft
	if y == ah {
		ao = aa
		goto g
	}
	l = aa
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(l+y))) = a2
	al = l + 4
	if uint32(i+al) < uint32(i+j<<2) {
		l = al
		goto y
	}
	am = y
	an = ak
	goto h
z:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		am = ag
		an = 1
		goto h
	}
	k = 0
	goto c
u:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto z
	}
	if uint32(j) < 268435456 {
		goto x
	}
	k = 0
	goto c
v:
	k = 0
	goto c
w:
	ac = 4
	v = u
	w = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	ad = 4
	ae = w + ad
	if uint32(ae) < uint32(ab<<2+ac) {
		v = v + ad
		w = ae
		goto A
	}
	goto f
	goto f
}
func Fn3577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, t, u, e, j, d, X, v, k, Y, Z, w, aa, ab, x int32
	var y, z, ac, A, l, B, ad, ae, af, ag, C, D, ah, ai, aj, ak int32
	var al, c, E, am, F, f, g, n, G, H, o, p, an, I, J, K int32
	var L, q, N, O, P, Q, r, i, ao, R, S, T, U, h, ap, V int32
	var aq, ar, as, at int32
	_, _ = ad, aj
	s = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	t = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if t == 1 {
		goto c
	}
	u = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(u) % 32)
	j = s - -64
	d = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if e&X != 0 {
		goto c
	}
	v = u & 131071
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ag&e != 0 {
		goto a
	}
	C = 1
	D = v + C
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(D)%32))&C == ah {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	al = int32(int64(ak) | int64(e))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(al))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == am {
		goto i
	}
	V = E
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+V<<2))) = l1 | 7
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar + 1
a:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(at)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ab&e != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	l = d
	B = e
l:
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	af = ae | B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(af))
	m.StepsLeft = b - 1
	Fn3548(m, w, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	x = 1
	y = v + x
	z = j + int32(uint32(y)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	A = x << (uint(y) % 32)
	if ac&A != 0 {
		goto d
	}
	l = z
	B = A
	goto l
m:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(as)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	h = K
b:
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = ap
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	q = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(q)%32) | base.B2i32(uint32(O) < uint32(q<<(uint(N-base.I32_clz(P-q))%32)-P))
	m.StepsLeft = b - 1
	r = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if r == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+r))) = ao
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = r
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	o = n
	p = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	I = 4
	J = p + I
	if uint32(J) < uint32(G<<2+H) {
		o = o + I
		p = J
		goto t
	}
	goto e
	goto e
}
func Fn3579(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, t, u, e, j, d, X, v, k, Y, Z, w, aa, ab, x int32
	var y, z, ac, A, l, B, ad, ae, af, ag, C, D, ah, ai, aj, ak int32
	var al, c, E, am, F, f, g, n, G, H, o, p, an, I, J, K int32
	var L, q, N, O, P, Q, r, i, ao, R, S, T, U, h, ap, V int32
	var aq, ar, as, at int32
	_, _ = ad, aj
	s = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	t = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if t == 1 {
		goto c
	}
	u = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(u) % 32)
	j = s - -64
	d = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if e&X != 0 {
		goto c
	}
	v = u & 131071
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ag&e != 0 {
		goto a
	}
	C = 1
	D = v + C
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(D)%32))&C == ah {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	al = int32(int64(ak) | int64(e))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(al))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == am {
		goto i
	}
	V = E
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+V<<2))) = l1 | 7
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar + 1
a:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(at)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ab&e != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	l = d
	B = e
l:
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	af = ae | B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(af))
	m.StepsLeft = b - 1
	Fn3556(m, w, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	x = 1
	y = v + x
	z = j + int32(uint32(y)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	A = x << (uint(y) % 32)
	if ac&A != 0 {
		goto d
	}
	l = z
	B = A
	goto l
m:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(as)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	h = K
b:
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = ap
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	q = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(q)%32) | base.B2i32(uint32(O) < uint32(q<<(uint(N-base.I32_clz(P-q))%32)-P))
	m.StepsLeft = b - 1
	r = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if r == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+r))) = ao
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = r
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	o = n
	p = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	I = 4
	J = p + I
	if uint32(J) < uint32(G<<2+H) {
		o = o + I
		p = J
		goto t
	}
	goto e
	goto e
}
func Fn3580(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aq, A, B, f, n, d, ar, C, o, as, at, e, au, av, D int32
	var E, F, aw, G, p, H, ax, ay, az, aA, g, I, J, K, q, aB int32
	var aC, aD, aE, L, N, r, aF, O, aG, aH, aI, aJ, P, Q, aK, h int32
	var aL, R, S, T, s, aM, aN, aO, aP, U, V, t, aQ, W, aR, aS int32
	var aT, aU, X, Y, aV, aW, aX, aY, aZ, c, Z, a0, aa, i, j, u int32
	var ab, ac, v, w, a1, ad, ae, af, ag, x, ah, ai, aj, ak, y, l int32
	var a2, al, am, an, ao, k, a3, ap, a4, a5, a6, a7 int32
	_, _, _, _, _, _ = ax, aC, aG, aN, aR, aX
	z = l1 & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	A = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if A == 1 {
		goto e
	}
	B = int32(uint32(l1) >> 3)
	f = int32(1) << (uint(B) % 32)
	n = z - -64
	d = n + int32(uint32(l1)>>6)&16380 - 256
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if f&ar != 0 {
		goto e
	}
	C = B & 131071
	if int32(1)<<(uint(A)%32)&12 != 0 {
		goto i
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if aU&f != 0 {
		goto b
	}
	X = 1
	Y = C + X
	aV = 0
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(aW)>>(uint(Y)%32))&X == aV {
		goto b
	}
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	aZ = int32(int64(aY) | int64(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aZ))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == a0 {
		goto j
	}
	ap = Z
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a4+ap<<2))) = l1 | 5
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5 + 1
b:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(a7)
e:
	m.StepsLeft = b
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(o)+104))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = at
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if av&f != 0 {
		goto a
	}
	if au != 2 {
		goto l
	}
	p = d
	H = f
m:
	ax = 0
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	az = ay | H
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(az))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(uint32(g) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = g&-1048576 | 64
	q = K + int32(uint32(g)>>6)&16380 - 256
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if J&aB != 0 {
		goto d
	}
	if aA == 2 {
		goto n
	}
	L = 1
	N = I&131071 + L
	r = K + int32(uint32(N)>>3)&32764 - 256
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	O = L << (uint(N) % 32)
	if aF&O != 0 {
		goto d
	}
	aG = 0
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aI = int32(int64(aH) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aI))
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if P != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(Q) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3530(m, e, Q)
	a = m.M
	b = m.StepsLeft
d:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aK&16 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	R = int32(uint32(h) >> 3)
	S = int32(1) << (uint(R) % 32)
	T = h&-1048576 | 64
	s = T + int32(uint32(h)>>6)&16380 - 256
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if S&aM != 0 {
		goto a
	}
	if aL == 2 {
		goto r
	}
	U = 1
	V = R&131071 + U
	t = T + int32(uint32(V)>>3)&32764 - 256
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	W = U << (uint(V) % 32)
	if aQ&W != 0 {
		goto a
	}
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aT = int32(int64(aS) | int64(W))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aT))
s:
	m.StepsLeft = b - 1
	Fn3558(m, e, h)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = as
	goto b
l:
	D = 1
	E = C + D
	F = n + int32(uint32(E)>>3)&32764 - 256
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	G = D << (uint(E) % 32)
	if aw&G != 0 {
		goto a
	}
	p = F
	H = G
	goto m
n:
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aE = int32(int64(aD) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aE))
	goto o
p:
	m.StepsLeft = b - 1
	Fn3530(m, e, P)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	aP = int32(int64(aO) | int64(S))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(aP))
	goto s
t:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a6)
	goto b
j:
	aa = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 4 {
		goto u
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 0 {
		goto w
	}
f:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	k = af
c:
	if k == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = a3
	goto k
g:
	k = ao
	goto c
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	ao = 1
	goto g
x:
	x = 1
	ah = 0
	ai = 3
	aj = j << (uint(ai) % 32)
	ak = j<<(uint(x)%32) | base.B2i32(uint32(ai) < uint32(x<<(uint(ah-base.I32_clz(aj-x))%32)-aj))
	m.StepsLeft = b - 1
	y = Fn1061(m, ak<<2)
	a = m.M
	b = m.StepsLeft
	if y == ah {
		ao = aa
		goto g
	}
	l = aa
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(l+y))) = a2
	al = l + 4
	if uint32(i+al) < uint32(i+j<<2) {
		l = al
		goto y
	}
	am = y
	an = ak
	goto h
z:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		am = ag
		an = 1
		goto h
	}
	k = 0
	goto c
u:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto z
	}
	if uint32(j) < 268435456 {
		goto x
	}
	k = 0
	goto c
v:
	k = 0
	goto c
w:
	ac = 4
	v = u
	w = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	ad = 4
	ae = w + ad
	if uint32(ae) < uint32(ab<<2+ac) {
		v = v + ad
		w = ae
		goto A
	}
	goto f
	goto f
}
func Fn3582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, t, u, e, j, d, X, v, k, Y, Z, w, aa, ab, x int32
	var y, z, ac, A, l, B, ad, ae, af, ag, C, D, ah, ai, aj, ak int32
	var al, c, E, am, F, f, g, n, G, H, o, p, an, I, J, K int32
	var L, q, N, O, P, Q, r, i, ao, R, S, T, U, h, ap, V int32
	var aq, ar, as, at int32
	_, _ = ad, aj
	s = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	t = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if t == 1 {
		goto c
	}
	u = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(u) % 32)
	j = s - -64
	d = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if e&X != 0 {
		goto c
	}
	v = u & 131071
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ag&e != 0 {
		goto a
	}
	C = 1
	D = v + C
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(D)%32))&C == ah {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	al = int32(int64(ak) | int64(e))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(al))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == am {
		goto i
	}
	V = E
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+V<<2))) = l1 | 7
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar + 1
a:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(at)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ab&e != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	l = d
	B = e
l:
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	af = ae | B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(af))
	m.StepsLeft = b - 1
	Fn3558(m, w, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	x = 1
	y = v + x
	z = j + int32(uint32(y)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	A = x << (uint(y) % 32)
	if ac&A != 0 {
		goto d
	}
	l = z
	B = A
	goto l
m:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(as)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	h = K
b:
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = ap
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	q = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(q)%32) | base.B2i32(uint32(O) < uint32(q<<(uint(N-base.I32_clz(P-q))%32)-P))
	m.StepsLeft = b - 1
	r = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if r == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+r))) = ao
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = r
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	o = n
	p = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	I = 4
	J = p + I
	if uint32(J) < uint32(G<<2+H) {
		o = o + I
		p = J
		goto t
	}
	goto e
	goto e
}
func Fn3584(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, W, s, t, d, j, e, X, u, k, Y, Z, v, aa, ab, w int32
	var x, y, ac, z, A, B, ad, ae, C, D, af, ag, ah, c, E, ai int32
	var F, f, g, l, G, H, n, o, aj, I, J, K, L, p, N, O int32
	var P, Q, q, i, ak, R, S, T, U, h, al, V, am, an, ao, ap int32
	_, _ = ad, ah
	r = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(r)+32))
	s = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if s == 1 {
		goto c
	}
	t = int32(uint32(l1) >> 3)
	d = int32(1) << (uint(t) % 32)
	j = r - -64
	e = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if d&X != 0 {
		goto c
	}
	u = t & 131071
	if int32(1)<<(uint(s)%32)&12 != 0 {
		goto h
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ae&d != 0 {
		goto a
	}
	C = 1
	D = u + C
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ag)>>(uint(D)%32))&C == af {
		goto a
	}
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == ai {
		goto i
	}
	V = E
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(am+V<<2))) = l1 | 7
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an + 1
a:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ab&d != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	A = d
	B = e
l:
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(A)))
	m.StepsLeft = b - 1
	Fn3541(m, v, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	w = 1
	x = u + w
	y = j + int32(uint32(x)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	z = w << (uint(x) % 32)
	if ac&z != 0 {
		goto d
	}
	A = z
	B = y
	goto l
m:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ao)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	h = K
b:
	if h == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = al
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	p = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(p)%32) | base.B2i32(uint32(O) < uint32(p<<(uint(N-base.I32_clz(P-p))%32)-P))
	m.StepsLeft = b - 1
	q = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if q == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+q))) = ak
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = q
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	n = l
	o = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	I = 4
	J = o + I
	if uint32(J) < uint32(G<<2+H) {
		n = n + I
		o = J
		goto t
	}
	goto e
	goto e
}
func Fn3587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aq, v, w, e, n, f, ar, x, o, as, at, d, au, av, y int32
	var z, A, aw, B, C, D, ax, ay, az, g, E, F, G, H, aA, aB int32
	var I, J, K, aC, L, aD, aE, N, O, aF, h, aG, P, Q, R, S int32
	var aH, aI, T, U, V, aJ, W, aK, aL, X, Y, aM, aN, aO, c, Z int32
	var aP, aa, i, j, p, ab, ac, q, r, aQ, ad, ae, af, ag, s, ah int32
	var ai, aj, ak, t, l, aR, al, am, an, ao, k, aS, ap, aT, aU, aV int32
	var aW int32
	_, _, _, _, _, _, _ = ax, ay, aB, aD, aI, aK, aO
	u = l1 & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(u)+32))
	v = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if v == 1 {
		goto e
	}
	w = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(w) % 32)
	n = u - -64
	f = n + int32(uint32(l1)>>6)&16380 - 256
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if e&ar != 0 {
		goto e
	}
	x = w & 131071
	if int32(1)<<(uint(v)%32)&12 != 0 {
		goto i
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if aL&e != 0 {
		goto b
	}
	X = 1
	Y = x + X
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(aN)>>(uint(Y)%32))&X == aM {
		goto b
	}
	aO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == aP {
		goto j
	}
	ap = Z
k:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aT+ap<<2))) = l1 | 5
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU + 1
b:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aW)
e:
	m.StepsLeft = b
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(o)+104))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = at
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if av&e != 0 {
		goto a
	}
	if au != 2 {
		goto l
	}
	C = e
	D = f
m:
	ax = 0
	ay = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(C)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = int32(uint32(g) >> 3)
	F = int32(1) << (uint(E) % 32)
	G = g&-1048576 | 64
	H = G + int32(uint32(g)>>6)&16380 - 256
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if F&aA != 0 {
		goto d
	}
	if az == 2 {
		goto n
	}
	I = 1
	J = E&131071 + I
	K = G + int32(uint32(J)>>3)&32764 - 256
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	L = I << (uint(J) % 32)
	if aC&L != 0 {
		goto d
	}
	aD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(L)))
o:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if N != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3538(m, d, O)
	a = m.M
	b = m.StepsLeft
d:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aF&16 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	P = int32(uint32(h) >> 3)
	Q = int32(1) << (uint(P) % 32)
	R = h&-1048576 | 64
	S = R + int32(uint32(h)>>6)&16380 - 256
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if Q&aH != 0 {
		goto a
	}
	if aG == 2 {
		goto r
	}
	T = 1
	U = P&131071 + T
	V = R + int32(uint32(U)>>3)&32764 - 256
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	W = T << (uint(U) % 32)
	if aJ&W != 0 {
		goto a
	}
	aK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(W)))
s:
	m.StepsLeft = b - 1
	Fn3549(m, d, h)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = as
	goto b
l:
	y = 1
	z = x + y
	A = n + int32(uint32(z)>>3)&32764 - 256
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	B = y << (uint(z) % 32)
	if aw&B != 0 {
		goto a
	}
	C = B
	D = A
	goto m
n:
	aB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(F)))
	goto o
p:
	m.StepsLeft = b - 1
	Fn3538(m, d, N)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(Q)))
	goto s
t:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aV)
	goto b
j:
	aa = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 4 {
		goto u
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 0 {
		goto w
	}
f:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	k = af
c:
	if k == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = aS
	goto k
g:
	k = ao
	goto c
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	ao = 1
	goto g
x:
	s = 1
	ah = 0
	ai = 3
	aj = j << (uint(ai) % 32)
	ak = j<<(uint(s)%32) | base.B2i32(uint32(ai) < uint32(s<<(uint(ah-base.I32_clz(aj-s))%32)-aj))
	m.StepsLeft = b - 1
	t = Fn1061(m, ak<<2)
	a = m.M
	b = m.StepsLeft
	if t == ah {
		ao = aa
		goto g
	}
	l = aa
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(l+t))) = aR
	al = l + 4
	if uint32(i+al) < uint32(i+j<<2) {
		l = al
		goto y
	}
	am = t
	an = ak
	goto h
z:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		am = ag
		an = 1
		goto h
	}
	k = 0
	goto c
u:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto z
	}
	if uint32(j) < 268435456 {
		goto x
	}
	k = 0
	goto c
v:
	k = 0
	goto c
w:
	ac = 4
	q = p
	r = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	ad = 4
	ae = r + ad
	if uint32(ae) < uint32(ab<<2+ac) {
		q = q + ad
		r = ae
		goto A
	}
	goto f
	goto f
}
func Fn3591(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, W, s, t, d, j, e, X, u, k, Y, Z, v, aa, ab, w int32
	var x, y, ac, z, A, B, ad, ae, C, D, af, ag, ah, c, E, ai int32
	var F, f, g, l, G, H, n, o, aj, I, J, K, L, p, N, O int32
	var P, Q, q, i, ak, R, S, T, U, h, al, V, am, an, ao, ap int32
	_, _ = ad, ah
	r = l1 & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(r)+32))
	s = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if s == 1 {
		goto c
	}
	t = int32(uint32(l1) >> 3)
	d = int32(1) << (uint(t) % 32)
	j = r - -64
	e = j + int32(uint32(l1)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if d&X != 0 {
		goto c
	}
	u = t & 131071
	if int32(1)<<(uint(s)%32)&12 != 0 {
		goto h
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ae&d != 0 {
		goto a
	}
	C = 1
	D = u + C
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ag)>>(uint(D)%32))&C == af {
		goto a
	}
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == ai {
		goto i
	}
	V = E
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(am+V<<2))) = l1 | 7
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an + 1
a:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
c:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if ab&d != 0 {
		goto d
	}
	if aa != 2 {
		goto k
	}
	A = d
	B = e
l:
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(A)))
	m.StepsLeft = b - 1
	Fn3549(m, v, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	goto a
k:
	w = 1
	x = u + w
	y = j + int32(uint32(x)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	z = w << (uint(x) % 32)
	if ac&z != 0 {
		goto d
	}
	A = z
	B = y
	goto l
m:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ao)
	goto a
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 4 {
		goto n
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto p
	}
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	h = K
b:
	if h == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = al
	goto j
f:
	h = U
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	U = 1
	goto f
q:
	p = 1
	N = 0
	O = 3
	P = g << (uint(O) % 32)
	Q = g<<(uint(p)%32) | base.B2i32(uint32(O) < uint32(p<<(uint(N-base.I32_clz(P-p))%32)-P))
	m.StepsLeft = b - 1
	q = Fn1061(m, Q<<2)
	a = m.M
	b = m.StepsLeft
	if q == N {
		U = F
		goto f
	}
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(i+q))) = ak
	R = i + 4
	if uint32(f+R) < uint32(f+g<<2) {
		i = R
		goto r
	}
	S = q
	T = Q
	goto g
s:
	m.StepsLeft = b - 1
	L = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		S = L
		T = 1
		goto g
	}
	h = 0
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto s
	}
	if uint32(g) < 268435456 {
		goto q
	}
	h = 0
	goto b
o:
	h = 0
	goto b
p:
	H = 4
	n = l
	o = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	I = 4
	J = o + I
	if uint32(J) < uint32(G<<2+H) {
		n = n + I
		o = J
		goto t
	}
	goto e
	goto e
}
func Fn3676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, f, r, k, s, t, u, v, l, w, x, c, g, y, z int32
	var n, e, h, A, d, o, B, C, D, E, F, p, G, H, I, J int32
	var K, L, i int32
	j = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) <= uint32(r) {
		goto d
	}
	k = 3
	m.StepsLeft = b - 1
	s = Fn11080(m, l0+8, 1, 4, 2, k, k, 268435455)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(f) <= uint32(u) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 3
	m.StepsLeft = b - 1
	w = Fn11080(m, l0+80, f-v, 4, 2, l, l, 268435455)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	c = Fn3399(m, x, l1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		i = j
		goto a
	}
	g = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if y != g {
		d = j
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	n = Fn3399(m, z, l1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		d = n
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1953789045
	*(*int64)(unsafe.Add(a, uint32(c))) = -8391460049216894069
	h = *(*int32)(unsafe.Add(a, uint32(e)+2936))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+2936)) = c
	A = *(*int32)(unsafe.Add(a, uint32(e)+2940))
	*(*int32)(unsafe.Add(a, uint32(e)+2940)) = A + 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(o)
	B = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 6864
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(D+E<<2))) = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + p
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if G != p {
		i = g
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(o)
	H = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 6864
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(J+K<<2))) = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = L + 1
	i = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	goto f
}
func Fn3705(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, I, n, o, J, p, q, d, r, K, s, t, L, u, v int32
	var N, e, f, O, w, x, P, y, z, Q, g, R int32
	var S, j, T, A, B, h, U, C, D, V, k, W, X, E, F, i int64
	var Y, G, H int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if l == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+192))
	n = I + l*2176 - 848
	j = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = j + T
	o = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if o == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+192))
	p = J + o*2176 - 320
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	if j < A {
		goto d
	}
	B = j
e:
	*(*int64)(unsafe.Add(a, uint32(p))) = B
	h = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	q = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if r == q {
		e = d
		k = h
		f = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+192))
	s = K + r*2176 - 840
	U = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = U + h
	t = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if t == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+192))
	u = L + t*2176 - 312
	C = *(*int64)(unsafe.Add(a, uint32(u)))
	if h < C {
		goto f
	}
	D = h
g:
	*(*int64)(unsafe.Add(a, uint32(u))) = D
	V = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(v)+196))
	e = v
	k = V
	f = N
b:
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
a:
	z = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	m.StepsLeft = b - 1
	R = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = R
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	e = c
	k = S
	f = 0
	goto b
d:
	B = A
	goto e
f:
	D = C
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)+192))
	w = O + f*2176 - 832
	W = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	X = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	E = W - (X + k)
	F = 0
	if F < E {
		goto j
	}
	i = F
k:
	Y = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = i + Y
	x = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if x == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+192))
	y = P + x*2176 - 304
	G = *(*int64)(unsafe.Add(a, uint32(y)))
	if i < G {
		goto l
	}
	H = i
m:
	*(*int64)(unsafe.Add(a, uint32(y))) = H
	goto i
j:
	i = E
	goto k
l:
	H = G
	goto m
}
func Fn3765(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, w, x, y, n, z, d, h, A, g, o, e, f, B int32
	var C, D, E, F, G, p, q, H, I, J, K, L, N, i, j, O int32
	var r, s, t, u, k, P, Q int32
	l = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	w = 259
	*(*uint16)(unsafe.Add(a, uint32(c)+29)) = uint16(w)
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400140
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	n = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if n == l {
		goto a
	}
	z = m.G1
	d = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z+160)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(d)+2376))
	o = *(*int32)(unsafe.Add(a, uint32(d)+2380))
	if o == 0 {
		goto c
	}
	e = g
	f = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(C)
	if B == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c+4, e, 8435756)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(p)
	if G == p {
		i = f
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, c+4, q)
	a = m.M
	b = m.StepsLeft
	if e != f {
		goto h
	}
i:
	i = f + 4
f:
	j = e + 4
	O = *(*int32)(unsafe.Add(a, uint32(d)+2376))
	r = *(*int32)(unsafe.Add(a, uint32(d)+2380))
	if j != O+r<<2 {
		e = j
		f = i
		goto d
	}
	s = j
	t = i
	u = r
j:
	*(*int32)(unsafe.Add(a, uint32(d)+2380)) = u - (s-t)>>2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if k == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if P == Q {
		d = k
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	s = g + o<<2
	t = g
	u = 0
	goto j
e:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(D)
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	goto i
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, u, v, w, x, y, j, c, k, z, e, d, f, l int32
	var n, o, A, B, p, q, C, D, r, s, E, F, t int32
	var G, H int64
	g = 1
	if l1 != g {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 8 {
		p = g
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	if 134217727 < uint32(c) {
		goto g
	}
	k = 1
	z = c << 4
	e = c
	d = j
	f = c<<(uint(k)%32) | base.B2i32(7 < uint32(k<<(uint(0-base.I32_clz(z-k))%32)-z))
b:
	m.StepsLeft = a - 1
	l = Fn1061(m, f<<3)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
k:
	t = 1
c:
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	q = Fn1061(m, p<<3)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	goto k
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = l1 + h
	if base.B2i32(uint32(i) < uint32(h))|base.B2i32(134217727 < uint32(i)) != 0 {
		t = 0
		goto c
	}
	u = 0
	v = 3
	w = (u - base.I32_clz(i<<(uint(v)%32)-1)) & 31
	if uint32(w) < uint32(v) {
		t = u
		goto c
	}
	x = int32(uint32(int32(1)<<(uint(w)%32)) >> 3)
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y != 8 {
		e = h
		d = y
		f = x
		goto b
	}
	p = x
	goto a
f:
	e = 0
	d = j
	f = g
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	n = d
	o = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(o))) = G
	A = 8
	B = n + A
	if uint32(B) < uint32(d+e<<3) {
		n = B
		o = o + A
		goto n
	}
	goto j
l:
	m.StepsLeft = a
	return 0
m:
	D = 8
	r = D
	s = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int64)(unsafe.Add(b, uint32(r)))
	*(*int64)(unsafe.Add(b, uint32(s))) = H
	E = 8
	F = r + E
	if uint32(F) < uint32(C<<3+D) {
		r = F
		s = s + E
		goto o
	}
	goto d
	goto d
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, c, g, z, d, e, ae, af, ag, ah, ai, aj, A, ak int32
	var B, C, al, am, an, f, D, k, ao, E, F, G, H, ap, I, l int32
	var h, J, aq, K, L, i, ar, N, O, P, Q, n, o, p, R, q int32
	var as, r, j, at, s, t, au, S, T, av, aw, U, ax, ay, V, az int32
	var aA, aB, aC, u, aD, aE, W, aF, aG, X, Y, aH, aI, Z, aJ, aK int32
	var aa, aL, aM, aN, aO, v, aP, aQ, ab, aR int32
	var ac, aS int64
	_, _, _, _, _ = at, aD, aF, aP, aR
	w = 0
	if l2 != 0 {
		goto e
	}
	c = w
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto g
	}
	d = g
	e = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(af)
	if ae == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8409288)
	a = m.M
	b = m.StepsLeft
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(A)
	if aj == A {
		f = e
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if B&3 != 0 {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if C == 0 {
		f = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = *(*int64)(unsafe.Add(a, uint32(C)+88))
	if al != base.I32_wrap_i64(ac) {
		f = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am != base.I32_wrap_i64(int64(uint64(ac)>>32)) {
		f = e
		goto a
	}
	if d != e {
		goto k
	}
l:
	f = e + 12
a:
	D = 12
	k = d + D
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != ao+E*D {
		d = k
		e = f
		goto h
	}
	F = k
	G = f
	H = E
m:
	ap = base.I32_div_s(F-G, int32(-12))
	I = ap + H
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	if l2 != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return 0
p:
	aG = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aG+X))) = t
	Y = 8530192
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if aJ < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aK
r:
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aN == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aO = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, Y, aO, 1, v)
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
s:
	m.StepsLeft = b - 1
	aQ = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aR = Fn985(m, Z, aQ, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aM
	*(*int32)(unsafe.Add(a, _consts[33])) = aL
	if base.B2i32(aa == 0) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = m.G1
	S = 40
	*(*int32)(unsafe.Add(a, uint32(au+S))) = y
	T = 8530256
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av+S)))
	m.StepsLeft = b - 1
	U = Fn927(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	if ax < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ay = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	V = ay
x:
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aB == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aC = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aD = Fn985(m, T, aC, 1, u)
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
y:
	m.StepsLeft = b - 1
	aE = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	aF = Fn985(m, U, aE, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aA
	*(*int32)(unsafe.Add(a, _consts[33])) = az
	if base.B2i32(V == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	y = Fn1044(m, x+5328)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto v
	}
	c = x
	goto f
g:
	F = g + z*12
	G = g
	H = w
	goto m
i:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ag)
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aS
	goto l
n:
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	J = h & 128
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	K = h & 15
	if K == l {
		o = l
		p = l
		goto b
	}
	L = m.G1
	i = L + 52
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if ar != N&1073741823 {
		s = 63
		goto c
	}
	if h&3 != 1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if O == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = O - 1
	t = 0
B:
	if t != 0 {
		goto p
	}
	goto o
c:
	t = s
	goto B
b:
	R = c + 5332
C:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	as = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(q), base.Ui32(o)))
	if q != as {
		goto C
	}
	r = 0
	if base.B2i32(K == r)|base.B2i32(J == r) == r {
		goto D
	}
E:
	j = 0
	if base.B2i32(aq == j)&base.B2i32(j <= q) != 0 {
		s = j
		goto c
	}
	at = base.AtomicNotify(m, R, int32(0), int32(1))
	s = j
	goto c
d:
	if J != 0 {
		goto F
	}
G:
	P = N << 1 & (h << 29) >> 31 & 2147483647
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	if n == L+124 {
		o = P
		p = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n-4))) = Q
	o = P
	p = i
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = c + 5344
	goto G
D:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = 0
	goto E
w:
	V = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
q:
	aa = 0
	goto r
t:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn3895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, e, ar, t, i, as, I, J, K, d, at, u, k, v, l, g int32
	var L, N, O, P, Q, n, R, au, w, S, T, U, av, aw, V, W int32
	var ax, X, x, Y, o, y, ay, p, Z, aa, h, j, ab, az, ac, ad int32
	var ae, af, c, ag, ah, ai, z, q, aA, r, aB, aC, s, A, B, C int32
	var aD, aE, D, f, aF, aG, aH, aj, aI, ak, aJ, aK, al, am, an, ao int32
	var E, ap, F, G, aL, H int32
	var aM int64
	_ = ay
	aq = m.G0
	e = aq - 16
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = l3 + t
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(as-I) < uint32(i) {
		goto g
	}
	V = t
	W = I
h:
	if l3 != 0 {
		goto i
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + l3
	X = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if X == 0 {
		goto a
	}
	x = l1 + 28
	Y = x
	o = X
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ay = base.B2i32(y < l2)
	if y < l2 {
		goto l
	}
	p = o
m:
	if y < l2 {
		goto n
	}
	Z = 0
o:
	aa = *(*int32)(unsafe.Add(a, uint32(o+Z)))
	if aa != 0 {
		Y = p
		o = aa
		goto k
	}
	if p == x {
		goto a
	}
	h = l0 + 24
	j = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l2+l3 <= ab {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + (t - l2)
	ac = e + 8
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	c = ad
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af < ag {
		goto r
	}
	if af <= ag {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 0 {
		c = ai
		goto c
	}
	z = c
	q = c + 4
d:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(aB) <= 23 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	B = (0-A)&7 + A
	C = B + 24
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(aD) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	if B != 0 {
		f = B
		goto u
	}
e:
	m.StepsLeft = b - 1
	aE = Fn2611(m, r, 24)
	a = m.M
	b = m.StepsLeft
	D = aE
v:
	if D == 0 {
		goto w
	}
	f = D
u:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aj != 0 {
		goto x
	}
	ak = f
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aJ, ak)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK + al
	am = f
	an = al
z:
	*(*uint8)(unsafe.Add(a, uint32(ac)+4)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(ac))) = am
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ao != 0 {
		goto A
	}
	F = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if F != aL {
		F = G
		goto B
	}
	H = G
C:
	if H != x {
		j = H
		goto p
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	J = 1024
	if uint32(i) < uint32(J) {
		d = J
		goto f
	}
	K = 1
	if uint32(i) <= 1048576 {
		d = K << (uint(0-base.I32_clz(i-K)) % 32)
		goto f
	}
	d = (i + 1048575) & -1048576
f:
	at = m.G0
	u = at - 32
	m.G0 = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k - v
	if uint32(l) < uint32(d) {
		goto D
	}
	if uint32(l) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + v
b:
	m.G0 = u + 32
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = aw
	W = av
	goto h
E:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	g = d - l
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(L-k) {
		goto F
	}
	if d < 0 {
		goto E
	}
	N = L - v
	O = N << 1
	if uint32(d) < uint32(O) {
		goto G
	}
	P = d
H:
	if 1073741823 <= uint32(N) {
		goto I
	}
	Q = P
J:
	m.StepsLeft = b - 1
	n = Fn3894(m, u+12, Q, l, l0+16)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R + g
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = au + (w - S)
	U = S - w
	if U != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	aM = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	goto b
F:
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + g
	goto b
O:
	base.MemoryFill(m, k, int32(0), g)
	goto P
G:
	P = O
	goto H
I:
	Q = 2147483647
	goto J
K:
	base.MemoryFill(m, R, int32(0), g)
	goto L
M:
	base.MemoryCopy(m, T, w, U)
	goto N
i:
	base.MemoryCopy(m, V+W, l2+ar, l3)
	goto j
l:
	p = Y
	goto m
n:
	Z = 4
	goto o
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = l0 + 28
	z = ae
	q = ae
	goto d
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 0 {
		c = ah
		goto c
	}
	z = c
	q = c
	goto d
s:
	am = c
	an = 0
	goto z
t:
	m.StepsLeft = b - 1
	aC = Fn2612(m, r, 24)
	a = m.M
	b = m.StepsLeft
	D = aC
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = aI
	goto y
A:
	E = ao
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if ap != 0 {
		E = ap
		goto Q
	}
	H = E
	goto C
}
func Fn4069(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, c, v, b, e, h, k, w, l, n, x, o, y, i, z, p int32
	var A, B, C, D, E, F, j, f, G, q, H, r, I, J, s, K int32
	var t, u, L int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(v)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(k) <= uint32(h) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(g) <= uint32(w) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if p&3 != 0 {
		goto b
	}
	A = p | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	d = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	E = D&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(E)
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto e
	}
f:
	m.G0 = g
	m.StepsLeft = d
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l != 0 {
		goto g
	}
h:
	i = 1
c:
	if uint32(k) <= uint32(h) {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+92+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if uint32(z) < uint32(g) {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto b
g:
	n = 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = *(*int32)(unsafe.Add(a, uint32(x)+568))
	if o == 0 {
		i = n
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if y != o {
		i = n
		goto c
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	goto j
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	q = j | G&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(q)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	r = (j|H)&8 | q&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(r)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	J = r&239 | (j|I)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(J)
	s = 255
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	t = K + 1
	if uint32(s) <= uint32(t) {
		goto k
	}
	u = t
l:
	L = u * 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(L)
	goto f
k:
	u = s
	goto l
}
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, Y, j, Z, aa, ab, J, x, q, av, aw, ac, ax, t, y int32
	var ay, z, c, az, f, A, K, aA, aB, o, L, aC, u, aD, aE, ad int32
	var k, aF, aG, r, N, B, aH, aI, ae, af, l, O, aJ, v, aK, aL int32
	var ag, n, aM, aN, s, P, C, aO, aP, ah, aQ, g, aR, D, e, E int32
	var Q, F, ai, R, aS, w, aj, ak, aT, h, al, am, an, S, G, p int32
	var aU, aV, ao, aW, ap, aX, aY, aq, aZ, T, a0, a1, a2, a3, U, a4 int32
	var a5, a6, a7, a8, a9, ba, ar, bb, bc, bd, be, bf, V, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, W, as, bs, at, bt, bu, bv int32
	var bw, bx, au, by, bz, bA, bB, i, bC, H, I, bD int32
	var bE, bF, bG, bH, bI, bJ int64
	_, _, _, _, _, _, _ = aS, a8, bc, bk, bq, bx, bA
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto k
	}
	j = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(l1) < uint32(Z) {
		goto l
	}
	if uint32(l1) <= uint32(Z) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ab != 0 {
		j = ab
		goto c
	}
	J = j
	x = j + 4
d:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ac != 0 {
		goto n
	}
	t = q
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(ay)
	if y == t {
		goto a
	}
	z = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if az != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == c {
		goto q
	}
	if A == 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aI != 0 {
		goto e
	}
	ae = A
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(y == f))
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(af)
	if f != y {
		z = f
		goto p
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP + ah
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ + ah
b:
	g = l0 + 4
	aR = m.G0
	D = aR - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto f
	}
	E = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto s
	}
	F = Q
	ai = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aS = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto u
	}
	w = F
v:
	if uint32(R) < uint32(l1) {
		goto w
	}
	aj = 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(F+aj)))
	if ak != 0 {
		F = ak
		ai = w
		goto t
	}
	if w != E {
		goto y
	}
z:
	h = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(l1) < uint32(al) {
		goto A
	}
	if uint32(l1) <= uint32(al) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an != 0 {
		h = an
		goto g
	}
	S = h
	G = h + 4
h:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ao != 0 {
		goto D
	}
	ap = p
E:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aX, ap)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY + aq
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ + aq
	T = p
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if a1 == 1 {
		goto F
	}
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(ba)
	ar = 1
	m.StepsLeft = b - 1
	bb = Fn3887(m, a9, D+15, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn658(m, bb, a0)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bd != ar {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bf = Fn3887(m, be, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bg = Fn3887(m, bf, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	bj = Fn658(m, bh, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bk = Fn3887(m, bj, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8629121, 4)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	bq = Fn658(m, bm, bp)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 2 <= br {
		goto H
	}
j:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bA = Fn3887(m, bz, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	bB = m.G0
	i = bB + -64
	m.G0 = i
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bC)
	bE = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bJ
	H = 24
	I = 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(i+I))) = uint8(bD)
	if uint32(H) < 16 {
		goto J
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn10871(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = d + 4
	J = Y
	x = Y
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 0 {
		j = aa
		goto c
	}
	J = j
	x = j
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	t = ax
	goto o
K:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != z {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto M
	}
	v = f
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK == c {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
P:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = l
	n = aL
Q:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aM)
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aN)
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	if P != 0 {
		goto R
	}
S:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == n {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	goto a
e:
	goto K
q:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto V
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aA == 0 {
		ae = K
		goto r
	}
V:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB == z {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto X
	}
	u = f
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if aD == c {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = o
	k = aE
ab:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(aF)
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aG)
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto ac
	}
ad:
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == k {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	goto a
W:
	ad = c
	k = f
	goto ab
X:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aC
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto af
L:
	ag = c
	n = f
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aJ
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto U
C:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = E
	G = E
	goto h
u:
	w = ai
	goto v
w:
	aj = 4
	goto x
y:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aT) <= uint32(l1) {
		T = w
		goto i
	}
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != 0 {
		h = am
		goto g
	}
	S = h
	G = h
	goto h
B:
	T = h
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = aW
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	a3 = Fn3887(m, a2, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a4 = Fn3887(m, a3, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	a7 = Fn658(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn3887(m, a7, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	W = 4
	as = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	at = 1
	m.StepsLeft = b - 1
	bt = Fn3887(m, bs, 8582551, at)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+W)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	m.StepsLeft = b - 1
	bx = Fn658(m, bt, bw)
	a = m.M
	b = m.StepsLeft
	au = as + at
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if au < by {
		W = W + 4
		as = au
		goto ag
	}
	goto j
	goto j
}
func Fn4143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, v, i, L, p, N, c, w, O, P, Q, R, S, x, y int32
	var d, j, k, l, q, T, U, z, A, V, B, W, r, X, s, Y int32
	var t, g, u, C, Z, D, aa, ab, ac, n, h, E, F, e, f, G int32
	var ad, H int32
	var I, J int64
	_ = T
	o = 0
	K = m.G0
	v = 16
	i = K - v
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L - 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G0
	c = N - v
	m.G0 = c
	w = i + 12
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if o < O {
		goto b
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	x = c + 12
	y = m.G0
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+104))
	k = j + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	T = base.B2i32(uint32(q) <= uint32(k))
	if uint32(q) <= uint32(k) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if uint32(y) <= uint32(U) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	s = 0
d:
	if s == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967298
e:
	H = 16
	m.G0 = c + H
	m.G0 = i + H
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if Y <= 0 {
		goto e
	}
	t = -2
	g = -1
	u = o
	C = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(Z+u)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, c+4, D, c)
	a = m.M
	b = m.StepsLeft
	if g == -2 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch h + 2 {
	case 0:
		e = n
		f = h
		goto a
	case 1:
		goto i
	default:
	}
	if g == -1 {
		e = n
		f = h
		goto a
	}
	if n < t {
		goto j
	}
	E = n
k:
	if h < g {
		goto l
	}
	F = g
m:
	e = E
	f = F
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(e)<<32
	G = C + 1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if G < ad {
		t = e
		g = f
		u = u + 4
		C = G
		goto g
	}
	goto e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if z != 0 {
		goto n
	}
o:
	r = 1
f:
	if uint32(q) <= uint32(k) {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l+92+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	s = base.B2i32(uint32(y) <= uint32(X))
	goto d
n:
	A = 2
	V = *(*int32)(unsafe.Add(a, uint32(l)+112))
	B = *(*int32)(unsafe.Add(a, uint32(V)+568))
	if B == 0 {
		r = A
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)+296))
	if W != B {
		r = A
		goto f
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	s = 1
	goto d
h:
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = base.I32_wrap_i64(int64(uint64(I) >> 32))
	f = base.I32_wrap_i64(I)
	goto a
i:
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = base.I32_wrap_i64(int64(uint64(J) >> 32))
	f = base.I32_wrap_i64(J)
	goto a
j:
	E = t
	goto k
l:
	F = h
	goto m
}
func Fn4212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, f, n, a, o, i, p, j, q, k, g, r, h, s, l int32
	var t, u int32
	_ = s
	d = l3
	e = l6
	f = l8
	n = m.G0
	a = n - 80
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+74)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(a)+68)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+62)) = uint16(f)
	if uint32((d-32)&65535) <= 94 {
		o = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+78)) = uint16(o)
		*(*uint8)(unsafe.Add(b, uint32(a)+77)) = uint8(d)
		i = 40
	} else {
		i = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+76)) = uint8(i)
	if uint32((e-32)&65535) <= 94 {
		p = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+72)) = uint16(p)
		*(*uint8)(unsafe.Add(b, uint32(a)+71)) = uint8(e)
		j = 40
	} else {
		j = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+70)) = uint8(j)
	if uint32((f-32)&65535) <= 94 {
		q = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+66)) = uint16(q)
		*(*uint8)(unsafe.Add(b, uint32(a)+65)) = uint8(f)
		k = 40
	} else {
		k = 0
	}
	g = 16
	*(*int32)(unsafe.Add(b, uint32(a+g))) = l4
	*(*int32)(unsafe.Add(b, uint32(a+20))) = l5
	*(*int32)(unsafe.Add(b, uint32(a+24))) = e
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 70
	*(*int32)(unsafe.Add(b, uint32(a+32))) = l7
	*(*int32)(unsafe.Add(b, uint32(a+36))) = f
	*(*int32)(unsafe.Add(b, uint32(a+40))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+44))) = l9
	*(*int32)(unsafe.Add(b, uint32(a+48))) = l10
	*(*int32)(unsafe.Add(b, uint32(a+52))) = l11
	*(*int32)(unsafe.Add(b, uint32(a+56))) = l12
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	*(*uint8)(unsafe.Add(b, uint32(a)+64)) = uint8(k)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 76
	r = m.G0
	h = r - g
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = a
	m.StepsLeft = c - 1
	s = Fn1052(m, 25926168, 8631938, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = h + g
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+148))
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l, l1, l2, d, l4, l5, e, l7, f, l9, l10, l11, l12)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 80
	m.StepsLeft = c
	return
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, g, h, i, j, C, D, k, c, E, F, r, G, s, t int32
	var f, H, I, J, l, u, v, w, n, o, x, y, K, z, L, d int32
	var p, N, O, e, q, P int32
	var Q int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(A) <= 55 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = i + 56
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(C) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		c = i
		goto c
	}
a:
	m.StepsLeft = b - 1
	D = Fn2611(m, l0, 56)
	a = m.M
	b = m.StepsLeft
	k = D
d:
	if k == 0 {
		goto e
	}
	c = k
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	s = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return c
h:
	O = m.G0
	e = O - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8409047
	q = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, q, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, P, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = q
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G0
	d = L - 1056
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
	N = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, N, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = p
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	B = Fn2612(m, l0, 56)
	a = m.M
	b = m.StepsLeft
	k = B
	goto d
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 2 <= uint32(f) {
		goto i
	}
	l = 0
	if f == l {
		z = l
		goto j
	}
	u = l
	v = s
k:
	w = 3
	n = t
	o = v + u<<(uint(w)%32)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = Q
	x = 8
	y = n + x
	if uint32(y) < uint32(t+f<<(uint(w)%32)) {
		n = y
		o = o + x
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = K
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z + f
	goto g
i:
	m.StepsLeft = b - 1
	H = Fn4247(m, c+32, f)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u = I
	v = J
	goto k
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, B, C, o, D, p, E, u, v, F, h, G, f, i, k int32
	var H, q, I, J, K, L, N, O, P, Q, R, S, r, T, j, U int32
	var V, W, l, X int32
	var n, w, x, g, s int64
	var c, y, t, d, z float64
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) < uint32(C) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G0
	l = W - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = X
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(n) {
		goto f
	}
	if uint64(n) < 18446743528248705024 {
		goto g
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(n))
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto i
	}
	y = float64(1)
j:
	if base.F64_eq(c, float64(0)) != 0 {
		goto k
	}
	t = y
l:
	if base.F64_ne(c, c) != 0 {
		goto m
	}
	d = t
n:
	w = base.I64_reinterpret_f64(d)
	o = 0
	if base.B2i32(w == int64(-9223372036854775807-1))|base.B2i32(9221120237041090559 < uint64(w&9223372036854775807))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == o)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == o)|base.F64_ne(d, base.F64_trunc(d))) == o {
		goto o
	}
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	z = t
q:
	x = base.I64_reinterpret_f64(z)
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	D = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	p = D - 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(v) <= uint32(p) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	h = F + p<<3
	G = m.G0
	f = G - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	k = i & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if I == 0 {
		goto b
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if K == 1 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, i, S)
	a = m.M
	b = m.StepsLeft
b:
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = s
	if uint64(s) < 18446743571198377984 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if r == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(g) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, r, r, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
g:
	c = base.F64_reinterpret_i64(n)
	goto h
i:
	y = float64(-1)
	goto j
k:
	t = c
	goto l
m:
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	goto n
o:
	x = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto r
p:
	z = math.Float64frombits(uint64(0x7ff8000000000000))
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		goto b
	}
	goto t
c:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == V {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if T != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, G, H, t, u, I, J, K, L, g, h, c, d, v, w, i int32
	var j, k, l, x, e, y, n, o, z, A, B, N, O, f, P, C int32
	var p, q, r, D, E, F int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 31
	u = 5
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	g = K
	h = L
	c = J
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h&1 != 0 {
		goto c
	}
	if c == int32(uint32(I+t)>>(uint(u)%32)) {
		goto d
	}
e:
	v = 0
	w = v
	i = g
	j = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	l = i + k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(int64(int32(uint32(x)>>(uint(k)%32))<<(uint(j)%32)) | int64(w))
	if x&k != 0 {
		w = e
		i = l
		j = j + 7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	y = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	if e == 0 {
		g = l
		c = y
		goto a
	}
	n = e
	o = h
g:
	z = -2
	A = 1
	B = base.I32_clz(n|A) ^ 31
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n & base.I32_rotl(z, B)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N&z | o
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O<<8 | B<<3 + o - 256
	m.StepsLeft = b
	return A
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	C = f
	p = g
	q = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	D = p + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(int64(int32(uint32(E)>>(uint(r)%32))<<(uint(q)%32)) | int64(C))
	if E&r != 0 {
		C = F
		p = D
		q = q + 7
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	m.StepsLeft = b
	return 0
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	n = s
	o = G
	goto g
c:
	if c != int32(uint32(H+t)>>(uint(u)%32)) {
		goto e
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	h = d
	c = d
	goto a
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, h, b, n, o, e, p, q, r, s, i, f, g, t, u, v int32
	var j, k, w, x, y, z, d, A, B, C, D, E, F int32
	l = m.G0
	h = 48
	b = l - h
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n+56)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+848))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(e) | -498216206336
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	i = b + 24
	f = b + 44
	g = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	w = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, g, f, l3, i, b+12)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto c
	}
	d = 0
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 48
	m.StepsLeft = c
	return d
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		d = 1
		goto a
	}
	m.StepsLeft = c - 1
	z = Fn1070(m, b+12, l0, g, f)
	a = m.M
	c = m.StepsLeft
	d = z
	goto a
b:
	m.StepsLeft = c - 1
	x = Fn7013(m, l0, g, f, l3, i, b+12)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		goto c
	}
	d = 0
	goto a
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, r, e, s, t, u, f, g, v, h, w, x, l, y, n, z int32
	var i, A, B, o, p, C, j, D, E, F, q, b int32
	var k int64
	c = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(c)
	m.StepsLeft = d - 1
	s = Fn6859(m, l0, l1, l2, e+12, e+4)
	a = m.M
	d = m.StepsLeft
	if s == c {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch t {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = c
	}
a:
	m.G0 = e + 16
	m.StepsLeft = d
	return b
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if C == 197 {
		b = c
		goto a
	}
	j = l1
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	D = Fn4766(m, l0, j, l2)
	a = m.M
	d = m.StepsLeft
	if D == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	q = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if q != 0 {
		j = q
		goto d
	}
	b = 1
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(f) | 4294967296
	if f&24 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l5 != 0 {
		goto f
	}
	if f&8 == 0 {
		b = c
		goto a
	}
g:
	h = int32(uint32(f) >> 8)
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = int32(uint32(x)>>6) & 31
	if uint32(h) < uint32(l) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = y + (h-l)<<3
i:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	if i == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		b = c
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if k&7 == 3 {
		b = c
		goto a
	}
	if k&224 == 0 {
		goto j
	}
	if uint32(base.I32_wrap_i64(k)) <= 24641535 {
		goto k
	}
	p = 0
l:
	b = p
	goto a
e:
	b = 2
	goto a
f:
	if f&8 == 0 {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if v != 197 {
		goto g
	}
	b = c
	goto a
h:
	n = g + h<<3 + 16
	goto i
j:
	b = 3
	goto a
k:
	p = 4
	goto l
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, b, d, s, e, f, t, u, h, v, i, w, j, g, x int32
	var k, y, z, A, B, C, l, n, o, p, D, E, F, G int32
	q = l3
	r = m.G0
	b = r - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	s = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = s + 1
	e = int32(uint32(l2) >> 8)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = int32(uint32(u)>>6) & 31
	if uint32(e) < uint32(h) {
		i = f + e<<3 + 16
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(f)+8))
		i = v + (e-h)<<3
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	y = *(*int32)(unsafe.Add(a, uint32(k)+88))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25355312
	l = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25428056
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	if B == y {
		p = 65537
	} else {
		p = o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	m.StepsLeft = c - 1
	D = Fn4765(m, b+4)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = G - 1
	m.G0 = b + 80
	m.StepsLeft = c
	return D
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, p, h, q, r, i, s, t, u, j, v, w, e, x int32
	var y, z, k, A, B, C, D, E, F, l, G, H, I, n, J, K int32
	var f, L, N, O, o, P, Q, R, S, T int32
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(25494368 <= uint32(h))&base.B2i32(uint32(h) < 25494656) == 0 {
		goto b
	}
	if d == g {
		goto c
	}
	l = d
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 53
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	f = n
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == f {
		goto f
	}
	o = f
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(o+P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + 1
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	if d == g {
		goto h
	}
	i = d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 52
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	e = j
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == e {
		goto k
	}
	k = e
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(k+A))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + 1
	goto a
m:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = w
	goto j
h:
	m.StepsLeft = b - 1
	q = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = r
	goto i
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	goto a
k:
	m.StepsLeft = b - 1
	y = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = z
	goto l
o:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = K
	goto e
c:
	m.StepsLeft = b - 1
	E = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = F
	goto d
p:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(S)
	goto a
f:
	m.StepsLeft = b - 1
	N = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = O
	goto g
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, o, p, h, q, r, s, i, t, u, e, v, w, x int32
	var j, y, z, A, B, C, D, E, k, F, G, H, l, I, J, f int32
	var K, L, N, n, O, P, Q, R, S, T int32
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint64(l2) <= 18446743536838639615 {
		goto a
	}
	if d == g {
		goto b
	}
	k = d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	f = l
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == f {
		goto e
	}
	n = f
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(n+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn11177(m, l0, l1, 0, 67)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
a:
	if d == g {
		goto h
	}
	h = d
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 10
	*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	e = i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == e {
		goto k
	}
	j = e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
n:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = u
	goto j
h:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = p
	goto i
o:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	goto m
k:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x
	goto l
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = J
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = E
	goto c
q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	goto g
e:
	m.StepsLeft = b - 1
	L = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = N
	goto f
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, z, b, A, k, l, n, f, o, B, C, d, D, E, F int32
	var p, G, H, I, J, K, q, L, r, N, e, O, P, s, g, Q int32
	var R, S, T, U, V, W, X, t, u, v, w, x, h, y int32
	i = 0
	j = l1 & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(z&-4)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 4 <= uint32(A-k) {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	s = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if base.B2i32(P == s)|g&256 == s {
		goto d
	}
e:
	S = g | 256
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 7 {
		goto f
	}
	m.StepsLeft = c
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(j)+32))
	n = k
	f = i
	o = i
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+b+f)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = B + (C + b)
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 0 {
		goto a
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = c - 1
	Fn4921(m, b, F)
	a = m.M
	c = m.StepsLeft
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	J = I & 128
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(p)
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + K
	q = o + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(q) < uint32(int32(uint32(L-r)>>2)) {
		n = r
		f = f + 4
		o = q
		goto g
	}
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[59]))) = uint8(X)
	t = g & 31
	u = U - t
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	x = v - w
	h = x & u
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	if base.B2i32(uint32(y) <= uint32(h))&base.B2i32(uint32((u+(t+V)+w+(h^-1))&x+h) <= uint32(y+146800640)) == v {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611950
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Q != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if R != 0 {
		goto i
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, e, v, k, c, d, h, i, l, n, o, p, q, r, s, j int32
	var w, x, g, y, z, A, B, C, b int32
	var D, t, E int64
	u = m.G0
	e = u - 16
	m.G0 = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if v == 0 {
		goto e
	}
	c = 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if d&469 == 0 {
		b = c
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	i = h & 2
	if i != 0 {
		goto b
	}
	l = 3
	if d&l == l {
		goto f
	}
	n = 0
	if base.B2i32(d&4 == n)|base.B2i32((d^h)&8 == n) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437056
	b = c
a:
	m.G0 = e + 16
	m.StepsLeft = f
	return b
e:
	k = 1
	if l1 != 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25436912
	b = k
	goto a
b:
	if d&464 == 0 {
		b = c
		goto a
	}
	o = 80
	p = 0
	q = h & o
	if base.B2i32(d&o != p) != base.B2i32(q != p) {
		goto g
	}
	if q != 0 {
		goto h
	}
	if i != 0 {
		b = c
		goto a
	}
	if d&256 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437408
	b = c
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25436976
	b = c
	goto a
g:
	if i != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437152
	b = c
	goto a
h:
	if h&34 != 0 {
		b = c
		goto a
	}
	r = 48
	if d&r == r {
		goto i
	}
	if d&64 == 0 {
		b = c
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	s = l2 + 16
	j = e + 15
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	E = *(*int64)(unsafe.Add(a, uint32(s)))
	if E == int64(-9223372036854775807-1) {
		goto j
	}
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	m.StepsLeft = f - 1
	x = Fn6525(m, l0, s, e, j)
	a = m.M
	f = m.StepsLeft
	g = x
d:
	if g == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if y == 0 {
		goto l
	}
	b = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437232
	b = c
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(base.B2i32(t == int64(-9223372036854775807-1)))
	g = 1
	goto d
k:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	g = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437312
	b = g
	goto a
c:
	if d&128 == 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if B == C {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 25437488
	b = c
	goto a
}
func Fn5130(m *base.Module, l0 int32, l1 int32) int32 {
	B := m.StepsLeft
	f := m.M
	var j, s, ah, b, d, ai, C, N, h, O, aj, ak, al, am, an, ao int32
	var ap, P, aq, Q, ar, as, at, au, av, aw, ax, ay, w, k, R, az int32
	var q, x, aA, aB, aC, S, aD, l, T, aE, U, aF, aG, aH, aI, aJ int32
	var V, aK, bm, aL, W, bn, bo, bp, D, X, E, F, t, aM, aN, a int32
	var e, g, y, Y, aO, aP, aQ, z, G, aR, Z, aa, aS, aT, aU, aV int32
	var aW, aX, ab, aY, ac, aZ, a0, a1, a2, r, n, A, o, H, u, a3 int32
	var i, a4, I, a5, a6, c, v, a7, a8, a9, ba, ad, bb, bc, bd, be int32
	var ae, bf, J, bg, af, bh, bi, bj, bk, bl, ag, bq, K, br, bs, bt int32
	var L, p int32
	j = 0
	if l1 == j {
		p = j
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(f, uint32(l0))))
	if s&64512 == 55296 {
		goto n
	}
	aK = l0 + 2
	if 127 < uint32(s) {
		aL = aK
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(f, uint32(s)+uint32(_consts[62]))))
	if bm != 0 {
		D = aK
		goto f
	}
	p = j
d:
	m.StepsLeft = B
	return p
f:
	X = l0 + l1<<1
	if uint32(D) < uint32(X) {
		goto o
	}
p:
	p = 1
	goto d
i:
	W = 6
	bn = int32(*(*uint8)(unsafe.Add(f, uint32(int32(uint32(s)>>(uint(W)%32)))+uint32(_consts[5]))))
	bo = int32(*(*uint8)(unsafe.Add(f, uint32(s&63|bn<<(uint(W)%32))+uint32(_consts[6]))))
	bp = int32(*(*uint8)(unsafe.Add(f, uint32(bo*W)+uint32(_consts[63]))))
	if bp&2 == 0 {
		p = j
		goto d
	}
	D = aL
	goto f
j:
	aL = l0 + 2
	goto i
n:
	if l1 == 1 {
		goto j
	}
	ah = int32(*(*uint16)(unsafe.Add(f, uint32(l0)+2)))
	if ah&64512 != 56320 {
		goto j
	}
	b = s<<10 + ah - 56613888
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto a
	}
	d = b & -2
	ai = 28
	if base.B2i32(d == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(ai)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(ai)))) != 0 {
		goto a
	}
	C = b & -8
	N = 29
	if base.B2i32(C == 68288)|base.B2i32(uint32(b-68224) < uint32(N))|(base.B2i32(uint32(b-68192) < uint32(N))|base.B2i32(uint32(b-68121) < uint32(N)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto a
	}
	h = b & -4
	O = 26
	aj = 22
	ak = 19
	al = 23
	am = 2
	an = 6
	ao = 52
	ap = 7
	P = 15
	aq = 11
	Q = 36
	ar = 30
	if base.B2i32(h == 68112)|base.B2i32(b == 68096)|(base.B2i32(d == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(O))|base.B2i32(uint32(b-67872) < uint32(O))|(base.B2i32(d == 67828)|base.B2i32(uint32(b-67840) < uint32(aj))))|(base.B2i32(uint32(b-67808) < uint32(ak))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(al))|base.B2i32(uint32(b-67647) < uint32(al)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(am))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(an))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(an)))|(base.B2i32(C == 67424)|base.B2i32(uint32(b-67392) < uint32(aj))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(ao))))|(base.B2i32(uint32(b-67003) < uint32(am))|base.B2i32(uint32(b-66995) < uint32(ap))|(base.B2i32(uint32(b-66979) < uint32(P))|base.B2i32(uint32(b-66967) < uint32(aq)))|(base.B2i32(d == 66964)|base.B2i32(uint32(b-66956) < uint32(ap))|(base.B2i32(uint32(b-66940) < uint32(P))|base.B2i32(uint32(b-66928) < uint32(aq))))))|(base.B2i32(uint32(b-66864) < uint32(ao))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(Q))|base.B2i32(uint32(b-66736) < uint32(Q)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(C == 66504)|base.B2i32(uint32(b-66464) < uint32(Q))))|(base.B2i32(uint32(b-66432) < uint32(ar))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(ar)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(P))|(base.B2i32(d == 65596)|base.B2i32(uint32(b-65576) < uint32(ak)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(O))))) != 0 {
		goto a
	}
	switch b - 69956 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto a
	}
	switch b - 70106 {
	case 0, 2:
		goto c
	default:
	}
	as = 7
	at = 2
	if base.B2i32(d == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(as))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(at))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(as)))|(base.B2i32(uint32(b-70207) < uint32(at))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto a
	}
	au = b - 70461
	if base.B2i32(au == 0)|base.B2i32(au == 19) != 0 {
		goto c
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto a
	}
	switch b - 70539 {
	case 0, 3:
		goto c
	default:
	}
	if uint32(b-70544) < 38 {
		goto a
	}
	av = b - 70583
	aw = 0
	ax = 8
	ay = 48
	if base.B2i32(base.B2i32(28 < uint32(av))|base.B2i32(int32(1)<<(uint(av)%32)&335544321 == aw) == aw)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(ax)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(ax))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(ay))|(base.B2i32(h == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(d == 70852)|(base.B2i32(uint32(b-70784) < uint32(ay))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto a
	}
	switch b - 71999 {
	case 0, 2:
		goto c
	default:
	}
	if base.B2i32(C == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto a
	}
	switch b - 72161 {
	case 0, 2:
		goto c
	case 1:
		goto k
	default:
	}
	if b != 72192 {
		goto k
	}
a:
	V = 1
l:
	if V == 0 {
		p = j
		goto d
	}
	D = l0 + 4
	goto f
c:
	V = 1
	goto l
k:
	w = 2
	k = 7
	R = 5
	az = 3
	q = 31
	x = 30
	aA = 28
	aB = 44
	aC = 45
	S = 6
	aD = 8
	l = 25
	T = 4
	aE = 9
	U = 13
	aF = 32
	aG = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(w)))|(base.B2i32(h == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(h == 124904)|base.B2i32(uint32(b-124909) < uint32(w)))|(base.B2i32(d == 124670)|base.B2i32(uint32(b-124896) < uint32(k))|(base.B2i32(uint32(b-124656) < uint32(R))|base.B2i32(uint32(b-124647) < uint32(k)))))|(base.B2i32(d == 124644)|base.B2i32(uint32(b-124640) < uint32(az))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(q)))|(base.B2i32(uint32(b-124368) < uint32(x))|base.B2i32(uint32(b-124112) < uint32(aA))|(base.B2i32(uint32(b-123584) < uint32(aB))|base.B2i32(uint32(b-123536) < uint32(x))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(k))|(base.B2i32(uint32(b-123136) < uint32(aC))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(S))|base.B2i32(uint32(b-122624) < uint32(q))|(base.B2i32(uint32(b-120772) < uint32(aD))|base.B2i32(uint32(b-120746) < uint32(l))))))|(base.B2i32(uint32(b-120714) < uint32(q))|base.B2i32(uint32(b-120688) < uint32(l))|(base.B2i32(uint32(b-120656) < uint32(q))|base.B2i32(uint32(b-120630) < uint32(l)))|(base.B2i32(uint32(b-120598) < uint32(q))|base.B2i32(uint32(b-120572) < uint32(l))|(base.B2i32(uint32(b-120540) < uint32(q))|base.B2i32(uint32(b-120514) < uint32(l))))|(base.B2i32(uint32(b-120488) < uint32(l))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(k)))|(base.B2i32(uint32(b-120128) < uint32(R))|base.B2i32(uint32(b-120123) < uint32(T))|(base.B2i32(uint32(b-120094) < uint32(aA))|base.B2i32(uint32(b-120086) < uint32(k)))))|(base.B2i32(uint32(b-120077) < uint32(aD))|base.B2i32(uint32(b-120071) < uint32(T))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(k)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(T))|base.B2i32(uint32(b-119973) < uint32(w))))|(base.B2i32(b == 119970)|base.B2i32(d == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(aE))|(base.B2i32(uint32(b-113776) < uint32(U))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(h == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(az)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(w))|base.B2i32(uint32(b-110581) < uint32(k))))|(base.B2i32(h == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(aF))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(R))|(base.B2i32(d == 94176)|base.B2i32(uint32(b-94099) < uint32(U)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(l))|base.B2i32(uint32(b-93856) < uint32(l)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(aC))|(base.B2i32(uint32(b-93053) < uint32(aG))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(h == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(x))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(q))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(x))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(S))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(U))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(aG)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(aB))|(base.B2i32(uint32(b-73066) < uint32(aF))|base.B2i32(uint32(b-73063) < uint32(w)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(S))|(base.B2i32(d == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(k))|base.B2i32(uint32(b-72818) < uint32(x))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(aE))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto a
	}
	switch b - 126500 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(h == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto a
	}
	aH = b - 126521
	if base.B2i32(uint32(aH) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(aH))%64)))&1) != 0 {
		goto c
	}
	aI = 17
	aJ = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(aI))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(aI))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(aJ))|(base.B2i32(h == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(aJ))) != 0 {
		goto a
	}
	if uint32(b-126561) < 2 {
		goto c
	}
	V = base.B2i32(uint32(b-201552) < 8490)
	goto l
o:
	E = D
q:
	B--
	if B < 0 {
		B = base.StepsOut(m, B)
	}
	F = E + 2
	t = int32(*(*uint16)(unsafe.Add(f, uint32(E))))
	if t&64512 == 55296 {
		goto r
	}
	if 127 < uint32(t) {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(f, uint32(t)+uint32(_consts[64]))))
	if bq != 0 {
		L = F
		goto h
	}
	p = j
	goto d
h:
	if uint32(L) < uint32(X) {
		E = L
		goto q
	}
	goto p
g:
	K = 6
	br = int32(*(*uint8)(unsafe.Add(f, uint32(int32(uint32(t)>>(uint(K)%32)))+uint32(_consts[5]))))
	bs = int32(*(*uint8)(unsafe.Add(f, uint32(t&63|br<<(uint(K)%32))+uint32(_consts[6]))))
	bt = int32(*(*uint8)(unsafe.Add(f, uint32(bs*K)+uint32(_consts[63]))))
	if bt&K == 0 {
		p = j
		goto d
	}
	L = F
	goto h
r:
	if uint32(X) <= uint32(F) {
		goto g
	}
	aM = int32(*(*uint16)(unsafe.Add(f, uint32(F))))
	if aM&64512 != 56320 {
		goto g
	}
	aN = 10
	a = t<<(uint(aN)%32) + aM - 56613888
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < uint32(aN))|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto b
	}
	e = a & -2
	if base.B2i32(e == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto b
	}
	g = a & -4
	y = 10
	Y = 4
	aO = 18
	aP = 23
	aQ = 22
	if base.B2i32(g == 70400)|base.B2i32(uint32(a-70384) < uint32(y))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(y)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(Y))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(Y))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(aO)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(Y))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(g == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(y))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(y))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(aP))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(aQ))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(e == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(aP))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(y))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(aO)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(aQ))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto b
	}
	z = a & -8
	G = 29
	aR = 3
	Z = 2
	aa = 26
	aS = 22
	aT = 19
	aU = 23
	aV = 6
	aW = 52
	aX = 7
	ab = 15
	aY = 11
	ac = 36
	aZ = 30
	if base.B2i32(z == 68288)|base.B2i32(uint32(a-68224) < uint32(G))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(G)))|(base.B2i32(uint32(a-68152) < uint32(aR))|base.B2i32(uint32(a-68121) < uint32(G))|(base.B2i32(uint32(a-68117) < uint32(aR))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(g == 68096)|base.B2i32(uint32(a-68101) < uint32(Z))|(base.B2i32(e == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(aa))|base.B2i32(uint32(a-67872) < uint32(aa))|(base.B2i32(e == 67828)|base.B2i32(uint32(a-67840) < uint32(aS)))))|(base.B2i32(uint32(a-67808) < uint32(aT))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(aU))|base.B2i32(uint32(a-67647) < uint32(aU)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(Z))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(aV))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(aV)))|(base.B2i32(z == 67424)|base.B2i32(uint32(a-67392) < uint32(aS))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(aW))))))|(base.B2i32(uint32(a-67003) < uint32(Z))|base.B2i32(uint32(a-66995) < uint32(aX))|(base.B2i32(uint32(a-66979) < uint32(ab))|base.B2i32(uint32(a-66967) < uint32(aY)))|(base.B2i32(e == 66964)|base.B2i32(uint32(a-66956) < uint32(aX))|(base.B2i32(uint32(a-66940) < uint32(ab))|base.B2i32(uint32(a-66928) < uint32(aY))))|(base.B2i32(uint32(a-66864) < uint32(aW))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(ac))|base.B2i32(uint32(a-66736) < uint32(ac)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(z == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(ac))|base.B2i32(uint32(a-66432) < uint32(aZ))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(aZ)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(G))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(e == 65596)|base.B2i32(uint32(a-65599) < uint32(ab))|(base.B2i32(uint32(a-65576) < uint32(aT))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(aa)) != 0 {
		goto b
	}
	switch a - 70480 {
	case 0, 7:
		goto e
	default:
	}
	if uint32(a-70528) < 10 {
		goto b
	}
	a0 = a - 70493
	if base.B2i32(uint32(a0) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(a0))%64)))&1) != 0 {
		goto e
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto b
	}
	switch a - 70594 {
	case 0, 3:
		goto e
	default:
	}
	a1 = 50
	a2 = 55
	r = 8
	n = 25
	A = 31
	o = 7
	H = 5
	u = 4
	a3 = 65
	i = 2
	a4 = 3
	I = 6
	a5 = 23
	a6 = 46
	c = 10
	v = 9
	a7 = 17
	a8 = 57
	a9 = 75
	ba = 45
	ad = 30
	bb = 22
	bc = 44
	bd = 74
	if base.B2i32(uint32(a-121403) < uint32(a1))|base.B2i32(uint32(a-121344) < uint32(a2))|(base.B2i32(uint32(a-120782) < uint32(a1))|base.B2i32(uint32(a-120772) < uint32(r)))|(base.B2i32(uint32(a-120746) < uint32(n))|base.B2i32(uint32(a-120714) < uint32(A))|(base.B2i32(uint32(a-120688) < uint32(n))|base.B2i32(uint32(a-120656) < uint32(A))))|(base.B2i32(uint32(a-120630) < uint32(n))|base.B2i32(uint32(a-120598) < uint32(A))|(base.B2i32(uint32(a-120572) < uint32(n))|base.B2i32(uint32(a-120540) < uint32(A)))|(base.B2i32(uint32(a-120514) < uint32(n))|base.B2i32(uint32(a-120488) < uint32(n))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(o)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(H))|(base.B2i32(uint32(a-120123) < uint32(u))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(o))|base.B2i32(uint32(a-120077) < uint32(r))|(base.B2i32(uint32(a-120071) < uint32(u))|base.B2i32(uint32(a-120005) < uint32(a3))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(o))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(u)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(i))|(base.B2i32(e == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(a4))|(base.B2i32(uint32(a-119210) < uint32(u))|base.B2i32(uint32(a-119173) < uint32(o)))|(base.B2i32(uint32(a-119163) < uint32(r))|base.B2i32(uint32(a-119149) < uint32(I))|(base.B2i32(uint32(a-119141) < uint32(H))|base.B2i32(uint32(a-118576) < uint32(a5))))|(base.B2i32(uint32(a-118528) < uint32(a6))|base.B2i32(uint32(a-118000) < uint32(c))|(base.B2i32(uint32(a-113821) < uint32(i))|base.B2i32(uint32(a-113808) < uint32(c)))|(base.B2i32(uint32(a-113792) < uint32(v))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(g == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(a4)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(i))|(base.B2i32(g == 110576)|base.B2i32(uint32(a-110581) < uint32(o))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(o)))|(base.B2i32(e == 94176)|base.B2i32(uint32(a-94179) < uint32(i))|(base.B2i32(uint32(a-94095) < uint32(a7))|base.B2i32(uint32(a-94031) < uint32(a8)))))))|(base.B2i32(uint32(a-93952) < uint32(a9))|base.B2i32(uint32(a-93883) < uint32(n))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(n)))|(base.B2i32(uint32(a-93552) < uint32(c))|base.B2i32(uint32(a-93504) < uint32(ba))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(g == 92992)|base.B2i32(uint32(a-93008) < uint32(c))|(base.B2i32(uint32(a-92928) < uint32(a2))|base.B2i32(uint32(a-92912) < uint32(H)))|(base.B2i32(uint32(a-92880) < uint32(ad))|base.B2i32(uint32(a-92864) < uint32(c))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(c)))))|(base.B2i32(uint32(a-92736) < uint32(A))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(bb))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(H))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(a7))))))|(base.B2i32(uint32(a-73440) < uint32(a5))|base.B2i32(uint32(a-73184) < uint32(c))|(base.B2i32(uint32(a-73136) < uint32(bc))|base.B2i32(uint32(a-73120) < uint32(c)))|(base.B2i32(e == 73104)|base.B2i32(uint32(a-73107) < uint32(I))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(i))))|(base.B2i32(uint32(a-73056) < uint32(I))|base.B2i32(uint32(a-73040) < uint32(c))|(base.B2i32(e == 73020)|base.B2i32(uint32(a-73023) < uint32(v)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(bc))|(base.B2i32(e == 72968)|base.B2i32(uint32(a-72960) < uint32(o)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(bb))|(base.B2i32(uint32(a-72818) < uint32(ad))|base.B2i32(uint32(a-72784) < uint32(c)))|(base.B2i32(uint32(a-72760) < uint32(v))|base.B2i32(uint32(a-72714) < uint32(ba))|(base.B2i32(uint32(a-72704) < uint32(v))|base.B2i32(uint32(a-72688) < uint32(c))))|(base.B2i32(z == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(bd))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(i))))))))|(base.B2i32(uint32(a-72154) < uint32(r))|base.B2i32(uint32(a-72106) < uint32(a6))|(base.B2i32(z == 72096)|base.B2i32(uint32(a-72016) < uint32(c)))|(base.B2i32(uint32(a-71995) < uint32(v))|base.B2i32(uint32(a-71991) < uint32(i))|(base.B2i32(uint32(a-71960) < uint32(ad))|base.B2i32(uint32(a-71957) < uint32(i))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(r))|(base.B2i32(uint32(a-71935) < uint32(r))|base.B2i32(uint32(a-71840) < uint32(bd)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(o))|(base.B2i32(uint32(a-71472) < uint32(c))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(c))|base.B2i32(uint32(a-71296) < uint32(a8)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(c))|(base.B2i32(uint32(a-71168) < uint32(a3))|base.B2i32(uint32(a-71128) < uint32(I))))|(base.B2i32(uint32(a-71096) < uint32(v))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(c)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(u))|(base.B2i32(uint32(a-70736) < uint32(c))|base.B2i32(uint32(a-70656) < uint32(a9))))))|(base.B2i32(uint32(a-70625) < uint32(i))|base.B2i32(uint32(a-70599) < uint32(u))|base.B2i32(uint32(a-70604) < uint32(r)))) != 0 {
		goto b
	}
	be = a - 121461
	if base.B2i32(be == 0)|base.B2i32(be == 15) != 0 {
		goto e
	}
	ae = 2
	bf = 10
	J = 7
	bg = 15
	af = 31
	bh = 5
	if base.B2i32(uint32(a-126497) < uint32(ae))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(g == 126464)|base.B2i32(uint32(a-125264) < uint32(bf)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(J))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(bg))))|(base.B2i32(g == 124904)|base.B2i32(uint32(a-124909) < uint32(ae))|(base.B2i32(e == 124670)|base.B2i32(uint32(a-124896) < uint32(J)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(af))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(af))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(bf)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(bh))|base.B2i32(uint32(a-122915) < uint32(ae))|(base.B2i32(uint32(a-122907) < uint32(J))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(J))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(af))|base.B2i32(uint32(a-121499) < uint32(bh))))))|base.B2i32(uint32(a-121505) < uint32(bg)) != 0 {
		goto b
	}
	switch a - 126500 {
	case 0, 3:
		goto e
	default:
	}
	if base.B2i32(g == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto b
	}
	bi = a - 126521
	if base.B2i32(uint32(bi) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(bi))%64)))&1) != 0 {
		goto e
	}
	bj = 10
	bk = 17
	bl = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(bj))|base.B2i32(uint32(a-126635) < uint32(bk))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(bk))|base.B2i32(uint32(a-126592) < uint32(bj))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(bl)))))|(base.B2i32(g == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(bl)))) != 0 {
		goto b
	}
	if uint32(a-126561) < 2 {
		goto e
	}
	ag = base.B2i32(uint32(a-917760) < 240)
m:
	if ag == 0 {
		p = j
		goto d
	}
	L = E + 4
	goto h
b:
	ag = 1
	goto m
e:
	ag = 1
	goto m
}
func Fn5135(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, u, c, h, i, v, w, f, x, C, o, D, y, E, F int32
	var G, H, I, J, K, j, p, L, N, q, r, z, d, A, k, B int32
	var O, s, P, Q, R, S, T, U, V, W, l, t, g int32
	var X int64
	n = 0
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = base.I32_wrap_i64(X)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = l0 + 20
	if h != i {
		goto l
	}
	if e < 0 {
		g = n
		goto a
	}
	v = h
	w = e
m:
	f = w << 1
	m.StepsLeft = b - 1
	x = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto n
	}
	if c&1 == 0 {
		goto o
	}
	o = c & -2
	D = *(*int32)(unsafe.Add(a, uint32(o)+112))
	y = 0
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+968))
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, D+832)
	a = m.M
	b = m.StepsLeft
	switch y {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return g
g:
	g = 0
	goto a
h:
	A = u - e
	if uint32(A) < 40 {
		goto s
	}
	if uint32(A) <= uint32(int32(uint32(u)>>2)) {
		goto t
	}
	if e < 0 {
		goto c
	}
	k = e << 1
	m.StepsLeft = b - 1
	B = Fn1064(m, d, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		g = B
		goto a
	}
	if c&1 == 0 {
		goto u
	}
	s = c & -2
	P = *(*int32)(unsafe.Add(a, uint32(s)+112))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+968))
	if T != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, P+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if h != 0 {
		d = h
		goto h
	}
	v = i
	w = n
	goto m
i:
	if r != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	d = q
	goto h
n:
	q = x
	r = f
	z = v
	goto i
o:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(C)
	goto g
A:
	if p == 0 {
		g = n
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = p
	r = L << 1
	z = N
	goto i
j:
	goto A
b:
	p = 0
	goto j
e:
	if j != 0 {
		p = j
		goto j
	}
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	K = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	j = K
	goto e
r:
	m.StepsLeft = b - 1
	J = Fn1064(m, y, f)
	a = m.M
	b = m.StepsLeft
	j = J
	goto e
q:
	m.StepsLeft = b - 1
	I = Fn1063(m, f, 1)
	a = m.M
	b = m.StepsLeft
	j = I
	goto e
y:
	base.MemoryCopy(m, q, z, r)
	goto z
s:
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
u:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(O)
	goto c
B:
	if t != 0 {
		g = t
		goto a
	}
	goto c
k:
	goto B
d:
	t = 0
	goto k
f:
	if l != 0 {
		t = l
		goto k
	}
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto d
v:
	m.StepsLeft = b - 1
	W = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	l = W
	goto f
x:
	m.StepsLeft = b - 1
	V = Fn1064(m, d, k)
	a = m.M
	b = m.StepsLeft
	l = V
	goto f
w:
	m.StepsLeft = b - 1
	U = Fn1063(m, k, 1)
	a = m.M
	b = m.StepsLeft
	l = U
	goto f
}
func Fn5187(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, q, r, d, s, f, k, t, g, u, h, l, v, i int32
	var n, o, w, x, j, y, z int32
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	m.StepsLeft = c - 1
	r = Fn6741(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if r == e {
		j = e
	} else {
		d = l0 + 1128
		s = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if d == s {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = f + 3816
			k = *(*int32)(unsafe.Add(a, uint32(f)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = k
			*(*int32)(unsafe.Add(a, uint32(k))) = d
			*(*int32)(unsafe.Add(a, uint32(f)+3820)) = d
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
		g = l0 + 1104
		u = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if g == u {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = h + 3936
			l = *(*int32)(unsafe.Add(a, uint32(h)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = l
			*(*int32)(unsafe.Add(a, uint32(l))) = g
			*(*int32)(unsafe.Add(a, uint32(h)+3940)) = g
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		v = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if d == v {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = i + 3816
			n = *(*int32)(unsafe.Add(a, uint32(i)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = n
			*(*int32)(unsafe.Add(a, uint32(n))) = d
			*(*int32)(unsafe.Add(a, uint32(i)+3820)) = d
		} else {
		}
		o = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = o
		w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
		if w == o {
			j = 1
		} else {
			m.StepsLeft = c - 1
			x = Fn5615(m, l0)
			a = m.M
			c = m.StepsLeft
			j = x
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn5188(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, i, f, n, y, Z, d, e, j, z, o, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, A, p, B, g, aj, ak, c, al, h, C, q, D int32
	var k, E, F, G, H, r, I, J, K, am, L, N, O, P, Q, s int32
	var t, u, R, an, S, T, U, v, w, V, ao, ap, W, X, aq, ar int32
	var l, as, at, au, x int32
	_ = as
	Y = m.G0
	i = Y - 16
	m.G0 = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 0 {
		goto f
	}
	x = n
g:
	if x != 16 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
f:
	Z = m.G1
	d = n + 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	j = e & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto k
	}
	g = z
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if ak == d {
		goto m
	}
	c = g + 128
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = -2
	q = *(*int32)(unsafe.Add(a, uint32(i+12)))
	D = q * -480352335
	if uint32(D) <= 1 {
		goto n
	}
	k = D & C
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = int32(uint32(k) >> (uint(E) % 32))
	G = F << 2
	H = h + G
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if r == 0 {
		goto a
	}
	I = 32 - E
	if h != 0 {
		goto p
	}
	J = 0
q:
	K = h + J<<2
	if k == r&-2 {
		goto r
	}
s:
	L = -1
	N = int32(int64(L<<(uint(I)%32)) ^ int64(L))
	O = N & (F + 1)
	P = h + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	s = 2
	t = Q
	u = O
	R = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == t&-2 {
		goto u
	}
v:
	S = (s + u) & N
	T = h + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		s = s + 1
		t = U
		u = S
		R = T
		goto t
	}
a:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if uint32(at) < 4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	x = au
	goto g
k:
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		p = e
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ac == 1 {
		goto y
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, e, ai)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto a
	}
	p = A
b:
	B = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if B == 0 {
		goto a
	}
	g = B
	goto l
y:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if ae != af {
		p = e
		goto b
	}
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
n:
	k = C
	goto o
p:
	J = int32(1) << (uint(I) % 32)
	goto q
c:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 1
	X = ap - W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto C
	}
	l = 0
D:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(X)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
r:
	am = *(*int32)(unsafe.Add(a, uint32(G+K)))
	if am == q {
		v = r
		w = H
		goto c
	}
	goto s
u:
	an = *(*int32)(unsafe.Add(a, uint32(K+u<<2)))
	if an == q {
		v = t
		w = R
		goto c
	}
	goto v
A:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + V
	goto B
C:
	l = W << (uint(32-aq) % 32)
	goto D
w:
	if uint32(n+y<<4) <= uint32(d+4) {
		goto x
	}
	d = d + 16
	goto j
h:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, g, h, q, i, e, r, s, t, u, d int32
	var v, w, j, k, l, f, x int64
	n = m.G0
	b = n - 32
	m.G0 = b
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if v<<32 == -541165879296 {
		goto b
	}
	m.StepsLeft = c - 1
	o = Fn1810(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if w<<32 == -541165879296 {
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn1810(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	if p == 0 {
		d = 0
		goto a
	}
c:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = -4294967296
	l = j & k
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if f&k != -493921239040 {
		goto d
	}
	if l == -493921239040 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, g, 1)
	a = m.M
	c = m.StepsLeft
	d = g
	goto a
e:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(f)
	h = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	m.StepsLeft = c - 1
	e = Fn5377(m, l0, b+28, b+16)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	d = base.B2i32(e != 0)
	goto a
d:
	if l == -493921239040 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = (f^j)&4294967295 | -541165879296
	d = 1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(e) | -493921239040
	goto h
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, g, h, q, i, e, r, s, t, u, d int32
	var v, w, j, k, l, f, x int64
	n = m.G0
	b = n - 32
	m.G0 = b
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if v<<32 == -541165879296 {
		goto b
	}
	m.StepsLeft = c - 1
	o = Fn1810(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if w<<32 == -541165879296 {
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn1810(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	if p == 0 {
		d = 0
		goto a
	}
c:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = -4294967296
	l = j & k
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if f&k != -493921239040 {
		goto d
	}
	if l == -493921239040 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, g, 1)
	a = m.M
	c = m.StepsLeft
	d = g
	goto a
e:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(f)
	h = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	m.StepsLeft = c - 1
	e = Fn5378(m, l0, b+28, b+16)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	d = base.B2i32(e != 0)
	goto a
d:
	if l == -493921239040 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = (f|j)&4294967295 | -541165879296
	d = 1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(e) | -493921239040
	goto h
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, g, h, q, i, e, r, s, t, u, d int32
	var v, w, j, k, l, f, x int64
	n = m.G0
	b = n - 32
	m.G0 = b
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if v<<32 == -541165879296 {
		goto b
	}
	m.StepsLeft = c - 1
	o = Fn1810(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if w<<32 == -541165879296 {
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn1810(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	if p == 0 {
		d = 0
		goto a
	}
c:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = -4294967296
	l = j & k
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if f&k != -493921239040 {
		goto d
	}
	if l == -493921239040 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, g, 1)
	a = m.M
	c = m.StepsLeft
	d = g
	goto a
e:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(f)
	h = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	m.StepsLeft = c - 1
	e = Fn5376(m, l0, b+28, b+16)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	d = base.B2i32(e != 0)
	goto a
d:
	if l == -493921239040 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = f&j&4294967295 | -541165879296
	d = 1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(e) | -493921239040
	goto h
}
func Fn5255(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, h, p, q, f, i, r, s, t, j, u, k, v int32
	var w, l, x, g, y, e, z, A int32
	var B int64
	n = m.G0
	b = n - 16
	m.G0 = b
	d = l1 & -4
	switch l1 & 3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	k = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	l = Fn5256(m, l0, b+k, w, b)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		g = l
		goto b
	}
	e = 0
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y | 16
	e = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x | 8
	e = f
	goto a
d:
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + i
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r & -4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	j = Fn5256(m, l0, b+i, int32(uint32(t)>>7), b)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		g = j
		goto b
	}
	e = 0
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	B = *(*int64)(unsafe.Add(a, uint32(o-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(B)
	h = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + h
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	f = Fn5256(m, l0, b+h, q, b)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto e
	}
	e = 0
	goto a
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, r, s, t, h, u, at, I, au, J, K, av, j, aw, v int32
	var k, ax, w, L, N, ay, O, P, az, aA, aB, c, Q, aC, R, p int32
	var i, aD, S, T, aE, U, V, aF, W, X, Y, x, Z, e, aG, aH int32
	var y, aa, l, aI, d, n, aJ, z, ab, ac, aK, ad, ae, aL, A, aM int32
	var o, af, B, ag, ah, aN, aO, ai, aP, aQ, aR, aS, f, aT, C, aj int32
	var ak, aU, al, aV, D, am, an, aW, aX, ao, ap, aY, q, E, aq, aZ int32
	var F, a0, g, ar, as int32
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H != 0 {
		goto i
	}
	r = 4
j:
	s = G<<2 + 4
	t = G + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 1 {
		goto l
	}
	h = t - 1
	u = s - 4
	at = *(*int32)(unsafe.Add(a, uint32(s+r-8)))
	if at == 0 {
		s = u
		t = h
		goto k
	}
	I = 0
	if 32769 <= uint32(h) {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if uint32(I) < uint32(aw) {
		goto n
	}
	m.StepsLeft = b - 1
	aB = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aB
c:
	if c != 0 {
		goto o
	}
p:
	Z = 0
q:
	e = Z
d:
	if e == 0 {
		as = I
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aG != h {
		goto r
	}
	if u != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return e
i:
	r = H
	goto j
r:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return as
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if aI != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	a0 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = a0
e:
	if g == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ar = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ar))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	as = g
	goto g
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = au + J
	K = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, K)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = av - J
	e = K
	goto d
n:
	v = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	L = w + 24
	if !(uint32(L) <= uint32(ax)) {
		m.StepsLeft = b - 1
		aA = Fn3395(m, l0, 1, 42, 16, v)
		a = m.M
		b = m.StepsLeft
		c = aA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	N = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = v | N
	ay = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	O = ay + N
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = O
	P = w + 8
	if O != 200 {
		c = P
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = v
	c = P
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l2 != 0 {
		goto w
	}
	Q = 0
x:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(Q))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if uint32(h) < 3 {
		Z = c
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	R = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	p = (h<<2 + 7) & 524280
	if base.B2i32(R == 0)|base.B2i32(1024 < uint32(p)) != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = S + p
	if uint32(aD) < uint32(T) {
		goto y
	}
	W = S
	X = T
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = c
	goto d
w:
	Q = 8
	goto x
f:
	m.StepsLeft = b - 1
	Y = Fn3406(m, aC+996, p, base.B2i32(R != 0))
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(x))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto p
y:
	m.StepsLeft = b - 1
	aE = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if aE != 99 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = U + p
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aF) < uint32(V) {
		goto f
	}
	W = U
	X = V
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	e = c
	goto d
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(h) < 3 {
		goto B
	}
	y = aH
C:
	if y != 0 {
		goto D
	}
	aa = 4
E:
	base.MemoryCopy(m, aa, r, u)
	goto t
B:
	y = e + 8
	goto C
D:
	aa = y
	goto E
u:
	d = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = z + 24
	if uint32(ab) <= uint32(aJ) {
		goto F
	}
	A = 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	af = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if af == 99 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aQ+832, af)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aR))))
	if aS != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = C + 8
	ak = C + 24
	if uint32(ak) <= uint32(aT) {
		goto H
	}
	m.StepsLeft = b - 1
	aV = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if aV != 99 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	am = D + 8
	an = D + 24
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aW) < uint32(an) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	*(*int32)(unsafe.Add(a, uint32(D))) = A | d
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	if ao != 200 {
		q = am
		goto b
	}
	ap = am
I:
	E = f
	aq = ap
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = d
	F = aq
h:
	g = F
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = d | ac
	aK = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	ad = aK + ac
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = ad
	ae = z + 8
	if ad != 200 {
		g = ae
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = d
	g = ae
	goto e
b:
	F = q
	goto h
G:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = B + 8
	ah = B + 24
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aN) < uint32(ah) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	*(*int32)(unsafe.Add(a, uint32(B))) = A | d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	if ai != 200 {
		q = ag
		goto b
	}
	E = o
	aq = ag
	goto J
K:
	F = 0
	goto h
a:
	m.StepsLeft = b - 1
	aY = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	q = aY
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	*(*int32)(unsafe.Add(a, uint32(C))) = A | d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = aU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	if al == 200 {
		ap = aj
		goto I
	}
	q = aj
	goto b
v:
	m.StepsLeft = b
	return 0
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, f, z, e, g, A, n, o, i, B, p, q, C int32
	var r, s, j, D, t, u, k, h, v, l, E, F, G, H, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	m.StepsLeft = b - 1
	y = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	d = Fn6707(m, l0, l2, y, c)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&512 == 0 {
		l = d
		goto b
	}
	if f&2048 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f&64 != 0 {
		goto e
	}
	e = z
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&1024 != 0 {
		goto g
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = (C + 208) & 255
	if uint32(g) < 2 {
		h = r
		goto a
	}
	s = r
	j = e + 2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	t = s*10 + (D+208)&255
	u = j + 2
	if uint32(u) < uint32(e+g<<1) {
		s = t
		j = u
		goto h
	}
	k = t
i:
	if k < 0 {
		l = d
		goto b
	}
	h = k
a:
	v = 1
	l = h<<(uint(v)%32) | v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 48
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	F = Fn6838(m, l0, l1, c+8, l3, 1)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	w = F
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
c:
	w = 0
	goto j
d:
	h = int32(uint32(f) >> 16)
	goto a
e:
	e = d + 8
	goto f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = (A - 48) & 255
	if uint32(g) < 2 {
		h = n
		goto a
	}
	o = n
	i = e + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = o*10 + (B-48)&255
	q = i + 1
	if uint32(q) < uint32(e+g) {
		o = p
		i = q
		goto k
	}
	k = p
	goto i
}
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, H, ac, e, ad, c, u, I, v, w, x, l, J, y, z, ae int32
	var af, ag, f, ah, n, A, o, K, ai, aj, L, N, O, p, ak, P int32
	var Q, g, al, i, j, d, B, q, R, am, an, ao, S, T, C, D int32
	var U, V, r, W, E, X, F, s, ap, t, k, Y, Z, aq, ar, aa int32
	var h int32
	var ab, as int64
	G = 0
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(b, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(b, _consts[4])) = 8622604
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	if ab&-4294967296 != -541165879296 {
		goto i
	}
	if l1 == 1 {
		goto h
	}
	H = l2 + 24
	ac = m.G0
	e = ac - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	m.StepsLeft = a - 1
	ad = Fn6419(m, l0, base.I32_wrap_i64(ab), e+4)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ad != 0 {
		goto j
	}
	if c != 0 {
		aa = G
		goto d
	}
	h = G
b:
	m.G0 = e + 16
	if h != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return base.B2i32(h != 0)
d:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	h = aa
	goto b
m:
	*(*int32)(unsafe.Add(b, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = a - 1
	ar = Fn6046(m, l0, H)
	b = m.M
	a = m.StepsLeft
	h = ar
	goto b
j:
	if c != 0 {
		goto o
	}
p:
	as = int64(*(*uint32)(unsafe.Add(b, uint32(H)+4)))
	if as<<32 != -523986010112 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(b, uint32(ae)+uint32(_consts[7])))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+2112))
	h = ag
	goto b
q:
	m.StepsLeft = a - 1
	f = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c + f
	ah = m.G0
	n = ah - 16
	m.G0 = n
	A = f & 2147483632
	if A != 0 {
		goto r
	}
s:
	N = f & 15
	if N == 0 {
		g = f
		goto c
	}
	O = N
	p = A
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*int8)(unsafe.Add(b, uint32(c+p))))
	if ak < 0 {
		goto u
	}
	P = 1
	Q = O - P
	if Q != 0 {
		O = Q
		p = p + P
		goto t
	}
	g = f
c:
	m.G0 = n + 16
	if g != f {
		goto v
	}
	Z = 0
w:
	m.StepsLeft = a - 1
	aq = Fn5985(m, l0, e+8, Z)
	b = m.M
	a = m.StepsLeft
	aa = aq
	goto d
o:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	I = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if base.B2i32(u == 0)|base.B2i32(u != I) != 0 {
		y = u
		z = I
		goto e
	}
	v = c + 1
	w = 8597787
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if l == 0 {
		y = l
		z = x
		goto e
	}
	J = 1
	if l == x {
		v = v + J
		w = w + J
		goto x
	}
	y = l
	z = x
e:
	if y-z != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto p
r:
	o = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = c + o
	m.StepsLeft = a - 1
	ai = Fn311(m, K)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto z
	}
	L = o + 16
	if A != L {
		o = L
		goto y
	}
	goto s
z:
	m.StepsLeft = a - 1
	Fn312(m, n+8, K)
	b = m.M
	a = m.StepsLeft
	aj = *(*int32)(unsafe.Add(b, uint32(n)+12))
	g = aj + o
	goto c
u:
	g = p
	goto c
v:
	if uint32(f) < uint32(g) {
		goto m
	}
	al = m.G0
	i = al - 16
	m.G0 = i
	j = g + c
	d = f - g
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = d & -16
	if B != 0 {
		goto B
	}
C:
	T = d & 15
	if T != 0 {
		goto D
	}
	k = 1
a:
	m.G0 = i + 16
	if k != 0 {
		goto E
	}
	Y = 2
F:
	Z = Y
	goto w
G:
	m.StepsLeft = a - 1
	Fn237(m, s, d, 21522108)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = a - 1
	Fn226(m, t, d, d, 21522124)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = 0
	if X&254 != 194 {
		k = F
		goto a
	}
	s = E + 1
	if s == d {
		k = F
		goto a
	}
	if uint32(d) <= uint32(s) {
		goto G
	}
	ap = int32(*(*int8)(unsafe.Add(b, uint32(j+s))))
	if -64 <= ap {
		k = F
		goto a
	}
	t = E + 2
	if uint32(t) <= uint32(d) {
		goto I
	}
	goto H
B:
	q = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = j + q
	m.StepsLeft = a - 1
	am = Fn311(m, R)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto K
	}
	S = q + 16
	if B != S {
		q = S
		goto J
	}
	goto C
K:
	m.StepsLeft = a - 1
	Fn312(m, i+8, R)
	b = m.M
	a = m.StepsLeft
	an = *(*int32)(unsafe.Add(b, uint32(i)+12))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	E = an + q
	X = ao
	goto f
D:
	C = j + d&2147483632
	D = B
	U = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if V < 0 {
		E = D
		X = V
		goto f
	}
	r = 1
	W = U - r
	if W != 0 {
		C = C + r
		D = D + r
		U = W
		goto L
	}
	k = r
	goto a
I:
	j = j + t
	d = d - t
	goto A
E:
	Y = 1
	goto F
k:
	*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(h) | -489626271744
	goto l
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, e, f, w, c, l, x, y, z, p, A, q, g, B, r int32
	var h, C, d, D, E, F, j, n, s, t, G, H, I, J, k, u int32
	var o int32
	var K int64
	i = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(i)
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = m.G0
	c = w - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if x&48 != 0 {
		j = f
		n = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 25437567 {
		j = f
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	p = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	q = c + p
	m.StepsLeft = b - 1
	g = Fn5121(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		d = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == g {
		d = g
		goto a
	}
	r = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	m.StepsLeft = b - 1
	h = Fn5121(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		d = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != h {
		r = h
		goto e
	}
	d = h
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if d == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	j = d
	n = F
c:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 25515568)&base.B2i32(t != 25515592) != 0 {
		k = i
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if G&96 != 0 {
		k = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if H != 483 {
		k = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = base.B2i32(I != J)
b:
	*(*uint8)(unsafe.Add(a, uint32(e+15))) = uint8(k)
	o = 1
g:
	m.G0 = c + 16
	if o != 0 {
		goto h
	}
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
f:
	u = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, u, 1)
	a = m.M
	b = m.StepsLeft
	o = u
	goto g
h:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = K | -515396075520
	goto i
}
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, f, y, ah, z, A, g, h, ai, B, aj, c, ak, C int32
	var al, D, E, F, G, i, d, H, I, J, K, L, N, O, j, k int32
	var P, am, Q, R, l, n, an, S, ao, e, ap, T, aq, U, V, W int32
	var X, Y, o, Z, aa, p, ab, t, ar, ac, u, q, ad, ae, af, as int32
	var r, at, au, ag, s int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) <= uint32(w) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = w - v
	if uint32(l2) <= uint32(x) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G-i) < uint32(l2) {
		s = 0
		goto a
	}
	d = l2 + i
	H = G - d
	if uint32(l2-x) < uint32(H) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Y - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < uint32(Z) {
		goto i
	}
	ae = Z
	af = o
j:
	as = m.G0
	r = as - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	m.StepsLeft = b - 1
	at = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = at
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return s
b:
	s = 1
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(y) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, f, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn10874(m, c, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = ah + f*12
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(A) {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(g) {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if h != A+ai {
		goto p
	}
	if uint32(h-g) < uint32(l2) {
		goto o
	}
	B = l2 + g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj + l2
	if B != h {
		goto c
	}
	c = f + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ak) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(C) <= uint32(c) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = al + c*12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + F
	if F == 0 {
		goto m
	}
c:
	goto l
h:
	I = 1
	if uint32(d) <= uint32(i) {
		s = I
		goto a
	}
	J = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(K) {
		goto f
	}
	N = L - K
	O = d - J
	if uint32(N) < uint32(O) {
		goto t
	}
	j = O
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(k) < uint32(P) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	s = I
	goto a
t:
	j = N
	goto u
x:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) < uint32(d) {
		J = X
		goto s
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn10874(m, e, T)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = am + k*12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(R) {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(l) {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if n != R+an {
		goto B
	}
	if uint32(n-l) < uint32(j) {
		goto A
	}
	S = j + l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + j
	if S != n {
		goto d
	}
	e = k + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ap) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(T) <= uint32(e) {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = aq + e*12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V + W
	if W == 0 {
		goto y
	}
d:
	goto x
E:
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	ag = au + u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag - p
	goto b
i:
	aa = 12
	p = H
	ab = o
	t = Y*aa - aa
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = ar + t
	u = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if uint32(p) <= uint32(u) {
		goto E
	}
	q = ab - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(q) < uint32(ad) {
		p = p - u
		ab = q
		t = t - 12
		goto F
	}
	ae = ad
	af = q
	goto j
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var w, d, x, y, g, i, j, k, l, n, o, p, z, h, e int32
	var f, q, r, s, t int64
	var u, A, a, v float64
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	g = *(*int32)(unsafe.Add(b, uint32(y)))
	i = 25494368
	if uint32(g) < uint32(i) {
		goto d
	}
	j = i
e:
	if uint32(g) < 25494080 {
		goto f
	}
	k = j
g:
	l = base.I32_div_s(g-k, int32(24))
	if uint32(l) < 9 {
		goto b
	}
	n = 0
	switch l - 9 {
	case 0, 1:
		goto h
	case 2:
		goto b
	case 3, 4, 5:
		goto i
	default:
		e = n
	}
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
i:
	*(*int32)(unsafe.Add(b, _consts[4])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 1
	goto a
b:
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(f) <= 18446743536838639615 {
		goto j
	}
	p = 0
	m.StepsLeft = c - 1
	z = Fn1672(m, l1, l2, d+8)
	b = m.M
	c = m.StepsLeft
	if z == p {
		e = p
		goto a
	}
	A = *(*float64)(unsafe.Add(b, uint32(d)+8))
	a = A
k:
	h = 0
	q = base.I64_reinterpret_f64(a)
	r = q & 9223372036854775807
	s = 9218868437227405312
	if base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == h)|(base.B2i32(q == int64(-9223372036854775807-1))|base.B2i32(r == s)|base.B2i32(uint64(s) < uint64(r)))|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == h)|base.F64_ne(a, base.F64_trunc(a))) == h {
		goto l
	}
	if base.F64_ne(a, a) != 0 {
		goto m
	}
	v = a
n:
	t = base.I64_reinterpret_f64(v)
o:
	*(*int64)(unsafe.Add(b, uint32(l3))) = t
	goto c
d:
	j = 25494080
	goto e
f:
	k = 25493792
	goto g
h:
	m.StepsLeft = c - 1
	o = Fn5385(m, l1, l2)
	b = m.M
	c = m.StepsLeft
	if o == 0 {
		e = n
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l3))) = base.I64_extend_i32_u(o) | -493921239040
	goto c
j:
	if uint64(f) < 18446743528248705024 {
		goto p
	}
	u = base.F64_convert_i32_s(base.I32_wrap_i64(f))
q:
	a = u
	goto k
p:
	u = base.F64_reinterpret_i64(f)
	goto q
l:
	t = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	goto o
m:
	v = math.Float64frombits(uint64(0x7ff8000000000000))
	goto n
}
func Fn6052(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, s, i int64
	var d, t, u, b, j, k, l, e, v, n, o, p, f, w, g, q int32
	var x, r, y, z, A int32
	_, _ = z, A
	h = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if h&-4294967296 == -523986010112 {
		goto a
	}
	d = base.I32_wrap_i64(h)
	if d == 0 {
		goto a
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l1+16)+4)))
	if s<<32 == -498216206336 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == l1+48 {
		goto c
	}
d:
	n = 25494368
	if uint32(b) < uint32(n) {
		goto e
	}
	o = n
f:
	if uint32(b) < 25494080 {
		goto g
	}
	p = o
h:
	f = base.I32_div_s(b-p, int32(24))
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(f)%32))&1 == 0) != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[67])))
	g = (w*base.I32_wrap_i64(i) + 7) & -8
	if g == 0 {
		goto b
	}
	q = l1 & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 5 {
		goto j
	}
k:
	A = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(g)))
b:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c
	return
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = 25494368
	if uint32(b) < uint32(j) {
		goto m
	}
	k = j
n:
	if uint32(b) < 25494080 {
		goto o
	}
	l = k
p:
	e = base.I32_div_s(b-l, int32(24))
	if base.B2i32(14 < uint32(e))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(e)%32))&1 == 0) != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[67])))
	if uint32(v*base.I32_wrap_i64(i)) < 97 {
		goto a
	}
	goto d
m:
	k = 25494080
	goto n
o:
	l = 25493792
	goto p
e:
	o = 25494080
	goto f
g:
	p = 25493792
	goto h
j:
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(g)))
	goto k
}
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, f, S, j, p, z, d, g, k, A, u, B, C, D, E, v int32
	var F, G, q, l, H, r, s, I, w, T, U, V, W, X, Y, Z int32
	var aa, t, x, ab, ac, n, J, y, K, L, N, ad, c, e, o, h int32
	var i, ae, af, O, P, ag, Q int32
	R = m.G0
	f = R - 16
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = S - j
	if 2 <= uint32(p) {
		goto f
	}
	r = 0
g:
	s = r + 1
	m.StepsLeft = b - 1
	I = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto h
	}
	n = I
	J = p
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(J) >> 1)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	if j != 0 {
		goto j
	}
	y = 2
k:
	K = f + 12
	L = 8
	N = f + L
	ad = m.G0
	c = ad - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn322(m, c+L, y, e, n, o)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != e {
		goto l
	}
	O = h
	P = e
m:
	*(*int32)(unsafe.Add(a, uint32(K))) = P
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 16
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(n+r))) = uint8(ag)
	Q = n
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	z = j + p&-2
	d = j
	g = int32(uint32(p) >> 1)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(k) < 128 {
		q = d
		l = g
		goto a
	}
	if k&63488 != 55296 {
		goto p
	}
	A = 56320
	if k&A != A {
		goto q
	}
r:
	q = d
	l = g + 2
a:
	H = q + 2
	if uint32(H) < uint32(z) {
		d = H
		g = l
		goto o
	}
	r = l
	goto g
s:
	q = d
	l = g + 2
	goto a
d:
	v = int32(uint32(D) >> 11)
	F = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + 1
	if v != 0 {
		v = int32(uint32(v) >> 5)
		F = G
		goto t
	}
	q = E
	l = G
	goto a
p:
	C = g
	D = k
	E = d
	goto d
u:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if B&64512 != 56320 {
		goto s
	}
	C = g - 1
	D = k<<10 + B - 56613888
	E = u
	goto d
q:
	u = d + 2
	if u != z {
		goto u
	}
	goto r
h:
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, T+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if x == 0 {
		Q = w
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = x
	J = ab - ac
	goto i
e:
	goto y
b:
	x = 0
	goto e
c:
	if t != 0 {
		x = t
		goto e
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	aa = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	t = aa
	goto c
x:
	m.StepsLeft = b - 1
	Z = Fn1064(m, w, s)
	a = m.M
	b = m.StepsLeft
	t = Z
	goto c
w:
	m.StepsLeft = b - 1
	Y = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	t = Y
	goto c
j:
	y = j
	goto k
z:
	m.StepsLeft = b - 1
	Fn226(m, h, o, o, 21522396)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn226(m, i, e, e, 21522412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(e) < uint32(i) {
		goto A
	}
	if uint32(o) < uint32(h) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn323(m, c, y+i<<1, e-i, n+h, o-h)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ae + h
	P = af + i
	goto m
}
func Fn6460(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e int64
	var d, f, j, k, g, h, i int32
	c = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		if f != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(f)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			m.StepsLeft = b - 1
			m.T0[k].(func(*base.Module, int32))(m, f)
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	if g != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	if h != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	if i != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6501(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var K, o, i, j, p, L, k, q, d, c, e, r, s, N, O, t int32
	var u, P, Q, f, g, R, v, S, T, U, w, x, y, z, l, n int32
	var V, W, A, X, h, B, C, Y, D int32
	var E, F, G, H, I, J int64
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = K + 16
	E = *(*int64)(unsafe.Add(a, uint32(o)))
	if E&4294967264 == 0 {
		goto e
	}
	i = o
	j = 16
	p = 0
	F = E
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = L + j
	G = *(*int64)(unsafe.Add(a, uint32(k)))
	if G&-4294967296 != -506806140928 {
		h = k
		goto a
	}
	q = base.I32_wrap_i64(G)
	if uint32(q) < 15 {
		h = k
		goto a
	}
	if F&16 == 0 {
		goto g
	}
	d = q - 14
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = 48
	if r&s == s {
		goto h
	}
	t = 1023
	u = int32(uint32(r)>>11) & t
	if u != t {
		n = u
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(Q+5))))
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		l = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = R&15 - 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if S&8 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+v<<2)+44))
	w = U
j:
	x = int32(uint32(w) >> 8)
	if x == 16777215 {
		l = f
		goto c
	}
	y = x + 1
	if uint32(f) < uint32(y) {
		goto k
	}
	z = f
l:
	l = z
c:
	n = l
b:
	if uint32(n) <= uint32(d) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = int32(uint32(W)>>6) & 31
	if uint32(d) < uint32(A) {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = X + (d-A)<<3
a:
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	I = H & -4294967296
	B = base.B2i32(I == -506806140928)
	if B&base.B2i32(base.I32_wrap_i64(H) != 9) != 0 {
		goto o
	}
	if I != -506806140928 {
		goto p
	}
d:
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N-12)))
	n = O
	goto b
i:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g+v<<1)+36)))
	w = T
	goto j
k:
	z = y
	goto l
n:
	h = c + d<<3 + 16
	goto a
p:
	C = p + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Y + 16
	J = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint32(C) < uint32(int32(uint32(base.I32_wrap_i64(J))>>5)) {
		i = D
		j = j + 8
		p = C
		F = J
		goto f
	}
	goto d
	goto d
}
func Fn6614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, h, l, y, n, c, f, o, p, z, A, q, B, C, D int32
	var r, i, s, E, t, d, F, G, H, j, I, J, k, K, L, u int32
	var N, v, g int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if n == 25511584 {
		d = h
		goto b
	}
	c = n
	f = h
	o = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|base.B2i32(c == 25511488)) == 0)&base.B2i32(c != 25511464) != 0 {
		goto d
	}
	r = f + 16
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	if t != 25511584 {
		c = t
		f = i
		o = s
		goto c
	}
	d = i
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+412))
	m.StepsLeft = b - 1
	Fn6985(m, e+8, d, l0, H)
	a = m.M
	b = m.StepsLeft
	j = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if I == j {
		g = j
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(uint32(J) >> 8)
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u = int32(uint32(L)>>6) & 31
	if uint32(k) < uint32(u) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = N + (k-u)<<3
g:
	w = *(*int64)(unsafe.Add(a, uint32(v)))
	if w&-4294967296 != -498216206336 {
		g = j
		goto a
	}
	g = base.I32_wrap_i64(w)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
d:
	p = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if z&48 != 0 {
		g = p
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != 25500332 {
		g = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+16)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25511584 {
		d = q
		goto b
	}
	r = f + 24
	goto e
f:
	v = d + k<<3 + 16
	goto g
}
func Fn6645(m *base.Module, l0 int32, l1 int32) {
	var as uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, F, au, l, G, av, H, aw, I, J, K, L, n, c, o, e int32
	var N, ax, O, P, f, ay, Q, R, S, T, p, q, r, s, t, az int32
	var u, g, aA, v, w, aB, U, x, V, aC, aD, aE, aF, W, aG, X int32
	var y, aH, z, Y, aI, d, aJ, Z, aa, ab, h, A, ac, ad, i, aK int32
	var aL, aM, j, k, aN, ae, aO, aP, aQ, B, af, C, aR, ag, ah, aS int32
	var ai, aj, aT, aU, ak, aV, aW, al, aX, aY, aZ, a0, D, a1, a2, am int32
	var a3, a4, an, ao, a5, a6, ap, a7, a8, aq, a9, ba, bb, bc, E, bd int32
	var be, ar, bf int32
	_, _, _, _, _, _, _ = aA, aN, aQ, a1, a3, bd, bf
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(at)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = au
	G = F << 2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	H = 1
	m.StepsLeft = b - 1
	aw = Fn11036(m, av+12, H, H)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto h
	}
	I = 4
	J = G - I
	if J != 0 {
		l = l + I
		G = J
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = L
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	N = e & 128
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = e & 15
	if O == o {
		q = o
		r = o
		goto a
	}
	P = m.G1
	f = P + 52
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay != Q&1073741823 {
		v = 63
		goto b
	}
	if e&3 != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R - 1
	w = 0
j:
	if w != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB != 0 {
		goto l
	}
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if aH == X {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn1036(m, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ == Y {
		goto o
	}
p:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if aa != 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1036(m, aL, 0)
	a = m.M
	b = m.StepsLeft
r:
	aM = m.G0
	j = aM - 16
	m.G0 = j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	aN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j)+12)), base.Ui32(k), base.Ui32(k)))
	ae = *(*int32)(unsafe.Add(a, _consts[68]))
	if ae == k {
		goto e
	}
	aO = 25952368
	m.StepsLeft = b - 1
	Fn1032(m, 25948576, aO, ae)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	if aP == 0 {
		goto e
	}
	aQ = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
e:
	m.G0 = j + 16
	B = 0
	af = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if af == B {
		C = B
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	C = B
f:
	m.G0 = d + 16
	if C != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = Fn1044(m, aR)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto t
	}
	ah = n + 4
	if ah != L+K<<2 {
		n = ah
		goto i
	}
c:
	m.StepsLeft = b
	return
t:
	a4 = m.G1
	an = 40
	*(*int32)(unsafe.Add(a, uint32(a4+an))) = ag
	ao = 8530256
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+an)))
	m.StepsLeft = b - 1
	ap = Fn927(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a7 < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	a8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aq = a8
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	ba = *(*int32)(unsafe.Add(a, _consts[34]))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bb == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bc = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	bd = Fn985(m, ao, bc, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, E)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	be = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	bf = Fn985(m, ap, be, 1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = ba
	*(*int32)(unsafe.Add(a, _consts[33])) = a9
	if base.B2i32(aq == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620006
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = m.G1
	ai = 40
	*(*int32)(unsafe.Add(a, uint32(aS+ai))) = w
	aj = 8530192
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT+ai)))
	m.StepsLeft = b - 1
	ak = Fn927(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	if aV < 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	al = aW
A:
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	aY = *(*int32)(unsafe.Add(a, _consts[34]))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aZ == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a0 = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	D = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, aj, a0, 1, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, D)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	a2 = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	am = 25925896
	m.StepsLeft = b - 1
	a3 = Fn985(m, ak, a2, 1, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aY
	*(*int32)(unsafe.Add(a, _consts[33])) = aX
	if base.B2i32(al == 0) == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = v
	goto j
a:
	s = c + 4
E:
	as++
	if as&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	az = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t), base.Ui32(q)))
	if t != az {
		goto E
	}
	u = 0
	if base.B2i32(O == u)|base.B2i32(N == u) == u {
		goto F
	}
G:
	g = 0
	if base.B2i32(ax == g)&base.B2i32(g <= t) != 0 {
		v = g
		goto b
	}
	aA = base.AtomicNotify(m, s, int32(0), int32(1))
	v = g
	goto b
d:
	if N != 0 {
		goto H
	}
I:
	S = Q << 1 & (e << 29) >> 31 & 2147483647
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	if p == P+124 {
		q = S
		r = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p-4))) = T
	q = S
	r = f
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 16
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = 0
	goto G
l:
	U = 0
	x = U
	V = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+x)))
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+324))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	W = V + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) < uint32(aG) {
		x = x + 4
		V = W
		goto J
	}
	goto m
o:
	Z = 0
	m.StepsLeft = b - 1
	Fn1036(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	goto p
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = z + 28
	h = Y
	A = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(h == 28)|base.B2i32(h == 73) == 0 {
		goto M
	}
	i = h
N:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1036(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == 28)|base.B2i32(i == 73) != 0 {
		C = i
		goto f
	}
	goto r
M:
	if 3 <= A {
		goto K
	}
	m.StepsLeft = b - 1
	ac = Fn1037(m, ab, A, 25349932, 0)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ad != 0 {
		h = ac
		A = ad
		goto L
	}
	i = ac
	goto N
z:
	al = 0
	goto A
C:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto D
u:
	aq = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn6661(m *base.Module, l0 int32, l1 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, d, c, g, x, W, y, z, h, X, A, B, C, D, k int32
	var l, n, o, p, Y, q, i, Z, r, s, aa, t, E, ab, ac, ad int32
	var ae, F, af, u, ag, ah, ai, G, e, H, aj, ak, j, al, am, an int32
	var ao, ap, aq, I, ar, as, J, K, at, au, L, av, aw, N, ax, ay int32
	var az, aA, v, aB, aC, O, aD, aE, P, Q, aF, aG, R, aH, aI, S int32
	var aJ, aK, aL, aM, w, aN, aO, T, aP int32
	_, _, _, _, _, _ = Z, an, aB, aD, aN, aP
	f = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = g & 128
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = g & 15
	if y == f {
		l = f
		n = f
		goto a
	}
	z = m.G1
	h = z + 52
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != A&1073741823 {
		r = 63
		goto b
	}
	if g&3 != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B - 1
	s = 0
e:
	if s == 0 {
		goto f
	}
	as = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(as+J))) = s
	K = 8530192
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	if av < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = aw
h:
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if az == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aA = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aB = Fn985(m, K, aA, 1, v)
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
i:
	m.StepsLeft = b - 1
	aC = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	aD = Fn985(m, L, aC, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = ay
	*(*int32)(unsafe.Add(a, _consts[33])) = ax
	if base.B2i32(N == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = m.G1
	P = 40
	*(*int32)(unsafe.Add(a, uint32(aE+P))) = G
	Q = 8530256
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+P)))
	m.StepsLeft = b - 1
	R = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	if aH < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	S = aI
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[33]))
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	w = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Q, aM, 1, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, w)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	aO = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, R, aO, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aK
	*(*int32)(unsafe.Add(a, _consts[33])) = aJ
	if base.B2i32(S == 0) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = r
	goto e
a:
	o = c + 4
t:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(p), base.Ui32(l)))
	if p != Y {
		goto t
	}
	q = 0
	if base.B2i32(y == q)|base.B2i32(x == q) == q {
		goto u
	}
v:
	i = 0
	if base.B2i32(W == i)&base.B2i32(i <= p) != 0 {
		r = i
		goto b
	}
	Z = base.AtomicNotify(m, o, int32(0), int32(1))
	r = i
	goto b
c:
	if x != 0 {
		goto w
	}
x:
	C = A << 1 & (g << 29) >> 31 & 2147483647
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	if k == z+124 {
		l = C
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = D
	l = C
	n = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = c + 16
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto v
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	u = l0 - 32
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	G = Fn1044(m, ai)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	ak = m.T0[H].(func(*base.Module, int32, int32) int32)(m, aj, d+12)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if j != 0 {
		goto A
	}
B:
	if ak != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+160))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if ao != ap+aq {
		goto d
	}
	I = 1
	m.StepsLeft = b - 1
	ar = Fn11036(m, e+168, I, I)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto l
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
y:
	t = 0
	E = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+t)))
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+324))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	F = E + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(F) < uint32(af) {
		t = t + 4
		E = F
		goto C
	}
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto B
g:
	N = 0
	goto h
j:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto k
o:
	S = 0
	goto p
r:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn6664(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, g, q, D, E, r, s, t, u, i, ae, F, G, H, af, I int32
	var v, w, j, e, x, J, k, ag, c, K, ah, ai, aj, ak, al, L int32
	var am, N, O, an, P, ao, y, Q, ap, aq, z, R, S, A, l, ar int32
	var T, U, as, at, n, V, W, o, f, B, X, p, au, d, Y, av int32
	var aw, ax, ay, az, Z, aA, aa, ab, aB, ac, aC, C, ad, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, aj, ak, al, am, an, au, aw, ax, ay, az, aA, aB
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 4 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto d
	}
	R = 4
	S = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if S != 0 {
		goto e
	}
	n = R
	V = 0
f:
	W = n + V<<2
	if uint32(n) < uint32(W) {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
i:
	m.StepsLeft = a
	return 1
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto j
	}
	if 268435455 < uint32(g) {
		goto k
	}
	q = 1
	D = 3
	E = g << (uint(D) % 32)
	r = g
	s = g<<(uint(q)%32) | base.B2i32(uint32(D) < uint32(q<<(uint(0-base.I32_clz(E-q))%32)-E))
l:
	m.StepsLeft = a - 1
	t = Fn1061(m, s<<2)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto m
	}
	if r == 0 {
		goto n
	}
	u = t
	i = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = ae
	F = 4
	G = i + F
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	I = H + af<<2
	if uint32(G) < uint32(I) {
		u = u + F
		i = G
		goto o
	}
	v = H
	w = I
p:
	if uint32(v) < uint32(w) {
		goto q
	}
r:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn1062(m, aq)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	goto i
j:
	r = 0
	s = 1
	goto l
k:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 0
n:
	v = h
	w = h + r<<2
	goto p
s:
	ap = m.G1
	*(*int32)(unsafe.Add(b, uint32(ap+40))) = N
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	if e != 0 {
		goto u
	}
v:
	Q = j + 4
	if uint32(Q) < uint32(w) {
		j = Q
		goto t
	}
	goto r
u:
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	J = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if J != 0 {
		goto w
	}
	y = x
x:
	if e+20 != y {
		goto y
	}
z:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto v
w:
	k = x
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = Fn5928(m, k+4)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	if c == 0 {
		goto a
	}
	K = 1
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(K)))
	if ah != K {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn5928(m, c+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn5928(m, c+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ak = Fn5928(m, c+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn5928(m, c+60)
	b = m.M
	a = m.StepsLeft
	L = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if L != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	N = Fn932(m, c+20)
	b = m.M
	a = m.StepsLeft
	if N != 0 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if 8 <= uint32(O) {
		goto D
	}
	m.StepsLeft = a - 1
	an = Fn5928(m, c+8)
	b = m.M
	a = m.StepsLeft
E:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
a:
	P = k + 8
	if uint32(P) < uint32(x+J<<3) {
		k = P
		goto A
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+8))
	y = ao
	goto x
B:
	if uint32(L) <= 2 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	goto C
F:
	m.StepsLeft = a - 1
	am = Fn5928(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto G
D:
	if uint32(O) < 11 {
		goto E
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = a - 1
	Fn1062(m, y)
	b = m.M
	a = m.StepsLeft
	goto z
d:
	m.StepsLeft = a
	return 0
e:
	A = z
	l = R
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = 0
	*(*int32)(unsafe.Add(b, uint32(A))) = ar
	T = 4
	U = l + T
	if uint32(U) < uint32(S<<2+4) {
		A = A + T
		l = U
		goto H
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = as
	V = at
	goto f
I:
	aD = m.G1
	*(*int32)(unsafe.Add(b, uint32(aD+40))) = aa
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = n
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	if f != 0 {
		goto K
	}
L:
	ad = o + 4
	if uint32(ad) < uint32(W) {
		o = ad
		goto J
	}
	goto h
K:
	B = *(*int32)(unsafe.Add(b, uint32(f)+8))
	X = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if X != 0 {
		goto M
	}
	C = B
N:
	if f+20 != C {
		goto O
	}
P:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto L
M:
	p = B
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	au = Fn5928(m, p+4)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(p)))
	if d == 0 {
		goto b
	}
	Y = 1
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(Y)))
	if av != Y {
		goto b
	}
	m.StepsLeft = a - 1
	aw = Fn5928(m, d+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn5928(m, d+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn5928(m, d+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn5928(m, d+60)
	b = m.M
	a = m.StepsLeft
	Z = *(*int32)(unsafe.Add(b, uint32(d)+56))
	if Z != 0 {
		goto R
	}
S:
	m.StepsLeft = a - 1
	aa = Fn932(m, d+20)
	b = m.M
	a = m.StepsLeft
	if aa != 0 {
		goto I
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if 8 <= uint32(ab) {
		goto T
	}
	m.StepsLeft = a - 1
	aB = Fn5928(m, d+8)
	b = m.M
	a = m.StepsLeft
U:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
b:
	ac = p + 8
	if uint32(ac) < uint32(B+X<<3) {
		p = ac
		goto Q
	}
	aC = *(*int32)(unsafe.Add(b, uint32(f)+8))
	C = aC
	goto N
R:
	if uint32(Z) <= 2 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(b, uint32(d)+56)) = 0
	goto S
V:
	m.StepsLeft = a - 1
	aA = Fn5928(m, d+48)
	b = m.M
	a = m.StepsLeft
	goto W
T:
	if uint32(ab) < 11 {
		goto U
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = a - 1
	Fn1062(m, C)
	b = m.M
	a = m.StepsLeft
	goto P
}
func Fn6887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, x, c, y, z, A, B, g, h, i, j, C, S, D, E, k int32
	var F, G, H, l, n, I, T, o, J, K, d, L, N, U, O, e int32
	var p, q, r, s, t, P, u, V, v, w, f, W, Q int32
	_ = V
	R = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	x = *(*int32)(unsafe.Add(a, uint32(R)+1316))
	c = *(*int32)(unsafe.Add(a, uint32(x)+24))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	z = 32 - y
	if c != 0 {
		goto b
	}
	A = 0
c:
	B = 2
	g = c + A<<(uint(B)%32)
	h = l0 * -480352335
	i = int32(uint32(h) >> (uint(y) % 32))
	j = g + i<<3
	C = *(*int32)(unsafe.Add(a, uint32(c+i<<(uint(B)%32))))
	if C == 0 {
		d = j
		goto a
	}
	if h == C&-2 {
		goto d
	}
e:
	D = -1
	E = int32(int64(D<<(uint(z)%32)) ^ int64(D))
	k = E & (i + 1)
	F = g + k<<3
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	if G == 0 {
		d = F
		goto a
	}
	H = k
	l = 2
	n = F
	I = G
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == I&-2 {
		goto g
	}
h:
	o = (H + l) & E
	J = g + o<<3
	K = *(*int32)(unsafe.Add(a, uint32(c+o<<2)))
	if K != 0 {
		H = o
		l = l + 1
		n = J
		I = K
		goto f
	}
	d = J
a:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if N != 0 {
		goto i
	}
	O = 0
j:
	e = l1 - O
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if q != 0 {
		goto k
	}
	f = p
l:
	if f == p+q<<4 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W == e {
		goto n
	}
	Q = 0
o:
	m.StepsLeft = b
	return Q
b:
	A = int32(1) << (uint(z) % 32)
	goto c
d:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S == l0 {
		d = j
		goto a
	}
	goto e
g:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T == l0 {
		d = n
		goto a
	}
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = U + 33
	goto j
k:
	r = p
	s = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(s) >> 1)
	P = r + t<<4
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	V = base.B2i32(uint32(u) < uint32(e))
	if uint32(u) < uint32(e) {
		goto q
	}
	v = r
r:
	if uint32(u) < uint32(e) {
		goto s
	}
	w = t
t:
	if w != 0 {
		r = v
		s = w
		goto p
	}
	f = v
	goto l
q:
	v = P + 16
	goto r
s:
	w = s + (t ^ -1)
	goto t
m:
	m.StepsLeft = b
	return 0
n:
	Q = f
	goto o
}
func Fn6890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, c, l, H, I, J, K, L, n, N, o, p, O, P, Q int32
	var R, d, S, q, T, r, U, j, s, V, t, g, W, X, u, Y int32
	var Z, v, aa, w, x, y, z, h, ab, ac, A, ad, ae, af, B, e int32
	var i, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var C, D, E, F int64
	_, _, _, _, _, _ = I, J, K, L, N, O
	G = m.G0
	f = G - 16
	m.G0 = f
	C = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if C&-4294967296 == -523986010112 {
		goto b
	}
	c = base.I32_wrap_i64(C)
	l = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(l)))
	if H != l {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	J = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	o = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P+40))) = o
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	D = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	m.StepsLeft = b - 1
	Fn6891(m, l1, R, f+8)
	a = m.M
	b = m.StepsLeft
	E = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if E&-4294967296 == D {
		goto c
	}
	d = base.I32_wrap_i64(E) & -4
	if d == 0 {
		goto c
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+80))))
	if S == 0 {
		goto j
	}
	q = 1
	T = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+80)), base.Ui32(q)))
	if T == q {
		goto k
	}
l:
	B = l1 + 48
	F = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(F) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(F)
	i = e & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if ah == 0 {
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aj == 1 {
		goto m
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, e, aq)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(B))) = -523986010112
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	if uint32(n) <= 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto h
o:
	m.StepsLeft = b - 1
	N = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto p
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(p) {
		goto q
	}
	m.StepsLeft = b - 1
	O = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
r:
	goto n
q:
	if uint32(p) < 11 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
k:
	r = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if w != 8 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	x = Fn932(m, d+40)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto w
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(af+40))) = x
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = r
	s = r
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 0
	g = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(V+j))), base.Ui32(t)))
	if g == t {
		goto e
	}
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if X == W {
		goto y
	}
	u = 1
	Y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(u)))
	if Y != u {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn2964(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
e:
	v = s + 1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(v) < uint32(aa) {
		j = j + 4
		s = v
		goto z
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto B
	}
C:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 4 {
		goto D
	}
E:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto f
	}
	ab = 0
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if ac == ab {
		goto A
	}
	A = 1
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(A)))
	if ad != A {
		goto f
	}
	m.StepsLeft = b - 1
	ae = Fn2964(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
f:
	goto x
B:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto E
m:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto a
	}
	goto d
	goto d
}
func Fn6940(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, e, i, g, J, f, c, o, d, p, q, j, r, s, t, u int32
	var v, K, w, x, L, y, N, k, l, O, n, P, z, A, Q, R int32
	var S, B, T, C, U, h, V, W int32
	var D float64
	var E, F, G, H int64
	I = m.G0
	e = I - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto d
	}
	g = 1
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = J - i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(l1, l1) != 0 {
		goto f
	}
	D = l1
g:
	o = 0
	E = base.I64_reinterpret_f64(l1)
	F = E & 9223372036854775807
	G = 9218868437227405312
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == o)|(base.B2i32(E == int64(-9223372036854775807-1))|base.B2i32(F == G)|base.B2i32(uint64(G) < uint64(F)))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == o)|base.F64_ne(l1, base.F64_trunc(l1))) != 0 {
		goto h
	}
	H = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(l1)) | -541165879296
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(f) <= 2 {
		goto j
	}
	if uint32(f) < 1073741823 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+160))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = K + w
	x = 0
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, x)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = L - w
	l = x
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	n = 11
	if l == 0 {
		h = n
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn1835(m, P, e+12, c+16)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		h = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if A == Q {
		goto l
	}
	B = A
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(T+B<<2))) = z
	C = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = U + C
	h = C
b:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = e + 16
	m.StepsLeft = b
	return h
d:
	g = i
	goto e
f:
	D = math.Float64frombits(uint64(0x7ff8000000000000))
	goto g
h:
	H = base.I64_reinterpret_f64(D)
	goto i
c:
	l = k
	goto k
a:
	m.StepsLeft = b - 1
	N = Fn5977(m, d, g, f, 0)
	a = m.M
	b = m.StepsLeft
	k = N
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if y != 0 {
		k = y
		goto c
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if f == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f == 1 {
		goto o
	}
	if base.I32_extend8_s(j) < 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	if r == 255 {
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if s < 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[70]))))
	if t == 255 {
		goto a
	}
	u = q + r<<8 + t<<2
p:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto a
	}
	k = v
	goto c
o:
	u = q + j<<2 + 16384
	goto p
l:
	m.StepsLeft = b - 1
	R = Fn11117(m, c+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		h = n
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+120))
	B = S
	goto m
}
func Fn6943(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, o, g, Y, c, d, t, e, h, j, u, i, v, w, Z int32
	var x, aa, ab, ac, p, q, y, z, r, A, B, ad, C, D, E, k int32
	var ae, F, G, H, I, J, K, af, ag, L, ah, N, ai, aj, l, ak int32
	var s, al, O, P, am, an, ao, Q, ap, R, aq, n, ar, as int32
	var S float64
	var T, U, V, W int64
	X = m.G0
	f = X - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto e
	}
	g = 2
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = (Y - o) >> 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	S = l1
h:
	t = 0
	T = base.I64_reinterpret_f64(l1)
	U = T & 9223372036854775807
	V = 9218868437227405312
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == t)|(base.B2i32(T == int64(-9223372036854775807-1))|base.B2i32(U == V)|base.B2i32(uint64(V) < uint64(U)))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == t)|base.F64_ne(l1, base.F64_trunc(l1))) != 0 {
		goto i
	}
	W = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(l1)) | -541165879296
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	if g != 0 {
		goto k
	}
	j = 2
l:
	if uint32(c) <= 15 {
		goto m
	}
	m.StepsLeft = b - 1
	af = Fn330(m, j, c)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto b
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+160))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = ag + L
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = ah - L
	N = h
n:
	l = N
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	s = 11
	if l == 0 {
		n = s
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	O = Fn1835(m, al, f+12, d+16)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = s
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+120))
	am = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if P == am {
		goto o
	}
	Q = P
p:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(ap+Q<<2))) = O
	R = 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aq + R
	n = R
c:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	m.G0 = f + 16
	m.StepsLeft = b
	return n
e:
	g = o
	goto f
g:
	S = math.Float64frombits(uint64(0x7ff8000000000000))
	goto h
i:
	W = base.I64_reinterpret_f64(S)
	goto j
k:
	j = g
	goto l
b:
	m.StepsLeft = b - 1
	aj = Fn5975(m, e, g, c, h)
	a = m.M
	b = m.StepsLeft
	l = aj
	goto d
a:
	m.StepsLeft = b - 1
	ai = Fn5976(m, e, g, c, h)
	a = m.M
	b = m.StepsLeft
	l = ai
	goto d
m:
	if c == 0 {
		goto b
	}
	u = c & 3
	if 4 <= uint32(c) {
		goto q
	}
	y = h
	z = h
r:
	r = j + z<<1
	A = y
	B = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	C = ad | A
	D = B - 1
	if D != 0 {
		r = r + 2
		A = C
		B = D
		goto s
	}
	E = C
t:
	if uint32(E&65535) <= 255 {
		goto b
	}
	if 2 < uint32(c) {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+112))
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[29])))
	if c == 1 {
		goto u
	}
	if 127 < uint32(k) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[70]))))
	if G == 255 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 127 < uint32(H) {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))))
	if I == 255 {
		goto a
	}
	J = F + G<<8 + I<<2
v:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		N = K
		goto n
	}
	goto a
q:
	i = j
	v = h
	w = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i+6))))
	x = 4
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i+x))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	p = Z | (aa | (ab | (ac | v)))
	q = w + x
	if c&12 != q {
		i = i + 8
		v = p
		w = q
		goto w
	}
	if u == 0 {
		E = p
		goto t
	}
	y = p
	z = q
	goto r
u:
	if 255 < uint32(k) {
		goto a
	}
	J = F + k<<2 + 16384
	goto v
o:
	m.StepsLeft = b - 1
	an = Fn11117(m, d+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		n = s
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Q = ao
	goto p
}
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, p, w, e, g, Y, x, y, Z, z, A, aa, B, C, c, q int32
	var l, ab, ac, h, D, E, F, i, r, G, H, I, J, K, L, ad int32
	var s, N, ae, af, n, ag, O, ah, P, ai, aj, ak, t, al, d, Q int32
	var am, R, u, S, an, T, v, U, o, ao, ap, aq, ar, f, j, as int32
	var at, V, au, av, aw, W, ax, ay, az, aA, aB, aC, aD, aE, aF, k int32
	_, _, _, _, _ = ae, af, ai, aj, ak
	X = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	p = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	w = l2 << 3
	e = w + 16
	if base.B2i32(p == 0)|base.B2i32(1024 < uint32(e)) != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + e
	if uint32(Y) < uint32(y) {
		goto h
	}
	B = x
	C = y
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	k = B
j:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 16
	m.StepsLeft = b
	return 1
b:
	c = X + 996
	q = 0
	l = base.B2i32(p != q)
	if 1044481 <= uint32(e) {
		goto k
	}
	if uint32(e) <= 4080 {
		goto l
	}
	h = (w + 4111) & 2093056
	D = 28 - base.I32_clz(h-1)
	m.StepsLeft = b - 1
	E = Fn3409(m, c, h, D, 16, l)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto m
	}
	i = E
n:
	r = i & -1048576
	G = int32(uint32(i)>>15) & 28
	H = r | G
	I = 1
	J = 12
	K = int32(uint32(i) >> (uint(J) % 32))
	L = I << (uint(K) % 32)
	ad = *(*int32)(unsafe.Add(a, uint32(H)+52))
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = int32(int64(L) | int64(ad))
	s = K&255 + int32(uint32(h)>>(uint(J)%32)) - I
	N = int32(uint32(s) >> 5)
	if uint32(s) < 256 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Z = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if Z != 99 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = z + e
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aa) < uint32(A) {
		goto b
	}
	B = z
	C = A
	goto i
c:
	if o != 0 {
		k = o
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+876))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto a
	}
	j = f & -1048576
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(f-8)))
	V = at & -4
q:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if av == 0 {
		goto a
	}
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aw)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if ax == 1 {
		goto r
	}
f:
	aC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aC, f, aE)
	a = m.M
	b = m.StepsLeft
a:
	aF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(ar))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25516624
	m.StepsLeft = b
	return aF
k:
	m.StepsLeft = b - 1
	ab = Fn3407(m, c, e, l, 0)
	a = m.M
	b = m.StepsLeft
	o = ab
	goto c
l:
	m.StepsLeft = b - 1
	ac = Fn3408(m, c, e, l, 0)
	a = m.M
	b = m.StepsLeft
	o = ac
	goto c
g:
	o = U
	goto c
m:
	m.StepsLeft = b - 1
	F = Fn3410(m, c, h, D, l)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		U = q
		goto g
	}
	i = F
	goto n
d:
	U = i
	goto g
o:
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r+N<<2)+84)), base.Ui32(int32(1)<<(uint(s)%32))))
	if p != q {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = 48
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+48))))
	ak = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(P)+48)), base.Ui32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+136))
	if al != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	am = *(*int32)(unsafe.Add(a, uint32(d)+60))
	R = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if R == -1 {
		goto t
	}
	u = R
u:
	if uint32(u) <= uint32(Q) {
		goto v
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+72))))
	an = *(*int32)(unsafe.Add(a, uint32(d)+84))
	T = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if T == -1 {
		goto w
	}
	v = T
x:
	if uint32(S) < uint32(v) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, t, d, 29, S, v)
	a = m.M
	b = m.StepsLeft
e:
	goto d
s:
	af = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r+G)+116)), base.Ui32(L)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	O = ag + h
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = O
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	if uint32(O) <= uint32(ah<<3) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3683(m, n+4992)
	a = m.M
	b = m.StepsLeft
	goto d
t:
	u = am
	goto u
v:
	m.StepsLeft = b - 1
	Fn3485(m, t, d, 5, Q, u)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	v = an
	goto x
p:
	V = j + 32
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA+172)))
	if az != aB {
		goto a
	}
	goto f
	goto f
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, W, d, X, g, t, Y, Z, aa, u, ab, v, ac, w, ad, x int32
	var y, z, A, ae, af, B, C, D, o, ag, ah, ai, E, aj, F, ak int32
	var al, am, G, an, ao, H, ap, aq, I, f, h, ar, p, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, J, aC, i, aD, c, q, K, aE, aF int32
	var aG, L, r, N, aH, aI, O, aJ, aK, j, aL, aM, s, aN, aO, k int32
	var P, Q, aP, aQ, aR, R, S, T, l, e int32
	var U, V int64
	n = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(n)
	m.StepsLeft = b - 1
	X = Fn6997(m, l0, l1, l2, d+8)
	a = m.M
	b = m.StepsLeft
	if X == n {
		e = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if t == 0 {
		goto g
	}
	w = 1
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	switch base.I32_wrap_i64(int64(uint64(U)>>32))&255 - 3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	o = base.I32_wrap_i64(U)
d:
	if o&1 == 0 {
		goto j
	}
	if t == 4 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if E != 0 {
		goto l
	}
	F = 0
m:
	m.StepsLeft = b - 1
	ak = Fn7018(m, l0, F, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		e = 0
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al != 0 {
		e = 1
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if am == 3 {
		goto n
	}
	J = 0
	m.StepsLeft = b - 1
	aC = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if aC == J {
		e = J
		goto a
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = m.G0
	c = aD - 16
	m.G0 = c
	q = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aG)))
	r = *(*int32)(unsafe.Add(a, uint32(L)+96))
	N = L + 92
	if r == N {
		l = q
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if N == aH {
		goto p
	}
q:
	O = i & 7
	if O == 4 {
		l = q
		goto c
	}
	if O == 0 {
		k = i
		goto e
	}
	if i&1 != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	m.StepsLeft = b - 1
	j = Fn5996(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto s
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aL&16 != 0 {
		s = j
		goto f
	}
	m.StepsLeft = b - 1
	aM = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	s = aM
f:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	k = s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	if k == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aP = Fn6705(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = aR
	S = aQ
	T = aP
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	l = T
c:
	m.G0 = c + 16
	e = l
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
g:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	u = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if u != 0 {
		goto v
	}
	v = 0
w:
	m.StepsLeft = b - 1
	ac = Fn7018(m, l0, v, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	e = ac
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ab
	goto w
i:
	A = 7
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(B) < 25494368 {
		goto x
	}
	C = A
y:
	if uint32(B) < 25494080 {
		goto z
	}
	D = C
A:
	o = D
	goto d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if x&32 != 0 {
		goto B
	}
	y = 7
C:
	if x&64 != 0 {
		goto D
	}
	z = y
E:
	o = z
	goto d
B:
	y = 6
	goto C
D:
	z = 2
	goto E
x:
	C = 2
	goto y
z:
	D = A
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 10
	e = w
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 10
	e = w
	goto a
l:
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aj
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ao - 16
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap | 128
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = aq + an<<3
	V = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(V) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(V)
	h = f & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+32))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if as == 0 {
		goto b
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(at)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if au == 1 {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, az, f, aB)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(I))) = -506806140927
	goto o
F:
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+68))
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	if aw != ay {
		goto b
	}
	goto G
p:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aI != K {
		l = q
		goto c
	}
	goto q
r:
	m.StepsLeft = b - 1
	aJ = Fn1778(m, l0, int32(uint32(i)>>1), 0)
	a = m.M
	b = m.StepsLeft
	k = aJ
	goto e
s:
	s = 0
	goto f
t:
	R = Q
	S = P
	T = 0
	goto u
}
func Fn7132(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, h, v, i, j, w, x, k, y, l, z, n, o, e int32
	var A, p, d, q, B, C, D, E, r, F, G, H, I, s, f, t int32
	var J int64
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if v&1 == g {
		goto b
	}
	i = 8
	j = h - i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, c+i, l0, c+4, 8517633)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k + 8
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if z == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if 237 < uint64(J&510) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto c
	}
	o = n
	e = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = A + e
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto a
	}
	q = 1
	switch d&(d<<(uint(q)%32)^-1)&3 - q {
	case 0:
		goto a
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8413299)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != 0 {
		goto h
	}
	r = 0
i:
	f = r
j:
	if d == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
a:
	t = o - 1
	if t != 0 {
		o = t
		e = e + 4
		goto e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d & -4
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8413299)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto k
	}
	s = 0
l:
	f = s
	goto j
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = E
	goto i
k:
	s = I | 2
	goto l
}
func Fn7147(m *base.Module, l0 int32) {
	var X uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, w, x, y, z, Z, A, h, aa, ab, ac, ad, i, d, j int32
	var e, B, ae, C, D, f, af, E, F, G, H, k, l, n, o, p int32
	var ag, q, g, ah, r, s, ai, I, t, J, aj, ak, al, am, K, an int32
	var L, ao, N, O, ap, aq, P, ar, as, Q, at, au, av, aw, u, ax int32
	var ay, R, az, aA, S, T, aB, aC, U, aD, aE, V, aF, aG, aH, aI int32
	var v, aJ, aK, W, aL int32
	_, _, _, _, _ = ah, ax, az, aJ, aL
	Y = m.G0
	c = Y - 32
	m.G0 = c
	w = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	x = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	m.StepsLeft = b - 1
	y = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto e
	}
	ao = m.G1
	N = 40
	*(*int32)(unsafe.Add(a, uint32(ao+N))) = y
	O = 8530256
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+N)))
	m.StepsLeft = b - 1
	P = Fn927(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if ar < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	as = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Q = as
g:
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if av == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aw = Fn1018(m, O)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	ax = Fn985(m, O, aw, 1, u)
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
h:
	m.StepsLeft = b - 1
	ay = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	az = Fn985(m, P, ay, 1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = au
	*(*int32)(unsafe.Add(a, _consts[33])) = at
	if base.B2i32(Q == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aA = m.G1
	S = 40
	*(*int32)(unsafe.Add(a, uint32(aA+S))) = s
	T = 8530192
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB+S)))
	m.StepsLeft = b - 1
	U = Fn927(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	if aD < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aE = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	V = aE
n:
	aF = *(*int32)(unsafe.Add(a, _consts[33]))
	aG = *(*int32)(unsafe.Add(a, _consts[34]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aH == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aI = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aJ = Fn985(m, T, aI, 1, v)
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
o:
	m.StepsLeft = b - 1
	aK = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	aL = Fn985(m, U, aK, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = aG
	*(*int32)(unsafe.Add(a, _consts[33])) = aF
	if base.B2i32(V == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+3900))
	if Z != 0 {
		i = z
		goto c
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+3892))
	if A != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ac = Fn1039(m, l0+3908, ab, 0)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+3900))
	if ad == 0 {
		goto s
	}
	i = z
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	B = e & 128
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = e & 15
	if C == j {
		l = j
		n = j
		goto a
	}
	D = m.G1
	f = D + 52
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af != E&1073741823 {
		r = 63
		goto b
	}
	if e&3 != 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F - 1
	s = 0
u:
	if s != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != L {
		goto x
	}
y:
	if i != 0 {
		goto k
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
t:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+3892)) = A - h
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+3884))
	*(*int32)(unsafe.Add(a, uint32(l0)+3884)) = aa - h
	i = h
	goto c
b:
	s = r
	goto u
a:
	o = d + 4
z:
	X++
	if X&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(p), base.Ui32(l)))
	if p != ag {
		goto z
	}
	q = 0
	if base.B2i32(C == q)|base.B2i32(B == q) == q {
		goto A
	}
B:
	g = 0
	if base.B2i32(ae == g)&base.B2i32(g <= p) != 0 {
		r = g
		goto b
	}
	ah = base.AtomicNotify(m, o, int32(0), int32(1))
	r = g
	goto b
d:
	if B != 0 {
		goto C
	}
D:
	G = E << 1 & (e << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	if k == D+124 {
		l = G
		n = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = H
	l = G
	n = f
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d + 16
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto B
v:
	I = 0
	t = I
	J = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+t)))
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+324))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	K = J + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(K) < uint32(an) {
		t = t + 4
		J = K
		goto E
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto y
f:
	Q = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
m:
	V = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, k, r, e, f, o int64
	var s, b, t, p, h, l, u, i, n, q, j int32
	g = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 1 {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l + u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 44
	m.StepsLeft = c - 1
	i = Fn7162(m, l1, l2, b+20, b, l3)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == h {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if n == q {
		j = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	j = i
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return j
c:
	d = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(k&510) < 238 {
		goto e
	}
	p = int32(uint32(base.I32_wrap_i64(k)) >> 1)
f:
	switch p&255 - 111 {
	case 0:
		goto g
	default:
	case 12:
		goto h
	case 13, 15:
		e = d
		f = g
		goto a
	case 14:
		goto i
	case 16:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
	j = 1
	goto b
j:
	e = d & 4294967295
	f = g
	goto a
g:
	e = d & 4294967295
	f = g
	goto a
h:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	e = d
	f = r
	goto a
i:
	e = d & 4294967295
	f = g
	goto a
e:
	p = 111
	goto f
d:
	if n == 0 {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590832
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, l, x, ab, e, d, i, y, n, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, z, o, A, f, al, am, c, an, g, B, p, C, j int32
	var D, E, F, G, q, H, I, J, ao, K, L, N, O, P, r, s int32
	var t, Q, ap, R, S, T, u, v, U, aq, ar, V, W, as, at, k int32
	var au, X, av, w, aw, Y, Z, ax, ay, az, aA, aB int32
	_, _, _ = au, aA, aB
	aa = m.G0
	h = aa - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto d
	}
	w = l
e:
	switch w {
	case 0, 4:
		goto f
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = aw << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+160)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if az == 5 {
		goto g
	}
h:
	aB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+48)), base.Ui32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
d:
	ab = m.G1
	e = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto a
	}
	i = d & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto j
	}
	f = y
k:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if am == e {
		goto l
	}
	c = f + 128
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = -2
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	C = p * -480352335
	if uint32(C) <= 1 {
		goto m
	}
	j = C & B
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(uint32(j) >> (uint(D) % 32))
	F = E << 2
	G = g + F
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == 0 {
		goto a
	}
	H = 32 - D
	if g != 0 {
		goto o
	}
	I = 0
p:
	J = g + I<<2
	if j == q&-2 {
		goto q
	}
r:
	K = -1
	L = int32(int64(K<<(uint(H)%32)) ^ int64(K))
	N = L & (E + 1)
	O = g + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto a
	}
	r = 2
	s = P
	t = N
	Q = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto t
	}
u:
	R = (r + t) & L
	S = g + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		r = r + 1
		s = T
		t = R
		Q = S
		goto s
	}
a:
	X = e + 4
	if uint32(X) < uint32(l+x<<2) {
		e = X
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = av
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if ac == 0 {
		goto a
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ad)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		o = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ae == 1 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, d, ak)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 0 {
		goto a
	}
	o = z
b:
	A = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if A == 0 {
		goto a
	}
	f = A
	goto k
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ag != ah {
		o = d
		goto b
	}
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
m:
	j = B
	goto n
o:
	I = int32(1) << (uint(H) % 32)
	goto p
c:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = ar - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at != 0 {
		goto z
	}
	k = 0
A:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ao = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ao == p {
		u = q
		v = G
		goto c
	}
	goto r
t:
	ap = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if ap == p {
		u = s
		v = Q
		goto c
	}
	goto u
x:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + U
	goto y
z:
	k = V << (uint(32-as) % 32)
	goto A
g:
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+56)), base.Ui32(Y)))
	goto h
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, Z, c, g, aa, A, s, B, C, D, t, ab, e, u, E, F int32
	var G, ac, ad, ae, af, ag, l, H, v, I, ah, J, K, L, h, n int32
	var ai, w, aj, ak, al, am, an, ao, ap, aq, ar, N, O, as, at, au int32
	var x, o, P, Q, av, i, aw, p, d, R, q, ax, y, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, j, S, f, T, aI, aJ, aK, aL, aM int32
	var aN, U, k, aO, aP, V, W, aQ, aR, aS, r, aT int32
	var X, Y int64
	z = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25517672
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa
	X = *(*int64)(unsafe.Add(a, uint32(g)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	m.StepsLeft = b - 1
	A = Fn7436(m, l1, c+8, l4, c+40)
	a = m.M
	b = m.StepsLeft
	if A == z {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(g)+88))
	s = int32(uint32(base.I32_wrap_i64(Y))>>1)&255 - 100
	if 16 < uint32(s) {
		goto g
	}
	B = int32(1) << (uint(s) % 32)
	if B&94176 != 0 {
		goto h
	}
	if B&36864 != 0 {
		goto i
	}
	if s != 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>9)))+15)))
	D = 2
	if uint32(C-D) < uint32(D) {
		goto h
	}
	switch C {
	case 0:
		goto l
	case 1:
		goto i
	default:
	}
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aS = m.G0
	r = aS - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	m.StepsLeft = b - 1
	aT = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aT
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	m.G0 = c + 48
	m.StepsLeft = b
	return A
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	if l3 == 0 {
		goto d
	}
	x = l2 << 2
	o = l2
	P = l3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if uint32(Q) <= uint32(o) {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+68))
	i = av + x
	aw = m.G0
	p = aw - 16
	m.G0 = p
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	R = 1
	switch d&(d<<(uint(R)%32)^-1)&3 - R {
	case 0:
		goto b
	default:
	case 2:
		goto e
	}
	q = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if ay == 0 {
		goto b
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aA == 1 {
		goto o
	}
p:
	aF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aF, d&-4, aH)
	a = m.M
	b = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto f
	}
	S = 1
	switch j&(j<<(uint(S)%32)^-1)&3 - S {
	case 0:
		goto f
	default:
	case 2:
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if f == 0 {
		goto f
	}
	if d == 0 {
		goto j
	}
	T = 1
	switch d&(d<<(uint(T)%32)^-1)&3 - T {
	case 0:
		goto j
	default:
	case 2:
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if aI != 0 {
		goto a
	}
j:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aJ != 1 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+228))
	if aK != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(f)+212))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(aM) < uint32(aN) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 27)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = p + 16
	V = 1
	W = P - V
	if W != 0 {
		x = x + 4
		o = o + V
		P = W
		goto n
	}
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 12
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	m.StepsLeft = b - 1
	ad = Fn6752(m, t)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto t
	}
u:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
k:
	m.G0 = e + 16
	goto d
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, l, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l3 == 0 {
		goto k
	}
	u = l2
	E = l3
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7371(m, g, u)
	a = m.M
	b = m.StepsLeft
	F = 1
	G = E - F
	if G != 0 {
		u = u + F
		E = G
		goto w
	}
	goto k
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+56)))
	ag = m.G1
	l = l2
	H = l3
	v = l2 << 3
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(I) <= uint32(l) {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+56))
	J = ah + v
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if h == 0 {
		goto c
	}
	n = h & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aj == 0 {
		goto c
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ak)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if al == 1 {
		goto y
	}
z:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, h, ar)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	N = 1
	O = H - N
	if O != 0 {
		l = l + N
		H = O
		v = v + 8
		goto x
	}
	goto u
y:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if an != ao {
		goto c
	}
	goto z
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if aC != aE {
		goto b
	}
	goto p
A:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 0 {
		goto a
	}
	U = 1
	switch d&(d<<(uint(U)%32)^-1)&3 - U {
	case 0:
		goto a
	default:
	case 2:
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if aO != 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+228))
	if i == aP {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, k+200, p+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	m.StepsLeft = b - 1
	aL = Fn1535(m, f+200, f+228)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto A
	}
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(k)+228)) = 0
	goto a
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, au, bn, y, h, av, bo, aw, ax, i, bp, ay, az, aA, aB int32
	var z, A, B, C, D, bq, E, j, br, F, G, aC, H, k, aD, bs int32
	var aE, aF, l, bt, aG, aH, aI, aJ, I, J, K, L, N, bu, O, n int32
	var bv, P, Q, bw, e, aK, aL, bx, R, o, aM, by, aN, aO, p, bz int32
	var aP, aQ, aR, aS, S, T, U, V, W, bA, X, q, bB, Y, Z, f int32
	var aT, aU, bC, aa, r, aV, bD, aW, aX, s, bE, aY, aZ, a0, a1, ab int32
	var ac, ad, ae, af, bF, ag, t, bG, ah, ai, a2, a3, bH, u, v, a4 int32
	var bI, a5, a6, w, bJ, a7, a8, a9, ba, aj, ak, al, am, an, bK, ao int32
	var x, bL, ap, aq, bM, bb, bN, bc, bO, bd, bP, be, bQ, bR, bf, bS int32
	var bT, bg, bU, bV, bW, bX, ar, bY, bZ, bh, b0, g, b1, bi, bj, b2 int32
	var b3, bk, b4, b5, bl, b6, b7, b8, b9, as, ca, cb, bm, cc int32
	_, _, _, _, _, _, _, _, _ = br, bv, bB, bG, bL, bY, b0, ca, cc
	at = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(1073741824-at) < uint32(l2) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l2 + at
	m.StepsLeft = b - 1
	bM = Fn7312(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bb = bM
v:
	m.StepsLeft = b
	return bb
a:
	b1 = m.G1
	bi = 40
	*(*int32)(unsafe.Add(a, uint32(b1+bi))) = g
	bj = 8530256
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+bi)))
	m.StepsLeft = b - 1
	bk = Fn927(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if b4 < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	b5 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bl = b5
x:
	b6 = *(*int32)(unsafe.Add(a, _consts[33]))
	b7 = *(*int32)(unsafe.Add(a, _consts[34]))
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if b8 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	b9 = Fn1018(m, bj)
	a = m.M
	b = m.StepsLeft
	as = 25925896
	m.StepsLeft = b - 1
	ca = Fn985(m, bj, b9, 1, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, as)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cb = Fn1018(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = 25925896
	m.StepsLeft = b - 1
	cc = Fn985(m, bk, cb, 1, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = b7
	*(*int32)(unsafe.Add(a, _consts[33])) = b6
	if base.B2i32(bl == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = 8530192
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+40)))
	m.StepsLeft = b - 1
	bf = Fn927(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, _consts[32]))
	if bS < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bg = bT
C:
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	bV = *(*int32)(unsafe.Add(a, _consts[34]))
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bW == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bX = Fn1018(m, be)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	bY = Fn985(m, be, bX, 1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ar)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	bZ = Fn1018(m, bf)
	a = m.M
	b = m.StepsLeft
	bh = 25925896
	m.StepsLeft = b - 1
	b0 = Fn985(m, bf, bZ, 1, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = bV
	*(*int32)(unsafe.Add(a, _consts[33])) = bU
	if base.B2i32(bg == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP+40))) = bd
	goto c
o:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+40))) = bc
	goto c
G:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN+40))) = G
	goto c
u:
	c = l0 + 40
	m.StepsLeft = b - 1
	au = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		g = au
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	av = h & 128
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = h & 15
	if aw == y {
		A = y
		B = y
		goto d
	}
	ax = m.G1
	i = ax + 52
	bp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bp != ay&1073741823 {
		F = 63
		goto e
	}
	if h&3 != 1 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if az == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az - 1
	G = 0
H:
	if G != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = 4294967296
	if bn == 0 {
		goto I
	}
	bw = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+356)), uint32(bw))
	e = l0 + 164
	m.StepsLeft = b - 1
	aK = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		g = aK
		goto a
	}
	aL = 1
	m.StepsLeft = b - 1
	bx = Fn11036(m, l0+192, aL, aL)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto b
	}
	R = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = o & 128
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = o & 15
	if aN == R {
		T = R
		U = R
		goto f
	}
	aO = m.G1
	p = aO + 52
	bz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != aP&1073741823 {
		Y = 63
		goto g
	}
	if o&3 != 1 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aQ == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ - 1
	Z = 0
J:
	if Z != 0 {
		bd = Z
		goto n
	}
	f = l0 + 244
	m.StepsLeft = b - 1
	aT = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		g = aT
		goto a
	}
	aU = 1
	m.StepsLeft = b - 1
	bC = Fn11036(m, l0+280, aU, aU)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto b
	}
	aa = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = r & 128
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = r & 15
	if aW == aa {
		ac = aa
		ad = aa
		goto h
	}
	aX = m.G1
	s = aX + 52
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != aY&1073741823 {
		ah = 63
		goto i
	}
	if r&3 != 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aZ == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ - 1
	ai = 0
K:
	if ai != 0 {
		bd = ai
		goto n
	}
	m.StepsLeft = b - 1
	a2 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		g = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	a3 = 1
	m.StepsLeft = b - 1
	bH = Fn11036(m, l0+68, a3, a3)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = v & 128
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = v & 15
	if a5 == u {
		ak = u
		al = u
		goto j
	}
	a6 = m.G1
	w = a6 + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bJ != a7&1073741823 {
		ap = 63
		goto k
	}
	if v&3 != 1 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a8 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 - 1
	aq = 0
L:
	if aq == 0 {
		bb = u
		goto v
	}
	bc = aq
	goto o
e:
	G = F
	goto H
d:
	C = l0 + 44
M:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(A)))
	if D != bq {
		goto M
	}
	E = 0
	if base.B2i32(aw == E)|base.B2i32(av == E) == E {
		goto N
	}
O:
	j = 0
	if base.B2i32(bo == j)&base.B2i32(j <= D) != 0 {
		F = j
		goto e
	}
	br = base.AtomicNotify(m, C, int32(0), int32(1))
	F = j
	goto e
p:
	if av != 0 {
		goto P
	}
Q:
	aA = ay << 1 & (h << 29) >> 31 & 2147483647
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = z
	if z == ax+124 {
		A = aA
		B = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = aB
	A = aA
	B = i
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = l0 + 56
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto O
I:
	m.StepsLeft = b - 1
	aC = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		g = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	H = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = k & 128
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = k & 15
	if aE == H {
		J = H
		K = H
		goto l
	}
	aF = m.G1
	l = aF + 52
	bt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bt != aG&1073741823 {
		P = 63
		goto m
	}
	if k&3 != 1 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aH == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH - 1
	Q = 0
R:
	if Q != 0 {
		bc = Q
		goto o
	}
	m.StepsLeft = b - 1
	Fn5423(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	Q = P
	goto R
l:
	L = l0 + 44
S:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(N), base.Ui32(J)))
	if N != bu {
		goto S
	}
	O = 0
	if base.B2i32(aE == O)|base.B2i32(aD == O) == O {
		goto T
	}
U:
	n = 0
	if base.B2i32(bs == n)&base.B2i32(n <= N) != 0 {
		P = n
		goto m
	}
	bv = base.AtomicNotify(m, L, int32(0), int32(1))
	P = n
	goto m
t:
	if aD != 0 {
		goto V
	}
W:
	aI = aG << 1 & (k << 29) >> 31 & 2147483647
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	if I == aF+124 {
		J = aI
		K = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = aJ
	J = aI
	K = l
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = l0 + 56
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto U
g:
	Z = Y
	goto J
f:
	V = l0 + 168
X:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	bA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(W), base.Ui32(T)))
	if W != bA {
		goto X
	}
	X = 0
	if base.B2i32(aN == X)|base.B2i32(aM == X) == X {
		goto Y
	}
Z:
	q = 0
	if base.B2i32(by == q)&base.B2i32(q <= W) != 0 {
		Y = q
		goto g
	}
	bB = base.AtomicNotify(m, V, int32(0), int32(1))
	Y = q
	goto g
q:
	if aM != 0 {
		goto aa
	}
ab:
	aR = aP << 1 & (o << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	if S == aO+124 {
		T = aR
		U = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S-4))) = aS
	T = aR
	U = p
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = l0 + 180
	goto ab
Y:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
	goto Z
i:
	ai = ah
	goto K
h:
	ae = l0 + 248
ac:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(ac)))
	if af != bF {
		goto ac
	}
	ag = 0
	if base.B2i32(aW == ag)|base.B2i32(aV == ag) == ag {
		goto ad
	}
ae:
	t = 0
	if base.B2i32(bD == t)&base.B2i32(t <= af) != 0 {
		ah = t
		goto i
	}
	bG = base.AtomicNotify(m, ae, int32(0), int32(1))
	ah = t
	goto i
r:
	if aV != 0 {
		goto af
	}
ag:
	a0 = aY << 1 & (r << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab
	if ab == aX+124 {
		ac = a0
		ad = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = a1
	ac = a0
	ad = s
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = l0 + 260
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto ae
k:
	aq = ap
	goto L
j:
	am = l0 + 44
ah:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	bK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(am))), base.Ui32(an), base.Ui32(ak)))
	if an != bK {
		goto ah
	}
	ao = 0
	if base.B2i32(a5 == ao)|base.B2i32(a4 == ao) == ao {
		goto ai
	}
aj:
	x = 0
	if base.B2i32(bI == x)&base.B2i32(x <= an) != 0 {
		ap = x
		goto k
	}
	bL = base.AtomicNotify(m, am, int32(0), int32(1))
	ap = x
	goto k
s:
	if a4 != 0 {
		goto ak
	}
al:
	a9 = a7 << 1 & (v << 29) >> 31 & 2147483647
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aj
	if aj == a6+124 {
		ak = a9
		al = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = ba
	ak = a9
	al = w
	goto j
ak:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = l0 + 56
	goto al
ai:
	*(*int32)(unsafe.Add(a, uint32(al)+80)) = 0
	goto aj
B:
	bg = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
w:
	bl = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn7362(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, p, e, h, i, q, j, k, l, n, r, d, s int32
	var o, t, b int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = base.I32_wrap_i64(o)
	switch g&3 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = c
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4294967298
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 8589934592
	goto a
h:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = c - 1
	s = Fn10873(m, 8584077, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	if uint64(b&510) < 238 {
		goto j
	}
	l = int32(uint32(base.I32_wrap_i64(b)) >> 1)
k:
	switch l&255 - 111 {
	case 0, 16:
		n = 4
		goto c
	default:
	case 13, 14, 15:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = int64(uint64(o) >> 2)
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = p + (f ^ -1)
	h = g & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(i) <= uint32(e) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int64)(unsafe.Add(a, uint32(q+e<<3)))
	b = t
	goto b
i:
	if uint64(b&510) < 238 {
		goto m
	}
	j = int32(uint32(base.I32_wrap_i64(b)) >> 1)
n:
	switch j&255 - 111 {
	case 0, 16:
		goto g
	default:
	case 13, 14:
		goto f
	case 15:
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	goto a
m:
	j = 111
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + k
	m.StepsLeft = c
	return
l:
	n = 8
	goto c
j:
	l = 111
	goto k
}
func Fn7363(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, n, f, o, j, p, k, q, e, r int32
	var l, s, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = base.I32_wrap_i64(l)
	switch g&3 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4294967298
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 8589934592
	goto a
h:
	q = m.G0
	e = q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	r = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = r
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint64(c&510) < 238 {
		goto i
	}
	f = base.I32_wrap_i64(int64(uint64(c) >> 1))
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == d+1 {
		goto k
	}
	switch f&255 - 111 {
	case 0, 16:
		j = -4
		goto c
	default:
	case 13, 14, 15:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = int64(uint64(l) >> 2)
	goto b
e:
	h = g & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(i) <= uint32(d) {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int64)(unsafe.Add(a, uint32(n+d<<3)))
	c = s
	goto b
i:
	f = 111
	goto j
k:
	switch f&255 - 111 {
	case 0, 16:
		goto g
	default:
	case 13, 14:
		goto f
	case 15:
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = p + j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	m.StepsLeft = b
	return
l:
	j = -8
	goto c
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, f, t, T, u, i, n, v, w, x, y, U, z, A, o int32
	var B, V, W, X, C, Y, D, E, Z, F, aa, c, ab, ac, h, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, p, ap, e, G, H int32
	var aq, ar, as, q, I, at, au, av, aw, ax, ay, j, J, r, K, az int32
	var L, N, O, g, k, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var P, Q, aK, aL, aM, l, aN int32
	var R int64
	S = m.G0
	d = S - 16
	m.G0 = d
	if l3 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	F = *(*int32)(unsafe.Add(a, uint32(l3+32)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3+56)))
	c = *(*int32)(unsafe.Add(a, uint32(aa)+96))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3+16))))
	if ab&128 != 0 {
		goto m
	}
	h = int32(uint32(F) >> 1)
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if uint32(h) < uint32(ad) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 2 {
		goto p
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+308))))
	if ak != 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	switch ao - 1 {
	case 0:
		p = 0
		goto c
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aM = m.G0
	l = aM - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	m.StepsLeft = b - 1
	aN = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aN
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	if l2 == 0 {
		goto d
	}
	f = l1
	t = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = m.G0
	u = 16
	i = T - u
	m.G0 = i
	R = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	n = int32(uint32(base.I32_wrap_i64(R))>>1)&255 - 100
	if uint32(u) < uint32(n) {
		goto g
	}
	v = int32(1) << (uint(n) % 32)
	if v&94176 != 0 {
		goto h
	}
	if v&36864 != 0 {
		goto i
	}
	if n != 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>9)))+15)))
	x = 2
	if uint32(w-x) < uint32(x) {
		goto h
	}
	switch w {
	case 0:
		goto t
	case 1:
		goto i
	default:
	}
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto d
v:
	D = 1
	E = t - D
	if E != 0 {
		f = f + D
		t = E
		goto s
	}
	goto u
w:
	m.StepsLeft = b - 1
	Fn10874(m, f, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, f, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = i + 16
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(C) <= uint32(f) {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn7178(m, Y+f<<2, i+12)
	a = m.M
	b = m.StepsLeft
	goto j
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(y) <= uint32(f) {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = U + f<<3
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if o == 0 {
		goto b
	}
	B = o & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(B)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if X == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3551(m, o)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto j
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if l2 != 0 {
		goto z
	}
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(G) <= uint32(h) {
		goto B
	}
C:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	Fn10874(m, -1, ar)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+372))
	h = (F - ac) >> 2
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+296))
	e = ae
	goto e
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+288))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+(h-ai)<<3)))))
	e = aj
	goto e
c:
	m.StepsLeft = b - 1
	ap = Fn7096(m, c, p)
	a = m.M
	b = m.StepsLeft
	e = ap
	goto e
f:
	p = 1
	goto c
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+304))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	switch am - 1 {
	case 0:
		p = 0
		goto c
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	as = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = *(*int32)(unsafe.Add(a, uint32(as+H<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if uint32(I) <= uint32(q) {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+72))
	av = *(*int32)(unsafe.Add(a, uint32(au+q*28)))
	goto y
B:
	H = h - G
	aq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(H) < uint32(aq) {
		goto D
	}
	goto C
E:
	m.StepsLeft = b - 1
	Fn10874(m, q, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	ay = m.G1
	j = l1
	J = l2
	r = l1 << 3
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(K) <= uint32(j) {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = az + r
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if g == 0 {
		goto a
	}
	k = g & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aB == 0 {
		goto a
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if aD == 1 {
		goto G
	}
k:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, g, aJ)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + av
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	P = 1
	Q = J - P
	if Q != 0 {
		j = j + P
		J = Q
		r = r + 8
		goto F
	}
	goto A
G:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	if aF != aG {
		goto a
	}
	goto k
	goto k
}
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, h, b, C, aG, p, J, aH, aI, aJ, K, aK, L, N, aL, aM int32
	var k, aN, e, O, D, aO, aP, q, P, Q, R, l, E, S, F, aQ int32
	var aR, r, T, U, V, d, g, n, f, W, X, s, Y, Z, aa, ab int32
	var ac, G, ad, ae, af, ag, ah, H, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, t, u, v, w, x, at, au, i, av, I, aS, aw, aT int32
	var y, ax, aU, aV, aW, ay, aX, aY, o, aZ, z, az, a0, a1, a2, aA int32
	var a3, aB, a4, a5, a6, j int32
	var A, aC, aD, a7, aE, a8, a9, B int64
	aF = m.G0
	h = aF - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == aG {
		goto g
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if L == 64 {
		goto h
	}
	if 65 <= L {
		goto i
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == f {
		goto j
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	s = W & 127
	Y = base.I32_extend8_s(W)
	if 0 <= Y {
		goto k
	}
	if X == n {
		i = g
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aa = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = 7
	ac = Z & 127
	G = ac<<(uint(ab)%32) | s
	ad = base.I32_extend8_s(Z)
	if 0 <= ad {
		goto l
	}
	if aa == n {
		i = g
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	af = f + 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = 14
	ah = ae & 127
	H = ah<<(uint(ag)%32) | G
	ai = base.I32_extend8_s(ae)
	if 0 <= ai {
		goto m
	}
	if af == n {
		i = g
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ak = f + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = 21
	am = aj & 127
	an = am<<(uint(al)%32) | H
	ao = base.I32_extend8_s(aj)
	if 0 <= ao {
		goto n
	}
	if ak == n {
		i = g
		goto b
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 5
	if ap < 0 {
		i = g
		goto b
	}
	aq = ap & 255
	ar = 112
	as = aq << 28
	if aq&ar != as>>31&ar {
		i = g
		goto b
	}
	au = as | an
o:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = au
	i = 1
b:
	av = i
p:
	if av == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I < 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if uint32(I) < uint32(aT) {
		goto q
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ax != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = aU + aV - aW
s:
	m.StepsLeft = c - 1
	aX = Fn7050(m, y, ay, 8400618)
	a = m.M
	c = m.StepsLeft
	j = aX
c:
	m.G0 = h + 16
	m.StepsLeft = c
	return j
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if J != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	K = aH + aI - aJ
u:
	m.StepsLeft = c - 1
	aK = Fn7050(m, p, K, 8507787)
	a = m.M
	c = m.StepsLeft
	j = aK
	goto c
t:
	K = J
	goto u
h:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C + N
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	j = N
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 510
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	k = h + 8
	aN = m.G0
	e = aN - 32
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O == D {
		goto v
	}
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	S = D + l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	A = base.I64_extend_i32_u(E)
	switch E - 99 {
	case 0, 1:
		goto w
	default:
	case 6, 17:
		goto x
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto y
	case 12, 13:
		goto z
	case 25, 26, 27, 28:
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR + S - aQ
	r = 0
	m.StepsLeft = c - 1
	T = Fn5132(m, 8452102, e+16)
	a = m.M
	c = m.StepsLeft
	if T == r {
		d = r
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if V == 0 {
		d = r
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	d = r
a:
	m.G0 = e + 32
	if d == 0 {
		j = d
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8<<2 | 1
	j = d
	goto c
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + O - aO
	q = 0
	m.StepsLeft = c - 1
	P = Fn5132(m, 8452102, e)
	a = m.M
	c = m.StepsLeft
	if P == q {
		d = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if R == 0 {
		d = q
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	d = q
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(k))) = A << 1
	d = l
	goto a
y:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = A<<(uint(aE)%64) | aE
	d = l
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 510
	m.StepsLeft = c - 1
	F = Fn7080(m, b, aM, base.B2i32(E == 99), e+24)
	a = m.M
	c = m.StepsLeft
	if F == 0 {
		d = F
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k))) = a7
	d = F
	goto a
x:
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = A<<(uint(aD)%64) | aD
	d = l
	goto a
z:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = A<<(uint(aC)%64) | aC
	d = l
	goto a
q:
	aY = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	o = *(*int32)(unsafe.Add(a, uint32(aY+I<<2)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aZ != 1 {
		goto B
	}
	aB = o + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if a4 == 0 {
		goto C
	}
	B = base.I64_extend_i32_u(aB | 2)
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	j = 1
	goto c
j:
	av = 0
	goto p
d:
	if uint32(t) < 64 {
		goto D
	}
	at = int32(int64((v|-128)<<(uint(x)%32)) | int64(w))
E:
	au = at
	goto o
k:
	t = Y
	u = s
	v = s
	w = g
	x = g
	goto d
l:
	t = ad
	u = G
	v = ac
	w = s
	x = ab
	goto d
m:
	t = ai
	u = H
	v = ah
	w = G
	x = ag
	goto d
n:
	t = ao
	u = an
	v = am
	w = H
	x = al
	goto d
D:
	at = u
	goto E
r:
	ay = ax
	goto s
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if az != 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = a0 + a1 - a2
G:
	m.StepsLeft = c - 1
	a3 = Fn7050(m, z, aA, 8508173)
	a = m.M
	c = m.StepsLeft
	j = a3
	goto c
F:
	aA = az
	goto G
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+164))
	switch a5 {
	case 0:
		B = 0
		goto e
	case 1:
		goto H
	default:
	}
	B = base.I64_extend_i32_u(aB | 3)
	goto e
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+160))
	a9 = *(*int64)(unsafe.Add(a, uint32(a6)))
	B = a9<<2 | 1
	goto e
}
func Fn7404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ah, f, ai, z, c, aj, d, k, ak, al, am, l, A, B, C int32
	var i, D, E, n, F, an, ao, o, G, H, I, ap, v, J, aq, j int32
	var ar, as, at, K, L, N, au, e, O, P, w, av, g, Q, p, aw int32
	var R, ax, ay, az, aA, aB, aC, S, T, aD, aE, q, U, aF, aG, aH int32
	var V, aI, r, W, X, Y, aJ, aK, aL, Z, aa, x, aM, s, ab, aN int32
	var t, aO int32
	var aP, ac, ad, h, aQ, y, ae, af, ag int64
	u = 0
	ah = m.G0
	f = ah - 32
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = m.G0
	d = aj - 48
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == ak {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if i&192 == 64 {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn7081(m, c, d+44)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(z)+24))
	j = ap & base.B2i32(J <= v) & base.B2i32(uint32(v) < uint32(aq))
	if j == J {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(au+v<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(l1) | aP<<9 | 200
	e = j
a:
	m.G0 = d + 48
	if e == 0 {
		s = u
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 510
	ac = 221
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	switch int32(uint32(base.I32_wrap_i64(ad))>>1)&255 - 100 {
	case 0:
		goto k
	default:
	case 5, 16:
		goto l
	case 6, 7, 8, 9, 10, 13:
		h = ac
		goto b
	case 11, 14:
		goto m
	case 12, 15:
		goto f
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = 0
	aN = m.G0
	t = aN - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	m.StepsLeft = b - 1
	aO = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aO
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return s
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(d))) = am + k - al
	l = 0
	m.StepsLeft = b - 1
	A = Fn5132(m, 8452102, d)
	a = m.M
	b = m.StepsLeft
	if A == l {
		e = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if C == 0 {
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
i:
	D = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	E = i - 105
	if uint32(E) <= 11 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D + ao - an
	o = 0
	m.StepsLeft = b - 1
	G = Fn5132(m, 8452102, d+16)
	a = m.M
	b = m.StepsLeft
	if G == o {
		e = o
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if I == 0 {
		e = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	e = o
	goto a
p:
	n = 1
	F = n << (uint(E) % 32)
	if F&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
		e = n
		goto a
	}
	if F&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
		e = n
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
	e = n
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as + at - ar
	m.StepsLeft = b - 1
	K = Fn5132(m, 8452102, d+32)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		e = j
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if N == 0 {
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	w = f + 24
	av = m.G0
	g = av - 32
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if Q != 0 {
		goto q
	}
g:
	W = 0
	m.StepsLeft = b - 1
	Fn10874(m, W, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = 211
	goto b
m:
	h = 223
	goto b
f:
	h = 225
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>9)))+15)))
	P = 2
	if uint32(O-P) < uint32(P) {
		h = ac
		goto b
	}
	switch O {
	case 0:
	case 1:
		goto f
	default:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if r == 0 {
		s = u
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if af&510 == 256 {
		goto s
	}
	ag = af
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	X = l0 + 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == aJ {
		goto u
	}
	Z = Y
v:
	aa = 1
	x = Z + aa
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	if x == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(aM+x<<3-8))) = 254
	s = aa
	goto c
d:
	m.G0 = g + 32
	goto r
e:
	y = *(*int64)(unsafe.Add(a, uint32(w)))
	if y&510 == 256 {
		r = 1
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if U == 0 {
		goto w
	}
	V = U
x:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	m.StepsLeft = b - 1
	aI = Fn7388(m, q, aE, V, g+8, g)
	a = m.M
	b = m.StepsLeft
	r = aI
	goto d
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	R = aw + Q<<4
	ax = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if p == ax {
		goto y
	}
	if p == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(aC+p<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aQ
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S - 1
	goto e
z:
	if p != 0 {
		goto A
	}
	T = 8485692
B:
	m.StepsLeft = b - 1
	aD = Fn7124(m, l0, T)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto e
	}
	r = 0
	goto d
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R-4))))
	if ay != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 256
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA+1) <= uint32(az) {
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto e
	}
	r = 0
	goto d
A:
	T = 8484990
	goto B
w:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	V = aF + aG - aH
	goto x
s:
	ag = 221
	goto t
u:
	m.StepsLeft = b - 1
	aK = Fn11044(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		s = u
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = aL
	goto v
}
func Fn7405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ah, f, ai, z, c, aj, d, k, ak, al, am, l, A, B, C int32
	var i, D, E, n, F, an, ao, o, G, H, I, ap, v, J, aq, j int32
	var ar, as, at, K, L, N, au, e, O, P, w, av, g, Q, p, aw int32
	var R, ax, ay, az, aA, aB, aC, S, T, aD, aE, q, U, aF, aG, aH int32
	var V, aI, r, W, X, Y, aJ, aK, aL, Z, aa, x, aM, s, ab, aN int32
	var t, aO int32
	var aP, ac, ad, h, aQ, y, ae, af, ag, aR int64
	u = 0
	ah = m.G0
	f = ah - 32
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = m.G0
	d = aj - 48
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == ak {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if i&192 == 64 {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn7081(m, c, d+44)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(z)+24))
	j = ap & base.B2i32(J <= v) & base.B2i32(uint32(v) < uint32(aq))
	if j == J {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(au+v<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(l1) | aP<<9 | 200
	e = j
a:
	m.G0 = d + 48
	if e == 0 {
		s = u
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 510
	ac = 221
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	switch int32(uint32(base.I32_wrap_i64(ad))>>1)&255 - 100 {
	case 0:
		goto k
	default:
	case 5, 16:
		goto l
	case 6, 7, 8, 9, 10, 13:
		h = ac
		goto b
	case 11, 14:
		goto m
	case 12, 15:
		goto f
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = 0
	aN = m.G0
	t = aN - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	m.StepsLeft = b - 1
	aO = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aO
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return s
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(d))) = am + k - al
	l = 0
	m.StepsLeft = b - 1
	A = Fn5132(m, 8452102, d)
	a = m.M
	b = m.StepsLeft
	if A == l {
		e = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if C == 0 {
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
i:
	D = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	E = i - 105
	if uint32(E) <= 11 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D + ao - an
	o = 0
	m.StepsLeft = b - 1
	G = Fn5132(m, 8452102, d+16)
	a = m.M
	b = m.StepsLeft
	if G == o {
		e = o
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if I == 0 {
		e = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	e = o
	goto a
p:
	n = 1
	F = n << (uint(E) % 32)
	if F&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
		e = n
		goto a
	}
	if F&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
		e = n
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i<<1|l1) & 255
	e = n
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as + at - ar
	m.StepsLeft = b - 1
	K = Fn5132(m, 8452102, d+32)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		e = j
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if N == 0 {
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	w = f + 24
	av = m.G0
	g = av - 32
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if Q != 0 {
		goto q
	}
g:
	W = 0
	m.StepsLeft = b - 1
	Fn10874(m, W, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = 211
	goto b
m:
	h = 223
	goto b
f:
	h = 225
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>9)))+15)))
	P = 2
	if uint32(O-P) < uint32(P) {
		h = ac
		goto b
	}
	switch O {
	case 0:
	case 1:
		goto f
	default:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if r == 0 {
		s = u
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if af&510 == 256 {
		goto s
	}
	ag = af
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	X = l0 + 16
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == aJ {
		goto u
	}
	Z = Y
v:
	aa = 1
	x = Z + aa
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	if x == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(aM+x<<3-8))) = aR
	s = aa
	goto c
d:
	m.G0 = g + 32
	goto r
e:
	y = *(*int64)(unsafe.Add(a, uint32(w)))
	if y&510 == 256 {
		r = 1
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if U == 0 {
		goto w
	}
	V = U
x:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	m.StepsLeft = b - 1
	aI = Fn7388(m, q, aE, V, g+8, g)
	a = m.M
	b = m.StepsLeft
	r = aI
	goto d
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	R = aw + Q<<4
	ax = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if p == ax {
		goto y
	}
	if p == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(aC+p<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aQ
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S - 1
	goto e
z:
	if p != 0 {
		goto A
	}
	T = 8485692
B:
	m.StepsLeft = b - 1
	aD = Fn7124(m, l0, T)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto e
	}
	r = 0
	goto d
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R-4))))
	if ay != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 256
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA+1) <= uint32(az) {
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto e
	}
	r = 0
	goto d
A:
	T = 8484990
	goto B
w:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	V = aF + aG - aH
	goto x
s:
	ag = 221
	goto t
u:
	m.StepsLeft = b - 1
	aK = Fn11044(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		s = u
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = aL
	goto v
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, g, D, E, F, G, h, H, i, I, J, j, K, q, L int32
	var N, O, P, Q, r, R, d, S, s, t, T, U, u, k, v, V int32
	var w, W, X, Y, Z, e, x, y, l int32
	var n, z, A, o, f, B, p int64
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(n)
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 25529704 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 4092, 4109, c+4)
	a = m.M
	b = m.StepsLeft
	l = Q
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
d:
	r = c + 4
	R = m.G0
	d = R - 32
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S - 16
	B = *(*int64)(unsafe.Add(a, uint32(s)))
	if B&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	l = 0
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	z = *(*int64)(unsafe.Add(a, uint32(g+32)))
	A = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	o = -515396075520
	if z&-4294967296 == A {
		f = o
		goto c
	}
	h = base.I32_wrap_i64(z)
	if h == 0 {
		f = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn7638(m, c+36, h, 8476096)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if H == 0 {
		f = o
		goto c
	}
	i = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	j = Fn5972(m, l0, h, I, J, i)
	a = m.M
	b = m.StepsLeft
	if j == i {
		q = i
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j) | -489626271744
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = base.I64_extend_i32_u(base.B2i32(K == 0)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = f
	q = 1
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	l = q
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, d+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	t = base.I32_wrap_i64(B)
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto j
	}
	goto h
k:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	p = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(p) {
		goto m
	}
	w = 0
n:
	switch w {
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
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = v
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
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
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
	w = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto n
}
func Fn7681(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var c, e, j, b, r, k, f, s, d, t, l, u, v, w, x, g int32
	var n, o, p, h, i, y, z, A, q, B, C int32
	var D, E int64
	c = base.I32_wrap_i64(l1)
	e = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c & e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = int32(uint32(c)>>5) & e
	j = 4
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32(c)>>(uint(j)%32)) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32(c)>>2) & e
	r = base.I32_wrap_i64(int64(uint64(l2)>>39)) & b
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(int64(uint64(l2)>>37)) & e
	k = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(int64(uint64(l2)>>33)) & k
	f = 31
	s = base.I32_wrap_i64(int64(uint64(l2)>>28)) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(s)
	d = base.I32_wrap_i64(l2)
	t = int32(uint32(d)>>23) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(t)
	l = 127
	u = int32(uint32(d)>>16)&l - b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(u)
	v = int32(uint32(d)>>9)&l - b
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(v)
	w = int32(uint32(d)>>(uint(j)%32))&f + b
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(w)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d&k<<(uint(b)%32))+uint32(_consts[73]))))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	g = base.I32_wrap_i64(int64(uint64(l1) >> 7))
	n = 65535
	if g&n == n {
		o = l0 + 36
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(p)
		*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(p)
	} else {
		h = 31
		i = 65
		y = g&h + i
		*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(y)
		z = int32(uint32(g)>>10)&h + i
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
		A = int32(uint32(c)>>12)&h + i
		*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(A)
	}
	D = int64(uint64(l1) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(D)
	E = int64(uint64(l1) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_wrap_i64(int64(uint64(l1)>>44)) & 7
	q = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = base.I32_wrap_i64(int64(uint64(l1)>>42)) & q
	B = base.I32_wrap_i64(int64(uint64(l1)>>41)) & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(B)
	C = base.I32_wrap_i64(int64(uint64(l1)>>39)) & q
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(C)
	return
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, c, z, N, O, s, k, t, P, f, A, u, Q, l, v int32
	var B, C, D, R, S, E, T, U, V, W, X, Y, Z, aa, n, w int32
	var ab, g, F, x, ac, o, y, G, H, I, ad, ae, J, af, ag, ah int32
	var ai, aj, ak, al, j int32
	var h, K, p, q int64
	var i, L, am, d float64
	r = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = h & -4294967296
	if K != -541165879296 {
		goto e
	}
	s = base.I32_wrap_i64(h)
	if base.B2i32(l2 <= s)&base.B2i32(s <= l3) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = h&4294967295 | 4294967296
g:
	j = 1
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
h:
	if uint64(h) <= 18446743536838639615 {
		goto i
	}
	m.StepsLeft = b - 1
	aa = Fn1672(m, l0, l1, e+-40)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		j = r
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	d = am
j:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|base.F64_lt(d, base.F64_convert_i32_s(l2))|base.F64_gt(d, base.F64_convert_i32_s(l3)) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(d))) | 4294967296
	goto g
e:
	if K != -523986010112 {
		goto h
	}
	z = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if N == 0 {
		j = z
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(O)
	j = z
	goto a
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	k = e + -32
	i = base.F64_convert_i32_s(s)
	t = 0
	P = m.G0
	f = P - 16
	m.G0 = f
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == t)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == t)|base.F64_ne(i, base.F64_trunc(i))) == t {
		goto l
	}
	U = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if U&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 6
	*(*int64)(unsafe.Add(a, _consts[76])) = 94489280506
	W = 101
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(W)
	*(*int32)(unsafe.Add(a, _consts[78])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[79])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[80])) = 9
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	m.StepsLeft = b - 1
	Fn10886(m, i, f+4)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(X+Y))) = uint8(Z)
m:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn11038(m, l0, 535, e+-48, 1)
	a = m.M
	b = m.StepsLeft
	j = r
	goto a
l:
	A = e + -1
	u = base.I32_trunc_sat_f64_s(i)
	if 0 <= u {
		goto n
	}
	Q = 45
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	l = 0 - u
	v = e + -31
o:
	B = A - v
	if B <= 9 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	S = Fn622(m, v, l)
	a = m.M
	b = m.StepsLeft
	E = S
r:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(T)
	goto m
n:
	l = u
	v = k
	goto o
p:
	C = 1
	D = int32(uint32((32-base.I32_clz(l|C))*1233) >> 12)
	R = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[74])))
	if B < D-base.B2i32(uint32(l) < uint32(R))+C {
		E = A
		goto r
	}
	goto q
i:
	if uint64(h) < 18446743528248705024 {
		goto s
	}
	L = base.F64_convert_i32_s(base.I32_wrap_i64(h))
t:
	d = L
	goto j
s:
	L = base.F64_reinterpret_i64(h)
	goto t
k:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	n = e + -32
	w = 0
	ab = m.G0
	g = ab - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == w)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == w)|base.F64_ne(d, base.F64_trunc(d))) == w {
		goto u
	}
	ag = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ag&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 6
	*(*int64)(unsafe.Add(a, _consts[76])) = 94489280506
	ai = 101
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(ai)
	*(*int32)(unsafe.Add(a, _consts[78])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[79])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[80])) = 9
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, d, g+4)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+ak))) = uint8(al)
v:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn11038(m, l0, 535, c, 1)
	a = m.M
	b = m.StepsLeft
	j = r
	goto a
u:
	F = e + -1
	x = base.I32_trunc_sat_f64_s(d)
	if 0 <= x {
		goto w
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ac)
	o = 0 - x
	y = e + -31
x:
	G = F - y
	if G <= 9 {
		goto y
	}
d:
	m.StepsLeft = b - 1
	ae = Fn622(m, y, o)
	a = m.M
	b = m.StepsLeft
	J = ae
z:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(af)
	goto v
w:
	o = x
	y = n
	goto x
y:
	H = 1
	I = int32(uint32((32-base.I32_clz(o|H))*1233) >> 12)
	ad = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[74])))
	if G < I-base.B2i32(uint32(o) < uint32(ad))+H {
		J = F
		goto z
	}
	goto d
	goto d
}
func Fn7714(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, j, k, l, n int64
	var d, u, e, o, v, p, w, x, y, h, q, z, r, A, B, C int32
	var f, s, c, t, D, E, F, G, H, I, J, K int32
	_, _, _, _ = x, y, B, C
	i = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if i&-4294967296 == -523986010112 {
		goto b
	}
	d = base.I32_wrap_i64(i)
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d&1 == 0 {
		goto e
	}
	h = e << 1
	if h == 0 {
		goto c
	}
	q = l1 & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 5 {
		goto f
	}
g:
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(h)))
c:
	f = d & -2
a:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	g = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if base.B2i32(g&-4294967296 == -523986010112)|base.B2i32(g&4294967295 == 0) != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	k = -4294967296
	l = -523986010112
	s = base.B2i32(j&k == l) | base.B2i32(j&1 == 0)
	c = base.I32_wrap_i64(g)
	n = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if n&k != l {
		goto h
	}
	t = 0
i:
	switch t & 255 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	m.StepsLeft = b
	return
e:
	if e == 0 {
		f = d
		goto a
	}
	o = l1 & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 5 {
		goto l
	}
m:
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(e)))
	f = d
	goto a
l:
	x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(e)))
	goto m
f:
	B = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(h)))
	goto g
j:
	if s != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	if s != 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if F != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	t = base.I32_wrap_i64(n)
	goto i
q:
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if D != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto u
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto s
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if H != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto w
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, q, i, I, J, K, r, j, L, k, s, N, O, P, Q int32
	var R, S, T, U, t, V, d, W, u, v, X, Y, w, l, x, Z int32
	var y, aa, ab, ac, ad, e, z, A, g int32
	var n, h, o, f, B, C, D, E, F, G, p int64
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	q = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(n)
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25540560 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if T&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn5044(m, l0, 4448, 4455, c+12)
	a = m.M
	b = m.StepsLeft
	g = U
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
d:
	t = c + 12
	V = m.G0
	d = V - 32
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 16
	G = *(*int64)(unsafe.Add(a, uint32(u)))
	if G&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	l = Fn6416(m, l0, 1, u, 25355324)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 32
	g = 0
	goto b
e:
	h = *(*int64)(unsafe.Add(a, uint32(i+16)))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	if l1 != 0 {
		goto h
	}
	r = 8637704
i:
	m.StepsLeft = b - 1
	j = Fn8035(m, l0, r, 8637704, c+24)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		g = j
		goto b
	}
	f = -515396075520
	L = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = base.I32_wrap_i64(h)
	s = 1023
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if N != int32(uint32(k)>>10)&s {
		goto j
	}
	B = base.I64_extend_i32_u(base.B2i32(L == k&s)) | f
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if O != int32(uint32(k)>>20)&1023 {
		goto l
	}
	C = B
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P != base.I32_wrap_i64(int64(uint64(h)>>30))&63 {
		goto n
	}
	D = C
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Q != base.I32_wrap_i64(int64(uint64(h)>>36))&63 {
		goto p
	}
	E = D
q:
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != base.I32_wrap_i64(int64(uint64(h)>>42))&31 {
		goto r
	}
	F = E
s:
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
	g = j
	goto b
h:
	r = q
	goto i
j:
	B = f
	goto k
l:
	C = f
	goto m
n:
	D = f
	goto o
p:
	E = f
	goto q
r:
	F = f
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	x = Fn5683(m, l0, v, d+28)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	if z == A {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	v = base.I32_wrap_i64(G)
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(w == 25515568)|base.B2i32(w == 25515592) != 0 {
		goto t
	}
	goto g
u:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	p = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	y = 0
x:
	switch y {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	e = 8477382
	goto a
B:
	e = 8534366
	goto a
C:
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
	goto a
D:
	e = 8411591
	goto a
F:
	e = 8479425
	goto a
E:
	e = 8493787
	goto a
y:
	e = 8480040
	goto a
z:
	e = 8529440
	goto a
w:
	y = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
}
func Fn8250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var n, g int64
	var o, h, s, c, p, q, e, r, t, d, i, j, u, v, w, x int32
	var k, f, z, y, l int32
	n = 0
	o = 782
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(s) {
		l = o
		g = n
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = h
	e = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(q) {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if base.B2i32(base.B2i32(uint32((r&223-65)&255) < 26)|base.B2i32(r == 95) == 0)&base.B2i32(r != 46) != 0 {
		l = o
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	t = e + 1
	if uint32(t) <= uint32(c) {
		goto f
	}
	w = t
	x = e
g:
	k = w
	f = x
h:
	if uint32(c) < uint32(k) {
		goto d
	}
	if uint32(c) <= uint32(f) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	if z != 47 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	y = f + 2
	if uint32(y) <= uint32(c) {
		q = k
		e = y
		goto e
	}
	l = o
	g = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 0
	g = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(f-h)<<32
	goto a
f:
	d = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(c) {
		goto k
	}
	goto b
l:
	w = d + 2
	x = i
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	if uint32(d+2) <= uint32(c) {
		d = i
		goto j
	}
	goto l
m:
	if j == 95 {
		goto c
	}
	k = i
	f = d
	goto h
k:
	i = d + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	u = 255
	if base.B2i32(uint32((j-48)&u) < 10)|base.B2i32(uint32((j&223-65)&u) < 26) != 0 {
		goto c
	}
	v = j - 43
	if base.B2i32(3 < uint32(v))|base.B2i32(v == 1) != 0 {
		goto m
	}
	goto c
d:
	goto i
}
func Fn8325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, z, j, d, ab, o, c, A, b, ac, p, B, C, q, D, E int32
	var F, r, t, k, G, u, v, H, e, I, J, f, K, L, N, O int32
	var P, g, l, Q, w, R, ad, n, x, h, ae, af, i, y, S, ag int32
	var T, U, V, W, X, Y, Z, s int32
	aa = m.G0
	z = 16
	j = aa - z
	m.G0 = j
	d = j + 8
	ab = m.G0
	o = ab - z
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = c + 4
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(A) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ac + c<<1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((B-48)&65535) {
		goto c
	}
	C = b - c
	if uint32(C) <= uint32(b) {
		goto k
	}
	q = 0
l:
	if q == 1 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if 9 < uint32((D-48)&65535) {
		goto c
	}
	if q == 2 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if 9 < uint32((E-48)&65535) {
		goto c
	}
	if q == 3 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if 9 < uint32((F-48)&65535) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	r = 15
	t = 10
	*(*int32)(unsafe.Add(a, uint32(d))) = ((B&r*t+D&r)*t+E&r)*t + F&r
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = n + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(x) {
		i = n
		goto f
	}
	if uint32(h) <= uint32(n) {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+n<<1))))
	if af != 45 {
		i = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	i = x
f:
	y = 767
	S = i + 2
	if uint32(h) < uint32(S) {
		s = y
		goto e
	}
	if uint32(h) <= uint32(i) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = ag + i<<1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if 9 < uint32((U-48)&65535) {
		s = y
		goto e
	}
	V = h - i
	if uint32(V) <= uint32(h) {
		goto o
	}
	W = 0
p:
	if W == 1 {
		goto g
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(T+2))))
	if 9 < uint32((X-48)&65535) {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	Y = 15
	Z = U&Y*10 + X&Y
	if uint32(Z-1) < 12 {
		goto q
	}
	s = 773
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
h:
	m.G0 = j + 16
	return
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = c + 1
	if uint32(b) < uint32(k) {
		goto i
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G+c<<1))))
	switch u - 43 {
	case 0:
		v = o + 14
		goto j
	default:
	case 2:
		goto r
	}
	v = o + 16
j:
	if v-(o+14) == 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	H = c + 7
	if uint32(b) < uint32(H) {
		goto b
	}
	if uint32(b) <= uint32(k) {
		goto a
	}
	e = G + k<<1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if 9 < uint32((I-48)&65535) {
		goto b
	}
	J = b - k
	if uint32(J) <= uint32(b) {
		goto s
	}
	f = 0
t:
	if f == 1 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	if 9 < uint32((K-48)&65535) {
		goto b
	}
	if f == 2 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if 9 < uint32((L-48)&65535) {
		goto b
	}
	if f == 3 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if 9 < uint32((N-48)&65535) {
		goto b
	}
	if f == 4 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e+8))))
	if 9 < uint32((O-48)&65535) {
		goto b
	}
	if f == 5 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	if 9 < uint32((P-48)&65535) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	g = 15
	l = 10
	Q = ((((I&g*l+K&g)*l+L&g)*l+N&g)*l+O&g)*l + P&g
	if u != 43 {
		goto u
	}
	w = Q
v:
	if w|base.B2i32(u == 43) == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto d
k:
	q = C
	goto l
i:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3289944948736
	goto d
r:
	v = o + 15
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3285649981440
	goto d
s:
	f = J
	goto t
u:
	w = 0 - Q
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3281355014144
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto h
o:
	W = V
	goto p
}
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, f, g int64
	var s, b, t, i, j, k, u, v, l, n, o, p, h, q, w, x int32
	var r, y, z int32
	d = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + i | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536176
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -523986010112
	j = l0 + i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	if l1 != 0 {
		k = l2 + 16
	} else {
		k = 8637704
	}
	m.StepsLeft = c - 1
	u = Fn8327(m, l0, k, 8637704, b+72)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(b))) = 25536176
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
		if uint32(l1) <= 1 {
			l = 8637704
		} else {
			l = l2 + 24
		}
		m.StepsLeft = c - 1
		n = Fn8327(m, l0, l, 8637704, b+16)
		a = m.M
		c = m.StepsLeft
		if n != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+80))
			p = *(*int32)(unsafe.Add(a, uint32(b)+24))
			f = *(*int64)(unsafe.Add(a, uint32(b)+72))
			g = *(*int64)(unsafe.Add(a, uint32(b)+16))
			if f == g {
				h = base.B2i32(p < o) - base.B2i32(o < p)
			} else {
				h = base.B2i32(g < f) - base.B2i32(f < g)
			}
			q = 0
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(q < h)-base.B2i32(h < q)) | -541165879296
		} else {
		}
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		r = n
	} else {
		r = 0
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 112
	m.StepsLeft = c
	return r
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, z, A, B, n, o, C, g, h, D, E, F, G, H int32
	var p, I, d, J, q, r, K, L, s, i, t, N, u, O, P, Q int32
	var R, e, v, w, j int32
	var k, S, T, U, x, l int64
	var V float64
	y = m.G0
	c = y - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 25542440 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 4600, 4613, c+12)
	a = m.M
	b = m.StepsLeft
	j = H
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return j
c:
	p = c + 12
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
	i = Fn6416(m, l0, 1, q, 25355324)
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
	n = 40
	S = int64(*(*int8)(unsafe.Add(a, uint32(f+n))))
	V = *(*float64)(unsafe.Add(a, uint32(f+16)))
	o = 24
	T = *(*int64)(unsafe.Add(a, uint32(f+o)))
	U = *(*int64)(unsafe.Add(a, uint32(f+32)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + o | 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(U)
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(T)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_trunc_sat_f64_s(V)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = S&4294967295 | -541165879296
	g = 0
	m.StepsLeft = b - 1
	h = Fn8305(m, l0, c+n, 255, g, g, g, 1, 11, 3)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	j = base.B2i32(h != 0)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -489626271744
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto k
	}
l:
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
		goto j
	}
	goto g
k:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	l = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(l) {
		goto m
	}
	u = 0
n:
	switch u {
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
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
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
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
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
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto n
}
func Fn8546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, j, z, k, q, e, r, A, l, B, f, C, D, g, n, s int32
	var h, o, c, E, p, d, F, t, u, v, G, w, x, H, i int32
	_, _ = G, H
	y = m.G0
	j = y - 16
	m.G0 = j
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto a
	}
	k = 0
	if base.B2i32(l1 == k)&base.B2i32(l2 != k)|base.B2i32(l2 < k) != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	e = base.I32_extend16_s(q)
	r = q & 17
	if r != 0 {
		l = 0
		goto c
	}
	if e&2 != 0 {
		l = l0 + 10
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	if f != 0 {
		goto h
	}
i:
	if r != 0 {
		g = 0
		goto d
	}
	if e&2 != 0 {
		g = l0 + 10
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = D
d:
	if f < 2 {
		goto a
	}
	n = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 1
	h = n + s
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<(uint(s)%32)))))
	if uint32(o) <= 255 {
		goto k
	}
	w = g + h<<1
	x = o - 256
	m.StepsLeft = b - 1
	H = Fn8749(m, l3, w, 0, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	i = x + h
e:
	if i < f {
		n = i
		goto j
	}
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return l3
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
f:
	f = B
	goto g
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(l2) < uint32(C) {
		goto b
	}
	goto i
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1+o<<2)))
	if base.B2i32(c == 0)|base.B2i32(c == l3) != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if p < 0 {
		goto l
	}
	d = p >> 5
m:
	if d == 0 {
		i = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p&2 != 0 {
		goto n
	}
	t = F
o:
	u = 0
	if u < d {
		goto p
	}
	v = u
q:
	m.StepsLeft = b - 1
	G = Fn8749(m, l3, t, d>>31&d, v)
	a = m.M
	b = m.StepsLeft
	i = h
	goto e
l:
	d = E
	goto m
n:
	t = c + 6
	goto o
p:
	v = d
	goto q
}
func Fn8562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, t, u, v, w, c, i, x, j, k, d, l, n, y, e int32
	var o, p, z, q, A, r, B, b, f, C, D, E, F, s int32
	if uint32(l1) < 128 {
		b = l1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if g != 0 {
		goto b
	}
	h = 65535
c:
	if uint32(l1) <= uint32(h) {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B - 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	switch C {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		s = -1
	}
i:
	return s
b:
	h = 4095
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>5)&134217726))))
	b = u + l1&63
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= l1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto k
	}
	i = 2040
l:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>13)&524286+i))))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+x<<1))))
	k = j & 65535
	d = int32(uint32(l1) >> 4)
	l = d & 31
	if 0 <= j {
		goto m
	}
	e = 1
	o = 2
	p = c + k&32767<<(uint(e)%32) + d&24<<(uint(e)%32) + int32(uint32(l)>>(uint(o)%32))&6
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = d & 7 << (uint(e) % 32)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q+p)+2)))
	r = z<<(uint(q+o)%32)&196608 | A
n:
	b = r + l1&15
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = w - 2
	goto a
k:
	i = 128
	goto l
m:
	n = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
	r = y
	goto n
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	s = F
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
	return E
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1))))
	return D
}
func Fn8565(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, I, ad, n, ae, bx, af, ag, J, ah, o, ai, by, aj, ak, d int32
	var K, al, p, am, bz, an, ao, L, ap, q, aq, bA, ar, as, e, N int32
	var at, r, au, bB, av, aw, O, ax, s, ay, bC, az, aA, f, P, aB int32
	var t, aC, bD, aD, aE, Q, aF, u, aG, bE, aH, aI, g, R, aJ, v int32
	var aK, bF, aL, aM, S, aN, w, aO, bG, aP, aQ, h, T, aR, x, aS int32
	var bH, aT, aU, U, aV, y, aW, bI, aX, aY, i, V, aZ, z, a0, bJ int32
	var a1, a2, W, a3, A, a4, bK, a5, a6, j, X, a7, B, a8, bL, a9 int32
	var ba, Y, bb, C, bc, bM, bd, be, k, Z, bf, D, bg, bN, bh, bi int32
	var aa, bj, E, bk, bO, bl, bm, l, ab, bn, F, bo, bP, bp, bq, ac int32
	var br, G, bs, bQ, bt, bu, H, bv, bw int32
	c = *(*int32)(unsafe.Add(b, _consts[82]))
	if c != 0 {
		I = *(*int32)(unsafe.Add(b, uint32(c)+160))
		ad = *(*int32)(unsafe.Add(b, uint32(c)+164))
		if 0 < ad {
			n = I + 12
			ae = ad
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bx = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
				if bx&1 == 0 {
				} else {
					af = *(*int32)(unsafe.Add(b, uint32(n-8)))
					if af == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, af)
						b = m.M
						a = m.StepsLeft
					}
				}
				ag = ae - 1
				if ag != 0 {
					n = n + 16
					ae = ag
					continue
				}
				break
				break
			}
		} else {
		}
		if I != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, I)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		J = *(*int32)(unsafe.Add(b, uint32(c)+168))
		ah = *(*int32)(unsafe.Add(b, uint32(c)+172))
		if 0 < ah {
			o = J + 12
			ai = ah
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				by = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
				if by&1 == 0 {
				} else {
					aj = *(*int32)(unsafe.Add(b, uint32(o-8)))
					if aj == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aj)
						b = m.M
						a = m.StepsLeft
					}
				}
				ak = ai - 1
				if ak != 0 {
					o = o + 16
					ai = ak
					continue
				}
				break
				break
			}
		} else {
		}
		if J != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, J)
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
		*(*int32)(unsafe.Add(b, _consts[82])) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(b, _consts[83]))
	if d != 0 {
		K = *(*int32)(unsafe.Add(b, uint32(d)+160))
		al = *(*int32)(unsafe.Add(b, uint32(d)+164))
		if 0 < al {
			p = K + 12
			am = al
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bz = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
				if bz&1 == 0 {
				} else {
					an = *(*int32)(unsafe.Add(b, uint32(p-8)))
					if an == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, an)
						b = m.M
						a = m.StepsLeft
					}
				}
				ao = am - 1
				if ao != 0 {
					p = p + 16
					am = ao
					continue
				}
				break
				break
			}
		} else {
		}
		if K != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, K)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		L = *(*int32)(unsafe.Add(b, uint32(d)+168))
		ap = *(*int32)(unsafe.Add(b, uint32(d)+172))
		if 0 < ap {
			q = L + 12
			aq = ap
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
				if bA&1 == 0 {
				} else {
					ar = *(*int32)(unsafe.Add(b, uint32(q-8)))
					if ar == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, ar)
						b = m.M
						a = m.StepsLeft
					}
				}
				as = aq - 1
				if as != 0 {
					q = q + 16
					aq = as
					continue
				}
				break
				break
			}
		} else {
		}
		if L != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, L)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if d != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[83])) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(b, _consts[84]))
	if e != 0 {
		N = *(*int32)(unsafe.Add(b, uint32(e)+160))
		at = *(*int32)(unsafe.Add(b, uint32(e)+164))
		if 0 < at {
			r = N + 12
			au = at
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bB = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
				if bB&1 == 0 {
				} else {
					av = *(*int32)(unsafe.Add(b, uint32(r-8)))
					if av == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, av)
						b = m.M
						a = m.StepsLeft
					}
				}
				aw = au - 1
				if aw != 0 {
					r = r + 16
					au = aw
					continue
				}
				break
				break
			}
		} else {
		}
		if N != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, N)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		O = *(*int32)(unsafe.Add(b, uint32(e)+168))
		ax = *(*int32)(unsafe.Add(b, uint32(e)+172))
		if 0 < ax {
			s = O + 12
			ay = ax
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bC = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
				if bC&1 == 0 {
				} else {
					az = *(*int32)(unsafe.Add(b, uint32(s-8)))
					if az == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, az)
						b = m.M
						a = m.StepsLeft
					}
				}
				aA = ay - 1
				if aA != 0 {
					s = s + 16
					ay = aA
					continue
				}
				break
				break
			}
		} else {
		}
		if O != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, O)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if e != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[84])) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(b, _consts[85]))
	if f != 0 {
		P = *(*int32)(unsafe.Add(b, uint32(f)+160))
		aB = *(*int32)(unsafe.Add(b, uint32(f)+164))
		if 0 < aB {
			t = P + 12
			aC = aB
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
				if bD&1 == 0 {
				} else {
					aD = *(*int32)(unsafe.Add(b, uint32(t-8)))
					if aD == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aD)
						b = m.M
						a = m.StepsLeft
					}
				}
				aE = aC - 1
				if aE != 0 {
					t = t + 16
					aC = aE
					continue
				}
				break
				break
			}
		} else {
		}
		if P != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, P)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		Q = *(*int32)(unsafe.Add(b, uint32(f)+168))
		aF = *(*int32)(unsafe.Add(b, uint32(f)+172))
		if 0 < aF {
			u = Q + 12
			aG = aF
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bE = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
				if bE&1 == 0 {
				} else {
					aH = *(*int32)(unsafe.Add(b, uint32(u-8)))
					if aH == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aH)
						b = m.M
						a = m.StepsLeft
					}
				}
				aI = aG - 1
				if aI != 0 {
					u = u + 16
					aG = aI
					continue
				}
				break
				break
			}
		} else {
		}
		if Q != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, Q)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if f != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[85])) = 0
	} else {
	}
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	if g != 0 {
		R = *(*int32)(unsafe.Add(b, uint32(g)+160))
		aJ = *(*int32)(unsafe.Add(b, uint32(g)+164))
		if 0 < aJ {
			v = R + 12
			aK = aJ
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bF = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
				if bF&1 == 0 {
				} else {
					aL = *(*int32)(unsafe.Add(b, uint32(v-8)))
					if aL == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aL)
						b = m.M
						a = m.StepsLeft
					}
				}
				aM = aK - 1
				if aM != 0 {
					v = v + 16
					aK = aM
					continue
				}
				break
				break
			}
		} else {
		}
		if R != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, R)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		S = *(*int32)(unsafe.Add(b, uint32(g)+168))
		aN = *(*int32)(unsafe.Add(b, uint32(g)+172))
		if 0 < aN {
			w = S + 12
			aO = aN
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bG = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
				if bG&1 == 0 {
				} else {
					aP = *(*int32)(unsafe.Add(b, uint32(w-8)))
					if aP == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aP)
						b = m.M
						a = m.StepsLeft
					}
				}
				aQ = aO - 1
				if aQ != 0 {
					w = w + 16
					aO = aQ
					continue
				}
				break
				break
			}
		} else {
		}
		if S != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, S)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if g != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, g)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[86])) = 0
	} else {
	}
	h = *(*int32)(unsafe.Add(b, _consts[87]))
	if h != 0 {
		T = *(*int32)(unsafe.Add(b, uint32(h)+160))
		aR = *(*int32)(unsafe.Add(b, uint32(h)+164))
		if 0 < aR {
			x = T + 12
			aS = aR
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
				if bH&1 == 0 {
				} else {
					aT = *(*int32)(unsafe.Add(b, uint32(x-8)))
					if aT == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aT)
						b = m.M
						a = m.StepsLeft
					}
				}
				aU = aS - 1
				if aU != 0 {
					x = x + 16
					aS = aU
					continue
				}
				break
				break
			}
		} else {
		}
		if T != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, T)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		U = *(*int32)(unsafe.Add(b, uint32(h)+168))
		aV = *(*int32)(unsafe.Add(b, uint32(h)+172))
		if 0 < aV {
			y = U + 12
			aW = aV
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bI = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
				if bI&1 == 0 {
				} else {
					aX = *(*int32)(unsafe.Add(b, uint32(y-8)))
					if aX == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, aX)
						b = m.M
						a = m.StepsLeft
					}
				}
				aY = aW - 1
				if aY != 0 {
					y = y + 16
					aW = aY
					continue
				}
				break
				break
			}
		} else {
		}
		if U != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, U)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if h != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[87])) = 0
	} else {
	}
	i = *(*int32)(unsafe.Add(b, _consts[88]))
	if i != 0 {
		V = *(*int32)(unsafe.Add(b, uint32(i)+160))
		aZ = *(*int32)(unsafe.Add(b, uint32(i)+164))
		if 0 < aZ {
			z = V + 12
			a0 = aZ
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bJ = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
				if bJ&1 == 0 {
				} else {
					a1 = *(*int32)(unsafe.Add(b, uint32(z-8)))
					if a1 == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, a1)
						b = m.M
						a = m.StepsLeft
					}
				}
				a2 = a0 - 1
				if a2 != 0 {
					z = z + 16
					a0 = a2
					continue
				}
				break
				break
			}
		} else {
		}
		if V != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, V)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		W = *(*int32)(unsafe.Add(b, uint32(i)+168))
		a3 = *(*int32)(unsafe.Add(b, uint32(i)+172))
		if 0 < a3 {
			A = W + 12
			a4 = a3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bK = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
				if bK&1 == 0 {
				} else {
					a5 = *(*int32)(unsafe.Add(b, uint32(A-8)))
					if a5 == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, a5)
						b = m.M
						a = m.StepsLeft
					}
				}
				a6 = a4 - 1
				if a6 != 0 {
					A = A + 16
					a4 = a6
					continue
				}
				break
				break
			}
		} else {
		}
		if W != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, W)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if i != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, i)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[88])) = 0
	} else {
	}
	j = *(*int32)(unsafe.Add(b, _consts[89]))
	if j != 0 {
		X = *(*int32)(unsafe.Add(b, uint32(j)+160))
		a7 = *(*int32)(unsafe.Add(b, uint32(j)+164))
		if 0 < a7 {
			B = X + 12
			a8 = a7
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bL = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
				if bL&1 == 0 {
				} else {
					a9 = *(*int32)(unsafe.Add(b, uint32(B-8)))
					if a9 == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, a9)
						b = m.M
						a = m.StepsLeft
					}
				}
				ba = a8 - 1
				if ba != 0 {
					B = B + 16
					a8 = ba
					continue
				}
				break
				break
			}
		} else {
		}
		if X != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, X)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		Y = *(*int32)(unsafe.Add(b, uint32(j)+168))
		bb = *(*int32)(unsafe.Add(b, uint32(j)+172))
		if 0 < bb {
			C = Y + 12
			bc = bb
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
				if bM&1 == 0 {
				} else {
					bd = *(*int32)(unsafe.Add(b, uint32(C-8)))
					if bd == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, bd)
						b = m.M
						a = m.StepsLeft
					}
				}
				be = bc - 1
				if be != 0 {
					C = C + 16
					bc = be
					continue
				}
				break
				break
			}
		} else {
		}
		if Y != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, Y)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if j != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, j)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[89])) = 0
	} else {
	}
	k = *(*int32)(unsafe.Add(b, _consts[90]))
	if k != 0 {
		Z = *(*int32)(unsafe.Add(b, uint32(k)+160))
		bf = *(*int32)(unsafe.Add(b, uint32(k)+164))
		if 0 < bf {
			D = Z + 12
			bg = bf
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bN = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
				if bN&1 == 0 {
				} else {
					bh = *(*int32)(unsafe.Add(b, uint32(D-8)))
					if bh == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, bh)
						b = m.M
						a = m.StepsLeft
					}
				}
				bi = bg - 1
				if bi != 0 {
					D = D + 16
					bg = bi
					continue
				}
				break
				break
			}
		} else {
		}
		if Z != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, Z)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		aa = *(*int32)(unsafe.Add(b, uint32(k)+168))
		bj = *(*int32)(unsafe.Add(b, uint32(k)+172))
		if 0 < bj {
			E = aa + 12
			bk = bj
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bO = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
				if bO&1 == 0 {
				} else {
					bl = *(*int32)(unsafe.Add(b, uint32(E-8)))
					if bl == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, bl)
						b = m.M
						a = m.StepsLeft
					}
				}
				bm = bk - 1
				if bm != 0 {
					E = E + 16
					bk = bm
					continue
				}
				break
				break
			}
		} else {
		}
		if aa != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, aa)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if k != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, k)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[90])) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(b, _consts[91]))
	if l != 0 {
		ab = *(*int32)(unsafe.Add(b, uint32(l)+160))
		bn = *(*int32)(unsafe.Add(b, uint32(l)+164))
		if 0 < bn {
			F = ab + 12
			bo = bn
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bP = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
				if bP&1 == 0 {
				} else {
					bp = *(*int32)(unsafe.Add(b, uint32(F-8)))
					if bp == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, bp)
						b = m.M
						a = m.StepsLeft
					}
				}
				bq = bo - 1
				if bq != 0 {
					F = F + 16
					bo = bq
					continue
				}
				break
				break
			}
		} else {
		}
		if ab != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, ab)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		ac = *(*int32)(unsafe.Add(b, uint32(l)+168))
		br = *(*int32)(unsafe.Add(b, uint32(l)+172))
		if 0 < br {
			G = ac + 12
			bs = br
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bQ = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
				if bQ&1 == 0 {
				} else {
					bt = *(*int32)(unsafe.Add(b, uint32(G-8)))
					if bt == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, bt)
						b = m.M
						a = m.StepsLeft
					}
				}
				bu = bs - 1
				if bu != 0 {
					G = G + 16
					bs = bu
					continue
				}
				break
				break
			}
		} else {
		}
		if ac != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, ac)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if l != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, l)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[91])) = 0
	} else {
	}
	H = *(*int32)(unsafe.Add(b, _consts[92]))
	if H == 0 {
	} else {
		bv = *(*int32)(unsafe.Add(b, uint32(H)))
		if bv != 0 {
			m.StepsLeft = a - 1
			Fn8591(m, bv)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if H == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, H)
			b = m.M
			a = m.StepsLeft
		}
	}
	bw = 0
	*(*uint8)(unsafe.Add(b, _consts[93])) = uint8(bw)
	*(*int32)(unsafe.Add(b, _consts[92])) = bw
	m.StepsLeft = a
	return 1
}
func Fn8618(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, p, q, g, r, s, t, u, v, w, x, y int32
	var h, d, i, z, j, A, e, B int32
	var f int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		goto b
	}
	if l0 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto e
	}
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if B != 0 {
		goto g
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto c
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if l != 218 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if n != 39 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = q - 67
	if g != 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if r != 109 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if s != 110 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if t != 68 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if u != 1 {
		goto a
	}
	h = 25799464
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	i = 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z != 0 {
		goto j
	}
	j = d
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + j&65535
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < A {
		goto c
	}
	goto b
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if v != 111 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if w != 67 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if x != 80 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y != 1 {
		goto a
	}
	h = 25799472
	goto i
h:
	if g == 17 {
		goto l
	}
	goto a
j:
	j = d<<(uint(i)%32) | int32(uint32(d)>>(uint(i)%32))
	goto k
e:
	if e != 25542640 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto f
m:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	goto n
g:
	if l0 == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn8639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, d, F, s, G, g, H, I, t, u, c, J, o, v, w int32
	var x, K, p, f, q, h, y, i, z, j, A, r, L, B, C, k int32
	var l, N, D, n, O, P int32
	_, _ = L, P
	e = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25543276
	if l1 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if s == 0 {
		goto d
	}
	g = s
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch H {
	case 0:
		c = 8637602
		goto a
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	J = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	o = J + 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	if o == v {
		p = v
		goto i
	}
	w = o - 1
	x = w + c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if K != 95 {
		o = w
		goto h
	}
	p = x
i:
	f = p - c
	if p != 0 {
		goto j
	}
	q = 0
k:
	if q <= 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((h-65)&255) < 26 {
		goto l
	}
	y = h
m:
	if base.B2i32(h == 0)|base.B2i32(y != 117) != 0 {
		k = f
		l = e
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((i-65)&255) < 26 {
		goto n
	}
	z = i
o:
	if base.B2i32(i == 0)|base.B2i32(z != 110) != 0 {
		k = f
		l = e
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((j-65)&255) < 26 {
		goto p
	}
	A = j
q:
	if base.B2i32(j == 0)|base.B2i32(A != 100) != 0 {
		k = f
		l = e
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	L = base.B2i32(r == 95)
	if r == 95 {
		goto r
	}
	B = f
s:
	if r == 95 {
		goto t
	}
	C = 0
u:
	k = B
	l = C
c:
	N = m.G0
	D = 16
	n = N - D
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d+4)+4))
	m.StepsLeft = b - 1
	P = Fn8440(m, O, c+l, k, n+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + D
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	G = Fn8475(m, d+12)
	a = m.M
	b = m.StepsLeft
	g = G
	goto e
f:
	c = g + 19
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	t = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if t != 0 {
		goto v
	}
	u = 8637602
w:
	c = u
	goto a
v:
	u = t
	goto w
j:
	q = f
	goto k
l:
	y = h | 32
	goto m
n:
	z = i | 32
	goto o
p:
	A = j | 32
	goto q
r:
	B = q - 3
	goto s
t:
	C = 3
	goto u
}
func Fn8667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, z, l, n, o, e, p, q, A, B, C, g, c, D, r int32
	var s, h, t, u, E, v, F, G, i, w, H, x, j, f, I, y int32
	k = 1114113
	if k <= l1 {
		goto e
	}
	d = l1
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z < d {
		goto g
	}
	x = 1
h:
	m.StepsLeft = b
	return x
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = I << 2
	if y != 0 {
		goto i
	}
j:
	if base.B2i32(f == l0+52)|base.B2i32(f == 25542640) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	m.StepsLeft = b
	return 1
e:
	d = k
	goto f
g:
	if l1 <= 24 {
		e = d + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		e = d * 5
		goto b
	}
	l = 1114113
	n = d << 1
	if uint32(l) <= uint32(n) {
		goto m
	}
	o = n
n:
	e = o
b:
	p = e << 2
	if p == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		j = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A|B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 0 {
		goto p
	}
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r <= 0 {
		goto d
	}
	s = 0
	h = s
	t = s
	u = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(E+h)))
	if v != 0 {
		goto s
	}
	i = u
t:
	w = t + 1
	if w < i {
		h = h + 4
		t = w
		u = i
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
c:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(H)
	x = 0
	goto h
m:
	o = l
	goto n
o:
	j = 25542640
	goto a
p:
	if g != 25542640 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto q
u:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto v
s:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = G
	goto t
i:
	base.MemoryCopy(m, j, f, y)
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn8725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, c, J, K, ak, bg, L, N, al, O, d, am, bh, z, bi int32
	var bj, bk, P, Q, R, an, n, v, ao, ap, aq, e, bl, ar, A, as int32
	var bm, bn, bo, S, T, at, au, av, aw, bp, ax, o, ay, bq, az, aA int32
	var aB, B, l, aC, br, U, V, aD, W, f, aE, bs, C, bt, bu, bv int32
	var X, Y, Z, aF, p, w, aG, aH, aI, g, bw, aJ, D, aK, bx, by int32
	var bz, aa, ab, aL, aM, aN, aO, bA, aP, q, aQ, bB, aR, aS, aT, E int32
	var F, bC, ac, ad, aU, ae, h, aV, bD, G, bE, bF, bG, af, ag, ah int32
	var aW, r, x, aX, aY, aZ, i, bH, a0, H, a1, bI, bJ, bK, ai, aj int32
	var a2, a3, a4, a5, bL, a6, s, a7, bM, a8, a9, ba, I, t, u, bN int32
	var bb, bc, bd, be, y, bf int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto t
	}
	k = j + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= J {
		goto u
	}
	if uint32(c) < 48 {
		goto v
	}
	l = c & 63
	if uint32(l) <= 47 {
		goto w
	}
	if uint32(c) < 64 {
		goto x
	}
	if base.I32_extend16_s(c) < 0 {
		goto b
	}
	if uint32(c) < 16448 {
		t = k
		u = l
		goto c
	}
	if uint32(c) < 32704 {
		goto y
	}
	t = j + 6
	u = l
c:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if l1 != bN {
		goto b
	}
	bb = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u - 49
	bc = 1
	if u != 48 {
		y = bc
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if uint32(bd) < 64 {
		y = bc
		goto a
	}
	bf = bd
z:
	m.StepsLeft = b
	return int32(uint32(bf)>>15) ^ 3
t:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return y
b:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	y = be
	goto a
u:
	if l1 != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J - K
	if J != 0 {
		y = K
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(ak) < 64 {
		y = K
		goto a
	}
	bf = ak
	goto z
v:
	if c != 0 {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	L = bg
	N = j + 4
B:
	al = L + 1
	if 5 <= uint32(L) {
		goto C
	}
	ao = al
	ap = N
D:
	aq = ao + 1
	e = ap
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bl == l1 {
		goto F
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ax = bp & 32767
	if uint32(ax) < 16384 {
		o = e + 4
		goto j
	}
	if ax != 32767 {
		o = e + 6
		goto j
	}
	o = e + 8
j:
	ay = aq - 1
	if 2 < ay {
		aq = ay
		e = o
		goto E
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bq == l1 {
		goto G
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = aA
H:
	B = aB
d:
	m.StepsLeft = b
	return B
A:
	L = c
	N = k
	goto B
C:
	O = al
	d = N
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(uint32(O) >> 1)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l1 < bh {
		goto J
	}
	R = O - am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(an) < 64512 {
		goto K
	}
	if an == 65535 {
		goto L
	}
	n = R
	v = d + 6
e:
	if 5 < n {
		O = n
		d = v
		goto I
	}
	ao = n
	ap = v
	goto D
J:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(z) < 64512 {
		P = z
		Q = d + 4
		goto k
	}
	if z == 65535 {
		goto M
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	P = bk | z<<16 + 67108864
	Q = d + 6
k:
	n = am
	v = Q + P<<1
	goto e
M:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	P = bi | bj<<16
	Q = d + 8
	goto k
K:
	n = R
	v = d + 4
	goto e
L:
	n = R
	v = d + 8
	goto e
F:
	ar = e + 2
	A = int32(*(*int16)(unsafe.Add(a, uint32(ar))))
	if A < 0 {
		goto N
	}
	as = A & 65535
	if uint32(A) < 16384 {
		S = as
		T = e + 4
		goto l
	}
	if A != 32767 {
		goto O
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	S = bn | bo<<16
	T = e + 8
l:
	at = 1
	au = T + S<<(uint(at)%32)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if 64 <= uint32(av) {
		goto P
	}
	aw = at
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	B = aw
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	B = 2
	goto d
O:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	S = bm | as<<16 - 1073741824
	T = e + 6
	goto l
P:
	aw = int32(uint32(av)>>15) ^ 3
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if uint32(az) < 64 {
		aB = 1
		goto H
	}
	B = int32(uint32(az)>>15) ^ 3
	goto d
y:
	t = j + 4
	u = l
	goto c
m:
	if l != 0 {
		goto R
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	ac = bC
	ad = F + 2
S:
	aU = ac + 1
	if 5 <= uint32(ac) {
		goto T
	}
	aX = aU
	aY = ad
U:
	aZ = aX + 1
	i = aY
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bH == l1 {
		goto W
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	a6 = bL & 32767
	if uint32(a6) < 16384 {
		s = i + 4
		goto n
	}
	if a6 != 32767 {
		s = i + 6
		goto n
	}
	s = i + 8
n:
	a7 = aZ - 1
	if 2 < a7 {
		aZ = a7
		i = s
		goto V
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bM == l1 {
		goto X
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = a9
Y:
	I = ba
f:
	m.StepsLeft = b
	return I
Z:
	F = j + 4
	goto m
w:
	if uint32(c) < 64 {
		goto aa
	}
	if base.I32_extend16_s(c) < 0 {
		goto b
	}
	if uint32(c) < 16448 {
		F = k
		goto m
	}
	if uint32(c) < 32704 {
		goto Z
	}
	aC = j + 6
	if l != 0 {
		goto ab
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	U = br
	V = j + 8
ac:
	aD = U + 1
	if 5 <= uint32(U) {
		goto ad
	}
	aG = aD
	aH = V
ae:
	aI = aG + 1
	g = aH
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bw == l1 {
		goto ag
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	aP = bA & 32767
	if uint32(aP) < 16384 {
		q = g + 4
		goto o
	}
	if aP != 32767 {
		q = g + 6
		goto o
	}
	q = g + 8
o:
	aQ = aI - 1
	if 2 < aQ {
		aI = aQ
		g = q
		goto af
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bB == l1 {
		goto ah
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = aS
ai:
	E = aT
g:
	m.StepsLeft = b
	return E
aa:
	t = k
	u = c
	goto c
ab:
	U = l
	V = aC
	goto ac
ad:
	W = aD
	f = V
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(uint32(W) >> 1)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if l1 < bs {
		goto ak
	}
	Z = W - aE
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(aF) < 64512 {
		goto al
	}
	if aF == 65535 {
		goto am
	}
	p = Z
	w = f + 6
h:
	if 5 < p {
		W = p
		f = w
		goto aj
	}
	aG = p
	aH = w
	goto ae
ak:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(C) < 64512 {
		X = C
		Y = f + 4
		goto p
	}
	if C == 65535 {
		goto an
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	X = bv | C<<16 + 67108864
	Y = f + 6
p:
	p = aE
	w = Y + X<<1
	goto h
an:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	X = bt | bu<<16
	Y = f + 8
	goto p
al:
	p = Z
	w = f + 4
	goto h
am:
	p = Z
	w = f + 8
	goto h
ag:
	aJ = g + 2
	D = int32(*(*int16)(unsafe.Add(a, uint32(aJ))))
	if D < 0 {
		goto ao
	}
	aK = D & 65535
	if uint32(D) < 16384 {
		aa = aK
		ab = g + 4
		goto q
	}
	if D != 32767 {
		goto ap
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aa = by | bz<<16
	ab = g + 8
q:
	aL = 1
	aM = ab + aa<<(uint(aL)%32)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if 64 <= uint32(aN) {
		goto aq
	}
	aO = aL
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	E = aO
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	E = 2
	goto g
ap:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aa = bx | aK<<16 - 1073741824
	ab = g + 6
	goto q
aq:
	aO = int32(uint32(aN)>>15) ^ 3
	goto ar
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + 2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if uint32(aR) < 64 {
		aT = 1
		goto ai
	}
	E = int32(uint32(aR)>>15) ^ 3
	goto g
x:
	t = k
	u = c
	goto c
R:
	ac = l
	ad = F
	goto S
T:
	ae = aU
	h = ad
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(ae) >> 1)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if l1 < bD {
		goto at
	}
	ah = ae - aV
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(aW) < 64512 {
		goto au
	}
	if aW == 65535 {
		goto av
	}
	r = ah
	x = h + 6
i:
	if 5 < r {
		ae = r
		h = x
		goto as
	}
	aX = r
	aY = x
	goto U
at:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(G) < 64512 {
		af = G
		ag = h + 4
		goto r
	}
	if G == 65535 {
		goto aw
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	af = bG | G<<16 + 67108864
	ag = h + 6
r:
	r = aV
	x = ag + af<<1
	goto i
aw:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	af = bE | bF<<16
	ag = h + 8
	goto r
au:
	r = ah
	x = h + 4
	goto i
av:
	r = ah
	x = h + 8
	goto i
W:
	a0 = i + 2
	H = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if H < 0 {
		goto ax
	}
	a1 = H & 65535
	if uint32(H) < 16384 {
		ai = a1
		aj = i + 4
		goto s
	}
	if H != 32767 {
		goto ay
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	ai = bJ | bK<<16
	aj = i + 8
s:
	a2 = 1
	a3 = aj + ai<<(uint(a2)%32)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if 64 <= uint32(a4) {
		goto az
	}
	a5 = a2
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	I = a5
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	I = 2
	goto f
ay:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	ai = bI | a1<<16 - 1073741824
	aj = i + 6
	goto s
az:
	a5 = int32(uint32(a4)>>15) ^ 3
	goto aA
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + 2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if uint32(a8) < 64 {
		ba = 1
		goto Y
	}
	I = int32(uint32(a8)>>15) ^ 3
	goto f
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, d, e, D, i, W, X, p, Y, Z, E, F, q, G, c int32
	var aa, ab, H, I, J, ac, j, ad, ae, K, L, k, r, N, O, s int32
	var t, u, l, P, v, w, Q, x, R, y, z, A, n, S, B, C int32
	var T, U, g, h, o int32
	f = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	i = 2
	if e == f {
		g = i
		h = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if W == 0 {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if Z != 0 {
		E = f
		goto d
	}
	g = i
	h = f
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	o = h
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
d:
	F = e
	q = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if c == 0 {
		g = i
		h = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aa != 0 {
		G = c
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	H = Fn8891(m, c+20, ab, d+8, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	if H == -1 {
		F = c
		q = q + 1
		goto h
	}
	if q == 0 {
		o = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	if J == 0 {
		goto j
	}
	j = J
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch ad {
	case 0:
		k = 8637602
		goto c
	case 1:
		goto l
	case 2:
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
n:
	if p == -1 {
		g = i
		h = f
		goto a
	}
	o = e
	goto b
g:
	X = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	p = Fn8891(m, e+20, X, d+8, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if Y == 0 {
		goto n
	}
	if p != -1 {
		o = e
		goto b
	}
	E = 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	ac = Fn8475(m, d+12)
	a = m.M
	b = m.StepsLeft
	j = ac
	goto k
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(r == 0)|base.B2i32(r != N) != 0 {
		v = r
		w = N
		goto e
	}
	O = 1
	s = I + O
	t = k + O
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l == 0 {
		v = l
		w = u
		goto e
	}
	P = 1
	if l == u {
		s = s + P
		t = t + P
		goto o
	}
	v = l
	w = u
e:
	if v-w != 0 {
		goto p
	}
	U = -127
q:
	g = U
	h = c
	goto a
l:
	k = j + 19
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+28))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if K != 0 {
		goto r
	}
	L = 8637602
s:
	k = L
	goto c
r:
	L = K
	goto s
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if base.B2i32(x == 0)|base.B2i32(x != R) != 0 {
		B = x
		C = R
		goto f
	}
	y = Q + 1
	z = 8409832
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if n == 0 {
		B = n
		C = A
		goto f
	}
	S = 1
	if n == A {
		y = y + S
		z = z + S
		goto t
	}
	B = n
	C = A
f:
	if B-C != 0 {
		goto u
	}
	T = -127
v:
	U = T
	goto q
u:
	T = -128
	goto v
}
func Fn8893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var K, L, N, c, O, g, h, P, i, ad, ae, j, k, l, Q, R int32
	var n, o, p, d, S, q, r, T, s, t, U, af, u, v, w, e int32
	var x, ag, ah, y, z, V, W, A, B, C, f, X, D, E, Y, F int32
	var G, H, I, Z, J, aa, ai, ab, aj, ak, ac int32
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U <= 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = U
	w = K
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(v+w) >> 1)
	x = *(*int32)(unsafe.Add(a, uint32(af+e<<2)))
	if 0 <= x {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = ah + x&2147483647
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto a
	}
	W = 1
	A = l1 + W
	B = y + W
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto a
	}
	X = 1
	if f == C {
		A = A + X
		B = B + X
		goto i
	}
	D = f
	E = C
a:
	Y = D - E
	if Y < 0 {
		goto j
	}
	if Y == 0 {
		H = e
		I = u
		goto b
	}
	F = v
	G = e + 1
k:
	if G < F {
		v = F
		w = G
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<2)))
	ac = ak
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ac
	m.StepsLeft = b
	return 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N <= 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = N
	h = K
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = g + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L+P&-2))))
	if i < O {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ae + i + (0 - O)
q:
	k = int32(uint32(P) >> 1)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(l == 0)|base.B2i32(l != Q) != 0 {
		q = l
		r = Q
		goto c
	}
	R = 1
	n = l1 + R
	o = j + R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d == 0 {
		q = d
		r = p
		goto c
	}
	S = 1
	if d == p {
		n = n + S
		o = o + S
		goto r
	}
	q = d
	r = p
c:
	T = q - r
	if T < 0 {
		goto s
	}
	if T == 0 {
		H = k
		I = c
		goto b
	}
	s = g
	t = k + 1
t:
	if t < s {
		g = s
		h = t
		goto o
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ad + i
	goto q
s:
	s = k
	t = h
	goto t
e:
	m.StepsLeft = b
	return 0
g:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = ag + x
	goto h
j:
	F = e
	G = w
	goto k
l:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(Z+H<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if aa <= J {
		goto u
	}
	ab = J
v:
	ac = ab | 1610612736
	goto m
u:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ab = ai + (J - aa)
	goto v
}
func Fn8921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, d, o, p, e, f, q, h, r, s, t, u, v, w int32
	var x, y, z, A, k, B, i, j, g, C, D, E, F, G, H, I int32
	_, _, _, _, _, _, _, _, _, _, _ = o, q, s, u, w, y, A, C, E, G, I
	l = m.G0
	c = l - 16
	m.G0 = c
	n = 92
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(n)
	d = c + 14
	m.StepsLeft = b - 1
	o = Fn8749(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	if 65536 <= uint32(l1) {
		p = 85
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(p)
		e = 0
		f = 1
		m.StepsLeft = b - 1
		q = Fn8749(m, l0, d, e, f)
		a = m.M
		b = m.StepsLeft
		h = 30
		r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>27)&h)+uint32(_consts[96]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(r)
		m.StepsLeft = b - 1
		s = Fn8749(m, l0, d, e, f)
		a = m.M
		b = m.StepsLeft
		t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>23)&h)+uint32(_consts[96]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(t)
		m.StepsLeft = b - 1
		u = Fn8749(m, l0, d, e, f)
		a = m.M
		b = m.StepsLeft
		v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>19)&h)+uint32(_consts[96]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(v)
		m.StepsLeft = b - 1
		w = Fn8749(m, l0, d, e, f)
		a = m.M
		b = m.StepsLeft
		x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>15)&h)+uint32(_consts[96]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(x)
		m.StepsLeft = b - 1
		y = Fn8749(m, l0, d, e, f)
		a = m.M
		b = m.StepsLeft
	} else {
		z = 117
		*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(z)
		m.StepsLeft = b - 1
		A = Fn8749(m, l0, c+14, 0, 1)
		a = m.M
		b = m.StepsLeft
	}
	k = 30
	B = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>11)&k)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(B)
	i = c + 14
	j = 0
	g = 1
	m.StepsLeft = b - 1
	C = Fn8749(m, l0, i, j, g)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>7)&k)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(D)
	m.StepsLeft = b - 1
	E = Fn8749(m, l0, i, j, g)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&k)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(F)
	m.StepsLeft = b - 1
	G = Fn8749(m, l0, i, j, g)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1&15<<(uint(g)%32))+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(H)
	m.StepsLeft = b - 1
	I = Fn8749(m, l0, i, j, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn8934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, f, g, o, p, c, q, h, i, x, y, j, k, z, d int32
	var r, l, A, s, t, B, u, C, D, E, n, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e < -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= e {
		goto g
	}
	d = e
h:
	if l2 < 0 {
		goto i
	}
	if d < l2 {
		n = 1
		goto b
	}
	if l2 < d {
		goto j
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(C+l2<<2))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E <= 0 {
		goto e
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	goto a
g:
	if 1073741823 < f {
		goto k
	}
	g = 1
	o = f << (uint(g) % 32)
	p = e + g
	if p < o {
		goto l
	}
	c = p
m:
	if 536870911 < uint32(c) {
		n = g
		goto b
	}
	q = c << 2
	h = 25542640
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == h {
		goto n
	}
	if c == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, i, q)
	a = m.M
	b = m.StepsLeft
	j = y
p:
	if j != 0 {
		k = j
		goto c
	}
	n = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
l:
	c = o
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = z
	goto h
n:
	if c == 0 {
		k = h
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	j = x
	goto p
o:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	k = h
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
j:
	r = d
	l = d << 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = A + l
	t = 4
	B = *(*int32)(unsafe.Add(a, uint32(s-t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	u = r - 1
	if uint32(l2) < uint32(u) {
		r = u
		l = l - t
		goto q
	}
	goto d
	goto d
}
func Fn8935(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, c, G, f, H, g, e, I, p, h, i, J, q, K, L int32
	var r, N, O, j, k, P, s, Q, l, d, t, R, u, v, w, n int32
	var S, x, y, T, z, A, U, B, C, D, E, V int32
	o = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < G {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		goto f
	}
	if e <= 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	k = O
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P == g {
		l = e
		d = j
		goto b
	}
	s = j + 1
	if e != s {
		j = s
		k = k + 4
		goto g
	}
a:
	E = f + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E < V {
		f = E
		goto e
	}
	goto d
b:
	if l <= d {
		goto a
	}
	t = d << 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+R)))
	v = l - 1
	if uint32(d) < uint32(v) {
		goto h
	}
	C = v
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if u == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Q
	d = i
	goto b
f:
	if e <= 0 {
		goto a
	}
	p = 0
	h = p
	i = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(J+h)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto j
	}
	r = i + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < N {
		h = h + 4
		i = r
		goto k
	}
	goto a
h:
	w = d
	n = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = S + n
	y = 4
	T = *(*int32)(unsafe.Add(a, uint32(x+y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	z = 1
	A = w + z
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = U - z
	if A < B {
		w = A
		n = n + y
		goto l
	}
	C = B
	goto i
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, p, q, r, s, t, c, u, v, w int32
	var x, y, z, A, B, d, C, e, D, E, F, G, H, I, J, f int32
	var K, L, N, O, P, Q, R, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < h {
		goto a
	}
	if 23 < uint32(l1) {
		goto b
	}
	switch l1 - 5 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+64))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	if g < N {
		goto b
	}
	if g <= Q {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C == 0 {
		goto b
	}
	e = 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(f < F)|base.B2i32(I < f) != 0 {
		goto b
	}
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+172))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+168))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, l2)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(d <= 0)|base.B2i32(A < d) != 0 {
		goto b
	}
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+172))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+140))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+164))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, p, l2)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if base.B2i32(c <= 0)|base.B2i32(s < c) != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, o, G, p, H, q, I, d, h, r, i, s, J, c, K int32
	var e, j, t, k, u, v, w, f, x, y, g, z, l, L, N, A int32
	var O, P, B, Q, C, R, D, n, S, T int32
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863228
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if E&4 == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		o = F - 4
		G = *(*int32)(unsafe.Add(a, uint32(o)))
		p = G - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			q = H - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 25543456
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if I != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862680
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = J + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25543456
		K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
		if K != 2 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+88))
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
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if v != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, v)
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
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if f == w {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if x != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, x)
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
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == y {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if z != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, z)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l)))
		N = *(*int32)(unsafe.Add(a, uint32(L)+4))
		m.StepsLeft = b - 1
		m.T0[N].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if O&4 == A {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		B = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(B)))
		C = Q - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			D = R - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862964
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(n)))
		T = *(*int32)(unsafe.Add(a, uint32(S)+4))
		m.StepsLeft = b - 1
		m.T0[T].(func(*base.Module, int32))(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return l0
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, f, g, h, t, c, u, v, w, x, i, y int32
	var d, j, z, A, B, k, l, n, C, o, D, E, F, G, H, I int32
	var J, K, L int32
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8980(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	if l2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&1 == 0 {
		goto d
	}
	c = e
e:
	if c&2 == 0 {
		goto f
	}
	d = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d&1 == 0 {
		goto h
	}
	o = d
i:
	if o&2 == 0 {
		goto j
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+228))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, J-j-2440587, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&20 == 4 {
		goto k
	}
	g = -12
l:
	h = g&f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		goto a
	}
	c = h
	goto e
k:
	g = -10
	goto l
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	i = x | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		goto a
	}
	d = i
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+124))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if k&20 == 4 {
		goto m
	}
	l = -12
n:
	n = l&k | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(n)
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto a
	}
	o = n
	goto i
m:
	l = -10
	goto n
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < F {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	H = G | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto a
	}
	goto b
	goto b
}
func Fn9167(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, X, F, G, H, q, I, x, c, Y, r, s, Z, aa, ab float64
	var ac, h, ad, t, u, ae, af, ag, ah, i, J, K, L, k, ai, aj float64
	var ak, al, v, f, g, d, y, e, N, O, am, an, P, Q, z, w float64
	var R, S, T, U float64
	var ao, l, A, ap, aq, n, B, ar, as, o, C, at, j, p, V int32
	var W int64
	D = *(*float64)(unsafe.Add(b, uint32(l1)+16))
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(D)&9223372036854775807) {
		goto g
	}
	U = D
h:
	m.StepsLeft = a
	return U
g:
	E = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		goto i
	}
	G = E
j:
	H = base.F64_mul(base.F64_add(G, float64(-2.4478915e+06)), float64(0.017202791632524146))
	q = float64(6.283185307179586)
	I = base.F64_add(base.F64_add(base.F64_sub(H, base.F64_mul(base.F64_floor(base.F64_div(H, q)), q)), float64(4.87650757829735)), float64(-4.935239984568769))
	x = base.F64_sub(I, base.F64_mul(base.F64_floor(base.F64_div(I, q)), q))
	*(*float64)(unsafe.Add(b, uint32(l1)+24)) = x
	c = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = m.G0
	l = ao - 16
	m.G0 = l
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto l
	}
	if 2146435072 <= uint32(A) {
		h = base.F64_sub(c, c)
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn1572(m, c, l)
	b = m.M
	a = m.StepsLeft
	r = *(*float64)(unsafe.Add(b, uint32(l)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l)))
	switch ap&3 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = a - 1
	Z = Fn1571(m, s, r)
	b = m.M
	a = m.StepsLeft
	h = Z
a:
	m.G0 = l + 16
	aq = m.G0
	n = aq - 16
	m.G0 = n
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto p
	}
	if 2146435072 <= uint32(B) {
		goto q
	}
	m.StepsLeft = a - 1
	ar = Fn1572(m, c, n)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(n)+8))
	u = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ar&3 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = a - 1
	ae = Fn1573(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	i = ae
b:
	m.G0 = n + 16
	J = float64(0.016713)
	K = base.F64_sub(base.F64_sub(c, base.F64_mul(i, J)), x)
	L = base.F64_sub(c, base.F64_div(K, base.F64_sub(float64(1), base.F64_mul(h, J))))
	if base.F64_gt(base.F64_abs(K), float64(1e-05)) != 0 {
		c = L
		goto k
	}
	k = base.F64_mul(L, float64(0.5))
	as = m.G0
	o = as - 16
	m.G0 = o
	C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(C) <= 1072243195 {
		goto u
	}
	if 2146435072 <= uint32(C) {
		goto v
	}
	m.StepsLeft = a - 1
	at = Fn1572(m, k, o)
	b = m.M
	a = m.StepsLeft
	aj = *(*float64)(unsafe.Add(b, uint32(o)))
	ak = *(*float64)(unsafe.Add(b, uint32(o)+8))
	m.StepsLeft = a - 1
	al = Fn1582(m, aj, ak, at&1)
	b = m.M
	a = m.StepsLeft
	v = al
d:
	m.G0 = o + 16
	f = base.F64_mul(v, float64(1.016855026112798))
	W = base.I64_reinterpret_f64(f)
	j = base.I32_wrap_i64(int64(uint64(W)>>32)) & 2147483647
	if 1141899264 <= uint32(j) {
		goto w
	}
	if uint32(j) <= 1071382527 {
		goto x
	}
	g = base.F64_abs(f)
	if uint32(j) <= 1072889855 {
		goto y
	}
	if uint32(j) <= 1073971199 {
		goto z
	}
	d = base.F64_div(float64(-1), g)
	p = 3
c:
	y = base.F64_mul(d, d)
	e = base.F64_mul(y, y)
	N = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	O = base.F64_mul(y, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(j) <= 1071382527 {
		goto A
	}
	V = p << 3
	am = *(*float64)(unsafe.Add(b, uint32(V)+uint32(_consts[97])))
	an = *(*float64)(unsafe.Add(b, uint32(V)+uint32(_consts[98])))
	P = base.F64_sub(am, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(N, O)), an), d))
	if W < 0 {
		goto B
	}
	Q = P
C:
	z = Q
e:
	w = z
f:
	R = base.F64_add(base.F64_add(w, w), float64(4.935239984568769))
	S = float64(6.283185307179586)
	T = base.F64_sub(R, base.F64_mul(base.F64_floor(base.F64_div(R, S)), S))
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = T
	U = T
	goto h
i:
	X = *(*float64)(unsafe.Add(b, uint32(l1)))
	F = base.F64_div(base.F64_add(X, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(b, uint32(l1)+8)) = F
	G = F
	goto j
l:
	if uint32(A) < 1044816030 {
		h = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn1571(m, c, float64(0))
	b = m.M
	a = m.StepsLeft
	h = Y
	goto a
o:
	m.StepsLeft = a - 1
	ac = Fn1573(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	h = ac
	goto a
n:
	m.StepsLeft = a - 1
	ab = Fn1571(m, s, r)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(ab)
	goto a
m:
	m.StepsLeft = a - 1
	aa = Fn1573(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(aa)
	goto a
p:
	if uint32(B) < 1045430272 {
		i = c
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn1573(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	i = ad
	goto b
q:
	i = base.F64_sub(c, c)
	goto b
t:
	m.StepsLeft = a - 1
	ah = Fn1571(m, u, t)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(ah)
	goto b
s:
	m.StepsLeft = a - 1
	ag = Fn1573(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(ag)
	goto b
r:
	m.StepsLeft = a - 1
	af = Fn1571(m, u, t)
	b = m.M
	a = m.StepsLeft
	i = af
	goto b
u:
	if uint32(C) < 1044381696 {
		v = k
		goto d
	}
	m.StepsLeft = a - 1
	ai = Fn1582(m, k, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	v = ai
	goto d
v:
	v = base.F64_sub(k, k)
	goto d
w:
	if base.F64_ne(f, f) != 0 {
		z = f
		goto e
	}
	w = base.F64_copysign(float64(1.5707963267948966), f)
	goto f
x:
	if 1044381696 <= uint32(j) {
		d = f
		p = -1
		goto c
	}
	z = f
	goto e
y:
	if !(uint32(j) <= 1072037887) {
		d = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		p = 1
		goto c
	}
	d = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	p = 0
	goto c
z:
	d = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	p = 2
	goto c
A:
	w = base.F64_sub(d, base.F64_mul(d, base.F64_add(N, O)))
	goto f
B:
	Q = base.F64_neg(P)
	goto C
}
func Fn9182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, g, z, A, h, B, i, j, k, l, C, d, D, E, n int32
	var F, G, o, p, H, e, I, J, K, q, L, r, s, t, u, N int32
	var v, O, P, w, Q, R, S, x, T, U, V, c int32
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < y {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&1 == 0 {
		goto c
	}
	d = g
d:
	if d&2 == 0 {
		goto e
	}
	e = d
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 12 {
		c = 8576855
		goto a
	}
	if e&1 == 0 {
		goto g
	}
	v = e
h:
	if v&2 == 0 {
		goto i
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[99])))
	c = V
a:
	m.StepsLeft = b
	return c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+124))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < B {
		c = h
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&20 == 4 {
		goto j
	}
	j = -12
k:
	k = j&i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < C {
		c = l
		goto a
	}
	d = k
	goto d
j:
	j = -10
	goto k
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < F {
		c = n
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	o = G | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(o)
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < H {
		c = p
		goto a
	}
	e = o
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+124))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < L {
		c = q
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if r&20 == 4 {
		goto l
	}
	s = -12
m:
	t = s&r | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < N {
		c = u
		goto a
	}
	v = t
	goto h
l:
	s = -10
	goto m
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+128))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < Q {
		c = w
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	S = R | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(S)
	x = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x < T {
		c = x
		goto a
	}
	goto b
	goto b
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, d, u, n, i, j, v, w, x, o, y, e, c, g, z int32
	var p, A, B, C, q, D, r, E, s, F, G, H, I, k, l, J int32
	var K, f int32
	_ = A
	h = 0
	t = m.G0
	d = t + -64
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < u {
		f = h
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 4580)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	i = 0
	m.StepsLeft = b - 1
	j = Fn9275(m, n, l0+12, l2, i)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= i {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	o = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < y {
		f = o
		goto a
	}
	e = i
f:
	m.StepsLeft = b - 1
	c = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	k = 0
	if e == k {
		f = k
		goto a
	}
	l = k
c:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	f = l
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = h
	goto a
e:
	e = j
	goto f
g:
	g = 0
	m.StepsLeft = b - 1
	Fn9290(m, d, e, l0+48, g, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(z)
	p = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = 25868144
	m.StepsLeft = b - 1
	A = Fn8750(m, c+16, d, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if B&4 == g {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = C - 4
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = E - 4
	if s == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(F <= 0) {
		H = *(*int32)(unsafe.Add(a, uint32(c)))
		I = *(*int32)(unsafe.Add(a, uint32(H)+4))
		m.StepsLeft = b - 1
		m.T0[I].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
		l = 0
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	l = c
	goto c
}
func Fn9332(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, v, w, c, k, g, d, l, x, n, y, o, z, p, A int32
	var q, r, s, h, B, C, e, i, t, j, D, E int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch u - 3 {
	case 0:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			w = *(*int32)(unsafe.Add(a, uint32(v)+4))
			m.StepsLeft = b - 1
			m.T0[w].(func(*base.Module, int32))(m, f)
			a = m.M
			b = m.StepsLeft
		}
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if c == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(c-4)))
			if k != 0 {
				g = k * 96
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					d = c + g
					l = d - 96
					*(*int32)(unsafe.Add(a, uint32(l))) = 25872580
					m.StepsLeft = b - 1
					Fn9332(m, l)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(d-68))) = 25837860
					x = int32(*(*uint8)(unsafe.Add(a, uint32(d+-64))))
					if x&4 == 0 {
					} else {
						n = d - 52
						y = *(*int32)(unsafe.Add(a, uint32(n)))
						o = y - 4
						z = *(*int32)(unsafe.Add(a, uint32(o)))
						p = z - 1
						*(*int32)(unsafe.Add(a, uint32(o))) = p
						if p != 0 {
						} else {
							A = *(*int32)(unsafe.Add(a, uint32(n)))
							q = A - 4
							if q == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, q)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					r = g - 96
					if r != 0 {
						g = r
						continue
					}
					break
					break
				}
			} else {
			}
			s = c - 8
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	default:
	case 3:
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h == 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(h)))
			C = *(*int32)(unsafe.Add(a, uint32(B)+4))
			m.StepsLeft = b - 1
			m.T0[C].(func(*base.Module, int32))(m, h)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		t = 0
		if base.B2i32(i == t)|base.B2i32(i == 25542640) == t {
			m.StepsLeft = b - 1
			Fn1062(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		E = *(*int32)(unsafe.Add(a, uint32(D)+4))
		m.StepsLeft = b - 1
		m.T0[E].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b
	return
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.M
	var D, h, i, E, j, F, c, k, a, d, l, n, G, o, p, q int32
	var r, H, I, e, s, J, K, t, L, u, N, v, w int32
	var x, y, z, A, B, C, f, O, g int64
	D = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < D {
		g = 0
		goto a
	}
	if 12 <= uint32(l2) {
		goto c
	}
	a = l1
	d = l2
d:
	x = base.I64_extend_i32_s(a) - 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+244))
	n = base.B2i32(l <= a)
	*(*uint8)(unsafe.Add(b, uint32(l0)+248)) = uint8(n)
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+249)))
	if G != 0 {
		goto e
	}
	p = n
f:
	q = a & 3
	r = 0
	if r < a {
		goto g
	}
	y = base.I64_extend_i32_s(int32(uint32(r-a)>>2) ^ -1)
h:
	z = y + x*365 + 1721423
	if p == 0 {
		goto i
	}
	if q != 0 {
		e = 0
		goto b
	}
	H = base.I32_rem_s(a, int32(100))
	if H != 0 {
		e = 1
		goto b
	}
	I = base.I32_rem_s(a, int32(400))
	e = base.B2i32(I == 0)
b:
	if 0 < a {
		goto j
	}
	t = 0 - a
	L = base.I32_div_u_s(t, int32(100))
	u = -1
	N = base.I32_div_u_s(t, int32(400))
	A = base.I64_extend_i32_s(L ^ u)
	B = base.I64_extend_i32_s(N ^ u)
k:
	C = 32
	v = e
	f = z + ((B-A)<<(uint(C)%64)+8589934592)>>(uint(C)%64)
l:
	if d == 0 {
		g = f
		goto a
	}
	if v != 0 {
		goto m
	}
	w = 25873472
n:
	O = int64(*(*int16)(unsafe.Add(b, uint32(d<<1+w))))
	g = f + O
a:
	return g
o:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	return 0
c:
	h = 0
	i = 12
	E = base.I32_div_u_s(l2, i)
	j = -1
	F = base.I32_div_u_s(l2^j, i)
	if h <= l2 {
		goto p
	}
	c = F ^ j
q:
	k = l1 + c
	if base.B2i32(l1 < h) != base.B2i32(k < c) {
		goto o
	}
	a = k
	d = c*-12 + l2
	goto d
p:
	c = E
	goto q
e:
	o = base.B2i32(a < l)
	*(*uint8)(unsafe.Add(b, uint32(l0)+248)) = uint8(o)
	p = o
	goto f
g:
	y = int64(uint64(x)>>2) & 1073741823
	goto h
i:
	v = base.B2i32(q == 0)
	f = z
	goto l
j:
	s = a - 1
	J = base.I32_div_u_s(s, int32(100))
	K = base.I32_div_u_s(s, int32(400))
	A = base.I64_extend_i32_u(J)
	B = base.I64_extend_i32_u(K)
	goto k
m:
	w = 25873440
	goto n
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, f, c, v, w, x, h, i, e, y, z, A, j int32
	var B, C, D, d, k int32
	var g, l, n, E, F, o, G, H, p, I, q int64
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+236))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	f = l1 - u
	g = base.I64_extend_i32_s(f)
	l = g * 30
	n = 10631
	E = base.I64_div_u_s(l+10646, n)
	F = base.I64_div_u_s(-10647-l, n)
	if -354 <= f {
		goto b
	}
	o = F ^ -1
c:
	c = base.I32_wrap_i64(o)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+228))
	m.StepsLeft = b - 1
	G = m.T0[w].(func(*base.Module, int32, int32, int32) int64)(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto a
	}
	h = 11
	i = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_s(f-29)-G), float64(29.5))))
	if h <= i {
		goto d
	}
	e = i
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+232))
	m.StepsLeft = b - 1
	H = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, c, e, l2)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto a
	}
	p = g - H
	if uint64(p-2147483647) <= 18446744069414584319 {
		goto f
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+232))
	m.StepsLeft = b - 1
	I = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, c, j, l2)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < D {
		goto a
	}
	q = g - I
	if uint64(q-2147483647) <= 18446744069414584319 {
		goto g
	}
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	k = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_wrap_i64(p) + d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(q) + d
a:
	m.StepsLeft = b
	return
b:
	o = E
	goto c
d:
	e = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
}
func Fn9497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, O, o, p, P, Q, q, d, h, i, l, r, R, c, S int32
	var g, T, s, t, U, V, u, e, j, k, n, v, W, w, X, x int32
	var Y, Z, aa, y, z, A, B, ab, C, ac, ad, D, ae, af, E, ag int32
	var F, ah, ai, aj, G, H, I, J, ak, K, al, am, L, an, ao int32
	N = m.G0
	f = N - 144
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == 1 {
		goto c
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 0 {
		goto e
	}
	d = 40
f:
	h = d << 1
	if 41 <= d {
		goto g
	}
	E = 0
	if h == E {
		J = E
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != 0 {
		goto i
	}
	F = l1 + 4
j:
	H = l0 + 4
	I = F
k:
	if h != 0 {
		goto l
	}
m:
	J = base.B2i32(40 < d)
h:
	if d != 0 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ao
a:
	m.G0 = f + 144
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 25542640 {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p != 25542640 {
		goto r
	}
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	goto d
p:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto s
e:
	d = Q
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto u
	}
	G = l1 + 4
v:
	H = i
	I = G
	goto k
g:
	m.StepsLeft = b - 1
	i = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto w
	}
	r = 0
x:
	if r != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 20
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(R)
	c = f + 12
	S = m.G0
	g = S - 144
	m.G0 = g
	if l0 == c {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 1 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 0 {
		goto A
	}
	e = 40
B:
	j = e << 1
	if 41 <= e {
		goto C
	}
	w = 0
	if j == w {
		B = w
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto E
	}
	x = f + 16
F:
	z = l0 + 4
	A = x
G:
	if j != 0 {
		goto H
	}
I:
	B = base.B2i32(40 < e)
D:
	if e != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = af
b:
	m.G0 = g + 144
	goto a
w:
	r = i
	goto x
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 25542640 {
		goto L
	}
M:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t != 25542640 {
		goto N
	}
O:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	goto z
L:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto O
A:
	e = V
	goto B
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = n
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa != 0 {
		goto Q
	}
	y = f + 16
R:
	z = k
	A = y
	goto G
C:
	m.StepsLeft = b - 1
	k = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto S
	}
	v = 0
T:
	if v != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = 20
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(W)
	m.StepsLeft = b - 1
	Fn9497(m, l0, g+12)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	v = k
	goto T
E:
	x = X
	goto F
Q:
	y = Z
	goto R
H:
	base.MemoryCopy(m, z, A, j)
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B != 0 {
		goto U
	}
	C = l0 + 84
V:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 0 {
		goto W
	}
	D = f + 96
X:
	base.MemoryCopy(m, C, D, e)
	goto K
U:
	C = ab
	goto V
W:
	D = ac
	goto X
i:
	F = ag
	goto j
u:
	G = ai
	goto v
l:
	base.MemoryCopy(m, H, I, h)
	goto m
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if J != 0 {
		goto Y
	}
	K = l0 + 84
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if am != 0 {
		goto aa
	}
	L = l1 + 84
ab:
	base.MemoryCopy(m, K, L, d)
	goto o
Y:
	K = ak
	goto Z
aa:
	L = al
	goto ab
}
func Fn9537(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, h, f, z, p, A, i, B, C, q, j, D, c, g, e int32
	var r, k, l, s, E, t, u, F, n, v, G, H, w, x, I int32
	var J, o, K int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 0 {
		c = d
		goto a
	}
	if l1+d < 16 {
		w = d
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = b - 1
	f = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	p = 0
	if base.B2i32(z&3 == p)|base.B2i32(h == p) != 0 {
		goto c
	}
	base.MemoryFill(m, f, int32(0), h)
c:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	if d <= 0 {
		c = d
		goto a
	}
	i = 0
	o = J
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = base.I32_wrap_i64(o) & 15
	*(*uint8)(unsafe.Add(a, uint32(B+i))) = uint8(C)
	q = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < j {
		i = q
		o = int64(uint64(o) >> 4)
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 1 {
		w = j
		goto b
	}
	c = j
a:
	g = l1 + c
	if g != 0 {
		goto e
	}
	n = c
f:
	if n != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = H
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1 + x
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I - l1
	m.StepsLeft = b
	return
b:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = K << (uint(base.I64_extend_i32_u(l1<<2)) % 64)
	x = w
	goto k
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e < g {
		goto l
	}
	u = c
m:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(F)
	n = u
	goto f
l:
	r = g << 1
	m.StepsLeft = b - 1
	k = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto n
	}
o:
	s = g - e
	if s != 0 {
		goto p
	}
q:
	if l != 25542640 {
		goto r
	}
	t = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	u = t
	goto m
n:
	base.MemoryCopy(m, k, l, e)
	goto o
p:
	base.MemoryFill(m, e+k, int32(0), s)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = E
	goto s
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryCopy(m, v+l1, v, n)
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryFill(m, G, int32(0), l1)
	goto j
}
func Fn9673(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, l, f, u, g, b, n, d, o, h, p, v, i, j, w int32
	var x, q, r, k, y, c, s int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 32 <= uint32(e) {
		goto e
	}
	s = 0
f:
	return s
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = base.I32_extend16_s(e)
	if l < 0 {
		goto g
	}
	f = l >> 5
h:
	if f == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto j
	}
	g = u
k:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b&63488 == 55296 {
		goto l
	}
	if 55295 < uint32(b) {
		goto b
	}
	i = b
	j = int32(uint32(b)>>4)&4094 + 25701952
c:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<3+i&31<<1)+uint32(_consts[100]))))
	q = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[101])))
	r = q & 1023
	k = q & 4095
	if uint32(k) < 1024 {
		c = r
		goto a
	}
	if uint32(k) < 2048 {
		goto m
	}
	if uint32(k) < 3072 {
		goto n
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[102]))))
	c = y
a:
	s = base.B2i32(c != 19)
	goto f
o:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[103]))))
	i = d
	j = int32(uint32(d)>>4)&126 + v<<1 + 25701952
	goto c
d:
	i = h
	j = int32(uint32(h)>>4)&4094 + p<<1 + 25701952
	goto c
g:
	f = t
	goto h
i:
	h = 65535
	p = 0
	goto d
b:
	if uint32(b) < 56320 {
		goto p
	}
	o = 0
q:
	h = b
	p = o
	goto d
j:
	g = l0 + 6
	goto k
l:
	if b&1024|base.B2i32(f == 1) != 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if n&64512 != 56320 {
		goto b
	}
	d = b<<10 + n - 56613888
	if uint32(d) <= 1114111 {
		goto o
	}
	c = -1
	goto a
p:
	o = 320
	goto q
m:
	c = 0
	goto a
n:
	c = 1
	goto a
}
func Fn9681(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var X, aY, C, c, aZ, d, a0, Y, k, s, D, h, Z, E, t, aa int32
	var ab, ac, ad, F, a1, a2, a3, ae, af, ag, G, ah, e, ai, aj, ak int32
	var al, H, am, an, ao, ap, I, aq, ar, as, at, au, J, l, av, u int32
	var a4, a5, aw, K, ax, n, i, v, ay, a6, az, aA, o, aB, aC, aD int32
	var j, L, N, O, w, aE, a7, aF, a8, a9, ba, x, aG, aH, aI, f int32
	var p, aJ, bb, y, bc, bd, aK, be, bf, bg, g, P, z, aL, Q, q int32
	var aM, R, aN, A, bh, aO, aP, aQ, S, aR, T, aS, r, aT, aU, U int32
	var V, aV, B, bi, aW, W, aX, bj, bk int32
	_ = a0
	X = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if X&1 != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	C = base.I32_extend16_s(X)
	if C&2 != 0 {
		goto p
	}
	c = aY
q:
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if C < 0 {
		goto r
	}
	d = C >> 5
s:
	a0 = 25885920
	Y = 12
	if base.B2i32(c == 0)|base.B2i32(d < -1) != 0 {
		goto a
	}
	if d&Y < 0 {
		goto t
	}
	e = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	if base.B2i32(e&-2048 == 55296)|1 == 0 {
		goto u
	}
	o = 24
	if d < 0 {
		goto v
	}
	if d < Y {
		goto a
	}
	aH = d << 1
	if aH == 22 {
		goto a
	}
	aI = c + aH
	f = c
	p = c + o
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = f + 2
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if bb != e {
		goto f
	}
	y = 2
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(f+y))))
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(y)+uint32(_consts[104]))))
	if bc != bd {
		goto f
	}
	aK = y + 2
	if o != aK {
		y = aK
		goto x
	}
	if base.B2i32(e&64512 != 56320)|base.B2i32(c == f) == 0 {
		goto y
	}
z:
	if p == aI {
		g = f
		goto b
	}
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(p-2))))
	if bf&-1024 != 55296 {
		g = f
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if bg&64512 != 56320 {
		g = f
		goto b
	}
f:
	if aJ != aI-o+2 {
		f = aJ
		p = p + 2
		goto w
	}
a:
	g = 0
b:
	z = g
j:
	if z == 0 {
		goto e
	}
	aL = (z - c) >> 1
	if aL < 0 {
		goto e
	}
	Q = aL + 12
	if Q < d {
		goto A
	}
	q = d
B:
	aM = 0
	if aM < q {
		goto C
	}
	R = aM
D:
	if d <= R {
		goto k
	}
	aN = 1
	A = R << (uint(aN) % 32)
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(A+c))))
	if bh != 47 {
		goto F
	}
	aP = A >> 1
	if 0 <= aP {
		aQ = aP
		goto G
	}
k:
	aQ = d
G:
	S = aQ - Q
	aR = d - q
	if S < aR {
		goto H
	}
	T = aR
I:
	aS = 0
	if aS <= S {
		goto J
	}
	r = aS
K:
	if 25 < r {
		goto l
	}
	aT = l0 + 260
	if 0 < r {
		goto L
	}
M:
	if 24 < uint32(r) {
		goto l
	}
	bj = 0
	*(*uint8)(unsafe.Add(b, uint32(aT+r))) = uint8(bj)
l:
	bk = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+284)) = uint8(bk)
e:
	m.StepsLeft = a
	return
p:
	c = l1 + 6
	goto q
r:
	d = aZ
	goto s
g:
	z = P
	goto j
t:
	k = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	if k == 0 {
		P = c
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	D = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	if D|base.B2i32(k&63488 == 55296) == 0 {
		goto N
	}
	if s&65535 == 0 {
		goto a
	}
	h = c
	Z = s
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = h + 2
	if Z&65535 != k {
		goto h
	}
	if D != 0 {
		goto P
	}
	F = E
Q:
	if base.B2i32(k&64512 != 56320)|base.B2i32(c == h) == 0 {
		goto R
	}
S:
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(F-2))))
	if a2&64512 != 55296 {
		g = h
		goto b
	}
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if a3&64512 != 56320 {
		g = h
		goto b
	}
h:
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if ae != 0 {
		h = E
		Z = ae
		goto O
	}
	goto a
T:
	af = c
	ag = s
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag&65535 == 0 {
		goto a
	}
	G = af + 2
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if ah != k {
		af = G
		ag = ah
		goto U
	}
	g = G
	goto b
N:
	if s&65535 != k {
		goto T
	}
	P = c
	goto g
P:
	t = 2
	aa = D
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(h+t))))
	if ab == 0 {
		goto a
	}
	if ab != aa&65535 {
		goto h
	}
	ac = t + 2
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(t)+uint32(_consts[105]))))
	if ad != 0 {
		t = ac
		aa = ad
		goto V
	}
	F = h + ac
	goto Q
R:
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if a1&64512 == 55296 {
		goto h
	}
	goto S
u:
	if d < 0 {
		goto W
	}
	if d == 0 {
		goto a
	}
	v = c
	ay = d << 1
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if e == a6 {
		P = v
		goto g
	}
	az = 2
	aA = ay - az
	if aA != 0 {
		v = v + az
		ay = aA
		goto X
	}
	goto a
W:
	if e&63488 != 55296 {
		goto Y
	}
	an = 0
	if c == an {
		i = an
		goto c
	}
	ao = 0
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ap == ao {
		i = ao
		goto c
	}
	I = c + 2
	if ap == e {
		goto Z
	}
	as = 0
	at = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if at == as {
		i = as
		goto c
	}
	au = at
	J = e & 56320
aa:
	l = c
	av = au
	u = I
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if av != e {
		goto m
	}
	if J == 55296 {
		goto ac
	}
	if J != 56320 {
		i = u
		goto c
	}
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if a4&64512 == 55296 {
		goto m
	}
	i = u
c:
	z = i
	goto j
d:
	i = n
	goto c
Y:
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ai == e {
		n = c
		goto d
	}
	aj = c
	ak = ai
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 0
	if ak == al {
		i = al
		goto c
	}
	H = aj + 2
	am = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	if am != e {
		aj = H
		ak = am
		goto ad
	}
	n = H
	goto d
Z:
	aq = 55296
	if e&56320 != aq {
		n = c
		goto d
	}
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if ar&64512 == 56320 {
		au = ar
		J = aq
		goto aa
	}
	n = c
	goto d
ae:
	i = 0
	goto c
n:
	ax = 2
	if K != 0 {
		l = l + ax
		av = K
		u = u + ax
		goto ab
	}
	goto ae
ac:
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	if aw&64512 == 56320 {
		K = aw
		goto n
	}
	n = l + 2
	goto d
m:
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	K = a5
	goto n
v:
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aB == 0 {
		goto a
	}
	aC = c + o
	aD = aB
	j = c
	L = c + 2
	N = aC
	O = aC - 2
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD&65535 != e {
		goto i
	}
	w = 2
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(j+w))))
	if aE == 0 {
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(w)+uint32(_consts[104]))))
	if aE != a7 {
		goto i
	}
	aF = w + 2
	if o != aF {
		w = aF
		goto ag
	}
	if base.B2i32(c == j)|base.B2i32(e&64512 != 56320) == 0 {
		goto ah
	}
ai:
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	if a9&64512 != 55296 {
		g = j
		goto b
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if ba&64512 != 56320 {
		g = j
		goto b
	}
i:
	x = 2
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if aG != 0 {
		aD = aG
		j = j + x
		L = L + x
		N = N + x
		O = O + x
		goto af
	}
	goto a
ah:
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(j-2))))
	if a8&64512 == 55296 {
		goto i
	}
	goto ai
y:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if be&64512 == 55296 {
		goto f
	}
	goto z
A:
	q = Q
	goto B
C:
	R = q
	goto D
F:
	aO = A + 2
	if d<<(uint(aN)%32) != aO {
		A = aO
		goto E
	}
	goto k
H:
	T = S
	goto I
J:
	r = T
	goto K
L:
	aU = 1
	U = aT
	V = c + q<<(uint(aU)%32)
	aV = T + aU
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(V))))
	if uint32(B) <= 127 {
		goto ak
	}
o:
	aW = 0
al:
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(aW)
	W = 1
	aX = aV - W
	if W < aX {
		U = U + W
		V = V + 2
		aV = aX
		goto aj
	}
	goto M
ak:
	bi = *(*int32)(unsafe.Add(b, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[106])))
	if int32(uint32(bi)>>(uint(B)%32))&1 != 0 {
		aW = B
		goto al
	}
	goto o
	goto o
}
func Fn9736(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, b, C, n, o, d, i, p, j, q, D, r, s, E, k int32
	var l, F, t, G, H, u, v, g, I, J, K, w, h, x, y, z int32
	var A, e int32
	var L, N int64
	f = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < f {
		goto c
	}
	o = n >> 5
d:
	if o == 0 {
		e = f
		goto a
	}
	d = 0
	i = f
	p = f
	j = f
	q = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == 0 {
		goto f
	}
	switch j {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	Fn9733(m, b+32, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < I {
		e = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = 0
	y = 5
	if base.B2i32(x <= h)|base.B2i32(uint32(h+y) < uint32(y)) == x {
		goto i
	}
	if 0 <= w {
		d = w
		i = g
		p = h
		j = J
		q = K
		goto e
	}
	e = g
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	o = C
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto j
	}
	s = r >> 5
k:
	if 0 < s {
		goto b
	}
	e = i
	goto a
j:
	s = D
	goto k
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u < 0 {
		goto l
	}
	v = u >> 5
m:
	if v <= d {
		e = i
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto n
	}
	l = k >> 5
o:
	if base.B2i32(uint32(l) <= uint32(d))|base.B2i32(d != l-1) != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto p
	}
	t = F
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+t))))
	if G != 39 {
		goto b
	}
	e = 0
	goto a
n:
	l = E
	goto o
p:
	t = l0 + 6
	goto q
l:
	v = H
	goto m
i:
	z = h + 15
	A = 0
	if base.B2i32(9 < uint32(z))|base.B2i32(int32(1)<<(uint(z)%32)&993 == A) == A {
		goto r
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = 1
	goto a
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var F, g, ab, n, G, ac, H, ad, I, ae, af, ag, e, h, ah, o int32
	var i, ai, p, J, q, K, aj, L, j, N, ak, c, b, al, r, k int32
	var O, l, am, P, Q, an, s, ao, t, u, d, R, v, S, ap, T int32
	var U, aq, ar, w, V, x, W, as, X, y, z, at, A, B, au, C int32
	var Y, D, Z, av, aa, E, aw, ax int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if n < 0 {
		goto i
	}
	G = n >> 5
j:
	if uint32(G) <= uint32(F) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n&2 != 0 {
		goto k
	}
	H = ac
l:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+H))))
	if ad != 42 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+48)))
	if ae == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = l1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+48)) = uint8(ag)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if o < 0 {
		goto n
	}
	i = o >> 5
o:
	if e == i {
		j = 2
		goto d
	}
	if uint32(i) <= uint32(e) {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto p
	}
	p = ai
q:
	J = p + e<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if q&63488 != 55296 {
		goto a
	}
	if q&1024 == 0 {
		goto r
	}
	if e <= 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if base.B2i32(L&64512 != 55296)|base.B2i32(uint32(q+L<<10-56613888) <= 65535) != 0 {
		goto a
	}
	j = 2
d:
	N = j + e
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(ak)+152)) = N
	c = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if r < 0 {
		goto s
	}
	k = r >> 5
t:
	if c == k {
		goto u
	}
	if uint32(k) <= uint32(c) {
		goto b
	}
	O = c << 1
	l = b + 6
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = r & 2
	if P != 0 {
		goto v
	}
	Q = am
w:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(O+Q))))
	if an == 39 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P != 0 {
		goto y
	}
	C = au
z:
	Y = C + O
	D = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if D&63488 != 55296 {
		goto b
	}
	if D&1024 == 0 {
		goto A
	}
	if c <= 0 {
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y-2))))
	if base.B2i32(aa&64512 != 55296)|base.B2i32(uint32(D+aa<<10-56613888) <= 65535) != 0 {
		goto b
	}
	E = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = E + c
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(aw)+156)) = ax
f:
	m.StepsLeft = f
	return
i:
	G = ab
	goto j
k:
	H = g + 6
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65798
	m.StepsLeft = f
	return
n:
	i = ah
	goto o
a:
	j = 1
	goto d
p:
	p = h + 6
	goto q
r:
	K = e + 1
	if K == i {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p+K<<1))))
	if aj&64512 != 56320 {
		goto a
	}
	j = 2
	goto d
s:
	k = al
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65799
	goto e
b:
	E = 1
	goto g
v:
	Q = l
	goto w
x:
	s = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if t < 0 {
		goto B
	}
	u = t >> 5
C:
	if u != s {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65799
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = d + 1
	goto e
B:
	u = ao
	goto C
D:
	d = s
	R = t
	v = u
G:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(v) <= uint32(d) {
		goto c
	}
	S = d << 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = R & 2
	if T != 0 {
		goto H
	}
	U = ap
I:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(S+U))))
	if aq == 39 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T != 0 {
		goto J
	}
	w = ar
K:
	V = S + w
	x = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if x&63488 != 55296 {
		goto c
	}
	if x&1024 == 0 {
		goto L
	}
	if d <= 0 {
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if base.B2i32(X&64512 != 55296)|base.B2i32(uint32(x+X<<10-56613888) <= 65535) != 0 {
		goto c
	}
	y = 2
h:
	z = y + d
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = z
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if A < 0 {
		goto M
	}
	B = A >> 5
N:
	if z != B {
		d = z
		R = A
		v = B
		goto G
	}
	goto E
c:
	y = 1
	goto h
H:
	U = l
	goto I
J:
	w = l
	goto K
L:
	W = d + 1
	if W == v {
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(w+W<<1))))
	if as&64512 != 56320 {
		goto c
	}
	y = 2
	goto h
M:
	B = at
	goto N
y:
	C = l
	goto z
A:
	Z = c + 1
	if Z == k {
		goto b
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C+Z<<1))))
	if av&64512 != 56320 {
		goto b
	}
	E = 2
	goto g
}
func Fn9887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, F, i, G, H, ay, j, I, az, k, J, aA, K, aB, aC int32
	var L, aD, N, aE, O, e, P, Q, R, l, aF, d, n, S, T, U int32
	var o, V, W, aG, p, X, aH, q, Y, aI, Z, aJ, r, aa, aK, ab int32
	var ac, ad, s, ae, af, aL, f, c, t, u, v, ag, w, ah, ai, x int32
	var aj, ak, aM, y, al, aN, z, am, aO, an, A, ao, ap, aq, B, ar int32
	var as, aP, C, at, aQ, D, au, aR, av, aS, E, aw, aT, ax int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if base.B2i32(h == g)|base.B2i32(h == 25542640) == g {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if 0 < F {
		i = 0
		G = F
		H = g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ay = *(*int32)(unsafe.Add(a, uint32(l0)+184))
			j = *(*int32)(unsafe.Add(a, uint32(ay+i)))
			I = 0
			if base.B2i32(j == I)|base.B2i32(j == 25542640) == I {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
				az = *(*int32)(unsafe.Add(a, uint32(l0)+180))
				k = az
			} else {
				k = G
			}
			J = H + 1
			if J < k {
				i = i + 4
				G = k
				H = J
				continue
			}
			break
			break
		}
	} else {
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aA == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		if K == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, K)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if aB&4 == 0 {
	} else {
		aC = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		L = aC - 4
		aD = *(*int32)(unsafe.Add(a, uint32(L)))
		N = aD - 1
		*(*int32)(unsafe.Add(a, uint32(L))) = N
		if N != 0 {
		} else {
			aE = *(*int32)(unsafe.Add(a, uint32(l0)+128))
			O = aE - 4
			if O == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	e = l0 + 56
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if P < Q {
		R = Q
		l = P
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
			d = *(*int32)(unsafe.Add(a, uint32(aF+l<<2)))
			if d != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(d)+60))
				S = 0
				if base.B2i32(n == S)|base.B2i32(n == 25542640) == S {
					m.StepsLeft = b - 1
					Fn1062(m, n)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				T = *(*int32)(unsafe.Add(a, uint32(d)+12))
				if 0 < T {
					U = 0
					o = U
					V = T
					W = U
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
						p = *(*int32)(unsafe.Add(a, uint32(aG+o)))
						X = 0
						if base.B2i32(p == X)|base.B2i32(p == 25542640) == X {
							m.StepsLeft = b - 1
							Fn1062(m, p)
							a = m.M
							b = m.StepsLeft
							aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
							q = aH
						} else {
							q = V
						}
						Y = W + 1
						if Y < q {
							o = o + 4
							V = q
							W = Y
							continue
						}
						break
						break
					}
				} else {
				}
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
				if aI == 0 {
				} else {
					Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
					if Z == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, Z)
						a = m.M
						b = m.StepsLeft
					}
				}
				if d != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aJ = *(*int32)(unsafe.Add(a, uint32(e)))
				r = aJ
			} else {
				r = R
			}
			aa = l + 1
			if aa < r {
				R = r
				l = aa
				continue
			}
			break
			break
		}
	} else {
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aK == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if ab == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ab)
			a = m.M
			b = m.StepsLeft
		}
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < ac {
		ad = 0
		s = ad
		ae = ac
		af = ad
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(aL+s)))
			if f != 0 {
				c = f + 8
				t = 0
				u = *(*int32)(unsafe.Add(a, uint32(c)+140))
				if base.B2i32(u == t)|base.B2i32(u == 25542640) == t {
					m.StepsLeft = b - 1
					Fn1062(m, u)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+136))
				ag = 0
				if base.B2i32(v == ag)|base.B2i32(v == 25542640) == ag {
					m.StepsLeft = b - 1
					Fn1062(m, v)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				w = *(*int32)(unsafe.Add(a, uint32(c)+124))
				ah = 0
				if base.B2i32(w == ah)|base.B2i32(w == 25542640) == ah {
					m.StepsLeft = b - 1
					Fn1062(m, w)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				ai = *(*int32)(unsafe.Add(a, uint32(c)+76))
				if 0 < ai {
					x = 0
					aj = ai
					ak = t
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aM = *(*int32)(unsafe.Add(a, uint32(c)+80))
						y = *(*int32)(unsafe.Add(a, uint32(aM+x)))
						al = 0
						if base.B2i32(y == al)|base.B2i32(y == 25542640) == al {
							m.StepsLeft = b - 1
							Fn1062(m, y)
							a = m.M
							b = m.StepsLeft
							aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
							z = aN
						} else {
							z = aj
						}
						am = ak + 1
						if am < z {
							x = x + 4
							aj = z
							ak = am
							continue
						}
						break
						break
					}
				} else {
				}
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
				if aO == 0 {
				} else {
					an = *(*int32)(unsafe.Add(a, uint32(c)+80))
					if an == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, an)
						a = m.M
						b = m.StepsLeft
					}
				}
				A = *(*int32)(unsafe.Add(a, uint32(c)+60))
				ao = 0
				if base.B2i32(A == ao)|base.B2i32(A == 25542640) == ao {
					m.StepsLeft = b - 1
					Fn1062(m, A)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if 0 < ap {
					aq = 0
					B = aq
					ar = ap
					as = aq
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
						C = *(*int32)(unsafe.Add(a, uint32(aP+B)))
						at = 0
						if base.B2i32(C == at)|base.B2i32(C == 25542640) == at {
							m.StepsLeft = b - 1
							Fn1062(m, C)
							a = m.M
							b = m.StepsLeft
							aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
							D = aQ
						} else {
							D = ar
						}
						au = as + 1
						if au < D {
							B = B + 4
							ar = D
							as = au
							continue
						}
						break
						break
					}
				} else {
				}
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
				if aR == 0 {
				} else {
					av = *(*int32)(unsafe.Add(a, uint32(c)+16))
					if av == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, av)
						a = m.M
						b = m.StepsLeft
					}
				}
				if f != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				E = aS
			} else {
				E = ae
			}
			aw = af + 1
			if aw < E {
				s = s + 4
				ae = E
				af = aw
				continue
			}
			break
			break
		}
	} else {
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aT == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if ax == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ax)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, p, c, f, w, d, x, y, z, q, A, B, l, n, C, o int32
	var g, D, E, r, s, e, F, h, t, u int32
	var i, G, j, v float64
	k = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if p == 0 {
		goto g
	}
	c = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+24))
	switch w {
	case 0:
		h = 1
		goto c
	default:
	case 21:
		d = f
		goto a
	case 22:
		goto i
	case 23:
		goto j
	case 24:
		goto k
	case 25:
		goto l
	case 26, 27:
		goto m
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = a
	return h
g:
	m.StepsLeft = a
	return 1
o:
	if h == 0 {
		goto p
	}
d:
	goto n
c:
	if h != 0 {
		goto q
	}
r:
	goto o
a:
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a - 1
	i = m.T0[y].(func(*base.Module, int32, int32) float64)(m, l1, d)
	b = m.M
	a = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+21)))
	if base.F64_ne(i, base.F64_floor(i)) != 0 {
		goto s
	}
	q = 0
t:
	if q != 0 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A == 1 {
		goto u
	}
	j = i
v:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = base.B2i32(s == -1) | base.F64_eq(j, base.F64_convert_i32_s(s))
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	h = e ^ base.B2i32(F != 0)
	goto c
i:
	d = 1
	goto a
m:
	d = 6
	goto a
l:
	d = 3
	goto a
k:
	d = 4
	goto a
j:
	d = 2
	goto a
s:
	q = z
	goto t
u:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn578(m, i, base.F64_convert_i32_s(B))
	b = m.M
	a = m.StepsLeft
	j = G
	goto v
w:
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if n <= 0 {
		e = f
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l)+16))
	o = 0
	g = C
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	if base.F64_ge(j, base.F64_convert_i32_s(D)) == 0 {
		goto e
	}
	if o+1 < n {
		goto y
	}
	v = float64(0)
z:
	if base.F64_ge(v, j) == 0 {
		goto e
	}
	e = 1
	goto b
A:
	e = f
	goto b
e:
	r = o + 2
	if r < n {
		o = r
		g = g + 8
		goto x
	}
	goto A
y:
	E = *(*int32)(unsafe.Add(b, uint32(g+4)))
	v = base.F64_convert_i32_s(E)
	goto z
q:
	t = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if t != 0 {
		c = t
		goto h
	}
	goto r
p:
	u = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if u != 0 {
		k = u
		goto f
	}
	goto d
	goto d
}
func Fn10024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, p, z, A, B, C, D, q, E, F, G, H, d, e, r int32
	var k, I, f, l, J, s, K, L, N, O, t, g, h, u, n, P int32
	var v, o, i, Q, w, R, S, T, U, x, c int32
	j = 1
	if l0 == l1 {
		c = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-p)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, q, E)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if d|e == 0 {
		goto c
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(e == r) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k != I {
		goto a
	}
	if k <= 0 {
		goto c
	}
	f = 0
	l = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(J+f)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K+f)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	t = m.T0[O].(func(*base.Module, int32, int32) int32)(m, s, L)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto f
	}
g:
	if t != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		c = j
		goto b
	}
	u = 0
	if base.B2i32(g == u)|base.B2i32(h == u) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if n != P {
		goto a
	}
	if n <= 0 {
		c = j
		goto b
	}
	v = 0
	o = v
	i = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(Q+i)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	x = m.T0[U].(func(*base.Module, int32, int32) int32)(m, w, S)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto i
	}
d:
	if x == 0 {
		c = 1
		goto b
	}
a:
	c = 0
b:
	m.StepsLeft = b
	return c
f:
	if l != k-1 {
		f = f + 4
		l = l + 1
		goto e
	}
	goto g
i:
	if o != n-1 {
		o = o + 1
		i = i + 4
		goto h
	}
	goto d
	goto d
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, A, b, B, i, C, D, E, n, F, G, H, c, o, p, q int32
	var r, e, I, f, s, t, J, K, L, u, v, N, w, O, P, Q int32
	var R, g, S, T, x, U, y, V, z int32
	var j, k, l int64
	h = 0
	A = m.G0
	b = A - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+80))
	m.StepsLeft = d - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b+32, l2)
	a = m.M
	d = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == E {
		g = h
	} else {
		n = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
		F = *(*int32)(unsafe.Add(a, uint32(l0)))
		G = *(*int32)(unsafe.Add(a, uint32(F)+144))
		m.StepsLeft = d - 1
		m.T0[G].(func(*base.Module, int32, int32, int32))(m, l0, b+24, b+20)
		a = m.M
		d = m.StepsLeft
		H = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if n < H {
			g = h
		} else {
			m.StepsLeft = d - 1
			c = Fn1061(m, 112)
			a = m.M
			d = m.StepsLeft
			if c == 0 {
				*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
				g = h
			} else {
				o = b + 24
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				p = b + 32
				q = 16
				r = 20
				e = b + r
				I = m.G0
				f = I - q
				m.G0 = f
				m.StepsLeft = d - 1
				s = Fn1061(m, r)
				a = m.M
				d = m.StepsLeft
				if s != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(b+q)))
					*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
					m.StepsLeft = d - 1
					J = Fn9558(m, s, f+12, e)
					a = m.M
					d = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25837860
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25872580
					*(*int32)(unsafe.Add(a, uint32(c))) = 25879608
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
					k = 0
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
					K = 1
					*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(K)
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
					*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
					m.StepsLeft = d - 1
					Fn9333(m, c+8, p)
					a = m.M
					d = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+104)) = J
					L = *(*int32)(unsafe.Add(a, uint32(e)))
					if 0 < L {
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(c)+32))
						if int32(1)<<(uint(u)%32)&38 != 0 {
							v = base.B2i32(uint32(u) <= 5)
						} else {
							v = 0
						}
						if v != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(e))) = 1
						}
					}
					*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25837860
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25872580
					*(*int32)(unsafe.Add(a, uint32(c))) = 25879608
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
					l = 0
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
					N = 1
					*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(N)
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
					*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
					m.StepsLeft = d - 1
					Fn9333(m, c+8, p)
					a = m.M
					d = m.StepsLeft
					w = 0
					*(*int32)(unsafe.Add(a, uint32(c)+104)) = w
					O = *(*int32)(unsafe.Add(a, uint32(e)))
					if w < O {
					} else {
						*(*int32)(unsafe.Add(a, uint32(e))) = 1
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = 25896072
				m.G0 = f + 16
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
				P = *(*int32)(unsafe.Add(a, uint32(b)+20))
				if P <= 0 {
					g = c
				} else {
					*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
					Q = *(*int32)(unsafe.Add(a, uint32(c)))
					R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
					m.StepsLeft = d - 1
					m.T0[R].(func(*base.Module, int32))(m, c)
					a = m.M
					d = m.StepsLeft
					g = h
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25872580
	m.StepsLeft = d - 1
	Fn9332(m, b+32)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(b)+76))
		x = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(x)))
		y = U - 1
		*(*int32)(unsafe.Add(a, uint32(x))) = y
		if y != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(b)+76))
			z = V - 4
			if z == 25542640 {
			} else {
				m.StepsLeft = d - 1
				Fn1062(m, z)
				a = m.M
				d = m.StepsLeft
			}
		}
	}
	m.G0 = b + 128
	m.StepsLeft = d
	return g
}
func Fn10384(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, h, P, i, Q, j, R, S, k, T, l, U, n, V, W int32
	var o, X, p, Y, q, c, d, e, r, f, g, Z, s, aa, t, ab int32
	var u, ac, v, w, x, y, z, A, B, C, ad, ae, D, af, E, ag int32
	var F, ah, ai, G, aj, H, ak, I, al, am, J, an, K, ao, L int32
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25900464
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if N&4 == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+392))
		h = O - 4
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		i = P - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+392))
			j = Q - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 25837860
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	if R&4 == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		k = S - 4
		T = *(*int32)(unsafe.Add(a, uint32(k)))
		l = T - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			n = U - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 25898948
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	if V&4 == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		o = W - 4
		X = *(*int32)(unsafe.Add(a, uint32(o)))
		p = X - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+260))
			q = Y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	c = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(c))) = 25900324
	d = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if d == 0 {
	} else {
		e = d - 4
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if r != 0 {
			f = r << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				g = f + d
				*(*int32)(unsafe.Add(a, uint32(g+-64))) = 25837860
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(g-60))))
				if Z&4 == 0 {
				} else {
					s = g - 48
					aa = *(*int32)(unsafe.Add(a, uint32(s)))
					t = aa - 4
					ab = *(*int32)(unsafe.Add(a, uint32(t)))
					u = ab - 1
					*(*int32)(unsafe.Add(a, uint32(t))) = u
					if u != 0 {
					} else {
						ac = *(*int32)(unsafe.Add(a, uint32(s)))
						v = ac - 4
						if v == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, v)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				w = f + -64
				if w != 0 {
					f = w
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if x == 0 {
	} else {
		m.StepsLeft = b - 1
		y = Fn8674(m, x)
		a = m.M
		b = m.StepsLeft
		if y == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if z == 0 {
	} else {
		m.StepsLeft = b - 1
		A = Fn8674(m, z)
		a = m.M
		b = m.StepsLeft
		if A == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if B == 0 {
	} else {
		m.StepsLeft = b - 1
		C = Fn8674(m, B)
		a = m.M
		b = m.StepsLeft
		if C == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ad&4 == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(c)+92))
		D = ae - 4
		af = *(*int32)(unsafe.Add(a, uint32(D)))
		E = af - 1
		*(*int32)(unsafe.Add(a, uint32(D))) = E
		if E != 0 {
		} else {
			ag = *(*int32)(unsafe.Add(a, uint32(c)+92))
			F = ag - 4
			if F == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&4 == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
		G = ai - 4
		aj = *(*int32)(unsafe.Add(a, uint32(G)))
		H = aj - 1
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		if H != 0 {
		} else {
			ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
			I = ak - 4
			if I == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if al&4 == 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		J = am - 4
		an = *(*int32)(unsafe.Add(a, uint32(J)))
		K = an - 1
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		if K != 0 {
		} else {
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			L = ao - 4
			if L == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, L)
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
func Fn10557(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, K, b, q, r, s, t, u, v, e, L, i, j, N, w, O int32
	var x, P, y, z, k, l, n, A, B, C, o, D, p, h, d, Q int32
	var E, R, F, S, G, T, U, H, V, I, W, J, g int32
	f = 0
	K = m.G0
	b = K - 144
	m.G0 = b
	m.StepsLeft = c - 1
	q = Fn899(m, l1, 25872728, 25905708, f)
	a = m.M
	c = m.StepsLeft
	if q == f {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	r = 80
	s = b + 140
	m.StepsLeft = c - 1
	Fn9857(m, b+76, l0+r, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9857(m, b+12, q+r, s)
	a = m.M
	c = m.StepsLeft
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if t&1 != 0 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = base.I32_extend16_s(v)
	if v&1 != 0 {
		h = e
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = base.I32_extend16_s(t)
	if i < 0 {
		goto f
	}
	j = i >> 5
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e < 0 {
		goto h
	}
	w = e >> 5
i:
	if j != w {
		h = e
		d = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i&2 != 0 {
		goto j
	}
	x = O
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e&2 != 0 {
		goto l
	}
	y = P
m:
	z = j << 1
	k = 0
	if z == k {
		p = k
		goto d
	}
	l = x
	n = y
	A = z
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == C {
		goto o
	}
	p = B - C
d:
	h = e
	d = base.B2i32(p == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if h&4 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = Q - 4
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	F = R - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = S - 4
	if G == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25837860
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if T&4 == 0 {
		g = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = U - 4
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	I = V - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		g = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	J = W - 4
	if J == 25542640 {
		g = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, J)
	a = m.M
	c = m.StepsLeft
	g = d
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	h = u
	d = u & 1
	goto b
f:
	j = L
	goto g
h:
	w = N
	goto i
j:
	x = b + 82
	goto k
l:
	y = b + 18
	goto m
o:
	o = 1
	D = A - o
	if D != 0 {
		l = l + o
		n = n + o
		A = D
		goto n
	}
	p = k
	goto d
}
func Fn10584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, g, h, f, q, E, e, r, F, G, s, t, u int32
	var v, H, I, J, K, L, N, O, l, n, o, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, p, w, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, d, an, i, ao, x, ap, aq, y, ar, z, as int32
	var A, j int32
	var k int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = H, K, P, S, U, W, Z, ac, ae, ag, aj, am, ao
	B = m.G0
	c = B - 80
	m.G0 = c
	m.StepsLeft = b - 1
	C = Fn10585(m, l0, c+76, c+72, c+68, c - -64)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		j = 0
	} else {
		D = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(D)
		*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
		g = *(*int32)(unsafe.Add(a, uint32(c)+72))
		h = *(*int32)(unsafe.Add(a, uint32(c)+68))
		f = *(*int32)(unsafe.Add(a, uint32(c)+64))
		q = *(*int32)(unsafe.Add(a, uint32(c)+76))
		E = m.G0
		e = E - 16
		m.G0 = e
		r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if r&1 != 0 {
			F = 2
			*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
			u = 0
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(c)+8))
			s = base.I32_extend16_s(r)
			if s < 0 {
				t = G
			} else {
				t = s >> 5
			}
			u = t
		}
		v = 0
		m.StepsLeft = b - 1
		H = Fn8759(m, c, 0, u, 25906428, v, 3)
		a = m.M
		b = m.StepsLeft
		if g|h|f == v {
		} else {
			if int32(uint32(q)>>31) != 0 {
				I = 45
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(I)
			} else {
				J = 43
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(J)
			}
			m.StepsLeft = b - 1
			K = Fn8749(m, c, e+14, 0, 1)
			a = m.M
			b = m.StepsLeft
			if g <= 9 {
				L = 48
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(L)
			} else {
				N = base.I32_div_u_s(g, int32(10))
				O = N + 48
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(O)
			}
			l = e + 14
			n = 0
			o = 1
			m.StepsLeft = b - 1
			P = Fn8749(m, c, l, n, o)
			a = m.M
			b = m.StepsLeft
			Q = base.I32_rem_s(g, int32(10))
			R = Q + 48
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(R)
			m.StepsLeft = b - 1
			S = Fn8749(m, c, l, n, o)
			a = m.M
			b = m.StepsLeft
			T = 58
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(T)
			m.StepsLeft = b - 1
			U = Fn8749(m, c, l, n, o)
			a = m.M
			b = m.StepsLeft
			if h <= 9 {
				V = 48
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(V)
				m.StepsLeft = b - 1
				W = Fn8749(m, c, l, 0, 1)
				a = m.M
				b = m.StepsLeft
			} else {
				X = base.I32_div_u_s(h, int32(10))
				Y = X + 48
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(Y)
				m.StepsLeft = b - 1
				Z = Fn8749(m, c, e+14, 0, 1)
				a = m.M
				b = m.StepsLeft
			}
			aa = base.I32_rem_s(h, int32(10))
			ab = aa + 48
			*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ab)
			p = e + 14
			w = 0
			m.StepsLeft = b - 1
			ac = Fn8749(m, c, p, w, 1)
			a = m.M
			b = m.StepsLeft
			if f == w {
			} else {
				ad = 58
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ad)
				m.StepsLeft = b - 1
				ae = Fn8749(m, c, p, 0, 1)
				a = m.M
				b = m.StepsLeft
				if f <= 9 {
					af = 48
					*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(af)
					m.StepsLeft = b - 1
					ag = Fn8749(m, c, p, 0, 1)
					a = m.M
					b = m.StepsLeft
				} else {
					ah = base.I32_div_u_s(f, int32(10))
					ai = ah + 48
					*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ai)
					m.StepsLeft = b - 1
					aj = Fn8749(m, c, e+14, 0, 1)
					a = m.M
					b = m.StepsLeft
				}
				ak = base.I32_rem_s(f, int32(10))
				al = ak + 48
				*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(al)
				m.StepsLeft = b - 1
				am = Fn8749(m, c, e+14, 0, 1)
				a = m.M
				b = m.StepsLeft
			}
		}
		m.G0 = e + 16
		m.StepsLeft = b - 1
		d = Fn1061(m, 136)
		a = m.M
		b = m.StepsLeft
		if d != 0 {
			an = 2
			*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(an)
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
			*(*int32)(unsafe.Add(a, uint32(d))) = 25906288
			i = 0
			m.StepsLeft = b - 1
			ao = Fn8750(m, d+4, c, i)
			a = m.M
			b = m.StepsLeft
			k = 0
			*(*int64)(unsafe.Add(a, uint32(d)+88)) = k
			*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(i)
			*(*int32)(unsafe.Add(a, uint32(d))) = 25903012
			*(*int64)(unsafe.Add(a, uint32(d)+72)) = k
			*(*int64)(unsafe.Add(a, uint32(d)+79)) = k
			*(*int64)(unsafe.Add(a, uint32(d)+120)) = k
			*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(i)
			*(*int32)(unsafe.Add(a, uint32(d)+112)) = 3600000
			*(*int64)(unsafe.Add(a, uint32(d)+104)) = 4294967297
			*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(i)
			*(*int64)(unsafe.Add(a, uint32(d)+128)) = k
			x = 60
			*(*int32)(unsafe.Add(a, uint32(d)+96)) = q * ((g*x+h)*x + f) * 1000
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if ap&4 == 0 {
			j = d
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
			y = aq - 4
			ar = *(*int32)(unsafe.Add(a, uint32(y)))
			z = ar - 1
			*(*int32)(unsafe.Add(a, uint32(y))) = z
			if z != 0 {
				j = d
			} else {
				as = *(*int32)(unsafe.Add(a, uint32(c)+16))
				A = as - 4
				if A == 25542640 {
					j = d
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, A)
					a = m.M
					b = m.StepsLeft
					j = d
				}
			}
		}
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return j
}
func Fn10589(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aA, h, k, u, J, n, aB, e, aC, aD, K, L, z, v, aE int32
	var aF, aG, aH, aI, l, aJ, N, aK, O, A, o, P, Q, R, w, d int32
	var aL, aM, g, B, aN, C, aO, D, S, E, F, T, aP, U, V, W int32
	var X, Y, Z, aa, i, j, ab, aQ, ac, aR, ad, aS, ae, aT, x, aU int32
	var aV, aW, aX, af, ag, ah, aY, aZ, a0, ai, a1, aj, a2, ak, a3, al int32
	var a4, f, a5, a6, am, an, ao, ap, y, c, a7, s, a8, aq, a9, ba int32
	var ar, bb, as, bc, at, p, au, bd, be, bf, q, bg, bh, av, bi, aw int32
	var bj, ax, bk, ay, az, bl, G, H, bm, bn, bo, r int32
	var bp, t int64
	_ = a8
	I = 0
	aA = m.G0
	h = aA - 192
	m.G0 = h
	k = h + 80
	u = 96
	base.MemoryFill(m, k, I, u)
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = I
	J = 8509181
	n = h + 76
	aB = m.G0
	e = aB - 48
	m.G0 = e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aC {
	case 0:
		z = 8637602
		goto d
	case 1:
		goto j
	case 2:
		goto k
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
	m.G0 = h + 192
	m.StepsLeft = b
	return r
l:
	P = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if P != -124 {
		goto m
	}
	Q = 0
n:
	R = 0
	if P <= R {
		goto o
	}
	w = R
p:
	if 0 < w {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, _consts[108]))
	if bk == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, _consts[109]))
	G = bl
s:
	if G != 0 {
		H = G
		goto g
	}
	r = 0
	goto a
d:
	v = 0
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if v < aE {
		o = v
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aF != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	o = v
b:
	m.G0 = e + 48
	goto l
j:
	z = l0 + 19
	goto d
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if K != 0 {
		goto u
	}
	L = 8637602
v:
	z = L
	goto d
u:
	L = K
	goto v
t:
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25543348
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	m.StepsLeft = b - 1
	aH = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aH
	bp = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bp
	m.StepsLeft = b - 1
	Fn8629(m, z, e+8, e+16, n)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < aI {
		o = v
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if aJ != 0 {
		A = 15
		goto h
	}
	if l < 0 {
		o = l
		goto b
	}
	if l < u {
		goto w
	}
	if l == u {
		goto x
	}
	O = 15
y:
	A = O
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	o = l
	goto b
w:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+k))) = uint8(N)
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if aK == -124 {
		A = N
		goto h
	}
	o = l
	goto b
x:
	O = -124
	goto y
m:
	Q = o
	goto n
o:
	w = Q
	goto p
q:
	d = h + 12
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if k != 0 {
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = 0
	m.StepsLeft = b - 1
	al = Fn10583(m, d, h+188)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		q = al
		goto i
	}
	a4 = m.G0
	f = a4 - 80
	m.G0 = f
	m.StepsLeft = b - 1
	a5 = Fn10585(m, d, f+76, f+72, f+68, f - -64)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto A
	}
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	am = *(*int32)(unsafe.Add(a, uint32(f)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+76))
	m.StepsLeft = b - 1
	y = Fn10586(m, am, an, ao, int32(uint32(ap)>>31), f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a9&4 == 0 {
		p = c
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ar = ba - 4
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		p = c
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+16))
	at = bc - 4
	if at == 25542640 {
		p = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	p = c
c:
	m.G0 = f + 80
	if p != 0 {
		q = p
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	q = bf
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bg&4 == 0 {
		r = q
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = bh - 4
	bi = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bi - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		r = q
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = bj - 4
	if ax == 25542640 {
		r = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	r = q
	goto a
z:
	if w < 0 {
		goto D
	}
	g = w
E:
	B = 0
	m.StepsLeft = b - 1
	aN = Fn8754(m, d, g, g, B, B, B)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aN != 0 {
		goto F
	}
	if C&4 == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = a2 - 4
	if ak == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
f:
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto e
D:
	m.StepsLeft = b - 1
	aM = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	g = aM
	goto E
F:
	if 0 < g {
		goto G
	}
	ah = C
H:
	aY = ah&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aY)
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	aZ = ag | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aZ)
	goto e
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&2 != 0 {
		goto J
	}
	D = aO
K:
	S = g & 7
	if S == 0 {
		goto L
	}
	E = k
	F = D
	T = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aP)
	U = F + 2
	V = 1
	W = E + V
	X = T - V
	if X != 0 {
		E = W
		F = U
		T = X
		goto M
	}
	Y = W
	Z = U
	aa = g & -8
N:
	if 8 <= uint32(g) {
		goto O
	}
P:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(g) {
		goto I
	}
	ah = ag
	goto H
J:
	D = h + 18
	goto K
L:
	Y = k
	Z = D
	aa = g
	goto N
O:
	i = Y
	j = Z
	ab = aa + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aQ)
	ac = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	*(*uint16)(unsafe.Add(a, uint32(j+ac))) = uint16(aR)
	ad = 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	*(*uint16)(unsafe.Add(a, uint32(j+ad))) = uint16(aS)
	ae = 6
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	*(*uint16)(unsafe.Add(a, uint32(j+ae))) = uint16(aT)
	x = 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	*(*uint16)(unsafe.Add(a, uint32(j+x))) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+ae))))
	*(*uint16)(unsafe.Add(a, uint32(j+12))) = uint16(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+14))) = uint16(aX)
	af = ab - x
	if x < af {
		i = i + x
		j = j + 16
		ab = af
		goto Q
	}
	goto P
A:
	p = 0
	goto c
B:
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = 25906288
	s = 0
	m.StepsLeft = b - 1
	a8 = Fn8750(m, c+4, y, s)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+79)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = t
	aq = 60
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ap * ((am*aq+an)*aq + ao) * 1000
	goto C
g:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	r = bo
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1363
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	*(*int32)(unsafe.Add(a, _consts[111])) = 1364
	ay = *(*int32)(unsafe.Add(a, _consts[109]))
	if ay != 0 {
		H = ay
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[109])) = az
	G = az
	goto s
}
func Fn10706(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, e, t, k, g, l, f, n, o, u, v, p, q, w, x int32
	var d, h, r, i, s int32
	_ = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907752
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if j != 0 {
			e = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				t = *(*int32)(unsafe.Add(a, uint32(e)+64))
				*(*int32)(unsafe.Add(a, uint32(e)+64)) = t - 1
				k = *(*int32)(unsafe.Add(a, uint32(e)+8))
				if k != 0 {
					e = k
					continue
				}
				break
				break
			}
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = 0
		if base.B2i32(g == l)|base.B2i32(g == 25542640) == l {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)+16))
		n = 0
		if base.B2i32(f == 25542640)|base.B2i32(f == n)|base.B2i32(f == c+20) == n {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		o = 0
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		u = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(u != 19700503) != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if v != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, p)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, q)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	} else {
	}
	m.StepsLeft = b - 1
	w = Fn10685(m, l0+56)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
func Fn10800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, f, y, k, l, n, c, z, A, o, g, h, B, p, C int32
	var D, d, q, r, i, s, t, E, F, u, G, e, v, H, w, I int32
	_ = z
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < x {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	f = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = base.B2i32(c <= 0)
	if c <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = c
	g = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != B {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C + l2*l
a:
	w = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w < I {
		f = w
		goto g
	}
	goto f
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == c {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H+v<<2))) = e
	goto a
i:
	p = o - 1
	if p != 0 {
		o = p
		g = g + 4
		goto h
	}
	goto b
j:
	if c == 8 {
		goto n
	}
	d = c << 1
o:
	if d <= 0 {
		goto a
	}
	q = d << 2
	if q == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	i = r
q:
	if c <= 0 {
		goto c
	}
	if uint32(c) < uint32(d) {
		goto r
	}
	s = d
s:
	t = s << 2
	if t == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i, E, t)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if F == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
d:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto k
n:
	d = 32
	goto o
p:
	i = 25542640
	goto q
r:
	s = c
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 * l
	goto m
}
func Fn10883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var z, e, f, g, c, s, A, h, B, ax, C, t, u, d, D, i int32
	var E, ay, F, az, j, aA, aB, G, aC, aD, H, I, J, K, aE, aF int32
	var L, N, aG, O, P, Q, k, R, S, T, aH, aI, v, U, V, aJ int32
	var l, aK, W, w, n, aL, X, Y, aM, Z, aa, ab, ac, ad, ae, o int32
	var af, ag, ah, aN, ai, aj, ak, al, am, an, ao, x, ap, p, y, aq int32
	var aO, ar, as, at, q, r, aP, au, av, aQ int32
	var aR, aw int64
	if l2 <= 2 {
		goto e
	}
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if ac <= 0 {
		goto f
	}
	ad = 2
	ae = 0
	o = 4
	af = ae
	ag = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = o + (l0 + (aa<<(uint(ad)%32) - ab<<(uint(ad)%32)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l1+o))))
	aw = base.I64_extend_i32_u(af) + aR*base.I64_extend_i32_u(l2)
	ai = 268435455
	aj = aN - base.I32_wrap_i64(aw)&ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj & ai
	ak = base.I32_wrap_i64(int64(uint64(aw)>>28)) + int32(uint32(aj)>>31)
	al = ag + 1
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if al < am {
		o = o + 4
		af = ak
		ag = al
		goto g
	}
	an = ak
	ao = am
h:
	x = ao + (aa - ab)
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if x < ap {
		goto i
	}
	q = ap
j:
	if 0 < q {
		goto k
	}
	if q != 0 {
		goto a
	}
b:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aQ)
a:
	m.StepsLeft = b
	return
e:
	if l2 <= 0 {
		goto a
	}
	z = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if f < e {
		goto m
	}
	L = e
	N = f
n:
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if aG <= 0 {
		goto c
	}
	O = 2
	P = l0 + (base.I32_extend16_s(N)<<(uint(O)%32) - base.I32_extend16_s(L)<<(uint(O)%32))
	Q = 0
	k = 4
	R = Q
	S = Q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = k + P
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	v = aH - (S + aI)
	*(*int32)(unsafe.Add(a, uint32(T))) = v & 268435455
	U = k + 4
	V = R + 1
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if V < aJ {
		k = U
		R = V
		S = int32(uint32(v) >> 31)
		goto o
	}
	if 0 <= v {
		goto c
	}
	l = U + P
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	W = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = W & 268435455
	if W < 0 {
		l = l + 4
		goto p
	}
c:
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < w {
		goto q
	}
	if w != 0 {
		goto d
	}
r:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aM)
d:
	Z = z - 1
	if Z != 0 {
		z = Z
		goto l
	}
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = e - f
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 128 < g+c {
		goto s
	}
	if 0 < c {
		goto t
	}
	H = c
	I = e
u:
	J = g << 2
	if J != 0 {
		goto v
	}
w:
	K = I - g
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(K)
	aE = H + g
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	L = K
	N = aF
	goto n
t:
	if c&3 == 0 {
		goto x
	}
	s = 2
	A = c & 3
	h = l0 + c<<(uint(s)%32)
	B = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+(e<<(uint(s)%32)-f<<(uint(s)%32))))) = ax
	C = B - 1
	if C != 0 {
		h = h - 4
		B = C
		goto y
	}
	t = c - A
z:
	if 4 <= uint32(c) {
		goto A
	}
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	H = aD
	I = aC
	goto u
x:
	t = c
	goto z
A:
	u = 2
	d = t<<(uint(u)%32) + l0 - 12
	D = t + 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = d + (e<<(uint(u)%32) - f<<(uint(u)%32))
	E = 12
	ay = *(*int32)(unsafe.Add(a, uint32(d+E)))
	*(*int32)(unsafe.Add(a, uint32(i+E))) = ay
	F = 8
	az = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = az
	j = 4
	aA = *(*int32)(unsafe.Add(a, uint32(d+j)))
	*(*int32)(unsafe.Add(a, uint32(i+j))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	G = D - j
	if j < G {
		d = d - 16
		D = G
		goto C
	}
	goto B
v:
	base.MemoryFill(m, l0+4, int32(0), J)
	goto w
q:
	n = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+n&65535<<2)))
	if aL != 0 {
		goto d
	}
	X = 1
	Y = n - X
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	if X < base.I32_extend16_s(n) {
		n = Y
		goto D
	}
	goto r
f:
	an = 0
	ao = ac
	goto h
i:
	p = x<<2 + l0 + 4
	y = an
	aq = x
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = aO - y
	*(*int32)(unsafe.Add(a, uint32(p))) = ar & 268435455
	as = aq + 1
	at = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if as < at {
		p = p + 4
		y = int32(uint32(ar) >> 31)
		aq = as
		goto E
	}
	q = at
	goto j
k:
	r = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+r&65535<<2)))
	if aP != 0 {
		goto a
	}
	au = 1
	av = r - au
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(av)
	if au < base.I32_extend16_s(r) {
		r = av
		goto F
	}
	goto b
	goto b
}
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, n, o, p, X, Y, q, Z, g, aa, ab, r, A, ac int32
	var ad, s, t, ae, af, B, ag, C, ah, c, D, ai, aj, E, ak, F int32
	var G, al, H, am, d, an, ao, ap, aq, ar, as, I, at, au, av, J int32
	var u, aw, ax, v, ay, h, az, aA, w, K, aB, aC, x, y, aD, aE int32
	var L, aF, N, aG, e, O, aH, aI, P, aJ, Q, R, aK, S, aL, f int32
	var aM, aN, aO, aP, aQ, aR, T, aS, aT, aU, U, aV, i, k, aW, z int32
	var aX, aY, l int32
	_, _ = ad, aC
	if l3 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aV + 2
	k = l2 + 1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	z = base.B2i32(aW == 0)
	if z|base.B2i32(l1 == i) != 0 {
		l = z
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aX == aY {
		i = i + 2
		k = k + 1
		goto f
	}
	l = z
a:
	m.StepsLeft = b
	return l
e:
	j = l2 + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = W + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = base.B2i32(V == 0)
	if o|base.B2i32(l1 == n) != 0 {
		l = o
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(p) <= 127 {
		goto h
	}
	J = p
i:
	u = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= u {
		goto j
	}
	U = u
k:
	if J == U&255 {
		j = j + 1
		goto g
	}
	l = o
	goto a
h:
	X = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if X&1 != 0 {
		goto b
	}
	Y = 25959636
	q = 0
	Z = m.G0
	g = Z - 32
	m.G0 = g
	aa = base.AtomicLoad32_8u(m, Y, q)
	if aa == q {
		goto l
	}
	B = q
m:
	m.G0 = g + 32
	if B == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn801(m)
	a = m.M
	b = m.StepsLeft
	C = 25946928
	ah = m.G0
	c = ah - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[112]))))
	if ai != -1 {
		goto n
	}
o:
	aj = *(*int32)(unsafe.Add(a, _consts[113]))
	E = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(E) < uint32((ak-F)>>2) {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[114]))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, I, base.I32_extend8_s(p))
	a = m.M
	b = m.StepsLeft
	J = av & 255
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	ab = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto s
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if r&2 != 0 {
		goto t
	}
	t = r
u:
	if t != 1 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	af = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto r
	}
	B = base.B2i32(t != 1)
	goto m
t:
	A = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = A | 4
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(ac)
	m.StepsLeft = b - 1
	ad = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if s&2 != 0 {
		A = s
		goto x
	}
	t = s
	goto u
v:
	ae = 2
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(ae)
	goto w
y:
	*(*int32)(unsafe.Add(a, _consts[114])) = G
	al = 25959636
	H = 0
	am = m.G0
	d = am - 48
	m.G0 = d
	an = 1
	base.AtomicStore32_8(m, al, H, an)
	m.StepsLeft = b - 1
	ao = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ao == H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, C, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto o
A:
	m.G0 = c + 16
	goto y
p:
	G = *(*int32)(unsafe.Add(a, uint32(F+E<<2)))
	if G != 0 {
		goto A
	}
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(aq)
	m.StepsLeft = b - 1
	ar = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto C
	}
	if ap&4 != 0 {
		goto D
	}
E:
	m.G0 = d + 48
	goto b
D:
	m.StepsLeft = b - 1
	as = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto B
	}
	goto E
j:
	aw = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if aw&1 != 0 {
		goto c
	}
	ax = 25959636
	v = 0
	ay = m.G0
	h = ay - 32
	m.G0 = h
	az = base.AtomicLoad32_8u(m, ax, v)
	if az == v {
		goto F
	}
	L = v
G:
	m.G0 = h + 32
	if L == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn801(m)
	a = m.M
	b = m.StepsLeft
	N = 25946928
	aG = m.G0
	e = aG - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[112]))))
	if aH != -1 {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, _consts[113]))
	P = aI - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(P) < uint32((aJ-Q)>>2) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, T, u)
	a = m.M
	b = m.StepsLeft
	U = aU
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	aA = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto M
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if w&2 != 0 {
		goto N
	}
	y = w
O:
	if y != 1 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	aE = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto L
	}
	L = base.B2i32(y != 1)
	goto G
N:
	K = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = K | 4
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(aB)
	m.StepsLeft = b - 1
	aC = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if x&2 != 0 {
		K = x
		goto R
	}
	y = x
	goto O
P:
	aD = 2
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(aD)
	goto Q
S:
	*(*int32)(unsafe.Add(a, _consts[114])) = R
	aK = 25959636
	S = 0
	aL = m.G0
	f = aL - 48
	m.G0 = f
	aM = 1
	base.AtomicStore32_8(m, aK, S, aM)
	m.StepsLeft = b - 1
	aN = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aN == S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	Fn605(m, N, e+8, 186)
	a = m.M
	b = m.StepsLeft
	goto I
U:
	m.G0 = e + 16
	goto S
J:
	R = *(*int32)(unsafe.Add(a, uint32(Q+P<<2)))
	if R != 0 {
		goto U
	}
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(aP)
	m.StepsLeft = b - 1
	aQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto W
	}
	if aO&4 != 0 {
		goto X
	}
d:
	m.G0 = f + 48
	goto c
X:
	m.StepsLeft = b - 1
	aR = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto V
	}
	goto d
	goto d
}
func Fn10915(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, c, d, q, r, g, s, j, t, u, v, w, e, k, x int32
	var y, h, l, z, n, o, A, f int32
	i = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(base.B2i32(g == 25454080)|base.B2i32(g == 25454032) == i)&base.B2i32(g != 25454056) == i {
		goto d
	}
	if g == 25489056 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	e = w
b:
	if l3 == -1 {
		goto f
	}
	if uint64(base.I64_extend_i32_u(e)) < uint64(l2+l3) {
		goto g
	}
	o = base.I32_wrap_i64(l3)
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(A)
	f = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+40))))
	if s&8 == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(d+24)))
		e = t
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, j, 1)
	a = m.M
	b = m.StepsLeft
	f = j
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	e = v
	goto b
c:
	o = e - base.I32_wrap_i64(l2)
	goto h
f:
	if uint64(base.I64_extend_i32_u(e)) < uint64(l2) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	l = 0
	if base.B2i32(base.B2i32(h == 25454080)|base.B2i32(h == 25454032) == l)&base.B2i32(h != 25454056) == l {
		goto j
	}
	if h != 25489056 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(n)
	f = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l6
	m.StepsLeft = b - 1
	Fn11038(m, l0, 608, c, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k+40))))
	if z&16 != 0 {
		goto k
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	m.StepsLeft = b - 1
	Fn11038(m, l0, 609, c+16, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
}
func Fn11090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, G, f, n, o, p, H, I, q, z, g, J, K, h, r int32
	var s, t, L, N, u, v, O, i, j, w, P, Q, R, k, A, B int32
	var l, S, C, D, E, T, U, c, x, V, W, d, y, X int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(F) <= 3 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = (0-n)&7 + n
	p = o + 4
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(H) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	if o != 0 {
		z = o
		goto e
	}
a:
	m.StepsLeft = b - 1
	I = Fn2611(m, e, 4)
	a = m.M
	b = m.StepsLeft
	q = I
f:
	if q == 0 {
		goto g
	}
	z = q
e:
	*(*int32)(unsafe.Add(a, uint32(z))) = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(J) <= 7 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = (0-r)&7 + r
	t = s + 8
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(L) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	if s != 0 {
		v = s
		goto i
	}
b:
	m.StepsLeft = b - 1
	N = Fn2611(m, g, 8)
	a = m.M
	b = m.StepsLeft
	u = N
j:
	if u == 0 {
		goto k
	}
	v = u
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = l2
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		goto l
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	k = R
c:
	A = 0
	if k != 0 {
		goto o
	}
	E = A
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b
	return base.B2i32(uint32(T) <= uint32(E))
k:
	W = m.G0
	d = W - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8579325
	y = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, y, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, X, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = m.G0
	c = U - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8579325
	x = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, x, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn973(m, V, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	G = Fn2612(m, e, 4)
	a = m.M
	b = m.StepsLeft
	q = G
	goto f
h:
	m.StepsLeft = b - 1
	K = Fn2612(m, g, 8)
	a = m.M
	b = m.StepsLeft
	u = K
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != j {
		k = w
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P != j+16 {
		k = w
		goto c
	}
	goto m
n:
	m.StepsLeft = b
	return 0
o:
	B = A
	l = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = S + (B - l) - 16
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		B = C
		l = D
		goto q
	}
	E = C
	goto p
}
func Fn11166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, Y, i, Z, aa, ab, J, x, q, ax, ay, ac, az, t, y int32
	var aA, z, c, aB, f, A, K, aC, aD, o, L, aE, u, aF, aG, ad int32
	var j, aH, aI, r, N, B, aJ, aK, ae, af, k, O, aL, v, aM, aN int32
	var ag, l, aO, aP, s, P, C, aQ, aR, ah, aS, n, aT, D, e, E int32
	var Q, F, ai, R, aU, w, aj, ak, aV, g, al, am, an, S, G, p int32
	var aW, aX, ao, aY, ap, aZ, a0, aq, a1, T, a2, a3, a4, a5, U, a6 int32
	var a7, a8, a9, ba, bb, bc, ar, bd, be, bf, bg, bh, V, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, as, at, W, br, au, bs, bt, bu, av, bv int32
	var bw, bx, aw, by, bz, bA, bB, bC, h, bD, H, I, bE int32
	var bF, bG, bH, bI, bJ, bK int64
	_, _, _, _, _, _, _, _ = aU, ba, be, bm, bo, bs, bx, bB
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto k
	}
	i = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(Z) {
		goto l
	}
	if uint32(l1) <= uint32(Z) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab != 0 {
		i = ab
		goto c
	}
	J = i
	x = i + 4
d:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ac != 0 {
		goto n
	}
	t = q
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aA)
	if y == t {
		goto a
	}
	z = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == c {
		goto q
	}
	if A == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aK != 0 {
		goto e
	}
	ae = A
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(y == f))
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(af)
	if f != y {
		z = f
		goto p
	}
a:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR + ah
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS + ah
b:
	n = l0 + 4
	aT = m.G0
	D = aT - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e == 0 {
		goto f
	}
	E = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto s
	}
	F = Q
	ai = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aU = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto u
	}
	w = F
v:
	if uint32(R) < uint32(l1) {
		goto w
	}
	aj = 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(F+aj)))
	if ak != 0 {
		F = ak
		ai = w
		goto t
	}
	if w != E {
		goto y
	}
z:
	g = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(al) {
		goto A
	}
	if uint32(l1) <= uint32(al) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 0 {
		g = an
		goto g
	}
	S = g
	G = g + 4
h:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ao != 0 {
		goto D
	}
	ap = p
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aZ, ap)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0 + aq
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1 + aq
	T = p
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if a3 == 1 {
		goto F
	}
G:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(bc)
	ar = 1
	m.StepsLeft = b - 1
	bd = Fn3887(m, bb, D+15, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn658(m, bd, a2)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bf != ar {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bi = Fn3887(m, bh, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	bl = Fn658(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bo = Fn3887(m, bn, l3, 2)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if 0 < bq {
		goto H
	}
j:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bB = Fn3887(m, bA, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	bC = m.G0
	h = bC + -64
	m.G0 = h
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bD)
	bF = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bK
	H = 24
	I = 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(bE)
	if uint32(H) < 16 {
		goto J
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = d + 4
	J = Y
	x = Y
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != 0 {
		i = aa
		goto c
	}
	J = i
	x = i
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	t = az
	goto o
K:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != z {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto M
	}
	v = f
N:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == c {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = k
	l = aN
Q:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aP)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	if P != 0 {
		goto R
	}
S:
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ == l {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto K
q:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto V
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aC == 0 {
		ae = K
		goto r
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == z {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto X
	}
	u = f
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF == c {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = o
	j = aG
ab:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(aH)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aI)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto ac
	}
ad:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == j {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
W:
	ad = c
	j = f
	goto ab
X:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aE
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto af
L:
	ag = c
	l = f
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aL
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto U
C:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = E
	G = E
	goto h
u:
	w = ai
	goto v
w:
	aj = 4
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aV) <= uint32(l1) {
		T = w
		goto i
	}
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am != 0 {
		g = am
		goto g
	}
	S = g
	G = g
	goto h
B:
	T = g
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = aY
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a6, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	a9 = Fn658(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	as = 0
	at = as
	W = as
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	m.StepsLeft = b - 1
	bs = Fn3887(m, br, 8629913, au)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+W)))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, av, l0, l2)
	a = m.M
	b = m.StepsLeft
	aw = at + au
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if aw < bz {
		at = aw
		W = W + 4
		goto ag
	}
	goto j
	goto j
}
