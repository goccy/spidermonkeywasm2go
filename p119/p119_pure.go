//go:build !arm64 && !amd64

package p119

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p118"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, y, G, ao, ap, aq, ar, H, as, I, r, J, K, L int64
	var at, d, N, O, P, Q, l, au, s, av, aw, z, A, ax, ay, R int32
	var n, az, f, aA, aB, aC, aD, aE, aF, o, S, T, aG, aH, aI, h int32
	var p, t, U, aJ, aK, V, u, v, aL, aM, aN, w, aO, aP, e, aQ int32
	var W, j, X, Y, aR, c, Z, x, k, aS, aT, aU, aa, aV, ab, ac int32
	var ad, ae, aW, af, aX, aY, aZ, B, ag, ah, ai, a0, i, a1, a2, a3 int32
	var C, D, E, a4, aj, a5, a6, a7, ak, g, F, al, am, an int32
	_, _ = aq, az
	q = 0
	at = m.G0
	d = at - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	N = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	O = l0
	P = N
	y = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(O) {
		goto d
	}
	Q = 16
	l = d + Q
	au = m.G0
	s = au - Q
	m.G0 = s
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aw) <= uint32(av) {
		A = 0
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn33(m, l, s+8)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		A = z
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ao = int64(uint64(G) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(ao)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_wrap_i64(G) & 7
	A = z
e:
	m.G0 = s + 16
	if A == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax == 1 {
		goto g
	}
	f = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch aA {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 5:
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aF
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	S = o
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(T) < uint32(S) {
		goto m
	}
n:
	H = y
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = aH
	P = aG
	y = H
	goto f
p:
	aI = m.G0
	h = aI - 32
	m.G0 = h
	p = base.I32_wrap_i64(y)
	if p == 0 {
		r = q
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if t == 0 {
		r = q
		goto c
	}
	U = 12
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t + U
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aK
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h + 20
	u = h + U
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	aL = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = w
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aP
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = m.G0
	W = 16
	j = aQ - W
	m.G0 = j
	X = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	Y = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	aR = m.G0
	c = aR - W
	m.G0 = c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z == Y {
		goto q
	}
	x = Z
r:
	switch x - 2 {
	case 0:
		k = X
		goto a
	default:
	case 3:
		goto s
	case 7:
		goto t
	case 11:
		goto u
	case 15:
		goto v
	case 19:
		goto w
	case 23:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto p
g:
	ay = m.G0
	R = 16
	n = ay - R
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	az = Fn33(m, l, n+8)
	a = m.M
	b = m.StepsLeft
	ap = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + R
	H = ap
	goto o
k:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	o = aE + 4
	goto b
j:
	m.StepsLeft = b - 1
	ar = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	o = aD + base.I32_wrap_i64(ar)
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	o = aC + 8
	goto b
h:
	m.StepsLeft = b - 1
	aq = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aB
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	goto n
c:
	m.G0 = h + 32
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = J
	g = d + 4
	if base.B2i32(r == J) == ak {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	K = base.I64_extend_i32_u(al) | base.I64_extend_i32_u(F)<<32
B:
	L = K
C:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if an != 0 {
		goto D
	}
E:
	m.G0 = d + 32
	m.StepsLeft = b
	return L
F:
	ai = 16
	m.G0 = j + ai
	a0 = m.G0
	i = a0 - ai
	m.G0 = i
	if B != 0 {
		goto G
	}
	I = 0
H:
	m.G0 = i + 16
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+88))
	E = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = E
	if E != 0 {
		goto I
	}
	aj = 0
J:
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = aj
	if D != 0 {
		goto K
	}
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	r = I
	goto c
a:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+56)))
	aa = *(*int32)(unsafe.Add(a, uint32(aU+k<<2)+876))
	if aa != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ab = Fn5434(m, e, x)
	a = m.M
	b = m.StepsLeft
	ac = e + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	if ab == 0 {
		goto N
	}
	ae = c + 12
O:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	af = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, e, x, base.B2i32(aW != af), ae, af)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aX
	ag = aZ
	ah = aY
P:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	m.G0 = c + 16
	goto F
s:
	k = 1
	goto a
x:
	k = 6
	goto a
w:
	k = 5
	goto a
v:
	k = 4
	goto a
u:
	k = 3
	goto a
t:
	k = 2
	goto a
q:
	x = 2
	goto r
N:
	B = 0
	ag = ad
	ah = ac
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 20
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	ae = c + 12
	goto O
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = e + 52
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(B) | -498216206336
	m.StepsLeft = b - 1
	as = Fn81(m, e, i+8)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	I = as
	goto H
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aj = a4
	goto J
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+792)) = a5 - 1
	goto L
y:
	m.StepsLeft = b - 1
	Fn34(m, g, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, g, r)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if F == 0 {
		K = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	L = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto E
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, f, l, g, d, n, o, h, i, j, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, e, O int32
	var P, Q int64
	k = m.G0
	c = k - 32
	m.G0 = c
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l != 0 {
		e = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if n&128 == 0 {
		goto c
	}
	if g&1 == 0 {
		goto d
	}
b:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	m.StepsLeft = b - 1
	G = Fn286(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn286(m, c, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	I = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		e = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	e = N
a:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e)
	m.G0 = c + 32
	m.StepsLeft = b
	return l0
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g & 1
	if h != 0 {
		goto e
	}
	i = 21519883
f:
	if h != 0 {
		goto g
	}
	j = 3
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, i, j)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		e = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, l1, l2)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	A = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, d)
	a = m.M
	b = m.StepsLeft
	e = A
	goto a
e:
	i = 21519886
	goto f
g:
	j = 2
	goto h
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 21519890, 3)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		e = f
		goto a
	}
	goto b
	goto b
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var a, i, e, g, f, j, k, o, p, q, l, n, r, s, t, h int32
	var b, c int32
	a = 0
	if uint32(l2) <= uint32(l3) {
		b = a
		c = a
		goto a
	}
	i = 1
	e = l3 + i
	g = int32(*(*int16)(unsafe.Add(d, uint32(l1+l3<<(uint(i)%32)))))
	if g < 0 {
		goto c
	}
	if uint32(g) < 16448 {
		goto d
	}
	if 32704 <= uint32(g) {
		goto e
	}
	if uint32(l2) <= uint32(e) {
		b = a
		c = a
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	h = t | (g&32704-16448)&65472<<10
b:
	b = h
	c = 3
a:
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	return
d:
	h = (int32(uint32(g&65472)>>6) - 1) & 65535
	goto b
f:
	b = f
	c = 2
	goto a
c:
	f = g & 32767
	if uint32(f) < 16384 {
		goto f
	}
	if f == 32767 {
		goto g
	}
	if uint32(l2) <= uint32(e) {
		b = f
		c = a
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	b = q | f<<16 - 1073741824
	c = 2
	goto a
g:
	if uint32(l2) <= uint32(e) {
		b = f
		c = a
		goto a
	}
	j = l3 + 2
	if uint32(l2) <= uint32(j) {
		b = f
		c = a
		goto a
	}
	k = 1
	o = int32(*(*uint16)(unsafe.Add(d, uint32(l1+j<<(uint(k)%32)))))
	p = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(k)%32)))))
	b = o | p<<16
	c = 2
	goto a
e:
	if uint32(l2) <= uint32(e) {
		b = a
		c = a
		goto a
	}
	l = l3 + 2
	if uint32(l2) <= uint32(l) {
		b = a
		c = a
		goto a
	}
	n = 1
	r = int32(*(*uint16)(unsafe.Add(d, uint32(l1+l<<(uint(n)%32)))))
	s = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(n)%32)))))
	h = r | s<<16
	goto b
}
func Fn478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, g, p, z, e, q, h, r, s, t, u, f, A, n, o int32
	var i, v, w, B, d, C, D, j, k, l, x, E, F int32
	var G, H int64
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z&1 != 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if w != 128 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+3))
	j = D
	k = C
	l = 0
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	x = l0 + 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(F)
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn193(m, 1, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	Fn11168(m, c+4, 8, 1)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e+g<<3))) = G
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = g + 1
	if uint32(h) < uint32(q) {
		goto g
	}
	v = e
h:
	j = v
	k = h
	l = 1
	goto a
g:
	if h == 0 {
		goto i
	}
	s = 3
	t = q << (uint(s) % 32)
	u = 1
	f = h << (uint(s) % 32)
	if uint32(u) <= uint32(f) {
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn10868(m, u, f)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto k
	}
	if uint32(f) < uint32(t) {
		goto l
	}
	o = t
m:
	if o != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	i = n
b:
	if i == 0 {
		goto f
	}
	v = i
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	r = 1
	j = r
	k = h
	l = r
	goto a
j:
	m.StepsLeft = b - 1
	A = Fn1064(m, e, f)
	a = m.M
	b = m.StepsLeft
	i = A
	goto b
k:
	i = 0
	goto b
l:
	o = f
	goto m
n:
	base.MemoryCopy(m, n, e, o)
	goto o
d:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+3)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(B)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	j = d
	k = 2
	l = 1
	goto a
}
func Fn558(m *base.Module, l0 int32, l1 int32) {
	var f uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, t, u, v, w, x, y, g, h, o, p, q, i, z, A int32
	var B, j, r, k, C, l, D, E, d, F, G, n, H, I, e, J int32
	var K, L, N, O, P, Q, R, S int32
	_, _ = B, S
	s = m.G0
	c = s - 32
	m.G0 = c
	t = 0
	u = int32(base.AtomicRmwXchgLane(unsafe.Add(b, _consts[1]), 255, base.Ui32(int32(1))))
	if u == t {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = base.I64_extend_i32_u(c+12) | 154618822656
	m.StepsLeft = a - 1
	Fn538(m, c+4, c+31, 8631045, c+16)
	b = m.M
	a = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn539(m, O, P)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	Q = 0
	R = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(Q)))
	if R != 2 {
		goto b
	}
	S = base.AtomicNotify(m, int32(0), int32(25945316), int32(1))
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = base.I64_extend_i32_u(c+12) | 154618822656
	m.StepsLeft = a - 1
	Fn538(m, c+4, c+31, 8631435, c+16)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn539(m, v, w)
	b = m.M
	a = m.StepsLeft
	x = 0
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(x), base.Ui32(int32(1))))
	if y != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	C = Fn540(m)
	b = m.M
	a = m.StepsLeft
	switch C&255 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto a
	default:
	}
	l = 16
	D = 0
	E = m.G0
	d = E - l
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+7)) = uint8(D)
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = base.I64_extend_i32_u(d+7) | 300647710720
	m.StepsLeft = a - 1
	Fn538(m, c+l, c+31, 8389316, d+8)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + l
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	G = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn539(m, F, G)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	g = -100
j:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[2]))))
	if h == 1 {
		goto k
	}
l:
	if h == 0 {
		goto m
	}
	q = h
n:
	i = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 2 {
		goto o
	}
p:
	B = base.AtomicWait32(m, int32(0), int32(25945316), int32(2), int64(-1))
	j = -100
q:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 1
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[2]))))
	if k != r {
		i = k
		goto c
	}
	if j != 0 {
		j = j + r
		goto q
	}
	i = k
	goto c
k:
	if g != 0 {
		g = g + 1
		goto j
	}
	goto l
d:
	goto g
m:
	o = 0
	p = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(o), base.Ui32(int32(1))))
	if p == o {
		goto d
	}
	q = p
	goto n
o:
	z = 0
	A = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(b, _consts[2])), base.Ui32(int32(2))))
	if A == z {
		goto d
	}
	goto p
i:
	m.StepsLeft = a - 1
	Fn538(m, c+16, c+31, 25335156, 157)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn539(m, L, N)
	b = m.M
	a = m.StepsLeft
	goto a
h:
	n = 16
	H = 1
	I = m.G0
	e = I - n
	m.G0 = e
	*(*uint8)(unsafe.Add(b, uint32(e)+7)) = uint8(H)
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(e+7) | 300647710720
	m.StepsLeft = a - 1
	Fn538(m, c+n, c+31, 8389316, e+8)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + n
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	K = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn539(m, J, K)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, j, d, x, g, k, l, e, c, n, h, o, p, q, r int32
	var s, i, t, u, v int32
	_ = x
	f = l1 + l2
	if uint32(f) < 1073741815 {
		w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		j = 1
		d = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
		x = base.B2i32(d < 0)
		if d < 0 {
			g = w&2147483647 - j
		} else {
			g = j
		}
		k = g << 1
		if uint32(k) < uint32(f) {
			l = f
		} else {
			l = k
		}
		if 536870899 < uint32(g) {
			e = 1073741816
		} else {
			e = l&2147483646 + 2
		}
		if 1073741824 <= uint32(e) {
			m.StepsLeft = a - 1
			Fn624(m, 8518470, 0)
			b = m.M
			a = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = a - 1
			c = Fn909(m, e<<2)
			b = m.M
			a = m.StepsLeft
			n = *(*int32)(unsafe.Add(b, uint32(l0)))
			if d < 0 {
				h = n
			} else {
				h = l0
			}
			if l4 == 0 {
			} else {
				o = l4 << 2
				if o == 0 {
				} else {
					base.MemoryCopy(m, c, h, o)
				}
			}
			if l6 == 0 {
			} else {
				p = l6 << 2
				if p == 0 {
				} else {
					base.MemoryCopy(m, c+l4<<2, l7, p)
				}
			}
			q = l4 + l5
			r = l3 - q
			if l3 == q {
			} else {
				s = r << 2
				if s == 0 {
				} else {
					i = 2
					t = l4 << (uint(i) % 32)
					base.MemoryCopy(m, c+t+l6<<(uint(i)%32), t+h+l5<<(uint(i)%32), s)
				}
			}
			u = l4 + l6 + r
			v = 0
			*(*int32)(unsafe.Add(b, uint32(c+u<<2))) = v
			if d < v {
				m.StepsLeft = a - 1
				Fn1062(m, n)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
			*(*int32)(unsafe.Add(b, uint32(l0))) = c
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e | -2147483648
			m.StepsLeft = a
			return
		}
	} else {
		m.StepsLeft = a - 1
		Fn155(m, 8493326)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, c, k, h, t, u, v, l, d, n, o, p, i, g, w int32
	var x, q, y, z, A, B, C, r, j, D, E, F, e int32
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == f {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	h = l2 - l1
	if 0 < h {
		goto c
	}
d:
	l = l3 - l1
	if l < k {
		goto e
	}
	r = f
f:
	j = l3 - l2
	if 0 < j {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = 0
	e = l0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	if v != h {
		e = f
		goto a
	}
	goto d
e:
	d = k - l
	if 2147483639 <= uint32(d) {
		goto h
	}
	if 11 <= uint32(d) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	i = c + 4
j:
	if d != 0 {
		goto k
	}
l:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(g)
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if x < g {
		goto m
	}
	q = c + 4
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+48))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, d)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if B < 0 {
		goto o
	}
p:
	if d != A {
		e = g
		goto a
	}
	r = g
	goto f
i:
	n = 2147483640
	o = d & n
	m.StepsLeft = b - 1
	p = Fn909(m, o+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o - n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	i = p
	goto j
k:
	base.MemoryFill(m, i, l5, d)
	goto l
m:
	q = w
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+48))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	if F != j {
		e = r
		goto a
	}
	goto b
	goto b
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, r, H, h, s, I, d, f, J, i, K, L, N, O, P int32
	var Q, R, S, T, t, U, u, V, W, X, v, Y, Z, j, k, aa int32
	var ab, e, l, g, n, w, x, ac, ad, y, ae, c, o, af, z, ag int32
	var p, A, ah, ai, aj, B, ak, C, D, E, al int32
	var F int64
	_ = ag
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = G - 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(l2) < uint32(r) {
		goto e
	}
	u = q
f:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if W&2 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = X - 16
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2097152 <= uint32(Y) {
		goto g
	}
	j = v
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == aa {
		goto c
	}
	ab = m.G0
	e = ab - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(l == 25516576)|base.B2i32(l == 25516600) != 0 {
		goto b
	}
	g = l - 16
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&1 != 0 {
		goto b
	}
	if uint32(n) < 2097152 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = int32(uint32(n) >> 21)
	ac = base.I32_div_u_s(w+x+2, int32(3))
	if uint32(ac) <= uint32(w) {
		c = x
		o = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = ad - 16
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	c = int32(uint32(ae) >> 21)
	o = y
d:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	m.StepsLeft = b - 1
	ag = Fn6990(m, l1, k+c, z, e+12)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = c + af + 2
	if p == A {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = aj - 16
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 3
	m.StepsLeft = b - 1
	D = Fn3686(m, ah, ai, l0, B-int32(uint32(ak)>>18)&16376, A<<(uint(C)%32), p<<(uint(C)%32))
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto j
	}
	E = D + c<<3
	*(*int32)(unsafe.Add(a, uint32(E+8))) = p - c - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 16
b:
	m.G0 = e + 16
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(al-8))) = k
c:
	m.StepsLeft = b
	return
e:
	H = m.G1
	h = l2 << 3
	s = r - l2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int64)(unsafe.Add(a, uint32(I+h)))
	if uint64(F) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(F)
	f = d & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if N == 1 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
a:
	t = s - 1
	if t != 0 {
		h = h + 8
		s = t
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = U - 16
	goto f
l:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if P != Q {
		goto a
	}
	goto m
g:
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Z - 16
	goto h
i:
	c = 0
	o = g
	goto d
j:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l1)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, I, g, k, J, d, K, l, L, e, f, N, n, o, p int32
	var O, q, r, s, P, t, u, v, w, Q, R, x, y, i, S, z int32
	var T, U, V, W, A, B, X, Y, Z, aa, h, ab, ac, C, ad, ae int32
	var D, E, j, F, G, af int64
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 48
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = b + 8
	if uint64(l2) <= 2147483647 {
		goto d
	}
	J = m.G0
	d = J - 48
	m.G0 = d
	if uint64(l2) <= 4294967295 {
		goto e
	}
	l = d + 16
	if 10000000000 <= uint64(l2) {
		goto f
	}
	j = l2
	e = l
g:
	F = 100000000
	G = base.I64_div_u_s(j, F)
	f = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	n = base.I32_wrap_i64(j - G*F)
	o = 1000000
	p = base.I32_div_u_s(n, o)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(O)
	q = n - p*o
	r = 10000
	s = base.I32_div_u_s(q, r)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(P)
	t = q - s*r
	u = 65535
	v = 100
	w = base.I32_div_u_s(t&u, v)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((t-w*v)&u<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(R)
	x = e + 10
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	y = d + 16
	m.StepsLeft = c - 1
	i = Fn6707(m, l0, y, x-y, d+8)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto i
	}
j:
	m.G0 = d + 48
	if base.B2i32(i != 0) == 0 {
		C = 0
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	z = b + 24
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	A = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if B == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	X = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, g, l3, z, b+12)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		goto c
	}
	h = 0
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	C = h
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = b + 32
	m.StepsLeft = c
	return C
d:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_wrap_i64(l2)<<(uint(k)%32) | k
	goto l
e:
	m.StepsLeft = c - 1
	K = Fn622(m, d+16, base.I32_wrap_i64(l2))
	a = m.M
	c = m.StepsLeft
	x = K
	goto h
f:
	D = 10000000000
	E = base.I64_div_u_s(l2, D)
	m.StepsLeft = c - 1
	L = Fn622(m, l, base.I32_wrap_i64(E))
	a = m.M
	c = m.StepsLeft
	j = l2 - E*D
	e = L
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto j
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 0 {
		h = 1
		goto a
	}
	m.StepsLeft = c - 1
	aa = Fn1070(m, b+12, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	h = aa
	goto a
b:
	m.StepsLeft = c - 1
	Y = Fn7013(m, l0, l1, g, l3, z, b+12)
	a = m.M
	c = m.StepsLeft
	if Y != 0 {
		goto c
	}
	h = 0
	goto a
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, w, d, g, x, k, h, l, y, n, o, z, p, i int32
	var q, A, r, s, e, B, t, C, u, D, E, v int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c&1 != 0 {
		goto c
	}
	if c&6 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&512 == 0 {
		goto b
	}
	if f&2048 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f&64 != 0 {
		goto e
	}
	d = w
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&1024 != 0 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	p = (z + 208) & 255
	if uint32(g) < 2 {
		e = p
		goto a
	}
	i = d + 2
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	r = q*10 + (A+208)&255
	s = i + 2
	if uint32(s) < uint32(d+g<<1) {
		i = s
		q = r
		goto h
	}
	e = r
a:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = B - 16
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(e) < uint32(C) {
		goto b
	}
	u = e + 1
	if u < 0 {
		goto i
	}
	v = t
j:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
b:
	m.StepsLeft = b
	return 1
c:
	e = int32(uint32(c) >> 1)
	goto a
d:
	e = int32(uint32(f) >> 16)
	goto a
e:
	d = c + 8
	goto f
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = (x - 48) & 255
	if uint32(g) < 2 {
		e = k
		goto a
	}
	h = d + 1
	l = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = l*10 + (y-48)&255
	o = h + 1
	if uint32(o) < uint32(g+d) {
		h = o
		l = n
		goto k
	}
	e = n
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, D+24248, l0)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = E - 16
	goto j
}
func Fn1319(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, K, c, L, N, O, P, Q, s, R, b, S, T, g, U, V int32
	var W, X, Y, Z, t, aa, ab, ac, ad, u, v, w, ae, x, af, ag int32
	var ah, ai, aj, n, ak, al, am, an, ao, i, ap, aq, y, z, e, ar int32
	var as, A, B, at, au, av, o, C, aw, f, ax, D, E, j, ay, p int32
	var h, q, az, aA, F, G, aB, aC, aD, aE, aF, aG, r, aH, aI, H int32
	var I, J, aJ, aK int32
	var k int64
	l = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O+56)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	s = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + s
	R = m.G0
	b = R - 48
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = d - 1
	g = Fn5881(m, l0, 25358736, S, T, l, 512)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if g == l {
		i = l
	} else {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
		if V&15 != 0 {
			i = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
			W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
			X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
			Z = *(*int32)(unsafe.Add(a, uint32(Y)+1004))
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
			t = 44
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + t
			aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
			ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac & 15
			ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
			u = 0
			v = b + 32
			w = 20
			m.StepsLeft = d - 1
			ae = Fn5466(m, l0, v, b+w, b+t, w, b+16)
			a = m.M
			d = m.StepsLeft
			if ae != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(b)+12))
				af = *(*int32)(unsafe.Add(a, uint32(x)))
				ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
				ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
				ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
				m.StepsLeft = d - 1
				aj = Fn5880(m, l0, af, int32(uint32(ag)>>6)&31, v, ah, ai, 0)
				a = m.M
				d = m.StepsLeft
				n = aj
			} else {
				n = u
			}
			ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
			al = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(ak))) = al
			am = *(*int32)(unsafe.Add(a, uint32(b)+36))
			an = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*int32)(unsafe.Add(a, uint32(am))) = an
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
			if n == 0 {
				i = u
			} else {
				m.StepsLeft = d - 1
				Fn5903(m, l0, b+12)
				a = m.M
				d = m.StepsLeft
				ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
				i = ao
			}
		}
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = b + 48
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if i == 0 {
		H = 0
		I = z
		J = y
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
		m.StepsLeft = d - 1
		e = Fn3396(m, l0, 5)
		a = m.M
		d = m.StepsLeft
		if e == 0 {
		} else {
			k = 0
			*(*int64)(unsafe.Add(a, uint32(e))) = k
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
			ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
			as = 0
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ar))
			A = e + 16
			*(*int64)(unsafe.Add(a, uint32(A))) = k
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
			*(*int64)(unsafe.Add(a, uint32(e+24))) = k
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
			*(*int32)(unsafe.Add(a, uint32(A))) = 1
			B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			at = *(*int32)(unsafe.Add(a, uint32(B)+796))
			if at == as {
			} else {
				*(*int32)(unsafe.Add(a, uint32(B)+248)) = e
			}
		}
		au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		av = *(*int32)(unsafe.Add(a, uint32(au)+796))
		if av != 0 {
			o = c + 4
			C = 0
			aw = m.G0
			f = aw - 16
			m.G0 = f
			ax = *(*int32)(unsafe.Add(a, uint32(o)))
			D = *(*int32)(unsafe.Add(a, uint32(ax)+88))
			E = *(*int32)(unsafe.Add(a, uint32(D)+248))
			*(*int32)(unsafe.Add(a, uint32(D)+248)) = C
			if E == C {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(o)))
				ay = *(*int32)(unsafe.Add(a, uint32(j)+1100))
				if 1 < ay {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(j)+160))
					*(*int32)(unsafe.Add(a, uint32(j)+160)) = p + 1
					h = *(*int32)(unsafe.Add(a, uint32(o)))
					q = *(*int32)(unsafe.Add(a, uint32(h)+84))
					az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1304)))
					if az != 0 {
						r = p
					} else {
						aA = *(*int32)(unsafe.Add(a, uint32(h)+1100))
						if aA == 4 {
							r = p
						} else {
							F = 1
							*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(F)
							G = 12
							*(*int32)(unsafe.Add(a, uint32(f)+4)) = h + G
							*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
							aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
							*(*int32)(unsafe.Add(a, uint32(h)+12)) = f + 4
							*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
							aC = *(*int32)(unsafe.Add(a, uint32(h)+88))
							m.StepsLeft = d - 1
							Fn5501(m, aC, h, f+G)
							a = m.M
							d = m.StepsLeft
							aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
							aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
							*(*int32)(unsafe.Add(a, uint32(aD))) = aE
							aF = 0
							*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(aF)
							aG = *(*int32)(unsafe.Add(a, uint32(j)+160))
							r = aG - F
						}
					}
					*(*int32)(unsafe.Add(a, uint32(j)+160)) = r
				}
			}
			m.G0 = f + 16
		} else {
		}
		aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
		H = e
		I = aI
		J = aH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	m.G0 = c + 32
	m.StepsLeft = d
	return H
}
func Fn1381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var q, f, d, r, s, g, t, e, u, h, i, v, j, k, w, l int32
	var n, x, o, p, y, a, b int32
	if uint32(l2) <= uint32(l1) {
		q = 0
		*(*int32)(unsafe.Add(c, uint32(l3))) = q
		return q
	}
	f = 1
	d = l0 + l1<<(uint(f)%32)
	r = int32(*(*uint16)(unsafe.Add(c, uint32(d))))
	if 9 < uint32((r-48)&65535) {
		s = 0
		*(*int32)(unsafe.Add(c, uint32(l3))) = s
		return s
	}
	g = r & 15
	t = l2 - l1
	if uint32(t) <= uint32(l2) {
		e = t
	} else {
		e = 0
	}
	if e == 1 {
		a = g
		b = f
	} else {
		u = int32(*(*uint16)(unsafe.Add(c, uint32(d)+2)))
		if 9 < uint32((u-48)&65535) {
			a = g
			b = f
		} else {
			h = g*10 + u&15
			i = 2
			if e == i {
				a = h
				b = i
			} else {
				v = int32(*(*uint16)(unsafe.Add(c, uint32(d)+4)))
				if 9 < uint32((v-48)&65535) {
					a = h
					b = i
				} else {
					j = h*10 + v&15
					k = 3
					if e == k {
						a = j
						b = k
					} else {
						w = int32(*(*uint16)(unsafe.Add(c, uint32(d)+6)))
						if 9 < uint32((w-48)&65535) {
							a = j
							b = k
						} else {
							l = j*10 + w&15
							n = 4
							if e == n {
								a = l
								b = n
							} else {
								x = int32(*(*uint16)(unsafe.Add(c, uint32(d)+8)))
								if 9 < uint32((x-48)&65535) {
									a = l
									b = n
								} else {
									o = l*10 + x&15
									p = 5
									if e == p {
										a = o
										b = p
									} else {
										y = int32(*(*uint16)(unsafe.Add(c, uint32(d)+10)))
										if 9 < uint32((y-48)&65535) {
											a = o
											b = p
										} else {
											a = o*10 + y&15
											b = 6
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
	*(*int32)(unsafe.Add(c, uint32(l3))) = a
	return b
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, z, A, B, l, C, D, E, e, F, G, H, I, J int32
	var n, h, K, f, L, o, N, O, P, p, Q, R, q, r, i, S int32
	var T, U int32
	var s, t, u, V, W, v, j, w int64
	var X, k, x, g float64
	_, _, _ = D, G, S
	y = m.G0
	c = y - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d != 0 {
		goto d
	}
e:
	n = 16
	h = c + n
	K = m.G0
	f = K - n
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	o = Fn918(m, L, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	t = 1000000000
	u = base.I64_div_u_s(s, t)
	*(*int64)(unsafe.Add(a, uint32(h))) = u
	V = s - u*t
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(V)
g:
	m.G0 = f + 16
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = base.I32_div_s(O, int32(1000))
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	v = base.I64_extend_i32_s(P) + W*1000000
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+67)))
	if Q != 1 {
		goto b
	}
	R = 0
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[7]))))
	if q == R {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p)+64)))
	if uint32(r) <= 255 {
		goto h
	}
	m.StepsLeft = b - 1
	X = m.T0[q].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(v), r, l0)
	a = m.M
	b = m.StepsLeft
	k = base.F64_div(X, float64(1000))
	if base.F64_le(base.F64_abs(k), float64(8.64e+15)) == 0 {
		goto c
	}
	x = float64(0)
	if base.F64_eq(k, x) != 0 {
		g = x
		goto a
	}
	g = base.F64_add(base.F64_trunc(k), float64(0))
a:
	*(*float64)(unsafe.Add(a, uint32(l2))) = g
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto i
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
d:
	z = 8503635
	A = 8402064
	B = c + 12
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(C) <= uint32(l) {
		goto k
	}
l:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = E + l*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(J))
	goto e
k:
	m.StepsLeft = b - 1
	Fn5250(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
f:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N+40))) = o
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
b:
	j = base.I64_div_s(v, int64(1000))
	w = j >> 63
	if 8640000000000000 < uint64(j^w-w) {
		goto c
	}
	g = base.F64_convert_i64_s(j)
	goto a
i:
	S = 8
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	U = T - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(U))
	goto j
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, h, r, e, i, s, t, j, f, u, v, w, x, k, l int32
	var y, z, A, B, n, g, o, p int32
	var C, q, D int64
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto d
	}
e:
	m.G0 = b - -64
	m.StepsLeft = c
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = r
	i = h << 4
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500586
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if q == D {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = q
a:
	j = e + 8
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	switch f & 7 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
b:
	o = 16
	p = i - o
	if p != 0 {
		e = e + o
		i = p
		goto f
	}
	goto e
c:
	if g == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	goto b
h:
	l = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f ^ l
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 0 {
		goto i
	}
	n = 2
j:
	g = n
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = c - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w != 0 {
		goto k
	}
	k = 2
l:
	g = k
	goto c
k:
	k = x
	goto l
i:
	n = B | l
	goto j
}
func Fn1608(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, f, g, s, j, k, l, t, n, h, o, p, u, q, i int32
	var b, e, v int64
	var d float64
	r = m.G0
	f = r - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g-8)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto c
	}
	k = 8637704
d:
	b = *(*int64)(unsafe.Add(a, uint32(k)))
	if b&-4294967296 == -489626271744 {
		goto e
	}
	if 18446743528248705023 < uint64(b) {
		e = b
		goto a
	}
	d = base.F64_reinterpret_i64(b)
	h = 0
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == h)|base.B2i32(9218868437227405311 < uint64(b&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == h)|base.F64_ne(d, base.F64_trunc(d))) == h {
		goto f
	}
	if base.F64_eq(d, d) != 0 {
		e = b
		goto a
	}
	e = 9221120237041090560
a:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e
	o = 8
	if uint32(j) <= 1 {
		goto g
	}
	p = g + o
h:
	m.StepsLeft = c - 1
	u = Fn1607(m, s, l0, f+o, p)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		i = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(q-8)))
	*(*int64)(unsafe.Add(a, uint32(q-16))) = v
	i = 1
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return i
c:
	k = g
	goto d
e:
	l = base.I32_wrap_i64(b)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t&8 != 0 {
		e = b
		goto a
	}
	m.StepsLeft = c - 1
	n = Fn6706(m, l0, l)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		e = base.I64_extend_i32_u(n) | -489626271744
		goto a
	}
	i = 0
	goto b
f:
	e = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto a
g:
	p = 8637704
	goto h
}
func Fn1626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, c, e, h, o, f, d, p, q, i, j, r, s, t, u int32
	var k, l, v, w, g, A, x, B, C, y int32
	var D, E, F int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == z {
		goto d
	}
	x = n
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(B+x<<3))) = F
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C + y
	m.StepsLeft = b
	return y
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == l0+16 {
		f = 8
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto b
	}
	if 134217727 < uint32(e) {
		g = 0
		goto a
	}
	h = 1
	o = e << 4
	f = e<<(uint(h)%32) | base.B2i32(7 < uint32(h<<(uint(0-base.I32_clz(o-h))%32)-o))
b:
	m.StepsLeft = b - 1
	d = Fn1061(m, f<<3)
	a = m.M
	b = m.StepsLeft
	if l0+16 == c {
		goto f
	}
	t = 0
	if d == t {
		g = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = 1
a:
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = A
	goto e
f:
	p = 0
	if d == p {
		g = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto c
	}
	i = d
	j = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	r = 8
	s = j + r
	if uint32(s) < uint32(c+q<<3) {
		i = i + r
		j = s
		goto j
	}
	goto c
g:
	k = c
	l = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	v = 8
	w = k + v
	if uint32(w) < uint32(c+u<<3) {
		k = w
		l = l + v
		goto k
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var v, e, k, f, w, l, n, o int32
	var d, p, x, b, q, r, g, c float64
	var h, j, s, t, u int64
	v = m.G0
	e = v - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = l1
	d = math.Float64frombits(uint64(0xfff0000000000000))
	f = l2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int64)(unsafe.Add(i, uint32(f)))
	if uint64(h) <= 18446743536838639615 {
		goto d
	}
	m.StepsLeft = a - 1
	w = Fn1672(m, l0, f, e+8)
	i = m.M
	a = m.StepsLeft
	if w == 0 {
		goto e
	}
	x = *(*float64)(unsafe.Add(i, uint32(e)+8))
	b = x
f:
	if base.F64_ne(b, b) != 0 {
		goto g
	}
	if base.F64_lt(d, b) != 0 {
		g = b
		goto a
	}
	if base.F64_eq(d, b) != 0 {
		goto h
	}
	q = d
i:
	if base.I64_reinterpret_f64(d) < 0 {
		goto j
	}
	r = d
k:
	g = r
a:
	l = k - 1
	if l != 0 {
		k = l
		d = g
		f = f + 8
		goto c
	}
	c = g
l:
	n = 0
	j = base.I64_reinterpret_f64(c)
	s = j & 9223372036854775807
	t = 9218868437227405312
	if base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(j == int64(-9223372036854775807-1))|base.B2i32(s == t)|base.B2i32(uint64(t) < uint64(s)))|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) != 0 {
		goto m
	}
	u = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
n:
	*(*int64)(unsafe.Add(i, uint32(l2))) = u
	o = 1
o:
	m.G0 = e + 16
	m.StepsLeft = a
	return o
e:
	o = 0
	goto o
b:
	c = math.Float64frombits(uint64(0xfff0000000000000))
	goto l
d:
	if uint64(h) < 18446743528248705024 {
		goto p
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(h))
q:
	b = p
	goto f
p:
	p = base.F64_reinterpret_i64(h)
	goto q
g:
	g = b
	goto a
h:
	q = b
	goto i
j:
	r = q
	goto k
m:
	u = j
	goto n
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var w, e, k, f, x, l, n, o int32
	var d, p, y, b, q, r, s, i, c float64
	var g, j, t, u, v int64
	w = m.G0
	e = w - 16
	m.G0 = e
	if l1 == 0 {
		goto a
	}
	k = l1
	d = math.Float64frombits(uint64(0x7ff0000000000000))
	f = l2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int64)(unsafe.Add(h, uint32(f)))
	if uint64(g) <= 18446743536838639615 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn1672(m, l0, f, e+8)
	h = m.M
	a = m.StepsLeft
	if x == 0 {
		goto d
	}
	y = *(*float64)(unsafe.Add(h, uint32(e)+8))
	b = y
e:
	if base.F64_eq(d, b) != 0 {
		goto f
	}
	q = d
g:
	if base.I64_reinterpret_f64(b) == int64(-9223372036854775807-1) {
		goto h
	}
	r = d
i:
	if base.F64_gt(d, b) != 0 {
		goto j
	}
	s = r
k:
	if base.F64_ne(b, b) != 0 {
		goto l
	}
	i = s
m:
	l = k - 1
	if l != 0 {
		k = l
		d = i
		f = f + 8
		goto b
	}
	c = i
n:
	n = 0
	j = base.I64_reinterpret_f64(c)
	t = j & 9223372036854775807
	u = 9218868437227405312
	if base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(j == int64(-9223372036854775807-1))|base.B2i32(t == u)|base.B2i32(uint64(u) < uint64(t)))|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) != 0 {
		goto o
	}
	v = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
p:
	*(*int64)(unsafe.Add(h, uint32(l2))) = v
	o = 1
q:
	m.G0 = e + 16
	m.StepsLeft = a
	return o
d:
	o = 0
	goto q
a:
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	goto n
c:
	if uint64(g) < 18446743528248705024 {
		goto r
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(g))
s:
	b = p
	goto e
r:
	p = base.F64_reinterpret_i64(g)
	goto s
f:
	q = b
	goto g
h:
	r = q
	goto i
j:
	s = b
	goto k
l:
	i = b
	goto m
o:
	v = j
	goto p
}
func Fn1750(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, Z, aa, l, x, ab, e, d, i, y, n, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, z, o, A, f, al, am, c, an, g, B, p int32
	var C, j, D, E, F, G, q, H, I, J, ao, K, L, N, O, P int32
	var r, s, t, Q, ap, R, S, T, u, v, U, aq, ar, V, W, as int32
	var at, k, au, X, av, w int32
	_ = au
	Y = m.G0
	h = Y - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25377440
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto d
	}
	w = l
e:
	if w != 12 {
		goto f
	}
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
d:
	ab = m.G1
	e = l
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if am == e {
		goto k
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
		goto l
	}
	j = C & B
m:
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
		goto n
	}
	I = 0
o:
	J = g + I<<2
	if j == q&-2 {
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
	r = 2
	s = P
	t = N
	Q = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto s
	}
t:
	R = (r + t) & L
	S = g + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		r = r + 1
		s = T
		t = R
		Q = S
		goto r
	}
a:
	X = e + 12
	if uint32(X) < uint32(l+x*12) {
		e = X
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = av
	goto e
i:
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
		goto u
	}
v:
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
	goto j
u:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ag != ah {
		o = d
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
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = ar - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ao == p {
		u = q
		v = G
		goto c
	}
	goto q
s:
	ap = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if ap == p {
		u = s
		v = Q
		goto c
	}
	goto t
w:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + U
	goto x
y:
	k = V << (uint(32-as) % 32)
	goto z
f:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1751(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, Z, aa, l, x, ab, e, d, i, y, n, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, z, o, A, f, al, am, c, an, g, B, p int32
	var C, j, D, E, F, G, q, H, I, J, ao, K, L, N, O, P int32
	var r, s, t, Q, ap, R, S, T, u, v, U, aq, ar, V, W, as int32
	var at, k, au, X, av, w int32
	_ = au
	Y = m.G0
	h = Y - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25375684
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto d
	}
	w = l
e:
	if w != 4 {
		goto f
	}
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
d:
	ab = m.G1
	e = l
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if am == e {
		goto k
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
		goto l
	}
	j = C & B
m:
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
		goto n
	}
	I = 0
o:
	J = g + I<<2
	if j == q&-2 {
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
	r = 2
	s = P
	t = N
	Q = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto s
	}
t:
	R = (r + t) & L
	S = g + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		r = r + 1
		s = T
		t = R
		Q = S
		goto r
	}
a:
	X = e + 4
	if uint32(X) < uint32(l+x<<2) {
		e = X
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = av
	goto e
i:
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
		goto u
	}
v:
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
	goto j
u:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ag != ah {
		o = d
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
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = ar - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ao == p {
		u = q
		v = G
		goto c
	}
	goto q
s:
	ap = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if ap == p {
		u = s
		v = Q
		goto c
	}
	goto t
w:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + U
	goto x
y:
	k = V << (uint(32-as) % 32)
	goto z
f:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, e, g, s, k, d, h, l, n, o, i, f, t int32
	var p, u int64
	var v, q, j float64
	r = m.G0
	b = r - 48
	m.G0 = b
	if uint32(l1) <= uint32(l0) {
		d = l0
		goto a
	}
	e = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= g {
		goto e
	}
	if g != -96 {
		d = e
		goto a
	}
f:
	k = e + 1
	if k != l1 {
		e = k
		goto d
	}
	d = l1
a:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(h)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	l = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	n = l1 - d
	m.StepsLeft = c - 1
	v = Fn10893(m, b+8, d, n, b+l)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h < o {
		goto g
	}
	if uint32(n) < 8 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = d + (base.B2i32(i == 45) | base.B2i32(i == 43))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(t != 73)|base.B2i32(uint32(l1-f) < 8) != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	if u != 8751735898823355977 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 8
	if i == 45 {
		goto h
	}
	q = math.Float64frombits(uint64(0x7ff0000000000000))
i:
	j = q
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return j
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))))
	if s != 0 {
		goto f
	}
	d = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + o
	j = v
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	j = float64(0)
	goto c
h:
	q = math.Float64frombits(uint64(0xfff0000000000000))
	goto i
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h := m.M
	var ad, n, D, E, ae, o, i, w, F, G, x, H, j, I, J, f int32
	var y, K int32
	var p, z, q, A, L int64
	var N, af, c, O, r, B, P, a, C, ag, Q, R, s, S, t, d float64
	var T, U, V, W, k, l, X, u, e, Y, Z, aa, b, ab, ac, v float64
	ad = m.G0
	n = ad - 16
	m.G0 = n
	if l1 == 0 {
		goto g
	}
	D = l2 + 16
	p = *(*int64)(unsafe.Add(h, uint32(D)))
	if uint64(p) <= 18446743536838639615 {
		goto h
	}
	E = 0
	m.StepsLeft = g - 1
	ae = Fn1672(m, l0, D, n+8)
	h = m.M
	g = m.StepsLeft
	if ae == E {
		K = E
		goto i
	}
	af = *(*float64)(unsafe.Add(h, uint32(n)+8))
	c = af
j:
	z = base.I64_reinterpret_f64(c)
	o = base.I32_wrap_i64(int64(uint64(z)>>32)) & 2147483647
	if 1072693249 <= uint32(o|base.B2i32(base.I32_wrap_i64(z) != 0)) {
		goto k
	}
	if o == 1072693248 {
		goto l
	}
	if base.B2i32(uint32(o) < 1043333120)&base.F64_gt(base.F64_add(c, float64(1e+300)), float64(0)) != 0 {
		v = c
		goto b
	}
	r = base.F64_abs(c)
	B = base.F64_add(r, r)
	P = base.F64_sub(float64(1), r)
	if uint32(o) <= 1071644671 {
		goto m
	}
	a = base.F64_div(B, P)
n:
	C = float64(0)
	q = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(q) >> 32))
	if i <= 1071284857 {
		goto o
	}
	if uint64(q) < 9218868437227405312 {
		goto p
	}
	b = base.F64_add(a, a)
a:
	ab = base.F64_mul(b, float64(0.5))
	if z < 0 {
		goto q
	}
	ac = ab
r:
	v = ac
b:
	*(*float64)(unsafe.Add(h, uint32(l2))) = v
s:
	K = 1
i:
	m.G0 = n + 16
	m.StepsLeft = g
	return K
g:
	*(*int64)(unsafe.Add(h, uint32(l2))) = 9221120237041090560
	goto s
h:
	if uint64(p) < 18446743528248705024 {
		goto t
	}
	N = base.F64_convert_i32_s(base.I32_wrap_i64(p))
u:
	c = N
	goto j
t:
	N = base.F64_reinterpret_i64(p)
	goto u
k:
	O = base.F64_sub(c, c)
	v = base.F64_div(O, O)
	goto b
l:
	v = base.F64_div(c, float64(0))
	goto b
m:
	a = base.F64_add(B, base.F64_div(base.F64_mul(r, B), P))
	goto n
c:
	b = aa
	goto a
d:
	u = base.F64_div(k, base.F64_add(k, float64(2)))
	e = base.F64_mul(u, u)
	Y = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if y == 0 {
		goto v
	}
	Z = base.F64_convert_i32_s(y)
	aa = base.F64_sub(base.F64_mul(Z, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(l, base.F64_add(base.F64_add(X, base.F64_mul(Z, float64(1.9082149292705877e-10))), base.F64_mul(u, base.F64_add(l, Y)))), k))
	goto c
e:
	j = H & 1048575
	if uint32(j) <= 434333 {
		goto w
	}
	I = int32(uint32(1048576-j) >> 2)
	J = j | 1071644672
	f = x - 1022
x:
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(J)<<32|L&4294967295), float64(-1))
	T = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	if I != 0 {
		k = d
		y = f
		l = T
		X = t
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto y
	}
	V = base.F64_mul(T, base.F64_add(base.F64_mul(d, float64(-0.6666666666666666)), float64(1)))
	if f == 0 {
		goto z
	}
	W = base.F64_convert_i32_s(f)
	b = base.F64_sub(base.F64_mul(W, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(V, base.F64_add(t, base.F64_mul(W, float64(1.9082149292705877e-10)))), d))
	goto a
A:
	x = int32(uint32(i) >> 20)
	H = i
	t = C
	L = q
	goto e
f:
	R = float64(1)
	s = base.F64_add(a, R)
	A = base.I64_reinterpret_f64(s)
	G = base.I32_wrap_i64(A >> 52)
	if 1023 < G {
		goto B
	}
	S = base.F64_sub(a, base.F64_add(s, float64(-1)))
C:
	x = G
	H = base.I32_wrap_i64(int64(uint64(A) >> 32))
	t = base.F64_div(S, s)
	L = A
	goto e
p:
	if 4845873199050653695 < uint64(q) {
		goto A
	}
	goto f
D:
	if 3218259651 < uint32(i-1) {
		goto f
	}
	k = a
	y = 0
	l = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	X = C
	goto d
o:
	w = i & 2147483647
	if 1072693248 <= uint32(w) {
		goto E
	}
	if 1042284543 < uint32(w) {
		goto D
	}
	F = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == F)|base.B2i32(1016070144 <= uint32(w)) == F {
		goto F
	}
	b = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto a
E:
	if base.F64_eq(a, float64(-1)) == 0 {
		Q = base.F64_sub(a, a)
		b = base.F64_div(Q, Q)
		goto a
	}
	ag = *(*float64)(unsafe.Add(h, _consts[9]))
	b = base.F64_div(float64(-1.8014398509481984e+16), ag)
	goto a
F:
	b = a
	goto a
B:
	S = base.F64_add(base.F64_sub(a, s), R)
	goto C
w:
	I = j
	J = j | 1072693248
	f = x - 1023
	goto x
y:
	if f == 0 {
		aa = C
		goto c
	}
	U = base.F64_convert_i32_s(f)
	b = base.F64_add(base.F64_mul(U, float64(0.6931471803691238)), base.F64_add(t, base.F64_mul(U, float64(1.9082149292705877e-10))))
	goto a
z:
	b = base.F64_sub(d, V)
	goto a
v:
	b = base.F64_sub(k, base.F64_sub(l, base.F64_mul(u, base.F64_add(l, Y))))
	goto a
q:
	ac = base.F64_neg(ab)
	goto r
}
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, l, n, o, p, f, q, g, r, s, t, u, v, h, i int32
	var j, k, b, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int64
	e = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t-d) <= 11 {
		goto b
	}
	h = d
c:
	i = h + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(d) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(d+12) {
		goto e
	}
	f = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 12
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	o = Fn1105(m, e, 12)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = p
		goto f
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	u = Fn1106(m, e, 12)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = v
		goto c
	}
	m.StepsLeft = c
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto g
	}
	k = 2
h:
	b = d<<1 + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(H)
	m.StepsLeft = c
	return 1
g:
	k = j
	goto h
}
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, d, s, i, t, j, e, k, l, u, v, n, w, x, o int32
	var p, y, z, f, g, h int32
	var q int64
	r = m.G0
	b = r - 32
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	d = 8637704
c:
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	if q&-4294967296 != -498216206336 {
		goto d
	}
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if u&48 != 0 {
		goto f
	}
	n = 0
	m.StepsLeft = c - 1
	w = Fn5034(m, l0, b+28, b+19)
	a = m.M
	c = m.StepsLeft
	if w == n {
		p = n
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	o = x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(o)&255 | -515396075520
	p = 1
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = z
	g = p
	h = y
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return g
b:
	d = l2 + 16
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	s = Fn6542(m, l0, d, b+20)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8514099
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if i != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	f = t
	g = 0
	h = l0 + 12
	goto a
i:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto j
e:
	f = k
	g = 0
	h = j
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	o = base.B2i32(v&2 == 0)
	goto h
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w int32
	var x, e, y, z, f, A int64
	_, _, _, _ = n, q, t, w
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if h == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		y = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == y {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	z = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if j == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		A = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == A {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = c - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, l2)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = c - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+44, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w int32
	var x, e, y, z, f, A int64
	_, _, _, _ = i, o, t, w
	d = m.G0
	b = d + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = c - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	x = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if k == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		y = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == y {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = c - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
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
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		A = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == A {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, l2)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = c - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+52, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, d, p, D, q, E, F, G, H, I, J, c int32
	var j, K, r, L, s, t, N, O, u, v, P, Q, f, e, g, R int32
	var S, h, T, U, k, l, V, w, W, X, x, Y, Z, n, aa, y int32
	var ab, o int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if A&48 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 25437567 {
		goto c
	}
	d = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if D&48 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if E != 25437567 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+672))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if G == I {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if J != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c == 0 {
		f = c
		goto a
	}
	j = c & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K != 0 {
		f = c
		goto a
	}
	r = j - -64
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(c)>>6)&16380-256)))))
	s = int32(uint32(c) >> 3)
	if int32(uint32(L)>>(uint(s)%32))&1 != 0 {
		f = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if N != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if O == 1 {
		f = c
		goto a
	}
	u = 1
	v = s&131071 + u
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(Q)>>(uint(v)%32))&u == P {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	e = f
b:
	if e != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = U
	m.StepsLeft = b - 1
	k = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	if g != 0 {
		goto n
	}
	y = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y
	if n == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+792))
	*(*int32)(unsafe.Add(a, uint32(n)+792)) = ab - 1
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	o = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(o) | -498216206336
	goto e
g:
	e = d
	goto b
h:
	e = d
	goto b
i:
	e = d
	goto b
j:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto b
k:
	if d != e {
		d = e
		goto f
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(k) | -498216206336
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	if g != 0 {
		goto q
	}
	w = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w
	if l != 0 {
		goto s
	}
	x = g
t:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Z = Fn1079(m, Y, l0, l2)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto d
	}
	goto e
q:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = V
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(l)+792))
	*(*int32)(unsafe.Add(a, uint32(l)+792)) = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = X
	goto t
n:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = aa
	goto o
p:
	m.StepsLeft = b
	return 0
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, c, A, o, k, B, C, D, d, p, f, q, i, E, r int32
	var F, G, H, l, n, I, J, K, L, s, j, N, t, u, v, w int32
	var O, g, P, Q, x, R, S, e int32
	var y, T int64
	_ = N
	h = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < A {
		e = h
		goto a
	}
	if 12 <= uint32(l2) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if o != 0 {
		l = o
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	B = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[10])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))))
	m.StepsLeft = b - 1
	d = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = h
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	e = h
	goto a
b:
	n = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < I {
		e = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+228))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, c+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if J != 0 {
		goto f
	}
	s = 0
g:
	j = l2 + s + 1
	N = base.B2i32(13 < uint32(j))
	if 13 < uint32(j) {
		goto h
	}
	t = 3
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	u = j << 2
	if 13 < uint32(j) {
		goto j
	}
	v = u
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 8576803
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	w = 1
	m.StepsLeft = b - 1
	Fn361(m, c+40, c+8, l1, c, w, l)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if O == w {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	e = n
	goto a
n:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	if i == 0 {
		l = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 1
	F = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(r)))
	if F == r {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	l = H
	goto b
q:
	q = 4
	m.StepsLeft = b - 1
	Fn193(m, q, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn349(m, G)
	a = m.M
	b = m.StepsLeft
	goto p
f:
	s = 13
	goto g
h:
	t = 4
	goto i
j:
	v = u - 52
	goto k
r:
	m.StepsLeft = b - 1
	P = Fn356(m, g)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = 1
	R = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q))), base.Ui32(x)))
	if R == x {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	e = P
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g != 0 {
		goto r
	}
	goto m
s:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn349(m, S)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, y, f, r, V, W, X, z, Y, g, A, Z, s, B, d, k int32
	var h, n, aa, t, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, o, u int32
	var al, C, D, am, l, an, ao, e, ap, aq, c, ar, as, E, F, at int32
	var G, au, av, aw, H, I, J, ax, ay, az, v, K, i, p, aA, w int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, L, N int32
	var O, aP, aQ, P, aR, aS, aT, aU, aV, Q, aW, x, R, j int32
	var aX, S, T, aY, q int64
	U = m.G0
	y = 16
	f = U - y
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + y
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(r)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V+56)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+920))
	if X != 0 {
		goto e
	}
	z = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	m.StepsLeft = b - 1
	A = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if A == z {
		goto f
	}
	d = A
g:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if ab == 0 {
		goto a
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ad == 1 {
		goto h
	}
i:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, h, ak)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	u = d
j:
	m.G0 = g + 16
	if u == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+72))
	C = *(*int32)(unsafe.Add(a, uint32(al+56)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+920))
	*(*int32)(unsafe.Add(a, uint32(C)+920)) = u
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn6637(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
e:
	l = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(an+56)))
	e = *(*int32)(unsafe.Add(a, uint32(ao)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn2301(m, l0, f+4, 8457351)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		j = l
		goto b
	}
	aq = m.G0
	c = aq - 48
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if ar == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as
	E = 24
	F = l0 + E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	av = *(*int32)(unsafe.Add(a, uint32(au)+1856))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	H = Fn5545(m, av, l0, c+44, aw)
	a = m.M
	b = m.StepsLeft
	I = l0 + G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + E
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	if H != 0 {
		goto m
	}
	L = J
	N = I
	O = 0
n:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	P = O
o:
	m.G0 = c + 48
	if P == 0 {
		j = l
		goto b
	}
	T = -523986010112
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aR == 1 {
		goto p
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	if Q < 0 {
		q = T
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+100))
	x = 0
	m.StepsLeft = b - 1
	R = Fn5972(m, l0, aW, x, Q, x)
	a = m.M
	b = m.StepsLeft
	if R == x {
		j = l
		goto b
	}
	q = base.I64_extend_i32_u(R) | -489626271744
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
	j = 1
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = 0
	m.StepsLeft = b - 1
	B = Fn5610(m, Z, s, 128, s, l0)
	a = m.M
	b = m.StepsLeft
	if B == s {
		u = z
		goto j
	}
	d = B
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto a
	}
	goto i
k:
	j = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = 1
	goto o
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	az = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	v = Fn5553(m, l0, c+32, c+20, az, e)
	a = m.M
	b = m.StepsLeft
	if v != -1 {
		goto t
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = aO
	N = aN
	O = base.B2i32(v != -1)
	goto n
t:
	if v != 1 {
		goto s
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = K
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == K {
		goto c
	}
	p = i & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if aA != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aB == 0 {
		goto c
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aD == 1 {
		goto v
	}
w:
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, i, aK)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto u
v:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto c
	}
	goto w
p:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aS&1 != 0 {
		q = T
		goto d
	}
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+uint32(_consts[14]))))
	q = aY | -489626271744
	goto d
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, y, f, r, W, X, Y, z, Z, g, A, aa, s, B, d, k int32
	var h, n, ab, t, ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, u int32
	var am, C, D, an, l, ao, ap, e, aq, ar, c, as, at, E, F, au int32
	var G, av, aw, ax, H, I, J, ay, az, aA, v, K, i, p, aB, w int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, L, N int32
	var O, aQ, aR, P, aS, aT, aU, aV, aW, x, Q, aX, R, S, j int32
	var aY, T, U, aZ, q int64
	V = m.G0
	y = 16
	f = V - y
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + y
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aY == -506806140923))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	W = *(*int32)(unsafe.Add(a, uint32(r)+72))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+920))
	if Y != 0 {
		goto e
	}
	z = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	m.StepsLeft = b - 1
	A = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if A == z {
		goto f
	}
	d = A
g:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = T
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
	n = h & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if ab != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if ac == 0 {
		goto a
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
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
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	u = d
j:
	m.G0 = g + 16
	if u == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+72))
	C = *(*int32)(unsafe.Add(a, uint32(am+56)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+920))
	*(*int32)(unsafe.Add(a, uint32(C)+920)) = u
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6637(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	l = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	e = *(*int32)(unsafe.Add(a, uint32(ap)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn2301(m, l0, f+4, 8457324)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		j = l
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
	E = 24
	F = l0 + E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+1856))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	H = Fn5545(m, aw, l0, c+44, ax)
	a = m.M
	b = m.StepsLeft
	I = l0 + G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + E
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	if H != 0 {
		goto m
	}
	L = J
	N = I
	O = 0
n:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	P = O
o:
	m.G0 = c + 48
	if P == 0 {
		j = l
		goto b
	}
	U = -523986010112
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aS == 1 {
		goto p
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if x < 0 {
		q = U
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = 0
	m.StepsLeft = b - 1
	S = Fn5972(m, l0, Q, x, aX-x, R)
	a = m.M
	b = m.StepsLeft
	if S == R {
		j = l
		goto b
	}
	q = base.I64_extend_i32_u(S) | -489626271744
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
	B = Fn5610(m, aa, s, 128, s, l0)
	a = m.M
	b = m.StepsLeft
	if B == s {
		u = z
		goto j
	}
	d = B
	goto g
h:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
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
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = 1
	goto o
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	az = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	v = Fn5553(m, l0, c+32, c+20, aA, e)
	a = m.M
	b = m.StepsLeft
	if v != -1 {
		goto t
	}
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = aP
	N = aO
	O = base.B2i32(v != -1)
	goto n
t:
	if v != 1 {
		goto s
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = K
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == K {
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
		goto v
	}
w:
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
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aG != aI {
		goto c
	}
	goto w
p:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aT&1 != 0 {
		q = U
		goto d
	}
	goto q
r:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14]))))
	q = aZ | -489626271744
	goto d
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457633)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 2 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457612)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 3 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457591)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 4 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457570)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 5 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457549)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 6 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+44))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457528)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 7 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+52))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457507)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 8 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457486)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 9 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+64))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+68))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, f, q, U, V, W, y, X, g, z, Y, r, A, d, k int32
	var h, n, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, t int32
	var ak, B, C, al, l, am, an, e, ao, ap, c, aq, ar, D, E, as int32
	var F, at, au, av, G, H, I, aw, ax, ay, u, J, i, p, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, L int32
	var N, aO, aP, O, aQ, aR, aS, P, w, aT, aU, Q, aV, aW, R, j int32
	var aX, S int64
	T = m.G0
	x = 16
	f = T - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + x
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(q)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+920))
	if W != 0 {
		goto d
	}
	y = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if z == y {
		goto i
	}
	d = z
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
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
	n = h & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, h, aj)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = o
	t = d
m:
	m.G0 = g + 16
	if t == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+920))
	*(*int32)(unsafe.Add(a, uint32(B)+920)) = t
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn6637(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	l = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	e = *(*int32)(unsafe.Add(a, uint32(an)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn2301(m, l0, f+4, 8457465)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		j = l
		goto b
	}
	ap = m.G0
	c = ap - 48
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	D = 24
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1856))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+108)))
	m.StepsLeft = b - 1
	G = Fn5545(m, au, l0, c+44, av)
	a = m.M
	b = m.StepsLeft
	H = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	if G != 0 {
		goto p
	}
	K = I
	L = H
	N = 0
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	O = N
r:
	m.G0 = c + 48
	if O == 0 {
		j = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aQ == 1 {
		goto s
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aS) < 10 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w < 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+76))
	m.StepsLeft = b - 1
	Q = Fn5972(m, l0, aT, w, aU-w, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto h
	}
	j = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = 0
	m.StepsLeft = b - 1
	A = Fn5610(m, Y, r, 128, r, l0)
	a = m.M
	b = m.StepsLeft
	if A == r {
		t = y
		goto m
	}
	d = A
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto a
	}
	goto l
n:
	j = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	goto r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(e)+112))
	m.StepsLeft = b - 1
	u = Fn5553(m, l0, c+32, c+20, ay, e)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto u
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aN
	L = aM
	N = base.B2i32(u != -1)
	goto q
u:
	if u != 1 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = J
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if i == J {
		goto c
	}
	p = i & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, i, aJ)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto c
	}
	goto x
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	j = 1
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	R = aW
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto f
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aR&1 != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var h, K, t, d, u, v, w, i, L, x, y, z, g, j, k, l int32
	var A, B, C, n, D, o, E, F, p, q, G, H, r, I, s, J int32
	var b, c int32
	var e, N, O int64
	h = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == h {
		b = h
		c = h
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_wrap_i64(e)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	v = 32 - u
	if d != 0 {
		goto c
	}
	w = 0
d:
	i = d + w<<2
	if e&-4294967296 == -485331304448 {
		goto e
	}
	x = -1640531527
	y = (base.I32_wrap_i64(int64(uint64(e)>>32)) ^ base.I32_rotl(t*x, int32(5))) * x
f:
	z = y * -1640531527
	if uint32(z) <= 1 {
		goto g
	}
	g = z & -2
h:
	j = int32(uint32(g) >> (uint(u) % 32))
	k = i + j<<4
	l = d + j<<2
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		b = k
		c = l
		goto a
	}
	if g == A&-2 {
		goto i
	}
j:
	B = -1
	C = int32(int64(B<<(uint(v)%32)) ^ int64(B))
	n = C & (j + 1)
	D = i + n<<4
	o = d + n<<2
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E == 0 {
		b = D
		c = o
		goto a
	}
	F = n
	p = 2
	q = D
	G = E
	H = o
k:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if g == G&-2 {
		goto l
	}
b:
	r = (F + p) & C
	I = i + r<<4
	s = d + r<<2
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		F = r
		p = p + 1
		q = I
		G = J
		H = s
		goto k
	}
	b = I
	c = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = f
	return
c:
	w = int32(1) << (uint(v) % 32)
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(t)+8))
	y = L
	goto f
g:
	g = -2
	goto h
i:
	N = *(*int64)(unsafe.Add(a, uint32(k)))
	if N == e {
		b = k
		c = l
		goto a
	}
	goto j
l:
	O = *(*int64)(unsafe.Add(a, uint32(q)))
	if O == e {
		b = q
		c = H
		goto a
	}
	goto b
	goto b
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, c, h, I, t, u, x, f, y, i, J, K, j, L, d int32
	var k, v, z, l, g, A, n, o, N, B, C, D, p, q, O, E int32
	var F, r, P, G, Q, w, s, R, S int32
	var T, U int64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto h
	}
	c = l0 + 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	t = I + h*12
	u = *(*int32)(unsafe.Add(a, uint32(t-4)))
	x = t - 8
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(u) < uint32(f) {
		goto g
	}
	if f == u {
		goto b
	}
	y = u - f
	if uint32(y) < uint32(l1) {
		goto i
	}
	i = l1
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = i + f
	J = *(*int32)(unsafe.Add(a, uint32(t-12)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K + i
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return J + f
b:
	m.StepsLeft = b - 1
	j = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == h {
		goto l
	}
	G = h
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Q + G*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	if uint32(e) < uint32(l1) {
		goto n
	}
	s = l1
o:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S + s
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	m.StepsLeft = b
	return j
i:
	i = y
	goto j
k:
	m.StepsLeft = b
	return 0
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == l0+16 {
		l = 2
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == 0 {
		l = 1
		goto c
	}
	if 89478485 < uint32(k) {
		goto p
	}
	v = 1
	z = k * 24
	l = k<<(uint(v)%32) | base.B2i32(11 < uint32(v<<(uint(0-base.I32_clz(z-v))%32)-z))
c:
	m.StepsLeft = b - 1
	g = Fn1061(m, l*12)
	a = m.M
	b = m.StepsLeft
	if l0+16 == d {
		goto q
	}
	if g == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	r = 1
a:
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = P
	goto m
p:
	r = 0
	goto a
q:
	if g == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		goto d
	}
	n = g
	o = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = T
	B = 12
	C = o + B
	if uint32(C) < uint32(d+A*12) {
		n = n + B
		o = C
		goto v
	}
	goto d
u:
	r = 0
	goto a
r:
	r = 0
	goto a
s:
	p = d
	q = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	U = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(q))) = U
	E = 12
	F = p + E
	if uint32(F) < uint32(d+D*12) {
		p = F
		q = q + E
		goto w
	}
	goto t
n:
	s = e
	goto o
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, c, i, R, n, x, S, y, z, T, o, U, j, A, p int32
	var B, C, V, W, D, X, Y, Z, aa, e, ab, q, E, F, ac, G int32
	var ad, r, H, I, ae, af, J, K, ag, k, s, L, ah, t, ai, d int32
	var g, l, aj, N, ak, u, v, O, P, al, am, f, w, an int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	if uint32(l1) < uint32(Q) {
		goto f
	}
	m.StepsLeft = b - 1
	ai = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	d = ai
c:
	if d != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
f:
	c = h + 1448
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	x = n + 24
	if uint32(x) <= uint32(R) {
		goto i
	}
	o = 2
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	A = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if A == 99 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, Y+832, A)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(U+Z))))
	if aa != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = q + 8
	F = q + 24
	if uint32(F) <= uint32(ab) {
		goto k
	}
	m.StepsLeft = b - 1
	ad = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if ad != 99 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	H = r + 8
	I = r + 24
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(ae) < uint32(I) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(r))) = o | c
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	if J != 200 {
		k = H
		goto b
	}
	K = H
l:
	s = e
	L = K
m:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = c
	t = L
d:
	d = t
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = c | 2
	S = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	y = S + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = y
	z = n + 8
	if y != 200 {
		d = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = c
	d = z
	goto c
b:
	t = k
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	B = p + 8
	C = p + 24
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(V) < uint32(C) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(p))) = o | c
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	if D != 200 {
		k = B
		goto b
	}
	s = j
	L = B
	goto m
n:
	t = 0
	goto d
a:
	m.StepsLeft = b - 1
	ag = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	k = ag
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(q))) = o | c
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	if G == 200 {
		K = E
		goto l
	}
	k = E
	goto b
e:
	am = m.G0
	f = am - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8467171
	w = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, w, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	an = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, an, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aj|base.B2i32(N != 1) == 0 {
		goto o
	}
	if N == 3 {
		goto p
	}
	O = 16
q:
	P = O
r:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(P))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	goto h
o:
	if l < 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = l << 1
	m.StepsLeft = b - 1
	v = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto e
	}
	if u != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	P = 16
	goto r
s:
	base.MemoryCopy(m, v, ak, u)
	goto t
p:
	O = 4112
	goto q
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var J, s, c, t, u, v, h, K, w, x, y, g, i, j, k, z int32
	var A, B, l, C, n, D, E, o, p, F, G, q, H, r, I, d int32
	var e int32
	var f, L, N int64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J == 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_wrap_i64(f)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	u = 32 - t
	if c != 0 {
		goto d
	}
	v = 0
e:
	h = c + v<<2
	if f&-4294967296 == -485331304448 {
		goto f
	}
	w = -1640531527
	x = (base.I32_wrap_i64(int64(uint64(f)>>32)) ^ base.I32_rotl(s*w, int32(5))) * w
g:
	y = x * -1640531527
	if uint32(y) <= 1 {
		goto h
	}
	g = y & -2
i:
	i = int32(uint32(g) >> (uint(t) % 32))
	j = h + i<<4
	k = c + i<<2
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == 0 {
		d = j
		e = k
		goto a
	}
	if g == z&-2 {
		goto j
	}
k:
	A = -1
	B = int32(int64(A<<(uint(u)%32)) ^ int64(A))
	l = B & (i + 1)
	C = h + l<<4
	n = c + l<<2
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D == 0 {
		d = C
		e = n
		goto a
	}
	E = l
	o = 2
	p = C
	F = D
	G = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == F&-2 {
		goto m
	}
b:
	q = (E + o) & B
	H = h + q<<4
	r = c + q<<2
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I != 0 {
		E = q
		o = o + 1
		p = H
		F = I
		G = r
		goto l
	}
	d = H
	e = r
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
d:
	v = int32(1) << (uint(u) % 32)
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	x = K
	goto g
h:
	g = -2
	goto i
j:
	L = *(*int64)(unsafe.Add(a, uint32(j)))
	if L == f {
		d = j
		e = k
		goto a
	}
	goto k
m:
	N = *(*int64)(unsafe.Add(a, uint32(p)))
	if N == f {
		d = p
		e = G
		goto a
	}
	goto b
	goto b
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, i, x, l, e, y, z, n, o, A, f, B, d, C, p int32
	var q, D, E, r, F, s, G, H, I, J, K, L, N, O, g, P int32
	var Q, R, S, j, t, T, u, U, V, h, W, X int32
	var Y, v, k, Z int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	i = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = b + 24
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	e = b + 32
	if l4 != 0 {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 8
	o = b + 16
	m.StepsLeft = c - 1
	A = Fn2500(m, l0, l1, o)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto a
	}
	f = b + 44
	B = m.G0
	d = B - 16
	m.G0 = d
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	k = v & -4294967296
	if k != -532575944704 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	g = 1
b:
	m.G0 = d + 16
	if g == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	P = Fn2499(m, l0, l1, l2, l3, f, e)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = S
h:
	t = 1
	if j == 0 {
		h = t
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l7)))
	if T != 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l8))) = Z
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	h = t
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	m.G0 = b + 48
	m.StepsLeft = c
	return h
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	h = 0
	goto c
e:
	m.StepsLeft = c - 1
	y = Fn2499(m, l0, l1, l2, l3, b+44, e)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		j = l5
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	n = z
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if k == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	Fn1069(m, l1, 488, 0)
	a = m.M
	c = m.StepsLeft
d:
	g = 0
	goto b
g:
	if k != -523986010112 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	g = 1
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	goto d
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(v)
	p = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	q = d + 8
	D = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	r = d + p
	m.StepsLeft = c - 1
	F = Fn2498(m, l1, q, E+1584, 3, f, e, r)
	a = m.M
	c = m.StepsLeft
	if F == 0 {
		goto m
	}
	s = 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	I = Fn2498(m, l1, q, H+1780, s, f, e, r)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if I == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 1 {
		g = s
		goto b
	}
	goto l
i:
	u = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 489, u, 1)
	a = m.M
	c = m.StepsLeft
	h = u
	goto c
}
func Fn2591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, t, f, o, g, h, i, p, j, u, v, w, k, x, y int32
	var d, z, A, q, B, C, e, D, E, l, r, F, s, b int32
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&3 != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if t == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 3
	g = f & o
	if g == o {
		b = c
		goto a
	}
	h = f & -4
	switch g {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if l1 != D {
		goto c
	}
	return 1
a:
	return b
c:
	E = *(*int32)(unsafe.Add(a, uint32(f&-4)+8))
	l = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = l & 3
	if 2 <= uint32(r) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l&-4+32)))
	s = F
h:
	b = base.B2i32(s == l1)
	goto a
i:
	if g != 2 {
		b = c
		goto a
	}
	goto c
b:
	if e != l1 {
		goto i
	}
	return 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = C
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = i & 3
	if 2 <= uint32(p) {
		goto j
	}
	k = i & -4
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if x&1 != 0 {
		goto k
	}
	d = k
l:
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if z&1 != 0 {
		goto m
	}
	q = d
n:
	B = *(*int32)(unsafe.Add(a, uint32(q+32)))
	e = B
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if p == 3 {
		goto o
	}
	j = i & -4
	u = 0
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if v&1 == u {
		e = j
		goto b
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	e = w & -8
	goto b
k:
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	d = y & -8
	goto l
m:
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	q = A & -8
	goto n
p:
	s = l & -4
	goto h
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if r-3 != 0 {
		goto p
	}
	goto d
	goto d
}
func Fn2620(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var n, z, A, B, C, D, c, d, E, F, e, G, H, I, J, K int32
	var i, L, N, O, o, j, p, q, P, Q, R, r, k, s, t, S int32
	var T, U, u, l, v, w, x, y, f, V, W, X, Y, Z, g, h int32
	var aa int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n == 1 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = B + 16
	d = C + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if uint32(D) <= uint32(c) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(E) < 2 {
		c = c + 16
		d = d + 4
		goto k
	}
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if F != 0 {
		goto a
	}
	e = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&1 != 0 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == K {
		goto a
	}
m:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if i == 1 {
		goto n
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	j = O
o:
	if j != 0 {
		goto p
	}
	p = o
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if uint32(q) <= 19 {
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 16
	goto e
a:
	m.StepsLeft = b
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G != H {
		goto m
	}
	goto a
g:
	if y != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if f == 1 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = X + 16
	h = Y + 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if uint32(Z) <= uint32(g) {
		e = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aa) <= 1 {
		g = g + 16
		h = h + 4
		goto t
	}
	e = f
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if i != 0 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	k = R
w:
	if k != 0 {
		goto x
	}
	s = r
y:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if uint32(t) < 17 {
		goto h
	}
	switch t - 17 {
	case 0, 1:
		x = 1
		goto i
	case 2:
		goto h
	default:
	}
	goto f
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = L
	j = 0
	goto o
p:
	p = j
	goto q
r:
	if int32(1)<<(uint(q)%32)&937487 != 0 {
		goto u
	}
	y = 1
	goto g
i:
	y = x
	goto g
h:
	if i != 0 {
		goto z
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 0
	l = U
A:
	if l != 0 {
		goto B
	}
	v = u
C:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if 20 <= uint32(w) {
		goto f
	}
	x = base.B2i32(w == 19)
	goto i
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = P
	k = 0
	goto w
x:
	s = k
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = S
	l = 0
	goto A
B:
	v = l
	goto C
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + 16
	e = f
	goto c
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, k, d, H, I, l, J, K, e, t, u, v, L, w, x int32
	var N, O, y, f, z, A, B, C, P, D, E, Q, R, F, g, n int32
	var h, S, T, i, o, p, q, U, V, r, W, X, c, Y, Z, aa int32
	var j, ab, ac int32
	var ad, ae int64
	s = 0
	G = m.G0
	k = 16
	d = G - k
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l0+H<<5+628))))
	I = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(I)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l + k
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	K = m.G0
	e = K - k
	m.G0 = e
	t = l0 + 948
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn3324(m, t, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	y = O
g:
	if y&255 == 15 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
f:
	g = 0
a:
	m.G0 = e + 16
	if g == 0 {
		j = s
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		j = s
		goto b
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	S = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(S) <= 23 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = (0-o)&7 + o
	q = p + 24
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(U) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	if p != 0 {
		c = p
		goto d
	}
c:
	m.StepsLeft = b - 1
	V = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = V
j:
	if r != 0 {
		c = r
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+73)) = uint8(X)
	j = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	m.G0 = d + 16
	m.StepsLeft = b
	return j
h:
	f = 0
	z = 1
	m.StepsLeft = b - 1
	A = Fn2649(m, l0, f, l1, z, f, z)
	a = m.M
	b = m.StepsLeft
	if A == f {
		g = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn3324(m, t, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		g = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	F = R
l:
	if F != 16 {
		goto m
	}
	g = A
	goto a
e:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u - v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = (L + v) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(x)
	y = x
	goto g
k:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	P = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (P + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(E)
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	g = f
	goto a
d:
	Y = 1052
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = Z & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae<<32 | ad
	j = c
	goto b
i:
	m.StepsLeft = b - 1
	T = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = T
	goto j
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, L, b, N, p, d, O, q, f, P, Q, R, S, r, T, U int32
	var V, W, X, Y, s, t, u, v, j, Z, aa, ab, ac, k, e, ad int32
	var w, g, ae, af, ag, ah, x, ai, aj, ak, al, am, an, y, z, A int32
	var B, l, ao, ap, aq, ar, n, as, at, C, o, D, au, E, F, G int32
	var av, aw, ax, H, ay, i, az, I, J, K int32
	_, _ = O, ad
	h = 0
	L = m.G0
	b = L - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954156
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	p = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if l1 == 4 {
		goto g
	}
	e = b + 12
	ad = 8628273
	w = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ae == 1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(al-g) <= 3 {
		goto i
	}
	y = g
j:
	z = y + 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	if uint32(g) <= uint32(z) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch az - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	m.G0 = b + 128
	m.StepsLeft = c
	return i
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	at = Fn3185(m, as+240, b+12, l2)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		i = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if C == o {
		i = 536871024
		goto a
	}
	D = C - o
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = au + 240
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 1 {
		goto n
	}
	m.StepsLeft = c - 1
	ax = Fn3179(m, E, F, G+o<<1, D)
	a = m.M
	c = m.StepsLeft
	H = ax
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	i = H
	goto a
g:
	d = b + 12
	O = 8628268
	q = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if P == 1 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(W-f) <= 3 {
		goto q
	}
	s = f
r:
	t = s + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	if uint32(f) <= uint32(t) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if k != 0 {
		goto e
	}
	i = h
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(Q) < uint32(f+4) {
		goto t
	}
	r = f
u:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(r+T))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V + 4
	k = 1
	goto c
t:
	m.StepsLeft = c - 1
	R = Fn1105(m, q, 4)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(d)+16))
		r = S
		goto u
	}
	k = 0
	goto c
q:
	m.StepsLeft = c - 1
	X = Fn1106(m, q, 4)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
		s = Y
		goto r
	}
	k = 0
	goto c
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 0 {
		goto v
	}
	v = 2
w:
	j = f<<1 + v
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ac)
	k = 1
	goto c
v:
	v = u
	goto w
d:
	if n == 0 {
		i = h
		goto a
	}
	goto e
h:
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(af) < uint32(g+4) {
		goto x
	}
	x = g
y:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(x+ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak + 4
	n = 1
	goto d
x:
	m.StepsLeft = c - 1
	ag = Fn1105(m, w, 4)
	a = m.M
	c = m.StepsLeft
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
		x = ah
		goto y
	}
	n = 0
	goto d
i:
	m.StepsLeft = c - 1
	am = Fn1106(m, w, 4)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(e)+16))
		y = an
		goto j
	}
	n = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != 0 {
		goto z
	}
	B = 2
A:
	l = g<<1 + B
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ar)
	n = 1
	goto d
z:
	B = A
	goto A
n:
	m.StepsLeft = c - 1
	aw = Fn3173(m, E, F, o+G, D)
	a = m.M
	c = m.StepsLeft
	H = aw
	goto o
f:
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == p {
		goto b
	}
	K = J
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != p {
		K = I
		goto f
	}
	goto b
	goto b
}
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, o, ae, af, ag, ah, D, ai, aj, s, ak, al, E, f, t int32
	var am, g, u, an, p, ao, ap, aq, ar, F, as, at, v, au, av, G int32
	var h, w, aw, H, ax, I, J, i, ay, K, x, az, L, aA, N, aB int32
	var O, c, P, Q, j, aC, R, y, aD, S, aE, k, z, aF, q, aG int32
	var aH, aI, aJ, T, aK, aL, A, aM, aN, U, l, B, aO, V, aP, W int32
	var X, n, aQ, Y, C, aR, Z, aS, aa, aT, ab, d, ac, e int32
	r = 0
	ad = m.G0
	o = ad - 16
	m.G0 = o
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch ae - 1023 {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 0 {
		goto a
	}
	j = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch aC - 1097 {
	case 0:
		S = j
		goto m
	case 1:
		R = 16
		goto n
	default:
	}
	R = 20
n:
	y = *(*int32)(unsafe.Add(a, uint32(j+R)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aD != 1148 {
		k = y
		goto o
	}
	S = y
m:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+16))
	k = aE
o:
	z = 0
	aF = m.G0
	q = aF - 16
	m.G0 = q
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch aG - 1023 {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X == 0 {
		goto b
	}
	n = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	switch aQ - 1097 {
	case 0:
		Z = n
		goto s
	case 1:
		Y = 16
		goto t
	default:
	}
	Y = 20
t:
	C = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aR != 1148 {
		aa = C
		goto u
	}
	Z = C
s:
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aa = aS
u:
	m.StepsLeft = b - 1
	aT = Fn2748(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto v
	}
	d = 0
c:
	m.G0 = q + 16
	if d != 0 {
		goto w
	}
	e = 0
d:
	m.G0 = o + 16
	m.StepsLeft = b
	return e
a:
	e = 1
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 0 {
		goto a
	}
	f = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if t == 1024 {
		goto g
	}
	if t != 1148 {
		goto y
	}
z:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = am
A:
	u = 0
	an = m.G0
	p = an - 16
	m.G0 = p
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch ao - 1023 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J == 0 {
		goto e
	}
	i = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch ay - 1097 {
	case 0:
		L = i
		goto E
	case 1:
		K = 16
		goto F
	default:
	}
	K = 20
F:
	x = *(*int32)(unsafe.Add(a, uint32(i+K)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if az != 1148 {
		N = x
		goto G
	}
	L = x
E:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = aA
G:
	m.StepsLeft = b - 1
	aB = Fn2748(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto H
	}
	c = 0
f:
	m.G0 = p + 16
	if c != 0 {
		goto g
	}
	e = 0
	goto d
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = Fn1766(m, ah, D)
	a = m.M
	b = m.StepsLeft
	switch ai {
	case 0:
		e = r
		goto d
	case 1:
		goto a
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	s = Fn3183(m, aj+240, D)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = s
		m.StepsLeft = b - 1
		Fn11114(m, l0, 213, o, 1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, s)
		a = m.M
		b = m.StepsLeft
		e = r
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(al)
	e = r
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		f = P
		goto x
	}
	goto a
y:
	if t != 1097 {
		g = f
		goto A
	}
	goto z
e:
	c = 1
	goto f
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if G == 0 {
		goto e
	}
	h = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if w == 1024 {
		goto h
	}
	if w != 1148 {
		goto J
	}
K:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = aw
L:
	m.StepsLeft = b - 1
	ax = Fn2748(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto h
	}
	c = 0
	goto f
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	as = Fn1766(m, ar, F)
	a = m.M
	b = m.StepsLeft
	switch as {
	case 0:
		c = u
		goto f
	case 1:
		goto e
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	v = Fn3183(m, at+240, F)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = v
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, p)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, v)
		a = m.M
		b = m.StepsLeft
		c = u
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+73)) = uint8(av)
	c = u
	goto f
h:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I != 0 {
		h = I
		goto I
	}
	goto e
J:
	if w != 1097 {
		H = h
		goto L
	}
	goto K
H:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		goto e
	}
	i = O
	goto D
b:
	d = 1
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U == 0 {
		goto b
	}
	l = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if B == 1024 {
		goto i
	}
	if B != 1148 {
		goto N
	}
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = aO
P:
	m.StepsLeft = b - 1
	aP = Fn2748(m, l0, V)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto i
	}
	d = 0
	goto c
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	aK = Fn1766(m, aJ, T)
	a = m.M
	b = m.StepsLeft
	switch aK {
	case 0:
		d = z
		goto c
	case 1:
		goto b
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	A = Fn3183(m, aL+240, T)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = A
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, q)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, A)
		a = m.M
		b = m.StepsLeft
		d = z
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+73)) = uint8(aN)
	d = z
	goto c
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W != 0 {
		l = W
		goto M
	}
	goto b
N:
	if B != 1097 {
		V = l
		goto P
	}
	goto O
v:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		goto b
	}
	n = ab
	goto r
w:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ac == 0 {
		goto a
	}
	j = ac
	goto l
}
func Fn2851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, k, d, H, I, l, J, K, e, t, u, v, L, w, x int32
	var N, O, y, f, z, A, B, C, P, D, E, Q, R, F, g, n int32
	var h, S, T, i, o, p, q, U, V, r, W, X, c, Y, Z, aa int32
	var j, ab, ac int32
	var ad, ae int64
	s = 0
	G = m.G0
	k = 16
	d = G - k
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l0+H<<5+628))))
	I = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(I)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l + k
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	K = m.G0
	e = K - k
	m.G0 = e
	t = l0 + 948
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn3351(m, t, e+14, 2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	y = O
g:
	if y&255 == 15 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
f:
	g = 0
a:
	m.G0 = e + 16
	if g == 0 {
		j = s
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		j = s
		goto b
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	S = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(S) <= 23 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = (0-o)&7 + o
	q = p + 24
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(U) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	if p != 0 {
		c = p
		goto d
	}
c:
	m.StepsLeft = b - 1
	V = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = V
j:
	if r != 0 {
		c = r
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+73)) = uint8(X)
	j = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	m.G0 = d + 16
	m.StepsLeft = b
	return j
h:
	f = 0
	z = 1
	m.StepsLeft = b - 1
	A = Fn2838(m, l0, f, l1, z, f, z)
	a = m.M
	b = m.StepsLeft
	if A == f {
		g = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn3351(m, t, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		g = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	F = R
l:
	if F != 16 {
		goto m
	}
	g = A
	goto a
e:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u - v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = (L + v) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(x)
	y = x
	goto g
k:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	P = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (P + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(E)
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	g = f
	goto a
d:
	Y = 1052
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = Z & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae<<32 | ad
	j = c
	goto b
i:
	m.StepsLeft = b - 1
	T = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	r = T
	goto j
}
func Fn2894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, o, ae, af, ag, ah, D, ai, aj, s, ak, al, E, f, t int32
	var am, g, u, an, p, ao, ap, aq, ar, F, as, at, v, au, av, G int32
	var h, w, aw, H, ax, I, J, i, ay, K, x, az, L, aA, N, aB int32
	var O, c, P, Q, j, aC, R, y, aD, S, aE, k, z, aF, q, aG int32
	var aH, aI, aJ, T, aK, aL, A, aM, aN, U, l, B, aO, V, aP, W int32
	var X, n, aQ, Y, C, aR, Z, aS, aa, aT, ab, d, ac, e int32
	r = 0
	ad = m.G0
	o = ad - 16
	m.G0 = o
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch ae - 1023 {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 0 {
		goto a
	}
	j = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch aC - 1097 {
	case 0:
		S = j
		goto m
	case 1:
		R = 16
		goto n
	default:
	}
	R = 20
n:
	y = *(*int32)(unsafe.Add(a, uint32(j+R)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aD != 1148 {
		k = y
		goto o
	}
	S = y
m:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+16))
	k = aE
o:
	z = 0
	aF = m.G0
	q = aF - 16
	m.G0 = q
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch aG - 1023 {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X == 0 {
		goto b
	}
	n = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	switch aQ - 1097 {
	case 0:
		Z = n
		goto s
	case 1:
		Y = 16
		goto t
	default:
	}
	Y = 20
t:
	C = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aR != 1148 {
		aa = C
		goto u
	}
	Z = C
s:
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aa = aS
u:
	m.StepsLeft = b - 1
	aT = Fn2894(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto v
	}
	d = 0
c:
	m.G0 = q + 16
	if d != 0 {
		goto w
	}
	e = 0
d:
	m.G0 = o + 16
	m.StepsLeft = b
	return e
a:
	e = 1
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 0 {
		goto a
	}
	f = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if t == 1024 {
		goto g
	}
	if t != 1148 {
		goto y
	}
z:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = am
A:
	u = 0
	an = m.G0
	p = an - 16
	m.G0 = p
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch ao - 1023 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J == 0 {
		goto e
	}
	i = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch ay - 1097 {
	case 0:
		L = i
		goto E
	case 1:
		K = 16
		goto F
	default:
	}
	K = 20
F:
	x = *(*int32)(unsafe.Add(a, uint32(i+K)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if az != 1148 {
		N = x
		goto G
	}
	L = x
E:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = aA
G:
	m.StepsLeft = b - 1
	aB = Fn2894(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto H
	}
	c = 0
f:
	m.G0 = p + 16
	if c != 0 {
		goto g
	}
	e = 0
	goto d
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = Fn1766(m, ah, D)
	a = m.M
	b = m.StepsLeft
	switch ai {
	case 0:
		e = r
		goto d
	case 1:
		goto a
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	s = Fn3183(m, aj+240, D)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = s
		m.StepsLeft = b - 1
		Fn11114(m, l0, 213, o, 1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, s)
		a = m.M
		b = m.StepsLeft
		e = r
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(al)
	e = r
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		f = P
		goto x
	}
	goto a
y:
	if t != 1097 {
		g = f
		goto A
	}
	goto z
e:
	c = 1
	goto f
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if G == 0 {
		goto e
	}
	h = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if w == 1024 {
		goto h
	}
	if w != 1148 {
		goto J
	}
K:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = aw
L:
	m.StepsLeft = b - 1
	ax = Fn2894(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto h
	}
	c = 0
	goto f
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	as = Fn1766(m, ar, F)
	a = m.M
	b = m.StepsLeft
	switch as {
	case 0:
		c = u
		goto f
	case 1:
		goto e
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	v = Fn3183(m, at+240, F)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = v
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, p)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, v)
		a = m.M
		b = m.StepsLeft
		c = u
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+73)) = uint8(av)
	c = u
	goto f
h:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I != 0 {
		h = I
		goto I
	}
	goto e
J:
	if w != 1097 {
		H = h
		goto L
	}
	goto K
H:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		goto e
	}
	i = O
	goto D
b:
	d = 1
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U == 0 {
		goto b
	}
	l = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if B == 1024 {
		goto i
	}
	if B != 1148 {
		goto N
	}
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = aO
P:
	m.StepsLeft = b - 1
	aP = Fn2894(m, l0, V)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto i
	}
	d = 0
	goto c
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	aK = Fn1766(m, aJ, T)
	a = m.M
	b = m.StepsLeft
	switch aK {
	case 0:
		d = z
		goto c
	case 1:
		goto b
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	A = Fn3183(m, aL+240, T)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = A
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, q)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, A)
		a = m.M
		b = m.StepsLeft
		d = z
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+73)) = uint8(aN)
	d = z
	goto c
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W != 0 {
		l = W
		goto M
	}
	goto b
N:
	if B != 1097 {
		V = l
		goto P
	}
	goto O
v:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		goto b
	}
	n = ab
	goto r
w:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ac == 0 {
		goto a
	}
	j = ac
	goto l
}
func Fn2981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, j, k, u, v, w, x, y, z, l, A, B, n, C int32
	var D, d, o, p, E, g, q, r, i, h, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if f != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = c
	k = c + 5
	if k < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(x-c) <= 4 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = 151
	*(*uint8)(unsafe.Add(a, uint32(A+c))) = uint8(B)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(C) < uint32(n) {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D+c)+1)) = w
	d = c
k:
	o = d - e
	p = 0
	if base.B2i32(o < d)^base.B2i32(p < e) == p {
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
d:
	j = f + 5
	if j < f {
		goto a
	}
	if c == j {
		d = f
		goto k
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(v)
	goto b
g:
	m.StepsLeft = b - 1
	y = Fn11124(m, l1+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = z + 5
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = n
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = e
	q = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = g + (E + 1)
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if i == 0 {
		goto n
	}
	h = g + i
	if base.B2i32(i < 0) != base.B2i32(h < g) {
		goto a
	}
	s = d - h
	t = 0
	if base.B2i32(s < d)^base.B2i32(t < h) == t {
		g = h
		q = s
		goto m
	}
	goto a
n:
	m.StepsLeft = b
	return 1
}
func Fn2982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, j, t, u, v, w, x, y, k, z, A, l, B, C int32
	var d, n, o, D, f, p, q, h, g, r, s int32
	if l1 == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	j = c + 5
	if j < 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(w-c) <= 4 {
		goto g
	}
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 151
	*(*uint8)(unsafe.Add(a, uint32(z+c))) = uint8(A)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(B) < uint32(l) {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(C+c)+1)) = v
	d = c
k:
	n = d - l1
	o = 0
	if base.B2i32(n < d)^base.B2i32(o < l1) == o {
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
d:
	i = e + 5
	if i < e {
		goto a
	}
	if c == i {
		d = e
		goto k
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(u)
	goto b
g:
	m.StepsLeft = b - 1
	x = Fn11124(m, l0+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = y + 5
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l1
	p = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = f + (D + 1)
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if h == 0 {
		goto n
	}
	g = f + h
	if base.B2i32(h < 0) != base.B2i32(g < f) {
		goto a
	}
	r = d - g
	s = 0
	if base.B2i32(r < d)^base.B2i32(s < g) == s {
		f = g
		p = r
		goto m
	}
	goto a
n:
	m.StepsLeft = b
	return 1
}
func Fn2983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, j, k, u, v, w, x, y, z, l, A, B, n, C int32
	var D, d, o, p, E, g, q, r, i, h, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if f != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = c
	k = c + 5
	if k < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(x-c) <= 4 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = 151
	*(*uint8)(unsafe.Add(a, uint32(A+c))) = uint8(B)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(C) < uint32(n) {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D+c)+1)) = w
	d = c
k:
	o = d - e
	p = 0
	if base.B2i32(o < d)^base.B2i32(p < e) == p {
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
d:
	j = f + 5
	if j < f {
		goto a
	}
	if c == j {
		d = f
		goto k
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(v)
	goto b
g:
	m.StepsLeft = b - 1
	y = Fn11124(m, l1+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = z + 5
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = n
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = e
	q = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = g + (E + 1)
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if i == 0 {
		goto n
	}
	h = g + i
	if base.B2i32(i < 0) != base.B2i32(h < g) {
		goto a
	}
	s = d - h
	t = 0
	if base.B2i32(s < d)^base.B2i32(t < h) == t {
		g = h
		q = s
		goto m
	}
	goto a
n:
	m.StepsLeft = b
	return 1
}
func Fn2985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, I, O, aw, ax, l, ay, P, az, aA, c, Q, q, R, aB, J int32
	var S, T, aC, aD, r, U, V, d, W, aE, aF, aG, aH, aI, s, X int32
	var t, aJ, aK, aL, Y, aM, aN, aO, aP, aQ, u, Z, g, aR, aS, v int32
	var aa, ab, e, ac, aT, aU, aV, aW, aX, w, ad, x, aY, aZ, a0, ae int32
	var a1, a2, a3, a4, a5, y, af, h, ag, ah, K, z, ai, A, p, aj int32
	var a6, a7, a8, B, ak, al, L, a9, N, am, n, an, ba, bb, bc, C int32
	var ao, bd, be, bf, o, k, bg, D, ap, aq, f, ar, bh, bi, bj, bk int32
	var bl, E, as, F, bm, bn, bo, at, bp, bq, br, bs, bt, G, au, i int32
	var bu, bv, bw, j, bx, H, by int32
	av = m.G0
	I = av - 16
	m.G0 = I
	O = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if aw == 0 {
		j = O
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if ax&1 != 0 {
		j = O
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	ay = Fn2986(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ay == l {
		j = l
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	m.StepsLeft = b - 1
	c = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, P, l1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if c == Q {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if q != -1 {
		goto i
	}
	ag = I + 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = K - ah
	if base.B2i32(0 < ah) == base.B2i32(z < K) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = m.G0
	H = bx - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	m.StepsLeft = b - 1
	by = Fn10873(m, 8584077, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = by
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = I + 16
	m.StepsLeft = b
	return j
f:
	j = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bu != bv {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = bw
	goto f
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(R) <= uint32(q) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = aB + q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	T = S & 15
	if S&240 == 16 {
		goto l
	}
	aR = T | 64
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aR)
	aS = m.G0
	v = aS - 16
	m.G0 = v
	if c < 0 {
		goto m
	}
	ab = l0 + 92
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if 128 <= uint32(c) {
		goto n
	}
	ae = e + 1
	if ae < 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e == a3 {
		goto p
	}
	y = ae
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = y
	if uint32(y) <= uint32(e) {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if af == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(af+e))) = uint8(c)
t:
	h = 1
b:
	m.G0 = v + 16
	if h == 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	goto g
l:
	aC = T | 32
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aC)
	aD = m.G0
	r = aD - 16
	m.G0 = r
	if c < 0 {
		goto u
	}
	V = l0 + 92
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if 128 <= uint32(c) {
		goto v
	}
	Y = d + 1
	if Y < 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == aO {
		goto x
	}
	u = Y
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	if uint32(u) <= uint32(d) {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if Z == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(Z+d))) = uint8(c)
B:
	g = 1
c:
	m.G0 = r + 16
	if g == 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	goto g
z:
	m.StepsLeft = b - 1
	Fn10874(m, d, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, d, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(r))) = 8409645
	U = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, U, 133, r)
	a = m.M
	b = m.StepsLeft
	g = U
	goto c
v:
	W = d + 4
	if W < 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(aG-d) <= 3 {
		goto E
	}
	s = W
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	if uint32(s) <= uint32(d) {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if X == 0 {
		goto G
	}
	t = X + d
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(c)
	aJ = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(aJ)
	aK = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(aK)
	aL = int32(uint32(c)>>24) | 128
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aL)
	goto B
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+74)) = uint8(aF)
	g = 0
	goto c
E:
	m.StepsLeft = b - 1
	aH = Fn3002(m, V, 4)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		s = aI + 4
		goto F
	}
	g = 0
	goto c
G:
	g = 0
	goto c
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+74)) = uint8(aN)
	g = 0
	goto c
x:
	m.StepsLeft = b - 1
	aP = Fn3002(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		u = aQ + 1
		goto y
	}
	g = 0
	goto c
A:
	g = 0
	goto c
r:
	m.StepsLeft = b - 1
	Fn10874(m, e, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn10874(m, e, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(v))) = 8409645
	aa = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, aa, 133, v)
	a = m.M
	b = m.StepsLeft
	h = aa
	goto b
n:
	ac = e + 4
	if ac < 0 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(aV-e) <= 3 {
		goto J
	}
	w = ac
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	if uint32(w) <= uint32(e) {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ad == 0 {
		goto L
	}
	x = ad + e
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(c)
	aY = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(aY)
	aZ = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(aZ)
	a0 = int32(uint32(c)>>24) | 128
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a0)
	goto t
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+74)) = uint8(aU)
	h = 0
	goto b
J:
	m.StepsLeft = b - 1
	aW = Fn3002(m, ab, 4)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		w = aX + 4
		goto K
	}
	h = 0
	goto b
L:
	h = 0
	goto b
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+74)) = uint8(a2)
	h = 0
	goto b
p:
	m.StepsLeft = b - 1
	a4 = Fn3002(m, ab, 1)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		y = a5 + 1
		goto q
	}
	h = 0
	goto b
s:
	h = 0
	goto b
e:
	if o == 0 {
		j = l
		goto a
	}
	k = (c - Q) & 2147483647
	bg = m.G0
	D = bg - 16
	m.G0 = D
	if k < 0 {
		goto M
	}
	aq = l0 + 92
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if 128 <= uint32(k) {
		goto N
	}
	at = f + 1
	if at < 0 {
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if f == br {
		goto P
	}
	G = at
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
	if uint32(G) <= uint32(f) {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if au == 0 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(au+f))) = uint8(k)
T:
	i = 1
d:
	m.G0 = D + 16
	if i == 0 {
		j = l
		goto a
	}
	goto g
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+74)) = uint8(bf)
	o = 0
	goto e
U:
	m.StepsLeft = b - 1
	Fn10874(m, n, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, p, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = K
	if 16 <= z {
		goto W
	}
	am = z
X:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	an = n + 1
	if an < 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n == ba {
		goto Y
	}
	C = an
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	if uint32(C) <= uint32(n) {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ao == 0 {
		goto aa
	}
	bd = am&15 | 0
	*(*uint8)(unsafe.Add(a, uint32(ao+n))) = uint8(bd)
	if ag != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	o = 1
	goto e
W:
	A = z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = p + 1
	if aj < 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if p == a6 {
		goto ae
	}
	B = aj
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B
	if uint32(B) <= uint32(p) {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ak == 0 {
		goto ag
	}
	al = 127
	if uint32(al) <= uint32(A) {
		goto ah
	}
	L = A
ai:
	a9 = L | 128
	*(*uint8)(unsafe.Add(a, uint32(ak+p))) = uint8(a9)
	N = A - L
	if 15 < N {
		A = N
		goto ad
	}
	am = N
	goto X
ae:
	m.StepsLeft = b - 1
	a7 = Fn3002(m, ai, 1)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		B = a8 + 1
		goto af
	}
	o = 0
	goto e
ag:
	o = 0
	goto e
ah:
	L = al
	goto ai
Y:
	m.StepsLeft = b - 1
	bb = Fn3002(m, ai, 1)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		C = bc + 1
		goto Z
	}
	o = 0
	goto e
aa:
	o = 0
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	goto ac
R:
	m.StepsLeft = b - 1
	Fn10874(m, f, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn10874(m, f, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(D))) = 8409645
	ap = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, ap, 133, D)
	a = m.M
	b = m.StepsLeft
	i = ap
	goto d
N:
	ar = f + 4
	if ar < 0 {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(bj-f) <= 3 {
		goto al
	}
	E = ar
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = E
	if uint32(E) <= uint32(f) {
		goto aj
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if as == 0 {
		goto an
	}
	F = as + f
	*(*uint8)(unsafe.Add(a, uint32(F)+3)) = uint8(k)
	bm = int32(uint32(k) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(bm)
	bn = int32(uint32(k) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(bn)
	bo = int32(uint32(k)>>24) | 128
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bo)
	goto T
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+74)) = uint8(bi)
	i = 0
	goto d
al:
	m.StepsLeft = b - 1
	bk = Fn3002(m, aq, 4)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		E = bl + 4
		goto am
	}
	i = 0
	goto d
an:
	i = 0
	goto d
O:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+74)) = uint8(bq)
	i = 0
	goto d
P:
	m.StepsLeft = b - 1
	bs = Fn3002(m, aq, 1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		G = bt + 1
		goto Q
	}
	i = 0
	goto d
S:
	i = 0
	goto d
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, j, p, q, r, s, t, k, f, u, v, w, x, g, l int32
	var n, o, y, h, e, z, A, i, B int32
	d = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = b + 5
	if j < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(r-b) <= 4 {
		goto c
	}
	k = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	f = d << 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	if u&1 != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(w+b))) = uint8(d)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != -1 {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+x)+1)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	o = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	if 0 <= o {
		e = o
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(y+b)+1)))
	if uint32(d-131) < 3 {
		goto i
	}
	if d == 227 {
		e = h
		goto a
	}
	e = h + 2
a:
	z = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = z + (A - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(B) < uint32(i) {
		goto j
	}
k:
	m.StepsLeft = c
	return 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(q)
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	s = Fn11124(m, l0+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = t + 5
		goto d
	}
	m.StepsLeft = c
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = v + 1
	goto f
i:
	e = h + 3
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = g - b
	if base.B2i32(l < g) != base.B2i32(0 < b) {
		goto l
	}
	n = l
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	goto k
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, u, e, v, c, j, k, w, x, y, l, z, A, B, f int32
	var C, D, n, E, o, g, p, q, F, G, H, r, I, s, J, K int32
	var h, L, N, d, O, P int32
	t = l2
	i = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if u == 1047 {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn3026(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	d = N
a:
	m.StepsLeft = b
	return d
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
c:
	e = 0
	m.StepsLeft = b - 1
	v = Fn3021(m, l0, l1, e, e)
	a = m.M
	b = m.StepsLeft
	if v == e {
		d = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = c + 4
	if j < 0 {
		goto b
	}
	k = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(w-c) <= 3 {
		goto d
	}
	l = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 230
	*(*uint8)(unsafe.Add(a, uint32(z+c))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	f = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(C) < uint32(f) {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = D + c
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+1)) = uint16(E)
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(o)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = g + 2
	if p < o {
		goto b
	}
	q = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(F-g) <= uint32(q) {
		goto h
	}
	r = p
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = I + g
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(t)
	J = 112
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = K - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	L = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(h) <= uint32(L) {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	x = Fn11124(m, k, 4, 128)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		d = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = y + 4
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn11124(m, k, 2, 128)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		r = H + 2
		goto i
	}
	m.StepsLeft = b
	return 0
}
func Fn3095(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, D, E, j, q, F, G, H, r, I, J, s, K, d, k int32
	var t, L, N, O, u, P, Q, v, R, S, T, w, x, U, y, V int32
	var g, h, z, W, X, Y, Z, aa, A, l, ab, ac, ad, B, ae, n int32
	var i, af, ag, o, ah, p, f, C, ai, aj int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == e {
		goto e
	}
	w = 85
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(x)+33)))
	if int32(uint32(U&64)>>6) != 0 {
		goto f
	}
	y = 84
g:
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if int32(uint32(V&256)>>8) != 0 {
		goto h
	}
	g = y
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = h + 1
	if z < 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == Y {
		goto k
	}
	A = z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	l = g << 3
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))))
	if ab&1 != 0 {
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(ad+h))) = uint8(g)
	B = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))))
	if 0 <= B {
		i = B
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ae+h)+1)))
	if 3 <= uint32(g-131) {
		goto o
	}
	i = n + 3
b:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o = af + (ag - i)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ah) < uint32(o) {
		goto p
	}
q:
	p = 1
c:
	if p == 0 {
		f = e
		goto a
	}
r:
	f = 1
a:
	m.StepsLeft = c
	return f
d:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+74)) = uint8(aj)
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	E = Fn3016(m, b)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = j + 1
	if q < 0 {
		C = b
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == F {
		goto s
	}
	r = q
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = 89
	*(*uint8)(unsafe.Add(a, uint32(I+j))) = uint8(J)
	s = *(*int32)(unsafe.Add(a, uint32(b)+184))
	K = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(K) < uint32(s) {
		goto u
	}
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = k + 2
	if t < 0 {
		C = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(L-k) <= 1 {
		goto w
	}
	u = t
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = 682
	*(*uint16)(unsafe.Add(a, uint32(P+k))) = uint16(Q)
	v = *(*int32)(unsafe.Add(a, uint32(d)+184))
	R = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(R) < uint32(v) {
		goto y
	}
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	T = Fn2994(m, S, 2)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto r
	}
	f = e
	goto a
s:
	m.StepsLeft = c - 1
	G = Fn11124(m, b+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		f = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = H + 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	goto v
w:
	m.StepsLeft = c - 1
	N = Fn11124(m, d+12, 2, 128)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = O + 2
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = v
	goto z
f:
	y = w
	goto g
h:
	g = w
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+74)) = uint8(X)
	p = 0
	goto c
k:
	m.StepsLeft = c - 1
	Z = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
		A = aa + 1
		goto l
	}
	p = 0
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ac + 1
	goto n
o:
	if g == 227 {
		i = n
		goto b
	}
	i = n + 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	goto q
}
func Fn3144(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	h := m.M
	var i, a, n, d, e, o, p, q, z, r, s, j, t, g, f, u int32
	var v, A, B, w, x, k, y, b, C, l int32
	i = 0
	if l1 == i {
		l = 9
		goto b
	}
	a = base.I32_wrap_i64(l0)
	if 4294967296 <= uint64(l0) {
		goto f
	}
	g = 0
	f = i
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(a) < uint32(g+1) {
		b = f
		goto a
	}
	if uint32(a) < uint32(g) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(h, 1)))
	if 6 < uint32(u) {
		b = f
		goto a
	}
	v = g + 5
	if uint32(a) < uint32(v) {
		b = f
		goto a
	}
	A = 1
	B = *(*int32)(unsafe.Add(h, 1))
	switch u - A {
	case 0:
		goto h
	case 1:
		goto i
	default:
		k = v
	}
d:
	y = f + int32(uint32(B^-1)>>31)
	if uint32(y) < 17 {
		g = k
		f = y
		goto g
	}
j:
	l = 25
b:
	m.StepsLeft = c
	return l & 255
c:
	*(*int32)(unsafe.Add(h, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = int32(*(*uint8)(unsafe.Add(h, uint32(b)+uint32(_consts[28]))))
	l = C
	goto b
f:
	n = base.I32_wrap_i64(int64(uint64(l0) >> 32))
	d = 0
	e = i
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = d + 1
	if uint32(a) < uint32(o) {
		b = e
		goto a
	}
	if uint32(a) < uint32(d) {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(h, uint32(d+n))))
	if 6 < uint32(p) {
		b = e
		goto a
	}
	q = d + 5
	if uint32(a) < uint32(q) {
		b = e
		goto a
	}
	z = *(*int32)(unsafe.Add(h, uint32(o+n)))
	switch p - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		j = q
	}
e:
	t = e + int32(uint32(z^-1)>>31)
	if uint32(t) < 17 {
		d = j
		e = t
		goto k
	}
	goto j
m:
	s = d + 9
	if uint32(a) < uint32(s) {
		b = e
		goto a
	}
	j = s
	goto e
l:
	r = d + 13
	if uint32(a) < uint32(r) {
		b = e
		goto a
	}
	j = r
	goto e
h:
	x = g + 13
	if uint32(a) < uint32(x) {
		b = f
		goto a
	}
	k = x
	goto d
i:
	w = g + 9
	if uint32(w) <= uint32(a) {
		k = w
		goto d
	}
	b = f
	goto a
}
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, c, g, l, t, u, v, w, x, n, y, z, A int32
	var h, B, d, i, o, C, D, E, F, G, p, H, I, J, j, k int32
	var K, e int32
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(base.B2i32(l2 == f))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn2985(m, q, l1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if s != 1 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = g + 1
	if l < 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == v {
		goto d
	}
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = 229
	*(*uint8)(unsafe.Add(a, uint32(y+g))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = A + 2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = h
	B = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(B) < uint32(h) {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = i + 1
	if o < 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == E {
		goto i
	}
	p = o
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = 226
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+184))
	j = 1
	k = J - j
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = k
	K = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(k) <= uint32(K) {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = k
	e = j
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(u)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	w = Fn11124(m, c+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+20))
		n = x + 1
		goto e
	}
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = h
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+74)) = uint8(D)
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	F = Fn11124(m, d+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		e = 0
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = G + 1
	goto j
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, i, n, x, y, c, d, e, z, o, A, f, B, p, C int32
	var D, q, E, r, g, s, t, u, v, F, j, G, H, k, I, h int32
	var J int32
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l&64 != 0 {
		goto b
	}
	i = w
c:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l&1024 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn3179(m, l0, l1, i, n)
	a = m.M
	b = m.StepsLeft
	c = y
e:
	if c != 0 {
		goto f
	}
g:
	k = 0
a:
	m.StepsLeft = b
	return k
b:
	i = l3 + 8
	goto c
h:
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	m.StepsLeft = b - 1
	J = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	x = Fn3173(m, l0, l1, i, n)
	a = m.M
	b = m.StepsLeft
	c = x
	goto e
f:
	if c&-268435456 != 268435456 {
		k = c
		goto a
	}
	d = c & 268435455
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(d) < uint32(e) {
		goto i
	}
	f = d - e + 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(B-e) < uint32(f) {
		goto j
	}
	q = e
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 2
	g = E + q<<(uint(r)%32)
	s = g + f<<(uint(r)%32)
	t = g + 4
	if uint32(t) < uint32(s) {
		goto l
	}
	u = t
m:
	v = (u+(g^-1))&-4 + 4
	if v != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = F + f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	if uint32(j) <= uint32(d) {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(G+d<<2))) = l3
	m.StepsLeft = b
	return c
i:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = z + d<<2
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l3
	m.StepsLeft = b
	return c
p:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(H)
	goto g
j:
	p = 3
	m.StepsLeft = b - 1
	C = Fn11080(m, l2, f, 4, 2, p, p, 268435455)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = D
	goto k
l:
	u = s
	goto m
n:
	base.MemoryFill(m, g, int32(0), v)
	goto o
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aW, f, d, e, C, aa, j, D, E, F, aX, g, ab, G, ac int32
	var H, ad, ae, I, J, af, ag, K, L, ah, N, t, ai, u, k, v int32
	var O, aj, ak, al, aY, l, q, aZ, am, c, an, a0, ao, ap, aq, a1 int32
	var r, w, x, ar, P, a2, n, as, at, Q, a3, au, a4, R, av, a5 int32
	var aw, S, a6, ax, ay, az, aA, T, a7, aB, a8, aC, aD, aE, h, a9 int32
	var aF, y, ba, bb, bc, U, bd, s, z, A, aG, V, be, o, aH, aI int32
	var W, bf, aJ, bg, X, aK, bh, aL, Y, bi, aM, aN, aO, aP, Z, bj int32
	var aQ, bk, aR, aS, aT, i, bl, aU, bm, aV, bn, bo, p int32
	B = 0
	aW = m.G0
	f = aW - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d + 4
	C = l1 & 255
	aa = l1 & 224
	if aa == 192 {
		goto n
	}
	if C&240 == 224 {
		goto o
	}
	if C&248 != 240 {
		goto p
	}
	j = 3
	D = 65536
	E = 1
	F = 7
g:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g = *(*int32)(unsafe.Add(a, uint32(e)+100))
	ab = aX - g
	if uint32(j) <= uint32(ab) {
		goto q
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = g - H
	m.StepsLeft = b - 1
	Fn3299(m, e, l1, (ab+H)&255, j+H)
	a = m.M
	b = m.StepsLeft
	l = 0
c:
	if l == 0 {
		p = B
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q&-2 == 8232 {
		goto r
	}
	c = d + 8
	an = q - 1114112
	if uint32(an) <= 4293918719 {
		goto s
	}
	a0 = int32(uint32(q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(a0)
	ao = q&1023 | -9216
	ap = f + 12
t:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(ao)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aq == a1 {
		goto u
	}
	aF = aq
v:
	y = 1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	*(*uint16)(unsafe.Add(a, uint32(ba+aF<<(uint(y)%32)))) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = bc + y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	if uint32(an) < 4293918720 {
		p = y
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bd == U {
		goto w
	}
	aU = U
x:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = 1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(bm+aU<<(uint(aV)%32)))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo + aV
	p = y
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return p
p:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aY - 1
	m.StepsLeft = b - 1
	Fn3298(m, e, l1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
n:
	j = 1
	D = 128
	E = B
	F = 31
	goto g
o:
	j = 2
	D = 2048
	E = B
	F = 15
	goto g
e:
	if base.B2i32(u&32736 != 864)&base.B2i32(uint32(O) <= 1114111) == 0 {
		goto y
	}
	if uint32(k) < uint32(D) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	l = 1
	goto c
A:
	ai = K << 6
	u = K
	k = ai | ah&63
	v = L
	O = ai
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = N - t
	m.StepsLeft = b - 1
	Fn3300(m, e, t)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
B:
	ad = C & F
	ae = ad << 6
	I = ae | ac&63
	if aa == 192 {
		goto C
	}
	J = g + 2
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = J
	af = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < af {
		N = J
		t = 3
		goto f
	}
	ag = I << 6
	K = ag | af&63
	if E == 0 {
		goto D
	}
	L = g + 3
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = L
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if ah <= -65 {
		goto A
	}
	N = L
	t = 4
	goto f
q:
	G = g + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = G
	ac = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if ac < -64 {
		goto B
	}
	N = G
	t = 2
	goto f
C:
	u = ad
	k = I
	v = G
	O = ae
	goto e
D:
	u = I
	k = K
	v = J
	O = ag
	goto e
y:
	aj = j + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = v - aj
	if u&131040 == 864 {
		goto E
	}
	ak = 8561246
F:
	m.StepsLeft = b - 1
	Fn3301(m, e, k, aj, ak)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
E:
	ak = 8502864
	goto F
z:
	al = j + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = v - al
	m.StepsLeft = b - 1
	Fn3301(m, e, k, al, 8477703)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aZ - 3
	am = 0
	m.StepsLeft = b - 1
	Fn11114(m, d, 303, am, 1)
	a = m.M
	b = m.StepsLeft
	p = am
	goto d
s:
	ao = q
	ap = f + 14
	goto t
u:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == d+24 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto H
	}
	if 536870911 < uint32(w) {
		goto I
	}
	x = 1
	ar = w << 2
	n = w<<(uint(x)%32) | base.B2i32(uint32(x) < uint32(x<<(uint(0-base.I32_clz(ar-x))%32)-ar))
h:
	if d+24 == r {
		goto J
	}
	ay = 1
	az = n << (uint(ay) % 32)
	m.StepsLeft = b - 1
	aA = Fn1064(m, r, az)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aD = aA
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&1 == 0 {
		goto K
	}
	aB = T & -2
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	m.StepsLeft = b - 1
	aC = Fn5610(m, a8, 2, az, r, aB)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aD = aC
		goto i
	}
	h = 0
a:
	if h == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = a9
	goto v
I:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&1 != 0 {
		goto M
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+74)) = uint8(a2)
	h = 0
	goto a
G:
	n = 64
	goto h
H:
	n = 1
	goto h
M:
	m.StepsLeft = b - 1
	Fn6732(m, P&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
j:
	h = aE
	goto a
J:
	as = n << 1
	m.StepsLeft = b - 1
	at = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto N
	}
	aw = r
	S = at
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = a6 << 1
	if ax != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	h = 1
	goto a
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&1 == 0 {
		goto R
	}
	au = Q & -2
	a4 = *(*int32)(unsafe.Add(a, uint32(au)+112))
	R = 0
	m.StepsLeft = b - 1
	av = Fn5610(m, a4, R, as, R, au)
	a = m.M
	b = m.StepsLeft
	if av == R {
		aE = 0
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = a5
	S = av
	goto O
R:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+73)) = uint8(a3)
	h = 0
	goto a
P:
	base.MemoryCopy(m, S, aw, ax)
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	aE = ay
	goto j
K:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+73)) = uint8(a7)
	h = 0
	goto a
L:
	p = 0
	goto d
w:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == d+24 {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto T
	}
	if 536870911 < uint32(z) {
		goto U
	}
	A = 1
	aG = z << 2
	o = z<<(uint(A)%32) | base.B2i32(uint32(A) < uint32(A<<(uint(0-base.I32_clz(aG-A))%32)-aG))
k:
	if d+24 == s {
		goto V
	}
	aN = 1
	aO = o << (uint(aN) % 32)
	m.StepsLeft = b - 1
	aP = Fn1064(m, s, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aS = aP
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&1 == 0 {
		goto W
	}
	aQ = Z & -2
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	m.StepsLeft = b - 1
	aR = Fn5610(m, bk, 2, aO, s, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		aS = aR
		goto l
	}
	i = 0
b:
	if i == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = bl
	goto x
U:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&1 != 0 {
		goto Y
	}
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+74)) = uint8(be)
	i = 0
	goto b
S:
	o = 64
	goto k
T:
	o = 1
	goto k
Y:
	m.StepsLeft = b - 1
	Fn6732(m, V&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto b
m:
	i = aT
	goto b
V:
	aH = o << 1
	m.StepsLeft = b - 1
	aI = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto Z
	}
	aL = s
	Y = aI
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = bi << 1
	if aM != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	i = 1
	goto b
Z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&1 == 0 {
		goto ad
	}
	aJ = W & -2
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	X = 0
	m.StepsLeft = b - 1
	aK = Fn5610(m, bg, X, aH, X, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == X {
		aT = 0
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = bh
	Y = aK
	goto aa
ad:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+73)) = uint8(bf)
	i = 0
	goto b
ab:
	base.MemoryCopy(m, Y, aL, aM)
	goto ac
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	aT = aN
	goto m
W:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(bj)
	i = 0
	goto b
X:
	p = 0
	goto d
}
func Fn3340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aW, f, d, e, C, aa, j, D, E, F, aX, g, ab, G, ac int32
	var H, ad, ae, I, J, af, ag, K, L, ah, N, t, ai, u, k, v int32
	var O, aj, ak, al, aY, l, q, aZ, am, c, an, a0, ao, ap, aq, a1 int32
	var r, w, x, ar, P, a2, n, as, at, Q, a3, au, a4, R, av, a5 int32
	var aw, S, a6, ax, ay, az, aA, T, a7, aB, a8, aC, aD, aE, h, a9 int32
	var aF, y, ba, bb, bc, U, bd, s, z, A, aG, V, be, o, aH, aI int32
	var W, bf, aJ, bg, X, aK, bh, aL, Y, bi, aM, aN, aO, aP, Z, bj int32
	var aQ, bk, aR, aS, aT, i, bl, aU, bm, aV, bn, bo, p int32
	B = 0
	aW = m.G0
	f = aW - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d + 4
	C = l1 & 255
	aa = l1 & 224
	if aa == 192 {
		goto n
	}
	if C&240 == 224 {
		goto o
	}
	if C&248 != 240 {
		goto p
	}
	j = 3
	D = 65536
	E = 1
	F = 7
g:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g = *(*int32)(unsafe.Add(a, uint32(e)+100))
	ab = aX - g
	if uint32(j) <= uint32(ab) {
		goto q
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = g - H
	m.StepsLeft = b - 1
	Fn3307(m, e, l1, (ab+H)&255, j+H)
	a = m.M
	b = m.StepsLeft
	l = 0
c:
	if l == 0 {
		p = B
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q&-2 == 8232 {
		goto r
	}
	c = d + 8
	an = q - 1114112
	if uint32(an) <= 4293918719 {
		goto s
	}
	a0 = int32(uint32(q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(a0)
	ao = q&1023 | -9216
	ap = f + 12
t:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(ao)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aq == a1 {
		goto u
	}
	aF = aq
v:
	y = 1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	*(*uint16)(unsafe.Add(a, uint32(ba+aF<<(uint(y)%32)))) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = bc + y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	if uint32(an) < 4293918720 {
		p = y
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bd == U {
		goto w
	}
	aU = U
x:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = 1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(bm+aU<<(uint(aV)%32)))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo + aV
	p = y
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return p
p:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aY - 1
	m.StepsLeft = b - 1
	Fn3306(m, e, l1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
n:
	j = 1
	D = 128
	E = B
	F = 31
	goto g
o:
	j = 2
	D = 2048
	E = B
	F = 15
	goto g
e:
	if base.B2i32(u&32736 != 864)&base.B2i32(uint32(O) <= 1114111) == 0 {
		goto y
	}
	if uint32(k) < uint32(D) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	l = 1
	goto c
A:
	ai = K << 6
	u = K
	k = ai | ah&63
	v = L
	O = ai
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = N - t
	m.StepsLeft = b - 1
	Fn3308(m, e, t)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
B:
	ad = C & F
	ae = ad << 6
	I = ae | ac&63
	if aa == 192 {
		goto C
	}
	J = g + 2
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = J
	af = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < af {
		N = J
		t = 3
		goto f
	}
	ag = I << 6
	K = ag | af&63
	if E == 0 {
		goto D
	}
	L = g + 3
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = L
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if ah <= -65 {
		goto A
	}
	N = L
	t = 4
	goto f
q:
	G = g + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = G
	ac = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if ac < -64 {
		goto B
	}
	N = G
	t = 2
	goto f
C:
	u = ad
	k = I
	v = G
	O = ae
	goto e
D:
	u = I
	k = K
	v = J
	O = ag
	goto e
y:
	aj = j + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = v - aj
	if u&131040 == 864 {
		goto E
	}
	ak = 8561246
F:
	m.StepsLeft = b - 1
	Fn3309(m, e, k, aj, ak)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
E:
	ak = 8502864
	goto F
z:
	al = j + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = v - al
	m.StepsLeft = b - 1
	Fn3309(m, e, k, al, 8477703)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aZ - 3
	am = 0
	m.StepsLeft = b - 1
	Fn11114(m, d, 303, am, 1)
	a = m.M
	b = m.StepsLeft
	p = am
	goto d
s:
	ao = q
	ap = f + 14
	goto t
u:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == d+24 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto H
	}
	if 536870911 < uint32(w) {
		goto I
	}
	x = 1
	ar = w << 2
	n = w<<(uint(x)%32) | base.B2i32(uint32(x) < uint32(x<<(uint(0-base.I32_clz(ar-x))%32)-ar))
h:
	if d+24 == r {
		goto J
	}
	ay = 1
	az = n << (uint(ay) % 32)
	m.StepsLeft = b - 1
	aA = Fn1064(m, r, az)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aD = aA
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&1 == 0 {
		goto K
	}
	aB = T & -2
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	m.StepsLeft = b - 1
	aC = Fn5610(m, a8, 2, az, r, aB)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aD = aC
		goto i
	}
	h = 0
a:
	if h == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = a9
	goto v
I:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&1 != 0 {
		goto M
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+74)) = uint8(a2)
	h = 0
	goto a
G:
	n = 64
	goto h
H:
	n = 1
	goto h
M:
	m.StepsLeft = b - 1
	Fn6732(m, P&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
j:
	h = aE
	goto a
J:
	as = n << 1
	m.StepsLeft = b - 1
	at = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto N
	}
	aw = r
	S = at
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = a6 << 1
	if ax != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	h = 1
	goto a
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&1 == 0 {
		goto R
	}
	au = Q & -2
	a4 = *(*int32)(unsafe.Add(a, uint32(au)+112))
	R = 0
	m.StepsLeft = b - 1
	av = Fn5610(m, a4, R, as, R, au)
	a = m.M
	b = m.StepsLeft
	if av == R {
		aE = 0
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = a5
	S = av
	goto O
R:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+73)) = uint8(a3)
	h = 0
	goto a
P:
	base.MemoryCopy(m, S, aw, ax)
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	aE = ay
	goto j
K:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+73)) = uint8(a7)
	h = 0
	goto a
L:
	p = 0
	goto d
w:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == d+24 {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto T
	}
	if 536870911 < uint32(z) {
		goto U
	}
	A = 1
	aG = z << 2
	o = z<<(uint(A)%32) | base.B2i32(uint32(A) < uint32(A<<(uint(0-base.I32_clz(aG-A))%32)-aG))
k:
	if d+24 == s {
		goto V
	}
	aN = 1
	aO = o << (uint(aN) % 32)
	m.StepsLeft = b - 1
	aP = Fn1064(m, s, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aS = aP
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&1 == 0 {
		goto W
	}
	aQ = Z & -2
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	m.StepsLeft = b - 1
	aR = Fn5610(m, bk, 2, aO, s, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		aS = aR
		goto l
	}
	i = 0
b:
	if i == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = bl
	goto x
U:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&1 != 0 {
		goto Y
	}
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+74)) = uint8(be)
	i = 0
	goto b
S:
	o = 64
	goto k
T:
	o = 1
	goto k
Y:
	m.StepsLeft = b - 1
	Fn6732(m, V&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto b
m:
	i = aT
	goto b
V:
	aH = o << 1
	m.StepsLeft = b - 1
	aI = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto Z
	}
	aL = s
	Y = aI
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = bi << 1
	if aM != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	i = 1
	goto b
Z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&1 == 0 {
		goto ad
	}
	aJ = W & -2
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	X = 0
	m.StepsLeft = b - 1
	aK = Fn5610(m, bg, X, aH, X, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == X {
		aT = 0
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = bh
	Y = aK
	goto aa
ad:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+73)) = uint8(bf)
	i = 0
	goto b
ab:
	base.MemoryCopy(m, Y, aL, aM)
	goto ac
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	aT = aN
	goto m
W:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(bj)
	i = 0
	goto b
X:
	p = 0
	goto d
}
func Fn3397(m *base.Module, l0 int32) {
	var ai uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, C, D, E, F, aj, ak, G, al, h, am, an, ao, ap, o int32
	var aq, f, p, H, ar, as, d, at, I, au, i, J, av, K, aw, e int32
	var q, j, L, ax, N, O, k, ay, P, Q, R, S, r, s, t, u int32
	var v, az, w, l, aA, x, y, aB, T, z, U, aC, aD, aE, aF, V int32
	var aG, W, aH, X, Y, aI, aJ, Z, aK, aL, aa, aM, aN, aO, aP, A int32
	var aQ, aR, ab, aS, aT, ac, ad, aU, aV, ae, aW, aX, af, aY, aZ, a0 int32
	var a1, B, a2, a3, ag, a4 int32
	var n, a5, ah, a6, a7 int64
	_, _, _, _, _, _, _, _ = aj, am, ao, aA, aQ, aS, a2, a4
	g = m.G0
	c = g + -64
	m.G0 = c
	C = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4294967296
	D = g + -8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	m.StepsLeft = b - 1
	E = Fn1044(m, C)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto e
	}
	aH = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aH+X))) = E
	Y = 8530256
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
	if aK < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aL
g:
	aM = *(*int32)(unsafe.Add(a, _consts[30]))
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aO == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aP = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	A = 25925896
	m.StepsLeft = b - 1
	aQ = Fn985(m, Y, aP, 1, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, A)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aR = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aS = Fn985(m, Z, aR, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = aN
	*(*int32)(unsafe.Add(a, _consts[30])) = aM
	if base.B2i32(aa == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aT+ac))) = y
	ad = 8530192
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
	if aW < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aX
m:
	aY = *(*int32)(unsafe.Add(a, _consts[30]))
	aZ = *(*int32)(unsafe.Add(a, _consts[31]))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if a0 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a1 = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	a2 = Fn985(m, ad, a1, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	a3 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a4 = Fn985(m, ae, a3, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = aZ
	*(*int32)(unsafe.Add(a, _consts[30])) = aY
	if base.B2i32(af == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if F == 4 {
		goto q
	}
	G = F
r:
	if G == 0 {
		goto s
	}
t:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	q = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	L = j & 128
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = j & 15
	if N == q {
		s = q
		t = q
		goto a
	}
	O = m.G1
	k = O + 52
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != P&1073741823 {
		x = 63
		goto b
	}
	if j&3 != 1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q - 1
	y = 0
u:
	if y != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aB != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if D != W {
		goto x
	}
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return
q:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	aj = Fn3478(m, l0+4544, g+-20, g+-56)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	G = ak
	goto r
s:
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = 0
	am = 25950264
	a5 = *(*int64)(unsafe.Add(a, _consts[36]))
	ah = a5*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[36])) = ah
	an = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(ah)>>33)), int32(100))
	if an == 0 {
		goto z
	}
A:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 1
	o = l0 + 4548
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if o == aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto t
z:
	m.StepsLeft = b - 1
	ao = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	a7 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = a6 + a7*1000000000
	goto A
B:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	p = f + 2872
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = p
	H = *(*int32)(unsafe.Add(a, uint32(f)+2876))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+2876)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(f)+2868))
	as = *(*int32)(unsafe.Add(a, uint32(f)+2864))
	if uint32(as) <= uint32(ar) {
		goto d
	}
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == p {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 300
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	J = *(*int32)(unsafe.Add(a, uint32(i)+304))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+304)) = d
	m.StepsLeft = b - 1
	Fn6647(m, i, g+-20)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(f)+2868))
	K = av + 1
	*(*int32)(unsafe.Add(a, uint32(f)+2868)) = K
	aw = *(*int32)(unsafe.Add(a, uint32(f)+2864))
	if uint32(K) < uint32(aw) {
		goto D
	}
d:
	m.G0 = h + 16
	goto C
b:
	y = x
	goto u
a:
	u = e + 4
E:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	az = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v), base.Ui32(s)))
	if v != az {
		goto E
	}
	w = 0
	if base.B2i32(N == w)|base.B2i32(L == w) == w {
		goto F
	}
G:
	l = 0
	if base.B2i32(ax == l)&base.B2i32(l <= v) != 0 {
		x = l
		goto b
	}
	aA = base.AtomicNotify(m, u, int32(0), int32(1))
	x = l
	goto b
c:
	if L != 0 {
		goto H
	}
I:
	R = P << 1 & (j << 29) >> 31 & 2147483647
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	if r == O+124 {
		s = R
		t = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r-4))) = S
	s = R
	t = k
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = e + 16
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 0
	goto G
v:
	T = 0
	z = T
	U = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+z)))
	aE = *(*int32)(unsafe.Add(a, _consts[41]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+324))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	V = U + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(V) < uint32(aG) {
		z = z + 4
		U = V
		goto J
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto y
f:
	aa = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	af = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, o, K, c, p, q, r, f, s, t, e, g, h, u, L int32
	var v, w, i, x, y, z, j, k, A, N, l, B, C, d, O, P int32
	var D, E, Q, R, F, S, T, G, U, V, W, X, n, Y, Z, H int32
	var aa int32
	_, _ = Y, aa
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+48))))
	if I != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = 32 - p
	if c != 0 {
		goto d
	}
	r = 0
e:
	f = c + r<<2
	s = -2
	t = l1 * -480352335
	if uint32(t) <= 1 {
		goto f
	}
	e = t & s
g:
	g = int32(uint32(e) >> (uint(p) % 32))
	h = f + g<<3
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2)))
	if u == 0 {
		d = h
		goto a
	}
	if e == u&-2 {
		goto h
	}
i:
	v = -1
	w = int32(int64(v<<(uint(q)%32)) ^ int64(v))
	i = w & (g + 1)
	x = f + i<<3
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if y == 0 {
		d = x
		goto a
	}
	z = i
	j = 2
	k = x
	A = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == A&-2 {
		goto k
	}
l:
	l = (z + j) & w
	B = f + l<<3
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2)))
	if C != 0 {
		z = l
		j = j + 1
		k = B
		A = C
		goto j
	}
	d = B
a:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b
	return O
m:
	P = m.G1
	D = 40
	*(*int32)(unsafe.Add(a, uint32(P+D))) = o
	E = 8530256
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+D)))
	m.StepsLeft = b - 1
	F = Fn927(m, R)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	G = T
o:
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if W == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	n = 25925896
	m.StepsLeft = b - 1
	Y = Fn985(m, E, X, 1, n)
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
	Z = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	aa = Fn985(m, F, Z, 1, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = V
	*(*int32)(unsafe.Add(a, _consts[30])) = U
	if base.B2i32(G == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	m.StepsLeft = b - 1
	o = Fn1044(m, l0)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto m
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(K)
	goto c
d:
	r = int32(1) << (uint(q) % 32)
	goto e
f:
	e = s
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == l1 {
		d = h
		goto a
	}
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == l1 {
		d = k
		goto a
	}
	goto l
n:
	G = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn3428(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, l, g, x, y, d, h, n, o, c, p, q, z, A, r int32
	var s, i, e, t, B, C, u, j, D, f, E, k int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
c:
	k = -1
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if l&1 != 0 {
		goto e
	}
	g = l & -2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	if g != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d == 18 {
		goto a
	}
	if uint32(d) < 32 {
		goto g
	}
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(d) >> 5)
	m.StepsLeft = b - 1
	E = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 0
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = -1
	o = h & (n << (uint(d) % 32))
	if o != 0 {
		goto h
	}
	c = n
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if 17 < uint32(c) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p+c<<2)))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	if q != 0 {
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	r = 18
	if c == 17 {
		k = r
		goto b
	}
	s = int32(-2) << (uint(c) % 32) & h
	if s == 0 {
		goto c
	}
	i = base.I32_ctz(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if 17 < uint32(i) {
		goto a
	}
	e = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(p+e<<2)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	if t != 0 {
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(C)
	if e == 17 {
		k = r
		goto b
	}
	u = int32(-2) << (uint(e) % 32) & h
	if u == 0 {
		goto c
	}
	j = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	if uint32(j) <= 17 {
		e = j
		goto j
	}
	goto a
h:
	c = base.I32_ctz(o)
	goto i
}
func Fn3459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, h, K, e, aF, aG, aH, k, L, v, N, o, O, P, Q, R int32
	var w, S, T, U, aI, V, W, X, Y, Z, x, y, z, aa, aJ, ab int32
	var ac, ad, A, B, ae, aK, aL, af, ag, aM, aN, p, aO, f, ah, aP int32
	var ai, q, aj, aQ, C, ak, aR, al, am, an, aS, D, ao, aT, ap, aq int32
	var aU, aV, aW, aX, aY, ar, i, as, l, r, aZ, E, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, c, at, s, ba, bb, au, F, av, aw, ax int32
	var bc, bd, be, bf, bg, j, ay, n, t, bh, G, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, d, az, bs, bt, bu, H, aA, aB, bv, bw, bx int32
	var by, bz int32
	var u, g, I, J, bA, aC, aD int64
	_ = aO
	aE = m.G0
	h = aE - 16
	m.G0 = h
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	if 18446743571198377984 <= uint64(u) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
h:
	ar = 9
	g = base.I64_extend_i32_u(l0 + ar)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = base.I64_extend_i32_u(l1 + ar)
	if I != J {
		goto m
	}
n:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
l:
	K = base.I32_wrap_i64(u) & -1048576
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aF != 1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l1 == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = -2
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	N = v * -480352335
	if uint32(N) <= 1 {
		goto p
	}
	o = N & L
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = int32(uint32(o) >> (uint(O) % 32))
	Q = P << 2
	R = k + Q
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if w == 0 {
		goto a
	}
	S = 32 - O
	if k != 0 {
		goto r
	}
	T = 0
s:
	U = k + T<<2
	if o == w&-2 {
		goto t
	}
u:
	V = -1
	W = int32(int64(V<<(uint(S)%32)) ^ int64(V))
	X = W & (P + 1)
	Y = k + X<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto a
	}
	x = 2
	y = Z
	z = X
	aa = Y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == y&-2 {
		goto w
	}
x:
	ab = (x + z) & W
	ac = k + ab<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		x = x + 1
		y = ad
		z = ab
		aa = ac
		goto v
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	ah = h + 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aP != 1 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+256))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aj != 0 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if an != 0 {
		goto A
	}
B:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aU != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(aX) < uint32(aY) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 19)
	a = m.M
	b = m.StepsLeft
f:
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
p:
	o = L
	goto q
r:
	T = int32(1) << (uint(S) % 32)
	goto s
i:
	if uint32(A) < 2 {
		goto a
	}
	if A&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = 1
	ag = aL - af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN != 0 {
		goto G
	}
	p = 0
H:
	if base.B2i32(uint32(p) < 5)|base.B2i32(uint32(int32(uint32(p)>>2)) < uint32(ag)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn1135(m, e, int32(uint32(p)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
t:
	aI = *(*int32)(unsafe.Add(a, uint32(Q+U)))
	if aI == v {
		A = w
		B = R
		goto i
	}
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(U+z<<2)))
	if aJ == v {
		A = y
		B = aa
		goto i
	}
	goto x
E:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK + ae
	goto F
G:
	p = af << (uint(32-aM) % 32)
	goto H
I:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	C = aQ
	ak = aj << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ai-aR) <= 1048575 {
		goto f
	}
	al = 4
	am = ak - al
	if am != 0 {
		C = C + al
		ak = am
		goto J
	}
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+80))
	D = aS
	ao = an << 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ai-aT) <= 1048575 {
		goto f
	}
	ap = 4
	aq = ao - ap
	if aq != 0 {
		D = D + ap
		ao = aq
		goto K
	}
	goto B
C:
	m.StepsLeft = b - 1
	aV = Fn1535(m, f, f+28)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto I
	}
	goto D
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	i = base.I32_wrap_i64(I)
	if i&1 == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(i&-2)+8)) = g
M:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&1 == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(j&-2))) = g
O:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = J
	goto n
L:
	as = i + 24
	aC = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint64(aC) < 18446743571198377984 {
		goto d
	}
	l = base.I32_wrap_i64(aC)
	r = l & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if aZ != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a0 == 0 {
		goto d
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a2 == 1 {
		goto P
	}
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, a7, l, a9)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(as))) = g
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if c == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if at != i {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(s) {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+196))
	au = bb + s
	if au == 0 {
		goto g
	}
	F = au
S:
	av = base.B2i32(s != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = av
	aw = 2
	if uint32(F) <= uint32(aw) {
		goto T
	}
	ax = F
U:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ax - av
V:
	goto M
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+172)))
	if a4 != a6 {
		goto d
	}
	goto Q
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto V
g:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bc != 1 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bd != 0 {
		goto b
	}
	if at != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = i
	bf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bf) < uint32(bg) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	if s != 2 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+196))
	F = ba + 2
	goto S
T:
	ax = aw
	goto U
X:
	m.StepsLeft = b - 1
	be = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto W
	}
	goto Y
N:
	ay = j + 16
	aD = *(*int64)(unsafe.Add(a, uint32(ay)))
	if uint64(aD) < 18446743571198377984 {
		goto e
	}
	n = base.I32_wrap_i64(aD)
	t = n & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if bh != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if bi == 0 {
		goto e
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bj)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if bk == 1 {
		goto Z
	}
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, bp, n, br)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(ay))) = g
	if uint64(g) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if d == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if az != j {
		goto ab
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch bs {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bv != 1 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bw != 0 {
		goto c
	}
	if az != 0 {
		goto ae
	}
j:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	by = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(by) < uint32(bz) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
c:
	goto O
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bm != bo {
		goto e
	}
	goto aa
af:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	aA = 1
	if uint32(H) <= uint32(aA) {
		goto ag
	}
	aB = H
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aB
	goto c
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = bu
	goto k
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = bt + 1
	goto k
ag:
	aB = aA
	goto ah
ae:
	m.StepsLeft = b - 1
	bx = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto af
	}
	goto j
	goto j
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, f, V, g, D, W, X, Y, Z, aO, aP, aQ, aR, aS, aT, aU int32
	var E, aa, ab, ac, ad, ae, af, p, n, aV, h, ag, q, F, ah, ai int32
	var aj, ak, aW, aX, aY, aZ, a0, a1, a2, G, al, am, an, ao, ap, aq int32
	var r, a3, H, I, s, ar, c, i, t, a4, a5, a6, a7, J, u, K int32
	var as, at, a8, v, L, a9, j, au, w, N, av, aw, ax, ay, ba, bb int32
	var bc, bd, be, bf, bg, O, az, aA, aB, aC, aD, aE, x, bh, P, Q int32
	var y, aF, d, k, z, bi, bj, bk, bl, R, A, S, aG, aH, bm, o int32
	var aI, aJ, e, l, B, bn, bo, bp, bq, T, C, U, aK, aL, br, aM int32
	aN = m.G0
	f = aN - 16
	m.G0 = f
	if 2 <= uint32(l1) {
		goto g
	}
	aM = l0
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return aM
g:
	V = 1
	g = int32(uint32(l1) >> (uint(V) % 32))
	D = g - V
	if D == 0 {
		p = l0
		goto a
	}
	W = 7
	X = D & W
	if uint32(W) <= uint32(g-2) {
		goto i
	}
	ab = l0
j:
	ac = ab
	ad = X
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	af = ad - 1
	if af != 0 {
		ac = ae
		ad = af
		goto k
	}
	p = ae
a:
	n = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aV = m.G0
	h = aV - 16
	m.G0 = h
	if 2 <= uint32(g) {
		goto l
	}
	v = l0
m:
	m.G0 = h + 16
	L = l1 - g
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	if 2 <= uint32(L) {
		goto n
	}
	o = n
o:
	m.G0 = j + 16
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aI
	if v|o == aI {
		goto b
	}
	if v == 0 {
		goto p
	}
	aJ = base.B2i32(o != 0)
	e = v
	l = o
	B = f + 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ&1 == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(bn) <= uint32(bo) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = e
	C = bq
	U = l + 12
t:
	if T != 0 {
		aJ = base.B2i32(C != 0)
		e = T
		l = C
		B = U
		goto q
	}
	aK = C
	aL = U
u:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
b:
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = br
	goto h
i:
	Y = l0
	Z = D & -8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aa = Z - 8
	if aa != 0 {
		Y = E
		Z = aa
		goto v
	}
	if X == 0 {
		p = E
		goto a
	}
	ab = E
	goto j
l:
	ag = 1
	q = int32(uint32(g) >> (uint(ag) % 32))
	F = q - ag
	if F == 0 {
		r = l0
		goto c
	}
	ah = 7
	ai = F & ah
	if uint32(ah) <= uint32(q-2) {
		goto w
	}
	am = l0
x:
	an = am
	ao = ai
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aq = ao - 1
	if aq != 0 {
		an = ap
		ao = aq
		goto y
	}
	r = ap
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	m.StepsLeft = b - 1
	I = Fn3493(m, l0, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn3493(m, a3, g-q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	if I|s == H {
		goto d
	}
	if I == 0 {
		goto z
	}
	ar = base.B2i32(s != 0)
	c = I
	i = s
	t = h + 12
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar&1 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(a4) <= uint32(a5) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = c
	u = a7
	K = i + 12
D:
	if J != 0 {
		ar = base.B2i32(u != 0)
		c = J
		i = u
		t = K
		goto A
	}
	as = u
	at = K
E:
	*(*int32)(unsafe.Add(a, uint32(at))) = as
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = a8
	goto m
w:
	aj = l0
	ak = F & -8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	al = ak - 8
	if al != 0 {
		aj = G
		ak = al
		goto F
	}
	if ai == 0 {
		r = G
		goto c
	}
	am = G
	goto x
z:
	as = s
	at = h + 12
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = a6
	u = i
	K = c + 12
	goto D
n:
	au = 1
	w = int32(uint32(L) >> (uint(au) % 32))
	N = w - au
	if N == 0 {
		x = n
		goto e
	}
	av = 7
	aw = N & av
	if uint32(av) <= uint32(w-2) {
		goto G
	}
	aA = n
H:
	aB = aA
	aC = aw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aE = aC - 1
	if aE != 0 {
		aB = aD
		aC = aE
		goto I
	}
	x = aD
e:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	m.StepsLeft = b - 1
	Q = Fn3493(m, n, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn3493(m, bh, L-w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	if Q|y == P {
		goto f
	}
	if Q == 0 {
		goto J
	}
	aF = base.B2i32(y != 0)
	d = Q
	k = y
	z = j + 12
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF&1 == 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bi) <= uint32(bj) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = d
	A = bl
	S = k + 12
N:
	if R != 0 {
		aF = base.B2i32(A != 0)
		d = R
		k = A
		z = S
		goto K
	}
	aG = A
	aH = S
O:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
f:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = bm
	goto o
G:
	ax = n
	ay = N & -8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	az = ay - 8
	if az != 0 {
		ax = O
		ay = az
		goto P
	}
	if aw == 0 {
		x = O
		goto e
	}
	aA = O
	goto H
J:
	aG = y
	aH = j + 12
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = bk
	A = k
	S = d + 12
	goto N
p:
	aK = o
	aL = f + 12
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = bp
	C = l
	U = e + 12
	goto t
}
func Fn3512(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, e, b, g, h, i, j, k, l, n, o, p int32
	var c int64
	f = m.G0
	e = 176
	b = f - e
	m.G0 = b
	m.StepsLeft = d - 1
	g = Fn3481(m, l0+4544)
	a = m.M
	d = m.StepsLeft
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	m.StepsLeft = d - 1
	i = Fn3480(m, h, b+80)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	m.StepsLeft = d - 1
	k = Fn3480(m, j, b - -64)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	m.StepsLeft = d - 1
	l = Fn3480(m, l0+4616, b+48)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	m.StepsLeft = d - 1
	n = Fn3480(m, l0+4800, b+32)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	m.StepsLeft = d - 1
	o = Fn3480(m, l0+4864, b+16)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	m.StepsLeft = d - 1
	p = Fn3480(m, l0+4928, b)
	a = m.M
	d = m.StepsLeft
	m.G0 = b + e
	m.StepsLeft = d
	return (p | (o | (n | (l | (k | (i | g)))))) & 1
}
func Fn3536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, t, i, j, k, f, u, v, w, x, l, n, g int32
	var y, o, z, A, B, h, C, D, d, p, E, F, G, q, H, I int32
	var J, K, L int32
	_, _, _, _ = v, z, G, L
	r = m.G0
	c = r - 16
	m.G0 = c
	e = l1 & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	i = int32(uint32(l1) >> 3)
	j = int32(1) << (uint(i) % 32)
	k = e - -64
	f = k + int32(uint32(l1)>>6)&16380 - 256
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if j&u != 0 {
		goto a
	}
	if t == 2 {
		goto d
	}
	l = 1
	n = i&131071 + l
	g = k + int32(uint32(n)>>3)&32764 - 256
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	o = l << (uint(n) % 32)
	if y&o != 0 {
		goto a
	}
	z = 0
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	B = int32(int64(A) | int64(o))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
e:
	h = 0
	if l1 == h {
		d = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C != 0 {
		d = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	d = l0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8457397)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == H {
		goto c
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(q))
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != 0 {
		goto f
	}
g:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	v = 0
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	x = int32(int64(w) | int64(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(x))
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var Y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, ac, w, x, y, e, ad, ae, z, A, af, d, j int32
	var f, B, ag, C, D, g, ah, E, F, G, H, k, l, n, o, p int32
	var ai, q, h, aj, r, s, ak, I, t, J, al, am, an, ao, K, ap int32
	var L, N, aq, i, ar, as, O, P, at, au, Q, av, aw, R, ax, ay int32
	var az, aA, u, aB, aC, S, aD, aE, T, U, aF, aG, V, aH, aI, W int32
	var aJ, aK, aL, aM, v, aN, aO, X, aP int32
	_, _, _, _, _ = aj, aB, aD, aN, aP
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto d
	}
	N = 0
	aq = m.G0
	i = aq - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	m.StepsLeft = b - 1
	ar = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G1
	T = 40
	*(*int32)(unsafe.Add(a, uint32(aE+T))) = s
	U = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+T)))
	m.StepsLeft = b - 1
	V = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	if aH < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	W = aI
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aL == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, U, aM, 1, v)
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
h:
	m.StepsLeft = b - 1
	aO = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, V, aO, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = aK
	*(*int32)(unsafe.Add(a, _consts[30])) = aJ
	if base.B2i32(W == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	as = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(as+O))) = y
	P = 8530256
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[29]))
	if av < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = aw
m:
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if az == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aA = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aB = Fn985(m, P, aA, 1, u)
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
n:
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
	*(*int32)(unsafe.Add(a, _consts[31])) = ay
	*(*int32)(unsafe.Add(a, _consts[30])) = ax
	if base.B2i32(R == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	x = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	m.StepsLeft = b - 1
	y = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+1028))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+76))
	z = 1048576
	if uint32(z) <= uint32(l2) {
		goto q
	}
	A = l2
r:
	*(*int64)(unsafe.Add(a, uint32(ad+ae<<3))) = base.I64_extend_i32_u(l3+ac) | base.I64_extend_i32_u(A-l3)<<32
	af = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = af + 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = f & 128
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = f & 15
	if C == j {
		l = j
		n = j
		goto a
	}
	D = m.G1
	g = D + 52
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != E&1073741823 {
		r = 63
		goto b
	}
	if f&3 != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F - 1
	s = 0
s:
	if s != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != L {
		goto v
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return
q:
	A = z
	goto r
b:
	s = r
	goto s
a:
	o = d + 4
x:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(p), base.Ui32(l)))
	if p != ai {
		goto x
	}
	q = 0
	if base.B2i32(C == q)|base.B2i32(B == q) == q {
		goto y
	}
z:
	h = 0
	if base.B2i32(ag == h)&base.B2i32(h <= p) != 0 {
		r = h
		goto b
	}
	aj = base.AtomicNotify(m, o, int32(0), int32(1))
	r = h
	goto b
c:
	if B != 0 {
		goto A
	}
B:
	G = E << 1 & (f << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	if k == D+124 {
		l = G
		n = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = H
	l = G
	n = g
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = d + 16
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto z
t:
	I = 0
	t = I
	J = I
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+t)))
	an = *(*int32)(unsafe.Add(a, _consts[41]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+324))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	K = J + 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(K) < uint32(ap) {
		t = t + 4
		J = K
		goto C
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto w
l:
	R = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
f:
	W = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, c, k, G, l, n, o, h, H, p, q, r, I, s, t int32
	var u, i, J, v, w, X, x, K, y, z, A, j, L, B, C, Y int32
	var Z, N, aa, d, O, D, ab, P, Q, R, ac, E, f, ad, ae, g int32
	var S, af, ag, T, ah, ai, U, aj, ak, al, am, F, an, ao, V, ap int32
	_, _, _ = ab, an, ap
	W = m.G0
	e = W - 320
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn926(m, l0)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		g = l1
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(k == 0)|base.B2i32(k != G) != 0 {
		p = k
		q = G
		goto b
	}
	l = c + 1
	n = 8509386
f:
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
	H = 1
	if h == o {
		l = l + H
		n = n + H
		goto f
	}
	p = h
	q = o
b:
	if p-q == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(r == 0)|base.B2i32(r != I) != 0 {
		v = r
		w = I
		goto c
	}
	s = c + 1
	t = 8407511
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i == 0 {
		v = i
		w = u
		goto c
	}
	J = 1
	if i == u {
		s = s + J
		t = t + J
		goto h
	}
	v = i
	w = u
c:
	if v-w == 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(x == 0)|base.B2i32(x != K) != 0 {
		B = x
		C = K
		goto d
	}
	y = c + 1
	z = 8453113
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if j == 0 {
		B = j
		C = A
		goto d
	}
	L = 1
	if j == A {
		y = y + L
		z = z + L
		goto j
	}
	B = j
	C = A
d:
	if B-C == 0 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 47 {
		E = c
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn926(m, 8550261)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		E = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 300
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	O = 16
	D = e + O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	m.StepsLeft = b - 1
	ab = Fn10906(m, d+O, 8451625, e)
	a = m.M
	b = m.StepsLeft
	P = 299
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) <= uint32(Q) {
		goto l
	}
	R = Q
m:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(D+R))) = uint8(ac)
	m.G0 = d + 32
	E = D
e:
	m.StepsLeft = b - 1
	f = Fn972(m, E, 8537655)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if ad != 0 {
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae | 64
	g = f
a:
	m.G0 = e + 320
	m.StepsLeft = b
	return g
n:
	S = 8513226
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+40)))
	m.StepsLeft = b - 1
	T = Fn927(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	if ah < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ai = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	U = ai
r:
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if al == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	am = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	F = 25925896
	m.StepsLeft = b - 1
	an = Fn985(m, S, am, 1, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, F)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	ao = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	V = 25925896
	m.StepsLeft = b - 1
	ap = Fn985(m, T, ao, 1, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = ak
	*(*int32)(unsafe.Add(a, _consts[30])) = aj
	if base.B2i32(U == 0) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611551
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 0
	goto a
i:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	g = X
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	g = Y
	goto a
l:
	R = P
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 10
	goto p
q:
	U = 0
	goto r
t:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn3875(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	switch l0 {
	case 0:
		b = l0
		goto a
	case 1, 2:
		goto b
	case 3, 21:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	case 22:
		goto u
	case 23:
		goto v
	case 24:
		goto w
	case 25:
		goto x
	case 26:
		goto y
	case 27:
		goto z
	case 28:
		goto A
	case 29:
		goto B
	case 30:
		goto C
	case 31:
		goto D
	case 32:
		goto E
	case 33:
		goto F
	case 34:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
b:
	b = 135
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611670
	base.Wasm_trap_unreachable()
	for {
	}
E:
	return 588
D:
	return 587
C:
	return 586
B:
	return 557
A:
	return 575
z:
	return 570
y:
	return 577
x:
	return 583
w:
	return 582
v:
	return 581
u:
	return 580
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605637
	base.Wasm_trap_unreachable()
	for {
	}
q:
	return 589
t:
	return 563
s:
	return 562
p:
	return 561
o:
	return 579
n:
	return 578
m:
	return 569
l:
	return 571
k:
	return 568
j:
	return 565
i:
	return 560
h:
	return 564
g:
	return 576
f:
	return 558
e:
	return 574
d:
	return 566
c:
	return 572
}
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, g, j, s, am, C, d, D, e, an, t, k, u int32
	var l, h, E, F, G, H, I, n, J, ao, v, K, L, N, ap, aq int32
	var O, P, ar, as, at, au, av, aw, ax, ay, Q, w, o, R, S, i int32
	var T, U, V, W, c, X, Y, Z, x, p, az, q, aA, aB, r, y int32
	var z, A, aC, aD, B, f, aE, aF, aG, aa, aH, ab, aI, aJ, ac, ad int32
	var ae, af, ag, ah, aK, aL, aM int32
	var aN int64
	ai = l1
	aj = l2
	ak = l3
	al = m.G0
	g = al - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = j + 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(am-C) < uint32(s) {
		goto f
	}
	O = j
	P = C
g:
	ar = 24
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(as+at+2))) = uint16(ai)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(au+av+4))) = uint16(aj)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aw+ax+6))) = uint16(ak)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = ay + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l4 != 0 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aK+aL+8))) = ah
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aM + 12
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
		e = int32(1) << (uint(0-base.I32_clz(j+11)) % 32)
		goto b
	}
	e = (j + 1048587) & -1048576
b:
	an = m.G0
	t = an - 32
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
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = ap
	P = aq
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
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = ao + (v - K)
	N = K - v
	if N != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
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
	w = l4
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
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aA) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aC) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	aD = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = aD
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aI, ab)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aJ + ac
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
	aB = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = aB
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = aH
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var k, A, c, d, l, e, n, o, p, q, r, f, s, t, g, h int32
	var u, i, v, w, x, j, y, z, B, C, D, E, F, G int32
	k = 0
	switch l1 - 1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
f:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8594514
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	E = D & 15
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	G = F & 240
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	goto f
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = 8594465
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = 2
	t = int32(uint32(f) >> (uint(s) % 32))
	if f&s != 0 {
		goto h
	}
	j = t
i:
	if f&1 != 0 {
		goto j
	}
	y = j
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	m.StepsLeft = b
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = A
	d = 0
	l = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 1
	n = c + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	p = int32(int64(int32(uint32(o)>>(uint(e)%32))<<(uint(d)%32)) | int64(l))
	if o&e != 0 {
		c = n
		d = d + 7
		l = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	m.StepsLeft = b
	return
h:
	g = r
	h = 0
	u = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	v = g + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	x = int32(int64(int32(uint32(w)>>(uint(i)%32))<<(uint(h)%32)) | int64(u))
	if w&i != 0 {
		g = v
		h = h + 7
		u = x
		goto m
	}
	j = x<<6 | t
	goto i
j:
	y = 0 - j
	goto k
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, J, b, n, K, L, N, o, O, P, Q, p, R, S, f, T int32
	var U, V, q, W, X, Y, Z, aa, e, r, ab, ac, ad, s, ae, af int32
	var ag, t, ah, ai, aj, u, ak, al, v, am, an, g, ao, ap, aq, w int32
	var ar, as, at, x, au, av, h, aw, ax, ay, y, az, aA, aB, z, aC int32
	var aD, i, aE, aF, aG, A, aH, aI, aJ, aK, aL, B, aM, aN, aO, C int32
	var aP, aQ, D, aR, aS, j, aT, aU, aV, E, aW, aX, aY, F, aZ, a0 int32
	var k, a1, a2, a3, G, a4, a5, a6, H, a7, a8, l, a9, ba, bb, I int32
	var bc, bd, be, bf int32
	d = l3
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(J)
	b = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == K {
		goto a
	}
	o = n
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 247
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	f = p
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == f {
		goto d
	}
	q = f
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(q+W))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa + 1
	m.StepsLeft = c - 1
	Fn4706(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == ab {
		goto g
	}
	s = r
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = int32(uint32(e)>>17)&32640 | (int32(uint32(e)>>10)&4194240 | (int32(uint32(e)>>3)&536870880 | e))
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == ah {
		goto i
	}
	u = t
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(u+ak))) = uint8(d)
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	g = v
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == g {
		goto l
	}
	w = g
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w+ar))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	h = x
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == h {
		goto o
	}
	y = h
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y+az))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	i = z
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE == i {
		goto r
	}
	A = i
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(A+aH))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 1
t:
	m.StepsLeft = c
	return
u:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = S
	goto c
a:
	m.StepsLeft = c - 1
	L = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = N
	goto b
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto f
d:
	m.StepsLeft = c - 1
	U = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = V
	goto e
w:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aL)
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == aM {
		goto x
	}
	C = B
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(C+aP))) = uint8(d)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	j = D
z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == j {
		goto A
	}
	E = j
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(E+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = aY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	k = F
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 == k {
		goto D
	}
	G = k
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(G+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	l = H
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == l {
		goto G
	}
	I = l
H:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(I+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 1
I:
	m.StepsLeft = c
	return
g:
	m.StepsLeft = c - 1
	ac = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ad
	goto h
J:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = an
	goto k
i:
	m.StepsLeft = c - 1
	ai = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ai == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = aj
	goto j
K:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = av
	goto n
l:
	m.StepsLeft = c - 1
	ap = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = aq
	goto m
L:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = aD
	goto q
o:
	m.StepsLeft = c - 1
	ax = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = ay
	goto p
M:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aK)
	goto t
r:
	m.StepsLeft = c - 1
	aF = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aF == 0 {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = aG
	goto s
N:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aS
	goto z
x:
	m.StepsLeft = c - 1
	aN = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = aO
	goto y
O:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = a0
	goto C
A:
	m.StepsLeft = c - 1
	aU = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aU == 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = aV
	goto B
P:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = a8
	goto F
D:
	m.StepsLeft = c - 1
	a2 = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = a3
	goto E
Q:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bf)
	goto I
G:
	m.StepsLeft = c - 1
	ba = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ba == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = bb
	goto H
}
func Fn4913(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, u, d, v, w, x, e, f, y, z, g, A int32
	var h, B, C, i, D, E, j, F, G, H, k, I, J, K, l, n int32
	var L, N, o, O, p, P, Q, R int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < r {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+12))
		m.StepsLeft = b - 1
		m.T0[t].(func(*base.Module, int32, int32))(m, c, 32)
		a = m.M
		b = m.StepsLeft
	} else {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if u != 1 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			w = *(*int32)(unsafe.Add(a, uint32(v)+12))
			m.StepsLeft = b - 1
			m.T0[w].(func(*base.Module, int32, int32))(m, d, 10)
			a = m.M
			b = m.StepsLeft
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			if x <= 0 {
			} else {
				e = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					y = *(*int32)(unsafe.Add(a, uint32(f)))
					z = *(*int32)(unsafe.Add(a, uint32(y)))
					m.StepsLeft = b - 1
					m.T0[z].(func(*base.Module, int32, int32, int32))(m, f, 8629912, 2)
					a = m.M
					b = m.StepsLeft
					g = e + 1
					A = *(*int32)(unsafe.Add(a, uint32(l0)))
					if g < A {
						e = g
						continue
					}
					break
					break
				}
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, h, 93)
	a = m.M
	b = m.StepsLeft
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(i)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D - 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i < E {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		F = *(*int32)(unsafe.Add(a, uint32(j)))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		m.StepsLeft = b - 1
		m.T0[G].(func(*base.Module, int32, int32))(m, j, 32)
		a = m.M
		b = m.StepsLeft
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if H != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			I = *(*int32)(unsafe.Add(a, uint32(k)))
			J = *(*int32)(unsafe.Add(a, uint32(I)+12))
			m.StepsLeft = b - 1
			m.T0[J].(func(*base.Module, int32, int32))(m, k, 10)
			a = m.M
			b = m.StepsLeft
			K = *(*int32)(unsafe.Add(a, uint32(l0)))
			if K <= 0 {
			} else {
				l = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					L = *(*int32)(unsafe.Add(a, uint32(n)))
					N = *(*int32)(unsafe.Add(a, uint32(L)))
					m.StepsLeft = b - 1
					m.T0[N].(func(*base.Module, int32, int32, int32))(m, n, 8629912, 2)
					a = m.M
					b = m.StepsLeft
					o = l + 1
					O = *(*int32)(unsafe.Add(a, uint32(l0)))
					if o < O {
						l = o
						continue
					}
					break
					break
				}
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, p, 125)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	m.StepsLeft = b
	return
}
func Fn4940(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, b, o, p, L, N, q, r, g, s, h, O, t, u, P, d int32
	var v, Q, R, S, w, x, T, U, V, e, y, W, X, Y, Z, aa int32
	var z, ab, ac, A, ad, ae, B, i, f, af, j, k, l, C, D, E int32
	var F, ag, G, ah, ai, aj, ak, al, H, am, an, ao, ap, aq, ar int32
	var as, at, au, av, I, n, aw, ax, ay, az, aA, J, aB, aC, aD int64
	_ = ao
	K = m.G0
	b = K - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	if l1 != 0 {
		goto d
	}
e:
	m.G0 = b + 96
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = m.G0
	p = o + -64
	m.G0 = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L != 7 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(P)+120))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(v)
	switch v {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if 3 <= uint32(S) {
		goto f
	}
	w = l0 + 252
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(x)
	switch x {
	case 0:
		goto b
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = c - 1
	N = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == 0 {
		goto m
	}
	u = q
n:
	m.StepsLeft = c - 1
	Fn4487(m, o+-56, N, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = c - 1
	r = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(g) < uint32(h) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(h+O) < uint32(g) {
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn4922(m, r, g-h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t
	u = t
	goto n
a:
	m.G0 = p - -64
	goto j
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(R)
	at = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	goto a
h:
	as = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	goto a
b:
	V = m.G0
	e = V - 16
	m.G0 = e
	m.StepsLeft = c - 1
	y = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == 7 {
		goto o
	}
	m.StepsLeft = c - 1
	ao = Fn4937(m, l1)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+256)) = uint8(U)
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = av
	goto b
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w))) = au
	goto b
p:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aB
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ap
	if base.I32_wrap_i64(J) != 0 {
		goto q
	}
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = aD
	m.StepsLeft = c - 1
	Fn4946(m, l0)
	a = m.M
	c = m.StepsLeft
	goto e
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+28))
	m.StepsLeft = c - 1
	z = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(z)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+32))
	m.StepsLeft = c - 1
	A = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+28))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	i = y + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + i
	f = i + (ad - ae)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + (ab - ac)
	if i != 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	F = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(F)+36))
	m.StepsLeft = c - 1
	G = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(G)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = c - 1
	Fn4699(m, b+40, b, F+ag, ah-ai)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == 7 {
		goto u
	}
	H = l1
v:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	m.StepsLeft = c - 1
	an = Fn4935(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	m.G0 = e + 16
	goto p
s:
	m.StepsLeft = c - 1
	Fn4977(m, 43, 8463534, 0)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	j = af
	k = B
	I = 0
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = 1
	C = j + l
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = base.I64_extend_i32_u(int32(uint32(D)>>(uint(l)%32)))<<(uint(base.I64_extend_i32_u(k))%64) | I
	if D&l != 0 {
		j = C
		k = k + 7
		I = n
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(uint64(n) >> 6)
	E = base.I32_wrap_i64(n) & 63
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	m.StepsLeft = c - 1
	Fn4977(m, 43, 8406582, e)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	H = al + 20
	goto v
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = c - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, b+56, l0+80)
	a = m.M
	c = m.StepsLeft
	goto r
}
func Fn4953(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, l, x, Z, d, e, h, y, n, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, z, c, aj, ak, al, f, A, o, B, i, C, D, E int32
	var F, p, G, H, I, am, J, K, L, N, O, q, r, s, P, an int32
	var Q, R, S, t, u, T, ao, ap, U, V, aq, ar, j, as, W, at int32
	var v int32
	var k, X, w int64
	_ = as
	Y = m.G0
	g = Y - 16
	m.G0 = g
	if l0 != 0 {
		goto d
	}
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		goto f
	}
	v = l
g:
	if l0+16 != v {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	Z = m.G1
	d = l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(k)
	h = e & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto k
	}
	c = y
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak == d {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -2
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = o * -480352335
	if uint32(B) <= 1 {
		goto n
	}
	i = B & A
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(uint32(i) >> (uint(C) % 32))
	E = D << 2
	F = f + E
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == 0 {
		goto a
	}
	G = 32 - C
	if f != 0 {
		goto p
	}
	H = 0
q:
	I = f + H<<2
	if i == p&-2 {
		goto r
	}
s:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = f + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	q = 2
	r = O
	s = L
	P = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r&-2 {
		goto u
	}
v:
	Q = (q + s) & K
	R = f + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		q = q + 1
		r = S
		s = Q
		P = R
		goto t
	}
a:
	W = d + 8
	if uint32(W) < uint32(l+x<<3) {
		d = W
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = at
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		w = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ac == 1 {
		goto w
	}
x:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, e, ai)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(X) < 18446743571198377984 {
		goto a
	}
	w = X
b:
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if z == 0 {
		goto a
	}
	c = z
	goto l
w:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if ae != af {
		w = k
		goto b
	}
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
n:
	i = A
	goto o
p:
	H = int32(1) << (uint(G) % 32)
	goto q
c:
	if uint32(t) < 2 {
		goto a
	}
	if t&1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 1
	V = ap - U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto A
	}
	j = 0
B:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn1135(m, c, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
r:
	am = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if am == o {
		t = p
		u = F
		goto c
	}
	goto s
u:
	an = *(*int32)(unsafe.Add(a, uint32(I+s<<2)))
	if an == o {
		t = r
		u = P
		goto c
	}
	goto v
y:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + T
	goto z
A:
	j = U << (uint(32-aq) % 32)
	goto B
h:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, o, f, c, d, p, ad, G, q, z, r, ae, H, s, A, t int32
	var af, B, u, C, v, ag, I, J, g, h, l, ah, w, D, ai, K int32
	var L, N, O, E, P, F, j, k, x, Q, aj, R, S, y, T, i int32
	var ak, U, al, am, V, an, ao, ap, aq, e, W, ar, as, at, X, au int32
	var Y, av, aw, n, ax, ay, az, Z, aA, aa, ab int32
	ac = m.G0
	o = ac - 16
	m.G0 = o
	if l2 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = l1
	d = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	if base.B2i32(c&3 == p)|base.B2i32(d == p) == p {
		goto h
	}
	g = c
	h = d
	l = base.B2i32(d != p)
c:
	if l == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(10 == ah)|base.B2i32(uint32(h) < 4) == 0 {
		goto i
	}
	P = g
	F = h
j:
	if F == 0 {
		goto f
	}
	j = P
	k = F
a:
	x = j
	Q = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 10 == aj {
		goto l
	}
	R = 1
	S = Q - R
	if S != 0 {
		x = x + R
		Q = S
		goto k
	}
f:
	y = 0
m:
	T = y - c
	if y != 0 {
		goto n
	}
	i = d
o:
	if i == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ak) < uint32(U+i) {
		goto p
	}
	V = U
q:
	if i != 0 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao + i
d:
	if y == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == ar {
		goto t
	}
	X = W
u:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(X+au))) = uint8(Y)
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+280))
	n = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[49])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if ax == Y {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if az == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if Z == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	m.StepsLeft = b - 1
	Fn2034(m, n, Z, 4, 8452465, o)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aa = T + 1
	ab = d - aa
	if ab != 0 {
		c = c + aa
		d = ab
		goto g
	}
e:
	m.G0 = o + 16
	m.StepsLeft = b
	return
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad == 10 {
		goto v
	}
	G = 1
	q = d - G
	z = 0
	r = c + G
	if base.B2i32(r&3 == z)|base.B2i32(q == z) != 0 {
		g = r
		h = q
		l = base.B2i32(q != z)
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae == 10 {
		j = r
		k = q
		goto a
	}
	H = 2
	s = d - H
	A = 0
	t = c + H
	if base.B2i32(t&3 == A)|base.B2i32(s == A) != 0 {
		g = t
		h = s
		l = base.B2i32(s != A)
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af == 10 {
		j = t
		k = s
		goto a
	}
	B = 3
	u = d - B
	C = 0
	v = c + B
	if base.B2i32(v&B == C)|base.B2i32(u == C) != 0 {
		g = v
		h = u
		l = base.B2i32(u != C)
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag == 10 {
		j = v
		k = u
		goto a
	}
	I = 4
	J = d - I
	g = c + I
	h = J
	l = base.B2i32(J != 0)
	goto c
v:
	j = c
	k = d
	goto a
i:
	w = g
	D = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	K = ai ^ 168430090
	L = -2139062144
	if (16843008-K|K)&L != L {
		j = w
		k = D
		goto a
	}
	N = 4
	O = w + N
	E = D - N
	if 3 < uint32(E) {
		w = O
		D = E
		goto w
	}
	P = O
	F = E
	goto j
l:
	y = x
	goto m
n:
	i = T
	goto o
x:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap != 0 {
		goto d
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aq)
	goto d
p:
	m.StepsLeft = b - 1
	al = Fn11088(m, f, i, 512)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = am
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, an+V, c, i)
	goto s
t:
	m.StepsLeft = b - 1
	as = Fn11088(m, e, 1, 512)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = at
	goto u
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, f, t, g, u, h, i, v, j, w, d, x, e, y int32
	var k, l, n, z, o, A, p, B, C, D, E, F, q, G int32
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(t) <= uint32(f))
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(y)
	q = l
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G - 1
	m.G0 = b + 16
	m.StepsLeft = c
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(z-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+92))
	m.StepsLeft = c - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, l0, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	q = D
	goto k
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(u) < uint32(b) {
		goto b
	}
	goto d
e:
	i = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(v)+568))
	if j == 0 {
		d = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if w != j {
		d = i
		goto a
	}
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(x) < uint32(b) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5054(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, f, s, i, t, u, v, g, j, w, c, k, x, e, y int32
	var l, z, A, B, n, C, d, o, D, E, F, G, p, q int32
	var H, I int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(f == 25515568)|base.B2i32(f == 25515592) != 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if s&48 == 0 {
		goto e
	}
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == g {
		c = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if w == 0 {
		c = g
		goto b
	}
d:
	c = 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(e != 25515568)&base.B2i32(e != 25515592) == 0 {
		goto f
	}
	if e == 25455664 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if y&48 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if C == 0 {
		d = c
		goto a
	}
c:
	d = c | 2
a:
	o = l0 & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	G = Fn6878(m, l0, F+5824)
	a = m.M
	b = m.StepsLeft
	p = G
j:
	if int64(1)<<(uint(base.I64_extend_i32_u(p))%64)&19993770695056 == 0 {
		goto k
	}
	q = d | 4
l:
	m.StepsLeft = b
	return base.I64_extend_i32_u(q) | -541165879296
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+132))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto d
	}
	c = 0
	goto b
f:
	H = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if base.B2i32(H&256 == 0) == 0 {
		goto c
	}
	d = c
	goto a
g:
	I = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	if base.B2i32(I&1 == 0) == 0 {
		goto c
	}
	d = c
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+136))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l, l0)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto c
	}
	d = c
	goto a
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0&-4096)+4)))
	p = E
	goto j
k:
	q = d
	goto l
}
func Fn5093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var O, d, q, r, s, h, b, t, P, Q, u, v, R, i, w, g int32
	var x, y, j, k, z, S, A, B, C, D, E, l, F, n, G, o int32
	var H, I, T, J, K, L, p, N, e, f int32
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if O == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	r = 32 - q
	if d != 0 {
		goto e
	}
	s = 0
f:
	h = d + s<<2
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = b & 7
	if t != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 192
	if Q&u == u {
		goto h
	}
	v = 20
i:
	R = *(*int32)(unsafe.Add(a, uint32(b+v)))
	i = R
b:
	w = i * -1640531527
	if uint32(w) <= 1 {
		goto j
	}
	g = w & -2
k:
	x = int32(uint32(g) >> (uint(q) % 32))
	y = x << 2
	j = h + y
	k = y + d
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == 0 {
		e = j
		f = k
		goto a
	}
	if g == z&-2 {
		goto l
	}
m:
	A = -1
	B = int32(int64(A<<(uint(r)%32)) ^ int64(A))
	C = B & (x + 1)
	D = C << 2
	E = h + D
	l = D + d
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		e = E
		f = l
		goto a
	}
	n = 2
	G = F
	o = E
	H = C
	I = l
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == G&-2 {
		goto o
	}
c:
	J = (n + H) & B
	K = J << 2
	L = h + K
	p = K + d
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		n = n + 1
		G = N
		o = L
		H = J
		I = p
		goto n
	}
	e = L
	f = p
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = c
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = c
	return
e:
	s = int32(1) << (uint(r) % 32)
	goto f
g:
	if t != 4 {
		i = b * -1640531527
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
	i = P
	goto b
h:
	v = 28
	goto i
j:
	g = -2
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S == b {
		e = j
		f = k
		goto a
	}
	goto m
o:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T == b {
		e = o
		f = I
		goto a
	}
	goto c
	goto c
}
func Fn5167(m *base.Module, l0 int32, l1 int32) {
	var ao uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, n, N, aq, ar, as, c, at, au, av, O, aw, ax, ay, d, az int32
	var o, P, k, e, aA, t, Q, u, aB, aC, aD, v, aE, aF, p, aG int32
	var aH, R, aI, aJ, g, w, aK, aL, S, aM, T, x, y, aN, z, U int32
	var aO, aP, A, aQ, V, aR, aS, aT, aU, W, aV, aW, l, aX, B, X int32
	var C, aY, aZ, a0, D, a1, a2, q, a3, a4, Y, a5, a6, h, Z, E int32
	var a7, aa, F, ab, a8, a9, ac, i, ad, ba, bb, bc, ae, bd, af, r int32
	var be, bf, bg, f, ag, ah, G, bh, H, ai, I, bi, bj, bk, J, bl int32
	var bm, s, bn, bo, aj, bp, bq, j, ak, K, br, al, L, am, bs, bt int32
	var an, bu int32
	var bv int64
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ap != 0 {
		goto k
	}
n:
	m.StepsLeft = b
	return
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5166(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch N - 9 {
	case 0, 3:
		goto l
	default:
	case 4:
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if at == 0 {
		O = N
		goto p
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(au+16)))
	*(*uint32)(unsafe.Add(a, uint32(l1)+24)) = uint32(bv)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	O = av
p:
	if O&254 != 12 {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(d == 25511560)|base.B2i32(d == 25511672)|(base.B2i32(d == 25511648)|base.B2i32(d == 25511608))|(base.B2i32(d == 25511536)|base.B2i32(d == 25511512)|(base.B2i32(d == 25511488)|base.B2i32(d == 25511584)))|base.B2i32(d == 25511464) != 0 {
		goto s
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = az
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o == 0 {
		goto f
	}
	P = 3
	k = o & P
	if k != P {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if aV == 16 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
f:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bu != 0 {
		goto k
	}
	goto n
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584)))|base.B2i32(c == 25511464) != 0 {
		goto l
	}
	goto r
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah == 0 {
		goto g
	}
	G = o & -4
	switch k {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	j = bq
c:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&3 == 2 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if K == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if br == 0 {
		goto b
	}
	al = K + 8
	if al != 0 {
		goto x
	}
	L = 4
y:
	if L != 0 {
		goto z
	}
	am = 4
A:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs&-8)+12))
	an = bt
B:
	if an != ah {
		goto f
	}
	goto g
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = aW
m:
	ao++
	if ao&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch k {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h = a6
d:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Z&3 == 2 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if E == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 == 0 {
		goto b
	}
	aa = E + 8
	if aa != 0 {
		goto F
	}
	F = 4
G:
	if F != 0 {
		goto H
	}
	ab = 4
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8&-8)+12))
	ac = a9
J:
	if ac == l {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 25511608 {
		r = i
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if bc&2 == 0 {
		r = i
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+32)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if base.B2i32(bd == 8)|base.B2i32(l != ae) != 0 {
		r = i
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = af
	r = af
j:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if be&254 == 12 {
		goto K
	}
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ag
	l = ag
	goto m
t:
	e = o & -4
	switch k {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g = aJ
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aM) <= uint32(S) {
		goto b
	}
	T = w + 8
	if T != 0 {
		goto O
	}
	x = 4
P:
	if x != 0 {
		goto Q
	}
	y = 4
R:
	aN = *(*int32)(unsafe.Add(a, uint32(y+S<<2)))
	z = aN & -8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if U == 0 {
		goto S
	}
	if U&254 != 10 {
		goto a
	}
	V = z
T:
	aR = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aR == 0 {
		goto a
	}
U:
	switch k {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aT != 0 {
		goto a
	}
	goto i
N:
	t = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Q = t & 3
	if 2 <= uint32(Q) {
		goto X
	}
	v = t & -4
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aE&1 != 0 {
		goto Y
	}
	p = v
Z:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if aG&1 != 0 {
		goto aa
	}
	R = p
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(R+32)))
	g = aI
	goto e
M:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aA
	goto e
X:
	if Q == 3 {
		goto h
	}
	u = t & -4
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if aC&1 == aB {
		g = u
		goto e
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	g = aD & -8
	goto e
Y:
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	p = aF & -8
	goto Z
aa:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	R = aH & -8
	goto ab
O:
	x = T
	goto P
Q:
	y = x
	goto R
S:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aO != 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aP & -8
	if A == 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if 254 <= uint32((aQ-7)&255) {
		V = A
		goto T
	}
	goto a
V:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aU&4 == 0 {
		goto i
	}
	goto a
W:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if aS&4 == 0 {
		goto i
	}
	goto a
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+60))
	X = B & 3
	if 2 <= uint32(X) {
		goto ac
	}
	D = B & -4
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if a1&1 != 0 {
		goto ad
	}
	q = D
ae:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if a3&1 != 0 {
		goto af
	}
	Y = q
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	h = a5
	goto d
C:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = aX
	goto d
ac:
	if X == 3 {
		goto h
	}
	C = B & -4
	aY = 0
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if aZ&1 == aY {
		h = C
		goto d
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	h = a0 & -8
	goto d
ad:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	q = a2 & -8
	goto ae
af:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	Y = a4 & -8
	goto ag
E:
	ac = Z & -4
	goto J
F:
	F = aa
	goto G
H:
	ab = F
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(f == 25511560)|base.B2i32(f == 25511672)|(base.B2i32(f == 25511648)|base.B2i32(f == 25511608))|(base.B2i32(f == 25511536)|base.B2i32(f == 25511512)|(base.B2i32(f == 25511488)|base.B2i32(f == 25511584)))|base.B2i32(f == 25511464) != 0 {
		goto m
	}
	goto L
v:
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	ai = H & 3
	if 2 <= uint32(ai) {
		goto ah
	}
	J = H & -4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bl&1 != 0 {
		goto ai
	}
	s = J
aj:
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if bn&1 != 0 {
		goto ak
	}
	aj = s
al:
	bp = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	j = bp
	goto c
u:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	j = bh
	goto c
ah:
	if ai == 3 {
		goto h
	}
	I = H & -4
	bi = 0
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bj&1 == bi {
		j = I
		goto c
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	j = bk & -8
	goto c
ai:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	s = bm & -8
	goto aj
ak:
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	aj = bo & -8
	goto al
w:
	an = ak & -4
	goto B
x:
	L = al
	goto y
z:
	am = L
	goto A
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, f, g, h, k, l, n, o, c int32
	var p, i, e int64
	j = m.G0
	d = j - 32
	m.G0 = d
	p = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+4)))
	i = -489626271744
	e = *(*int64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(p<<32 != i)|base.B2i32(e&-4294967296 != i) == 0 {
		goto c
	}
	if 18446743528248705024 <= uint64(e) {
		goto d
	}
	h = 0
e:
	switch h {
	case 0, 2:
		c = 8463970
		goto a
	default:
	case 4:
		goto f
	case 6:
		goto g
	case 8:
		goto h
	case 10:
		goto i
	case 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	f = Fn5169(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn5169(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	m.StepsLeft = a - 1
	Fn11038(m, l0, 97, d, 3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	goto o
a:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	m.StepsLeft = a - 1
	Fn11038(m, l0, 96, d+16, 1)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	c = 8477382
	goto a
i:
	c = 8534366
	goto a
j:
	k = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(e))))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	c = o
	goto a
k:
	c = 8411591
	goto a
m:
	c = 8479425
	goto a
l:
	c = 8493787
	goto a
f:
	c = 8480040
	goto a
g:
	c = 8529440
	goto a
d:
	h = base.I32_wrap_i64(int64(uint64(e)>>32)) & 15
	goto e
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, g, e, c, h, d, p, C, D, E, F, G, H, q, i int32
	var r, I, j, J, K, L, s, t, N, u, k, l, v, w, x, O int32
	var y, n, o, z, P, f, Q int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != l2 {
		goto a
	}
	o = l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	z = o
c:
	m.StepsLeft = b
	return base.B2i32(z != 0)
d:
	P = m.G0
	f = P - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b - 1
	Q = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = B + l2<<2
	e = l2
	c = g
	h = 0
	d = g
	p = 0 - g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8453006)
	a = m.M
	b = m.StepsLeft
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(G)
	if F != 0 {
		goto f
	}
	u = e
	k = h
	l = d
g:
	v = 4
	w = p - v
	x = c + v
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != O+y<<2 {
		e = u
		c = x
		h = k
		d = l
		p = w
		goto e
	}
	n = y - (0-(l+w))>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	if k&1 != 0 {
		z = n
		goto c
	}
	o = n
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if h&1 == 0 {
		goto h
	}
	if q != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(i) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = I + i<<2
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = L + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
i:
	t = 1
k:
	if c != d {
		goto l
	}
m:
	u = e + 1
	k = t
	l = d + 4
	goto g
h:
	if q != 0 {
		s = e
		goto j
	}
	t = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	goto m
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, n, f, o, C, g, D, p, E, F, G, q, H, I, d int32
	var r, s, t, J, K, u, h, v, L, w, N, O, P, Q, e, x int32
	var y, z, R, i, S, T, j int32
	var k, A, l, U int64
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	n = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto b
	}
	f = base.I32_wrap_i64(k)
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(g == 25515568)|base.B2i32(g == 25515592) != 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if D&48 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if H != 0 {
		goto c
	}
b:
	I = m.G0
	d = I - 32
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	s = r - 16
	A = *(*int64)(unsafe.Add(a, uint32(s)))
	if A&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto d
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
d:
	m.G0 = d + 32
	j = 0
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
c:
	if 500001 <= uint32(l1) {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(U)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	m.StepsLeft = b - 1
	i = Fn5400(m, l0, c+16, n, l1)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	j = base.B2i32(i != 0)
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+132))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto b
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, d+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	if x == y {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto d
g:
	t = base.I32_wrap_i64(A)
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto h
m:
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	l = *(*int64)(unsafe.Add(a, uint32(r-8)))
	if 18446743528248705024 <= uint64(l) {
		goto o
	}
	w = 0
p:
	switch w {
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	m.StepsLeft = b - 1
	Fn1071(m, l0, 3, d)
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
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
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
	w = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto p
i:
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, z, 1)
	a = m.M
	b = m.StepsLeft
	j = z
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	goto k
}
func Fn5417(m *base.Module, l0 int32, l1 int32) {
	var aC uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, c, F, G, H, aE, I, aF, aG, J, d, aH, f, K, l, L int32
	var g, N, O, P, Q, n, R, S, T, aI, U, V, W, X, Y, o int32
	var p, q, Z, aJ, aa, ab, ac, r, s, ad, aK, aL, ae, af, aM, aN int32
	var h, aO, ag, aP, aQ, e, t, i, ah, aR, ai, aj, j, aS, ak, al int32
	var am, an, u, v, w, x, y, aT, z, k, aU, A, B, aV, ao, ap int32
	var C, aW, aX, aY, aZ, aq, a0, ar, a1, as, at, a2, a3, au, a4, a5 int32
	var av, a6, a7, a8, a9, D, ba, bb, aw, bc, bd, ax, ay, be, bf, az int32
	var bg, bh, aA, bi, bj, bk, bl, E, bm, bn, aB, bo int32
	_, _, _, _, _, _ = aO, aU, ba, bc, bm, bo
	aD = m.G0
	c = aD - 32
	m.G0 = c
	F = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	G = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	m.StepsLeft = b - 1
	H = Fn1044(m, F)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto f
	}
	a1 = m.G1
	as = 40
	*(*int32)(unsafe.Add(a, uint32(a1+as))) = H
	at = 8530256
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+as)))
	m.StepsLeft = b - 1
	au = Fn927(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a4 < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	a5 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	av = a5
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[30]))
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if a8 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	a9 = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	D = 25925896
	m.StepsLeft = b - 1
	ba = Fn985(m, at, a9, 1, D)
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
i:
	m.StepsLeft = b - 1
	bb = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	aw = 25925896
	m.StepsLeft = b - 1
	bc = Fn985(m, au, bb, 1, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = a7
	*(*int32)(unsafe.Add(a, _consts[30])) = a6
	if base.B2i32(av == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G1
	ax = 40
	*(*int32)(unsafe.Add(a, uint32(bd+ax))) = B
	ay = 8530192
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+ax)))
	m.StepsLeft = b - 1
	az = Fn927(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	if bg < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bh = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aA = bh
n:
	bi = *(*int32)(unsafe.Add(a, _consts[30]))
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bk == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bl = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	bm = Fn985(m, ay, bl, 1, E)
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
o:
	m.StepsLeft = b - 1
	bn = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	aB = 25925896
	m.StepsLeft = b - 1
	bo = Fn985(m, az, bn, 1, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[31])) = bj
	*(*int32)(unsafe.Add(a, _consts[30])) = bi
	if base.B2i32(aA == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aE - I
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aG == I {
		goto r
	}
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag != 0 {
		goto t
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = i & 128
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = i & 15
	if ai == t {
		v = t
		w = t
		goto b
	}
	aj = m.G1
	j = aj + 52
	aS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aS != ak&1073741823 {
		A = 63
		goto c
	}
	if i&3 != 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if al == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al - 1
	B = 0
v:
	if B != 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aV != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != ar {
		goto y
	}
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(J)
	d = l1 + 32
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH == J {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = -2
	l = *(*int32)(unsafe.Add(a, uint32(c+28)))
	L = l * -480352335
	if uint32(L) <= 1 {
		goto A
	}
	g = L & K
B:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = int32(uint32(g) >> (uint(N) % 32))
	P = O << 2
	Q = f + P
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n == 0 {
		goto a
	}
	R = 32 - N
	if f != 0 {
		goto C
	}
	S = 0
D:
	T = f + S<<2
	if g == n&-2 {
		goto E
	}
F:
	U = -1
	V = int32(int64(U<<(uint(R)%32)) ^ int64(U))
	W = V & (O + 1)
	X = f + W<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto a
	}
	o = 2
	p = Y
	q = W
	Z = X
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == p&-2 {
		goto H
	}
I:
	aa = (o + q) & V
	ab = f + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		o = o + 1
		p = ac
		q = aa
		Z = ab
		goto G
	}
a:
	goto s
A:
	g = K
	goto B
C:
	S = int32(1) << (uint(R) % 32)
	goto D
e:
	if uint32(r) < 2 {
		goto a
	}
	if r&1 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 1
	af = aL - ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 0 {
		goto L
	}
	h = 0
M:
	if base.B2i32(uint32(h) < 5)|base.B2i32(uint32(int32(uint32(h)>>2)) < uint32(af)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn1135(m, d, int32(uint32(h)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
E:
	aI = *(*int32)(unsafe.Add(a, uint32(P+T)))
	if aI == l {
		r = n
		s = Q
		goto e
	}
	goto F
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(T+q<<2)))
	if aJ == l {
		r = p
		s = Z
		goto e
	}
	goto I
J:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK + ad
	goto K
L:
	h = ae << (uint(32-aM) % 32)
	goto M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	goto u
c:
	B = A
	goto v
b:
	x = e + 4
N:
	aC++
	if aC&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(y), base.Ui32(v)))
	if y != aT {
		goto N
	}
	z = 0
	if base.B2i32(ai == z)|base.B2i32(ah == z) == z {
		goto O
	}
P:
	k = 0
	if base.B2i32(aR == k)&base.B2i32(k <= y) != 0 {
		A = k
		goto c
	}
	aU = base.AtomicNotify(m, x, int32(0), int32(1))
	A = k
	goto c
d:
	if ah != 0 {
		goto Q
	}
R:
	am = ak << 1 & (i << 29) >> 31 & 2147483647
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	if u == aj+124 {
		v = am
		w = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = an
	v = am
	w = j
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = e + 16
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto P
w:
	ao = 0
	ap = ao
	C = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+C)))
	aY = *(*int32)(unsafe.Add(a, _consts[41]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+324))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	aq = ap + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aq) < uint32(a0) {
		ap = aq
		C = C + 4
		goto S
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto z
g:
	av = 0
	goto h
j:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto k
m:
	aA = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, b, l, e, n, i, o, p, j, q, r, s, k, t int32
	var u, f, v int32
	g = l2
	d = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25397120
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(base.B2i32(l0 != d))
	m.StepsLeft = c - 1
	e = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == d {
		n = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(n)
		if l0 == 0 {
			f = d
		} else {
			m.StepsLeft = c - 1
			Fn6684(m, l0)
			a = m.M
			c = m.StepsLeft
			f = d
		}
	} else {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 64
		if g != 0 {
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(g)
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(o)
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
		} else {
		}
		*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25455992
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = h + -2
		j = h + -52
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
		m.StepsLeft = c - 1
		Fn5444(m, h+-20, l0, l1)
		a = m.M
		c = m.StepsLeft
		if g != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			r = *(*int32)(unsafe.Add(a, uint32(q)+12))
			m.StepsLeft = c - 1
			m.T0[r].(func(*base.Module, int32, int32))(m, j, g)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		if s == 1 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if k == 0 {
				f = d
			} else {
				t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
				if t&1 == 0 {
					f = d
				} else {
					m.StepsLeft = c - 1
					Fn6684(m, k)
					a = m.M
					c = m.StepsLeft
					f = d
				}
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
			u = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
			f = u
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25455760
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return f
}
func Fn5518(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, d, x, y, z, e, A, i, B, C, D, j, g, k, E, l int32
	var F, n, f, h, G, o, p, q, r, s, H, I, J, b int32
	var t, u, v int64
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	z = *(*int32)(unsafe.Add(a, uint32(y+56)))
	e = *(*int32)(unsafe.Add(a, uint32(z)+776))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	i = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	B = *(*int32)(unsafe.Add(a, uint32(i)+64))
	C = *(*int32)(unsafe.Add(a, uint32(i)+1244))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, C)
	a = m.M
	c = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if D == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&24 != 0 {
		goto b
	}
	g = int32(uint32(j) >> 8)
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = int32(uint32(E)>>6) & 31
	if uint32(l) <= uint32(g) {
		goto d
	}
	n = e + g<<3 + 16
e:
	f = 0
	t = *(*int64)(unsafe.Add(a, uint32(n)))
	if t&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(t)
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 25515568)&base.B2i32(p != 25515592) != 0 {
		b = f
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if u&8 == 0 {
		b = f
		goto a
	}
	q = base.I32_wrap_i64(u)
	r = 0
	if base.B2i32(q&16 == r)|base.B2i32(q&96 == r) != 0 {
		b = f
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(h+48)))
	if v&-4294967296 == -489626271744 {
		goto f
	}
	s = 0
g:
	if s != B {
		b = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = base.B2i32(I == J)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	b = 1
	goto a
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = F + (g-l)<<3
	goto e
b:
	b = 0
	goto a
f:
	s = base.I32_wrap_i64(v)
	goto g
}
func Fn5609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, I, f, E, J, F, u, K, L, N, O, P, Q, R, p, v int32
	var c, j, k, S, g, d, q, T, w, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, x, y, ae, l, af, ag, n, h, r, ah, z, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, s, as, i, e, t, at, A, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, B, C, aE, o, aF, aG, G int32
	var H int64
	D = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	m.StepsLeft = b - 1
	E = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if E == D {
		goto k
	}
	c = E
l:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 42949672960
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	k = c + 100
	S = m.G0
	g = S - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == j {
		goto c
	}
	q = d & -1048576
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if U == 0 {
		goto c
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(V)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if W == 1 {
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ab, d, ad)
	a = m.M
	b = m.StepsLeft
c:
	x = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if y == 0 {
		goto h
	}
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, y, y+32, g+8, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	n = c + 116
	h = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if h == 0 {
		goto d
	}
	r = h & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ai == 0 {
		goto d
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aj)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ak == 1 {
		goto q
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, h, ar)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = -1
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	as = m.G0
	i = as - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == s {
		goto e
	}
	t = e & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+32))
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if au == 0 {
		goto e
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(av)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aw == 1 {
		goto s
	}
t:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aB, e, aD)
	a = m.M
	b = m.StepsLeft
e:
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if C == 0 {
		goto i
	}
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, C, C+32, i+8, 28)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	G = c
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = 0
	u = 128
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if O != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, J+832)
	a = m.M
	b = m.StepsLeft
	switch F {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if v == 0 {
		G = D
		goto w
	}
	c = v
	goto l
j:
	goto A
f:
	v = 0
	goto j
g:
	if p != 0 {
		v = p
		goto j
	}
	if l0 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
x:
	m.StepsLeft = b - 1
	R = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	p = R
	goto g
z:
	m.StepsLeft = b - 1
	Q = Fn1064(m, F, u)
	a = m.M
	b = m.StepsLeft
	p = Q
	goto g
y:
	m.StepsLeft = b - 1
	P = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	p = P
	goto g
m:
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if Y != aa {
		goto c
	}
	goto n
h:
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if k == ag {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, l+32, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if ae != 0 {
		goto a
	}
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 0
	goto a
q:
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	if am != ao {
		goto d
	}
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az+172)))
	if ay != aA {
		goto e
	}
	goto t
i:
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if aF != 1 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if n == aG {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1413(m, o+32, i+12)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aE != 0 {
		goto b
	}
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = 0
	goto b
}
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, d, e, n, w, x, y, z, o, A, i, p, B, q, O int32
	var j, f, P, r, C, D, Q, g, s, E, F, G, H, t, I, J int32
	var R, u int32
	var c, h, K, k, L int64
	var S, T, v, U float64
	l = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = c & -4294967296
	if 18446743536838639616 <= uint64(c) {
		goto f
	}
	if h == -541165879296 {
		goto g
	}
	if 18446743528248705023 < uint64(c) {
		i = l
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1082 < uint32(e)) != 0 {
		i = l
		goto a
	}
	n = (e - 1023) & 65535
	w = 52
	if 1076 <= uint32(e) {
		goto h
	}
	K = int64(uint64(c) >> (uint(base.I64_extend_i32_u(w-n)) % 64))
i:
	x = base.I32_wrap_i64(K)
	y = 1
	z = y << (uint(n) % 32)
	if uint32(e) < 1031 {
		goto j
	}
	o = x
k:
	if c < 0 {
		goto l
	}
	A = o
m:
	i = A
a:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
b:
	u = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
n:
	if h == -489626271744 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn1672(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto d
	}
	u = 0
	goto c
f:
	if base.B2i32(h == -532575944704)|base.B2i32(h == -523986010112) != 0 {
		i = l
		goto a
	}
	if h != -515396075520 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(base.I32_wrap_i64(c) != 0))
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(c)
	goto b
h:
	K = c << (uint(base.I64_extend_i32_u(n-w)) % 64)
	goto i
j:
	o = int32(int64(x&(z-y)) + int64(z))
	goto k
l:
	A = 0 - o
	goto m
d:
	U = *(*float64)(unsafe.Add(a, uint32(d)+8))
	k = base.I64_reinterpret_f64(U)
	g = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1082 < uint32(g)) != 0 {
		goto p
	}
	s = (g - 1023) & 65535
	E = 52
	if 1076 <= uint32(g) {
		goto q
	}
	L = int64(uint64(k) >> (uint(base.I64_extend_i32_u(E-s)) % 64))
r:
	F = base.I32_wrap_i64(L)
	G = 1
	H = G << (uint(s) % 32)
	if uint32(g) < 1031 {
		goto s
	}
	t = F
t:
	if k < 0 {
		goto u
	}
	I = t
v:
	J = I
w:
	R = base.I32_extend8_s(J)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(R)
	goto b
o:
	p = base.I32_wrap_i64(c)
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B&16 == 0 {
		goto x
	}
	j = p
	f = B
y:
	if f&2048 != 0 {
		v = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f&64 != 0 {
		goto z
	}
	r = P
A:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f&1024 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	T = Fn1803(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = T
e:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = v
	D = 1
C:
	if D != 0 {
		goto d
	}
	u = 0
	goto c
x:
	m.StepsLeft = b - 1
	q = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(q)))
		j = q
		f = O
		goto y
	}
	D = 0
	goto C
z:
	r = j + 8
	goto A
B:
	m.StepsLeft = b - 1
	S = Fn1801(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = S
	goto e
p:
	J = 0
	goto w
q:
	L = k << (uint(base.I64_extend_i32_u(s-E)) % 64)
	goto r
s:
	t = int32(int64(F&(H-G)) + int64(H))
	goto t
u:
	I = 0 - t
	goto v
}
func Fn5857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, d, e, k, s, t, u, v, l, w, h, n, x, o, C int32
	var i, f, D, p, y, z, E, F, q int32
	var c, g, A int64
	var G, H, r, I float64
	j = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = c & -4294967296
	if 18446743536838639616 <= uint64(c) {
		goto f
	}
	if g == -541165879296 {
		goto g
	}
	if 18446743528248705023 < uint64(c) {
		h = j
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1082 < uint32(e)) != 0 {
		h = j
		goto a
	}
	k = (e - 1023) & 65535
	s = 52
	if 1076 <= uint32(e) {
		goto h
	}
	A = int64(uint64(c) >> (uint(base.I64_extend_i32_u(s-k)) % 64))
i:
	t = base.I32_wrap_i64(A)
	u = 1
	v = u << (uint(k) % 32)
	if uint32(e) < 1031 {
		goto j
	}
	l = t
k:
	if c < 0 {
		goto l
	}
	w = l
m:
	h = w
a:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(h)
b:
	q = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
n:
	if g == -489626271744 {
		goto o
	}
	m.StepsLeft = b - 1
	E = Fn1672(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto d
	}
	q = 0
	goto c
f:
	if base.B2i32(g == -532575944704)|base.B2i32(g == -523986010112) != 0 {
		h = j
		goto a
	}
	if g != -515396075520 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(base.I32_wrap_i64(c) != 0))
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(c)
	goto b
h:
	A = c << (uint(base.I64_extend_i32_u(k-s)) % 64)
	goto i
j:
	l = int32(int64(t&(v-u)) + int64(v))
	goto k
l:
	w = 0 - l
	goto m
d:
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	F = Fn11201(m, I, 255, 1031, 1082)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	goto b
o:
	n = base.I32_wrap_i64(c)
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x&16 == 0 {
		goto p
	}
	i = n
	f = x
q:
	if f&2048 != 0 {
		r = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f&64 != 0 {
		goto r
	}
	p = D
s:
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f&1024 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	H = Fn1803(m, p, y)
	a = m.M
	b = m.StepsLeft
	r = H
e:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = r
	z = 1
u:
	if z != 0 {
		goto d
	}
	q = 0
	goto c
p:
	m.StepsLeft = b - 1
	o = Fn5955(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		i = o
		f = C
		goto q
	}
	z = 0
	goto u
r:
	p = i + 8
	goto s
t:
	m.StepsLeft = b - 1
	G = Fn1801(m, p, y)
	a = m.M
	b = m.StepsLeft
	r = G
	goto e
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, d, e, n, w, x, y, z, o, A, i, p, B, q, O int32
	var j, f, P, r, C, D, Q, g, s, E, F, G, H, t, I, J int32
	var R, u int32
	var c, h, K, k, L int64
	var S, T, v, U float64
	l = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = c & -4294967296
	if 18446743536838639616 <= uint64(c) {
		goto f
	}
	if h == -541165879296 {
		goto g
	}
	if 18446743528248705023 < uint64(c) {
		i = l
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1090 < uint32(e)) != 0 {
		i = l
		goto a
	}
	n = (e - 1023) & 65535
	w = 52
	if 1076 <= uint32(e) {
		goto h
	}
	K = int64(uint64(c) >> (uint(base.I64_extend_i32_u(w-n)) % 64))
i:
	x = base.I32_wrap_i64(K)
	y = 1
	z = y << (uint(n) % 32)
	if uint32(e) < 1039 {
		goto j
	}
	o = x
k:
	if c < 0 {
		goto l
	}
	A = o
m:
	i = A
a:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(i)
b:
	u = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
n:
	if h == -489626271744 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn1672(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto d
	}
	u = 0
	goto c
f:
	if base.B2i32(h == -532575944704)|base.B2i32(h == -523986010112) != 0 {
		i = l
		goto a
	}
	if h != -515396075520 {
		goto n
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(base.B2i32(base.I32_wrap_i64(c) != 0))
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(c)
	goto b
h:
	K = c << (uint(base.I64_extend_i32_u(n-w)) % 64)
	goto i
j:
	o = int32(int64(x&(z-y)) + int64(z))
	goto k
l:
	A = 0 - o
	goto m
d:
	U = *(*float64)(unsafe.Add(a, uint32(d)+8))
	k = base.I64_reinterpret_f64(U)
	g = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1090 < uint32(g)) != 0 {
		goto p
	}
	s = (g - 1023) & 65535
	E = 52
	if 1076 <= uint32(g) {
		goto q
	}
	L = int64(uint64(k) >> (uint(base.I64_extend_i32_u(E-s)) % 64))
r:
	F = base.I32_wrap_i64(L)
	G = 1
	H = G << (uint(s) % 32)
	if uint32(g) < 1039 {
		goto s
	}
	t = F
t:
	if k < 0 {
		goto u
	}
	I = t
v:
	J = I
w:
	R = base.I32_extend16_s(J)
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(R)
	goto b
o:
	p = base.I32_wrap_i64(c)
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B&16 == 0 {
		goto x
	}
	j = p
	f = B
y:
	if f&2048 != 0 {
		v = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f&64 != 0 {
		goto z
	}
	r = P
A:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f&1024 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	T = Fn1803(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = T
e:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = v
	D = 1
C:
	if D != 0 {
		goto d
	}
	u = 0
	goto c
x:
	m.StepsLeft = b - 1
	q = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(q)))
		j = q
		f = O
		goto y
	}
	D = 0
	goto C
z:
	r = j + 8
	goto A
B:
	m.StepsLeft = b - 1
	S = Fn1801(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = S
	goto e
p:
	J = 0
	goto w
q:
	L = k << (uint(base.I64_extend_i32_u(s-E)) % 64)
	goto r
s:
	t = int32(int64(F&(H-G)) + int64(H))
	goto t
u:
	I = 0 - t
	goto v
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, d, e, k, s, t, u, v, l, w, h, n, x, o, C int32
	var i, f, D, p, y, z, E, F, q int32
	var c, g, A int64
	var G, H, r, I float64
	j = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = c & -4294967296
	if 18446743536838639616 <= uint64(c) {
		goto f
	}
	if g == -541165879296 {
		goto g
	}
	if 18446743528248705023 < uint64(c) {
		h = j
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1090 < uint32(e)) != 0 {
		h = j
		goto a
	}
	k = (e - 1023) & 65535
	s = 52
	if 1076 <= uint32(e) {
		goto h
	}
	A = int64(uint64(c) >> (uint(base.I64_extend_i32_u(s-k)) % 64))
i:
	t = base.I32_wrap_i64(A)
	u = 1
	v = u << (uint(k) % 32)
	if uint32(e) < 1039 {
		goto j
	}
	l = t
k:
	if c < 0 {
		goto l
	}
	w = l
m:
	h = w
a:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(h)
b:
	q = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
n:
	if g == -489626271744 {
		goto o
	}
	m.StepsLeft = b - 1
	E = Fn1672(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto d
	}
	q = 0
	goto c
f:
	if base.B2i32(g == -532575944704)|base.B2i32(g == -523986010112) != 0 {
		h = j
		goto a
	}
	if g != -515396075520 {
		goto n
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(base.B2i32(base.I32_wrap_i64(c) != 0))
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(c)
	goto b
h:
	A = c << (uint(base.I64_extend_i32_u(k-s)) % 64)
	goto i
j:
	l = int32(int64(t&(v-u)) + int64(v))
	goto k
l:
	w = 0 - l
	goto m
d:
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	F = Fn11201(m, I, 65535, 1039, 1090)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(F)
	goto b
o:
	n = base.I32_wrap_i64(c)
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x&16 == 0 {
		goto p
	}
	i = n
	f = x
q:
	if f&2048 != 0 {
		r = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f&64 != 0 {
		goto r
	}
	p = D
s:
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f&1024 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	H = Fn1803(m, p, y)
	a = m.M
	b = m.StepsLeft
	r = H
e:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = r
	z = 1
u:
	if z != 0 {
		goto d
	}
	q = 0
	goto c
p:
	m.StepsLeft = b - 1
	o = Fn5955(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		i = o
		f = C
		goto q
	}
	z = 0
	goto u
r:
	p = i + 8
	goto s
t:
	m.StepsLeft = b - 1
	G = Fn1801(m, p, y)
	a = m.M
	b = m.StepsLeft
	r = G
	goto e
}
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, d, e, n, w, x, y, z, o, A, i, p, B, q, O int32
	var j, f, P, r, C, D, Q, g, s, E, F, G, H, t, I, J int32
	var u int32
	var c, h, K, k, L int64
	var R, S, v, T float64
	l = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = c & -4294967296
	if 18446743536838639616 <= uint64(c) {
		goto f
	}
	if h == -541165879296 {
		goto g
	}
	if 18446743528248705023 < uint64(c) {
		i = l
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1106 < uint32(e)) != 0 {
		i = l
		goto a
	}
	n = (e - 1023) & 65535
	w = 52
	if 1076 <= uint32(e) {
		goto h
	}
	K = int64(uint64(c) >> (uint(base.I64_extend_i32_u(w-n)) % 64))
i:
	x = base.I32_wrap_i64(K)
	y = 1
	z = y << (uint(n) % 32)
	if uint32(e) < 1055 {
		goto j
	}
	o = x
k:
	if c < 0 {
		goto l
	}
	A = o
m:
	i = A
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
b:
	u = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
n:
	if h == -489626271744 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn1672(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto d
	}
	u = 0
	goto c
f:
	if base.B2i32(h == -532575944704)|base.B2i32(h == -523986010112) != 0 {
		i = l
		goto a
	}
	if h != -515396075520 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(base.I32_wrap_i64(c) != 0)
	goto b
g:
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(c)
	goto b
h:
	K = c << (uint(base.I64_extend_i32_u(n-w)) % 64)
	goto i
j:
	o = int32(int64(x&(z-y)) + int64(z))
	goto k
l:
	A = 0 - o
	goto m
d:
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	k = base.I64_reinterpret_f64(T)
	g = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1106 < uint32(g)) != 0 {
		goto p
	}
	s = (g - 1023) & 65535
	E = 52
	if 1076 <= uint32(g) {
		goto q
	}
	L = int64(uint64(k) >> (uint(base.I64_extend_i32_u(E-s)) % 64))
r:
	F = base.I32_wrap_i64(L)
	G = 1
	H = G << (uint(s) % 32)
	if uint32(g) < 1055 {
		goto s
	}
	t = F
t:
	if k < 0 {
		goto u
	}
	I = t
v:
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	goto b
o:
	p = base.I32_wrap_i64(c)
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B&16 == 0 {
		goto x
	}
	j = p
	f = B
y:
	if f&2048 != 0 {
		v = base.F64_convert_i32_u(int32(uint32(f) >> 16))
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f&64 != 0 {
		goto z
	}
	r = P
A:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f&1024 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	S = Fn1803(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = S
e:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = v
	D = 1
C:
	if D != 0 {
		goto d
	}
	u = 0
	goto c
x:
	m.StepsLeft = b - 1
	q = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(q)))
		j = q
		f = O
		goto y
	}
	D = 0
	goto C
z:
	r = j + 8
	goto A
B:
	m.StepsLeft = b - 1
	R = Fn1801(m, r, C)
	a = m.M
	b = m.StepsLeft
	v = R
	goto e
p:
	J = 0
	goto w
q:
	L = k << (uint(base.I64_extend_i32_u(s-E)) % 64)
	goto r
s:
	t = int32(int64(F&(H-G)) + int64(H))
	goto t
u:
	I = 0 - t
	goto v
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, g, t, u, v, e, w, h, k, l, x, f, n, y, z, A int32
	var o, p, q, i, r, j, s, c int32
	m.StepsLeft = d - 1
	b = Fn3396(m, l0, 29)
	a = m.M
	d = m.StepsLeft
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l5)))
		t = *(*int32)(unsafe.Add(a, uint32(l3)))
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		v = *(*int32)(unsafe.Add(a, uint32(l4)))
		e = *(*int32)(unsafe.Add(a, uint32(v)))
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(w)))
		k = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(h))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
		l = g | t<<6 | 16
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		x = *(*int32)(unsafe.Add(a, uint32(h)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
		if e == k {
			j = f
		} else {
			n = g&15 - 1
			y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			if y&8 != 0 {
				z = int32(*(*uint16)(unsafe.Add(a, uint32(e+n<<1)+36)))
				o = z
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(e+n<<2)+44))
				o = A
			}
			p = int32(uint32(o) >> 8)
			if p == 16777215 {
				j = f
			} else {
				q = p + 1
				if uint32(f) < uint32(q) {
					i = q
				} else {
					i = f
				}
				if 1023 <= uint32(i) {
					r = 1023
				} else {
					r = i
				}
				j = r
			}
		}
		s = j<<11 | l
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
		if g != 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(h)))
			if base.B2i32(c == 25358736)|base.B2i32(c == 25498992)|(base.B2i32(c == 25455664)|base.B2i32(c == 25380952))|base.B2i32(c == 25457472)|base.B2i32(uint32(c) < 25512032)&base.B2i32(25511696 <= uint32(c)) == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = s | 2097152
			}
		}
	}
	m.StepsLeft = d
	return b
}
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var n, o, p, I, b, q, J, K, r, s, L, f, t, d, u, v int32
	var e, g, w, x, h, y, z, A, i, B, j, k, l, N, C, D int32
	var E, F, O, G, H, P, Q int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = 32 - n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = b & 7
	if q != 0 {
		if q == 4 {
			J = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
			f = J
		} else {
			f = b * -1640531527
		}
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(b)))
		r = 192
		if K&r == r {
			s = 28
		} else {
			s = 20
		}
		L = *(*int32)(unsafe.Add(a, uint32(b+s)))
		f = L
	}
	t = (I ^ base.I32_rotl(f, int32(5))) * -480352335
	if uint32(t) <= 1 {
		d = -2
	} else {
		d = t & -2
	}
	u = int32(uint32(d) >> (uint(n) % 32))
	v = 2
	e = p + u<<(uint(v)%32)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) < uint32(v) {
		if p != 0 {
			w = int32(1) << (uint(o) % 32)
		} else {
			w = 0
		}
		D = e
		E = g
		F = e + w<<2
	} else {
		x = -1
		h = 1
		y = e
		z = u
		A = g
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			i = 1
			*(*int32)(unsafe.Add(a, uint32(y))) = A | i
			B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = (h + z) & int32(int64(x<<(uint(o)%32))^int64(x))
			k = B + j<<2
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			if uint32(i) < uint32(l) {
				h = h + i
				y = k
				z = j
				A = l
				continue
			}
			break
			break
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		C = 2
		D = k
		E = l
		F = B + int32(1)<<(uint(32-N)%32)<<(uint(C)%32) + j<<(uint(C)%32)
	}
	if E == 1 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		G = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O - G
		H = d | G
	} else {
		H = d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = H
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + 1
	m.StepsLeft = c
	return
}
func Fn6026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, Z, aa, l, x, ab, e, d, i, y, n, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, z, o, A, f, al, am, c, an, g, B, p int32
	var C, j, D, E, F, G, q, H, I, J, ao, K, L, N, O, P int32
	var r, s, t, Q, ap, R, S, T, u, v, U, aq, ar, V, W, as int32
	var at, k, au, X, av, w int32
	_ = au
	Y = m.G0
	h = Y - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25489128
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != 0 {
		goto d
	}
	w = l
e:
	if l0+28 != w {
		goto f
	}
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return l0
d:
	ab = m.G1
	e = l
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if am == e {
		goto k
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
		goto l
	}
	j = C & B
m:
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
		goto n
	}
	I = 0
o:
	J = g + I<<2
	if j == q&-2 {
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
	r = 2
	s = P
	t = N
	Q = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto s
	}
t:
	R = (r + t) & L
	S = g + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		r = r + 1
		s = T
		t = R
		Q = S
		goto r
	}
a:
	X = e + 8
	if uint32(X) < uint32(l+x<<3) {
		e = X
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = av
	goto e
i:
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
		goto u
	}
v:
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
	goto j
u:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ag != ah {
		o = d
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
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = ar - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ao == p {
		u = q
		v = G
		goto c
	}
	goto q
s:
	ap = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if ap == p {
		u = s
		v = Q
		goto c
	}
	goto t
w:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + U
	goto x
y:
	k = V << (uint(32-as) % 32)
	goto z
f:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn6027(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h, w, aa, x, ab, e, y, ac, i, d, j, z, n, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, A, o, B, f, am, an, c, ao, g int32
	var C, p, D, k, E, F, G, H, q, I, J, K, ap, L, N, O int32
	var P, Q, r, s, t, R, aq, S, T, U, u, v, V, ar, as, W int32
	var X, at, au, l, av, Y int32
	_ = av
	Z = m.G0
	h = Z - 16
	m.G0 = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = int32(1) << (uint(32-aa) % 32)
	ab = m.G1
	e = w
	y = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ac) < 2 {
		goto a
	}
	i = e + x<<2
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	j = d & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto g
	}
	f = z
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if an == i {
		goto i
	}
	c = f + 128
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = -2
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	D = p * -480352335
	if uint32(D) <= 1 {
		goto j
	}
	k = D & C
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = int32(uint32(k) >> (uint(E) % 32))
	G = F << 2
	H = g + G
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	if q == 0 {
		goto a
	}
	I = 32 - E
	if g != 0 {
		goto l
	}
	J = 0
m:
	K = g + J<<2
	if k == q&-2 {
		goto n
	}
o:
	L = -1
	N = int32(int64(L<<(uint(I)%32)) ^ int64(L))
	O = N & (F + 1)
	P = g + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	r = 2
	s = Q
	t = O
	R = P
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s&-2 {
		goto q
	}
r:
	S = (r + t) & N
	T = g + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		r = r + 1
		s = U
		t = S
		R = T
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	Y = y - 1
	if Y != 0 {
		e = e + 4
		y = Y
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if ad == 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		o = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if af == 1 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, d, al)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto a
	}
	o = A
b:
	B = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if B == 0 {
		goto a
	}
	f = B
	goto h
s:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ah != ai {
		o = d
		goto b
	}
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
j:
	k = C
	goto k
l:
	J = int32(1) << (uint(I) % 32)
	goto m
c:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
v:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 1
	X = as - W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto w
	}
	l = 0
x:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(X)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(G+K)))
	if ap == p {
		u = q
		v = H
		goto c
	}
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(K+t<<2)))
	if aq == p {
		u = s
		v = R
		goto c
	}
	goto r
u:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar + V
	goto v
w:
	l = W << (uint(32-at) % 32)
	goto x
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+224))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 28, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493792, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+232))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 29, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493816, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+240))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 30, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493840, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+248))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 31, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493864, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 32, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493888, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+264))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 33, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493912, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 34, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493936, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 35, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493960, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 36, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25493984, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 37, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25494008, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 38, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25494032, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, x, i, y, j, z, A, B, C, k, d, l, n, o int32
	var D, p, q, r, s, E, F, G, t, u, v, H, I, e, f, g int32
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+312))
	if y != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	z = Fn6632(m, l0, j, 39, 1)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25494056, D, d, 4, o)
	a = m.M
	c = m.StepsLeft
	q = 20
	r = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if p != 0 {
		goto f
	}
	t = s
	u = o
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = I
	f = u
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	k = i
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = A
	f = 0
	g = l0 + 12
	goto a
e:
	e = n
	f = 0
	g = l
	goto a
f:
	m.StepsLeft = c - 1
	E = Fn1633(m, l0, (l1+2)&255, l2, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6093(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+224))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 28, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494080, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6095(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+232))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 29, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494104, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6097(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+240))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 30, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494128, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6099(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+248))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 31, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494152, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6101(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 32, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494176, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6103(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+264))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 33, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494200, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 34, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494224, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6107(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 35, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494248, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6109(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 36, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494272, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6111(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 37, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494296, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6113(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 38, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494320, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6115(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, h, w, i, x, j, y, z, A, B, k, d, l, n, C int32
	var o, p, q, r, D, E, F, s, t, u, G, H, e, f, g int32
	v = m.G0
	b = v - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = *(*int32)(unsafe.Add(a, uint32(w+56)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+312))
	if x != 0 {
		goto b
	}
	j = h + 72
	m.StepsLeft = c - 1
	y = Fn6632(m, l0, j, 39, 1)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25494344, C, d, 4, 8192)
	a = m.M
	c = m.StepsLeft
	p = 20
	q = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if o == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn1633(m, l0, 9, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = D
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = H
	g = G
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = i
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	e = 0
	f = z
	g = l0 + 12
	goto a
e:
	e = 0
	f = n
	g = l
	goto a
f:
	s = 0
	t = r
	u = q
	goto g
}
func Fn6439(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, f, k, l, n, g, o, p, q, r, d, h, s, t int32
	var u, i, v, w, x, y int32
	_, _, _, _ = n, q, u, x
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int32)(unsafe.Add(a, uint32(c)+44))
		switch f {
		case 0, 4:
		default:
			k = *(*int32)(unsafe.Add(a, uint32(c)+40))
			l = *(*int32)(unsafe.Add(a, uint32(c)+52))
			n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(l<<2)))
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if g != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
			q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(12)<<(uint(32-p)%32))))
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r + 1
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(d)+44))
		switch h {
		case 0, 4:
		default:
			s = *(*int32)(unsafe.Add(a, uint32(d)+40))
			t = *(*int32)(unsafe.Add(a, uint32(d)+52))
			u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(t<<2)))
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		}
		i = *(*int32)(unsafe.Add(a, uint32(d)+24))
		if i == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d)+8))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
			x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(int32(12)<<(uint(32-w)%32))))
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y - 1
	m.StepsLeft = b
	return
}
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, C, D, g, f, E, F, b, G, k, l, H, n, r, h, I int32
	var s, o, J, p, K, t, i, L, N, u, v, O, e, c, P, q int32
	var Q, R, w, S, T, x, U, y, V, j, W, X, Y, Z int32
	var z, A int64
	_ = I
	B = base.B2i32(l2 != -1)
	if l2 != -1 {
		goto c
	}
d:
	m.StepsLeft = d
	return base.B2i32(l2 != -1)
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609842
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	if C == 1 {
		goto f
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(g)
	f = -2
	if l0 == g {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == 0 {
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F == 0 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != l0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch k - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if k == 666 {
		goto b
	}
	if k != 42 {
		e = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n < l {
		goto g
	}
	h = n
h:
	I = base.B2i32(h == 2)
	if h == 2 {
		goto i
	}
	s = 42
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if h == 2 {
		goto k
	}
	p = 0
	m.StepsLeft = d - 1
	K = Fn10855(m, p, p, p)
	a = m.M
	d = m.StepsLeft
	t = K
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == i {
		goto m
	}
	u = i
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 0
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 25921752
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 25921732
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 25921712
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	m.StepsLeft = d - 1
	Fn10860(m, b)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	e = i
a:
	if e != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P << (uint(q) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	w = 2
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(Q+R<<(uint(q)%32)-w))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	x = T<<(uint(q)%32) - w
	if x != 0 {
		goto o
	}
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = z
	A = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	j = V * 12
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = W
	X = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Y
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Z
	goto d
f:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+70)) = uint8(D)
	m.StepsLeft = d
	return B
g:
	r = 0 - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	h = r
	goto h
i:
	s = 57
	goto j
k:
	o = 0
	m.StepsLeft = d - 1
	J = Fn10856(m, o, o, o)
	a = m.M
	d = m.StepsLeft
	t = J
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	u = N
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryFill(m, U, int32(0), x)
	goto p
}
func Fn6546(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, n, o, B, d, p, C, e, q, D, f, r, E, g, s, F int32
	var h, t, G, i, u, H, j, v, I, k, w, J, l, x, K, y int32
	var z, L, c, N int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if A&1 == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto b
	}
	d = n
c:
	if uint32(d) < 2 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto d
	}
	e = d
e:
	if uint32(e) < 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto f
	}
	f = e
g:
	if uint32(f) < 4 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto h
	}
	g = f
i:
	if uint32(g) < 5 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto j
	}
	h = g
k:
	if uint32(h) < 6 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		goto l
	}
	i = h
m:
	if uint32(i) < 7 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto n
	}
	j = i
o:
	if uint32(j) < 8 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v != 0 {
		goto p
	}
	k = j
q:
	if uint32(k) < 9 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w != 0 {
		goto r
	}
	l = k
s:
	if uint32(l) < 10 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto t
	}
	y = l
u:
	if 10 < uint32(y) {
		goto v
	}
a:
	m.StepsLeft = b
	return
v:
	z = 10
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	N = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	d = B
	goto c
d:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	e = C
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	f = D
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	g = E
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	h = F
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	i = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	j = H
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	k = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	l = J
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	y = K
	goto u
}
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, o, p, q, r, s, t, u, v, e, w, x int32
	var y, z, g, h, A, B, C, D, i, f int32
	var E, j, F int64
	_, _, _ = n, q, v
	d = m.G0
	b = d + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = c - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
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
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == F {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch e & 7 {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
c:
	if f == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	goto b
e:
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ h
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.StepsLeft = c - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		goto f
	}
	i = 2
g:
	f = i
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	m.StepsLeft = c - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto h
	}
	g = 2
i:
	f = g
	goto c
h:
	g = z
	goto i
f:
	i = D | h
	goto g
}
func Fn6597(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, n, o, p, q, r, s, t, u, v, w, e, i, f, x int32
	var y, z, g, A, B, c, C, D, j, E, b, F, k, G int32
	var l int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 1
	if uint32(d-h) <= uint32(h) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	return G
b:
	if d != 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 2 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		p = *(*int32)(unsafe.Add(a, uint32(o)+288))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		r = *(*int32)(unsafe.Add(a, uint32(q)+8))
		return r
	}
f:
	if d == 1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = e & 3
	if 2 <= uint32(i) {
		goto i
	}
	g = e & -4
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if A&1 != 0 {
		goto j
	}
	c = g
k:
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if C&1 != 0 {
		goto l
	}
	j = c
m:
	E = *(*int32)(unsafe.Add(a, uint32(j+32)))
	b = E
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int64)(unsafe.Add(a, uint32(F+24)))
	if l&-4294967296 == -523986010112 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))+60))
	if k != 0 {
		goto e
	}
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = t
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	b = v
	goto a
i:
	if i == 3 {
		goto d
	}
	f = e & -4
	x = 0
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if y&1 == x {
		b = f
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	b = z & -8
	goto a
j:
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	c = B & -8
	goto k
l:
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	j = D & -8
	goto m
}
func Fn6618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, k, ap, c, l, aq, r, E, ar, F, G, as, s, at, n int32
	var H, t, I, J, au, av, K, aw, ax, ay, az, e, aA, u, L, N int32
	var aB, O, aC, v, P, Q, aD, aE, R, S, aF, o, w, T, aG, x int32
	var aH, d, aI, aJ, y, aK, aL, g, h, U, aM, V, p, W, aN, z int32
	var X, aO, Y, Z, aa, aP, A, ab, aQ, ac, ad, aR, aS, aT, aU, aV int32
	var B, i, j, ae, aW, af, q, ag, aX, C, ah, aY, ai, aj, ak, aZ int32
	var D, al, a0, am, an, a1, a2, a3, a4, a5 int32
	ao = m.G0
	f = ao - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1314)))
	if uint32(l1) < uint32(ap) {
		goto h
	}
	m.StepsLeft = b - 1
	aH = Fn3396(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	d = aH
e:
	if d != 0 {
		goto i
	}
j:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
h:
	c = k + 1472
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	E = r + 24
	if uint32(E) <= uint32(aq) {
		goto k
	}
	s = 3
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	H = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if H == 99 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aw != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ax+832, H)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(at+ay))))
	if az != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	L = u + 8
	N = u + 24
	if uint32(N) <= uint32(aA) {
		goto m
	}
	m.StepsLeft = b - 1
	aC = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if aC != 99 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = v + 8
	Q = v + 24
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aD) < uint32(Q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(v))) = s | c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if R != 200 {
		o = P
		goto d
	}
	S = P
n:
	w = e
	T = S
o:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = c
	x = T
f:
	d = x
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(r))) = c | 3
	ar = *(*int32)(unsafe.Add(a, uint32(k)+1488))
	F = ar + 1
	*(*int32)(unsafe.Add(a, uint32(k)+1488)) = F
	G = r + 8
	if F != 200 {
		d = G
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1480)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = c
	d = G
	goto e
d:
	x = o
	goto f
l:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	I = t + 8
	J = t + 24
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(au) < uint32(J) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(t))) = s | c
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	if K != 200 {
		o = I
		goto d
	}
	w = n
	T = I
	goto o
p:
	x = 0
	goto f
c:
	m.StepsLeft = b - 1
	aF = Fn3396(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	o = aF
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = s | c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if O == 200 {
		S = L
		goto n
	}
	o = L
	goto d
i:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(y))
	if y == aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if aL != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	h = g + 128
	U = f + 12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if aM != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+256))
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if aa != 0 {
		goto s
	}
t:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aR != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(aU) < uint32(aV) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 20)
	a = m.M
	b = m.StepsLeft
a:
	B = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	if B == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 4
	j = i + 128
	ae = f + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aW != 1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag != 0 {
		goto w
	}
x:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ak != 0 {
		goto y
	}
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if a1 != 0 {
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(a4) < uint32(a5) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 20)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	goto j
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	z = aN
	X = W << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(V-aO) <= 1048575 {
		goto a
	}
	Y = 4
	Z = X - Y
	if Z != 0 {
		z = z + Y
		X = Z
		goto C
	}
	goto r
s:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+80))
	A = aP
	ab = aa << 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(V-aQ) <= 1048575 {
		goto a
	}
	ac = 4
	ad = ab - ac
	if ad != 0 {
		A = A + ac
		ab = ad
		goto D
	}
	goto t
u:
	m.StepsLeft = b - 1
	aS = Fn1535(m, h, g+156)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto B
	}
	goto v
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	C = aX
	ah = ag << 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(af-aY) <= 1048575 {
		goto b
	}
	ai = 4
	aj = ah - ai
	if aj != 0 {
		C = C + ai
		ah = aj
		goto F
	}
	goto x
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+80))
	D = aZ
	al = ak << 2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(af-a0) <= 1048575 {
		goto b
	}
	am = 4
	an = al - am
	if an != 0 {
		D = D + am
		al = an
		goto G
	}
	goto z
A:
	m.StepsLeft = b - 1
	a2 = Fn1535(m, j, i+156)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto E
	}
	goto g
	goto g
}
func Fn6627(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, i, f, g, j, s, k, l, c, d, t, u, n, v int32
	var w, x, o, y, z, A, B, C, D, E, p, F, h, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25513096
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto d
	}
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if F != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == l0+4 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	q = m.G1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(1) << (uint(32-r) % 32)
	f = e + i<<2
	g = e
	j = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(s) < 2 {
		goto a
	}
	k = f + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if l != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c-8)))
	n = u & -4
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if w == 0 {
		goto a
	}
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(x)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if y == 1 {
		goto k
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, C, c, E)
	a = m.M
	b = m.StepsLeft
a:
	p = j - 1
	if p != 0 {
		f = f + 8
		g = g + 4
		j = p
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	n = d + 32
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	B = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if A != B {
		goto a
	}
	goto c
	goto c
}
func Fn6665(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, g, k, f, x, c, l, y, z, A, B, C, n, D, h int32
	var E, o, p, F, q, G, i, r, H, s, t, I, J, u, K, L int32
	var v, N, O, P, Q, j, R, S, w, T int32
	_, _, _, _, _, _, _, _, _, _ = x, z, A, B, C, D, E, F, R, T
	if uint32(l0) < uint32(l1) {
		goto b
	}
c:
	m.StepsLeft = a
	return
d:
	H = m.G1
	s = 40
	*(*int32)(unsafe.Add(b, uint32(H+s))) = o
	t = 8529987
	I = m.G1
	J = *(*int32)(unsafe.Add(b, uint32(I+s)))
	m.StepsLeft = a - 1
	u = Fn927(m, J)
	b = m.M
	a = m.StepsLeft
	K = *(*int32)(unsafe.Add(b, _consts[29]))
	if K < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	L = Fn1027(m, 25925896)
	b = m.M
	a = m.StepsLeft
	v = L
f:
	N = *(*int32)(unsafe.Add(b, _consts[30]))
	O = *(*int32)(unsafe.Add(b, _consts[31]))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if P == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Q = Fn1018(m, t)
	b = m.M
	a = m.StepsLeft
	j = 25925896
	m.StepsLeft = a - 1
	R = Fn985(m, t, Q, 1, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 58, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 32, j)
	b = m.M
	a = m.StepsLeft
g:
	m.StepsLeft = a - 1
	S = Fn1018(m, u)
	b = m.M
	a = m.StepsLeft
	w = 25925896
	m.StepsLeft = a - 1
	T = Fn985(m, u, S, 1, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn976(m, 10, w)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[31])) = O
	*(*int32)(unsafe.Add(b, _consts[30])) = N
	if base.B2i32(v == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = l0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	if d != 0 {
		goto k
	}
l:
	r = e + 4
	if uint32(r) < uint32(l1) {
		e = r
		goto j
	}
	goto c
k:
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if k != 0 {
		goto m
	}
	i = g
n:
	if d+20 != i {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	f = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn5928(m, f+4)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto a
	}
	l = 1
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(l)))
	if y != l {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5928(m, c+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn5928(m, c+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn5928(m, c+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn5928(m, c+60)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if n != 0 {
		goto r
	}
s:
	h = *(*int32)(unsafe.Add(b, uint32(c+20)))
	E = base.B2i32(128 < h)
	if 128 < h {
		goto t
	}
	o = 0
u:
	if 128 < h {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if 8 <= uint32(p) {
		goto v
	}
	m.StepsLeft = a - 1
	F = Fn5928(m, c+8)
	b = m.M
	a = m.StepsLeft
w:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
a:
	q = f + 8
	if uint32(q) < uint32(g+k<<3) {
		f = q
		goto q
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = G
	goto n
r:
	if uint32(n) <= 2 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	goto s
x:
	m.StepsLeft = a - 1
	D = Fn5928(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto y
t:
	o = 28
	goto u
v:
	if uint32(p) < 11 {
		goto w
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	goto p
e:
	v = 0
	goto f
h:
	m.StepsLeft = a - 1
	Fn1028(m, 25925896)
	b = m.M
	a = m.StepsLeft
	goto i
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, j, o, A, B, C, p, k, q, D, E, r, F, G, H int32
	var c, I, J, K, L, N, O, P, Q, s, R, t, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, e, ae, af, l, ag, ah, h, u int32
	var v, ai, aj, ak, w, x, y, i int32
	var n, al, f, g int64
	z = m.G0
	d = z - 16
	m.G0 = d
	j = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+96))
	q = p + 92
	if k == q {
		i = j
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q == D {
		goto f
	}
g:
	r = l2 & 7
	if r == 4 {
		i = j
		goto b
	}
	if r == 0 {
		h = l2
		goto c
	}
	if l2&1 != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	H = m.G0
	c = H - 16
	m.G0 = c
	n = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if n&-4294967296 == -498216206336 {
		goto i
	}
	f = n
j:
	g = f & -4294967296
	if g != -541165879296 {
		goto k
	}
	m.StepsLeft = b - 1
	N = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	b = m.StepsLeft
	e = N
a:
	m.G0 = c + 16
	if e == 0 {
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae&16 != 0 {
		l = e
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn5955(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = af
d:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	h = l
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	u = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	if h == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ai = Fn6705(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ak
	x = aj
	y = ai
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	i = y
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if E != o {
		i = j
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	F = Fn1778(m, l0, int32(uint32(l2)>>1), 0)
	a = m.M
	b = m.StepsLeft
	h = F
	goto c
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+1300))
	e = ad
	goto a
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	e = 0
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	m.StepsLeft = b - 1
	J = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto p
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	f = al
	goto j
q:
	if uint64(f) <= 18446743528248705023 {
		goto r
	}
	if g <= -493921239041 {
		goto s
	}
	if g != -493921239040 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	m.StepsLeft = b - 1
	T = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = T
	goto a
k:
	if g != -489626271744 {
		goto q
	}
	e = base.I32_wrap_i64(f)
	goto a
r:
	m.StepsLeft = b - 1
	O = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	b = m.StepsLeft
	e = O
	goto a
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+2112))
	e = Y
	goto a
s:
	if g == -532575944704 {
		goto o
	}
	if g != -515396075520 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if base.I32_wrap_i64(f) != 0 {
		goto u
	}
	s = 544
v:
	R = *(*int32)(unsafe.Add(a, uint32(Q+s)))
	e = R
	goto a
u:
	s = 1876
	goto v
t:
	if g != -485331304448 {
		goto e
	}
	t = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, t)
	a = m.M
	b = m.StepsLeft
	e = t
	goto a
l:
	l = 0
	goto d
m:
	w = v
	x = u
	y = 0
	goto n
}
func Fn6752(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, s, b, t, u, e, v, w, x, y, z, A, B, C, D, E int32
	var F, G, h, l, n, o, H, I, J, i, c, p, q, K, L, N int32
	var f, O, P, j, r, Q, g, R, S, T, U int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b = *(*int32)(unsafe.Add(a, uint32(s)+96))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if t&128 != 0 {
		goto f
	}
	e = int32(uint32(k) >> 1)
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if uint32(e) < uint32(v) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 2 {
		goto i
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+308))))
	if C != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+300))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	switch G - 1 {
	case 0:
		h = 0
		goto a
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(p) <= uint32(e) {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	m.StepsLeft = d - 1
	O = Fn10873(m, 8584077, f)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+372))
	e = (k - u) >> 2
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c = w
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+312))
	z = *(*int32)(unsafe.Add(a, uint32(b)+288))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+(e-A)<<3)))))
	c = B
	goto b
a:
	switch h {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 1
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+304))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	switch E - 1 {
	case 0:
		h = 0
		goto a
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c = i
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607507
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto o
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+300))
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch H - 1 {
	case 0:
		goto q
	case 1:
		i = o
		goto c
	default:
		goto e
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+300))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 1 {
		i = l
		goto c
	}
	if n != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591462
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+308))))
	if I == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+304))
	i = J
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(P+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(r) <= uint32(j) {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T+j*28)))
	m.StepsLeft = d
	return S + U
k:
	q = e - p
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(q) < uint32(K) {
		goto r
	}
	goto l
s:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	m.StepsLeft = d - 1
	R = Fn10873(m, 8584077, g)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, e, f, r, g, h, i, j, d, k, s, l, t, u, v int32
	var w, n, o, x, y, z, A, B, C, D, E, p int32
	_ = E
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l5&g != 0 {
		goto d
	}
	h = 3
e:
	if l5&1 != 0 {
		goto f
	}
	i = 4
g:
	j = h | i
	if e != 0 {
		goto h
	}
	d = j
i:
	if f != 0 {
		goto j
	}
	k = d
k:
	s = l5<<6&512 | k
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(s)
	l = b + 24
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if n != 0 {
		goto l
	}
a:
	m.StepsLeft = c - 1
	x = Fn7000(m, l0, l1, l2, l, b+4)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if x != 0 {
		goto b
	}
c:
	p = 0
m:
	m.G0 = b + 48
	m.StepsLeft = c
	return p
d:
	h = 1
	goto e
f:
	i = 12
	goto g
h:
	d = j | 128
	goto i
j:
	k = d | 256
	goto k
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		p = 1
		goto m
	}
	m.StepsLeft = c - 1
	E = Fn1070(m, b+4, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	goto c
n:
	m.StepsLeft = c - 1
	A = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l, b+4)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if A == 0 {
		goto c
	}
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o != 0 {
		goto n
	}
	goto a
	goto a
}
func Fn7021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, R, y, k, t, l, S, f, g, T, n, h, z, o, e int32
	var U, c, A, V, i, B, u, C, v, W, X, Y, Z, aa, D, ab int32
	var ac, ad, E, ae, F, af, G, H, I, J, K, j, p, ag, ah, ai int32
	var q, w, r, s, L, aj, N, O int32
	var P, Q int64
	x = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	y = int32(1) << (uint(32-R) % 32)
	if d != 0 {
		goto e
	}
	k = x
f:
	t = d + k<<2
	l = t + k<<5
	if d == 0 {
		n = x
		h = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(S) {
		n = d
		h = t
		goto b
	}
	f = k<<2 + d + 32
	g = d + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(f) {
		n = g
		h = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(T) < 2 {
		f = f + 32
		g = g + 4
		goto g
	}
	n = g
	h = f
b:
	if h != l {
		goto h
	}
	q = d
	w = y
i:
	if q != 0 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b
	return
e:
	k = y
	goto f
h:
	z = n
	o = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = o + 4
	U = m.G0
	c = U - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	i = V
	B = A * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if C&3 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if v == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i+4)))
	P = *(*int64)(unsafe.Add(a, uint32(v)+88))
	if W != base.I32_wrap_i64(P) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if X != base.I32_wrap_i64(int64(uint64(P)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	if aa == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	if D == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[66]))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if ac < 4 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Q = *(*int64)(unsafe.Add(a, uint32(ad+24)))
	if Q&-4294967296 == -523986010112 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q))+60))
	if E != 0 {
		goto o
	}
	F = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, D, 4, 8451795, c)
	a = m.M
	b = m.StepsLeft
a:
	G = 12
	H = B - G
	if H != 0 {
		i = i + G
		B = H
		goto m
	}
l:
	I = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, e, I, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = o + 16
	if J != K {
		goto q
	}
r:
	m.G0 = c + 32
	j = o + 32
	p = z + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(j) {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ag) < 2 {
		j = j + 32
		p = p + 4
		goto s
	}
t:
	if j != l {
		z = p
		o = j
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = ai
	w = int32(1) << (uint(32-ah) % 32)
	goto i
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto u
o:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	goto r
j:
	r = q
	s = w<<2 + q + 16
	L = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aj) < 2 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if s == N {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	O = L - 1
	if O != 0 {
		r = r + 4
		s = s + 32
		L = O
		goto v
	}
	goto c
	goto c
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, c, l, n, o, p, q, f, r, s, i, j, A, g, h int32
	var t, B, u, k, v, w, C, x, D, y, d int32
	e = 0
	if l1&1 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612110
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == -1 {
		d = e
		goto a
	}
	c = int32(uint32(l2) >> 12)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(l) {
		goto d
	}
	f = c + 1
	r = f << 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn1064(m, s, r)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = A
	h = j
f:
	if g == f {
		goto b
	}
	t = (f - g) << 2
	if t == 0 {
		goto b
	}
	base.MemoryFill(m, h+g<<2, int32(0), t)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	B = *(*int32)(unsafe.Add(a, uint32(h+c<<2)))
	u = B
	k = int32(uint32(l2)>>7) & 30
	v = h
g:
	w = c << 2
	*(*int32)(unsafe.Add(a, uint32(v+w))) = u & int32(int64(int32(3)<<(uint(k)%32))^int64(int32(-1)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = C + w
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(int64(D) | int64(y<<(uint(k)%32)))
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return d
h:
	d = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
	q = int32(uint32(l2)>>7) & 30
	switch int32(uint32(p)>>(uint(q)%32))&3 - n {
	case 0:
		d = n
		goto a
	case 1:
		goto h
	case 2:
		goto i
	default:
		u = p
		k = q
		v = o
		goto g
	}
e:
	m.StepsLeft = b - 1
	i = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		g = l
		h = i
		goto f
	}
	d = e
	goto a
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, l, B, e, f, C, D, n, o, aj, g, h, E int32
	var ak, F, p, G, H, al, I, am, an, ao, J, ap, aq, d, K, q int32
	var L, i, N, r, O, s, P, Q, R, S, ar, T, U, V, W, X int32
	var t, Y, u, v, Z, as, aa, ab, ac, j, w, ad, x, ae, at, af int32
	var au, ag, av, ah, ai, aw, ax, k int32
	if l2&16 != 0 {
		goto b
	}
	c = int32(uint32(l2) >> 12)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(y) {
		goto f
	}
	f = c + 1
	C = f << 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn1064(m, D, C)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o
	h = aj
h:
	if f == h {
		goto c
	}
	E = (f - h) << 2
	if E == 0 {
		goto c
	}
	base.MemoryFill(m, g+h<<2, int32(0), E)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	F = g
	p = int32(uint32(l2)>>7) & 30
	G = ak
i:
	H = c << 2
	*(*int32)(unsafe.Add(a, uint32(F+H))) = G & int32(int64(int32(3)<<(uint(p)%32))^int64(int32(-1)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = al + H
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(am) | int64(int32(1)<<(uint(p)%32)))
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an & int32(int64(int32(3)<<(uint(e)%32))^int64(int32(-1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = ao + A
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(ap) | int64(int32(2)<<(uint(e)%32)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = -2
	q = int32(uint32(l2) >> 8)
	L = q * -1640531527
	if uint32(L) <= 1 {
		goto k
	}
	i = L & K
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = int32(uint32(i) >> (uint(N) % 32))
	O = d + r<<2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if s == 0 {
		goto a
	}
	P = 32 - N
	if d != 0 {
		goto m
	}
	Q = 0
n:
	R = d + Q<<2
	if i == s&-2 {
		goto o
	}
p:
	T = -1
	U = int32(int64(T<<(uint(P)%32)) ^ int64(T))
	V = U & (r + 1)
	W = d + V<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto a
	}
	t = 2
	Y = W
	u = X
	v = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == u&-2 {
		goto r
	}
s:
	aa = (t + v) & U
	ab = d + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		t = t + 1
		Y = ab
		u = ac
		v = aa
		goto q
	}
a:
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = c << 2
	l = z + A
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	e = int32(uint32(l2)>>7) & 30
	switch int32(uint32(B)>>(uint(e)%32)) & 3 {
	case 0:
		F = z
		p = e
		G = B
		goto i
	case 1:
		goto j
	default:
		goto b
	}
g:
	m.StepsLeft = b - 1
	n = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		g = n
		h = y
		goto h
	}
	goto b
k:
	i = K
	goto l
m:
	Q = int32(1) << (uint(P) % 32)
	goto n
d:
	if uint32(ad) < 2 {
		goto a
	}
	x = w + 4
	m.StepsLeft = b - 1
	Fn6677(m, x, l1, 8394721)
	a = m.M
	b = m.StepsLeft
	ae = w + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae == ag {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = 1
	ai = av - ah
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ai
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ax != 0 {
		goto u
	}
	k = 0
v:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(ai)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7020(m, l0+16, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	S = R + r<<5
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if ar == q {
		j = O
		w = S
		ad = s
		goto d
	}
	goto p
r:
	Z = R + v<<5
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if as == q {
		j = Y
		w = Z
		ad = u
		goto d
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae != af {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = au + 1
	goto e
w:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto x
u:
	k = ah << (uint(32-aw) % 32)
	goto v
}
func Fn7058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, t, u, v, K, j, L, k, d, w, N, O, P, x, Q int32
	var R, S, T, U, l, y, z, V, A, g, W, X, Y, h, Z, n int32
	var aa, o, e, B, ab, ac, ad, C, ae, af, D, E, ag, p, ah, q int32
	var f, F, ai, aj, ak, G, al, am, an, ao, ap, r, H, s, I, i int32
	J = m.G0
	c = J - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	v = c + 32
	K = m.G0
	j = K - 16
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	m.StepsLeft = b - 1
	k = Fn5133(m, 8452175, v)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == N {
		goto h
	}
	x = w
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Q+x<<2))) = k
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R + 1
a:
	m.G0 = j + 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S + (T - U)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if y != 0 {
		I = y
		goto g
	}
	i = z
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
b:
	i = 0
	goto c
g:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = V - A
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = W + X - (A + Y)
	if g == h {
		goto j
	}
	if uint32(h) < uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h - g
	D = 16
	E = c + D
	ag = m.G0
	p = ag - D
	m.G0 = p
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ah == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	m.StepsLeft = b - 1
	q = Fn5133(m, 8523451, E)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F == ai {
		goto l
	}
	G = F
m:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(al+G<<2))) = q
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am + 1
d:
	m.G0 = p + 16
n:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an + (ao - ap)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if H == s {
		i = s
		goto c
	}
	I = H
	goto g
o:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	m.StepsLeft = b - 1
	O = Fn7054(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = P
	goto i
j:
	i = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g - h
	Z = m.G0
	n = Z - 16
	m.G0 = n
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	m.StepsLeft = b - 1
	o = Fn5133(m, 8444805, c)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == ab {
		goto p
	}
	C = B
q:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ae+C<<2))) = o
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af + 1
e:
	m.G0 = n + 16
	goto n
r:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	m.StepsLeft = b - 1
	ac = Fn7054(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = ad
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	m.StepsLeft = b - 1
	aj = Fn7054(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = ak
	goto m
}
func Fn7139(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, h, d, q, r, s, t, O, i, u, v, w, P, j, k int32
	var x, f, c, y, z, A, B, C, D, Q, l, E, F, G, R, n int32
	var e, o, H, I, J, K, L, N, S int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	if p != 0 {
		h = g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = h + 4
			*(*int32)(unsafe.Add(a, uint32(d))) = 25412780
			q = *(*int32)(unsafe.Add(a, uint32(d)+24))
			if q != 0 {
				m.StepsLeft = b - 1
				Fn964(m, q)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
			r = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if r != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
			} else {
			}
			s = *(*int32)(unsafe.Add(a, uint32(d)+32))
			t = 0
			*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
			if s == t {
				O = 0
				*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(O)
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
				i = 0
				*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(i)
				u = *(*int32)(unsafe.Add(a, uint32(d)+32))
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
				if u == i {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, u)
					a = m.M
					b = m.StepsLeft
				}
			}
			v = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if v != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			w = h + 44
			if uint32(w) < uint32(g+p*44) {
				h = w
				continue
			}
			break
			break
		}
		P = *(*int32)(unsafe.Add(a, uint32(l0)+500))
		j = P
	} else {
		j = g
	}
	if l0+512 != j {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		f = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = f + 4
			*(*int32)(unsafe.Add(a, uint32(c))) = 25412812
			y = f + 56
			z = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = 0
			if z != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, z)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c))) = 25412780
			A = *(*int32)(unsafe.Add(a, uint32(c)+24))
			if A != 0 {
				m.StepsLeft = b - 1
				Fn964(m, A)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
			B = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if B != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 12
			} else {
			}
			C = *(*int32)(unsafe.Add(a, uint32(c)+32))
			D = 0
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
			if C == D {
				Q = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(Q)
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, C)
				a = m.M
				b = m.StepsLeft
				l = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
				E = *(*int32)(unsafe.Add(a, uint32(c)+32))
				*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
				if E == l {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, E)
					a = m.M
					b = m.StepsLeft
				}
			}
			F = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if F != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			G = f + 60
			if uint32(G) < uint32(k+x*60) {
				f = G
				continue
			}
			break
			break
		}
		R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = R
	} else {
		n = k
	}
	if l0+20 != n {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if e != 0 {
		o = 4532
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			H = o + e
			I = *(*int32)(unsafe.Add(a, uint32(H-16)))
			if H-4 != I {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			J = o - 44
			if J != 0 {
				o = J
				continue
			}
			break
			break
		}
		K = *(*int32)(unsafe.Add(a, uint32(e)+16))
		if K != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, K)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		L = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if L != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, L)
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
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if N != 0 {
		m.StepsLeft = b - 1
		S = Fn7092(m, N)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, S)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, j, d, v, k, w, x, y, z, A, B, l, n, e, o int32
	var C, D, E, p, F, G, f, q, H, I, J, r, K, g, s, L int32
	var h, N int32
	var O, i, t int64
	u = m.G0
	c = u - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if j != 0 {
		goto d
	}
c:
	s = 0
	L = m.G0
	h = L - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	m.StepsLeft = b - 1
	N = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
b:
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	if i&510 == 256 {
		g = 1
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if q == 0 {
		goto e
	}
	r = q
f:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	K = Fn7388(m, f, G, r, c+8, c)
	a = m.M
	b = m.StepsLeft
	g = K
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	k = v + j<<4
	w = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if d == w {
		goto g
	}
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int64)(unsafe.Add(a, uint32(B+d<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l - 1
	goto b
h:
	if d != 0 {
		goto i
	}
	n = 8485692
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if o != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	p = C + D - E
l:
	m.StepsLeft = b - 1
	F = Fn7050(m, e, p, n)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto b
	}
	g = 0
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	if x != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 256
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(z+1) <= uint32(y) {
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn11044(m, l0+16, 1, 64)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto b
	}
	g = 0
	goto a
i:
	n = 8484990
	goto j
k:
	p = o
	goto l
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H + I - J
	goto f
}
func Fn7163(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, h, o, e, f, p, q, r, i, s, t, u, j, g int32
	var k, l, v, w, x, y int32
	var z, A, B, C, D, E int64
	n = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != l0+16 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1061(m, 2040)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 85
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
f:
	y = 1
g:
	m.StepsLeft = a
	return y
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	goto f
h:
	i = 1
	s = 0
	t = d * 48
	u = d<<(uint(i)%32) | base.B2i32(23 < uint32(i<<(uint(s-base.I32_clz(t-i))%32)-t))
	m.StepsLeft = a - 1
	j = Fn1061(m, u*24)
	b = m.M
	a = m.StepsLeft
	if j == s {
		y = n
		goto g
	}
	g = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = g + j
	l = g + c
	C = *(*int64)(unsafe.Add(b, uint32(l)+16))
	*(*int64)(unsafe.Add(b, uint32(k)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l)+8))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(k))) = E
	v = g + 24
	if uint32(c+v) < uint32(c+d*24) {
		g = v
		goto i
	}
	w = j
	x = u
	goto b
j:
	m.StepsLeft = a - 1
	r = Fn1061(m, 24)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		w = r
		x = 1
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto j
	}
	if uint32(d) < 44739243 {
		goto h
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	e = h
	f = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int64)(unsafe.Add(b, uint32(f)+16))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = A
	B = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e))) = B
	p = 24
	q = f + p
	if uint32(q) < uint32(c+o*24) {
		e = e + p
		f = q
		goto k
	}
	goto a
	goto a
}
func Fn7293(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, at, c, t, au, av, aw, ax, ay, K, L, az, p, aA, f, u int32
	var N, O, aB, e, P, i, j, Q, R, S, aC, aD, T, v, aE, aF int32
	var aG, U, V, W, X, aH, Y, aI, aJ, aK, q, aL, aM, aN, Z, aa int32
	var ab, aO, aP, w, ac, aQ, g, aR, ad, ae, n, aS, x, k, y, aT int32
	var aU, af, ag, aV, aW, aX, aY, aZ, a0, z, ah, a1, a2, A, B, a3 int32
	var h, a4, a5, l, a6, C, ai, a7, D, a8, E, aj, a9, F, ak, al int32
	var ba, bb, G, bc, bd, be, b, H, I, bf, am, an, bg, bh, ao, bi int32
	var bj, bk, bl, bm, bn, bo, r, ap, bp, bq, br, bs, aq, ar, as, bt int32
	var bu int32
	var s, bv, J, bw int64
	o = 0
	at = m.G0
	c = at - 48
	m.G0 = c
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	K = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + K
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	az = 25520392
	p = c + 32
	aA = m.G0
	f = aA - K
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(p)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == L {
		goto j
	}
	e = N
k:
	switch e {
	case 0, 9, 10, 11:
		goto l
	case 1:
		goto m
	case 2, 3, 4:
		i = 0
		j = e
		goto a
	case 5, 6, 7:
		goto n
	default:
	case 13, 14, 15:
		goto o
	case 17, 18, 19:
		goto p
	case 21, 22, 23:
		goto q
	case 25, 26, 27:
		P = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if ab == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[68]))
	if R == Q {
		v = Q
		goto e
	}
	S = 0
	aC = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aC == S {
		v = S
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aD&128 != 0 {
		goto t
	}
	T = 1
u:
	v = T
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = d - 1
	U = Fn5881(m, l0, az, aE, aF, i, aG)
	a = m.M
	d = m.StepsLeft
	V = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	if U != 0 {
		goto v
	}
	Z = W
	aa = V
	ab = o
w:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = f + 16
	goto r
n:
	i = 2
	j = e
	goto a
d:
	i = 16
	j = P
	goto a
j:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if 16 < uint32(O) {
		P = 25
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))))
	e = aB
	goto k
q:
	i = 12
	j = e
	goto a
p:
	i = 8
	j = e
	goto a
m:
	i = 7
	j = e
	goto a
o:
	i = 6
	j = e
	goto a
l:
	i = 4
	j = e
	goto a
t:
	T = 2
	goto u
v:
	X = 1
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if aH != 0 {
		q = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	if Y == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if aI == 0 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aJ&16 == 0 {
		q = X
		goto b
	}
f:
	if u == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = aK & 1
b:
	m.StepsLeft = d - 1
	aL = Fn1633(m, l0, (j+v)&255, q, f+12, u)
	a = m.M
	d = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = aN
	aa = aM
	ab = aL
	goto w
x:
	q = 0
	goto b
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+796))
	if aP != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= a1 {
		goto A
	}
	aq = ah
	ar = o
	as = t
B:
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	m.G0 = c + 48
	m.StepsLeft = d
	return ar
y:
	w = c + 28
	ac = 0
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+248))
	*(*int32)(unsafe.Add(a, uint32(ad)+248)) = ac
	if ae == ac {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if 1 < aS {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+160))
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = x + 1
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+84))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1304)))
	if aT != 0 {
		z = x
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if aU == 4 {
		z = x
		goto h
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+1304)) = uint8(af)
	ag = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k + ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m.StepsLeft = d - 1
	Fn5501(m, aW, k, g+ag)
	a = m.M
	d = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+1304)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+160))
	z = a0 - af
h:
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = z
g:
	m.G0 = g + 16
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a2
	A = c + 40
	B = 0
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	m.StepsLeft = d - 1
	a5 = Fn6741(m, l0, A)
	a = m.M
	d = m.StepsLeft
	if a5 == B {
		G = B
		goto i
	}
	l = l0 + 1128
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == a6 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	D = l0 + 1104
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if D == a8 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == a9 {
		goto G
	}
H:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = al
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ba == al {
		G = 1
		goto i
	}
	m.StepsLeft = d - 1
	bb = Fn5615(m, l0)
	a = m.M
	d = m.StepsLeft
	G = bb
i:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	m.G0 = h + 16
	if G != 0 {
		goto I
	}
	ap = o
J:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = br
	ar = ap
	as = bs
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = C + 3816
	ai = *(*int32)(unsafe.Add(a, uint32(C)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+3820)) = l
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = E + 3936
	aj = *(*int32)(unsafe.Add(a, uint32(E)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+3940)) = D
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = F + 3816
	ak = *(*int32)(unsafe.Add(a, uint32(F)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+3820)) = l
	goto H
I:
	be = m.G0
	b = be - 96
	m.G0 = b
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(I+16)))
	if base.I32_wrap_i64(s)&H != 0 {
		r = H
		goto c
	}
	if base.B2i32(s&8 == 0) == 0 {
		goto K
	}
	am = 32
	bv = *(*int64)(unsafe.Add(a, uint32(I+am)))
	an = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	J = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	m.StepsLeft = d - 1
	bi = Fn5157(m, l0, b+am, 8637704, b+40, b+16, ao)
	a = m.M
	d = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	r = bi
c:
	m.G0 = b + 96
	ap = r
	goto J
K:
	if s&16 != 0 {
		r = H
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(I+16))) = s&4294967278 | -541165879280
	m.StepsLeft = d - 1
	bf = Fn1950(m, l0, l1, A, 2, 25355320)
	a = m.M
	d = m.StepsLeft
	r = bf
	goto c
}
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, l, ad, A, n, s, B, C, D, E, ae, F, G, t, H, af int32
	var ag, ah, I, ai, u, J, K, L, N, aj, d, ak, al, h, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, v, ay, e, O, P, az int32
	var aA, aB, w, Q, aC, aD, aE, R, aF, x, S, g, T, aG, aH, aI int32
	var y, aJ, U, aK, aL, aM, aN, aO, aP, aQ, aR, V, aS, i, aT, o int32
	var c, W, p, aU, z, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, j int32
	var X, f, Y, a5, a6, a7, a8, a9, ba, Z, k, bb, bc, bd, q, be int32
	var bf, r, bg int32
	var aa, ab, bh int64
	ac = m.G0
	l = ac - 16
	m.G0 = l
	if l2 == 0 {
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	u = int32(uint32(base.I32_wrap_i64(ab))>>1)&255 - 100
	if 16 < uint32(u) {
		goto j
	}
	J = int32(1) << (uint(u) % 32)
	if J&94176 != 0 {
		goto k
	}
	if J&36864 != 0 {
		goto l
	}
	if u != 0 {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab)>>9)))+15)))
	L = 2
	if uint32(K-L) < uint32(L) {
		goto k
	}
	switch K {
	case 0:
		goto t
	case 1:
		goto l
	default:
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bf = m.G0
	r = bf - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	m.StepsLeft = b - 1
	bg = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bg
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bd = m.G0
	q = bd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	m.StepsLeft = b - 1
	be = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = be
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 16
	m.StepsLeft = b
	return
s:
	ad = m.G0
	A = 16
	n = ad - A
	m.G0 = n
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	s = int32(uint32(base.I32_wrap_i64(aa))>>1)&255 - 100
	if uint32(A) < uint32(s) {
		goto m
	}
	B = int32(1) << (uint(s) % 32)
	if B&94176 != 0 {
		goto n
	}
	if B&36864 != 0 {
		goto o
	}
	if s != 0 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aa)>>9)))+15)))
	D = 2
	if uint32(C-D) < uint32(D) {
		goto n
	}
	switch C {
	case 0:
		goto w
	case 1:
		goto o
	default:
	}
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto f
y:
	m.StepsLeft = b - 1
	Fn10874(m, l1, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn10874(m, l1, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = n + 16
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(I) <= uint32(l1) {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn7178(m, ai+l1<<2, n+12)
	a = m.M
	b = m.StepsLeft
	goto p
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(E) <= uint32(l1) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = ae + l1<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)+92))
	if t == 0 {
		goto d
	}
	H = t & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if ah == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3551(m, t)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto p
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(V) <= uint32(l1) {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = aS + l1<<2
	aT = m.G0
	o = aT - 16
	m.G0 = o
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto b
	}
	W = 1
	switch c&(c<<(uint(W)%32)^-1)&3 - W {
	case 0:
		goto b
	default:
	case 2:
		goto e
	}
	p = c & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if aV == 0 {
		goto b
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aX == 1 {
		goto A
	}
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, a2, c&-4, a4)
	a = m.M
	b = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto g
	}
	X = 1
	switch j&(j<<(uint(X)%32)^-1)&3 - X {
	case 0:
		goto g
	default:
	case 2:
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if f == 0 {
		goto g
	}
	if c == 0 {
		goto q
	}
	Y = 1
	switch c&(c<<(uint(Y)%32)^-1)&3 - Y {
	case 0:
		goto q
	default:
	case 2:
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if a5 != 0 {
		goto a
	}
q:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a6 != 1 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+228))
	if a7 != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = i
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+212))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(a9) < uint32(ba) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 27)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = o + 16
	goto f
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if ak&128 != 0 {
		goto E
	}
	h = int32(uint32(N) >> 1)
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if uint32(h) < uint32(am) {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == 2 {
		goto H
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+308))))
	if at != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+300))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	switch ax - 1 {
	case 0:
		v = 0
		goto h
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
J:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(R) <= uint32(l1) {
		goto v
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2+56)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = aF + l1<<3
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if S == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if g == 0 {
		goto c
	}
	T = g & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if aG != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)+32))
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if aI == 0 {
		goto c
	}
	y = g & -1048576
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y|int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aJ)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+32))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aK == 1 {
		goto K
	}
L:
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aP, g, aR)
	a = m.M
	b = m.StepsLeft
c:
	*(*uint32)(unsafe.Add(a, uint32(x)+4)) = uint32(bh)
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + aE
	goto f
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(O) <= uint32(h) {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	Fn10874(m, -1, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)+372))
	h = (N - al) >> 2
	goto F
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)+296))
	e = an
	goto i
H:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+312))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+(h-ar)<<3)))))
	e = as
	goto i
h:
	m.StepsLeft = b - 1
	ay = Fn7096(m, d, v)
	a = m.M
	b = m.StepsLeft
	e = ay
	goto i
r:
	v = 1
	goto h
I:
	au = *(*int32)(unsafe.Add(a, uint32(d)+304))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	switch av - 1 {
	case 0:
		v = 0
		goto h
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = *(*int32)(unsafe.Add(a, uint32(aB+P<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if uint32(Q) <= uint32(w) {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+w*28)))
	goto J
M:
	P = h - O
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(P) < uint32(az) {
		goto O
	}
	goto N
P:
	m.StepsLeft = b - 1
	Fn10874(m, w, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	if aM != aO {
		goto c
	}
	goto L
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if aZ != a1 {
		goto b
	}
	goto B
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c == 0 {
		goto a
	}
	Z = 1
	switch c&(c<<(uint(Z)%32)^-1)&3 - Z {
	case 0:
		goto a
	default:
	case 2:
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bb != 1 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+228))
	if i == bc {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1413(m, k+200, o+12)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	m.StepsLeft = b - 1
	a8 = Fn1535(m, f+200, f+228)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto Q
	}
	goto D
R:
	*(*int32)(unsafe.Add(a, uint32(k)+228)) = 0
	goto a
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, c, D, r, E, F, s, t, u, g, h, v, i, j, k int32
	var e, w, l, n, x, G, H, o, y, z, A, d, p, f int32
	var I, B int64
	q = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	m.StepsLeft = b - 1
	Fn2448(m, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if r != 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if E != 0 {
		goto d
	}
	s = q
	t = -1
e:
	u = -2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if base.B2i32(h == 0)|base.B2i32(h != v) != 0 {
		l = h
		n = v
		goto b
	}
	i = g + 1
	j = 8522473
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto b
	}
	w = 1
	if e == k {
		i = i + w
		j = j + w
		goto f
	}
	l = e
	n = k
b:
	if l-n != 0 {
		goto g
	}
	x = 8637602
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	o = Fn10782(m, u, u, x, s, t, G, H, c+44)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < y {
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn2229(m, o)
	a = m.M
	b = m.StepsLeft
	if A&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn909(m, 48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 68719476736
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	if o == p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	f = p
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610741
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = r
	goto a
d:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(F)
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	s = base.I32_wrap_i64(int64(uint64(B) >> 32))
	t = base.I32_wrap_i64(B)
	goto e
g:
	x = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if y == 7 {
		goto l
	}
	z = 4
m:
	f = z
	goto a
l:
	z = 2
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = A & 254
	goto a
}
func Fn7695(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, e, f, g, d, o, p, q, r, s, h, t, u, v int32
	var w, x, i int32
	var j, k int64
	l = m.G0
	b = l - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 | 1
	f = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 56
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(g+e)))
	if j&-4294967296 != -523986010112 {
		d = base.I32_wrap_i64(j)
	} else {
		d = 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+316))
	if d != q {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
		r = 30062
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(r)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	} else {
	}
	k = *(*int64)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if k&-4294967296 != -523986010112 {
		h = base.I32_wrap_i64(k)
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	m.StepsLeft = c - 1
	t = Fn7574(m, l0, b+16, b+32)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25524904
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f != i {
		m.StepsLeft = c - 1
		Fn1062(m, i)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return t
}
func Fn7797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, r, g, s, h, t, u, n, G, v, H, w, I, J, K int32
	var x, i, j, L, f, y, o, N, k, p, z, A, B, O, P, C int32
	var Q, R, S, T, U, V, W, X, D, E, Y, Z, aa, ab, q int32
	var d, F float64
	var l int64
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&256 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = 1
	h = int32(uint32(g) >> (uint(s) % 32))
	t = g & s
	u = 0
	if base.B2i32(t == u)&base.B2i32(4294967283 < uint32(h-13)) == u {
		goto d
	}
	x = 0
	F = base.F64_convert_i32_u(h)
	if base.B2i32(r&128 == x)|base.F64_eq(F, d) == x {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l2))) = F
f:
	q = 1
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return q
c:
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	goto f
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	G = 77
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(G)
	if t != 0 {
		goto g
	}
	v = n
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(v)
	H = base.I32_rem_u_s(h, int32(10))
	w = 48
	I = H | w
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(I)
	J = base.I32_div_u_s(g, int32(20))
	K = J + w
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b))) = e + -32
	m.StepsLeft = c - 1
	Fn11038(m, l0, 747, b, 3)
	a = m.M
	c = m.StepsLeft
	q = n
	goto a
g:
	v = 76
	goto h
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	i = 0
	j = e + -32
	L = m.G0
	f = L - 16
	m.G0 = f
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == i)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == i)|base.F64_ne(d, base.F64_trunc(d))) == i {
		goto i
	}
	R = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if R&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	S = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 6
	*(*int64)(unsafe.Add(a, _consts[73])) = 94489280506
	T = 101
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[75])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[76])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[77])) = 9
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	m.StepsLeft = c - 1
	Fn10886(m, d, f+4)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(U+V))) = uint8(W)
j:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(X)
	if uint32(g) < 20 {
		goto k
	}
	D = h + 246
l:
	E = 48
	Y = D | E
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(Y)
	Z = base.I32_div_u_s(g, int32(20))
	aa = Z + E
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aa)
	ab = 77
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -37
	m.StepsLeft = c - 1
	Fn11038(m, l0, 751, e+-48, 3)
	a = m.M
	c = m.StepsLeft
	q = i
	goto a
i:
	y = e + -1
	o = base.I32_trunc_sat_f64_s(d)
	if 0 <= o {
		goto m
	}
	N = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(N)
	k = 0 - o
	p = e + -31
n:
	z = y - p
	if z <= 9 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	P = Fn622(m, p, k)
	a = m.M
	c = m.StepsLeft
	C = P
q:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Q)
	goto j
m:
	k = o
	p = j
	goto n
o:
	A = 1
	B = int32(uint32((32-base.I32_clz(k|A))*1233) >> 12)
	O = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[71])))
	if z < B-base.B2i32(uint32(k) < uint32(O))+A {
		C = y
		goto q
	}
	goto p
k:
	D = h
	goto l
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, o, f, g, E, F, G, h, H, I, J, p, K, c, L, q int32
	var r, N, O, s, i, t, P, u, Q, R, S, T, e, v, w, j int32
	var k, l, x, y, z, A, B, n int64
	var d, C float64
	D = m.G0
	o = 16
	f = D - o
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + o
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(k)
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 25536272 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn5044(m, l0, 4227, 4244, f+4)
	a = m.M
	b = m.StepsLeft
	j = J
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
c:
	p = f + 4
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L - 16
	B = *(*int64)(unsafe.Add(a, uint32(q)))
	if B&-4294967296 == -498216206336 {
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
	l = *(*int64)(unsafe.Add(a, uint32(g - -64)))
	if uint64(l) < 18446743528248705024 {
		goto h
	}
	d = base.F64_convert_i32_s(base.I32_wrap_i64(l))
i:
	x = base.I64_reinterpret_f64(d)
	y = x & 9223372036854775807
	z = 9218868437227405312
	h = 0
	if base.B2i32(x == int64(-9223372036854775807-1))|base.B2i32(y == z)|base.B2i32(uint64(z) < uint64(y))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == h)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == h)|base.F64_ne(d, base.F64_trunc(d))) == h {
		goto j
	}
	if base.F64_ne(d, d) != 0 {
		goto k
	}
	C = d
l:
	A = base.I64_reinterpret_f64(C)
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	j = 1
	goto d
h:
	d = base.F64_reinterpret_i64(l)
	goto i
j:
	A = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto m
k:
	C = math.Float64frombits(uint64(0x7ff8000000000000))
	goto l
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
f:
	r = base.I32_wrap_i64(B)
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	n = *(*int64)(unsafe.Add(a, uint32(P-8)))
	if 18446743528248705024 <= uint64(n) {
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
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
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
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
	u = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto r
}
func Fn8074(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, A, B, C, D, E, F, G, H, I, J, K, n, o, L int64
	var N, b, O, p, j, P, Q, q, r, R, s, c, S, e, h, k int32
	var t, u, v, T, U, V, W, X, Y, w, Z, x, l, aa, f, ab int32
	var ac, ad, g, ae, y, af, ag int32
	var z float64
	i = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(O-8)))
	j = *(*int32)(unsafe.Add(a, uint32(p+16)))
	A = *(*int64)(unsafe.Add(a, uint32(p+32)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if B<<32 == -523986010112 {
		goto c
	}
	r = 0
	m.StepsLeft = d - 1
	R = Fn8035(m, l0, q, 8637704, b+48)
	a = m.M
	d = m.StepsLeft
	if R == r {
		y = r
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j & 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(j)>>8) & 15
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j >> (uint(s) % 32)
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	c = b + s
	S = m.G0
	e = S - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h+271820) < 547580 {
		goto a
	}
	if h < 0 {
		goto f
	}
	if h != 275760 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 9 {
		goto g
	}
	if w < 10 {
		goto a
	}
b:
	x = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, x)
	a = m.M
	d = m.StepsLeft
	g = x
d:
	m.G0 = e + 16
	if g != 0 {
		goto h
	}
i:
	y = base.B2i32(g != 0)
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	m.G0 = b + 96
	m.StepsLeft = d
	return y
a:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	f = Fn6851(m, l0, 25540488, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if f == l {
		g = l
		goto d
	}
	F = int64(*(*int32)(unsafe.Add(a, uint32(c)+32)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	H = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	I = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	K = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(ab|(ac<<8|ad<<12)) | -541165879296
	n = F | (J<<36 | K<<42 | I<<30 | H<<20 | G<<10)
	z = base.F64_reinterpret_i64(n)
	if base.F64_ne(z, z) != 0 {
		goto j
	}
	o = n
k:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = o
	L = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = L
	g = f
	goto d
f:
	if h != -271821 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(k == 4)&base.B2i32(t == 19) == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y != 0 {
		goto a
	}
	goto b
l:
	u = 4
	if k == u {
		goto m
	}
	v = base.B2i32(u < k)
n:
	if v != 0 {
		goto a
	}
	goto b
m:
	v = base.B2i32(19 < t)
	goto n
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 14 <= Z {
		goto b
	}
	goto a
j:
	o = 9221120237041090560
	goto k
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ae-16))) = base.I64_extend_i32_u(g) | -498216206336
	goto i
}
func Fn8076(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, j, c, F, s, t, k, l, n, u, G, H, I, v, w, J int32
	var b, K, e, g, o, x, y, z, L, N, O, P, Q, R, A, S int32
	var B, p, T, f, U, V, W, h, X, q, Y, Z int32
	var i, aa, ab, ac, ad, ae, af, C, D, ag int64
	var E float64
	r = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(F-s)))
	k = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k & 255
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k >> 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32(k)>>(uint(s)%32)) & 15
	i = *(*int64)(unsafe.Add(a, uint32(t+24)))
	l = base.I32_wrap_i64(i)
	n = 1023
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l & n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32(l)>>10) & n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32(l)>>20) & n
	u = 63
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.I32_wrap_i64(int64(uint64(i)>>30)) & u
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = base.I32_wrap_i64(int64(uint64(i)>>36)) & u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = base.I32_wrap_i64(int64(uint64(i)>>42)) & 31
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c))) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != 0 {
		goto e
	}
	v = 8637704
f:
	w = j + -48
	m.StepsLeft = d - 1
	J = Fn7778(m, l0, v, w)
	a = m.M
	d = m.StepsLeft
	if J == 0 {
		q = r
		goto c
	}
	b = j + -36
	K = m.G0
	e = K - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(g+271820) < 547580 {
		goto a
	}
	if g < 0 {
		goto g
	}
	if g != 275760 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == 9 {
		goto h
	}
	if A < 10 {
		goto a
	}
b:
	B = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, B)
	a = m.M
	d = m.StepsLeft
	h = B
d:
	m.G0 = e + 16
	if h == 0 {
		q = r
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(X-16))) = base.I64_extend_i32_u(h) | -498216206336
	q = 1
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	m.G0 = c - -64
	m.StepsLeft = d
	return q
e:
	v = H
	goto f
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	f = Fn6851(m, l0, 25540488, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if f == p {
		h = p
		goto d
	}
	aa = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	ab = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	ac = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	ad = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(U|(V<<8|W<<12)) | -541165879296
	C = aa | (ae<<36 | af<<42 | ad<<30 | ac<<20 | ab<<10)
	E = base.F64_reinterpret_i64(C)
	if base.F64_ne(E, E) != 0 {
		goto i
	}
	D = C
j:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = D
	ag = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ag
	h = f
	goto d
g:
	if g != -271821 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(o == 4)&base.B2i32(x == 19) == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 0 {
		goto a
	}
	goto b
k:
	y = 4
	if o == y {
		goto l
	}
	z = base.B2i32(y < o)
m:
	if z != 0 {
		goto a
	}
	goto b
l:
	z = base.B2i32(19 < x)
	goto m
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= S {
		goto b
	}
	goto a
i:
	D = 9221120237041090560
	goto j
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var C, a, i, D, j, e, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, d, f int32
	var g, h int64
	C = m.G0
	a = C - 48
	m.G0 = a
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	if l1 != 0 {
		i = l2 + 16
	} else {
		i = 8637704
	}
	m.StepsLeft = c - 1
	D = Fn8035(m, l0, i, 8637704, a+24)
	b = m.M
	c = m.StepsLeft
	if D == 0 {
		f = 0
	} else {
		h = 0
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
		*(*int64)(unsafe.Add(b, uint32(a))) = h
		if uint32(l1) <= 1 {
			j = 8637704
		} else {
			j = l2 + 24
		}
		m.StepsLeft = c - 1
		e = Fn8035(m, l0, j, 8637704, a)
		b = m.M
		c = m.StepsLeft
		if e == 0 {
			f = e
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(a)+24))
			l = *(*int32)(unsafe.Add(b, uint32(a)))
			if k != l {
				if k < l {
					n = -1
				} else {
					n = 1
				}
				d = n
			} else {
				o = *(*int32)(unsafe.Add(b, uint32(a)+28))
				p = *(*int32)(unsafe.Add(b, uint32(a)+4))
				if o != p {
					if o < p {
						q = -1
					} else {
						q = 1
					}
					d = q
				} else {
					r = *(*int32)(unsafe.Add(b, uint32(a)+32))
					s = *(*int32)(unsafe.Add(b, uint32(a)+8))
					if r != s {
						if r < s {
							t = -1
						} else {
							t = 1
						}
						d = t
					} else {
						u = *(*int32)(unsafe.Add(b, uint32(a)+36))
						v = *(*int32)(unsafe.Add(b, uint32(a)+12))
						if u != v {
							if u < v {
								w = -1
							} else {
								w = 1
							}
							d = w
						} else {
							x = *(*int32)(unsafe.Add(b, uint32(a)+40))
							y = *(*int32)(unsafe.Add(b, uint32(a)+16))
							if x != y {
								if x < y {
									z = -1
								} else {
									z = 1
								}
								d = z
							} else {
								A = *(*int32)(unsafe.Add(b, uint32(a)+44))
								B = *(*int32)(unsafe.Add(b, uint32(a)+20))
								d = base.B2i32(B < A) - base.B2i32(A < B)
							}
						}
					}
				}
			}
			*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(d) | -541165879296
			f = e
		}
	}
	m.G0 = a + 48
	m.StepsLeft = c
	return f
}
func Fn8286(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var al, b, am, F, G, s, an, p, ao, H, I, t, ap, aq, J, K int32
	var ar, as, q, L, at, N, O, au, av, h, u, P, Q, aw, g, R int32
	var i, j, S, T, U, ax, ay, V, v, az, aA, aB, W, X, Y, Z int32
	var aC, aa, aD, aE, aF, r, aG, aH, aI, ab, ac, f, n, d, ad, k int32
	var ae, aJ, aK, af, w, x, y, ag, aL, aM, aN, aO, aP, o, e, ah int32
	var l, ai, aQ, aR, aj, z, A, B, ak, aS, aT, aU, aV, aW, C, aX int32
	var aY int32
	var aZ, D, E int64
	al = m.G0
	b = al - 32
	m.G0 = b
	am = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(am)
	if 0 <= l1 {
		goto l
	}
	F = 45
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	G = l1 >> 31
	s = l1 ^ G - G
	an = base.I32_div_u_s(s, int32(600))
	p = 48
	ao = an + p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ao)
	H = 60
	I = base.I32_div_u_s(s, H)
	t = 10
	ap = base.I32_rem_u_s(I, t)
	aq = ap | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aq)
	J = s - I*H
	K = base.I32_div_u_s(J&255, t)
	ar = K | p
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ar)
	as = J - K*t | p
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(as)
	q = 0
	m.StepsLeft = c - 1
	L = Fn5977(m, l0, b, 6, q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 24
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	if L == q {
		C = q
		goto d
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	au = 25541144
	av = m.G0
	h = av - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P == O {
		goto n
	}
	g = P
o:
	switch g {
	case 0, 9, 10, 11:
		goto p
	case 1:
		goto q
	case 2, 3, 4:
		i = 0
		j = g
		goto a
	case 5, 6, 7:
		goto r
	default:
	case 13, 14, 15:
		goto s
	case 17, 18, 19:
		goto t
	case 21, 22, 23:
		goto u
	case 25, 26, 27:
		R = g
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = 43
	goto m
d:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	m.G0 = b + 32
	m.StepsLeft = c
	return C
v:
	if f == 0 {
		C = q
		goto d
	}
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ | -489626271744
	n = 0
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = D
	if uint64(D) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ad != f {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(k) {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	af = aK + k
	if uint32(af) < uint32(n) {
		goto e
	}
	w = 1
	x = af
x:
	if uint32(n) < uint32(k) {
		goto y
	}
	y = k
z:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = y
	if uint32(w) < uint32(x) {
		goto A
	}
	ag = w
B:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ag - y
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = -523986010112
	o = 1
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = E
	if uint64(E) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if e == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ah != f {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(l) {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aj = aR + l
	if uint32(aj) < uint32(o) {
		goto f
	}
	z = 2
	A = aj
E:
	if uint32(o) < uint32(l) {
		goto F
	}
	B = l
G:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	if uint32(z) < uint32(A) {
		goto H
	}
	ak = z
I:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ak - B
J:
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(l1) | -541165879296
	C = f
	goto d
a:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	if T == S {
		v = S
		goto i
	}
	U = 0
	ax = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if ax == U {
		v = U
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ay&128 != 0 {
		goto K
	}
	V = 1
L:
	v = V
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aA = *(*int32)(unsafe.Add(a, _consts[82]))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	W = Fn5881(m, l0, au, az, aA, i, aB)
	a = m.M
	c = m.StepsLeft
	X = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	if W != 0 {
		goto M
	}
	ab = Y
	ac = X
	f = N
N:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	m.G0 = h + 16
	goto v
r:
	i = 2
	j = g
	goto a
h:
	i = 16
	j = R
	goto a
n:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if 16 < uint32(Q) {
		R = 25
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[28]))))
	g = aw
	goto o
u:
	i = 12
	j = g
	goto a
t:
	i = 8
	j = g
	goto a
q:
	i = 7
	j = g
	goto a
s:
	i = 6
	j = g
	goto a
p:
	i = 4
	j = g
	goto a
K:
	V = 2
	goto L
M:
	Z = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 0 {
		r = Z
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	if aa == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aD == 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aE&16 == 0 {
		r = Z
		goto g
	}
j:
	if u == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = aF & 1
g:
	m.StepsLeft = c - 1
	aG = Fn1633(m, l0, (j+v)&255, r, h+12, u)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = aI
	ac = aH
	f = aG
	goto N
O:
	r = 0
	goto g
P:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto C
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aL != 1 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if aM != 0 {
		goto b
	}
	if ad != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aO) < uint32(aP) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
w:
	ae = 1
	if uint32(ae) < uint32(k) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	w = ae
	x = aJ + k
	goto x
y:
	y = n
	goto z
A:
	ag = x
	goto B
Q:
	m.StepsLeft = c - 1
	aN = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto P
	}
	goto R
S:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto J
f:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aS != 1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if aT != 0 {
		goto c
	}
	if ah != 0 {
		goto T
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aV) < uint32(aW) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
D:
	ai = 2
	if uint32(ai) < uint32(l) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	z = ai
	A = aQ + l
	goto E
F:
	B = o
	goto G
H:
	ak = A
	goto I
T:
	m.StepsLeft = c - 1
	aU = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if aU == 0 {
		goto S
	}
	goto k
	goto k
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aF, c, B, j, C, b, D, E, F, G, H, aG, aH, aI, I, k int32
	var J, K, aJ, aK, aL, L, l, N, aM, aN, aO, aP, O, n, P, Q int32
	var R, S, aQ, aR, aS, T, o, U, V, aT, aU, aV, p, W, aW, aX int32
	var aY, aZ, X, q, Y, Z, aa, ab, a0, a1, a2, ac, r, ad, ae, a3 int32
	var a4, a5, e, af, a6, a7, a8, s, ag, a9, ba, bb, bc, ah, t, g int32
	var u, ai, aj, ak, bd, be, bf, al, bg, am, an, bh, bi, bj, bk, ao int32
	var v, w, h, x, y, z, ap, A, aq, ar, as, bl, bm, bn, at, au int32
	var bo, av, aw, ax, ay, bp, bq, br, bs, f, bt, az, aA, bu, aB, bv int32
	var bw, bx, i, by, aC, aD, aE int32
	aF = m.G0
	c = aF - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25954168
	B = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 77309411329
	j = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | C
	b = c + B
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = base.I32_div_s(D, int32(10))
	F = E + 48
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == C {
		goto e
	}
	aH = F & 255
	*(*uint16)(unsafe.Add(a, uint32(H+G<<1))) = uint16(aH)
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 1
	k = aI + I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	J = D - E*10 + 48
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ == I {
		goto g
	}
	aK = J & 255
	*(*uint16)(unsafe.Add(a, uint32(K+k<<1))) = uint16(aK)
h:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 1
	l = aL + L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == L {
		goto i
	}
	aO = 58
	*(*uint16)(unsafe.Add(a, uint32(N+l<<1))) = uint16(aO)
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = 1
	n = aP + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = base.I32_div_s(P, int32(10))
	R = Q + 48
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == O {
		goto k
	}
	aR = R & 255
	*(*uint16)(unsafe.Add(a, uint32(S+n<<1))) = uint16(aR)
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 1
	o = aS + T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	U = P - Q*10 + 48
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == T {
		goto m
	}
	aU = U & 255
	*(*uint16)(unsafe.Add(a, uint32(V+o<<1))) = uint16(aU)
n:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if l2&255 == 254 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 1 {
		goto o
	}
	aY = 58
	*(*uint16)(unsafe.Add(a, uint32(W+p<<1))) = uint16(aY)
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = 1
	q = aZ + X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = base.I32_div_s(Y, int32(10))
	aa = Z + 48
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == X {
		goto q
	}
	a1 = aa & 255
	*(*uint16)(unsafe.Add(a, uint32(ab+q<<1))) = uint16(a1)
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = 1
	r = a2 + ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ad = Y - Z*10 + 48
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == ac {
		goto s
	}
	a4 = ad & 255
	*(*uint16)(unsafe.Add(a, uint32(ae+r<<1))) = uint16(a4)
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	af = l2 & 255
	if af == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = a6 + (a7*1000 + a8*1000000)
	if af == 255 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh == 1 {
		goto v
	}
	bj = 46
	*(*uint16)(unsafe.Add(a, uint32(an+e<<1))) = uint16(bj)
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = bk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	w = s
	x = 100000000
	z = ao
	A = 0
	v = w
	h = x
	y = z
	ap = A
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aq = base.I32_div_s(v, h)
	ar = aq + 48
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl == 1 {
		goto y
	}
	bm = ar & 255
	*(*uint16)(unsafe.Add(a, uint32(as+y<<1))) = uint16(bm)
z:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = 1
	au = bn + at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	bo = base.I32_div_s(h, int32(10))
	av = ap + at
	aw = 255
	if uint32(av&aw) < uint32(l2&aw) {
		w = v - h*aq
		x = bo
		z = au
		A = av
		v = w
		h = x
		y = z
		ap = A
		goto x
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if ax == ay {
		goto A
	}
	if 1073741823 <= uint32(ax-ay) {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bv == 1 {
		goto C
	}
	m.StepsLeft = d - 1
	bx = Fn5138(m, c+8, aB, 0)
	a = m.M
	d = m.StepsLeft
	i = bx
c:
	by = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch by - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	m.G0 = c + 128
	m.StepsLeft = d
	return i
e:
	*(*uint8)(unsafe.Add(a, uint32(G+H))) = uint8(F)
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(k+K))) = uint8(J)
	goto h
i:
	aN = 58
	*(*uint8)(unsafe.Add(a, uint32(l+N))) = uint8(aN)
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(n+S))) = uint8(R)
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(o+V))) = uint8(U)
	goto n
o:
	aX = 58
	*(*uint8)(unsafe.Add(a, uint32(p+W))) = uint8(aX)
	goto p
q:
	*(*uint8)(unsafe.Add(a, uint32(q+ab))) = uint8(aa)
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(r+ae))) = uint8(ad)
	goto t
u:
	if s == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 1 {
		goto F
	}
	bb = 46
	*(*uint16)(unsafe.Add(a, uint32(ag+e<<1))) = uint16(bb)
G:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = bc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	t = s
	g = 100000000
	u = ah
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ai = base.I32_div_s(t, g)
	aj = ai + 48
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 1 {
		goto I
	}
	be = aj & 255
	*(*uint16)(unsafe.Add(a, uint32(ak+u<<1))) = uint16(be)
J:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = bf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	bg = base.I32_div_s(g, int32(10))
	am = t - g*ai
	if am != 0 {
		t = am
		g = bg
		u = al
		goto H
	}
	goto a
F:
	ba = 46
	*(*uint8)(unsafe.Add(a, uint32(ag+e))) = uint8(ba)
	goto G
I:
	*(*uint8)(unsafe.Add(a, uint32(u+ak))) = uint8(aj)
	goto J
v:
	bi = 46
	*(*uint8)(unsafe.Add(a, uint32(e+an))) = uint8(bi)
	goto w
y:
	*(*uint8)(unsafe.Add(a, uint32(y+as))) = uint8(ar)
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+448))
	i = bs
	goto c
B:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+160))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = bt + az
	aA = 0
	m.StepsLeft = d - 1
	Fn11038(m, f, 129, aA, az)
	a = m.M
	d = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = bu - 1
	i = aA
	goto c
C:
	m.StepsLeft = d - 1
	bw = Fn5137(m, c+8, aB, 0)
	a = m.M
	d = m.StepsLeft
	i = bw
	goto c
d:
	m.StepsLeft = d - 1
	Fn1062(m, aE)
	a = m.M
	d = m.StepsLeft
	goto b
E:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aD == j {
		goto b
	}
	aE = aD
	goto d
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC != j {
		aE = aC
		goto d
	}
	goto b
	goto b
}
func Fn8324(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, k, e, l, f, n, g, o, h, p, i, q, j, r, a int32
	b = 0
	if l0 != 7 {
		a = b
	} else {
		d = int32(*(*uint16)(unsafe.Add(c, uint32(l1))))
		if uint32((d-65)&65535) < 26 {
			k = d + 32
		} else {
			k = d
		}
		if base.B2i32(128 <= uint32(d))|base.B2i32(k&255 != 105) != 0 {
			a = b
		} else {
			e = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+2)))
			if uint32((e-65)&65535) < 26 {
				l = e + 32
			} else {
				l = e
			}
			if base.B2i32(127 < uint32(e))|base.B2i32(l&255 != 115) != 0 {
				a = b
			} else {
				f = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+4)))
				if uint32((f-65)&65535) < 26 {
					n = f + 32
				} else {
					n = f
				}
				if base.B2i32(127 < uint32(f))|base.B2i32(n&255 != 111) != 0 {
					a = b
				} else {
					g = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+6)))
					if uint32((g-65)&65535) < 26 {
						o = g + 32
					} else {
						o = g
					}
					if base.B2i32(127 < uint32(g))|base.B2i32(o&255 != 56) != 0 {
						a = b
					} else {
						h = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+8)))
						if uint32((h-65)&65535) < 26 {
							p = h + 32
						} else {
							p = h
						}
						if base.B2i32(127 < uint32(h))|base.B2i32(p&255 != 54) != 0 {
							a = b
						} else {
							i = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+10)))
							if uint32((i-65)&65535) < 26 {
								q = i + 32
							} else {
								q = i
							}
							if base.B2i32(127 < uint32(i))|base.B2i32(q&255 != 48) != 0 {
								a = b
							} else {
								j = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+12)))
								if 127 < uint32(j) {
									a = b
								} else {
									if uint32((j-65)&65535) < 26 {
										r = j + 32
									} else {
										r = j
									}
									a = base.B2i32(r&255 == 49)
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, x, b, y, p, q, z, r, A, s, e, g, c, t, f, u int32
	var B, C, v, i, j, k, w, D, E, F, G, H, I, l, J, K int32
	var h, L, N, O, n int64
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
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
	m.StepsLeft = d - 1
	z = Fn8327(m, l0, p, q, b+24)
	a = m.M
	d = m.StepsLeft
	if z == 0 {
		l = o
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	s = b - -64
	m.StepsLeft = d - 1
	e = Fn6851(m, l0, 25542440, 8637760, s)
	a = m.M
	d = m.StepsLeft
	if e == r {
		l = o
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(e+16))) = base.F64_convert_i64_s(L)
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = N | -541165879296
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O | -498216206336
	g = 2
	n = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = n
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if t != e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(g) < uint32(f) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+196))
	v = C + f
	if uint32(v) < uint32(g) {
		goto b
	}
	i = 3
	j = v
j:
	if uint32(g) < uint32(f) {
		goto k
	}
	k = f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k
	if uint32(i) < uint32(j) {
		goto m
	}
	w = i
n:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w - k
o:
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+48)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(I) | -539018395648
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
	l = 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = b + 80
	m.StepsLeft = d
	return l
e:
	p = l2 + 16
	goto f
g:
	q = 8637704
	goto h
p:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto o
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if D != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if E != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	G = *(*int32)(unsafe.Add(a, uint32(c)+172))
	H = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(G) < uint32(H) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, c, 21)
	a = m.M
	d = m.StepsLeft
	goto a
i:
	u = 3
	if uint32(u) < uint32(f) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+196))
	i = u
	j = B + f
	goto j
k:
	k = g
	goto l
m:
	w = j
	goto n
q:
	m.StepsLeft = d - 1
	F = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if F == 0 {
		goto p
	}
	goto d
	goto d
}
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, d, f, e, c, g, h, i, u, v, p, q, j, k, l int32
	var w, x, r, s, n int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < t {
		n = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= d {
		n = 1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = f + 1
	if l2 != 0 {
		goto h
	}
	c = l1 + d
i:
	if base.B2i32(c <= l1)|base.B2i32(c <= 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	if f < 0 {
		goto c
	}
	if e < d {
		goto j
	}
	h = d
k:
	if h < c {
		goto l
	}
	i = c
m:
	if i == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, g, u, i)
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
d:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return n
b:
	if l1 <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, l1)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto e
	}
	if f < 0 {
		goto f
	}
	if e < d {
		goto n
	}
	k = d
o:
	if k < l1 {
		goto p
	}
	l = l1
q:
	if l == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, j, w, l)
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
g:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return s
h:
	c = l2
	goto i
j:
	h = e
	goto k
l:
	i = h
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	n = 0
	goto a
n:
	k = e
	goto o
p:
	l = k
	goto q
}
func Fn8523(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, e, E, r, g, s, f, t, u, F, G, d, H, v, h int32
	var i, w, j, k, x, y, z, l, n, A, o, p, B, C, D, I int32
	var J int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if q != 0 {
			e = q
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				E = *(*int32)(unsafe.Add(b, uint32(e)+64))
				*(*int32)(unsafe.Add(b, uint32(e)+64)) = E - 1
				r = *(*int32)(unsafe.Add(b, uint32(e)+8))
				if r != 0 {
					e = r
					continue
				}
				break
				break
			}
		} else {
		}
		g = *(*int32)(unsafe.Add(b, uint32(c)+8))
		s = 0
		if base.B2i32(g == s)|base.B2i32(g == 25542640) == s {
			m.StepsLeft = a - 1
			Fn1062(m, g)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(c)+16))
		t = 0
		if base.B2i32(f == 25542640)|base.B2i32(f == t)|base.B2i32(f == c+20) == t {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		u = 0
		*(*int32)(unsafe.Add(b, uint32(c)+84)) = u
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
		F = *(*int32)(unsafe.Add(b, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(F != 19700503) != 0 {
		} else {
			G = *(*int32)(unsafe.Add(b, uint32(c)+100))
			if G != 19641227 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
	} else {
		H = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
		if H == 0 {
		} else {
			v = *(*int32)(unsafe.Add(b, uint32(d)))
			if v == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, v)
				b = m.M
				a = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if h == 0 {
	} else {
		i = h - 4
		w = *(*int32)(unsafe.Add(b, uint32(i)))
		if w != 0 {
			j = w * 28
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = *(*int32)(unsafe.Add(b, uint32(j+(h-16))))
				x = 0
				if base.B2i32(k == x)|base.B2i32(k == 25542640) == x {
					m.StepsLeft = a - 1
					Fn1062(m, k)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				y = j - 28
				if y != 0 {
					j = y
					continue
				}
				break
				break
			}
		} else {
		}
		if i == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, i)
			b = m.M
			a = m.StepsLeft
		}
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if z != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, z)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+280))
	if l == 0 {
	} else {
		n = l - 4
		A = *(*int32)(unsafe.Add(b, uint32(n)))
		if A != 0 {
			o = A * 28
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = *(*int32)(unsafe.Add(b, uint32(o+(l-16))))
				B = 0
				if base.B2i32(p == B)|base.B2i32(p == 25542640) == B {
					m.StepsLeft = a - 1
					Fn1062(m, p)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				C = o - 28
				if C != 0 {
					o = C
					continue
				}
				break
				break
			}
		} else {
		}
		if n == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, n)
			b = m.M
			a = m.StepsLeft
		}
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if D != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, D)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8591(m, I)
	b = m.M
	a = m.StepsLeft
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8591(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l0
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var h, i, j, f, b, l, d, k, g, c, n, e, o, p, q, r int32
	h = l0
	i = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = h
	f = 256
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(s, uint32(j))))
	switch b - 32 {
	case 0, 13:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g
	default:
	}
	if b == 95 {
		goto a
	}
g:
	if 4 < uint32((b-9)&255) {
		goto h
	}
a:
	j = j + 1
	f = f + 256
	goto f
i:
	m.StepsLeft = a
	return r
h:
	if uint32((b-65)&255) < 26 {
		goto j
	}
	l = b
k:
	if b != 0 {
		goto l
	}
	d = f
m:
	k = i
	g = 256
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(s, uint32(k))))
	switch c - 32 {
	case 0, 13:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto o
	default:
	}
	if c == 95 {
		goto b
	}
o:
	if 4 < uint32((c-9)&255) {
		goto p
	}
b:
	k = k + 1
	g = g + 256
	goto n
j:
	l = b | 32
	goto k
l:
	d = l + f
	goto m
p:
	if uint32((c-65)&255) < 26 {
		goto q
	}
	n = c
r:
	if c != 0 {
		goto s
	}
	e = g
t:
	if (e|d)&255 == 0 {
		goto u
	}
	if e != d {
		goto v
	}
c:
	q = 8
	h = h + d>>(uint(q)%32)
	i = i + e>>(uint(q)%32)
	goto e
d:
	goto i
q:
	n = c | 32
	goto r
s:
	e = n + g
	goto t
u:
	r = 0
	goto d
v:
	o = 255
	p = d&o - e&o
	if p != 0 {
		r = p
		goto d
	}
	goto c
	goto c
}
func Fn8649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, v, d, n, o, g, p, q, w, x, r, y, e, f, s int32
	var t, h, i, z, u, A, j int32
	var k int64
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == v {
		goto e
	}
f:
	m.StepsLeft = b - 1
	e = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(k) < 4294967296 {
		goto a
	}
	f = base.I32_wrap_i64(int64(uint64(k) >> 32))
	s = f + 1
	if s == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h == 0 {
		goto a
	}
	i = h
h:
	if f != 0 {
		goto i
	}
j:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(i+f))) = uint8(z)
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+u<<2))) = e
	j = e
b:
	m.StepsLeft = b
	return j
e:
	if c == 8 {
		goto k
	}
	d = c << 1
l:
	if d <= 0 {
		j = l
		goto b
	}
	n = d << 2
	if n == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		j = l
		goto b
	}
	g = o
n:
	if c <= 0 {
		goto c
	}
	if uint32(c) < uint32(d) {
		goto o
	}
	p = d
p:
	q = p << 2
	if q == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, g, w, q)
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if x == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
d:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto f
k:
	d = 32
	goto l
m:
	g = 25542640
	goto n
o:
	p = c
	goto p
g:
	t = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	i = t
	goto h
i:
	base.MemoryCopy(m, i, base.I32_wrap_i64(k), f)
	goto j
}
func Fn8795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, t, u, v, w, k, H, l, c, x, y, z, I, h int32
	var A, B, i, J, n, f, C, o, K, D, E, p, q, r, L, s int32
	var F, N, G, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == e {
		goto b
	}
	j = 0
	if base.B2i32(d == j)|base.B2i32(e == j) != 0 {
		g = j
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	u = 1
	v = t & u
	w = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	if w&u != 0 {
		g = v
		goto a
	}
	if v != 0 {
		goto c
	}
	k = 0
	H = *(*int32)(unsafe.Add(b, uint32(e)+8))
	l = base.I32_extend16_s(w)
	if l < k {
		goto d
	}
	c = l >> 5
e:
	x = c & (c >> 31)
	y = c - x
	if c < y {
		goto f
	}
	z = y
g:
	I = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if l&2 != 0 {
		goto h
	}
	h = I
i:
	if h != 0 {
		goto j
	}
	A = 0
k:
	B = 0
	if B <= c {
		goto l
	}
	i = B
m:
	J = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = base.I32_extend16_s(t)
	if n < 0 {
		goto n
	}
	f = n >> 5
o:
	C = 0
	if C < f {
		goto p
	}
	o = C
q:
	K = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if n&2 != 0 {
		goto r
	}
	D = K
s:
	E = f>>31&f<<1 + D
	if h != 0 {
		goto t
	}
	p = 0
u:
	q = h + p<<1
	if E != q {
		goto v
	}
	if i < 0 {
		goto w
	}
	G = i
x:
	if G != o {
		g = k
		goto a
	}
b:
	g = 1
a:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
d:
	c = H
	goto e
f:
	z = c
	goto g
h:
	h = e + 6
	goto i
j:
	A = z
	goto k
l:
	i = A
	goto m
n:
	f = J
	goto o
p:
	o = f
	goto q
r:
	D = d + 6
	goto s
t:
	p = x
	goto u
v:
	r = 0
	m.StepsLeft = a - 1
	L = Fn8901(m, E, o, q, i, 65536, r, r)
	b = m.M
	a = m.StepsLeft
	if L == r {
		goto b
	}
	g = k
	goto a
w:
	s = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = s + 2
	N = int32(*(*uint16)(unsafe.Add(b, uint32(s+(q+p<<1)))))
	if N != 0 {
		s = F
		goto y
	}
	G = (F - 2) >> 1
	goto x
}
func Fn8885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, C, l, b, D, E, n, o, p, q, F, G, r, s, t, u int32
	var v, H, I, w, x, y, j, k, z, c, d, e, f, g, h int32
	var A, B int64
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < C {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l & 268435455
	switch int32(uint32(l)>>28) - 2 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
b:
	c = 0
	d = c
	e = c
	f = c
	g = c
	h = i
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = 2
	x = I + b<<(uint(w)%32)
	y = x + w
	j = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	k = 1
	z = 0
	d = z
	e = j
	f = y
	g = z
	h = y + j<<(uint(k)%32) + (j^-1)&k<<(uint(k)%32)
	goto a
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = 2
	s = G + b<<(uint(r)%32)
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = 0
	d = t
	e = u
	f = v
	g = v
	h = t + u<<(uint(r)%32)
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = 1
	o = E + b<<(uint(n)%32)
	p = o + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	d = 0
	e = q
	f = p
	g = p + q<<(uint(n)%32)
	h = i
	goto a
d:
	if b != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn8899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, v, b, n, o, h, p, f, q, c, r, s, i int32
	var t, g, u, d int32
	e = l1
	if e < 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= v {
		c = l
		goto b
	}
	b = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= n {
		goto f
	}
	o = 1
	h = b - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<(uint(o)%32)))))
	if base.B2i32(f&64512 != 56320)|base.B2i32(h <= n) != 0 {
		d = f
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+b<<1-4))))
	if q&64512 != 55296 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 2
	return f + q<<10 - 56613888
a:
	return d
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r <= c {
		goto g
	}
	s = 1
	i = c + s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(t+c<<(uint(s)%32)))))
	if base.B2i32(i == r)|base.B2i32(g&64512 != 55296) != 0 {
		d = g
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1))))
	if u&64512 != 56320 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 2
	d = g<<10 + u - 56613888
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	b = j
	goto e
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	c = k
	goto b
f:
	return -1
g:
	return -1
}
func Fn8936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, c, f, E, h, i, F, p, G, H, q, I, J, j, k int32
	var K, r, L, l, d, g, s, N, t, u, n, v, O, w, x, P int32
	var y, z, Q, A, B, C, e int32
	o = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto d
	}
	if f <= 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = J
	k = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == K {
		l = f
		d = k
		goto c
	}
	r = k + 1
	if f != r {
		j = j + 4
		k = r
		goto e
	}
b:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	g = 1
	if l <= d {
		e = g
		goto a
	}
	s = d << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s+N)))
	u = l - 1
	if uint32(d) < uint32(u) {
		goto f
	}
	B = u
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	if t == 0 {
		e = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = L
	d = i
	goto c
d:
	if f <= 0 {
		goto b
	}
	h = 0
	i = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(F+h)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto h
	}
	q = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < I {
		h = h + 4
		i = q
		goto i
	}
	goto b
f:
	n = s
	v = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = O + n
	x = 4
	P = *(*int32)(unsafe.Add(a, uint32(w+x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	y = 1
	z = v + y
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = Q - y
	if z < A {
		n = n + x
		v = z
		goto j
	}
	B = A
	goto g
}
func Fn8981(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, c, o, d, p, q, r, k, s, t, u, v, g, w, x int32
	var h, y, z, i, A, B, j, C, D, f int32
	var l int64
	var E float64
	e = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < o {
		f = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn899(m, d, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn899(m, d, 25906504, 25903152, 0)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn899(m, d, 25906504, 25894152, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = b - 1
	s = Fn899(m, d, 25906504, 25910016, k)
	a = m.M
	b = m.StepsLeft
	if s == k {
		goto c
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, l1, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l2))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25908952
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto g
	}
h:
	f = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	f = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25908952
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto k
	}
l:
	f = e
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto l
e:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, G, r, H, I, J, K, L, N, O, s, t, u, f int32
	var P, i, j, Q, v, R, w, S, x, y, k, l, n, z, A, B int32
	var o, C, p, T, U, V, W, X, h, d, Y, D, Z, E, aa, F int32
	var g int32
	_ = O
	e = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < G {
		g = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if r != -1 {
		goto d
	}
e:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if s&1 != 0 {
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = base.I32_extend16_s(u)
	if u&1 != 0 {
		h = f
		d = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = base.I32_extend16_s(s)
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 0 {
		goto i
	}
	v = f >> 5
j:
	if j != v {
		h = f
		d = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i&2 != 0 {
		goto k
	}
	w = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f&2 != 0 {
		goto m
	}
	x = S
n:
	y = j << 1
	k = 0
	if y == k {
		p = k
		goto c
	}
	l = w
	n = x
	z = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A == B {
		goto p
	}
	p = A - B
c:
	if p != 0 {
		h = f
		d = e
		goto b
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l2, T)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = X
	d = W
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if h&4 == 0 {
		g = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Y - 4
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	E = Z - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		g = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = aa - 4
	if F == 25542640 {
		g = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	g = d
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if J != r {
		g = e
		goto a
	}
	goto e
f:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t&1 != 0 {
		goto q
	}
	h = t
	d = e
	goto b
g:
	j = P
	goto h
i:
	v = Q
	goto j
k:
	w = l0 + 82
	goto l
m:
	x = q + -58
	goto n
p:
	o = 1
	C = z - o
	if C != 0 {
		l = l + o
		n = n + o
		z = C
		goto o
	}
	p = k
	goto c
}
func Fn9096(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, d, s, e, t, u, f, v, g, w, h, x, y int32
	var i, z, j, A, k, B, C, l, D, n, E, o int32
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863560
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		c = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		d = r - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+216))
			e = s - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		f = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		g = v - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			h = w - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		i = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		j = z - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			k = A - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862600
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		n = D - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			o = E - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, x, L, g, y, N, i, j, O, c, k, z, l, A, P, Q int32
	var B, R, h, C, S, n, o, T, d, p, D, q, E, U, r, F int32
	var s, V, e, t, G, u, H, W, X, f, v, I, w, J, Y int32
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	x = l0 + 4
	L = m.G0
	g = L - 32
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
		m.StepsLeft = b - 1
		N = Fn8475(m, g+28)
		a = m.M
		b = m.StepsLeft
		i = N
	} else {
		i = y
	}
	if x == i {
	} else {
		j = l0 + 8
		O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		if O != 2 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(x)+28))
			if c == 0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(c)+8))
				z = 0
				if base.B2i32(k == z)|base.B2i32(k == 25542640) == z {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				l = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = 0
				if base.B2i32(l == A)|base.B2i32(l == 25542640) == A {
					m.StepsLeft = b - 1
					Fn1062(m, l)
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
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
		m.StepsLeft = b - 1
		Fn8478(m, j, i+4)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = g + 32
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	B = l0 + 40
	R = m.G0
	h = R - 32
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
		m.StepsLeft = b - 1
		S = Fn8475(m, h+28)
		a = m.M
		b = m.StepsLeft
		n = S
	} else {
		n = C
	}
	if B == n {
	} else {
		o = l0 + 44
		T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		if T != 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(B)+28))
			if d == 0 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(d)+8))
				D = 0
				if base.B2i32(p == D)|base.B2i32(p == 25542640) == D {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				q = *(*int32)(unsafe.Add(a, uint32(d)+4))
				E = 0
				if base.B2i32(q == E)|base.B2i32(q == 25542640) == E {
					m.StepsLeft = b - 1
					Fn1062(m, q)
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
		U = 0
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(U)
		m.StepsLeft = b - 1
		Fn8478(m, o, n+4)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = h + 32
	if l0 != l1 {
		r = l0 + 44
		F = 8
		s = l0 + F
		V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		if V != 2 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			if e == 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(e)+8))
				G = 0
				if base.B2i32(t == G)|base.B2i32(t == 25542640) == G {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				u = *(*int32)(unsafe.Add(a, uint32(e)+4))
				H = 0
				if base.B2i32(u == H)|base.B2i32(u == 25542640) == H {
					m.StepsLeft = b - 1
					Fn1062(m, u)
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
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(W)
		m.StepsLeft = b - 1
		Fn8478(m, s, l1+F)
		a = m.M
		b = m.StepsLeft
		X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		if X != 2 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			if f == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f)+8))
				I = 0
				if base.B2i32(v == I)|base.B2i32(v == 25542640) == I {
					m.StepsLeft = b - 1
					Fn1062(m, v)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				w = *(*int32)(unsafe.Add(a, uint32(f)+4))
				J = 0
				if base.B2i32(w == J)|base.B2i32(w == 25542640) == J {
					m.StepsLeft = b - 1
					Fn1062(m, w)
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
		}
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Y)
		m.StepsLeft = b - 1
		Fn8478(m, r, l1+44)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, i, d, s, b, t, u, e, v, w, x, j, k, y, g, z int32
	var A int32
	var l, n, o, B, C, D int64
	var p, f, q, h float64
	_ = v
	r = m.G0
	i = 16
	d = r - i
	m.G0 = d
	m.StepsLeft = c - 1
	s = Fn10589(m, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	b = Fn8957(m, l0, s, l1, l2)
	a = m.M
	c = m.StepsLeft
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 25873188
	u = m.G0
	e = u - i
	m.G0 = e
	if d != 0 {
		goto c
	}
d:
	m.G0 = e + 16
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = base.I64_div_s(B, int64(1000))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto a
	}
	p = float64(1.838821689216e+17)
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.F64_convert_i64_s(C + D*1000)
	if base.F64_gt(f, p) != 0 {
		goto e
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(f, q) != 0 {
		goto f
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	g = y
	h = f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	z = g&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(z)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(A)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = c - 1
	v = Fn918(m, 0, 1000, e+8)
	a = m.M
	c = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(e)+8))
	n = 1000000000
	o = base.I64_div_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	w = base.I32_div_u_s(base.I32_wrap_i64(l-o*n), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(w)
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if j&16 != 0 {
		g = j
		h = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if k&16 != 0 {
		g = k
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, e, u, v, w, h, x, y, z, n, A, o, B, i, d, C int32
	var b, D, p, E, f, F, g, q, G, H, I, j, J, K, L, N int32
	var O, P, Q, r, R int32
	var k, S, l, s int64
	t = m.G0
	e = t - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		goto a
	}
	if l0 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 1313231360 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w != 1178881536 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+348)) = 0
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+304)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+156)) = h
	*(*uint8)(unsafe.Add(a, uint32(l3)+328)) = uint8(h)
	x = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	y = base.I32_div_s(x, int32(2))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if z != 0 {
		goto i
	}
	n = 20
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+368)))
	if A == 1 {
		goto k
	}
l:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+356)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+344)) = i
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+336)) = k
	*(*uint8)(unsafe.Add(a, uint32(l3)+329)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l3)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+360)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	d = l3 + 312
	C = m.G0
	b = C - 112
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if D == 1 {
		goto m
	}
n:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 3
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	m.StepsLeft = c - 1
	Fn9893(m, b+24, b+8, l4)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < F {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	if q < 0 {
		goto o
	}
	j = q
p:
	if j&48 != 0 {
		goto q
	}
	if j&64 != 0 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if O == 0 {
		goto s
	}
c:
	m.StepsLeft = c - 1
	Fn9523(m, d, b+24)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, d)
	a = m.M
	c = m.StepsLeft
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if Q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = b + 112
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < R {
		goto a
	}
	m.StepsLeft = c - 1
	Fn9548(m, l0+8, l3+24, l4)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
i:
	n = y
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+360))
	if o != 25542640 {
		goto t
	}
u:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+368)) = uint8(B)
	goto l
t:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto u
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if p != 25542640 {
		goto v
	}
w:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(E)
	goto n
v:
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	goto w
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	H = G | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	j = I
	goto p
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	K = J | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	goto b
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	N = L | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 1 {
		goto b
	}
	goto c
	goto c
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, y, b, g, n, z, A, B, C, d, o, j, p, q, D, E int32
	var r, s, h, k, t, u, l, v, i, F, w, x, e int32
	var G int64
	f = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == -1 {
		e = f
		goto a
	}
	if 14 <= uint32(g) {
		goto d
	}
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = G
	m.StepsLeft = c - 1
	z = Fn9495(m, l0, b, 0)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto e
	}
	if g != 1 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != 0 {
		e = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if o <= 0 {
		i = d
		goto b
	}
	j = o + d
	p = d + 1
	if p < j {
		goto f
	}
	q = p
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E != 0 {
		goto h
	}
	r = l0 + 88
i:
	s = 0
	h = d
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h+r))))
	switch k - 32 {
	case 0, 6:
		l = 1
		goto c
	default:
	}
	t = base.B2i32(k == 34)
	if k == 34 {
		l = t
		goto c
	}
	u = 1
	if (s^u)&u == 0 {
		i = h
		goto b
	}
	l = t
c:
	v = h + 1
	if v < j {
		s = l
		h = v
		goto j
	}
	i = q
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i - d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = i - F
	x = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w
	e = x
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = f
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = B
	x = 1
	goto k
f:
	q = j
	goto g
h:
	r = D
	goto i
}
func Fn9500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, e, z, A, B, C, k, D, l, E, d, F, n int32
	var f, g, h, i, G, H, o, I, j, p, J, q, K, r, L, N int32
	var s, t, u, v int32
	w = l5
	c = l4 - l3
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < x {
		d = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = y - c
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = z + c
	d = e
a:
	if c <= 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < F {
		goto c
	}
	n = 1
	f = l3 << (uint(n) % 32)
	g = l3
	h = d << (uint(n) % 32)
	i = d
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 0 {
		goto e
	}
	o = l0 + 4
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if j < 0 {
		goto g
	}
	p = j >> 5
h:
	if uint32(g) < uint32(p) {
		goto i
	}
	r = 65535
j:
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(r)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N != 0 {
		goto k
	}
	s = l0 + 84
l:
	*(*uint8)(unsafe.Add(a, uint32(s+i))) = uint8(w)
	t = 2
	u = 1
	v = g + u
	if l4 != v {
		f = f + t
		g = v
		h = h + t
		i = i + u
		goto d
	}
c:
	m.StepsLeft = b
	return c
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 0 {
		goto n
	}
	k = 40
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = D + l1
	if !(k-l < c) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + c
		d = l
		goto a
	}
m:
	m.StepsLeft = b - 1
	E = Fn9499(m, l0, l1, c, l6)
	a = m.M
	b = m.StepsLeft
	d = E
	goto a
n:
	k = B
	goto o
e:
	o = G
	goto f
g:
	p = I
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto p
	}
	q = J
q:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q+f))))
	r = K
	goto j
p:
	q = l2 + 6
	goto q
k:
	s = L
	goto l
}
func Fn9535(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, c, ch, ci, W, aE, h, aF, aG, X, cj, Y, aH, aI, Z, aJ int32
	var aK, aL, aM, aN, ck, aa, cl, aO, aP, aQ, aR, cm, v, cn, co, E int32
	var o, ab, ac, ad, aS, aT, cp, cq, aU, cr, aV, aW, cs, ct, aX, w int32
	var F, aY, cu, aZ, cv, a0, a1, a2, a3, cw, cx, G, cy, ae, H, a4 int32
	var a5, a6, a7, cz, cA, cB, cC, a8, af, cD, a9, cE, cF, ba, cG, ag int32
	var bb, e, cH, bc, I, cI, cJ, x, bd, ah, ai, be, bf, aj, bg, y int32
	var ak, cK, cL, bh, cM, cN, cO, cP, bi, bj, al, cQ, cR, cS, cT, cU int32
	var bk, bl float64
	var cV, J, z, bm, cW, K, bn, bo, bp, am, bq, br, an, L, bs, ao int64
	var ap, bt, bu, bv, k, r, d, aq, bw, bx, p, by, bz, bA, bB, bC int64
	var ar, as, bD, s, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, N, at int64
	var bO, bP, bQ, bR, au, bS, bT, bU, bV, av, O, aw, bW, A, i, bX int64
	var B, bY, P, bZ, ax, b0, Q, l, f, b1, R, C, S, T, D, b2 int64
	var j, b3, t, q, b4, g, b5, U, ay, az, aA, b6, b7, b8, n, b9 int64
	var cX, u, ca, cb, V, cc, cY, cd, cZ, aB, aC, ce, aD, c0, cf int64
	_, _ = cj, cr
	cg = m.G0
	c = cg - 80
	m.G0 = c
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ch != 0 {
		goto g
	}
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bk = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_ne(bk, float64(0)) != 0 {
		goto i
	}
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a9
	cE = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
d:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cF == 1 {
		goto j
	}
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
	bb = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e <= 16 {
		goto l
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cI == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e <= x {
		goto n
	}
	bd = e << 1
	m.StepsLeft = b - 1
	ah = Fn1061(m, bd)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto o
	}
p:
	be = e - x
	if be != 0 {
		goto q
	}
r:
	if ai != 25542640 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ah
	bf = bd
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bf
n:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aj)
	bg = bb + e
	y = 0
	ak = bg - aj
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bh = 48
	cM = cL - bh
	*(*uint8)(unsafe.Add(a, uint32(cK+y))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bg+(y^-2)))))
	cP = cO - bh
	*(*uint8)(unsafe.Add(a, uint32(cN+y+1))) = uint8(cP)
	bi = 2
	bj = ak - bi
	al = y + bi
	if e&2147483646 != al {
		y = al
		ak = bj
		goto v
	}
	if e&aj == 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cS = cR - 48
	*(*uint8)(unsafe.Add(a, uint32(cQ+al))) = uint8(cS)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cH - e
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cU + ci
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 18
	W = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	cV = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cV
	bl = base.F64_abs(bk)
	aE = c + 16
	h = c + 28
	aF = c + 24
	J = base.I64_reinterpret_f64(bl)
	z = J & 4503599627370495
	bm = z | 4503599627370496
	aG = base.I32_wrap_i64(int64(uint64(J)>>52))&2047 - 1075
	cW = *(*int64)(unsafe.Add(a, uint32(aE)))
	K = J & 9218868437227405312
	if K == 0 {
		goto w
	}
	X = aG
	bo = bm
x:
	bp = bo << 11
	cj = base.B2i32(K == 0)
	if K == 0 {
		goto y
	}
	am = bm
z:
	bq = 1
	br = am << (uint(bq) % 64)
	if K == 0 {
		goto A
	}
	Y = aG
B:
	aH = Y - 1
	aI = aH
	an = br | bq
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aI - 10
	L = an << 10
	if uint64(an) < 17592186044416 {
		aI = Z
		an = L
		goto C
	}
	if 0 <= L {
		goto D
	}
	aL = Z
	ap = L
E:
	bt = 0
	aM = base.B2i32(z == bt) & base.B2i32(J&9214364837600034816 != bt)
	if aM != 0 {
		goto F
	}
	bu = br
G:
	if aM != 0 {
		goto H
	}
	aN = aH
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	ck = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-X), float64(0.30102999566398114))))+347, int32(8))
	aa = ck << 4
	bv = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	k = 4294967295
	r = bv & k
	d = 32
	aq = int64(uint64(ap) >> (uint(d) % 64))
	bw = r * aq
	bx = int64(uint64(bw) >> (uint(d) % 64))
	p = int64(uint64(bv) >> (uint(d) % 64))
	by = ap & k
	bz = p * by
	bA = int64(uint64(bz) >> (uint(d) % 64))
	bB = bx + bA
	bC = p * aq
	ar = 2147483648
	as = int64(uint64(bw&k+int64(uint64(by*r)>>(uint(d)%64))+bz&k+ar) >> (uint(d) % 64))
	bD = bB + bC + as
	s = 1
	bE = (bu - s) << (uint(base.I64_extend_i32_u(aN-aL)) % 64)
	bF = int64(uint64(bE) >> (uint(d) % 64))
	bG = r * bF
	bH = bE & k
	bI = p * bH
	bJ = int64(uint64(bG)>>(uint(d)%64)) + int64(uint64(bI)>>(uint(d)%64))
	bK = bF * p
	bL = int64(uint64(bG&k+int64(uint64(bH*r)>>(uint(d)%64))+bI&k+ar) >> (uint(d) % 64))
	bM = bD - (bJ + bK + bL)
	bN = 2
	N = bM + bN
	at = bD + s
	bO = 4294965248
	bP = bp & bO
	bQ = p * bP
	bR = int64(uint64(bQ) >> (uint(d) % 64))
	au = int64(uint64(bp) >> (uint(d) % 64))
	bS = r * au
	bT = int64(uint64(bS) >> (uint(d) % 64))
	bU = au * p
	bV = int64(uint64(bQ&bO+int64(uint64(bP*r)>>(uint(d)%64))+bS&k+ar) >> (uint(d) % 64))
	av = at - (bR + (bT + bU) + bV)
	O = av + s
	aw = av - s
	bW = bT + bR + bV
	cl = int32(*(*int16)(unsafe.Add(a, uint32(aa)+uint32(_consts[85]))))
	aO = X + cl
	A = base.I64_extend_i32_u(-53 - aO)
	i = s << (uint(A) % 64)
	bX = i - s
	B = at & bX
	aP = (aO*1233 + 145494) >> 12
	aQ = aP + 1
	aR = base.I32_wrap_i64(int64(uint64(at) >> (uint(A) % 64)))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[86])))
	if uint32(aR) < uint32(cm) {
		goto J
	}
	v = aQ
K:
	cn = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[86])))
	co = int32(*(*int16)(unsafe.Add(a, uint32(aa)+uint32(_consts[87]))))
	E = base.I32_wrap_i64(cW)
	o = cn
	ab = v
	ac = 0
	ad = aR
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab <= 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = base.I32_div_u_s(ad, o)
	cv = aZ + 48
	*(*uint8)(unsafe.Add(a, uint32(E+cu))) = uint8(cv)
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
	a1 = ad - o*aZ
	t = base.I64_extend_i32_u(a1) << (uint(A) % 64)
	q = t + B
	if uint64(q) < uint64(N) {
		goto N
	}
	cy = base.I32_div_u_s(o, int32(10))
	ae = cy
	H = ac
e:
	a4 = ab - 1
	if uint64(N) <= uint64(q) {
		o = ae
		ab = a4
		ac = H
		ad = a1
		goto L
	}
	a5 = a4
	a6 = H
O:
	a7 = 0
	if a6&1 == a7 {
		a8 = a7
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aE)))
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 - co + cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+cB))) = uint8(cC)
	a8 = 1
P:
	if a8 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	cX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cX
	af = 0
	m.StepsLeft = b - 1
	Fn10875(m, bl, af, af, c+8, h, aF)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(W+cD))) = uint8(af)
	goto d
w:
	bn = base.I64_clz(z)
	X = -1063 - base.I32_wrap_i64(bn)
	bo = z << (uint(52-(bn^63)) % 64)
	goto x
y:
	am = z
	goto z
A:
	Y = -1074
	goto B
D:
	aJ = Z
	bs = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = aJ - 1
	ao = bs << 1
	if 0 <= ao {
		aJ = aK
		bs = ao
		goto Q
	}
	aL = aK
	ap = ao
	goto E
F:
	bu = am << 2
	goto G
H:
	aN = Y - 2
	goto I
J:
	v = aP
	goto K
M:
	bY = B
	P = 1
	bZ = N
	aS = v >> 31 & v
	aT = ac
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = 10
	b0 = bY * ax
	cq = base.I32_wrap_i64(int64(uint64(b0)>>(uint(A)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(E+cp))) = uint8(cq)
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
	Q = P * ax
	l = bZ * ax
	f = b0 & bX
	cr = base.B2i32(uint64(l) <= uint64(f))
	if uint64(l) <= uint64(f) {
		F = aT
		goto f
	}
	b1 = Q * av
	R = b1 + Q
	aV = base.B2i32(uint64(l-f) < uint64(i))
	if uint64(l-f) < uint64(i) {
		goto S
	}
	C = b1 - Q
	if uint64(C) <= uint64(f) {
		w = aV
		j = f
		goto a
	}
	aW = aU + E
	S = f
	T = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = S + i
	if base.B2i32(uint64(D) < uint64(C))|base.B2i32(uint64(S+(i-C)) <= uint64(T+(C-f))) == 0 {
		goto U
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ct = cs - 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ct)
	b2 = T + (l - (f + i))
	aX = base.B2i32(uint64(b2) < uint64(i))
	if uint64(C) <= uint64(D) {
		w = aX
		j = D
		goto a
	}
	if uint64(i) <= uint64(b2) {
		S = D
		T = T - i
		goto T
	}
	w = aX
	j = D
a:
	if base.B2i32(uint64(R) <= uint64(j))|w == 0 {
		goto V
	}
W:
	F = base.B2i32(uint64(P*20) <= uint64(j)) & base.B2i32(uint64(j) <= uint64(P*-40+l))
f:
	aY = aS - 1
	if uint64(l) <= uint64(f) {
		bY = f
		P = Q
		bZ = l
		aS = aY
		aT = F
		goto R
	}
	a5 = aY
	a6 = F
	goto O
S:
	w = aV
	j = f
	goto a
U:
	w = 0
	j = S
	goto a
V:
	b3 = j + i
	if base.B2i32(uint64(b3) < uint64(R))|base.B2i32(uint64(b3-R) < uint64(R-j)) != 0 {
		F = 0
		goto f
	}
	goto W
N:
	b4 = N - q
	g = base.I64_extend_i32_u(o) << (uint(A) % 64)
	a2 = base.B2i32(uint64(b4) < uint64(g))
	if uint64(aw) <= uint64(q) {
		G = a2
		n = q
		goto c
	}
	if uint64(b4) < uint64(g) {
		G = a2
		n = q
		goto c
	}
	a3 = a0 + E
	b5 = B + g
	U = bB + as + bC
	ay = b5
	az = B
	aA = g + (bW + B + p*(au-aq) - bx - bA - as)
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = ay + t
	if base.B2i32(uint64(U+(0-(bW+bU)-q)) < uint64(t+aA))&base.B2i32(uint64(aw) <= uint64(b6)) != 0 {
		goto Y
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cx = cw - 1
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cx)
	b7 = az + g
	b8 = U + (2 - (bL + bJ + bK) - (b5 + t))
	if uint64(b6) < uint64(aw) {
		goto Z
	}
aa:
	G = base.B2i32(uint64(b8) < uint64(g))
	n = b7 + t
c:
	if base.B2i32(uint64(O) <= uint64(n))|G == 0 {
		goto ab
	}
ac:
	ae = o
	H = base.B2i32(uint64(n) <= uint64(bM-bN)) & base.B2i32(1 < uint64(n))
	goto e
Y:
	G = 0
	n = az + t
	goto c
Z:
	if uint64(g) <= uint64(b8) {
		U = U - g
		ay = ay + g
		az = b7
		aA = g + aA
		goto X
	}
	goto aa
ab:
	b9 = n + g
	if base.B2i32(uint64(b9) < uint64(O))|base.B2i32(uint64(b9-O) < uint64(O-n)) != 0 {
		ae = o
		H = 0
		goto e
	}
	goto ac
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ba != 25542640 {
		goto ad
	}
ae:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(cG)
	goto k
ad:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto ae
l:
	if e <= 0 {
		goto af
	}
	bc = bb + e
	if e != 1 {
		goto ag
	}
	ce = u
	aD = u
ah:
	c0 = int64(*(*int8)(unsafe.Add(a, uint32(bc+(base.I32_wrap_i64(aD)^-1)))))
	cf = (c0-48)<<(uint(aD<<2)%64) | ce
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cf
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto b
ag:
	ca = base.I64_extend_i32_u(e)
	I = bc - 2
	cb = 0
	V = 4
	cc = u
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int64(*(*int8)(unsafe.Add(a, uint32(I+1))))
	cd = 48
	cZ = int64(*(*int8)(unsafe.Add(a, uint32(I))))
	aB = (cY-cd)<<(uint(V-4)%64) | cb | (cZ-cd)<<(uint(V)%64)
	aC = cc + 2
	if ca&2147483646 != aC {
		I = I - 2
		cb = aB
		V = V + 8
		cc = aC
		goto aj
	}
	if ca&1 == 0 {
		cf = aB
		goto ai
	}
	ce = aB
	aD = aC
	goto ah
m:
	m.StepsLeft = b - 1
	cJ = Fn1063(m, 1, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cJ
	bf = e
	goto u
o:
	base.MemoryCopy(m, ah, ai, x)
	goto p
q:
	base.MemoryFill(m, x+ah, int32(0), be)
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, t, e, u, v, w, f, j, x, k, l, y int32
	var n, o, z, A, p, B, q, C, r, D, s int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25884476
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c < g {
		h = g
		d = c
		i = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			e = *(*int32)(unsafe.Add(a, uint32(t+d)))
			if e != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(e)))
				v = *(*int32)(unsafe.Add(a, uint32(u)+4))
				m.StepsLeft = b - 1
				m.T0[v].(func(*base.Module, int32))(m, e)
				a = m.M
				b = m.StepsLeft
				w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
				f = w
			} else {
				f = h
			}
			j = i + 1
			if j < f {
				h = f
				d = d + 8
				i = j
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1112)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = 25888192
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1168)))
	if x == 1 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+1160))
		if k != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1168)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+1160)) = l
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = 25882208
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1008)))
	if y == 1 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
		if n != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, n)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1008)) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = o
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = 25837860
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if z&4 == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+844))
		p = A - 4
		B = *(*int32)(unsafe.Add(a, uint32(p)))
		q = B - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)+844))
			r = C - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if D == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9682(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, d, s, e, t, u, f, v, g, w, h, x, y int32
	var i, z, j, A, k, B, C, l, D, n, E, o int32
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885668
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+232))
		c = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		d = r - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
			e = s - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		f = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		g = v - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			h = w - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885808
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		i = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		j = z - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			k = A - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		l = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		n = D - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			o = E - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, i, g, q, d, r, s, t, u, f, h, j int32
	var v, w, x, e, k int32
	_, _ = p, s
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if n&1 == 0 {
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	g = l1 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	d = Fn8566(m, g, q, i, c+12, l2)
	a = m.M
	b = m.StepsLeft
	if d == g {
		goto e
	}
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if d == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 <= f {
		goto g
	}
h:
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	p = Fn8750(m, l0, l1+80, 0)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	s = Fn8749(m, l0, g, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	goto a
c:
	if e <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	k = 65512
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	goto a
g:
	if f == -1 {
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<1))))
	if w == 0 {
		e = f
		goto c
	}
	goto h
k:
	h = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+d))))
	if v != 0 {
		h = j
		goto l
	}
	e = (j - 2) >> 1
	goto c
i:
	k = e<<5 | 8
	goto j
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, w, b, x, l, n, d, g, h, o, p, y, q, r, z, i int32
	var j, A, s, B, C, t, u, k, D, E, F, G, v, e int32
	var H, I int64
	f = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < f {
		goto c
	}
	n = l >> 5
d:
	if n == 0 {
		e = f
		goto a
	}
	d = 0
	g = f
	h = f
	o = f
	p = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d < 0 {
		e = g
		goto a
	}
	if d == 0 {
		goto f
	}
	switch h {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	m.StepsLeft = c - 1
	Fn9733(m, b+32, b, l0, l2)
	a = m.M
	c = m.StepsLeft
	k = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < D {
		e = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != l1 {
		d = G
		g = k
		h = E
		o = F
		p = v
		goto e
	}
	e = 1
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	n = x
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto i
	}
	r = q >> 5
j:
	if 0 < r {
		goto b
	}
	e = g
	goto a
i:
	r = y
	goto j
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < 0 {
		goto k
	}
	u = t >> 5
l:
	if u <= d {
		e = g
		goto a
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto m
	}
	j = i >> 5
n:
	if base.B2i32(uint32(j) <= uint32(d))|base.B2i32(d != j-1) != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto o
	}
	s = A
p:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+s))))
	if B != 39 {
		goto b
	}
	e = 0
	goto a
m:
	j = z
	goto n
o:
	s = l0 + 6
	goto p
k:
	u = C
	goto l
}
func Fn9766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, d, q, e, r, s, t, f, u, g, v, h, w int32
	var x, i, j, y, k, l int32
	_, _ = r, w
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886840
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	if n&4 == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+668))
		c = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		d = p - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+668))
			e = q - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	r = Fn8674(m, l0+500)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = 25837860
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if s&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		f = t - 4
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		g = u - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+452))
			h = v - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	w = Fn8674(m, l0+284)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886936
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if x != 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if i != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y != 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if k != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if l == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, l)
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
func Fn9769(m *base.Module, l0 int32, l1 float64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, g, b, j, o, p, N, d, k, l, q, r, O, n, s, P int32
	var e, h, i, Q, R, t, S, u, v, T, w, U, x, y, z, A int32
	var B, C, V, W, D, X, Y, E, F, G, f, Z, aa, ab, ac, ad int32
	var H, ae, I int32
	var J, af, ag, ah int64
	var K float64
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	m.StepsLeft = c - 1
	b = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = g + 16
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae == H {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	goto a
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 3
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + o
	p = g + o
	N = m.G0
	d = N - 80
	m.G0 = d
	J = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 <= uint64(J&9223372036854775807) {
		goto f
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto g
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	T = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(T)
	w = v
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U
	y = w
	z = 34
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	m.StepsLeft = c - 1
	Fn9895(m, x, d+32, b+60)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A&1 != 0 {
		goto j
	}
	if A == 0 {
		goto k
	}
	B = 16
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(C)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V + (W - y)
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	Y = X | base.I32_wrap_i64(int64(uint64(J)>>56))&128
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(Y)
m:
	m.G0 = d + 80
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E < F {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn9903(m, G, G, b+60)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 1 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aa != 1 {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	if ab < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	if f == 25542640 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
c:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = 16
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23
	k = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = k
	af = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	K = base.F64_abs(l1)
	l = 0
	q = d + 28
	r = d + 24
	m.StepsLeft = c - 1
	O = Fn10887(m, K, l, l, d+16, q, r)
	a = m.M
	c = m.StepsLeft
	if O == l {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = P
o:
	if e <= 34 {
		w = e
		goto h
	}
	m.StepsLeft = c - 1
	h = Fn1061(m, e+12)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	t = 0
	if base.B2i32(R == t)|base.B2i32(i == 25542640) == t {
		goto q
	}
r:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = h
s:
	x = u
	y = e
	z = e
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 23
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	n = 0
	m.StepsLeft = c - 1
	Fn10875(m, K, n, n, d+8, q, r)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(n)
	e = s
	goto o
p:
	u = i
	goto s
q:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto r
j:
	B = 65808
	goto l
}
func Fn9770(m *base.Module, l0 int32, l1 float64, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, g, b, j, o, p, K, d, k, l, q, r, L, n, s, N int32
	var e, h, i, O, P, t, Q, u, v, R, w, S, x, y, z, A int32
	var B, C, T, U, D, V, W, E, F, f, X, Y, Z, aa, ab, ac int32
	var G int32
	var H, ad, ae, af int64
	var I float64
	J = m.G0
	g = J - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	m.StepsLeft = c - 1
	b = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = g + 16
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ac == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	goto a
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 3
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + o
	p = g + o
	K = m.G0
	d = K - 80
	m.G0 = d
	H = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 <= uint64(H&9223372036854775807) {
		goto f
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto g
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	R = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(R)
	w = v
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	x = S
	y = w
	z = 34
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	m.StepsLeft = c - 1
	Fn9895(m, x, d+32, b+60)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A&1 != 0 {
		goto j
	}
	if A == 0 {
		goto k
	}
	B = 16
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T + (U - y)
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	W = V | base.I32_wrap_i64(int64(uint64(H)>>56))&128
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(W)
m:
	m.G0 = d + 80
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < E {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn9903(m, F, F, b+60)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X != 1 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Y != 1 {
		goto a
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	if Z < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa + l2
	if f == 25542640 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ab == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
c:
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = 16
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23
	k = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad
	I = base.F64_abs(l1)
	l = 0
	q = d + 28
	r = d + 24
	m.StepsLeft = c - 1
	L = Fn10887(m, I, l, l, d+16, q, r)
	a = m.M
	c = m.StepsLeft
	if L == l {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = N
o:
	if e <= 34 {
		w = e
		goto h
	}
	m.StepsLeft = c - 1
	h = Fn1061(m, e+12)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	t = 0
	if base.B2i32(P == t)|base.B2i32(i == 25542640) == t {
		goto q
	}
r:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = h
s:
	x = u
	y = e
	z = e
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 23
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	n = 0
	m.StepsLeft = c - 1
	Fn10875(m, I, n, n, d+8, q, r)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(n)
	e = s
	goto o
p:
	u = i
	goto s
q:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto r
j:
	B = 65808
	goto l
}
func Fn9802(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, i, C, j, D, k, E, F, l, G, n, H, o, I, J int32
	var p, K, q, L, r, N, s, d, c, e, t, u, f, v, w, O int32
	var g, x, P, h, y, Q, z int32
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25887744
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25887700
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887648
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		i = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		j = C - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			k = D - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25837860
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if E&4 == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+200))
		l = F - 4
		G = *(*int32)(unsafe.Add(a, uint32(l)))
		n = G - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			o = H - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if I&4 == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		p = J - 4
		K = *(*int32)(unsafe.Add(a, uint32(p)))
		q = K - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			r = L - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	d = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)+52))
		t = 0
		if base.B2i32(e == t)|base.B2i32(e == 25542640) == t {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		u = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < u {
			f = 0
			v = u
			w = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = *(*int32)(unsafe.Add(a, uint32(c)+8))
				g = *(*int32)(unsafe.Add(a, uint32(O+f)))
				x = 0
				if base.B2i32(g == x)|base.B2i32(g == 25542640) == x {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
					P = *(*int32)(unsafe.Add(a, uint32(c)+4))
					h = P
				} else {
					h = v
				}
				y = w + 1
				if y < h {
					f = f + 4
					v = h
					w = y
					continue
				}
				break
				break
			}
		} else {
		}
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if Q == 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, z)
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
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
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
func Fn9805(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, C, D, k, E, l, F, n, G, H, o, I, p, J, q int32
	var K, L, r, N, s, O, t, P, u, d, c, e, v, w, f, x int32
	var y, Q, g, z, R, h, A, S, B int32
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887744
	i = 4
	*(*int32)(unsafe.Add(a, uint32(l0-i))) = 25887700
	j = l0 - 8
	*(*int32)(unsafe.Add(a, uint32(j))) = 25887648
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if C&i == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+272))
		k = D - 4
		E = *(*int32)(unsafe.Add(a, uint32(k)))
		l = E - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+272))
			n = F - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 25837860
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+180)))
	if G&4 == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		o = H - 4
		I = *(*int32)(unsafe.Add(a, uint32(o)))
		p = I - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+192))
			q = J - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25837860
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if K&4 == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		r = L - 4
		N = *(*int32)(unsafe.Add(a, uint32(r)))
		s = N - 1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		if s != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
			t = O - 4
			if t == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, t)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if P == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		}
	}
	d = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)+52))
		v = 0
		if base.B2i32(e == v)|base.B2i32(e == 25542640) == v {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		w = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < w {
			f = 0
			x = w
			y = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
				g = *(*int32)(unsafe.Add(a, uint32(Q+f)))
				z = 0
				if base.B2i32(g == z)|base.B2i32(g == 25542640) == z {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
					R = *(*int32)(unsafe.Add(a, uint32(c)+4))
					h = R
				} else {
					h = x
				}
				A = y + 1
				if A < h {
					f = f + 4
					x = h
					y = A
					continue
				}
				break
				break
			}
		} else {
		}
		S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if S == 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if B == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, B)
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
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	} else {
	}
	m.StepsLeft = b
	return j
}
func Fn9883(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, o, f, p, q, g, r, s, E, h, t, F, i, u int32
	var G, v, j, w, x, y, k, z, A, H, l, B, I, n, C, J int32
	var D int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if base.B2i32(d == c)|base.B2i32(d == 25542640) == c {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	o = 0
	if base.B2i32(e == o)|base.B2i32(e == 25542640) == o {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	p = 0
	if base.B2i32(f == p)|base.B2i32(f == 25542640) == p {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if 0 < q {
		g = 0
		r = q
		s = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			E = *(*int32)(unsafe.Add(b, uint32(l0)+80))
			h = *(*int32)(unsafe.Add(b, uint32(E+g)))
			t = 0
			if base.B2i32(h == t)|base.B2i32(h == 25542640) == t {
				m.StepsLeft = a - 1
				Fn1062(m, h)
				b = m.M
				a = m.StepsLeft
				F = *(*int32)(unsafe.Add(b, uint32(l0)+76))
				i = F
			} else {
				i = r
			}
			u = s + 1
			if u < i {
				g = g + 4
				r = i
				s = u
				continue
			}
			break
			break
		}
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if G == 0 {
	} else {
		v = *(*int32)(unsafe.Add(b, uint32(l0)+80))
		if v == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, v)
			b = m.M
			a = m.StepsLeft
		}
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	w = 0
	if base.B2i32(j == w)|base.B2i32(j == 25542640) == w {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < x {
		y = 0
		k = y
		z = x
		A = y
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			l = *(*int32)(unsafe.Add(b, uint32(H+k)))
			B = 0
			if base.B2i32(l == B)|base.B2i32(l == 25542640) == B {
				m.StepsLeft = a - 1
				Fn1062(m, l)
				b = m.M
				a = m.StepsLeft
				I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
				n = I
			} else {
				n = z
			}
			C = A + 1
			if C < n {
				k = k + 4
				z = n
				A = C
				continue
			}
			break
			break
		}
	} else {
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if J == 0 {
	} else {
		D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if D == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, D)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, I, J, v, w, K, L, N, O, P, Q, H, R, x int32
	var S, y, T, e, z, U, f, g, A, V, h, i, j, B, W, k int32
	var l, n, C, X, o, p, q, D, Y, r, s, t, E, Z, u, d int32
	var aa, ab float64
	F = 1
	if l0 == l1 {
		d = F
		goto b
	}
	G = 0
	m.StepsLeft = b - 1
	c = Fn899(m, l1, 25906504, 25891924, G)
	a = m.M
	b = m.StepsLeft
	if c == G {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I == J {
		d = F
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w == 0 {
		goto i
	}
	if v == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if P != Q {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+104))
	if base.F64_eq(aa, ab) != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
c:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if H != R {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if x != S {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	if y != T {
		goto a
	}
	e = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	if z != U {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f|g == 0 {
		h = 1
		goto d
	}
	A = 0
	if base.B2i32(f != A)^base.B2i32(g != A) != 0 {
		h = A
		goto d
	}
	if f == g {
		h = 1
		goto d
	}
	m.StepsLeft = b - 1
	V = Fn1011(m, f, g, base.I32_extend16_s(x)<<3)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(V == 0)
d:
	if h == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if i|j == 0 {
		k = 1
		goto e
	}
	B = 0
	if base.B2i32(i != B)^base.B2i32(j != B) != 0 {
		k = B
		goto e
	}
	if i == j {
		k = 1
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn1011(m, i, j, base.I32_extend16_s(y)<<2)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(W == 0)
e:
	if k == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if l|n == 0 {
		o = 1
		goto f
	}
	C = 0
	if base.B2i32(l != C)^base.B2i32(n != C) != 0 {
		o = C
		goto f
	}
	if l == n {
		o = 1
		goto f
	}
	m.StepsLeft = b - 1
	X = Fn1011(m, l, n, base.I32_extend16_s(z)<<3)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(X == 0)
f:
	if o == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if p|q == 0 {
		r = 1
		goto g
	}
	D = 0
	if base.B2i32(p != D)^base.B2i32(q != D) != 0 {
		r = D
		goto g
	}
	if p == q {
		r = 1
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn1011(m, p, q, base.I32_extend16_s(H)<<3)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(Y == 0)
g:
	if r == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if s|t == 0 {
		u = 1
		goto h
	}
	E = 0
	if base.B2i32(s != E)^base.B2i32(t != E) != 0 {
		u = E
		goto h
	}
	if s == t {
		u = 1
		goto h
	}
	m.StepsLeft = b - 1
	Z = Fn1011(m, s, t, base.I32_extend16_s(x+y+z))
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(Z == 0)
h:
	d = u
	goto b
i:
	if v == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, d, B, C, r, s, D, e, E, g, t, i, h, u, v int32
	var w, F, x, j, k, G, l, n, o, y, c, f, p, H, I, J int32
	var K, z int32
	q = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q < B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	m.StepsLeft = b - 1
	Fn9937(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = s
	if 0 < s {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	e = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(E == e)|base.B2i32(g <= e) != 0 {
		c = e
		f = g
		goto b
	}
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if t <= 0 {
		c = e
		f = g
		goto b
	}
	i = 0
	h = e
	u = g
	v = t
	w = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	x = *(*int32)(unsafe.Add(a, uint32(F+i)))
	if x != 0 {
		goto f
	}
	l = h
	n = u
	o = v
g:
	y = w + 1
	if y < base.I32_extend16_s(o) {
		i = i + 4
		h = l
		u = n
		v = o
		w = y
		goto e
	}
	c = l
	f = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if base.B2i32(p == 0)|base.B2i32(f <= c) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f - c
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32))(m, p, d+12, l2+c<<2, d+8, l4)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = K + c
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if r <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = x
	j = h + 1
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k <= j {
		c = j
		f = k
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+140)))
	l = j
	n = k
	o = G
	goto g
h:
	z = c
	goto i
}
func Fn9964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, q, R, r, S, s, T, U, V, t, g, d, u, v int32
	var w, x, W, y, z, A, B, k, C, e, c, h, l, n, D, X int32
	var E, Y, F, Z, aa, ab, G, H, I, J, K, L, N, O, P, o int32
	var Q, p int32
	_, _, _, _, _, _ = R, S, T, X, Y, Z
	f = 0
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893160
	q = 4
	m.StepsLeft = b - 1
	R = Fn8750(m, l0+q, l1+q, f)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	r = 76
	m.StepsLeft = b - 1
	S = Fn8750(m, l0+r, l1+r, f)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	s = 140
	m.StepsLeft = b - 1
	T = Fn8750(m, l0+s, l1+s, f)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+205)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+205)) = uint8(V)
	t = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = t
	if f < t {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto i
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25893144
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if u < v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	A = Fn9985(m, z, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B <= 0 {
		goto b
	}
	k = B
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < C {
		p = C
		goto f
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 212)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto m
	}
	h = 0
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(l)
	n = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 25893160
	D = 4
	m.StepsLeft = b - 1
	X = Fn8750(m, c+D, e+D, h)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	E = 76
	m.StepsLeft = b - 1
	Y = Fn8750(m, c+E, e+E, h)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	F = 140
	m.StepsLeft = b - 1
	Z = Fn8750(m, c+F, e+F, h)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+204)))
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+205)))
	*(*uint8)(unsafe.Add(a, uint32(c)+205)) = uint8(ab)
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = G
	if h < G {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if H == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	J = Fn9985(m, I, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 0 < K {
		o = K
		goto h
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if L == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, 212)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	O = Fn9964(m, N, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)+208))
	if P <= 0 {
		goto c
	}
	o = P
h:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if Q <= 0 {
		goto a
	}
	p = Q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = p
a:
	m.StepsLeft = b
	return l0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	k = 7
	goto e
j:
	m.StepsLeft = b - 1
	x = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn9982(m, x, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	k = 7
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	p = 7
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	o = 7
	goto h
}
func Fn9969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, s, t, l, n, i, f, g, d, u, v, e, j, o, k int32
	var p, w, c, x, y, q int32
	r = m.G0
	h = r - 48
	m.G0 = h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch s {
	case 0:
		i = 8637602
		goto a
	case 1:
		goto d
	case 2:
		goto e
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
	f = 0
	m.StepsLeft = b - 1
	g = Fn8485(m, h+12, i, f, f, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9970(m, g, f, l2)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543456
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if v != 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = 0
	if base.B2i32(j == o)|base.B2i32(j == 25542640) == o {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = 0
	if base.B2i32(k == p)|base.B2i32(k == 25542640) == p {
		goto h
	}
i:
	if e == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
m:
	q = 0
n:
	m.G0 = h + 48
	m.StepsLeft = b
	return q
d:
	i = l0 + 31
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if l != 0 {
		goto o
	}
	n = 8637602
p:
	i = n
	goto a
o:
	n = l
	goto p
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25893072
	q = c
	goto n
j:
	m.StepsLeft = b - 1
	c = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn10005(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var r, d, E, s, t, f, k, F, u, g, h, l, n, c, v, w int32
	var a, G, x, H, I, J, j, y, z, A, o, B, i, C, p, q int32
	var D int64
	r = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	t = base.I32_extend16_s(s)
	if t < r {
		goto e
	}
	f = t >> 5
f:
	if d < f {
		goto g
	}
	k = d
h:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if s&2 != 0 {
		goto i
	}
	u = F
j:
	g = 0
	h = d<<1 + u + 2
	l = r
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if g+(d-k) == 0 {
		goto l
	}
	n = g + d
	if uint32(f) <= uint32(n) {
		a = 65535
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if c&63488 != 55296 {
		a = c
		goto a
	}
	if c&1024 == 0 {
		goto m
	}
	if n <= 0 {
		a = c
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(h-4))))
	if w&64512 != 55296 {
		a = c
		goto a
	}
	a = c + w<<10 - 56613888
a:
	if uint32(a) <= 55295 {
		goto n
	}
	if uint32(a) <= 65535 {
		goto o
	}
	if 1114111 < uint32(a) {
		j = 4756
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[88]))))
	J = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+I<<1)+uint32(_consts[89]))))
	j = a&31 + J<<2
c:
	y = 1
	z = int32(*(*uint16)(unsafe.Add(b, uint32(j<<(uint(y)%32))+uint32(_consts[89]))))
	A = int32(uint32(z)>>6) - y
	if 704 <= uint32(z) {
		goto p
	}
	o = A
q:
	if o&128 == 0 {
		i = A
		goto b
	}
	if uint32(a-97) <= 25 {
		goto r
	}
	if uint32(a-65) <= 25 {
		goto s
	}
	if uint32(a-65345) <= 25 {
		goto t
	}
	if uint32(a-65313) < 26 {
		goto u
	}
	B = o
v:
	i = B
b:
	C = base.I32_extend8_s(i)
	if 10 <= C {
		goto w
	}
	p = C
x:
	if p < 0 {
		q = n
		goto d
	}
	D = base.I64_extend_i32_u(p) + base.I64_extend_i32_s(l)*10
	if D <= 2147483647 {
		g = g + 1
		h = h + 2
		l = base.I32_wrap_i64(D)
		goto k
	}
	m.StepsLeft = e
	return -1
e:
	f = E
	goto f
g:
	k = f
	goto h
i:
	u = l0 + 6
	goto j
d:
	if d == q {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = e
	return l
l:
	q = k
	goto d
m:
	if g+(d-f+1) == 0 {
		a = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if v&64512 != 56320 {
		a = c
		goto a
	}
	a = c<<10 + v - 56613888
	goto a
n:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[89]))))
	j = a&31 + G<<2
	goto c
o:
	if uint32(a) < 56320 {
		goto z
	}
	x = 0
A:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+x)+uint32(_consts[89]))))
	j = a&31 + H<<2
	goto c
z:
	x = 640
	goto A
p:
	o = -1
	goto q
r:
	i = a - 87
	goto b
s:
	i = a - 55
	goto b
t:
	i = a - 55
	goto b
u:
	B = a - 23
	goto v
w:
	p = -1
	goto x
y:
	m.StepsLeft = e
	return -1
}
func Fn10046(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, p, g, h, y, q, z, d, A, r, i, j, B, s, C int32
	var e, D, t, k, l, E, u, F, G, f, n, v, o, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894428
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)+8))
		p = x - 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
		if p != 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if g != 0 {
				h = g
			} else {
				h = c
			}
			y = *(*int32)(unsafe.Add(a, uint32(h)))
			if g != 0 {
				q = 12
			} else {
				q = 4
			}
			z = *(*int32)(unsafe.Add(a, uint32(y+q)))
			m.StepsLeft = b - 1
			m.T0[z].(func(*base.Module, int32))(m, h)
			a = m.M
			b = m.StepsLeft
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(d)+8))
		r = A - 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
		if r != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if i != 0 {
				j = i
			} else {
				j = d
			}
			B = *(*int32)(unsafe.Add(a, uint32(j)))
			if i != 0 {
				s = 12
			} else {
				s = 4
			}
			C = *(*int32)(unsafe.Add(a, uint32(B+s)))
			m.StepsLeft = b - 1
			m.T0[C].(func(*base.Module, int32))(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(e)+8))
		t = D - 1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
		if t != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if k != 0 {
				l = k
			} else {
				l = e
			}
			E = *(*int32)(unsafe.Add(a, uint32(l)))
			if k != 0 {
				u = 12
			} else {
				u = 4
			}
			F = *(*int32)(unsafe.Add(a, uint32(E+u)))
			m.StepsLeft = b - 1
			m.T0[F].(func(*base.Module, int32))(m, l)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25543456
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if G != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if f == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(f)+8))
			v = 0
			if base.B2i32(n == v)|base.B2i32(n == 25542640) == v {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(f)+4))
			w = 0
			if base.B2i32(o == w)|base.B2i32(o == 25542640) == w {
				m.StepsLeft = b - 1
				Fn1062(m, o)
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
func Fn10234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, h, t, u, v, i, w, x, j, y, e, z, A, B int32
	var C, f, d, D, k, l, n, E, F, G, H, o, I, J, K, p int32
	var L, q, N, r int32
	_, _, _, _, _ = w, y, B, E, I
	s = m.G0
	c = s - 80
	m.G0 = c
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		h = 2
	} else {
		h = g & 30
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(v)
	i = c + 12
	m.StepsLeft = b - 1
	w = Fn8749(m, l1, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		m.StepsLeft = b - 1
		y = Fn8750(m, i, j+4, 0)
		a = m.M
		b = m.StepsLeft
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(e)))
			A = *(*int32)(unsafe.Add(a, uint32(z)+272))
			m.StepsLeft = b - 1
			B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, c+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if f < 0 {
		d = C
	} else {
		d = f >> 5
	}
	if d != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(c)+28))
		if f&2 != 0 {
			k = c + 18
		} else {
			k = D
		}
		l = 0
		if l < d {
			n = d
		} else {
			n = l
		}
		m.StepsLeft = b - 1
		E = Fn8749(m, l1, k, d>>31&d, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(H)
	o = 0
	m.StepsLeft = b - 1
	I = Fn8749(m, l1, c+78, o, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&4 == o {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(c)+28))
		p = K - 4
		L = *(*int32)(unsafe.Add(a, uint32(p)))
		q = L - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(c)+28))
			r = N - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
}
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, h, i, u, d, v, w, x, e, y, z int32
	var A, B, C, D, E, F, G, j, f, H, I, k, g, l, J, n int32
	var K, L, o, N, O, P, Q, R int32
	_ = E
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = r & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if h < 0 {
		goto d
	}
	i = h >> 5
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u <= 0 {
		goto b
	}
	d = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(x+d<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	f = d + 1
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < H {
		d = f
		goto f
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < I {
		goto i
	}
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+68)))
	if P&1 == 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	R = Q ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(R)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = t
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == B {
		goto j
	}
	j = 0
k:
	f = j
	goto h
j:
	j = d + 1
	goto k
i:
	k = 0
	g = k
	l = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(J+g)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, n, l3)
	a = m.M
	b = m.StepsLeft
	o = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < N {
		g = g + 4
		l = o
		goto l
	}
	goto c
	goto c
}
func Fn10356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, k, u, L, v, f, g, N, w, x, h, l, y int32
	var z, O, n, A, B, P, C, D, o, p, q, E, F, G, r, H int32
	var s, e, i, t, Q, I, j int32
	J = m.G0
	c = J - 80
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	h = 2
	l = 0
f:
	y = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if z&1 != 0 {
		e = y
		i = h
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_extend16_s(z)
	if n < 0 {
		goto g
	}
	A = n >> 5
h:
	if l != A {
		e = y
		i = h
		goto a
	}
	if h&2 != 0 {
		goto i
	}
	B = d
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto k
	}
	C = P
l:
	D = l << 1
	o = 0
	if D == o {
		s = o
		goto c
	}
	p = B
	q = C
	E = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == G {
		goto n
	}
	s = F - G
c:
	e = base.B2i32(s == 0)
	i = h
a:
	if i&4 == 0 {
		j = e
		goto b
	}
	t = d - 4
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	I = Q - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	if I != 0 {
		j = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	j = e
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return j
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	j = K & 1
	goto b
e:
	k = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = k + 2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k+d))))
	if L != 0 {
		k = u
		goto o
	}
	v = 1
	f = (u - 2) >> (uint(v) % 32)
	if f <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	g = 65512
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f + v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if g&1 != 0 {
		goto r
	}
	w = base.I32_extend16_s(g)
	if w < 0 {
		goto s
	}
	x = w >> 5
t:
	h = g
	l = x
	goto f
p:
	g = f<<5 | 8
	goto q
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	e = N & 1
	i = g
	goto a
s:
	x = f
	goto t
g:
	A = O
	goto h
i:
	B = c + 22
	goto j
k:
	C = l1 + 6
	goto l
n:
	r = 1
	H = E - r
	if H != 0 {
		p = p + r
		q = q + r
		E = H
		goto m
	}
	s = o
	goto c
}
func Fn10505(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, H, I, b, f, x, J, K, n, y, o, L, g, p, z, q int32
	var A, N, O, h, r, B, s, C, P, Q, D, R, j, E, S, t int32
	var u, T, i, v, F, w, G, U, d, e int32
	var k int64
	_, _ = J, K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if l != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		I = *(*int32)(unsafe.Add(a, uint32(H)+4))
		m.StepsLeft = c - 1
		m.T0[I].(func(*base.Module, int32))(m, l)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c - 1
	b = Fn1061(m, 840)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f)
		x = 25543456
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
		*(*int32)(unsafe.Add(a, uint32(b))) = 25872636
		m.StepsLeft = c - 1
		J = Fn8480(m, b+4, f, f)
		a = m.M
		c = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
		m.StepsLeft = c - 1
		K = Fn8480(m, b+40, f, f)
		a = m.M
		c = m.StepsLeft
		if b != l1 {
			n = b + 44
			y = 8
			o = b + y
			L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			if L != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if g == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(g)+8))
					z = 0
					if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
						m.StepsLeft = c - 1
						Fn1062(m, p)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					q = *(*int32)(unsafe.Add(a, uint32(g)+4))
					A = 0
					if base.B2i32(q == A)|base.B2i32(q == 25542640) == A {
						m.StepsLeft = c - 1
						Fn1062(m, q)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					if g == 25542640 {
					} else {
						m.StepsLeft = c - 1
						Fn1062(m, g)
						a = m.M
						c = m.StepsLeft
					}
				}
			}
			N = 0
			*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(N)
			m.StepsLeft = c - 1
			Fn8478(m, o, l1+y)
			a = m.M
			c = m.StepsLeft
			O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if O != 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+68))
				if h == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(h)+8))
					B = 0
					if base.B2i32(r == B)|base.B2i32(r == 25542640) == B {
						m.StepsLeft = c - 1
						Fn1062(m, r)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					s = *(*int32)(unsafe.Add(a, uint32(h)+4))
					C = 0
					if base.B2i32(s == C)|base.B2i32(s == 25542640) == C {
						m.StepsLeft = c - 1
						Fn1062(m, s)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					if h == 25542640 {
					} else {
						m.StepsLeft = c - 1
						Fn1062(m, h)
						a = m.M
						c = m.StepsLeft
					}
				}
			}
			P = 0
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
			m.StepsLeft = c - 1
			Fn8478(m, n, l1+44)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(b))) = 25906540
		D = b + 76
		R = m.G0
		j = R - 32
		m.G0 = j
		E = *(*int32)(unsafe.Add(a, _consts[83]))
		if E == 0 {
			*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
			m.StepsLeft = c - 1
			S = Fn8475(m, j+28)
			a = m.M
			c = m.StepsLeft
			t = S
		} else {
			t = E
		}
		if D == t {
		} else {
			u = b + 80
			T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			if T != 2 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(D)+28))
				if i == 0 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(i)+8))
					F = 0
					if base.B2i32(v == F)|base.B2i32(v == 25542640) == F {
						m.StepsLeft = c - 1
						Fn1062(m, v)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					w = *(*int32)(unsafe.Add(a, uint32(i)+4))
					G = 0
					if base.B2i32(w == G)|base.B2i32(w == 25542640) == G {
						m.StepsLeft = c - 1
						Fn1062(m, w)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					if i == 25542640 {
					} else {
						m.StepsLeft = c - 1
						Fn1062(m, i)
						a = m.M
						c = m.StepsLeft
					}
				}
			}
			U = 0
			*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(U)
			m.StepsLeft = c - 1
			Fn8478(m, u, t+4)
			a = m.M
			c = m.StepsLeft
		}
		m.G0 = j + 32
		*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
		d = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+748)) = uint16(d)
		e = 25837860
		*(*int32)(unsafe.Add(a, uint32(b)+744)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+684)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+616)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+612)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+512)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+508)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+448)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+380)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
		*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
		k = 0
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
		m.StepsLeft = c - 1
		Fn10615(m, b, l1)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = b
	m.StepsLeft = c
	return
}
func Fn10563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, F, G, H, I, g, z, h, i, j, d, A, k, l, n, B int32
	var o, p, q, e, C, r, s, J, K, L, N, O, P, t, D, u int32
	var v, w, f, E, x, y, Q, R, S, T, U int32
	c = l0 + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch F - 48 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 13:
		goto g
	case 54:
		goto h
	case 61:
		goto i
	case 63:
		goto j
	case 68:
		goto k
	case 74:
		goto l
	}
a:
	m.StepsLeft = b
	return -1
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return 6
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch Q - 48 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if base.B2i32(t == 0)|base.B2i32(t != D) != 0 {
		x = t
		y = D
		goto b
	}
	u = l0 + 2
	v = 8468816
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if f == 0 {
		x = f
		y = w
		goto b
	}
	E = 1
	if f == w {
		u = u + E
		v = v + E
		goto o
	}
	x = f
	y = w
b:
	if x-y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 119 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if O != 111 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return 2
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if base.B2i32(n == 0)|base.B2i32(n != B) != 0 {
		r = n
		s = B
		goto c
	}
	o = l0 + 2
	p = 8461304
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto c
	}
	C = 1
	if e == q {
		o = o + C
		p = p + C
		goto p
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 110 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K != 101 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	h = l0 + 2
	i = 8396719
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto d
	}
	A = 1
	if d == j {
		h = h + A
		i = i + A
		goto r
	}
	k = d
	l = j
d:
	if k-l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 4
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G != 101 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if H != 119 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
q:
	m.StepsLeft = b
	return 5
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return 6
}
func Fn10610(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, D, c, E, k, l, f, n, F, o, d, G, p, H, q, r int32
	var I, g, s, t, u, v, h, w, J, x, y, K, z, L, A, N int32
	var i, B, O, j, C int32
	_, _, _ = H, L, N
	e = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	l = base.I32_extend16_s(k)
	if l < e {
		goto d
	}
	f = l >> 5
e:
	if f <= 0 {
		goto a
	}
	n = l0 + 6
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k&2 != 0 {
		goto f
	}
	o = F
g:
	d = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(d+o))))
	if G != 39 {
		goto i
	}
	if 0 <= d {
		goto j
	}
a:
	m.StepsLeft = a - 1
	H = Fn8750(m, l1, l0, 0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
j:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if q&1 != 0 {
		goto k
	}
	r = q & 30
l:
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(r)
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if g < 0 {
		goto m
	}
	s = g >> 5
n:
	if s <= 0 {
		goto b
	}
	t = 0
	u = g
	v = t
	h = t
	w = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if u&2 != 0 {
		goto p
	}
	x = J
q:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x+h))))
	if y == 39 {
		goto r
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(y)
	A = 0
	m.StepsLeft = a - 1
	N = Fn8749(m, l1, c+14, A, 1)
	b = m.M
	a = m.StepsLeft
	i = A
c:
	B = w + 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if j < 0 {
		goto s
	}
	C = j >> 5
t:
	if B < C {
		u = j
		v = i
		h = h + 2
		w = B
		goto o
	}
	goto b
d:
	f = E
	goto e
f:
	o = n
	goto g
i:
	p = d + 2
	if f<<1 != p {
		d = p
		goto h
	}
	goto a
k:
	r = 2
	goto l
m:
	s = I
	goto n
p:
	x = n
	goto q
r:
	if v == 0 {
		i = 1
		goto c
	}
	K = 39
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(K)
	z = 0
	m.StepsLeft = a - 1
	L = Fn8749(m, l1, c+12, z, 1)
	b = m.M
	a = m.StepsLeft
	i = z
	goto c
s:
	C = O
	goto t
}
func Fn10684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, e, p, q, f, d, g, h, r, s, t, i, u, j int32
	var v, k, l int32
	_ = p
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn8933(m, l, c, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	c = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = 0
	m.StepsLeft = b - 1
	p = Fn8750(m, c+4, l3, e)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < q {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		l = f
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6433
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25857440
	m.StepsLeft = b - 1
	h = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if h == g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= 0 {
		l = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn8930(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = t - 4
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = v - 4
	if k == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto i
}
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, x, y, n, g, o, z, h, i, p, e, q, r, s int32
	var d, j, k, t, u, v, A, B, f int32
	l = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < x {
		f = 25907668
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	n = Fn8593(m, y, l1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		f = n
		goto a
	}
	g = l
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = g + 2
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1+g))))
	if z != 0 {
		g = o
		goto b
	}
	h = (o - 2) >> 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h < 2000-p {
		goto c
	}
	if 2000 <= h {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 4008)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	r = e
	s = q
f:
	d = r + s<<1 + 8
	j = l1
	k = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(t)
	u = 2
	if t != 0 {
		j = j + u
		k = k + u
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h + A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	Fn8594(m, c+28, B, c+16, c+12, 3, l2)
	a = m.M
	b = m.StepsLeft
	f = d
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
c:
	r = i
	s = p
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = 25907668
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = 25907668
	goto a
}
func Fn10772(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, D, r, f, s, t, g, E, u, h, v, w, i, F, x, d int32
	var G int32
	var y, j, k, l, e, z, A, n, o, B, C, p, q float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = *(*float64)(unsafe.Add(a, uint32(D+(b-1)<<3)))
	j = base.F64_convert_i32_s(l2)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 2 {
		goto c
	}
	k = base.F64_sub(y, j)
d:
	l = base.F64_convert_i32_s(l3)
	if r != 0 {
		goto e
	}
	e = base.F64_sub(k, l)
f:
	if l4 == 0 {
		goto g
	}
	if base.F64_gt(l1, e) != 0 {
		goto h
	}
	f = b<<3 - 16
	z = e
	s = b
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = z
	t = 0
	g = s - 1
	if g <= t {
		d = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = *(*float64)(unsafe.Add(a, uint32(E+f)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u == 2 {
		goto j
	}
	n = base.F64_sub(A, j)
k:
	if u != 0 {
		goto l
	}
	o = base.F64_sub(n, l)
m:
	if base.F64_lt(o, l1) == 0 {
		f = f - 8
		z = o
		s = g
		goto i
	}
	d = g
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c
	return base.B2i32(d != G)
b:
	d = b
	goto a
c:
	k = y
	goto d
e:
	e = k
	goto f
n:
	h = b<<3 - 16
	B = e
	v = b
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = B
	w = 0
	i = v - 1
	if i <= w {
		d = w
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	C = *(*float64)(unsafe.Add(a, uint32(F+h)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x == 2 {
		goto p
	}
	p = base.F64_sub(C, j)
q:
	if x != 0 {
		goto r
	}
	q = base.F64_sub(p, l)
s:
	if base.F64_le(q, l1) == 0 {
		h = h - 8
		B = q
		v = i
		goto o
	}
	d = i
	goto a
g:
	if base.F64_ge(l1, e) == 0 {
		goto n
	}
	d = b
	goto a
h:
	d = b
	goto a
j:
	n = A
	goto k
l:
	o = n
	goto m
p:
	p = C
	goto q
r:
	q = p
	goto s
}
func Fn10918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, j, A, B, k, l, C, n, D, o, E, F, G, H, p int32
	var q, g, I, J, K, d, L, r, N, O, P, s, Q, R, S, T int32
	var U, i, t, e, u, f, V, W, h, X, Y int32
	var v, w, x, y int64
	z = m.G0
	b = z - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = *(*int32)(unsafe.Add(a, uint32(j)+72))
	B = *(*int32)(unsafe.Add(a, uint32(A+56)))
	k = *(*int32)(unsafe.Add(a, uint32(B)+488))
	if k != 0 {
		goto d
	}
	n = j + 72
	m.StepsLeft = c - 1
	D = Fn6632(m, l0, n, 61, 1)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	p = *(*int32)(unsafe.Add(a, uint32(H)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	if p == 0 {
		goto f
	}
	q = b + 12
g:
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == g {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = c - 1
	U = Fn5881(m, l0, 25515568, R, r, T, S)
	a = m.M
	c = m.StepsLeft
	i = U
i:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	if i != 0 {
		goto b
	}
	f = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = d + 32
	if f == 0 {
		h = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f+32))) = 25429052
	h = f
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = b + 16
	m.StepsLeft = c
	return h
f:
	h = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	q = b + l
	goto g
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	h = o
	goto a
b:
	t = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, g, 1, d+20)
	a = m.M
	c = m.StepsLeft
	if e == t {
		f = t
		goto c
	}
	v = base.I64_extend_i32_u(int32(196864))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = v | -541165879296
	if base.B2i32(v&96 == 0) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(l2)
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, d+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(J+l1<<2+2144)))
	if u != 0 {
		goto l
	}
m:
	f = e
	goto c
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O+56)))
	s = *(*int32)(unsafe.Add(a, uint32(P+904)))
	if s == 0 {
		m.StepsLeft = c - 1
		Q = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		i = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	goto b
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = w
	x = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	if x == w {
		goto n
	}
	y = x | -498216206336
o:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, d+24)
	a = m.M
	c = m.StepsLeft
	goto k
n:
	y = -532575944704
	goto o
l:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(u) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, d+24)
	a = m.M
	c = m.StepsLeft
	goto m
}
func Fn10921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, j, b, k, l, d, h, n, o, p, q, r, e, i, s int32
	var t, u, v int32
	_, _, _, _, _, _, _, _ = n, o, p, q, s, t, u, v
	f = l3
	g = l4
	j = m.G0
	b = j - 32
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == l5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 8 <= uint32(i) {
		goto b
	}
	m.StepsLeft = c - 1
	s = Fn5928(m, l0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	t = Fn5928(m, b+20)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	u = Fn5928(m, b+12)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	v = Fn5928(m, b+4)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 8 <= uint32(h) {
		goto e
	}
	m.StepsLeft = c - 1
	n = Fn5928(m, l0)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	o = Fn5928(m, b+20)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	p = Fn5928(m, b+12)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	q = Fn5928(m, b+8)
	a = m.M
	c = m.StepsLeft
	goto d
e:
	if uint32(h) < 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(i) < 11 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, o, f, g, E, F, G, h, H, I, J, p, K, c, L, q int32
	var r, N, O, s, i, t, P, u, Q, R, S, T, e, v, w, j int32
	var k, l, x, y, z, A, B, n int64
	var d, C float64
	D = m.G0
	o = 16
	f = D - o
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + o
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(k)
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 25536272 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn5044(m, l0, 4227, l3, f+4)
	a = m.M
	b = m.StepsLeft
	j = J
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
c:
	p = f + 4
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L - 16
	B = *(*int64)(unsafe.Add(a, uint32(q)))
	if B&-4294967296 == -498216206336 {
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
	l = *(*int64)(unsafe.Add(a, uint32(g+l4)))
	if uint64(l) < 18446743528248705024 {
		goto h
	}
	d = base.F64_convert_i32_s(base.I32_wrap_i64(l))
i:
	x = base.I64_reinterpret_f64(d)
	y = x & 9223372036854775807
	z = 9218868437227405312
	h = 0
	if base.B2i32(x == int64(-9223372036854775807-1))|base.B2i32(y == z)|base.B2i32(uint64(z) < uint64(y))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == h)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == h)|base.F64_ne(d, base.F64_trunc(d))) == h {
		goto j
	}
	if base.F64_ne(d, d) != 0 {
		goto k
	}
	C = d
l:
	A = base.I64_reinterpret_f64(C)
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	j = 1
	goto d
h:
	d = base.F64_reinterpret_i64(l)
	goto i
j:
	A = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto m
k:
	C = math.Float64frombits(uint64(0x7ff8000000000000))
	goto l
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
f:
	r = base.I32_wrap_i64(B)
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	n = *(*int64)(unsafe.Add(a, uint32(P-8)))
	if 18446743528248705024 <= uint64(n) {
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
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
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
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
	u = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto r
}
func Fn11018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, d, s, e, t, u, f, v, g, w, h, x, y int32
	var i, z, j, A, k, B, C, l, D, n, E, o int32
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		c = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		d = r - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			e = s - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		f = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		g = v - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			h = w - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 25837860
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		i = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		j = z - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			k = A - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		n = D - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			o = E - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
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
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, t, u, j, f, v, k, c, C, w, D, E, x, l int32
	var F, n, G, y, H, I, J, K, L, N, O, g, o, P, z, p int32
	var Q, A, q, R, r, S, T, U, V, W, X, Y, Z, h, s, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != l0+16 {
		goto i
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto j
	}
	z = d
	p = x
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Q << 2
	if A != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	m.StepsLeft = b
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto o
	}
	r = q & -2
	S = *(*int32)(unsafe.Add(a, uint32(r)+112))
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = *(*int32)(unsafe.Add(a, uint32(V)+968))
	if W != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, S+832)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto s
	}
	j = 1
t:
	f = j << 2
	m.StepsLeft = b - 1
	v = Fn1064(m, d, f)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto n
	}
	B = v
	goto f
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k&1 != 0 {
		goto v
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+74)) = uint8(E)
	goto a
s:
	if 268435455 < uint32(e) {
		goto u
	}
	i = 1
	t = 3
	u = e << (uint(t) % 32)
	j = e<<(uint(i)%32) | base.B2i32(uint32(t) < uint32(i<<(uint(0-base.I32_clz(u-i))%32)-u))
	goto t
v:
	c = k & -2
	if c != 0 {
		goto w
	}
x:
	goto a
w:
	C = *(*int32)(unsafe.Add(a, uint32(c)+160))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = C + w
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = D - w
	goto x
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 == 0 {
		goto y
	}
	n = l & -2
	G = *(*int32)(unsafe.Add(a, uint32(n)+112))
	y = 0
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+968))
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, G+832)
	a = m.M
	b = m.StepsLeft
	switch y {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(F)
	goto a
C:
	if o == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = P
	p = o
	goto k
g:
	goto C
c:
	o = 0
	goto g
d:
	if g != 0 {
		o = g
		goto g
	}
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	m.StepsLeft = b - 1
	O = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	g = O
	goto d
B:
	m.StepsLeft = b - 1
	N = Fn1064(m, y, l2)
	a = m.M
	b = m.StepsLeft
	g = N
	goto d
A:
	m.StepsLeft = b - 1
	L = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	g = L
	goto d
l:
	base.MemoryCopy(m, p, z, A)
	goto m
o:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(R)
	goto a
D:
	if s != 0 {
		B = s
		goto f
	}
	goto a
h:
	goto D
b:
	s = 0
	goto h
e:
	if h != 0 {
		s = h
		goto h
	}
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, r)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	Z = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	h = Z
	goto e
r:
	m.StepsLeft = b - 1
	Y = Fn1064(m, d, f)
	a = m.M
	b = m.StepsLeft
	h = Y
	goto e
q:
	m.StepsLeft = b - 1
	X = Fn1063(m, f, 1)
	a = m.M
	b = m.StepsLeft
	h = X
	goto e
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, g, q, r, h, d, i, j, k, s, t, u, v, l int32
	var w, n, e, x, y, f int32
	var z int64
	o = m.G0
	b = o - 48
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z != -506806140923 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = l2 + l1<<3
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p == q {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	j = b + 44
	k = *(*int32)(unsafe.Add(a, uint32(g+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != s {
		goto f
	}
a:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	w = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	n = Fn6851(m, l0, l3, j, b+20)
	a = m.M
	c = m.StepsLeft
	if n == l {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(n) | -498216206336
	e = 1
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	f = e
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	m.StepsLeft = c - 1
	Fn11038(m, l0, 15, b, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	m.StepsLeft = c - 1
	t = Fn6852(m, l0, b+28, l4, j)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if t == 0 {
		e = d
		goto b
	}
	goto a
	goto a
}
