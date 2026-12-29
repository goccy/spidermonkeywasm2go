//go:build !arm64 && !amd64

package p120

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p119"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, P, i, Q, ay, s, R, S, t, az, e, T, h, H, U, d int32
	var l, I, n, aA, f, aB, aC, u, v, aD, aE, w, aF, V, W, aG int32
	var X, Y, Z, aH, aa, aI, x, y, ab, ac, ad, z, o, ae, af, ag int32
	var ah, ai, A, B, J, aj, p, ak, C, al, j, q, aJ, aK, aL, aM int32
	var aN, aO, D, aP, am, aQ, E, F, k, c, aR, g, G, K, aS, an int32
	var aT, ao, aU, L, ap, aV, aW, aX, aq, aY, ar, aZ, N, as, a0, a1 int32
	var a2, a3, at, r, a4, a5, a6, au, av, aw, a7 int32
	var a8, a9, O int64
	_, _, _, _ = aF, aG, a5, a6
	ax = m.G0
	P = 16
	i = ax - P
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	Q = i + 8
	ay = m.G0
	s = ay - P
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0
	R = 4
	S = i + R
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	az = m.G0
	e = az - 32
	m.G0 = e
	T = e + 24
	h = *(*int32)(unsafe.Add(a, uint32(s+12)))
	H = h + R
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U == 0 {
		goto h
	}
	l = U
	n = H
	d = l
	I = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G0
	f = aA - 32
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = int32(*(*int8)(unsafe.Add(a, uint32(t)+11)))
	v = d + 16
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	aF = base.B2i32(w < 0)
	if w < 0 {
		goto i
	}
	V = w
j:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	if w < 0 {
		goto k
	}
	W = v
l:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	aG = base.B2i32(u < 0)
	if u < 0 {
		goto m
	}
	X = u
n:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	if u < 0 {
		goto o
	}
	Y = t
p:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a8
	Z = f + 16
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = f + 8
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(x) < uint32(y) {
		goto q
	}
	ab = y
r:
	m.StepsLeft = b - 1
	ac = Fn1011(m, aH, aI, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		z = ac
		goto d
	}
	if x == y {
		z = 0
		goto d
	}
	if uint32(y) < uint32(x) {
		goto s
	}
	ad = 1
t:
	z = ad
d:
	m.G0 = f + 32
	o = 0
	ae = base.I32_extend8_s(base.B2i32(o < z) - base.B2i32(z < o))
	af = base.B2i32(o < ae) - base.B2i32(ae < o)
	if af < o {
		goto u
	}
	if af == 0 {
		A = d
		B = I
		goto b
	}
	ah = d + 4
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 0 {
		l = ai
		n = ah
		d = l
		I = n
		goto c
	}
	A = d
	B = ah
b:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	J = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if aj != 0 {
		goto v
	}
	p = e + 12
	ak = 48
	m.StepsLeft = b - 1
	C = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if C|0 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	al = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	j = C + 16
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(q)+11)))
	if al <= aJ {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn618(m, j, aL, aM)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = O
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(J))) = D
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(aP)))
	if am != 0 {
		goto z
	}
	E = D
A:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(base.B2i32(E == F))
	k = E
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == F {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aR != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == c {
		goto B
	}
	if G == 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if aX != 0 {
		goto f
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(g == F))
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(aq)
	k = g
	goto e
h:
	A = H
	B = H
	goto b
i:
	V = aE
	goto j
k:
	W = aD
	goto l
m:
	X = aC
	goto n
o:
	Y = aB
	goto p
q:
	ab = x
	goto r
s:
	ad = -1
	goto t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag != 0 {
		l = ag
		n = d
		d = l
		I = n
		goto c
	}
	A = d
	B = d
	goto b
v:
	au = aj
	av = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(Q))) = au
	m.G0 = e + 32
	aw = 16
	m.G0 = s + aw
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + aw
	m.StepsLeft = b
	return a7 + 28
w:
	m.StepsLeft = b - 1
	Fn10870(m, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aK
	a9 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j))) = a9
	goto y
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if r != 0 {
		goto E
	}
F:
	au = a3
	av = 1
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	E = aQ
	goto A
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2 + 1
	goto D
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == k {
		goto H
	}
	N = g
	as = c
I:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(a0)
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(a1)
	m.StepsLeft = b - 1
	Fn172(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 0 {
		goto J
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aS == 0 {
		an = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(g == F))
		*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(an)
		k = g
		goto e
	}
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != k {
		goto K
	}
	L = g
	ap = c
L:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(aV)
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn173(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	m.StepsLeft = b - 1
	Fn172(m, c)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	L = aU
	ap = ao
	goto L
f:
	goto G
H:
	m.StepsLeft = b - 1
	Fn173(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	N = aZ
	as = ar
	goto I
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16)+4)))
	if a4 == 1 {
		goto M
	}
	if r == 0 {
		goto N
	}
g:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
N:
	goto F
M:
	m.StepsLeft = b - 1
	a5 = Fn610(m, r+28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn610(m, r+16)
	a = m.M
	b = m.StepsLeft
	goto g
	goto g
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var r, y, b, e, s, f, Q, c, R, S, h, i, T, U, j, V int32
	var z, A, W, B, C, D, X, E, Y, k, l, t, u, v, w, F int32
	var G, H, x, I, n, J, o, g, K, L, N, O, P, p, q int32
	var Z int64
	_, _ = V, W
	r = l1 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto e
	}
	e = y
	f = r
	b = e
	s = f
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	i = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	V = base.B2i32(j < 0)
	if j < 0 {
		goto f
	}
	z = j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	if j < 0 {
		goto h
	}
	A = i
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	W = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	B = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	if h < 0 {
		goto l
	}
	C = l2
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	D = c + 16
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	E = c + 8
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	k = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(k) < uint32(l) {
		goto n
	}
	t = l
o:
	u = 0
	if t == u {
		n = u
		goto c
	}
	v = X
	w = Y
	F = t
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if G == H {
		goto q
	}
	n = G - H
c:
	if n != 0 {
		o = n
		goto d
	}
	if k == l {
		o = 0
		goto d
	}
	if uint32(l) < uint32(k) {
		goto r
	}
	J = 1
s:
	o = J
d:
	m.G0 = c + 32
	g = 0
	K = base.I32_extend8_s(base.B2i32(g < o) - base.B2i32(o < g))
	L = base.B2i32(g < K) - base.B2i32(K < g)
	if L < g {
		goto t
	}
	if L == 0 {
		p = b
		q = s
		goto a
	}
	O = b + 4
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P != 0 {
		e = P
		f = O
		b = e
		s = f
		goto b
	}
	p = b
	q = O
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.StepsLeft = d
	return
e:
	p = r
	q = r
	goto a
f:
	z = U
	goto g
h:
	A = T
	goto i
j:
	B = S
	goto k
l:
	C = R
	goto m
n:
	t = k
	goto o
q:
	x = 1
	I = F - x
	if I != 0 {
		v = v + x
		w = w + x
		F = I
		goto p
	}
	n = u
	goto c
r:
	J = -1
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 0 {
		e = N
		f = b
		b = e
		s = f
		goto b
	}
	p = b
	q = b
	goto a
}
func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	k := m.StepsLeft
	a := m.M
	var F, y, G, l, n, f, b, H, c, o, t, I, z, J, g, u int32
	var p, K, A, L, d, B, N, O, h, v, q, P, Q, C, R, i int32
	var w, r, S, D, T, e, E, U, V, j, x, s, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l3
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(F)))
	if y != 0 {
		goto d
	}
	l = l3
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(base.B2i32(l == n))
	f = l
b:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	if f == n {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if H != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == b {
		goto f
	}
	if o == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if Q != 0 {
		goto c
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(c == n))
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(C)
	f = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = G
	goto e
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X + 1
	m.StepsLeft = k
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == f {
		goto h
	}
	e = c
	E = b
i:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(U)
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(V)
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	if x != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if W == e {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if I == 0 {
		z = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(c == n))
		*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(z)
		f = c
		goto b
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != f {
		goto o
	}
	d = c
	B = b
p:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(N)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(O)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P == d {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
t:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if u != 0 {
		goto u
	}
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K == b {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d = L
	B = A
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	goto t
c:
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S == b {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
B:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = T
	E = D
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	goto B
j:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	goto m
}
func Fn212(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g := m.M
	var G, l, f, H, n, t, u, v int32
	var w, o, x, e, a, y, c, i, j, d, h, k, I, p, q, z float64
	var J, K, L, N, A, r, B, O, C, D, P, Q, R float64
	var E, s, S, T, F int64
	G = m.G0
	l = G - 16
	m.G0 = l
	w = base.F64_sub(l0, base.F64_div(l2, float64(360)))
	o = base.F64_div(w, float64(365.2425))
	if base.F64_gt(o, float64(0)) != 0 {
		x = base.F64_add(o, float64(1))
	} else {
		x = o
	}
	f = base.I32_trunc_sat_f64_s(x)
	H = base.I32_rem_s(f, int32(25))
	E = base.I64_extend_i32_s(f)
	s = E + 2147483999
	S = base.I64_div_u_s(s, int64(100))
	T = base.I64_div_u_s(s, int64(400))
	n = f - 1820
	if 100 <= uint32(f-2051) {
		e = base.F64_convert_i32_s(f - 2000)
		if uint32(f-2006) < 45 {
			h = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(e, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(e, float64(0.005589)), e)), float64(86400))
		} else {
			if uint32(f-1987) < 19 {
				h = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(e, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(e, float64(-0.060374)), e)), base.F64_mul(base.F64_mul(base.F64_mul(e, float64(0.0017275)), e), e)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(e, float64(0.000651814)), e), e), e)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(e, float64(2.373599e-05)), e), e), e), e)), float64(86400))
			} else {
				if H != 0 {
					t = 3
				} else {
					t = 15
				}
				if t&f != 0 {
					F = 181
				} else {
					F = 182
				}
				a = base.F64_div(base.F64_add(base.F64_convert_i64_s(E*365-S+int64(uint64(s)>>2)+T+F-520765234), float64(-693596)), float64(36525))
				if uint32(f-1900) < 87 {
					h = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.000297)), float64(-2e-05)), base.F64_mul(a, base.F64_mul(a, float64(0.025184)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.181133))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.55304)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.861938))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.677066)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.212591)))))))))
				} else {
					if uint32(f-1800) < 100 {
						h = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.003844)), float64(-9e-06)), base.F64_mul(a, base.F64_mul(a, float64(0.083563)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.865736))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(4.867575)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(15.845535))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(31.332267)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(38.291999))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(28.316289)))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(11.636204))))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(2.043794))))))))))))
					} else {
						u = f - 1700
						if uint32(u) < 100 {
							i = base.F64_convert_i32_s(u)
							h = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(i, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(i, float64(0.003336121)), i)), base.F64_mul(base.F64_mul(base.F64_mul(i, float64(-2.66484e-05)), i), i)), float64(86400))
						} else {
							v = f - 1600
							if uint32(v) < 100 {
								j = base.F64_convert_i32_s(v)
								h = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(j, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(j, float64(-0.01532)), j)), base.F64_mul(base.F64_mul(base.F64_mul(j, float64(0.000140272128)), j), j)), float64(86400))
							} else {
								if uint32(f-500) < 1100 {
									d = base.F64_div(base.F64_convert_i32_s(f-1000), float64(100))
									h = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(d, float64(-556.01)), float64(1574.2)), base.F64_mul(d, base.F64_mul(d, float64(71.23472)))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.319781))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-0.8503463)))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-0.005050998))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.0083572073)))))))), float64(86400))
								} else {
									if 999 <= uint32(f+499) {
										y = base.F64_div(base.F64_convert_i32_s(n), float64(100))
										h = base.F64_div(base.F64_add(base.F64_mul(y, base.F64_mul(y, float64(32))), float64(-20)), float64(86400))
									} else {
										c = base.F64_div(base.F64_convert_i32_s(f), float64(100))
										h = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-1014.41)), float64(10583.6)), base.F64_mul(c, base.F64_mul(c, float64(33.78311)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-5.952053))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-0.1798452)))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.022174192))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.0090316521)))))))), float64(86400))
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		h = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-f), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(n*n), float64(10000)), float64(32)), float64(-20))), float64(86400))
	}
	k = base.F64_div(base.F64_add(base.F64_add(h, w), float64(-730120.5)), float64(36525))
	m.StepsLeft = b - 1
	I = Fn207(m, k)
	g = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(g, uint32(l)+8)) = 0
	p = float64(0)
	q = float64(0.017453292519943295)
	z = base.F64_mul(base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, p), float64(5.036111111111111e-07))), float64(-1.638888888888889e-07))), float64(-0.013004166666666666))), float64(23.43929111111111)), q)
	m.StepsLeft = b - 1
	J = Fn210(m, z)
	g = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn209(m, z)
	g = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn209(m, base.F64_mul(I, q))
	g = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn213(m, base.F64_add(base.F64_mul(J, p), base.F64_mul(K, L)))
	g = m.M
	b = m.StepsLeft
	A = float64(360)
	m.StepsLeft = b - 1
	r = Fn578(m, base.F64_mul(N, float64(57.29577951308232)), A)
	g = m.M
	b = m.StepsLeft
	B = base.F64_mul(l1, q)
	m.StepsLeft = b - 1
	O = Fn214(m, B)
	g = m.M
	b = m.StepsLeft
	if base.F64_lt(r, p) != 0 {
		C = base.F64_add(r, A)
	} else {
		C = r
	}
	D = base.F64_mul(C, float64(0.017453292519943295))
	m.StepsLeft = b - 1
	P = Fn214(m, D)
	g = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn210(m, D)
	g = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn210(m, B)
	g = m.M
	b = m.StepsLeft
	m.G0 = l + 16
	m.StepsLeft = b
	return base.F64_add(base.F64_mul(O, P), base.F64_div(float64(0.07845909572784494), base.F64_mul(Q, R)))
}
func Fn251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, q, r, s, g, h, t, u, i, j, k int32
	var d, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch n - 1 {
	case 0:
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		m.StepsLeft = b - 1
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 21518933, 12)
		a = m.M
		b = m.StepsLeft
		e = H
	case 1:
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		m.StepsLeft = b - 1
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 21518945, 8)
		a = m.M
		b = m.StepsLeft
		e = L
	default:
		f = 8
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + f
		o = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+12))
		m.StepsLeft = b - 1
		r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 21518920, 7)
		a = m.M
		b = m.StepsLeft
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(s)
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		g = 3
		h = 4
		m.StepsLeft = b - 1
		t = Fn253(m, c+f, 21518927, g, l0+h, 41)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		u = Fn253(m, t, 21518930, g, c+h, 42)
		a = m.M
		b = m.StepsLeft
		i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		k = 1
		if j&k|base.B2i32(i != k) != 0 {
			e = i | j
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if v&128 == 0 {
				w = *(*int32)(unsafe.Add(a, uint32(d)))
				x = *(*int32)(unsafe.Add(a, uint32(d)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				m.StepsLeft = b - 1
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 21519902, 2)
				a = m.M
				b = m.StepsLeft
				e = z
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(d)))
				B = *(*int32)(unsafe.Add(a, uint32(d)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				m.StepsLeft = b - 1
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 21519899, 1)
				a = m.M
				b = m.StepsLeft
				e = D
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn377(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, k, g, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, d, c, I, h, J int32
	var K, L, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 2 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < l {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if s != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if y != 0 {
		goto o
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if A != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if C != 0 {
		goto s
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if E != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if G != 0 {
		goto w
	}
x:
	d = g
y:
	if d == 25338986 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25338986
	c = d - 8
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		goto z
	}
A:
	if c == -1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = L - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto B
	}
C:
	d = f
	goto y
B:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto C
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, x, f, y, j, k, c, d, z, l, g, n, o, p, q int32
	var A, r, h, s, t, i, B, C, u, b, v, D int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l1) < uint32(x) {
		goto c
	}
	b = e - 2
a:
	if uint32(b) < uint32(e) {
		goto d
	}
	v = l0 + 44
e:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	return D
b:
	b = u + l1&15
	goto a
c:
	f = e - 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if y != 0 {
		goto f
	}
	j = 1020
g:
	k = int32(uint32(l1)>>14) + j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) <= uint32(k) {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+k<<1))))
	l = z + int32(uint32(l1)>>9)&31
	if uint32(c) <= uint32(l) {
		b = f
		goto a
	}
	g = int32(uint32(l1) >> 4)
	n = g & 31
	o = int32(*(*int16)(unsafe.Add(a, uint32(d+l<<1))))
	p = o & 65535
	if 0 <= o {
		goto h
	}
	r = e - 1
	h = p&32767 + (g&24 | int32(uint32(n)>>3))
	if uint32(c) <= uint32(h) {
		b = r
		goto a
	}
	s = g & 7
	t = s + h + 1
	if uint32(c) <= uint32(t) {
		b = r
		goto a
	}
	i = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(i)%32)))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+h<<(uint(i)%32)))))
	u = B | C<<(uint(s<<(uint(i)%32)+2)%32)&196608
	goto b
f:
	j = 64
	goto g
h:
	q = p + n
	if uint32(c) <= uint32(q) {
		b = f
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+q<<1))))
	u = A
	goto b
d:
	v = w + b<<1
	goto e
}
func Fn510(m *base.Module, l0 int32) int32 {
	var b, d, c, e, f, a int32
	if uint32(l0-3585) < 127 {
		goto c
	}
	b = l0 & 2097024
	if b == 3712 {
		goto d
	}
	if uint32(l0-4096) < 160 {
		goto e
	}
	d = 2
	if b == 6016 {
		a = d
		goto a
	}
	c = l0 & 2097120
	if c == 6624 {
		a = d
		goto a
	}
	if base.B2i32(l0&2097136 == 12784)|base.B2i32(b == 11904)|(base.B2i32(uint32(l0-12032) < 224)|base.B2i32(uint32(l0-12352) < 192))|(base.B2i32(uint32(l0-13008) < 47)|base.B2i32(uint32(l0-13312) < 6592)|base.B2i32(uint32(l0-19968) < 20992)) != 0 {
		goto b
	}
	if c == 43488 {
		goto f
	}
	if c == 43616 {
		a = 0
		goto a
	}
	if l0 == 127488 {
		goto b
	}
	e = l0 & 2097150
	if base.B2i32(e == 94192)|base.B2i32(e == 94178)|(base.B2i32(uint32(l0-63744) < 512)|base.B2i32(uint32(l0-65382) < 56))|base.B2i32(uint32(l0-110576) < 384) != 0 {
		goto b
	}
	if uint32(l0-131072) <= 64031 {
		a = 1
		goto a
	}
	if uint32(l0-196608) < 4944 {
		goto g
	}
	f = 5
h:
	a = f
a:
	return a
c:
	return 4
d:
	return 3
e:
	return 0
b:
	return 1
f:
	return 0
g:
	f = 1
	goto h
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, i, d, n, U, H, I, o, t, u, J, e, V, j, v, c int32
	var W, w, k, x, f, p, K, y, L, z, N, q, r, A, B, C int32
	var D, g, h, E, X, Y, l, O, Z, s, aa, P, F, Q, G, R int32
	var ab, S, ac int32
	_, _, _ = U, W, Z
	T = m.G0
	i = T - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = 32
	U = base.B2i32(uint32(n) < uint32(d))
	if uint32(n) < uint32(d) {
		goto e
	}
	H = n
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(d) {
		goto g
	}
	o = d
h:
	if uint32(H-o) < uint32(l3) {
		goto i
	}
	l = d
	O = I
j:
	Z = base.B2i32(32 < uint32(l))
	if 32 < uint32(l) {
		goto k
	}
	s = l
l:
	if uint32(s) < uint32(l1) {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 32 < uint32(l) {
		goto n
	}
	P = l0
o:
	F = l1<<1 + P
	Q = 1
	G = l3 << (uint(Q) % 32)
	R = (s - l1) << (uint(Q) % 32)
	if R != 0 {
		goto p
	}
q:
	if G != 0 {
		goto r
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 32 < uint32(ab) {
		goto t
	}
	S = 64
u:
	*(*int32)(unsafe.Add(a, uint32(l0+S))) = l3 + s
	m.G0 = i + 16
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn197(m, 25311848, 61, 25311880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn193(m, E, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = d
	goto f
g:
	o = I
	goto h
i:
	t = l3 + o
	if uint32(t) < uint32(o) {
		goto b
	}
	if 2 <= uint32(t) {
		goto w
	}
	u = 0
x:
	if u == -1 {
		goto b
	}
	J = i + 8
	e = u + 1
	V = m.G0
	j = V - 16
	m.G0 = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = base.B2i32(32 < uint32(c))
	if 32 < uint32(c) {
		goto y
	}
	w = c
z:
	if uint32(w) <= uint32(e) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = Y
	O = X
	goto j
b:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	u = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(t-1)) % 32))
	goto x
C:
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E == -2147483647 {
		goto B
	}
	if E != 0 {
		goto v
	}
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	m.G0 = j + 16
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	g = C
	h = -2147483647
	goto a
y:
	w = v
	goto z
A:
	if 32 < uint32(c) {
		goto D
	}
	k = 32
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 33 <= uint32(e) {
		goto F
	}
	K = -2147483647
	if uint32(c) < 33 {
		A = c
		B = K
		goto d
	}
	y = v << 1
	if y != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	L = k << 1
	if base.B2i32(uint32(L) < 2147483647)&base.B2i32(0 <= k) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, j+8, 25311832, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	k = c
	goto E
d:
	g = A
	h = B
	goto a
I:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	A = y
	B = K
	goto d
J:
	if 2147483646 < uint32(f) {
		goto K
	}
	if 33 <= uint32(c) {
		goto L
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto M
	}
N:
	g = f
	h = 2
	goto a
F:
	if e == c {
		A = c
		B = -2147483647
		goto d
	}
	f = e << 1
	p = 0
	if p <= e {
		goto J
	}
	g = f
	h = p
	goto a
G:
	base.MemoryCopy(m, l0, x, y)
	goto H
K:
	g = f
	h = p
	goto a
M:
	r = c << 1
	if r == 0 {
		C = r
		D = q
		goto c
	}
	base.MemoryCopy(m, q, l0, r)
	C = r
	D = q
	goto c
L:
	z = k << 1
	if base.B2i32(k < 0)|base.B2i32(2147483647 <= uint32(z)) != 0 {
		g = z
		h = p
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn1064(m, x, f)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto N
	}
	C = z
	D = N
	goto c
k:
	s = O
	goto l
n:
	P = aa
	goto o
p:
	base.MemoryCopy(m, F+G, F, R)
	goto q
r:
	base.MemoryCopy(m, F, l2, G)
	goto s
t:
	S = 4
	goto u
}
func Fn688(m *base.Module, l0 int32, l1 int32) int32 {
	var W uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, e, Y, c, Z, aa, l, ab, n, ac, ad, ae, af, o, ag int32
	var ah, ai, B, C, aj, D, p, ak, i, al, q, am, r, an, g, E int32
	var ao, F, G, H, f, I, ap, J, aq, K, L, ar, s, as, t, at int32
	var au, av, aw, u, ax, ay, az, N, O, aA, P, v, aB, j, aC, w int32
	var x, y, aD, aE, aF, Q, R, S, k, T, aG, aH, aI, z, aJ, A int32
	var aK, aL, U, aM, V, aN, aO, aP, h int32
	_ = aF
	d = l1
	X = m.G0
	e = X - 32
	m.G0 = e
	if d == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if Y == 1 {
		goto k
	}
	S = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	k = e + 20
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.StepsLeft = b - 1
	z = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, T, aG, k, S, e+12, e+24, e+32, e+16)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ == k {
		goto a
	}
	if z == 3 {
		goto m
	}
	if 1 < uint32(z) {
		goto a
	}
	U = e + 24
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = aM - U
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aO = Fn985(m, U, 1, V, aN)
	a = m.M
	b = m.StepsLeft
	if aO != V {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 1 {
		k = aP
		goto l
	}
	h = d
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return h
j:
	h = 0
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if Z < 0 {
		goto n
	}
	am = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(am+52)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if r == an&-1073741825 {
		goto o
	}
	g = c + 68
	E = 0
	ao = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(E), base.Ui32(r)))
	if ao == E {
		goto e
	}
	F = 0
	G = r | 1073741824
	H = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(F), base.Ui32(G)))
	if H == F {
		goto e
	}
	f = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f&1073741824 == 0 {
		goto q
	}
	J = f
r:
	m.StepsLeft = b - 1
	Fn1032(m, g, 0, J)
	a = m.M
	b = m.StepsLeft
s:
	aq = 0
	K = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(aq), base.Ui32(G)))
	if K != 0 {
		f = K
		goto p
	}
e:
	L = 1
t:
	ar = m.G0
	s = ar - 16
	m.G0 = s
	as = m.G1
	t = as + 52
	at = *(*int32)(unsafe.Add(a, uint32(t)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if au <= 0 {
		goto u
	}
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = av
	if uint32(d) <= 127 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(N+4) < uint32(az) {
		goto x
	}
	P = s + 12
	m.StepsLeft = b - 1
	v = Fn978(m, P, d)
	a = m.M
	b = m.StepsLeft
	if v < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aB = Fn984(m, P, v, c)
	a = m.M
	b = m.StepsLeft
	if uint32(aB) < uint32(v) {
		goto c
	}
	j = d
f:
	if j != -1 {
		w = j
		goto g
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC | 32
	w = -1
g:
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = at
	m.G0 = s + 16
	if L != 0 {
		goto y
	}
z:
	Q = w
A:
	if Q == -1 {
		goto B
	}
	R = d
C:
	h = R
	goto b
n:
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = m.G1
	n = ab + 52
	ac = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ad <= 0 {
		goto D
	}
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = ae
	if uint32(d) <= 127 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B+4) < uint32(ai) {
		goto G
	}
	D = l + 12
	m.StepsLeft = b - 1
	p = Fn978(m, D, d)
	a = m.M
	b = m.StepsLeft
	if p < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn984(m, D, p, c)
	a = m.M
	b = m.StepsLeft
	if uint32(ak) < uint32(p) {
		goto d
	}
	i = d
h:
	if i != -1 {
		q = i
		goto i
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al | 32
	q = -1
i:
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = ac
	m.G0 = l + 16
	Q = q
	goto A
D:
	m.StepsLeft = b - 1
	Fn983(m, c)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == af {
		goto H
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != ag {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = o + 1
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
		q = d
		goto i
	}
H:
	m.StepsLeft = b - 1
	ah = Fn975(m, c, d)
	a = m.M
	b = m.StepsLeft
	i = ah
	goto h
G:
	m.StepsLeft = b - 1
	C = Fn978(m, B, d)
	a = m.M
	b = m.StepsLeft
	if C < 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj + C
	i = d
	goto h
o:
	L = 0
	goto t
q:
	I = f | 1073741824
	ap = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(f), base.Ui32(I)))
	if f != ap {
		goto s
	}
	J = I
	goto r
u:
	m.StepsLeft = b - 1
	Fn983(m, c)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == aw {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != ax {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = u + 1
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
		w = d
		goto g
	}
I:
	m.StepsLeft = b - 1
	ay = Fn975(m, c, d)
	a = m.M
	b = m.StepsLeft
	j = ay
	goto f
x:
	m.StepsLeft = b - 1
	O = Fn978(m, N, d)
	a = m.M
	b = m.StepsLeft
	if O < 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + O
	j = d
	goto f
y:
	x = c + 68
J:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = 0
	aE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(y), base.Ui32(aD)))
	if y != aE {
		goto J
	}
	if y&1073741824 != 0 {
		goto K
	}
L:
	goto z
K:
	aF = base.AtomicNotify(m, x, int32(0), int32(1))
	goto L
B:
	R = -1
	goto C
M:
	h = -1
	goto b
a:
	goto M
m:
	A = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aL = Fn985(m, k, A, A, aK)
	a = m.M
	b = m.StepsLeft
	if aL == A {
		h = d
		goto b
	}
	goto a
	goto a
}
func Fn926(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ao, ap, e, aq, F, j, ar, k, G, H, I, J, f, c, as int32
	var K, at, L, N, l, O, n, P, Q, o, R, d, u, S, v, T int32
	var U, V, w, x, W, y, X, p, Y, g, q, r, au, z, Z, A int32
	var s, aa, ab, B, t, C, D, ac, ad, E, ae, af, ag, ah, ai, aj int32
	var av, ak, al, aw, am, h int32
	var an int64
	i = 0
	ao = *(*int32)(unsafe.Add(b, _consts[0]))
	if ao == -1 {
		goto k
	}
l:
	if l0&3 == 0 {
		d = l0
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N == 0 {
		goto m
	}
	if N != 61 {
		goto n
	}
	q = l0
d:
	if l0 == q {
		goto o
	}
	r = q - l0
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0+r))))
	if au != 0 {
		h = i
		goto c
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if z == 0 {
		h = i
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(z)))
	if Z == 0 {
		h = i
		goto c
	}
	A = z + 4
	s = Z
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		goto q
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aa == 0 {
		goto r
	}
	ab = 1
	B = l0 + ab
	t = s
	C = r - ab
	D = aa
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 0
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(C == ac)|(base.B2i32(D != ad)|base.B2i32(ad == ac)) != 0 {
		ag = t
		ah = D
		goto t
	}
	E = 1
	ae = t + E
	af = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if af != 0 {
		B = B + E
		t = ae
		C = C - E
		D = af
		goto s
	}
	ag = ae
	ah = 0
t:
	ai = ag
	aj = ah
u:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	ak = aj - av
v:
	if ak == 0 {
		goto w
	}
e:
	am = *(*int32)(unsafe.Add(b, uint32(A)))
	if am != 0 {
		A = A + 4
		s = am
		goto p
	}
	h = i
c:
	m.StepsLeft = a
	return h
k:
	ap = m.G0
	e = ap - 16
	m.G0 = e
	m.StepsLeft = a - 1
	aq = m.Wasi_snapshot_preview1.Environ_sizes_get(m, e+12, e+8)
	b = m.M
	a = m.StepsLeft
	if aq&65535 == 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn923(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(b, _consts[0])) = L
	m.G0 = e + 16
	goto l
x:
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if F == 0 {
		goto z
	}
	j = F + 1
	if j == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	k = Fn1061(m, ar)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	G = 4
	H = 0
	if j == H {
		f = H
		goto h
	}
	an = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(G)
	I = base.I32_wrap_i64(an)
	if uint32(j|G) < 65536 {
		f = I
		goto h
	}
	if base.I32_wrap_i64(int64(uint64(an)>>32)) != 0 {
		goto A
	}
	J = I
B:
	f = J
h:
	m.StepsLeft = a - 1
	c = Fn1061(m, f)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	K = 0
	if base.B2i32(as&3 == K)|base.B2i32(f == K) != 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), f)
i:
	if c != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn1062(m, k)
	b = m.M
	a = m.StepsLeft
g:
	m.StepsLeft = a - 1
	Fn923(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	L = 25948580
	goto f
C:
	m.StepsLeft = a - 1
	at = m.Wasi_snapshot_preview1.Environ_get(m, c, k)
	b = m.M
	a = m.StepsLeft
	if at&65535 == 0 {
		L = c
		goto f
	}
	m.StepsLeft = a - 1
	Fn1062(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto y
A:
	J = -1
	goto B
b:
	q = g
	goto d
a:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	S = -2139062144
	if (16843008-u|u)&S != S {
		y = d
		goto j
	}
	v = d
	T = u
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T ^ 1027423549
	V = -2139062144
	if (16843008-U|U)&V != V {
		y = v
		goto j
	}
	w = v + 4
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	W = -2139062144
	if (16843008-x|x)&W == W {
		v = w
		T = x
		goto D
	}
	y = w
j:
	X = y - 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = X + 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Y == 0 {
		g = p
		goto b
	}
	if Y != 61 {
		X = p
		goto E
	}
	g = p
	goto b
n:
	l = l0 + 1
	if l&3 == 0 {
		goto F
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(O == 0)|base.B2i32(O == 61) != 0 {
		g = l
		goto b
	}
	n = l0 + 2
	if n&3 == 0 {
		goto G
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(P == 0)|base.B2i32(P == 61) != 0 {
		g = n
		goto b
	}
	Q = 3
	o = l0 + Q
	if o&Q == 0 {
		goto H
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(R == 0)|base.B2i32(R == 61) != 0 {
		g = o
		goto b
	}
	d = l0 + 4
	goto a
m:
	q = l0
	goto d
F:
	d = l
	goto a
G:
	d = n
	goto a
H:
	d = o
	goto a
o:
	m.StepsLeft = a
	return 0
I:
	h = al + 1
	goto c
q:
	ak = 0
	goto v
r:
	ai = s
	aj = 0
	goto u
w:
	al = s + r
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if aw == 61 {
		goto I
	}
	goto e
	goto e
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, p, q, r, g, e, h, i, j, f, s, k, l, n, t int32
	var o, u, b int32
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = base.I32_extend8_s(c)
	if 0 <= d {
		goto d
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p+52)+92))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto e
	}
	g = c - 194
	if 50 < uint32(g) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[1])))
	h = 6
	if base.B2i32(e<<(uint(l2*h-h)%32) < 0)&base.B2i32(uint32(l2) <= 3) != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = int32(uint32(i) >> 3)
	if 7 < uint32(j-16|(j+e>>26)) {
		goto a
	}
	f = i - 128 | e<<6
	if 0 <= f {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	k = s - 128
	if 63 < uint32(k) {
		goto a
	}
	l = f << 6
	n = k | l
	if 0 <= l {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	o = t - 128
	if 63 < uint32(o) {
		goto a
	}
	if l0 == 0 {
		b = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | n<<6
	return 4
c:
	return 0
b:
	return b
a:
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u+40))) = 25
	b = -1
	goto b
d:
	if l0 != 0 {
		goto h
	}
i:
	return base.B2i32(d != 0)
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto i
e:
	if l0 == 0 {
		b = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d & 57343
	return 1
f:
	if l0 == 0 {
		b = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return 2
g:
	if l0 == 0 {
		b = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return 3
}
func Fn965(m *base.Module, l0 int32) int32 {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, aa, ab, j, ac, ad, ae, k, y, c, l, af, ag, n, ah int32
	var g, z, ai, A, B, C, d, D, aj, E, ak, F, G, H, al, am int32
	var an, o, p, q, ao, ap, aq, I, J, ar, as, i, at, au, av, aw int32
	var r, ax, h, K, ay, L, N, O, e, P, az, Q, aA, R, S, s int32
	var aB, aC, aD, T, aE, aF, aG, U, V, W, aH, t, X, u, v, aI int32
	var aJ, aK, w int32
	var aL, Y int64
	_, _, _, _, _ = aq, au, aF, aK, aL
	x = 0
	if l0 == x {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if av < 0 {
		goto h
	}
	aw = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aw+52)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == ax&-1073741825 {
		goto i
	}
	h = l0 + 68
	K = 0
	ay = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(K), base.Ui32(r)))
	if ay == K {
		goto a
	}
	L = 0
	N = r | 1073741824
	O = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(L), base.Ui32(N)))
	if O == L {
		goto a
	}
	e = O
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&1073741824 == 0 {
		goto k
	}
	Q = e
l:
	m.StepsLeft = b - 1
	Fn1032(m, h, 0, Q)
	a = m.M
	b = m.StepsLeft
m:
	aA = 0
	R = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(aA), base.Ui32(N)))
	if R != 0 {
		e = R
		goto j
	}
a:
	S = 1
n:
	s = S
o:
	aB = base.B2i32(s == 0)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == aD {
		goto b
	}
	T = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, T, T)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aG != 0 {
		goto b
	}
	U = -1
	if aB == 0 {
		X = U
		goto c
	}
	w = U
d:
	m.StepsLeft = b
	return w
g:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if Z != 0 {
		goto p
	}
	j = x
q:
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if ac != 0 {
		goto r
	}
	k = j
s:
	m.StepsLeft = b - 1
	Fn1029(m, 25950272)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if y != 0 {
		goto t
	}
	J = k
u:
	ar = 25950272
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	if 0 <= as {
		goto e
	}
v:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	at = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(i), base.Ui32(i+2147483647)))
	if i != at {
		goto v
	}
	if i == -2147483647 {
		goto e
	}
	au = base.AtomicNotify(m, ar, int32(0), int32(1))
e:
	m.StepsLeft = b
	return J
p:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ab = Fn965(m, aa)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ae = Fn965(m, ad)
	a = m.M
	b = m.StepsLeft
	k = ae | j
	goto s
t:
	c = y
	l = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if af < 0 {
		goto x
	}
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag+52)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if n == ah&-1073741825 {
		goto y
	}
	g = c + 68
	z = 0
	ai = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(z), base.Ui32(n)))
	if ai == z {
		goto f
	}
	A = 0
	B = n | 1073741824
	C = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(A), base.Ui32(B)))
	if C == A {
		goto f
	}
	d = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d&1073741824 == 0 {
		goto A
	}
	E = d
B:
	m.StepsLeft = b - 1
	Fn1032(m, g, 0, E)
	a = m.M
	b = m.StepsLeft
C:
	ak = 0
	F = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(ak), base.Ui32(B)))
	if F != 0 {
		d = F
		goto z
	}
f:
	G = 1
D:
	H = G
E:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if al != am {
		goto F
	}
	o = l
G:
	if base.B2i32(H == 0) == 0 {
		goto H
	}
I:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if I != 0 {
		c = I
		l = o
		goto w
	}
	J = o
	goto u
x:
	H = 0
	goto E
y:
	G = 0
	goto D
A:
	D = d | 1073741824
	aj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(d), base.Ui32(D)))
	if d != aj {
		goto C
	}
	E = D
	goto B
F:
	m.StepsLeft = b - 1
	an = Fn965(m, c)
	a = m.M
	b = m.StepsLeft
	o = an | l
	goto G
H:
	p = c + 68
J:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = 0
	ap = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(ao)))
	if q != ap {
		goto J
	}
	if q&1073741824 != 0 {
		goto K
	}
L:
	goto I
K:
	aq = base.AtomicNotify(m, p, int32(0), int32(1))
	goto L
h:
	s = 0
	goto o
i:
	S = 0
	goto n
k:
	P = e | 1073741824
	az = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(e), base.Ui32(P)))
	if e != az {
		goto m
	}
	Q = P
	goto l
c:
	u = l0 + 68
M:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = 0
	aJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v), base.Ui32(aI)))
	if v != aJ {
		goto M
	}
	if v&1073741824 != 0 {
		goto N
	}
O:
	w = X
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != W {
		goto P
	}
Q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	if s == 0 {
		w = t
		goto d
	}
	X = t
	goto c
P:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	aL = m.T0[aH].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(V-W), 1)
	a = m.M
	b = m.StepsLeft
	goto Q
N:
	aK = base.AtomicNotify(m, u, int32(0), int32(1))
	goto O
}
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, l, g, n, h, o, i, j, p, k int32
	var q, r, s, t, u, v, w int64
	var x float64
	_ = n
	switch l1 - 9 {
	case 0:
		goto a
	case 1, 4, 14:
		goto b
	case 2, 5, 11, 15:
		goto c
	case 3, 10, 12, 13:
		goto d
	case 6:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	case 9:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	default:
	}
k:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = (p + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 8
	w = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
	v = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
	u = int64(*(*int32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.StepsLeft = b
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto k
j:
	m.StepsLeft = b - 1
	n = Fn977(m, 8635263, 25925896)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = (l + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 8
	x = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	m.StepsLeft = b
	return
h:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 4
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.StepsLeft = b
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 4
	s = int64(*(*int8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 4
	r = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 4
	q = int64(*(*int16)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b
	return
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, A, b, c, B, k, l, C, n, o, e, p, D, E, g, F int32
	var G, H, I, h, J, K, q, r, L, N, O, s, t, u, P, v int32
	var Q, R, S, T, U, V int32
	var i, W, X, Y, w, Z, j, x, y, z, aa, ab int64
	f = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k = 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b + k
	i = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 56
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	l = c + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	w = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | w
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + n
	o = b + 24
	e = b + 32
	p = 8
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(D-n))) = Z
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(E-p))) = j
	if j&-4294967296 != w {
		goto b
	}
	g = base.I32_wrap_i64(j)
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if I&2 == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x&-4294967296 != -498216206336 {
		goto a
	}
	h = base.I32_wrap_i64(x)
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q != 25515568)&base.B2i32(q != 25515592) != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if y&96 != 0 {
		goto a
	}
	r = base.I32_wrap_i64(y)
	if r&128|base.B2i32(r&7 == 6) != 0 {
		goto a
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if z == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))+8)))
	if L&14 == 0 {
		goto b
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(g+56)))
	s = *(*int32)(unsafe.Add(a, uint32(O)+840))
	if s != 0 {
		goto c
	}
	t = g
d:
	*(*int64)(unsafe.Add(a, uint32(N-8))) = base.I64_extend_i32_u(t) | -498216206336
b:
	m.StepsLeft = d - 1
	u = Fn5155(m, c, e, 0, f)
	a = m.M
	d = m.StepsLeft
	if u != 0 {
		goto e
	}
f:
	if u != 0 {
		goto g
	}
	v = f
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = b + 96
	m.StepsLeft = d
	return v
c:
	t = s
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int64)(unsafe.Add(a, uint32(P-16)))
	*(*int64)(unsafe.Add(a, uint32(b+p))) = aa
	goto f
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	v = 1
	goto h
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, l, Y, Z, n, x, y, aa, o, ab, p, i, ac, q, j int32
	var ad, r, z, A, ae, B, C, af, ag, ah, f, D, ai, E, F, g int32
	var G, aj, ak, H, al, am, I, J, K, L, N, k, s, an, ao, ap int32
	var aq, ar, O, as, d, at, P, Q, au, av, R, t, S, aw, T, ax int32
	var ay, az, aA, e, U, V, u int32
	var v, h, W, w int64
	_ = ai
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 16
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(v == -506806140923))
	if v&-4294967296 != -498216206336 {
		goto d
	}
	l = base.I32_wrap_i64(v)
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = 0
	if base.B2i32(base.B2i32(n == 25358440)|base.B2i32(n == 25358528) == x)&base.B2i32(n != 25358416) == x {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if aq&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn5044(m, l0, 498, 506, c+12)
	a = m.M
	b = m.StepsLeft
	u = ar
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return u
d:
	O = c + 12
	as = m.G0
	d = as - 32
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 16
	W = *(*int64)(unsafe.Add(a, uint32(P)))
	if W&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	t = Fn6416(m, l0, 1, P, 25355324)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	u = 0
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	y = 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	o = 0
	m.StepsLeft = b - 1
	ab = Fn1254(m, l0, c+44, c+y, c+24)
	a = m.M
	b = m.StepsLeft
	if ab == o {
		s = o
		goto f
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = 0
	if h == 0 {
		goto k
	}
	ai = base.B2i32(uint64(h) < 4294967296)
	if uint64(h) < 4294967296 {
		goto l
	}
	E = 2
m:
	F = 0
	m.StepsLeft = b - 1
	g = Fn5350(m, l0, E, F, p)
	a = m.M
	b = m.StepsLeft
	if g == F {
		N = p
		goto n
	}
	G = g + 8
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ak) < 3 {
		goto o
	}
	H = aj
p:
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(h)
	if uint64(h) < 4294967296 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(am) < 3 {
		goto r
	}
	I = al
s:
	J = I
	K = base.I32_wrap_i64(int64(uint64(h) >> 32))
	L = g
t:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	N = L
n:
	k = N
g:
	if k == 0 {
		s = o
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(k) | -493921239040
	s = 1
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	u = s
	goto e
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1313)))
	if uint32(p) < uint32(ac) {
		goto u
	}
	m.StepsLeft = b - 1
	ah = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = ah
c:
	if f == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	D = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(D))
	J = f
	K = D
	L = f
	goto t
u:
	q = i + 1424
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	z = r + 24
	if !(uint32(z) <= uint32(ad)) {
		m.StepsLeft = b - 1
		ag = Fn3395(m, l0, 1, 42, 16, q)
		a = m.M
		b = m.StepsLeft
		f = ag
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	A = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = q | A
	ae = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	B = ae + A
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = B
	C = r + 8
	if B != 200 {
		f = C
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = q
	f = C
	goto c
v:
	k = 0
	goto g
l:
	E = 1
	goto m
o:
	H = G
	goto p
q:
	k = g
	goto g
r:
	I = G
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	S = Fn5683(m, l0, Q, d+28)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto x
	}
y:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	if U == V {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	Q = base.I32_wrap_i64(W)
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	R = *(*int32)(unsafe.Add(a, uint32(av)))
	if base.B2i32(R == 25515568)|base.B2i32(R == 25515592) != 0 {
		goto w
	}
	goto j
x:
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	w = *(*int64)(unsafe.Add(a, uint32(aw-8)))
	if 18446743528248705024 <= uint64(w) {
		goto z
	}
	T = 0
A:
	switch T {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 10:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	case 15:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto y
D:
	e = 8477382
	goto a
E:
	e = 8534366
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
	goto a
G:
	e = 8411591
	goto a
I:
	e = 8479425
	goto a
H:
	e = 8493787
	goto a
B:
	e = 8480040
	goto a
C:
	e = 8529440
	goto a
z:
	T = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto A
}
func Fn1318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, p, c, E, F, G, H, q, I, J, d, K, r, L, N int32
	var O, s, P, Q, R, S, T, h, t, e, u, f, U, V, W, X int32
	var i, j, k, v, Y, Z, w, x, aa, ab, y, ac, ad, l, n, o int32
	var z, A, B, C int64
	_ = I
	g = 0
	D = m.G0
	p = 32
	c = D - p
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+2160))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	I = 8637760
	J = m.G0
	d = J - p
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r == g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	T = Fn5881(m, l0, 25515568, Q, r, S, R)
	a = m.M
	b = m.StepsLeft
	h = T
e:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	if h != 0 {
		goto a
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = d + 32
	if f != 0 {
		goto f
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if f == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v&16384 != 0 {
		l = f
		n = j
		o = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = 31
	m.StepsLeft = b - 1
	aa = Fn5878(m, l0, c+16, v|16384, Z, int32(uint32(w)>>6)&(w<<27>>(uint(x)%32))&x)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != 0 {
		goto i
	}
	y = 0
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = y
	n = ad
	o = ac
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = c + 32
	m.StepsLeft = b
	return l
a:
	t = 0
	m.StepsLeft = b - 1
	e = Fn3237(m, l0, g, 1, d+20)
	a = m.M
	b = m.StepsLeft
	if e == t {
		f = t
		goto b
	}
	z = base.I64_extend_i32_u(int32(65792))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = z | -541165879296
	if base.B2i32(z&96 == 0) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(483))
	m.StepsLeft = b - 1
	Fn1206(m, e, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if u != 0 {
		goto m
	}
n:
	f = e
	goto b
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(L)+72))
	O = *(*int32)(unsafe.Add(a, uint32(N+56)))
	s = *(*int32)(unsafe.Add(a, uint32(O+904)))
	if s == 0 {
		m.StepsLeft = b - 1
		P = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		h = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	goto a
k:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = A
	B = int64(*(*uint32)(unsafe.Add(a, _consts[9])))
	if B == A {
		goto o
	}
	C = B | -498216206336
p:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	m.StepsLeft = b - 1
	Fn1206(m, e, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto l
o:
	C = -532575944704
	goto p
m:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(u) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, e, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto n
f:
	*(*int64)(unsafe.Add(a, uint32(f+32))) = 25430936
	goto g
h:
	l = 0
	n = j
	o = i
	goto c
i:
	y = ab
	goto j
}
func Fn1426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, y, d, ao, ap, aq, z, A, B, C, D, e, h, o, E, i int32
	var ar, as, c, at, j, F, p, G, k, H, I, J, K, q, L, N int32
	var O, au, P, Q, R, S, T, r, s, t, U, av, V, W, X, u int32
	var v, Y, aw, ax, Z, aa, ay, az, l, aA, f, g, ab, aB, ac, n int32
	var ad, aC, w, ae, aD, af, ag, ah, aE, x, ai, aF, aj, ak, aG, aH int32
	var aI, aJ, aK, al, am int32
	_ = aA
	an = m.G0
	y = 16
	d = an - y
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l1 + y
	if z == A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4294967296
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
g:
	B = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = D
	h = B
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
d:
	al = 4
	am = e + al
	if uint32(am) < uint32(D+C<<2) {
		e = am
		h = h + al
		goto h
	}
	goto c
i:
	E = o & -1048576
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ar != 1 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if as == e {
		goto j
	}
	c = i + 128
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = -2
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	G = p * -480352335
	if uint32(G) <= 1 {
		goto k
	}
	k = G & F
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	I = int32(uint32(k) >> (uint(H) % 32))
	J = I << 2
	K = j + J
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if q == 0 {
		goto a
	}
	L = 32 - H
	if j != 0 {
		goto m
	}
	N = 0
n:
	O = j + N<<2
	if k == q&-2 {
		goto o
	}
p:
	P = -1
	Q = int32(int64(P<<(uint(L)%32)) ^ int64(P))
	R = Q & (I + 1)
	S = j + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		goto a
	}
	r = 2
	s = T
	t = R
	U = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s&-2 {
		goto r
	}
s:
	V = (r + t) & Q
	W = j + V<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		r = r + 1
		s = X
		t = V
		U = W
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	g = f + 128
	ab = d + 12
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aB != 1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+256))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ad != 0 {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if ah != 0 {
		goto v
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aG != 0 {
		goto x
	}
e:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(aJ) < uint32(aK) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 20)
	a = m.M
	b = m.StepsLeft
b:
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 0
	goto a
k:
	k = F
	goto l
m:
	N = int32(1) << (uint(L) % 32)
	goto n
f:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = 1
	aa = ax - Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != 0 {
		goto A
	}
	l = 0
B:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(aa)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	au = *(*int32)(unsafe.Add(a, uint32(J+O)))
	if au == p {
		u = q
		v = K
		goto f
	}
	goto p
r:
	av = *(*int32)(unsafe.Add(a, uint32(O+t<<2)))
	if av == p {
		u = s
		v = U
		goto f
	}
	goto s
y:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + Y
	goto z
A:
	l = Z << (uint(32-ay) % 32)
	goto B
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = aC
	ae = ad << 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ac-aD) <= 1048575 {
		goto b
	}
	af = 4
	ag = ae - af
	if ag != 0 {
		w = w + af
		ae = ag
		goto D
	}
	goto u
v:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+80))
	x = aE
	ai = ah << 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ac-aF) <= 1048575 {
		goto b
	}
	aj = 4
	ak = ai - aj
	if ak != 0 {
		x = x + aj
		ai = ak
		goto E
	}
	goto w
x:
	m.StepsLeft = b - 1
	aH = Fn1535(m, g, f+156)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto C
	}
	goto e
	goto e
}
func Fn1431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, l, x, Z, e, d, i, y, n, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, z, o, A, f, aj, ak, c, al, g, B, p, C, j int32
	var D, E, F, G, q, H, I, J, am, K, L, N, O, P, r, s int32
	var t, Q, an, R, S, T, u, v, U, ao, ap, V, W, aq, ar, k int32
	var as, X, at, w int32
	_ = as
	Y = m.G0
	h = Y - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		goto d
	}
	w = l
e:
	if l0+12 != w {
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
	Z = m.G1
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if ak == e {
		goto k
	}
	c = f + 128
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = at
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		o = d
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ac == 1 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, d, ai)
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
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if ae != af {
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
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = ap - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if am == p {
		u = q
		v = G
		goto c
	}
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if an == p {
		u = s
		v = Q
		goto c
	}
	goto t
w:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + U
	goto x
y:
	k = V << (uint(32-aq) % 32)
	goto z
f:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, j, k, l, e, n, o int32
	var f, g, p, h, i, q int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446743571198377984 <= uint64(f) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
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
			g = *(*int64)(unsafe.Add(a, uint32(b)+24))
			p = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if g == p {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
			}
		}
		l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		e = l + 1
	} else {
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if uint64(h) < 18446743571198377984 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
		n = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if o == 0 {
		} else {
			i = *(*int64)(unsafe.Add(a, uint32(b)+24))
			q = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if i == q {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, g, z, A, B, o, C, D, E, i, F, G, H, I, J int32
	var p, q, j, K, L, N, O, e, r, P, s, Q, R, S, T, U int32
	var V, c, k, W, t, X, u, v, Y, Z, w, x, aa, ab, h, f int32
	var ac, ad, ae, af, ag, l, ah, ai, aj int32
	var ak, n int64
	_, _, _ = D, G, ah
	y = m.G0
	d = y - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g != 0 {
		goto d
	}
e:
	p = l2 + 16
	if l1 != 0 {
		goto f
	}
	q = 8637704
g:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if ak<<32 == -498216206336 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto j
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
d:
	z = 8554443
	A = 8554367
	B = d + 12
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(C) <= uint32(o) {
		goto l
	}
m:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	i = E + o*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(J))
	goto e
l:
	m.StepsLeft = b - 1
	Fn5250(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = p
	goto g
h:
	if l1 == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 12
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25380776 {
		n = -515396075519
		goto c
	}
	e = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if P&48 != 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Q != 25437567 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+672))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == U {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if V != 0 {
		h = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		h = c
		goto a
	}
	k = c & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 0 {
		h = c
		goto a
	}
	t = k - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>6)&16380-256)))))
	u = int32(uint32(c) >> 3)
	if int32(uint32(X)>>(uint(u)%32))&1 != 0 {
		h = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if Y != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Z == 1 {
		h = c
		goto a
	}
	w = 1
	x = u&131071 + w
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(x)%32))&w == aa {
		h = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
a:
	f = h
b:
	if f != 0 {
		goto t
	}
u:
	if f == 0 {
		n = -515396075520
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = base.I64_extend_i32_u(base.B2i32(ae == 25380776)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = n
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	goto i
p:
	f = e
	goto b
q:
	f = e
	goto b
r:
	f = e
	goto b
s:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
	goto b
t:
	if f != e {
		e = f
		goto o
	}
	goto u
j:
	ah = 8
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	aj = ai - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(aj))
	goto k
}
func Fn1585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, c, j, ag, o, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var p, f, ar, g, z, as, A, k, B, at, q, C, au, D, E, F int32
	var av, r, G, aw, H, I, ax, ay, az, aA, aB, h, aC, aD, d, aE int32
	var i, J, s, K, l, L, N, O, P, t, Q, R, S, aF, T, U int32
	var V, W, X, u, v, w, Y, aG, Z, aa, ab, x, y, ac, aH, aI int32
	var ad, ae, aJ, aK, n, aL int32
	_ = aL
	af = m.G0
	e = af - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	j = c & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ah == 0 {
		goto c
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if aj == 1 {
		goto f
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, c, aq)
	a = m.M
	b = m.StepsLeft
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if f == 0 {
		goto d
	}
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	g = f + 128
	z = e + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if as != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+256))
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if F != 0 {
		goto l
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ax != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(aA) < uint32(aB) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto c
	}
	goto g
d:
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aC != 1 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if l0 == aD {
		goto p
	}
	d = h + 128
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = -2
	s = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = s * -480352335
	if uint32(K) <= 1 {
		goto q
	}
	l = K & J
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = int32(uint32(l) >> (uint(L) % 32))
	O = N << 2
	P = i + O
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 0 {
		goto b
	}
	Q = 32 - L
	if i != 0 {
		goto s
	}
	R = 0
t:
	S = i + R<<2
	if l == t&-2 {
		goto u
	}
v:
	T = -1
	U = int32(int64(T<<(uint(Q)%32)) ^ int64(T))
	V = U & (N + 1)
	W = i + V<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto b
	}
	u = 2
	v = X
	w = V
	Y = W
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v&-2 {
		goto x
	}
y:
	Z = (u + w) & U
	aa = i + Z<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		u = u + 1
		v = ab
		w = Z
		Y = aa
		goto w
	}
b:
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ar != 0 {
		goto a
	}
	goto i
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = at
	C = B << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(A-au) <= 1048575 {
		goto a
	}
	D = 4
	E = C - D
	if E != 0 {
		q = q + D
		C = E
		goto A
	}
	goto k
l:
	av = *(*int32)(unsafe.Add(a, uint32(k)+80))
	r = av
	G = F << 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(A-aw) <= 1048575 {
		goto a
	}
	H = 4
	I = G - H
	if I != 0 {
		r = r + H
		G = I
		goto B
	}
	goto m
n:
	m.StepsLeft = b - 1
	ay = Fn1535(m, g, f+156)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto z
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
q:
	l = J
	goto r
s:
	R = int32(1) << (uint(Q) % 32)
	goto t
e:
	if uint32(x) < 2 {
		goto b
	}
	if x&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 1
	ae = aI - ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 0 {
		goto E
	}
	n = 0
F:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ae)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aL = Fn1135(m, d, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, uint32(O+S)))
	if aF == s {
		x = t
		y = P
		goto e
	}
	goto v
x:
	aG = *(*int32)(unsafe.Add(a, uint32(S+w<<2)))
	if aG == s {
		x = v
		y = Y
		goto e
	}
	goto y
C:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + ac
	goto D
E:
	n = ad << (uint(32-aJ) % 32)
	goto F
}
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, f, i, q, r, j, k, s, l, g, n, t, o, h int32
	var b, e, u int64
	var d float64
	p = m.G0
	f = p - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i-8)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 0 {
		goto c
	}
	j = 8637704
d:
	b = *(*int64)(unsafe.Add(a, uint32(j)))
	if b&-4294967296 == -489626271744 {
		goto e
	}
	if 18446743528248705023 < uint64(b) {
		e = b
		goto a
	}
	d = base.F64_reinterpret_i64(b)
	g = 0
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == g)|base.B2i32(9218868437227405311 < uint64(b&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == g)|base.F64_ne(d, base.F64_trunc(d))) == g {
		goto f
	}
	if base.F64_eq(d, d) != 0 {
		e = b
		goto a
	}
	e = 9221120237041090560
a:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e
	n = 0
	m.StepsLeft = c - 1
	t = Fn1647(m, q, l0, f+8)
	a = m.M
	c = m.StepsLeft
	if t == n {
		h = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(o-8)))
	*(*int64)(unsafe.Add(a, uint32(o-16))) = u
	h = 1
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return h
c:
	j = i
	goto d
e:
	k = base.I32_wrap_i64(b)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s&8 != 0 {
		e = b
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn6706(m, l0, k)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		e = base.I64_extend_i32_u(l) | -489626271744
		goto a
	}
	h = 0
	goto b
f:
	e = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto a
}
func Fn1651(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, e, h, o, p, i, j, q, k, g, r, s, l int32
	var b, f int64
	var d float64
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h-8)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto b
	}
	i = 8637704
c:
	b = *(*int64)(unsafe.Add(a, uint32(i)))
	if b&-4294967296 == -489626271744 {
		goto d
	}
	if 18446743528248705023 < uint64(b) {
		f = b
		goto a
	}
	d = base.F64_reinterpret_i64(b)
	g = 0
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == g)|base.B2i32(9218868437227405311 < uint64(b&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == g)|base.F64_ne(d, base.F64_trunc(d))) == g {
		goto e
	}
	if base.F64_eq(d, d) != 0 {
		f = b
		goto a
	}
	f = 9221120237041090560
a:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	m.StepsLeft = c - 1
	r = Fn1650(m, e+4, l0, e+8)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(s-16))) = base.I64_extend_i32_u(r) | -515396075520
	l = 1
f:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
g:
	l = 0
	goto f
b:
	i = h
	goto c
d:
	j = base.I32_wrap_i64(b)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q&8 != 0 {
		f = b
		goto a
	}
	m.StepsLeft = c - 1
	k = Fn6706(m, l0, j)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		goto g
	}
	f = base.I64_extend_i32_u(k) | -489626271744
	goto a
e:
	f = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto a
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var B, d, b, n, C, D, o, p, E, f, q, e, r, g, h, s int32
	var t, u, F, v, w, x, y, i, j, k, G, z, A, l int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = b & 7
	if n != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	o = 192
	if D&o == o {
		goto g
	}
	p = 20
h:
	E = *(*int32)(unsafe.Add(a, uint32(b+p)))
	f = E
a:
	q = f * -1640531527
	if uint32(q) <= 1 {
		goto i
	}
	e = q & -2
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = int32(uint32(e) >> (uint(r) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if h == 0 {
		goto b
	}
	s = 32 - r
	if d != 0 {
		goto k
	}
	t = 0
l:
	u = d + t<<2
	if e == h&-2 {
		goto m
	}
n:
	v = -1
	w = int32(int64(v<<(uint(s)%32)) ^ int64(v))
	x = w & (g + 1)
	y = *(*int32)(unsafe.Add(a, uint32(d+x<<2)))
	if y == 0 {
		goto b
	}
	i = 2
	j = y
	k = x
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == j&-2 {
		goto p
	}
c:
	z = (i + k) & w
	A = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	if A != 0 {
		i = i + 1
		j = A
		k = z
		goto o
	}
b:
	l = 0
d:
	m.StepsLeft = c
	return base.B2i32(1 < uint32(l))
e:
	m.StepsLeft = c
	return 0
f:
	if n != 4 {
		f = b * -1640531527
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
	f = C
	goto a
g:
	p = 28
	goto h
i:
	e = -2
	goto j
k:
	t = int32(1) << (uint(s) % 32)
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(u+g*12)))
	if F == b {
		l = h
		goto d
	}
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(u+k*12)))
	if G == b {
		l = j
		goto d
	}
	goto c
	goto c
}
func Fn1740(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, n, aa, ab, x, h, y, ac, i, d, j, z, o, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, A, p, B, e, am, an, c, ao, f int32
	var C, q, D, k, E, F, G, H, r, I, J, K, ap, L, N, O int32
	var P, Q, s, t, u, R, aq, S, T, U, v, w, V, ar, as, W int32
	var X, at, au, l, av, Y int32
	_ = av
	Z = m.G0
	g = Z - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto d
	}
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
d:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = int32(1) << (uint(32-ab) % 32)
	h = n
	y = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ac) < 2 {
		goto a
	}
	i = h + x<<2
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	j = d & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto g
	}
	e = z
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if an == i {
		goto i
	}
	c = e + 128
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = -2
	q = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = q * -480352335
	if uint32(D) <= 1 {
		goto j
	}
	k = D & C
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = int32(uint32(k) >> (uint(E) % 32))
	G = F << 2
	H = f + G
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if r == 0 {
		goto a
	}
	I = 32 - E
	if f != 0 {
		goto l
	}
	J = 0
m:
	K = f + J<<2
	if k == r&-2 {
		goto n
	}
o:
	L = -1
	N = int32(int64(L<<(uint(I)%32)) ^ int64(L))
	O = N & (F + 1)
	P = f + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	s = 2
	t = Q
	u = O
	R = P
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == t&-2 {
		goto q
	}
r:
	S = (s + u) & N
	T = f + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		s = s + 1
		t = U
		u = S
		R = T
		goto p
	}
a:
	Y = y - 1
	if Y != 0 {
		h = h + 4
		y = Y
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ad == 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		p = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if af == 1 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, d, al)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto a
	}
	p = A
b:
	B = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if B == 0 {
		goto a
	}
	e = B
	goto h
s:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if ah != ai {
		p = d
		goto b
	}
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
j:
	k = C
	goto k
l:
	J = int32(1) << (uint(I) % 32)
	goto m
c:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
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
	if ap == q {
		v = r
		w = H
		goto c
	}
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(K+u<<2)))
	if aq == q {
		v = t
		w = R
		goto c
	}
	goto r
u:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar + V
	goto v
w:
	l = W << (uint(32-at) % 32)
	goto x
}
func Fn1741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, k, d, w, p, l, i, e, x, f, q, y, n, j, z int32
	var r, o, A, B, C, s, g, h, t, D int32
	var u int64
	_ = C
	v = m.G0
	c = v - 32
	m.G0 = c
	u = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if u&-4294967296 != -523986010112 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	k = base.I32_wrap_i64(u)
	d = *(*int32)(unsafe.Add(b, uint32(k)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if d != 0 {
		goto e
	}
	p = 0
f:
	l = p << 2
	i = d + l
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	e = i + l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(x) {
		n = d
		j = i
		goto a
	}
	f = d + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = f + l
	if uint32(q) < uint32(e) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	n = f
	j = q
a:
	z = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+28)) = uint16(z)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = k
	if j != e {
		goto k
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn1742(m, c+8)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	p = int32(1) << (uint(32-w) % 32)
	goto f
g:
	n = 0
	j = i
	goto a
i:
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(y) < 2 {
		f = f + 4
		goto h
	}
	goto j
k:
	r = n
	o = j
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, 8413402)
	b = m.M
	a = m.StepsLeft
	s = 4
	g = r + s
	h = o + s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if uint32(e) <= uint32(h) {
		goto n
	}
	t = 4
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(D) < 2 {
		g = g + t
		h = h + t
		goto m
	}
n:
	if h != e {
		r = g
		o = h
		goto l
	}
	goto b
	goto b
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, q, d, c, r, f, n, s, g, t, h, o, i, u, j int32
	var p int32
	var v, w, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&16 == 0 {
		goto b
	}
	d = l1
	c = l
c:
	if c&2048 != 0 {
		k = base.F64_convert_i32_u(int32(uint32(c) >> 16))
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c&64 != 0 {
		goto d
	}
	f = r
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c&1024 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn1803(m, f, n)
	a = m.M
	b = m.StepsLeft
	k = w
a:
	*(*float64)(unsafe.Add(a, uint32(l2))) = k
	m.StepsLeft = b
	return 1
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= s {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	e = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	c = q
	goto c
d:
	f = d + 8
	goto e
f:
	m.StepsLeft = b - 1
	v = Fn1801(m, f, n)
	a = m.M
	b = m.StepsLeft
	k = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	g = l0 + 1104
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if g == t {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	i = l0 + 1128
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if i == u {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = h + 3936
	o = *(*int32)(unsafe.Add(a, uint32(h)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+3940)) = g
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = j + 3816
	p = *(*int32)(unsafe.Add(a, uint32(j)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+3820)) = i
	goto m
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var n, f, i, j, o, k, g int32
	var e, h int64
	var p, b, l, c float64
	n = m.G0
	f = n - 16
	m.G0 = f
	e = *(*int64)(unsafe.Add(d, uint32(l1)))
	h = e & -4294967296
	if h == -523986010112 {
		goto d
	}
	if h == -541165879296 {
		c = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto a
	}
	if uint64(e) < 18446743528248705024 {
		goto e
	}
	if h != -489626271744 {
		goto b
	}
	i = *(*int32)(unsafe.Add(d, uint32(base.I32_wrap_i64(e))))
	if i&2048 == 0 {
		goto b
	}
	c = base.F64_convert_i32_u(int32(uint32(i) >> 16))
a:
	if base.F64_lt(c, float64(0))|base.F64_ge(c, float64(9.007199254740992e+15)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(d, uint32(l2))) = base.I64_trunc_sat_f64_u(c)
g:
	g = 1
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return g
d:
	*(*int64)(unsafe.Add(d, uint32(l2))) = 0
	goto g
e:
	b = base.F64_reinterpret_i64(e)
h:
	if base.F64_eq(b, float64(0)) != 0 {
		c = float64(0)
		goto a
	}
	if base.F64_eq(b, b) != 0 {
		goto i
	}
	l = float64(0)
j:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		c = l
		goto a
	}
	c = base.F64_add(base.F64_trunc(b), float64(0))
	goto a
b:
	j = 0
	m.StepsLeft = a - 1
	o = Fn1672(m, l0, l1, f+8)
	d = m.M
	a = m.StepsLeft
	if o == j {
		g = j
		goto c
	}
	p = *(*float64)(unsafe.Add(d, uint32(f)+8))
	b = p
	goto h
i:
	l = b
	goto j
f:
	k = 0
	m.StepsLeft = a - 1
	Fn11038(m, l0, 596, k, 1)
	d = m.M
	a = m.StepsLeft
	g = k
	goto c
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f := m.M
	var h, t, a, c, d, i, j, k, l, n, o float64
	var u, g, p, q, v, r int32
	var e, s int64
	h = float64(0)
	u = m.G0
	g = u - 16
	m.G0 = g
	e = *(*int64)(unsafe.Add(f, uint32(l1)))
	s = e & -4294967296
	if s == -541165879296 {
		goto d
	}
	if uint64(e) < 18446743528248705024 {
		goto e
	}
	if s != -489626271744 {
		goto c
	}
	p = *(*int32)(unsafe.Add(f, uint32(base.I32_wrap_i64(e))))
	if p&2048 == 0 {
		goto c
	}
	d = base.F64_convert_i32_u(int32(uint32(p) >> 16))
a:
	i = base.F64_convert_i32_u(l2)
	if base.F64_lt(i, d) != 0 {
		goto f
	}
	j = d
g:
	o = j
h:
	*(*int32)(unsafe.Add(f, uint32(l3))) = base.I32_trunc_sat_f64_u(o)
	r = 1
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
j:
	k = float64(0)
	l = base.F64_add(c, base.F64_convert_i32_u(l2))
	if base.F64_lt(l, k) != 0 {
		goto k
	}
	n = l
l:
	o = n
	goto h
b:
	if base.F64_ge(c, float64(0)) == 0 {
		goto j
	}
	d = c
	goto a
d:
	c = base.F64_convert_i32_s(base.I32_wrap_i64(e))
	goto b
e:
	a = base.F64_reinterpret_i64(e)
m:
	if base.F64_eq(a, float64(0)) != 0 {
		d = h
		goto a
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		goto n
	}
	c = base.F64_add(base.F64_trunc(a), float64(0))
	goto b
c:
	q = 0
	m.StepsLeft = b - 1
	v = Fn1672(m, l0, l1, g+8)
	f = m.M
	b = m.StepsLeft
	if v == q {
		r = q
		goto i
	}
	t = *(*float64)(unsafe.Add(f, uint32(g)+8))
	a = t
	goto m
n:
	if base.F64_eq(a, a) != 0 {
		c = a
		goto b
	}
	d = h
	goto a
f:
	j = i
	goto g
k:
	n = k
	goto l
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, l, c, g, v, h, w, n, i int32
	var e, f, j, o, p, q int64
	var r, s, x, t, y, d float64
	k = 0
	u = m.G0
	l = 16
	c = u - l
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	g = 8637704
c:
	e = *(*int64)(unsafe.Add(b, uint32(g)))
	if uint64(e) <= 18446743536838639615 {
		goto d
	}
	m.StepsLeft = a - 1
	v = Fn1672(m, l0, g, c+8)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		i = k
		goto a
	}
e:
	if uint32(l1) <= 1 {
		goto f
	}
	h = l2 + 24
g:
	f = *(*int64)(unsafe.Add(b, uint32(h)))
	if uint64(f) <= 18446743536838639615 {
		goto h
	}
	m.StepsLeft = a - 1
	w = Fn1672(m, l0, h, c)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		i = k
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(c)))
	t = x
i:
	y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d = Fn1677(m, y, t)
	b = m.M
	a = m.StepsLeft
	j = base.I64_reinterpret_f64(d)
	o = j & 9223372036854775807
	p = 9218868437227405312
	n = 0
	if base.B2i32(j == int64(-9223372036854775807-1))|base.B2i32(o == p)|base.B2i32(uint64(p) < uint64(o))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == n)|base.F64_ne(d, base.F64_trunc(d))) != 0 {
		goto j
	}
	q = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
k:
	*(*int64)(unsafe.Add(b, uint32(l2))) = q
	i = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	g = l2 + l
	goto c
d:
	if uint64(e) < 18446743528248705024 {
		goto l
	}
	r = base.F64_convert_i32_s(base.I32_wrap_i64(e))
m:
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = r
	goto e
l:
	r = base.F64_reinterpret_i64(e)
	goto m
f:
	h = 8637704
	goto g
h:
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(f))
o:
	t = s
	goto i
n:
	s = base.F64_reinterpret_i64(f)
	goto o
j:
	q = j
	goto k
}
func Fn1970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, g, c, h, e, u, v, w, i, x, y, j, k, z, A int32
	var l, n, B, C, o, p, q, D, E, r, f, F, G int32
	var H, s, I int64
	d = 0
	t = m.G0
	g = 16
	c = t - g
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(h+g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	H = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c + 8
	m.StepsLeft = b - 1
	x = Fn1079(m, w, l0, i)
	a = m.M
	b = m.StepsLeft
	if x == d {
		f = d
		goto a
	}
	if e&7 != 1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if y == 0 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	k = Fn6750(m, l0, j, j)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto c
	}
	l = 0
d:
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l&n, l1, n, B)
	a = m.M
	b = m.StepsLeft
b:
	o = 1
	p = 2
	if e&p != 0 {
		goto e
	}
	q = p
f:
	m.StepsLeft = b - 1
	D = Fn1959(m, l0, l2, i, (0-e&o)&q)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		f = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = E + 16
	I = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = I&4294967291 | -541165879292
	f = 1
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	m.G0 = c + 16
	m.StepsLeft = b
	return f
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int64)(unsafe.Add(a, uint32(z+24)))
	if s&-4294967296 == -523986010112 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))+104)))
	l = A
	goto d
e:
	q = o
	goto f
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, j, D, k, E, l, n, f, d, F, G, g, H, I, J int32
	var K, h, L, N, o, p, O, P, Q, q, r, s, R, S, T, U int32
	var V, t, u, v, W, e int32
	var w, x, X, Y, i, y, z, A, Z, B int64
	C = m.G0
	b = C - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto d
	}
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		e = t
		goto b
	}
	v = u + 16
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if B&25 != 8 {
		e = t
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = B&4294967278 | -541165879280
	m.StepsLeft = c - 1
	W = Fn1951(m, l0, l3, l2)
	a = m.M
	c = m.StepsLeft
	e = W
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	w = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(j) | w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	x = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	n = 16
	f = b + n
	d = b + 24
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(F-n))) = Y
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(G-k))) = i
	if i&-4294967296 != w {
		goto c
	}
	g = base.I32_wrap_i64(i)
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+6)))
	if K&2 == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	if y&-4294967296 != -498216206336 {
		goto a
	}
	h = base.I32_wrap_i64(y)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if z&96 != 0 {
		goto a
	}
	p = base.I32_wrap_i64(z)
	if p&128|base.B2i32(p&7 == 6) != 0 {
		goto a
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if A == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A))+8)))
	if O&14 == 0 {
		goto c
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(g+56)))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+840))
	if q != 0 {
		goto e
	}
	r = g
f:
	*(*int64)(unsafe.Add(a, uint32(P-8))) = base.I64_extend_i32_u(r) | -498216206336
c:
	m.StepsLeft = c - 1
	s = Fn5155(m, l0, d, 0, l)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = s
	goto b
e:
	r = q
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int64)(unsafe.Add(a, uint32(R-16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Z
	goto h
}
func Fn2020(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, D, r, s, E, k, t, F, g, h, G, l, H, I, J int32
	var K, L, N, O, P, Q, u, R, v, w, x, c, i, S, e, y int32
	var n, f, z, T, U, A, o, p, q, B, V, W, X, Y, Z int32
	var C int64
	j = 0
	m.StepsLeft = b - 1
	d = Fn1181(m, l0, 1, j, j)
	a = m.M
	b = m.StepsLeft
	if d == j {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = D - 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 2 <= uint32(s) {
		goto f
	}
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(x) | -489626271744
	c = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if c == 0 {
		goto b
	}
	i = 1
	S = *(*int32)(unsafe.Add(a, uint32(w-16)))
	e = int32(uint32(S) >> 21)
	y = *(*int32)(unsafe.Add(a, uint32(c)+188))
	n = d | i
	if y != n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = U + f
	if uint32(A) < uint32(e) {
		goto c
	}
	o = e + i
	p = A
i:
	if uint32(e) < uint32(f) {
		goto j
	}
	q = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	if uint32(o) < uint32(p) {
		goto l
	}
	B = o
m:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B - q
b:
	m.StepsLeft = b
	return d
f:
	E = m.G1
	k = 8
	t = s - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int64)(unsafe.Add(a, uint32(F+k)))
	if uint64(C) < 18446743571198377984 {
		goto a
	}
	g = base.I32_wrap_i64(C)
	h = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if H == 0 {
		goto a
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if J == 1 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, O, g, Q)
	a = m.M
	b = m.StepsLeft
a:
	u = t - 1
	if u != 0 {
		k = k + 8
		t = u
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = R - 16
	goto g
o:
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if L != N {
		goto a
	}
	goto p
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if V != 1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if W != 0 {
		goto d
	}
	if y != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(Y) < uint32(Z) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
d:
	goto b
h:
	z = e + i
	if uint32(z) < uint32(f) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = z
	p = T + f
	goto i
j:
	q = e
	goto k
l:
	B = p
	goto m
r:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	X = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e, v, w, f, x int64
	_, _, _ = i, l, r
	d = m.G0
	b = d + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = c - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if o == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		v = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == v {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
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
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		x = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == x {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, b, s, G, H, f, I, t, u, v, g, J, K, L, N, w int32
	var x, O, e, k, y, P, Q, l, R, n, o, h, S, p, i, T int32
	var q, z, U, A, B, V, W, C, X, Y, Z, d, aa, j, ab, ac int32
	var D, ad, ae, af, ag, ah, r, ai, aj, E int32
	F = m.G0
	b = F - 48
	m.G0 = b
	s = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G&s != 0 {
		goto e
	}
	E = s
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return E
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(H+16)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + t
	u = 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(uint32(v) >> (uint(u) % 32))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(J) <= uint32(g) {
		r = u
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N&16 != 0 {
		e = f
		k = g
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(g) < uint32(x) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = O
	k = g - x
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&16 == 0 {
		goto h
	}
	l = y
i:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&64 != 0 {
		goto j
	}
	n = R
k:
	if l&1024 == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	C = W
m:
	X = *(*int32)(unsafe.Add(a, uint32(L+C<<2)+uint32(_consts[13])))
	j = X
b:
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(j) | -489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v | 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	m.StepsLeft = c - 1
	D = Fn6838(m, l0, l1, b+44, b+16, 15)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if D != 0 {
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	r = D
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	E = r
	goto f
g:
	e = w
	k = g
	goto d
h:
	m.StepsLeft = c - 1
	P = Fn5955(m, e, l0)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(e)))
		l = Q
		goto i
	}
	j = 0
	goto b
j:
	n = e + 8
	goto k
a:
	if d == 0 {
		goto q
	}
	aa = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aa))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	j = d
	goto b
r:
	m.StepsLeft = c - 1
	Z = Fn3396(m, l0, 44)
	a = m.M
	c = m.StepsLeft
	d = Z
	goto a
s:
	m.StepsLeft = c - 1
	Y = Fn3395(m, l0, 2, 44, 16, p)
	a = m.M
	c = m.StepsLeft
	d = Y
	goto a
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n+k<<1))))
	if uint32(o) < 256 {
		C = o
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	if S == 0 {
		goto r
	}
	p = h + 1448
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	z = q + 24
	if uint32(T) < uint32(z) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(q))) = p | 2
	U = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	A = U + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = A
	B = q + 8
	if A != 200 {
		d = B
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = p
	d = B
	goto a
q:
	j = 0
	goto b
n:
	r = 0
	goto c
o:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(af)
	goto p
}
func Fn2185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B int64
	var j, u, d, C, e, D, f, k, E, ad, ae, F, G, v, h, H int32
	var I, J, af, l, ag, ah, c, g, n, w, K, L, o, i, N, x int32
	var p, ai, O, P, Q, R, q, S, T, aj, r, y, ak, U, V, z int32
	var W, X, s, Y, Z, al, A, t, am, an, aa, ab, ao, ac int32
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_wrap_i64(B)
	u = j + 1
	m.StepsLeft = b - 1
	d = Fn909(m, u)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto g
	}
h:
	if j != 0 {
		goto i
	}
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(C)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = e << 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == C {
		v = f
		goto c
	}
	k = f
	E = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae&223 == 85 {
		v = k
		goto c
	}
	F = 4
	G = E - F
	if G != 0 {
		k = k + F
		E = G
		goto k
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ah == e {
		goto m
	}
	aa = f
	ab = e
n:
	*(*int32)(unsafe.Add(a, uint32(ab<<2+aa))) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ao + 1
	m.StepsLeft = b
	return 0
g:
	base.MemoryFill(m, d, int32(0), u)
	goto h
i:
	base.MemoryCopy(m, d, base.I32_wrap_i64(int64(uint64(B)>>32)), j)
	goto j
d:
	m.StepsLeft = b
	return ac
c:
	if v == D+f {
		goto o
	}
	h = (v - f) >> 2
p:
	if h < 0 {
		goto l
	}
	if uint32(h) < uint32(e) {
		goto q
	}
	af = m.G0
	l = af - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	m.StepsLeft = b - 1
	ag = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ag
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = -1
	goto p
q:
	H = f + h<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	J = 0
	if I == J {
		ac = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 3
	goto d
m:
	c = l0 + 52
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == l0+64 {
		o = 4
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
		o = 1
		goto e
	}
	if 268435455 < uint32(n) {
		goto s
	}
	w = 1
	K = 3
	L = n << (uint(K) % 32)
	o = n<<(uint(w)%32) | base.B2i32(uint32(K) < uint32(w<<(uint(0-base.I32_clz(L-w))%32)-L))
e:
	m.StepsLeft = b - 1
	i = Fn1061(m, o<<2)
	a = m.M
	b = m.StepsLeft
	if l0+64 == g {
		goto t
	}
	if i == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj == 0 {
		A = g
		goto f
	}
	r = g
	y = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	U = 4
	V = r + U
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = z + W<<2
	if uint32(V) < uint32(X) {
		r = V
		y = y + U
		goto v
	}
	if W == 0 {
		goto w
	}
	s = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if Y != 0 {
		goto y
	}
z:
	Z = s + 4
	if uint32(Z) < uint32(X) {
		s = Z
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	A = al
f:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	t = 1
b:
	if t == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = am
	ab = an
	goto n
s:
	t = 0
	goto b
t:
	if i == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N == 0 {
		goto a
	}
	x = i
	p = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	O = 4
	P = p + O
	if uint32(P) < uint32(g+N<<2) {
		x = x + O
		p = P
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if S != 0 {
		goto D
	}
E:
	T = q + 4
	if uint32(T) < uint32(R+Q<<2) {
		q = T
		goto C
	}
	goto a
A:
	t = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto E
u:
	t = 0
	goto b
w:
	A = z
	goto f
y:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn2303(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, c, j, ag, o, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var p, f, ar, g, z, as, A, k, B, at, q, C, au, D, E, F int32
	var av, r, G, aw, H, I, ax, ay, az, aA, aB, h, aC, aD, d, aE int32
	var i, J, s, K, l, L, N, O, P, t, Q, R, S, aF, T, U int32
	var V, W, X, u, v, w, Y, aG, Z, aa, ab, x, y, ac, aH, aI int32
	var ad, ae, aJ, aK, n, aL int32
	_ = aL
	af = m.G0
	e = af - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	j = c & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ah == 0 {
		goto c
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if aj == 1 {
		goto f
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, c, aq)
	a = m.M
	b = m.StepsLeft
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if f == 0 {
		goto d
	}
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	g = f + 32
	z = e + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if as != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+256))
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if F != 0 {
		goto l
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ax != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(aA) < uint32(aB) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto c
	}
	goto g
d:
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aC != 1 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if l0 == aD {
		goto p
	}
	d = h + 32
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = -2
	s = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = s * -480352335
	if uint32(K) <= 1 {
		goto q
	}
	l = K & J
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = int32(uint32(l) >> (uint(L) % 32))
	O = N << 2
	P = i + O
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 0 {
		goto b
	}
	Q = 32 - L
	if i != 0 {
		goto s
	}
	R = 0
t:
	S = i + R<<2
	if l == t&-2 {
		goto u
	}
v:
	T = -1
	U = int32(int64(T<<(uint(Q)%32)) ^ int64(T))
	V = U & (N + 1)
	W = i + V<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto b
	}
	u = 2
	v = X
	w = V
	Y = W
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v&-2 {
		goto x
	}
y:
	Z = (u + w) & U
	aa = i + Z<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		u = u + 1
		v = ab
		w = Z
		Y = aa
		goto w
	}
b:
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ar != 0 {
		goto a
	}
	goto i
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = at
	C = B << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(A-au) <= 1048575 {
		goto a
	}
	D = 4
	E = C - D
	if E != 0 {
		q = q + D
		C = E
		goto A
	}
	goto k
l:
	av = *(*int32)(unsafe.Add(a, uint32(k)+80))
	r = av
	G = F << 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(A-aw) <= 1048575 {
		goto a
	}
	H = 4
	I = G - H
	if I != 0 {
		r = r + H
		G = I
		goto B
	}
	goto m
n:
	m.StepsLeft = b - 1
	ay = Fn1535(m, g, f+60)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto z
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 0
	goto a
q:
	l = J
	goto r
s:
	R = int32(1) << (uint(Q) % 32)
	goto t
e:
	if uint32(x) < 2 {
		goto b
	}
	if x&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 1
	ae = aI - ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 0 {
		goto E
	}
	n = 0
F:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ae)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aL = Fn1135(m, d, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, uint32(O+S)))
	if aF == s {
		x = t
		y = P
		goto e
	}
	goto v
x:
	aG = *(*int32)(unsafe.Add(a, uint32(S+w<<2)))
	if aG == s {
		x = v
		y = Y
		goto e
	}
	goto y
C:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + ac
	goto D
E:
	n = ad << (uint(32-aJ) % 32)
	goto F
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, z, f, r, W, X, Y, A, Z, g, B, aa, s, C, d, k int32
	var h, n, ab, t, ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, u int32
	var am, D, E, an, l, ao, ap, e, aq, ar, c, as, at, F, G, au int32
	var H, av, aw, ax, I, J, K, ay, az, aA, v, L, i, p, aB, w int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, N, O int32
	var P, aQ, aR, Q, aS, aT, aU, R, x, aV, aW, S, T, j int32
	var aX, U, y, q int64
	V = m.G0
	z = 16
	f = V - z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + z
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(aX == -506806140923))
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
		goto g
	}
	d = B
h:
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
		goto i
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[11])))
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
k:
	m.G0 = g + 16
	if u == 0 {
		goto l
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
	l = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	e = *(*int32)(unsafe.Add(a, uint32(ap)+920))
	if e == l {
		j = l
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn2301(m, l0, f+4, 8457441)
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
		goto m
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
		goto n
	}
	N = K
	O = J
	P = 0
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	Q = P
p:
	m.G0 = c + 48
	if Q == 0 {
		j = l
		goto b
	}
	y = -523986010112
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aS&aT&1 != 0 {
		q = y
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU == 0 {
		q = y
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x < 0 {
		q = y
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = 0
	m.StepsLeft = b - 1
	T = Fn5972(m, l0, aV, x, aW-x, S)
	a = m.M
	b = m.StepsLeft
	if T == S {
		j = l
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
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = 0
	m.StepsLeft = b - 1
	C = Fn5610(m, aa, s, 128, s, l0)
	a = m.M
	b = m.StepsLeft
	if C == s {
		u = A
		goto k
	}
	d = C
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ag != ai {
		goto a
	}
	goto j
l:
	j = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Q = 1
	goto p
n:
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
		goto r
	}
s:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = aP
	O = aO
	P = base.B2i32(v != -1)
	goto o
r:
	if v != 1 {
		goto q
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
		goto t
	}
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aJ, i, aL)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto s
t:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aG != aI {
		goto c
	}
	goto f
	goto f
}
func Fn2358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var A, l, c, B, n, o, p, e, q, f, g, r, s, t, u, v int32
	var w, x, h, i, j, y, z, k int32
	var d, C, D int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto d
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_wrap_i64(d)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&-4294967296 == -485331304448 {
		goto e
	}
	n = -1640531527
	o = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(l*n, int32(5))) * n
f:
	p = o * -1640531527
	if uint32(p) <= 1 {
		goto g
	}
	e = p & -2
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = int32(uint32(e) >> (uint(q) % 32))
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	if g == 0 {
		goto a
	}
	r = 32 - q
	if c != 0 {
		goto i
	}
	s = 0
j:
	t = c + s<<2
	if e == g&-2 {
		goto k
	}
l:
	u = -1
	v = int32(int64(u<<(uint(r)%32)) ^ int64(u))
	w = v & (f + 1)
	x = *(*int32)(unsafe.Add(a, uint32(c+w<<2)))
	if x == 0 {
		goto a
	}
	h = 2
	i = x
	j = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == i&-2 {
		goto n
	}
b:
	y = (h + j) & v
	z = *(*int32)(unsafe.Add(a, uint32(c+y<<2)))
	if z != 0 {
		h = h + 1
		i = z
		j = y
		goto m
	}
a:
	k = 0
c:
	m.StepsLeft = b
	return base.B2i32(1 < uint32(k))
d:
	m.StepsLeft = b
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = B
	goto f
g:
	e = -2
	goto h
i:
	s = int32(1) << (uint(r) % 32)
	goto j
k:
	C = *(*int64)(unsafe.Add(a, uint32(t+f<<4)))
	if C == d {
		k = g
		goto c
	}
	goto l
n:
	D = *(*int64)(unsafe.Add(a, uint32(t+j<<4)))
	if D == d {
		k = i
		goto c
	}
	goto b
	goto b
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, r, j, k, e, f, s, l, t, c, u, n, v, o, p int32
	var q, w, g, x, y, h, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) < uint32(i) {
		goto b
	}
	w = m.G0
	g = w - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	m.StepsLeft = b - 1
	x = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = x
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G0
	h = y - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b - 1
	z = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = z
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = r + d*12
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(k) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f != k+s {
		goto f
	}
	if uint32(f-e) < uint32(l2) {
		goto e
	}
	l = l2 + e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + l2
	if l != f {
		goto a
	}
	c = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) <= uint32(c) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) <= uint32(c) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = v + c*12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + q
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, P, c, i, Q, n, w, R, x, y, S, o, T, j, z, p int32
	var A, B, U, V, C, W, X, Y, Z, e, aa, q, D, E, ab, F int32
	var ac, r, G, H, ad, ae, I, J, af, l, s, K, ag, t, ah, d int32
	var g, k, ai, L, aj, u, N, O, ak, al, f, v, am int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	if uint32(l1) < uint32(P) {
		goto e
	}
	m.StepsLeft = b - 1
	ah = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	d = ah
c:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return d
e:
	c = h + 1448
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	w = n + 24
	if uint32(w) <= uint32(Q) {
		goto h
	}
	o = 2
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	z = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if z == 99 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, X+832, z)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(T+Y))))
	if Z != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	D = q + 8
	E = q + 24
	if uint32(E) <= uint32(aa) {
		goto j
	}
	m.StepsLeft = b - 1
	ac = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if ac != 99 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = r + 8
	H = r + 24
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(ad) < uint32(H) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(r))) = o | c
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	if I != 200 {
		l = G
		goto b
	}
	J = G
k:
	s = e
	K = J
l:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = c
	t = K
d:
	d = t
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = c | 2
	R = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	x = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = x
	y = n + 8
	if x != 200 {
		d = y
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = c
	d = y
	goto c
b:
	t = l
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	A = p + 8
	B = p + 24
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(U) < uint32(B) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(p))) = o | c
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if C != 200 {
		l = A
		goto b
	}
	s = j
	K = A
	goto l
m:
	t = 0
	goto d
a:
	m.StepsLeft = b - 1
	af = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	l = af
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(q))) = o | c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F == 200 {
		J = D
		goto k
	}
	l = D
	goto b
n:
	al = m.G0
	f = al - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8467171
	v = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, v, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	am = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, am, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = v
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai|base.B2i32(L != 1) == 0 {
		goto o
	}
	if L == 3 {
		goto p
	}
	N = 1040
q:
	O = N
r:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(O))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	goto g
o:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	u = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto n
	}
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	O = 1040
	goto r
s:
	base.MemoryCopy(m, u, aj, k)
	goto t
p:
	N = 5136
	goto q
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, f, g, n, o, h, p, i, q, r, s, t, u, v int32
	var w, x, d int32
	var j, e int64
	k = m.G0
	b = k - 16
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = j & -4294967296
	if e != -532575944704 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	d = 1
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if e == -498216206336 {
		goto f
	}
b:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 488, 0, 1)
	a = m.M
	c = m.StepsLeft
c:
	d = 0
	goto a
d:
	if e != -523986010112 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	d = 1
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(j)
	f = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	h = b + f
	m.StepsLeft = c - 1
	p = Fn2498(m, l0, g, o+1584, 3, l2, l3, h)
	a = m.M
	c = m.StepsLeft
	if p == 0 {
		goto g
	}
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	s = Fn2498(m, l0, g, r+1780, i, l2, l3, h)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if s == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 1 {
		d = i
		goto a
	}
	goto b
	goto b
}
func Fn2509(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, x, R, k, y, S, z, A, T, U, B, C, l, n, D, V int32
	var W, E, F, d, o, p, q, X, r, G, H, e, Y, f, g, I int32
	var J, s, t, Z, K, L, aa, ab, ac, N, ad, ae, O, P, h, u int32
	var c, v, af, w, ag, i, ah, ai, j, aj int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G0
	j = ai - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G0
	i = ag - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+568)))
	k = x + R
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(k)
	y = k & 65535
	if uint32(y) <= 4095 {
		goto e
	}
	B = k
f:
	if B&65535 != 4096 {
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(C)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if 3 <= uint32(l) {
		goto d
	}
	n = l0 + 524 + l<<3
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if D != V {
		goto g
	}
	E = C
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	F = 3
	d = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if uint32(d) <= uint32(F) {
		goto i
	}
	o = d
j:
	p = d
	q = d<<3 + l0 + 524
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == o {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if G == 3 {
		goto a
	}
	H = l0 + 524
	e = G
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(e) {
		goto o
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if Y != 0 {
		goto p
	}
	f = H + e<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = J
	s = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = s
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = t
	if t&65535 != s {
		goto q
	}
	K = int32(uint32(t) >> 16)
	L = K + J
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(L)
	aa = *(*int32)(unsafe.Add(a, uint32(g+K)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = aa
	if L&65535 != 4096 {
		goto a
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(ac)
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N != ad {
		goto r
	}
	O = 0
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	P = 3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if uint32(h) <= uint32(P) {
		goto t
	}
	u = h
u:
	c = h
	v = H + h<<3
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == u {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		goto x
	}
	if c != 3 {
		e = c
		goto n
	}
a:
	m.StepsLeft = b
	return
e:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+564)))
	if y != S {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+566)))
	A = x + z
	*(*uint16)(unsafe.Add(a, uint32(l0)+568)) = uint16(A)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	U = *(*int32)(unsafe.Add(a, uint32(z+T)))
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = U
	B = A
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = W
	goto h
i:
	o = F
	goto j
l:
	r = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = r
	if r != 3 {
		p = r
		q = q + 8
		goto k
	}
	goto m
w:
	m.StepsLeft = b - 1
	Fn10874(m, u, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn10874(m, e, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(Z)
	goto a
r:
	ae = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = ae
	goto s
t:
	u = P
	goto u
x:
	w = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = w
	if w != 3 {
		c = w
		v = v + 8
		goto v
	}
	goto a
	goto a
}
func Fn2519(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, o, c, d, v, p, k, i, e, w, f, q, x, l, j, y int32
	var r, n, z, A, B, C, D, s, g, h, t, E int32
	_ = C
	u = m.G0
	o = 32
	c = u - o
	m.G0 = c
	m.StepsLeft = a - 1
	Fn2520(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if d != 0 {
		goto c
	}
	p = 0
d:
	k = p << 2
	i = d + k
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	e = i + k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(w) {
		l = d
		j = i
		goto a
	}
	f = d + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = f + k
	if uint32(q) < uint32(e) {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	l = f
	j = q
a:
	y = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0 + 16
	if j != e {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn2521(m, c+8)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	p = int32(1) << (uint(o-v) % 32)
	goto d
e:
	l = 0
	j = i
	goto a
g:
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(x) < 2 {
		f = f + 4
		goto f
	}
	goto h
i:
	r = l
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+20)) = uint8(z)
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, n, 8429941)
	b = m.M
	a = m.StepsLeft
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+20)) = uint8(D)
	s = 4
	g = n + s
	h = r + s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if uint32(e) <= uint32(g) {
		goto l
	}
	t = 4
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(E) < 2 {
		g = g + t
		h = h + t
		goto k
	}
l:
	if g != e {
		r = h
		n = g
		goto j
	}
	goto b
	goto b
}
func Fn2603(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, h, d, c, p, q, r, s, f, i, t, u, v, w, j int32
	var x, y, g, k, z, A, B, C, l int32
	var n int64
	_, _ = w, C
	e = 0
	o = m.G0
	h = 16
	d = o - h
	m.G0 = d
	n = *(*int64)(unsafe.Add(a, uint32(l1+h)))
	if n&-4294967296 == -523986010112 {
		goto a
	}
	c = base.I32_wrap_i64(n)
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if p != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	if q != 28 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 0 {
		goto c
	}
	f = e
	i = e
d:
	m.StepsLeft = b - 1
	t = Fn3523(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto e
	}
f:
	if f != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == c {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = base.I64_extend_i32_u(j)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if x == 0 {
		goto i
	}
	g = e
	k = e
j:
	m.StepsLeft = b - 1
	z = Fn3523(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto k
	}
l:
	if g != 0 {
		goto m
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == c {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = base.I64_extend_i32_u(l)
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	i = s
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8411955)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = i
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	g = l0
	k = y
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8412042)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = k
	goto n
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, h, d, c, p, q, r, s, f, i, t, u, v, w, j int32
	var x, y, g, k, z, A, B, C, l int32
	var n int64
	_, _ = w, C
	e = 0
	o = m.G0
	h = 16
	d = o - h
	m.G0 = d
	n = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	if n&-4294967296 == -523986010112 {
		goto a
	}
	c = base.I32_wrap_i64(n)
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if p != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	if q != 28 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if r == 0 {
		goto c
	}
	f = e
	i = e
d:
	m.StepsLeft = b - 1
	t = Fn3523(m, l1, l0, c)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto e
	}
f:
	if f != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == c {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = base.I64_extend_i32_u(j)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if x == 0 {
		goto i
	}
	g = e
	k = e
j:
	m.StepsLeft = b - 1
	z = Fn3523(m, l1, l0, c)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto k
	}
l:
	if g != 0 {
		goto m
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == c {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = base.I64_extend_i32_u(l)
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	f = l1
	i = s
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+12, 8411955)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = i
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	g = l1
	k = y
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+8, 8412042)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = k
	goto n
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, k, o, p, l, n, q, r, s, t, u, d, v, w, e, f int32
	var g, h, x, y, i, z, A, b, B, C int32
	var D, E int64
	j = l1
	k = j - 1148
	if base.B2i32(5 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&57 == 0) != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if o != 1030 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if p&1 != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if l != 1099 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if s != 0 {
		goto a
	}
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	u = t | 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(u)
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(v) <= 23 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 24
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(x) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto d
	}
c:
	m.StepsLeft = c - 1
	y = Fn2611(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = y
g:
	if i != 0 {
		b = i
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(A)
	m.StepsLeft = c
	return 0
e:
	if l != 1047 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+69)))
	if q&24 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if r == 0 {
		goto b
	}
	goto a
d:
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	C = B & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = D | E<<32
	m.StepsLeft = c
	return b
f:
	m.StepsLeft = c - 1
	w = Fn2612(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = w
	goto g
}
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, h, C, ap, aq, l, ar, as, at, au, J, av, aw, ax, p, ay int32
	var az, K, d, L, N, O, P, D, q, Q, r, n, R, aA, aB, aC int32
	var s, S, T, E, aD, F, U, i, V, aE, aF, aG, t, W, aH, aI int32
	var aJ, j, X, Y, Z, G, u, aa, v, o, ab, aK, aL, aM, w, ac int32
	var ad, H, aN, I, ae, g, af, aO, aP, aQ, x, ag, aR, aS, aT, k int32
	var aU, y, ah, ai, c, aj, aV, aW, aX, aY, aZ, z, ak, A, a0, a1 int32
	var a2, al, a3, a4, a5, a6, a7, B, am, e, an, a8, a9, ba, f int32
	var bb int64
	ao = m.G0
	h = ao - 16
	m.G0 = h
	C = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if ap == 0 {
		f = C
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if aq&1 != 0 {
		f = C
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, h+10, l, l1, ar)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if au == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if av != 0 {
		f = C
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	m.StepsLeft = b - 1
	p = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l, l1)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = p
	d = p - az
	if 127 < d {
		goto i
	}
	L = 2
j:
	if uint32(p-K) < uint32(L) {
		goto k
	}
	Y = h + 12
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = G - Z
	if base.B2i32(0 < Z) == base.B2i32(u < G) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return f
h:
	J = 0
	m.StepsLeft = b - 1
	Fn11114(m, l, 134, J, 2)
	a = m.M
	b = m.StepsLeft
	f = J
	goto a
e:
	an = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a8 != a9 {
		f = an
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = bb
	f = an
	goto a
i:
	L = 5
	goto j
k:
	N = K - p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = D - P
	if base.B2i32(O < P) == base.B2i32(q < D) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto e
c:
	if j == 0 {
		f = O
		goto a
	}
	X = N + 1
	if X != 0 {
		N = X
		goto m
	}
	goto o
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+74)) = uint8(aJ)
	j = 0
	goto c
p:
	m.StepsLeft = b - 1
	Fn10874(m, i, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn10874(m, n, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Q = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = D
	if 16 <= q {
		goto r
	}
	U = q
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = i + 1
	if V < 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i == aE {
		goto t
	}
	t = V
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t
	if uint32(t) <= uint32(i) {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto v
	}
	aH = U&15 | 16
	*(*uint8)(unsafe.Add(a, uint32(W+i))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = i
	j = 1
	goto c
r:
	r = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	R = n + 1
	if R < 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n == aA {
		goto x
	}
	s = R
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	if uint32(s) <= uint32(n) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S == 0 {
		goto z
	}
	T = 127
	if uint32(T) <= uint32(r) {
		goto A
	}
	E = r
B:
	aD = E | 128
	*(*uint8)(unsafe.Add(a, uint32(S+n))) = uint8(aD)
	F = r - E
	if 15 < F {
		r = F
		goto w
	}
	U = F
	goto s
x:
	m.StepsLeft = b - 1
	aB = Fn3002(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		s = aC + 1
		goto y
	}
	j = 0
	goto c
z:
	j = 0
	goto c
A:
	E = T
	goto B
t:
	m.StepsLeft = b - 1
	aF = Fn3002(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		t = aG + 1
		goto u
	}
	j = 0
	goto c
v:
	j = 0
	goto c
d:
	if k != 0 {
		goto C
	}
D:
	f = 0
	goto a
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+74)) = uint8(aT)
	k = 0
	goto d
E:
	m.StepsLeft = b - 1
	Fn10874(m, g, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, o, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = G
	if 16 <= u {
		goto G
	}
	ae = u
H:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = g + 1
	if af < 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if g == aO {
		goto I
	}
	x = af
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = x
	if uint32(x) <= uint32(g) {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ag == 0 {
		goto K
	}
	aR = ae&15 | 48
	*(*uint8)(unsafe.Add(a, uint32(ag+g))) = uint8(aR)
	if Y != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = g
	k = 1
	goto d
G:
	v = u
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ab = o + 1
	if ab < 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o == aK {
		goto O
	}
	w = ab
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	if uint32(w) <= uint32(o) {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ac == 0 {
		goto Q
	}
	ad = 127
	if uint32(ad) <= uint32(v) {
		goto R
	}
	H = v
S:
	aN = H | 128
	*(*uint8)(unsafe.Add(a, uint32(ac+o))) = uint8(aN)
	I = v - H
	if 15 < I {
		v = I
		goto N
	}
	ae = I
	goto H
O:
	m.StepsLeft = b - 1
	aL = Fn3002(m, aa, 1)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		w = aM + 1
		goto P
	}
	k = 0
	goto d
Q:
	k = 0
	goto d
R:
	H = ad
	goto S
I:
	m.StepsLeft = b - 1
	aP = Fn3002(m, aa, 1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		x = aQ + 1
		goto J
	}
	k = 0
	goto d
K:
	k = 0
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	goto M
C:
	aU = m.G0
	y = aU - 16
	m.G0 = y
	if d < 0 {
		goto T
	}
	ai = l0 + 92
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if 128 <= uint32(d) {
		goto U
	}
	al = c + 1
	if al < 0 {
		goto V
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c == a5 {
		goto W
	}
	B = al
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B
	if uint32(B) <= uint32(c) {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if am == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(d)
aa:
	e = 1
b:
	m.G0 = y + 16
	if e != 0 {
		goto e
	}
	goto D
Y:
	m.StepsLeft = b - 1
	Fn10874(m, c, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn10874(m, c, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(y))) = 8409645
	ah = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, ah, 133, y)
	a = m.M
	b = m.StepsLeft
	e = ah
	goto b
U:
	aj = c + 4
	if aj < 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(aX-c) <= 3 {
		goto ad
	}
	z = aj
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = z
	if uint32(z) <= uint32(c) {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ak == 0 {
		goto af
	}
	A = ak + c
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(d)
	a0 = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(a0)
	a1 = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(a1)
	a2 = int32(uint32(d)>>24) | 128
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a2)
	goto aa
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+74)) = uint8(aW)
	e = 0
	goto b
ad:
	m.StepsLeft = b - 1
	aY = Fn3002(m, ai, 4)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		z = aZ + 4
		goto ae
	}
	e = 0
	goto b
af:
	e = 0
	goto b
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+74)) = uint8(a4)
	e = 0
	goto b
W:
	m.StepsLeft = b - 1
	a6 = Fn3002(m, ai, 1)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		B = a7 + 1
		goto X
	}
	e = 0
	goto b
Z:
	e = 0
	goto b
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, s, t, e, u, f, g, v, h, w, i, x, y, j, k, l int32
	var n, o, c, z, p, A, B, q, C, b, D, r, E, F int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if d&7 == 1 {
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+94)))
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+33)))
		e = s | t&-2
		*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(e)
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+95)))
		f = 2
		g = e&-3 | u<<1&f
		*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(g)
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
		h = g&-5 | v<<(uint(f)%32)&4
		*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(h)
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
		i = h&-9 | w<<3&8
		*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(i)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(x)
		b = i
	} else {
		y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+33)))
		j = 2
		k = d & 6
		if k == 4 {
			l = j
		} else {
			l = 0
		}
		if k == 2 {
			n = j
		} else {
			n = l
		}
		o = y&-4 | n
		c = o | 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(c)
		if l2 == 7 {
			z = 3
			*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(z)
			p = o | 5
			*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(p)
			A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A | 524288
			b = p
		} else {
			B = 2
			*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(B)
			if l2 != 4 {
				b = c
			} else {
				q = c & 65527
				*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(q)
				C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C | 1048576
				b = q
			}
		}
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+99)))
	r = b&-17 | D<<4&16
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(r)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+98)))
	F = r&65503 | E<<5&32
	*(*uint16)(unsafe.Add(a, uint32(l0)+33)) = uint16(F)
	return
}
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var z, A, c, k, l, d, n, e, g, o, p, h, B, q, r, s int32
	var t, i, f, j, C, u, v, w, x, y, D, E int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if A == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = -2
	l = l2 * -1640531527
	if uint32(l) <= 1 {
		goto e
	}
	d = l & k
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	e = int32(uint32(d) >> (uint(n) % 32))
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	if g == 0 {
		goto a
	}
	o = 32 - n
	if c != 0 {
		goto g
	}
	p = 0
h:
	h = c + p<<2
	if d == g&-2 {
		goto i
	}
j:
	q = -1
	r = int32(int64(q<<(uint(o)%32)) ^ int64(q))
	s = r & (e + 1)
	t = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	if t == 0 {
		goto a
	}
	i = 2
	f = s
	j = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == j&-2 {
		goto l
	}
b:
	u = (i + f) & r
	v = *(*int32)(unsafe.Add(a, uint32(c+u<<2)))
	if v != 0 {
		i = i + 1
		f = u
		j = v
		goto k
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
m:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(y)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(y)
	E = *(*int32)(unsafe.Add(a, uint32(h+w<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	m.StepsLeft = b
	return
e:
	d = k
	goto f
g:
	p = int32(1) << (uint(o) % 32)
	goto h
c:
	if 1 < uint32(x) {
		goto m
	}
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(h+e<<3)))
	if l2 == B {
		w = e
		x = g
		goto c
	}
	goto j
l:
	C = *(*int32)(unsafe.Add(a, uint32(h+f<<3)))
	if l2 == C {
		w = f
		x = j
		goto c
	}
	goto b
	goto b
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, o, E, p, h, q, d, r, e, i, s, t, j, F, u int32
	var v, w, x, k, f, l, G, y, z, A, B, H, n, C, I, J int32
	var K, g, L int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = -2
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 1
	h = E + p
	q = h * -1640531527
	if uint32(q) <= uint32(p) {
		goto c
	}
	d = q & o
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = int32(uint32(d) >> (uint(r) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	if i == 0 {
		goto a
	}
	s = 32 - r
	if c != 0 {
		goto e
	}
	t = 0
f:
	j = c + t<<2
	if d == i&-2 {
		goto g
	}
h:
	u = -1
	v = int32(int64(u<<(uint(s)%32)) ^ int64(u))
	w = v & (e + 1)
	x = *(*int32)(unsafe.Add(a, uint32(c+w<<2)))
	if x == 0 {
		goto a
	}
	k = 2
	f = w
	l = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == l&-2 {
		goto j
	}
k:
	y = (k + f) & v
	z = *(*int32)(unsafe.Add(a, uint32(c+y<<2)))
	if z != 0 {
		k = k + 1
		f = y
		l = z
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = o
	goto d
e:
	t = int32(1) << (uint(s) % 32)
	goto f
b:
	if uint32(B) <= 1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+A<<3)+4))
	n = H - 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(C) {
		goto l
	}
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	m.StepsLeft = b - 1
	L = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = L
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(j+e<<3)))
	if F == h {
		A = e
		B = i
		goto b
	}
	goto h
j:
	G = *(*int32)(unsafe.Add(a, uint32(j+f<<3)))
	if G == h {
		A = f
		B = l
		goto b
	}
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+n<<2)))))
	m.StepsLeft = b
	return J
}
func Fn3253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, k, l, j, d, n, e, f, t, o, p, q, g, h, u int32
	var r, s int32
	var v, w, x, y int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == l0+12 {
		j = 3
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		j = 1
		goto a
	}
	if 53687091 < uint32(i) {
		goto d
	}
	k = 1
	l = i * 40
	j = i<<(uint(k)%32) | base.B2i32(19 < uint32(k<<(uint(0-base.I32_clz(l-k))%32)-l))
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, j*20)
	a = m.M
	b = m.StepsLeft
	if l0+12 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto g
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b
	return 0
e:
	if d == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	e = d
	f = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	v = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	o = 20
	p = f + o
	if uint32(p) < uint32(c+n*20) {
		e = e + o
		f = p
		goto i
	}
	goto c
h:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	g = c
	h = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	x = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = y
	r = 20
	s = g + r
	if uint32(s) < uint32(c+q*20) {
		g = s
		h = h + r
		goto j
	}
	goto b
	goto b
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, ac, ad, ae, e, F, n, af, g, ag, u, ah, v int32
	var ai, aj, c, ak, al, am, G, an, H, I, J, ao, ap, aq, ar, as int32
	var at, au, w, K, h, f, d, j, av, k, aw, l, ax, o, ay, p int32
	var L, q, x, N, O, r, y, az, z, s, A, B, i, aA, P, Q int32
	var aB, aC, C, R, S, T, U, V, aD, aE, W, X, D, aF, aG, E int32
	var aH, t, aI int32
	_ = az
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch Y {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = ac + int32(uint32(ad-ae)>>1)
i:
	F = 1
	n = l0 + 112
	af = m.G0
	g = af - 400
	m.G0 = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ag)
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if u != 0 {
		w = u
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	v = *(*int32)(unsafe.Add(a, uint32(ah)+100))
	if v == 0 {
		w = u
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+296))
	m.StepsLeft = b - 1
	c = Fn6592(m, g+8, v, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, c)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	al = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	G = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	m.StepsLeft = b - 1
	an = Fn6598(m, c, g+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I < H {
		goto j
	}
	J = I
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(ao) {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	K = H
m:
	m.G0 = g + 400
	if K == 0 {
		E = F
		goto b
	}
	h = l0 + 176
	f = *(*int32)(unsafe.Add(a, uint32(h)+532))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(f) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, f, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = ab
	goto i
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+872)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	m.StepsLeft = b
	return 1
o:
	aH = m.G0
	t = aH - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	m.StepsLeft = b - 1
	aI = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aI
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return E
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	K = 1
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(ar) {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+128))
	at = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	w = au
	goto a
j:
	J = G
	goto k
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	P = i + aA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(Q) <= uint32(i) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+i<<2)))
	C = e - aC
	if i != 0 {
		goto q
	}
	U = 1073741823
	if uint32(C-U) < 3221225472 {
		D = U
		goto e
	}
	V = 1073741823
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	W = aE + C
	if uint32(V) <= uint32(W) {
		goto r
	}
	X = W
s:
	D = X
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	if P != aF {
		E = F
		goto b
	}
	m.StepsLeft = b - 1
	aG = Fn3269(m, l0+4, l1, e)
	a = m.M
	b = m.StepsLeft
	E = aG
	goto b
t:
	m.StepsLeft = b - 1
	Fn10874(m, r, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, k, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(j+f<<2)))
	if uint32(av) <= uint32(e) {
		goto x
	}
	p = 0
y:
	L = d - 2
	if uint32(L) <= uint32(p) {
		goto z
	}
	q = p
	x = L
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = int32(uint32(x-q)>>(uint(N)%32)) + q
	r = O + N
	if uint32(d) <= uint32(r) {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+r<<2)))
	az = base.B2i32(uint32(e) < uint32(y))
	if uint32(e) < uint32(y) {
		goto B
	}
	z = x
C:
	if uint32(e) < uint32(y) {
		goto D
	}
	s = r
E:
	if uint32(s) < uint32(z) {
		q = s
		x = z
		goto A
	}
	A = s
F:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = A
	B = A
f:
	i = B
	goto d
x:
	k = f + 1
	if uint32(d) <= uint32(k) {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	if uint32(e) < uint32(aw) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = k
	l = f + 2
	if uint32(d) <= uint32(l) {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j+l<<2)))
	if uint32(e) < uint32(ax) {
		B = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = l
	o = f + 3
	if uint32(d) <= uint32(o) {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j+o<<2)))
	if uint32(e) < uint32(ay) {
		B = l
		goto f
	}
	p = o
	goto y
G:
	i = f
	goto d
z:
	A = p
	goto F
B:
	z = O
	goto C
D:
	s = q
	goto E
q:
	R = 1073741823
	S = C + 1
	if uint32(R) <= uint32(S) {
		goto H
	}
	T = S
I:
	D = T
	goto e
H:
	T = R
	goto I
r:
	X = V
	goto s
}
func Fn3273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, A, f, B, g, C, h, D, i, x, j, s, y, z int32
	var k, t, E, u, l, v, w, F, n, G, H, o, I, J, p, K int32
	var L, q, N, O, r, P int32
	_ = E
	d = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) < uint32(c) {
		goto b
	}
	F = m.G0
	n = F - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	m.StepsLeft = b - 1
	G = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = G
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G0
	r = O - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = P
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G0
	q = L - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = b - 1
	N = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = N
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = m.G0
	p = J - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	m.StepsLeft = b - 1
	K = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = K
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = m.G0
	o = H - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	m.StepsLeft = b - 1
	I = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = I
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	if uint32(A) <= uint32(l1) {
		goto g
	}
	i = 0
h:
	x = c - 2
	if uint32(x) <= uint32(i) {
		goto i
	}
	j = i
	s = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = int32(uint32(s-j)>>(uint(y)%32)) + j
	k = z + y
	if uint32(c) <= uint32(k) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	E = base.B2i32(uint32(l1) < uint32(t))
	if uint32(l1) < uint32(t) {
		goto k
	}
	u = s
l:
	if uint32(l1) < uint32(t) {
		goto m
	}
	l = k
n:
	if uint32(l) < uint32(u) {
		j = l
		s = u
		goto j
	}
	v = l
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = v
	w = v
a:
	m.StepsLeft = b
	return w
g:
	f = d + 1
	if uint32(c) <= uint32(f) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	if uint32(l1) < uint32(B) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = f
	g = d + 2
	if uint32(c) <= uint32(g) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
	if uint32(l1) < uint32(C) {
		w = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = g
	h = d + 3
	if uint32(c) <= uint32(h) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	if uint32(l1) < uint32(D) {
		w = g
		goto a
	}
	i = h
	goto h
p:
	m.StepsLeft = b
	return d
i:
	v = i
	goto o
k:
	u = z
	goto l
m:
	l = j
	goto n
}
func Fn3400(m *base.Module, l0 int32, l1 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, s, t, g, W, u, v, w, x, X, Y, c, y, Z, aa, z int32
	var A, ab, ac, h, d, B, ad, C, D, e, ae, E, F, G, H, i int32
	var j, k, I, l, af, n, f, ag, o, p, ah, J, K, ai, aj, L int32
	var ak, al, N, am, an, ao, ap, q, aq, ar, O, as, at, P, Q, au int32
	var av, R, aw, ax, S, ay, az, aA, aB, r, aC, aD, T, aE int32
	var aF int64
	_, _, _, _, _ = ag, aq, as, aC, aE
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+24))))
	if V != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
g:
	at = m.G1
	P = 40
	*(*int32)(unsafe.Add(a, uint32(at+P))) = p
	Q = 8530192
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au+P)))
	m.StepsLeft = b - 1
	R = Fn927(m, av)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if aw < 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	S = ax
i:
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aA == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aB = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	r = 25925896
	m.StepsLeft = b - 1
	aC = Fn985(m, Q, aB, 1, r)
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
j:
	m.StepsLeft = b - 1
	aD = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	aE = Fn985(m, R, aD, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[21])) = az
	*(*int32)(unsafe.Add(a, _consts[20])) = ay
	if base.B2i32(S == 0) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ah = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(ah+J))) = s
	K = 8530256
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	if ak < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	al = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = al
o:
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ao == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ap = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	aq = Fn985(m, K, ap, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	ar = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, L, ar, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[21])) = an
	*(*int32)(unsafe.Add(a, _consts[20])) = am
	if base.B2i32(N == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	s = Fn1044(m, l1+4472)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
	t = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+24)), uint32(t))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == t {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(Y) < uint32(c+g) {
		goto t
	}
	z = g
u:
	A = c << 2
	if A != 0 {
		goto v
	}
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac + c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
c:
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[24])))
	B = d & 128
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[25])))
	C = d & 15
	if C == h {
		j = h
		k = h
		goto a
	}
	D = m.G1
	e = D + 52
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[26])))
	if ae != E&1073741823 {
		o = 63
		goto b
	}
	if d&3 != 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[27])))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[27]))) = F - 1
	p = 0
y:
	if p != 0 {
		goto g
	}
	goto f
s:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == v {
		goto z
	}
	x = w
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if u == 4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	goto c
z:
	x = v
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4
	goto c
t:
	y = 3
	m.StepsLeft = b - 1
	Z = Fn11080(m, l0, c, 4, 2, y, y, 268435455)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = aa
	goto u
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, ab+z<<2, X, A)
	goto w
b:
	p = o
	goto y
a:
	I = l1 + 4476
C:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[26])))
	af = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(l), base.Ui32(j)))
	if l != af {
		goto C
	}
	n = 0
	if base.B2i32(C == n)|base.B2i32(B == n) == n {
		goto D
	}
E:
	f = 0
	if base.B2i32(ad == f)&base.B2i32(f <= l) != 0 {
		o = f
		goto b
	}
	ag = base.AtomicNotify(m, I, int32(0), int32(1))
	o = f
	goto b
d:
	if B != 0 {
		goto F
	}
G:
	G = E << 1 & (d << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[28])))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	if i == D+124 {
		j = G
		k = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = H
	j = G
	k = e
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l1 + 4488
	goto G
D:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto E
n:
	N = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	S = 0
	goto i
k:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn3437(m *base.Module, l0 int32, l1 int32) {
	var al uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, am, D, an, ao, E, F, G, H, I, q, r, s, ap int32
	var aq, ar, t, u, as, at, J, K, L, N, O, au, d, v, c, f int32
	var P, Q, R, S, T, g, U, V, W, w, x, av, aw, ax, y, e int32
	var j, k, l, X, n, ay, Y, o, p, Z, aa, z, ab, ac, ad, h int32
	var ae, af, ag, i, ah, ai, aj, ak int32
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1044480
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C + 4096
	am = 192
	D = l0 + am
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+192))))
	if an&1 == A {
		goto e
	}
	I = A
f:
	q = I
	r = B + 1043952
	s = C + 4624
g:
	al++
	if al&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q<<14+l0)+512)))
	if ap == 1 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ar + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = q + 1
	if t == 64 {
		goto b
	}
	u = int32(uint32(t) >> 5)
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+u<<2)))))
	J = at & (int32(-1) << (uint(t) % 32))
	if J == as {
		goto j
	}
	L = J
	N = u
k:
	O = 528
	q = base.I32_ctz(L) | N<<5
	r = r - O
	s = s + O
	goto g
b:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if au != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
e:
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	E = ao & -2
	if E != 0 {
		goto n
	}
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+196))))
	if F == 0 {
		goto b
	}
	G = F
	H = 32
o:
	I = H | base.I32_ctz(G)
	goto f
n:
	G = E
	H = 0
	goto o
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aq + 1
	goto i
j:
	if u == 1 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+196))))
	if K == 0 {
		goto b
	}
	L = K
	N = 1
	goto k
l:
	d = l0 + 200
	v = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if c&1 == v {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != 0 {
		w = v
		x = Q
		goto c
	}
	R = v
q:
	S = int32(-2) << (uint(R) % 32) & c
	if S == 0 {
		goto a
	}
	T = base.I32_ctz(S)
	if 16 < uint32(T) {
		goto a
	}
	g = T
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if U != 0 {
		w = g
		x = U
		goto c
	}
	if g == 16 {
		goto a
	}
	V = int32(-2) << (uint(g) % 32) & c
	if V == 0 {
		goto a
	}
	W = base.I32_ctz(V)
	if uint32(W) <= 16 {
		g = W
		goto r
	}
a:
	goto m
s:
	ak = 1
	m.StepsLeft = b - 1
	Fn10874(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = w
	e = x
	j = av
	k = aw
	l = ax
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	n = l + X
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = n
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = e - ay + 16
	o = j + Y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	p = k - Y
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&X == 0 {
		goto t
	}
u:
	z = y + 1
	if z == 17 {
		goto a
	}
	if 32 <= uint32(z) {
		goto s
	}
	ab = -1
	ac = ab << (uint(z) % 32) & c
	ad = base.I32_ctz(ac)
	if ac != 0 {
		goto v
	}
	h = ab
w:
	if 16 < uint32(h) {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+h<<2)))
	if ae != 0 {
		y = ad
		e = ae
		j = o
		k = p
		l = n
		goto d
	}
	if h == 16 {
		goto a
	}
	af = int32(-2) << (uint(h) % 32) & c
	if af == 0 {
		goto a
	}
	ag = base.I32_ctz(af)
	if 16 < uint32(ag) {
		goto a
	}
	i = ag
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+i<<2)))
	if ah != 0 {
		y = i
		e = ah
		j = o
		k = p
		l = n
		goto d
	}
	if i == 16 {
		goto a
	}
	ai = int32(-2) << (uint(i) % 32) & c
	if ai == 0 {
		goto a
	}
	aj = base.I32_ctz(ai)
	if uint32(aj) <= 16 {
		i = aj
		goto x
	}
	goto a
p:
	if c == 0 {
		goto a
	}
	f = base.I32_ctz(c)
	if 16 < uint32(f) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+f<<2)))
	if P != 0 {
		w = f
		x = P
		goto c
	}
	if f == 16 {
		goto a
	}
	R = f
	goto q
t:
	aa = Z & -2
	if aa != 0 {
		e = aa
		j = o
		k = p
		l = n
		goto d
	}
	goto u
v:
	h = ad
	goto w
}
func Fn3475(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, l, n, e, f, C, o, D, p, q, r, s, i, t int32
	var u, v, j, g, w, k, E, x, F, y, z, A, B int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 8 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto f
	}
a:
	r = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return B
c:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	B = 1
	goto b
g:
	i = 1
	t = 0
	u = c << 4
	v = c<<(uint(i)%32) | base.B2i32(7 < uint32(i<<(uint(t-base.I32_clz(u-i))%32)-u))
	m.StepsLeft = a - 1
	j = Fn1061(m, v<<3)
	b = m.M
	a = m.StepsLeft
	if j == t {
		B = 0
		goto b
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = g + j
	k = g + d
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(w))) = E
	x = 4
	F = *(*int32)(unsafe.Add(b, uint32(k+x)))
	*(*int32)(unsafe.Add(b, uint32(w+x))) = F
	y = 8
	if uint32(k+y) < uint32(d+c<<3) {
		g = g + y
		goto h
	}
	z = j
	A = v
	goto c
i:
	m.StepsLeft = a - 1
	s = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		z = s
		A = 1
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto i
	}
	if uint32(c) < 134217728 {
		goto g
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	n = 8
	e = h
	f = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	o = 4
	D = *(*int32)(unsafe.Add(b, uint32(f+o)))
	*(*int32)(unsafe.Add(b, uint32(e+o))) = D
	p = 8
	q = f + p
	if uint32(q) < uint32(l<<3+n) {
		e = e + p
		f = q
		goto j
	}
	goto a
	goto a
}
func Fn3481(m *base.Module, l0 int32) int32 {
	var V uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, c, W, w, x, y, X, d, i, f, z, Y, A, B, g int32
	var Z, C, D, E, F, j, k, l, n, o, aa, p, h, ab, q, r int32
	var ac, s, G, ad, ae, af, ag, H, ah, I, ai, aj, J, K, ak, al int32
	var L, am, an, N, ao, ap, aq, ar, t, as, at, O, au, av, P, Q int32
	var aw, ax, R, ay, az, S, aA, aB, aC, aD, u, aE, aF, T, aG int32
	var U, aH, aI int64
	_, _, _, _, _ = ab, as, au, aE, aG
	v = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	W = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+56)), uint32(W))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	w = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4294967296
	m.StepsLeft = b - 1
	y = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if y == v {
		goto d
	}
	aj = m.G1
	J = 40
	*(*int32)(unsafe.Add(a, uint32(aj+J))) = y
	K = 8530256
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+J)))
	m.StepsLeft = b - 1
	L = Fn927(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	if am < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	N = an
f:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if aq == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ar = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, K, ar, 1, t)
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
g:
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
	*(*int32)(unsafe.Add(a, _consts[21])) = ap
	*(*int32)(unsafe.Add(a, _consts[20])) = ao
	if base.B2i32(N == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = m.G1
	P = 40
	*(*int32)(unsafe.Add(a, uint32(av+P))) = r
	Q = 8530192
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+P)))
	m.StepsLeft = b - 1
	R = Fn927(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if ay < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	az = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	S = az
l:
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aC == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aD = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aE = Fn985(m, Q, aD, 1, u)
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
m:
	m.StepsLeft = b - 1
	aF = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	aG = Fn985(m, R, aF, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[21])) = aB
	*(*int32)(unsafe.Add(a, _consts[20])) = aA
	if base.B2i32(S == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	m.StepsLeft = b - 1
	X = Fn3478(m, l0, e+-20, e+-56)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	z = f & 128
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = f & 15
	if A == i {
		k = i
		l = i
		goto a
	}
	B = m.G1
	g = B + 52
	Z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z != C&1073741823 {
		q = 63
		goto b
	}
	if f&3 != 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D - 1
	r = 0
p:
	if r != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ac != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if x != I {
		goto s
	}
t:
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+56)), uint32(ai))
	m.G0 = c - -64
	m.StepsLeft = b
	return X
b:
	r = q
	goto p
a:
	n = d + 4
u:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(o), base.Ui32(k)))
	if o != aa {
		goto u
	}
	p = 0
	if base.B2i32(A == p)|base.B2i32(z == p) == p {
		goto v
	}
w:
	h = 0
	if base.B2i32(Y == h)&base.B2i32(h <= o) != 0 {
		q = h
		goto b
	}
	ab = base.AtomicNotify(m, n, int32(0), int32(1))
	q = h
	goto b
c:
	if z != 0 {
		goto x
	}
y:
	E = C << 1 & (f << 29) >> 31 & 2147483647
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	if j == B+124 {
		k = E
		l = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = F
	k = E
	l = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = d + 16
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 0
	goto w
q:
	s = 0
	G = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+s)))
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+324))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	H = G + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(H) < uint32(ah) {
		s = s + 4
		G = H
		goto z
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto t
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
func Fn3514(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, h, w, x, y, z, A, d, B, k, l, i, e, n int32
	var C, D, o, p, j, q, f, E, r, F, g, s, G, H, I int32
	var t int64
	_, _ = B, G
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(h+776)))
	if x == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if y&1 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn6654(m, z, c+4)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	A = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(A)
	m.StepsLeft = b - 1
	Fn6653(m, c+4)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	k = *(*int32)(unsafe.Add(a, uint32(d)+112))
	l = k << 2
	i = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if k == 0 {
		j = i
		goto b
	}
	e = i
	n = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if D != 1 {
		j = e
		goto b
	}
	o = 4
	p = n - o
	if p != 0 {
		e = e + o
		n = p
		goto d
	}
c:
	G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5686(m, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	q = l + i
	if j == q {
		goto c
	}
	f = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	m.StepsLeft = b - 1
	Fn3841(m, E, l0, c+4)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+2308))
	if g != 0 {
		goto f
	}
g:
	s = f + 4
	if s != q {
		f = s
		goto e
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+124)) = t
	goto g
}
func Fn3547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, t, g, h, i, j, u, v, k, l, n, w, o int32
	var x, f, y, z, d, p, A, B, C, q, D, E, F, G, H int32
	_, _, _, _ = v, x, C, H
	r = m.G0
	c = r - 16
	m.G0 = c
	e = l1 & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	g = int32(uint32(l1) >> 3)
	h = int32(1) << (uint(g) % 32)
	i = e - -64
	j = i + int32(uint32(l1)>>6)&16380 - 256
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if h&u != 0 {
		goto a
	}
	if t == 2 {
		goto d
	}
	k = 1
	l = g&131071 + k
	n = i + int32(uint32(l)>>3)&32764 - 256
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	o = k << (uint(l) % 32)
	if w&o != 0 {
		goto a
	}
	x = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(o)))
e:
	f = 0
	if l1 == f {
		d = f
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y != 0 {
		d = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
	d = l0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8457397)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == D {
		goto c
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(q))
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E != 0 {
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
	v = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(h)))
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, y, g, z, h, A, i, B, j, k, C, f, l, n, o int32
	var D, E, p, q, d, r, s, F, t, u, G, H, v, w int32
	_, _ = E, H
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	e = c & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		goto b
	}
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if A == 2 {
		goto d
	}
	i = base.B2i32(h == 3)
e:
	if i != 1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B != 0 {
		f = g
		l = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == k {
		f = l0
		l = j
		goto c
	}
	v = l0
	w = j
f:
	*(*int32)(unsafe.Add(a, uint32(v)+104)) = w
b:
	m.StepsLeft = b
	return 1
d:
	i = base.B2i32(int32(1)<<(uint(h)%32)&140 != g)
	goto e
c:
	n = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	o = e + int32(uint32(c)>>6)&16380 - 192
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if n&D != 0 {
		goto a
	}
	E = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, c)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	v = f
	w = l
	goto f
g:
	if p&32 == 0 {
		goto a
	}
	q = c
h:
	x++
	if x&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&16 == 0 {
		goto a
	}
	s = d & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F != 0 {
		goto a
	}
	t = int32(1) << (uint(int32(uint32(d)>>3)) % 32)
	u = s + int32(uint32(d)>>6)&16380 - 192
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if t&G != 0 {
		goto a
	}
	H = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(t)))
	if r&32 != 0 {
		q = d
		goto h
	}
	goto a
	goto a
}
func Fn3664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, g, A, h, B, i, C, j, k, D, f, l, n int32
	var o, E, F, p, q, d, r, s, G, t, u, H, I, v, w int32
	_, _ = F, I
	y = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == y {
		goto b
	}
	e = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto b
	}
	g = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if B == 2 {
		goto d
	}
	i = base.B2i32(h == 3)
e:
	if i != 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C != 0 {
		f = g
		l = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == k {
		f = l0
		l = j
		goto c
	}
	v = l0
	w = j
f:
	*(*int32)(unsafe.Add(a, uint32(v)+104)) = w
b:
	m.StepsLeft = b
	return 1
d:
	i = base.B2i32(int32(1)<<(uint(h)%32)&140 != g)
	goto e
c:
	n = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	o = e + int32(uint32(c)>>6)&16380 - 192
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if n&E != 0 {
		goto a
	}
	F = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, c)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	v = f
	w = l
	goto f
g:
	if p&32 == 0 {
		goto a
	}
	q = c
h:
	x++
	if x&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&16 == 0 {
		goto a
	}
	s = d & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != 0 {
		goto a
	}
	t = int32(1) << (uint(int32(uint32(d)>>3)) % 32)
	u = s + int32(uint32(d)>>6)&16380 - 192
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if t&H != 0 {
		goto a
	}
	I = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(t)))
	if r&32 != 0 {
		q = d
		goto h
	}
	goto a
	goto a
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, n, z, A, o, B, f, p, C, q, D, r, s, t, E int32
	var g, F, e, G, h, H, I, u, v, J, c, K, L, w, k, x int32
	var N, l, O, i, P, Q, j, R int32
	_ = L
	y = m.G0
	d = y - 16
	m.G0 = d
	switch l1 - 66 {
	case 0:
		goto c
	case 1:
		l = 128
		goto a
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if n != 0 {
		goto d
	}
	o = 127
e:
	if 66 <= uint32(l1) {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[32]))))
	f = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(f) {
		goto h
	}
	p = f << 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))))
	if C == o {
		l = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))))
	if q != 127 {
		f = q
		goto g
	}
	if l1 != 66 {
		goto i
	}
	r = 8564589
j:
	s = 66
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if t == 0 {
		e = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(E+t-1))))
	if base.B2i32(g == 0)|base.B2i32(g == 127) != 0 {
		e = s
		goto b
	}
	if 127 <= uint32(g) {
		goto k
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g<<4)+uint32(_consts[35]))))
	e = F
b:
	if e != 66 {
		goto l
	}
	u = 8564589
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	v = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	K = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[36])), base.Ui32(v), base.Ui32(int32(1))))
	if K == v {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = m.G0
	j = Q - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	m.StepsLeft = b - 1
	R = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = R
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G0
	i = O - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 66
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = P
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
c:
	l = 127
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n-1))))
	o = A
	goto e
o:
	m.StepsLeft = b - 1
	Fn10874(m, l1, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 66 <= uint32(l1) {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[37])))
	r = D
	goto j
k:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.StepsLeft = b - 1
	H = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = H
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn10874(m, e, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if 66 <= uint32(e) {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[37])))
	u = I
	goto m
q:
	*(*int32)(unsafe.Add(a, _consts[7])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1024
	m.StepsLeft = b - 1
	L = Fn10906(m, c+16, 8451942, d)
	a = m.M
	b = m.StepsLeft
	w = 1023
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) <= uint32(k) {
		goto s
	}
	x = k
t:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[38]))) = uint8(N)
	if 1024 <= uint32(k) {
		goto r
	}
	m.G0 = c + 32
	goto q
s:
	x = w
	goto t
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, f, c, B, aS, aT, R, aU, aV, aW, S, g, aX, aY, j, aZ int32
	var T, a0, U, V, W, a1, X, Y, Z, aa, ab, a2, a3, a4, a5, a6 int32
	var k, ac, a7, a8, ad, a9, l, ae, ba, af, bb, ag, ah, bc, n, bd int32
	var C, be, bf, h, bg, e, ai, bh, bi, bj, bk, bl, aj, o, bm, D int32
	var bn, r, bo, bp, ak, bq, al, br, bs, am, i, bt, p, bu, an, bv int32
	var ao, ap, aq, bw, ar, as, at, au, bx, av, by, bz, bA, d, aw, E int32
	var F, bB, G, bC, ax, bD, bE, bF, bG, bH, q, bI, H, bJ, s, bK int32
	var bL, bM, ay, az, aA int32
	var bN, bO, aB, I, t, bP, J, aC, u, aD, aE, K, bQ, bR, bS, bT int64
	var bU, bV, L, aF, v, w, bW, bX, aG, N, x, bY, O, aH, y, aI int64
	var aJ, P, bZ, b0, aK, b1, aL, b2, b3, aM, z, aN, aO, aP, b4, b5 int64
	var b6, b7, Q, aQ, A int64
	_, _, _, _, _, _, _, _ = aZ, bh, bl, bq, bu, bC, bD, bH
	aR = m.G0
	f = aR - 32
	m.G0 = f
	c = l0 + 144
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if B == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+B-1))))
	if aT != 0 {
		goto b
	}
	R = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	S = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(aW+R-S))))
	*(*uint8)(unsafe.Add(a, uint32(aU+aV))) = uint8(g)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = aX + S
	aY = m.G0
	j = aY - 16
	m.G0 = j
	m.StepsLeft = b - 1
	aZ = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < 127 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G0
	k = a6 - 16
	m.G0 = k
	switch int32(-47) {
	case 0:
		goto l
	case 1:
		h = 128
		goto c
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ac != 0 {
		goto m
	}
	ad = 127
n:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	l = a9
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(l) {
		goto p
	}
	ae = l << 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[33]))))
	if ba == ad {
		h = l
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[34]))))
	if af != 127 {
		l = af
		goto o
	}
	m.StepsLeft = b - 1
	bb = Fn3719(m, 19)
	a = m.M
	b = m.StepsLeft
	ag = 66
	ah = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ah == 0 {
		C = ag
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ah-1))))
	if base.B2i32(n == 0)|base.B2i32(n == 127) != 0 {
		C = ag
		goto f
	}
	if 127 <= uint32(n) {
		goto q
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n<<4)+uint32(_consts[35]))))
	C = bd
f:
	m.StepsLeft = b - 1
	be = Fn3719(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8451942, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	a4 = 128
	*(*uint8)(unsafe.Add(a, uint32(a2+a3))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = a5 + 1
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ab != 0 {
		R = ab
		goto j
	}
	goto r
t:
	aa = 0
	m.StepsLeft = b - 1
	Fn10874(m, aa, aa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Z = 0
	m.StepsLeft = b - 1
	Fn10874(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	bO = *(*int64)(unsafe.Add(a, uint32(j)))
	aB = bN + bO*1000000000
	T = c - -64 + g<<3
	I = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(aB) < uint64(I) {
		goto v
	}
	t = aB
w:
	if g != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = t
	V = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if V == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = V - 1
	bP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	J = bP
y:
	aC = 9223372036854775807
	u = t - J
	if uint64(aC) <= uint64(u) {
		goto z
	}
	aD = u
A:
	if 0 < u {
		goto B
	}
	aE = u
C:
	if uint64(J) < uint64(t) {
		goto D
	}
	K = aE
E:
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if W != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	Y = c + g<<3
	bR = *(*int64)(unsafe.Add(a, uint32(Y)+1104))
	*(*int64)(unsafe.Add(a, uint32(Y)+1104)) = bR + K
	m.G0 = j + 16
	goto s
v:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(a0)
	t = I
	goto w
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if U == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = U - 1
	J = I
	goto y
z:
	aD = aC
	goto A
B:
	aE = int64(-9223372036854775807 - 1)
	goto C
D:
	K = aD
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = a1 + W*2176 + g<<3 - 2072
	bQ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bQ + K
	goto G
H:
	bg = m.G0
	e = bg - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ai == 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+ai-1))))
	m.StepsLeft = b - 1
	bl = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	bU = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	L = bU + bV*1000000000
	aj = 127
	o = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bk == aj {
		goto J
	}
	if o == 0 {
		ak = aj
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bm+o-1))))
	if 127 <= uint32(D) {
		ak = D
		goto g
	}
	aF = *(*int64)(unsafe.Add(a, uint32(c - -64 + D<<3)))
	if uint64(aF) <= uint64(L) {
		goto K
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bn)
	r = o
	v = aF
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bo+r))) = uint8(h)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bp + 1
	if 127 <= uint32(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c+h<<3)+64)) = v
	m.G0 = e + 16
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	m.StepsLeft = b - 1
	bq = Fn3478(m, l1, l2, f)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if al != 0 {
		goto M
	}
	am = 127
N:
	i = am & 255
	bt = m.G0
	p = bt - 16
	m.G0 = p
	m.StepsLeft = b - 1
	bu = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	if uint32(i) < 127 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = k + 16
	goto H
l:
	h = 127
	goto c
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+ac-1))))
	ad = a8
	goto n
q:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, h, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn10874(m, ak, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	bh = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	bS = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	bT = *(*int64)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	r = bi
	v = bS + bT*1000000000
	goto d
J:
	r = o
	v = L
	goto d
K:
	r = o
	v = L
	goto d
M:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+al-1))))
	am = bs
	goto N
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bx != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if av == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+av-1))))
	if bz != 128 {
		goto a
	}
	bA = m.G0
	d = bA - 16
	m.G0 = d
	aw = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aw != 0 {
		goto Q
	}
	az = 0
	m.StepsLeft = b - 1
	Fn10874(m, az, az)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	au = 0
	m.StepsLeft = b - 1
	Fn10874(m, au, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	at = 0
	m.StepsLeft = b - 1
	Fn10874(m, at, at)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bW = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	bX = *(*int64)(unsafe.Add(a, uint32(p)))
	aG = bW + bX*1000000000
	an = c - -64 + i<<3
	N = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(aG) < uint64(N) {
		goto T
	}
	x = aG
U:
	if i != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = x
	ap = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ap == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ap - 1
	bY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	O = bY
W:
	aH = 9223372036854775807
	y = x - O
	if uint64(aH) <= uint64(y) {
		goto X
	}
	aI = y
Y:
	if 0 < y {
		goto Z
	}
	aJ = y
aa:
	if uint64(O) < uint64(x) {
		goto ab
	}
	P = aJ
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aq != 0 {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	as = c + i<<3
	b0 = *(*int64)(unsafe.Add(a, uint32(as)+1104))
	*(*int64)(unsafe.Add(a, uint32(as)+1104)) = b0 + P
	m.G0 = p + 16
	goto P
T:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bv)
	x = N
	goto U
V:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ao == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ao - 1
	O = N
	goto W
X:
	aI = aH
	goto Y
Z:
	aJ = int64(-9223372036854775807 - 1)
	goto aa
ab:
	P = aI
	goto ac
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = bw + aq*2176 + i<<3 - 2072
	bZ = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = bZ + P
	goto ae
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn10874(m, aA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = E
	if E == 0 {
		goto i
	}
	F = E
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bB+F-1))))
	if uint32((G-127)&255) < 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = F - 1
	if G != 0 {
		goto ag
	}
	aK = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	bC = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	aL = 9223372036854775807
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	b3 = *(*int64)(unsafe.Add(a, uint32(d)))
	aM = b2 + b3*1000000000
	z = aM - aK
	if uint64(aL) <= uint64(z) {
		goto ah
	}
	aN = z
ai:
	if 0 < z {
		goto aj
	}
	aO = z
ak:
	if uint64(aK) < uint64(aM) {
		goto al
	}
	aP = aO
am:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = b1 + aP
	ax = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ax == 0 {
		goto an
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+ax-1))))
	m.StepsLeft = b - 1
	bH = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	b6 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)))
	Q = b6 + b7*1000000000
	q = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bG == 127 {
		goto ao
	}
	if q == 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(bI+q-1))))
	if 127 <= uint32(H) {
		aA = H
		goto h
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c - -64 + H<<3)))
	if uint64(aQ) <= uint64(Q) {
		goto aq
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bJ)
	s = q
	A = aQ
e:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(bK+s))) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = A
	bM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bM + 1
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if ay != 0 {
		F = ay
		goto af
	}
i:
	m.G0 = d + 16
	goto a
ag:
	m.StepsLeft = b - 1
	Fn3730(m, c, G)
	a = m.M
	b = m.StepsLeft
	goto ar
ah:
	aN = aL
	goto ai
aj:
	aO = int64(-9223372036854775807 - 1)
	goto ak
al:
	aP = aN
	goto am
an:
	m.StepsLeft = b - 1
	bD = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	b5 = *(*int64)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	s = bE
	A = b4 + b5*1000000000
	goto e
ao:
	s = q
	A = Q
	goto e
ap:
	aA = 127
	goto h
aq:
	s = q
	A = Q
	goto e
}
func Fn3998(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a3, b, ai, aj, t, d, ak, al, a4, g, am, an, i, e, a5, a6 int32
	var ao, u, O, ap, P, v, w, aq, ar, as, Q, j, k, a7, at, au int32
	var x, R, a8, av, S, y, z, aw, ax, ay, T, l, n, a9, az, aA int32
	var A, B, aB, U, aC, ba, aD, V, W, bb, bc, aE, bd, h, aF, aG int32
	var o, f, be, bf, aH, C, X, aI, Y, D, E, aJ, aK, aL, Z, p int32
	var q, bg, aM, aN, F, aa, bh, aO, ab, G, H, aP, aQ, aR, ac, r int32
	var s, bi, aS, aT, I, J, aU, ad, aV, bj, aW, ae, af, bk, bl, aX int32
	var aY, bm, aZ, K, bn, a0, bo, bp int32
	var ag, a1, bq, L, ah, a2, br, N int64
	_ = bp
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aj = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	t = b + 48
	a1 = base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	bq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	d = b + 56
	ak = b + 16
	al = b + 55
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	L = *(*int64)(unsafe.Add(a, uint32(b+24)))
	g = base.I32_wrap_i64(L)
	am = (a4 - g) << 3
	an = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	i = base.I32_wrap_i64(int64(uint64(L) >> 32))
	e = am + (an - i)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a5 == ai {
		goto l
	}
	if 4294967296 <= uint64(L) {
		goto m
	}
	S = g
	y = e
n:
	if 32 <= uint32(y) {
		goto o
	}
	l = S
	n = y
p:
	if n == 0 {
		A = l
		B = n
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	az = -1
	aA = (a9 ^ az) & int32(uint32(az)>>(uint(32-n)%32))
	if aA == 0 {
		A = l
		B = n
		goto a
	}
	V = l
	W = aA
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(W)
b:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb != t {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc != 0 {
		goto c
	}
	if ag == 0 {
		goto q
	}
	aY = base.I32_wrap_i64(base.I64_ctz(ag))
r:
	m.G0 = b + 80
	m.StepsLeft = c
	return aY
g:
	U = am + an
	aC = 31
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U & aC
	ba = base.I32_div_s(U-aC, int32(32))
	if 0 <= e {
		goto s
	}
	aD = ba
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + aD<<2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(aB)
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	goto b
l:
	if 4294967296 <= uint64(L) {
		goto u
	}
	P = g
	v = e
v:
	if 32 <= uint32(v) {
		goto w
	}
	j = P
	k = v
x:
	if k == 0 {
		A = j
		B = k
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	at = a7 & int32(base.Ui32(int32(-1))>>(uint(32-k)%32))
	if at == 0 {
		A = j
		B = k
		goto a
	}
	V = j
	W = at
	goto f
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = -1
	u = 32 - i
	if uint32(e) < uint32(u) {
		goto y
	}
	O = u
z:
	ap = a6 & (ao << (uint(i) % 32) & int32(uint32(ao)>>(uint(u-O)%32)))
	if ap != 0 {
		aB = ap
		goto h
	}
	if uint32(e) <= uint32(u) {
		goto g
	}
	P = g + 4
	v = e - O
	goto v
y:
	O = e
	goto z
w:
	w = P
	aq = v
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar != 0 {
		V = w
		W = ar
		goto f
	}
	as = w + 4
	Q = aq - 32
	if 31 < uint32(Q) {
		w = as
		aq = Q
		goto A
	}
	j = as
	k = Q
	goto x
m:
	au = -1
	x = 32 - i
	if uint32(e) < uint32(x) {
		goto B
	}
	R = x
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	av = au << (uint(i) % 32) & int32(uint32(au)>>(uint(x-R)%32)) & (a8 ^ -1)
	if av != 0 {
		aB = av
		goto h
	}
	if uint32(e) <= uint32(x) {
		goto g
	}
	S = g + 4
	y = e - R
	goto n
B:
	R = e
	goto C
o:
	z = S
	aw = y
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax != -1 {
		goto E
	}
	ay = z + 4
	T = aw - 32
	if 31 < uint32(T) {
		z = ay
		aw = T
		goto D
	}
	l = ay
	n = T
	goto p
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(ax ^ -1)
	goto b
s:
	aD = int32(uint32(U) >> 5)
	goto t
c:
	bm = m.G0
	aZ = 16
	K = bm - aZ
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = 8455759
	bn = m.G0
	a0 = bn - aZ
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = K
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	bp = Fn1052(m, bo, 8627305, K)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	a2 = base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = base.I32_wrap_i64(N)
	aF = (bd - h) << 3
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = base.I32_wrap_i64(int64(uint64(N) >> 32))
	f = aF + (aG - o)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if be == aE {
		goto F
	}
	if 4294967296 <= uint64(N) {
		goto G
	}
	ab = h
	G = f
H:
	if 32 <= uint32(G) {
		goto I
	}
	r = ab
	s = G
J:
	if s == 0 {
		I = r
		J = s
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = -1
	aT = (bi ^ aS) & int32(uint32(aS)>>(uint(32-s)%32))
	if aT == 0 {
		I = r
		J = s
		goto d
	}
	ae = r
	af = aT
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(af)
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bk != t {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl != 0 {
		goto c
	}
	if ah == 0 {
		goto K
	}
	aX = base.I32_wrap_i64(base.I64_ctz(ah)) - -64
L:
	aY = aX
	goto r
j:
	ad = aF + aG
	aV = 31
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad & aV
	bj = base.I32_div_s(ad-aV, int32(32))
	if 0 <= f {
		goto M
	}
	aW = bj
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + aW<<2
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(aU)
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto e
F:
	if 4294967296 <= uint64(N) {
		goto O
	}
	Y = h
	D = f
P:
	if 32 <= uint32(D) {
		goto Q
	}
	p = Y
	q = D
R:
	if q == 0 {
		I = p
		J = q
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = bg & int32(base.Ui32(int32(-1))>>(uint(32-q)%32))
	if aM == 0 {
		I = p
		J = q
		goto d
	}
	ae = p
	af = aM
	goto i
O:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = -1
	C = 32 - o
	if uint32(f) < uint32(C) {
		goto S
	}
	X = C
T:
	aI = bf & (aH << (uint(o) % 32) & int32(uint32(aH)>>(uint(C-X)%32)))
	if aI != 0 {
		aU = aI
		goto k
	}
	if uint32(f) <= uint32(C) {
		goto j
	}
	Y = h + 4
	D = f - X
	goto P
S:
	X = f
	goto T
Q:
	E = Y
	aJ = D
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if aK != 0 {
		ae = E
		af = aK
		goto i
	}
	aL = E + 4
	Z = aJ - 32
	if 31 < uint32(Z) {
		E = aL
		aJ = Z
		goto U
	}
	p = aL
	q = Z
	goto R
G:
	aN = -1
	F = 32 - o
	if uint32(f) < uint32(F) {
		goto V
	}
	aa = F
W:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = aN << (uint(o) % 32) & int32(uint32(aN)>>(uint(F-aa)%32)) & (bh ^ -1)
	if aO != 0 {
		aU = aO
		goto k
	}
	if uint32(f) <= uint32(F) {
		goto j
	}
	ab = h + 4
	G = f - aa
	goto H
V:
	aa = f
	goto W
I:
	H = ab
	aP = G
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if aQ != -1 {
		goto Y
	}
	aR = H + 4
	ac = aP - 32
	if 31 < uint32(ac) {
		H = aR
		aP = ac
		goto X
	}
	r = aR
	s = ac
	goto J
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_ctz(aQ ^ -1)
	goto e
M:
	aW = int32(uint32(ad) >> 5)
	goto N
K:
	aX = -1
	goto L
}
func Fn4161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, w, e, f, x, k, p, q, r, g, l, s, n, h, y int32
	var z, t, u, v, A, c, B, i, j, C int32
	var D, E, F, G, H, I, J, K, L, N int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) < uint32(o) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = d - e
	x = base.I32_div_s(f, int32(20))
	k = x + 1
	if uint32(k) < 214748365 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 20
	m.StepsLeft = b
	return
d:
	A = m.G0
	c = A + -64
	m.G0 = c
	B = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(B)
	H = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	if l == 0 {
		goto a
	}
	i = l
	j = 32
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(C)
	if uint32(i) < 16 {
		goto a
	}
	if 17 < uint32(j) {
		i = int32(uint32(i) >> 4)
		j = j - 1
		goto e
	}
a:
	m.StepsLeft = b - 1
	Fn10871(m, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = base.I32_div_s(o-e, int32(20))
	q = p << 1
	if uint32(k) < uint32(q) {
		goto g
	}
	r = k
h:
	if 107374182 <= uint32(p) {
		goto i
	}
	g = r
j:
	if g == 0 {
		goto k
	}
	if 214748365 <= uint32(g) {
		goto f
	}
	l = g * 20
	m.StepsLeft = b - 1
	s = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto d
	}
	n = s
l:
	h = f + n
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	z = base.I32_div_s(f, int32(-20))
	t = h + z*20
	if f != 0 {
		goto m
	}
n:
	u = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + g*u
	v = h + u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.StepsLeft = b
	return
g:
	r = q
	goto h
i:
	g = 214748364
	goto j
k:
	n = 0
	goto l
m:
	base.MemoryCopy(m, t, e, f)
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, j, y, z, k, d, l, A, e, B, C, f, n, D, o int32
	var p, g, q, r, E, s, t, h, F, u, G, v, i, H, w, I int32
	_, _ = B, H
	x = m.G0
	b = x - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+92))
	m.StepsLeft = c - 1
	k = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
		d = 16
		l = b + d
		A = m.G0
		e = A - d
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		m.StepsLeft = c - 1
		B = Fn1052(m, 25926168, 8634058, l)
		a = m.M
		c = m.StepsLeft
		m.G0 = e + d
		C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if C <= 0 {
		} else {
			f = 4
			n = 0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				o = D + f
				p = *(*int32)(unsafe.Add(a, uint32(o)))
				g = *(*int32)(unsafe.Add(a, uint32(o-4)))
				*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(g)
				*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
				q = 65535
				r = g & q
				if uint32((g-32)&q) <= 94 {
					E = 41
					*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(E)
					*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(r)
					s = 40
				} else {
					s = 0
				}
				*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(s)
				t = 65535
				h = p & t
				if uint32((h-32)&t) <= 94 {
					F = 41
					*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(F)
					*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(h)
					u = 40
				} else {
					u = 0
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = r
				*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(u)
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 22
				G = m.G0
				v = 16
				i = G - v
				m.G0 = i
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
				m.StepsLeft = c - 1
				H = Fn1052(m, 25926168, 8637016, b)
				a = m.M
				c = m.StepsLeft
				m.G0 = i + v
				w = n + 1
				I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				if w < I {
					f = f + 8
					n = w
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return k
}
func Fn4211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, A, b, B, l, n, C, o, f, D, e, E, F, p, g, q int32
	var G, h, H, r, s, I, t, i, J, u, K, L, v, N, w, j int32
	var O, x, P, y, k, Q, z, R, S int32
	_, _, _, _, _ = D, H, J, O, Q
	d = l3
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+74)) = uint16(d)
	if uint32((d-32)&65535) <= 94 {
		B = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(B)
		*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(d)
		l = 40
	} else {
		l = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+52))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+56))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 76
	n = b + 32
	C = m.G0
	o = 16
	f = C - o
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	m.StepsLeft = c - 1
	D = Fn1052(m, 25926168, 8629644, n)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + o
	e = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		E = *(*int32)(unsafe.Add(a, uint32(l4)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(E+e+4))))
		if F != 0 {
			p = 88
		} else {
			p = 46
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
		g = 16
		q = b + g
		G = m.G0
		h = G - g
		m.G0 = h
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
		m.StepsLeft = c - 1
		H = Fn1052(m, 25926168, 8534825, q)
		a = m.M
		c = m.StepsLeft
		m.G0 = h + g
		r = 31
		if e&r == r {
			s = 0
			I = m.G0
			t = 16
			i = I - t
			m.G0 = i
			*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
			m.StepsLeft = c - 1
			J = Fn1052(m, 25926168, 8629911, s)
			a = m.M
			c = m.StepsLeft
			m.G0 = i + t
		} else {
		}
		u = e + 1
		if u != 127 {
			e = u
			continue
		}
		break
		break
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+131)))
	if L != 0 {
		v = 88
	} else {
		v = 46
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	N = m.G0
	w = 16
	j = N - w
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	m.StepsLeft = c - 1
	O = Fn1052(m, 25926168, 8534825, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = j + w
	x = 0
	P = m.G0
	y = 16
	k = P - y
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	m.StepsLeft = c - 1
	Q = Fn1052(m, 25926168, 8634364, x)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+144))
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, z, l1, l2, d, l4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 80
	m.StepsLeft = c
	return
}
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, g, i, z, A, B, C, h, D, t, c, l, n, o, u, j int32
	var v, k, E, F, w, p, G, x, H, I, J, K, d, q, L, N int32
	var e, r, O, P, f, s, Q int32
	_ = G
	y = m.G0
	g = y - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+588))
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if D&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t == 30 {
		goto a
	}
	n = h
	o = t
b:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o + u
	*(*int64)(unsafe.Add(a, uint32(n+o<<3)+16)) = base.I64_extend_i32_u(C) | -489626271744
	m.StepsLeft = b - 1
	j = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	m.StepsLeft = b - 1
	k = Fn1061(m, 1)
	a = m.M
	b = m.StepsLeft
	if k != v {
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(g))) = j
		F = m.G0
		w = 16
		p = F - w
		m.G0 = p
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
		m.StepsLeft = b - 1
		G = Fn1052(m, 25926168, 8634345, g)
		a = m.M
		b = m.StepsLeft
		m.G0 = p + w
		m.StepsLeft = b - 1
		Fn1062(m, k)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
		x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		H = *(*int32)(unsafe.Add(a, uint32(x)))
		I = *(*int32)(unsafe.Add(a, uint32(H)+8))
		m.StepsLeft = b - 1
		J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l2)
		a = m.M
		b = m.StepsLeft
		m.G0 = g + 16
		m.StepsLeft = b
		return J
	}
	P = m.G0
	f = P - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8494528
	s = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, Q, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = s
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G0
	e = N - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8494528
	r = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, r, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, O, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = r
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	d = K - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8474120
	q = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, q, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, L, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = q
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	c = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	n = c
	o = l
	goto b
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, e, f, g, h, w, x, i, j, k, q, r, s, l int32
	var n, t, y, z, o, A, c, p, B int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25410332
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(u) <= 3 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(w) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		j = g
		goto c
	}
a:
	m.StepsLeft = b - 1
	x = Fn2611(m, d, 4)
	a = m.M
	b = m.StepsLeft
	i = x
d:
	if i == 0 {
		goto e
	}
	j = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < q {
		goto f
	}
	r = 1
	s = q<<(uint(r)%32) | r
	m.StepsLeft = b - 1
	l = Fn11164(m, l2, s, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < n {
		goto g
	}
	o = n
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l+o<<2))) = l1
	m.StepsLeft = b
	return l0
e:
	A = m.G0
	c = A - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	p = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, p, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, B, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = p
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	v = Fn2612(m, d, 4)
	a = m.M
	b = m.StepsLeft
	i = v
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(j+k<<2))) = l1
	m.StepsLeft = b
	return l0
g:
	t = n << 2
	if t != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = z
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, l, y, t)
	goto j
}
func Fn4340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, j, d, o, p, q, f, g, B, r, C, D, E, F int32
	var G, H, I, J, i, k, c, e, K, s, L, t, u, N, O, v int32
	var P, w, x, y, Q, R, z int32
	var A, S, T, U, V, W int64
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n < l {
		goto f
	}
	j = 1
	d = n << (uint(j) % 32)
	o = 0
	if d == o {
		f = o
		goto c
	}
	A = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(j)
	p = base.I32_wrap_i64(A)
	if uint32(d|j) < 65536 {
		f = p
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != 0 {
		goto g
	}
	q = p
h:
	f = q
c:
	m.StepsLeft = b - 1
	g = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	r = 0
	if base.B2i32(B&3 == r)|base.B2i32(f == r) != 0 {
		goto d
	}
	base.MemoryFill(m, g, int32(0), f)
d:
	if g == 0 {
		goto i
	}
	c = g
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	K = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = K
	T = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	s = c + d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	t = s - L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if u != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = P << 3
	if w != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = d - (R + Q<<3) - 44
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	z = 1
o:
	m.StepsLeft = b
	return z
f:
	m.StepsLeft = b - 1
	Fn6684(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	q = -1
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+112))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	G = *(*int32)(unsafe.Add(a, uint32(F)+968))
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, C+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if k == 0 {
		z = l
		goto o
	}
	c = k
	goto j
e:
	goto s
a:
	k = 0
	goto e
b:
	if i != 0 {
		k = i
		goto e
	}
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	m.StepsLeft = b - 1
	J = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	i = J
	goto b
r:
	m.StepsLeft = b - 1
	I = Fn1064(m, 0, d)
	a = m.M
	b = m.StepsLeft
	i = I
	goto b
q:
	m.StepsLeft = b - 1
	H = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	i = H
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	base.MemoryCopy(m, t, O, u)
	goto l
m:
	x = 44
	base.MemoryCopy(m, c+x, v+x, w)
	goto n
}
func Fn4353(m *base.Module, l0 int32) {
	a := m.M
	var e, o, d, b, h, p, g, k int32
	var i, c, f, j, l, n int64
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	i = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	f = 27
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i
	d = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	b = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = h
	j = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+768)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+812)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+792)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = h
	l = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+804)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+816)) = l
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(l0)+828)) = j
	g = l0 + 844
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+460)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(g)+468)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 856
	k = l0 + 1324
	*(*int32)(unsafe.Add(a, uint32(g)+484)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+480)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+476)) = l0 + 1316
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, ac, ad, i, ae, af, J, v, ag, K, ah, w, x, L, ai int32
	var aj, ak, al, am, an, f, j, ao, y, k, ap, z, N, O, aq, P int32
	var Q, ar, as, at, e, R, l, au, A, n, av, B, S, T, aw, U int32
	var V, ax, ay, az, d, aA, W, r, s, aB, C, X, aC, aD, aE, D int32
	var aF, E, aG, Y, Z, aH, o, aa, aI, g, p, t, aJ, F, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, G, aU, q, aV, aW, H, aX, aY int32
	var aZ, u, a0 int32
	var a1, h, I int64
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ac) < uint32(ad) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G0
	u = aZ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	m.StepsLeft = b - 1
	a0 = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a0
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae&380 == 12 {
		goto k
	}
	m.StepsLeft = b - 1
	a1 = Fn4943(m, l2, c+16, 0)
	a = m.M
	b = m.StepsLeft
	s = base.I32_wrap_i64(a1)
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 32
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	C = 0
	if s == C {
		H = C
		goto g
	}
	X = c + 12
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aE = Fn5362(m, l1, X, 1)
	a = m.M
	b = m.StepsLeft
	D = aE
n:
	if D == 0 {
		H = C
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(D) | -493921239040
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	E = aF - 1
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(Z) <= uint32(E) {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = aH + E<<3
	aa = 16
	aI = m.G0
	g = aI - aa
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	p = base.I32_wrap_i64(h)
	t = p & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if aK == 0 {
		goto b
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aL)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if aM == 1 {
		goto o
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aR, p, aT)
	a = m.M
	b = m.StepsLeft
b:
	I = *(*int64)(unsafe.Add(a, uint32(c+aa)))
	*(*int64)(unsafe.Add(a, uint32(o))) = I
	if uint64(I) < 18446743571198377984 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if G == 0 {
		goto h
	}
	if 18446743571198377984 <= uint64(h) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, G, G, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	H = 1
g:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	m.G0 = c + 32
	m.StepsLeft = b
	return H
k:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	switch af&383 - 12 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if f == 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if au != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	az = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = az
d:
	if d == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aA = int32(uint32(f)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aA))
	W = f >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f ^ W - W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	r = d
e:
	s = r
	goto l
u:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(al-am)))
	f = an
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto c
t:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if L != 1 {
		goto B
	}
	if w == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10874(m, w, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(int32(uint32(ag-K)>>3)) <= uint32(J) {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v+K+J<<3)))
	f = ah
	goto c
C:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if int32(uint32(ai)>>(uint(w)%32))&1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if L == 2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if ao != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	at = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = at
f:
	if e == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	R = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(R))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	r = e
	goto e
D:
	y = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	N = z + 24
	if !(uint32(N) <= uint32(ap)) {
		m.StepsLeft = b - 1
		as = Fn3395(m, l1, 1, 42, 16, y)
		a = m.M
		b = m.StepsLeft
		e = as
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	O = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = y | O
	aq = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	P = aq + O
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = P
	Q = z + 8
	if P != 200 {
		e = Q
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = y
	e = Q
	goto f
E:
	r = 0
	goto e
w:
	A = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	S = B + 24
	if !(uint32(S) <= uint32(av)) {
		m.StepsLeft = b - 1
		ay = Fn3395(m, l1, 1, 42, 16, A)
		a = m.M
		b = m.StepsLeft
		d = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = A | T
	aw = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	U = aw + T
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = U
	V = B + 8
	if U != 200 {
		d = V
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = A
	d = V
	goto d
x:
	r = 0
	goto e
m:
	m.StepsLeft = b - 1
	aD = Fn5363(m, l1, X, 0)
	a = m.M
	b = m.StepsLeft
	D = aD
	goto n
o:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if aO != aQ {
		goto b
	}
	goto p
h:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if aV != 1 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if o == aW {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1413(m, q, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if aU != 0 {
		goto a
	}
	goto r
F:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	goto a
}
func Fn4430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, n, C, o, D, s, t, E, g, F, e, h, j int32
	var G, p, H, I, J, K, L, N, O, P, Q, R, q, S, i, T int32
	var U, V, k, W int32
	var l, u, v, w, x, f, r int64
	var c, y float64
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) < uint32(B) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(l) {
		goto f
	}
	if uint64(l) < 18446743528248705024 {
		goto g
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(l))
h:
	u = base.I64_reinterpret_f64(c)
	v = u & 9223372036854775807
	w = 9218868437227405312
	n = 0
	if base.B2i32(u == int64(-9223372036854775807-1))|base.B2i32(v == w)|base.B2i32(uint64(w) < uint64(v))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) == n {
		goto i
	}
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	y = c
k:
	x = base.I64_reinterpret_f64(y)
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(o) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	g = E + o<<3
	F = m.G0
	e = F - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if J == 1 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, P, h, R)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	if uint64(r) < 18446743571198377984 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(f) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
g:
	c = base.F64_floor(base.F64_reinterpret_i64(l))
	goto h
i:
	x = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
	goto l
j:
	y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto n
c:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == U {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if S != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, n, C, o, D, s, t, E, g, F, e, h, j int32
	var G, p, H, I, J, K, L, N, O, P, Q, R, q, S, i, T int32
	var U, V, k, W int32
	var l, u, v, w, x, f, r int64
	var c, y float64
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) < uint32(B) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(l) {
		goto f
	}
	if uint64(l) < 18446743528248705024 {
		goto g
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(l))
h:
	u = base.I64_reinterpret_f64(c)
	v = u & 9223372036854775807
	w = 9218868437227405312
	n = 0
	if base.B2i32(u == int64(-9223372036854775807-1))|base.B2i32(v == w)|base.B2i32(uint64(w) < uint64(v))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) == n {
		goto i
	}
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	y = c
k:
	x = base.I64_reinterpret_f64(y)
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(o) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	g = E + o<<3
	F = m.G0
	e = F - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if J == 1 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, P, h, R)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	if uint64(r) < 18446743571198377984 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(f) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
g:
	c = base.F64_ceil(base.F64_reinterpret_i64(l))
	goto h
i:
	x = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
	goto l
j:
	y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto n
c:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == U {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if S != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, n, C, o, D, s, t, E, g, F, e, h, j int32
	var G, p, H, I, J, K, L, N, O, P, Q, R, q, S, i, T int32
	var U, V, k, W int32
	var l, u, v, w, x, f, r int64
	var c, y float64
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) < uint32(B) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(l) {
		goto f
	}
	if uint64(l) < 18446743528248705024 {
		goto g
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(l))
h:
	u = base.I64_reinterpret_f64(c)
	v = u & 9223372036854775807
	w = 9218868437227405312
	n = 0
	if base.B2i32(u == int64(-9223372036854775807-1))|base.B2i32(v == w)|base.B2i32(uint64(w) < uint64(v))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) == n {
		goto i
	}
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	y = c
k:
	x = base.I64_reinterpret_f64(y)
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(o) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	g = E + o<<3
	F = m.G0
	e = F - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if J == 1 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, P, h, R)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	if uint64(r) < 18446743571198377984 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(f) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
g:
	c = base.F64_trunc(base.F64_reinterpret_i64(l))
	goto h
i:
	x = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
	goto l
j:
	y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto n
c:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == U {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if S != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, O, P, g, t, B, C, D, E, u, F, p, Q, R, S int32
	var h, T, v, i, U, w, G, V, H, I, W, X, Y, c, Z, j int32
	var aa, x, ab, J, K, ac, k, ad, e, l, q, ae, y, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, z, ap, n, aq, ar, as, r, at int32
	var s, o, L, f, A int64
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(O) < uint32(P) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G0
	r = as - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	m.StepsLeft = b - 1
	at = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = at
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(s) {
		goto h
	}
	if uint64(s) < 18446743528248705024 {
		goto i
	}
	o = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(s)))
j:
	g = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1106 < uint32(g)) != 0 {
		goto k
	}
	t = (g - 1023) & 65535
	B = 52
	if 1076 <= uint32(g) {
		goto l
	}
	L = int64(uint64(o) >> (uint(base.I64_extend_i32_u(B-t)) % 64))
m:
	C = base.I32_wrap_i64(L)
	D = 1
	E = D << (uint(t) % 32)
	if uint32(g) < 1055 {
		goto n
	}
	u = C
o:
	if o < 0 {
		goto p
	}
	F = u
q:
	p = F
r:
	if uint32(p&65535) <= 255 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	if T != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Y = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	c = Y
c:
	if c == 0 {
		goto u
	}
	Z = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(Z))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	j = c
d:
	if j != 0 {
		goto v
	}
w:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(j != 0)
i:
	o = s
	goto j
k:
	p = 0
	goto r
l:
	L = o << (uint(base.I64_extend_i32_u(t-B)) % 64)
	goto m
n:
	u = int32(int64(C&(E-D)) + int64(E))
	goto o
p:
	F = 0 - u
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	S = *(*int32)(unsafe.Add(a, uint32(R+p&255<<2)+uint32(_consts[13])))
	j = S
	goto d
t:
	v = h + 1448
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	G = w + 24
	if !(uint32(G) <= uint32(U)) {
		m.StepsLeft = b - 1
		X = Fn3395(m, l1, 2, 44, 16, v)
		a = m.M
		b = m.StepsLeft
		c = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(w))) = v | 2
	V = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	H = V + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = H
	I = w + 8
	if H != 200 {
		c = I
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = v
	c = I
	goto c
u:
	j = 0
	goto d
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j) | -489626271744
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	x = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	J = *(*int32)(unsafe.Add(a, uint32(ab)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(K) <= uint32(x) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	k = ac + x<<3
	ad = m.G0
	e = ad - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(f)
	q = l & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if af == 0 {
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if ah == 1 {
		goto x
	}
y:
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, am, l, ao)
	a = m.M
	b = m.StepsLeft
b:
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = A
	if uint64(A) < 18446743571198377984 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if z == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(f) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, z, z, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	if aj != al {
		goto b
	}
	goto y
e:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aq != 1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == ar {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	ap = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if ap != 0 {
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
}
func Fn4454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, f, p, v, w, x, y, q, k, H, r, I, z int32
	var A, J, g, K, d, h, l, L, s, N, O, P, Q, R, S, T int32
	var U, V, W, t, X, i, Y, Z, aa, n, ab int32
	var o, j, B, C, D, e, u int64
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(F) < uint32(G) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G0
	n = aa - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(o) {
		goto f
	}
	if uint64(o) < 18446743528248705024 {
		goto g
	}
	j = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(o)))
h:
	f = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		goto i
	}
	p = (f - 1023) & 65535
	v = 52
	if 1076 <= uint32(f) {
		goto j
	}
	B = int64(uint64(j) >> (uint(base.I64_extend_i32_u(v-p)) % 64))
k:
	w = base.I32_wrap_i64(B)
	x = 1
	y = x << (uint(p) % 32)
	if uint32(f) < 1055 {
		goto l
	}
	q = w
m:
	if j < 0 {
		goto n
	}
	k = q
o:
	if k < 0 {
		goto p
	}
	C = base.I64_extend_i32_u(k) | -541165879296
q:
	D = C
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	H = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	z = *(*int32)(unsafe.Add(a, uint32(I)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(A) <= uint32(r) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	g = J + r<<3
	K = m.G0
	d = K - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	l = h & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if N == 0 {
		goto b
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if P == 1 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, U, h, W)
	a = m.M
	b = m.StepsLeft
b:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = u
	if uint64(u) < 18446743571198377984 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if t == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
g:
	j = o
	goto h
i:
	D = -541165879296
	goto r
j:
	B = j << (uint(base.I64_extend_i32_u(p-v)) % 64)
	goto k
l:
	q = int32(int64(w&(y-x)) + int64(y))
	goto m
n:
	k = 0 - q
	goto o
p:
	C = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if R != T {
		goto b
	}
	goto t
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if Y != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == Z {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if X != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, t, u, v, k, w, x, y, d, e, z, A, B, C int32
	var l, D, n, f, o, p, q, r, E, s, F, h, G, H, I, J int32
	var g, K int32
	i = l1
	c = i & 65535
	if uint32(c) <= 19 {
		goto a
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(I)
	m.StepsLeft = b
	return
b:
	J = m.G0
	g = J - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	m.StepsLeft = b - 1
	K = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = K
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == t {
		goto c
	}
	k = j
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+w))) = uint8(i)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if uint32(d) <= uint32(c) {
		goto f
	}
	h = d
g:
	if uint32(h) <= uint32(c) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(G+c<<2))) = H - 1
h:
	m.StepsLeft = b
	return
i:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	goto e
c:
	m.StepsLeft = b - 1
	u = Fn11088(m, l0+16, 1, 64)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = v
	goto d
f:
	e = c - d + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if uint32(z-d) < uint32(e) {
		goto j
	}
	l = d
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	n = 2
	f = D + l<<(uint(n)%32)
	o = f + e<<(uint(n)%32)
	p = f + 4
	if uint32(p) < uint32(o) {
		goto l
	}
	q = p
m:
	r = (q+(f^-1))&-4 + 4
	if r != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	s = E + e
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if F == 0 {
		goto h
	}
	h = s
	goto g
j:
	m.StepsLeft = b - 1
	A = Fn11123(m, l0+228, e, 16)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+232))
		l = C
		goto k
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	m.StepsLeft = b
	return
l:
	q = o
	goto m
n:
	base.MemoryFill(m, f, int32(0), r)
	goto o
}
func Fn4709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, p, q, r, h, s, t, i, u, v, d, w, x, y, j int32
	var z, A, B, k, C, D, e, E, F, G, l, H, I, J, n, K int32
	var L, f, N, O, P, o, Q, R, S, T int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == p {
		goto a
	}
	h = g
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(c)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	d = i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == d {
		goto d
	}
	j = d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	e = k
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == e {
		goto g
	}
	l = e
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	f = n
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == f {
		goto j
	}
	o = f
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o+Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + 1
	m.StepsLeft = b
	return
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = v
	goto c
a:
	m.StepsLeft = b - 1
	q = Fn11088(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = r
	goto b
m:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = D
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = y
	goto e
n:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = L
	goto i
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = G
	goto h
o:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(T)
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	O = Fn11088(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = P
	goto k
}
func Fn4725(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, d, r, c, s, t int32
	var u, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+828))
	if f != 8 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+816))
	if g != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+804))
	if h != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if i != 8 {
		m.StepsLeft = a - 1
		Fn1062(m, i)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+780))
	if j != 16 {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+768))
	if k != 8 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn4726(m, l0+96)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if l != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, l)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if n != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if o != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, o)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, p)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 1 {
		m.StepsLeft = a - 1
		Fn1062(m, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			s = *(*int32)(unsafe.Add(b, uint32(c)))
			if s != c+12 {
				m.StepsLeft = a - 1
				Fn1062(m, s)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			t = c + 28
			if uint32(t) < uint32(d+r*28) {
				c = t
				continue
			}
			break
			break
		}
		u = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = u
	} else {
		e = d
	}
	if e != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, o, p, q, g, r, s, t, h, u, v, d, w, x int32
	var y, i, z, A, B, C, D, j, e, k, E, F, G, l, H, I int32
	var J int32
	n = l7
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == o {
		goto a
	}
	g = f
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 28
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(s)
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
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l3), j)
	a = m.M
	b = m.StepsLeft
	e = 0
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l4), e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l5), e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l6), e)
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
	return
i:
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
	x = Fn11088(m, c, 1, 64)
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
	return
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto h
}
func Fn4934(m *base.Module, l0 int32) {
	a := m.M
	var b, l, d, n, e, f, g, h, i, j, o, c, p, q, r, k int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l&15 == 1 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p == 0 {
		goto b
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = r & 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	switch k - 3 {
	case 0, 5:
		goto f
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
f:
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 7 < uint32(d) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = n - b
	if int32(1)<<(uint(d)%32)&147 != 0 {
		goto d
	}
	if d == 2 {
		goto g
	}
	if d != 6 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b-4)))
	switch f - 7 {
	case 0, 3, 4:
		goto h
	default:
	case 2:
		goto d
	}
	g = e - 12
	if uint32(f) < 13 {
		c = g
		goto a
	}
	h = -1
	i = f << 5
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))))
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	c = g - (base.I32_popcnt(int32(int64(h<<(uint(j<<1)%32))^int64(h))&o&357913941)+j)<<2
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = base.I64_extend_i32_u(c) | 4294967296
	goto b
g:
	c = e - 12
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = e - 16
	goto a
d:
	c = e - 16
	goto a
}
func Fn4976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, T, e, c, d, U, V, i, W, X, u, j, v, w, Y, Z int32
	var x, k, y, z, aa, ab, A, ac, f, ad, B, l, C, D, ae, af int32
	var E, ag, n, ah, o, F, p, g, G, H, h, ai, I, aj, q, J int32
	var K, ak, r, L, s, N, O, al, am, an, P, Q, R, S int32
	_ = an
	t = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = U + V
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = i
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if uint32(W) < uint32(i) {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = i
	} else {
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if X != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+16))
		j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		if j != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = u
			if v == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, v)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = u
			if w == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, w)
				a = m.M
				b = m.StepsLeft
			}
		}
		Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = Y
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	} else {
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if Z != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
		k = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 0
		if k != 0 {
			y = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			if y == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, y)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = x
			if z == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, z)
				a = m.M
				b = m.StepsLeft
			}
		}
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = 0
	} else {
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = ab
	if A != 0 {
		m.StepsLeft = b - 1
		Fn2133(m, A)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	f = l0 + 16
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if ad != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
		l = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = 0
		if l != 0 {
			C = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = B
			if C == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, C)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if D == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn2133(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
		ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 0
	} else {
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = af
	if E != 0 {
		m.StepsLeft = b - 1
		Fn2133(m, E)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = ag
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+8))))
	if ah == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if F&-4 != 108 {
			p = F
			g = t
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				G = *(*int32)(unsafe.Add(a, uint32(l0+108+g<<2)))
				H = l0 + p + g*20
				if G != H {
					h = G
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
						m.StepsLeft = b - 1
						Fn4907(m, o, h, ai)
						a = m.M
						b = m.StepsLeft
						I = *(*int32)(unsafe.Add(a, uint32(h)+12))
						if I != H {
							h = I
							continue
						}
						break
						break
					}
					aj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
					q = aj
				} else {
					q = p
				}
				J = g + 1
				if uint32(J) < uint32(int32(uint32(q-108)>>2)) {
					p = q
					g = J
					continue
				}
				break
				break
			}
		} else {
		}
		K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if K == 0 {
		} else {
			ak = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			r = ak
			L = K << 2
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				N = *(*int32)(unsafe.Add(a, uint32(s)+4))
				if uint32(N) < 8 {
				} else {
					O = -4
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = N & O
					al = *(*int32)(unsafe.Add(a, uint32(o)))
					am = *(*int32)(unsafe.Add(a, uint32(al)+16))
					m.StepsLeft = b - 1
					an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, o, e+12, 8409585)
					a = m.M
					b = m.StepsLeft
					P = *(*int32)(unsafe.Add(a, uint32(e)+12))
					Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
					if P == Q&O {
					} else {
						*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q&3 | P
					}
				}
				R = 4
				S = L - R
				if S != 0 {
					r = r + R
					L = S
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, l, c, G, d, f, H, n, I, o, g, J, K, p, q, L int32
	var N, r, O, s, t, P, Q, h, R, S, e, T, u, U, V, v int32
	var w, W, x, i, X, y, Y, z, A, B, C, Z, D, j, aa, ab int32
	var k, ac, E, ad int32
	F = m.G0
	l = 16
	c = F - l
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(G+l)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto a
	}
	n = f - -64
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(d)>>6)&16380-256)))))
	o = int32(uint32(d) >> 3)
	if int32(uint32(I)>>(uint(o)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if J != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O == 1 {
		goto a
	}
	s = 1
	t = o&131071 + s
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(t)>>3)&32764-256)))))
	if int32(uint32(Q)>>(uint(t)%32))&s == P {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+792))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = T + u
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(V+16)))
	w = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	x = c + w
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if y == u {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if z&128 == 0 {
		goto e
	}
f:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(D)
	j = D
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto g
	}
	E = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = E
	if k != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = 7
	q = d & p
	if q == p {
		goto k
	}
	r = q
l:
	m.StepsLeft = b - 1
	Fn3508(m, K, d&-8, r)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[11])))
	r = N
	goto l
d:
	m.StepsLeft = b - 1
	Y = Fn5031(m, l1, x, l3)
	a = m.M
	b = m.StepsLeft
	j = Y
	goto b
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = 31
	m.StepsLeft = b - 1
	Z = Fn5878(m, l1, x, z|128, y, int32(uint32(B)>>6)&(B<<27>>(uint(C)%32))&C)
	a = m.M
	b = m.StepsLeft
	if Z == A {
		j = A
		goto b
	}
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = ac
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+792))
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = ad - 1
	goto j
}
func Fn5103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, g, d, R, c, y, S, h, z, q, A, B, r, C, D int32
	var s, e, t, T, U, u, i, E, V, j, F, k, G, l, v, H int32
	var W, X, w, Y, I, Z, J, K, x, L, aa, N, ab, O, P, n int32
	var o, ac, ad, ae, af, Q int32
	var ag, ah, ai int64
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 500001 <= uint32(f) {
		goto e
	}
	p = f + 3
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(g) < uint32(p) {
		goto f
	}
	N = p
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = N
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 16
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = -506806140923
	if f != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
f:
	d = p - g
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(R-g) < uint32(d) {
		goto i
	}
	I = g
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = 3
	K = Z + I<<(uint(J)%32)
	x = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = -523986010112
	L = x + 8
	if uint32(L) < uint32(K+d<<(uint(J)%32)) {
		x = L
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = aa + d
	goto g
i:
	c = l1 + 32
	y = l1 + 56
	if d == 1 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = 1
	if d == z {
		goto n
	}
	r = d + h
	if base.B2i32(uint32(r) < uint32(d))|base.B2i32(134217727 < uint32(r)) != 0 {
		s = 0
		goto b
	}
	C = 1
	D = 3
	s = int32(uint32(C<<(uint(0-base.I32_clz(r<<(uint(D)%32)-C))%32)) >> (uint(D) % 32))
b:
	e = s
c:
	if e == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U != y {
		goto p
	}
	u = e
q:
	m.StepsLeft = b - 1
	i = Fn163(m, c, u)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto r
	}
s:
	w = base.B2i32(i != 0)
d:
	if w == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = Y
	goto j
p:
	m.StepsLeft = b - 1
	k = Fn163(m, c, e)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto u
	}
v:
	w = base.B2i32(k != 0)
	goto d
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S == y {
		u = 16
		goto q
	}
	goto m
n:
	if h == 0 {
		s = z
		goto b
	}
	if 134217727 < uint32(h) {
		e = 0
		goto c
	}
	q = 1
	A = h << (uint(q) % 32)
	B = A << 3
	e = base.B2i32(7 < uint32(q<<(uint(0-base.I32_clz(B-q))%32)-B)) | A
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&1 != 0 {
		goto w
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(T)
x:
	w = 0
	goto d
w:
	m.StepsLeft = b - 1
	Fn6732(m, t&-2)
	a = m.M
	b = m.StepsLeft
	goto x
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = j + E
	if !(uint32(F) < uint32(E+V<<3)) {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
		goto s
	}
	ag = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(j+i))) = ag
	j = j + 8
	goto y
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 0
	v = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = l + G
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(H) < uint32(v+W<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, v)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
		goto v
	}
	ah = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l+k))) = ah
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = l + 8
	v = X
	goto z
t:
	m.StepsLeft = b
	return 0
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = 0
	n = P
	o = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ac) <= uint32(n) {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ad) <= uint32(n) {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(af+o)))
	*(*int64)(unsafe.Add(a, uint32(ae+o))) = ai
	Q = n + 1
	if f != Q {
		n = Q
		o = o + 8
		goto C
	}
	goto a
	goto a
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, F, b, p, G, H, i, q, I, r, j, s, J, K, t, L int32
	var u, v, k, w, l, g, N, c, O, P, x, y, z, Q, f, R int32
	var S, T, A, B, e, C, U, V, W, X, Y, Z, aa, h, ab, ac int32
	var D, E, n, ad, ae, af, ag, ah, ai, aj, ak, al int32
	o = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if i != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = i + 8
	if r != 0 {
		goto g
	}
	j = 4
h:
	if j != 0 {
		goto i
	}
	s = 4
j:
	J = *(*int32)(unsafe.Add(a, uint32(q<<2+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 24
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J & -8
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(L)
	u = 20
	v = b + u
	k = b + 44
	w = 32
	l = b + w
	g = b + 4
	N = m.G0
	c = N - w
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	x = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if y != 0 {
		goto a
	}
	D = z
	E = x
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	n = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(n)
l:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = c + 32
	m.StepsLeft = d - 1
	af = Fn4329(m, l0, k, l, v, g, l4)
	a = m.M
	d = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	m.G0 = b + 48
	m.StepsLeft = d
	return af
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+1))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(q) < uint32(I) {
		goto f
	}
	goto e
g:
	j = r
	goto h
i:
	s = j
	goto j
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	Q = Fn6853(m, l0, c+16, c+28, l, g)
	a = m.M
	d = m.StepsLeft
	if Q != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	goto l
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = ac
	E = ab
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 0
	if base.B2i32(base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584))) == C)&base.B2i32(e != 25511464) == C {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if V&48 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != 25500332 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+24)))
	h = X
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h != 0 {
		goto a
	}
r:
	goto o
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto n
q:
	U = *(*int32)(unsafe.Add(a, uint32(f+16)))
	h = U
	goto c
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if Y&2 != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	h = aa
	goto c
}
func Fn5184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, af, e, ag, ah, D, r, ai, aj, E, ak, F, s, G int32
	var al, H, am, i, j, an, ao, t, ap, aq, I, J, ar, as, f, k int32
	var K, L, N, p, u, at, au, O, P, v, av, Q, aw, ax, ay, R int32
	var w, S, az, T, x, U, aA, q, aB, aC, d, l, V, W, aD, aE int32
	var n, y, X, z, aF, g, A, Y, Z, aG, B, aH, aa, aI, C, aJ int32
	var ab, ac, aK, o, aL, aM, aN, aO, aP, aQ int32
	var h int64
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[58]))))
	switch ag - 9 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+1))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(az) <= uint32(S) {
		goto b
	}
	T = w + 8
	if T != 0 {
		goto k
	}
	x = 4
l:
	if x != 0 {
		goto m
	}
	U = 4
n:
	aA = *(*int32)(unsafe.Add(a, uint32(S<<2+U)))
	q = aA & -8
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = m.G0
	d = aC - 32
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = l & 7
	if V == 0 {
		goto o
	}
	W = 1
	if l&W != 0 {
		h = base.I64_extend_i32_u(int32(uint32(l)>>(uint(W)%32))) | -541165879296
		goto a
	}
	if V != 4 {
		h = -523986010112
		goto a
	}
	h = base.I64_extend_i32_u(l&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	if h&-4294967296 == -489626271744 {
		n = base.I32_wrap_i64(h)
		goto p
	}
	m.StepsLeft = b - 1
	aE = Fn5996(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	n = aE
p:
	y = 0
	if n == y {
		o = y
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X&16 == 0 {
		goto q
	}
	g = n
	A = X
r:
	Y = g + 8
	Z = A & 64
	if A&1024 != 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z != 0 {
		goto t
	}
	C = aI
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + aJ<<1
	ab = d + 28
	m.StepsLeft = b - 1
	Fn6418(m, ab, l0, d+20)
	a = m.M
	b = m.StepsLeft
	ac = ab
v:
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = aK
d:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = d + 32
	if o != 0 {
		goto w
	}
x:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	D = Fn6875(m, e, l3)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto y
	}
	H = D
z:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+1)))
	i = H
	j = am
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch an - 9 {
	case 0, 3:
		goto B
	default:
	case 4:
		t = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ao == 0 {
		t = j
		goto e
	}
B:
	if j == 0 {
		goto C
	}
	t = j - 1
e:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = ap
	j = t
	goto A
j:
	m.StepsLeft = b - 1
	ah = Fn5670(m, e, l3)
	a = m.M
	b = m.StepsLeft
	q = ah
	goto c
D:
	q = R
	goto c
f:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q&7 != 0 {
		goto E
	}
	R = Q
F:
	goto D
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ak) <= uint32(E) {
		goto g
	}
	F = r + 8
	if F != 0 {
		goto G
	}
	s = 4
H:
	if s != 0 {
		goto I
	}
	G = 4
J:
	al = *(*int32)(unsafe.Add(a, uint32(E<<2+G)))
	H = al & -8
	goto z
G:
	s = F
	goto H
I:
	G = s
	goto J
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+2))
	I = int32(uint32(aq) >> 8)
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+4))
	as = *(*int32)(unsafe.Add(a, uint32(J)+16))
	f = as
	k = ar & 15
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = k + K
	p = f + k<<2
	u = f + k<<(uint(K)%32) + 34
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L&8 == 0 {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if I == au {
		goto f
	}
M:
	O = 1
	P = N - O
	if uint32(O) < uint32(P) {
		N = P
		p = p - 4
		u = u - 2
		goto K
	}
	v = 0
	if L&16 == v {
		f = v
		k = v
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+36))
	f = av
	k = 8
	goto h
L:
	at = *(*int32)(unsafe.Add(a, uint32(p+40)))
	if int32(uint32(at)>>8) != I {
		goto M
	}
	goto f
E:
	aw = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+448))
	R = ay
	goto F
k:
	x = T
	goto l
m:
	U = x
	goto n
o:
	h = base.I64_extend_i32_u(l) | -489626271744
	goto a
q:
	m.StepsLeft = b - 1
	z = Fn5955(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		o = y
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	g = z
	A = aF
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z != 0 {
		goto N
	}
	B = aG
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B + aH
	aa = d + 28
	m.StepsLeft = b - 1
	Fn6424(m, aa, l0, d+20)
	a = m.M
	b = m.StepsLeft
	ac = aa
	goto v
N:
	B = Y
	goto O
t:
	C = Y
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn11038(m, l0, l1, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var D, b, E, F, g, j, G, k, h, l, H, I, n, J, o, K int32
	var p, q, L, N, O, i, P, r, Q, R, c, s, f, e, S, T int32
	var U, t, V, u, v, w, x, W, y, X, Y, Z, z, A, B, C int32
	D = m.G0
	b = D - 16
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E == 59 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Q = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 45 {
		goto g
	}
	f = s
h:
	switch f - 2 {
	case 0:
		e = 0
		goto a
	default:
	case 3:
		goto i
	case 7:
		goto j
	case 11:
		goto k
	case 15:
		goto l
	case 19:
		goto m
	case 23:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	m.StepsLeft = d
	return C
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+1))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(G) <= uint32(j) {
		goto b
	}
	k = g + 8
	if k != 0 {
		goto o
	}
	h = 4
p:
	if h != 0 {
		goto q
	}
	l = 4
r:
	H = *(*int32)(unsafe.Add(a, uint32(j<<2+l)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 20
	n = H & -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = int32(uint32(J)>>6) & 31
	if uint32(o) <= 16 {
		goto s
	}
	p = 25
t:
	q = 0
	m.StepsLeft = d - 1
	L = Fn1633(m, l0, p&255, q, b+8, q)
	a = m.M
	d = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	C = L
	goto c
o:
	h = k
	goto p
q:
	l = h
	goto r
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))))
	p = K
	goto t
e:
	if uint32(i) <= 16 {
		goto u
	}
	r = 25
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	goto f
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))))
	r = P
	goto v
w:
	C = z
	goto c
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = *(*int32)(unsafe.Add(a, uint32(S)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T+56)))
	t = *(*int32)(unsafe.Add(a, uint32(U+e<<2)+876))
	if t != 0 {
		goto x
	}
	m.StepsLeft = d - 1
	u = Fn5434(m, l0, f)
	a = m.M
	d = m.StepsLeft
	v = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	if u == 0 {
		goto y
	}
	x = c + 12
z:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	y = 0
	m.StepsLeft = d - 1
	X = Fn1633(m, l0, f, base.B2i32(W != y), x, y)
	a = m.M
	d = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = X
	A = Z
	B = Y
A:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	m.G0 = c + 16
	goto w
i:
	e = 1
	goto a
n:
	e = 6
	goto a
m:
	e = 5
	goto a
l:
	e = 4
	goto a
k:
	e = 3
	goto a
j:
	e = 2
	goto a
g:
	f = 2
	goto h
y:
	z = 0
	A = w
	B = v
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	x = c + 12
	goto z
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, E, F, l, G, H, n, I, o, J, i, f, e, K int32
	var p, q, L, r, s, N, t, u, j, v, g, w, O, x, P, Q int32
	var y, k, z, R, S, A, T, B, U, C, V, D int32
	var W, X, Y, Z int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d&1 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	T = *(*int32)(unsafe.Add(a, uint32(A)+1004))
	if T == d {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if U == d {
		goto e
	}
	if d&6 != 4 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d&-8)+4))
	if V != 1 {
		goto a
	}
	D = c + 16
	Z = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = Z&4294967293 | -541165879294
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b
	return 1
c:
	h = int32(uint32(d) >> 1)
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(int32(uint32(E)>>5)) <= uint32(h) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+24)))
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	if l != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	if n == 0 {
		goto h
	}
	y = n
i:
	k = y
j:
	if k == 0 {
		goto k
	}
	z = k + int32(uint32(d)>>4)&268435452
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(R) | int64(int32(1)<<(uint(h)%32)))
	goto a
f:
	G = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>4)&268435452)))
	if int32(uint32(G)>>(uint(h)%32))&1 != 0 {
		goto a
	}
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = int32(uint32(int32(uint32(J)>>5)+31)>>3) & 33554428
	f = (i + 7) & 67108856
	if base.B2i32(o == 0)|base.B2i32(1024 < uint32(f)) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = p + f
	if uint32(K) < uint32(q) {
		goto l
	}
	t = p
	u = q
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	g = t
n:
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	w = c + 24
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	x = c + 16
	W = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(x))) = W&4294967291 | -541165879292
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Q
	goto j
q:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	y = j
	goto i
b:
	j = 0
	m.StepsLeft = b - 1
	v = Fn3406(m, I+996, f, base.B2i32(o != j))
	a = m.M
	b = m.StepsLeft
	if v == j {
		goto q
	}
	g = v
	goto n
l:
	m.StepsLeft = b - 1
	L = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if L != 99 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + f
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(N) < uint32(s) {
		goto b
	}
	t = r
	u = s
	goto m
o:
	base.MemoryFill(m, g, int32(0), i)
	goto p
k:
	m.StepsLeft = b
	return 0
d:
	B = c + 16
	X = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = X&4294967294 | -541165879295
	goto a
e:
	C = c + 16
	Y = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = Y&4294967287 | -541165879288
	goto a
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, d int64
	var n, o, w, x, h, e, p, y, q, z, A, B, C, D, E, b int32
	var j, F, r, G, s, t, H, I, u, v, J, K, g, f, L, N int32
	var i int32
	k = -515396075520
	if l1 != 0 {
		goto d
	}
	n = 8637704
e:
	l = *(*int64)(unsafe.Add(a, uint32(n)))
	if l&-4294967296 != -498216206336 {
		d = k
		goto a
	}
	o = base.I32_wrap_i64(l)
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 25358440 {
		goto f
	}
	if h == 25358528 {
		goto g
	}
	if h == 25358416 {
		goto h
	}
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) == 0 {
		goto i
	}
	e = o
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if y&48 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if z != 25437567 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+672))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if B == D {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if E != 0 {
		g = 0
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if b == 0 {
		g = b
		goto b
	}
	j = b & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != 0 {
		g = b
		goto b
	}
	r = j - -64
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(b)>>6)&16380-256)))))
	s = int32(uint32(b) >> 3)
	if int32(uint32(G)>>(uint(s)%32))&1 != 0 {
		g = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if H != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if I == 1 {
		g = b
		goto b
	}
	u = 1
	v = s&131071 + u
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(K)>>(uint(v)%32))&u == J {
		g = b
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, b)
	a = m.M
	c = m.StepsLeft
	g = b
b:
	f = g
c:
	if f != 0 {
		goto o
	}
p:
	if f == 0 {
		d = k
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	if i == 25358440 {
		goto q
	}
	if i == 25358528 {
		goto r
	}
	if i == 25358416 {
		d = -515396075519
		goto a
	}
	d = base.I64_extend_i32_u(base.B2i32(uint32(i) < 25494656)&base.B2i32(25493792 <= uint32(i))) | -515396075520
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	m.StepsLeft = c
	return 1
d:
	n = l2 + 16
	goto e
f:
	d = -515396075519
	goto a
g:
	d = -515396075519
	goto a
h:
	d = -515396075519
	goto a
i:
	d = -515396075519
	goto a
k:
	f = e
	goto c
l:
	f = e
	goto c
m:
	f = e
	goto c
n:
	m.StepsLeft = c - 1
	Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	f = b
	goto c
o:
	if f != e {
		e = f
		goto j
	}
	goto p
q:
	d = -515396075519
	goto a
r:
	d = -515396075519
	goto a
}
func Fn5310(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, g, l, n, h, e, D, o, p, q, r, i, s, t int32
	var u, v, j, f, w, E, x, y, F, z, A, B, C int32
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 4 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto f
	}
a:
	q = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return C
c:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	C = 1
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
		C = k
		goto b
	}
	f = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = c + f
	E = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(w))) = 0
	*(*int32)(unsafe.Add(b, uint32(f+j))) = E
	x = f + 4
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(c+x) < uint32(y+F<<2) {
		f = x
		goto h
	}
	z = y
	A = j
	B = v
	goto c
i:
	m.StepsLeft = a - 1
	r = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		z = c
		A = r
		B = 1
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
	h = g
	e = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(h))) = D
	o = 4
	p = e + o
	if uint32(p) < uint32(l<<2+n) {
		h = h + o
		e = p
		goto j
	}
	goto a
	goto a
}
func Fn5366(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var j, aq, d, k, ar, s, C, D, as, E, F, at, t, au, l, G int32
	var u, H, I, av, aw, J, ax, ay, az, aA, f, aB, v, K, L, aC int32
	var N, aD, w, O, P, aE, aF, Q, R, aG, q, x, S, aH, y, aI int32
	var g, T, aJ, n, aK, U, V, aL, o, aM, z, p, aN, A, W, X int32
	var aO, Y, Z, aP, aQ, aR, c, aS, aT, aa, r, i, aU, ab, ac, aV int32
	var ad, ae, aW, af, ag, ah, B, ai, e, aj, aX, aY, ak, aZ, a0, al int32
	var am, an, ao, ap int32
	_ = aJ
	h = l1
	if h == 0 {
		goto h
	}
	aJ = base.B2i32(uint64(h) < 4294967296)
	if uint64(h) < 4294967296 {
		goto i
	}
	n = 2
j:
	if 32769 <= uint32(n) {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1313)))
	if uint32(l2) < uint32(aM) {
		goto l
	}
	m.StepsLeft = b - 1
	aR = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aR
c:
	if c != 0 {
		goto m
	}
n:
	ai = 0
o:
	e = ai
d:
	if e == 0 {
		ap = 0
		goto p
	}
	aj = e + 8
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aY) < 3 {
		goto q
	}
	ak = aX
r:
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(h)
	if uint64(h) < 4294967296 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(a0) < 3 {
		goto t
	}
	al = aZ
u:
	am = al
	an = base.I32_wrap_i64(int64(uint64(h) >> 32))
	ao = e
v:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = an
	ap = ao
p:
	m.StepsLeft = b
	return ap
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if uint32(l2) < uint32(aq) {
		goto w
	}
	m.StepsLeft = b - 1
	aI = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = aI
e:
	if g == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	T = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(T))
	am = g
	an = T
	ao = g
	goto v
w:
	d = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	C = s + 24
	if uint32(C) <= uint32(ar) {
		goto y
	}
	t = 1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	G = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if G == 99 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ay+832, G)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, _consts[60]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(au+az))))
	if aA != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	K = v + 8
	L = v + 24
	if uint32(L) <= uint32(aB) {
		goto A
	}
	m.StepsLeft = b - 1
	aD = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if aD != 99 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	O = w + 8
	P = w + 24
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aE) < uint32(P) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(w))) = t | d
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	if Q != 200 {
		q = O
		goto b
	}
	R = O
B:
	x = f
	S = R
C:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = d
	y = S
g:
	g = y
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	D = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d | D
	as = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	E = as + D
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = E
	F = s + 8
	if E != 200 {
		g = F
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = d
	g = F
	goto e
b:
	y = q
	goto g
z:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	H = u + 8
	I = u + 24
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(av) < uint32(I) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(u))) = t | d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	if J != 200 {
		q = H
		goto b
	}
	x = l
	S = H
	goto C
D:
	y = 0
	goto g
a:
	m.StepsLeft = b - 1
	aG = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	q = aG
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(v))) = t | d
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	if N == 200 {
		R = K
		goto B
	}
	q = K
	goto b
x:
	m.StepsLeft = b
	return 0
i:
	n = 1
	goto j
k:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aK + U
	V = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, V)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aL - U
	e = V
	goto d
l:
	z = o + 1424
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	W = A + 24
	if !(uint32(W) <= uint32(aN)) {
		m.StepsLeft = b - 1
		aQ = Fn3395(m, l0, 1, 42, 16, z)
		a = m.M
		b = m.StepsLeft
		c = aQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	X = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = z | X
	aO = *(*int32)(unsafe.Add(a, uint32(o)+1440))
	Y = aO + X
	*(*int32)(unsafe.Add(a, uint32(o)+1440)) = Y
	Z = A + 8
	if Y != 200 {
		c = Z
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(o)+1432)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = z
	c = Z
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	aS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aS))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if uint32(n) < 3 {
		ai = c
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	r = (n<<2 + 7) & 524280
	if base.B2i32(aa == 0)|base.B2i32(1024 < uint32(r)) != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = ab + r
	if uint32(aU) < uint32(ac) {
		goto E
	}
	af = ab
	ag = ac
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	e = c
	goto d
f:
	m.StepsLeft = b - 1
	ah = Fn3406(m, aT+996, r, base.B2i32(aa != 0))
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(B))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	goto n
E:
	m.StepsLeft = b - 1
	aV = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if aV != 99 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = ad + r
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aW) < uint32(ae) {
		goto f
	}
	af = ad
	ag = ae
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	e = c
	goto d
q:
	ak = aj
	goto r
s:
	m.StepsLeft = b
	return e
t:
	al = aj
	goto u
}
func Fn5419(m *base.Module, l0 int32, l1 int32) int32 {
	var X uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, v, w, x, e, y, Z, z, A, aa, d, i, f, B, ab int32
	var C, D, g, ac, E, F, G, H, j, k, l, n, o, ad, p, h int32
	var ae, q, r, af, I, J, s, ag, ah, ai, aj, K, ak, L, al, N int32
	var O, am, an, P, ao, ap, Q, aq, ar, as, at, t, au, av, R, aw int32
	var ax, S, T, ay, az, U, aA, aB, V, aC, aD, aE, aF, u, aG, aH int32
	var W, aI int32
	_, _, _, _, _ = ae, au, aw, aG, aI
	Y = m.G0
	c = Y - 32
	m.G0 = c
	v = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	w = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	m.StepsLeft = b - 1
	x = Fn1044(m, v)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto e
	}
	al = m.G1
	N = 40
	*(*int32)(unsafe.Add(a, uint32(al+N))) = x
	O = 8530256
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+N)))
	m.StepsLeft = b - 1
	P = Fn927(m, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if ao < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Q = ap
g:
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if as == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	at = Fn1018(m, O)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	au = Fn985(m, O, at, 1, t)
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
h:
	m.StepsLeft = b - 1
	av = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	aw = Fn985(m, P, av, 1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[21])) = ar
	*(*int32)(unsafe.Add(a, _consts[20])) = aq
	if base.B2i32(Q == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = m.G1
	S = 40
	*(*int32)(unsafe.Add(a, uint32(ax+S))) = r
	T = 8530192
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay+S)))
	m.StepsLeft = b - 1
	U = Fn927(m, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, _consts[19]))
	if aA < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	V = aB
m:
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aE == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aF = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aG = Fn985(m, T, aF, 1, u)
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
	aH = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	aI = Fn985(m, U, aH, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[21])) = aD
	*(*int32)(unsafe.Add(a, _consts[20])) = aC
	if base.B2i32(V == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if y == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+108))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = Z + z
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if A == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, aa, l0)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = f & 128
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = f & 15
	if C == i {
		k = i
		l = i
		goto a
	}
	D = m.G1
	g = D + 52
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != E&1073741823 {
		q = 63
		goto b
	}
	if f&3 != 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F - 1
	r = 0
r:
	if r != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != L {
		goto u
	}
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(y != 0)
q:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	r = q
	goto r
a:
	n = d + 4
w:
	X++
	if X&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(o), base.Ui32(k)))
	if o != ad {
		goto w
	}
	p = 0
	if base.B2i32(C == p)|base.B2i32(B == p) == p {
		goto x
	}
y:
	h = 0
	if base.B2i32(ab == h)&base.B2i32(h <= o) != 0 {
		q = h
		goto b
	}
	ae = base.AtomicNotify(m, n, int32(0), int32(1))
	q = h
	goto b
d:
	if B != 0 {
		goto z
	}
A:
	G = E << 1 & (f << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	if j == D+124 {
		k = G
		l = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = H
	k = G
	l = g
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = d + 16
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 0
	goto y
s:
	I = 0
	J = I
	s = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+s)))
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+324))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	K = J + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(K) < uint32(ak) {
		J = K
		s = s + 4
		goto B
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto v
f:
	Q = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	V = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn5471(m *base.Module, l0 int32) {
	var z uint32
	a := m.StepsLeft
	b := m.M
	var p, q, r, e, s, A, B, C, c, D, t, l, n, h, E, d int32
	var o, F, i, f, u, j, v, w, G, H, x, g, k, y, I int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p&8 != 0 {
		goto c
	}
	q = 76
d:
	r = l0 + q
	e = *(*int32)(unsafe.Add(b, uint32(r)))
	if e == 0 {
		goto a
	}
	if p&128 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+8))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if c != 0 {
		goto f
	}
	t = 0
g:
	l = t << 2
	n = c + l
	h = n + l
	if c == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(E) {
		i = c
		f = n
		goto b
	}
	d = c + 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = d + l
	if uint32(h) <= uint32(o) {
		i = d
		f = o
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(F) < 2 {
		d = d + 4
		goto i
	}
	i = d
	f = o
b:
	if f == h {
		goto a
	}
	u = i
	j = f
j:
	z++
	if z&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(j)))
	w = v & -8
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(w)))))
	if G&1 != 0 {
		goto k
	}
l:
	x = 4
	g = j + x
	k = u + x
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(g) {
		goto n
	}
	y = 4
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(I) < 2 {
		g = g + y
		k = k + y
		goto m
	}
n:
	if g != h {
		u = k
		j = g
		goto j
	}
a:
	m.StepsLeft = a
	return
c:
	q = 52
	goto d
e:
	s = e & -8
	A = 0
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(s)))))
	if B&1 == A {
		goto a
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(s)))))
	*(*int32)(unsafe.Add(b, uint32(r))) = C&-8 | e&7
	m.StepsLeft = a
	return
f:
	t = int32(1) << (uint(32-D) % 32)
	goto g
h:
	i = 0
	f = n
	goto b
k:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(w)))))
	*(*int32)(unsafe.Add(b, uint32(j))) = H&-8 | v&7
	goto l
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var c, d, aq, ar, r, b, as, at, s, j, au, av, aw, t, ax, ay int32
	var k, az, u, v, w, x, aA, aB, l, aC, y, z, A, B, aD, aE int32
	var n, aF, C, D, E, o, aG, F, G, H, I, aH, aI, h, aJ, J int32
	var K, L, aK, N, O, P, Q, aL, aM, p, aN, R, S, T, i, aO int32
	var U, V, W, aP, X, Y, Z, aa, aQ, aR, g, aS, ab, ac, ad, aT int32
	var ae, af, ag, aU, ah, ai, aj, ak, aV, aW, e, al, am, an, aX, aY int32
	var aZ, a0, ao, ap, a1, a2, q, a3, a4, a5, a6 int32
	var a7 int64
	c = m.G0
	d = c + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + -36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar
	if 0 <= l2 {
		goto d
	}
	b = c + -10
	if uint32(l2) <= 999999 {
		goto e
	}
	if uint32(l2) <= 99999999 {
		goto f
	}
	p = base.I32_div_u_s(l2, int32(100000000))
	if uint32(l2) <= 999999999 {
		goto g
	}
	g = 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aS)
	ab = l2 - p*100000000
	ac = 1000000
	ad = base.I32_div_u_s(ab, ac)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(g)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aT)
	ae = ab - ad*ac
	af = 10000
	ag = base.I32_div_u_s(ae, af)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(g)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aU)
	ah = ae - ag*af
	ai = 65535
	aj = 100
	ak = base.I32_div_u_s(ah&ai, aj)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(g)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((ah-ak*aj)&ai<<(uint(g)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aW)
	e = c + 0
a:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	m.StepsLeft = f - 1
	al = Fn6707(m, l0, b, e-b, c+-24)
	a = m.M
	f = m.StepsLeft
	if al == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = al
i:
	am = c + -28
	an = c + -48
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ap == 0 {
		goto b
	}
	m.StepsLeft = f - 1
	a1 = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, an, am, l4)
	a = m.M
	f = m.StepsLeft
	q = a1
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	m.G0 = d - -64
	m.StepsLeft = f
	return q
h:
	q = 0
	goto c
d:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2<<(uint(r)%32) | r
	goto i
e:
	if uint32(l2) <= 9999 {
		goto j
	}
	k = base.I32_div_u_s(l2, int32(10000))
	if uint32(l2) <= 99999 {
		goto k
	}
	l = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(l)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
	y = l2 - k*10000
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(l)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(l)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aE)
	e = c + -4
	goto a
j:
	if uint32(l2) <= 99 {
		goto l
	}
	s = l2 & 65535
	j = base.I32_div_u_s(s, int32(100))
	if uint32(l2) <= 999 {
		goto m
	}
	t = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(t)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((l2-j*100)&65535<<(uint(t)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ay)
	e = c + -6
	goto a
l:
	if !(uint32(l2) <= 9) {
		at = int32(*(*uint16)(unsafe.Add(a, uint32(l2<<1)+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(at)
		e = c + -8
		goto a
	}
	as = l2 | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	e = c + -9
	goto a
m:
	au = j | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	av = base.I32_rem_u_s(s, int32(100))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aw)
	e = c + -7
	goto a
k:
	az = k | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
	u = base.I32_rem_u_s(l2, int32(10000))
	v = 100
	w = base.I32_div_u_s(u, v)
	x = 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(x)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((u-w*v)&65535<<(uint(x)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aB)
	e = c + -5
	goto a
f:
	n = base.I32_div_u_s(l2, int32(1000000))
	if !(uint32(l2) <= 9999999) {
		h = 1
		aJ = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(h)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aJ)
		J = l2 - n*1000000
		K = 10000
		L = base.I32_div_u_s(J, K)
		aK = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(h)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aK)
		N = J - L*K
		O = 65535
		P = 100
		Q = base.I32_div_u_s(N&O, P)
		aL = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(h)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aL)
		aM = int32(*(*uint16)(unsafe.Add(a, uint32((N-Q*P)&O<<(uint(h)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aM)
		e = c + -2
		goto a
	}
	aF = n + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	C = base.I32_rem_u_s(l2, int32(1000000))
	D = 10000
	E = base.I32_div_u_s(C, D)
	o = 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(o)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aG)
	F = C - E*D
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(o)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<(uint(o)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aI)
	e = c + -3
	goto a
g:
	aN = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	R = base.I32_rem_u_s(l2, int32(100000000))
	S = 1000000
	T = base.I32_div_u_s(R, S)
	i = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(i)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aO)
	U = R - T*S
	V = 10000
	W = base.I32_div_u_s(U, V)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(i)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aP)
	X = U - W*V
	Y = 65535
	Z = 100
	aa = base.I32_div_u_s(X&Y, Z)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(i)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((X-aa*Z)&Y<<(uint(i)%32))+uint32(_consts[61]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(aR)
	e = c + -1
	goto a
b:
	m.StepsLeft = f - 1
	a2 = Fn6978(m, l0, l1, an, am, l4)
	a = m.M
	f = m.StepsLeft
	q = a2
	goto c
}
func Fn5644(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var O, b, k, r, P, Q, f, s, R, S, T, U, V, t, u, v int32
	var w, x, W, i, X, e, l, y, z, Y, c, A, g, h, B, C int32
	var D, Z, aa, E, n, ab, ac, ad, F, G, H, I, ae, J, af, ag int32
	var ah, j, ai, aj, ak, K, L, N, al, am, o, p, q, an, ao, ap int32
	O = m.G0
	b = O - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	r = *(*int32)(unsafe.Add(a, uint32(k)+72))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+736)) = uint8(Q)
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	s = *(*int32)(unsafe.Add(a, uint32(r+56)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+504))
	if R == 0 {
		goto g
	}
	t = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, uint32(t)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if u == 0 {
		goto i
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	W = 25488168
	i = b + 8
	X = m.G0
	e = X - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if y == x {
		goto j
	}
	c = y
k:
	switch c {
	case 0, 9, 10, 11:
		goto l
	case 1:
		goto m
	case 2, 3, 4:
		g = 0
		h = c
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
		A = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+736)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.G0 = b + 48
	m.StepsLeft = d
	return o
g:
	m.StepsLeft = d - 1
	S = Fn6632(m, l0, b+44, 63, 1)
	a = m.M
	d = m.StepsLeft
	if S != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+44))
		V = *(*int32)(unsafe.Add(a, uint32(U+56)))
		t = V
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 24
	o = 0
	p = T
	q = f
	goto b
i:
	o = 0
	p = v
	q = f
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = N
	p = am
	q = al
	goto b
a:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	if C == B {
		n = B
		goto e
	}
	D = 0
	Z = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if Z == D {
		n = D
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aa&128 != 0 {
		goto s
	}
	E = 1
t:
	n = E
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = d - 1
	F = Fn5881(m, l0, W, ab, ac, g, ad)
	a = m.M
	d = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	if F != 0 {
		goto u
	}
	K = H
	L = G
	N = w
v:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	m.G0 = e + 16
	goto r
n:
	g = 2
	h = c
	goto a
d:
	g = 16
	h = A
	goto a
j:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if 16 < uint32(z) {
		A = 25
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))))
	c = Y
	goto k
q:
	g = 12
	h = c
	goto a
p:
	g = 8
	h = c
	goto a
m:
	g = 7
	h = c
	goto a
o:
	g = 6
	h = c
	goto a
l:
	g = 4
	h = c
	goto a
s:
	E = 2
	goto t
u:
	I = 1
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae != 0 {
		j = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	if J == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if af == 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if ag&16 == 0 {
		j = I
		goto c
	}
f:
	if l == 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = ah & 1
c:
	m.StepsLeft = d - 1
	ai = Fn1633(m, l0, (h+n)&255, j, e+12, l)
	a = m.M
	d = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = ak
	L = aj
	N = ai
	goto v
w:
	j = 0
	goto c
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, D, b, k, l, d, n, e, E, F, G, H, o, I, p, J int32
	var K, L, N, O, P, q, r, s, t, f, Q, R, S, T, U, V int32
	var g, W, u, h, X, Y, Z, aa, v, w, x, ab, ac, ad, y, ae int32
	var i, af, z, A, B int32
	var C int64
	j = 0
	D = m.G0
	b = D - 128
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954156
	k = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | l
	d = b + 12
	n = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if E == l {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(N-e) <= 5 {
		goto f
	}
	q = e
g:
	r = q + 6
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	if uint32(e) <= uint32(r) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch af - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	m.G0 = b + 128
	m.StepsLeft = c
	return i
c:
	if g == 0 {
		i = j
		goto a
	}
	if l2 < 0 {
		goto k
	}
	C = base.I64_extend_i32_u(l2) | -541165879296
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	m.StepsLeft = c - 1
	W = Fn1798(m, b, d)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		i = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if u == h {
		goto m
	}
	v = u - h
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 1 {
		goto n
	}
	m.StepsLeft = c - 1
	ad = Fn6721(m, x, w+h<<1, v)
	a = m.M
	c = m.StepsLeft
	y = ad
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	i = y
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F) < uint32(e+6) {
		goto p
	}
	o = e
q:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = o + I
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L + 6
	g = 1
	goto c
p:
	m.StepsLeft = c - 1
	G = Fn1105(m, n, 6)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(d)+16))
		o = H
		goto q
	}
	g = 0
	goto c
f:
	m.StepsLeft = c - 1
	O = Fn1106(m, n, 6)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(d)+16))
		q = P
		goto g
	}
	g = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto r
	}
	t = 2
s:
	f = e<<1 + t
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(V)
	g = 1
	goto c
r:
	t = s
	goto s
k:
	C = base.I64_reinterpret_f64(base.F64_convert_i32_u(l2))
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+448))
	i = aa
	goto a
n:
	m.StepsLeft = c - 1
	ac = Fn6720(m, x, h+w, v)
	a = m.M
	c = m.StepsLeft
	y = ac
	goto o
d:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == k {
		goto b
	}
	B = A
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != k {
		B = z
		goto d
	}
	goto b
	goto b
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, l, B, d, n, o, e, p, f, h, q, r, i, C, s, t int32
	var u, v, j, g, k, D, w, x, y, z, A, E int32
	var F int64
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if l != 0 {
		c = l
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if B == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+392))
	n = -2
	o = l2 * -480352335
	if uint32(o) <= 1 {
		goto e
	}
	e = o & n
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	f = int32(uint32(e) >> (uint(p) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2)))
	if h == 0 {
		goto a
	}
	q = 32 - p
	if d != 0 {
		goto g
	}
	r = 0
h:
	i = d + r<<2
	if e == h&-2 {
		goto i
	}
j:
	s = -1
	t = int32(int64(s<<(uint(q)%32)) ^ int64(s))
	u = t & (f + 1)
	v = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if v == 0 {
		goto a
	}
	j = 2
	g = u
	k = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == k&-2 {
		goto l
	}
b:
	w = (j + g) & t
	x = *(*int32)(unsafe.Add(a, uint32(d+w<<2)))
	if x != 0 {
		j = j + 1
		g = w
		k = x
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
e:
	e = n
	goto f
g:
	r = int32(1) << (uint(q) % 32)
	goto h
c:
	if uint32(z) < 2 {
		goto a
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(A)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(A)
	F = *(*int64)(unsafe.Add(a, uint32(i+y*12)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.StepsLeft = b
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(i+f*12)))
	if C == l2 {
		y = f
		z = h
		goto c
	}
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(i+g*12)))
	if D == l2 {
		y = g
		z = k
		goto c
	}
	goto b
	goto b
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, h, i, q, f, j, r, d, e, s, g, t, u, v, w int32
	var x, y, z, A, B, k, C, l, D, E int32
	var n, o int64
	m.StepsLeft = b - 1
	c = Fn1181(m, l0, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return base.B2i32(c != 0)
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = p - 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 3 <= uint32(i) {
		goto f
	}
	l = h
g:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = -532575944704
	*(*int64)(unsafe.Add(a, uint32(D))) = o
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = o
	goto c
f:
	q = m.G1
	f = 16
	j = i - 2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int64)(unsafe.Add(a, uint32(r+f)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(n)
	e = d & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if t == 0 {
		goto a
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(u)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if v == 1 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, z, d, B)
	a = m.M
	b = m.StepsLeft
a:
	k = j - 1
	if k != 0 {
		f = f + 8
		j = k
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = C - 16
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if x != y {
		goto a
	}
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c) | -498216206336
	goto e
}
func Fn5877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, f, j, g, k, h, l, r, s, t, n, o, p, d, e int32
	var u, v, w, x, y, z, A, B, C, D, E, F, q, G, H, I int32
	var J, K, L, N, O int32
	_, _, _, _, _, _, _ = t, w, z, C, F, J, O
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if i == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(c)+8))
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
				d = p
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					e = 8413418
					u = *(*int32)(unsafe.Add(b, uint32(l1)))
					v = *(*int32)(unsafe.Add(b, uint32(u)+24))
					m.StepsLeft = a - 1
					w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
					b = m.M
					a = m.StepsLeft
					x = *(*int32)(unsafe.Add(b, uint32(l1)))
					y = *(*int32)(unsafe.Add(b, uint32(x)+24))
					m.StepsLeft = a - 1
					z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+4, e)
					b = m.M
					a = m.StepsLeft
					A = *(*int32)(unsafe.Add(b, uint32(l1)))
					B = *(*int32)(unsafe.Add(b, uint32(A)+24))
					m.StepsLeft = a - 1
					C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+8, e)
					b = m.M
					a = m.StepsLeft
					D = *(*int32)(unsafe.Add(b, uint32(l1)))
					E = *(*int32)(unsafe.Add(b, uint32(D)+24))
					m.StepsLeft = a - 1
					F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+12, e)
					b = m.M
					a = m.StepsLeft
					q = d + 16
					if q != f+j {
						d = q
						continue
					}
					break
					break
				}
			}
		}
		G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+28)))
		if G == 0 {
			H = *(*int32)(unsafe.Add(b, uint32(l1)))
			I = *(*int32)(unsafe.Add(b, uint32(H)+16))
			m.StepsLeft = a - 1
			J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+20, 8394364)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
		if K != 0 {
		} else {
			L = *(*int32)(unsafe.Add(b, uint32(l1)))
			N = *(*int32)(unsafe.Add(b, uint32(L)+8))
			m.StepsLeft = a - 1
			O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+40, 8508273)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var Y, y, f, e, z, A, c, B, Z, C, g, h, i, D, E, F int32
	var j, G, k, aa, H, l, n, o, I, J, K, L, ab, p, N, O int32
	var P, q, r, s, Q, R, S, t, T, u, v, w, x, U, V, W int32
	var X, d int32
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y&64 != 0 {
		goto d
	}
	f = Y
e:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = 1024
	A = e & z
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if y&z != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e&64 != 0 {
		goto g
	}
	p = ab
h:
	N = 1
	O = f + l2<<(uint(N)%32)
	if A == 0 {
		goto i
	}
	if c == 0 {
		d = N
		goto a
	}
	v = p
	w = O
	x = c - 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	W = base.B2i32(U == V)
	if U != V {
		d = W
		goto a
	}
	X = 1
	if x != 0 {
		v = v + X
		w = w + 2
		x = x - X
		goto j
	}
	d = W
a:
	m.StepsLeft = a
	return d
d:
	f = l0 + 8
	goto e
f:
	B = l2 + f
	if A != 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e&64 != 0 {
		goto m
	}
	H = aa
n:
	l = B
	n = H
	o = c - 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	K = base.B2i32(I == J)
	if I != J {
		d = K
		goto a
	}
	L = 1
	if o != 0 {
		l = l + L
		n = n + 2
		o = o - L
		goto o
	}
	d = K
	goto a
k:
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e&64 != 0 {
		goto p
	}
	C = Z
q:
	g = 0
	if c == g {
		k = g
		goto b
	}
	h = B
	i = C
	D = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == F {
		goto s
	}
	k = E - F
b:
	m.StepsLeft = a
	return base.B2i32(k == 0)
p:
	C = l1 + 8
	goto q
s:
	j = 1
	G = D - j
	if G != 0 {
		h = h + j
		i = i + j
		D = G
		goto r
	}
	k = g
	goto b
l:
	m.StepsLeft = a
	return 1
m:
	H = l1 + 8
	goto n
g:
	p = l1 + 8
	goto h
i:
	P = c << 1
	q = 0
	if P == q {
		u = q
		goto c
	}
	r = O
	s = p
	Q = P
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if R == S {
		goto u
	}
	u = R - S
c:
	m.StepsLeft = a
	return base.B2i32(u == 0)
u:
	t = 1
	T = Q - t
	if T != 0 {
		r = r + t
		s = s + t
		Q = T
		goto t
	}
	u = q
	goto c
}
func Fn5962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var L, s, d, N, t, e, g, h, c, u, v, w, i, j, O, P int32
	var x, k, y, z, l, n, Q, R, A, B, C, D, o, p, S, T int32
	var E, F, G, H, q, r, U, V, I, J, K, f int32
	L = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s&64 != 0 {
		goto c
	}
	d = L
d:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t&64 != 0 {
		goto e
	}
	e = N
f:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(h) {
		goto g
	}
	c = h
h:
	u = 1024
	v = s & u
	if t&u != 0 {
		goto i
	}
	if v != 0 {
		goto j
	}
	if c == 0 {
		goto a
	}
	H = c
	q = d
	r = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	I = U - V
	if I != 0 {
		f = I
		goto b
	}
	J = 2
	K = H - 1
	if K != 0 {
		H = K
		q = q + J
		r = r + J
		goto k
	}
a:
	f = h - g
b:
	m.StepsLeft = a
	return f
c:
	d = l1 + 8
	goto d
e:
	e = l0 + 8
	goto f
g:
	c = g
	goto h
i:
	if v != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	z = c
	l = d
	n = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	R = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	A = Q - R
	if A != 0 {
		f = A
		goto b
	}
	B = 1
	C = z - B
	if C != 0 {
		z = C
		l = l + 2
		n = n + B
		goto m
	}
	goto a
l:
	if c == 0 {
		goto a
	}
	w = c
	i = d
	j = e
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	x = O - P
	if x != 0 {
		f = x
		goto b
	}
	k = 1
	y = w - k
	if y != 0 {
		w = y
		i = i + k
		j = j + k
		goto n
	}
	goto a
j:
	if c == 0 {
		goto a
	}
	D = c
	o = d
	p = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	E = S - T
	if E != 0 {
		f = E
		goto b
	}
	F = 1
	G = D - F
	if G != 0 {
		D = G
		o = o + F
		p = p + 2
		goto o
	}
	goto a
	goto a
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, e, d, c, q, r, s, h, i, t, u, j, v, k, l int32
	var w, f, g, x, y, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 103079215104
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 | e
	d = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	c = p << (uint(e) % 32)
	if c != 0 {
		goto c
	}
	f = d
	g = 0
d:
	if g != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	m.StepsLeft = b
	return 1
c:
	if uint32(c) < 25 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn11124(m, l0+20, c, 32)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = r
	i = s
i:
	if c != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if u == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = j
	g = w << 1
	goto d
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if v == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != k {
		goto m
	}
n:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	m.StepsLeft = b
	return l
g:
	h = d
	i = 0
	goto i
j:
	base.MemoryFill(m, h+i, int32(0), c)
	goto k
l:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto n
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y&64 != 0 {
		goto o
	}
	n = x
p:
	base.MemoryCopy(m, f, n, g)
	goto f
o:
	n = l2 + 8
	goto p
}
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, W, d, X, Y, c, k, l, Z, e, G, n, aa, y, z, H int32
	var f, I, o, ab, ac, p, ad, ae, af, J, ag, A, q, ah, ai, g int32
	var K, aj, L, ak, al, N, O, B, r, s, P, am, h, Q, t, an int32
	var C, D, R, i, S, u, ao, ap, v, aq, ar, as, T, at, E, w int32
	var au, av, j, U, aw, V, ax, x int32
	F = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	if l2 == F {
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return x
g:
	x = 1
	goto a
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, ax)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y == 0 {
		goto k
	}
	c = l0 + 4
	k = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = l2 - k
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al == 0 {
		goto i
	}
	N = 1
	O = 0
	B = (O - l2) & 7
	if B == O {
		x = N
		goto a
	}
	r = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = B - r
	P = d + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if g == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 0 {
		goto q
	}
r:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	L = aj + k
	if uint32(L) < uint32(l2) {
		k = L
		goto l
	}
	goto n
s:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == 0 {
		goto u
	}
	G = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	y = aa + n*12
	z = *(*int32)(unsafe.Add(a, uint32(y-4)))
	H = y - 8
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(z) < uint32(f) {
		goto t
	}
	if f == z {
		goto e
	}
	I = z - f
	if uint32(I) < uint32(l) {
		goto v
	}
	o = l
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = o + f
	ab = *(*int32)(unsafe.Add(a, uint32(y-12)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac + o
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = ab + f
	goto b
e:
	m.StepsLeft = b - 1
	p = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == n {
		goto y
	}
	J = n
z:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = ag + J*12
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e
	if uint32(e) < uint32(l) {
		goto A
	}
	q = l
B:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai + q
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	g = p
	goto b
v:
	o = I
	goto w
x:
	g = 0
	goto b
y:
	m.StepsLeft = b - 1
	ae = Fn2399(m, G)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = af
	goto z
A:
	q = e
	goto B
q:
	base.MemoryCopy(m, g, l1+k, K)
	goto r
c:
	if j != 0 {
		goto C
	}
	goto d
D:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto c
E:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h == 0 {
		goto F
	}
	Q = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	C = an + t*12
	D = *(*int32)(unsafe.Add(a, uint32(C-4)))
	R = C - 8
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(D) < uint32(i) {
		goto E
	}
	if i == D {
		goto f
	}
	S = D - i
	if uint32(S) < uint32(s) {
		goto G
	}
	u = s
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = u + i
	ao = *(*int32)(unsafe.Add(a, uint32(C-12)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap + u
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	j = ao + i
	goto c
f:
	m.StepsLeft = b - 1
	v = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq == t {
		goto J
	}
	T = t
K:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = at + T*12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	if uint32(h) < uint32(s) {
		goto L
	}
	w = s
M:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av + w
	*(*int32)(unsafe.Add(a, uint32(P))) = w
	j = v
	goto c
G:
	u = S
	goto H
I:
	j = 0
	goto c
J:
	m.StepsLeft = b - 1
	ar = Fn2399(m, Q)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = as
	goto K
L:
	w = h
	goto M
C:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != 0 {
		goto N
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = aw + r
	if uint32(V) < uint32(B) {
		r = V
		goto o
	}
	x = N
	goto a
N:
	base.MemoryCopy(m, j, d+r, U)
	goto O
}
func Fn6047(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, l, n, o, p, f, q, g, r, s, t, u, v, h, i int32
	var j, k, b, w, x, y, z, A, B, C, D, E, F, G int32
	var H int64
	e = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t-d) <= 10 {
		goto b
	}
	h = d
c:
	i = h + 11
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(d) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(d+11) {
		goto e
	}
	f = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+7))
	*(*int32)(unsafe.Add(a, uint32(g)+7)) = r
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 11
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	o = Fn1105(m, e, 11)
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
	u = Fn1106(m, e, 11)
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
	m.StepsLeft = c
	return 1
g:
	k = j
	goto h
}
func Fn6094(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494368, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6096(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494392, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6098(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494416, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6100(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494440, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6102(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494464, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6104(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494488, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6106(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494512, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6108(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494536, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6110(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494560, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6112(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494584, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6114(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494608, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6116(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5881(m, l0, 25494632, D, d, 7, o)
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
	E = Fn1633(m, l0, 17, l1, b+28, 0)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = G
	u = E
	v = F
	goto g
}
func Fn6117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, s, g, c, Q, R, t, u, h, S, T, v, U, V, W, X int32
	var f, w, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah, ai, i, y int32
	var z, A, n, aj, B, ak, k, al, am, an, C, ao, d, ap, D, E int32
	var aq, ar, F, o, G, as, H, at, au, av, aw, e, I, J, p int32
	var q, l, K, L, N, j, O, r int64
	P = m.G0
	s = 16
	g = P - s
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2 + s
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	c = base.I32_wrap_i64(q)
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if am&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn5044(m, l0, 3513, 3514, g+4)
	a = m.M
	b = m.StepsLeft
	p = an
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
e:
	C = g + 4
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap - 16
	O = *(*int64)(unsafe.Add(a, uint32(D)))
	if O&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 32
	p = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if u == 0 {
		goto j
	}
	k = u
k:
	if k < 0 {
		goto l
	}
	N = base.I64_extend_i32_u(k) | -541165879296
m:
	j = N
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	p = 1
	goto f
j:
	l = -541165879296
	h = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S-16))))
	if T&8 != 0 {
		f = h
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if K&-4294967296 == -515396075520 {
		f = h
		goto b
	}
	v = base.I32_wrap_i64(K)
	if v == 0 {
		f = h
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if base.B2i32(L&8 == 0) == 0 {
		goto n
	}
	if L&16 == 0 {
		f = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if U != 0 {
		f = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V != 0 {
		f = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if W != 0 {
		f = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	f = base.B2i32(X != 0)
b:
	w = f
o:
	if w != 0 {
		j = l
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y-16))))
	if Z&8 == 0 {
		j = l
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 25489056 {
		j = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ad == 0 {
		j = l
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x+16)))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	ag = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto p
	}
	y = 25494368
	if uint32(i) < uint32(y) {
		goto q
	}
	z = y
r:
	if uint32(i) < 25494080 {
		goto s
	}
	A = z
t:
	n = base.I32_div_s(i-A, int32(24))
	if base.B2i32(14 < uint32(n))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(n)%32))&1 == 0) != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[65])))
	B = aj
v:
	ak = base.I32_div_u_s(af-ag, B)
	k = ak
	goto k
n:
	w = 1
	goto o
u:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
p:
	B = 1
	goto v
q:
	z = 25494080
	goto r
s:
	A = 25493792
	goto t
l:
	N = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, d+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto x
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	if I == J {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	E = base.I32_wrap_i64(O)
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto w
	}
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	r = *(*int64)(unsafe.Add(a, uint32(as-8)))
	if 18446743528248705024 <= uint64(r) {
		goto z
	}
	H = 0
A:
	switch H {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 10:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	case 15:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto y
D:
	e = 8477382
	goto a
E:
	e = 8534366
	goto a
F:
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto a
G:
	e = 8411591
	goto a
I:
	e = 8479425
	goto a
H:
	e = 8493787
	goto a
B:
	e = 8480040
	goto a
C:
	e = 8529440
	goto a
z:
	H = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto A
}
func Fn6446(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, j, g, h, k, r, c, d, s, t, l, u, v, w int32
	var n, x, y, z, A, B, C, D, o, E, f, i, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25495968
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto d
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if E != 0 {
		goto b
	}
	f = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == f {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
b:
	m.StepsLeft = b
	return l0
d:
	p = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(1) << (uint(32-q) % 32)
	g = e
	h = e + j<<2
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(r) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-8)))
	l = t & -4
h:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if v == 0 {
		goto a
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(w)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if x == 1 {
		goto i
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, B, c, D)
	a = m.M
	b = m.StepsLeft
a:
	o = k - 1
	if o != 0 {
		g = g + 4
		h = h + 12
		k = o
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	l = d + 32
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if z != A {
		goto a
	}
	goto c
	goto c
}
func Fn6447(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, i, f, g, j, q, c, d, r, s, k, t, u, v int32
	var l, w, x, y, z, A, B, C, n, D, h, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25495968
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto d
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if D != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == l0+4 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	o = m.G1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(1) << (uint(32-p) % 32)
	f = e + i<<2
	g = e
	j = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(q) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-8)))
	k = s & -4
h:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if u == 0 {
		goto a
	}
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(v)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if w == 1 {
		goto i
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, A, c, C)
	a = m.M
	b = m.StepsLeft
a:
	n = j - 1
	if n != 0 {
		f = f + 12
		g = g + 4
		j = n
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	k = d + 32
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	z = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if y != z {
		goto a
	}
	goto c
	goto c
}
func Fn6487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, R, t, b, S, T, U, h, e, V, W, g, u, X, Y, v int32
	var w, Z, j, x, i, y, k, l, z, A, B, C, aa, D, E, F int32
	var G, n, o, p, H, ab, I, J, K, q, ac, f, ad, ae, r, s int32
	var af, ag, L, ah, N, O, P, ai, aj, ak, al, am, an, Q int32
	var ao, ap int64
	d = 0
	R = m.G0
	t = 32
	b = R - t
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S+t)))
	U = *(*int32)(unsafe.Add(a, uint32(T+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	h = U + 104
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if V == d {
		f = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if W == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = e & 7
	if u != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 192
	if Y&v == v {
		goto e
	}
	w = 20
f:
	Z = *(*int32)(unsafe.Add(a, uint32(e+w)))
	j = Z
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
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	m.StepsLeft = c - 1
	al = Fn7007(m, l0, b+16, l2, l3)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	Q = al
q:
	m.G0 = b + 32
	m.StepsLeft = c
	return Q
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u != 4 {
		j = e * -1640531527
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	j = X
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
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ac
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ao | 4294967296
	f = 1
	goto a
k:
	C = B + k*12
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa == e {
		K = l
		q = C
		goto c
	}
	goto l
n:
	H = B + p*12
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab == e {
		K = o
		q = H
		goto c
	}
	goto o
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ad == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = int32(uint32(ae) >> 8)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	L = int32(uint32(ag)>>6) & 31
	if uint32(r) < uint32(L) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	N = ah + (r-L)<<3
t:
	ap = *(*int64)(unsafe.Add(a, uint32(N)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+25)) = O
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	ai = 125
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = O
	Q = P
	goto q
s:
	N = s + r<<3 + 16
	goto t
}
func Fn6498(m *base.Module, l0 int32) {
	var aq uint32
	l := m.StepsLeft
	a := m.M
	var n, N, O, ar, as, b, at, au, P, av, Q, aw, ax, ay, c, az int32
	var o, R, j, d, aA, t, S, u, aB, aC, aD, v, aE, aF, p, aG int32
	var aH, T, aI, aJ, f, w, aK, aL, U, aM, V, x, y, aN, z, W int32
	var aO, aP, A, aQ, X, aR, aS, aT, aU, Y, aV, aW, k, aX, B, Z int32
	var C, aY, aZ, a0, D, a1, a2, q, a3, a4, aa, a5, a6, g, ab, E int32
	var a7, ac, F, ad, a8, a9, ae, h, af, ba, bb, bc, ag, bd, ah, r int32
	var be, bf, bg, e, ai, aj, G, bh, H, ak, I, bi, bj, bk, J, bl int32
	var bm, s, bn, bo, al, bp, bq, i, am, K, br, an, L, ao, bs, bt int32
	var ap int32
	var bu int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch N - 9 {
	case 0, 3:
		goto l
	default:
	case 4:
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if at == 0 {
		Q = N
		goto n
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = au
o:
	bu = *(*int64)(unsafe.Add(a, uint32(P+16)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(bu)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	Q = av
n:
	if Q&254 != 12 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584)))|base.B2i32(c == 25511464) != 0 {
		goto r
	}
p:
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto f
	}
	R = 3
	j = o & R
	if j != R {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y == 0 {
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aV == 16 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
f:
	m.StepsLeft = l
	return
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	b = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.B2i32(b == 25511560)|base.B2i32(b == 25511672)|(base.B2i32(b == 25511648)|base.B2i32(b == 25511608))|(base.B2i32(b == 25511536)|base.B2i32(b == 25511512)|(base.B2i32(b == 25511488)|base.B2i32(b == 25511584)))|base.B2i32(b == 25511464) != 0 {
		P = O
		goto o
	}
	goto q
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto g
	}
	G = o & -4
	switch j {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	i = bq
c:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am&3 == 2 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if K == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if br == 0 {
		goto b
	}
	an = K + 8
	if an != 0 {
		goto w
	}
	L = 4
x:
	if L != 0 {
		goto y
	}
	ao = 4
z:
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs&-8)+12))
	ap = bt
A:
	if ap != aj {
		goto f
	}
	goto g
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = aW
k:
	aq++
	if aq&1023 == 0 {
		base.SpinRelax()
	}
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	switch j {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = a6
d:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab&3 == 2 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if E == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 == 0 {
		goto b
	}
	ac = E + 8
	if ac != 0 {
		goto E
	}
	F = 4
F:
	if F != 0 {
		goto G
	}
	ad = 4
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8&-8)+12))
	ae = a9
I:
	if ae == k {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 25511608 {
		r = h
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bc&2 == 0 {
		r = h
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+32)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if base.B2i32(bd == 8)|base.B2i32(k != ag) != 0 {
		r = h
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah
	r = ah
j:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if be&254 == 12 {
		goto J
	}
K:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	k = ai
	goto k
s:
	d = o & -4
	switch j {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = aJ
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aM) <= uint32(U) {
		goto b
	}
	V = w + 8
	if V != 0 {
		goto N
	}
	x = 4
O:
	if x != 0 {
		goto P
	}
	y = 4
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(y+U<<2)))
	z = aN & -8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if W == 0 {
		goto R
	}
	if W&254 != 10 {
		goto a
	}
	X = z
S:
	aR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aR == 0 {
		goto a
	}
T:
	switch j {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aT != 0 {
		goto a
	}
	goto i
M:
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = t & 3
	if 2 <= uint32(S) {
		goto W
	}
	v = t & -4
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aE&1 != 0 {
		goto X
	}
	p = v
Y:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if aG&1 != 0 {
		goto Z
	}
	T = p
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(T+32)))
	f = aI
	goto e
L:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aA
	goto e
W:
	if S == 3 {
		goto h
	}
	u = t & -4
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if aC&1 == aB {
		f = u
		goto e
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	f = aD & -8
	goto e
X:
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	p = aF & -8
	goto Y
Z:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	T = aH & -8
	goto aa
N:
	x = V
	goto O
P:
	y = x
	goto Q
R:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aO != 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aP & -8
	if A == 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if 254 <= uint32((aQ-7)&255) {
		X = A
		goto S
	}
	goto a
U:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU&4 == 0 {
		goto i
	}
	goto a
V:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if aS&4 == 0 {
		goto i
	}
	goto a
C:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Z = B & 3
	if 2 <= uint32(Z) {
		goto ab
	}
	D = B & -4
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if a1&1 != 0 {
		goto ac
	}
	q = D
ad:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if a3&1 != 0 {
		goto ae
	}
	aa = q
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	g = a5
	goto d
B:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aX
	goto d
ab:
	if Z == 3 {
		goto h
	}
	C = B & -4
	aY = 0
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if aZ&1 == aY {
		g = C
		goto d
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	g = a0 & -8
	goto d
ac:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	q = a2 & -8
	goto ad
ae:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aa = a4 & -8
	goto af
D:
	ae = ab & -4
	goto I
E:
	F = ac
	goto F
G:
	ad = F
	goto H
J:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = *(*int32)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584)))|base.B2i32(e == 25511464) != 0 {
		goto k
	}
	goto K
u:
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	ak = H & 3
	if 2 <= uint32(ak) {
		goto ag
	}
	J = H & -4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bl&1 != 0 {
		goto ah
	}
	s = J
ai:
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if bn&1 != 0 {
		goto aj
	}
	al = s
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(al+32)))
	i = bp
	goto c
t:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i = bh
	goto c
ag:
	if ak == 3 {
		goto h
	}
	I = H & -4
	bi = 0
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bj&1 == bi {
		i = I
		goto c
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	i = bk & -8
	goto c
ah:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	s = bm & -8
	goto ai
aj:
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	al = bo & -8
	goto ak
v:
	ap = am & -4
	goto A
w:
	L = an
	goto x
y:
	ao = L
	goto z
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, s, f, b, g, t, h, i, j, u, k, l, n, v, w, x int32
	var y, z, o, p, e, A, B int32
	var q, r int64
	d = 0
	s = m.G0
	f = 48
	b = s - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = -506806140923
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(base.B2i32(q == r))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(t+f)))
	i = 12
	j = l0 + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = b + i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	l = b + 20
	if q != r {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h*24)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	m.StepsLeft = c - 1
	x = Fn6852(m, l0, b+44, int32(uint32(w)>>25), l)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if x == 0 {
		e = d
		goto b
	}
a:
	o = 0
	m.StepsLeft = c - 1
	p = Fn6531(m, l0, b+24, o, h, l)
	a = m.M
	c = m.StepsLeft
	if p == o {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -498216206336
	e = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 48
	m.StepsLeft = c
	return e
}
func Fn6577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, o, p, q, e, r, s, t, u, g, h, v int32
	var w, x, y, i, f, z, A int32
	var B, j, C int64
	_, _ = n, q
	d = m.G0
	b = d + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = c - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch e & 7 {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if A == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == C {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
c:
	if f == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	goto a
e:
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ h
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	m.StepsLeft = c - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != 0 {
		goto f
	}
	i = 2
g:
	f = i
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto h
	}
	g = 2
i:
	f = g
	goto c
h:
	g = u
	goto i
f:
	i = y | h
	goto g
}
func Fn6617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, x, y, z, h, A, i, j, B, k, b, l, n, o, f int32
	var C, p, q, D, g, r, E, s, F, G, c int32
	var t, u, v, w int64
	d = 0
	t = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	u = t & -4294967296
	if u == -532575944704 {
		c = d
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	if v == -539018395649 {
		c = d
		goto a
	}
	e = base.I32_wrap_i64(t)
	if u != -498216206336 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 25377344 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if w&-4294967296 != -523986010112 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
c:
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = k
	l = k + 33
h:
	n = base.I32_wrap_i64(v)
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o + b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	p = C & 3
	if p != 0 {
		goto i
	}
	q = b
j:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32((D-o)>>2) <= uint32(n) {
		goto f
	}
	if f != 0 {
		goto k
	}
	g = 4
l:
	if g != 0 {
		goto m
	}
	r = 4
n:
	E = *(*int32)(unsafe.Add(a, uint32(n<<2+r)))
	s = l + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != 140 {
		c = d
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s-4))))
	c = base.B2i32(G == l1)
	goto a
b:
	A = *(*int32)(unsafe.Add(a, uint32(e+32)))
	i = A
	goto c
d:
	h = base.I32_wrap_i64(w)
	if h != 0 {
		i = h
		goto c
	}
	goto e
g:
	B = *(*int32)(unsafe.Add(a, 8))
	b = B
	l = 0
	goto h
i:
	q = f - p<<2
	goto j
k:
	g = f
	goto l
m:
	r = g
	goto n
}
func Fn6655(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, f, y, z, r, A, s, ar, B, as, t, at, au, av, g int32
	var C, D, aw, E, F, G, ax, ay, c, H, az, I, aA, J, aB, u int32
	var K, aC, L, i, aD, aE, N, aF, aG, O, aH, P, Q, R, S, j int32
	var aI, aJ, T, aK, aL, aM, d, aN, U, aO, V, aP, v, W, aQ, X int32
	var k, aR, aS, Y, aT, aU, Z, aV, aa, ab, ac, ad, l, aW, aX, ae int32
	var aY, aZ, a0, e, a1, af, a2, ag, a3, w, ah, a4, ai, n, a5, a6 int32
	var aj, a7, a8, ak, a9, al, am, an, ao, o, ba, bb, ap, bc, bd, be int32
	var p, bf, bg, bh, bi, q, x, bj, bk int32
	_, _ = au, bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25513628
	h = l0 + 40
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if aq != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3108(m, f+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, f+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, f)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if y != f+152 {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != f+12 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
d:
	r = *(*int32)(unsafe.Add(a, uint32(h)+60))
	A = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if A != 0 {
		goto q
	}
	t = r
r:
	if t != 52 {
		goto s
	}
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if at != 0 {
		goto u
	}
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if av == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto a
	}
	C = g + 40
	m.StepsLeft = b - 1
	D = Fn1044(m, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto w
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax+40))) = D
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	s = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn3110(m, s)
	a = m.M
	b = m.StepsLeft
	B = 52
	if uint32(ar+B) < uint32(r+A*52) {
		s = s + B
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+60))
	t = as
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn3110(m, l0+44)
	a = m.M
	b = m.StepsLeft
	goto v
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+80))))
	if a1 == 0 {
		goto b
	}
	af = 1
	a2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+80)), base.Ui32(af)))
	if a2 != af {
		goto c
	}
	ag = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 != 0 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if al != 8 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	am = Fn932(m, e+40)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto C
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(be+40))) = am
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	if c == H {
		goto a
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+80))))
	if az == 0 {
		goto b
	}
	I = 1
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+80)), base.Ui32(I)))
	if aA == I {
		goto E
	}
F:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+80))))
	if aN == 0 {
		goto b
	}
	U = 1
	aO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+80)), base.Ui32(U)))
	if aO != U {
		goto a
	}
	V = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != 0 {
		goto G
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aa != 8 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	ab = Fn932(m, d+40)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto K
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0+40))) = ab
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay+40))) = G
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+64))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = E
	if E != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if F == 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 8
e:
	m.StepsLeft = b - 1
	G = Fn1046(m, C)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto L
	}
	goto D
E:
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 0 {
		goto M
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if P != 8 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Q = Fn932(m, c+40)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto Q
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM+40))) = Q
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto F
S:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
M:
	u = J
	K = J
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 0
	i = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(aC+u))), base.Ui32(L)))
	if i == L {
		goto f
	}
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if aE == aD {
		goto S
	}
	N = 1
	aF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(N)))
	if aF != N {
		goto f
	}
	m.StepsLeft = b - 1
	aG = Fn2964(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
f:
	O = K + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(O) < uint32(aH) {
		u = u + 4
		K = O
		goto T
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto P
U:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 0 {
		goto V
	}
W:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 4 {
		goto X
	}
Y:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto g
	}
	aI = 0
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aJ == aI {
		goto U
	}
	T = 1
	aK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(T)))
	if aK != T {
		goto g
	}
	m.StepsLeft = b - 1
	aL = Fn2964(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
g:
	goto R
V:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
G:
	v = V
	W = V
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 0
	k = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(aQ+v))), base.Ui32(X)))
	if k == X {
		goto h
	}
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aS == aR {
		goto aa
	}
	Y = 1
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(Y)))
	if aT != Y {
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn2964(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
h:
	Z = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(Z) < uint32(aV) {
		v = v + 4
		W = Z
		goto ab
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto J
ac:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ac != 0 {
		goto ad
	}
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != 4 {
		goto af
	}
ag:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto i
	}
	aW = 0
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if aX == aW {
		goto ac
	}
	ae = 1
	aY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(ae)))
	if aY != ae {
		goto i
	}
	m.StepsLeft = b - 1
	aZ = Fn2964(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
i:
	goto Z
ad:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto ag
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if p != 0 {
		goto ah
	}
ai:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bi != 0 {
		goto j
	}
	q = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x == q {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
j:
	m.StepsLeft = b
	return l0
aj:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
ak:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
y:
	w = ag
	ah = ag
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = 0
	n = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(a4+w))), base.Ui32(ai)))
	if n == ai {
		goto k
	}
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if a6 == a5 {
		goto ak
	}
	aj = 1
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(aj)))
	if a7 != aj {
		goto k
	}
	m.StepsLeft = b - 1
	a8 = Fn2964(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
k:
	ak = ah + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ak) < uint32(a9) {
		w = w + 4
		ah = ak
		goto al
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto B
am:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if an != 0 {
		goto an
	}
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 4 {
		goto ap
	}
aq:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto l
	}
	ba = 0
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if bb == ba {
		goto am
	}
	ap = 1
	bc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(ap)))
	if bc != ap {
		goto l
	}
	m.StepsLeft = b - 1
	bd = Fn2964(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
l:
	goto aj
an:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto aq
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto ai
}
func Fn6695(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var O, b, p, P, Q, q, R, r, S, T, U, V, s, t, W, X int32
	var u, v, w, x, Y, h, Z, e, j, y, z, aa, c, A, f, g int32
	var B, C, D, ab, ac, E, k, ad, ae, af, F, G, H, I, ag, J int32
	var ah, ai, aj, i, ak, al, am, K, L, N, an, ao, l, n, o int32
	O = m.G0
	b = O - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+776))
	if q != 0 {
		goto g
	}
	r = p + 72
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	m.StepsLeft = d - 1
	U = Fn6694(m, l0, r, T+60)
	a = m.M
	d = m.StepsLeft
	if U == 0 {
		goto h
	}
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	u = *(*int32)(unsafe.Add(a, uint32(X)+776))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	if u == 0 {
		goto i
	}
	v = b + 28
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	Y = 25515400
	h = b + 4
	Z = m.G0
	e = Z - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == x {
		goto k
	}
	c = y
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
		A = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = b + 32
	m.StepsLeft = d
	return l
i:
	l = 0
	n = t
	o = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	v = b + 28
	goto j
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	l = 0
	n = V
	o = l0 + 12
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = N
	n = ao
	o = an
	goto b
a:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	if C == B {
		k = B
		goto e
	}
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ab == D {
		k = D
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ac&128 != 0 {
		goto t
	}
	E = 1
u:
	k = E
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = d - 1
	F = Fn5881(m, l0, Y, ad, ae, f, af)
	a = m.M
	d = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	if F != 0 {
		goto v
	}
	K = H
	L = G
	N = w
w:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	m.G0 = e + 16
	goto s
o:
	f = 2
	g = c
	goto a
d:
	f = 16
	g = A
	goto a
k:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if 16 < uint32(z) {
		A = 25
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))))
	c = aa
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
	E = 2
	goto u
v:
	I = 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag != 0 {
		i = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	if J == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ah == 0 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ai&16 == 0 {
		i = I
		goto c
	}
f:
	if j == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = aj & 1
c:
	m.StepsLeft = d - 1
	ak = Fn1633(m, l0, (g+k)&255, i, e+12, j)
	a = m.M
	d = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = am
	L = al
	N = ak
	goto w
x:
	i = 0
	goto c
}
func Fn6697(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var O, b, p, P, Q, q, R, r, S, T, U, V, s, t, W, X int32
	var u, v, w, x, Y, h, Z, e, j, y, z, aa, c, A, f, g int32
	var B, C, D, ab, ac, E, k, ad, ae, af, F, G, H, I, ag, J int32
	var ah, ai, aj, i, ak, al, am, K, L, N, an, ao, l, n, o int32
	O = m.G0
	b = O - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+780))
	if q != 0 {
		goto g
	}
	r = p + 72
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	m.StepsLeft = d - 1
	U = Fn6696(m, l0, r, T+1732)
	a = m.M
	d = m.StepsLeft
	if U == 0 {
		goto h
	}
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	u = *(*int32)(unsafe.Add(a, uint32(X)+780))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	if u == 0 {
		goto i
	}
	v = b + 28
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	Y = 25515472
	h = b + 4
	Z = m.G0
	e = Z - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == x {
		goto k
	}
	c = y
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
		A = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = b + 32
	m.StepsLeft = d
	return l
i:
	l = 0
	n = t
	o = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	v = b + 28
	goto j
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	l = 0
	n = V
	o = l0 + 12
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = N
	n = ao
	o = an
	goto b
a:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[71]))
	if C == B {
		k = B
		goto e
	}
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ab == D {
		k = D
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ac&128 != 0 {
		goto t
	}
	E = 1
u:
	k = E
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = d - 1
	F = Fn5881(m, l0, Y, ad, ae, f, af)
	a = m.M
	d = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	if F != 0 {
		goto v
	}
	K = H
	L = G
	N = w
w:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	m.G0 = e + 16
	goto s
o:
	f = 2
	g = c
	goto a
d:
	f = 16
	g = A
	goto a
k:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if 16 < uint32(z) {
		A = 25
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))))
	c = aa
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
	E = 2
	goto u
v:
	I = 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag != 0 {
		i = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[71]))
	if J == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ah == 0 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ai&16 == 0 {
		i = I
		goto c
	}
f:
	if j == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = aj & 1
c:
	m.StepsLeft = d - 1
	ak = Fn1633(m, l0, (g+k)&255, i, e+12, j)
	a = m.M
	d = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = am
	L = al
	N = ak
	goto w
x:
	i = 0
	goto c
}
func Fn6699(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var O, b, p, P, Q, q, R, r, S, T, U, V, s, t, W, X int32
	var u, v, w, x, Y, h, Z, e, j, y, z, aa, c, A, f, g int32
	var B, C, D, ab, ac, E, k, ad, ae, af, F, G, H, I, ag, J int32
	var ah, ai, aj, i, ak, al, am, K, L, N, an, ao, l, n, o int32
	O = m.G0
	b = O - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+784))
	if q != 0 {
		goto g
	}
	r = p + 72
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	m.StepsLeft = d - 1
	U = Fn6698(m, l0, r, T+1536)
	a = m.M
	d = m.StepsLeft
	if U == 0 {
		goto h
	}
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W+56)))
	u = *(*int32)(unsafe.Add(a, uint32(X)+784))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	if u == 0 {
		goto i
	}
	v = b + 28
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	Y = 25515448
	h = b + 4
	Z = m.G0
	e = Z - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == x {
		goto k
	}
	c = y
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
		A = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.G0 = b + 32
	m.StepsLeft = d
	return l
i:
	l = 0
	n = t
	o = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	v = b + 28
	goto j
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	l = 0
	n = V
	o = l0 + 12
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = N
	n = ao
	o = an
	goto b
a:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	if C == B {
		k = B
		goto e
	}
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ab == D {
		k = D
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ac&128 != 0 {
		goto t
	}
	E = 1
u:
	k = E
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = d - 1
	F = Fn5881(m, l0, Y, ad, ae, f, af)
	a = m.M
	d = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	if F != 0 {
		goto v
	}
	K = H
	L = G
	N = w
w:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	m.G0 = e + 16
	goto s
o:
	f = 2
	g = c
	goto a
d:
	f = 16
	g = A
	goto a
k:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if 16 < uint32(z) {
		A = 25
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))))
	c = aa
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
	E = 2
	goto u
v:
	I = 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag != 0 {
		i = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if J == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ah == 0 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ai&16 == 0 {
		i = I
		goto c
	}
f:
	if j == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = aj & 1
c:
	m.StepsLeft = d - 1
	ak = Fn1633(m, l0, (g+k)&255, i, e+12, j)
	a = m.M
	d = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = am
	L = al
	N = ak
	goto w
x:
	i = 0
	goto c
}
func Fn6725(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var bx, d, c, e, by, bz, G, s, bA, bB, bC, H, bD, bE, t, bF int32
	var I, J, K, L, bG, bH, u, bI, N, O, P, Q, bJ, bK, v, bL int32
	var R, S, T, w, bM, U, V, W, X, bN, bO, o, bP, Y, Z, aa int32
	var bQ, ab, ac, ad, ae, bR, bS, x, bT, af, ag, ah, p, bU, ai, aj int32
	var ak, bV, al, am, an, ao, bW, bX, k, bY, ap, aq, ar, bZ, as, at int32
	var au, b0, av, aw, ax, ay, b1, b2, g, b, f, b3, b4, az, y, b5 int32
	var b6, b7, aA, b8, b9, z, ca, aB, aC, aD, aE, cb, cc, A, cd, aF int32
	var aG, aH, aI, ce, cf, B, cg, aJ, aK, aL, C, ch, aM, aN, aO, aP int32
	var ci, cj, q, ck, aQ, aR, aS, cl, aT, aU, aV, aW, cm, cn, D, co int32
	var aX, aY, aZ, r, cp, a0, a1, a2, cq, a3, a4, a5, a6, cr, cs, l int32
	var ct, a7, a8, a9, cu, ba, bb, bc, cv, bd, be, bf, bg, cw, cx, h int32
	var i, n, cy, bh, bi, bj, cz, bk, bl, bm, cA, bn, bo, bp, bq, cB int32
	var cC, br, bs, E int32
	var bt, bu, F, bv, bw int64
	bx = m.G0
	d = bx - 48
	m.G0 = d
	if uint64(l1) <= 4294967295 {
		c = d + 16
		e = base.I32_wrap_i64(l1)
		if uint32(e) <= 999999 {
			if uint32(e) <= 9999 {
				if uint32(e) <= 99 {
					if uint32(e) <= 9 {
						by = e | 48
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
						g = d + 17
					} else {
						bz = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bz)
						g = d + 18
					}
				} else {
					G = e & 65535
					s = base.I32_div_u_s(G, int32(100))
					if uint32(e) <= 999 {
						bA = s | 48
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bA)
						bB = base.I32_rem_u_s(G, int32(100))
						bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bC)
						g = d + 19
					} else {
						H = 1
						bD = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(H)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bD)
						bE = int32(*(*uint16)(unsafe.Add(a, uint32((e-s*100)&65535<<(uint(H)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bE)
						g = d + 20
					}
				}
			} else {
				t = base.I32_div_u_s(e, int32(10000))
				if uint32(e) <= 99999 {
					bF = t | 48
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
					I = base.I32_rem_u_s(e, int32(10000))
					J = 100
					K = base.I32_div_u_s(I, J)
					L = 1
					bG = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(L)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bG)
					bH = int32(*(*uint16)(unsafe.Add(a, uint32((I-K*J)&65535<<(uint(L)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bH)
					g = d + 21
				} else {
					u = 1
					bI = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(u)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bI)
					N = e - t*10000
					O = 65535
					P = 100
					Q = base.I32_div_u_s(N&O, P)
					bJ = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(u)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bJ)
					bK = int32(*(*uint16)(unsafe.Add(a, uint32((N-Q*P)&O<<(uint(u)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bK)
					g = d + 22
				}
			}
		} else {
			if uint32(e) <= 99999999 {
				v = base.I32_div_u_s(e, int32(1000000))
				if uint32(e) <= 9999999 {
					bL = v + 48
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bL)
					R = base.I32_rem_u_s(e, int32(1000000))
					S = 10000
					T = base.I32_div_u_s(R, S)
					w = 1
					bM = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(w)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bM)
					U = R - T*S
					V = 65535
					W = 100
					X = base.I32_div_u_s(U&V, W)
					bN = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(w)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bN)
					bO = int32(*(*uint16)(unsafe.Add(a, uint32((U-X*W)&V<<(uint(w)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bO)
					g = d + 23
				} else {
					o = 1
					bP = int32(*(*uint16)(unsafe.Add(a, uint32(v<<(uint(o)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bP)
					Y = e - v*1000000
					Z = 10000
					aa = base.I32_div_u_s(Y, Z)
					bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(o)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bQ)
					ab = Y - aa*Z
					ac = 65535
					ad = 100
					ae = base.I32_div_u_s(ab&ac, ad)
					bR = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(o)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bR)
					bS = int32(*(*uint16)(unsafe.Add(a, uint32((ab-ae*ad)&ac<<(uint(o)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bS)
					g = d + 24
				}
			} else {
				x = base.I32_div_u_s(e, int32(100000000))
				if uint32(e) <= 999999999 {
					bT = x | 48
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
					af = base.I32_rem_u_s(e, int32(100000000))
					ag = 1000000
					ah = base.I32_div_u_s(af, ag)
					p = 1
					bU = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(p)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bU)
					ai = af - ah*ag
					aj = 10000
					ak = base.I32_div_u_s(ai, aj)
					bV = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(p)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bV)
					al = ai - ak*aj
					am = 65535
					an = 100
					ao = base.I32_div_u_s(al&am, an)
					bW = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(p)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bW)
					bX = int32(*(*uint16)(unsafe.Add(a, uint32((al-ao*an)&am<<(uint(p)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(bX)
					g = d + 25
				} else {
					k = 1
					bY = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(k)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
					ap = e - x*100000000
					aq = 1000000
					ar = base.I32_div_u_s(ap, aq)
					bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<(uint(k)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bZ)
					as = ap - ar*aq
					at = 10000
					au = base.I32_div_u_s(as, at)
					b0 = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(k)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b0)
					av = as - au*at
					aw = 65535
					ax = 100
					ay = base.I32_div_u_s(av&aw, ax)
					b1 = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(k)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b1)
					b2 = int32(*(*uint16)(unsafe.Add(a, uint32((av-ay*ax)&aw<<(uint(k)%32))+uint32(_consts[61]))))
					*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(b2)
					g = d + 26
				}
			}
		}
		br = g
	} else {
		b = d + 16
		if 10000000000 <= uint64(l1) {
			bt = 10000000000
			bu = base.I64_div_u_s(l1, bt)
			f = base.I32_wrap_i64(bu)
			if uint32(f) <= 999999 {
				if uint32(f) <= 9999 {
					if uint32(f) <= 99 {
						if uint32(f) <= 9 {
							b3 = f | 48
							*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b3)
							h = d + 17
						} else {
							b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[61]))))
							*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b4)
							h = d + 18
						}
					} else {
						az = f & 65535
						y = base.I32_div_u_s(az, int32(100))
						if uint32(f) <= 999 {
							b5 = y | 48
							*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b5)
							b6 = base.I32_rem_u_s(az, int32(100))
							b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[61]))))
							*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(b7)
							h = d + 19
						} else {
							aA = 1
							b8 = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(aA)%32))+uint32(_consts[61]))))
							*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b8)
							b9 = int32(*(*uint16)(unsafe.Add(a, uint32((f-y*100)&65535<<(uint(aA)%32))+uint32(_consts[61]))))
							*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(b9)
							h = d + 20
						}
					}
				} else {
					z = base.I32_div_u_s(f, int32(10000))
					if uint32(f) <= 99999 {
						ca = z | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ca)
						aB = base.I32_rem_u_s(f, int32(10000))
						aC = 100
						aD = base.I32_div_u_s(aB, aC)
						aE = 1
						cb = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(aE)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cb)
						cc = int32(*(*uint16)(unsafe.Add(a, uint32((aB-aD*aC)&65535<<(uint(aE)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cc)
						h = d + 21
					} else {
						A = 1
						cd = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(A)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cd)
						aF = f - z*10000
						aG = 65535
						aH = 100
						aI = base.I32_div_u_s(aF&aG, aH)
						ce = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(A)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ce)
						cf = int32(*(*uint16)(unsafe.Add(a, uint32((aF-aI*aH)&aG<<(uint(A)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cf)
						h = d + 22
					}
				}
			} else {
				if uint32(f) <= 99999999 {
					B = base.I32_div_u_s(f, int32(1000000))
					if uint32(f) <= 9999999 {
						cg = B + 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cg)
						aJ = base.I32_rem_u_s(f, int32(1000000))
						aK = 10000
						aL = base.I32_div_u_s(aJ, aK)
						C = 1
						ch = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(C)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ch)
						aM = aJ - aL*aK
						aN = 65535
						aO = 100
						aP = base.I32_div_u_s(aM&aN, aO)
						ci = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(C)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(ci)
						cj = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aP*aO)&aN<<(uint(C)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(cj)
						h = d + 23
					} else {
						q = 1
						ck = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(q)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ck)
						aQ = f - B*1000000
						aR = 10000
						aS = base.I32_div_u_s(aQ, aR)
						cl = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<(uint(q)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cl)
						aT = aQ - aS*aR
						aU = 65535
						aV = 100
						aW = base.I32_div_u_s(aT&aU, aV)
						cm = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(q)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cm)
						cn = int32(*(*uint16)(unsafe.Add(a, uint32((aT-aW*aV)&aU<<(uint(q)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(cn)
						h = d + 24
					}
				} else {
					D = base.I32_div_u_s(f, int32(100000000))
					if uint32(f) <= 999999999 {
						co = D | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(co)
						aX = base.I32_rem_u_s(f, int32(100000000))
						aY = 1000000
						aZ = base.I32_div_u_s(aX, aY)
						r = 1
						cp = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<(uint(r)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cp)
						a0 = aX - aZ*aY
						a1 = 10000
						a2 = base.I32_div_u_s(a0, a1)
						cq = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<(uint(r)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cq)
						a3 = a0 - a2*a1
						a4 = 65535
						a5 = 100
						a6 = base.I32_div_u_s(a3&a4, a5)
						cr = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(r)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(cr)
						cs = int32(*(*uint16)(unsafe.Add(a, uint32((a3-a6*a5)&a4<<(uint(r)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(cs)
						h = d + 25
					} else {
						l = 1
						ct = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(l)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ct)
						a7 = f - D*100000000
						a8 = 1000000
						a9 = base.I32_div_u_s(a7, a8)
						cu = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<(uint(l)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cu)
						ba = a7 - a9*a8
						bb = 10000
						bc = base.I32_div_u_s(ba, bb)
						cv = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<(uint(l)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cv)
						bd = ba - bc*bb
						be = 65535
						bf = 100
						bg = base.I32_div_u_s(bd&be, bf)
						cw = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<(uint(l)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(cw)
						cx = int32(*(*uint16)(unsafe.Add(a, uint32((bd-bg*bf)&be<<(uint(l)%32))+uint32(_consts[61]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cx)
						h = d + 26
					}
				}
			}
			F = l1 - bu*bt
			i = h
		} else {
			F = l1
			i = b
		}
		bv = 100000000
		bw = base.I64_div_u_s(F, bv)
		n = 1
		cy = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bw)<<(uint(n)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cy)
		bh = base.I32_wrap_i64(F - bw*bv)
		bi = 1000000
		bj = base.I32_div_u_s(bh, bi)
		cz = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<(uint(n)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(cz)
		bk = bh - bj*bi
		bl = 10000
		bm = base.I32_div_u_s(bk, bl)
		cA = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<(uint(n)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cA)
		bn = bk - bm*bl
		bo = 65535
		bp = 100
		bq = base.I32_div_u_s(bn&bo, bp)
		cB = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(n)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(cB)
		cC = int32(*(*uint16)(unsafe.Add(a, uint32((bn-bq*bp)&bo<<(uint(n)%32))+uint32(_consts[61]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(cC)
		br = i + 10
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	bs = d + 16
	m.StepsLeft = j - 1
	E = Fn6707(m, l0, bs, br-bs, d+8)
	a = m.M
	j = m.StepsLeft
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = E
	} else {
	}
	m.G0 = d + 48
	m.StepsLeft = j
	return base.B2i32(E != 0)
}
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, i, d, v, p, l, j, e, w, f, q, x, n, k, y int32
	var r, o, z, A, B, C, D, s, g, h, t, E int32
	_ = C
	u = m.G0
	c = u - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(i)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if d != 0 {
		goto e
	}
	p = 0
f:
	l = p << 2
	j = d + l
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	e = j + l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(w) {
		n = d
		k = j
		goto a
	}
	f = d + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = f + l
	if uint32(q) < uint32(e) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	n = f
	k = q
a:
	y = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	if k != e {
		goto k
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn3776(m, c+8)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	p = int32(1) << (uint(32-v) % 32)
	goto f
g:
	n = 0
	k = j
	goto a
i:
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(x) < 2 {
		f = f + 4
		goto h
	}
	goto j
k:
	r = n
	o = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+20)) = uint8(z)
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+24))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, o, 8413402)
	b = m.M
	a = m.StepsLeft
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+20)) = uint8(D)
	s = 4
	g = o + s
	h = r + s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if uint32(e) <= uint32(g) {
		goto n
	}
	t = 4
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(E) < 2 {
		g = g + t
		h = h + t
		goto m
	}
n:
	if g != e {
		r = h
		o = g
		goto l
	}
	goto b
	goto b
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ah, I, e, J, ai, K, r, aj, ak, al, am, an, ao, ap, f int32
	var s, aq, c, L, N, ar, O, g, P, h, t, Q, i, u, j, v int32
	var as, w, at, k, R, au, S, av, l, x, T, y, z, U, V, A int32
	var aw, n, W, ax, X, ay, B, C, az, D, E, Y, Z, aa, aA, ab int32
	var F, G, d, aB, ac, H, aC, ad, aD, o, ae, af, ag, aE, p, aF int32
	var aG, aH int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn1061(m, 184)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto j
	}
	c = J
	L = e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = L | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if N == ar {
		goto m
	}
	ac = N
n:
	H = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	if H != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = aC + H<<3
		aD = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(ad-4))) = aD
		*(*int32)(unsafe.Add(a, uint32(ad-8))) = 0
		m.StepsLeft = b
		return 1
	}
	ag = 0
	aE = m.G0
	p = aE - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	m.StepsLeft = b - 1
	aF = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aF
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	m.StepsLeft = b
	return af
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(ah+q<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	goto l
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+112))
	K = 0
	r = 184
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+968))
	if am != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ai+832)
	a = m.M
	b = m.StepsLeft
	switch K {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if s == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = s
	L = aq
	goto k
f:
	goto s
b:
	s = 0
	goto f
c:
	if f != 0 {
		s = f
		goto f
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	ap = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	f = ap
	goto c
r:
	m.StepsLeft = b - 1
	ao = Fn1064(m, K, r)
	a = m.M
	b = m.StepsLeft
	f = ao
	goto c
q:
	m.StepsLeft = b - 1
	an = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	f = an
	goto c
t:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return 0
m:
	O = 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l1 + O
	if g == P {
		i = O
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		i = 1
		goto g
	}
	if 134217727 < uint32(h) {
		goto w
	}
	t = 1
	Q = h << 4
	i = h<<(uint(t)%32) | base.B2i32(7 < uint32(t<<(uint(0-base.I32_clz(Q-t))%32)-Q))
g:
	u = i << 3
	m.StepsLeft = b - 1
	j = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if g != P {
		goto x
	}
	if j != 0 {
		l = j
		x = g
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v&1 != 0 {
		goto y
	}
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(as)
	d = 0
a:
	if d == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = aB
	goto n
d:
	d = G
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	G = 1
	goto d
x:
	if j == 0 {
		goto z
	}
	B = j
	C = g
A:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az == 0 {
		goto B
	}
	D = C
	E = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aH
	Y = 8
	Z = D + Y
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Z) < uint32(aa+aA<<3) {
		D = Z
		E = E + Y
		goto C
	}
	ab = aa
D:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	F = B
	goto e
h:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		F = l
		goto e
	}
	y = x
	z = l
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(z))) = aG
	U = 8
	V = y + U
	if uint32(V) < uint32(x+T<<3) {
		y = V
		z = z + U
		goto E
	}
	F = l
	goto e
y:
	k = 0
	R = v & -2
	au = *(*int32)(unsafe.Add(a, uint32(R)+112))
	m.StepsLeft = b - 1
	S = Fn5610(m, au, k, u, k, R)
	a = m.M
	b = m.StepsLeft
	if S == k {
		G = k
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = S
	x = av
	goto h
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w&1 == 0 {
		at = 1
		*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(at)
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, w&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A&1 == 0 {
		goto F
	}
	n = 0
	W = A & -2
	ax = *(*int32)(unsafe.Add(a, uint32(W)+112))
	m.StepsLeft = b - 1
	X = Fn5610(m, ax, n, u, n, W)
	a = m.M
	b = m.StepsLeft
	if X == n {
		G = n
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = X
	C = ay
	goto A
F:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+73)) = uint8(aw)
	d = 0
	goto a
B:
	ab = C
	goto D
u:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ae != o+24 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto v
G:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ai, I, e, J, aj, K, r, ak, al, am, an, ao, ap, aq, f int32
	var s, ar, c, L, N, as, O, g, P, h, t, Q, i, u, j, v int32
	var at, w, au, k, R, av, S, aw, l, x, T, y, z, U, V, A int32
	var ax, n, W, ay, X, az, B, C, aA, D, E, Y, Z, aa, aB, ab int32
	var F, G, d, aC, ac, H, aD, ad, aE, ae, o, af, ag, ah, aF, p int32
	var aG int32
	var aH, aI int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto j
	}
	c = J
	L = e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = L | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if N == as {
		goto m
	}
	ac = N
n:
	H = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	if H != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = aD + H<<3
		aE = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(ad-4))) = aE
		ae = 1
		*(*int32)(unsafe.Add(a, uint32(ad-8))) = ae
		m.StepsLeft = b
		return ae
	}
	ah = 0
	aF = m.G0
	p = aF - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	m.StepsLeft = b - 1
	aG = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aG
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	m.StepsLeft = b
	return ag
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(a, uint32(ai+q<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = q - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	goto l
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+112))
	K = 0
	r = 152
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if an != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, aj+832)
	a = m.M
	b = m.StepsLeft
	switch K {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if s == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = s
	L = ar
	goto k
f:
	goto s
b:
	s = 0
	goto f
c:
	if f != 0 {
		s = f
		goto f
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	aq = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	f = aq
	goto c
r:
	m.StepsLeft = b - 1
	ap = Fn1064(m, K, r)
	a = m.M
	b = m.StepsLeft
	f = ap
	goto c
q:
	m.StepsLeft = b - 1
	ao = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	f = ao
	goto c
t:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return 0
m:
	O = 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l1 + O
	if g == P {
		i = O
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		i = 1
		goto g
	}
	if 134217727 < uint32(h) {
		goto w
	}
	t = 1
	Q = h << 4
	i = h<<(uint(t)%32) | base.B2i32(7 < uint32(t<<(uint(0-base.I32_clz(Q-t))%32)-Q))
g:
	u = i << 3
	m.StepsLeft = b - 1
	j = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if g != P {
		goto x
	}
	if j != 0 {
		l = j
		x = g
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v&1 != 0 {
		goto y
	}
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(at)
	d = 0
a:
	if d == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = aC
	goto n
d:
	d = G
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	G = 1
	goto d
x:
	if j == 0 {
		goto z
	}
	B = j
	C = g
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA == 0 {
		goto B
	}
	D = C
	E = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aI
	Y = 8
	Z = D + Y
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Z) < uint32(aa+aB<<3) {
		D = Z
		E = E + Y
		goto C
	}
	ab = aa
D:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	F = B
	goto e
h:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		F = l
		goto e
	}
	y = x
	z = l
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(z))) = aH
	U = 8
	V = y + U
	if uint32(V) < uint32(x+T<<3) {
		y = V
		z = z + U
		goto E
	}
	F = l
	goto e
y:
	k = 0
	R = v & -2
	av = *(*int32)(unsafe.Add(a, uint32(R)+112))
	m.StepsLeft = b - 1
	S = Fn5610(m, av, k, u, k, R)
	a = m.M
	b = m.StepsLeft
	if S == k {
		G = k
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = S
	x = aw
	goto h
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w&1 == 0 {
		au = 1
		*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(au)
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, w&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A&1 == 0 {
		goto F
	}
	n = 0
	W = A & -2
	ay = *(*int32)(unsafe.Add(a, uint32(W)+112))
	m.StepsLeft = b - 1
	X = Fn5610(m, ay, n, u, n, W)
	a = m.M
	b = m.StepsLeft
	if X == n {
		G = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = X
	C = az
	goto A
F:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+73)) = uint8(ax)
	d = 0
	goto a
B:
	ab = C
	goto D
u:
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af != o+24 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto v
G:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn7004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, k, l, ag, ah, y, ai, z, A, aj, ak, n, al, o, c int32
	var f, p, B, C, am, D, E, F, g, d, G, H, I, an, ao, J int32
	var K, ap, q, aq, ar, L, as, r, at, au, av, h, s, t, N, O int32
	var aw, P, Q, R, i, e, S, T, U, ax, ay, V, W, az, u, aA int32
	var aB, X, aC, v, aD, aE int32
	var aF, Y, Z, aa, aG, aH, w, aI, j, ab, ac, aJ, aK, ad, x, aL int64
	switch l4&255 - 3 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if l3&24 == 0 {
		goto k
	}
	if l3&16 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	if n == 25358736 {
		goto m
	}
	if n == 25454128 {
		goto n
	}
	if n != 25454104 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s&1 != 0 {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.I32_wrap_i64(ad)&1 != 0 {
		goto a
	}
	x = int64(uint64(ad)>>5)&134217727 | -541165879296
d:
	*(*int64)(unsafe.Add(a, uint32(l5))) = x
a:
	m.StepsLeft = b
	return 1
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aL = *(*int64)(unsafe.Add(a, uint32(aE+l3<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aL
	goto a
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	af = Fn6154(m, ae, l0, l3, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return af
k:
	k = int32(uint32(l3) >> 8)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	y = int32(uint32(ah)>>6) & 31
	if uint32(k) < uint32(y) {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	z = ai + (k-y)<<3
r:
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aF
	m.StepsLeft = b
	return 1
q:
	z = l + k<<3 + 16
	goto r
m:
	al = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = *(*int32)(unsafe.Add(a, uint32(al-4)))
	if o < 0 {
		goto s
	}
	Y = base.I64_extend_i32_u(o) | -541165879296
t:
	*(*int64)(unsafe.Add(a, uint32(l5))) = Y
	m.StepsLeft = b
	return 1
s:
	Y = base.I64_reinterpret_f64(base.F64_convert_i32_u(o))
	goto t
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f&1 != 0 {
		goto u
	}
	w = *(*int64)(unsafe.Add(a, uint32(c+16)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+1004))
	if av == f {
		goto v
	}
	if w&8 != 0 {
		goto b
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(c+40))))
	j = aI | -498216206336
c:
	*(*int64)(unsafe.Add(a, uint32(l5))) = j
b:
	goto a
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = int32(uint32(f) >> 1)
	Z = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(Z))>>5)) <= uint32(p) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		goto y
	}
z:
	D = B + p<<3
	E = D + 16
	aa = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aa&-4294967296 != -506806140928 {
		r = E
		goto e
	}
	F = base.I32_wrap_i64(aa)
	if uint32(F) < 15 {
		r = E
		goto e
	}
	if Z&16 == 0 {
		goto x
	}
	g = F - 14
	d = *(*int32)(unsafe.Add(a, uint32(c+32)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = 48
	if H&I == I {
		goto A
	}
	J = 1023
	K = int32(uint32(H)>>11) & J
	if K != J {
		q = K
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn1125(m, G)
	a = m.M
	b = m.StepsLeft
	q = ap
f:
	if uint32(q) <= uint32(g) {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	L = int32(uint32(ar)>>6) & 31
	if uint32(g) < uint32(L) {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = as + (g-L)<<3
e:
	aH = *(*int64)(unsafe.Add(a, uint32(r)))
	j = aH
	goto c
y:
	am = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(f)>>4)&268435452)))
	if int32(uint32(am)>>(uint(p)%32))&1 != 0 {
		goto b
	}
	goto z
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an-12)))
	q = ao
	goto f
B:
	aG = *(*int64)(unsafe.Add(a, uint32(d+g<<3+16)))
	j = aG
	goto c
v:
	if base.I32_wrap_i64(w)&1 != 0 {
		goto b
	}
	j = int64(uint64(w)>>5)&134217727 | -541165879296
	goto c
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = int32(uint32(s) >> 1)
	ab = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(ab))>>5)) <= uint32(t) {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+24)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto E
	}
F:
	P = N + t<<3
	Q = P + 16
	ac = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if ac&-4294967296 != -506806140928 {
		v = Q
		goto g
	}
	R = base.I32_wrap_i64(ac)
	if uint32(R) < 15 {
		v = Q
		goto g
	}
	if ab&16 == 0 {
		goto D
	}
	i = R - 14
	e = *(*int32)(unsafe.Add(a, uint32(h+32)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = 48
	if T&U == U {
		goto G
	}
	V = 1023
	W = int32(uint32(T)>>11) & V
	if W != V {
		u = W
		goto h
	}
	m.StepsLeft = b - 1
	az = Fn1125(m, S)
	a = m.M
	b = m.StepsLeft
	u = az
h:
	if uint32(u) <= uint32(i) {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	X = int32(uint32(aB)>>6) & 31
	if uint32(i) < uint32(X) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = aC + (i-X)<<3
g:
	aK = *(*int64)(unsafe.Add(a, uint32(v)))
	x = aK
	goto d
E:
	aw = *(*int32)(unsafe.Add(a, uint32(O+int32(uint32(s)>>4)&268435452)))
	if int32(uint32(aw)>>(uint(t)%32))&1 != 0 {
		goto a
	}
	goto F
G:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax-12)))
	u = ay
	goto h
H:
	aJ = *(*int64)(unsafe.Add(a, uint32(e+i<<3+16)))
	x = aJ
	goto d
}
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, d, e, f, k, l, J, K, u, L, v, w, n, o, N, O int32
	var x, P, y, Q, R, z, g, b, p, q, S, T, A, U, B, V int32
	var W, X, C, Y, Z, aa, ab, ac, D, ad, ae, r, af, s, ag, ah int32
	var t, ai, aj, h, i, j int32
	var ak, al, E, F, G, H int64
	I = m.G0
	d = I - 16
	m.G0 = d
	e = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak | -498216206336
	if l4&24 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	if l4&16 == 0 {
		goto f
	}
g:
	z = 8
	g = m.G0
	b = g + -64
	m.G0 = b
	if l4&z != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 25358736 {
		goto i
	}
	if r == 25454128 {
		goto j
	}
	if r != 25454104 {
		goto k
	}
	m.StepsLeft = c - 1
	ah = Fn5265(m, l2, l3, l5)
	a = m.M
	c = m.StepsLeft
	if ah != 0 {
		goto a
	}
c:
	t = 0
d:
	m.G0 = b - -64
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aj
	i = t
	j = ai
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	m.G0 = d + 16
	m.StepsLeft = c
	return i
e:
	k = int32(uint32(l4) >> 8)
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = int32(uint32(K)>>6) & 31
	if uint32(k) < uint32(u) {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = L + (k-u)<<3
m:
	al = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = al
	h = f
	i = 1
	j = e
	goto b
l:
	v = l + k<<3 + 16
	goto m
f:
	w = 1
	if l4&8 == 0 {
		h = f
		i = w
		j = e
		goto b
	}
	n = int32(uint32(l4) >> 8)
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = int32(uint32(O)>>6) & 31
	if uint32(n) < uint32(x) {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = P + (n-x)<<3
o:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		h = f
		i = w
		j = e
		goto b
	}
	goto g
n:
	y = o + n<<3 + 16
	goto o
h:
	p = int32(uint32(l4) >> 8)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = int32(uint32(T)>>6) & 31
	if uint32(p) < uint32(A) {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = U + (p-A)<<3
q:
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	E = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if E == 0 {
		goto r
	}
	F = E | -498216206336
s:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -28
	G = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	m.StepsLeft = c - 1
	Y = Fn5157(m, l0, g+-56, d+z, g+-48, l5, 3)
	a = m.M
	c = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	t = Y
	goto d
p:
	B = q + p<<3 + 16
	goto q
r:
	F = -523986010112
	goto s
a:
	t = 1
	goto d
i:
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = *(*int32)(unsafe.Add(a, uint32(af-4)))
	if s < 0 {
		goto t
	}
	H = base.I64_extend_i32_u(s) | -541165879296
u:
	*(*int64)(unsafe.Add(a, uint32(l5))) = H
	goto a
t:
	H = base.I64_reinterpret_f64(base.F64_convert_i32_u(s))
	goto u
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c - 1
	ag = Fn5259(m, l0, l2, l3, l5)
	a = m.M
	c = m.StepsLeft
	if ag != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7077(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, s, t, u, g, v, c, h, w, i, j, k, l, n int32
	var o, p, q, x, r int32
	if uint32(l0) < uint32(l1) {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == 0 {
		goto b
	}
	f = 1
	s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(f)))
	if s != f {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t == 1 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if g != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if v != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
b:
	r = e + 4
	if uint32(r) < uint32(l1) {
		e = r
		goto f
	}
	goto e
g:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+4)) = uint8(u)
	m.StepsLeft = a - 1
	Fn3820(m, d)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	goto j
k:
	c = d
	h = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+31))))
	switch w - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	q = h + 1
	x = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(q) < uint32(x) {
		c = c + 312
		h = q
		goto m
	}
	goto l
c:
	m.StepsLeft = a - 1
	Fn1062(m, p)
	b = m.M
	a = m.StepsLeft
	goto a
o:
	k = *(*int32)(unsafe.Add(b, uint32(c+84)))
	if k != 4 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(b, uint32(c - -64)))
	if l != c+76 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(b, uint32(c+44)))
	if n != c+56 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if o == 16 {
		goto a
	}
	p = o
	goto c
n:
	i = *(*int32)(unsafe.Add(b, uint32(c+176)))
	if i != c+192 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if j != c+48 {
		p = j
		goto c
	}
	goto a
v:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	goto w
p:
	m.StepsLeft = a - 1
	Fn1062(m, k)
	b = m.M
	a = m.StepsLeft
	goto q
r:
	m.StepsLeft = a - 1
	Fn1062(m, l)
	b = m.M
	a = m.StepsLeft
	goto s
t:
	m.StepsLeft = a - 1
	Fn1062(m, n)
	b = m.M
	a = m.StepsLeft
	goto u
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, c, y, U, d, V, n, e, g, h, W, z, A, o, p int32
	var B, C, q, r, s, t, u, i, D, E, v, w, F, f, X, Y int32
	var G, H, I, J, x, K, L, Z, j, aa, ab, k, N, ac, O, l int32
	var P, ad, Q int32
	var R int64
	_, _ = U, ab
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S == T {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	U = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(y)))
	d = c + 4
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = V - n
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) <= uint32(g) {
		goto g
	}
	h = e - g
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(W-g) < uint32(h) {
		goto h
	}
	H = e
	I = g
	J = n
i:
	x = H
	K = J
	L = I + h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	if x != 0 {
		goto k
	}
l:
	j = 1
	aa = 0
	ab = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if k == aa {
		l = j
		goto b
	}
	N = 1
	ac = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(N)))
	if ac != N {
		l = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if O != 1 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	l = j
b:
	P = 1
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(P)))
	if ad == P {
		goto o
	}
p:
	m.StepsLeft = b
	return l
e:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return 0
g:
	x = e
	K = n
	L = e
	goto j
h:
	z = 1
	if h != z {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 1 {
		v = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r == 0 {
		goto r
	}
	if 1073741823 < uint32(r) {
		goto s
	}
	s = 1
	t = r << (uint(s) % 32)
	u = q
	i = t | base.B2i32(t != s<<(uint(0-base.I32_clz(t-s))%32))
d:
	m.StepsLeft = b - 1
	D = Fn1064(m, u, i)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = 1
u:
	f = E
a:
	if f == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Y - G
	I = X
	J = G
	goto i
c:
	m.StepsLeft = b - 1
	w = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	f = 1
	goto a
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = A + h
	if base.B2i32(uint32(o) < uint32(A))|base.B2i32(1073741823 < uint32(o)) != 0 {
		E = 0
		goto u
	}
	p = 1
	B = p << (uint(0-base.I32_clz(o-p)) % 32)
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != p {
		u = C
		i = B
		goto d
	}
	v = B
	goto c
r:
	u = q
	i = 1
	goto d
s:
	f = 0
	goto a
t:
	f = 0
	goto a
w:
	f = 0
	goto a
x:
	base.MemoryCopy(m, w, int32(1), F)
	goto y
v:
	l = 0
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, Z, l0+K, x)
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != 1 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto p
z:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn7459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, p, q, r, d, s, t, j, e, k, u, v, w int32
	var f, x, y int32
	var l, n, o int64
	_, _ = r, w
	g = l0 + 88
	l = *(*int64)(unsafe.Add(a, uint32(g)))
	if l&-4294967296 != -523986010112 {
		h = base.I32_wrap_i64(l)
	} else {
		h = 0
	}
	if h == l1 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(l1) | -541165879296
		n = *(*int64)(unsafe.Add(a, uint32(l0+72)))
		if n&-4294967296 == -523986010112 {
		} else {
			c = base.I32_wrap_i64(n)
			if c == 0 {
			} else {
				i = l0 & -1048576
				p = *(*int32)(unsafe.Add(a, uint32(i)))
				if p == 0 {
					q = *(*int32)(unsafe.Add(a, uint32(i)+32))
					r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+48)), base.Ui32(int32(72440))))
				} else {
				}
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if d != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(d)))
					t = *(*int32)(unsafe.Add(a, uint32(s)+4))
					m.StepsLeft = b - 1
					m.T0[t].(func(*base.Module, int32))(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if j != c+16 {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(l0+72))) = 0
			}
		}
		o = *(*int64)(unsafe.Add(a, uint32(l0+80)))
		if o&-4294967296 == -523986010112 {
		} else {
			e = base.I32_wrap_i64(o)
			if e == 0 {
			} else {
				k = l0 & -1048576
				u = *(*int32)(unsafe.Add(a, uint32(k)))
				if u == 0 {
					v = *(*int32)(unsafe.Add(a, uint32(k)+32))
					w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(int32(175646))))
				} else {
				}
				f = *(*int32)(unsafe.Add(a, uint32(e)))
				if f != 0 {
					x = *(*int32)(unsafe.Add(a, uint32(f)))
					y = *(*int32)(unsafe.Add(a, uint32(x)+4))
					m.StepsLeft = b - 1
					m.T0[y].(func(*base.Module, int32))(m, f)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, H, c, g, q, r, I, s, J, K, L, t, N, O int32
	var h, u, P, Q, R, v, S, T, w, x, y, i, z, A, B, U int32
	var j, k, C, l, d, V, D, E, F, n, G int32
	var e int64
	_ = V
	f = 0
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto a
	}
	j = f
	k = f
	C = o
b:
	l = 7
	e = base.I64_extend_i32_s(j) * 100
	d = base.I32_wrap_i64(e)
	V = base.B2i32(base.I32_wrap_i64(int64(uint64(e)>>32)) != d>>31)
	if base.I32_wrap_i64(int64(uint64(e)>>32)) != d>>31 {
		goto c
	}
	D = 0
d:
	if j < 0 {
		goto e
	}
	E = D
f:
	if C != 0 {
		goto g
	}
	F = 7
h:
	if base.I32_wrap_i64(int64(uint64(e)>>32)) != d>>31 {
		goto i
	}
	n = d
j:
	if base.B2i32(n < 0)^base.B2i32(n+k < k) != 0 {
		goto k
	}
	G = F
l:
	m.StepsLeft = b
	return G
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = H
	g = f
	q = o
	r = p << 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == J {
		goto n
	}
	t = s
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(N+t<<2))) = I
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == P {
		goto p
	}
	v = u
q:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(S+v<<2))) = h
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T + 1
	w = 0
	x = h + g
	y = base.B2i32(h < w) ^ base.B2i32(x < g)
	if y != 0 {
		goto r
	}
	i = x
s:
	z = base.B2i32(y == 0) & q
	A = 8
	B = r - A
	if B != 0 {
		c = c + A
		g = i
		q = z
		r = B
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = U
	k = i
	C = z
	goto b
n:
	m.StepsLeft = b - 1
	K = Fn11123(m, l1, 1, 16)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		t = L
		goto o
	}
	m.StepsLeft = b
	return 5
p:
	m.StepsLeft = b - 1
	Q = Fn11123(m, l2, 1, 16)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		v = R
		goto q
	}
	m.StepsLeft = b
	return 5
r:
	i = w
	goto s
c:
	D = l
	goto d
e:
	E = l
	goto f
g:
	F = E
	goto h
i:
	n = 0
	goto j
k:
	G = l
	goto l
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, n, f, B, C, D, E, g, o, p, F, G, q, H, h int32
	var I, J, K, L, N, r, O, d, P, s, t, Q, R, u, i, v int32
	var S, w, T, U, V, W, e, x, y, j int32
	var k, z, l int64
	var X float64
	A = m.G0
	c = A - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25524944 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if L&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn5044(m, l0, 4021, 4023, c+4)
	a = m.M
	b = m.StepsLeft
	j = N
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
c:
	r = c + 4
	O = m.G0
	d = O - 32
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, s, 25355324)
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
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	o = c + 44
	if l1 != 0 {
		goto i
	}
	p = 8637704
j:
	m.StepsLeft = b - 1
	F = Fn7507(m, l0, 8517445, o, p, c+16)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		h = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	q = Fn7460(m, l0, o, G)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		h = g
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	H = Fn7508(m, l0, q, X, 0, l2)
	a = m.M
	b = m.StepsLeft
	h = H
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	j = h
	goto d
i:
	p = n
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, d+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto l
	}
m:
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
	t = base.I32_wrap_i64(z)
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto k
	}
	goto h
l:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	l = *(*int64)(unsafe.Add(a, uint32(S-8)))
	if 18446743528248705024 <= uint64(l) {
		goto n
	}
	w = 0
o:
	switch w {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto p
	case 6:
		goto q
	case 8:
		goto r
	case 10:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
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
	goto m
r:
	e = 8477382
	goto a
s:
	e = 8534366
	goto a
t:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
	goto a
u:
	e = 8411591
	goto a
w:
	e = 8479425
	goto a
v:
	e = 8493787
	goto a
p:
	e = 8480040
	goto a
q:
	e = 8529440
	goto a
n:
	w = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto o
}
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, q, e, b, f, r, s, g, t, u, v, w, x, y, z, A int32
	var B, C, D, E, h, i, j, k, l, n, F, G, H, o, I, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596375
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8595383
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e&64 != 0 {
		goto c
	}
	b = q
d:
	f = e & 1024
	if f != 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	g = s
f:
	switch g - 43 {
	case 0, 2:
		goto g
	default:
	}
	m.StepsLeft = c - 1
	I = Fn5971(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	p = I
h:
	m.StepsLeft = c
	return p
c:
	b = l2 + 8
	goto d
g:
	if d != 6 {
		goto b
	}
	if f == 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = D
	i = z
	j = B
	k = A
	l = C
	n = E
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(l0)+82)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(l0)+74)) = uint16(n)
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	G = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if H != 0 {
		p = 1
		goto h
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+86)) = uint8(o)
	m.StepsLeft = c
	return o
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = r
	goto f
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	h = x
	i = t
	j = v
	k = u
	l = w
	n = y
	goto j
}
func Fn7563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, k, w, x, y, z, l, A, B, d, n, f, C int32
	var D, E, F, o, G, H, p, I, J, K, L, N, O, P, h, q int32
	var e, g, i, Q, R, S, r, s, j int32
	_ = O
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	d = Fn10787(m, v, w, x, z<<11&14336, A, B, c+12)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 15 {
		goto b
	}
	h = n
c:
	if h == 7 {
		goto d
	}
	q = 5
e:
	if 0 < h {
		j = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(g) < uint32(d) {
		goto f
	}
	s = d
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
h:
	j = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) < uint32(d) {
		goto i
	}
	o = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	O = Fn10787(m, H, I, J, L<<11&14336, N, d, c+12)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = P
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	E = Fn11068(m, f, d-D, 256)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		j = 3
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = F
	goto j
d:
	q = 3
	goto e
f:
	i = d - g
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Q-g) < uint32(i) {
		goto k
	}
	r = g
l:
	s = r + i
	goto g
k:
	m.StepsLeft = b - 1
	R = Fn11068(m, e, i, 256)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = S
	goto l
}
func Fn7640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, D, s, t, E, k, u, F, g, h, G, l, H, I, J int32
	var K, L, N, O, P, Q, v, R, w, x, c, i, S, e, y, n int32
	var f, z, T, U, A, o, p, q, B, V, W, X, Y, Z int32
	var C, r int64
	j = 0
	m.StepsLeft = b - 1
	d = Fn1181(m, l0, 1, j, j)
	a = m.M
	b = m.StepsLeft
	if d == j {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = D - 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 2 <= uint32(t) {
		goto f
	}
	w = s
g:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x))) = r
	if uint64(r) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if c == 0 {
		goto b
	}
	i = 1
	S = *(*int32)(unsafe.Add(a, uint32(x-16)))
	e = int32(uint32(S) >> 21)
	y = *(*int32)(unsafe.Add(a, uint32(c)+188))
	n = d | i
	if y != n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = U + f
	if uint32(A) < uint32(e) {
		goto c
	}
	o = e + i
	p = A
i:
	if uint32(e) < uint32(f) {
		goto j
	}
	q = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	if uint32(o) < uint32(p) {
		goto l
	}
	B = o
m:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B - q
b:
	m.StepsLeft = b
	return d
f:
	E = m.G1
	k = 8
	u = t - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int64)(unsafe.Add(a, uint32(F+k)))
	if uint64(C) < 18446743571198377984 {
		goto a
	}
	g = base.I32_wrap_i64(C)
	h = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if H == 0 {
		goto a
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if J == 1 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, O, g, Q)
	a = m.M
	b = m.StepsLeft
a:
	v = u - 1
	if v != 0 {
		k = k + 8
		u = v
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = R - 16
	goto g
o:
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if L != N {
		goto a
	}
	goto p
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if V != 1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if W != 0 {
		goto d
	}
	if y != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(Y) < uint32(Z) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
d:
	goto b
h:
	z = e + i
	if uint32(z) < uint32(f) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = z
	p = T + f
	goto i
j:
	q = e
	goto k
l:
	B = p
	goto m
r:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	X = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn7843(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, f, k, v, l, w, x, n, y, o, z, d, ac, A, B, ad int32
	var h, ae, p, i, af, q, C, D, ag, E, F, ah, ai, aj, b, G int32
	var ak, H, j, g, al, I, J, am, K, L, an, N, O, P, r, Q int32
	var e, R, S, T, ao, s, U int32
	var t, V, W, X, Y, Z, u, aa int64
	ab = m.G0
	f = ab - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = base.B2i32(0 < k) & base.B2i32(t < 0)
	if v != 0 {
		goto f
	}
	l = k
g:
	w = l >> 31
	x = l ^ w - w
	V = t + base.I64_extend_i32_u(v)
	W = V >> 63
	X = V ^ W - W
	Y = 1000000000
	Z = X & 4294967295 * Y
	n = x + base.I32_wrap_i64(Z)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	u = 32
	y = base.I32_wrap_i64(int64(uint64(Z)>>(uint(u)%64))) + base.B2i32(uint32(n) < uint32(x))
	aa = int64(uint64(X)>>(uint(u)%64)) * Y
	o = y + base.I32_wrap_i64(aa)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	z = base.I32_wrap_i64(int64(uint64(aa)>>(uint(u)%64))) + base.B2i32(uint32(o) < uint32(y))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	if z != 0 {
		d = 3
		goto d
	}
	if o != 0 {
		d = 2
		goto d
	}
	d = base.B2i32(n != 0)
d:
	if 32769 <= uint32(d) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if 0 < uint32(ae) {
		goto i
	}
	m.StepsLeft = c - 1
	aj = Fn3396(m, l0, 42)
	a = m.M
	c = m.StepsLeft
	b = aj
a:
	if b != 0 {
		goto j
	}
k:
	Q = 0
l:
	e = Q
b:
	R = 0
	if base.B2i32(e == R)|base.B2i32(d == R) != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(S) <= uint32(d-1) {
		goto m
	}
	T = d << 2
	if T == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(S) < 3 {
		goto n
	}
	s = ao
o:
	if s != 0 {
		goto p
	}
	U = 4
q:
	base.MemoryCopy(m, U, f+4, T)
e:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
f:
	l = k - 1000000000
	goto g
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ac + A
	B = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 695, B)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ad - A
	e = B
	goto b
i:
	p = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	C = q + 24
	if !(uint32(C) <= uint32(af)) {
		m.StepsLeft = c - 1
		ai = Fn3395(m, l0, 1, 42, 16, p)
		a = m.M
		c = m.StepsLeft
		b = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = p | D
	ag = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	E = ag + D
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = E
	F = q + 8
	if E != 200 {
		b = F
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = p
	b = F
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if base.I32_wrap_i64(int64(uint64(t)>>63)) != 0 {
		goto r
	}
	G = 0
s:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(G))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if uint32(d) < 3 {
		Q = b
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b&-1048576)))
	j = (d<<2 + 7) & 524280
	if base.B2i32(H == 0)|base.B2i32(1024 < uint32(j)) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = I + j
	if uint32(al) < uint32(J) {
		goto t
	}
	N = I
	O = J
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	e = b
	goto b
r:
	G = 8
	goto s
c:
	m.StepsLeft = c - 1
	P = Fn3406(m, ak+996, j, base.B2i32(H != 0))
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(r))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	goto k
t:
	m.StepsLeft = c - 1
	am = Fn3680(m, g)
	a = m.M
	c = m.StepsLeft
	if am != 99 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = K + j
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(an) < uint32(L) {
		goto c
	}
	N = K
	O = L
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	e = b
	goto b
n:
	s = e + 8
	goto o
p:
	U = s
	goto q
}
func Fn7844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, B, C, g, h, i, d int64
	var D, b, E, F, j, k, l, G, n, o, p, q, H, r, s, e int32
	var I, t, u, J, K, v, w, f, x, c, L, y int32
	z = int64(*(*int32)(unsafe.Add(a, uint32(l1)+24)))
	A = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	B = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	C = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = base.I32_rem_s(b, int32(100))
	if F != 0 {
		j = 3
	} else {
		j = 15
	}
	if j&b != 0 {
		k = 25534656
	} else {
		k = 25534708
	}
	l = 4
	G = *(*int32)(unsafe.Add(a, uint32(E<<2+k-l)))
	n = b - 1601
	o = 400
	p = base.I32_div_s(n, o)
	q = b - 1901
	H = base.I32_div_s(q, int32(-100))
	r = b - 1969
	s = base.I32_div_s(r, l)
	e = 31
	I = base.I32_rem_s(q, int32(100))
	g = z + (A*60000 + B*3600000 + C*1000) + base.I64_extend_i32_s(D+(b*365+G+p+H+s)+(n-p*o)>>(uint(e)%32)+int32(uint32(I)>>(uint(e)%32))+(r-s<<2)>>(uint(e)%32)-719051)*86400000
	h = 1000
	i = base.I64_div_s(g, h)
	d = g - i*h
	t = base.I32_wrap_i64(d)
	if d < 0 {
		u = t + 1000
	} else {
		u = t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = J + K*1000
	w = 0
	if w < v {
		f = v
	} else {
		f = w
	}
	if 999999 <= f {
		x = 999999
	} else {
		x = f
	}
	c = u*1000000 + x
	L = base.B2i32(999999999 < uint32(c))
	if 999999999 < uint32(c) {
		y = c - 1000000000
	} else {
		y = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) + (d>>63 + i)
	return
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, l, z, A, B, f, C, n, D, o, E, F, g, G, H int32
	var I, J, K, p, L, d, N, q, r, O, P, s, h, t, Q, u int32
	var R, S, T, U, e, v, w, i int32
	var j, x, k int64
	y = m.G0
	c = y - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(j)
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 25536272 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if J&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn5044(m, l0, 4227, 4237, c+8)
	a = m.M
	b = m.StepsLeft
	i = K
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
c:
	p = c + 8
	L = m.G0
	d = L - 32
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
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
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	C = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	n = Fn6851(m, l0, 25524992, 8637760, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if n == f {
		g = f
		goto e
	}
	o = c + 44
	m.StepsLeft = b - 1
	E = Fn7471(m, l0, o, c+8)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		g = f
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn7472(m, l0, o, l2+8, 0, l2)
	a = m.M
	b = m.StepsLeft
	g = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	i = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto j
	}
k:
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
g:
	r = base.I32_wrap_i64(x)
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	k = *(*int64)(unsafe.Add(a, uint32(Q-8)))
	if 18446743528248705024 <= uint64(k) {
		goto l
	}
	u = 0
m:
	switch u {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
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
	goto k
p:
	e = 8477382
	goto a
q:
	e = 8534366
	goto a
r:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto a
s:
	e = 8411591
	goto a
u:
	e = 8479425
	goto a
t:
	e = 8493787
	goto a
n:
	e = 8480040
	goto a
o:
	e = 8529440
	goto a
l:
	u = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto m
}
func Fn7977(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, o, p, e, d int64
	var f, b, q, i, j, r, k, s, t, l, n, u, g, v, w, x int32
	var y, z, A, B, C, D int32
	h = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(q-8)))
	o = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25524824
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	p = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	k = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -24 | k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		l = s
	} else {
		l = 8637704
	}
	m.StepsLeft = c - 1
	n = Fn7953(m, l0, l, 8637704, f+-48)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		e = -515396075520
		u = *(*int32)(unsafe.Add(a, uint32(b)+16))
		g = base.I32_wrap_i64(o)
		if u != g>>12 {
			d = e
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if v != int32(uint32(g)>>8)&15 {
				d = e
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(b)+24))
				if w != g&255 {
					d = e
				} else {
					x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					d = base.I64_extend_i32_u(base.B2i32(x == y)) | -515396075520
				}
			}
		}
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(z-16))) = d
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = b - -64
	m.StepsLeft = c
	return n
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, h, i, d, b, j, e, k, l, n, o int32
	c = l2
	switch l1 - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto b
	case 6:
		goto c
	case 7:
		goto a
	case 8:
		goto d
	case 9:
		goto e
	case 10:
		goto f
	default:
	}
	d = 255
	b = c & d
	if b == d {
		goto g
	}
	if b == 0 {
		goto a
	}
	e = c & 255
	if uint32(e) <= 3 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	if uint32(e) <= 6 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 11
	n = *(*int32)(unsafe.Add(a, uint32((0-b)<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967304
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	return
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967307
	i = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967306
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967305
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967303
	f = 254
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967307
	j = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	k = *(*int32)(unsafe.Add(a, uint32((3-b)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 10
	l = *(*int32)(unsafe.Add(a, uint32((6-b)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	return
}
func Fn8099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, i, H, I, J, K, s, l, t, f, L, g, j, u, v int32
	var w, N, O, n, P, k, Q, R, S, x, h, T, U, V, W, X int32
	var Y, d, Z, y, z, aa, ab, A, o, B, ac, C, ad, ae, af, ag int32
	var e, D, E, p int32
	var q, ah, ai, F, r int64
	G = m.G0
	c = G - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	i = base.I32_wrap_i64(q)
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 25540488 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if W&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn5044(m, l0, 4400, 4414, c)
	a = m.M
	b = m.StepsLeft
	p = X
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
e:
	Y = m.G0
	d = Y - 32
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Z - 16
	F = *(*int64)(unsafe.Add(a, uint32(y)))
	if F&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, y, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 32
	p = 0
	goto f
h:
	ah = *(*int64)(unsafe.Add(a, uint32(i+32)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	s = 16
	l = *(*int32)(unsafe.Add(a, uint32(i+s)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l & 255
	t = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l >> (uint(t) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(l)>>8) & 15
	f = c + t
	L = m.G0
	g = L - s
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(j+271820) < 547580 {
		goto b
	}
	if j < 0 {
		goto k
	}
	if j != 275760 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v == 9 {
		goto l
	}
	w = base.B2i32(v < 10)
m:
	if w != 0 {
		goto b
	}
c:
	x = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, x)
	a = m.M
	b = m.StepsLeft
	h = x
g:
	m.G0 = g + 16
	if h != 0 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	p = base.B2i32(h != 0)
	goto f
b:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	P = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	k = Fn6851(m, l0, 25536320, 8637760, g)
	a = m.M
	b = m.StepsLeft
	if k == n {
		h = n
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = base.I64_extend_i32_u(Q|(R<<8|S<<12)) | -541165879296
	ai = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(k+24))) = ai
	h = k
	goto g
l:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 14 <= O {
		goto c
	}
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if N <= 18 {
		goto c
	}
	goto b
k:
	if j != -271821 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 4 {
		goto p
	}
	w = base.B2i32(3 < u)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	B = Fn5683(m, l0, z, d+28)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	if D == E {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	z = base.I32_wrap_i64(F)
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(A == 25515568)|base.B2i32(A == 25515592) != 0 {
		goto q
	}
	goto j
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(ac-8)))
	if 18446743528248705024 <= uint64(r) {
		goto t
	}
	C = 0
u:
	switch C {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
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
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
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
	C = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto u
}
func Fn8152(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, o, p, e, d int64
	var f, b, q, i, j, r, k, s, t, l, n, u, g, v, w, x int32
	var y, z, A, B, C, D int32
	h = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(q-8)))
	o = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25524824
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	p = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	k = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 25536136
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -24 | k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		l = s
	} else {
		l = 8637704
	}
	m.StepsLeft = c - 1
	n = Fn8147(m, l0, l, 8637704, f+-48)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		e = -515396075520
		u = *(*int32)(unsafe.Add(a, uint32(b)+16))
		g = base.I32_wrap_i64(o)
		if u != g>>12 {
			d = e
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if v != int32(uint32(g)>>8)&15 {
				d = e
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(b)+24))
				if w != g&255 {
					d = e
				} else {
					x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					d = base.I64_extend_i32_u(base.B2i32(x == y)) | -515396075520
				}
			}
		}
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(z-16))) = d
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = b - -64
	m.StepsLeft = c
	return n
}
func Fn8221(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, o, p, e, d int64
	var f, b, q, i, j, r, k, s, t, l, n, u, g, v, w, x int32
	var y, z, A, B, C, D int32
	h = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(q-8)))
	o = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25524824
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	p = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	k = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -24 | k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		l = s
	} else {
		l = 8637704
	}
	m.StepsLeft = c - 1
	n = Fn8205(m, l0, l, 8637704, f+-48)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		e = -515396075520
		u = *(*int32)(unsafe.Add(a, uint32(b)+16))
		g = base.I32_wrap_i64(o)
		if u != g>>12 {
			d = e
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if v != int32(uint32(g)>>8)&15 {
				d = e
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(b)+24))
				if w != g&255 {
					d = e
				} else {
					x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					d = base.I64_extend_i32_u(base.B2i32(x == y)) | -515396075520
				}
			}
		}
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(z-16))) = d
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = b - -64
	m.StepsLeft = c
	return n
}
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, ad, b, ae, g, af, ag, c, u, v, k, w, i, l, ah, n int32
	var x, o, y, z, A, B, C, D, E, F, p, ai, aj, G, H, ak int32
	var al, am, I, an, ao int32
	var j, ap, aq, ar, J, as, K, L, N, q, O, P, h, r, Q, R int64
	var S, s, e, T, f, U, V, W, X, Y, Z, aa, ab, at, ac int64
	var au float64
	t = 0
	j = 0
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	ap = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	au = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	ar = *(*int64)(unsafe.Add(a, uint32(g+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	J = base.I64_trunc_sat_f64_s(au)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = d - 1
	ag = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	d = m.StepsLeft
	if ag != 0 {
		goto b
	}
	I = t
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = b + 128
	m.StepsLeft = d
	return I
b:
	c = b + 8
	u = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	q = K - N*L
	v = base.I32_wrap_i64(q)
	if q < 0 {
		goto d
	}
	k = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = w + k
	if base.B2i32(k < 0) == base.B2i32(i < w) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	am = Fn7781(m, l0, b+88, c, al-16)
	a = m.M
	d = m.StepsLeft
	I = am
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = v + 1000000000
	goto e
f:
	O = q>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(u)))
	h = P + O
	l = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if l != 0 {
		goto a
	}
	S = h
	n = i
i:
	x = 1000000
	o = base.I32_div_s(n, x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	y = n - o*x
	z = 1000
	A = base.I32_div_s(y, z)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y - A*z
	s = 1000
	e = base.I64_extend_i32_s(o) + S*s
	T = base.I64_div_s(e, s)
	f = 63
	U = 60
	V = base.I64_rem_s((e-T*s)>>(uint(f)%64)+T, U)
	B = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(f)%64))&B + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(e, W)
	Y = base.I64_rem_s((e-X*W)>>(uint(f)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(f)%64))&B + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(e, Z)
	ab = base.I64_rem_s((e-aa*Z)>>(uint(f)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(f)%64))&24 + base.I32_wrap_i64(ab)
	at = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	C = 3
	D = base.I32_wrap_i64(at)<<2 | C
	E = 146097
	F = base.I32_div_u_s(D, E)
	ac = base.I64_extend_i32_u(D-F*E|C) * 2939745
	p = base.I32_wrap_i64(ac)
	ai = base.B2i32(3598247879 < uint32(p))
	*(*int32)(unsafe.Add(a, uint32(c))) = F*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ai - 1468000
	aj = base.I32_div_u_s(p, int32(11758980))
	G = aj*2141 + 132377
	if 3598247879 < uint32(p) {
		goto j
	}
	H = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(G)>>16) + H
	ak = base.I32_div_u_s(G&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak + 1
	goto g
h:
	r = h + 1
	ah = base.B2i32(r < h)
	if l|ah != 0 {
		goto a
	}
	if r < h {
		goto l
	}
	Q = r
m:
	if l != 0 {
		goto n
	}
	R = Q
o:
	S = R
	n = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	H = -11
	goto k
}
func Fn8379(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, as, b, at, h, au, av, d, D, E, s, F, n, t, aw, u int32
	var G, v, H, I, J, K, L, N, O, P, w, ax, ay, Q, R, az int32
	var S, aA, o, aB, e, i, aC, aD, aE, T, U, aF, x, p, V, W int32
	var aG, aH, aI, aJ, X, y, aK, j, k, Y, aL, aM int32
	var q, aN, aO, aP, Z, aQ, aa, ab, ac, z, ad, ae, l, A, af, ag int64
	var ah, B, f, ai, g, aj, ak, al, am, an, ao, ap, aq, aR, ar, aS int64
	var r int64
	var aT float64
	C = 0
	q = 0
	as = m.G0
	b = as - 128
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(at-8)))
	aN = int64(*(*int8)(unsafe.Add(a, uint32(h+40))))
	aT = *(*float64)(unsafe.Add(a, uint32(h+16)))
	aO = *(*int64)(unsafe.Add(a, uint32(h+32)))
	aP = *(*int64)(unsafe.Add(a, uint32(h+24)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	Z = base.I64_trunc_sat_f64_s(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	m.StepsLeft = c - 1
	av = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto e
	}
	Y = C
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = b + 128
	m.StepsLeft = c
	return Y
e:
	d = b + 8
	D = b + 112
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ab = 1000000000
	ac = base.I64_div_s(aa, ab)
	z = aa - ac*ab
	E = base.I32_wrap_i64(z)
	if z < 0 {
		goto g
	}
	s = E
h:
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = F + s
	if base.B2i32(s < 0) == base.B2i32(n < F) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = b + 88
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = aA - 16
	aB = m.G0
	e = aB - 48
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(i-5) < 11 {
		goto c
	}
	switch i {
	case 0:
		goto k
	case 1, 3:
		goto c
	case 2, 4:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = E + 1000000000
	goto h
i:
	ad = z>>63 + ac
	ae = *(*int64)(unsafe.Add(a, uint32(D)))
	l = ae + ad
	t = base.B2i32(ad < 0) ^ base.B2i32(l < ae)
	if 1000000000 <= n {
		goto m
	}
	if t != 0 {
		goto d
	}
	ah = l
	u = n
n:
	G = 1000000
	v = base.I32_div_s(u, G)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	H = u - v*G
	I = 1000
	J = base.I32_div_s(H, I)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H - J*I
	B = 1000
	f = base.I64_extend_i32_s(v) + ah*B
	ai = base.I64_div_s(f, B)
	g = 63
	aj = 60
	ak = base.I64_rem_s((f-ai*B)>>(uint(g)%64)+ai, aj)
	K = 60
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(ak>>(uint(g)%64))&K + base.I32_wrap_i64(ak)
	al = 60000
	am = base.I64_div_s(f, al)
	an = base.I64_rem_s((f-am*al)>>(uint(g)%64)+am, aj)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_wrap_i64(an>>(uint(g)%64))&K + base.I32_wrap_i64(an)
	ao = 3600000
	ap = base.I64_div_s(f, ao)
	aq = base.I64_rem_s((f-ap*ao)>>(uint(g)%64)+ap, int64(24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(aq>>(uint(g)%64))&24 + base.I32_wrap_i64(aq)
	aR = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	L = 3
	N = base.I32_wrap_i64(aR)<<2 | L
	O = 146097
	P = base.I32_div_u_s(N, O)
	ar = base.I64_extend_i32_u(N-P*O|L) * 2939745
	w = base.I32_wrap_i64(ar)
	ax = base.B2i32(3598247879 < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(d))) = P*100 + base.I32_wrap_i64(int64(uint64(ar)>>32)) + ax - 1468000
	ay = base.I32_div_u_s(w, int32(11758980))
	Q = ay*2141 + 132377
	if 3598247879 < uint32(w) {
		goto o
	}
	R = 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(Q)>>16) + R
	az = base.I32_div_u_s(Q&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	goto j
m:
	A = l + 1
	aw = base.B2i32(A < l)
	if t|aw != 0 {
		goto d
	}
	if A < l {
		goto q
	}
	af = A
r:
	if t != 0 {
		goto s
	}
	ag = af
t:
	ah = ag
	u = n - 1000000000
	goto n
q:
	af = 0
	goto r
s:
	ag = 1
	goto t
o:
	R = -11
	goto p
u:
	Y = k
	goto f
a:
	m.G0 = e + 48
	goto u
c:
	aC = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(i)<<2)+uint32(_consts[80])))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(aC)+4)))
	if aS<<32 == 4294967296 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE < 1873 {
		goto w
	}
	T = 13
x:
	if i == 13 {
		goto y
	}
	U = i
z:
	aF = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(U)<<2)+uint32(_consts[81])))
	m.StepsLeft = c - 1
	x = Fn352(m, aF)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	V = p >> 31
	if 300001 <= uint32(p^V-V) {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	m.StepsLeft = c - 1
	Fn362(m, e+16, p, aH, aI, x)
	a = m.M
	c = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aJ == 0 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	aK = Fn359(m, y)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aK) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, y)
	a = m.M
	c = m.StepsLeft
	j = 1
b:
	if x == 0 {
		k = j
		goto a
	}
	m.StepsLeft = c - 1
	Fn353(m, x)
	a = m.M
	c = m.StepsLeft
	k = j
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	k = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	k = 1
	goto a
v:
	m.StepsLeft = c - 1
	aD = Fn7783(m, l0, S, d, o)
	a = m.M
	c = m.StepsLeft
	k = aD
	goto a
w:
	T = 7
	goto x
y:
	U = T
	goto z
A:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	W = 0
	m.StepsLeft = c - 1
	aG = Fn1788(m, e+16, base.F64_convert_i32_s(p), W)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	c = m.StepsLeft
	j = W
	goto b
B:
	X = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, X)
	a = m.M
	c = m.StepsLeft
	j = X
	goto b
C:
	j = 0
	goto b
}
func Fn8381(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ap, b, aq, i, ar, as, e, C, D, q, E, l, r, at, s int32
	var F, t, G, H, I, J, K, L, N, O, u, au, av, P, Q, aw int32
	var ax, R, ay, f, az, d, v, n, S, T, aA, aB, aC, aD, U, w int32
	var aE, j, x, V, aF, aG int32
	var o, aH, aI, aJ, W, aK, X, Y, Z, y, aa, ab, k, z, ac, ad int64
	var ae, A, g, af, h, ag, ah, ai, aj, ak, al, am, an, aL, ao, aM int64
	var p int64
	var aN float64
	B = 0
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(aq-8)))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aN = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aI = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	W = base.I64_trunc_sat_f64_s(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	m.StepsLeft = c - 1
	as = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto e
	}
	V = B
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 128
	m.StepsLeft = c
	return V
e:
	e = b + 8
	C = b + 112
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = 1000000000
	Z = base.I64_div_s(X, Y)
	y = X - Z*Y
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = ax - 16
	ay = m.G0
	f = ay - 48
	m.G0 = f
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch az {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	aa = y>>63 + Z
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ab + aa
	r = base.B2i32(aa < 0) ^ base.B2i32(k < ab)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ae = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ae*A
	af = base.I64_div_s(g, A)
	h = 63
	ag = 60
	ah = base.I64_rem_s((g-af*A)>>(uint(h)%64)+af, ag)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(ah>>(uint(h)%64))&J + base.I32_wrap_i64(ah)
	ai = 60000
	aj = base.I64_div_s(g, ai)
	ak = base.I64_rem_s((g-aj*ai)>>(uint(h)%64)+aj, ag)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 3600000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(an>>(uint(h)%64))&24 + base.I32_wrap_i64(an)
	aL = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aL)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ao = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ao)
	au = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(e))) = O*100 + base.I32_wrap_i64(int64(uint64(ao)>>32)) + au - 1468000
	av = base.I32_div_u_s(u, int32(11758980))
	P = av*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(P)>>16) + Q
	aw = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw + 1
	goto j
z:
	z = k + 1
	at = base.B2i32(z < k)
	if r|at != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	ac = z
E:
	if r != 0 {
		goto F
	}
	ad = ac
G:
	ae = ad
	s = l - 1000000000
	goto A
D:
	ac = 0
	goto E
F:
	ad = 1
	goto G
B:
	Q = -11
	goto C
H:
	V = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	S = n >> 31
	if 300001 <= uint32(n^S-S) {
		goto I
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aB, aC, v)
	a = m.M
	c = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aD == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aE = Fn360(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aE) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(R))) = aM | -541165879296
	x = 1
	goto b
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	T = 0
	m.StepsLeft = c - 1
	aA = Fn1788(m, f+16, base.F64_convert_i32_s(n), T)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = T
	goto c
J:
	U = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, U)
	a = m.M
	c = m.StepsLeft
	j = U
	goto c
K:
	j = 0
	goto c
}
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ap, b, aq, i, ar, as, e, C, D, q, E, l, r, at, s int32
	var F, t, G, H, I, J, K, L, N, O, u, au, av, P, Q, aw int32
	var ax, R, ay, f, az, d, v, n, S, T, aA, aB, aC, aD, U, w int32
	var aE, j, x, V, aF, aG int32
	var o, aH, aI, aJ, W, aK, X, Y, Z, y, aa, ab, k, z, ac, ad int64
	var ae, A, g, af, h, ag, ah, ai, aj, ak, al, am, an, aL, ao, aM int64
	var p int64
	var aN float64
	B = 0
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(aq-8)))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aN = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aI = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	W = base.I64_trunc_sat_f64_s(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	m.StepsLeft = c - 1
	as = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto e
	}
	V = B
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 128
	m.StepsLeft = c
	return V
e:
	e = b + 8
	C = b + 112
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = 1000000000
	Z = base.I64_div_s(X, Y)
	y = X - Z*Y
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = ax - 16
	ay = m.G0
	f = ay - 48
	m.G0 = f
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch az {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	aa = y>>63 + Z
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ab + aa
	r = base.B2i32(aa < 0) ^ base.B2i32(k < ab)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ae = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ae*A
	af = base.I64_div_s(g, A)
	h = 63
	ag = 60
	ah = base.I64_rem_s((g-af*A)>>(uint(h)%64)+af, ag)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(ah>>(uint(h)%64))&J + base.I32_wrap_i64(ah)
	ai = 60000
	aj = base.I64_div_s(g, ai)
	ak = base.I64_rem_s((g-aj*ai)>>(uint(h)%64)+aj, ag)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 3600000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(an>>(uint(h)%64))&24 + base.I32_wrap_i64(an)
	aL = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aL)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ao = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ao)
	au = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(e))) = O*100 + base.I32_wrap_i64(int64(uint64(ao)>>32)) + au - 1468000
	av = base.I32_div_u_s(u, int32(11758980))
	P = av*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(P)>>16) + Q
	aw = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw + 1
	goto j
z:
	z = k + 1
	at = base.B2i32(z < k)
	if r|at != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	ac = z
E:
	if r != 0 {
		goto F
	}
	ad = ac
G:
	ae = ad
	s = l - 1000000000
	goto A
D:
	ac = 0
	goto E
F:
	ad = 1
	goto G
B:
	Q = -11
	goto C
H:
	V = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	S = n >> 31
	if 300001 <= uint32(n^S-S) {
		goto I
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aB, aC, v)
	a = m.M
	c = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aD == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aE = Fn365(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aE) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	*(*int64)(unsafe.Add(a, uint32(R))) = aM | -541165879296
	x = 1
	goto b
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	T = 0
	m.StepsLeft = c - 1
	aA = Fn1788(m, f+16, base.F64_convert_i32_s(n), T)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = T
	goto c
J:
	U = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, U)
	a = m.M
	c = m.StepsLeft
	j = U
	goto c
K:
	j = 0
	goto c
}
func Fn8385(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, ad, b, ae, g, af, ag, c, u, v, k, w, i, l, ah, n int32
	var x, o, y, z, A, B, C, D, E, F, p, ai, aj, G, H, ak int32
	var al, am, I, an, ao int32
	var j, ap, aq, ar, J, as, K, L, N, q, O, P, h, r, Q, R int64
	var S, s, e, T, f, U, V, W, X, Y, Z, aa, ab, at, ac int64
	var au float64
	t = 0
	j = 0
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	ap = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	au = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	ar = *(*int64)(unsafe.Add(a, uint32(g+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	J = base.I64_trunc_sat_f64_s(au)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = d - 1
	ag = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	d = m.StepsLeft
	if ag != 0 {
		goto b
	}
	I = t
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = b + 128
	m.StepsLeft = d
	return I
b:
	c = b + 8
	u = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	q = K - N*L
	v = base.I32_wrap_i64(q)
	if q < 0 {
		goto d
	}
	k = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = w + k
	if base.B2i32(k < 0) == base.B2i32(i < w) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	am = Fn7785(m, l0, b+88, c, al-16)
	a = m.M
	d = m.StepsLeft
	I = am
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = v + 1000000000
	goto e
f:
	O = q>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(u)))
	h = P + O
	l = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if l != 0 {
		goto a
	}
	S = h
	n = i
i:
	x = 1000000
	o = base.I32_div_s(n, x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	y = n - o*x
	z = 1000
	A = base.I32_div_s(y, z)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y - A*z
	s = 1000
	e = base.I64_extend_i32_s(o) + S*s
	T = base.I64_div_s(e, s)
	f = 63
	U = 60
	V = base.I64_rem_s((e-T*s)>>(uint(f)%64)+T, U)
	B = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(f)%64))&B + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(e, W)
	Y = base.I64_rem_s((e-X*W)>>(uint(f)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(f)%64))&B + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(e, Z)
	ab = base.I64_rem_s((e-aa*Z)>>(uint(f)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(f)%64))&24 + base.I32_wrap_i64(ab)
	at = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	C = 3
	D = base.I32_wrap_i64(at)<<2 | C
	E = 146097
	F = base.I32_div_u_s(D, E)
	ac = base.I64_extend_i32_u(D-F*E|C) * 2939745
	p = base.I32_wrap_i64(ac)
	ai = base.B2i32(3598247879 < uint32(p))
	*(*int32)(unsafe.Add(a, uint32(c))) = F*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ai - 1468000
	aj = base.I32_div_u_s(p, int32(11758980))
	G = aj*2141 + 132377
	if 3598247879 < uint32(p) {
		goto j
	}
	H = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(G)>>16) + H
	ak = base.I32_div_u_s(G&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak + 1
	goto g
h:
	r = h + 1
	ah = base.B2i32(r < h)
	if l|ah != 0 {
		goto a
	}
	if r < h {
		goto l
	}
	Q = r
m:
	if l != 0 {
		goto n
	}
	R = Q
o:
	S = R
	n = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	H = -11
	goto k
}
func Fn8387(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ap, b, aq, i, ar, as, e, C, D, q, E, l, r, at, s int32
	var F, t, G, H, I, J, K, L, N, O, u, au, av, P, Q, aw int32
	var ax, R, ay, f, az, d, v, n, S, T, aA, aB, aC, aD, U, w int32
	var aE, j, x, V, aF, aG int32
	var o, aH, aI, aJ, W, aK, X, Y, Z, y, aa, ab, k, z, ac, ad int64
	var ae, A, g, af, h, ag, ah, ai, aj, ak, al, am, an, aL, ao, aM int64
	var p int64
	var aN float64
	B = 0
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(aq-8)))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aN = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aI = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	W = base.I64_trunc_sat_f64_s(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	m.StepsLeft = c - 1
	as = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto e
	}
	V = B
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 128
	m.StepsLeft = c
	return V
e:
	e = b + 8
	C = b + 112
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = 1000000000
	Z = base.I64_div_s(X, Y)
	y = X - Z*Y
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = ax - 16
	ay = m.G0
	f = ay - 48
	m.G0 = f
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch az {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	aa = y>>63 + Z
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ab + aa
	r = base.B2i32(aa < 0) ^ base.B2i32(k < ab)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ae = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ae*A
	af = base.I64_div_s(g, A)
	h = 63
	ag = 60
	ah = base.I64_rem_s((g-af*A)>>(uint(h)%64)+af, ag)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(ah>>(uint(h)%64))&J + base.I32_wrap_i64(ah)
	ai = 60000
	aj = base.I64_div_s(g, ai)
	ak = base.I64_rem_s((g-aj*ai)>>(uint(h)%64)+aj, ag)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 3600000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(an>>(uint(h)%64))&24 + base.I32_wrap_i64(an)
	aL = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aL)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ao = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ao)
	au = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(e))) = O*100 + base.I32_wrap_i64(int64(uint64(ao)>>32)) + au - 1468000
	av = base.I32_div_u_s(u, int32(11758980))
	P = av*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(P)>>16) + Q
	aw = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw + 1
	goto j
z:
	z = k + 1
	at = base.B2i32(z < k)
	if r|at != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	ac = z
E:
	if r != 0 {
		goto F
	}
	ad = ac
G:
	ae = ad
	s = l - 1000000000
	goto A
D:
	ac = 0
	goto E
F:
	ad = 1
	goto G
B:
	Q = -11
	goto C
H:
	V = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	S = n >> 31
	if 300001 <= uint32(n^S-S) {
		goto I
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aB, aC, v)
	a = m.M
	c = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aD == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aE = Fn354(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aE) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	*(*int64)(unsafe.Add(a, uint32(R))) = aM | -541165879296
	x = 1
	goto b
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	T = 0
	m.StepsLeft = c - 1
	aA = Fn1788(m, f+16, base.F64_convert_i32_s(n), T)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = T
	goto c
J:
	U = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, U)
	a = m.M
	c = m.StepsLeft
	j = U
	goto c
K:
	j = 0
	goto c
}
func Fn8403(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, ad, b, ae, g, af, ag, c, u, v, k, w, i, l, ah, n int32
	var x, o, y, z, A, B, C, D, E, F, p, ai, aj, G, H, ak int32
	var al, am, I, an, ao int32
	var j, ap, aq, ar, J, as, K, L, N, q, O, P, h, r, Q, R int64
	var S, s, e, T, f, U, V, W, X, Y, Z, aa, ab, at, ac int64
	var au float64
	t = 0
	j = 0
	ad = m.G0
	b = ad - 128
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	ap = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	au = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aq = *(*int64)(unsafe.Add(a, uint32(g+32)))
	ar = *(*int64)(unsafe.Add(a, uint32(g+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	J = base.I64_trunc_sat_f64_s(au)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	m.StepsLeft = d - 1
	ag = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	d = m.StepsLeft
	if ag != 0 {
		goto b
	}
	I = t
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = b + 128
	m.StepsLeft = d
	return I
b:
	c = b + 8
	u = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L = 1000000000
	N = base.I64_div_s(K, L)
	q = K - N*L
	v = base.I32_wrap_i64(q)
	if q < 0 {
		goto d
	}
	k = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = w + k
	if base.B2i32(k < 0) == base.B2i32(i < w) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	am = Fn7787(m, l0, b+88, c, al-16)
	a = m.M
	d = m.StepsLeft
	I = am
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = v + 1000000000
	goto e
f:
	O = q>>63 + N
	P = *(*int64)(unsafe.Add(a, uint32(u)))
	h = P + O
	l = base.B2i32(O < 0) ^ base.B2i32(h < P)
	if 1000000000 <= i {
		goto h
	}
	if l != 0 {
		goto a
	}
	S = h
	n = i
i:
	x = 1000000
	o = base.I32_div_s(n, x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	y = n - o*x
	z = 1000
	A = base.I32_div_s(y, z)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y - A*z
	s = 1000
	e = base.I64_extend_i32_s(o) + S*s
	T = base.I64_div_s(e, s)
	f = 63
	U = 60
	V = base.I64_rem_s((e-T*s)>>(uint(f)%64)+T, U)
	B = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(V>>(uint(f)%64))&B + base.I32_wrap_i64(V)
	W = 60000
	X = base.I64_div_s(e, W)
	Y = base.I64_rem_s((e-X*W)>>(uint(f)%64)+X, U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(Y>>(uint(f)%64))&B + base.I32_wrap_i64(Y)
	Z = 3600000
	aa = base.I64_div_s(e, Z)
	ab = base.I64_rem_s((e-aa*Z)>>(uint(f)%64)+aa, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ab>>(uint(f)%64))&24 + base.I32_wrap_i64(ab)
	at = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	C = 3
	D = base.I32_wrap_i64(at)<<2 | C
	E = 146097
	F = base.I32_div_u_s(D, E)
	ac = base.I64_extend_i32_u(D-F*E|C) * 2939745
	p = base.I32_wrap_i64(ac)
	ai = base.B2i32(3598247879 < uint32(p))
	*(*int32)(unsafe.Add(a, uint32(c))) = F*100 + base.I32_wrap_i64(int64(uint64(ac)>>32)) + ai - 1468000
	aj = base.I32_div_u_s(p, int32(11758980))
	G = aj*2141 + 132377
	if 3598247879 < uint32(p) {
		goto j
	}
	H = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(G)>>16) + H
	ak = base.I32_div_u_s(G&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak + 1
	goto g
h:
	r = h + 1
	ah = base.B2i32(r < h)
	if l|ah != 0 {
		goto a
	}
	if r < h {
		goto l
	}
	Q = r
m:
	if l != 0 {
		goto n
	}
	R = Q
o:
	S = R
	n = i - 1000000000
	goto i
l:
	Q = 0
	goto m
n:
	R = 1
	goto o
j:
	H = -11
	goto k
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, as, b, at, i, au, av, d, C, D, q, E, l, r, aw, s int32
	var F, t, G, H, I, J, K, L, N, O, u, ax, ay, P, Q, az int32
	var aA, R, aB, f, aC, aD, aE, S, aF, T, U, aG, e, v, n, V int32
	var W, aH, aI, aJ, aK, X, w, aL, j, x, Y, aM, aN int32
	var o, aO, aP, aQ, Z, aR, aa, ab, ac, y, ad, ae, k, z, af, ag int64
	var ah, A, g, ai, h, aj, ak, al, am, an, ao, ap, aq, aS, ar, p int64
	var aT float64
	B = 0
	o = 0
	as = m.G0
	b = as - 128
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(at-8)))
	aO = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aT = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aP = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aQ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	Z = base.I64_trunc_sat_f64_s(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	m.StepsLeft = c - 1
	av = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto e
	}
	Y = B
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	m.G0 = b + 128
	m.StepsLeft = c
	return Y
e:
	d = b + 8
	C = b + 112
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ab = 1000000000
	ac = base.I64_div_s(aa, ab)
	y = aa - ac*ab
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = aA - 16
	aB = m.G0
	f = aB - 48
	m.G0 = f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch aC {
	case 0:
		goto k
	case 1:
		e = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	ad = y>>63 + ac
	ae = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ae + ad
	r = base.B2i32(ad < 0) ^ base.B2i32(k < ae)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ah = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ah*A
	ai = base.I64_div_s(g, A)
	h = 63
	aj = 60
	ak = base.I64_rem_s((g-ai*A)>>(uint(h)%64)+ai, aj)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 60000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, aj)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_wrap_i64(an>>(uint(h)%64))&J + base.I32_wrap_i64(an)
	ao = 3600000
	ap = base.I64_div_s(g, ao)
	aq = base.I64_rem_s((g-ap*ao)>>(uint(h)%64)+ap, int64(24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(aq>>(uint(h)%64))&24 + base.I32_wrap_i64(aq)
	aS = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aS)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ar = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ar)
	ax = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(d))) = O*100 + base.I32_wrap_i64(int64(uint64(ar)>>32)) + ax - 1468000
	ay = base.I32_div_u_s(u, int32(11758980))
	P = ay*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(P)>>16) + Q
	az = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	goto j
z:
	z = k + 1
	aw = base.B2i32(z < k)
	if r|aw != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	af = z
E:
	if r != 0 {
		goto F
	}
	ag = af
G:
	ah = ag
	s = l - 1000000000
	goto A
D:
	af = 0
	goto E
F:
	ag = 1
	goto G
B:
	Q = -11
	goto C
H:
	Y = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, e)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	V = n >> 31
	if 300001 <= uint32(n^V-V) {
		goto I
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aI, aJ, v)
	a = m.M
	c = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aK == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aL = Fn355(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aL) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	e = 10
	goto a
y:
	e = 17
	goto a
x:
	e = 16
	goto a
w:
	e = 3
	goto a
v:
	e = 15
	goto a
u:
	e = 14
	goto a
t:
	e = 12
	goto a
s:
	e = 7
	goto a
r:
	e = 11
	goto a
q:
	e = 1
	goto a
p:
	e = 6
	goto a
o:
	e = 5
	goto a
n:
	e = 9
	goto a
m:
	e = 8
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.I32_rem_s(S, int32(100))
	if aF != 0 {
		goto L
	}
	T = 15
M:
	if T&S != 0 {
		goto N
	}
	U = 25534708
O:
	aG = *(*int32)(unsafe.Add(a, uint32(aE<<2+U-4)))
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aD+aG) | -541165879296
	x = 1
	goto b
L:
	T = 3
	goto M
N:
	U = 25534656
	goto O
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	W = 0
	m.StepsLeft = c - 1
	aH = Fn1788(m, f+16, base.F64_convert_i32_s(n), W)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = W
	goto c
J:
	X = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, X)
	a = m.M
	c = m.StepsLeft
	j = X
	goto c
K:
	j = 0
	goto c
}
func Fn8415(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, as, b, at, i, au, av, e, C, D, q, E, l, r, aw, s int32
	var F, t, G, H, I, J, K, L, N, O, u, ax, ay, P, Q, az int32
	var aA, R, aB, f, aC, aD, S, aE, T, U, d, v, n, V, W, aF int32
	var aG, aH, aI, X, w, aJ, j, x, Y, aK, aL int32
	var o, aM, aN, aO, Z, aP, aa, ab, ac, y, ad, ae, k, z, af, ag int64
	var ah, A, g, ai, h, aj, ak, al, am, an, ao, ap, aq, aQ, ar, aR int64
	var p int64
	var aS float64
	B = 0
	o = 0
	as = m.G0
	b = as - 128
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(at-8)))
	aM = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aS = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aN = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aO = *(*int64)(unsafe.Add(a, uint32(i+24)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	Z = base.I64_trunc_sat_f64_s(aS)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	m.StepsLeft = c - 1
	av = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto e
	}
	Y = B
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	m.G0 = b + 128
	m.StepsLeft = c
	return Y
e:
	e = b + 8
	C = b + 112
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ab = 1000000000
	ac = base.I64_div_s(aa, ab)
	y = aa - ac*ab
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = aA - 16
	aB = m.G0
	f = aB - 48
	m.G0 = f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch aC {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	ad = y>>63 + ac
	ae = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ae + ad
	r = base.B2i32(ad < 0) ^ base.B2i32(k < ae)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ah = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ah*A
	ai = base.I64_div_s(g, A)
	h = 63
	aj = 60
	ak = base.I64_rem_s((g-ai*A)>>(uint(h)%64)+ai, aj)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 60000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, aj)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(an>>(uint(h)%64))&J + base.I32_wrap_i64(an)
	ao = 3600000
	ap = base.I64_div_s(g, ao)
	aq = base.I64_rem_s((g-ap*ao)>>(uint(h)%64)+ap, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(aq>>(uint(h)%64))&24 + base.I32_wrap_i64(aq)
	aQ = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aQ)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ar = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ar)
	ax = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(e))) = O*100 + base.I32_wrap_i64(int64(uint64(ar)>>32)) + ax - 1468000
	ay = base.I32_div_u_s(u, int32(11758980))
	P = ay*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(P)>>16) + Q
	az = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	goto j
z:
	z = k + 1
	aw = base.B2i32(z < k)
	if r|aw != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	af = z
E:
	if r != 0 {
		goto F
	}
	ag = af
G:
	ah = ag
	s = l - 1000000000
	goto A
D:
	af = 0
	goto E
F:
	ag = 1
	goto G
B:
	Q = -11
	goto C
H:
	Y = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	V = n >> 31
	if 300001 <= uint32(n^V-V) {
		goto I
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aG, aH, v)
	a = m.M
	c = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aI == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aJ = Fn356(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aJ) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = base.I32_rem_s(S, int32(100))
	if aE != 0 {
		goto L
	}
	T = 15
M:
	if T&S != 0 {
		goto N
	}
	U = 25534637
O:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(aD+U))))
	*(*int64)(unsafe.Add(a, uint32(R))) = aR | -541165879296
	x = 1
	goto b
L:
	T = 3
	goto M
N:
	U = 25534624
	goto O
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	W = 0
	m.StepsLeft = c - 1
	aF = Fn1788(m, f+16, base.F64_convert_i32_s(n), W)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = W
	goto c
J:
	X = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, X)
	a = m.M
	c = m.StepsLeft
	j = X
	goto c
K:
	j = 0
	goto c
}
func Fn8417(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, as, b, at, i, au, av, e, C, D, q, E, l, r, aw, s int32
	var F, t, G, H, I, J, K, L, N, O, u, ax, ay, P, Q, az int32
	var aA, R, aB, f, aC, S, aD, T, d, v, n, U, V, aE, aF, aG int32
	var aH, W, w, aI, j, x, X, aJ, aK int32
	var o, aL, aM, aN, Y, aO, Z, aa, ab, y, ac, ad, k, z, ae, af int64
	var ag, A, g, ah, h, ai, aj, ak, al, am, an, ao, ap, aP, aq, ar int64
	var p int64
	var aQ float64
	B = 0
	o = 0
	as = m.G0
	b = as - 128
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(at-8)))
	aL = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aQ = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aM = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aN = *(*int64)(unsafe.Add(a, uint32(i+24)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	Y = base.I64_trunc_sat_f64_s(aQ)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	m.StepsLeft = c - 1
	av = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if av != 0 {
		goto e
	}
	X = B
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	m.G0 = b + 128
	m.StepsLeft = c
	return X
e:
	e = b + 8
	C = b + 112
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	y = Z - ab*aa
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = aA - 16
	aB = m.G0
	f = aB - 48
	m.G0 = f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch aC {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	ac = y>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ad + ac
	r = base.B2i32(ac < 0) ^ base.B2i32(k < ad)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ag = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ag*A
	ah = base.I64_div_s(g, A)
	h = 63
	ai = 60
	aj = base.I64_rem_s((g-ah*A)>>(uint(h)%64)+ah, ai)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(h)%64))&J + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(g, ak)
	am = base.I64_rem_s((g-al*ak)>>(uint(h)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(h)%64))&J + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(g, an)
	ap = base.I64_rem_s((g-ao*an)>>(uint(h)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(h)%64))&24 + base.I32_wrap_i64(ap)
	aP = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aP)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	aq = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(aq)
	ax = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(e))) = O*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ax - 1468000
	ay = base.I32_div_u_s(u, int32(11758980))
	P = ay*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(P)>>16) + Q
	az = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	goto j
z:
	z = k + 1
	aw = base.B2i32(z < k)
	if r|aw != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	ae = z
E:
	if r != 0 {
		goto F
	}
	af = ae
G:
	ag = af
	s = l - 1000000000
	goto A
D:
	ae = 0
	goto E
F:
	af = 1
	goto G
B:
	Q = -11
	goto C
H:
	X = x
	goto f
b:
	m.G0 = f + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	U = n >> 31
	if 300001 <= uint32(n^U-U) {
		goto I
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, n, aF, aG, v)
	a = m.M
	c = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aH == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aI = Fn357(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aI) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = base.I32_rem_s(S, int32(100))
	if aD != 0 {
		goto L
	}
	T = 15
M:
	if T&S != 0 {
		goto N
	}
	ar = -541165878930
O:
	*(*int64)(unsafe.Add(a, uint32(R))) = ar
	x = 1
	goto b
L:
	T = 3
	goto M
N:
	ar = -541165878931
	goto O
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	V = 0
	m.StepsLeft = c - 1
	aE = Fn1788(m, f+16, base.F64_convert_i32_s(n), V)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	j = V
	goto c
J:
	W = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, W)
	a = m.M
	c = m.StepsLeft
	j = W
	goto c
K:
	j = 0
	goto c
}
func Fn8419(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ap, b, aq, i, ar, as, f, C, D, q, E, l, r, at, s int32
	var F, t, G, H, I, J, K, L, N, O, u, au, av, P, Q, aw int32
	var ax, R, ay, e, az, d, v, n, S, T, aA, aB, aC, aD, U, w int32
	var aE, j, x, V, aF, aG int32
	var o, aH, aI, aJ, W, aK, X, Y, Z, y, aa, ab, k, z, ac, ad int64
	var ae, A, g, af, h, ag, ah, ai, aj, ak, al, am, an, aL, ao, p int64
	var aM float64
	B = 0
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(aq-8)))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aM = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aI = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	W = base.I64_trunc_sat_f64_s(aM)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	m.StepsLeft = c - 1
	as = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto e
	}
	V = B
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 128
	m.StepsLeft = c
	return V
e:
	f = b + 8
	C = b + 112
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = 1000000000
	Z = base.I64_div_s(X, Y)
	y = X - Z*Y
	D = base.I32_wrap_i64(y)
	if y < 0 {
		goto g
	}
	q = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = E + q
	if base.B2i32(q < 0) == base.B2i32(l < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = ax - 16
	ay = m.G0
	e = ay - 48
	m.G0 = e
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch az {
	case 0:
		goto k
	case 1:
		d = 2
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = D + 1000000000
	goto h
i:
	aa = y>>63 + Z
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	k = ab + aa
	r = base.B2i32(aa < 0) ^ base.B2i32(k < ab)
	if 1000000000 <= l {
		goto z
	}
	if r != 0 {
		goto d
	}
	ae = k
	s = l
A:
	F = 1000000
	t = base.I32_div_s(s, F)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	G = s - t*F
	H = 1000
	I = base.I32_div_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G - I*H
	A = 1000
	g = base.I64_extend_i32_s(t) + ae*A
	af = base.I64_div_s(g, A)
	h = 63
	ag = 60
	ah = base.I64_rem_s((g-af*A)>>(uint(h)%64)+af, ag)
	J = 60
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(ah>>(uint(h)%64))&J + base.I32_wrap_i64(ah)
	ai = 60000
	aj = base.I64_div_s(g, ai)
	ak = base.I64_rem_s((g-aj*ai)>>(uint(h)%64)+aj, ag)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_wrap_i64(ak>>(uint(h)%64))&J + base.I32_wrap_i64(ak)
	al = 3600000
	am = base.I64_div_s(g, al)
	an = base.I64_rem_s((g-am*al)>>(uint(h)%64)+am, int64(24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(an>>(uint(h)%64))&24 + base.I32_wrap_i64(an)
	aL = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	K = 3
	L = base.I32_wrap_i64(aL)<<2 | K
	N = 146097
	O = base.I32_div_u_s(L, N)
	ao = base.I64_extend_i32_u(L-O*N|K) * 2939745
	u = base.I32_wrap_i64(ao)
	au = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(f))) = O*100 + base.I32_wrap_i64(int64(uint64(ao)>>32)) + au - 1468000
	av = base.I32_div_u_s(u, int32(11758980))
	P = av*2141 + 132377
	if 3598247879 < uint32(u) {
		goto B
	}
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(P)>>16) + Q
	aw = base.I32_div_u_s(P&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw + 1
	goto j
z:
	z = k + 1
	at = base.B2i32(z < k)
	if r|at != 0 {
		goto d
	}
	if z < k {
		goto D
	}
	ac = z
E:
	if r != 0 {
		goto F
	}
	ad = ac
G:
	ae = ad
	s = l - 1000000000
	goto A
D:
	ac = 0
	goto E
F:
	ad = 1
	goto G
B:
	Q = -11
	goto C
H:
	V = x
	goto f
b:
	m.G0 = e + 48
	goto H
a:
	m.StepsLeft = c - 1
	v = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	S = n >> 31
	if 300001 <= uint32(n^S-S) {
		goto I
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	m.StepsLeft = c - 1
	Fn362(m, e+16, n, aB, aC, v)
	a = m.M
	c = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aD == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	aE = Fn364(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(aE) | -541165879296
	m.StepsLeft = c - 1
	Fn358(m, w)
	a = m.M
	c = m.StepsLeft
	j = 1
c:
	if v == 0 {
		x = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, v)
	a = m.M
	c = m.StepsLeft
	x = j
	goto b
l:
	d = 10
	goto a
y:
	d = 17
	goto a
x:
	d = 16
	goto a
w:
	d = 3
	goto a
v:
	d = 15
	goto a
u:
	d = 14
	goto a
t:
	d = 12
	goto a
s:
	d = 7
	goto a
r:
	d = 11
	goto a
q:
	d = 1
	goto a
p:
	d = 6
	goto a
o:
	d = 5
	goto a
n:
	d = 9
	goto a
m:
	d = 8
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(R))) = -541165879284
	x = 1
	goto b
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	T = 0
	m.StepsLeft = c - 1
	aA = Fn1788(m, e+16, base.F64_convert_i32_s(n), T)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	c = m.StepsLeft
	j = T
	goto c
J:
	U = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, U)
	a = m.M
	c = m.StepsLeft
	j = U
	goto c
K:
	j = 0
	goto c
}
func Fn8421(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, au, b, av, i, aw, ax, e, D, E, r, F, n, s, ay, t int32
	var G, u, H, I, J, K, L, N, O, P, v, az, aA, Q, R, aB int32
	var aC, S, aD, f, T, U, aE, V, d, w, o, W, X, aF, aG, aH int32
	var aI, Y, j, Z, aJ, aK, aL, x, k, y, aa, aM, aN int32
	var p, aO, aP, aQ, ab, aR, ac, ad, ae, z, af, ag, l, A, ah, ai int64
	var aj, B, g, ak, h, al, am, an, ao, ap, aq, ar, as, aS, at, q int64
	var aT float64
	C = 0
	p = 0
	au = m.G0
	b = au - 128
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(av-8)))
	aO = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aT = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aP = *(*int64)(unsafe.Add(a, uint32(i+32)))
	aQ = *(*int64)(unsafe.Add(a, uint32(i+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ab = base.I64_trunc_sat_f64_s(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	m.StepsLeft = c - 1
	ax = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		goto f
	}
	aa = C
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	m.G0 = b + 128
	m.StepsLeft = c
	return aa
f:
	e = b + 8
	D = b + 112
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ad = 1000000000
	ae = base.I64_div_s(ac, ad)
	z = ac - ae*ad
	E = base.I32_wrap_i64(z)
	if z < 0 {
		goto h
	}
	r = E
i:
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = F + r
	if base.B2i32(r < 0) == base.B2i32(n < F) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = aC - 16
	aD = m.G0
	f = aD - 48
	m.G0 = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+88))))
	switch T {
	case 0:
		goto l
	case 1:
		d = 2
		goto a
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
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = E + 1000000000
	goto i
j:
	af = z>>63 + ae
	ag = *(*int64)(unsafe.Add(a, uint32(D)))
	l = ag + af
	s = base.B2i32(af < 0) ^ base.B2i32(l < ag)
	if 1000000000 <= n {
		goto A
	}
	if s != 0 {
		goto d
	}
	aj = l
	t = n
B:
	G = 1000000
	u = base.I32_div_s(t, G)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	H = t - u*G
	I = 1000
	J = base.I32_div_s(H, I)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H - J*I
	B = 1000
	g = base.I64_extend_i32_s(u) + aj*B
	ak = base.I64_div_s(g, B)
	h = 63
	al = 60
	am = base.I64_rem_s((g-ak*B)>>(uint(h)%64)+ak, al)
	K = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(am>>(uint(h)%64))&K + base.I32_wrap_i64(am)
	an = 60000
	ao = base.I64_div_s(g, an)
	ap = base.I64_rem_s((g-ao*an)>>(uint(h)%64)+ao, al)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(ap>>(uint(h)%64))&K + base.I32_wrap_i64(ap)
	aq = 3600000
	ar = base.I64_div_s(g, aq)
	as = base.I64_rem_s((g-ar*aq)>>(uint(h)%64)+ar, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(as>>(uint(h)%64))&24 + base.I32_wrap_i64(as)
	aS = base.I64_div_u_s(g+46387767571200000, int64(86400000))
	L = 3
	N = base.I32_wrap_i64(aS)<<2 | L
	O = 146097
	P = base.I32_div_u_s(N, O)
	at = base.I64_extend_i32_u(N-P*O|L) * 2939745
	v = base.I32_wrap_i64(at)
	az = base.B2i32(3598247879 < uint32(v))
	*(*int32)(unsafe.Add(a, uint32(e))) = P*100 + base.I32_wrap_i64(int64(uint64(at)>>32)) + az - 1468000
	aA = base.I32_div_u_s(v, int32(11758980))
	Q = aA*2141 + 132377
	if 3598247879 < uint32(v) {
		goto C
	}
	R = 1
D:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(Q)>>16) + R
	aB = base.I32_div_u_s(Q&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	goto k
A:
	A = l + 1
	ay = base.B2i32(A < l)
	if s|ay != 0 {
		goto d
	}
	if A < l {
		goto E
	}
	ah = A
F:
	if s != 0 {
		goto G
	}
	ai = ah
H:
	aj = ai
	t = n - 1000000000
	goto B
E:
	ah = 0
	goto F
G:
	ai = 1
	goto H
C:
	R = -11
	goto D
I:
	aa = y
	goto g
b:
	m.G0 = f + 48
	goto I
a:
	m.StepsLeft = c - 1
	w = Fn352(m, d)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	W = o >> 31
	if 300001 <= uint32(o^W-W) {
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = c - 1
	Fn362(m, f+16, o, aG, aH, w)
	a = m.M
	c = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aI == 0 {
		goto K
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if j == 0 {
		goto L
	}
	Z = int32(1) << (uint(T) % 32)
	if Z&58090 == 0 {
		goto M
	}
	m.StepsLeft = c - 1
	aL = Fn357(m, j)
	a = m.M
	c = m.StepsLeft
	x = base.B2i32(aL == 366)
e:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(x) | -515396075520
	m.StepsLeft = c - 1
	Fn358(m, j)
	a = m.M
	c = m.StepsLeft
	k = 1
c:
	if w == 0 {
		y = k
		goto b
	}
	m.StepsLeft = c - 1
	Fn353(m, w)
	a = m.M
	c = m.StepsLeft
	y = k
	goto b
m:
	d = 10
	goto a
z:
	d = 17
	goto a
y:
	d = 16
	goto a
x:
	d = 3
	goto a
w:
	d = 15
	goto a
v:
	d = 14
	goto a
u:
	d = 12
	goto a
t:
	d = 7
	goto a
s:
	d = 11
	goto a
r:
	d = 1
	goto a
q:
	d = 6
	goto a
p:
	d = 5
	goto a
o:
	d = 9
	goto a
n:
	d = 8
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = base.I32_rem_s(U, int32(100))
	if aE != 0 {
		goto N
	}
	V = 15
O:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(base.B2i32(V&U == 0)) | -515396075520
	y = 1
	goto b
N:
	V = 3
	goto O
J:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	X = 0
	m.StepsLeft = c - 1
	aF = Fn1788(m, f+16, base.F64_convert_i32_s(o), X)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = c - 1
	Fn1069(m, l0, 746, f)
	a = m.M
	c = m.StepsLeft
	k = X
	goto c
K:
	Y = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 752, Y)
	a = m.M
	c = m.StepsLeft
	k = Y
	goto c
L:
	k = 0
	goto c
M:
	if Z&276 != 0 {
		m.StepsLeft = c - 1
		aK = Fn364(m, j)
		a = m.M
		c = m.StepsLeft
		x = base.B2i32(aK == 13)
		goto e
	}
	m.StepsLeft = c - 1
	aJ = Fn357(m, j)
	a = m.M
	c = m.StepsLeft
	x = base.B2i32(aJ == 355)
	goto e
}
func Fn8430(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, A, B, j, d, C, D, c, E, n, F, G, H, o, p int32
	var f, I, q, k, r, g, s, J, K, t, h, L, u, l, v, i int32
	var w, x, N, O, P, y int32
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	if B == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	if y <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = 4704
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	j = 0
	m.StepsLeft = b - 1
	d = Fn8848(m, j, j, 8399986, 2, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25542672
	C = 8637602
	D = m.G0
	c = D - 144
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < E {
		goto b
	}
	n = c + 32
	base.MemoryFill(m, n, int32(0), int32(112))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if F != 0 {
		goto e
	}
	o = d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, o, c+12, e+12, l0)
	a = m.M
	b = m.StepsLeft
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = 0
	if base.B2i32(k == r)|base.B2i32(k == 25542640) == r {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = 0
	if base.B2i32(g == 25542640)|base.B2i32(g == s)|base.B2i32(g == c+52) == s {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J != 19700503 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if K != 19641227 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+32)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 144
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = 0
	if base.B2i32(l == v)|base.B2i32(l == 25542640) == v {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	if base.B2i32(i == 25542640)|base.B2i32(i == w)|base.B2i32(i == d+20) == w {
		goto r
	}
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	N = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(N != 19700503) != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if O != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	goto a
e:
	m.StepsLeft = b - 1
	G = Fn8850(m, d, C, n, l0)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < H {
		goto g
	}
	o = G
	goto f
h:
	f = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = I - 1
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q != 0 {
		f = q
		goto t
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	h = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = L - 1
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if u != 0 {
		h = u
		goto u
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, V, d, W, X, Y, q, r, i, Z, aa, s, t, ab, ac, u int32
	var v, w, ad, c, ae, e, j, af, k, ag, l, x, n, o, y, ah int32
	var z, A, B, C, D, E, F, f, g, G, ai, H, aj, I, ak, J int32
	var al, h, am, an, ao, ap, K, L, N, aq, ar, as, O, at, P, au int32
	var Q, av, R, aw, ax, ay, S, az, T, aA, U int32
	_, _ = ad, aw
	p = 0
	V = m.G0
	d = V - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = p
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch X {
	case 0:
		i = 8637602
		goto b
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
b:
	m.StepsLeft = b - 1
	Z = Fn8533(m, W, i, l1, l2, l3, d+72, d+76)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 0 < aa {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if s <= 0 {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if t&1 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = base.I32_extend16_s(t)
	if u < 0 {
		goto j
	}
	v = u >> 5
k:
	w = v
l:
	m.StepsLeft = b - 1
	ad = Fn8759(m, l4, 0, w, Z, 0, s)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return
g:
	i = l0 + 23
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if q != 0 {
		goto m
	}
	r = 8637602
n:
	i = r
	goto b
m:
	r = q
	goto n
e:
	c = d + 8
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l3 != 0 {
		goto o
	}
c:
	R = 0
	m.StepsLeft = b - 1
	aw = Fn8750(m, l4, c, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&4 == R {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = ay - 4
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = az - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = aA - 4
	if U == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(ab)
	w = 0
	goto l
j:
	v = ac
	goto k
o:
	m.StepsLeft = b - 1
	e = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	j = 0
	m.StepsLeft = b - 1
	af = Fn8754(m, c, e, e, j, j, j)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if af != 0 {
		goto p
	}
	if k&4 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = au - 4
	if Q == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
d:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
p:
	if 0 < e {
		goto q
	}
	N = k
r:
	aq = N&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aq)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ar = L | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ar)
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k&2 != 0 {
		goto t
	}
	l = ag
u:
	x = e & 7
	if x == 0 {
		goto v
	}
	n = l3
	o = l
	y = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ah)
	z = o + 2
	A = 1
	B = n + A
	C = y - A
	if C != 0 {
		n = B
		o = z
		y = C
		goto w
	}
	D = B
	E = z
	F = e & -8
x:
	if 8 <= uint32(e) {
		goto y
	}
f:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto s
	}
	N = L
	goto r
t:
	l = d + 14
	goto u
v:
	D = l3
	E = l
	F = e
	goto x
y:
	f = D
	g = E
	G = F + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ai)
	H = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+H))) = uint16(aj)
	I = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	*(*uint16)(unsafe.Add(a, uint32(g+I))) = uint16(ak)
	J = 6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+J))) = uint16(al)
	h = 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ap)
	K = G - h
	if h < K {
		f = f + h
		g = g + 16
		G = K
		goto z
	}
	goto f
	goto f
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, j, k, g, f, s, t, h, l, u, v, d, w int32
	var n, x, o, i, e int32
	var y int64
	p = m.G0
	b = p - 48
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch q {
	case 0:
		g = 8637602
		goto b
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < s {
		e = f
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = f
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
d:
	g = l0 + 19
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if j != 0 {
		goto h
	}
	k = 8637602
i:
	g = k
	goto b
h:
	k = j
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25543348
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	if h < l3 {
		goto k
	}
	l = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	m.StepsLeft = c - 1
	u = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	m.StepsLeft = c - 1
	Fn8629(m, g, b+8, b+16, l4)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		e = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if w != 0 {
		i = 15
		goto c
	}
	if d < 0 {
		e = d
		goto a
	}
	if d < l3 {
		goto m
	}
	if d == l3 {
		goto n
	}
	o = 15
o:
	i = o
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	e = d
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 0 {
		goto j
	}
	goto g
k:
	l = l3
	goto l
m:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l2))) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x == -124 {
		i = n
		goto c
	}
	e = d
	goto a
n:
	o = -124
	goto o
}
func Fn8531(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var t, u, l, v, C, D, K, n, w, x, o, ao, L, N, O, P int32
	var j, Q, E, F, y, ap, G, H, R, I, b, k, aq, h, ar, as int32
	var at, S, T, U, au, z, V, A, e, f, W, X, Y, c, av, Z int32
	var aa, g, aw, ax, ay, ab, ac, ad, az, p, q, J, ae, af, B, ag int32
	var i, ah, aA, ai, aj, ak, al, r, am, s, an int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto i
	}
	u = t + 1
	l = int32(uint32(l1)>>23)&256 + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= C {
		goto j
	}
	if 16 <= uint32(v) {
		goto k
	}
	F = v
	y = u
l:
	if F != 0 {
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	G = ap
	H = y + 1
n:
	R = G + 1
	if 5 <= G {
		goto o
	}
	W = R
	X = H
p:
	Y = W + 1
	c = X
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if av == l {
		goto r
	}
	af = c + 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(B) < 162 {
		i = af
		goto e
	}
	if uint32(B) <= 215 {
		i = c + 3
		goto e
	}
	if uint32(B) <= 251 {
		i = c + 4
		goto e
	}
	ag = 1
	i = af + int32(uint32(B)>>(uint(ag)%32))&ag + 3
e:
	ah = Y - 1
	if 2 < ah {
		Y = ah
		c = i
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aA == l {
		goto s
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = ak
t:
	r = al
c:
	m.StepsLeft = d
	return r
i:
	m.StepsLeft = d
	return 0
h:
	m.StepsLeft = d
	return an&1 ^ 3
b:
	m.StepsLeft = d
	return s
f:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	s = am
	goto b
j:
	if v != l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C - D
	if C != 0 {
		s = D
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(K) < 32 {
		s = D
		goto b
	}
	an = K
	goto h
k:
	n = v
	w = t
	x = u
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	o = n & 255
	if uint32(o) <= 31 {
		goto v
	}
	if n&1 != 0 {
		goto f
	}
	if uint32(o) < 162 {
		j = x
		goto g
	}
	if uint32(o) <= 215 {
		j = w + 2
		goto g
	}
	if uint32(o) <= 251 {
		j = w + 3
		goto g
	}
	P = 1
	j = x + int32(uint32(n)>>(uint(P)%32))&P + 3
g:
	Q = j + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 16 <= uint32(E) {
		n = E
		w = j
		x = Q
		goto u
	}
	F = E
	y = Q
	goto l
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if l != ao {
		goto f
	}
	L = w + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - 17
	N = 1
	if o != 16 {
		s = N
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(O) < 32 {
		s = N
		goto b
	}
	an = O
	goto h
m:
	G = F
	H = y
	goto n
o:
	I = R
	b = H
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k = int32(uint32(I) >> 1)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l < aq {
		goto x
	}
	z = I - k
	V = b + 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(A) < 192 {
		e = z
		f = V
		goto a
	}
	if uint32(A) <= 239 {
		e = z
		f = b + 3
		goto a
	}
	if uint32(A) <= 253 {
		e = z
		f = b + 4
		goto a
	}
	e = z
	f = V + A&1 + 3
a:
	if 5 < e {
		I = e
		b = f
		goto w
	}
	W = e
	X = f
	goto p
x:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h) < 192 {
		goto y
	}
	if uint32(h) <= 239 {
		goto z
	}
	if uint32(h) <= 253 {
		goto A
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if h == 254 {
		e = k
		f = b + 5 + (S | (T<<8 | U<<16))
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	e = k
	f = b + 6 + (au | (T<<16 | U<<24 | S<<8))
	goto a
y:
	e = k
	f = b + 2 + h
	goto a
z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = k
	f = ar | h<<8 + b - 49149
	goto a
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = k
	f = as | (h<<16 | at<<8) + b - 15728636
	goto a
r:
	Z = 1
	aa = c + Z
	g = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if g&Z != 0 {
		goto B
	}
	if uint32(g) <= 161 {
		goto C
	}
	if uint32(g) <= 215 {
		goto D
	}
	if uint32(g) <= 251 {
		goto E
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if g == 252 {
		goto F
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	p = az | (ac<<16 | ad<<24 | ab<<8)
	q = c + 6
d:
	J = p + q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(ae) < 32 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	r = ae&1 ^ 3
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	r = 2
	goto c
C:
	p = int32(uint32(g)>>1) - 16
	q = c + 2
	goto d
D:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	p = aw + g<<7 - 20736
	q = c + 3
	goto d
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	p = ax | (g<<15 + ay<<8) - 7077888
	q = c + 4
	goto d
F:
	p = ac<<8 | ad<<16 | ab
	q = c + 5
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	r = 1
	goto c
s:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32(aj) < 32 {
		al = ai
		goto t
	}
	r = aj&1 ^ 3
	goto c
}
func Fn8596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, s, i, t, j, d, k, g, l, n, h, C, u int32
	var D, E, o, e, f, v, F, p, w, q, r, G, x, y int32
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = B & 2147483647
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.I32_rem_s(i^67108864, t)
	d = -1
	k = t
	g = j
	l = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = s + g*12
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == h {
		goto d
	}
	if 0 <= h {
		e = d
		f = k
		goto a
	}
	if d < 0 {
		goto e
	}
	o = d
f:
	if h == -2147483647 {
		q = o
		goto b
	}
	e = o
	f = k
a:
	if l == 0 {
		goto g
	}
	p = l
h:
	w = base.I32_rem_s(g+p, f)
	if w != j {
		d = e
		k = f
		g = w
		l = p
		goto c
	}
	if 0 <= e {
		q = e
		goto b
	}
	if h != -2147483647 {
		goto i
	}
	q = j
b:
	r = s + q*12
j:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	m.G0 = c + 32
	x = 0
	if x <= G {
		goto k
	}
	y = x
l:
	m.StepsLeft = b
	return y
i:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		r = n
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = d
	f = E
	goto a
e:
	o = g
	goto f
g:
	v = 1
	F = base.I32_rem_s(i, f-v)
	p = F + v
	goto h
k:
	y = r
	goto l
}
func Fn8686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, c, l, n, f, y, o, g, z, e, d, h, A, p, i int32
	var q, B, r, C, D, s, E, F, j, t, G, u, v, w, H int32
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l <= k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8668(m, l1, n, l)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y <= 0 {
		goto c
	}
	o = f
	g = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = *(*int32)(unsafe.Add(a, uint32(z+g<<2)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A != 0 {
		goto f
	}
	if h <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = F
	t = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == G {
		goto d
	}
	u = t - 1
	if u != 0 {
		j = j + 4
		t = u
		goto g
	}
a:
	m.StepsLeft = b - 1
	Fn8687(m, l1, e)
	a = m.M
	b = m.StepsLeft
d:
	v = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if v < H {
		o = w
		g = v
		goto e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if h <= 0 {
		goto a
	}
	p = 0
	i = p
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto d
	}
	s = q + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s < E {
		i = i + 4
		q = s
		goto h
	}
	goto a
	goto a
}
func Fn8688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, c, l, n, f, y, o, g, z, e, d, h, A, p, i int32
	var q, B, r, C, D, s, E, F, j, t, G, u, v, w, H int32
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l <= k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8668(m, l0, n, l)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y <= 0 {
		goto c
	}
	o = f
	g = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = *(*int32)(unsafe.Add(a, uint32(z+g<<2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A != 0 {
		goto f
	}
	if h <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = F
	t = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == G {
		goto d
	}
	u = t - 1
	if u != 0 {
		j = j + 4
		t = u
		goto g
	}
a:
	m.StepsLeft = b - 1
	Fn8687(m, l0, e)
	a = m.M
	b = m.StepsLeft
d:
	v = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if v < H {
		o = w
		g = v
		goto e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
f:
	if h <= 0 {
		goto a
	}
	p = 0
	i = p
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto d
	}
	s = q + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s < E {
		i = i + 4
		q = s
		goto h
	}
	goto a
	goto a
}
func Fn8689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, c, l, n, f, y, o, g, z, e, d, h, A, p, i int32
	var q, B, r, C, D, s, E, F, j, t, G, u, v, w, H int32
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l <= k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8668(m, l1, n, l)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y <= 0 {
		goto c
	}
	o = f
	g = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = *(*int32)(unsafe.Add(a, uint32(z+g<<2)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A != 0 {
		goto f
	}
	if h <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = F
	t = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == G {
		goto d
	}
	u = t - 1
	if u != 0 {
		j = j + 4
		t = u
		goto g
	}
a:
	m.StepsLeft = b - 1
	Fn8687(m, l1, e)
	a = m.M
	b = m.StepsLeft
d:
	v = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if v < H {
		o = w
		g = v
		goto e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if h <= 0 {
		goto a
	}
	p = 0
	i = p
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto d
	}
	s = q + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s < E {
		i = i + 4
		q = s
		goto h
	}
	goto a
	goto a
}
func Fn8694(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, e, j, r, G, b, s, t, u, v, d, H, k, l, I, f int32
	var w, g, J, n, o, K, x, y, z, p, q, A, B, C, D, E int32
	var F, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if r&1 != 0 {
		goto b
	}
	if e&1 != 0 {
		h = 255
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e < 0 {
		goto c
	}
	b = e >> 5
d:
	s = b & (b >> 31)
	t = b - s
	if b < t {
		goto e
	}
	u = t
f:
	v = 0
	if v <= b {
		goto g
	}
	d = v
h:
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = base.I32_extend16_s(r)
	if k&2 != 0 {
		goto i
	}
	l = H
j:
	if l == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 0 {
		goto l
	}
	f = k >> 5
m:
	w = 0
	if w < f {
		goto n
	}
	g = w
o:
	J = base.B2i32(d < g)
	n = base.B2i32(g < d) - J
	if d < g {
		goto p
	}
	o = g
q:
	if o <= 0 {
		h = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e&2 != 0 {
		goto r
	}
	x = K
s:
	y = s<<1 + x
	z = l + f>>31&f<<1
	if y == z {
		h = n
		goto a
	}
	p = y
	q = z
	A = o + 1
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if B == C {
		goto u
	}
	h = int32(uint32(B-C)>>15) | 1
a:
	m.StepsLeft = c
	return base.I32_extend8_s(h)
b:
	m.StepsLeft = c
	return base.I32_extend8_s((e ^ -1) & 1)
c:
	b = G
	goto d
e:
	u = b
	goto f
g:
	d = u
	goto h
i:
	l = j + 6
	goto j
k:
	m.StepsLeft = c
	return base.I32_extend8_s(base.B2i32(d != 0))
l:
	f = I
	goto m
n:
	g = f
	goto o
p:
	o = d
	goto q
r:
	x = i + 6
	goto s
u:
	D = 2
	E = 1
	F = A - E
	if E < F {
		p = p + D
		q = q + D
		A = F
		goto t
	}
	h = n
	goto a
}
func Fn8736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, e, q, r, s, c, t, u, f, v, g, w, h, i int32
	var d, j, k, l, n int32
	o = m.G0
	b = o - 16
	if uint32(l0) <= 55295 {
		p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[86]))))
		c = l0&31 + p<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				e = 640
			} else {
				e = 0
			}
			q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[86]))))
			c = l0&31 + q<<2
		} else {
			if 1114111 < uint32(l0) {
				c = 6052
			} else {
				r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[87]))))
				s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+r<<1)+uint32(_consts[86]))))
				c = l0&31 + s<<2
			}
		}
	}
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(t)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[86]))))
	f = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[88])))
	v = int32(uint32(f) >> 26)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	g = 24
	w = int32(uint32(f)>>(uint(g)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(w)
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (h|base.I32_rotr(h, g))&16711935 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = 16711935
		j = 8
		k = 24
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = base.B2i32(uint32(base.I32_rotr(i&d, j)|base.I32_rotr(i, k)&d) <= uint32(base.I32_rotr(l&d, j)|base.I32_rotr(l, k)&d))
	} else {
		n = 0
	}
	return n
}
func Fn8878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var n, f, e, g, j, o, p, b, d, k, h, q, l, r, s, t int32
	var u, i, v int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e&-268435456 == 1610612736 {
		goto c
	}
	if uint32(e) <= 268435455 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto b
c:
	g = e & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if g < j {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = p + (g-j)<<1
f:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if d&64512 != 56320 {
		goto g
	}
	if uint32(d) <= 57326 {
		goto h
	}
	if uint32(d) <= 57342 {
		goto i
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s | t<<16
	m.StepsLeft = c
	return b + 6
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = o + g<<1
	goto f
g:
	if d != 0 {
		goto j
	}
	l = b
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (l - b) >> 1
	m.StepsLeft = c
	return b
j:
	k = b
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = k + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if q != 0 {
		k = h
		goto l
	}
	l = h
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d & 1023
	m.StepsLeft = c
	return b + 2
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r | d<<16 + 537985024
	m.StepsLeft = c
	return b + 4
d:
	if e != 0 {
		goto m
	}
	i = 25856192
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = c
	return i + 4
m:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = u + e<<2
	goto n
}
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, t, u, v, w, x, y, z, h, A, B int32
	var i, C, j, D, k, g, E, F, G, H, f, I, J, l, K, n int32
	var L, o, d int32
	_ = v
	p = m.G0
	c = p + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+52))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.StepsLeft = b - 1
	h = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = B - 4
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = D - 4
	if k == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	g = 0
	if l1 == g {
		d = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	d = g
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	f = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&4 == 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		d = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = L - 4
	if o == 25542640 {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
}
func Fn9064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, r, Y, Z, s, aa, t, ab, u, ac, ad, v, w, h, ae int32
	var d, l, af, n, ag, o, x, p, q, y, ah, z, A, B, C, D int32
	var E, F, e, f, G, ai, H, aj, I, ak, J, al, i, am, an, ao int32
	var ap, K, L, N, aq, ar, as, O, at, P, au, Q, av, aw, j, g int32
	var ax, R, S, T, ay, az, U, aA, V, aB, W, aC, X int32
	_ = ay
	k = m.G0
	c = k + -64
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r == 0 {
		goto f
	}
	switch r - 1 {
	case 0:
		goto g
	case 1:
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
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&4 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Z - 4
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = ab - 4
	if u == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
b:
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto a
e:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if h != 0 {
		goto i
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < 0 {
		goto j
	}
	g = j >> 5
k:
	if g != 0 {
		goto l
	}
	U = j
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if U&4 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aB - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = aC - 4
	if X == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	h = l0 + 19
	goto e
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if v != 0 {
		goto n
	}
	w = 8637602
o:
	h = w
	goto e
n:
	w = v
	goto o
i:
	m.StepsLeft = b - 1
	d = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	l = 0
	m.StepsLeft = b - 1
	af = Fn8754(m, c, d, d, l, l, l)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if af != 0 {
		goto p
	}
	if n&4 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = au - 4
	if Q == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
d:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
p:
	if 0 < d {
		goto q
	}
	N = n
r:
	aq = N&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aq)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ar = L | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ar)
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&2 != 0 {
		goto t
	}
	o = ag
u:
	x = d & 7
	if x == 0 {
		goto v
	}
	p = h
	q = o
	y = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ah)
	z = q + 2
	A = 1
	B = p + A
	C = y - A
	if C != 0 {
		p = B
		q = z
		y = C
		goto w
	}
	D = B
	E = z
	F = d & -8
x:
	if 8 <= uint32(d) {
		goto y
	}
z:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(d) {
		goto s
	}
	N = L
	goto r
t:
	o = k + -58
	goto u
v:
	D = h
	E = o
	F = d
	goto x
y:
	e = D
	f = E
	G = F + 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ai)
	H = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+H))) = uint16(aj)
	I = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	*(*uint16)(unsafe.Add(a, uint32(f+I))) = uint16(ak)
	J = 6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+J))) = uint16(al)
	i = 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	*(*uint16)(unsafe.Add(a, uint32(f+i))) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(ap)
	K = G - i
	if i < K {
		e = e + i
		f = f + 16
		G = K
		goto A
	}
	goto z
j:
	g = aw
	goto k
l:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto B
	}
	R = ax
C:
	S = 0
	if S < g {
		goto D
	}
	T = S
E:
	m.StepsLeft = b - 1
	ay = Fn8749(m, l1, R, g>>31&g, T)
	a = m.M
	b = m.StepsLeft
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	U = az
	goto m
B:
	R = k + -58
	goto C
D:
	T = g
	goto E
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, w, x, y, z, e, f, c, A, o, B, p, C, q int32
	var r, i, j, k, s, t, u, l, v, n, D, E int32
	_, _, _ = w, D, E
	g = 0
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(h)
	d = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862600
	m.StepsLeft = b - 1
	w = Fn8750(m, l0+4, l1, g)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863560
	m.StepsLeft = b - 1
	x = Fn8750(m, l0+72, l2, g)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	if l3 == g {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if e < 0 {
		goto d
	}
	f = e >> 5
e:
	if f == 0 {
		goto a
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if e&1 != 0 {
		goto f
	}
	if c&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c < 0 {
		goto g
	}
	o = c >> 5
h:
	if f != o {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e&2 != 0 {
		goto i
	}
	p = B
j:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c&2 != 0 {
		goto k
	}
	q = C
l:
	r = f << 1
	i = 0
	if r == i {
		n = i
		goto c
	}
	j = p
	k = q
	s = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto n
	}
	n = t - u
c:
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	D = Fn8750(m, l0+136, l3, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	E = Fn8750(m, l0+200, x, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	f = z
	goto e
f:
	if c&1 == 0 {
		goto b
	}
	goto a
g:
	o = A
	goto h
i:
	p = l0 + 78
	goto j
k:
	q = l3 + 6
	goto l
n:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto m
	}
	n = i
	goto c
}
func Fn9134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c int64
	var ag, d, ah, E, ai, F, aj, n, G, g, z, f, ak, al, am, H int32
	var an, h, o, I, ao, i, J, K, ap, L, N, O, aq, P, ar, as int32
	var p, q, A, r, at, au, av, aw, ax, s, ay, az, Q, aA, R, j int32
	var t, aB, k, aC, S, aD, l, T, aE, U, aF, B, u, aG, V, aH int32
	var v, w, aI, W, aJ, C, x, aK, X, aL, y, Y, Z, aa, ab, ac int32
	var aM, aN, aO, aP, aQ, aR, D, ad int32
	var ae, af float64
	e = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ah {
		c = e
		goto a
	}
	if 12 <= uint32(l2) {
		goto f
	}
	g = l1
	z = l2
g:
	f = d + 20
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+232))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, f, l0, l4)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < am {
		c = e
		goto a
	}
	H = 0
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H < an {
		j = H
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 5111
	*(*int32)(unsafe.Add(a, _consts[90])) = 1363
	m.StepsLeft = b - 1
	i = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
j:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	t = L
c:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	k = Fn9135(m, aB, base.F64_convert_i32_s(t+z*29), 1, l4)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aC {
		c = e
		goto a
	}
	S = d + 4
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aD <= 0 {
		goto k
	}
	ab = 0
l:
	ac = ab
m:
	m.StepsLeft = b - 1
	Fn9137(m, S, f, ac, k, l4)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aM {
		c = e
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN-1 == z {
		goto n
	}
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aQ = Fn9135(m, aP, base.F64_convert_i32_s(k+25), 1, l4)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aR {
		c = e
		goto a
	}
	D = aQ
p:
	ad = D + 2440587
	if ad < D {
		goto q
	}
	c = base.I64_extend_i32_s(ad)
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = e
	goto a
f:
	E = 12
	ai = base.I32_div_u_s(l2, E)
	F = -1
	aj = base.I32_div_u_s(l2^F, E)
	if 0 <= l2 {
		goto s
	}
	n = aj ^ F
t:
	G = l1 + n
	if base.B2i32(n < 0) != base.B2i32(G < l1) {
		goto r
	}
	g = G
	z = n*-12 + l2
	goto g
s:
	n = ai
	goto t
b:
	t = j
	goto c
d:
	m.StepsLeft = b - 1
	O = Fn8593(m, N, g)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto u
	}
	if O != 0 {
		j = O
		goto b
	}
	P = g - 1
	if g <= P {
		goto v
	}
	m.StepsLeft = b - 1
	ar = Fn9140(m, f, P, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn9140(m, f, g, l4)
	a = m.M
	b = m.StepsLeft
	p = 0
	q = 1
	m.StepsLeft = b - 1
	A = Fn9135(m, h, base.F64_convert_i32_s(ar+q), q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn9135(m, h, base.F64_convert_i32_s(A+25), q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn9135(m, h, base.F64_convert_i32_s(as+q), p, l4)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < au {
		j = p
		goto b
	}
	ae = base.F64_div(base.F64_convert_i32_s(at-A), float64(29.530588853))
	if base.F64_ge(ae, float64(0)) != 0 {
		goto w
	}
	af = float64(-0.5)
x:
	if base.I32_trunc_sat_f64_s(base.F64_add(ae, af)) != 12 {
		s = r
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn9141(m, h, A, l4)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ax = Fn9135(m, h, base.F64_convert_i32_s(r+25), 1, l4)
	a = m.M
	b = m.StepsLeft
	s = ax
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ay {
		j = p
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn9164(m, az, g, s, l4)
	a = m.M
	b = m.StepsLeft
	Q = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA <= Q {
		goto A
	}
	R = Q
B:
	j = R
	goto b
h:
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	N = ao
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25866080
	J = 0
	m.StepsLeft = b - 1
	K = Fn8588(m, 5112, 4746, J, 3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap <= J {
		N = K
		goto d
	}
	m.StepsLeft = b - 1
	Fn9166(m, i)
	a = m.M
	b = m.StepsLeft
	goto j
u:
	t = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	t = 0
	goto c
w:
	af = float64(0.5)
	goto x
y:
	m.StepsLeft = b - 1
	aw = Fn9141(m, h, r, l4)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		s = r
		goto e
	}
	goto z
A:
	R = s
	goto B
k:
	l = k + 719162
	if l < k {
		goto C
	}
	T = 146097
	aE = base.I32_div_u_s(l, T)
	U = -1
	aF = base.I32_div_u_s(l^U, T)
	if 0 <= l {
		goto D
	}
	B = aF ^ U
E:
	u = B*-146097 + l
	if 0 <= u {
		goto F
	}
	V = -1
	aH = base.I32_div_u_s(u^V, int32(36524))
	v = aH ^ V
G:
	w = v*-36524 + u
	if 0 <= w {
		goto H
	}
	W = -1
	aJ = base.I32_div_u_s(w^W, int32(1461))
	C = aJ ^ W
I:
	x = C*-1461 + w
	if 0 <= x {
		goto J
	}
	X = -1
	aL = base.I32_div_u_s(x^X, int32(365))
	y = aL ^ X
K:
	Y = 4
	Z = base.B2i32(v != Y) & base.B2i32(y != Y)
	if Z != 0 {
		goto L
	}
	aa = 366
M:
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aa)
	ab = v*100 + B*400 + C<<2 + y + Z
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ac = 0
	goto m
D:
	B = aE
	goto E
F:
	aG = base.I32_div_u_s(u, int32(36524))
	v = aG
	goto G
H:
	aI = base.I32_div_u_s(w, int32(1461))
	C = aI
	goto I
J:
	aK = base.I32_div_u_s(x, int32(365))
	y = aK
	goto K
L:
	aa = y*65171 + x + 1
	goto M
n:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO == l3 {
		D = k
		goto p
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = e
	goto a
}
func Fn9256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, v, R, S, T, U, V, w, W, X, x, y, c, Y, Z, z int32
	var A, d, f, B, C, g, h, i, e, D, j, k, E, aa, F, G int32
	var ab, l, n, ac, o, H, ad, I, ae, J, K, p, q, r, L, N int32
	var O, s, P, t, u int32
	if l0 == l1 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 4
	R = *(*int32)(unsafe.Add(a, uint32(Q-v)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T-v)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if S != V {
		m.StepsLeft = b
		return 0
	}
f:
	w = 8637602
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch W {
	case 0:
		c = w
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
i:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(f == 0)|base.B2i32(f != B) != 0 {
		j = f
		k = B
		goto c
	}
	C = 1
	g = c + C
	h = d + C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	D = 1
	if e == i {
		g = g + D
		h = h + D
		goto j
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	if E&1 != 0 {
		goto l
	}
	F = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if G&1 != 0 {
		u = F
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = base.I32_extend16_s(E)
	if l < 0 {
		goto m
	}
	n = l >> 5
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	o = base.I32_extend16_s(G)
	if o < 0 {
		goto o
	}
	H = o >> 5
p:
	if n != H {
		u = F
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l&2 != 0 {
		goto q
	}
	I = ad
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if o&2 != 0 {
		goto s
	}
	J = ae
t:
	K = n << 1
	p = 0
	if K == p {
		t = p
		goto e
	}
	q = I
	r = J
	L = K
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if N == O {
		goto v
	}
	t = N - O
e:
	u = base.B2i32(t == 0)
d:
	m.StepsLeft = b
	return u
w:
	d = l0 + 31
	goto b
a:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch Y {
	case 0:
		d = w
		goto b
	case 1:
		goto w
	case 2:
		goto x
	default:
		goto i
	}
g:
	c = l1 + 31
	goto a
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if x != 0 {
		goto y
	}
	y = 8637602
z:
	c = y
	goto a
y:
	y = x
	goto z
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if z != 0 {
		goto A
	}
	A = 8637602
B:
	d = A
	goto b
A:
	A = z
	goto B
k:
	m.StepsLeft = b
	return 0
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	m.StepsLeft = b
	return aa & 1
m:
	n = ab
	goto n
o:
	H = ac
	goto p
q:
	I = l0 + 54
	goto r
s:
	J = l1 + 54
	goto t
v:
	s = 1
	P = L - s
	if P != 0 {
		q = q + s
		r = r + s
		L = P
		goto u
	}
	t = p
	goto e
}
func Fn9468(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, e, f, j, g, k, h, l, i, n, t, d, o, p int32
	var u, q int32
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < r {
	} else {
		s = *(*int32)(unsafe.Add(a, _consts[91]))
		if s == 0 {
			*(*int32)(unsafe.Add(a, _consts[91])) = 1
			m.StepsLeft = b - 1
			e = Fn926(m, 8572600)
			a = m.M
			b = m.StepsLeft
			if e == 0 {
				d = c
			} else {
				f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				if uint32((f-65)&255) < 26 {
					j = f | 32
				} else {
					j = f
				}
				if base.B2i32(f == 0)|base.B2i32(j != 116) != 0 {
					d = c
				} else {
					g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
					if uint32((g-65)&255) < 26 {
						k = g | 32
					} else {
						k = g
					}
					if base.B2i32(g == 0)|base.B2i32(k != 114) != 0 {
						d = c
					} else {
						h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
						if uint32((h-65)&255) < 26 {
							l = h | 32
						} else {
							l = h
						}
						if base.B2i32(h == 0)|base.B2i32(l != 117) != 0 {
							d = c
						} else {
							i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
							if uint32((i-65)&255) < 26 {
								n = i | 32
							} else {
								n = i
							}
							if base.B2i32(i == 0)|base.B2i32(n != 101) != 0 {
								d = c
							} else {
								t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
								if t != 0 {
									d = c
								} else {
									d = 1
								}
							}
						}
					}
				}
			}
			m.StepsLeft = b - 1
			o = Fn9481(m, 8505271, d, l0)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[92])) = o
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			if p <= 0 {
				u = *(*int32)(unsafe.Add(a, uint32(o)+16))
				*(*int32)(unsafe.Add(a, _consts[93])) = u
			} else {
			}
			*(*int32)(unsafe.Add(a, _consts[94])) = p
		} else {
			q = *(*int32)(unsafe.Add(a, _consts[94]))
			if q <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = q
			}
		}
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 5440
	*(*int32)(unsafe.Add(a, _consts[90])) = 1363
	m.StepsLeft = b
	return
}
func Fn9486(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, f, q, g, r, d, s, h int32
	var e, i int64
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j <= 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 1313231360 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1178881536 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+348)) = 0
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+304)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = c
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(c)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	o = base.I32_div_s(n, int32(2))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if p != 0 {
		goto g
	}
	f = 20
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+368)))
	if q == 1 {
		goto i
	}
j:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+328)) = uint16(d)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+364)) = d
	if 9223372036854775809 <= uint64(l1) {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	i = l1
m:
	h = l2 + 312
	m.StepsLeft = b - 1
	Fn9518(m, h, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, h)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	Fn9548(m, l0+8, l2+24, l3)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	m.StepsLeft = b
	return
g:
	f = o
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	if g != 25542640 {
		goto n
	}
o:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+368)) = uint8(r)
	goto j
n:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto o
k:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(s)
	i = 0 - l1
	goto m
}
func Fn9720(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, f, j, g, e, d int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c - 1
	b = Fn1061(m, 56)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = c - 1
	Fn1062(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5635
	m.StepsLeft = c
	return b
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5633
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5634
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 127
	m.StepsLeft = c - 1
	g = Fn1061(m, 1524)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if g == f {
		goto d
	}
	e = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = e + g
	h = 2147483649
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	if 1487 < uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+36))) = 2147483649
	e = e + 48
	goto f
}
func Fn9745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, p, ao, E, q, ap, F, g, r, s, G, t, H, h, I, J int32
	var K, L, aq, N, u, O, i, v, P, Q, R, ar, as, S, T, U int32
	var d, j, w, at, x, e, au, V, y, av, W, k, X, Y, z, Z int32
	var A, aa, l, B, ab, n, ac, ad, ae, af, aw, ag, C, ah, o, D int32
	var ai, ax, ay, aj, ak, al, am, f, an int32
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p <= c {
		d = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if E&2 != 0 {
		goto e
	}
	q = ao
f:
	if q == 0 {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = base.I32_extend16_s(E)
	if F < 0 {
		goto g
	}
	g = F >> 5
h:
	if 2 <= g {
		goto i
	}
	r = g
j:
	s = q + r<<1
	G = g - r
	if p < G {
		goto k
	}
	t = G
l:
	if t < 0 {
		goto m
	}
	if g < 3 {
		d = c
		goto a
	}
	i = s
	v = t
	P = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	if v == Q {
		goto c
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ar&-1024 != 55296 {
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if as&64512 != 56320 {
		goto c
	}
	S = -2
	T = 4
o:
	U = S + v
	if U != 0 {
		i = T + i
		v = U
		P = R
		goto n
	}
	d = R
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < j {
		goto p
	}
	an = d
q:
	m.StepsLeft = b
	return an
e:
	q = l0 + 10
	goto f
g:
	g = ap
	goto h
i:
	r = 2
	goto j
k:
	t = p
	goto l
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if H == 0 {
		d = c
		goto a
	}
	h = s
	I = H
	J = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = h + 2
	L = J + 1
	if I&64512 != 55296 {
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aq&64512 == 56320 {
		goto t
	}
	N = K
u:
	u = N
v:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		h = u
		I = O
		J = L
		goto r
	}
	d = L
	goto a
s:
	u = K
	goto v
t:
	N = h + 4
	goto u
c:
	S = -1
	T = 2
	goto o
p:
	w = l0 + 4
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = at + 1
	e = 0
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if V&2 != 0 {
		goto w
	}
	y = au
x:
	if y == 0 {
		f = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	W = base.I32_extend16_s(V)
	if W < 0 {
		goto y
	}
	k = W >> 5
z:
	if x < k {
		goto A
	}
	X = k
B:
	Y = 0
	if Y <= x {
		goto C
	}
	z = Y
D:
	Z = k - z
	if j < Z {
		goto E
	}
	A = Z
F:
	aa = 0
	if aa <= j {
		goto G
	}
	l = aa
H:
	if l < -1 {
		f = e
		goto b
	}
	B = y + z<<1
	if l < 0 {
		goto I
	}
	if l == 0 {
		f = e
		goto b
	}
	o = B
	D = A
	ai = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 1 {
		goto d
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ax&-1024 != 55296 {
		goto d
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if ay&64512 != 56320 {
		goto d
	}
	aj = 4
	ak = -2
K:
	al = ai + 1
	am = D + ak
	if am != 0 {
		o = o + aj
		D = am
		ai = al
		goto J
	}
	f = al
b:
	an = f + d
	goto q
w:
	y = l0 + 10
	goto x
y:
	k = av
	goto z
A:
	X = x
	goto B
C:
	z = X
	goto D
E:
	A = j
	goto F
G:
	l = A
	goto H
I:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if ab == 0 {
		f = e
		goto b
	}
	n = B
	ac = ab
	ad = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = n + 2
	af = ad + 1
	if ac&64512 != 55296 {
		goto M
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if aw&64512 == 56320 {
		goto N
	}
	ag = ae
O:
	C = ag
P:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ah != 0 {
		n = C
		ac = ah
		ad = af
		goto L
	}
	f = af
	goto b
M:
	C = ae
	goto P
N:
	ag = n + 4
	goto O
d:
	aj = 2
	ak = -1
	goto K
}
func Fn9765(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b
	return l0
}
func Fn9801(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b
	return l0
}
func Fn9803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, C, D, k, E, l, F, n, G, H, o, I, p, J, q int32
	var K, L, r, N, s, O, t, P, u, d, c, e, v, w, f, x int32
	var y, Q, g, z, R, h, A, S, B int32
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25887744
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887700
	i = 4
	j = l0 - i
	*(*int32)(unsafe.Add(a, uint32(j))) = 25887648
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if C&i == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+276))
		k = D - 4
		E = *(*int32)(unsafe.Add(a, uint32(k)))
		l = E - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+276))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 25837860
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if G&4 == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		o = H - 4
		I = *(*int32)(unsafe.Add(a, uint32(o)))
		p = I - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+196))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 25837860
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if K&4 == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		r = L - 4
		N = *(*int32)(unsafe.Add(a, uint32(r)))
		s = N - 1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		if s != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+132))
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if P == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		}
	}
	d = l0 + 40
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
func Fn9851(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, q, g, r, h, s, i, t, j, u int32
	var k, v, l, w int32
	_, _, _, _, _, _, _, _, _ = o, p, q, r, s, t, u, v, w
	n = m.G0
	c = n - 48
	m.G0 = c
	switch l0 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	default:
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return
b:
	l = 25889588
	m.StepsLeft = a - 1
	w = Fn8749(m, l1, l, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	goto a
j:
	k = 25889850
	m.StepsLeft = a - 1
	v = Fn8749(m, l1, k, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = k
	goto a
i:
	j = 25889822
	m.StepsLeft = a - 1
	u = Fn8749(m, l1, j, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = j
	goto a
h:
	i = 25889766
	m.StepsLeft = a - 1
	t = Fn8749(m, l1, i, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	goto a
g:
	h = 25889732
	m.StepsLeft = a - 1
	s = Fn8749(m, l1, h, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h
	goto a
f:
	g = 25889686
	m.StepsLeft = a - 1
	r = Fn8749(m, l1, g, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	goto a
e:
	f = 25889654
	m.StepsLeft = a - 1
	q = Fn8749(m, l1, f, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	goto a
d:
	e = 25889632
	m.StepsLeft = a - 1
	p = Fn8749(m, l1, e, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	goto a
c:
	d = 25889608
	m.StepsLeft = a - 1
	o = Fn8749(m, l1, d, 0, -1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	goto a
}
func Fn9893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, f, c, h, g, o, d, G, u, v, H, e, p, i int32
	var w, I, x, J, K, q, L, N, O, P, Q, y, z, R, S, T int32
	var U, A, V, W, X, Y, Z, j, k, aa, ab, B, ac, r, s, C int32
	var D, ad, E int32
	var F, ae int64
	_, _ = L, P
	l = 0
	n = m.G0
	t = -64
	f = n + t
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n + -47
	c = n + -56
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_wrap_i64(F)
	g = base.I32_wrap_i64(int64(uint64(F) >> 32))
	o = m.G0
	d = o + t
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < G {
		goto a
	}
	u = 0
	if h|base.B2i32(g == u) != 0 {
		goto f
	}
	v = u
g:
	if v == 0 {
		goto h
	}
	if g < 0 {
		goto i
	}
	e = g
j:
	if e <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	w = p + i
	if w == h {
		goto k
	}
	if base.B2i32(uint32(h) < uint32(p))|base.B2i32(uint32(w) <= uint32(h)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < K-i {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o + -47
	m.StepsLeft = b - 1
	L = Fn8440(m, o+-56, h, e, l2)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	P = Fn8440(m, c, N, O, l2)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Q == q {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d - -64
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < X {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g <= 34 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, g+12)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	ae = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == 25542640) == B {
		goto n
	}
o:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	r = g
	s = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	m.StepsLeft = b - 1
	Fn9895(m, s, Y, l0+60)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if C&1 != 0 {
		goto p
	}
	if C == 0 {
		goto c
	}
	D = 16
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ad == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f - -64
	m.StepsLeft = b
	return
f:
	v = base.B2i32(-1 <= g)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
i:
	m.StepsLeft = b - 1
	H = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	e = H
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(I-i <= e) {
		x = e + i
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
		J = 0
		*(*uint8)(unsafe.Add(a, uint32(x+p))) = uint8(J)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
b:
	z = 0
	m.StepsLeft = b - 1
	R = Fn8438(m, c, e+i+1, z, l2)
	a = m.M
	b = m.StepsLeft
	if R == z {
		goto a
	}
	if e != 0 {
		goto r
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+52))
	A = U + e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(V+A))) = uint8(W)
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, S+T, h, e)
	goto s
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 34
	s = Z
	goto d
m:
	r = g
	s = k
	goto d
n:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	D = 65808
	goto q
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, f, q, r, d, s, c, t, u, g, b, h, i, j int32
	var v, w, k, x, y, z, l, n, A int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&112|base.B2i32(p != 1) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q != 0 {
		goto d
	}
	d = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	n = 1024
g:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n | A
f:
	return
b:
	c = e & -128
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch u {
	case 0:
		goto h
	default:
	case 5, 7:
		goto a
	case 6:
		goto i
	}
c:
	l = c | 64
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = 2592
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = f - r + 1
	goto e
a:
	g = l0 + 9
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if 2 <= b {
		goto k
	}
	i = b
	j = g
l:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[96]))))
	k = 1
	x = w - k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y - z + k
	l = c
	goto j
h:
	if c&255 != 0 {
		goto a
	}
	goto c
i:
	if c&255 != 0 {
		goto c
	}
	goto a
k:
	h = b - 1
	if h != 0 {
		goto m
	}
n:
	i = 1
	j = l0 + b + 8
	goto l
m:
	base.MemoryFill(m, g, int32(9), h)
	goto n
}
func Fn9940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, A, o, p, i, f, d, q, r, B, g, s, C, D, E int32
	var j, k, t, u, l, v, w, F, x, y, e, n, G, H, I, h int32
	c = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < z {
		h = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	m.StepsLeft = b - 1
	Fn9937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = p
	if 0 < p {
		h = c
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i == 0 {
		e = c
		goto b
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if f <= 0 {
		e = c
		goto b
	}
	if 4 <= uint32(f) {
		goto e
	}
	t = c
	u = c
f:
	l = i + u<<2
	v = f & 3
	w = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	x = w + base.B2i32(F != 0)
	y = v - 1
	if y != 0 {
		l = l + 4
		v = y
		w = x
		goto g
	}
	e = x
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if n == 0 {
		h = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto h
	}
	h = e + 1
a:
	m.StepsLeft = b
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
e:
	d = i
	q = c
	r = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	s = 4
	C = *(*int32)(unsafe.Add(a, uint32(d+s)))
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = q + base.B2i32(B != g) + base.B2i32(C != g) + base.B2i32(D != g) + base.B2i32(E != g)
	k = r + s
	if f&32764 != k {
		d = d + 16
		q = j
		r = k
		goto i
	}
	if f&3 == 0 {
		e = j
		goto b
	}
	t = j
	u = k
	goto f
h:
	m.StepsLeft = b
	return e + 2
}
func Fn9989(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, d, q, r, s, t, e, u, f, v, g, w, x, h int32
	var y, i, z, j, A, B, k, C, l, D, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893160
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 25837860
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if s&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		e = t - 4
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		f = u - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			g = v - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if w&4 == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		h = x - 4
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		i = y - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			j = z - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		l = C - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			n = D - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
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
func Fn10014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, i, p, f, c, g, q, j, r, s, k, d, l, n, e int32
	var t, u, v, w, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	h = 0
	m.StepsLeft = b - 1
	i = Fn899(m, l1, 25908772, 25908852, h)
	a = m.M
	b = m.StepsLeft
	if i == h {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if p != 2147483647 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s < 2 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b
	return
b:
	if l1 == 0 {
		goto g
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b - 1
	Fn8930(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	m.StepsLeft = b - 1
	Fn8933(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(t)
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k != 0 {
		e = k
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto j
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25857440
	m.StepsLeft = b - 1
	n = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n == l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8
	e = d
	goto a
f:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto k
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4771
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q <= g {
		goto l
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	e = c
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
l:
	m.StepsLeft = b - 1
	j = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn10045(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b
	return l0
}
func Fn10166(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, p, E, b, q, r, s, t, d, F, i, j, G, f, u, g int32
	var H, k, l, I, v, w, x, y, n, o, z, A, B, C, D, h int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&1 != 0 {
		goto b
	}
	if e&1 != 0 {
		h = 255
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < 0 {
		goto c
	}
	b = e >> 5
d:
	q = b & (b >> 31)
	r = b - q
	if b < r {
		goto e
	}
	s = r
f:
	t = 0
	if t <= b {
		goto g
	}
	d = t
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = base.I32_extend16_s(p)
	if i&2 != 0 {
		goto i
	}
	j = F
j:
	if j == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < 0 {
		goto l
	}
	f = i >> 5
m:
	u = 0
	if u < f {
		goto n
	}
	g = u
o:
	H = base.B2i32(d < g)
	k = base.B2i32(g < d) - H
	if d < g {
		goto p
	}
	l = g
q:
	if l <= 0 {
		h = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto r
	}
	v = I
s:
	w = q<<1 + v
	x = j + f>>31&f<<1
	if w == x {
		h = k
		goto a
	}
	y = l + 1
	n = w
	o = x
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if z == A {
		goto u
	}
	h = int32(uint32(z-A)>>15) | 1
a:
	m.StepsLeft = c
	return base.I32_extend8_s(h)
b:
	m.StepsLeft = c
	return base.I32_extend8_s((e ^ -1) & 1)
c:
	b = E
	goto d
e:
	s = b
	goto f
g:
	d = s
	goto h
i:
	j = l1 + 6
	goto j
k:
	m.StepsLeft = c
	return base.I32_extend8_s(base.B2i32(d != 0))
l:
	f = G
	goto m
n:
	g = f
	goto o
p:
	l = d
	goto q
r:
	v = l0 + 6
	goto s
u:
	B = 2
	C = 1
	D = y - C
	if C < D {
		y = D
		n = n + B
		o = o + B
		goto t
	}
	h = k
	goto a
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, f, g, l, n, o, h, i, p, j, q int32
	var d, e int64
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		m.StepsLeft = b - 1
		l = Fn9558(m, f, c+12, l3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25872580
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25879608
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 2
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
		n = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(n)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
		m.StepsLeft = b - 1
		Fn9333(m, l0+8, l1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
		o = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 0 < o {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			if int32(1)<<(uint(h)%32)&38 != 0 {
				i = base.B2i32(uint32(h) <= 5)
			} else {
				i = 0
			}
			if i != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25872580
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25879608
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 2
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		p = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(p)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
		m.StepsLeft = b - 1
		Fn9333(m, l0+8, l1)
		a = m.M
		b = m.StepsLeft
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
		q = *(*int32)(unsafe.Add(a, uint32(l3)))
		if j < q {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25896072
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
}
func Fn10186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, g, t, u, c, h, l, v, n, d, o, i, w, p, j int32
	var e, k, x, q, r, y, z, A int32
	_ = A
	s = m.G0
	f = s - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if i == 0 {
		goto a
	}
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p == 0 {
		goto a
	}
	j = p
	e = l2
	k = i + 4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+121)))
	if x != 0 {
		goto f
	}
	q = e
g:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		j = r
		e = q
		k = k + 4
		goto e
	}
a:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	goto b
h:
	m.StepsLeft = b - 1
	A = Fn8750(m, l0, j+4, 0)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if c == 0 {
		goto i
	}
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = h + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	if v != 0 {
		h = l
		goto j
	}
	n = 1
	d = (l - 2) >> (uint(n) % 32)
	if d <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	o = 65512
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + n
	goto c
k:
	o = d<<5 | 8
	goto l
f:
	if e == 0 {
		goto h
	}
	q = e - 1
	goto g
}
func Fn10400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Q, z, h, A, R, c, B, S, C, T, i, D, U, n, o int32
	var V, d, p, E, q, F, W, X, Y, G, Z, j, H, aa, r, s int32
	var ab, e, t, I, u, J, ac, ad, K, ae, k, L, af, v, w, ag int32
	var f, x, N, y, O, ah, P, ai, aj, ak, al, l int32
	g = 0
	Q = m.G0
	z = 256
	h = Q - z
	m.G0 = h
	A = l0 + 12
	m.StepsLeft = b - 1
	Fn8965(m, A, h, z, l2)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < R {
		l = g
	} else {
		m.StepsLeft = b - 1
		c = Fn1061(m, 580)
		a = m.M
		b = m.StepsLeft
		if c == 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 7
			l = g
		} else {
			B = 0
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
			*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(B)
			*(*int32)(unsafe.Add(a, uint32(c)+332)) = 25543456
			S = 2
			*(*uint16)(unsafe.Add(a, uint32(c)+184)) = uint16(S)
			*(*int32)(unsafe.Add(a, uint32(c)+180)) = 25837860
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25901288
			*(*int32)(unsafe.Add(a, uint32(c))) = 25901268
			C = c + 332
			T = m.G0
			i = T - 32
			m.G0 = i
			D = *(*int32)(unsafe.Add(a, _consts[97]))
			if D == 0 {
				*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
				m.StepsLeft = b - 1
				U = Fn8475(m, i+28)
				a = m.M
				b = m.StepsLeft
				n = U
			} else {
				n = D
			}
			if C == n {
			} else {
				o = c + 336
				V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
				if V != 2 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(C)+28))
					if d == 0 {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(d)+8))
						E = 0
						if base.B2i32(p == E)|base.B2i32(p == 25542640) == E {
							m.StepsLeft = b - 1
							Fn1062(m, p)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						q = *(*int32)(unsafe.Add(a, uint32(d)+4))
						F = 0
						if base.B2i32(q == F)|base.B2i32(q == 25542640) == F {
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
				W = 0
				*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(W)
				m.StepsLeft = b - 1
				Fn8478(m, o, n+4)
				a = m.M
				b = m.StepsLeft
			}
			m.G0 = i + 32
			X = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(X)
			*(*int32)(unsafe.Add(a, uint32(c)+508)) = 25543456
			Y = 2
			*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(Y)
			*(*int32)(unsafe.Add(a, uint32(c)+368)) = 25837860
			G = c + 508
			Z = m.G0
			j = Z - 32
			m.G0 = j
			H = *(*int32)(unsafe.Add(a, _consts[97]))
			if H == 0 {
				*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
				m.StepsLeft = b - 1
				aa = Fn8475(m, j+28)
				a = m.M
				b = m.StepsLeft
				r = aa
			} else {
				r = H
			}
			if G == r {
			} else {
				s = c + 512
				ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				if ab != 2 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(G)+28))
					if e == 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(e)+8))
						I = 0
						if base.B2i32(t == I)|base.B2i32(t == 25542640) == I {
							m.StepsLeft = b - 1
							Fn1062(m, t)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						u = *(*int32)(unsafe.Add(a, uint32(e)+4))
						J = 0
						if base.B2i32(u == J)|base.B2i32(u == 25542640) == J {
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
				ac = 0
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ac)
				m.StepsLeft = b - 1
				Fn8478(m, s, r+4)
				a = m.M
				b = m.StepsLeft
			}
			m.G0 = j + 32
			ad = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+548)) = uint8(ad)
			*(*int32)(unsafe.Add(a, uint32(c)+544)) = 25543456
			K = c + 544
			ae = m.G0
			k = ae - 32
			m.G0 = k
			L = *(*int32)(unsafe.Add(a, _consts[97]))
			if L == 0 {
				*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
				m.StepsLeft = b - 1
				af = Fn8475(m, k+28)
				a = m.M
				b = m.StepsLeft
				v = af
			} else {
				v = L
			}
			if K == v {
			} else {
				w = c + 548
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				if ag != 2 {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(K)+28))
					if f == 0 {
					} else {
						x = *(*int32)(unsafe.Add(a, uint32(f)+8))
						N = 0
						if base.B2i32(x == N)|base.B2i32(x == 25542640) == N {
							m.StepsLeft = b - 1
							Fn1062(m, x)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						y = *(*int32)(unsafe.Add(a, uint32(f)+4))
						O = 0
						if base.B2i32(y == O)|base.B2i32(y == 25542640) == O {
							m.StepsLeft = b - 1
							Fn1062(m, y)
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
				ah = 0
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ah)
				m.StepsLeft = b - 1
				Fn8478(m, w, v+4)
				a = m.M
				b = m.StepsLeft
			}
			m.G0 = k + 32
			P = 0
			m.StepsLeft = b - 1
			Fn10401(m, c+16, A, h, l2, P)
			a = m.M
			b = m.StepsLeft
			ai = *(*int32)(unsafe.Add(a, uint32(l2)))
			if P < ai {
				aj = *(*int32)(unsafe.Add(a, uint32(c)))
				ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
				m.StepsLeft = b - 1
				m.T0[ak].(func(*base.Module, int32))(m, c)
				a = m.M
				b = m.StepsLeft
				l = g
			} else {
				al = *(*int32)(unsafe.Add(a, uint32(c)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
				l = c
			}
		}
	}
	m.G0 = h + 256
	m.StepsLeft = b
	return l
}
func Fn10488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, cf, n, d, al, k, y, o, cg, f, p, ch, z, ci, am, an int32
	var A, cj, B, q, ck, ao, ap, cl, aq, cm, C, r, ar, cn, as, co int32
	var cp, h, cq, D, E, at, F, e, au, l, s, cr, g, t, cs, G int32
	var ct, av, aw, H, cu, I, u, cv, ax, ay, cw, az, cx, J, v, aA int32
	var cy, aB, cz, cA, i, cB, K, j, aC, aD, cC, cD, aE, aF, cE, cF int32
	var aG, cG, aH, cH, b, w, cI, aI, aJ, aK, L, aL, aM, aN, aO, N int32
	var aP, aQ, aR, aS, O, aT, aU, aV, aW, P, aX, aY, aZ, a0, Q, a1 int32
	var a2, a3, a4, R, a5, a6, a7, a8, S, a9, ba, bb, bc, T, bd, be int32
	var bf, bg, U, bh, bi, bj, bk, V, bl, bm, bn, bo, W, bp, bq, br int32
	var bs, X, bt, bu, bv, bw, Y, bx, by, bz, bA, Z, bB, bC, bD, bE int32
	var aa, bF, bG, bH, bI, ab, bJ, bK, bL, bM, ac, bN, bO, bP, bQ, ad int32
	var bR, bS, bT, bU, ae, bV, bW, bX, bY, af, bZ, b0, b1, b2, ag, b3 int32
	var b4, b5, b6, ah, b7, ai, cJ, b8, b9, ca, aj, cb, cc, cd, cK, cL int32
	var cM, ak, cN, cO, cP, ce int32
	_, _, _, _ = cl, cq, cw, cB
	x = 0
	cf = m.G0
	n = cf - 16
	m.G0 = n
	if l4 <= x {
		goto c
	}
	d = l2
	al = -1
	k = x
	y = x
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = 0
	cg = m.G0
	f = cg - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p&17 != 0 {
		z = o
		goto d
	}
	if p&2 != 0 {
		z = l0 + 6
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = ch
d:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < 0 {
		goto j
	}
	am = p >> 5
k:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = base.I32_extend16_s(an)
	if an&17 != 0 {
		B = o
		goto e
	}
	if A&2 != 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = cj
e:
	q = 0
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A < q {
		goto m
	}
	ao = A >> 5
n:
	ap = 0
	m.StepsLeft = c - 1
	cl = Fn8901(m, z+l1<<1, am-l1, B, ao, ap, f+12, f+8)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if C < ap {
		goto o
	}
	r = C >> 5
p:
	if aq != r {
		goto q
	}
r:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = cp
a:
	m.G0 = f + 16
	cq = base.B2i32(k < h)
	if k < h {
		goto s
	}
	D = k
t:
	if k < h {
		goto u
	}
	E = al
v:
	at = y + 1
	if l4 != at {
		d = d - -64
		al = E
		k = D
		y = at
		goto i
	}
	F = 0
	e = l3
	au = E
	l = D
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = 0
	cr = m.G0
	g = cr - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t&17 != 0 {
		G = s
		goto f
	}
	if t&2 != 0 {
		G = l0 + 6
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = cs
f:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t < 0 {
		goto x
	}
	av = t >> 5
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	H = base.I32_extend16_s(aw)
	if aw&17 != 0 {
		I = s
		goto g
	}
	if H&2 != 0 {
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = cu
g:
	u = 0
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H < u {
		goto A
	}
	ax = H >> 5
B:
	ay = 0
	m.StepsLeft = c - 1
	cw = Fn8901(m, G+l1<<1, av-l1, I, ax, ay, g+12, g+8)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if J < ay {
		goto C
	}
	v = J >> 5
D:
	if az != v {
		goto E
	}
F:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = cA
b:
	m.G0 = g + 16
	cB = base.B2i32(l < i)
	if l < i {
		goto G
	}
	K = l
H:
	if l < i {
		goto I
	}
	j = au
J:
	aC = F + 1
	if l4 != aC {
		F = aC
		e = e - -64
		au = j
		l = K
		goto w
	}
	if j < 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l5)))
	cC = *(*int32)(unsafe.Add(a, uint32(aD-4)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 25874964 {
		goto K
	}
	aE = j
L:
	if j == 13 {
		goto M
	}
	aF = j
N:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+140)))
	if cE&8 != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+124)))
	if aG == 127 {
		goto Q
	}
	ak = aG
R:
	*(*uint8)(unsafe.Add(a, uint32(l5)+102)) = uint8(ak)
	cN = ak + 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+124)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+140)))
	cP = cO & 244
	*(*uint8)(unsafe.Add(a, uint32(l5)+140)) = uint8(cP)
	ce = l1 + K
S:
	m.G0 = n + 16
	m.StepsLeft = c
	return ce
c:
	ce = 0 - l1
	goto S
j:
	am = ci
	goto k
l:
	B = d + 6
	goto e
m:
	ao = ck
	goto n
o:
	r = cm
	goto p
q:
	if r == 0 {
		h = q
		goto a
	}
	ar = r - 1
	if aq != ar {
		h = q
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&2 != 0 {
		goto T
	}
	as = cn
U:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1+as))))
	if co != 46 {
		h = q
		goto a
	}
	goto r
T:
	as = d + 6
	goto U
s:
	D = h
	goto t
u:
	E = y
	goto v
x:
	av = ct
	goto y
z:
	I = e + 6
	goto g
A:
	ax = cv
	goto B
C:
	v = cx
	goto D
E:
	if v == 0 {
		i = u
		goto b
	}
	aA = v - 1
	if az != aA {
		i = u
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J&2 != 0 {
		goto V
	}
	aB = cy
W:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1+aB))))
	if cz != 46 {
		i = u
		goto b
	}
	goto F
V:
	aB = e + 6
	goto W
G:
	K = i
	goto H
I:
	j = F
	goto J
K:
	aE = 6
	goto L
M:
	aF = aE
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	m.StepsLeft = c - 1
	m.T0[cF].(func(*base.Module, int32, int32))(m, l5, n+12)
	a = m.M
	c = m.StepsLeft
	goto P
Q:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+124)) = uint8(cG)
	aH = 24
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+124)))
	b = base.I32_extend8_s(cH)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+100)))
	cI = base.B2i32(base.I32_extend8_s(w) <= b)
	aI = 127
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+101)))
	aK = base.I32_extend8_s(aJ)
	if base.I32_extend8_s(w) <= b {
		goto Y
	}
	L = w
Z:
	aL = base.B2i32(b < aK) & base.B2i32(aK < base.I32_extend8_s(L))
	if aL != 0 {
		goto aa
	}
	aM = 0 - (cI | base.B2i32(w == aI))
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+102)))
	aO = base.I32_extend8_s(aN)
	if aL != 0 {
		goto ac
	}
	N = L
ad:
	aP = base.B2i32(b < aO) & base.B2i32(aO < base.I32_extend8_s(N))
	if aP != 0 {
		goto ae
	}
	aQ = aM
af:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+103)))
	aS = base.I32_extend8_s(aR)
	if aP != 0 {
		goto ag
	}
	O = N
ah:
	aT = base.B2i32(b < aS) & base.B2i32(aS < base.I32_extend8_s(O))
	if aT != 0 {
		goto ai
	}
	aU = aQ
aj:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+104)))
	aW = base.I32_extend8_s(aV)
	if aT != 0 {
		goto ak
	}
	P = O
al:
	aX = base.B2i32(b < aW) & base.B2i32(aW < base.I32_extend8_s(P))
	if aX != 0 {
		goto am
	}
	aY = aU
an:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	a0 = base.I32_extend8_s(aZ)
	if aX != 0 {
		goto ao
	}
	Q = P
ap:
	a1 = base.B2i32(b < a0) & base.B2i32(a0 < base.I32_extend8_s(Q))
	if a1 != 0 {
		goto aq
	}
	a2 = aY
ar:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+106)))
	a4 = base.I32_extend8_s(a3)
	if a1 != 0 {
		goto as
	}
	R = Q
at:
	a5 = base.B2i32(b < a4) & base.B2i32(a4 < base.I32_extend8_s(R))
	if a5 != 0 {
		goto au
	}
	a6 = a2
av:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+107)))
	a8 = base.I32_extend8_s(a7)
	if a5 != 0 {
		goto aw
	}
	S = R
ax:
	a9 = base.B2i32(b < a8) & base.B2i32(a8 < base.I32_extend8_s(S))
	if a9 != 0 {
		goto ay
	}
	ba = a6
az:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+108)))
	bc = base.I32_extend8_s(bb)
	if a9 != 0 {
		goto aA
	}
	T = S
aB:
	bd = base.B2i32(b < bc) & base.B2i32(bc < base.I32_extend8_s(T))
	if bd != 0 {
		goto aC
	}
	be = ba
aD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+109)))
	bg = base.I32_extend8_s(bf)
	if bd != 0 {
		goto aE
	}
	U = T
aF:
	bh = base.B2i32(b < bg) & base.B2i32(bg < base.I32_extend8_s(U))
	if bh != 0 {
		goto aG
	}
	bi = be
aH:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	bk = base.I32_extend8_s(bj)
	if bh != 0 {
		goto aI
	}
	V = U
aJ:
	bl = base.B2i32(b < bk) & base.B2i32(bk < base.I32_extend8_s(V))
	if bl != 0 {
		goto aK
	}
	bm = bi
aL:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+111)))
	bo = base.I32_extend8_s(bn)
	if bl != 0 {
		goto aM
	}
	W = V
aN:
	bp = base.B2i32(b < bo) & base.B2i32(bo < base.I32_extend8_s(W))
	if bp != 0 {
		goto aO
	}
	bq = bm
aP:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+112)))
	bs = base.I32_extend8_s(br)
	if bp != 0 {
		goto aQ
	}
	X = W
aR:
	bt = base.B2i32(b < bs) & base.B2i32(bs < base.I32_extend8_s(X))
	if bt != 0 {
		goto aS
	}
	bu = bq
aT:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	bw = base.I32_extend8_s(bv)
	if bt != 0 {
		goto aU
	}
	Y = X
aV:
	bx = base.B2i32(b < bw) & base.B2i32(bw < base.I32_extend8_s(Y))
	if bx != 0 {
		goto aW
	}
	by = bu
aX:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+114)))
	bA = base.I32_extend8_s(bz)
	if bx != 0 {
		goto aY
	}
	Z = Y
aZ:
	bB = base.B2i32(b < bA) & base.B2i32(bA < base.I32_extend8_s(Z))
	if bB != 0 {
		goto a0
	}
	bC = by
a1:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+115)))
	bE = base.I32_extend8_s(bD)
	if bB != 0 {
		goto a2
	}
	aa = Z
a3:
	bF = base.B2i32(b < bE) & base.B2i32(bE < base.I32_extend8_s(aa))
	if bF != 0 {
		goto a4
	}
	bG = bC
a5:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+116)))
	bI = base.I32_extend8_s(bH)
	if bF != 0 {
		goto a6
	}
	ab = aa
a7:
	bJ = base.B2i32(b < bI) & base.B2i32(bI < base.I32_extend8_s(ab))
	if bJ != 0 {
		goto a8
	}
	bK = bG
a9:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+117)))
	bM = base.I32_extend8_s(bL)
	if bJ != 0 {
		goto ba
	}
	ac = ab
bb:
	bN = base.B2i32(b < bM) & base.B2i32(bM < base.I32_extend8_s(ac))
	if bN != 0 {
		goto bc
	}
	bO = bK
bd:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+118)))
	bQ = base.I32_extend8_s(bP)
	if bN != 0 {
		goto be
	}
	ad = ac
bf:
	bR = base.B2i32(b < bQ) & base.B2i32(bQ < base.I32_extend8_s(ad))
	if bR != 0 {
		goto bg
	}
	bS = bO
bh:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+119)))
	bU = base.I32_extend8_s(bT)
	if bR != 0 {
		goto bi
	}
	ae = ad
bj:
	bV = base.B2i32(b < bU) & base.B2i32(bU < base.I32_extend8_s(ae))
	if bV != 0 {
		goto bk
	}
	bW = bS
bl:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+120)))
	bY = base.I32_extend8_s(bX)
	if bV != 0 {
		goto bm
	}
	af = ae
bn:
	bZ = base.B2i32(b < bY) & base.B2i32(bY < base.I32_extend8_s(af))
	if bZ != 0 {
		goto bo
	}
	b0 = bW
bp:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+121)))
	b2 = base.I32_extend8_s(b1)
	if bZ != 0 {
		goto bq
	}
	ag = af
br:
	b3 = base.B2i32(b < b2) & base.B2i32(b2 < base.I32_extend8_s(ag))
	if b3 != 0 {
		goto bs
	}
	b4 = b0
bt:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+122)))
	b6 = base.I32_extend8_s(b5)
	if b3 != 0 {
		goto bu
	}
	ah = ag
bv:
	b7 = base.B2i32(b < b6) & base.B2i32(b6 < base.I32_extend8_s(ah))
	if b7 != 0 {
		goto bw
	}
	ai = b4
bx:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+123)))
	b8 = base.I32_extend8_s(cJ)
	if b7 != 0 {
		goto by
	}
	b9 = ah
bz:
	if b8 < base.I32_extend8_s(b9) {
		goto bA
	}
	ca = ai
bB:
	if b < b8 {
		goto bC
	}
	aj = ai
bD:
	if 0 <= aj {
		goto bE
	}
h:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+124)))
	cL = cK + 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+124)) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+124)))
	ak = cM
	goto R
Y:
	L = aI
	goto Z
aa:
	aM = 1
	goto ab
ac:
	N = aJ
	goto ad
ae:
	aQ = 2
	goto af
ag:
	O = aN
	goto ah
ai:
	aU = 3
	goto aj
ak:
	P = aR
	goto al
am:
	aY = 4
	goto an
ao:
	Q = aV
	goto ap
aq:
	a2 = 5
	goto ar
as:
	R = aZ
	goto at
au:
	a6 = 6
	goto av
aw:
	S = a3
	goto ax
ay:
	ba = 7
	goto az
aA:
	T = a7
	goto aB
aC:
	be = 8
	goto aD
aE:
	U = bb
	goto aF
aG:
	bi = 9
	goto aH
aI:
	V = bf
	goto aJ
aK:
	bm = 10
	goto aL
aM:
	W = bj
	goto aN
aO:
	bq = 11
	goto aP
aQ:
	X = bn
	goto aR
aS:
	bu = 12
	goto aT
aU:
	Y = br
	goto aV
aW:
	by = 13
	goto aX
aY:
	Z = bv
	goto aZ
a0:
	bC = 14
	goto a1
a2:
	aa = bz
	goto a3
a4:
	bG = 15
	goto a5
a6:
	ab = bD
	goto a7
a8:
	bK = 16
	goto a9
ba:
	ac = bH
	goto bb
bc:
	bO = 17
	goto bd
be:
	ad = bL
	goto bf
bg:
	bS = 18
	goto bh
bi:
	ae = bP
	goto bj
bk:
	bW = 19
	goto bl
bm:
	af = bT
	goto bn
bo:
	b0 = 20
	goto bp
bq:
	ag = bX
	goto br
bs:
	b4 = 21
	goto bt
bu:
	ah = b1
	goto bv
bw:
	ai = 22
	goto bx
by:
	b9 = b5
	goto bz
bA:
	ca = 23
	goto bB
bC:
	aj = ca
	goto bD
bE:
	cb = 1
	cc = b + cb
	*(*uint8)(unsafe.Add(a, uint32(l5)+124)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(aj+(l5+100)))) = uint8(cc)
	cd = aH - cb
	if cd != 0 {
		aH = cd
		goto X
	}
	goto h
	goto h
}
func Fn10516(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, t, u, i, I, J, j, K, L, k, N, O, l, P, Q int32
	var c, d, R, v, e, S, w, T, U, x, V, y, W, z, X, f int32
	var n, A, o, B, Y, g, p, C, q, D, Z, h, r, E, s, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25904796
	G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	m.StepsLeft = b - 1
	Fn8591(m, G)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn8591(m, H)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if t != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, t)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if u != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, u)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if i != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		J = *(*int32)(unsafe.Add(a, uint32(I)+4))
		m.StepsLeft = b - 1
		m.T0[J].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if j != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		L = *(*int32)(unsafe.Add(a, uint32(K)+4))
		m.StepsLeft = b - 1
		m.T0[L].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 25905152
	k = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if k != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(k)))
		O = *(*int32)(unsafe.Add(a, uint32(N)+4))
		m.StepsLeft = b - 1
		m.T0[O].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 25905152
	l = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if l != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l)))
		Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
		m.StepsLeft = b - 1
		m.T0[Q].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(c))) = 25897936
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == 0 {
	} else {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if R == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if e == 0 {
	} else {
		S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		if S == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(e)))
			if w == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, w)
				a = m.M
				b = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if T&4 == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(c)+24))
		x = U - 4
		V = *(*int32)(unsafe.Add(a, uint32(x)))
		y = V - 1
		*(*int32)(unsafe.Add(a, uint32(x))) = y
		if y != 0 {
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(c)+24))
			z = W - 4
			if z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25543456
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if X != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if f == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(f)+8))
			A = 0
			if base.B2i32(n == A)|base.B2i32(n == 25542640) == A {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(f)+4))
			B = 0
			if base.B2i32(o == B)|base.B2i32(o == 25542640) == B {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if Y != 2 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if g == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(g)+8))
			C = 0
			if base.B2i32(p == C)|base.B2i32(p == 25542640) == C {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(g)+4))
			D = 0
			if base.B2i32(q == D)|base.B2i32(q == 25542640) == D {
				m.StepsLeft = b - 1
				Fn1062(m, q)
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
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z != 2 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if h == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(h)+8))
			E = 0
			if base.B2i32(r == E)|base.B2i32(r == 25542640) == E {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			s = *(*int32)(unsafe.Add(a, uint32(h)+4))
			F = 0
			if base.B2i32(s == F)|base.B2i32(s == 25542640) == F {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, y, z, A, B, C, D, c, i, j, p, k, l, f, q int32
	var n, E, F, g, G, H, I, o, d, J, r, s, t, u, v, w int32
	var h, K int32
	x = m.G0
	e = x - 32
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if B == 0 {
		goto g
	}
h:
	if l2 != 0 {
		h = l2
		goto b
	}
	o = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(76)))
	m.StepsLeft = b - 1
	d = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	r = 0
	if base.B2i32(J&3 == r)|base.B2i32(o == r) != 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), o)
c:
	if d == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25543456
	if s != 0 {
		goto j
	}
	t = 0
k:
	m.StepsLeft = b - 1
	Fn8478(m, d+8, s+t+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25543456
	if u != 0 {
		goto l
	}
	w = v
m:
	m.StepsLeft = b - 1
	Fn8478(m, d+44, u+w+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25905212
	h = d
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	m.StepsLeft = b - 1
	Fn8594(m, e+28, K, e+16, e+12, 2, l3)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return
f:
	if l2 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D <= 0 {
		goto n
	}
o:
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = g
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4771
	goto h
n:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6326
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	j = i * 12
	if j == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto s
	}
	l = k
t:
	f = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	q = f + 12
	if uint32(q) < uint32(j+l) {
		f = q
		goto u
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(i), float32(0.5)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < F {
		goto e
	}
	g = c
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
r:
	p = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	l = p
	goto t
p:
	if l2 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	h = 0
	goto b
j:
	t = 648
	goto k
l:
	w = 648
	goto m
}
func Fn10619(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, w, G, H, l, x, n, I, g, o, y, p, z, J, K int32
	var h, q, A, r, B, L, N, C, O, j, D, P, s, t, Q, i int32
	var u, E, v, F, R, d, e int32
	var k int64
	_, _ = G, H
	m.StepsLeft = c - 1
	b = Fn1061(m, 840)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f)
		w = 25543456
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
		*(*int32)(unsafe.Add(a, uint32(b))) = 25872636
		m.StepsLeft = c - 1
		G = Fn8480(m, b+4, f, f)
		a = m.M
		c = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
		m.StepsLeft = c - 1
		H = Fn8480(m, b+40, f, f)
		a = m.M
		c = m.StepsLeft
		if b != l0 {
			l = b + 44
			x = 8
			n = b + x
			I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if I != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if g == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(g)+8))
					y = 0
					if base.B2i32(o == y)|base.B2i32(o == 25542640) == y {
						m.StepsLeft = c - 1
						Fn1062(m, o)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(a, uint32(g)+4))
					z = 0
					if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
						m.StepsLeft = c - 1
						Fn1062(m, p)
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
			J = 0
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
			m.StepsLeft = c - 1
			Fn8478(m, n, l0+x)
			a = m.M
			c = m.StepsLeft
			K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			if K != 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+68))
				if h == 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(h)+8))
					A = 0
					if base.B2i32(q == A)|base.B2i32(q == 25542640) == A {
						m.StepsLeft = c - 1
						Fn1062(m, q)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					r = *(*int32)(unsafe.Add(a, uint32(h)+4))
					B = 0
					if base.B2i32(r == B)|base.B2i32(r == 25542640) == B {
						m.StepsLeft = c - 1
						Fn1062(m, r)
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
			L = 0
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
			m.StepsLeft = c - 1
			Fn8478(m, l, l0+44)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		N = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(b))) = 25906540
		C = b + 76
		O = m.G0
		j = O - 32
		m.G0 = j
		D = *(*int32)(unsafe.Add(a, _consts[97]))
		if D == 0 {
			*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
			m.StepsLeft = c - 1
			P = Fn8475(m, j+28)
			a = m.M
			c = m.StepsLeft
			s = P
		} else {
			s = D
		}
		if C == s {
		} else {
			t = b + 80
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			if Q != 2 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(C)+28))
				if i == 0 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(i)+8))
					E = 0
					if base.B2i32(u == E)|base.B2i32(u == 25542640) == E {
						m.StepsLeft = c - 1
						Fn1062(m, u)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					v = *(*int32)(unsafe.Add(a, uint32(i)+4))
					F = 0
					if base.B2i32(v == F)|base.B2i32(v == 25542640) == F {
						m.StepsLeft = c - 1
						Fn1062(m, v)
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
			R = 0
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(R)
			m.StepsLeft = c - 1
			Fn8478(m, t, s+4)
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
		Fn10615(m, b, l0)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn10837(m *base.Module, l0 float64) float64 {
	a := m.M
	var k, G, x, l, aQ, P, H, g, Q, y, R, s, aR, aS, S, T int32
	var U, n, V, z, W, t, aT, aU, X, Y, Z, o, aa int32
	var u, c, ab, ac, aV, aW, aX, ad, ae, af, A, B, ag, d, I, ah float64
	var h, ai, aj, ak, p, al, am, J, an, ao, ap, aq, b, e, ar, as float64
	var at, aY, aZ, a0, a1, a2, a3, a4, au, K, av, aw, a5, q, ax, ay float64
	var v, L, az, aA, C, a6, aB, i, f, aC, aD, aE, a7, a8, a9, ba float64
	var bb, bc, bd, aF, N, aG, aH, be, r, aI, aJ, w, O, aK, aL, D float64
	var bf, aM, j, aN float64
	var aO, E, F, aP int64
	_, _, _, _, _ = aQ, aR, aS, aT, aU
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 2146435072 <= uint32(k) {
		goto j
	}
	u = base.F64_copysign(float64(0.5), l0)
	if uint32(k) <= 1077280767 {
		goto k
	}
	if uint32(k) <= 1082535489 {
		goto l
	}
	if uint32(k) <= 1082536910 {
		goto m
	}
	aN = base.F64_mul(l0, float64(1e+307))
n:
	return aN
j:
	return base.F64_add(l0, l0)
k:
	if base.B2i32(uint32(k) < 1043333120)&base.F64_gt(base.F64_add(l0, float64(1e+307)), float64(1)) != 0 {
		aN = l0
		goto n
	}
	c = base.F64_abs(l0)
	aO = base.I64_reinterpret_f64(c)
	G = base.I32_wrap_i64(int64(uint64(aO) >> 32))
	x = G & -2147483648
	l = G & 2147483647
	if 1078159482 <= uint32(l) {
		goto o
	}
	if 1071001155 <= uint32(l) {
		goto p
	}
	if 1016070143 < uint32(l) {
		goto q
	}
	aX = *(*float64)(unsafe.Add(a, _consts[99]))
	ad = base.F64_add(c, aX)
	b = base.F64_sub(c, base.F64_sub(ad, ad))
a:
	if uint32(k) <= 1072693247 {
		goto r
	}
	return base.F64_mul(u, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
f:
	b = aq
	goto a
g:
	ah = base.F64_mul(d, float64(0.5))
	h = base.F64_mul(d, ah)
	ai = base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ah, ai))
	ak = base.F64_mul(h, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(d, aj))))
	if g == 0 {
		goto s
	}
	p = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(ak, I)), I), h)
	switch g + 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	Q = g << 20
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(Q+1072693248) << 32)
	if uint32(g-57) <= 4294967237 {
		goto v
	}
	if uint32(g) <= 19 {
		goto w
	}
	ao = base.F64_add(p, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-Q)<<32))
	ap = float64(1)
x:
	aq = base.F64_mul(base.F64_add(base.F64_sub(d, ao), ap), am)
	goto f
d:
	ag = base.F64_sub(B, A)
	d = ag
	I = base.F64_sub(base.F64_sub(B, ag), A)
	g = H
	goto g
e:
	if x != 0 {
		goto y
	}
	ae = float64(0.5)
z:
	P = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(c, float64(1.4426950408889634)), ae))
	af = base.F64_convert_i32_s(P)
	A = base.F64_mul(af, float64(1.9082149292705877e-10))
	H = P
	B = base.F64_add(c, base.F64_mul(af, float64(-0.6931471803691238)))
	goto d
o:
	if uint32(l) < 1082535490 {
		goto A
	}
	if 2146435072 <= uint32(l) {
		goto B
	}
	if base.F64_gt(c, float64(709.782712893384)) != 0 {
		aQ = 25936976
		aV = *(*float64)(unsafe.Add(a, _consts[99]))
		aW = *(*float64)(unsafe.Add(a, _consts[99]))
		b = base.F64_mul(aV, aW)
		goto a
	}
A:
	if base.F64_lt(base.F64_add(c, float64(1e-300)), float64(0)) == 0 {
		goto e
	}
	if x != 0 {
		aq = float64(-1)
		goto f
	}
	goto e
B:
	if x != 0 {
		goto C
	}
	ab = c
D:
	if base.I32_wrap_i64(aO)|G&1048575 != 0 {
		goto E
	}
	ac = ab
F:
	b = ac
	goto a
C:
	ab = float64(-1)
	goto D
E:
	ac = base.F64_add(c, c)
	goto F
p:
	if 1072734897 < uint32(l) {
		goto e
	}
	if x != 0 {
		A = float64(-1.9082149292705877e-10)
		H = -1
		B = base.F64_add(c, float64(0.6931471803691238))
		goto d
	}
	A = float64(1.9082149292705877e-10)
	H = 1
	B = base.F64_add(c, float64(-0.6931471803691238))
	goto d
q:
	d = c
	I = float64(0)
	g = 0
	goto g
y:
	ae = float64(-0.5)
	goto z
s:
	b = base.F64_sub(d, base.F64_sub(base.F64_mul(d, ak), h))
	goto a
u:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto G
	}
	al = base.F64_sub(d, p)
	b = base.F64_add(base.F64_add(al, al), float64(1))
	goto a
t:
	b = base.F64_add(base.F64_mul(base.F64_sub(d, p), float64(0.5)), float64(-0.5))
	goto a
G:
	b = base.F64_mul(base.F64_sub(p, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
v:
	J = base.F64_add(base.F64_sub(d, p), float64(1))
	if g == 1024 {
		goto H
	}
	an = base.F64_mul(J, am)
I:
	b = base.F64_add(an, float64(-1))
	goto a
H:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto I
w:
	ao = p
	ap = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(g)%32))) << 32)
	goto x
r:
	return base.F64_mul(u, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
l:
	e = base.F64_abs(l0)
	ar = float64(0)
	E = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(E) >> 63))
	R = base.I32_wrap_i64(int64(uint64(E) >> 32))
	s = R & 2147483647
	if 1082535490 <= uint32(s) {
		goto J
	}
	if uint32(s) < 1071001155 {
		goto K
	}
	if 1072734897 < uint32(s) {
		goto h
	}
	if base.F64_eq(e, float64(1)) != 0 {
		aB = float64(2.718281828459045)
		goto L
	}
	S = y << 3
	a2 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[100])))
	a3 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[101])))
	U = base.B2i32(y == 0) - y
	K = a2
	av = a3
M:
	aw = base.F64_sub(e, av)
	q = base.F64_sub(aw, K)
	n = U
	ax = K
	ay = aw
N:
	v = base.F64_mul(q, q)
	L = base.F64_sub(q, base.F64_mul(v, base.F64_add(base.F64_mul(v, base.F64_add(base.F64_mul(v, base.F64_add(base.F64_mul(v, base.F64_add(base.F64_mul(v, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	az = base.F64_mul(q, L)
	if n == 0 {
		goto O
	}
	if -1022 < n {
		goto P
	}
	V = 2121269248
Q:
	aA = base.F64_reinterpret_i64(base.I64_extend_i32_u(n<<20+V) << 32)
	C = base.F64_add(base.F64_sub(ay, base.F64_sub(ax, base.F64_div(az, base.F64_sub(float64(2), L)))), float64(1))
	if -1021 <= n {
		goto R
	}
	a6 = *(*float64)(unsafe.Add(a, _consts[102]))
	aB = base.F64_mul(base.F64_mul(C, aA), a6)
L:
	i = aB
b:
	return base.F64_mul(u, i)
S:
	i = base.F64_add(e, float64(1))
	goto b
K:
	if uint32(s) <= 1043333119 {
		goto T
	}
U:
	q = e
	n = 0
	ax = ar
	ay = ar
	goto N
h:
	a4 = *(*float64)(unsafe.Add(a, uint32(y<<3)+uint32(_consts[103])))
	T = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), a4))
	au = base.F64_convert_i32_s(T)
	U = T
	K = base.F64_mul(au, float64(1.9082149292705877e-10))
	av = base.F64_mul(au, float64(0.6931471803691238))
	goto M
J:
	if 2146435072 <= uint32(s) {
		goto V
	}
	if base.F64_gt(e, float64(709.782712893384)) != 0 {
		goto W
	}
	if base.F64_lt(e, float64(-745.1332191019411)) == 0 {
		goto h
	}
	aS = 25936968
	a0 = *(*float64)(unsafe.Add(a, _consts[102]))
	a1 = *(*float64)(unsafe.Add(a, _consts[102]))
	i = base.F64_mul(a0, a1)
	goto b
V:
	if 0 <= E {
		goto X
	}
	as = float64(0)
Y:
	if base.I32_wrap_i64(E)|R&1048575 != 0 {
		goto Z
	}
	at = as
aa:
	i = at
	goto b
X:
	as = e
	goto Y
Z:
	at = base.F64_add(e, e)
	goto aa
W:
	aR = 25936960
	aY = *(*float64)(unsafe.Add(a, _consts[104]))
	aZ = *(*float64)(unsafe.Add(a, _consts[104]))
	i = base.F64_mul(aY, aZ)
	goto b
T:
	a5 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_gt(base.F64_add(e, a5), float64(1)) != 0 {
		goto S
	}
	goto U
O:
	i = base.F64_add(base.F64_sub(q, base.F64_div(az, base.F64_add(L, float64(-2)))), float64(1))
	goto b
P:
	V = 1072693248
	goto Q
R:
	if n != 1024 {
		i = base.F64_mul(C, aA)
		goto b
	}
	i = base.F64_mul(base.F64_add(C, C), float64(8.98846567431158e+307))
	goto b
m:
	f = base.F64_add(base.F64_abs(l0), float64(-1246.9717778273416))
	aC = float64(0)
	F = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(F) >> 63))
	W = base.I32_wrap_i64(int64(uint64(F) >> 32))
	t = W & 2147483647
	if 1082535490 <= uint32(t) {
		goto ab
	}
	if uint32(t) < 1071001155 {
		goto ac
	}
	if 1072734897 < uint32(t) {
		goto i
	}
	if base.F64_eq(f, float64(1)) != 0 {
		aM = float64(2.718281828459045)
		goto ad
	}
	X = z << 3
	bb = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[100])))
	bc = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	Z = base.B2i32(z == 0) - z
	N = bb
	aG = bc
ae:
	aH = base.F64_sub(f, aG)
	r = base.F64_sub(aH, N)
	o = Z
	aI = N
	aJ = aH
af:
	w = base.F64_mul(r, r)
	O = base.F64_sub(r, base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	aK = base.F64_mul(r, O)
	if o == 0 {
		goto ag
	}
	if -1022 < o {
		goto ah
	}
	aa = 2121269248
ai:
	aL = base.F64_reinterpret_i64(base.I64_extend_i32_u(o<<20+aa) << 32)
	D = base.F64_add(base.F64_sub(aJ, base.F64_sub(aI, base.F64_div(aK, base.F64_sub(float64(2), O)))), float64(1))
	if -1021 <= o {
		goto aj
	}
	bf = *(*float64)(unsafe.Add(a, _consts[102]))
	aM = base.F64_mul(base.F64_mul(D, aL), bf)
ad:
	j = aM
c:
	aP = base.I64_reinterpret_f64(j)
	return base.F64_mul(base.F64_add(u, u), base.F64_mul(base.F64_reinterpret_i64(aP&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(aP&-4503599627370496+3490289711212134400)))
ak:
	j = base.F64_add(f, float64(1))
	goto c
ac:
	if uint32(t) <= 1043333119 {
		goto al
	}
am:
	r = f
	o = 0
	aI = aC
	aJ = aC
	goto af
i:
	bd = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[103])))
	Y = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), bd))
	aF = base.F64_convert_i32_s(Y)
	Z = Y
	N = base.F64_mul(aF, float64(1.9082149292705877e-10))
	aG = base.F64_mul(aF, float64(0.6931471803691238))
	goto ae
ab:
	if 2146435072 <= uint32(t) {
		goto an
	}
	if base.F64_gt(f, float64(709.782712893384)) != 0 {
		goto ao
	}
	if base.F64_lt(f, float64(-745.1332191019411)) == 0 {
		goto i
	}
	aU = 25936968
	a9 = *(*float64)(unsafe.Add(a, _consts[102]))
	ba = *(*float64)(unsafe.Add(a, _consts[102]))
	j = base.F64_mul(a9, ba)
	goto c
an:
	if 0 <= F {
		goto ap
	}
	aD = float64(0)
aq:
	if base.I32_wrap_i64(F)|W&1048575 != 0 {
		goto ar
	}
	aE = aD
as:
	j = aE
	goto c
ap:
	aD = f
	goto aq
ar:
	aE = base.F64_add(f, f)
	goto as
ao:
	aT = 25936960
	a7 = *(*float64)(unsafe.Add(a, _consts[104]))
	a8 = *(*float64)(unsafe.Add(a, _consts[104]))
	j = base.F64_mul(a7, a8)
	goto c
al:
	be = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_gt(base.F64_add(f, be), float64(1)) != 0 {
		goto ak
	}
	goto am
ag:
	j = base.F64_add(base.F64_sub(r, base.F64_div(aK, base.F64_add(O, float64(-2)))), float64(1))
	goto c
ah:
	aa = 1072693248
	goto ai
aj:
	if o != 1024 {
		j = base.F64_mul(D, aL)
		goto c
	}
	j = base.F64_mul(base.F64_add(D, D), float64(8.98846567431158e+307))
	goto c
}
func Fn10847(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, c, t, e, l, u, v, w, f, g, n, x, y, z, h int32
	var i, o, A, B, C, j, k, p, D, E, F, q, r, G int32
	if l0 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != l0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch e - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto a
	default:
	}
	if e == 666 {
		goto b
	}
	if e != 42 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto c
	}
	f = c
	g = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if n != 0 {
		goto e
	}
	h = f
	i = g
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if o != 0 {
		goto g
	}
	j = h
	k = i
h:
	p = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if p != 0 {
		goto i
	}
	q = j
	r = k
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, G, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, u, l)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = w
	g = v
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, x, n)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = z
	i = y
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, A, o)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = C
	k = B
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, D, p)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = F
	r = E
	goto j
}
func Fn10850(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn10904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, h, e, l, c, d, n, i, f, j, o, g, p, q, r, s int32
	var t int32
	_, _, _, _ = n, q, s, t
	k = m.G0
	h = 16
	e = k - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	l = m.G0
	c = l - 1072
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = 0
	d = c + h
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = d
	m.StepsLeft = b - 1
	n = Fn10906(m, c+1056, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = 1023
	f = *(*int32)(unsafe.Add(a, uint32(c)+1060))
	if uint32(i) <= uint32(f) {
		j = i
	} else {
		j = f
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(o)
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if f <= 1023 {
		m.StepsLeft = b - 1
		p = Fn1018(m, d)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		q = Fn985(m, d, 1, p, g)
		a = m.M
		b = m.StepsLeft
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		s = Fn1052(m, g, l0, r)
		a = m.M
		b = m.StepsLeft
	}
	m.StepsLeft = b - 1
	t = Fn965(m, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 1072
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.StepsLeft = b
	return l0
}
func Fn11045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, g, u, f, b, n, v, w, x, h, o, p, y, z, A, B int32
	var C, D, q, E, F, d, r, G, H, I, J, K, i, s, L, N int32
	var O, j, P, Q, R, e, k, S int32
	var l int64
	_, _ = F, P
	t = m.G0
	g = t - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	u = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = c - 1
	f = Fn6851(m, l0, l3, l1, g)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto c
	}
d:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
e:
	R = m.G0
	e = R - 1056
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
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	Fn973(m, S, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = l
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n != f {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch v {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if y != 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if z != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	B = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(B) < uint32(C) {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if D == 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	r = *(*int32)(unsafe.Add(a, uint32(d)+144))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+968))
	if H == 3 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if I != 99 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = K - 1
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(s) <= uint32(i) {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = N - -1048576
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(O)+68))
	P = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j)+1260)), base.Ui32(int32(1))))
	Q = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+1276)), uint32(Q))
	m.StepsLeft = c - 1
	Fn7353(m, j)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = -541165879296
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	o = 1
	if uint32(h) <= uint32(o) {
		goto n
	}
	p = h
o:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+196))
	h = x
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	h = w + 1
	goto b
n:
	p = o
	goto o
i:
	m.StepsLeft = c - 1
	A = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto e
	}
	goto j
k:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(q)
	E = *(*int32)(unsafe.Add(a, uint32(b)+252))
	F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+2284)), base.Ui32(q)))
	goto l
m:
	m.StepsLeft = c - 1
	Fn10874(m, i, s)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, c, f, B, C, p, D, E, F, g, G, H, I, J, K int32
	var h, L, N, O, P, i, Q, R, S, T, U, q, V, d, W, r int32
	var s, X, Y, t, j, u, Z, v, aa, ab, ac, ad, e, w, x, k int32
	var l, ae, af, ag int32
	var n, y, o int64
	_, _, _ = E, H, ae
	z = l5
	A = m.G0
	c = A - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(n)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25377296 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if T&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn5044(m, l0, 801, l3, c+4)
	a = m.M
	b = m.StepsLeft
	k = U
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
e:
	B = 8506844
	C = c + 16
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(D) <= uint32(p) {
		goto j
	}
k:
	E = 4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = F + p*40
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(z))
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
	q = c + 4
	V = m.G0
	d = V - 32
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	r = W - 16
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	k = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	m.StepsLeft = b - 1
	i = Fn1586(m, l0, c+28, l4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	k = base.B2i32(i != 0)
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, d+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto q
	}
r:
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
l:
	s = base.I32_wrap_i64(y)
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto p
	}
	goto m
q:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	o = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	if 18446743528248705024 <= uint64(o) {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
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
	goto r
w:
	e = 8477382
	goto a
x:
	e = 8534366
	goto a
y:
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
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
	v = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
h:
	ae = 8
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	ag = af - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(ag))
	goto i
}
func Fn11085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, c, f, B, C, p, D, E, F, g, G, H, I, J, K int32
	var h, L, N, O, P, i, Q, R, S, T, U, q, V, d, W, r int32
	var s, X, Y, t, j, u, Z, v, aa, ab, ac, ad, e, w, x, k int32
	var l, ae, af, ag int32
	var n, y, o int64
	_, _, _ = E, H, ae
	z = l5
	A = m.G0
	c = A - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(n)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25377320 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if T&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn5044(m, l0, 814, l3, c+4)
	a = m.M
	b = m.StepsLeft
	k = U
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
e:
	B = 8506455
	C = c + 16
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(D) <= uint32(p) {
		goto j
	}
k:
	E = 4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = F + p*40
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(z))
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
	q = c + 4
	V = m.G0
	d = V - 32
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	r = W - 16
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	if y&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	k = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	m.StepsLeft = b - 1
	i = Fn1634(m, l0, c+28, l4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	k = base.B2i32(i != 0)
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	u = Fn5683(m, l0, s, d+28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto q
	}
r:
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
l:
	s = base.I32_wrap_i64(y)
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto p
	}
	goto m
q:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	o = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	if 18446743528248705024 <= uint64(o) {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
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
	goto r
w:
	e = 8477382
	goto a
x:
	e = 8534366
	goto a
y:
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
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
	v = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto t
h:
	ae = 8
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	ag = af - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(ag))
	goto i
}
func Fn11142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, G, ab, ac, ad, ae, af, ag, e, H, o, ah, g, ai, v, aj int32
	var w, ak, al, c, am, an, ao, I, ap, J, K, L, aq, ar, as, at int32
	var au, av, aw, x, N, h, i, f, d, k, ax, l, ay, n, az, p int32
	var aA, q, O, r, y, P, Q, s, z, aB, A, t, B, C, j, aC int32
	var R, S, aD, aE, D, T, U, V, W, X, aF, aG, Y, Z, E, aH int32
	var aI, F, aJ, u, aK int32
	_ = aB
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch aa {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = ae + int32(uint32(af-ag)>>1)
i:
	H = 1
	o = l0 - l4
	ah = m.G0
	g = ah - 400
	m.G0 = g
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ai)
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if v != 0 {
		x = v
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(aj)+100))
	if w == 0 {
		x = v
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)+88))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+296))
	m.StepsLeft = b - 1
	c = Fn6592(m, g+8, w, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, c)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	an = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ao = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	m.StepsLeft = b - 1
	ap = Fn6598(m, c, g+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K < J {
		goto j
	}
	L = K
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(aq) {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+128))
	as = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	N = J
m:
	m.G0 = g + 400
	if N == 0 {
		F = H
		goto b
	}
	h = l0 - l3
	i = h + 88
	f = *(*int32)(unsafe.Add(a, uint32(i)+532))
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(f) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, f, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = ad
	goto i
h:
	G = l0 - l3
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G)+784)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b
	return 1
o:
	aJ = m.G0
	u = aJ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	m.StepsLeft = b - 1
	aK = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aK
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return F
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	N = 1
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(at) {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+128))
	av = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = aw
	goto a
j:
	L = I
	goto k
d:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+616))
	R = j + aC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if uint32(S) <= uint32(j) {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+j<<2)))
	D = e - aE
	if j != 0 {
		goto q
	}
	W = 1073741823
	if uint32(D-W) < 3221225472 {
		E = W
		goto e
	}
	X = 1073741823
	aF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	Y = aG + D
	if uint32(X) <= uint32(Y) {
		goto r
	}
	Z = Y
s:
	E = Z
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	aH = *(*int32)(unsafe.Add(a, uint32(h)+760))
	if R != aH {
		F = H
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn3269(m, l0+4, l1, e)
	a = m.M
	b = m.StepsLeft
	F = aI
	goto b
t:
	m.StepsLeft = b - 1
	Fn10874(m, s, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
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
n:
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	if uint32(ax) <= uint32(e) {
		goto x
	}
	q = 0
y:
	O = d - 2
	if uint32(O) <= uint32(q) {
		goto z
	}
	r = q
	y = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = int32(uint32(y-r)>>(uint(P)%32)) + r
	s = Q + P
	if uint32(d) <= uint32(s) {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	aB = base.B2i32(uint32(e) < uint32(z))
	if uint32(e) < uint32(z) {
		goto B
	}
	A = y
C:
	if uint32(e) < uint32(z) {
		goto D
	}
	t = s
E:
	if uint32(t) < uint32(A) {
		r = t
		y = A
		goto A
	}
	B = t
F:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = B
	C = B
f:
	j = C
	goto d
x:
	l = f + 1
	if uint32(d) <= uint32(l) {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(e) < uint32(ay) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = l
	n = f + 2
	if uint32(d) <= uint32(n) {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(e) < uint32(az) {
		C = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = n
	p = f + 3
	if uint32(d) <= uint32(p) {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k+p<<2)))
	if uint32(e) < uint32(aA) {
		C = n
		goto f
	}
	q = p
	goto y
G:
	j = f
	goto d
z:
	B = q
	goto F
B:
	A = Q
	goto C
D:
	t = r
	goto E
q:
	T = 1073741823
	U = D + 1
	if uint32(T) <= uint32(U) {
		goto H
	}
	V = U
I:
	E = V
	goto e
H:
	V = T
	goto I
r:
	Z = X
	goto s
}
func Fn11159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, g, j, s, am, C, d, D, e, an, t, k, u int32
	var l, h, E, F, G, H, I, n, J, ao, v, K, L, N, ap, aq int32
	var O, P, ar, as, at, au, av, Q, w, o, R, S, i, T, U, V int32
	var W, c, X, Y, Z, x, p, aw, q, ax, ay, r, y, z, A, az int32
	var aA, B, f, aB, aC, aD, aa, aE, ab, aF, aG, ac, ad, ae, af, ag int32
	var ah, aH, aI, aJ int32
	var aK int64
	ai = l1
	aj = l2
	ak = l4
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
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(ak)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(ar+as+2))) = uint16(ai)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(at+au+4))) = uint16(aj)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = av + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l3 != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aH+aI+8))) = ah
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ + 12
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
	aK = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aK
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
	w = l3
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
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(ax) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(az) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	aA = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = aA
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aF, ab)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aG + ac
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
	ay = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = ay
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = aE
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
func Fn11161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, g, j, s, al, C, d, D, e, am, t, k, u, l int32
	var h, E, F, G, H, I, n, J, an, v, K, L, N, ao, ap, O int32
	var P, aq, ar, as, at, au, Q, w, o, R, S, i, T, U, V, W int32
	var c, X, Y, Z, x, p, av, q, aw, ax, r, y, z, A, ay, az int32
	var B, f, aA, aB, aC, aa, aD, ab, aE, aF, ac, ad, ae, af, ag, ah int32
	var aG, aH, aI int32
	var aJ int64
	ai = l1
	aj = l4
	ak = m.G0
	g = ak - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = j + 12
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(al-C) < uint32(s) {
		goto f
	}
	O = j
	P = C
g:
	*(*uint8)(unsafe.Add(a, uint32(P+O))) = uint8(aj)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aq+ar+2))) = uint16(ai)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(as+at+4))) = l2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = au + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	if l3 != 0 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aG+aH+8))) = ah
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aI + 12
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
	am = m.G0
	t = am - 32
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
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = ao
	P = ap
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
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = an + (v - K)
	N = K - v
	if N != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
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
	w = l3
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
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aw) <= 23 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = (0-y)&7 + y
	A = z + 24
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(ay) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	if z != 0 {
		f = z
		goto E
	}
e:
	m.StepsLeft = b - 1
	az = Fn2611(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = az
F:
	if B == 0 {
		goto G
	}
	f = B
E:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aa != 0 {
		goto H
	}
	ab = f
I:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aE, ab)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aF + ac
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
	ax = Fn2612(m, q, 24)
	a = m.M
	b = m.StepsLeft
	B = ax
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = aD
	goto I
k:
	ag = int32(uint32(o) >> (uint(af) % 32))
	goto l
}
