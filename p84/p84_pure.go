//go:build !arm64 && !amd64

package p84

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p83"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	G := m.StepsLeft
	a := m.M
	var f, bs, g, bt, k, bu, E, F, bv, ad, aD, ae, aE, bw, aF, l int32
	var H, V, N, aG, aH, bx, by, bz, aI, aJ, bA, bB, bC, ap, n, o int32
	var bD, bE, b, aK, aq, c, h, ar, ak, af, as, aL, bF, at, aM, aN int32
	var aO, B, i, aP, al, bG, aQ, aR, aS, am, an, aT, au, bH, bI, aU int32
	var bJ, ag, W, aV, aW, j, C, aX, O, bK, bL, aY, aZ, a0, a1, P int32
	var X, bM, a2, ah, a3, bN, a4, p, I, Y, Q, a5, a6, bO, bP, bQ int32
	var a7, a8, bR, bS, bT, av, q, r, bU, bV, ai, aj, a9, ba, bW, bX int32
	var bY, bb, s, J, Z, R, bc, bd, bZ, b0, b1, be, bf, b2, b3, b4 int32
	var aw, t, u, b5, b6, ax, D, ay, b7, bg, v, bh, K, aa, S, bi int32
	var bj, b8, b9, ca, bk, bl, cb, cc, cd, az, w, x, ce, cf, T, aA int32
	var cg, ab, bm, ch, bn, y, L, ac, U, bo, bp, ci, cj, ck, bq, br int32
	var cl, cm, cn, aB, z, A, co, cp, ao, aC, d, e int32
	f = 0
	bs = m.G0
	g = bs - 48
	m.G0 = g
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt != 1 {
		d = f
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bu == 1 {
		goto q
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(b) <= uint32(k) {
		d = f
		e = f
		goto a
	}
	aK = 1
	aq = k + aK
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<(uint(aK)%32)))))
	if uint32(h) < 48 {
		goto r
	}
	if uint32(h) < 64 {
		goto s
	}
	if base.I32_extend16_s(h) < 64 {
		ao = h
		goto g
	}
	ar = h & 63
	if uint32(h) < 16448 {
		ak = aq
		goto j
	}
	if 32704 <= uint32(h) {
		goto t
	}
	ak = k + 2
j:
	if 47 < uint32(ar) {
		T = ak
		aA = ar
		goto k
	}
	af = ak
	as = ar
u:
	if as == 0 {
		goto v
	}
	at = af
	aM = as
w:
	aN = aM & 65535
	aO = aN + 1
	if 5 <= uint32(aN) {
		goto x
	}
	aV = at
	aW = aO
y:
	j = aV
	C = aW
z:
	G--
	if G < 0 {
		G = base.StepsOut(m, G)
	}
	if uint32(b) <= uint32(j) {
		d = C
		e = f
		goto a
	}
	aX = 1
	O = j + aX
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+j<<(uint(aX)%32)))))
	if l2&65535 == bK {
		goto A
	}
	if uint32(b) <= uint32(O) {
		d = C
		e = f
		goto a
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+O<<1))))
	aY = 32767
	aZ = bL & aY
	if aZ == aY {
		goto B
	}
	a0 = 3
C:
	if uint32(aZ) < 16384 {
		goto D
	}
	a1 = a0
E:
	P = a1 + j
	X = C - 1
	if 2 <= uint32(X) {
		j = P
		C = X
		goto z
	}
	if uint32(b) <= uint32(P) {
		d = X
		e = f
		goto a
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+P<<1))))
	if bM != l2&65535 {
		ao = X
		goto g
	}
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	ah = P + a2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	if uint32(b) <= uint32(ah) {
		d = X
		e = f
		goto a
	}
	a3 = 1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah<<(uint(a3)%32)))))
	if uint32(bN) < 64 {
		d = X
		e = a3
		goto a
	}
	a4 = g + 32
	p = 0
	if uint32(b) <= uint32(ah) {
		q = p
		r = p
		goto b
	}
	I = P + 2
	Y = int32(*(*int16)(unsafe.Add(a, uint32(c+ah<<1))))
	if Y < 0 {
		goto F
	}
	if uint32(Y) < 16448 {
		goto G
	}
	if 32704 <= uint32(Y) {
		goto H
	}
	if uint32(b) <= uint32(I) {
		q = p
		r = p
		goto b
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+I<<1))))
	av = bT | (Y&32704-16448)&65472<<10
l:
	q = av
	r = 3
b:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	bU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = bU
	e = bV
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = g + 48
	m.StepsLeft = G
	return
I:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aA - 49
	d = h
	e = aC
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = ao
	e = f
	goto a
k:
	if uint32(b) <= uint32(T) {
		d = h
		e = f
		goto a
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+T<<1))))
	if cg != l2&65535 {
		ao = h
		goto g
	}
	ab = T + 1
	if aA != 48 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	if uint32(b) <= uint32(ab) {
		d = h
		e = f
		goto a
	}
	bm = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab<<(uint(bm)%32)))))
	if uint32(ch) < 64 {
		d = h
		e = bm
		goto a
	}
	bn = g + 40
	y = 0
	if uint32(b) <= uint32(ab) {
		z = y
		A = y
		goto c
	}
	L = T + 2
	ac = int32(*(*int16)(unsafe.Add(a, uint32(c+ab<<1))))
	if ac < 0 {
		goto J
	}
	if uint32(ac) < 16448 {
		goto K
	}
	if 32704 <= uint32(ac) {
		goto L
	}
	if uint32(b) <= uint32(L) {
		z = y
		A = y
		goto c
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	aB = cn | (ac&32704-16448)&65472<<10
m:
	z = aB
	A = 3
c:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(bn))) = A
	co = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d = co
	e = cp
	goto a
h:
	if uint32(b) <= uint32(D) {
		d = C
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D<<(uint(ay)%32)))))
	if uint32(b7) < 64 {
		d = C
		e = ay
		goto a
	}
	bg = g + 16
	v = 0
	if uint32(b) <= uint32(D) {
		w = v
		x = v
		goto d
	}
	bh = 1
	K = D + bh
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c+D<<(uint(bh)%32)))))
	if aa < 0 {
		goto M
	}
	if uint32(aa) < 16448 {
		goto N
	}
	if 32704 <= uint32(aa) {
		goto O
	}
	if uint32(b) <= uint32(K) {
		w = v
		x = v
		goto d
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	az = cd | (aa&32704-16448)&65472<<10
n:
	w = az
	x = 3
d:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(bg))) = x
	ce = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = ce
	e = cf
	goto a
P:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ad - ax
	d = ad
	e = ax
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) <= uint32(k) {
		d = f
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(F+k<<1))))
	if bv != l2&65535 {
		ao = f
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	ae = k + aD
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	if ad != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	if uint32(E) <= uint32(ae) {
		d = ad
		e = f
		goto a
	}
	aE = 1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(F+ae<<(uint(aE)%32)))))
	if uint32(bw) < 64 {
		d = ad
		e = aE
		goto a
	}
	aF = g + 8
	l = 0
	if uint32(E) <= uint32(ae) {
		n = l
		o = l
		goto e
	}
	H = k + 2
	V = int32(*(*int16)(unsafe.Add(a, uint32(F+ae<<1))))
	if V < 0 {
		goto Q
	}
	if uint32(V) < 16448 {
		goto R
	}
	if 32704 <= uint32(V) {
		goto S
	}
	if uint32(E) <= uint32(H) {
		n = l
		o = l
		goto e
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F+H<<1))))
	ap = bC | (V&32704-16448)&65472<<10
o:
	n = ap
	o = 3
e:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aF))) = o
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = bD
	e = bE
	goto a
R:
	ap = (int32(uint32(V&65472)>>6) - 1) & 65535
	goto o
T:
	n = N
	o = 2
	goto e
Q:
	N = V & 32767
	if uint32(N) < 16384 {
		goto T
	}
	if N == 32767 {
		goto U
	}
	if uint32(E) <= uint32(H) {
		n = N
		o = l
		goto e
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(F+H<<1))))
	n = bz | N<<16 - 1073741824
	o = 2
	goto e
U:
	if uint32(E) <= uint32(H) {
		n = N
		o = l
		goto e
	}
	aG = k + 3
	if uint32(E) <= uint32(aG) {
		n = N
		o = l
		goto e
	}
	aH = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(F+aG<<(uint(aH)%32)))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(F+H<<(uint(aH)%32)))))
	n = bx | by<<16
	o = 2
	goto e
S:
	if uint32(E) <= uint32(H) {
		n = l
		o = l
		goto e
	}
	aI = k + 3
	if uint32(E) <= uint32(aI) {
		n = l
		o = l
		goto e
	}
	aJ = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(F+aI<<(uint(aJ)%32)))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(F+H<<(uint(aJ)%32)))))
	ap = bA | bB<<16
	goto o
r:
	af = aq
	as = h
	goto u
s:
	T = aq
	aA = h
	goto k
t:
	ak = k + 3
	goto j
v:
	if uint32(b) <= uint32(af) {
		d = h
		e = f
		goto a
	}
	aL = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+af<<(uint(aL)%32)))))
	at = af + aL
	aM = bF
	goto w
x:
	B = at
	i = aO
V:
	G--
	if G < 0 {
		G = base.StepsOut(m, G)
	}
	if uint32(b) <= uint32(B) {
		d = i
		e = f
		goto a
	}
	aP = 1
	al = B + aP
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+B<<(uint(aP)%32)))))
	if uint32(bG) <= uint32(l2&65535) {
		goto W
	}
	if uint32(b) <= uint32(al) {
		d = i
		e = f
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+al<<1))))
	if 64512 <= uint32(am) {
		goto X
	}
	ag = B + am + 2
	W = int32(uint32(i) >> 1)
i:
	if 5 < uint32(W) {
		B = ag
		i = W
		goto V
	}
	aV = ag
	aW = W
	goto y
W:
	if uint32(b) <= uint32(al) {
		d = i
		e = f
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+al<<1))))
	if aQ == 65535 {
		goto Y
	}
	aR = 3
Z:
	if uint32(aQ) < 64512 {
		goto aa
	}
	aS = aR
ab:
	ag = aS + B
	W = i - int32(uint32(i)>>1)
	goto i
Y:
	aR = 4
	goto Z
aa:
	aS = 2
	goto ab
X:
	an = B + 2
	if am == 65535 {
		goto ac
	}
	if uint32(b) <= uint32(an) {
		d = i
		e = f
		goto a
	}
	aU = 1
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+an<<(uint(aU)%32)))))
	ag = bJ + (am<<16 + B) + 67108867
	W = int32(uint32(i) >> (uint(aU) % 32))
	goto i
ac:
	if uint32(b) <= uint32(an) {
		d = i
		e = f
		goto a
	}
	aT = B + 3
	if uint32(b) <= uint32(aT) {
		d = i
		e = f
		goto a
	}
	au = 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+aT<<(uint(au)%32)))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+an<<(uint(au)%32)))))
	ag = B + (bH | bI<<16) + 4
	W = int32(uint32(i) >> (uint(au) % 32))
	goto i
A:
	if uint32(b) <= uint32(O) {
		d = C
		e = f
		goto a
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(c+O<<1))))
	if 0 <= ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bb = g + 24
	s = 0
	if uint32(b) <= uint32(O) {
		t = s
		u = s
		goto f
	}
	J = j + 2
	Z = int32(*(*int16)(unsafe.Add(a, uint32(c+O<<1))))
	if Z < 0 {
		goto ae
	}
	if uint32(Z) < 16448 {
		goto af
	}
	if 32704 <= uint32(Z) {
		goto ag
	}
	if uint32(b) <= uint32(J) {
		t = s
		u = s
		goto f
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	aw = b4 | (Z&32704-16448)&65472<<10
p:
	t = aw
	u = 3
f:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(bb))) = u
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = b5
	e = b6
	goto a
B:
	a0 = 4
	goto C
D:
	a1 = 2
	goto E
G:
	av = (int32(uint32(Y&65472)>>6) - 1) & 65535
	goto l
ah:
	q = Q
	r = 2
	goto b
F:
	Q = Y & 32767
	if uint32(Q) < 16384 {
		goto ah
	}
	if Q == 32767 {
		goto ai
	}
	if uint32(b) <= uint32(I) {
		q = Q
		r = p
		goto b
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+I<<1))))
	q = bQ | Q<<16 - 1073741824
	r = 2
	goto b
ai:
	if uint32(b) <= uint32(I) {
		q = Q
		r = p
		goto b
	}
	a5 = P + 3
	if uint32(b) <= uint32(a5) {
		q = Q
		r = p
		goto b
	}
	a6 = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+a5<<(uint(a6)%32)))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+I<<(uint(a6)%32)))))
	q = bO | bP<<16
	r = 2
	goto b
H:
	if uint32(b) <= uint32(I) {
		q = p
		r = p
		goto b
	}
	a7 = P + 3
	if uint32(b) <= uint32(a7) {
		q = p
		r = p
		goto b
	}
	a8 = 1
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+a7<<(uint(a8)%32)))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+I<<(uint(a8)%32)))))
	av = bR | bS<<16
	goto l
aj:
	D = aj + ai&65535
	goto h
ad:
	aj = j + 2
	if uint32(ai) < 16384 {
		goto aj
	}
	if ai == 32767 {
		goto ak
	}
	if uint32(b) <= uint32(aj) {
		d = C
		e = f
		goto a
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj<<1))))
	D = bY + (ai<<16 + j) - 1073741821
	goto h
ak:
	if uint32(b) <= uint32(aj) {
		d = C
		e = f
		goto a
	}
	a9 = j + 3
	if uint32(b) <= uint32(a9) {
		d = C
		e = f
		goto a
	}
	ba = 1
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+a9<<(uint(ba)%32)))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj<<(uint(ba)%32)))))
	D = j + (bW | bX<<16) + 4
	goto h
af:
	aw = (int32(uint32(Z&65472)>>6) - 1) & 65535
	goto p
al:
	t = R
	u = 2
	goto f
ae:
	R = Z & 32767
	if uint32(R) < 16384 {
		goto al
	}
	if R == 32767 {
		goto am
	}
	if uint32(b) <= uint32(J) {
		t = R
		u = s
		goto f
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	t = b1 | R<<16 - 1073741824
	u = 2
	goto f
am:
	if uint32(b) <= uint32(J) {
		t = R
		u = s
		goto f
	}
	bc = j + 3
	if uint32(b) <= uint32(bc) {
		t = R
		u = s
		goto f
	}
	bd = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+bc<<(uint(bd)%32)))))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(bd)%32)))))
	t = bZ | b0<<16
	u = 2
	goto f
ag:
	if uint32(b) <= uint32(J) {
		t = s
		u = s
		goto f
	}
	be = j + 3
	if uint32(b) <= uint32(be) {
		t = s
		u = s
		goto f
	}
	bf = 1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+be<<(uint(bf)%32)))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(bf)%32)))))
	aw = b2 | b3<<16
	goto p
N:
	az = (int32(uint32(aa&65472)>>6) - 1) & 65535
	goto n
an:
	w = S
	x = 2
	goto d
M:
	S = aa & 32767
	if uint32(S) < 16384 {
		goto an
	}
	if S == 32767 {
		goto ao
	}
	if uint32(b) <= uint32(K) {
		w = S
		x = v
		goto d
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	w = ca | S<<16 - 1073741824
	x = 2
	goto d
ao:
	if uint32(b) <= uint32(K) {
		w = S
		x = v
		goto d
	}
	bi = D + 2
	if uint32(b) <= uint32(bi) {
		w = S
		x = v
		goto d
	}
	bj = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bi<<(uint(bj)%32)))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bj)%32)))))
	w = b8 | b9<<16
	x = 2
	goto d
O:
	if uint32(b) <= uint32(K) {
		w = v
		x = v
		goto d
	}
	bk = D + 2
	if uint32(b) <= uint32(bk) {
		w = v
		x = v
		goto d
	}
	bl = 1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+bk<<(uint(bl)%32)))))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bl)%32)))))
	az = cb | cc<<16
	goto n
K:
	aB = (int32(uint32(ac&65472)>>6) - 1) & 65535
	goto m
ap:
	z = U
	A = 2
	goto c
J:
	U = ac & 32767
	if uint32(U) < 16384 {
		goto ap
	}
	if U == 32767 {
		goto aq
	}
	if uint32(b) <= uint32(L) {
		z = U
		A = y
		goto c
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	z = ck | U<<16 - 1073741824
	A = 2
	goto c
aq:
	if uint32(b) <= uint32(L) {
		z = U
		A = y
		goto c
	}
	bo = T + 3
	if uint32(b) <= uint32(bo) {
		z = U
		A = y
		goto c
	}
	bp = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+bo<<(uint(bp)%32)))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(bp)%32)))))
	z = ci | cj<<16
	A = 2
	goto c
L:
	if uint32(b) <= uint32(L) {
		z = y
		A = y
		goto c
	}
	bq = T + 3
	if uint32(b) <= uint32(bq) {
		z = y
		A = y
		goto c
	}
	br = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+bq<<(uint(br)%32)))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(br)%32)))))
	aB = cl | cm<<16
	goto m
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aI, d, aJ, g, aK, aL, aa, r, aM, ab, aN, aO, s, aP, aQ int32
	var B, aR, C, aS, D, aT, aU, ac, ad, h, ae, t, aV, aW, E, F int32
	var af, u, aX, ag, G, ah, ai, aj, ak, aY, v, i, H, p, I, aZ int32
	var a0, al, j, a1, a2, a3, k, am, a4, a5, J, a6, a7, a8, K, a9 int32
	var an, L, ba, bb, bc, bd, N, be, bf, ao, bg, bh, bi, ap, O, bj int32
	var bk, bl, aq, bm, bn, bo, bp, q, bq, br, w, ar, P, x, Q, y int32
	var R, S, bs, as, z, c, bt, at, au, l, av, T, bu, aw, ax, n int32
	var bv, bw, bx, o, ay, by, bz, U, bA, bB, bC, V, bD, az, W, bE int32
	var bF, bG, bH, X, bI, bJ, aA, bK, bL, bM, aB, bN, Y, aC, bO, bP int32
	var bQ, aD, aE, bR, A, aF, bS, aG, bT, bU, bV, bW, Z int32
	var aH, bX, bY, bZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, a2, a6, a9, bc, bh, bj, bl, bp, bq, bw, bA, bD, bG, bK, bM
	_, _, _ = bP, bS, bW
	f = 0
	aI = m.G0
	d = aI - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	aJ = m.G1
	g = aJ + 52
	aK = m.G1
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if aL == f {
		goto u
	}
v:
	if 4294967294 <= uint32(l1-1) {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bY
	if t == 0 {
		ah = ae
		ai = h
		goto d
	}
	E = t - h
	F = t & -16
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	u = af + 184
	if base.B2i32(uint32(u) <= 2047)&base.B2i32(uint32(u) < uint32(int32(uint32(h)>>3))) == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = F - aX
	G = ag - 184
	if u != 0 {
		goto y
	}
z:
	if F == 0 {
		goto A
	}
	P = G
	x = ag
	Q = h
	y = 0
	R = E
	S = f
e:
	bs = m.G1
	as = 176
	z = (x - as) & -8
	m.G1 = z
	base.MemoryFill(m, z, int32(0), as)
	m.G1 = bs
	c = g - aK + z
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bt != 0 {
		goto B
	}
	at = 2
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	bZ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25948868
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	au = P - 16
	l = au & -4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l - R
	av = au & -16
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	if T == bu {
		goto D
	}
	aw = 0
	ax = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(aw), base.Ui32(T)))
	if ax == aw {
		goto f
	}
	n = ax
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 25948576
	bw = 25952368
	bx = m.G0
	o = bx - 16
	m.G0 = o
	ay = -100
F:
	e++
	if e&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	if bz != n {
		goto g
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = U
	bA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o)+12)), base.Ui32(U), base.Ui32(U)))
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	if bC != n {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	bD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o)+12)), base.Ui32(V), base.Ui32(V)))
	az = ay + 2
	if az != 0 {
		ay = az
		goto F
	}
a:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	bE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(W), base.Ui32(W+1)))
	if W != bE {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == bF {
		goto h
	}
i:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(X), base.Ui32(X-1)))
	if X != bI {
		goto i
	}
g:
	m.G0 = o + 16
	bJ = 0
	aA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(bJ), base.Ui32(T)))
	if aA != 0 {
		n = aA
		goto E
	}
f:
	bM = 25948864
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = aB + 1
	if aB == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Y = base.ThreadSpawn(m, l)
	a = m.M
	b = m.StepsLeft
	if 0 <= Y {
		goto I
	}
	bP = 25948864
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = aD
	aE = -6
	if aD != 0 {
		A = aE
		goto j
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bR)
	A = aE
j:
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF != 0 {
		goto J
	}
K:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 25948576
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = 0
	bU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(aG), base.Ui32(bT)))
	if aG != bU {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	if bV == 0 {
		goto k
	}
	bW = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
k:
	if A < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Z = 0
l:
	m.G0 = d + 48
	m.StepsLeft = b
	return Z
u:
	m.StepsLeft = b - 1
	Fn1029(m, 25950272)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	if aa != 0 {
		goto M
	}
N:
	aN = 25950272
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	if 0 <= aO {
		goto m
	}
O:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(s), base.Ui32(s+2147483647)))
	if s != aP {
		goto O
	}
	if s == -2147483647 {
		goto m
	}
	aQ = base.AtomicNotify(m, aN, int32(0), int32(1))
m:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if B == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if 0 <= aR {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = 0
n:
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if C == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if 0 <= aS {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = 0
o:
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if 0 <= aT {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D)+68)) = 0
p:
	aU = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 25948896
	goto v
M:
	r = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if aM < 0 {
		goto Q
	}
R:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if ab != 0 {
		r = ab
		goto P
	}
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = 0
	goto R
D:
	bK = 25952364
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bL + 1
	goto f
S:
	Z = 6
	goto l
b:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if I != aZ {
		goto T
	}
	bh = 25952364
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = bi + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = ap
	O = ap
U:
	bj = 25952372
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	if O != 0 {
		goto V
	}
W:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 25948576
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = 0
	bn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(aq), base.Ui32(bm)))
	if aq != bn {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	if bo == 0 {
		goto q
	}
	bp = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
q:
	m.StepsLeft = b - 1
	q = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto S
	}
	bq = 25925892
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	w = i + q - br
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if ar != 0 {
		goto X
	}
Y:
	if v != 0 {
		goto Z
	}
	P = w - 184
	x = w
	Q = i
	y = q
	R = q + p
	S = p
	goto e
d:
	aj = -16
	ak = (ah + 15) & aj
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	v = 0
	i = ak + (aY+ai+199)&aj
	H = f
	p = ak
	goto b
w:
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	ah = ad
	ai = ac
	goto d
x:
	v = F
	i = (af + 199) & -16
	H = E
	p = f
	goto b
y:
	base.MemoryFill(m, G, int32(0), u)
	goto z
A:
	v = G
	i = h
	H = E
	p = f
	goto b
T:
	a0 = 0
	al = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(a0), base.Ui32(I)))
	if al != 0 {
		goto aa
	}
ab:
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	O = bg
	goto U
aa:
	j = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 25948576
	a2 = 25952368
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	am = -100
ad:
	e++
	if e&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a4 != 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a5 != j {
		goto r
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	a6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k)+12)), base.Ui32(J), base.Ui32(J)))
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a7 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a8 != j {
		goto r
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	a9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k)+12)), base.Ui32(K), base.Ui32(K)))
	an = am + 2
	if an != 0 {
		am = an
		goto ad
	}
c:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(L), base.Ui32(L+1)))
	if L != ba {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == bb {
		goto s
	}
t:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	be = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(N), base.Ui32(N-1)))
	if N != be {
		goto t
	}
r:
	m.G0 = k + 16
	bf = 0
	ao = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(bf), base.Ui32(I)))
	if ao != 0 {
		j = ao
		goto ac
	}
	goto ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.AtomicWait32(m, a1, int32(0), j, int64(-1))
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	if bd == j {
		goto s
	}
	goto t
V:
	*(*int32)(unsafe.Add(a, _consts[6])) = O - 1
	goto q
X:
	base.MemoryFill(m, w, int32(0), ar)
	goto Y
Z:
	P = v
	x = w
	Q = i
	y = q
	R = H
	S = p
	goto e
B:
	at = 3
	goto C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = base.AtomicWait32(m, bv, int32(0), n, int64(-1))
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	if bH == n {
		goto h
	}
	goto i
G:
	bN = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bN)
	goto H
I:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+20)), uint32(Y))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = c
	A = Y
	goto j
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = aF - 1
	goto k
L:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	Z = 0 - A
	goto l
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, aa, ab, ac, ad, ae, A, af, ag, g, ah, ai, B, aj, ak int64
	var al int64
	var a1, c, a2, u, a3, C, D, a4, a5, a6, a7, f, E, n, F, am int32
	var an, a8, a9, ao, G, ap, aq, ar, as, o, q, H, I, ba, J, at int32
	var K, au, av, aw, bb, v, bc, w, bd, be, bf, bg, L, bh, i, bi int32
	var N, bj, bk, bl, bm, ax, O, ay, bn, bo, az, P, aA, aB, aC, aD int32
	var aE, aF, bp, aG, aH, r, x, bq, Q, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, d, y, j, aI, R, p, aJ, bA, bB, aK, S, T, U, aL int32
	var bC, bD, bE, bF, bG, z, aM, V, aN, W, bH, bI, bJ, bK, bL, bM int32
	var k, bN, aO, bO, l, s, bP, aP, aQ, aR, bQ, aS, aT, aU, bR, aV int32
	var aW, aX, aY, bS, bT, aZ, a0, X, bU, bV, bW, bX, bY, h, t, Y int32
	var bZ, b0 int32
	Z = 0
	a1 = m.G0
	c = a1 - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	u = c + 24
	if l3 == Z {
		goto n
	}
	a3 = m.G1
	if 2147483647 <= uint64(l3) {
		goto o
	}
	C = base.I32_wrap_i64(l3)
p:
	D = 0
	e = Z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if a4 != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	a6 = Fn1139(m, l0, l1, l1, l2+e, c+15, u)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		h = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if a7 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = E - 16
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint64(e) < uint64(base.I64_extend_i32_u(F)) {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as&4 != 0 {
		goto u
	}
	o = base.I32_wrap_i64(e)
	q = o + 1
	if uint64(e) < 1000 {
		goto f
	}
	if 268435453 < uint32(q) {
		i = o
		goto b
	}
	if uint32(q) < 16 {
		goto f
	}
	H = int32(uint32(q)>>3) - 1
	if uint32(F) < uint32(H) {
		i = o
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ba&128 == 0 {
		goto v
	}
	if I == 0 {
		i = o
		goto b
	}
	J = E
	at = I
	K = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int64)(unsafe.Add(a, uint32(J)))
	ac = ab & -4294967296
	if base.B2i32(base.I32_wrap_i64(ab) != 1)&base.B2i32(ac == -506806140928) != 0 {
		goto x
	}
	if ac != -506806140928 {
		goto y
	}
	av = K
z:
	aw = at - 1
	if aw != 0 {
		J = J + 8
		at = aw
		K = av
		goto w
	}
	i = o
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 48
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bi
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i<<(uint(N)%32) | N
	m.StepsLeft = b - 1
	bj = Fn6838(m, l0, l4, c+44, u, N)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bj == 0 {
		h = c
		goto a
	}
	z = i
j:
	aM = 1
	ag = base.I64_extend_i32_u(z + aM)
	if uint64(l3) <= uint64(ag) {
		t = c
		Y = aM
		goto k
	}
	V = l0 + 48
	aN = c + 44
	W = z<<1 + 3
	g = ag
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bH != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	bJ = Fn1139(m, l0, l1, l1, l2+g, c+15, u)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		h = c
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bK == 0 {
		goto D
	}
E:
	al = g + 1
	if l3 != al {
		W = W + 2
		g = al
		goto A
	}
	t = c
	Y = 1
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	m.G0 = t + 48
	m.StepsLeft = b
	return Y
a:
	t = h
	Y = 0
	goto k
n:
	z = 0
	goto j
o:
	C = 2147483647
	goto p
F:
	z = C
	goto j
r:
	m.StepsLeft = b - 1
	a5 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		h = c
		goto a
	}
	goto s
e:
	af = e + 1
	if af != base.I64_extend_i32_u(C) {
		D = D + 1
		e = af
		goto q
	}
	goto F
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aF-16)))
	aG = base.I32_wrap_i64(e)
	aH = aF + aG<<3
	ae = *(*int64)(unsafe.Add(a, uint32(aH)))
	if uint64(ae) < 18446743571198377984 {
		goto c
	}
	r = base.I32_wrap_i64(ae)
	x = r & -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if bq != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+32))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if br == 0 {
		goto c
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bs)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bt == 1 {
		goto G
	}
H:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bx, r, bz)
	a = m.M
	b = m.StepsLeft
c:
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aH))) = A
	if uint64(A) < 18446743571198377984 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if d == 0 {
		goto e
	}
	y = 1
	j = int32(uint32(bp)>>21) + aG
	aI = *(*int32)(unsafe.Add(a, uint32(d)+188))
	R = aE | y
	if aI != R {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(p) {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aK = bB + p
	if uint32(aK) < uint32(j) {
		goto h
	}
	S = j + y
	T = aK
J:
	if uint32(j) < uint32(p) {
		goto K
	}
	U = p
L:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = U
	if uint32(S) < uint32(T) {
		goto M
	}
	aL = S
N:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aL - U
O:
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(aD-12))) = aC
	goto g
t:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aa = base.I64_extend_i32_u(am)
	if uint64(e) < uint64(aa) {
		goto g
	}
	an = base.I32_wrap_i64(e) + 1
	if uint64(aa) < uint64(e) {
		goto P
	}
	ao = E
Q:
	G = ao + am<<3
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = -506806140927
	ap = G + 8
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ap != aq+an<<3 {
		G = ap
		goto R
	}
	aC = an
	aD = aq
	goto l
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 | 128
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = a9
	goto Q
d:
	m.StepsLeft = b - 1
	bm = Fn6989(m, f, l0, q)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		h = c
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = ax - 16
	ay = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ad = base.I64_extend_i32_u(ay)
	if uint64(e) < uint64(ad) {
		goto g
	}
	if uint64(ad) < uint64(e) {
		goto S
	}
	az = ax
T:
	P = az + ay<<3
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = -506806140927
	aA = P + 8
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA != aB+q<<3 {
		P = aA
		goto U
	}
	aC = D + 1
	aD = aB
	goto l
x:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = base.I32_wrap_i64(e)
	goto b
v:
	if uint32(H) <= uint32(I) {
		goto d
	}
	i = o
	goto b
f:
	if F|base.B2i32(as&16384 == 0) != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+72))
	w = *(*int32)(unsafe.Add(a, uint32(bc+56)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bd != f {
		goto V
	}
	L = v + 1140
m:
	bh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bh != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, f)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	au = K - 1
	if au == 0 {
		goto f
	}
	av = au
	goto z
W:
	L = v + 1148
	goto m
V:
	be = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if be != 0 {
		goto X
	}
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if f != bg {
		goto d
	}
	L = v + 1156
	goto m
X:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if f == bf {
		goto W
	}
	goto Y
S:
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bn | 128
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = bo
	goto T
G:
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if bv != bw {
		goto c
	}
	goto H
h:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bC != 1 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if bD != 0 {
		goto i
	}
	if aI != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = R
	bF = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bF) < uint32(bG) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
i:
	goto O
I:
	aJ = j + y
	if uint32(aJ) < uint32(p) {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+196))
	S = aJ
	T = bA + p
	goto J
K:
	U = j
	goto L
M:
	aL = T
	goto N
ab:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bE = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto ab
	}
	goto aa
B:
	m.StepsLeft = b - 1
	bI = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		h = c
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bL
	if uint64(g) <= 2147483647 {
		goto ac
	}
	bM = m.G0
	k = bM - 48
	m.G0 = k
	if uint64(g) <= 4294967295 {
		goto ad
	}
	aO = k + 16
	if 10000000000 <= uint64(g) {
		goto ae
	}
	B = g
	l = aO
af:
	aj = 100000000
	ak = base.I64_div_u_s(B, aj)
	s = 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)<<(uint(s)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bP)
	aP = base.I32_wrap_i64(B - ak*aj)
	aQ = 1000000
	aR = base.I32_div_u_s(aP, aQ)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(s)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bQ)
	aS = aP - aR*aQ
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(s)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bR)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(s)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bS)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32((aV-aY*aX)&aW<<(uint(s)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(bT)
	aZ = l + 10
ag:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	a0 = k + 16
	m.StepsLeft = b - 1
	X = Fn6707(m, l0, a0, aZ-a0, k+8)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto ah
	}
ai:
	m.G0 = k + 48
	if X == 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
		*(*int32)(unsafe.Add(a, uint32(bU))) = bV
		h = c
		goto a
	}
aj:
	m.StepsLeft = b - 1
	bW = Fn6838(m, l0, l4, aN, u, 1)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bW == 0 {
		h = c
		goto a
	}
	goto E
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	goto aj
ad:
	m.StepsLeft = b - 1
	bN = Fn622(m, k+16, base.I32_wrap_i64(g))
	a = m.M
	b = m.StepsLeft
	aZ = bN
	goto ag
ae:
	ah = 10000000000
	ai = base.I64_div_u_s(g, ah)
	m.StepsLeft = b - 1
	bO = Fn622(m, aO, base.I32_wrap_i64(ai))
	a = m.M
	b = m.StepsLeft
	B = g - ai*ah
	l = bO
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aN))) = X
	goto ai
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, e, bf, al, bg, t, am, bh, bi, an, bj, ao, bk, bl, bm, bn int32
	var ap, aq, bo, I, J, bp, c, bq, br, l, bs, bt, bu, bv, bw, bx int32
	var ar, by, bz, bA, bB, as, at, au, bC, av, bD, bE, bF, bG, bH, K int32
	var bI, bJ, bK, bL, bM, q, bN, bO, bP, bQ, bR, A, bS, bT, L, bU int32
	var d, bV, bW, n, bX, bY, bZ, b0, b1, b2, aw, b3, b4, b5, b6, ax int32
	var ay, az, b7, aA, b8, b9, ca, cb, cc, N, cd, ce, cf, cg, ch, B int32
	var ci, cj, O, ck, cl, cm, u, aB, C, v, cn, h, w, co, aC, P int32
	var aD, cp, aE, cq, Q, cr, x, aF, aG, R, aH, cs, ct, aI, cu, cv int32
	var cw, cx, k, cy, aJ, S, aK, cz, aL, cA, aM, T, aN, cB, cC, aO int32
	var aP, cD, D, U, aQ, cE, V, cF, f, W, cG, cH, X, cI, cJ, aR int32
	var cK, cL, aS, aT, cM, cN, E, cO, F, cP, cQ, cR, cS, Y, cT, cU int32
	var i, cV, cW, Z, aU, cX, j, cY, aV, aW, y, cZ, aa, o, ab, c0 int32
	var c1, aX, aY, c2, c3, c4, c5, c6, c7, ac, c8, c9, da, aZ, a0, db int32
	var ad, a1, dc, z, G, dd, ae, de, df, dg, dh, di, dj, dk, dl, dm int32
	var a2, dn, a3, a4, do, dp, a5, af, H, g, dq, p, ag, a6, ah, r int32
	var a7, dr, ds, a8, ai, aj, ak, a9, dt, du, dv, dw, dx, ba, s int32
	var bb, bc, bd int64
	be = m.G0
	e = be - 32
	m.G0 = e
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(al)+72))
	t = *(*int32)(unsafe.Add(a, uint32(bg+56)))
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am != 0 {
		goto v
	}
w:
	an = *(*int32)(unsafe.Add(a, uint32(t)+872))
	if an != 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if bj != 0 {
		goto y
	}
	ao = al + 72
	m.StepsLeft = b - 1
	bk = Fn6632(m, l0, ao, 4, 1)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	ap = bn
A:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bo
	I = 0
	if aq == I {
		A = I
		goto f
	}
	J = 0
	bp = m.G0
	c = bp - 48
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	br = *(*int32)(unsafe.Add(a, uint32(e+28)))
	m.StepsLeft = b - 1
	l = Fn5881(m, l0, 25358736, bq, br, J, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	if l == J {
		q = J
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bt&15 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 48
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	ar = 44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ar
	by = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA & 15
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB
	as = 0
	at = c + 32
	au = 20
	m.StepsLeft = b - 1
	bC = Fn5466(m, l0, at, c+au, c+ar, au, c+16)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto C
	}
	K = as
D:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if K == 0 {
		q = as
		goto g
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = bM
g:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	m.G0 = c + 48
	if q == 0 {
		A = I
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+56)))
	*(*int32)(unsafe.Add(a, uint32(bR)+872)) = q
	A = q
f:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	O = A
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	if O != 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	s = 0
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return s
F:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l1 == 0 {
		u = 17
		goto m
	}
	if 14 < uint32(l1) {
		u = 5
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[19]))))
	u = cm
m:
	aB = u & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[20]))))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1311)))
	if cn != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	cF = Fn3396(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	f = cF
h:
	W = 0
	if f == W {
		i = W
		goto n
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bb
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cH = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(cG))
	X = u & 255
	if base.B2i32(28 <= uint32(X))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(X)%32))&1 == cH) != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+28))) = l1
	cI = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f+24))) = cI
	if l1 < 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25516624
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if cK != 0 {
		goto J
	}
K:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(cL-8)))
	if uint32(aS) < uint32(l1) {
		goto L
	}
M:
	i = f
n:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+796))
	if cW != 0 {
		goto N
	}
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if i == 0 {
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = da - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if uint32(l1) < uint32(a0) {
		goto Q
	}
	a3 = aZ
R:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l1
	a4 = l1 << 3
	if a4 != 0 {
		goto S
	}
T:
	if l1 == 0 {
		s = i
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dp != 0 {
		s = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = a5
	H = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(bd) < 18446743571198377984 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bd)&-1048576)))
	if g == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a5-16)))
	p = int32(uint32(dq)>>21) + H
	ag = l1 - H
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	ah = i | 1
	if a6 != ah {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(p) < uint32(r) {
		goto V
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a8 = ds + r
	if uint32(a8) < uint32(p) {
		goto i
	}
	ai = p + ag
	aj = a8
W:
	if uint32(p) < uint32(r) {
		goto X
	}
	ak = r
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ak
	if uint32(ai) < uint32(aj) {
		goto Z
	}
	a9 = ai
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a9 - ak
ab:
	s = i
	goto a
p:
	L = 0
	bU = m.G0
	d = bU - 48
	m.G0 = d
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	n = Fn5881(m, l0, 25358736, bV, bW, L, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX
	if n == L {
		B = L
		goto j
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bY&15 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[18])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+1004))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	aw = 44
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + aw
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b5 & 15
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	ax = 0
	ay = d + 32
	az = 20
	m.StepsLeft = b - 1
	b7 = Fn5466(m, l0, ay, d+az, d+aw, az, d+16)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto ad
	}
	N = ax
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if N == 0 {
		B = ax
		goto j
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = ch
j:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	m.G0 = d + 48
	O = B
	goto E
v:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if bh == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if am != bi {
		goto p
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	goto l
y:
	ap = t
	goto A
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bl
	A = 0
	goto f
B:
	q = l
	goto g
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	bE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bH = Fn5880(m, l0, bD, int32(uint32(bE)>>6)&31, at, bF, bG, 0)
	a = m.M
	b = m.StepsLeft
	K = bH
	goto D
ac:
	B = n
	goto j
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	cc = Fn5880(m, l0, b8, int32(uint32(b9)>>6)&31, ay, ca, cb, 0)
	a = m.M
	b = m.StepsLeft
	N = cc
	goto ae
G:
	h = v + 1400
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	P = aC + 8
	aD = P + C
	if uint32(aD) <= uint32(co) {
		goto af
	}
	Q = 0
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aF = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if aF == 99 {
		goto ag
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cu != 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cv+832, aF)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, _consts[22]))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cr+cw))))
	if cx != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aJ + 8
	aK = S + C
	if uint32(aK) <= uint32(cy) {
		goto ah
	}
	m.StepsLeft = b - 1
	cA = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cA != 99 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aM + 8
	aN = C + T
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cB) < uint32(aN) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q | h
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = cC + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO
	if aO != 200 {
		D = T
		goto d
	}
	aP = T
ai:
	U = k
	aQ = aP
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(U)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = h
	V = aQ
q:
	f = V
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	*(*int32)(unsafe.Add(a, uint32(aC))) = h
	cp = *(*int32)(unsafe.Add(a, uint32(v)+1416))
	aE = cp + 1
	*(*int32)(unsafe.Add(a, uint32(v)+1416)) = aE
	if aE != 200 {
		f = P
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1408)) = cq
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = h
	f = P
	goto h
d:
	V = D
	goto q
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	R = aG + 8
	aH = R + C
	cs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(cs) < uint32(aH) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q | h
	ct = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	if aI != 200 {
		D = R
		goto d
	}
	U = x
	aQ = R
	goto aj
ak:
	V = 0
	goto q
c:
	m.StepsLeft = b - 1
	cD = Fn3396(m, l0, u&255)
	a = m.M
	b = m.StepsLeft
	D = cD
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q | h
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = cz + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aL
	if aL == 200 {
		aP = S
		goto ai
	}
	D = S
	goto d
H:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, cJ+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(aR)+248)) = f
	goto K
L:
	if aS != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+9)))
	if cM&64 == 0 {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aT)))
	E = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+72))
	F = *(*int32)(unsafe.Add(a, uint32(cO+56)))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cP != f {
		goto al
	}
	Y = E + 1140
r:
	cT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cT != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, f)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	cU = Fn6989(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		i = W
		goto n
	}
	goto M
am:
	Y = E + 1148
	goto r
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if cQ != 0 {
		goto an
	}
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if f != cS {
		goto e
	}
	Y = E + 1156
	goto r
an:
	cR = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if f == cR {
		goto am
	}
	goto ao
N:
	Z = e + 20
	aU = 0
	cX = m.G0
	j = cX - 16
	m.G0 = j
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	aV = *(*int32)(unsafe.Add(a, uint32(cY)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+248))
	*(*int32)(unsafe.Add(a, uint32(aV)+248)) = aU
	if aW == aU {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(Z)))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+1100))
	if 1 < cZ {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)+160))
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = aa + 1
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+84))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1304)))
	if c0 != 0 {
		ac = aa
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if c1 == 4 {
		ac = aa
		goto t
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+1304)) = uint8(aX)
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o + aY
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aW
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, c3, o, j+aY)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+1304)) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+160))
	ac = c7 - aX
t:
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = ac
s:
	m.G0 = j + 16
	goto O
P:
	s = 0
	goto a
Q:
	db = m.G1
	ad = l1 << 3
	a1 = a0 - l1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int64)(unsafe.Add(a, uint32(dc+ad)))
	if uint64(bc) < 18446743571198377984 {
		goto b
	}
	z = base.I32_wrap_i64(bc)
	G = z & -1048576
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if dd != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+32))
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if de == 0 {
		goto b
	}
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(df)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if dg == 1 {
		goto aq
	}
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, dk, z, dm)
	a = m.M
	b = m.StepsLeft
b:
	a2 = a1 - 1
	if a2 != 0 {
		ad = ad + 8
		a1 = a2
		goto ap
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = dn - 16
	goto R
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(db+172)))
	if di != dj {
		goto b
	}
	goto ar
S:
	do = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, do, l2, a4)
	goto T
as:
	s = i
	goto a
o:
	ba = H + 1
	if l1 != ba {
		af = af + 8
		H = ba
		goto U
	}
	goto as
i:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dt != 1 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if du != 0 {
		goto k
	}
	if a6 != 0 {
		goto at
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = ah
	dw = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dw) < uint32(dx) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
k:
	goto ab
V:
	a7 = p + ag
	if uint32(a7) < uint32(r) {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ai = a7
	aj = dr + r
	goto W
X:
	ak = p
	goto Y
Z:
	a9 = aj
	goto aa
au:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	dv = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto au
	}
	goto u
	goto u
}
func Fn1421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c5, c, aS, ac, aT, aU, c6, L, N, ad, aV, aW, O, y, P int32
	var z, h, c7, c8, c9, da, aX, aY, db, aZ, a0, ae, Q, a1, A, i int32
	var a2, a3, B, j, af, a4, C, dc, dd, d, de, D, a5, ag, a6, R int32
	var a7, a8, a9, ba, ah, bb, bc, bd, df, be, bf, bg, bh, bi, ai, aj int32
	var ak, bj, dg, bk, bl, bm, al, am, bn, dh, di, bo, bp, dj, dk, S int32
	var dl, k, l, bq, dm, br, T, bs, dn, an, bt, do, bu, bv, bw, dp int32
	var ao, bx, dq, by, bz, dr, ds, dt, du, dv, bA, bB, bC, bD, dw, n int32
	var o, p, bE, ap, dx, dy, dz, dA, dB, dC, dD, dE, dF, bF, aq, bG int32
	var E, dG, dH, e, dI, F, bH, ar, bI, U, bJ, bK, bL, bM, as, bN int32
	var bO, bP, dJ, bQ, bR, bS, bT, bU, at, au, av, bV, dK, bW, bX, bY int32
	var aw, ax, bZ, dL, dM, b0, b1, dN, dO, V, dP, b2, b3, dQ, G, q int32
	var ay, b4, H, dR, dS, f, dT, I, b5, az, b6, W, b7, b8, b9, ca int32
	var aA, cb, cc, cd, dU, ce, cf, cg, ch, ci, aB, aC, aD, cj, dV, ck int32
	var cl, cm, aE, aF, cn, dW, dX, co, cp, dY, dZ, X, d0, r, s, cq int32
	var d1, cr, Y, cs, d2, aG, ct, d3, cu, cv, cw, d4, aH, cx, d5, cy int32
	var cz, d6, d7, d8, d9, ea, cA, cB, aI, cC, cD, eb, t, u, v, cE int32
	var aJ, ec, ed, ee, ef, eg, eh, ei, ej, ek, cF, aK, cG, J, el, em int32
	var g, en, K, cH, aL, cI, Z, cJ, cK, cL, cM, aM, cN, cO, cP, eo int32
	var cQ, cR, cS, cT, cU, aN, aO, aP, cV, ep, cW, cX, cY, aQ, aR, cZ int32
	var eq, er, c0, c1, es, et, aa, eu, c2, ev, ab, ew, c3, c4, ex, ey int32
	var ez, eA, eB, w int32
	_, _, _, _, _, _, _, _, _ = c7, c8, c9, dl, dP, d0, eu, eA, eB
	x = 0
	c5 = m.G0
	c = c5 - 16
	m.G0 = c
	if l1 != 1 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == l0+16 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		goto v
	}
	if 268435455 < uint32(N) {
		w = x
		goto e
	}
	ad = 1
	aV = 3
	aW = N << (uint(aV) % 32)
	O = L
	y = N<<(uint(ad)%32) | base.B2i32(uint32(aV) < uint32(ad<<(uint(0-base.I32_clz(aW-ad))%32)-aW))
j:
	P = y << 2
	m.StepsLeft = b - 1
	z = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto w
	}
	Q = 0
	m.StepsLeft = b - 1
	a1 = Fn3834(m, h, Q, P, Q)
	a = m.M
	b = m.StepsLeft
	if a1 == Q {
		A = Q
		goto f
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, P)
	a = m.M
	b = m.StepsLeft
	A = a1
f:
	i = A
x:
	if l0+16 == O {
		goto y
	}
	if i == 0 {
		w = x
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dQ == 0 {
		ab = b3
		goto k
	}
	G = i
	q = b3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if ay != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
l:
	cA = 4
	cB = q + cA
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = aI + cC<<2
	if uint32(cB) < uint32(cD) {
		G = G + cA
		q = cB
		goto z
	}
	if cC == 0 {
		ab = aI
		goto k
	}
	eb = m.G1
	t = aI
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto a
	}
	v = u & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if cE == 0 {
		goto C
	}
	J = cE
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	el = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if el != 1 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(J)+156))
	if em == t {
		goto E
	}
	g = J + 128
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if en == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cH = -2
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cI = aL * -480352335
	if uint32(cI) <= 1 {
		goto F
	}
	Z = cI & cH
G:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cK = int32(uint32(Z) >> (uint(cJ) % 32))
	cL = cK << 2
	cM = K + cL
	aM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if aM == 0 {
		goto a
	}
	cN = 32 - cJ
	if K != 0 {
		goto H
	}
	cO = 0
I:
	cP = K + cO<<2
	if Z == aM&-2 {
		goto J
	}
K:
	cQ = -1
	cR = int32(int64(cQ<<(uint(cN)%32)) ^ int64(cQ))
	cS = cR & (cK + 1)
	cT = K + cS<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto a
	}
	aN = 2
	aO = cU
	aP = cS
	cV = cT
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == aO&-2 {
		goto M
	}
N:
	cW = (aN + aP) & cR
	cX = K + cW<<2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY != 0 {
		aN = aN + 1
		aO = cY
		aP = cW
		cV = cX
		goto L
	}
a:
	c2 = t + 4
	if uint32(c2) < uint32(cD) {
		t = c2
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = ev
k:
	if ab == 0 {
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c3 = ew << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex+160)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+16))
	if ez == 5 {
		goto O
	}
P:
	eB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c4)+48)), base.Ui32(c3)))
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	w = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
t:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = l1 + aS
	if base.B2i32(uint32(ac) < uint32(aS))|base.B2i32(268435455 < uint32(ac)) != 0 {
		w = x
		goto e
	}
	aT = 2
	aU = (0 - base.I32_clz(ac<<(uint(aT)%32)-1)) & 31
	if uint32(aU) < uint32(aT) {
		w = x
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = c6
	y = int32(uint32(int32(1)<<(uint(aU)%32)) >> 2)
	goto j
u:
	O = L
	y = 2
	goto j
v:
	O = L
	y = 1
	goto j
w:
	c7 = 48
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	c9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(P)))
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(da) < uint32(aX) {
		A = z
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	db = *(*int32)(unsafe.Add(a, uint32(aY)+968))
	if db != 0 {
		A = z
		goto f
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if a0 == -1 {
		goto Q
	}
	ae = a0
R:
	if uint32(aZ) < uint32(ae) {
		A = z
		goto f
	}
	m.StepsLeft = b - 1
	Fn3485(m, aY+832, h, 5, aZ, ae)
	a = m.M
	b = m.StepsLeft
	i = z
	goto x
Q:
	ae = aX
	goto R
y:
	if i == 0 {
		w = x
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = i
	j = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if af != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
m:
	bA = 4
	bB = j + bA
	if uint32(bB) < uint32(a3+a2<<2) {
		B = B + bA
		j = bB
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = m.G1
	n = bD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto b
	}
	p = o & -1048576
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE == 0 {
		goto V
	}
	E = bE
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if dG != 1 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if dH == n {
		goto X
	}
	e = E + 128
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dI == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bH = -2
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bI = ar * -480352335
	if uint32(bI) <= 1 {
		goto Y
	}
	U = bI & bH
Z:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bK = int32(uint32(U) >> (uint(bJ) % 32))
	bL = bK << 2
	bM = F + bL
	as = *(*int32)(unsafe.Add(a, uint32(bM)))
	if as == 0 {
		goto b
	}
	bN = 32 - bJ
	if F != 0 {
		goto aa
	}
	bO = 0
ab:
	bP = F + bO<<2
	if U == as&-2 {
		goto ac
	}
ad:
	bQ = -1
	bR = int32(int64(bQ<<(uint(bN)%32)) ^ int64(bQ))
	bS = bR & (bK + 1)
	bT = F + bS<<2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == 0 {
		goto b
	}
	at = 2
	au = bU
	av = bS
	bV = bT
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == au&-2 {
		goto af
	}
ag:
	bW = (at + av) & bR
	bX = F + bW<<2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY != 0 {
		at = at + 1
		au = bY
		av = bW
		bV = bX
		goto ae
	}
b:
	b2 = n + 4
	if uint32(b2) < uint32(bD+bC<<2) {
		n = b2
		goto U
	}
	goto g
T:
	a4 = af & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if dc != 1 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if dd == j {
		goto ah
	}
	d = C + 128
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if de == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = -2
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = ag * -480352335
	if uint32(a6) <= 1 {
		goto ai
	}
	R = a6 & a5
aj:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a8 = int32(uint32(R) >> (uint(a7) % 32))
	a9 = a8 << 2
	ba = D + a9
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ah == 0 {
		goto c
	}
	bb = 32 - a7
	if D != 0 {
		goto ak
	}
	bc = 0
al:
	bd = D + bc<<2
	if R == ah&-2 {
		goto am
	}
an:
	be = -1
	bf = int32(int64(be<<(uint(bb)%32)) ^ int64(be))
	bg = bf & (a8 + 1)
	bh = D + bg<<2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == 0 {
		goto c
	}
	ai = 2
	aj = bi
	ak = bg
	bj = bh
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == aj&-2 {
		goto ap
	}
aq:
	bk = (ai + ak) & bf
	bl = D + bk<<2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 0 {
		ai = ai + 1
		aj = bm
		ak = bk
		bj = bl
		goto ao
	}
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	if k == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	l = k + 128
	bq = c + 12
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if dm != 1 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+256))
	bs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bs != 0 {
		goto ar
	}
as:
	bw = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if bw != 0 {
		goto at
	}
au:
	dr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if dr != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(du) < uint32(dv) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
h:
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto c
ai:
	R = a5
	goto aj
ak:
	bc = int32(1) << (uint(bb) % 32)
	goto al
n:
	if uint32(al) < 2 {
		goto c
	}
	if al&1 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
ay:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = 1
	bp = di - bo
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk != 0 {
		goto az
	}
	S = 0
aA:
	if base.B2i32(uint32(S) < 5)|base.B2i32(uint32(int32(uint32(S)>>2)) < uint32(bp)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn1135(m, d, int32(uint32(S)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
am:
	df = *(*int32)(unsafe.Add(a, uint32(a9+bd)))
	if df == ag {
		al = ah
		am = ba
		goto n
	}
	goto an
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(bd+ak<<2)))
	if dg == ag {
		al = aj
		am = bj
		goto n
	}
	goto aq
ax:
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bn
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dh + bn
	goto ay
az:
	S = bo << (uint(32-dj) % 32)
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	an = dn
	bt = bs << 2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(br-do) <= 1048575 {
		goto h
	}
	bu = 4
	bv = bt - bu
	if bv != 0 {
		an = an + bu
		bt = bv
		goto aC
	}
	goto as
at:
	dp = *(*int32)(unsafe.Add(a, uint32(T)+80))
	ao = dp
	bx = bw << 2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(br-dq) <= 1048575 {
		goto h
	}
	by = 4
	bz = bx - by
	if bz != 0 {
		ao = ao + by
		bx = bz
		goto aD
	}
	goto au
av:
	m.StepsLeft = b - 1
	ds = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto aB
	}
	goto aw
V:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if dx == 0 {
		goto b
	}
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(dy)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		aq = p
		goto o
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if dz == 1 {
		goto aE
	}
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, dD, o, dF)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if bF == 0 {
		goto b
	}
	aq = bF & -1048576
o:
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bG == 0 {
		goto b
	}
	E = bG
	goto W
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+68))
	dC = *(*int32)(unsafe.Add(a, uint32(dw+172)))
	if dB != dC {
		aq = p
		goto o
	}
	goto aF
X:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto b
Y:
	U = bH
	goto Z
aa:
	bO = int32(1) << (uint(bN) % 32)
	goto ab
p:
	if uint32(aw) < 2 {
		goto b
	}
	if aw&1 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
aH:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = 1
	b1 = dM - b0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dO != 0 {
		goto aI
	}
	V = 0
aJ:
	if base.B2i32(uint32(V) < 5)|base.B2i32(uint32(int32(uint32(V)>>2)) < uint32(b1)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dP = Fn1135(m, e, int32(uint32(V)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	dJ = *(*int32)(unsafe.Add(a, uint32(bL+bP)))
	if dJ == ar {
		aw = as
		ax = bM
		goto p
	}
	goto ad
af:
	dK = *(*int32)(unsafe.Add(a, uint32(bP+av<<2)))
	if dK == ar {
		aw = au
		ax = bV
		goto p
	}
	goto ag
aG:
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bZ
	dL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dL + bZ
	goto aH
aI:
	V = b0 << (uint(32-dN) % 32)
	goto aJ
A:
	b4 = ay & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(b4)))
	if H == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if dR != 1 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if dS == q {
		goto aK
	}
	f = H + 128
	dT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dT == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = -2
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b6 = az * -480352335
	if uint32(b6) <= 1 {
		goto aL
	}
	W = b6 & b5
aM:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b8 = int32(uint32(W) >> (uint(b7) % 32))
	b9 = b8 << 2
	ca = I + b9
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if aA == 0 {
		goto d
	}
	cb = 32 - b7
	if I != 0 {
		goto aN
	}
	cc = 0
aO:
	cd = I + cc<<2
	if W == aA&-2 {
		goto aP
	}
aQ:
	ce = -1
	cf = int32(int64(ce<<(uint(cb)%32)) ^ int64(ce))
	cg = cf & (b8 + 1)
	ch = I + cg<<2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == 0 {
		goto d
	}
	aB = 2
	aC = ci
	aD = cg
	cj = ch
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aC&-2 {
		goto aS
	}
aT:
	ck = (aB + aD) & cf
	cl = I + ck<<2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm != 0 {
		aB = aB + 1
		aC = cm
		aD = ck
		cj = cl
		goto aR
	}
d:
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	s = r + 128
	cq = c + 12
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if d1 != 1 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+256))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cs != 0 {
		goto aU
	}
aV:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if cw != 0 {
		goto aW
	}
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if d6 != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(d9) < uint32(ea) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 20)
	a = m.M
	b = m.StepsLeft
i:
	goto l
aK:
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = 0
	goto d
aL:
	W = b5
	goto aM
aN:
	cc = int32(1) << (uint(cb) % 32)
	goto aO
q:
	if uint32(aE) < 2 {
		goto d
	}
	if aE&1 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
a1:
	dX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = 1
	cp = dX - co
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cp
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dZ != 0 {
		goto a2
	}
	X = 0
a3:
	if base.B2i32(uint32(X) < 5)|base.B2i32(uint32(int32(uint32(X)>>2)) < uint32(cp)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d0 = Fn1135(m, f, int32(uint32(X)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
aP:
	dU = *(*int32)(unsafe.Add(a, uint32(b9+cd)))
	if dU == az {
		aE = aA
		aF = ca
		goto q
	}
	goto aQ
aS:
	dV = *(*int32)(unsafe.Add(a, uint32(cd+aD<<2)))
	if dV == az {
		aE = aC
		aF = cj
		goto q
	}
	goto aT
a0:
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cn
	dW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dW + cn
	goto a1
a2:
	X = co << (uint(32-dY) % 32)
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aG = d2
	ct = cs << 2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(cr-d3) <= 1048575 {
		goto i
	}
	cu = 4
	cv = ct - cu
	if cv != 0 {
		aG = aG + cu
		ct = cv
		goto a5
	}
	goto aV
aW:
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	aH = d4
	cx = cw << 2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(cr-d5) <= 1048575 {
		goto i
	}
	cy = 4
	cz = cx - cy
	if cz != 0 {
		aH = aH + cy
		cx = cz
		goto a6
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	d7 = Fn1535(m, s, r+156)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto a4
	}
	goto aZ
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	if ec == 0 {
		goto a
	}
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(ed)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		aK = v
		goto r
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if ee == 1 {
		goto a7
	}
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, ei, u, ek)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if cF == 0 {
		goto a
	}
	aK = cF & -1048576
r:
	cG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cG == 0 {
		goto a
	}
	J = cG
	goto D
a7:
	ef = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(eb+172)))
	if eg != eh {
		aK = v
		goto r
	}
	goto a8
E:
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = 0
	goto a
F:
	Z = cH
	goto G
H:
	cO = int32(1) << (uint(cN) % 32)
	goto I
s:
	if uint32(aQ) < 2 {
		goto a
	}
	if aQ&1 != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
ba:
	er = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c0 = 1
	c1 = er - c0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if et != 0 {
		goto bb
	}
	aa = 0
bc:
	if base.B2i32(uint32(aa) < 5)|base.B2i32(uint32(int32(uint32(aa)>>2)) < uint32(c1)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eu = Fn1135(m, g, int32(uint32(aa)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
J:
	eo = *(*int32)(unsafe.Add(a, uint32(cL+cP)))
	if eo == aL {
		aQ = aM
		aR = cM
		goto s
	}
	goto K
M:
	ep = *(*int32)(unsafe.Add(a, uint32(cP+aP<<2)))
	if ep == aL {
		aQ = aO
		aR = cV
		goto s
	}
	goto N
a9:
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ
	eq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eq + cZ
	goto ba
bb:
	aa = c0 << (uint(32-es) % 32)
	goto bc
O:
	eA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c4)+56)), base.Ui32(c3)))
	goto P
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bK, b, l, bL, bM, bN, N, bO, bP, bQ, t, bR, bS, bT, bU, bV int32
	var x, O, bW, bX, bY, bZ, b0, g, P, b1, Q, b2, b3, b4, b5, b6 int32
	var b7, e, B, b8, R, b9, S, T, ca, cb, U, V, cc, cd, n, f int32
	var W, ce, cf, cg, X, Y, ch, ci, cj, ck, h, Z, cl, cm, aa, cn int32
	var co, ab, C, ac, ad, ae, cp, cq, af, ag, ah, ai, D, cr, aj, ak int32
	var cs, al, am, ct, cu, cv, an, ao, ap, aq, cw, cx, cy, c, E, ar int32
	var cz, i, as, at, cA, F, au, av, aw, cB, ax, ay, az, cC, aA, aB int32
	var o, cD, aC, u, aD, aE, aF, cE, aG, aH, aI, aJ, aK, cF, aL, aM int32
	var aN, aO, cG, aP, aQ, aR, aS, cH, aT, cI, aU, aV, aW, G, aX, aY int32
	var aZ, H, cJ, a0, a1, a2, a3, cK, a4, cL, a5, j, cM, a6, a7, p int32
	var a8, q, cN, a9, cO, ba, bb, bc, bd, be, bf, cP, bg, cQ, bh, bi int32
	var bj, bk, cR, bl, cS, cT, cU, bm, v, bn, bo, I, bp, bq, br, bs int32
	var bt, cV, bu, bv, cW, bw, cX, J, y, z, K, cY, cZ, c0 int32
	var w, c1, r, c2, A, k, bx, by, c3, bz, bA, bB, s, bC, bD, bE int64
	var bF, bG, bH, bI, bJ int64
	var L float64
	_, _, _ = bP, bS, cY
	bK = m.G0
	b = bK - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l != 0 {
		goto j
	}
k:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&-4294967296 != -498216206336 {
		r = w
		goto f
	}
	x = base.I32_wrap_i64(w)
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 25361976 {
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if bY&48 != 0 {
		r = w
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 != 25437567 {
		r = w
		goto f
	}
	g = x
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if b1&48 != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if b2 != 25437567 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+672))
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b4 == b6 {
		goto p
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if b7 != 0 {
		n = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if e == 0 {
		n = e
		goto c
	}
	B = e & -1048576
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b8 != 0 {
		n = e
		goto c
	}
	R = B - -64
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(e)>>6)&16380-256)))))
	S = int32(uint32(e) >> 3)
	if int32(uint32(b9)>>(uint(S)%32))&1 != 0 {
		n = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if ca != 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cb == 1 {
		n = e
		goto c
	}
	U = 1
	V = S&131071 + U
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(V)>>3)&32764-256)))))
	if int32(uint32(cd)>>(uint(V)%32))&U == cc {
		n = e
		goto c
	}
	m.StepsLeft = d - 1
	Fn3593(m, e)
	a = m.M
	d = m.StepsLeft
	n = e
c:
	f = n
d:
	if f != 0 {
		goto r
	}
s:
	if f == 0 {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == 25361976 {
		Z = f
		goto h
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = c1
f:
	X = 0
	if 18446743528248705024 <= uint64(r) {
		goto u
	}
	Y = X
v:
	switch Y {
	case 0, 2:
		h = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = 8506970
	bM = 8494555
	bN = b + 76
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bO) <= uint32(N) {
		goto E
	}
F:
	bP = 4
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+4))))
	t = bQ + N*40
	bR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(bL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+4)), uint32(bM))
	bS = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+8)), uint32(bN))
	bT = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+32)), uint32(bT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+24)), uint32(bR))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	bV = bU + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(bV))
	goto k
E:
	m.StepsLeft = d - 1
	Fn5250(m, l)
	a = m.M
	d = m.StepsLeft
	goto F
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		goto G
	}
H:
	m.G0 = b + 80
	m.StepsLeft = d
	return z
h:
	L = *(*float64)(unsafe.Add(a, uint32(Z+16)))
	if base.F64_ne(L, L) != 0 {
		goto I
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = A
	cn = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(cn)
	co = 8236
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 36
	k = base.I64_trunc_sat_f64_s(L)
	bx = 86400000
	by = base.I64_div_s(k, bx)
	ab = 7
	C = base.I32_rem_s(base.I32_wrap_i64((k-by*bx)>>63+by)+4, ab)
	if C < aa {
		goto J
	}
	ac = C
K:
	ad = 2
	ae = ac << (uint(ad) % 32)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(cq)
	c3 = base.I64_div_u_s(k+46387767571200000, int64(86400000))
	af = 3
	ag = base.I32_wrap_i64(c3)<<(uint(ad)%32) | af
	ah = 146097
	ai = base.I32_div_u_s(ag, ah)
	bz = base.I64_extend_i32_u(ag-ai*ah|af) * 2939745
	D = base.I32_wrap_i64(bz)
	cr = base.I32_div_u_s(D, int32(11758980))
	aj = cr*2141 + 132377
	ak = int32(uint32(aj) >> 16)
	cs = base.B2i32(3598247879 < uint32(D))
	if 3598247879 < uint32(D) {
		goto L
	}
	al = ak
M:
	am = al << 2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(am)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(cu)
	cv = base.I32_div_u_s(aj&65535, int32(2141))
	an = cv + 1
	ao = 10
	ap = base.I32_div_u_s(an, ao)
	aq = 48
	cw = ap | aq
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(cw)
	cx = an - ap*ao | aq
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(cx)
	cy = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(cy)
	c = b + 24
	E = base.I32_wrap_i64(int64(uint64(bz)>>32)) + ai*100 + cs - 1468000
	if E < 0 {
		goto N
	}
	i = E
O:
	if uint32(i) <= 9999 {
		goto P
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F + 1
	if uint32(i) <= 99999 {
		goto Q
	}
	aA = 100000
	aB = base.I32_div_u_s(i, aA)
	o = 48
	cD = aB + o
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cD)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aC + u
	aD = i - aB*aA
	aE = 10000
	aF = base.I32_div_u_s(aD, aE)
	cE = aF | o
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(cE)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aG + u
	aH = aD - aF*aE
	aI = 65535
	aJ = 1000
	aK = base.I32_div_u_s(aH&aI, aJ)
	cF = aK + o
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cF)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL + u
	aM = aH - aK*aJ
	aN = 100
	aO = base.I32_div_u_s(aM&aI, aN)
	cG = aO | o
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cG)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP + u
	aQ = aM - aO*aN
	aR = 10
	aS = base.I32_div_u_s(aQ&255, aR)
	cH = aS | o
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cH)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT + u
	cI = aQ - aS*aR | o
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cI)
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5 + j
	cM = 32
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(cM)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6 + j
	bA = 3600000
	bB = base.I64_div_s(k, bA)
	s = 63
	bC = base.I64_rem_s((k-bB*bA)>>(uint(s)%64)+bB, int64(24))
	a7 = base.I32_wrap_i64(bC>>(uint(s)%64))&24 + base.I32_wrap_i64(bC)
	p = 10
	a8 = base.I32_div_u_s(a7, p)
	q = 48
	cN = a8 + q
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cN)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9 + j
	cO = a7 - a8*p | q
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cO)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba + j
	bb = 58
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc + j
	bD = 60000
	bE = base.I64_div_s(k, bD)
	bF = 60
	bG = base.I64_rem_s((k-bE*bD)>>(uint(s)%64)+bE, bF)
	bd = 60
	be = base.I32_wrap_i64(bG>>(uint(s)%64))&bd + base.I32_wrap_i64(bG)
	bf = base.I32_div_u_s(be, p)
	cP = bf + q
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cP)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg + j
	cQ = be - bf*p | q
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cQ)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh + j
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bb)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi + j
	bH = 1000
	bI = base.I64_div_s(k, bH)
	bJ = base.I64_rem_s((k-bI*bH)>>(uint(s)%64)+bI, bF)
	bj = base.I32_wrap_i64(bJ>>(uint(s)%64))&bd + base.I32_wrap_i64(bJ)
	bk = base.I32_div_u_s(bj, p)
	cR = bk + q
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(cR)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl + j
	cS = bj - bk*p | q
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1414350624
	cU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bm = cU + 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	v = bm - c
	if uint32(v) <= 2 {
		goto S
	}
	if uint32(v) < 1073741823 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cV + bu
	bv = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 129, bv)
	a = m.M
	d = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cW - bu
	y = bv
T:
	if y != 0 {
		goto U
	}
V:
	z = base.B2i32(y != 0)
	goto e
l:
	Z = x
	goto h
n:
	f = g
	goto d
o:
	f = g
	goto d
p:
	f = g
	goto d
q:
	m.StepsLeft = d - 1
	Fn3537(m, e)
	a = m.M
	d = m.StepsLeft
	f = e
	goto d
r:
	if g != f {
		g = f
		goto m
	}
	goto s
t:
	W = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 124, W, 1)
	a = m.M
	d = m.StepsLeft
	z = W
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8494555
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503635
	m.StepsLeft = d - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	d = m.StepsLeft
	z = X
	goto e
y:
	h = 8477382
	goto a
z:
	h = 8534366
	goto a
A:
	ch = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	h = ck
	goto a
B:
	h = 8411591
	goto a
D:
	h = 8479425
	goto a
C:
	h = 8493787
	goto a
w:
	h = 8480040
	goto a
x:
	h = 8529440
	goto a
u:
	Y = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto v
I:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18])))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(cm)+892)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c2 | -489626271744
	z = 1
	goto e
J:
	ac = C + ab
	goto K
L:
	al = ak - 12
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar + 1
	cz = 45
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cz)
	i = 0 - E
	goto O
i:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW + G
	aX = aU - aV*1000
	aY = 100
	aZ = base.I32_div_u_s(aX&65535, aY)
	H = 48
	cJ = aZ | H
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cJ)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0 + G
	a1 = aX - aZ*aY
	a2 = 10
	a3 = base.I32_div_u_s(a1&255, a2)
	cK = a3 | H
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cK)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4 + G
	cL = a1 - a3*a2 | H
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cL)
	goto R
P:
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as + 1
	at = base.I32_div_u_s(i&65535, int32(1000))
	cA = at + 48
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cA)
	aU = i
	aV = at
	goto i
Q:
	au = 10000
	av = base.I32_div_u_s(i, au)
	aw = 48
	cB = av | aw
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cB)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax + 1
	ay = i - av*au
	az = base.I32_div_u_s(ay&65535, int32(1000))
	cC = az + aw
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cC)
	aU = ay
	aV = az
	goto i
g:
	y = J
	goto T
b:
	m.StepsLeft = d - 1
	cX = Fn5977(m, l0, c, v, 0)
	a = m.M
	d = m.StepsLeft
	J = cX
	goto g
W:
	bw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[27])))
	if bw != 0 {
		J = bw
		goto g
	}
	goto b
S:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if v == 0 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[28])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v == 1 {
		goto X
	}
	if base.I32_extend8_s(I) < 0 {
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[29]))))
	if bp == 255 {
		goto b
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bq < 0 {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[29]))))
	if br == 255 {
		goto b
	}
	bs = bo + bp<<8 + br<<2
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto b
	}
	J = bt
	goto g
X:
	bs = bo + I<<2 + 16384
	goto Y
U:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(y) | -489626271744
	goto V
G:
	cY = 8
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	c0 = cZ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+8)), uint32(c0))
	goto H
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cs, c, j, aN, ct, cu, aO, aP, cv, N, aQ, d, k, aR, O int32
	var aS, P, aT, aU, Q, cw, aV, aW, R, S, aX, T, aY, aZ, cx, U int32
	var i, V, W, X, a0, a1, Y, cy, cz, a2, z, Z, A, cA, aa, a3 int32
	var r, s, cB, cC, e, cD, t, a4, ab, a5, B, a6, a7, a8, a9, ac int32
	var ba, bb, bc, cE, bd, be, bf, bg, bh, ad, ae, af, bi, cF, bj, bk int32
	var bl, ag, ah, bm, cG, cH, bn, bo, cI, cJ, C, cK, cL, l, f, D int32
	var cM, ai, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aj, ak, cX, u int32
	var cY, cZ, c0, bp, bq, E, br, F, c1, c2, bs, bt, al, am, bu, an int32
	var bv, bw, bx, by, ao, bz, bA, ap, bB, aq, ar, bC, c3, c4, c5, bD int32
	var bE, c6, c7, bF, bG, as, bH, bI, c8, bJ, bK, at, au, bL, av, bM int32
	var bN, bO, bP, aw, bQ, bR, ax, bS, ay, az, bT, c9, h, n, o, da int32
	var db, aA, aB, bU, v, dc, dd, g, de, w, bV, aC, bW, G, bX, bY int32
	var bZ, b0, aD, b1, b2, b3, df, b4, b5, b6, b7, b8, aE, aF, aG, b9 int32
	var dg, ca, cb, cc, aH, aI, cd, dh, di, ce, cf, dj, dk, H, dl, p int32
	var q, cg, dm, ch, I, ci, dn, aJ, cj, do, ck, cl, cm, dp, aK, cn int32
	var dq, co, cp, dr, ds, dt, du, dv, dw, cq, dx, x int32
	var cr, dy, dz, dA, aL, aM, dB, dC, J, K, dD, L int64
	_, _ = cK, dl
	y = 0
	cs = m.G0
	c = cs - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = j & 7
	if aN != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = 192
	if cu&aO == aO {
		goto u
	}
	aP = 20
v:
	cv = *(*int32)(unsafe.Add(a, uint32(j+aP)))
	N = cv
h:
	aQ = N * -1640531527
	if uint32(aQ) <= 1 {
		goto w
	}
	d = aQ & -2
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto y
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aR = base.I32_wrap_i64(cr) & 255
	O = int32(uint32(d) >> (uint(aR) % 32))
	aS = 2
	P = k + O<<(uint(aS)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aT = 32 - aR
	aU = k + int32(1)<<(uint(aT)%32)<<(uint(aS)%32) + O*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto z
	}
	if Q&-2 != d {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cw != j {
		goto i
	}
	dz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = k
	L = dz
j:
	Z = base.I32_wrap_i64(int64(uint64(L) >> 32))
	A = base.I32_wrap_i64(L)
	if A == 0 {
		bp = z
		bq = Z
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cA) < 2 {
		E = A
		br = z
		F = Z
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = a3
	r = A + 4
	if aa == a3 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cB != 1 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if l3 == cC {
		goto A
	}
	e = s + 128
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cD == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = -2
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a5 = ab * -480352335
	if uint32(a5) <= 1 {
		goto B
	}
	B = a5 & a4
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a7 = int32(uint32(B) >> (uint(a6) % 32))
	a8 = a7 << 2
	a9 = t + a8
	ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ac == 0 {
		goto a
	}
	ba = 32 - a6
	if t != 0 {
		goto D
	}
	bb = 0
E:
	bc = t + bb<<2
	if B == ac&-2 {
		goto F
	}
G:
	bd = -1
	be = int32(int64(bd<<(uint(ba)%32)) ^ int64(bd))
	bf = be & (a7 + 1)
	bg = t + bf<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto a
	}
	ad = 2
	ae = bh
	af = bf
	bi = bg
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ae&-2 {
		goto I
	}
J:
	bj = (ad + af) & be
	bk = t + bj<<2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		ad = ad + 1
		ae = bl
		af = bj
		bi = bk
		goto H
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	cL = m.G0
	l = cL - 16
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto d
	}
	D = f & -1048576
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if cM != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if cN == 0 {
		goto d
	}
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(cO)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if cP == 1 {
		goto K
	}
L:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, cU, f, cW)
	a = m.M
	b = m.StepsLeft
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if ak == 0 {
		goto m
	}
	if f != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, ak, ak+128, l+8, 20)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = l + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c0
	x = 1
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
t:
	if aN != 4 {
		N = j * -1640531527
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j^4)+8))
	N = ct
	goto h
u:
	aP = 28
	goto v
w:
	d = -2
	goto x
l:
	if d == 0 {
		x = y
		goto f
	}
	if E == 0 {
		goto O
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c4 == 1 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bF = 32 - c7
	bG = int32(1) << (uint(bF) % 32)
	if br != 0 {
		goto Q
	}
	as = 0
R:
	if uint32(bE+c6) < uint32(int32(uint32(as*3)>>2)) {
		h = E
		n = F
		o = d
		goto e
	}
	bH = 2
	if uint32(bE) < uint32(int32(uint32(as)>>(uint(bH)%32))) {
		goto S
	}
	bI = bG
T:
	m.StepsLeft = b - 1
	c8 = Fn1923(m, l0, bI)
	a = m.M
	b = m.StepsLeft
	if c8 == 2 {
		x = y
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bK = 32 - bJ
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(uint32(d) >> (uint(bJ) % 32))
	bL = 2
	av = at + au<<(uint(bL)%32)
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(bM) < uint32(bL) {
		goto U
	}
	bO = -1
	bP = au
	aw = 1
	bQ = av
	bR = bM
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR | ax
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(int64(bO<<(uint(bK)%32))^int64(bO)) & (bP + aw)
	az = bS + ay<<2
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ax) < uint32(bT) {
		bP = ay
		aw = aw + ax
		bQ = az
		bR = bT
		goto V
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = bS + int32(1)<<(uint(32-c9)%32)<<2 + ay*12
	n = az
	o = d
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(h))) = db
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aB = h + 4
	if aA != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
n:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dw
	cq = 1
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dx + cq
	x = cq
	goto f
k:
	E = 0
	br = bp
	F = bq
	goto l
y:
	bp = 0
	bq = y
	goto k
z:
	dy = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = k
	L = dy
	goto j
i:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aV)
	aW = -1
	dA = *(*int64)(unsafe.Add(a, uint32(c)))
	R = 1
	S = k
	aX = O
	T = Q
	aY = P
	aZ = aV
	aL = cr
	aM = dA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != 0 {
		U = c
		i = S
		J = aL
		K = aM
		V = 1
		goto o
	}
	if T == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = T | 1
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = c + 8
	i = cx
	J = dC
	K = aM
	V = 0
o:
	W = (R + aX) & int32(int64(aW<<(uint(aT)%32))^int64(aW))
	X = i + W<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	if i != 0 {
		goto Z
	}
	a0 = 0
aa:
	a1 = i + a0<<2 + W*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto ab
	}
	a2 = U
ac:
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	dD = *(*int64)(unsafe.Add(a, uint32(a2)))
	z = i
	L = dD
	goto j
Y:
	dB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	U = c
	i = S
	J = aL
	K = dB
	V = 1
	goto o
Z:
	a0 = int32(1) << (uint(32-base.I32_wrap_i64(J)&255) % 32)
	goto aa
p:
	R = R + 1
	S = i
	aX = W
	T = Y
	aY = X
	aZ = V
	aL = J
	aM = K
	goto X
ab:
	if Y&-2 != d {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a1)))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cy != cz {
		goto p
	}
	a2 = c + 8
	goto ac
A:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto a
B:
	B = a4
	goto C
D:
	bb = int32(1) << (uint(ba) % 32)
	goto E
q:
	if uint32(ag) < 2 {
		goto a
	}
	if ag&1 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = 1
	bo = cH - bn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ != 0 {
		goto af
	}
	C = 0
ag:
	if base.B2i32(uint32(C) < 5)|base.B2i32(uint32(int32(uint32(C)>>2)) < uint32(bo)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cK = Fn1135(m, e, int32(uint32(C)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
F:
	cE = *(*int32)(unsafe.Add(a, uint32(a8+bc)))
	if cE == ab {
		ag = ac
		ah = a9
		goto q
	}
	goto G
I:
	cF = *(*int32)(unsafe.Add(a, uint32(bc+af<<2)))
	if cF == ab {
		ag = ae
		ah = bi
		goto q
	}
	goto J
ad:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cG + bm
	goto ae
af:
	C = bn << (uint(32-cI) % 32)
	goto ag
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS+172)))
	if cR != cT {
		goto d
	}
	goto L
m:
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if cY != 1 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if r == cZ {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1413(m, u+128, l+12)
	a = m.M
	b = m.StepsLeft
	goto c
M:
	cX = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if cX != 0 {
		goto c
	}
	goto N
ah:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto c
O:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	c2 = Fn1923(m, l0, int32(1)<<(uint(32-c1)%32))
	a = m.M
	b = m.StepsLeft
	if c2 == 2 {
		x = y
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bt = 32 - bs
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(uint32(d) >> (uint(bs) % 32))
	bu = 2
	an = al + am<<(uint(bu)%32)
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bv) < uint32(bu) {
		goto ai
	}
	bx = -1
	by = am
	ao = 1
	bz = an
	bA = bv
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA | ap
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = int32(int64(bx<<(uint(bt)%32))^int64(bx)) & (by + ao)
	ar = bB + aq<<2
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(ap) < uint32(bC) {
		by = aq
		ao = ao + ap
		bz = ar
		bA = bC
		goto aj
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = bB + int32(1)<<(uint(32-c3)%32)<<2 + aq*12
	n = ar
	o = d
	goto e
ai:
	if al != 0 {
		goto ak
	}
	bw = 0
al:
	h = al + bw<<2 + am*12
	n = an
	o = d
	goto e
ak:
	bw = int32(1) << (uint(bt) % 32)
	goto al
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c5 - bD
	h = E
	n = F
	o = d | bD
	goto e
Q:
	as = bG
	goto R
S:
	bI = bH << (uint(bF) % 32)
	goto T
U:
	if at != 0 {
		goto am
	}
	bN = 0
an:
	h = at + bN<<2 + au*12
	n = av
	o = d
	goto e
am:
	bN = int32(1) << (uint(bK) % 32)
	goto an
W:
	bU = aA & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(bU)))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if dc != 1 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if l3 == dd {
		goto ao
	}
	g = v + 128
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if de == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bV = -2
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bW = aC * -480352335
	if uint32(bW) <= 1 {
		goto ap
	}
	G = bW & bV
aq:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bY = int32(uint32(G) >> (uint(bX) % 32))
	bZ = bY << 2
	b0 = w + bZ
	aD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if aD == 0 {
		goto b
	}
	b1 = 32 - bX
	if w != 0 {
		goto ar
	}
	b2 = 0
as:
	b3 = w + b2<<2
	if G == aD&-2 {
		goto at
	}
au:
	b4 = -1
	b5 = int32(int64(b4<<(uint(b1)%32)) ^ int64(b4))
	b6 = b5 & (bY + 1)
	b7 = w + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 == 0 {
		goto b
	}
	aE = 2
	aF = b8
	aG = b6
	b9 = b7
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == aF&-2 {
		goto aw
	}
ax:
	ca = (aE + aG) & b5
	cb = w + ca<<2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc != 0 {
		aE = aE + 1
		aF = cc
		aG = ca
		b9 = cb
		goto av
	}
b:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	p = *(*int32)(unsafe.Add(a, uint32(bU)))
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	q = p + 128
	cg = c + 8
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if dm != 1 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+256))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ci != 0 {
		goto ay
	}
az:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if cm != 0 {
		goto aA
	}
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if dr != 0 {
		goto aC
	}
r:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(du) < uint32(dv) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
g:
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto b
ap:
	G = bV
	goto aq
ar:
	b2 = int32(1) << (uint(b1) % 32)
	goto as
s:
	if uint32(aH) < 2 {
		goto b
	}
	if aH&1 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
aE:
	di = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = 1
	cf = di - ce
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cf
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dk != 0 {
		goto aF
	}
	H = 0
aG:
	if base.B2i32(uint32(H) < 5)|base.B2i32(uint32(int32(uint32(H)>>2)) < uint32(cf)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dl = Fn1135(m, g, int32(uint32(H)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
at:
	df = *(*int32)(unsafe.Add(a, uint32(bZ+b3)))
	if df == aC {
		aH = aD
		aI = b0
		goto s
	}
	goto au
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(b3+aG<<2)))
	if dg == aC {
		aH = aF
		aI = b9
		goto s
	}
	goto ax
aD:
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cd
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dh + cd
	goto aE
aF:
	H = ce << (uint(32-dj) % 32)
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aJ = dn
	cj = ci << 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(ch-do) <= 1048575 {
		goto g
	}
	ck = 4
	cl = cj - ck
	if cl != 0 {
		aJ = aJ + ck
		cj = cl
		goto aI
	}
	goto az
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(I)+80))
	aK = dp
	cn = cm << 2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(ch-dq) <= 1048575 {
		goto g
	}
	co = 4
	cp = cn - co
	if cp != 0 {
		aK = aK + co
		cn = cp
		goto aJ
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	ds = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto aH
	}
	goto r
	goto r
}
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, aD, aE, R, aF, aG, aH, aI, b7, b8, y, S, aJ, q, b9, g int32
	var T, U, aK, V, r, z, W, aL, ca, X, h, i, aM, cb, aN, A int32
	var aO, cc, Y, aP, cd, aQ, aR, aS, ce, Z, aT, cf, aU, aV, cg, ch int32
	var ci, cj, ck, cl, cm, j, s, aW, aX, aY, cn, aZ, B, C, e, D int32
	var a0, aa, co, cp, cq, cr, cs, ct, cu, cv, cw, a1, ab, a2, t, cx int32
	var cy, c, cz, u, a3, ac, a4, E, a5, a6, a7, a8, ad, a9, ba, bb int32
	var cA, bc, bd, be, bf, bg, ae, af, ag, bh, cB, bi, bj, bk, ah, ai int32
	var bl, cC, cD, bm, bn, cE, cF, F, cG, k, G, cH, aj, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, bo, cR, ak, al, am, H, bp, cS, l, an int32
	var bq, br, v, I, bs, cT, ao, n, o, bt, cU, bu, J, bv, cV, ap int32
	var bw, cW, bx, by, bz, cX, aq, bA, cY, bB, bC, cZ, c0, c1, c2, c3 int32
	var bD, bE, bF, bG, c4, bH, K, L, f, N, bI, ar, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, bJ, as, bK, w, de, df, d, dg, x, bL, at int32
	var bM, O, bN, bO, bP, bQ, au, bR, bS, bT, dh, bU, bV, bW, bX, bY int32
	var av, aw, ax, bZ, di, b0, b1, b2, ay, az, b3, dj, dk, b4, b5, dl int32
	var dm, P, dn, p, Q, do, aA, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var b6, aB int32
	_, _ = cG, dn
	aC = 0
	aD = 1
	if l1 != aD {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b8 == 8 {
		H = aD
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		q = 1
		goto h
	}
	if 134217727 < uint32(y) {
		goto u
	}
	S = 1
	aJ = y << 4
	q = y<<(uint(S)%32) | base.B2i32(7 < uint32(S<<(uint(0-base.I32_clz(aJ-S))%32)-aJ))
h:
	b9 = m.G0
	g = b9 - 16
	m.G0 = g
	if 536870911 < uint32(q) {
		al = aC
		goto i
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, q<<3)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		al = aC
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK == 0 {
		ak = U
		goto j
	}
	V = U
	r = T + 4
	z = U
	W = aK
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 4
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(r-aL))) = ca
	X = *(*int32)(unsafe.Add(a, uint32(z+aL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X == 0 {
		j = V
		s = W
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(X&-1048576)))
	if h == 0 {
		j = V
		s = W
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	i = h + 32
	aM = g + 8
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if cb != 1 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+256))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aO != 0 {
		goto w
	}
x:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if aS != 0 {
		goto y
	}
z:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if cg != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(cj) < uint32(ck) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 28)
	a = m.M
	b = m.StepsLeft
f:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = cm
	s = cl
k:
	aW = 8
	aX = z + aW
	aY = j + s<<3
	if uint32(aX) < uint32(aY) {
		V = j
		r = r + aW
		z = aX
		W = s
		goto v
	}
	if s == 0 {
		ak = j
		goto j
	}
	cn = m.G1
	aZ = cn + 172
	B = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B + 4
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
		goto a
	}
	D = e & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a0 == 0 {
		goto D
	}
	t = a0
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if cx != 1 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if cy == C {
		goto F
	}
	c = t + 32
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cz == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = -2
	ac = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a4 = ac * -480352335
	if uint32(a4) <= 1 {
		goto G
	}
	E = a4 & a3
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = int32(uint32(E) >> (uint(a5) % 32))
	a7 = a6 << 2
	a8 = u + a7
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ad == 0 {
		goto a
	}
	a9 = 32 - a5
	if u != 0 {
		goto I
	}
	ba = 0
J:
	bb = u + ba<<2
	if E == ad&-2 {
		goto K
	}
L:
	bc = -1
	bd = int32(int64(bc<<(uint(a9)%32)) ^ int64(bc))
	be = bd & (a6 + 1)
	bf = u + be<<2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		goto a
	}
	ae = 2
	af = bg
	ag = be
	bh = bf
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == af&-2 {
		goto N
	}
O:
	bi = (ae + ag) & bd
	bj = u + bi<<2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		ae = ae + 1
		af = bk
		ag = bi
		bh = bj
		goto M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto d
	}
	G = k & -1048576
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	if cH != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if cI == 0 {
		goto d
	}
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(cJ)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if cK == 1 {
		goto P
	}
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, cO, k, cQ)
	a = m.M
	b = m.StepsLeft
d:
	bo = B + 8
	if uint32(bo) < uint32(aY) {
		B = bo
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = cR
j:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	al = 1
i:
	m.G0 = g + 16
	am = al
l:
	m.StepsLeft = b
	return am
g:
	bp = 0
	cS = m.G0
	l = cS - 16
	m.G0 = l
	if 536870911 < uint32(H) {
		aB = bp
		goto m
	}
	m.StepsLeft = b - 1
	an = Fn1061(m, H<<3)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		aB = bp
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bq == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = an + 4
	I = br
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(v-bs))) = cT
	ao = *(*int32)(unsafe.Add(a, uint32(I+bs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	o = n + 32
	bt = l + 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if cU != 1 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+256))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bv != 0 {
		goto S
	}
T:
	bz = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if bz != 0 {
		goto U
	}
V:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if cZ != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(c2) < uint32(c3) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 28)
	a = m.M
	b = m.StepsLeft
c:
	bD = 8
	bE = I + bD
	if uint32(bE) < uint32(br+bq<<3) {
		v = v + bD
		I = bE
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bF == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = m.G1
	bH = c4 + 172
	K = bG
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K + 4
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	if f == 0 {
		goto b
	}
	N = f & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if bI == 0 {
		goto Z
	}
	w = bI
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if de != 1 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if df == L {
		goto ab
	}
	d = w + 32
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dg == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = -2
	at = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bM = at * -480352335
	if uint32(bM) <= 1 {
		goto ac
	}
	O = bM & bL
ad:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bO = int32(uint32(O) >> (uint(bN) % 32))
	bP = bO << 2
	bQ = x + bP
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if au == 0 {
		goto b
	}
	bR = 32 - bN
	if x != 0 {
		goto ae
	}
	bS = 0
af:
	bT = x + bS<<2
	if O == au&-2 {
		goto ag
	}
ah:
	bU = -1
	bV = int32(int64(bU<<(uint(bR)%32)) ^ int64(bU))
	bW = bV & (bO + 1)
	bX = x + bW<<2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == 0 {
		goto b
	}
	av = 2
	aw = bY
	ax = bW
	bZ = bX
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == aw&-2 {
		goto aj
	}
ak:
	b0 = (av + ax) & bV
	b1 = x + b0<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 != 0 {
		av = av + 1
		aw = b2
		ax = b0
		bZ = b1
		goto ai
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	if p == 0 {
		goto e
	}
	Q = p & -1048576
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if do != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if dp == 0 {
		goto e
	}
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(dq)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if dr == 1 {
		goto al
	}
o:
	dv = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, dv, p, dx)
	a = m.M
	b = m.StepsLeft
e:
	b6 = K + 8
	if uint32(b6) < uint32(bG+bF<<3) {
		K = b6
		goto Y
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	aB = 1
m:
	m.G0 = l + 16
	m.StepsLeft = b
	return aB
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = aE + l1
	if base.B2i32(uint32(R) < uint32(aE))|base.B2i32(134217727 < uint32(R)) != 0 {
		am = 0
		goto l
	}
	aF = 0
	aG = 3
	aH = (aF - base.I32_clz(R<<(uint(aG)%32)-1)) & 31
	if uint32(aH) < uint32(aG) {
		am = aF
		goto l
	}
	aI = int32(uint32(int32(1)<<(uint(aH)%32)) >> 3)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 != 8 {
		q = aI
		goto h
	}
	H = aI
	goto g
u:
	m.StepsLeft = b
	return 0
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Y = cc
	aP = aO << 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(aN-cd) <= 1048575 {
		goto f
	}
	aQ = 4
	aR = aP - aQ
	if aR != 0 {
		Y = Y + aQ
		aP = aR
		goto an
	}
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)+80))
	Z = ce
	aT = aS << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aN-cf) <= 1048575 {
		goto f
	}
	aU = 4
	aV = aT - aU
	if aV != 0 {
		Z = Z + aU
		aT = aV
		goto ao
	}
	goto z
A:
	m.StepsLeft = b - 1
	ch = Fn1535(m, i, h+60)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto am
	}
	goto B
D:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+32))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if co == 0 {
		goto a
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(cp)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		ab = e
		goto p
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if cq == 1 {
		goto ap
	}
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, cu, e, cw)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 == 0 {
		goto a
	}
	ab = a1
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if a2 == 0 {
		goto a
	}
	t = a2
	goto E
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cs != ct {
		ab = e
		goto p
	}
	goto aq
F:
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = 0
	goto a
G:
	E = a3
	goto H
I:
	ba = int32(1) << (uint(a9) % 32)
	goto J
q:
	if uint32(ah) < 2 {
		goto a
	}
	if ah&1 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
as:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = 1
	bn = cD - bm
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF != 0 {
		goto at
	}
	F = 0
au:
	if base.B2i32(uint32(F) < 5)|base.B2i32(uint32(int32(uint32(F)>>2)) < uint32(bn)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn1135(m, c, int32(uint32(F)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
K:
	cA = *(*int32)(unsafe.Add(a, uint32(a7+bb)))
	if cA == ac {
		ah = ad
		ai = a8
		goto q
	}
	goto L
N:
	cB = *(*int32)(unsafe.Add(a, uint32(bb+ag<<2)))
	if cB == ac {
		ah = af
		ai = bh
		goto q
	}
	goto O
ar:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC + bl
	goto as
at:
	F = bm << (uint(32-cE) % 32)
	goto au
P:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+68))
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cM != cN {
		goto d
	}
	goto Q
av:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ap = cV
	bw = bv << 2
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bu-cW) <= 1048575 {
		goto c
	}
	bx = 4
	by = bw - bx
	if by != 0 {
		ap = ap + bx
		bw = by
		goto aw
	}
	goto T
U:
	cX = *(*int32)(unsafe.Add(a, uint32(J)+80))
	aq = cX
	bA = bz << 2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bu-cY) <= 1048575 {
		goto c
	}
	bB = 4
	bC = bA - bB
	if bC != 0 {
		aq = aq + bB
		bA = bC
		goto ax
	}
	goto V
W:
	m.StepsLeft = b - 1
	c0 = Fn1535(m, o, n+60)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto av
	}
	goto X
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+32))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if c5 == 0 {
		goto b
	}
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(c6)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		as = f
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if c7 == 1 {
		goto ay
	}
az:
	db = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, db, f, dd)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ == 0 {
		goto b
	}
	as = bJ
r:
	bK = *(*int32)(unsafe.Add(a, uint32(as&-1048576)))
	if bK == 0 {
		goto b
	}
	w = bK
	goto aa
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	da = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c9 != da {
		as = f
		goto r
	}
	goto az
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = 0
	goto b
ac:
	O = bL
	goto ad
ae:
	bS = int32(1) << (uint(bR) % 32)
	goto af
s:
	if uint32(ay) < 2 {
		goto b
	}
	if ay&1 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
aB:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = 1
	b5 = dk - b4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b5
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 0 {
		goto aC
	}
	P = 0
aD:
	if base.B2i32(uint32(P) < 5)|base.B2i32(uint32(int32(uint32(P)>>2)) < uint32(b5)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dn = Fn1135(m, d, int32(uint32(P)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
ag:
	dh = *(*int32)(unsafe.Add(a, uint32(bP+bT)))
	if dh == at {
		ay = au
		az = bQ
		goto s
	}
	goto ah
aj:
	di = *(*int32)(unsafe.Add(a, uint32(bT+ax<<2)))
	if di == at {
		ay = aw
		az = bZ
		goto s
	}
	goto ak
aA:
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = b3
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dj + b3
	goto aB
aC:
	P = b4 << (uint(32-dl) % 32)
	goto aD
al:
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+68))
	du = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dt != du {
		goto e
	}
	goto o
	goto o
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, i, aL, aM, aN, aa, aO, aP, aQ, s, aR, aS, aT, aU, aV int32
	var z, aW, aX, aY, aZ, a0, a1, ab, t, J, a2, a3, K, a4, L, a5 int32
	var ac, a6, a7, a8, a9, ba, N, ad, ae, bb, bc, bd, be, bf, A, B int32
	var bg, j, bh, bi, C, u, bj, bk, O, bl, bm, af, bn, ag, D, P int32
	var bo, bp, ah, bq, br, bs, ai, bt, aj, bu, d, bv, bw, bx, by, bz int32
	var bA, bB, bC, ak, bD, al, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, g, E, am, f, an, bQ, bR, bS, ao, bT, e, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, ap, b2, aq, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, h, q, ar, cf, cg, ch, ci, cj, F, as, G, at int32
	var ck, Q, au, av, R, aw, ax, cl, cm, v, w, H, cn, ay, az, co int32
	var aA, aB, cp, x, cq, cr, cs, ct, S, T, U, V, cu, cv, cw int32
	var I, W, aC, cx, cy, aD, X, cz, k, n, aE, Y, cA, l, o, y int64
	var Z, aF int64
	var cB, p, aG, r, aH, aI, aJ float64
	_, _, _ = aP, aS, cu
	aK = m.G0
	c = aK - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if i != 0 {
		goto q
	}
r:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = I & -4294967296
	if W != -498216206336 {
		goto s
	}
	z = base.I32_wrap_i64(I)
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25380952 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	ab = a1 | 4
	t = z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if a2&16 == 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a3&8 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if L == 0 {
		N = K
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if a5 == 0 {
		N = K
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ac == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	a8 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, a7, ab, t)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	N = ba
i:
	ad = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ad != 0 {
		t = ad
		goto t
	}
u:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	A = c + 24
	B = 0
	bg = m.G0
	j = bg - 16
	m.G0 = j
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(B)
	m.StepsLeft = b - 1
	bh = Fn6859(m, l0, z, bf, j+12, j)
	a = m.M
	b = m.StepsLeft
	if bh == B {
		D = B
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bi == 0 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(a, uint32(j)))
	C = base.I32_wrap_i64(aC)
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch base.I32_wrap_i64(int64(uint64(aC)>>32))&255 - 3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if C&24 != 0 {
		D = B
		goto f
	}
	O = int32(uint32(C) >> 8)
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	af = int32(uint32(bm)>>6) & 31
	if uint32(O) < uint32(af) {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ag = bn + (O-af)<<3
z:
	cy = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cy
j:
	D = 1
f:
	m.G0 = j + 16
	if D == 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aD&-4294967296 != -498216206336 {
		goto a
	}
	P = base.I32_wrap_i64(aD)
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ah = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(ah != 25515568)&base.B2i32(ah != 25515592) != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bq&96 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if br != 1021 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z+16)))
	E = bs
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	am = 24
	f = l0 + am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + am
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	if E == 0 {
		goto A
	}
	if l1 == 0 {
		goto B
	}
	ao = l2 + 16
	aE = *(*int64)(unsafe.Add(a, uint32(ao)))
	if aE&-4294967296 == -489626271744 {
		goto C
	}
	bT = m.G0
	e = bT - 16
	m.G0 = e
	Y = *(*int64)(unsafe.Add(a, uint32(ao)))
	if Y&-4294967296 == -498216206336 {
		goto D
	}
	l = Y
E:
	o = l & -4294967296
	if o != -541165879296 {
		goto F
	}
	m.StepsLeft = b - 1
	bY = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	b = m.StepsLeft
	h = bY
b:
	m.G0 = e + 16
	q = h
G:
	if q == 0 {
		goto H
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if cg&16 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ci = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = ci
	as = cj
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 12
	if F != 0 {
		G = F
		goto l
	}
	x = 0
e:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = x
	T = ct
	U = cs
m:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if V != 0 {
		goto K
	}
L:
	m.G0 = c + 48
	m.StepsLeft = b
	return S
q:
	aL = 8506935
	aM = 8498150
	aN = c + 36
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aO) <= uint32(aa) {
		goto M
	}
N:
	aP = 4
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+4))))
	s = aQ + aa*40
	aR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(aL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+4)), uint32(aM))
	aS = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(aN))
	aT = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+32)), uint32(aT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+24)), uint32(aR))
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aV = aU + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(aV))
	goto r
M:
	m.StepsLeft = b - 1
	Fn5250(m, i)
	a = m.M
	b = m.StepsLeft
	goto N
a:
	bu = m.G0
	d = bu - 16
	m.G0 = d
	X = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if X&-4294967296 == -498216206336 {
		goto O
	}
	k = X
P:
	n = k & -4294967296
	if n != -541165879296 {
		goto Q
	}
	m.StepsLeft = b - 1
	bz = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	b = m.StepsLeft
	g = bz
c:
	m.G0 = d + 16
	E = g
	goto k
R:
	if I&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8498150
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if W == -532575944704 {
		goto S
	}
	ai = 8529440
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + aj
	S = 0
	T = bt
	U = l0 + aj
	goto m
s:
	if W != -489626271744 {
		goto R
	}
	E = base.I32_wrap_i64(I)
	goto k
U:
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ae)
	m.StepsLeft = b - 1
	bb = Fn6859(m, l0, t, ab, c+12, c+24)
	a = m.M
	b = m.StepsLeft
	if bb == ae {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bc != 0 {
		goto a
	}
	goto u
d:
	goto U
v:
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	goto j
x:
	m.StepsLeft = b - 1
	bk = Fn6155(m, u, C, A)
	a = m.M
	b = m.StepsLeft
	D = bk
	goto f
w:
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int64)(unsafe.Add(a, uint32(bj+C<<3)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cx
	goto j
y:
	ag = u + O<<3 + 16
	goto z
S:
	ai = 8480040
	goto T
V:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[18])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+1300))
	g = bP
	goto c
W:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	g = 0
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
	m.StepsLeft = b - 1
	bw = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto W
	}
	cz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	k = cz
	goto P
X:
	if uint64(k) <= 18446743528248705023 {
		goto Y
	}
	if n <= -493921239041 {
		goto Z
	}
	if n != -493921239040 {
		goto aa
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bE
	m.StepsLeft = b - 1
	bF = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	g = bF
	goto c
Q:
	if n != -489626271744 {
		goto X
	}
	g = base.I32_wrap_i64(k)
	goto c
Y:
	m.StepsLeft = b - 1
	bA = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	b = m.StepsLeft
	g = bA
	goto c
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+2112))
	g = bK
	goto c
Z:
	if n == -532575944704 {
		goto V
	}
	if n != -515396075520 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[18])))
	if base.I32_wrap_i64(k) != 0 {
		goto ab
	}
	ak = 544
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+ak)))
	g = bD
	goto c
ab:
	ak = 1876
	goto ac
aa:
	if n != -485331304448 {
		goto n
	}
	al = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, al)
	a = m.M
	b = m.StepsLeft
	g = al
	goto c
A:
	S = 0
	T = an
	U = f
	goto m
l:
	at = 0
	if uint32(l1) < 2 {
		v = G
		w = at
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	Z = y & -4294967296
	if Z == -523986010112 {
		v = G
		w = at
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if Z == -541165879296 {
		goto ad
	}
	if uint64(y) < 18446743528248705024 {
		goto ae
	}
	if Z != -489626271744 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if ax&2048 == 0 {
		goto o
	}
	r = base.F64_convert_i32_u(int32(uint32(ax) >> 16))
h:
	aH = base.F64_convert_i32_u(Q)
	if base.F64_gt(r, aH) != 0 {
		goto af
	}
	aI = r
ag:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ah
	}
	aJ = aI
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = cm
	w = base.I32_trunc_sat_f64_u(aJ)
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v == H {
		goto aj
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cn&16 == 0 {
		goto ak
	}
	aA = v
	aB = H
al:
	m.StepsLeft = b - 1
	cp = Fn2007(m, aB, aA, w)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(cp) | -541165879296
am:
	x = 1
	goto e
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+2112))
	F = bS
	as = c + 24
	goto J
C:
	q = base.I32_wrap_i64(aE)
	goto G
an:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[18])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+1300))
	h = ce
	goto b
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	h = 0
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bU
	m.StepsLeft = b - 1
	bV = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto ao
	}
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	l = cA
	goto E
ap:
	if uint64(l) <= 18446743528248705023 {
		goto aq
	}
	if o <= -493921239041 {
		goto ar
	}
	if o != -493921239040 {
		goto as
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b3
	m.StepsLeft = b - 1
	b4 = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	h = b4
	goto b
F:
	if o != -489626271744 {
		goto ap
	}
	h = base.I32_wrap_i64(l)
	goto b
aq:
	m.StepsLeft = b - 1
	bZ = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	b = m.StepsLeft
	h = bZ
	goto b
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[18])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+2112))
	h = b9
	goto b
ar:
	if o == -532575944704 {
		goto an
	}
	if o != -515396075520 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[18])))
	if base.I32_wrap_i64(l) != 0 {
		goto at
	}
	ap = 544
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+ap)))
	h = b2
	goto b
at:
	ap = 1876
	goto au
as:
	if o != -485331304448 {
		goto p
	}
	aq = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aq)
	a = m.M
	b = m.StepsLeft
	h = aq
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	x = ar
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ch
	G = q
	goto l
av:
	x = 0
	goto e
ad:
	au = base.I32_wrap_i64(y)
	av = 0
	if av < au {
		goto aw
	}
	R = av
ax:
	if uint32(Q) < uint32(R) {
		goto ay
	}
	aw = R
az:
	v = G
	w = aw
	goto g
aw:
	R = au
	goto ax
ay:
	aw = Q
	goto az
ae:
	p = base.F64_reinterpret_i64(y)
aA:
	if base.F64_eq(p, float64(0)) != 0 {
		r = float64(0)
		goto h
	}
	if base.F64_eq(p, p) != 0 {
		goto aB
	}
	aG = float64(0)
aC:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		r = aG
		goto h
	}
	r = base.F64_add(base.F64_trunc(p), float64(0))
	goto h
o:
	m.StepsLeft = b - 1
	cl = Fn1672(m, l0, l2+24, c+40)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto av
	}
	cB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	p = cB
	goto aA
aB:
	aG = p
	goto aC
af:
	aI = aH
	goto ag
ah:
	aJ = float64(0)
	goto ai
aj:
	if w != 0 {
		goto aD
	}
	aF = -541165879296
aE:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aF
	goto am
aD:
	aF = -536870912001
	goto aE
ak:
	ay = 0
	m.StepsLeft = b - 1
	az = Fn5955(m, H, l0)
	a = m.M
	b = m.StepsLeft
	if az == ay {
		x = ay
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = co
	aB = az
	goto al
K:
	cu = 8
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	cw = cv - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(cw))
	goto L
}
func Fn2036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, k, c, x, al, am, p, I, an, l, J, ao, ap, aq, ar, as int32
	var at, h, y, au, K, av, L, z, aw, ax, N, O, ay, az, P, aA int32
	var Q, R, aB, aC, S, aD, n, aE, aF, aG, aH, T, aI, i, A, aJ int32
	var U, aK, V, aL, d, aM, aN, aO, W, aP, aQ, aR, X, aS, aT, aU int32
	var Y, B, C, aV, Z, j, aW, q, D, r, E, s, aX, aY, F, aa int32
	var f, g, ab, ac, ad, aZ, ae, G, e, a0, a1, af, a2, a3, a4, a5 int32
	var ag, a6, a7, a8, a9, ba, ah, bb, bc, bd, be, bf, bg, bh, bi, ai int32
	var bj, bk, bl, bm, aj, bn, bo, o, ak, bp, t, bq int32
	var br, bs, u, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, v, bO, w, bP int64
	H = l1
	k = m.G0
	c = k + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(H)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(x)+548))
	if al != 0 {
		goto i
	}
	V = x
j:
	aL = *(*int32)(unsafe.Add(a, uint32(V)+64))
	if aL == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	ae = k + -57
	G = m.G0
	e = G + -64
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if a1 != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	w = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(be)
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(k+-48))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bP | -498216206336
m:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	if bg == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	if bh == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	if bi == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[34]))
	if ai == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if bk < 5 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25926304, ai, 5, 8544548, 0)
	a = m.M
	b = m.StepsLeft
b:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1292)) = uint8(bl)
	m.StepsLeft = b - 1
	bm = Fn6744(m, bf, G+-56)
	a = m.M
	b = m.StepsLeft
	aj = bm
n:
	m.G0 = e - -64
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	o = aj
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return o
o:
	ak = 0
	bp = m.G0
	t = bp - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	m.StepsLeft = b - 1
	bq = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bq
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	am = m.G0
	p = am - 16
	m.G0 = p
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if an&48 != 0 {
		n = l2
		goto f
	}
	l = l2
	J = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 25437567 {
		n = l
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+672))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if ar == at {
		n = l
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if h == 0 {
		goto a
	}
	y = h & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au != 0 {
		goto a
	}
	K = y - -64
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(h)>>6)&16380-256)))))
	L = int32(uint32(h) >> 3)
	if int32(uint32(av)>>(uint(L)%32))&1 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+32))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if aw != 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aA == 1 {
		goto a
	}
	Q = 1
	R = L&131071 + Q
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(R)>>3)&32764-256)))))
	if int32(uint32(aC)>>(uint(R)%32))&Q == aB {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
a:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aD&48 == 0 {
		l = h
		J = S
		goto p
	}
	n = h
f:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if aF&48 == 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	aH = Fn1423(m, n, p+8)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto t
	}
	br = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(k+-56))) = br
	T = 1
u:
	m.G0 = p + 16
	if T == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+560))
	if U == 0 {
		goto g
	}
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32, int64))(m, 1, 8535553, bs)
	a = m.M
	b = m.StepsLeft
g:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = aK
	goto j
t:
	aI = m.G0
	i = aI - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8524949
	A = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	aJ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, aJ, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = A
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	N = 7
	O = h & N
	if O == N {
		goto v
	}
	P = O
w:
	m.StepsLeft = b - 1
	Fn3508(m, ax, h&-8, P)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[15])))
	P = az
	goto w
r:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aG == 25436536 {
		T = 0
		goto u
	}
	goto s
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
	if aM == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	if aN == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	if W == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[35]))
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	if aQ < 5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25926304, W, 5, 8544548, 0)
	a = m.M
	b = m.StepsLeft
d:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1292)) = uint8(aR)
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if X == aS {
		goto x
	}
	Y = X
y:
	B = 1
	C = Y + B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	if C == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = 56
	j = aV + C*Z
	*(*int64)(unsafe.Add(a, uint32(j-8))) = 0
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j-16))) = u
	*(*int64)(unsafe.Add(a, uint32(j-24))) = u
	*(*int64)(unsafe.Add(a, uint32(j-32))) = u
	*(*int64)(unsafe.Add(a, uint32(j-40))) = u
	*(*int64)(unsafe.Add(a, uint32(j-48))) = base.I64_extend_i32_u(l2) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(j-52))) = 0
	*(*uint8)(unsafe.Add(a, uint32(j-Z))) = uint8(H)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW != 0 {
		o = B
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q == 0 {
		o = B
		goto c
	}
	D = 56
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E != D {
		goto z
	}
	if r == 56 {
		s = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 56
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	s = r
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX
	F = 1
	if q == F {
		o = F
		goto c
	}
	aa = 56
	f = s
	g = s + q*aa - aa
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	ab = 56
	ac = f + ab
	ad = g - ab
	if uint32(ac) < uint32(ad) {
		f = ac
		g = ad
		goto B
	}
	o = F
	goto c
x:
	m.StepsLeft = b - 1
	aT = Fn2043(m, d+16)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
		Y = aU
		goto y
	}
	o = 0
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	goto A
z:
	if r != 56 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 56
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	s = D
	goto h
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, af, a2+72)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a6)
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(k+-48))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bO | -498216206336
	if a5 == ag {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a8 == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a9 == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, _consts[33]))
	if ba == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	if ah == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if bc < 5 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25926304, ah, 5, 8544571, 0)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	bd = Fn6744(m, a7+32, G+-56)
	a = m.M
	b = m.StepsLeft
	aj = bd
	goto n
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aZ, b, K, j, L, h, o, N, p, r, a0, x, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, e, O, k, P, bb, bc, Q, y, z, A int32
	var R, bd, be, bf, bg, bh, S, bi, bj, B, T, q, bk, bl, U, V int32
	var bm, l, W, bn, bo, bp, bq, br, bs, g, C, bt, X, bu, Y, D int32
	var bv, bw, Z, aa, bx, by, ab, bz, ac, ad, bA, bB, ae, bC, n, bD int32
	var bE, bF, bG, af, ag, s, ah, E, bH, f, ai, t, i, bI, bJ, bK int32
	var aj, bL, ak, al, am, an, bM, ao, bN, bO, bP, F, ap, aq, ar, as int32
	var bQ, at, bR, bS, bT, au, bU, bV, bW, u, v, av, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aw, b6, ax, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, ay, cf, az, cg, aA, aB, aC, aD, aE, ch, d, aF, ci, cj, aG int32
	var aH, ck, cl, cm, cn, co, aI, aJ, aK, cp, w, cq, cr, cs, ct, H int32
	var cu, cv, I, cw, cx, cy, cz, cA, cB, aL, aM, aN, aO, aP, cC, cD int32
	var cE, cF, aQ, aR, aS int32
	var aT, cG, aU, aV, J, cH, cI, aW, cJ, cK, cL, cM, aX, cN, aY int64
	_, _ = b1, cb
	aZ = m.G0
	b = aZ - 160
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(L+48)))
	if aT&-4294967296 == -498216206336 {
		goto l
	}
	h = L
m:
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(h+52))))
	if cG<<32 == -541165879296 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aQ
	m.G0 = b + 160
	m.StepsLeft = c
	return aR
i:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aQ = cF
	aR = aP
	aS = cE
	goto h
o:
	aO = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, aO, 1)
	a = m.M
	c = m.StepsLeft
	aP = aO
	goto i
l:
	h = base.I32_wrap_i64(aT)
	goto m
n:
	aU = *(*int64)(unsafe.Add(a, uint32(h+56)))
	if aU&-4294967296 == -523986010112 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+116)) = uint32(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	o = 5
	N = h + 56
	aV = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(aV) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(aV)
	r = p & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a1 == 0 {
		goto d
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if a3 == 1 {
		goto q
	}
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, a8, p, ba)
	a = m.M
	c = m.StepsLeft
d:
	J = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(N))) = J
	if uint64(J) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if O != h {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(k) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = bc + k
	if uint32(Q) < uint32(o) {
		goto e
	}
	y = 6
	z = Q
t:
	if uint32(o) < uint32(k) {
		goto u
	}
	A = k
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	if uint32(y) < uint32(z) {
		goto w
	}
	R = y
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = R - A
y:
	S = 48
	bi = *(*int32)(unsafe.Add(a, uint32(h+S)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25380716
	B = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = *(*int32)(unsafe.Add(a, uint32(T+32)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	U = bl & S
	if U != 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bm&48 != 0 {
		n = q
		goto f
	}
	l = q
	W = V
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bo != 25437567 {
		n = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+672))
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bq == bs {
		n = l
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if g == 0 {
		goto c
	}
	C = g & -1048576
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if bt != 0 {
		goto c
	}
	X = C - -64
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(g)>>6)&16380-256)))))
	Y = int32(uint32(g) >> 3)
	if int32(uint32(bu)>>(uint(Y)%32))&1 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bv != 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bz == 1 {
		goto c
	}
	ac = 1
	ad = Y&131071 + ac
	bA = 0
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(ad)>>3)&32764-256)))))
	if int32(uint32(bB)>>(uint(ad)%32))&ac == bA {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
c:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bC&48 == 0 {
		l = g
		W = ae
		goto A
	}
	n = g
f:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if bE&48 == 0 {
		goto C
	}
D:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	af = n
	ag = bG + 16
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	cH = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(base.B2i32(U == s))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	E = b + 120
	bH = m.G0
	f = bH - 16
	m.G0 = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai == ah {
		goto F
	}
	t = ai
G:
	switch t - 2 {
	case 0:
		i = s
		goto a
	default:
	case 3:
		goto H
	case 7:
		goto I
	case 11:
		goto J
	case 15:
		goto K
	case 19:
		goto L
	case 23:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aQ = K
	aR = 1
	aS = j
	goto h
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto d
	}
	goto r
N:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
e:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bd != 1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if be != 0 {
		goto b
	}
	if O != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bg) < uint32(bh) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	P = 6
	if uint32(P) < uint32(k) {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	y = P
	z = bb + k
	goto t
u:
	A = o
	goto v
w:
	R = z
	goto x
O:
	m.StepsLeft = c - 1
	bf = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto N
	}
	goto P
z:
	af = q
	ag = T + 16
	goto E
B:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Z = 7
	aa = g & Z
	if aa == Z {
		goto Q
	}
	ab = aa
R:
	m.StepsLeft = c - 1
	Fn3508(m, bw, g&-8, ab)
	a = m.M
	c = m.StepsLeft
	goto c
Q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[15])))
	ab = by
	goto R
C:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bF == 25436536 {
		goto o
	}
	goto D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if F != 0 {
		goto T
	}
	aL = ar
	aM = s
	aN = j
U:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	aP = aM
	goto i
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+56)))
	aj = *(*int32)(unsafe.Add(a, uint32(bK+i<<2)+876))
	if aj != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	ak = Fn5434(m, l0, t)
	a = m.M
	c = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	if ak == 0 {
		goto W
	}
	an = f + 12
X:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = 0
	m.StepsLeft = c - 1
	bN = Fn1633(m, l0, t, base.B2i32(bM != ao), an, ao)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = bN
	ap = bP
	aq = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	m.G0 = f + 16
	goto S
H:
	i = 1
	goto a
M:
	i = 6
	goto a
L:
	i = 5
	goto a
K:
	i = 4
	goto a
J:
	i = 3
	goto a
I:
	i = 2
	goto a
F:
	t = 2
	goto G
W:
	F = 0
	ap = am
	aq = al
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 20
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bL
	an = f + 12
	goto X
T:
	as = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + as
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+1724))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + as
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	au = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(bU)+644)))
	aW = cI | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E | 4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	bW = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	u = b + 68
	v = b + 56
	av = b + 20
	m.StepsLeft = c - 1
	bX = Fn7000(m, l0, u, v, b+136, av)
	a = m.M
	c = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bX != 0 {
		goto Z
	}
aa:
	I = 0
j:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = cB
	aM = I
	aN = cA
	goto U
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != 0 {
		goto ac
	}
	aw = 8637704
ad:
	cJ = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 120 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	b6 = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ax = b + 20
	m.StepsLeft = c - 1
	b7 = Fn7000(m, l0, u, v, b+136, ax)
	a = m.M
	c = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b7 != 0 {
		goto ae
	}
af:
	I = 0
	goto j
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b0 == 0 {
		goto ab
	}
	m.StepsLeft = c - 1
	b1 = Fn1070(m, av, l0, u, v)
	a = m.M
	c = m.StepsLeft
	goto aa
ac:
	aw = l2 + 16
	goto ad
ag:
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	G = 0
	m.StepsLeft = c - 1
	cd = Fn2064(m, b+72, l0, bi, b+128)
	a = m.M
	c = m.StepsLeft
	if cd == G {
		H = G
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ay = ce + 24
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = cf - 1
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(az) | -541165879296
	if az == 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	H = 1
k:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	I = H
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ca == 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	cb = Fn1070(m, ax, l0, u, v)
	a = m.M
	c = m.StepsLeft
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cL = *(*int64)(unsafe.Add(a, uint32(aA+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(cL)
	aB = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	aC = 16
	cM = *(*int64)(unsafe.Add(a, uint32(aA+aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(cM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aD = b + 88
	aE = b + aC
	ch = m.G0
	d = ch - 80
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aF != 0 {
		goto aj
	}
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aJ == 0 {
		w = aI
		goto g
	}
	aK = aJ + 16
	aY = *(*int64)(unsafe.Add(a, uint32(aK)))
	if aY&25 != 8 {
		w = aI
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aK))) = aY&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cp = Fn1951(m, l0, aE, aD)
	a = m.M
	c = m.StepsLeft
	w = cp
g:
	m.G0 = d + 80
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if w == 0 {
		H = G
		goto k
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aF) | -498216206336
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	aX = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cj
	cN = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cN
	aH = d + 16
	m.StepsLeft = c - 1
	ck = Fn5157(m, l0, aH, 8637704, d+24, aH, aG)
	a = m.M
	c = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	w = ck
	goto g
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aZ, b, K, j, L, h, o, N, p, r, a0, x, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, e, O, k, P, bb, bc, Q, y, z, A int32
	var R, bd, be, bf, bg, bh, S, bi, bj, B, T, q, bk, bl, U, V int32
	var bm, l, W, bn, bo, bp, bq, br, bs, g, C, bt, X, bu, Y, D int32
	var bv, bw, Z, aa, bx, by, ab, bz, ac, ad, bA, bB, ae, bC, n, bD int32
	var bE, bF, bG, af, ag, s, ah, E, bH, f, ai, t, i, bI, bJ, bK int32
	var aj, bL, ak, al, am, an, bM, ao, bN, bO, bP, F, ap, aq, ar, as int32
	var bQ, at, bR, bS, bT, au, bU, bV, bW, u, v, av, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aw, b6, ax, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, ay, cf, az, cg, aA, aB, aC, aD, aE, ch, d, aF, ci, cj, aG int32
	var aH, ck, cl, cm, cn, co, aI, aJ, aK, cp, w, cq, cr, cs, ct, H int32
	var cu, cv, I, cw, cx, cy, cz, cA, cB, aL, aM, aN, aO, aP, cC, cD int32
	var cE, cF, aQ, aR, aS int32
	var aT, cG, aU, aV, J, cH, cI, aW, cJ, cK, cL, cM, aX, cN, aY int64
	_, _ = b1, cb
	aZ = m.G0
	b = aZ - 160
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(L+48)))
	if aT&-4294967296 == -498216206336 {
		goto l
	}
	h = L
m:
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(h+52))))
	if cG<<32 == -541165879296 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aQ
	m.G0 = b + 160
	m.StepsLeft = c
	return aR
i:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aQ = cF
	aR = aP
	aS = cE
	goto h
o:
	aO = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, aO, 1)
	a = m.M
	c = m.StepsLeft
	aP = aO
	goto i
l:
	h = base.I32_wrap_i64(aT)
	goto m
n:
	aU = *(*int64)(unsafe.Add(a, uint32(h+56)))
	if aU&-4294967296 == -523986010112 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+116)) = uint32(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	o = 5
	N = h + 56
	aV = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(aV) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(aV)
	r = p & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a1 == 0 {
		goto d
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if a3 == 1 {
		goto q
	}
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, a8, p, ba)
	a = m.M
	c = m.StepsLeft
d:
	J = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(N))) = J
	if uint64(J) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if O != h {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(k) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = bc + k
	if uint32(Q) < uint32(o) {
		goto e
	}
	y = 6
	z = Q
t:
	if uint32(o) < uint32(k) {
		goto u
	}
	A = k
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	if uint32(y) < uint32(z) {
		goto w
	}
	R = y
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = R - A
y:
	S = 48
	bi = *(*int32)(unsafe.Add(a, uint32(h+S)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25380716
	B = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = *(*int32)(unsafe.Add(a, uint32(T+32)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	U = bl & S
	if U != 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bm&48 != 0 {
		n = q
		goto f
	}
	l = q
	W = V
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bo != 25437567 {
		n = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+672))
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bq == bs {
		n = l
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if g == 0 {
		goto c
	}
	C = g & -1048576
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if bt != 0 {
		goto c
	}
	X = C - -64
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(g)>>6)&16380-256)))))
	Y = int32(uint32(g) >> 3)
	if int32(uint32(bu)>>(uint(Y)%32))&1 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bv != 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bz == 1 {
		goto c
	}
	ac = 1
	ad = Y&131071 + ac
	bA = 0
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(ad)>>3)&32764-256)))))
	if int32(uint32(bB)>>(uint(ad)%32))&ac == bA {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
c:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bC&48 == 0 {
		l = g
		W = ae
		goto A
	}
	n = g
f:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if bE&48 == 0 {
		goto C
	}
D:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	af = n
	ag = bG + 16
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	cH = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(base.B2i32(U == s))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	E = b + 120
	bH = m.G0
	f = bH - 16
	m.G0 = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai == ah {
		goto F
	}
	t = ai
G:
	switch t - 2 {
	case 0:
		i = s
		goto a
	default:
	case 3:
		goto H
	case 7:
		goto I
	case 11:
		goto J
	case 15:
		goto K
	case 19:
		goto L
	case 23:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aQ = K
	aR = 1
	aS = j
	goto h
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto d
	}
	goto r
N:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
e:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bd != 1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if be != 0 {
		goto b
	}
	if O != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bg) < uint32(bh) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	P = 6
	if uint32(P) < uint32(k) {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	y = P
	z = bb + k
	goto t
u:
	A = o
	goto v
w:
	R = z
	goto x
O:
	m.StepsLeft = c - 1
	bf = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto N
	}
	goto P
z:
	af = q
	ag = T + 16
	goto E
B:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Z = 7
	aa = g & Z
	if aa == Z {
		goto Q
	}
	ab = aa
R:
	m.StepsLeft = c - 1
	Fn3508(m, bw, g&-8, ab)
	a = m.M
	c = m.StepsLeft
	goto c
Q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[15])))
	ab = by
	goto R
C:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bF == 25436536 {
		goto o
	}
	goto D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if F != 0 {
		goto T
	}
	aL = ar
	aM = s
	aN = j
U:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	aP = aM
	goto i
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+56)))
	aj = *(*int32)(unsafe.Add(a, uint32(bK+i<<2)+876))
	if aj != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	ak = Fn5434(m, l0, t)
	a = m.M
	c = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	if ak == 0 {
		goto W
	}
	an = f + 12
X:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = 0
	m.StepsLeft = c - 1
	bN = Fn1633(m, l0, t, base.B2i32(bM != ao), an, ao)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = bN
	ap = bP
	aq = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	m.G0 = f + 16
	goto S
H:
	i = 1
	goto a
M:
	i = 6
	goto a
L:
	i = 5
	goto a
K:
	i = 4
	goto a
J:
	i = 3
	goto a
I:
	i = 2
	goto a
F:
	t = 2
	goto G
W:
	F = 0
	ap = am
	aq = al
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 20
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bL
	an = f + 12
	goto X
T:
	as = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + as
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+1724))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + as
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	au = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(bU)+1552)))
	aW = cI | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E | 4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	bW = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	u = b + 68
	v = b + 56
	av = b + 20
	m.StepsLeft = c - 1
	bX = Fn7000(m, l0, u, v, b+136, av)
	a = m.M
	c = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bX != 0 {
		goto Z
	}
aa:
	I = 0
j:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = cB
	aM = I
	aN = cA
	goto U
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+1512))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != 0 {
		goto ac
	}
	aw = 8637704
ad:
	cJ = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 120 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	b6 = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ax = b + 20
	m.StepsLeft = c - 1
	b7 = Fn7000(m, l0, u, v, b+136, ax)
	a = m.M
	c = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b7 != 0 {
		goto ae
	}
af:
	I = 0
	goto j
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b0 == 0 {
		goto ab
	}
	m.StepsLeft = c - 1
	b1 = Fn1070(m, av, l0, u, v)
	a = m.M
	c = m.StepsLeft
	goto aa
ac:
	aw = l2 + 16
	goto ad
ag:
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	G = 0
	m.StepsLeft = c - 1
	cd = Fn2064(m, b+72, l0, bi, b+128)
	a = m.M
	c = m.StepsLeft
	if cd == G {
		H = G
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ay = ce + 24
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = cf - 1
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(az) | -541165879296
	if az == 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	H = 1
k:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	I = H
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ca == 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	cb = Fn1070(m, ax, l0, u, v)
	a = m.M
	c = m.StepsLeft
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cL = *(*int64)(unsafe.Add(a, uint32(aA+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(cL)
	aB = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	aC = 16
	cM = *(*int64)(unsafe.Add(a, uint32(aA+aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(cM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aD = b + 88
	aE = b + aC
	ch = m.G0
	d = ch - 80
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aF != 0 {
		goto aj
	}
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aJ == 0 {
		w = aI
		goto g
	}
	aK = aJ + 16
	aY = *(*int64)(unsafe.Add(a, uint32(aK)))
	if aY&25 != 8 {
		w = aI
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aK))) = aY&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cp = Fn1951(m, l0, aE, aD)
	a = m.M
	c = m.StepsLeft
	w = cp
g:
	m.G0 = d + 80
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if w == 0 {
		H = G
		goto k
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aF) | -498216206336
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	aX = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cj
	cN = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cN
	aH = d + 16
	m.StepsLeft = c - 1
	ck = Fn5157(m, l0, aH, 8637704, d+24, aH, aG)
	a = m.M
	c = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	w = ck
	goto g
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, l, bg, bh, bi, av, bj, bk, bl, y, bm, bn, bo, bp, bq int32
	var I, br, bs, bt, bu, bv, bw, aw, z, ac, bx, by, ad, bz, ae, bA int32
	var ax, bB, bC, bD, bE, bF, af, ay, az, bG, bH, bI, bJ, bK, J, K int32
	var bL, n, bM, bN, L, A, bO, bP, ag, bQ, bR, aA, bS, aB, N, ah int32
	var bT, bU, aC, bV, bW, bX, aD, bY, bZ, d, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, aE, b8, aF, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, j, O, i, aG, cl, cm, cn, aH, co, e, cp, cq, cr, cs, ct int32
	var cu, cv, cw, aI, cx, aJ, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, k, w, aK, cK, cL, cM, cN, cO, P, aL, B, Q, aM, ai int32
	var r, aj, aN, aO, aP, cP, aQ, C, cQ, cR, o, D, s, cS, aR, aS int32
	var cT, E, R, cU, aT, f, cV, aU, h, aV, aW, S, aX, cW, F, cX int32
	var T, aY, cY, cZ, aZ, a0, c0, ak, U, c1, V, al, c2, c3, a1, a2 int32
	var a3, a4, c4, am, W, c5, X, an, c6, c7, a5, a6, a7, c8, G, c9 int32
	var Y, a8, da, db, a9, ba, Z, H, dc, dd, de, df, ao, ap, aq, ar int32
	var dg, dh, di int32
	var aa, as, bb, dj, dk, bc, at, dl, p, t, bd, au, dm, q, u, x int64
	var be int64
	var bf, dn, v, ab float64
	_, _, _ = bk, bn, dg
	g = m.G0
	c = g + -64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	if l != 0 {
		goto t
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = aa & -4294967296
	if as != -498216206336 {
		goto v
	}
	I = base.I32_wrap_i64(aa)
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 25380952 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	aw = bw | 4
	z = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bx&16 == 0 {
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if by&8 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if ae == 0 {
		af = ad
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if bA == 0 {
		af = ad
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if ax == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	bD = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, bC, aw, z)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	af = bF
l:
	ay = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ay != 0 {
		z = ay
		goto w
	}
x:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -523986010112
	J = g + -16
	K = 0
	bL = m.G0
	n = bL - 16
	m.G0 = n
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(K)
	m.StepsLeft = b - 1
	bM = Fn6859(m, l0, I, bK, n+12, n)
	a = m.M
	b = m.StepsLeft
	if bM == K {
		N = K
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bN == 0 {
		goto y
	}
	bb = *(*int64)(unsafe.Add(a, uint32(n)))
	L = base.I32_wrap_i64(bb)
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	switch base.I32_wrap_i64(int64(uint64(bb)>>32))&255 - 3 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if L&24 != 0 {
		N = K
		goto g
	}
	ag = int32(uint32(L) >> 8)
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aA = int32(uint32(bR)>>6) & 31
	if uint32(ag) < uint32(aA) {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aB = bS + (ag-aA)<<3
C:
	dk = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(J))) = dk
m:
	N = 1
g:
	m.G0 = n + 16
	if N == 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if bc&-4294967296 != -498216206336 {
		goto a
	}
	ah = base.I32_wrap_i64(bc)
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if base.B2i32(aC != 25515568)&base.B2i32(aC != 25515592) != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if bV&96 != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if bW != 1021 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I+16)))
	O = bX
n:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	i = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	if O == 0 {
		goto D
	}
	if l1 == 0 {
		goto E
	}
	aH = l2 + 16
	bd = *(*int64)(unsafe.Add(a, uint32(aH)))
	if bd&-4294967296 == -489626271744 {
		goto F
	}
	co = m.G0
	e = co - 16
	m.G0 = e
	au = *(*int64)(unsafe.Add(a, uint32(aH)))
	if au&-4294967296 == -498216206336 {
		goto G
	}
	q = au
H:
	u = q & -4294967296
	if u != -541165879296 {
		goto I
	}
	m.StepsLeft = b - 1
	ct = Fn1778(m, l0, base.I32_wrap_i64(q), 0)
	a = m.M
	b = m.StepsLeft
	k = ct
b:
	m.G0 = e + 16
	w = k
J:
	if w == 0 {
		goto K
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cL&16 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	cN = Fn5955(m, w, l0)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = cN
	aL = cO
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(i))) = g + -28
	if P != 0 {
		B = P
		goto o
	}
	H = 0
e:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+48))
	df = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ao = H
	ap = df
	aq = de
p:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ar != 0 {
		goto N
	}
O:
	m.G0 = c - -64
	m.StepsLeft = b
	return ao
t:
	bg = 8506935
	bh = 8498158
	bi = g + -4
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bj) <= uint32(av) {
		goto P
	}
Q:
	bk = 4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+4))))
	y = bl + av*40
	bm = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(bg))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+4)), uint32(bh))
	bn = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+8)), uint32(bi))
	bo = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+32)), uint32(bo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+24)), uint32(bm))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	bq = bp + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(bq))
	goto u
P:
	m.StepsLeft = b - 1
	Fn5250(m, l)
	a = m.M
	b = m.StepsLeft
	goto Q
a:
	bZ = m.G0
	d = bZ - 16
	m.G0 = d
	at = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if at&-4294967296 == -498216206336 {
		goto R
	}
	p = at
S:
	t = p & -4294967296
	if t != -541165879296 {
		goto T
	}
	m.StepsLeft = b - 1
	b4 = Fn1778(m, l0, base.I32_wrap_i64(p), 0)
	a = m.M
	b = m.StepsLeft
	j = b4
c:
	m.G0 = d + 16
	O = j
	goto n
U:
	if aa&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8498158
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if as == -532575944704 {
		goto V
	}
	aD = 8529440
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + -16
	ao = 0
	ap = bY
	aq = l0 + 24
	goto p
v:
	if as != -489626271744 {
		goto U
	}
	O = base.I32_wrap_i64(aa)
	goto n
X:
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(az)
	m.StepsLeft = b - 1
	bG = Fn6859(m, l0, z, aw, g+-28, g+-16)
	a = m.M
	b = m.StepsLeft
	if bG == az {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if bH != 0 {
		goto a
	}
	goto x
d:
	goto X
y:
	*(*int64)(unsafe.Add(a, uint32(J))) = -523986010112
	goto m
A:
	m.StepsLeft = b - 1
	bP = Fn6155(m, A, L, J)
	a = m.M
	b = m.StepsLeft
	N = bP
	goto g
z:
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dj = *(*int64)(unsafe.Add(a, uint32(bO+L<<3)))
	*(*int64)(unsafe.Add(a, uint32(J))) = dj
	goto m
B:
	aB = A + ag<<3 + 16
	goto C
V:
	aD = 8480040
	goto W
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[18])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+1300))
	j = ck
	goto c
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	j = 0
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0
	m.StepsLeft = b - 1
	b1 = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto Z
	}
	dl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	p = dl
	goto S
aa:
	if uint64(p) <= 18446743528248705023 {
		goto ab
	}
	if t <= -493921239041 {
		goto ac
	}
	if t != -493921239040 {
		goto ad
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b9
	m.StepsLeft = b - 1
	ca = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	j = ca
	goto c
T:
	if t != -489626271744 {
		goto aa
	}
	j = base.I32_wrap_i64(p)
	goto c
ab:
	m.StepsLeft = b - 1
	b5 = Fn1790(m, l0, base.F64_reinterpret_i64(p), 10)
	a = m.M
	b = m.StepsLeft
	j = b5
	goto c
q:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[18])))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+2112))
	j = cf
	goto c
ac:
	if t == -532575944704 {
		goto Y
	}
	if t != -515396075520 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[18])))
	if base.I32_wrap_i64(p) != 0 {
		goto ae
	}
	aE = 544
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+aE)))
	j = b8
	goto c
ae:
	aE = 1876
	goto af
ad:
	if t != -485331304448 {
		goto q
	}
	aF = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aF)
	a = m.M
	b = m.StepsLeft
	j = aF
	goto c
D:
	ao = 0
	ap = aG
	aq = i
	goto p
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = aM - ai
	if uint32(l1) < 2 {
		goto ag
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	be = x & -4294967296
	if be == -523986010112 {
		goto ah
	}
	if be == -541165879296 {
		goto ai
	}
	if uint64(x) <= 18446743536838639615 {
		goto aj
	}
	m.StepsLeft = b - 1
	cP = Fn1672(m, l0, l2+24, g+-40)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto ak
	}
	dn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	v = dn
al:
	if base.F64_ne(v, v) != 0 {
		goto am
	}
	aQ = 0
	if base.F64_eq(v, float64(0)) != 0 {
		C = aQ
		goto f
	}
	if uint64(base.I64_reinterpret_f64(v)&9223372036854775807) < 9218868437227405312 {
		goto an
	}
	ab = v
ao:
	if base.F64_le(ab, float64(0)) != 0 {
		C = aQ
		goto f
	}
	if base.F64_lt(ab, base.F64_convert_i32_s(r)) == 0 {
		C = r
		goto f
	}
	C = base.I32_trunc_sat_f64_s(ab)
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = C
	D = cQ
	s = cR
h:
	if D == s {
		goto ap
	}
	if uint32(aM) < uint32(ai) {
		goto aq
	}
	if ai == 0 {
		goto ar
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cS&16 == 0 {
		goto as
	}
	E = D
	R = s
at:
	cU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT&64 != 0 {
		goto au
	}
	f = cU
av:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU&64 != 0 {
		goto aw
	}
	h = cV
ax:
	aV = 1024
	aW = aT & aV
	S = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aU&aV != 0 {
		goto ay
	}
	if aW != 0 {
		goto az
	}
	a7 = 1
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	G = h + o<<(uint(a7)%32)
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if c8 == c9 {
		goto aB
	}
aC:
	a9 = G - 2
	if uint32(h) <= uint32(a9) {
		G = a9
		goto aA
	}
i:
	Z = -1
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Z) | -541165879296
k:
	H = 1
	goto e
E:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+2112))
	P = cn
	aL = g + -16
	goto M
F:
	w = base.I32_wrap_i64(bd)
	goto J
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[18])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+1300))
	k = cJ
	goto b
aE:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	k = 0
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cp
	m.StepsLeft = b - 1
	cq = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto aE
	}
	dm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	q = dm
	goto H
aF:
	if uint64(q) <= 18446743528248705023 {
		goto aG
	}
	if u <= -493921239041 {
		goto aH
	}
	if u != -493921239040 {
		goto aI
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cy
	m.StepsLeft = b - 1
	cz = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	k = cz
	goto b
I:
	if u != -489626271744 {
		goto aF
	}
	k = base.I32_wrap_i64(q)
	goto b
aG:
	m.StepsLeft = b - 1
	cu = Fn1790(m, l0, base.F64_reinterpret_i64(q), 10)
	a = m.M
	b = m.StepsLeft
	k = cu
	goto b
r:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[18])))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+2112))
	k = cE
	goto b
aH:
	if u == -532575944704 {
		goto aD
	}
	if u != -515396075520 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[18])))
	if base.I32_wrap_i64(q) != 0 {
		goto aJ
	}
	aI = 544
aK:
	cx = *(*int32)(unsafe.Add(a, uint32(cw+aI)))
	k = cx
	goto b
aJ:
	aI = 1876
	goto aK
aI:
	if u != -485331304448 {
		goto r
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aJ)
	a = m.M
	b = m.StepsLeft
	k = aJ
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cK
	H = aK
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cM
	B = w
	goto o
ak:
	H = 0
	goto e
ag:
	o = r
	D = B
	s = Q
	goto h
ah:
	o = r
	D = B
	s = Q
	goto h
ai:
	aj = base.I32_wrap_i64(x)
	if r < aj {
		goto aL
	}
	aN = aj
aM:
	aO = 0
	if aO < aj {
		goto aN
	}
	aP = aO
aO:
	o = aP
	D = B
	s = Q
	goto h
aL:
	aN = r
	goto aM
aN:
	aP = aN
	goto aO
aj:
	if uint64(x) < 18446743528248705024 {
		goto aP
	}
	bf = base.F64_convert_i32_s(base.I32_wrap_i64(x))
aQ:
	v = bf
	goto al
aP:
	bf = base.F64_reinterpret_i64(x)
	goto aQ
am:
	C = r
	goto f
an:
	ab = base.F64_add(base.F64_trunc(v), float64(0))
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	goto k
aq:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	goto k
ar:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(o) | -541165879296
	goto k
as:
	aR = 0
	m.StepsLeft = b - 1
	aS = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	if aS == aR {
		H = aR
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = cT
	R = aS
	goto at
au:
	f = E + 8
	goto av
aw:
	h = R + 8
	goto ax
s:
	Z = (ba - h) >> 1
	goto j
ay:
	aX = o + h
	if aW != 0 {
		goto aR
	}
	a0 = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ak = o + h + a0
	U = aX
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c1 == c0 {
		goto aT
	}
aU:
	a1 = 1
	a2 = U - a1
	if uint32(h) <= uint32(a2) {
		ak = ak - a1
		U = a2
		goto aS
	}
	goto i
aR:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = aX
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cW == cX {
		goto aW
	}
aX:
	aZ = F - 1
	if uint32(h) <= uint32(aZ) {
		F = aZ
		goto aV
	}
	goto i
aW:
	T = 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = T + f
	if uint32(S+f) <= uint32(aY) {
		goto aZ
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T+F))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cY == cZ {
		T = T + 1
		goto aY
	}
	goto aX
aZ:
	Z = F - h
	goto j
aT:
	V = f + 2
	al = ak
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f+S<<(uint(a0)%32)) <= uint32(V) {
		goto a1
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if c2 == c3 {
		V = V + 2
		al = al + 1
		goto a0
	}
	goto aU
a1:
	Z = U - h
	goto j
az:
	a3 = 1
	a4 = h + o<<(uint(a3)%32)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	am = a4 + 2
	W = a4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if c4 == c5 {
		goto a3
	}
a4:
	a5 = 2
	a6 = W - a5
	if uint32(h) <= uint32(a6) {
		am = am - a5
		W = a6
		goto a2
	}
	goto i
a3:
	X = f + a3
	an = am
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S+f) <= uint32(X) {
		ba = W
		goto s
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if c6 == c7 {
		X = X + 1
		an = an + 2
		goto a5
	}
	goto a4
aB:
	Y = 2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = Y + f
	if uint32(f+S<<(uint(a7)%32)) <= uint32(a8) {
		ba = G
		goto s
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(Y+G))))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if da == db {
		Y = Y + 2
		goto a6
	}
	goto aC
N:
	dg = 8
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	di = dh - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar)+8)), uint32(di))
	goto O
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bh, q, bi, f, aw, ax, ay, bj, az, aA, X, c, aB, bk, r int32
	var Y, Z, aa, ab, aC, aD, aE, aF, n, s, aG, aH, aI, bl, bm, D int32
	var ac, g, aJ, bn, t, ad, ae, aK, aL, aM, af, E, aN, F, ag, u int32
	var v, w, bo, x, o, aO, aP, aQ, G, aR, aS, H, ah, h, aT, bp int32
	var y, ai, aj, ak, al, aU, aV, aW, aX, I, am, d, e, i, J, K int32
	var p, an, j, aY, bq, br, ao, aZ, a0, bs, k, L, ap, a1, N, z int32
	var a2, O, P, a3, bt, a4, a5, a6, Q, R, a7, bu, a8, a9, S, bv int32
	var ba, bw, bb, bx, T, aq, l, bc, by, A, ar, as, bd, be, bf, U int32
	var at, bg, V, au, B, W, C, bz, bA int32
	var bB, bC, bD int64
	av = 0
	bh = m.G0
	q = bh - 16
	m.G0 = q
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bi != 1 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = 4
	if base.B2i32(uint32(f) < 2)|(base.B2i32(f == aw)|base.B2i32(8 < uint32(f)))&base.B2i32(uint32(aw) <= uint32(f)) != 0 {
		goto j
	}
	if f != 0 {
		goto s
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	aA = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(X) <= uint32(c) {
		n = aA
		s = av
		goto b
	}
	aB = X - c
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aA
	Y = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r+(bk+c)))))
	if uint32((Z&223-65)&255) < 26 {
		aD = 1
		goto k
	}
	if uint32((Z-48)&255) < 10 {
		aD = 2
		goto k
	}
	aa = 4
	ab = 0
	aC = r + c
	if uint32(aC) <= uint32(c) {
		goto v
	}
	if Z != 45 {
		goto w
	}
	if uint32(aC+1) < uint32(X) {
		n = r
		s = Y
		goto b
	}
	d = ab
	e = 0
	i = aa
a:
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	J = d
	K = e
c:
	p = l2 + 20
	an = J
	j = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= 4 {
		goto y
	}
	if 8 < uint32(j) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = br
z:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	if j != 0 {
		goto A
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if a0 == bs {
		goto C
	}
	ba = a0
D:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bb = bw + ba*9
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(bb)+1)) = bD
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(j)
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bx + 1
	T = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aq) <= uint32(l) {
		V = T
		au = T
		goto l
	}
	bc = aq - l
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = T
	ar = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A+(by+l)))))
	if uint32((as&223-65)&255) < 26 {
		goto F
	}
	if 10 <= uint32((as-48)&255) {
		goto G
	}
	bd = 2
H:
	be = bd | ar
	bf = A + 1
	if bc != bf {
		A = bf
		ar = be
		goto E
	}
	V = bc
	au = be
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V + l + 1
	B = V
	W = au
	C = l
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	an = C
	j = B
	goto x
f:
	m.G0 = q + 16
	m.StepsLeft = b
	return
m:
	switch aO&255 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		J = x
		K = o
		goto c
	}
K:
	x = c
	o = n
	aO = s
	goto m
j:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(bo)
	goto f
s:
	ax = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ay != 0 {
		goto L
	}
	az = ax
M:
	base.MemoryCopy(m, l2+ax, az, f)
	goto t
L:
	az = ay + bj
	goto M
b:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n + c + aG
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	if base.B2i32(s&255 != aG)|base.B2i32(n != 4) != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH != 0 {
		goto N
	}
	aI = 1
O:
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	bm = 4
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(l2)+10)) = bl
	D = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ac) <= uint32(g) {
		F = D
		ag = D
		goto n
	}
	aJ = ac - g
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = D
	ad = D
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t+(bn+g)))))
	if uint32((ae&223-65)&255) < 26 {
		goto Q
	}
	if 10 <= uint32((ae-48)&255) {
		goto R
	}
	aK = 2
S:
	aL = aK | ad
	aM = t + 1
	if aJ != aM {
		t = aM
		ad = aL
		goto P
	}
	F = aJ
	ag = aL
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F + g + 1
	u = g
	v = ag
	w = F
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	x = u
	o = w
	aO = v
	goto m
T:
	n = aB
	s = aE
	goto b
k:
	aE = Y | aD
	aF = r + 1
	if aB != aF {
		r = aF
		Y = aE
		goto u
	}
	goto T
v:
	d = ab
	e = 0
	i = aa
	goto a
w:
	d = ab
	e = 0
	i = aa
	goto a
N:
	aI = aH + c
	goto O
R:
	af = 4
	E = 0
	aN = t + g
	if uint32(aN) <= uint32(g) {
		u = E
		v = af
		w = E
		goto g
	}
	if ae != 45 {
		u = E
		v = af
		w = 0
		goto g
	}
	if uint32(ac) <= uint32(aN+1) {
		u = E
		v = af
		w = 0
		goto g
	}
	F = t
	ag = ad
	goto n
Q:
	aK = 1
	goto S
o:
	if G != 0 {
		goto U
	}
V:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(G)
	H = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ah) <= uint32(h) {
		I = H
		am = H
		goto h
	}
	aT = ah - h
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = H
	ai = H
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y+(bp+h)))))
	if uint32((aj&223-65)&255) < 26 {
		aV = 1
		goto p
	}
	if uint32((aj-48)&255) < 10 {
		aV = 2
		goto p
	}
	ak = 4
	al = 0
	aU = y + h
	if uint32(aU) <= uint32(h) {
		goto X
	}
	if aj != 45 {
		goto Y
	}
	if uint32(aU+1) < uint32(ah) {
		I = y
		am = ai
		goto h
	}
	d = al
	e = 0
	i = ak
	goto a
I:
	aQ = 2
	if o != aQ {
		J = x
		K = o
		goto c
	}
	G = aQ
	goto o
J:
	aP = 3
	if o == aP {
		G = aP
		goto o
	}
	J = x
	K = o
	goto c
U:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR != 0 {
		goto Z
	}
	aS = 1
aa:
	base.MemoryCopy(m, l2+15, aS, G)
	goto V
Z:
	aS = x + aR
	goto aa
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I + h + 1
	d = h
	e = I
	i = am
	goto a
ab:
	I = aT
	am = aW
	goto h
p:
	aW = ai | aV
	aX = y + 1
	if aT != aX {
		y = aX
		ai = aW
		goto W
	}
	goto ab
X:
	d = al
	e = 0
	i = ak
	goto a
Y:
	d = al
	e = 0
	i = ak
	goto a
d:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bA)
	goto f
ac:
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(bz)
	goto f
y:
	if j != 4 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aY+an))))
	if uint32((bq-48)&255) < 10 {
		ao = aY
		goto z
	}
	goto d
A:
	if ao != 0 {
		goto ad
	}
	aZ = 1
ae:
	base.MemoryCopy(m, q+8, aZ, j)
	goto B
ad:
	aZ = ao + an
	goto ae
C:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k == l2+32 {
		N = 3
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if L == 0 {
		N = 1
		goto q
	}
	if 119304647 < uint32(L) {
		goto af
	}
	ap = 1
	a1 = L * 18
	N = L<<(uint(ap)%32) | base.B2i32(8 < uint32(ap<<(uint(0-base.I32_clz(a1-ap))%32)-a1))
q:
	m.StepsLeft = b - 1
	z = Fn1061(m, N*9)
	a = m.M
	b = m.StepsLeft
	if l2+32 == k {
		goto ag
	}
	if z == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a6 != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	S = 1
i:
	if S == 0 {
		goto ac
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ba = bv
	goto D
af:
	S = 0
	goto i
ag:
	if z == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a2 == 0 {
		goto r
	}
	O = z
	P = k
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 1
	bB = *(*int64)(unsafe.Add(a, uint32(P+a3)))
	*(*int64)(unsafe.Add(a, uint32(O+a3))) = bB
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bt)
	a4 = 9
	a5 = P + a4
	if uint32(a5) < uint32(k+a2*9) {
		O = O + a4
		P = a5
		goto al
	}
	goto r
ak:
	S = 0
	goto i
ah:
	S = 0
	goto i
ai:
	Q = k
	R = z
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	bC = *(*int64)(unsafe.Add(a, uint32(Q+a7)))
	*(*int64)(unsafe.Add(a, uint32(R+a7))) = bC
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bu)
	a8 = 9
	a9 = Q + a8
	if uint32(a9) < uint32(k+a6*9) {
		Q = a9
		R = R + a8
		goto am
	}
	goto aj
G:
	U = 0
	at = 4
	bg = A + l
	if uint32(bg) <= uint32(l) {
		B = U
		W = at
		C = U
		goto e
	}
	if as != 45 {
		B = U
		W = at
		C = 0
		goto e
	}
	if uint32(aq) <= uint32(bg+1) {
		B = U
		W = at
		C = 0
		goto e
	}
	V = A
	au = ar
	goto l
F:
	bd = 1
	goto H
}
func Fn2534(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, R, S, e, T, aD, p, U, V, aE, W, aF, X, aG, Y int32
	var q, Z, aH, aa, ab, aI, f, ac, ad, ae, g, af, ag, h, ah, z int32
	var A, ai, B, aj, ak, al, C, am, an, D, ao, ap, aq, E, F, ar int32
	var as, at, d, c, au, aJ, G, aK, i, r, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, av, j, s, aW, I, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, k, t, a6, J, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, l, u, bg, K, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, aw int32
	var n, v, br, L, bs, bt, bu, bv, bw, bx, by, bz, bA, o, w, bB int32
	var N, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, O, P, ax int32
	var ay, az int32
	var aA, aB, aC, bO, Q int64
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA + 256
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == x {
		goto g
	}
	R = 32 - base.I32_wrap_i64(aA)&255
	S = int32(1) << (uint(R) % 32)
	if 2 <= uint32(R) {
		goto i
	}
	q = y
	Z = S
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aH & -2
	aa = Z - 1
	if aa != 0 {
		q = q + 4
		Z = aa
		goto j
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto g
	}
	aI = m.G1
	f = aI + 172
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = base.I32_wrap_i64(aB) & 255
	ad = 32 - ac
	ae = ac
	g = ab
	af = ad
	ag = int32(1) << (uint(ad) % 32)
	h = x
	aC = aB
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 2
	z = g + h<<(uint(ah)%32)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = 0
	if base.B2i32(uint32(ah) <= uint32(A))&base.B2i32(A&1 == ai) == ai {
		goto m
	}
	B = int32(uint32(A) >> (uint(ae) % 32))
	aj = g + B<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&1 != 0 {
		goto n
	}
	aq = ak
	E = B
	F = aj
o:
	if E == h {
		goto a
	}
	ar = 2
	as = g + ag<<(uint(ar)%32)
	at = 3
	d = as + E<<(uint(at)%32)
	c = as + h<<(uint(at)%32)
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if uint32(ar) <= uint32(aq) {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == aw {
		goto b
	}
	v = n & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bs == 0 {
		goto b
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bt)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if bu == 1 {
		goto q
	}
r:
	by = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, by, n, bA)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto a
	}
	w = o & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if bC == 0 {
		goto a
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bD)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if bE == 1 {
		goto s
	}
h:
	bI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, o, bK)
	a = m.M
	b = m.StepsLeft
a:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	*(*int32)(unsafe.Add(a, uint32(F))) = bL | 1
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = bN
	P = h
	Q = bO
t:
	if O == 0 {
		goto g
	}
	ax = base.I32_wrap_i64(Q) & 255
	ay = 32 - ax
	az = int32(1) << (uint(ay) % 32)
	if uint32(P) < uint32(az) {
		ae = ax
		g = O
		af = ay
		ag = az
		h = P
		aC = Q
		goto l
	}
g:
	m.StepsLeft = b
	return
i:
	e = y
	T = S & -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = aD & p
	U = 4
	V = e + U
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aE & p
	W = e + 8
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF & p
	X = e + 12
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG & p
	Y = T - U
	if Y != 0 {
		e = e + 16
		T = Y
		goto u
	}
	goto k
m:
	O = g
	P = h + 1
	Q = aC
	goto t
n:
	al = -1
	C = 1
	am = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	D = (C + am) & int32(int64(al<<(uint(af)%32))^int64(al))
	ao = g + D<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap&an != 0 {
		C = C + an
		am = D
		goto v
	}
	aq = ap
	E = D
	F = ao
	goto o
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == G {
		goto c
	}
	r = i & -1048576
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if aL != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if aM == 0 {
		goto c
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aO == 1 {
		goto w
	}
x:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, aS, i, aU)
	a = m.M
	b = m.StepsLeft
c:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == av {
		goto d
	}
	s = j & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if aX == 0 {
		goto d
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aZ == 1 {
		goto y
	}
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, a3, j, a5)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto e
	}
	t = k & -1048576
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a6 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+32))
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if a7 == 0 {
		goto e
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(a8)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if a9 == 1 {
		goto A
	}
B:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bd, k, bf)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto f
	}
	u = l & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bh == 0 {
		goto f
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bi)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bj == 1 {
		goto C
	}
D:
	bn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bn, l, bp)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
	goto a
w:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ != aR {
		goto c
	}
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 != a2 {
		goto d
	}
	goto z
A:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb != bc {
		goto e
	}
	goto B
C:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl != bm {
		goto f
	}
	goto D
q:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw != bx {
		goto b
	}
	goto r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG != bH {
		goto a
	}
	goto h
	goto h
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, L, aC, aD, aE, z, aF, i, N, aG, aH, aI, A int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, O, j, P, aV int32
	var aW, aX, B, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g int32
	var Q, r, ba, R, C, S, bb, T, bc, U, V, bd, be, bf, W, bg int32
	var X, w, bh, x, bi, Y, bj, bk, bl, Z, bm, bn, aa, bo, bp, bq int32
	var ab, br, k, ac, bs, bt, bu, bv, bw, bx, by, D, bz, ad, bA, bB int32
	var ae, bC, af, bD, d, bE, ag, bF, bG, bH, ah, bI, bJ, bK, bL, E int32
	var ai, h, aj, f, bM, bN, bO, ak, l, s, bP, bQ, al, bR, bS, bT int32
	var am, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, n, an, b4, b5, F int32
	var b6, b7, b8, b9, ca, cb, cc, cd, t, u, ao, v, y, ce, G, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, e, ap, o, aq, cp, cq, ar int32
	var H, I, J, as, cr, cs, ct, cu, cv, cw, cx, at, cy, cz, cA, cB int32
	var au, av, aw, ax, p, cC, q, cD, ay, K int64
	az = m.G0
	c = az - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(l3) < uint32(aA) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = *(*int32)(unsafe.Add(a, uint32(aB+l3*36)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(aD) <= uint32(l3) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	z = aE + l3*20
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	if aF&16 != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O != 0 {
		g = O
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if j&-268435456 == 268435456 {
		goto p
	}
	B = j & -268238848
	if B != 537001984 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[28])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+j&65535<<2)))
	g = a6
a:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	Q = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	R = base.B2i32(L&16384 != r)
	C = c + 24
	if base.B2i32(L&32768 != r) == r {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	w = X + 72
	bh = *(*int32)(unsafe.Add(a, uint32(X)+72))
	x = *(*int32)(unsafe.Add(a, uint32(bh+56)))
	if R == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)+536))
	if bn != 0 {
		goto t
	}
	aa = 0
	m.StepsLeft = b - 1
	bo = Fn6632(m, l1, w, 67, 1)
	a = m.M
	b = m.StepsLeft
	if bo == aa {
		k = aa
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ab = bq
u:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+540))
	k = br
c:
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	ac = base.B2i32(k != 0)
v:
	if ac != 0 {
		goto w
	}
	at = r
x:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	m.G0 = c + 48
	m.StepsLeft = b
	return at
f:
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if i&-268435456 == 268435456 {
		goto y
	}
	A = i & -268238848
	if A != 537001984 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[28])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+i&65535<<2)))
	g = aR
	goto a
y:
	N = i & 268435455
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aG) <= uint32(N) {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+N<<2)))
	g = aI
	goto a
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+i&255<<2)+uint32(_consts[37])))
	g = aU
	goto a
z:
	if A == 536936448 {
		aM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28])))
		aO = *(*int32)(unsafe.Add(a, uint32(aN+i&255<<2)+uint32(_consts[38])))
		g = aO
		goto a
	}
	if A != 536870912 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18])))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+i&65535<<2)))
	g = aL
	goto a
p:
	P = j & 268435455
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aV) <= uint32(P) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+P<<2)))
	g = aX
	goto a
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[28])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+j&255<<2)+uint32(_consts[37])))
	g = a9
	goto a
q:
	if B == 536936448 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[28])))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+j&255<<2)+uint32(_consts[38])))
		g = a3
		goto a
	}
	if B != 536870912 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+j&65535<<2)))
	g = a0
	goto a
r:
	if R == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+72))
	T = *(*int32)(unsafe.Add(a, uint32(bb+56)))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+520))
	if bc != 0 {
		goto D
	}
	U = 0
	V = S + 72
	m.StepsLeft = b - 1
	bd = Fn6632(m, l1, V, 65, 1)
	a = m.M
	b = m.StepsLeft
	if bd == U {
		k = U
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+56)))
	W = bf
E:
	bg = *(*int32)(unsafe.Add(a, uint32(W)+524))
	k = bg
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	ac = 1
	goto v
D:
	W = T
	goto E
s:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+528))
	if bi != 0 {
		goto F
	}
	Y = 0
	m.StepsLeft = b - 1
	bj = Fn6632(m, l1, w, 66, 1)
	a = m.M
	b = m.StepsLeft
	if bj == Y {
		k = Y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+56)))
	Z = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+532))
	k = bm
	goto c
F:
	Z = x
	goto G
t:
	ab = x
	goto u
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+56)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+836))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(bx) <= uint32(l3) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(by) <= uint32(l3) {
		goto f
	}
	D = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ad = 36
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+l3*ad)+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ae = 20
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB+l3*ae)+16)))
	af = 12
	bD = m.G0
	d = bD - 32
	m.G0 = d
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d + af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 + ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bE
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag == D {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	bL = Fn5881(m, l1, 25515592, bJ, ag, bK, 0)
	a = m.M
	b = m.StepsLeft
	E = bL
I:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	if E != 0 {
		goto j
	}
	f = 0
k:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	m.G0 = d + 32
	if f != 0 {
		goto J
	}
K:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	at = f
	goto x
j:
	ai = 0
	m.StepsLeft = b - 1
	h = Fn3237(m, l1, 1, 1, d+20)
	a = m.M
	b = m.StepsLeft
	if h == ai {
		f = ai
		goto k
	}
	au = base.I64_extend_i32_u((bC|8)&65535 | bA<<16)
	*(*int64)(unsafe.Add(a, uint32(h+16))) = au | -541165879296
	if base.B2i32(au&96 == 0) == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(D)
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h+32))) = 0
M:
	aj = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	if aj != 0 {
		goto N
	}
O:
	f = h
	goto k
H:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+56)))
	ah = *(*int32)(unsafe.Add(a, uint32(bH+908)))
	if ah == 0 {
		m.StepsLeft = b - 1
		bI = Fn6768(m, l1, 1)
		a = m.M
		b = m.StepsLeft
		E = bI
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	goto j
L:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(h+32))) = av
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(c+af))))
	if aw == av {
		goto P
	}
	ax = aw | -498216206336
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto M
P:
	ax = -532575944704
	goto Q
N:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aj) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, h, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto O
J:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ak = f + 16
	p = *(*int64)(unsafe.Add(a, uint32(ak)))
	if p&32 == 0 {
		q = p
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if l == 0 {
		q = p
		goto d
	}
	s = l & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bP == 0 {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l-8)))
	al = bQ & -4
S:
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR)+8))))
	if bS == 0 {
		q = p
		goto d
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bT)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		q = p
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if bU == 1 {
		goto T
	}
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, bZ, l, b1)
	a = m.M
	b = m.StepsLeft
	cC = *(*int64)(unsafe.Add(a, uint32(f+16)))
	q = cC
d:
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(bO + 364)
	*(*int64)(unsafe.Add(a, uint32(ak))) = q&4294967199 | -541165879232
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b2) <= uint32(l3) {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b3+l3*20)+8))
	if n&-268435456 == 268435456 {
		goto V
	}
	F = n & -268238848
	if F != 537001984 {
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	t = cb + n&65535<<2
g:
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cD | -489626271744
	u = 4
	ao = f + 48
	ay = *(*int64)(unsafe.Add(a, uint32(ao)))
	if uint64(ay) < 18446743571198377984 {
		goto e
	}
	v = base.I32_wrap_i64(ay)
	y = v & -1048576
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if ce != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if cf == 0 {
		goto e
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cg)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ch == 1 {
		goto X
	}
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, cm, v, co)
	a = m.M
	b = m.StepsLeft
e:
	K = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = K
	if uint64(K) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if e == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ap != f {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(u) < uint32(o) {
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ar = cq + o
	if uint32(ar) < uint32(u) {
		goto i
	}
	H = 5
	I = ar
aa:
	if uint32(u) < uint32(o) {
		goto ab
	}
	J = o
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = J
	if uint32(H) < uint32(I) {
		goto ad
	}
	as = H
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = as - J
af:
	goto K
R:
	al = s + 32
	goto S
T:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX+172)))
	if bW != bY {
		q = p
		goto d
	}
	goto U
V:
	an = n & 268435455
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b4) <= uint32(an) {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = b5 + an<<2
	goto g
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
	t = cd + n&255<<2 + 17408
	goto g
W:
	if F == 536936448 {
		b8 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
		t = b9 + n&255<<2 + 16384
		goto g
	}
	if F != 536870912 {
		goto ag
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[18])))
	t = b7 + n&65535<<2
	goto g
X:
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+172)))
	if cj != cl {
		goto e
	}
	goto Y
ah:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto af
i:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cr != 1 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if cs != 0 {
		goto b
	}
	if ap != 0 {
		goto ai
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = f
	cu = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cu) < uint32(cv) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	aq = 5
	if uint32(aq) < uint32(o) {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+196))
	H = aq
	I = cp + o
	goto aa
ab:
	J = u
	goto ac
ad:
	as = I
	goto ae
ai:
	m.StepsLeft = b - 1
	ct = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto ah
	}
	goto l
	goto l
}
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, p, A, cX, I, aL, B, l, cY, cZ, c0, c1, aM, aN, c2, aO int32
	var aP, V, n, c3, c4, W, c5, c6, c7, aQ, aR, c8, X, c9, da, db int32
	var aS, J, dc, aT, Y, aU, Z, aV, aa, aW, dd, aX, aY, aZ, a0, f int32
	var de, q, df, dg, dh, di, dj, dk, dl, a1, dm, dn, do, dp, dq, ab int32
	var dr, ds, u, C, g, dt, du, dv, dw, a2, a3, dx, a4, a5, ac, o int32
	var dy, dz, ad, dA, dB, dC, a6, a7, dD, ae, dE, dF, dG, a8, K, dH int32
	var a9, af, ba, ag, bb, ah, bc, dI, bd, be, bf, bg, h, dJ, r, dK int32
	var dL, dM, dN, dO, dP, dQ, bh, dR, dS, dT, dU, dV, ai, dW, dX, L int32
	var dY, bi, bj, dZ, d0, d1, d2, d3, d4, aj, N, s, d5, d6, d7, d8 int32
	var bk, bl, d9, bm, bn, ak, d, bo, bp, e, bq, c, t, br, al, bs int32
	var bt, bu, bv, bw, am, bx, by, bz, an, ao, bA, bB, bC, bD, bE, ea int32
	var bF, bG, D, i, bH, bI, bJ, bK, bL, bM, bN, bO, O, bP, bQ, bR int32
	var ap, bS, bT, bU, aq, bV, bW, bX, ar, bY, eb, bZ, P, as, b0, E int32
	var ec, ed, j, ee, F, b1, at, b2, Q, b3, b4, b5, b6, au, b7, b8 int32
	var b9, ef, ca, cb, cc, cd, ce, av, aw, ax, cf, eg, cg, ch, ci, ay int32
	var az, cj, eh, ei, ck, cl, ej, ek, R, el, v, w, cm, em, cn, S int32
	var co, en, aA, cp, eo, cq, cr, cs, ep, aB, ct, eq, cu, cv, er, es int32
	var et, eu, ev, ew, x, y, cw, aC, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, cx, aD, cy, G, eG, eH, k, eI, H, cz, aE, cA, T, cB, cC int32
	var cD, cE, aF, cF, cG, cH, eJ, cI, cJ, cK, cL, cM, aG, aH, aI, cN int32
	var eK, cO, cP, cQ, aJ, aK, cR, eL, eM, cS, cT, eN, eO, U, eP, cU int32
	var cV, eQ, eR, z int32
	var eS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cY, cZ, c0, dc, dm, dr, dt, du, dv, dH, dR, dW, d5, d6, d7, el
	_, _ = eP, eR
	cW = m.G0
	p = cW - 16
	m.G0 = p
	A = 2
	if 1073741824 < uint32(l1) {
		z = A
		goto d
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto t
	}
	if 536870911 < uint32(l1) {
		z = A
		goto d
	}
	u = l1 << 3
	m.StepsLeft = b - 1
	C = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto u
	}
	L = 0
	dY = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dY+172)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	if bi != dZ {
		aj = L
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+968))
	if d1 != 0 {
		aj = L
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, bj+832)
	a = m.M
	b = m.StepsLeft
	switch L {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
b:
	if l1 == 0 {
		goto k
	}
	bo = l1 & 7
	bp = l1 << 2
	if uint32(l1) < 8 {
		goto y
	}
	e = d
	bq = l1 & 2147483640
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = e + bp
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	br = 4
	*(*int32)(unsafe.Add(a, uint32(e+br))) = c
	*(*int32)(unsafe.Add(a, uint32(t+br))) = c
	al = 8
	*(*int32)(unsafe.Add(a, uint32(e+al))) = c
	*(*int32)(unsafe.Add(a, uint32(t+al))) = c
	bs = 12
	*(*int32)(unsafe.Add(a, uint32(e+bs))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bs))) = c
	bt = 16
	*(*int32)(unsafe.Add(a, uint32(e+bt))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bt))) = c
	bu = 20
	*(*int32)(unsafe.Add(a, uint32(e+bu))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bu))) = c
	bv = 24
	*(*int32)(unsafe.Add(a, uint32(e+bv))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bv))) = c
	bw = 28
	*(*int32)(unsafe.Add(a, uint32(e+bw))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bw))) = c
	am = e + 32
	bx = bq - al
	if bx != 0 {
		e = am
		bq = bx
		goto z
	}
	if bo == 0 {
		goto k
	}
	by = am
	bz = am + l1<<2
A:
	an = by
	ao = bz
	bA = bo
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB
	bC = 4
	bD = bA - 1
	if bD != 0 {
		an = an + bC
		ao = ao + bC
		bA = bD
		goto B
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	if uint32(l1) < 2 {
		goto C
	}
	bE = base.I32_clz(l1 - 1)
D:
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bE) | eS&-256 + 256
	if I != 0 {
		goto E
	}
F:
	z = 1
	goto d
t:
	if 536870911 < uint32(l1) {
		z = A
		goto d
	}
	aL = l1 << 3
	m.StepsLeft = b - 1
	B = Fn1061(m, aL)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		z = A
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = 48
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	c0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(aL)))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(c1) < uint32(aM) {
		d = B
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if c2 != 0 {
		d = B
		goto b
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aP == -1 {
		goto G
	}
	V = aP
H:
	if uint32(aO) < uint32(V) {
		d = B
		goto b
	}
	n = aN + 832
	c3 = 5
	c4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c4+172)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+112))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+968))
	if c6 != 0 {
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(aQ)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(V)<<32
	if c7 == aR {
		goto I
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(do)
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dp != 99 {
		goto g
	}
J:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(c3))
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	dr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ab)+1260)), base.Ui32(int32(2))))
	ds = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+1276)), uint32(ds))
	m.StepsLeft = b - 1
	Fn7353(m, ab)
	a = m.M
	b = m.StepsLeft
g:
	d = B
	goto b
G:
	V = aM
	goto H
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	if X != W {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+112))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+968))
	if da&-2 == 2 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)+112))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+3668)) = uint8(aS)
	J = *(*int32)(unsafe.Add(a, uint32(X)+112))
	dc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+944))
	if aT == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J)+940))
	aU = aT << 2
	Z = aU - 4
	aV = 28
	if Z&aV != aV {
		goto K
	}
	a0 = Y
L:
	if uint32(Z) < 28 {
		goto m
	}
	f = a0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+2316)) = uint8(q)
	df = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(df)+2316)) = uint8(q)
	dg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(dg)+2316)) = uint8(q)
	dh = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(dh)+2316)) = uint8(q)
	di = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(di)+2316)) = uint8(q)
	dj = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(dj)+2316)) = uint8(q)
	dk = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(dk)+2316)) = uint8(q)
	dl = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(dl)+2316)) = uint8(q)
	a1 = f + 32
	if a1 != Y+aU {
		f = a1
		goto M
	}
m:
	dm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(int32(1))))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dn == 99 {
		goto J
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aa = Y
	aW = 0 - (int32(uint32(Z)>>2)+1)&7
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(dd)+2316)) = uint8(aX)
	aY = aa + 4
	aZ = aW + aX
	if aZ != 0 {
		aa = aY
		aW = aZ
		goto N
	}
	a0 = aY
	goto L
u:
	dt = 48
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	dv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(u)))
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(dw) < uint32(a2) {
		d = C
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if dx != 0 {
		d = C
		goto b
	}
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if a5 == -1 {
		goto O
	}
	ac = a5
P:
	if uint32(a4) < uint32(ac) {
		d = C
		goto b
	}
	o = a3 + 832
	dy = 5
	dz = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dz+172)))
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+968))
	if dB != 0 {
		goto h
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(a4) | base.I64_extend_i32_u(ac)<<32
	if dC == a7 {
		goto Q
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(dT)
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if dU != 99 {
		goto h
	}
R:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(dy))
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(dV)+68))
	dW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ai)+1260)), base.Ui32(int32(2))))
	dX = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai)+1276)), uint32(dX))
	m.StepsLeft = b - 1
	Fn7353(m, ai)
	a = m.M
	b = m.StepsLeft
h:
	d = C
	goto b
O:
	ac = a2
	goto P
Q:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(dD)+68))
	if ae != ad {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+968))
	if dF&-2 == 2 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(dG)+3668)) = uint8(a8)
	K = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	dH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+944))
	if a9 == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)+940))
	ba = a9 << 2
	ag = ba - 4
	bb = 28
	if ag&bb != bb {
		goto S
	}
	bg = af
T:
	if uint32(ag) < 28 {
		goto o
	}
	h = bg
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ)+2316)) = uint8(r)
	dK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(dK)+2316)) = uint8(r)
	dL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(dL)+2316)) = uint8(r)
	dM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(dM)+2316)) = uint8(r)
	dN = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(dN)+2316)) = uint8(r)
	dO = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(dO)+2316)) = uint8(r)
	dP = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(dP)+2316)) = uint8(r)
	dQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+2316)) = uint8(r)
	bh = h + 32
	if bh != af+ba {
		h = bh
		goto U
	}
o:
	dR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(int32(1))))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if dS == 99 {
		goto R
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ah = af
	bc = 0 - (int32(uint32(ag)>>2)+1)&7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(dI)+2316)) = uint8(bd)
	be = ah + 4
	bf = bc + bd
	if bf != 0 {
		ah = be
		bc = bf
		goto V
	}
	bg = be
	goto T
i:
	if N == 0 {
		z = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = 48
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	d7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(u)))
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(d8) < uint32(bk) {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)+968))
	if d9 != 0 {
		goto j
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bn == -1 {
		goto W
	}
	ak = bn
X:
	if uint32(bm) < uint32(ak) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3485(m, bl+832, s, 5, bm, ak)
	a = m.M
	b = m.StepsLeft
j:
	d = N
	goto b
f:
	N = aj
	goto i
v:
	m.StepsLeft = b - 1
	d4 = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	aj = d4
	goto f
x:
	m.StepsLeft = b - 1
	d3 = Fn1064(m, L, u)
	a = m.M
	b = m.StepsLeft
	N = d3
	goto i
w:
	m.StepsLeft = b - 1
	d2 = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	N = d2
	goto i
W:
	ak = bk
	goto X
y:
	by = d
	bz = bp + d
	goto A
C:
	bE = 32
	goto D
E:
	ea = m.G1
	bF = 32 - cX
	bG = int32(1) << (uint(bF) % 32)
	D = I
	i = I + bG<<2
	bH = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bI) < 2 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bK = 32 - bJ
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = bI & -2
	bN = int32(uint32(bM) >> (uint(bJ) % 32))
	bO = 2
	O = bL + bN<<(uint(bO)%32)
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bP) < uint32(bO) {
		goto Z
	}
	bR = -1
	ap = 1
	bS = O
	bT = bN
	bU = bP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU | aq
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = (ap + bT) & int32(int64(bR<<(uint(bK)%32))^int64(bR))
	bX = bW << 2
	ar = bV + bX
	bY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(aq) < uint32(bY) {
		ap = ap + aq
		bS = ar
		bT = bW
		bU = bY
		goto aa
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bZ = ar
	P = bV + int32(1)<<(uint(32-eb)%32)<<2 + bX
ab:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bM
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if as != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
p:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ew) < 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		goto a
	}
	y = x & -1048576
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if cw == 0 {
		goto ad
	}
	G = cw
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if eG != 1 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(G)+156))
	if i == eH {
		goto af
	}
	k = G + 128
	eI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eI == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cz = -2
	aE = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cA = aE * -480352335
	if uint32(cA) <= 1 {
		goto ag
	}
	T = cA & cz
ah:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cC = int32(uint32(T) >> (uint(cB) % 32))
	cD = cC << 2
	cE = H + cD
	aF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if aF == 0 {
		goto a
	}
	cF = 32 - cB
	if H != 0 {
		goto ai
	}
	cG = 0
aj:
	cH = H + cG<<2
	if T == aF&-2 {
		goto ak
	}
al:
	cI = -1
	cJ = int32(int64(cI<<(uint(cF)%32)) ^ int64(cI))
	cK = cJ & (cC + 1)
	cL = H + cK<<2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == 0 {
		goto a
	}
	aG = 2
	aH = cM
	aI = cK
	cN = cL
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aH&-2 {
		goto an
	}
ao:
	cO = (aG + aI) & cJ
	cP = H + cO<<2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ != 0 {
		aG = aG + 1
		aH = cQ
		aI = cO
		cN = cP
		goto am
	}
a:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	cU = 4
	cV = bH + 1
	if cV != bG {
		D = D + cU
		i = i + cU
		bH = cV
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eQ)+48)), base.Ui32(int32(8)<<(uint(bF)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto F
Z:
	if bL != 0 {
		goto ap
	}
	bQ = 0
aq:
	bZ = O
	P = O + bQ<<2
	goto ab
ap:
	bQ = int32(1) << (uint(bK) % 32)
	goto aq
ac:
	b0 = as & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(b0)))
	if E == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if ec != 1 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if i == ed {
		goto ar
	}
	j = E + 128
	ee = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ee == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b1 = -2
	at = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b2 = at * -480352335
	if uint32(b2) <= 1 {
		goto as
	}
	Q = b2 & b1
at:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	b4 = int32(uint32(Q) >> (uint(b3) % 32))
	b5 = b4 << 2
	b6 = F + b5
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if au == 0 {
		goto c
	}
	b7 = 32 - b3
	if F != 0 {
		goto au
	}
	b8 = 0
av:
	b9 = F + b8<<2
	if Q == au&-2 {
		goto aw
	}
ax:
	ca = -1
	cb = int32(int64(ca<<(uint(b7)%32)) ^ int64(ca))
	cc = cb & (b4 + 1)
	cd = F + cc<<2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == 0 {
		goto c
	}
	av = 2
	aw = ce
	ax = cc
	cf = cd
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aw&-2 {
		goto az
	}
aA:
	cg = (av + ax) & cb
	ch = F + cg<<2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci != 0 {
		av = av + 1
		aw = ci
		ax = cg
		cf = ch
		goto ay
	}
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = as
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = P
	w = v + 128
	cm = p + 8
	em = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if em != 1 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	S = *(*int32)(unsafe.Add(a, uint32(v)+256))
	co = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if co != 0 {
		goto aB
	}
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if cs != 0 {
		goto aD
	}
aE:
	er = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if er != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(eu) < uint32(ev) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 20)
	a = m.M
	b = m.StepsLeft
e:
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto c
as:
	Q = b1
	goto at
au:
	b8 = int32(1) << (uint(b7) % 32)
	goto av
q:
	if uint32(ay) < 2 {
		goto c
	}
	if ay&1 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ck = 1
	cl = ei - ck
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ek != 0 {
		goto aJ
	}
	R = 0
aK:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(cl)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	el = Fn1135(m, j, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(b5+b9)))
	if ef == at {
		ay = au
		az = b6
		goto q
	}
	goto ax
az:
	eg = *(*int32)(unsafe.Add(a, uint32(b9+ax<<2)))
	if eg == at {
		ay = aw
		az = cf
		goto q
	}
	goto aA
aH:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cj
	eh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eh + cj
	goto aI
aJ:
	R = ck << (uint(32-ej) % 32)
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	en = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aA = en
	cp = co << 2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(cn-eo) <= 1048575 {
		goto e
	}
	cq = 4
	cr = cp - cq
	if cr != 0 {
		aA = aA + cq
		cp = cr
		goto aM
	}
	goto aC
aD:
	ep = *(*int32)(unsafe.Add(a, uint32(S)+80))
	aB = ep
	ct = cs << 2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(cn-eq) <= 1048575 {
		goto e
	}
	cu = 4
	cv = ct - cu
	if cv != 0 {
		aB = aB + cu
		ct = cv
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	es = Fn1535(m, w, v+156)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto aL
	}
	goto aG
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if ex == 0 {
		goto a
	}
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(ey)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		aD = y
		goto r
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if ez == 1 {
		goto aO
	}
aP:
	eD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, eD, x, eF)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cx == 0 {
		goto a
	}
	aD = cx & -1048576
r:
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cy == 0 {
		goto a
	}
	G = cy
	goto ae
aO:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+68))
	eC = *(*int32)(unsafe.Add(a, uint32(ea+172)))
	if eB != eC {
		aD = y
		goto r
	}
	goto aP
af:
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = 0
	goto a
ag:
	T = cz
	goto ah
ai:
	cG = int32(1) << (uint(cF) % 32)
	goto aj
s:
	if uint32(aJ) < 2 {
		goto a
	}
	if aJ&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
aR:
	eM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = 1
	cT = eM - cS
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cT
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	eO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eO != 0 {
		goto aS
	}
	U = 0
aT:
	if base.B2i32(uint32(U) < 5)|base.B2i32(uint32(int32(uint32(U)>>2)) < uint32(cT)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eP = Fn1135(m, k, int32(uint32(U)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	eJ = *(*int32)(unsafe.Add(a, uint32(cD+cH)))
	if eJ == aE {
		aJ = aF
		aK = cE
		goto s
	}
	goto al
an:
	eK = *(*int32)(unsafe.Add(a, uint32(cH+aI<<2)))
	if eK == aE {
		aJ = aH
		aK = cN
		goto s
	}
	goto ao
aQ:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR
	eL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = eL + cR
	goto aR
aS:
	U = cS << (uint(32-eN) % 32)
	goto aT
}
func Fn3850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cO, q, z, cP, G, H, cQ, w, A, l, cR, cS, cT, cU, aL, aM int32
	var cV, aN, aO, T, n, cW, cX, U, cY, cZ, c0, aP, aQ, c1, V, c2 int32
	var c3, c4, aR, I, c5, aS, W, aT, X, aU, Y, aV, c6, aW, aX, aY int32
	var aZ, g, c7, r, c8, c9, da, db, dc, dd, de, a0, df, dg, dh, di int32
	var dj, Z, dk, dl, B, o, dm, dn, do, dp, a1, a2, dq, a3, a4, aa int32
	var p, dr, ds, ab, dt, du, dv, a5, a6, dw, ac, dx, dy, dz, a7, J int32
	var dA, a8, ad, a9, ae, ba, af, bb, dB, bc, bd, be, bf, h, dC, s int32
	var dD, dE, dF, dG, dH, dI, dJ, bg, dK, dL, dM, dN, dO, ag, dP, dQ int32
	var dR, bh, dS, bi, dT, dU, dV, dW, ah, t, dX, dY, dZ, d0, bj, bk int32
	var d1, bl, bm, ai, e, bn, bo, i, j, bp, u, aj, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, ak, al, bz, bA, d2, bB, bC, C, k, bD, bE int32
	var bF, bG, am, bH, an, bI, ao, bJ, bK, bL, bM, bN, ap, bO, aq, bP int32
	var ar, as, bQ, d3, bR, K, bS, c, d4, d5, d6, D, bT, at, bU, L int32
	var bV, bW, bX, bY, au, bZ, b0, b1, d7, b2, b3, b4, b5, b6, av, aw int32
	var ax, b7, d8, b8, b9, ca, ay, az, cb, d9, ea, cc, cd, eb, ec, N int32
	var ed, f, ce, ee, cf, O, cg, ef, aA, ch, eg, ci, cj, ck, eh, aB int32
	var cl, ei, cm, cn, ej, ek, el, em, en, eo, E, x, co, aC, ep, eq int32
	var er, es, et, eu, ev, ew, ex, aD, cp, d, ey, ez, eA, F, cq, aE int32
	var cr, P, cs, ct, cu, cv, aF, cw, cx, cy, eB, cz, cA, cB, cC, cD int32
	var aG, aH, aI, cE, eC, cF, cG, cH, aJ, aK, cI, eD, eE, cJ, cK, eF int32
	var eG, Q, eH, cL, eI, eJ, y int32
	var R, v, eK, S, cM, cN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cR, cS, cT, c5, df, dk, dm, dn, do, dA, dK, dP, dX, dY, dZ
	_, _, _ = ed, eH, eJ
	cO = m.G0
	q = cO - 16
	m.G0 = q
	z = 2
	if 1073741824 < uint32(l1) {
		y = z
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = base.I64_extend_i32_u(l1) * 12
	H = 0
	cQ = base.B2i32(base.I32_wrap_i64(int64(uint64(R)>>32)) != H)
	w = base.I32_wrap_i64(R)
	if l2 == H {
		goto s
	}
	if base.I32_wrap_i64(int64(uint64(R)>>32)) != H {
		y = z
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto t
	}
	dR = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dR+172)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	if bh != dT {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+968))
	if dV != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, bi+832)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dW = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	ah = dW
u:
	if ah == 0 {
		y = z
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = 48
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	dZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(w)))
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(d0) < uint32(bj) {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)+968))
	if d1 != 0 {
		goto f
	}
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if bm == -1 {
		goto v
	}
	ai = bm
w:
	if uint32(bl) < uint32(ai) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3485(m, bk+832, t, 5, bl, ai)
	a = m.M
	b = m.StepsLeft
f:
	e = ah
c:
	if l1 == 0 {
		goto j
	}
	bn = l1 & 7
	bo = e + l1<<2
	if uint32(l1) < 8 {
		goto x
	}
	i = e
	j = bo
	bp = l1 & 2147483640
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(i+4))) = u
	aj = 8
	*(*int64)(unsafe.Add(a, uint32(j+aj))) = v
	*(*int32)(unsafe.Add(a, uint32(i+aj))) = u
	bq = 16
	*(*int64)(unsafe.Add(a, uint32(j+bq))) = v
	*(*int32)(unsafe.Add(a, uint32(i+12))) = u
	br = 24
	*(*int64)(unsafe.Add(a, uint32(j+br))) = v
	*(*int32)(unsafe.Add(a, uint32(i+bq))) = u
	bs = 32
	*(*int64)(unsafe.Add(a, uint32(j+bs))) = v
	*(*int32)(unsafe.Add(a, uint32(i+20))) = u
	*(*int64)(unsafe.Add(a, uint32(j+40))) = v
	*(*int32)(unsafe.Add(a, uint32(i+br))) = u
	*(*int64)(unsafe.Add(a, uint32(j+48))) = v
	*(*int32)(unsafe.Add(a, uint32(i+28))) = u
	*(*int64)(unsafe.Add(a, uint32(j+56))) = v
	bt = i + bs
	bu = j - -64
	bv = bp - aj
	if bv != 0 {
		i = bt
		j = bu
		bp = bv
		goto y
	}
	if bn == 0 {
		goto j
	}
	bw = bt
	bx = bu
z:
	by = bn
	ak = bw
	al = bx
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	bz = by - 1
	if bz != 0 {
		by = bz
		ak = ak + 4
		al = al + 8
		goto A
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	if uint32(l1) < 2 {
		goto B
	}
	bA = base.I32_clz(l1 - 1)
C:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bA) | eK&-256 + 256
	if G != 0 {
		goto D
	}
E:
	y = 1
d:
	m.G0 = q + 16
	m.StepsLeft = b
	return y
s:
	if base.I32_wrap_i64(int64(uint64(R)>>32)) != H {
		y = z
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		y = z
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = 48
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(w)))
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(cU) < uint32(aL) {
		e = A
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	cV = *(*int32)(unsafe.Add(a, uint32(aM)+968))
	if cV != 0 {
		e = A
		goto c
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aO == -1 {
		goto F
	}
	T = aO
G:
	if uint32(aN) < uint32(T) {
		e = A
		goto c
	}
	n = aM + 832
	cW = 5
	cX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cX+172)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+968))
	if cZ != 0 {
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(aP)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(aN) | base.I64_extend_i32_u(T)<<32
	if c0 == aQ {
		goto H
	}
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(dh)
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if di != 99 {
		goto g
	}
I:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(cW))
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(dj)+68))
	dk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Z)+1260)), base.Ui32(int32(2))))
	dl = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+1276)), uint32(dl))
	m.StepsLeft = b - 1
	Fn7353(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	e = A
	goto c
F:
	T = aL
	goto G
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	if V != U {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+112))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+968))
	if c3&-2 == 2 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+112))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+3668)) = uint8(aR)
	I = *(*int32)(unsafe.Add(a, uint32(V)+112))
	c5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(I)+944))
	if aS == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(I)+940))
	aT = aS << 2
	X = aT - 4
	aU = 28
	if X&aU != aU {
		goto J
	}
	aZ = W
K:
	if uint32(X) < 28 {
		goto l
	}
	g = aZ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c7)+2316)) = uint8(r)
	c8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(c8)+2316)) = uint8(r)
	c9 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(c9)+2316)) = uint8(r)
	da = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(da)+2316)) = uint8(r)
	db = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(db)+2316)) = uint8(r)
	dc = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(dc)+2316)) = uint8(r)
	dd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(dd)+2316)) = uint8(r)
	de = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(de)+2316)) = uint8(r)
	a0 = g + 32
	if a0 != W+aT {
		g = a0
		goto L
	}
l:
	df = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(int32(1))))
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dg == 99 {
		goto I
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Y = W
	aV = 0 - (int32(uint32(X)>>2)+1)&7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c6)+2316)) = uint8(aW)
	aX = Y + 4
	aY = aV + aW
	if aY != 0 {
		Y = aX
		aV = aY
		goto M
	}
	aZ = aX
	goto K
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = 48
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	do = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(w)))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(dp) < uint32(a1) {
		e = B
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+968))
	if dq != 0 {
		e = B
		goto c
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if a4 == -1 {
		goto N
	}
	aa = a4
O:
	if uint32(a3) < uint32(aa) {
		e = B
		goto c
	}
	p = a2 + 832
	dr = 5
	ds = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ds+172)))
	dt = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+968))
	if du != 0 {
		goto h
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+2349)) = uint16(a5)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2348)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(p)+2351)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(p)+2340)) = base.I64_extend_i32_u(a3) | base.I64_extend_i32_u(aa)<<32
	if dv == a6 {
		goto P
	}
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2316)) = uint8(dM)
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if dN != 99 {
		goto h
	}
Q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+3196)), uint32(dr))
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(dO)+68))
	dP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ag)+1260)), base.Ui32(int32(2))))
	dQ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+1276)), uint32(dQ))
	m.StepsLeft = b - 1
	Fn7353(m, ag)
	a = m.M
	b = m.StepsLeft
h:
	e = B
	goto c
N:
	aa = a1
	goto O
P:
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	if ac != ab {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+968))
	if dy&-2 == 2 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(dz)+3668)) = uint8(a7)
	J = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	dA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+944))
	if a8 == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(J)+940))
	a9 = a8 << 2
	ae = a9 - 4
	ba = 28
	if ae&ba != ba {
		goto R
	}
	bf = ad
S:
	if uint32(ae) < 28 {
		goto n
	}
	h = bf
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(dC)+2316)) = uint8(s)
	dD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(dD)+2316)) = uint8(s)
	dE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(dE)+2316)) = uint8(s)
	dF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(dF)+2316)) = uint8(s)
	dG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(dG)+2316)) = uint8(s)
	dH = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(dH)+2316)) = uint8(s)
	dI = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(dI)+2316)) = uint8(s)
	dJ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(dJ)+2316)) = uint8(s)
	bg = h + 32
	if bg != ad+a9 {
		h = bg
		goto T
	}
n:
	dK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(int32(1))))
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if dL == 99 {
		goto Q
	}
	goto h
m:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
R:
	af = ad
	bb = 0 - (int32(uint32(ae)>>2)+1)&7
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(dB)+2316)) = uint8(bc)
	bd = af + 4
	be = bb + bc
	if be != 0 {
		af = bd
		bb = be
		goto U
	}
	bf = bd
	goto S
i:
	ah = 0
	goto u
v:
	ai = bj
	goto w
x:
	bw = e
	bx = bo
	goto z
B:
	bA = 32
	goto C
D:
	d2 = m.G1
	bB = 32 - cP
	bC = int32(1) << (uint(bB) % 32)
	C = G
	k = G + bC<<2
	bD = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bE) < 2 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bG = 32 - bF
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = bE & -2
	an = int32(uint32(bH) >> (uint(bF) % 32))
	bI = 2
	ao = am + an<<(uint(bI)%32)
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bJ) < uint32(bI) {
		goto W
	}
	bL = -1
	bM = an
	bN = ao
	ap = 1
	bO = bJ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO | aq
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = (bM + ap) & int32(int64(bL<<(uint(bG)%32))^int64(bL))
	as = bP + ar<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(aq) < uint32(bQ) {
		bM = ar
		bN = as
		ap = ap + aq
		bO = bQ
		goto X
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bR = as
	K = bP + int32(1)<<(uint(32-d3)%32)<<2 + ar<<3
Y:
	*(*int32)(unsafe.Add(a, uint32(bR))) = bH
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = -523986010112
	if 18446743571198377984 <= uint64(S) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = S
o:
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(eo) < 2 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(cM) < 18446743571198377984 {
		goto a
	}
	E = base.I32_wrap_i64(cM)
	x = E & -1048576
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if co == 0 {
		goto aa
	}
	d = co
ab:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ey != 1 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == ez {
		goto ac
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eA == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = -2
	aE = *(*int32)(unsafe.Add(a, uint32(q+12)))
	cr = aE * -480352335
	if uint32(cr) <= 1 {
		goto ad
	}
	P = cr & cq
ae:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ct = int32(uint32(P) >> (uint(cs) % 32))
	cu = ct << 2
	cv = F + cu
	aF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if aF == 0 {
		goto a
	}
	cw = 32 - cs
	if F != 0 {
		goto af
	}
	cx = 0
ag:
	cy = F + cx<<2
	if P == aF&-2 {
		goto ah
	}
ai:
	cz = -1
	cA = int32(int64(cz<<(uint(cw)%32)) ^ int64(cz))
	cB = cA & (ct + 1)
	cC = F + cB<<2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD == 0 {
		goto a
	}
	aG = 2
	aH = cD
	aI = cB
	cE = cC
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == aH&-2 {
		goto ak
	}
al:
	cF = (aG + aI) & cA
	cG = F + cF<<2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH != 0 {
		aG = aG + 1
		aH = cH
		aI = cF
		cE = cG
		goto aj
	}
a:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	cL = bD + 1
	if cL != bC {
		C = C + 4
		k = k + 8
		bD = cL
		goto V
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eI)+48)), base.Ui32(int32(12)<<(uint(bB)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto E
W:
	if am != 0 {
		goto am
	}
	bK = 0
an:
	bR = ao
	K = am + bK<<2 + an<<3
	goto Y
am:
	bK = int32(1) << (uint(bG) % 32)
	goto an
Z:
	bS = base.I32_wrap_i64(S) & -1048576
	c = *(*int32)(unsafe.Add(a, uint32(bS)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if d4 != 1 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k == d5 {
		goto ao
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = -2
	at = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bU = at * -480352335
	if uint32(bU) <= 1 {
		goto ap
	}
	L = bU & bT
aq:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bW = int32(uint32(L) >> (uint(bV) % 32))
	bX = bW << 2
	bY = D + bX
	au = *(*int32)(unsafe.Add(a, uint32(bY)))
	if au == 0 {
		goto b
	}
	bZ = 32 - bV
	if D != 0 {
		goto ar
	}
	b0 = 0
as:
	b1 = D + b0<<2
	if L == au&-2 {
		goto at
	}
au:
	b2 = -1
	b3 = int32(int64(b2<<(uint(bZ)%32)) ^ int64(b2))
	b4 = b3 & (bW + 1)
	b5 = D + b4<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 == 0 {
		goto b
	}
	av = 2
	aw = b6
	ax = b4
	b7 = b5
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == aw&-2 {
		goto aw
	}
ax:
	b8 = (av + ax) & b3
	b9 = D + b8<<2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca != 0 {
		av = av + 1
		aw = ca
		ax = b8
		b7 = b9
		goto av
	}
b:
	*(*int64)(unsafe.Add(a, uint32(K))) = S
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	ce = q + 8
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ee != 1 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+256))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cg != 0 {
		goto ay
	}
az:
	ck = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if ck != 0 {
		goto aA
	}
aB:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ej != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+12))
	en = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(em) < uint32(en) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 19)
	a = m.M
	b = m.StepsLeft
e:
	goto o
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
ap:
	L = bT
	goto aq
ar:
	b0 = int32(1) << (uint(bZ) % 32)
	goto as
p:
	if uint32(ay) < 2 {
		goto b
	}
	if ay&1 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
aF:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = 1
	cd = ea - cc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ec != 0 {
		goto aG
	}
	N = 0
aH:
	if base.B2i32(uint32(N) < 5)|base.B2i32(uint32(int32(uint32(N)>>2)) < uint32(cd)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ed = Fn1135(m, c, int32(uint32(N)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(bX+b1)))
	if d7 == at {
		ay = au
		az = bY
		goto p
	}
	goto au
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(b1+ax<<2)))
	if d8 == at {
		ay = aw
		az = b7
		goto p
	}
	goto ax
aE:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d9 + cb
	goto aF
aG:
	N = cc << (uint(32-eb) % 32)
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ef = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aA = ef
	ch = cg << 2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(cf-eg) <= 1048575 {
		goto e
	}
	ci = 4
	cj = ch - ci
	if cj != 0 {
		aA = aA + ci
		ch = cj
		goto aJ
	}
	goto az
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(O)+80))
	aB = eh
	cl = ck << 2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(cf-ei) <= 1048575 {
		goto e
	}
	cm = 4
	cn = cl - cm
	if cn != 0 {
		aB = aB + cm
		cl = cn
		goto aK
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	ek = Fn1535(m, f, f+28)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto aI
	}
	goto aD
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if ep == 0 {
		goto a
	}
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(eq)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		aD = x
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if er == 1 {
		goto aL
	}
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, ev, E, ex)
	a = m.M
	b = m.StepsLeft
	cN = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(cN) < 18446743571198377984 {
		goto a
	}
	aD = base.I32_wrap_i64(cN) & -1048576
q:
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cp == 0 {
		goto a
	}
	d = cp
	goto ab
aL:
	es = *(*int32)(unsafe.Add(a, uint32(x)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(d2+172)))
	if et != eu {
		aD = x
		goto q
	}
	goto aM
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto a
ad:
	P = cq
	goto ae
af:
	cx = int32(1) << (uint(cw) % 32)
	goto ag
r:
	if uint32(aJ) < 2 {
		goto a
	}
	if aJ&1 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
aO:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cJ = 1
	cK = eE - cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eG != 0 {
		goto aP
	}
	Q = 0
aQ:
	if base.B2i32(uint32(Q) < 5)|base.B2i32(uint32(int32(uint32(Q)>>2)) < uint32(cK)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eH = Fn1135(m, d, int32(uint32(Q)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	eB = *(*int32)(unsafe.Add(a, uint32(cu+cy)))
	if eB == aE {
		aJ = aF
		aK = cv
		goto r
	}
	goto ai
ak:
	eC = *(*int32)(unsafe.Add(a, uint32(cy+aI<<2)))
	if eC == aE {
		aJ = aH
		aK = cE
		goto r
	}
	goto al
aN:
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI
	eD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eD + cI
	goto aO
aP:
	Q = cJ << (uint(32-eF) % 32)
	goto aQ
}
func Fn5064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var an, b, ao, B, ap, C, aq, D, E, ar, F, as, o, at, p, au int32
	var G, H, I, av, d, aw, i, ax, ay, J, az, aA, aB, q, aC, aD int32
	var r, s, K, e, aE, j, L, aF, N, aG, aH, aI, O, aJ, aK, aL int32
	var P, Q, t, R, aM, aN, u, S, k, T, U, aO, aP, V, v, aQ int32
	var W, X, aR, Y, aS, aT, Z, aU, aa, aV, aW, aX, w, ab, ac, aY int32
	var ad, f, ae, aZ, a0, x, af, a1, y, z, a2, ag, ah, a3, ai, g int32
	var a4, a5, aj, l, a6, a7, ak, n, a8, a9, ba, bb, bc, bd, A, be int32
	var bf, bg, bh, bi, bj, bk, h, bl, al int32
	var am int64
	an = m.G0
	b = an - 160
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = base.B2i32(uint32(ap) <= uint32(B))
	if C == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if D != 0 {
		goto l
	}
m:
	o = 1
f:
	if C == 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1304)))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+1304)) = uint8(G)
	H = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, H, G)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(I < 2)|base.B2i32(I == 3) == 0 {
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(p)+1304)) = uint8(au)
	h = H
a:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bl - al
	m.G0 = b + 160
	m.StepsLeft = c
	return h & al
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aw == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25436380
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ba == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = c - 1
	A = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, 25513652, 8, 1, b+77)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(A)
	if A != 0 {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if be&1 != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < bf {
		goto b
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bg != 0 {
		goto c
	}
h:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	h = bh
	goto a
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aq) < uint32(b) {
		goto g
	}
	goto k
l:
	E = 2
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(ar)+568))
	if F == 0 {
		o = E
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)+296))
	if as != F {
		o = E
		goto f
	}
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0+92+o<<2)))
	if uint32(at) < uint32(b) {
		goto g
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto q
r:
	i = 0
	m.StepsLeft = c - 1
	ax = Fn5063(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if ax == i {
		h = i
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	J = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if q != 1 {
		goto t
	}
	m.StepsLeft = c - 1
	aC = Fn5002(m, l0, l1, b+68)
	a = m.M
	c = m.StepsLeft
	if aC == 0 {
		n = i
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = aD
u:
	if r == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358704
	s = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	K = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	e = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	L = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+147)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	m.StepsLeft = c - 1
	aG = Fn6680(m, N, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O != 0 {
		goto w
	}
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aG == 0 {
		l = i
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 76
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358704
	P = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	Q = b + 84
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 9 <= uint32(t) {
		goto y
	}
	u = t
z:
	if u != 0 {
		goto A
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(aY) < uint32(ad+f) {
		goto C
	}
	x = ad
D:
	if f != 0 {
		goto E
	}
	ai = x
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai + f
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358724
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == P {
		l = g
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	l = g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358724
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ak == K {
		n = l
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
	n = l
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	h = n
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	goto u
v:
	n = 1
	goto d
w:
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	R = 0
	m.StepsLeft = c - 1
	aM = Fn1084(m, Q, t)
	a = m.M
	c = m.StepsLeft
	if aM == R {
		g = R
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = aN
	goto z
A:
	S = u
	k = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 0 {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X == aR {
		goto J
	}
	Z = X
K:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aa = 2
	aV = *(*int32)(unsafe.Add(a, uint32(T+k<<(uint(aa)%32))))
	*(*int32)(unsafe.Add(a, uint32(aU+Z<<(uint(aa)%32)))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = aX
L:
	ab = k + 1
	if uint32(ab) < uint32(w) {
		S = w
		k = ab
		goto G
	}
	goto B
H:
	aO = *(*int32)(unsafe.Add(a, uint32(T+k<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = U
	v = aP
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ == aO {
		w = S
		goto L
	}
	W = V - 1
	if W != 0 {
		V = W
		v = v + 4
		goto M
	}
	goto I
J:
	Y = 0
	m.StepsLeft = c - 1
	aS = Fn1084(m, Q, 1)
	a = m.M
	c = m.StepsLeft
	if aS == Y {
		g = Y
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Z = aT
	goto K
C:
	ae = 0
	m.StepsLeft = c - 1
	aZ = Fn1084(m, l2, f)
	a = m.M
	c = m.StepsLeft
	if aZ == ae {
		g = ae
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = a0
	goto D
E:
	af = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = a1 + x<<(uint(af)%32)
	z = ac
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	ag = 4
	ah = z + ag
	if uint32(ah) < uint32(ac+f<<(uint(af)%32)) {
		y = y + ag
		z = ah
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = a3
	goto F
c:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+80))
	m.StepsLeft = c - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	h = bk
	goto a
s:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bb)
	goto c
b:
	if A != 0 {
		goto c
	}
	goto h
	goto h
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, c, aK, n, cd, aL, t, B, N, aM, ce, cf, O, cg, ch, ci int32
	var C, cj, ck, cl, P, cm, cn, co, aN, cp, aO, cq, Q, aP, aQ, aR int32
	var cr, cs, ct, R, cu, aS, cv, u, cw, aT, cx, cy, v, aU, cz, j int32
	var cA, cB, o, cC, S, aV, cD, T, cE, U, aW, cF, V, aX, aY, cG int32
	var cH, W, cI, cJ, cK, f, aZ, X, cL, cM, cN, cO, cP, cQ, D, cR int32
	var a0, Y, cS, cT, cU, a1, cV, cW, cX, g, cY, cZ, a2, c0, Z, aa int32
	var c1, c2, c3, a3, c4, c5, p, E, c6, c7, c8, c9, a4, da, w, db int32
	var dc, dd, de, F, df, dg, ab, ac, dh, di, dj, a5, dk, a6, a7, dl int32
	var a8, x, a9, ba, bb, ad, dm, bc, bd, dn, ae, be, do, bf, dp, dq int32
	var G, dr, bg, ds, af, dt, k, du, dv, q, dw, ag, bh, dx, ah, dy int32
	var ai, bi, dz, aj, bj, bk, dA, dB, ak, dC, dD, bl, al, am, dE, dF int32
	var dG, bm, dH, bn, bo, dI, bp, y, bq, br, bs, an, dJ, bt, bu, dK int32
	var ao, bv, dL, bw, dM, dN, H, dO, d, bx, ap, dP, dQ, dR, dS, dT int32
	var dU, I, dV, by, bz, dW, dX, dY, dZ, bA, d0, d1, bB, aq, ar, d2 int32
	var as, d3, d4, d5, bC, d6, d7, z, at, d8, bD, d9, e, bE, au, ea int32
	var eb, ec, ed, ee, ef, J, eg, bF, bG, eh, ei, ej, ek, bH, el, em int32
	var bI, en, eo, ep, h, eq, er, bJ, es, av, aw, et, eu, ev, bK, ew int32
	var ex, r, K, ey, ez, eA, eB, bL, eC, A, eD, eE, eF, eG, bM, bN int32
	var eH, eI, eJ, eK, eL, eM, L, eN, eO, bO, eP, eQ, eR, eS, eT, ax int32
	var eU, l, eV, eW, s, eX, ay, bP, eY, az, eZ, aA, bQ, e0, aB, bR int32
	var bS, e1, e2, aC, e3, e4, aD, e5, e6, i, e7, e8, e9, fa int32
	var fb, fc, bT, bU, bV, fd, aE, fe, aF, ff, fg, bW, bX, fh, fi, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, aG, fj, aH, fk, fl, b6, b7, aI, fm int64
	var aJ, fn, fo, b8, b9, fp, fq, ca, cb int64
	cc = m.G0
	c = cc - 80
	m.G0 = c
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fb
	aK = 52
	n = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + aL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cd
	t = l0 + 12
	B = c + 8
	N = c + 24
	aM = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ce+56))) = -541165879294
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cf
	bT = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fc | bT
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	C = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	ck = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(cl+16)))
	P = base.I32_wrap_i64(bU)
	if bU&-4294967296 != bT {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 25377344 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if bV&-4294967296 != -523986010112 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	m.G0 = c + 80
	m.StepsLeft = b
	return i
j:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + aK
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aO
	Q = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + aL
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	aP = aM & 255
	if aP == Q {
		goto y
	}
	aQ = Q
z:
	if aP != 0 {
		goto A
	}
	aR = 0
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq
	m.StepsLeft = b - 1
	cr = Fn5154(m, l0, c+48)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	if O != 0 {
		goto C
	}
	aS = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	if R != 0 {
		goto E
	}
F:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cr == 0 {
		goto G
	}
	ab = 0
	bY = *(*int64)(unsafe.Add(a, uint32(u+16)))
	bZ = bY & -4294967296
	if bZ == -532575944704 {
		G = ab
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(u+48)))
	if b0 == -539018395649 {
		G = ab
		goto b
	}
	ac = base.I32_wrap_i64(bY)
	if bZ != -498216206336 {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj != 25377344 {
		goto k
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	if b1&-4294967296 != -523986010112 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cp = *(*int32)(unsafe.Add(a, uint32(P+32)))
	aO = cp
	goto j
v:
	aN = base.I32_wrap_i64(bV)
	if aN != 0 {
		aO = aN
		goto j
	}
	goto w
y:
	aQ = 1
	goto z
A:
	aR = aQ
	goto B
C:
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aS = cu
	goto D
E:
	cv = *(*int32)(unsafe.Add(a, uint32(R)+792))
	*(*int32)(unsafe.Add(a, uint32(R)+792)) = cv - 1
	goto F
a:
	goto x
G:
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(u+20))))
	if fd<<32 == -532575944704 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn6612(m, u, l0)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = cw + 16
K:
	*(*int64)(unsafe.Add(a, uint32(aT)+40)) = -541165879292
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cx < 2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -523986010112
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cy
	v = 0
	aU = c + 56
	cz = m.G0
	j = cz - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 12
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA
	m.StepsLeft = b - 1
	cB = Fn6741(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	if cB == v {
		W = v
		goto l
	}
	o = l0 + 1128
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == cC {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cD
	T = l0 + 1104
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if T == cE {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == cF {
		goto Q
	}
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aY
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cG == aY {
		W = 1
		goto l
	}
	m.StepsLeft = b - 1
	cH = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	W = cH
l:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	m.G0 = j + 16
	if W == 0 {
		F = v
		goto f
	}
	cK = m.G0
	f = cK - 32
	m.G0 = f
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(aZ - -64)))
	if aE&-4294967296 != -532575944704 {
		goto S
	}
T:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, aZ, 6, f+8)
	a = m.M
	b = m.StepsLeft
	aF = aE
U:
	D = base.I32_wrap_i64(aF)
	if D == 0 {
		goto V
	}
	ff = *(*int64)(unsafe.Add(a, uint32(D+32)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cR
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(ff)
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(a0+76))))
	if fg<<32 != -498216206336 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	cS = Fn1950(m, l0, f+16, aU, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	a1 = cS
Y:
	m.G0 = f + 32
	if a1 == 0 {
		F = v
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+56)))
	if cW == 5 {
		F = 1
		goto f
	}
	cX = m.G0
	g = cX - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0 + 12
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cZ
	a2 = g + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = c0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int64)(unsafe.Add(a, uint32(Z - -64)))
	if bX&-4294967296 == -532575944704 {
		goto m
	}
	aa = base.I32_wrap_i64(bX)
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 != 25454256 {
		goto aa
	}
	p = aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = p
	E = 0
	if p == E {
		w = E
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	switch c6 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	m.StepsLeft = b - 1
	c9 = Fn5343(m, l0, l1, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		w = E
		goto c
	}
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(a4+56)))
	if da != 5 {
		Z = a4
		goto Z
	}
af:
	w = 1
c:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	m.G0 = g + 32
	F = w
f:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	i = F
	goto a
J:
	aT = u + 16
	goto K
L:
	i = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = S + 3816
	aV = *(*int32)(unsafe.Add(a, uint32(S)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	*(*int32)(unsafe.Add(a, uint32(S)+3820)) = o
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = U + 3936
	aW = *(*int32)(unsafe.Add(a, uint32(U)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+3940)) = T
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = V + 3816
	aX = *(*int32)(unsafe.Add(a, uint32(V)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+3820)) = o
	goto R
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 12
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cO
	m.StepsLeft = b - 1
	fe = Fn5406(m, X, l0)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	aF = fe
	goto U
S:
	X = base.I32_wrap_i64(aE)
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN != 25454256 {
		goto ag
	}
	goto T
V:
	a1 = 0
	goto Y
W:
	bW = -532575944704
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bW
	Y = f + 24
	m.StepsLeft = b - 1
	Fn1121(m, D, 1, Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bW
	m.StepsLeft = b - 1
	Fn1121(m, D, 2, Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aF&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, a0, 7, Y)
	a = m.M
	b = m.StepsLeft
	goto X
ah:
	*(*int64)(unsafe.Add(a, uint32(Z+56))) = -541165879290
	goto af
m:
	goto ah
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(a3-12)))
	if c4 == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = c5
	goto ab
ad:
	fi = *(*int64)(unsafe.Add(a, uint32(p+24)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fi
	m.StepsLeft = b - 1
	c8 = Fn5341(m, l0, l1, a2)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		goto ae
	}
	w = E
	goto c
ac:
	fh = *(*int64)(unsafe.Add(a, uint32(p+24)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	m.StepsLeft = b - 1
	c7 = Fn5345(m, l0, l1, a2)
	a = m.M
	b = m.StepsLeft
	w = c7
	goto c
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	aM = aD
	goto u
ai:
	if G != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = 0
	b2 = *(*int64)(unsafe.Add(a, uint32(bl+16)))
	b3 = b2 & -4294967296
	if b3 == -532575944704 {
		H = al
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(bl+48)))
	if b4 == -539018395649 {
		H = al
		goto d
	}
	am = base.I32_wrap_i64(b2)
	if b3 != -498216206336 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG != 25377344 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(am+16)))
	if b5&-4294967296 != -523986010112 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ai
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	if a7 == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	x = a8
	a9 = a8 + 33
ao:
	ba = base.I32_wrap_i64(b0)
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = bb + x
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x+32))))
	bc = dm & 3
	if bc != 0 {
		goto ap
	}
	bd = x
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32((dn-bb)>>2) <= uint32(ba) {
		goto am
	}
	if ad != 0 {
		goto ar
	}
	ae = 4
as:
	if ae != 0 {
		goto at
	}
	be = 4
au:
	do = *(*int32)(unsafe.Add(a, uint32(ba<<2+be)))
	bf = a9 + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if dp != 140 {
		G = ab
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bf-4))))
	G = base.B2i32(dq == 146)
	goto b
k:
	dk = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	a6 = dk
	goto o
H:
	a5 = base.I32_wrap_i64(b1)
	if a5 != 0 {
		a6 = a5
		goto o
	}
	goto I
an:
	dl = *(*int32)(unsafe.Add(a, 8))
	x = dl
	a9 = 0
	goto ao
ap:
	bd = ad - bc<<2
	goto aq
ar:
	ae = ad
	goto as
at:
	be = ae
	goto au
aj:
	m.StepsLeft = b - 1
	dr = Fn1982(m, l0, l1, B, 4, 5)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		goto av
	}
	bg = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ds < 2 {
		i = bg
		goto a
	}
	af = 0
	dt = m.G0
	k = dt - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 12
	du = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = du
	m.StepsLeft = b - 1
	dv = Fn6741(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if dv == af {
		ak = af
		goto p
	}
	q = l0 + 1128
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == dw {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dx
	ah = l0 + 1104
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ah == dy {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == dz {
		goto aA
	}
aB:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bk
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dA == bk {
		ak = 1
		goto p
	}
	m.StepsLeft = b - 1
	dB = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = dB
p:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	m.G0 = k + 16
	if ak == 0 {
		i = bg
		goto a
	}
	aD = 2
	goto g
av:
	i = 1
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ag + 3816
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh))) = q
	*(*int32)(unsafe.Add(a, uint32(ag)+3820)) = q
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ai + 3936
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+3940)) = ah
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aj + 3816
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+3820)) = q
	goto aB
h:
	L = 0
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eN < 2 {
		i = L
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(eO - -64)))
	if cb&-4294967296 == -532575944704 {
		i = L
		goto a
	}
	bO = base.I32_wrap_i64(cb)
	eP = *(*int32)(unsafe.Add(a, uint32(bO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if eR != 25454256 {
		goto aC
	}
aD:
	ax = 0
	eU = m.G0
	l = eU - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 12
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eV
	m.StepsLeft = b - 1
	eW = Fn6741(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if eW == ax {
		aC = ax
		goto q
	}
	s = l0 + 1128
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if s == eX {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eY
	az = l0 + 1104
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if az == eZ {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if s == e0 {
		goto aI
	}
aJ:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bS
	e1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if e1 == bS {
		aC = 1
		goto q
	}
	m.StepsLeft = b - 1
	e2 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = e2
q:
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	m.G0 = l + 16
	if aC == 0 {
		i = L
		goto a
	}
	aD = 2
	goto g
aK:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eH+56))) = -541165879293
	m.StepsLeft = b - 1
	eI = Fn1982(m, l0, l1, c+56, 8, 9)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	if eI != 0 {
		i = aq
		goto a
	}
	goto h
r:
	*(*int64)(unsafe.Add(a, uint32(ar+56))) = -541165879295
	i = aq
	goto a
aL:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	ca = *(*int64)(unsafe.Add(a, uint32(z+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ca
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN
	if bM == 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	aD = bM
	goto g
aM:
	if H != 0 {
		goto aN
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d8+56))) = -541165879292
	bD = 1
	d9 = m.G0
	e = d9 - 32
	m.G0 = e
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(bE - -64)))
	if aI&-4294967296 != -532575944704 {
		goto aO
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(e))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, bE, 6, e)
	a = m.M
	b = m.StepsLeft
	aJ = aI
aQ:
	J = base.I32_wrap_i64(aJ)
	if J == 0 {
		goto aR
	}
	fn = *(*int64)(unsafe.Add(a, uint32(J+32)))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eg
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(fn)
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(bF+76))))
	if fo<<32 != -498216206336 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	bG = Fn6690(m, l0, B, bD)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eh
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(bG) | -498216206336
	m.StepsLeft = b - 1
	ei = Fn1951(m, l0, e+28, e+8)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	bH = ei
aV:
	el = *(*int32)(unsafe.Add(a, uint32(e)+20))
	em = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	bI = bH
aW:
	m.G0 = e + 32
	if bI == 0 {
		goto aX
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+56)))
	if eo == 5 {
		i = bD
		goto a
	}
	ep = m.G0
	h = ep - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l0 + 12
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 20
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = er
	bJ = h + 8
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = es
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(av - -64)))
	if b9&-4294967296 == -532575944704 {
		goto s
	}
	aw = base.I32_wrap_i64(b9)
	et = *(*int32)(unsafe.Add(a, uint32(aw)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 25454256 {
		goto aZ
	}
	r = aw
a0:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	K = 0
	if r == K {
		A = K
		goto e
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	switch ey - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	m.StepsLeft = b - 1
	eB = Fn5343(m, l0, l1, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if eB == 0 {
		A = K
		goto e
	}
a3:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(bL+56)))
	if eC != 5 {
		av = bL
		goto aY
	}
a4:
	A = 1
e:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	m.G0 = h + 32
	i = A
	goto a
a5:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aM
t:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if bo == 0 {
		goto a6
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	y = bp
	bq = bp + 33
a7:
	br = base.I32_wrap_i64(b4)
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	an = bs + y
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+32))))
	bt = dJ & 3
	if bt != 0 {
		goto a8
	}
	bu = y
a9:
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32((dK-bs)>>2) <= uint32(br) {
		goto a5
	}
	if an != 0 {
		goto ba
	}
	ao = 4
bb:
	if ao != 0 {
		goto bc
	}
	bv = 4
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(br<<2+bv)))
	bw = bq + dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dM != 140 {
		H = al
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bw-4))))
	H = base.B2i32(dN == 142)
	goto d
n:
	dH = *(*int32)(unsafe.Add(a, uint32(am+32)))
	bn = dH
	goto t
ak:
	bm = base.I32_wrap_i64(b5)
	if bm != 0 {
		bn = bm
		goto t
	}
	goto al
a6:
	dI = *(*int32)(unsafe.Add(a, 8))
	y = dI
	bq = 0
	goto a7
a8:
	bu = an - bt<<2
	goto a9
ba:
	ao = an
	goto bb
bc:
	bv = ao
	goto bd
aN:
	dO = m.G0
	d = dO - 32
	m.G0 = d
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(bx - -64)))
	if aG&-4294967296 != -532575944704 {
		goto be
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(d))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, bx, 6, d)
	a = m.M
	b = m.StepsLeft
	aH = aG
bg:
	I = base.I32_wrap_i64(aH)
	if I == 0 {
		goto bh
	}
	fk = *(*int64)(unsafe.Add(a, uint32(I+32)))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dV
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(fk)
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(by+76))))
	if fl<<32 != -498216206336 {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	bz = Fn6690(m, l0, B, 0)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dW
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(bz) | -498216206336
	m.StepsLeft = b - 1
	dX = Fn1951(m, l0, d+28, d+8)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	bA = dX
bl:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	bB = bA
bm:
	m.G0 = d + 32
	if bB == 0 {
		goto h
	}
	aq = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	if d2 == 5 {
		i = aq
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(ar - -64)))
	if b7&-4294967296 == -532575944704 {
		goto r
	}
	as = base.I32_wrap_i64(b7)
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 != 25454256 {
		goto bn
	}
	z = as
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	if z != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	goto h
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 12
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dS
	m.StepsLeft = b - 1
	fj = Fn5406(m, ap, l0)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	aH = fj
	goto bg
be:
	ap = base.I32_wrap_i64(aG)
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR != 25454256 {
		goto bp
	}
	goto bf
bh:
	bB = 0
	goto bm
bi:
	b6 = -532575944704
	*(*int64)(unsafe.Add(a, uint32(d))) = b6
	m.StepsLeft = b - 1
	Fn1121(m, I, 1, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = b6
	m.StepsLeft = b - 1
	Fn1121(m, I, 2, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = aH&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, by, 7, d)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	bA = 0
	goto bl
bn:
	bC = *(*int32)(unsafe.Add(a, uint32(as)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bC-12)))
	if d6 == 0 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	z = d7
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 12
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ed
	m.StepsLeft = b - 1
	fm = Fn5406(m, au, l0)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	aJ = fm
	goto aQ
aO:
	au = base.I32_wrap_i64(aI)
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec != 25454256 {
		goto bq
	}
	goto aP
aR:
	bI = 0
	goto aW
aS:
	b8 = -532575944704
	*(*int64)(unsafe.Add(a, uint32(e))) = b8
	m.StepsLeft = b - 1
	Fn1121(m, J, 1, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e))) = b8
	m.StepsLeft = b - 1
	Fn1121(m, J, 2, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e))) = aJ&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, bF, 7, e)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	bH = 0
	goto aV
aX:
	i = 0
	goto a
br:
	*(*int64)(unsafe.Add(a, uint32(av+56))) = -541165879290
	goto a4
s:
	goto br
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bK-12)))
	if ew == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bK)))
	r = ex
	goto a0
a2:
	fq = *(*int64)(unsafe.Add(a, uint32(r+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fq
	m.StepsLeft = b - 1
	eA = Fn5341(m, l0, l1, bJ)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto a3
	}
	A = K
	goto e
a1:
	fp = *(*int64)(unsafe.Add(a, uint32(r+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fp
	m.StepsLeft = b - 1
	ez = Fn5345(m, l0, l1, bJ)
	a = m.M
	b = m.StepsLeft
	A = ez
	goto e
aC:
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(eS-12)))
	if eT == 0 {
		i = L
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ay + 3816
	bP = *(*int32)(unsafe.Add(a, uint32(ay)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP))) = s
	*(*int32)(unsafe.Add(a, uint32(ay)+3820)) = s
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aA + 3936
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+3940)) = az
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aB + 3816
	bR = *(*int32)(unsafe.Add(a, uint32(aB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = s
	*(*int32)(unsafe.Add(a, uint32(aB)+3820)) = s
	goto aJ
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, c, S, bt, bu, bv, k, aw, bw, ax, bx, by, bz, bA, bB, bC int32
	var f, T, bD, ay, bE, az, aA, bF, bG, aB, aC, bH, bI, q, l, bJ int32
	var bK, bL, aD, U, bM, d, bN, B, bO, aE, aF, aG, bP, bQ, bR, V int32
	var bS, bT, bU, bV, bW, aH, C, aI, W, bX, bY, bZ, b0, X, Y, D int32
	var aJ, aK, aL, b1, aM, b2, Z, aa, b3, b4, aN, aO, aP, b5, g, b6 int32
	var aQ, b7, b8, E, b9, aR, ca, cb, ab, cc, cd, aS, ce, aT, aU, cf int32
	var cg, aV, ch, ci, cj, ck, cl, ac, cm, cn, co, cp, v, cq, cr, cs int32
	var aW, ct, t, aX, cu, cv, cw, cx, cy, cz, i, ad, cA, aY, cB, aZ int32
	var ae, cC, cD, a0, a1, cE, cF, a2, cG, a3, a4, cH, cI, a5, cJ, F int32
	var G, H, cK, a6, cL, cM, cN, u, af, a7, w, o, cO, I, cP, a8 int32
	var cQ, cR, cS, cT, cU, cV, r, x, a9, ag, cW, e, cX, J, cY, ba int32
	var bb, bc, cZ, c0, c1, ah, c2, c3, c4, c5, c6, bd, K, be, ai, c7 int32
	var c8, c9, da, aj, ak, L, db, s, al, am, an, bf, dc, dd, de, df int32
	var dg, dh, y, bg, di, h, bh, ao, dj, z, N, O, bi, ap, dk, j int32
	var bj, bk, dl, dm, dn, P, do, aq, dp, dq, dr, ds, A, dt, du, dv int32
	var dw, dx, ar, dy, bl, dz, dA, dB, dC, p, n, dD, dE, dF, dG, as int32
	var Q, at, dH, bm, dI, au, dJ, dK, av int32
	var bn, R, dL, dM, dN, bo, bp, dO, dP, bq, dQ, br, dR, dS, dT, dU int64
	_ = cP
	bs = m.G0
	c = bs - 112
	m.G0 = c
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn&-4294967296 != -498216206336 {
		goto k
	}
	S = base.I32_wrap_i64(bn)
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 25455592 {
		G = S
		goto f
	}
	k = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if bw&48 != 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bx != 25437567 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+672))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bz == bB {
		goto y
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+9)))
	if bC != 0 {
		q = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if f == 0 {
		q = f
		goto b
	}
	T = f & -1048576
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if bD != 0 {
		q = f
		goto b
	}
	ay = T - -64
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(f)>>6)&16380-256)))))
	az = int32(uint32(f) >> 3)
	if int32(uint32(bE)>>(uint(az)%32))&1 != 0 {
		q = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)+32))
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if bF != 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bG == 1 {
		q = f
		goto b
	}
	aB = 1
	aC = az&131071 + aB
	bH = 0
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(aC)>>3)&32764-256)))))
	if int32(uint32(bI)>>(uint(aC)%32))&aB == bH {
		q = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	q = f
b:
	l = q
d:
	if l != 0 {
		goto A
	}
B:
	if l == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL == 25455592 {
		goto C
	}
k:
	aD = 32
	U = 0
	bM = m.G0
	d = bM - aD
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	bN = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	B = Fn6851(m, l0, 25380976, 8637760, d+16)
	a = m.M
	b = m.StepsLeft
	if B == U {
		goto D
	}
	aE = B + 16
	*(*int64)(unsafe.Add(a, uint32(aE))) = -541165879296
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aF&512 != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	W = aE
G:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(aD|bX) | -541165879288
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = bZ
	Y = bY
	D = b0
l:
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	m.G0 = d + 32
	aJ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aK
	if D == 0 {
		goto H
	}
	R = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	aL = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + aM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 76
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25362028
	Z = 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0 + Z
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -541165878612
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	aN = b4 + 724
	aO = 32
	aP = c + aO
	b5 = m.G0
	g = b5 - aO
	m.G0 = g
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b6
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+Z)))
	E = *(*int32)(unsafe.Add(a, uint32(b8)+844))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn6985(m, g+aM, E, l0, b9)
	a = m.M
	b = m.StepsLeft
	aR = g + 16
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ca != 0 {
		goto I
	}
	aU = 0
	m.StepsLeft = b - 1
	cf = Fn6640(m, l0, aQ+72, aN, aR)
	a = m.M
	b = m.StepsLeft
	if cf == aU {
		aV = aU
		goto J
	}
K:
	m.StepsLeft = b - 1
	cg = Fn5157(m, l0, aR, 25355312, c+Z, aP, 0)
	a = m.M
	b = m.StepsLeft
	aV = cg
J:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	m.G0 = g + 32
	cj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if aV == 0 {
		ac = aa
		goto m
	}
	m.StepsLeft = b - 1
	cl = Fn1950(m, l0, c+52, aP, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		ac = aa
		goto m
	}
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dM | -498216206336
	ac = 1
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	av = ac
n:
	m.G0 = c + 112
	m.StepsLeft = b
	return av
f:
	H = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0 + 52
	if l1 != 0 {
		goto L
	}
	a6 = 8637704
M:
	dN = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dN
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	u = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = 0
	w = c - -64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o != 0 {
		goto N
	}
	I = 0
O:
	cP = base.B2i32(I == af)
	if I == af {
		r = a7
		x = a7
		goto o
	}
	a8 = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = cQ + a8
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	cT = Fn1079(m, cS, l0, w)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		r = a8
		x = l0
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	as = 0
	Q = l0
P:
	at = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = o
	if o != 0 {
		goto Q
	}
	bm = 0
R:
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = bm
	if at == 0 {
		au = as
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(at)+792))
	*(*int32)(unsafe.Add(a, uint32(at)+792)) = dI - 1
	au = as
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	av = au
	goto n
C:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs == 25455592 {
		G = v
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if ct&48 != 0 {
		F = v
		goto g
	}
	t = v
	aX = aW
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if cv != 25437567 {
		F = t
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+672))
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cx == cz {
		F = t
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if i == 0 {
		goto c
	}
	ad = i & -1048576
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cA != 0 {
		goto c
	}
	aY = ad - -64
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY+int32(uint32(i)>>6)&16380-256)))))
	aZ = int32(uint32(i) >> 3)
	if int32(uint32(cB)>>(uint(aZ)%32))&1 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cC != 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cG == 1 {
		goto c
	}
	a3 = 1
	a4 = aZ&131071 + a3
	cH = 0
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY+int32(uint32(a4)>>3)&32764-256)))))
	if int32(uint32(cI)>>(uint(a4)%32))&a3 == cH {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cJ&48 == 0 {
		t = i
		aX = a5
		goto S
	}
	F = i
g:
	G = F
	goto f
w:
	l = k
	goto d
x:
	l = k
	goto d
y:
	l = k
	goto d
z:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	l = f
	goto d
A:
	if k != l {
		k = l
		goto v
	}
	goto B
D:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	X = bO
	Y = l0 + 12
	D = U
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	V = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bS
	m.StepsLeft = b - 1
	bT = Fn1962(m, l0, d+24)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	aH = 0
	if bT != 0 {
		goto U
	}
	C = aH
V:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	if C == 0 {
		X = aI
		Y = V
		D = aH
		goto l
	}
	W = C + 16
	goto G
E:
	if aF&1024 == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+832)))
	if bP&1 != 0 {
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+961)))
	if bQ != 0 {
		goto h
	}
	goto F
U:
	C = bU
	goto V
H:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	av = 0
	goto n
I:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ab = int32(uint32(cb) >> 8)
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aS = int32(uint32(cd)>>6) & 31
	if uint32(ab) < uint32(aS) {
		goto W
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aT = ce + (ab-aS)<<3
X:
	dL = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dL
	goto K
W:
	aT = E + ab<<3 + 16
	goto X
T:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a0 = 7
	a1 = i & a0
	if a1 == a0 {
		goto Y
	}
	a2 = a1
Z:
	m.StepsLeft = b - 1
	Fn3508(m, cD, i&-8, a2)
	a = m.M
	b = m.StepsLeft
	goto c
Y:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE<<2)+uint32(_consts[15])))
	a2 = cF
	goto Z
L:
	a6 = l2 + 16
	goto M
o:
	a9 = 32
	ag = 0
	cW = m.G0
	e = cW - a9
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	cX = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	J = Fn6851(m, l0, 25380976, 8637760, e+16)
	a = m.M
	b = m.StepsLeft
	if J == ag {
		goto aa
	}
	ba = J + 16
	*(*int64)(unsafe.Add(a, uint32(ba))) = -541165879296
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bb&512 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c1
	ai = ba
ad:
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(a9|c7) | -541165879288
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = c9
	ak = c8
	L = da
q:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = db
	s = 0
	if L == s {
		p = r
		n = s
		goto a
	}
	al = c + 20
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	if base.B2i32(6 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&67 == 0) != 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(am - -64)))
	if bo&-4294967296 == -532575944704 {
		goto s
	}
	bf = base.I32_wrap_i64(bo)
	dc = *(*int32)(unsafe.Add(a, uint32(bf)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de != 25454256 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 686, 0, 1)
	a = m.M
	b = m.StepsLeft
	p = r
	n = s
a:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if p == 0 {
		au = n
		goto p
	}
	as = n
	Q = x
	goto P
N:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	I = cO
	goto O
aa:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	aj = cY
	ak = l0 + 12
	L = ag
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	ah = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c2
	m.StepsLeft = b - 1
	c3 = Fn1962(m, l0, e+24)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	bd = 0
	if c3 != 0 {
		goto ag
	}
	K = bd
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	if K == 0 {
		aj = be
		ak = ah
		L = bd
		goto q
	}
	ai = K + 16
	goto ad
ab:
	if bb&1024 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+832)))
	if cZ&1 != 0 {
		goto i
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+961)))
	if c0 != 0 {
		goto i
	}
	goto ac
ag:
	K = c4
	goto ah
j:
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dU | -498216206336
	if I == af {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = o
	if o != 0 {
		goto aj
	}
	bl = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = bl
	if ar != 0 {
		goto al
	}
am:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.StepsLeft = b - 1
	dC = Fn1079(m, dB, l0, l2)
	a = m.M
	b = m.StepsLeft
	p = 0
	n = dC
	goto a
r:
	y = c + 52
	bg = 2
	di = m.G0
	h = di - 16
	m.G0 = h
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int64)(unsafe.Add(a, uint32(bh+72)))
	if bp&-4294967296 != -498216206336 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, bh, 7, h)
	a = m.M
	b = m.StepsLeft
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	N = base.I32_wrap_i64(bp)
	*(*int64)(unsafe.Add(a, uint32(N+16))) = base.I64_extend_i32_u(bg) | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, N, 1, w)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = dP | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, N, 2, h)
	a = m.M
	b = m.StepsLeft
	O = N
t:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	if O == 0 {
		goto ao
	}
	ap = c + 32
	dk = m.G0
	j = dk - 16
	m.G0 = j
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int64)(unsafe.Add(a, uint32(bj - -64)))
	if bq&-4294967296 != -532575944704 {
		goto ap
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	*(*int64)(unsafe.Add(a, uint32(j))) = dT | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, bj, 6, j)
	a = m.M
	b = m.StepsLeft
	A = 1
e:
	m.G0 = j + 16
	dt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	du = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if A == 0 {
		p = r
		n = s
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+56)))
	if dw != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	dx = Fn5340(m, l0, y, 2, w)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		p = r
		n = s
		goto a
	}
	goto j
s:
	switch an {
	case 0:
		goto aq
	default:
		goto r
	case 6:
		goto u
	}
ae:
	df = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(df-12)))
	if dg == 0 {
		goto s
	}
	goto af
u:
	m.StepsLeft = b - 1
	dh = Fn1950(m, l0, al, w, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto j
	}
	p = r
	n = s
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(am+56))) = -541165879290
	goto u
an:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao
	dj = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	z = Fn6850(m, l0, 25454256, 8637760, h)
	a = m.M
	b = m.StepsLeft
	if z == ao {
		O = ao
		goto t
	}
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = base.I64_extend_i32_u(bg) | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, z, 1, w)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = dO | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, z, 2, h)
	a = m.M
	b = m.StepsLeft
	O = z
	goto t
ao:
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	p = r
	n = s
	goto a
ap:
	bk = base.I32_wrap_i64(bq)
	dl = *(*int32)(unsafe.Add(a, uint32(bk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn != 25454256 {
		dS = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
		m.StepsLeft = b - 1
		ds = Fn1734(m, bk, l0, dS|-498216206336)
		a = m.M
		b = m.StepsLeft
		A = ds
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	do = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b - 1
	aq = Fn6850(m, l0, 25516024, 8637760, j)
	a = m.M
	b = m.StepsLeft
	if aq == P {
		A = P
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(dp - -64))))
	br = -498216206336
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	m.StepsLeft = b - 1
	dq = Fn4700(m, aq, l0, dQ|br, dR|br)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		A = P
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(aq) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, dr, 6, j)
	a = m.M
	b = m.StepsLeft
	A = 1
	goto e
ai:
	p = 0
	n = 1
	goto a
aj:
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = dy
	goto ak
al:
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+792))
	*(*int32)(unsafe.Add(a, uint32(ar)+792)) = dz - 1
	goto am
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = dH
	goto R
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, aO, b, p, y, aP, aa, aQ, aR, ab, aS, ac, z, j, aT, n int32
	var A, B, C, aU, q, aV, aW, ad, aX, ae, d, af, r, aY, aZ, ag int32
	var D, E, ah, a0, a1, a2, a3, a4, a5, ai, a6, a7, h, aj, a8, a9 int32
	var ba, bb, bc, F, ak, bd, be, bf, G, bg, bh, al, bi, bj, bk, am int32
	var bl, an, H, bm, ao, ap, bn, f, aq, v, o, bo, bp, bq, ar, br int32
	var as, at, au, av, bs, aw, bt, bu, bv, u, ax, ay, I, J, bw, bx int32
	var by, az, bz, aA, w, bA, bB, g, s, bC, bD, aB, bE, aC, e, aD int32
	var t, aE, bF, bG, aF, K, L, N, aG, bH, bI, bJ, bK, bL, bM, aH int32
	var bN, bO, i, aI, bP, bQ, bR, bS, bT, O, aJ, bU, bV, bW, P, bX int32
	var bY, aK, aL, bZ, x, aM, b0, aN, b1, b2, b3, b4, k, Q, b5, b6 int32
	var l, R, b7, S, b8, b9, ca, cb, cc, cd, T, U, V, W int32
	var X, ce, Y, cf int64
	_, _, _, _ = a7, bg, bO, bX
	Z = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	y = Fn5437(m, p+900, l1)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(am) <= 16 {
		goto l
	}
	an = 25
m:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	ao = 16
	ap = b + ao
	bn = m.G0
	f = bn - ao
	m.G0 = f
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if aq == 45 {
		goto n
	}
	v = aq
o:
	switch v - 2 {
	case 0:
		o = H
		goto a
	default:
	case 3:
		goto p
	case 7:
		goto q
	case 11:
		goto r
	case 15:
		goto s
	case 19:
		goto t
	case 23:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return W
e:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	W = U
	goto d
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = cc
	U = S
	V = cd
	goto e
v:
	S = 0
	goto f
w:
	b6 = m.G0
	l = b6 - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8579281
	R = l + 32
	m.StepsLeft = c - 1
	Fn3720(m, R, 8452071, l+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	b7 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	Fn973(m, b7, 8631474, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = R
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b4 = m.G0
	k = b4 - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8579281
	Q = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, Q, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	Fn973(m, b5, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	W = 0
	goto d
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ab = int32(uint32(aR)>>6) & 31
	if uint32(ab) <= uint32(aa) {
		goto z
	}
	ac = 25
A:
	z = 0
	m.StepsLeft = c - 1
	j = Fn1633(m, l0, ac&255, base.B2i32(aQ != z), b+24, z)
	a = m.M
	c = m.StepsLeft
	if j == z {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT != 0 {
		goto B
	}
C:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	W = j
	goto d
z:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[40]))))
	ac = aS
	goto A
B:
	n = 1
	A = 0
	B = Z
	C = Z
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = n - 1
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ad = int32(uint32(aW)>>6) & 31
	if uint32(q) < uint32(ad) {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = aX - ad<<3 + A
F:
	X = *(*int64)(unsafe.Add(a, uint32(aU+B)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = X
	if uint64(X) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if af != j {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(q) < uint32(r) {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ag = aZ + r
	if uint32(ag) < uint32(q) {
		goto g
	}
	D = ag
H:
	if uint32(q) < uint32(r) {
		goto I
	}
	E = r
J:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = E
	if uint32(n) < uint32(D) {
		goto K
	}
	ah = n
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ah - E
b:
	al = 1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < uint32(bi) {
		n = n + al
		A = A + 8
		B = B + 16
		C = C + al
		goto D
	}
	goto C
E:
	ae = j + 16 + C<<3
	goto F
g:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if a0 != 1 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if a1 != 0 {
		goto b
	}
	if af != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a3) < uint32(a4) {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if a5 == 0 {
		goto O
	}
P:
	h = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+144))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+968))
	if a9 == 3 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if ba != 99 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = bc - 1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(ak) <= uint32(F) {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(h))) = be - -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	G = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	bg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(G)+1260)), base.Ui32(int32(1))))
	bh = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+1276)), uint32(bh))
	m.StepsLeft = c - 1
	Fn7353(m, G)
	a = m.M
	c = m.StepsLeft
i:
	goto b
G:
	if uint32(n) < uint32(r) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+196))
	D = aY + r
	goto H
I:
	E = q
	goto J
K:
	ah = D
	goto L
M:
	m.StepsLeft = c - 1
	a2 = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto x
	}
	goto N
O:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ai)
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	a7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a6)+2284)), base.Ui32(ai)))
	goto P
Q:
	m.StepsLeft = c - 1
	Fn10874(m, F, ak)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[40]))))
	an = bl
	goto m
R:
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	if u == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bw == 0 {
		T = I
		U = u
		V = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 0 {
		goto T
	}
	x = u
U:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = 48
	if b0&aN == aN {
		S = x
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+908))
	*(*int32)(unsafe.Add(a, uint32(p)+912)) = b1
	cf = *(*int64)(unsafe.Add(a, uint32(p)+900))
	*(*int64)(unsafe.Add(a, uint32(p)+904)) = cf
	*(*int32)(unsafe.Add(a, uint32(p)+900)) = aM
	S = x
	goto f
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(bq+o<<2)+876))
	if ar != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	as = Fn5434(m, l0, v)
	a = m.M
	c = m.StepsLeft
	at = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	if as == 0 {
		goto W
	}
	av = f + 12
X:
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	aw = 0
	m.StepsLeft = c - 1
	bt = Fn1633(m, l0, v, base.B2i32(bs != aw), av, aw)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = bt
	ax = bv
	ay = bu
Y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	m.G0 = f + 16
	goto R
p:
	o = 1
	goto a
u:
	o = 6
	goto a
t:
	o = 5
	goto a
s:
	o = 4
	goto a
r:
	o = 3
	goto a
q:
	o = 2
	goto a
n:
	v = 2
	goto o
W:
	u = 0
	ax = au
	ay = at
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 20
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	av = f + 12
	goto X
S:
	T = I
	U = 0
	V = J
	goto e
T:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = az << 4
	w = bz
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ce = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	m.StepsLeft = c - 1
	bB = Fn5893(m, l0, b+40, b+12, 7, b+44)
	a = m.M
	c = m.StepsLeft
	if bB == 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aB = int32(uint32(bD)>>6) & 31
	if uint32(g) < uint32(aB) {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = bE + (g-aB)<<3
ab:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aC))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if e == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aD != s {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(g) < uint32(t) {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aF = bG + t
	if uint32(aF) < uint32(g) {
		goto h
	}
	K = g + 1
	L = aF
ad:
	if uint32(g) < uint32(t) {
		goto ae
	}
	N = t
af:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = N
	if uint32(K) < uint32(L) {
		goto ag
	}
	aG = K
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aG - N
c:
	aK = 16
	aL = aA - aK
	if aL != 0 {
		aA = aL
		w = w + aK
		goto Z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = bZ
	goto U
aa:
	aC = s + g<<3 + 16
	goto ab
h:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bH != 1 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if bI != 0 {
		goto c
	}
	if aD != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = s
	bK = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bK) < uint32(bL) {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if bM == 0 {
		goto ak
	}
al:
	i = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+144))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+968))
	if bQ == 3 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if bR != 99 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	O = bT - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aJ) <= uint32(O) {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+O<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = bV - -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = *(*int32)(unsafe.Add(a, uint32(bW)+68))
	bX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P)+1260)), base.Ui32(int32(1))))
	bY = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+1276)), uint32(bY))
	m.StepsLeft = c - 1
	Fn7353(m, P)
	a = m.M
	c = m.StepsLeft
j:
	goto c
ac:
	aE = g + 1
	if uint32(aE) < uint32(t) {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = aE
	L = bF + t
	goto ad
ae:
	N = g
	goto af
ag:
	aG = L
	goto ah
ai:
	m.StepsLeft = c - 1
	bJ = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bJ == 0 {
		goto w
	}
	goto aj
ak:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(aH)
	bN = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bN)+2284)), base.Ui32(aH)))
	goto al
am:
	m.StepsLeft = c - 1
	Fn10874(m, O, aJ)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, aY, b, ad, e, ae, aZ, a0, af, ag, a1, D, ah, i, E, F int32
	var ai, aj, ak, n, al, am, G, o, a2, a3, a4, a5, an, ao, ap, aq int32
	var ar, H, I, J, as, a6, K, j, L, at, p, au, av, N, q, a7 int32
	var a8, a9, ba, bb, aw, bc, ax, f, r, g, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, ay, bm, bn, az, aA, bo, bp, s, bq, aB, h, aC, br int32
	var bs, aD, aE, bt, O, aF, d, P, aG, aH, aI, t, aJ, aK, Q, u int32
	var bu, bv, bw, bx, aL, aM, aN, aO, aP, R, S, T, aQ, by, U, k int32
	var V, aR, v, aS, aT, W, w, bz, bA, bB, bC, bD, aU, bE, aV, X int32
	var Y, l int32
	var aW, bF, bG, bH, Z, aa, bI, bJ, x, y, bK, z, aX, bL, bM, bN int64
	var ab, ac, bO, bP, A, B, bQ int64
	_ = bq
	C = 0
	aY = m.G0
	b = aY - 16
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = e & 7
	if ae != 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = 192
	if a0&af == af {
		goto n
	}
	ag = 20
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+ag)))
	D = a1
h:
	ah = (ad ^ base.I32_rotl(D, int32(5))) * -480352335
	if uint32(ah) <= 1 {
		goto p
	}
	i = ah & -2
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E == 0 {
		X = C
		Y = C
		goto c
	}
	F = l1 + 16
	aW = *(*int64)(unsafe.Add(a, uint32(F)))
	ai = base.I32_wrap_i64(aW) & 255
	aj = int32(uint32(i) >> (uint(ai) % 32))
	ak = 2
	n = E + aj<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	al = 32 - ai
	am = n + int32(1)<<(uint(al)%32)<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G == 0 {
		goto r
	}
	if G&-2 != i {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a3&8 != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	an = a5
t:
	if an != ad {
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = bG
i:
	f = base.I32_wrap_i64(int64(uint64(z) >> 32))
	r = base.I32_wrap_i64(z)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto a
	}
	if r == 0 {
		X = f
		Y = C
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bd) < 2 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bf)
	if be == 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	m.StepsLeft = c - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, g, r, 8487296)
	a = m.M
	c = m.StepsLeft
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bk)
	if bj != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bl&1 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
w:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	az = 1
	aA = bn - az
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aA
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bp != 0 {
		goto x
	}
	s = 0
y:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(aA)) == 0 {
		goto z
	}
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = h & 7
	if aC != 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = 192
	if bs&aD == aD {
		goto C
	}
	aE = 20
D:
	bt = *(*int32)(unsafe.Add(a, uint32(h+aE)))
	O = bt
j:
	aF = (aB ^ base.I32_rotl(O, int32(5))) * -480352335
	if uint32(aF) <= 1 {
		goto E
	}
	d = aF & -2
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if P == 0 {
		goto G
	}
	aX = *(*int64)(unsafe.Add(a, uint32(F)))
	aG = base.I32_wrap_i64(aX) & 255
	aH = int32(uint32(d) >> (uint(aG) % 32))
	aI = 2
	t = P + aH<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aJ = 32 - aG
	aK = t + int32(1)<<(uint(aJ)%32)<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q == 0 {
		goto H
	}
	if Q&-2 != d {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if h != bu {
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bv&8 != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+44))
	aL = bx
J:
	if aL != aB {
		goto e
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	l = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 16
	m.StepsLeft = c
	return
m:
	if ae != 4 {
		D = e * -1640531527
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	D = aZ
	goto h
n:
	ag = 28
	goto o
p:
	i = -2
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	l = i
	goto b
r:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = bF
	goto i
d:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	ap = -1
	bH = *(*int64)(unsafe.Add(a, uint32(b)))
	aq = n
	ar = ao
	H = G
	I = E
	J = 1
	as = aj
	Z = aW
	aa = bH
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ar != 0 {
		K = b
		j = I
		x = Z
		y = aa
		L = 1
		goto k
	}
	if H == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = H | 1
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = b + 8
	j = a6
	x = bJ
	y = aa
	L = 0
k:
	at = (J + as) & int32(int64(ap<<(uint(al)%32))^int64(ap))
	p = j + at<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if j != 0 {
		goto M
	}
	au = 0
N:
	av = p + au<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		goto O
	}
	ax = K
P:
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	bK = *(*int64)(unsafe.Add(a, uint32(ax)))
	z = bK
	goto i
s:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+36)))
	an = a4
	goto t
L:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = b
	j = I
	x = Z
	y = bI
	L = 1
	goto k
M:
	au = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto N
f:
	aq = p
	ar = L
	H = N
	I = j
	J = J + 1
	as = at
	Z = x
	aa = y
	goto K
O:
	if N&-2 != i {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 != a8 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a9&8 != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+44))
	aw = bb
R:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aw != bc {
		goto f
	}
	ax = b + 8
	goto P
Q:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(q)+36)))
	aw = ba
	goto R
a:
	X = f
	Y = r
	goto c
u:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bg)
	goto a
v:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bm + ay
	goto w
x:
	s = az << (uint(32-bo) % 32)
	goto y
z:
	m.StepsLeft = c - 1
	bq = Fn3768(m, F, int32(uint32(s)>>1))
	a = m.M
	c = m.StepsLeft
	goto A
B:
	if aC != 4 {
		O = h * -1640531527
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(h^4)+8))
	O = br
	goto j
C:
	aE = 28
	goto D
E:
	d = -2
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	l = d
	goto b
H:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	l = d
	goto b
e:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	aN = -1
	bN = *(*int64)(unsafe.Add(a, uint32(b)))
	aO = t
	aP = aM
	R = Q
	S = P
	T = 1
	aQ = aH
	ab = aX
	ac = bN
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aP != 0 {
		U = b
		k = S
		A = ab
		B = ac
		V = 1
		goto l
	}
	if R == 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = R | 1
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = b + 8
	k = by
	A = bP
	B = ac
	V = 0
l:
	aR = (T + aQ) & int32(int64(aN<<(uint(aJ)%32))^int64(aN))
	v = k + aR<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if k != 0 {
		goto U
	}
	aS = 0
V:
	aT = v + aS<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 0 {
		goto W
	}
	aV = U
X:
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	bQ = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	l = d
	goto b
I:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	aL = bw
	goto J
T:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	U = b
	k = S
	A = ab
	B = bO
	V = 1
	goto l
U:
	aS = int32(1) << (uint(32-base.I32_wrap_i64(A)&255) % 32)
	goto V
g:
	aO = v
	aP = V
	R = W
	S = k
	T = T + 1
	aQ = aR
	ab = A
	ac = B
	goto S
W:
	if W&-2 != d {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(aT)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz != bA {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bB&8 != 0 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)+44))
	aU = bD
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aU != bE {
		goto g
	}
	aV = b + 8
	goto X
Y:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	aU = bC
	goto Z
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, O, b, p, q, P, e, l, Q, r, R, S, T, U, s, t int32
	var u, V, W, X, Y, Z, aa, ab, ac, ad, ae, v, i, k, af, ag int32
	var w, ah, ai, aj, x, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, y, n, z, A, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, B, C, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, D, E, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, j, d, bc, bd, be, F, G, bf, bg, bh, bi, bj, H int32
	var bk, bl, I, bm, J, f, K, bn, bo, L, bp, bq, o, br, N, bs int32
	var bt, bu, bv, bw, bx, by, bz, g, bA, bB int32
	var bC int64
	_, _, _, _, _ = Z, aA, aP, a4, bj
	h = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	m.StepsLeft = c - 1
	p = Fn1190(m, l1)
	a = m.M
	c = m.StepsLeft
	q = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	if p == h {
		g = h
		goto a
	}
	e = b + 20
	l = l1 + 48
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	if l2 == 2 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+844))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	av = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	y = 56
	n = l1 + y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	z = b + 32
	A = b + 36
	m.StepsLeft = c - 1
	aw = Fn7000(m, l1, e, z, b+y, A)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if aw != 0 {
		goto f
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	g = h
a:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	m.G0 = b + 80
	m.StepsLeft = c
	return g
e:
	R = *(*int32)(unsafe.Add(a, uint32(r)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	U = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	s = 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1 + s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	t = b + 32
	u = b + 36
	m.StepsLeft = c - 1
	V = Fn7000(m, l1, e, t, b+s, u)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if V != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	g = h
	goto a
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto b
	}
	k = i & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i-8)))
	w = ag & -4
l:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	if ai == 0 {
		goto b
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aj)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if ak == 1 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, ap, i, ar)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	g = v
	goto a
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn1070(m, u, l1, e, t)
	a = m.M
	c = m.StepsLeft
	goto i
k:
	w = k + 32
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	if am != ao {
		goto b
	}
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+872))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aK = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	B = b + 32
	C = b + 36
	m.StepsLeft = c - 1
	aL = Fn7000(m, l1, e, B, b+56, C)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aL != 0 {
		goto p
	}
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	g = h
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	aA = Fn1070(m, A, l1, e, z)
	a = m.M
	c = m.StepsLeft
	goto g
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aZ = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	D = b + 32
	E = b + 36
	m.StepsLeft = c - 1
	a0 = Fn7000(m, l1, e, D, b+56, E)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a0 != 0 {
		goto s
	}
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	g = h
	goto a
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aO == 0 {
		goto r
	}
	m.StepsLeft = c - 1
	aP = Fn1070(m, C, l1, e, B)
	a = m.M
	c = m.StepsLeft
	goto q
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if l2 == 1 {
		goto v
	}
w:
	I = l0 + l2<<2
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(bm)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if f == 0 {
		goto c
	}
	K = f & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if bn == 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f-8)))
	L = bo & -4
y:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)+8))))
	if bq == 0 {
		goto c
	}
	o = f & -1048576
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o|int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(br)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if bs == 1 {
		goto z
	}
d:
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, bx, f, bz)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = J
	g = J
	goto a
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a3 == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	a4 = Fn1070(m, E, l1, e, D)
	a = m.M
	c = m.StepsLeft
	goto t
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+848))
	j = m.G0
	d = j + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 48
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = j + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bC = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = j + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	be = 127
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1 + 56
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bd
	F = j + -48
	G = j + -44
	m.StepsLeft = c - 1
	bf = Fn7000(m, l1, e, F, j+-24, G)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bf != 0 {
		goto A
	}
B:
	H = 0
C:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = d - -64
	if H == 0 {
		g = h
		goto a
	}
	goto w
A:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bi == 0 {
		H = 1
		goto C
	}
	m.StepsLeft = c - 1
	bj = Fn1070(m, G, l1, e, F)
	a = m.M
	c = m.StepsLeft
	goto B
x:
	L = K + 32
	goto y
z:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+172)))
	if bu != bw {
		goto c
	}
	goto d
	goto d
}
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, e, Z, j, u, v, aa, l, ab, ac, ad, w, x, ae, y int32
	var z, A, af, ag, ah, B, C, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, n, as, k, at, d, o, au, av, aw, ax, ay, D, h, E, az int32
	var aA, F, G, H, aB, I, aC, aD, aE, J, K, L, p, N, aF, aG int32
	var aH, aI, aJ, aK, aL, q, f, g, O, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, Q, a6 int32
	var a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, bh, R, r, s, t int32
	var bi, bj, bk, bl, S, T, U, bm, bn int32
	var bo, bp, V, W, X int64
	_, _, _ = aQ, a0, ba
	Y = m.G0
	b = Y - 128
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(bo)
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	if l1 == 1 {
		goto g
	}
	m.StepsLeft = c - 1
	j = Fn5348(m, l0, b+36, l2+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if j == 0 {
		goto h
	}
	v = b + 24
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	l = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+1244))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(j) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b
	w = 48
	x = l0 + w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	y = b + w
	z = b + 96
	A = b + 8
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if B != 0 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	ai = Fn6978(m, l0, v, z, y, A)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if ai != 0 {
		goto b
	}
	t = 0
c:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = t
	T = bl
	U = bk
k:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	m.G0 = b + 128
	m.StepsLeft = c
	return S
h:
	S = 0
	T = u
	U = e
	goto k
b:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	as = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	k = b + 88
	at = m.G0
	d = at - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if o == n {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	av = *(*int32)(unsafe.Add(a, uint32(au)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av+56)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if o != ax {
		goto d
	}
	m.StepsLeft = c - 1
	ay = Fn5435(m, l0, k)
	a = m.M
	c = m.StepsLeft
	p = ay
l:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	if p == 0 {
		r = n
		s = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+2536))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 60
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	V = bp | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	aL = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	q = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	f = b + 80
	g = b + 68
	O = b + 84
	m.StepsLeft = c - 1
	aM = Fn7000(m, l0, f, g, b+104, O)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aM != 0 {
		goto m
	}
n:
	i = 0
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	r = 1
	s = R
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	t = r
	goto c
p:
	m.StepsLeft = c - 1
	an = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v, z, y, A)
	a = m.M
	c = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if an != 0 {
		goto b
	}
	t = 0
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto p
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D == 45 {
		goto r
	}
	h = D
s:
	if base.B2i32(28 <= uint32(h))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(h)%32))&1 == 0) != 0 {
		goto q
	}
	E = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aA = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[43])))
	m.StepsLeft = c - 1
	F = Fn5881(m, l0, 25377512, az, o, aA, E)
	a = m.M
	c = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	if F != 0 {
		goto t
	}
	J = E
	K = H
	L = G
u:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	p = J
	goto l
r:
	h = 2
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	I = 0
	m.StepsLeft = c - 1
	aC = Fn1633(m, l0, h, base.B2i32(aB != I), d+12, I)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = aC
	K = aE
	L = aD
	goto u
v:
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+1248))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	aV = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	P = b + 84
	m.StepsLeft = c - 1
	aW = Fn7000(m, l0, f, g, b+104, P)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aW != 0 {
		goto w
	}
x:
	i = 0
	goto a
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	aQ = Fn1070(m, O, l0, f, g)
	a = m.M
	c = m.StepsLeft
	goto n
y:
	X = -515396075520
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[18])))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	a5 = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	Q = b + 84
	m.StepsLeft = c - 1
	a6 = Fn7000(m, l0, f, g, b+104, Q)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a6 != 0 {
		goto z
	}
A:
	i = 0
	goto a
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	a0 = Fn1070(m, P, l0, f, g)
	a = m.M
	c = m.StepsLeft
	goto x
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = bb
	goto a
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto B
	}
	m.StepsLeft = c - 1
	ba = Fn1070(m, Q, l0, f, g)
	a = m.M
	c = m.StepsLeft
	goto A
o:
	r = 0
	s = R
	goto e
}
func Fn6136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aI, n, x, r, H, I, J, K, L float64
	var aJ, f, aK, g, aL, N, O, o, aM, aN, P, aO, aP, aQ, aR, k int32
	var Q, aS, aT, R, aU, aV, aW, aX, aY, aZ, a0, S, a1, a2, s, T int32
	var U, V, z, a3, A, a4, a5, W, a6, a7, X, a8, Y, j, Z, a9 int32
	var aa, t, ab, ac, ba, ad, ae, u, i, af, p, bb, bc, ag, bd, be int32
	var bf, bg, l, ah, y, bh, bi, ai, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, v, aj, ak, al, B, bs, am, bt, q, C, bu, c, d, h, bv int32
	var bw, D, an, ao, ap, bx, by, bz, aq, bA, bB, ar, bC, bD, as, bE int32
	var bF, at, bG, bH, au, bI, bJ, av, bK, bL, aw, bM, bN, ax, bO, bP int32
	var ay, bQ, bR, az, bS, bT, aA, bU, bV, aB, bW, E, bX, bY int32
	var aC, aD, aE, w, F, aF, aG, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, e, aH int64
	G = float64(0)
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aL
	O = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if O != 0 {
		j = O
		goto k
	}
	o = 0
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM-16))))
	if aN&8 != 0 {
		k = o
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if aC&-4294967296 == -515396075520 {
		k = o
		goto b
	}
	P = base.I32_wrap_i64(aC)
	if P == 0 {
		k = o
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(aD&8 == 0) == 0 {
		goto n
	}
	if aD&16 == 0 {
		k = o
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if aO != 0 {
		k = o
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aP != 0 {
		k = o
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if aQ != 0 {
		k = 1
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(aR != 0)
b:
	Q = k
o:
	if Q == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-16))))
	if a7&8 != 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(W+16)))
	if aE&-4294967296 == -515396075520 {
		goto e
	}
	X = base.I32_wrap_i64(aE)
	if X == 0 {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(X+40))))
	if a8&8 != 0 {
		Y = 602
		goto q
	}
e:
	Y = 605
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = 0
l:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	m.G0 = f + 32
	m.StepsLeft = b
	return E
f:
	E = 1
	goto l
k:
	Z = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a9) < 2 {
		c = Z
		d = j
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	F = w & -4294967296
	if F == -523986010112 {
		c = Z
		d = j
		goto g
	}
	if F == -541165879296 {
		goto r
	}
	if uint64(w) < 18446743528248705024 {
		goto s
	}
	if F != -489626271744 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	if ac&2048 == 0 {
		goto m
	}
	r = base.F64_convert_i32_u(int32(uint32(ac) >> 16))
h:
	H = base.F64_convert_i32_u(j)
	if base.F64_lt(H, r) != 0 {
		goto t
	}
	I = r
u:
	u = base.I32_trunc_sat_f64_u(I)
i:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	af = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if af != 0 {
		q = af
		goto d
	}
	p = 0
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb-16))))
	if bc&8 != 0 {
		l = p
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if aF&-4294967296 == -515396075520 {
		l = p
		goto c
	}
	ag = base.I32_wrap_i64(aF)
	if ag == 0 {
		l = p
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aG&8 == 0) == 0 {
		goto v
	}
	if aG&16 == 0 {
		l = p
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bd != 0 {
		l = p
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if be != 0 {
		l = p
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if bf != 0 {
		l = 1
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	l = base.B2i32(bg != 0)
c:
	ah = l
w:
	if ah != 0 {
		goto x
	}
	y = 0
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh-16))))
	if bi&8 == y {
		q = y
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 25489056 {
		q = y
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if bm == 0 {
		q = y
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+8))))
	bp = *(*int32)(unsafe.Add(a, uint32(i+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	if base.B2i32(uint32(v) < 25493792)|base.B2i32(25494656 <= uint32(v)) != 0 {
		goto y
	}
	aj = 25494368
	if uint32(v) < uint32(aj) {
		goto z
	}
	ak = aj
A:
	if uint32(v) < 25494080 {
		goto B
	}
	al = ak
C:
	B = base.I32_div_s(v-al, int32(24))
	if base.B2i32(14 < uint32(B))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(B)%32))&1 == 0) != 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[44])))
	am = bs
E:
	bt = base.I32_div_u_s(bo-bp, am)
	q = bt
d:
	if uint32(q) < uint32(j) {
		goto F
	}
	C = j
G:
	if uint32(u) < uint32(C) {
		c = u
		d = C
		goto g
	}
x:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bu-16))) = -536870912001
	goto f
n:
	Q = 1
	goto o
p:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS-16))))
	if aT&8 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 25489056 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if aX == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)+8))))
	a0 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	S = aZ - a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto H
	}
	T = 25494368
	if uint32(s) < uint32(T) {
		goto I
	}
	U = T
J:
	if uint32(s) < 25494080 {
		goto K
	}
	V = U
L:
	z = base.I32_div_s(s-V, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[44])))
	A = a3
N:
	a4 = base.I32_div_u_s(S, A)
	if uint32(A) <= uint32(S) {
		j = a4
		goto k
	}
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a5-16))) = -536870912001
	goto f
M:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = 1
	goto N
I:
	U = 25494080
	goto J
K:
	V = 25493792
	goto L
g:
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	D = *(*int32)(unsafe.Add(a, uint32(bw)))
	an = 25494368
	if uint32(D) < uint32(an) {
		goto O
	}
	ao = an
P:
	if uint32(D) < 25494080 {
		goto Q
	}
	ap = ao
R:
	bx = base.I32_div_s(D-ap, int32(24))
	switch bx {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ad = 0
	if uint32(ad-t) <= uint32(j) {
		goto af
	}
	ae = ad
ag:
	u = ae
	goto i
r:
	t = base.I32_wrap_i64(w)
	if t < 0 {
		goto ae
	}
	if uint32(j) < uint32(t) {
		goto ah
	}
	ab = t
ai:
	u = ab
	goto i
ah:
	ab = j
	goto ai
aj:
	E = 0
	goto l
ak:
	J = float64(0)
	K = base.F64_add(x, base.F64_convert_i32_u(j))
	if base.F64_lt(K, J) != 0 {
		goto al
	}
	L = K
am:
	u = base.I32_trunc_sat_f64_u(L)
	goto i
s:
	n = base.F64_reinterpret_i64(w)
an:
	if base.F64_eq(n, float64(0)) != 0 {
		r = G
		goto h
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		goto ao
	}
	x = base.F64_add(base.F64_trunc(n), float64(0))
ap:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ak
	}
	r = x
	goto h
m:
	m.StepsLeft = b - 1
	ba = Fn1672(m, l0, aa+8, f+24)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto aj
	}
	aI = *(*float64)(unsafe.Add(a, uint32(f)+24))
	n = aI
	goto an
ao:
	if base.F64_eq(n, n) != 0 {
		x = n
		goto ap
	}
	r = G
	goto h
t:
	I = H
	goto u
al:
	L = J
	goto am
af:
	ae = t + j
	goto ag
v:
	ah = 1
	goto w
D:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
y:
	am = 1
	goto E
z:
	ak = 25494080
	goto A
B:
	al = 25493792
	goto C
F:
	C = q
	goto G
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 2147483648 {
		goto aq
	}
	aH = base.I64_reinterpret_f64(base.F64_convert_i64_u(e))
ar:
	*(*int64)(unsafe.Add(a, uint32(bW-16))) = aH
	goto f
S:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bV != 0 {
		goto as
	}
	aB = 8637704
at:
	m.StepsLeft = b - 1
	cf = Fn6324(m, h, c, d, aB)
	a = m.M
	b = m.StepsLeft
	e = cf
	goto a
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bT != 0 {
		goto au
	}
	aA = 8637704
av:
	cd = *(*int64)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	ce = Fn6323(m, h, c, d, cd)
	a = m.M
	b = m.StepsLeft
	e = ce
	goto a
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bR != 0 {
		goto aw
	}
	az = 8637704
ax:
	cb = *(*int64)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	cc = Fn6322(m, h, c, d, cb)
	a = m.M
	b = m.StepsLeft
	e = cc
	goto a
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP != 0 {
		goto ay
	}
	ay = 8637704
az:
	b9 = *(*int64)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	ca = Fn6321(m, h, c, d, b9)
	a = m.M
	b = m.StepsLeft
	e = ca
	goto a
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bN != 0 {
		goto aA
	}
	ax = 8637704
aB:
	m.StepsLeft = b - 1
	b8 = Fn6314(m, h, c, d, ax)
	a = m.M
	b = m.StepsLeft
	e = b8
	goto a
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bL != 0 {
		goto aC
	}
	aw = 8637704
aD:
	b6 = *(*int64)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	b7 = Fn6320(m, h, c, d, b6)
	a = m.M
	b = m.StepsLeft
	e = b7
	goto a
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bJ != 0 {
		goto aE
	}
	av = 8637704
aF:
	b4 = *(*int64)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	b5 = Fn6319(m, h, c, d, b4)
	a = m.M
	b = m.StepsLeft
	e = b5
	goto a
X:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bH != 0 {
		goto aG
	}
	au = 8637704
aH:
	m.StepsLeft = b - 1
	b3 = Fn6318(m, h, c, d, au)
	a = m.M
	b = m.StepsLeft
	e = b3
	goto a
W:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bF != 0 {
		goto aI
	}
	at = 8637704
aJ:
	m.StepsLeft = b - 1
	b2 = Fn6317(m, h, c, d, at)
	a = m.M
	b = m.StepsLeft
	e = b2
	goto a
V:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bD != 0 {
		goto aK
	}
	as = 8637704
aL:
	m.StepsLeft = b - 1
	b1 = Fn6316(m, h, c, d, as)
	a = m.M
	b = m.StepsLeft
	e = b1
	goto a
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB != 0 {
		goto aM
	}
	ar = 8637704
aN:
	m.StepsLeft = b - 1
	b0 = Fn6315(m, h, c, d, ar)
	a = m.M
	b = m.StepsLeft
	e = b0
	goto a
T:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bz != 0 {
		goto aO
	}
	aq = 8637704
aP:
	m.StepsLeft = b - 1
	bZ = Fn6314(m, h, c, d, aq)
	a = m.M
	b = m.StepsLeft
	e = bZ
	goto a
O:
	ao = 25494080
	goto P
Q:
	ap = 25493792
	goto R
aO:
	aq = by
	goto aP
aM:
	ar = bA
	goto aN
aK:
	as = bC
	goto aL
aI:
	at = bE
	goto aJ
aG:
	au = bG
	goto aH
aE:
	av = bI
	goto aF
aC:
	aw = bK
	goto aD
aA:
	ax = bM
	goto aB
ay:
	ay = bO
	goto az
aw:
	az = bQ
	goto ax
au:
	aA = bS
	goto av
as:
	aB = bU
	goto at
aq:
	aH = e&4294967295 | -541165879296
	goto ar
}
func Fn6210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, bz, b, bA, bB, bC, f, ad, h, bD, bE, ae, bF, bG, bH, bI int32
	var j, af, bJ, bK, ag, bL, bM, bN, bO, bP, bQ, bR, bS, bT, w, ah int32
	var ai, aj, L, bU, ak, bV, l, bW, al, am, D, bX, bY, an, x, N int32
	var E, F, y, ao, G, q, H, bZ, O, ap, P, aq, ar, as, d, Q int32
	var R, b0, b1, c, b2, b3, at, S, b4, b5, b6, au, b7, b8, T, b9 int32
	var av, aw, ax, ay, ca, cb, U, cc, az, aA, aB, aC, cd, ce, V, cf int32
	var aD, aE, aF, W, cg, aG, aH, aI, aJ, ch, ci, I, cj, aK, aL, aM int32
	var ck, aN, aO, aP, aQ, cl, cm, X, cn, aR, aS, aT, J, co, aU, aV int32
	var aW, cp, aX, aY, aZ, a0, cq, cr, z, cs, a1, a2, a3, ct, a4, a5 int32
	var a6, cu, a7, a8, a9, ba, cv, cw, i, bb, cx, cy, cz, cA, bc, bd int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, Y, be, Z, cL, K, A int32
	var cM, aa, bf, bg, cN, g, bh, r, cO, cP, bi, cQ, cR, cS, cT, k int32
	var bj, cU, cV, bk, cW, cX, cY, cZ, c0, c1, c2, c3, c4, B, bl, bm int32
	var bn, ab, c5, bo, c6, bp, c7, c8, bq, br, c9, da, db, dc, s, dd int32
	var de, bs int32
	var bt, bu, t, u, df, n, o, bv, bw int64
	var bx, C, by, p float32
	var dg, dh, ac, di float64
	v = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if bC&16 == v {
		q = v
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ad != 0 {
		l = ad
		goto e
	}
	h = 0
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD-16))))
	if bE&8 != 0 {
		j = h
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bt&-4294967296 == -515396075520 {
		j = h
		goto b
	}
	ae = base.I32_wrap_i64(bt)
	if ae == 0 {
		j = h
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(bu&8 == 0) == 0 {
		goto q
	}
	if bu&16 == 0 {
		j = h
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bF != 0 {
		j = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bG != 0 {
		j = h
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bH != 0 {
		j = 1
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = base.B2i32(bI != 0)
b:
	af = j
r:
	if af != 0 {
		l = h
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-16))))
	if bK&8 == 0 {
		l = h
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN != 25489056 {
		l = h
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bO == 0 {
		l = h
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	bR = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	w = *(*int32)(unsafe.Add(a, uint32(bT)))
	if base.B2i32(uint32(w) < 25493792)|base.B2i32(25494656 <= uint32(w)) != 0 {
		goto s
	}
	ah = 25494368
	if uint32(w) < uint32(ah) {
		goto t
	}
	ai = ah
u:
	if uint32(w) < 25494080 {
		goto v
	}
	aj = ai
w:
	L = base.I32_div_s(w-aj, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[44])))
	ak = bU
y:
	bV = base.I32_div_u_s(bQ-bR, ak)
	l = bV
e:
	if base.B2i32(uint32(l-l4) < uint32(l3))|base.B2i32(uint32(l) < uint32(l4)) != 0 {
		q = v
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al-12)))
	if uint32(l3) < uint32(am) {
		goto z
	}
	D = am
A:
	if D == 0 {
		G = v
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+40)))
	an = bY + l4<<2
	x = an
	N = al
	E = v
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	t = *(*int64)(unsafe.Add(a, uint32(N)))
	u = t & -4294967296
	if 18446743536838639616 <= uint64(t) {
		goto C
	}
	if u == -541165879296 {
		goto D
	}
	if 18446743528248705023 < uint64(t) {
		F = x
		goto k
	}
	y = x
	C = base.F32_demote_f64(base.F64_reinterpret_i64(t))
h:
	*(*float32)(unsafe.Add(a, uint32(y))) = C
	ao = E + 1
	if D != ao {
		x = x + 4
		N = N + 8
		E = ao
		goto B
	}
	G = D
j:
	if l3 == G {
		bs = 1
		goto E
	}
	q = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	H = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	if uint32(l3) <= uint32(q) {
		goto F
	}
	O = b + 16
	ap = 2
	P = l0 + 48
	aq = 1
	ar = b + 52
	as = b + 32
	d = q
	Q = q<<(uint(aq)%32) | aq
	R = q<<(uint(ap)%32) + l4<<(uint(ap)%32)
G:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	df = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	if 0 <= d {
		goto H
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto I
	}
	if uint32(d) <= 99999999 {
		goto J
	}
	X = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto K
	}
	z = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(z)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cs)
	a1 = d - X*100000000
	a2 = 1000000
	a3 = base.I32_div_u_s(a1, a2)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(z)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ct)
	a4 = a1 - a3*a2
	a5 = 10000
	a6 = base.I32_div_u_s(a4, a5)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(z)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cu)
	a7 = a4 - a6*a5
	a8 = 65535
	a9 = 100
	ba = base.I32_div_u_s(a7&a8, a9)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(z)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cv)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32((a7-ba*a9)&a8<<(uint(z)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cw)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bb = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bb == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
M:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	bc = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if bc != 0 {
		goto N
	}
O:
	m.StepsLeft = e - 1
	cB = Fn6978(m, l0, l2, as, ar, O)
	a = m.M
	e = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cB != 0 {
		goto l
	}
	s = 0
f:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	bs = s
E:
	m.G0 = b + 80
	m.StepsLeft = e
	return bs
q:
	af = 1
	goto r
x:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ak = 1
	goto y
t:
	ai = 25494080
	goto u
v:
	aj = 25493792
	goto w
z:
	D = l3
	goto A
k:
	if u == -532575944704 {
		y = F
		C = float32(0)
		goto h
	}
	if base.I32_wrap_i64(t) != 0 {
		goto P
	}
	bx = float32(0)
Q:
	if u == -515396075520 {
		y = F
		C = bx
		goto h
	}
	y = F
	C = math.Float32frombits(uint32(0x7fc00000))
	goto h
C:
	if base.B2i32(base.B2i32(u == -532575944704)|base.B2i32(u == -515396075520) == 0)&base.B2i32(u != -523986010112) != 0 {
		G = E
		goto j
	}
	F = an + E<<2
	goto k
D:
	y = x
	C = base.F32_convert_i32_s(base.I32_wrap_i64(t))
	goto h
P:
	bx = float32(1)
	goto Q
F:
	s = 1
	goto f
m:
	s = 0
	goto f
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	s = 0
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto M
I:
	if uint32(d) <= 9999 {
		goto R
	}
	T = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto S
	}
	U = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cc)
	az = d - T*10000
	aA = 65535
	aB = 100
	aC = base.I32_div_u_s(az&aA, aB)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(U)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32((az-aC*aB)&aA<<(uint(U)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ce)
	i = b + 76
	goto a
R:
	if uint32(d) <= 99 {
		goto T
	}
	at = d & 65535
	S = base.I32_div_u_s(at, int32(100))
	if uint32(d) <= 999 {
		goto U
	}
	au = 1
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(au)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32((d-S*100)&65535<<(uint(au)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b8)
	i = b + 74
	goto a
T:
	if !(uint32(d) <= 9) {
		b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[17]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b3)
		i = b + 72
		goto a
	}
	b2 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b2)
	i = b + 71
	goto a
U:
	b4 = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b4)
	b5 = base.I32_rem_u_s(at, int32(100))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(b6)
	i = b + 73
	goto a
S:
	b9 = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b9)
	av = base.I32_rem_u_s(d, int32(10000))
	aw = 100
	ax = base.I32_div_u_s(av, aw)
	ay = 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(ay)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32((av-ax*aw)&65535<<(uint(ay)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cb)
	i = b + 75
	goto a
J:
	V = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		I = 1
		cj = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(I)%32))+uint32(_consts[17]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
		aK = d - V*1000000
		aL = 10000
		aM = base.I32_div_u_s(aK, aL)
		ck = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(I)%32))+uint32(_consts[17]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
		aN = aK - aM*aL
		aO = 65535
		aP = 100
		aQ = base.I32_div_u_s(aN&aO, aP)
		cl = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(I)%32))+uint32(_consts[17]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cl)
		cm = int32(*(*uint16)(unsafe.Add(a, uint32((aN-aQ*aP)&aO<<(uint(I)%32))+uint32(_consts[17]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cm)
		i = b + 78
		goto a
	}
	cf = V + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cf)
	aD = base.I32_rem_u_s(d, int32(1000000))
	aE = 10000
	aF = base.I32_div_u_s(aD, aE)
	W = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(W)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cg)
	aG = aD - aF*aE
	aH = 65535
	aI = 100
	aJ = base.I32_div_u_s(aG&aH, aI)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(W)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((aG-aJ*aI)&aH<<(uint(W)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(ci)
	i = b + 77
	goto a
K:
	cn = X | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cn)
	aR = base.I32_rem_u_s(d, int32(100000000))
	aS = 1000000
	aT = base.I32_div_u_s(aR, aS)
	J = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(J)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(co)
	aU = aR - aT*aS
	aV = 10000
	aW = base.I32_div_u_s(aU, aV)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(J)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cp)
	aX = aU - aW*aV
	aY = 65535
	aZ = 100
	a0 = base.I32_div_u_s(aX&aY, aZ)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(J)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32((aX-a0*aZ)&aY<<(uint(J)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cr)
	i = b + 79
	goto a
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o = n & -4294967296
	if 18446743536838639616 <= uint64(n) {
		goto V
	}
	if o == -541165879296 {
		p = base.F32_convert_i32_s(base.I32_wrap_i64(n))
		goto d
	}
	if uint64(n) <= 18446743528248705023 {
		p = base.F32_demote_f64(base.F64_reinterpret_i64(n))
		goto d
	}
	if o == -532575944704 {
		p = float32(0)
		goto d
	}
	if o != -515396075520 {
		goto n
	}
W:
	if base.I32_wrap_i64(n) != 0 {
		goto X
	}
	by = float32(0)
Y:
	p = by
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bh != 0 {
		goto Z
	}
	r = 0
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO-16))))
	if cP&8 != 0 {
		k = r
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bv&-4294967296 == -515396075520 {
		k = r
		goto c
	}
	bi = base.I32_wrap_i64(bv)
	if bi == 0 {
		k = r
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(bi+40)))
	if base.B2i32(bw&8 == 0) == 0 {
		goto aa
	}
	if bw&16 == 0 {
		k = r
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cQ != 0 {
		k = r
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cR != 0 {
		k = r
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if cS != 0 {
		k = 1
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(cT != 0)
c:
	bj = k
ab:
	if bj != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU-16))))
	if cV&8 == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(bk)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY != 25489056 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if cZ == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)+8))))
	c2 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	B = *(*int32)(unsafe.Add(a, uint32(c4)))
	if base.B2i32(uint32(B) < 25493792)|base.B2i32(25494656 <= uint32(B)) != 0 {
		goto ac
	}
	bl = 25494368
	if uint32(B) < uint32(bl) {
		goto ad
	}
	bm = bl
ae:
	if uint32(B) < 25494080 {
		goto af
	}
	bn = bm
ag:
	ab = base.I32_div_s(B-bn, int32(24))
	if base.B2i32(14 < uint32(ab))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ab)%32))&1 == 0) != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[44])))
	bo = c5
ai:
	c6 = base.I32_div_u_s(c1-c2, bo)
	bp = c6
aj:
	if uint32(bp) <= uint32(l4+d) {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+40)))
	*(*float32)(unsafe.Add(a, uint32(c8+R))) = p
g:
	bq = 1
	br = d + bq
	if l3 != br {
		d = br
		Q = Q + 2
		R = R + 4
		goto G
	}
	s = bq
	goto f
ak:
	m.StepsLeft = e - 1
	cG = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, as, ar, O)
	a = m.M
	e = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cG != 0 {
		goto l
	}
	s = 0
	goto f
N:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd != 0 {
		goto ak
	}
	goto O
o:
	di = *(*float64)(unsafe.Add(a, uint32(b)+24))
	p = base.F32_demote_f64(di)
	goto d
al:
	m.StepsLeft = e - 1
	cN = Fn1672(m, l0, O, b+24)
	a = m.M
	e = m.StepsLeft
	if cN == 0 {
		goto m
	}
	goto o
n:
	p = math.Float32frombits(uint32(0x7fc00000))
	goto d
V:
	if o == -532575944704 {
		p = float32(0)
		goto d
	}
	if o == -523986010112 {
		goto n
	}
	if o == -515396075520 {
		goto W
	}
	if o != -489626271744 {
		goto al
	}
	Y = base.I32_wrap_i64(n)
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if be&16 == 0 {
		goto am
	}
	K = Y
	A = be
an:
	if A&2048 != 0 {
		ac = base.F64_convert_i32_u(int32(uint32(A) >> 16))
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if A&64 != 0 {
		goto ao
	}
	aa = cM
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if A&1024 != 0 {
		goto aq
	}
	m.StepsLeft = e - 1
	dh = Fn1803(m, aa, bf)
	a = m.M
	e = m.StepsLeft
	ac = dh
p:
	*(*float64)(unsafe.Add(a, uint32(b+24))) = ac
	bg = 1
ar:
	if bg != 0 {
		goto o
	}
	goto m
am:
	m.StepsLeft = e - 1
	Z = Fn5955(m, Y, l0)
	a = m.M
	e = m.StepsLeft
	if Z != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(Z)))
		K = Z
		A = cL
		goto an
	}
	bg = 0
	goto ar
ao:
	aa = K + 8
	goto ap
aq:
	m.StepsLeft = e - 1
	dg = Fn1801(m, aa, bf)
	a = m.M
	e = m.StepsLeft
	ac = dg
	goto p
X:
	by = float32(1)
	goto Y
Z:
	bp = bh
	goto aj
aa:
	bj = 1
	goto ab
ah:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bo = 1
	goto ai
ad:
	bm = 25494080
	goto ae
af:
	bn = 25493792
	goto ag
}
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, bo, o, at, bp, p, bq, br, au, i, av, aw, ax, ay, q int32
	var r, bs, az, bt, bu, bv, bw, bx, by, bz, bA, y, X, c, aA, bB int32
	var bC, bD, bE, z, bF, bG, s, bH, bI, Y, aB, aC, aD, bJ, aE, bK int32
	var bL, aF, bM, bN, bO, Z, d, aG, aH, aI, bP, aa, aJ, aK, f, aL int32
	var bQ, A, aM, bR, t, j, aN, aO, aP, aQ, u, v, bS, aR, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, B, ab, e, b1, C, b2, b3, ac, b4, b5 int32
	var b6, b7, b8, b9, ca, k, aS, cb, l, D, ad, aT, aU, E, w, aV int32
	var ae, F, cc, aW, aX, aY, aZ, G, H, cd, ce, a0, cf, I, af, cg int32
	var a1, a2, ag, a3, a4, J, K, ch, ci, a5, cj, ah, L, ck, a6, cl int32
	var cm, a7, a8, cn, co, ai, a9, N, O, cp, cq, ba, cr, aj, P, g int32
	var ak, bb, Q, R, cs, ct, bc, cu, al, h, bd, am, be, S, T, cv int32
	var cw, bf, cx, an, bg, bh, ao, cy, cz, cA, cB, cC, cD, bi, cE, cF int32
	var bj, n, ap, bk, U, V, cG, cH, bl, cI, aq, cJ, cK, cL, cM int32
	var bm, W, cN, bn, x int64
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if as != 0 {
		goto y
	}
	o = ar
z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != 0 {
		goto A
	}
	p = ar
B:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bq != 0 {
		goto C
	}
	au = 0
D:
	i = au + (o + p) + 52
	av = 1
	aw = 0
	if i == aw {
		q = aw
		goto h
	}
	bm = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(av)
	ax = base.I32_wrap_i64(bm)
	if uint32(i|av) < 65536 {
		q = ax
		goto h
	}
	if base.I32_wrap_i64(int64(uint64(bm)>>32)) != 0 {
		goto E
	}
	ay = ax
F:
	q = ay
h:
	m.StepsLeft = b - 1
	r = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto i
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	az = 0
	if base.B2i32(bs&3 == az)|base.B2i32(q == az) != 0 {
		goto i
	}
	base.MemoryFill(m, r, int32(0), q)
i:
	if r == 0 {
		goto G
	}
	c = r
H:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bC = bB & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	bE = bD & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(bE)
	z = c + 52
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bF != 0 {
		goto I
	}
	s = z
J:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bH != 0 {
		goto K
	}
	Y = s
L:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aB != 0 {
		goto M
	}
N:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	aF = bK&-2 | bL&1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(aF)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	bO = bN&2 | aF&253
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(bO)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Z != 0 {
		goto O
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bd
	if h == bd {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if be != 0 {
		goto P
	}
	an = am
Q:
	if an == h+12 {
		ao = h
		goto k
	}
	bg = h
	bh = an
R:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	ao = bg
k:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
j:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cC
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	bo = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	o = bo + 1
	goto z
A:
	m.StepsLeft = b - 1
	bp = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	p = bp + 1
	goto B
l:
	m.StepsLeft = b
	return 0
C:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	au = br<<1 + 3
	goto D
E:
	ay = -1
	goto F
G:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu+172)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+968))
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, bt+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if X == 0 {
		goto l
	}
	c = X
	goto H
m:
	goto V
a:
	X = 0
	goto m
b:
	if y != 0 {
		X = y
		goto m
	}
	if l0 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	m.StepsLeft = b - 1
	bA = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	y = bA
	goto b
U:
	m.StepsLeft = b - 1
	bz = Fn1064(m, 0, i)
	a = m.M
	b = m.StepsLeft
	y = bz
	goto b
T:
	m.StepsLeft = b - 1
	by = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	y = by
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if p != 0 {
		goto W
	}
X:
	s = z + p
	goto J
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, z, bG, p)
	goto X
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if o != 0 {
		goto Y
	}
Z:
	Y = s + o
	goto L
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, s, bI, o)
	goto Z
M:
	aC = 1
	aD = Y + Y&aC
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aE = bJ<<(uint(aC)%32) + 2
	if aE != 0 {
		goto aa
	}
ab:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	goto N
aa:
	base.MemoryCopy(m, aD, aB, aE)
	goto ab
ac:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if cD&4 == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bi == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	cF = cE & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(cF)
n:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bj
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	if n != 0 {
		goto ad
	}
ae:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cJ&1 != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
O:
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aH = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aI == aG {
		P = d
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bP
	aJ = aI << 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 0
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != 0 {
		goto aj
	}
	A = aK
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM != 0 {
		goto al
	}
	t = aK
am:
	j = t + A + 32
	aN = 1
	aO = 0
	if j == aO {
		u = aO
		goto o
	}
	bn = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(aN)
	aP = base.I32_wrap_i64(bn)
	if uint32(j|aN) < 65536 {
		u = aP
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(bn)>>32)) != 0 {
		goto an
	}
	aQ = aP
ao:
	u = aQ
o:
	m.StepsLeft = b - 1
	v = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto p
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v-4))))
	aR = 0
	if base.B2i32(bS&3 == aR)|base.B2i32(u == aR) != 0 {
		goto p
	}
	base.MemoryFill(m, v, int32(0), u)
p:
	if v != 0 {
		e = v
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU+172)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+968))
	if bX != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, bT+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if P == 0 {
		goto ac
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	if g == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb != 0 {
		goto as
	}
	al = ak
at:
	if al != g+12 {
		bg = g
		bh = al
		goto R
	}
	ao = g
	goto k
r:
	P = 0
	goto c
ah:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a9 != 0 {
		goto au
	}
	aj = ai
av:
	if aj != aH {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto r
ay:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if cn&1 != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == cb {
		goto aB
	}
	a6 = aS
aC:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cl+a6<<2))) = k
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cm + 1
	a7 = 4
	a8 = aJ - a7
	if a8 != 0 {
		aa = aa + a7
		aJ = a8
		goto ai
	}
	P = d
	goto c
aj:
	m.StepsLeft = b - 1
	bQ = Fn1018(m, aL)
	a = m.M
	b = m.StepsLeft
	A = bQ + 1
	goto ak
al:
	m.StepsLeft = b - 1
	bR = Fn1018(m, aM)
	a = m.M
	b = m.StepsLeft
	t = bR + 1
	goto am
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(b1)
	C = e + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b2 != 0 {
		goto aD
	}
	ac = C
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	if A == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, ac, b5, A)
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ca
	k = e
	goto t
an:
	aQ = -1
	goto ao
aF:
	if ab != 0 {
		e = ab
		goto q
	}
	k = 0
	goto t
v:
	goto aF
d:
	ab = 0
	goto v
e:
	if B != 0 {
		ab = B
		goto v
	}
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
ap:
	m.StepsLeft = b - 1
	b0 = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	B = b0
	goto e
ar:
	m.StepsLeft = b - 1
	bZ = Fn1064(m, 0, j)
	a = m.M
	b = m.StepsLeft
	B = bZ
	goto e
aq:
	m.StepsLeft = b - 1
	bY = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	B = bY
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if t != 0 {
		goto aG
	}
aH:
	ac = C + t
	goto aE
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, C, b3, t)
	goto aH
aB:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == d+12 {
		E = 2
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 0 {
		E = 1
		goto w
	}
	if 268435455 < uint32(D) {
		goto aI
	}
	ad = 1
	aT = 3
	aU = D << (uint(aT) % 32)
	E = D<<(uint(ad)%32) | base.B2i32(uint32(aT) < uint32(ad<<(uint(0-base.I32_clz(aU-ad))%32)-aU))
w:
	m.StepsLeft = b - 1
	w = Fn1061(m, E<<2)
	a = m.M
	b = m.StepsLeft
	if d+12 == l {
		goto aJ
	}
	if w == 0 {
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cf == 0 {
		ah = l
		goto x
	}
	I = l
	af = w
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = cg
	a1 = 4
	a2 = I + a1
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = ag + a3<<2
	if uint32(a2) < uint32(a4) {
		I = a2
		af = af + a1
		goto aL
	}
	if a3 == 0 {
		goto aM
	}
	J = ag
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	if K != 0 {
		goto aO
	}
aP:
	a5 = J + 4
	if uint32(a5) < uint32(a4) {
		J = a5
		goto aN
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = cj
x:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	L = 1
g:
	if L == 0 {
		goto ay
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a6 = ck
	goto aC
aI:
	L = 0
	goto g
aJ:
	if w == 0 {
		goto aQ
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV == 0 {
		goto f
	}
	ae = w
	F = l
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	aW = 4
	aX = F + aW
	if uint32(aX) < uint32(l+aV<<2) {
		ae = ae + aW
		F = aX
		goto aR
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aZ
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	if H != 0 {
		goto aT
	}
aU:
	a0 = G + 4
	if uint32(a0) < uint32(aZ+aY<<2) {
		G = a0
		goto aS
	}
	goto f
aQ:
	L = 0
	goto g
aT:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+28)))
	if cd&1 != 0 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto aW
aK:
	L = 0
	goto g
aM:
	ah = ag
	goto x
aO:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K)+28)))
	if ch&1 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto aP
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aY
az:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto aA
au:
	N = ai
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	if O != 0 {
		goto a0
	}
a1:
	ba = N + 4
	if uint32(ba) < uint32(ai+a9<<2) {
		N = ba
		goto aZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = cr
	goto av
a0:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+28)))
	if cp&1 != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	goto a3
aw:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto ax
as:
	Q = ak
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if R != 0 {
		goto a5
	}
a6:
	bc = Q + 4
	if uint32(bc) < uint32(ak+bb<<2) {
		Q = bc
		goto a4
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	al = cu
	goto at
a5:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R)+28)))
	if cs&1 != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto a8
P:
	S = am
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if T != 0 {
		goto ba
	}
bb:
	bf = S + 4
	if uint32(bf) < uint32(am+be<<2) {
		S = bf
		goto a9
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	an = cx
	goto Q
ba:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	if cv&1 != 0 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bd
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bk != 0 {
		goto be
	}
	aq = ap
bf:
	if n+12 != aq {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto ae
be:
	U = ap
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	if V != 0 {
		goto bj
	}
bk:
	bl = U + 4
	if uint32(bl) < uint32(ap+bk<<2) {
		U = bl
		goto bi
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = cI
	goto bf
bj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if cG&1 != 0 {
		goto bl
	}
bm:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto bm
bg:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto bh
af:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	cM = cL & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(cM)
	goto ag
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var a8, b, A, a9, q, Y, ba, w, Z, bb, bc, bd, B, be, aa, n int32
	var ab, bf, bg, C, ac, bh, ad, p, bi, bj, ae, bk, bl, bm, bn, h int32
	var af, x, bo, bp, ag, bq, br, bs, bt, bu, bv, bw, bx, by, r, ah int32
	var ai, aj, D, bz, ak, bA, s, bB, al, bC, y, bD, g, c, bE, am int32
	var bF, an, f, bG, bH, ao, ap, bI, t, aq, ar, as, E, at, bJ, bK int32
	var au, av, bL, F, aw, z, ax, ay, G, H, az, aA, bM, aB, aC, aD int32
	var aE, aF, I, aG, J, K, aH, aI, aJ, aK, bN, aL, aM, aN, L, aO int32
	var u, v, N, aP, bO, bP, aQ, bQ, bR, O, P, aR, bS, Q, bT, R int32
	var aS, S, bU, T, aT, aU, bV, bW, bX, bY, bZ, b0, b1, b2, U, b3 int32
	var e, b4, b5, b6, b7, b8, b9, ca, cb, aV, aW, aX, i, j, aY, k int32
	var o, cc, cd, ce, aZ, a0, V, cf, cg, ch, W, ci, a1, cj, ck, cl int32
	var l int32
	var X, a2, a3, a4, a5, a6, cm, a7 int64
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if Y != 0 {
		goto v
	}
w:
	if l2&1 != 0 {
		goto x
	}
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		y = A
		goto k
	}
	if l2&6 != 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa&64 != 0 {
		goto z
	}
	n = be
A:
	ab = aa & 1024
	if ab != 0 {
		goto B
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	C = bg
C:
	if uint32((C-48)&65535) < 10 {
		goto j
	}
	ac = C & 65535
	switch ac - 73 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto l
	default:
	}
	if ac == 45 {
		goto j
	}
l:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
g:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bh != 0 {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = bC
k:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = bD & 15
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bE&64 != 0 {
		goto E
	}
F:
	aU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bV == l2 {
		i = c
		j = aU
		goto a
	}
	if g == 1 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW == l2 {
		aY = c
		goto m
	}
	if uint32(g) < 3 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bX == l2 {
		aX = c
		goto n
	}
	if g == 3 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l2 == bY {
		goto G
	}
	if uint32(g) < 5 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bZ == l2 {
		aW = c
		goto o
	}
	if g == 5 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l2 == b0 {
		goto H
	}
	if uint32(g) < 7 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b1 == l2 {
		aV = c
		goto p
	}
	if g == 7 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b2 != l2 {
		goto b
	}
	k = c
	o = 7
f:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cc&8 != 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k+o<<2)+44))
	aZ = ce
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aZ
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(a0)
	l = a0
d:
	m.G0 = b + 32
	m.StepsLeft = d
	return l
v:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ba != 0 {
		l = 0
		goto d
	}
	goto w
c:
	V = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if W == 0 {
		l = V
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ci == 0 {
		l = V
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a1 != 0 {
		goto K
	}
q:
	l = 0
	goto d
m:
	k = aY
	o = 1
	goto f
a:
	k = i
	o = j
	goto f
n:
	i = aX
	j = 2
	goto a
o:
	i = aW
	j = 4
	goto a
p:
	i = aV
	j = 6
	goto a
L:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
x:
	w = int32(uint32(l2) >> 1)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Z-12)))
	if uint32(bb) <= uint32(w) {
		goto M
	}
	X = *(*int64)(unsafe.Add(a, uint32(Z+w<<3)))
	bc = base.B2i32(X&-4294967296 == -506806140928)
	if bc&base.B2i32(base.I32_wrap_i64(X) != 1) != 0 {
		goto L
	}
	if X&-4294967296 != -506806140928 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = w
		bd = 3
		*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bd)
		l = 1
		goto d
	}
M:
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		y = A
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(w)
	goto g
y:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	goto g
j:
	if ab != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + B<<1
	m.StepsLeft = d - 1
	Fn6193(m, b, b+16)
	a = m.M
	d = m.StepsLeft
	goto g
z:
	n = l2 + 8
	goto A
B:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = bf
	goto C
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + B
	m.StepsLeft = d - 1
	Fn6195(m, b, b+24)
	a = m.M
	d = m.StepsLeft
	goto g
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ad != 0 {
		s = ad
		goto h
	}
	p = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi-16))))
	if bj&8 != 0 {
		h = p
		goto e
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if a5&-4294967296 == -515396075520 {
		h = p
		goto e
	}
	ae = base.I32_wrap_i64(a5)
	if ae == 0 {
		h = p
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(a6&8 == 0) == 0 {
		goto O
	}
	if a6&16 == 0 {
		h = p
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bk != 0 {
		h = p
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if bl != 0 {
		h = p
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if bm != 0 {
		h = 1
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	h = base.B2i32(bn != 0)
e:
	af = h
P:
	if af != 0 {
		goto r
	}
	x = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo-16))))
	if bp&8 == x {
		s = x
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 25489056 {
		s = x
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if bt == 0 {
		s = x
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto Q
	}
	ah = 25494368
	if uint32(r) < uint32(ah) {
		goto R
	}
	ai = ah
S:
	if uint32(r) < 25494080 {
		goto T
	}
	aj = ai
U:
	D = base.I32_div_s(r-aj, int32(24))
	if base.B2i32(14 < uint32(D))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(D)%32))&1 == 0) != 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[44])))
	ak = bz
W:
	bA = base.I32_div_u_s(bv-bw, ak)
	s = bA
h:
	if uint64(base.I64_extend_i32_u(s)) <= uint64(a4) {
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(a4)
	al = 4
X:
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(al)
	l = 1
	goto d
r:
	bB = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(bB)
	al = 0
	goto X
O:
	af = 1
	goto P
V:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ak = 1
	goto W
R:
	ai = 25494080
	goto S
T:
	aj = 25493792
	goto U
E:
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if am == 0 {
		goto Y
	}
	f = am
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != bG {
		goto aa
	}
	ao = f
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 0 {
		O = ap
		goto s
	}
	goto c
t:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= bS {
		goto ac
	}
ad:
	goto F
Y:
	m.StepsLeft = d - 1
	bF = Fn5470(m, c, l0)
	a = m.M
	d = m.StepsLeft
	if bF == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if an == 0 {
		goto t
	}
	f = an
	goto Z
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto c
s:
	P = O & -8
	if P == 0 {
		goto c
	}
	aR = O & 7
	if base.B2i32(c == P)&base.B2i32(uint32(g) <= uint32(aR)) != 0 {
		goto c
	}
	k = P
	o = aR
	goto f
af:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bI == 0 {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ar = 32 - aq
	if t != 0 {
		goto ah
	}
	as = 0
ai:
	E = t + as<<2
	at = l2 & 7
	if at != 0 {
		goto aj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = 192
	if bK&au == au {
		goto ak
	}
	av = 20
al:
	bL = *(*int32)(unsafe.Add(a, uint32(l2+av)))
	F = bL
u:
	aw = F * -1640531527
	if uint32(aw) <= 1 {
		goto am
	}
	z = aw & -2
an:
	ax = int32(uint32(z) >> (uint(aq) % 32))
	ay = ax << 2
	G = E + ay
	H = ay + t
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if az == 0 {
		u = G
		v = H
		goto i
	}
	if z == az&-2 {
		goto ao
	}
ap:
	aB = -1
	aC = int32(int64(aB<<(uint(ar)%32)) ^ int64(aB))
	aD = aC & (ax + 1)
	aE = aD << 2
	aF = E + aE
	I = aE + t
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG == 0 {
		u = aF
		v = I
		goto i
	}
	J = 2
	K = aF
	aH = aG
	aI = I
	aJ = aD
aq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if z == aH&-2 {
		goto ar
	}
as:
	aL = (J + aJ) & aC
	aM = aL << 2
	aN = E + aM
	L = aM + t
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if aO != 0 {
		J = J + 1
		K = aN
		aH = aO
		aI = L
		aJ = aL
		goto aq
	}
	u = aN
	v = L
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = u
at:
	cm = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cm
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	N = base.I32_wrap_i64(a7)
	if N == 0 {
		goto ae
	}
	aP = base.I32_wrap_i64(int64(uint64(a7) >> 32))
	bO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 2 <= uint32(bO) {
		goto au
	}
	aQ = 0
av:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aQ
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(bQ) < 2 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bR
	goto s
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bH != l2 {
		goto af
	}
	ao = f + 8
	goto ab
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto at
ah:
	as = int32(1) << (uint(ar) % 32)
	goto ai
aj:
	if at != 4 {
		F = l2 * -1640531527
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	F = bJ
	goto u
ak:
	av = 28
	goto al
am:
	z = -2
	goto an
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	bM = *(*int32)(unsafe.Add(a, uint32(aA&-8+aA&7<<2)+4))
	if bM == l2 {
		u = G
		v = H
		goto i
	}
	goto ap
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	bN = *(*int32)(unsafe.Add(a, uint32(aK&-8+aK&7<<2)+4))
	if bN == l2 {
		u = K
		v = aI
		goto i
	}
	goto as
au:
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = bP
	goto av
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Q = l0 + 1104
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Q == bT {
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	S = l0 + 1128
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if S == bU {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ad
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = R + 3936
	aS = *(*int32)(unsafe.Add(a, uint32(R)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+3940)) = Q
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = T + 3816
	aT = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = S
	goto az
b:
	U = c
aA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b3&16 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b4 == l2 {
		i = e
		j = aU
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b5 == l2 {
		aY = e
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b6 == l2 {
		aX = e
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l2 == b7 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b8 == l2 {
		aW = e
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l2 == b9 {
		goto aC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ca == l2 {
		aV = e
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cb != l2 {
		U = e
		goto aA
	}
	i = e
	j = 7
	goto a
G:
	k = c
	o = 3
	goto f
H:
	k = c
	o = 5
	goto f
aB:
	i = e
	j = 3
	goto a
aC:
	i = e
	j = 5
	goto a
I:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(k+o<<1)+36)))
	aZ = cd
	goto J
K:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[18])))
	m.StepsLeft = d - 1
	cl = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, ck, l2, l1)
	a = m.M
	d = m.StepsLeft
	if cl == 0 {
		l = V
		goto d
	}
	goto q
	goto q
}
func Fn6885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, c, as, at, bF, au, G, p, av, bG, i, q, aw, ax, ay, bH int32
	var az, bI, bJ, aA, bK, bL, aB, bM, k, aC, bN, aD, aE, g, H, I int32
	var J, aF, aG, aH, aI, aJ, K, l, L, aK, r, n, s, N, t, u int32
	var aL, aM, O, P, aN, aO, v, w, aP, aQ, Q, x, bO, R, aR, bP int32
	var y, S, aS, T, aT, bQ, aU, bR, bS, aV, aW, aX, bT, aY, bU, z int32
	var bV, U, A, bW, aZ, a0, bX, a1, V, bY, bZ, b0, b1, b2, b3, b4 int32
	var B, W, d, X, Y, a2, a3, C, b5, b6, b7, a4, a5, b8, a6, Z int32
	var b9, ca, cb, cc, cd, ce, cf, D, aa, f, a7, cg, e, a8, a9, ch int32
	var ba, ab, ac, bb, ad, bc, bd, ci, be, bf, cj, E, bg, bh, bi, ae int32
	var af, bj, ag, ah, bk, bl, ai, bm, bn, bo, aj, bp, ak, al, am, ck int32
	var bq, br, an, ao, cl, bs, bt, cm, cn, bu, o, co, cp, cq, bv, h int32
	var cr, ap, bw, cs, aq, ct, cu, cv, bx, cw, cx, by, F, bz, cy, bA int32
	var bB, j, bC, ar, bD int32
	var cz, cA, cB, cC, cD int64
	_ = b7
	bE = m.G0
	c = bE - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 68719476736
	as = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	G = au
	p = au + 33
r:
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if av != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 16
b:
	U = l0 & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(U)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+1316))
	if bW != 0 {
		goto h
	}
	aZ = 0
	m.StepsLeft = b - 1
	a0 = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if a0 == aZ {
		goto t
	}
	d = a0
u:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25457524
	Y = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A + 1816
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+1820))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+1820)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 27
	*(*int32)(unsafe.Add(a, uint32(d))) = 25515828
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	C = *(*int32)(unsafe.Add(a, uint32(a3)+1316))
	*(*int32)(unsafe.Add(a, uint32(a3)+1316)) = d
	if C == X {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
h:
	a4 = 0
	m.StepsLeft = b - 1
	a5 = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if a5 == a4 {
		goto v
	}
	f = a5
w:
	cD = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cD
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 == 16 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 16
y:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 16
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(U)+32))
	e = *(*int32)(unsafe.Add(a, uint32(cg)+1316))
	a8 = e + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ab = 32 - ba
	ac = int32(1) << (uint(ab) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bb != 0 {
		goto z
	}
	ad = 0
A:
	if uint32(int32(uint32(ad*3)>>2)) <= uint32(a9+ch) {
		goto B
	}
	E = bb
	bg = ba
	bh = ab
	bi = ac
C:
	ae = l0 * -480352335
	af = int32(uint32(ae) >> (uint(bg) % 32))
	bj = 2
	ag = E + af<<(uint(bj)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) < uint32(bj) {
		goto D
	}
	bl = -1
	ai = 1
	bm = af
	bn = ag
	bo = ah
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo | aj
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = (ai + bm) & int32(int64(bl<<(uint(bh)%32))^int64(bl))
	al = bp + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(aj) < uint32(am) {
		ai = ai + aj
		bm = ak
		bn = al
		bo = am
		goto E
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	bq = al
	br = am
	an = bp + int32(1)<<(uint(32-ck)%32)<<2 + ak<<3
F:
	ao = 1
	if br == ao {
		goto G
	}
	bt = ae
H:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bt
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(an))) = l0
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm + 1
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cn | 1024
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bu == 0 {
		j = ao
		goto a
	}
	o = bu
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o)+34)))
	if co != 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+44))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if cq != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 255
i:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv != 0 {
		o = bv
		goto I
	}
	j = ao
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC == 16 {
		ar = j
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	ar = j
j:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as != bD {
		goto J
	}
K:
	m.G0 = c + 96
	m.StepsLeft = b
	return ar
q:
	bF = *(*int32)(unsafe.Add(a, 8))
	G = bF
	p = 0
	goto r
k:
	j = 0
	goto a
L:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto k
M:
	aY = 0
	bU = m.G0
	z = bU - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = 0
	goto j
s:
	bG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i = p
	q = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ax = aw - 140
	if int32(1)<<(uint(ax)%32)&6145 != 0 {
		goto P
	}
	ay = 0
Q:
	if base.B2i32(ay == 0)&base.B2i32(i != p+bG) != 0 {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bH == q {
		goto S
	}
	aA = q
T:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bK+aA<<2))) = i
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = aB
	aC = bM
U:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aC&255<<3)+uint32(_consts[45]))))
	aD = i + bN
	if p+av != aD {
		i = aD
		q = k
		goto O
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 16
	if k == aE {
		goto b
	}
	g = c + 8
	H = 1
	if k != H {
		goto V
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == 16 {
		O = H
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l == 0 {
		goto W
	}
	if 67108863 < uint32(l) {
		goto X
	}
	L = 1
	aK = l << 5
	r = l
	n = K
	s = l<<(uint(L)%32) | base.B2i32(15 < uint32(L<<(uint(0-base.I32_clz(aK-L))%32)-aK))
m:
	m.StepsLeft = b - 1
	N = Fn1061(m, s<<4)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto Y
	}
	if r != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = N
ab:
	Q = 1
n:
	x = Q
c:
	if x == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bO == 0 {
		goto b
	}
	R = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bP + aR<<4
	S = R - aR
	aS = R
	T = R
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aT != 0 {
		goto ad
	}
	aU = 0
ae:
	if S == 1 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+T)))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bS - aU
	aV = 1
	aW = S - aV
	aX = aS + aV
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aX) < uint32(bT) {
		y = y + 16
		S = aW
		aS = aX
		T = T + 4
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0 - aW
	goto b
P:
	ay = base.B2i32(uint32(ax) <= 12)
	goto Q
R:
	k = q
	aC = aw
	goto U
S:
	az = 3
	m.StepsLeft = b - 1
	bI = Fn11094(m, c+20, 2, az, az, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = bJ
	goto T
l:
	m.StepsLeft = b - 1
	P = Fn1061(m, O<<4)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto af
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aN != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	goto ab
V:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = k + I
	if base.B2i32(uint32(J) < uint32(I))|base.B2i32(67108863 < uint32(J)) != 0 {
		Q = 0
		goto n
	}
	aF = 0
	aG = 4
	aH = (aF - base.I32_clz(J<<(uint(aG)%32)-1)) & 31
	if uint32(aH) < uint32(aG) {
		Q = aF
		goto n
	}
	aI = int32(uint32(int32(1)<<(uint(aH)%32)) >> 4)
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ != 16 {
		r = I
		n = aJ
		s = aI
		goto m
	}
	O = aI
	goto l
W:
	r = 0
	n = K
	s = H
	goto m
X:
	x = 0
	goto c
Y:
	x = 0
	goto c
Z:
	t = n
	u = N
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = cA
	aL = 16
	aM = t + aL
	if uint32(aM) < uint32(n+r<<4) {
		t = aM
		u = u + aL
		goto ai
	}
	goto aa
af:
	x = 0
	goto c
ag:
	aO = 16
	v = aO
	w = P
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cC
	aP = 16
	aQ = v + aP
	if uint32(aQ) < uint32(aN<<4+aO) {
		v = aQ
		w = w + aP
		goto aj
	}
	goto ah
ad:
	bQ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = bQ + 33
	goto ae
t:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a1 = 0
	V = 40
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+172)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+968))
	if b1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, bX+832)
	a = m.M
	b = m.StepsLeft
	switch a1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if W == 0 {
		j = aZ
		goto a
	}
	d = W
	goto u
o:
	goto an
d:
	W = 0
	goto o
e:
	if B != 0 {
		W = B
		goto o
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto d
ak:
	m.StepsLeft = b - 1
	b4 = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	B = b4
	goto e
am:
	m.StepsLeft = b - 1
	b3 = Fn1064(m, a1, V)
	a = m.M
	b = m.StepsLeft
	B = b3
	goto e
al:
	m.StepsLeft = b - 1
	b2 = Fn1063(m, V, 1)
	a = m.M
	b = m.StepsLeft
	B = b2
	goto e
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a6 = 0
	Z = 28
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+968))
	if cc != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, b8+832)
	a = m.M
	b = m.StepsLeft
	switch a6 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if aa == 0 {
		j = a4
		goto a
	}
	f = aa
	goto w
p:
	goto ar
f:
	aa = 0
	goto p
g:
	if D != 0 {
		aa = D
		goto p
	}
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto f
ao:
	m.StepsLeft = b - 1
	cf = Fn1061(m, Z)
	a = m.M
	b = m.StepsLeft
	D = cf
	goto g
aq:
	m.StepsLeft = b - 1
	ce = Fn1064(m, a6, Z)
	a = m.M
	b = m.StepsLeft
	D = ce
	goto g
ap:
	m.StepsLeft = b - 1
	cd = Fn1063(m, Z, 1)
	a = m.M
	b = m.StepsLeft
	D = cd
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	goto y
as:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if h != 0 {
		goto at
	}
au:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bA != 16 {
		goto av
	}
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if bB != 16 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
z:
	ad = ac
	goto A
B:
	bc = 2
	if uint32(a9) < uint32(int32(uint32(ad)>>(uint(bc)%32))) {
		goto az
	}
	bd = ac
aA:
	m.StepsLeft = b - 1
	ci = Fn3844(m, a8, bd)
	a = m.M
	b = m.StepsLeft
	if ci == 2 {
		goto as
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bf = 32 - be
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	E = cj
	bg = be
	bh = bf
	bi = int32(1) << (uint(bf) % 32)
	goto C
az:
	bd = bc << (uint(ab) % 32)
	goto aA
D:
	if E != 0 {
		goto aB
	}
	bk = 0
aC:
	bq = ag
	br = ah
	an = E + bk<<2 + af<<3
	goto F
aB:
	bk = bi
	goto aC
G:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cl - bs
	bt = ae | bs
	goto H
at:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cr != 0 {
		goto aD
	}
aE:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if by != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto au
aD:
	ap = 32
	bw = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = cs + ap
	ct = *(*int32)(unsafe.Add(a, uint32(aq-24)))
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	bx = bw + 1
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bx) < uint32(cw) {
		ap = ap + 40
		bw = bx
		goto aH
	}
	goto aE
aF:
	F = by
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	m.StepsLeft = b - 1
	cy = Fn3870(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		F = bz
		goto aI
	}
	goto aG
av:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto ay
J:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn6998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ba, c, C, i, y, Y, bb, bc, bd, Z, be, aa, ab, bf, ac, D int32
	var bg, ad, p, ae, bh, bi, E, af, bj, h, ag, r, bk, bl, ah, bm int32
	var bn, bo, bp, k, ai, z, bq, br, aj, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, t, ak, al, am, F, bB, an, bC, u, bD, bE, bF, bG, bH int32
	var bI, b, A, bJ, j, d, bK, ao, bL, ap, g, bM, bN, aq, ar, bO int32
	var v, as, at, au, G, av, bP, bQ, aw, ax, bR, H, ay, B, az, aA int32
	var I, J, aB, aC, bS, aD, aE, aF, aG, aH, K, aI, L, N, aJ, aK int32
	var aL, aM, bT, aN, aO, aP, O, aQ, w, x, P, aR, bU, bV, aS, bW int32
	var bX, Q, R, aT, bY, S, bZ, T, aU, U, b0, V, aV, aW, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, W, b9, f, ca, cb, cc, cd, ce, cf, cg int32
	var ch, aX, aY, aZ, l, n, a0, q, o, ci, cj, ck, a1, a2, cl, cm int32
	var cn, co, a3, cp, cq, s int32
	var X, a4, a5, a6, a7, a8, cr, a9 int64
	ba = m.G0
	c = ba - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i&1 != 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if base.B2i32(uint32(ac) < 25493792)|base.B2i32(25494656 <= uint32(ac)) != 0 {
		b = i
		A = ab
		goto k
	}
	if i&6 != 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad&64 != 0 {
		goto w
	}
	p = bg
x:
	ae = ad & 1024
	if ae != 0 {
		goto y
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	E = bi
z:
	if uint32((E-48)&65535) < 10 {
		goto j
	}
	af = E & 65535
	switch af - 73 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto l
	default:
	}
	if af == 45 {
		goto j
	}
l:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj != 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	b = bG
	A = bI
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bJ & 15
	if j == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bK&64 != 0 {
		goto B
	}
C:
	aW = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b1 == b {
		l = aW
		n = d
		goto a
	}
	if j == 1 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 == b {
		a0 = d
		goto m
	}
	if uint32(j) < 3 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b3 == b {
		aZ = d
		goto n
	}
	if j == 3 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b == b4 {
		goto D
	}
	if uint32(j) < 5 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b5 == b {
		aY = d
		goto o
	}
	if j == 5 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b == b6 {
		goto E
	}
	if uint32(j) < 7 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b7 == b {
		aX = d
		goto p
	}
	if j == 7 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if b8 != b {
		goto b
	}
	q = 7
	o = d
e:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ci&8 != 0 {
		goto F
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o+q<<2)+44))
	a1 = ck
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = a1
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(a2)
	s = a2
f:
	m.G0 = c + 32
	m.StepsLeft = e
	return s
c:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if a3 != 0 {
		goto H
	}
q:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(cq)
	s = 1
	goto f
m:
	q = 1
	o = a0
	goto e
a:
	q = l
	o = n
	goto e
n:
	l = 2
	n = aZ
	goto a
o:
	l = 4
	n = aY
	goto a
p:
	l = 6
	n = aX
	goto a
I:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
u:
	y = int32(uint32(i) >> 1)
	Y = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y-12)))
	if uint32(bb) <= uint32(y) {
		goto J
	}
	X = *(*int64)(unsafe.Add(a, uint32(Y+y<<3)))
	bc = base.B2i32(X&-4294967296 == -506806140928)
	if bc&base.B2i32(base.I32_wrap_i64(X) != 1) != 0 {
		goto I
	}
	if X&-4294967296 != -506806140928 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = y
		bd = 3
		*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bd)
		s = 1
		goto f
	}
J:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		b = i
		A = Z
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(y)
	goto g
v:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(c))) = a4
	goto g
j:
	if ae != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + D<<1
	m.StepsLeft = e - 1
	Fn6193(m, c, c+16)
	a = m.M
	e = m.StepsLeft
	goto g
w:
	p = i + 8
	goto x
y:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = bh
	goto z
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D + p
	m.StepsLeft = e - 1
	Fn6195(m, c, c+24)
	a = m.M
	e = m.StepsLeft
	goto g
A:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if ag != 0 {
		u = ag
		goto h
	}
	r = 0
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk-16))))
	if bl&8 != 0 {
		k = r
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if a7&-4294967296 == -515396075520 {
		k = r
		goto d
	}
	ah = base.I32_wrap_i64(a7)
	if ah == 0 {
		k = r
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(ah+40)))
	if base.B2i32(a8&8 == 0) == 0 {
		goto L
	}
	if a8&16 == 0 {
		k = r
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if bm != 0 {
		k = r
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if bn != 0 {
		k = r
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if bo != 0 {
		k = 1
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	k = base.B2i32(bp != 0)
d:
	ai = k
M:
	if ai != 0 {
		goto N
	}
	z = 0
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq-16))))
	if br&8 == z {
		u = z
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 25489056 {
		u = z
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if bv == 0 {
		u = z
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)+8))))
	by = *(*int32)(unsafe.Add(a, uint32(h+32)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto O
	}
	ak = 25494368
	if uint32(t) < uint32(ak) {
		goto P
	}
	al = ak
Q:
	if uint32(t) < 25494080 {
		goto R
	}
	am = al
S:
	F = base.I32_div_s(t-am, int32(24))
	if base.B2i32(14 < uint32(F))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(F)%32))&1 == 0) != 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[44])))
	an = bB
U:
	bC = base.I32_div_u_s(bx-by, an)
	u = bC
h:
	if !(uint64(base.I64_extend_i32_u(u)) <= uint64(a6)) {
		*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(a6)
		bD = 4
		*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bD)
		s = 1
		goto f
	}
N:
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(bE)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bF)
	s = 1
	goto f
L:
	ai = 1
	goto M
T:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
O:
	an = 1
	goto U
P:
	al = 25494080
	goto Q
R:
	am = 25493792
	goto S
B:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ao == 0 {
		goto V
	}
	g = ao
W:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != bM {
		goto X
	}
	aq = g
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		Q = ar
		goto r
	}
	goto c
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= bY {
		goto Z
	}
aa:
	goto C
V:
	m.StepsLeft = e - 1
	bL = Fn5470(m, d, l0)
	a = m.M
	e = m.StepsLeft
	if bL == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ap == 0 {
		goto s
	}
	g = ap
	goto W
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto c
r:
	R = Q & -8
	if R == 0 {
		goto c
	}
	aT = Q & 7
	if base.B2i32(R == d)&base.B2i32(uint32(j) <= uint32(aT)) != 0 {
		goto c
	}
	q = aT
	o = R
	goto e
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bO == 0 {
		goto ad
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	at = 32 - as
	if v != 0 {
		goto ae
	}
	au = 0
af:
	G = v + au<<2
	av = b & 7
	if av != 0 {
		goto ag
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = 192
	if bQ&aw == aw {
		goto ah
	}
	ax = 20
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(b+ax)))
	H = bR
t:
	ay = H * -1640531527
	if uint32(ay) <= 1 {
		goto aj
	}
	B = ay & -2
ak:
	az = int32(uint32(B) >> (uint(as) % 32))
	aA = az << 2
	I = G + aA
	J = aA + v
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if aB == 0 {
		w = I
		x = J
		goto i
	}
	if B == aB&-2 {
		goto al
	}
am:
	aD = -1
	aE = int32(int64(aD<<(uint(at)%32)) ^ int64(aD))
	aF = aE & (az + 1)
	aG = aF << 2
	aH = G + aG
	K = aG + v
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI == 0 {
		w = aH
		x = K
		goto i
	}
	L = 2
	N = aH
	aJ = aI
	aK = K
	aL = aF
an:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if B == aJ&-2 {
		goto ao
	}
ap:
	aN = (L + aL) & aE
	aO = aN << 2
	aP = G + aO
	O = aO + v
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ != 0 {
		L = L + 1
		N = aP
		aJ = aQ
		aK = O
		aL = aN
		goto an
	}
	w = aP
	x = O
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = w
aq:
	cr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	P = base.I32_wrap_i64(a9)
	if P == 0 {
		goto ab
	}
	aR = base.I32_wrap_i64(int64(uint64(a9) >> 32))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 2 <= uint32(bU) {
		goto ar
	}
	aS = 0
as:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	bW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(bW) < 2 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bX
	goto r
X:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bN != b {
		goto ac
	}
	aq = g + 8
	goto Y
ad:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto aq
ae:
	au = int32(1) << (uint(at) % 32)
	goto af
ag:
	if av != 4 {
		H = b * -1640531527
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
	H = bP
	goto t
ah:
	ax = 28
	goto ai
aj:
	B = -2
	goto ak
al:
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	bS = *(*int32)(unsafe.Add(a, uint32(aC&-8+aC&7<<2)+4))
	if bS == b {
		w = I
		x = J
		goto i
	}
	goto am
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM&-8+aM&7<<2)+4))
	if bT == b {
		w = N
		x = aK
		goto i
	}
	goto ap
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	aS = bV
	goto as
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	S = l0 + 1104
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if S == bZ {
		goto at
	}
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	U = l0 + 1128
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if U == b0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aa
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = T + 3936
	aU = *(*int32)(unsafe.Add(a, uint32(T)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3940)) = S
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = V + 3816
	aV = *(*int32)(unsafe.Add(a, uint32(V)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+3820)) = U
	goto aw
b:
	W = d
ax:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if b9&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(W)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ca == b {
		l = aW
		n = f
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cb == b {
		a0 = f
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cc == b {
		aZ = f
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b == cd {
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ce == b {
		aY = f
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if b == cf {
		goto az
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cg == b {
		aX = f
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ch != b {
		W = f
		goto ax
	}
	l = 7
	n = f
	goto a
D:
	q = 3
	o = d
	goto e
E:
	q = 5
	o = d
	goto e
ay:
	l = 3
	n = f
	goto a
az:
	l = 5
	n = f
	goto a
F:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(o+q<<1)+36)))
	a1 = cj
	goto G
H:
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if cp != 0 {
		s = 0
		goto f
	}
	goto q
	goto q
}
func Fn7095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ag, c, u, v, ah, D, ai, aj, ak, al, am, an, d, e, E int32
	var ao, F, ap, aq, ar, as, at, au, f, g, G, av, H, aw, ax, ay int32
	var az, aA, aB, h, i, I, aC, J, aD, aE, aF, aG, aH, aI, j, k int32
	var K, aJ, L, aK, aL, aM, aN, aO, aP, l, n, N, aQ, O, aR, aS int32
	var aT, aU, aV, aW, o, p, P, aX, Q, aY, aZ, a0, a1, a2, a3, q int32
	var r, R, a4, S, a5, a6, a7, a8, a9, ba, s, t, T, bb, U, bc int32
	var bd, be, bf, bg, bh, w, x, V, bi, W, bj, bk, bl, bm, bn, X int32
	var bo, Y, bp, y, Z, z, bq, aa, br, bs, bt, bu, bv, A, B, ab int32
	var bw, ac, bx, by int32
	var ad, ae, af float64
	C = 0
	ad = float64(0)
	ag = m.G0
	c = ag - 192
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if base.B2i32(u == C)|base.B2i32(v == C) != 0 {
		d = u
		e = v
	} else {
		ah = *(*int32)(unsafe.Add(a, _consts[48]))
		if ah == 0 {
			d = u
			e = v
		} else {
			D = *(*int32)(unsafe.Add(a, _consts[49]))
			if D == 0 {
				d = u
				e = v
			} else {
				ai = *(*int32)(unsafe.Add(a, _consts[50]))
				aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
				if aj < 3 {
					d = u
					e = v
				} else {
					ak = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(c)+176)) = ak
					al = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, al, D, 3, 8529926, c+176)
					a = m.M
					b = m.StepsLeft
					am = *(*int32)(unsafe.Add(a, _consts[47]))
					an = *(*int32)(unsafe.Add(a, _consts[46]))
					d = an
					e = am
				}
			}
		}
	}
	E = 0
	if base.B2i32(d == E)|base.B2i32(e == E) != 0 {
		f = d
		g = e
	} else {
		ao = *(*int32)(unsafe.Add(a, _consts[48]))
		if ao == 0 {
			f = d
			g = e
		} else {
			F = *(*int32)(unsafe.Add(a, _consts[49]))
			if F == 0 {
				f = d
				g = e
			} else {
				ap = *(*int32)(unsafe.Add(a, _consts[50]))
				aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
				if aq < 3 {
					f = d
					g = e
				} else {
					ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+160)) = ar
					as = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, as, F, 3, 8529954, c+160)
					a = m.M
					b = m.StepsLeft
					at = *(*int32)(unsafe.Add(a, _consts[47]))
					au = *(*int32)(unsafe.Add(a, _consts[46]))
					f = au
					g = at
				}
			}
		}
	}
	G = 0
	if base.B2i32(f == G)|base.B2i32(g == G) != 0 {
		h = f
		i = g
	} else {
		av = *(*int32)(unsafe.Add(a, _consts[48]))
		if av == 0 {
			h = f
			i = g
		} else {
			H = *(*int32)(unsafe.Add(a, _consts[49]))
			if H == 0 {
				h = f
				i = g
			} else {
				aw = *(*int32)(unsafe.Add(a, _consts[50]))
				ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
				if ax < 3 {
					h = f
					i = g
				} else {
					ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					*(*int32)(unsafe.Add(a, uint32(c)+144)) = ay
					az = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, az, H, 3, 8529097, c+144)
					a = m.M
					b = m.StepsLeft
					aA = *(*int32)(unsafe.Add(a, _consts[47]))
					aB = *(*int32)(unsafe.Add(a, _consts[46]))
					h = aB
					i = aA
				}
			}
		}
	}
	I = 0
	if base.B2i32(h == I)|base.B2i32(i == I) != 0 {
		j = h
		k = i
	} else {
		aC = *(*int32)(unsafe.Add(a, _consts[48]))
		if aC == 0 {
			j = h
			k = i
		} else {
			J = *(*int32)(unsafe.Add(a, _consts[49]))
			if J == 0 {
				j = h
				k = i
			} else {
				aD = *(*int32)(unsafe.Add(a, _consts[50]))
				aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
				if aE < 3 {
					j = h
					k = i
				} else {
					aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					*(*int32)(unsafe.Add(a, uint32(c)+128)) = aF
					aG = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, aG, J, 3, 8529127, c+128)
					a = m.M
					b = m.StepsLeft
					aH = *(*int32)(unsafe.Add(a, _consts[47]))
					aI = *(*int32)(unsafe.Add(a, _consts[46]))
					j = aI
					k = aH
				}
			}
		}
	}
	K = 0
	if base.B2i32(j == K)|base.B2i32(k == K) != 0 {
		l = j
		n = k
	} else {
		aJ = *(*int32)(unsafe.Add(a, _consts[48]))
		if aJ == 0 {
			l = j
			n = k
		} else {
			L = *(*int32)(unsafe.Add(a, _consts[49]))
			if L == 0 {
				l = j
				n = k
			} else {
				aK = *(*int32)(unsafe.Add(a, _consts[50]))
				aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
				if aL < 3 {
					l = j
					n = k
				} else {
					aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					*(*int32)(unsafe.Add(a, uint32(c)+112)) = aM
					aN = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, aN, L, 3, 8529159, c+112)
					a = m.M
					b = m.StepsLeft
					aO = *(*int32)(unsafe.Add(a, _consts[47]))
					aP = *(*int32)(unsafe.Add(a, _consts[46]))
					l = aP
					n = aO
				}
			}
		}
	}
	N = 0
	if base.B2i32(l == N)|base.B2i32(n == N) != 0 {
		o = l
		p = n
	} else {
		aQ = *(*int32)(unsafe.Add(a, _consts[48]))
		if aQ == 0 {
			o = l
			p = n
		} else {
			O = *(*int32)(unsafe.Add(a, _consts[49]))
			if O == 0 {
				o = l
				p = n
			} else {
				aR = *(*int32)(unsafe.Add(a, _consts[50]))
				aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
				if aS < 3 {
					o = l
					p = n
				} else {
					aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
					*(*int32)(unsafe.Add(a, uint32(c)+96)) = aT
					aU = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, aU, O, 3, 8529198, c+96)
					a = m.M
					b = m.StepsLeft
					aV = *(*int32)(unsafe.Add(a, _consts[47]))
					aW = *(*int32)(unsafe.Add(a, _consts[46]))
					o = aW
					p = aV
				}
			}
		}
	}
	P = 0
	if base.B2i32(o == P)|base.B2i32(p == P) != 0 {
		q = o
		r = p
	} else {
		aX = *(*int32)(unsafe.Add(a, _consts[48]))
		if aX == 0 {
			q = o
			r = p
		} else {
			Q = *(*int32)(unsafe.Add(a, _consts[49]))
			if Q == 0 {
				q = o
				r = p
			} else {
				aY = *(*int32)(unsafe.Add(a, _consts[50]))
				aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
				if aZ < 3 {
					q = o
					r = p
				} else {
					a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
					*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
					a1 = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, a1, Q, 3, 8424666, c+80)
					a = m.M
					b = m.StepsLeft
					a2 = *(*int32)(unsafe.Add(a, _consts[47]))
					a3 = *(*int32)(unsafe.Add(a, _consts[46]))
					q = a3
					r = a2
				}
			}
		}
	}
	R = 0
	if base.B2i32(q == R)|base.B2i32(r == R) != 0 {
		s = q
		t = r
	} else {
		a4 = *(*int32)(unsafe.Add(a, _consts[48]))
		if a4 == 0 {
			s = q
			t = r
		} else {
			S = *(*int32)(unsafe.Add(a, _consts[49]))
			if S == 0 {
				s = q
				t = r
			} else {
				a5 = *(*int32)(unsafe.Add(a, _consts[50]))
				a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
				if a6 < 3 {
					s = q
					t = r
				} else {
					a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
					*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
					a8 = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, a8, S, 3, 8497436, c - -64)
					a = m.M
					b = m.StepsLeft
					a9 = *(*int32)(unsafe.Add(a, _consts[47]))
					ba = *(*int32)(unsafe.Add(a, _consts[46]))
					s = ba
					t = a9
				}
			}
		}
	}
	T = 0
	if base.B2i32(s == T)|base.B2i32(t == T) != 0 {
		w = s
		x = t
	} else {
		bb = *(*int32)(unsafe.Add(a, _consts[48]))
		if bb == 0 {
			w = s
			x = t
		} else {
			U = *(*int32)(unsafe.Add(a, _consts[49]))
			if U == 0 {
				w = s
				x = t
			} else {
				bc = *(*int32)(unsafe.Add(a, _consts[50]))
				bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
				if bd < 3 {
					w = s
					x = t
				} else {
					be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					*(*int32)(unsafe.Add(a, uint32(c)+48)) = be
					bf = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, bf, U, 3, 8517719, c+48)
					a = m.M
					b = m.StepsLeft
					bg = *(*int32)(unsafe.Add(a, _consts[47]))
					bh = *(*int32)(unsafe.Add(a, _consts[46]))
					w = bh
					x = bg
				}
			}
		}
	}
	V = 0
	if base.B2i32(w == V)|base.B2i32(x == V) != 0 {
	} else {
		bi = *(*int32)(unsafe.Add(a, _consts[48]))
		if bi == 0 {
		} else {
			W = *(*int32)(unsafe.Add(a, _consts[49]))
			if W == 0 {
			} else {
				bj = *(*int32)(unsafe.Add(a, _consts[50]))
				bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
				if bk < 3 {
				} else {
					bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
					m.StepsLeft = b - 1
					Fn2034(m, 25936688, W, 3, 8517673, c+32)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = bm + bn
	if X != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		ae = base.F64_mul(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(X), base.F32_convert_i32_u(bo))), float64(100))
	} else {
		ae = ad
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		af = base.F64_mul(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Y), base.F32_convert_i32_u(bp))), float64(100))
	} else {
		af = ad
	}
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	Z = 0
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if base.B2i32(y == Z)|base.B2i32(z == Z) != 0 {
		A = z
		B = y
	} else {
		bq = *(*int32)(unsafe.Add(a, _consts[48]))
		if bq == 0 {
			A = z
			B = y
		} else {
			aa = *(*int32)(unsafe.Add(a, _consts[49]))
			if aa == 0 {
				A = z
				B = y
			} else {
				br = *(*int32)(unsafe.Add(a, _consts[50]))
				bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)))))
				if bs < 3 {
					A = z
					B = y
				} else {
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = ae
					bt = 25936688
					m.StepsLeft = b - 1
					Fn2034(m, bt, aa, 3, 8494863, c+16)
					a = m.M
					b = m.StepsLeft
					bu = *(*int32)(unsafe.Add(a, _consts[47]))
					bv = *(*int32)(unsafe.Add(a, _consts[46]))
					A = bu
					B = bv
				}
			}
		}
	}
	ab = 0
	if base.B2i32(B == ab)|base.B2i32(A == ab) != 0 {
	} else {
		bw = *(*int32)(unsafe.Add(a, _consts[48]))
		if bw == 0 {
		} else {
			ac = *(*int32)(unsafe.Add(a, _consts[49]))
			if ac == 0 {
			} else {
				bx = *(*int32)(unsafe.Add(a, _consts[50]))
				by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
				if by < 3 {
				} else {
					*(*float64)(unsafe.Add(a, uint32(c))) = af
					m.StepsLeft = b - 1
					Fn2034(m, 25936688, ac, 3, 8527748, c)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	m.G0 = c + 192
	m.StepsLeft = b
	return
}
func Fn7121(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, bq, e, br, aN, aO, aP, ac, o, aQ, bs, ad, B, bt, ae, C int32
	var h, aR, af, bu, bv, ag, ah, bw, bx, aS, by, d, D, bz, p, bA int32
	var aT, E, bB, ai, F, q, r, s, bC, bD, aj, ak, G, H, bE, al int32
	var I, t, am, an, bF, bG, ao, ap, aU, bH, bI, aV, bJ, u, aq, bK int32
	var aW, bL, ar, aX, aY, bM, bN, aZ, bO, bP, v, w, J, bQ, bR, bS int32
	var bT, bU, bV, a0, K, bW, as, L, x, g, N, bX, bY, at, au, bZ int32
	var b0, O, av, f, b1, P, b2, aw, Q, c, R, b3, ax, ay, a1, b4 int32
	var b5, y, i, z, b6, A, a2, a3, S, a4, T, az, a5, a6, aA, b7 int32
	var a7, a8, a9, ba, U, aB, aC, b8, bb, bc, bd, be, b9, V, ca, cb int32
	var j, k, bf, bg, bh, bi, cc, cd, ce, cf, cg, ch, aD, l, bj, bk int32
	var ci, aE, cj, ck, cl, aF, W, cm, aG, X, n, bl, aH, cn, co, aI int32
	var aJ, cp, cq, bm, cr, bn, bo, aK, aL, bp, cs, ct, Y, cu, cv, Z int32
	var cw, cx, aa, cy, cz, ab, cA int32
	_, _, _, _, _, _, _ = bA, bH, bJ, bV, bZ, b0, b3
	aM = 0
	bq = m.G0
	e = bq - 32
	m.G0 = e
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if br != 1 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aN == 0 {
		goto d
	}
	aO = 4
	aP = aN<<2 - aO
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(aP+ac)))
	if ac != 0 {
		goto k
	}
	aQ = aO
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aP >> 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+292))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	if B != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8592768
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cz = m.G0
	ab = cz - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	m.StepsLeft = b - 1
	cA = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = cA
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cx = m.G0
	aa = cx - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	m.StepsLeft = b - 1
	cy = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = cy
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cv = m.G0
	Z = cv - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	m.StepsLeft = b - 1
	cw = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = cw
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ct = m.G0
	Y = ct - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Y))) = h
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(by)+4))
	D = e + 8
	bz = 0
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if p != 0 {
		goto s
	}
	aV = 0
t:
	u = aV
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if l1 != 0 {
		goto v
	}
	if u != 0 {
		v = u
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ + 4
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4
	goto a
k:
	aQ = ac
	goto l
x:
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bx + h
	goto a
m:
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	ae = B
	C = aM
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(ae-C)>>1) + C
	if uint32(B) <= uint32(h) {
		goto r
	}
	aR = bt + h<<3
	af = *(*int32)(unsafe.Add(a, uint32(aR)))
	bu = base.B2i32(uint32(o) < uint32(af))
	if bu == 0 {
		goto z
	}
A:
	if uint32(o) < uint32(af) {
		goto B
	}
	ag = ae
C:
	if uint32(o) < uint32(af) {
		goto D
	}
	ah = h + 1
E:
	if ag != ah {
		ae = ag
		C = ah
		goto y
	}
	goto n
z:
	bv = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if uint32(o) < uint32(bv) {
		goto x
	}
	goto A
B:
	ag = h
	goto C
D:
	ah = C
	goto E
f:
	bJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(int32(1))))
	u = 0
	goto u
F:
	m.StepsLeft = b - 1
	Fn10874(m, t, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn10874(m, q, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(int32(1))))
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+52))))
	E = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if E != 0 {
		goto H
	}
I:
	if D != 0 {
		goto J
	}
	goto f
K:
	if D != 0 {
		goto L
	}
M:
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(int32(1))))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = bI
	goto t
H:
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	ai = E
	F = bz
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(ai-F)>>1) + F
	if uint32(E) <= uint32(q) {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(bB+q<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = base.B2i32(uint32(d) < uint32(s))
	if bC == 0 {
		goto O
	}
P:
	if uint32(d) < uint32(s) {
		goto Q
	}
	aj = ai
R:
	if uint32(d) < uint32(s) {
		goto S
	}
	ak = q + 1
T:
	if aj != ak {
		ai = aj
		F = ak
		goto N
	}
	goto I
O:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(d) < uint32(s+bD) {
		goto K
	}
	goto P
Q:
	aj = q
	goto R
S:
	ak = F
	goto T
J:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
L:
	G = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if G != 0 {
		goto U
	}
V:
	aU = 0
W:
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	goto M
U:
	H = d - s
	bE = *(*int32)(unsafe.Add(a, uint32(r)+72))
	al = G
	I = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(al-I)>>1) + I
	if uint32(G) <= uint32(t) {
		goto F
	}
	am = bE + t*28
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	bF = base.B2i32(uint32(H) < uint32(an))
	if bF == 0 {
		goto Y
	}
Z:
	if uint32(H) < uint32(an) {
		goto aa
	}
	ao = al
ab:
	if uint32(H) < uint32(an) {
		goto ac
	}
	ap = t + 1
ad:
	if ao != ap {
		al = ao
		I = ap
		goto X
	}
	goto V
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(H) < uint32(bG) {
		aU = am
		goto W
	}
	goto Z
aa:
	ao = t
	goto ab
ac:
	ap = I
	goto ad
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+24)))
	switch bR - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	bV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+276))))
	K = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if K != 0 {
		goto ag
	}
ah:
	bZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
g:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b5
	aK = a1
	aL = 4
h:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK
	if l1 == bp {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cs)+36)) = w | 1
	goto a
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+192)))
	if bK != 0 {
		goto ai
	}
	ar = u
aj:
	if ar != 0 {
		v = ar
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX + 4
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bN)+36)) = aY
	goto w
ai:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = aW
	*(*uint8)(unsafe.Add(a, uint32(aq)+192)) = uint8(aW)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = bL
	goto aj
af:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w + 4
	if l1 == 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bU)+36)) = J
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w + 4
	if l1 == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bS)+36)) = 0
	goto a
ak:
	y = e + 12
	i = 0
	z = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if b6 == i {
		j = z
		k = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a2 = -2
	a3 = c * -1640531527
	if uint32(a3) <= 1 {
		goto al
	}
	S = a3 & a2
am:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	T = int32(uint32(S) >> (uint(a4) % 32))
	az = *(*int32)(unsafe.Add(a, uint32(A+T<<2)))
	if az == 0 {
		j = z
		k = i
		goto b
	}
	a5 = 32 - a4
	if A != 0 {
		goto an
	}
	a6 = 0
ao:
	aA = A + a6<<2
	if S == az&-2 {
		goto ap
	}
aq:
	a7 = -1
	a8 = int32(int64(a7<<(uint(a5)%32)) ^ int64(a7))
	a9 = a8 & (T + 1)
	ba = *(*int32)(unsafe.Add(a, uint32(A+a9<<2)))
	if ba == 0 {
		j = z
		k = i
		goto b
	}
	U = a9
	aB = ba
	aC = 2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == aB&-2 {
		goto as
	}
at:
	bb = (U + aC) & a8
	bc = *(*int32)(unsafe.Add(a, uint32(A+bb<<2)))
	if bc != 0 {
		U = bb
		aB = bc
		aC = aC + 1
		goto ar
	}
	j = z
	k = i
b:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(bf) <= uint32(c) {
		aD = bf
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bg) <= uint32(c) {
		aD = bg
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(bh) <= uint32(c) {
		aD = bh
		goto c
	}
	bi = c << 2
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bi+cc)))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(bi+ce)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+c))))
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(ch)
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	bk = 0
	if base.B2i32(12 < uint32(bj))|base.B2i32(int32(1)<<(uint(bj)%32)&4246 == bk) == bk {
		goto au
	}
av:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(cl+292)))
	W = *(*int32)(unsafe.Add(a, uint32(aF)+100))
	if W != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8592768
	base.Wasm_trap_unreachable()
	for {
	}
az:
	b0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
	O = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if O == 0 {
		goto g
	}
	av = g + 84
	f = g + 104
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = d - b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+128))
	aw = O
	Q = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(uint32(aw-Q)>>1) + Q
	if uint32(O) <= uint32(c) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(b2+c<<2)))
	if P == R {
		goto ak
	}
	b3 = base.B2i32(uint32(P) < uint32(R))
	if uint32(P) < uint32(R) {
		goto aB
	}
	ax = aw
aC:
	if uint32(P) < uint32(R) {
		goto aD
	}
	ay = c + 1
aE:
	if ax != ay {
		aw = ax
		Q = ay
		goto aA
	}
	goto g
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(a0)))
	as = K
	L = aM
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(as-L)>>1) + L
	if uint32(K) <= uint32(x) {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(bW+x<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bX = base.B2i32(uint32(d) < uint32(N))
	if bX == 0 {
		goto aG
	}
aH:
	if uint32(d) < uint32(N) {
		goto aI
	}
	at = as
aJ:
	if uint32(d) < uint32(N) {
		goto aK
	}
	au = x + 1
aL:
	if at != au {
		as = at
		L = au
		goto aF
	}
	goto ah
aG:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(d) < uint32(N+bY) {
		goto az
	}
	goto aH
aI:
	at = x
	goto aJ
aK:
	au = L
	goto aL
aB:
	ax = c
	goto aC
aD:
	ay = Q
	goto aE
c:
	m.StepsLeft = b - 1
	Fn10874(m, c, aD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
al:
	S = a2
	goto am
an:
	a6 = int32(1) << (uint(a5) % 32)
	goto ao
i:
	if uint32(be) < 2 {
		j = z
		k = i
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+12)))
	if b9 == 1 {
		goto aO
	}
	V = *(*int32)(unsafe.Add(a, uint32(aA+bd<<3)+4))
	if V == -1 {
		goto aN
	}
	ca = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if uint32(ca) <= uint32(V) {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	j = V
	k = cb + V*28
	goto b
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA+T<<3)))
	if b7 == c {
		bd = T
		be = az
		goto i
	}
	goto aq
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(aA+U<<3)))
	if b8 == c {
		bd = U
		be = aB
		goto i
	}
	goto at
au:
	ci = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ci
	goto av
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bm
	if aE == 0 {
		goto aP
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bn != 0 {
		goto aQ
	}
	bo = 4
aR:
	aK = cr
	aL = bo
	goto h
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	bm = ck
	goto j
aS:
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	bm = cq + n
	goto j
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(aF)+96))
	aG = W
	X = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(uint32(aG-X)>>1) + X
	if uint32(W) <= uint32(n) {
		goto o
	}
	bl = cm + n<<3
	aH = *(*int32)(unsafe.Add(a, uint32(bl)))
	cn = base.B2i32(uint32(l) < uint32(aH))
	if cn == 0 {
		goto aU
	}
aV:
	if uint32(l) < uint32(aH) {
		goto aW
	}
	aI = aG
aX:
	if uint32(l) < uint32(aH) {
		goto aY
	}
	aJ = n + 1
aZ:
	if aI != aJ {
		aG = aI
		X = aJ
		goto aT
	}
	goto ay
aU:
	co = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if uint32(l) < uint32(co) {
		goto aS
	}
	goto aV
aW:
	aI = n
	goto aX
aY:
	aJ = X
	goto aZ
aP:
	aK = 0
	aL = 4
	goto h
aQ:
	bo = bn
	goto aR
}
func Fn7192(m *base.Module, l0 int32, l1 int32) {
	var c2 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c3, D, f, aZ, c4, a0, a1, c5, c6, c7, c8, c9, da, E, aa, db int32
	var dc, a2, dd, a3, de, df, dg, dh, j, di, F, ab, a4, dj, l, i int32
	var G, a5, ac, dk, dl, dm, dn, do, dp, dq, dr, ds, a6, ad, a7, q int32
	var dt, du, a8, dv, ae, dw, a9, ba, dx, dy, dz, dA, dB, bb, dC, bc int32
	var dD, dE, dF, bd, be, af, k, dG, H, ag, I, dH, r, s, dI, J int32
	var t, bf, ah, u, dJ, dK, dL, dM, bg, dN, bh, dO, dP, dQ, K, v int32
	var dR, dS, c, bi, dT, n, g, dU, w, bj, ai, bk, L, bl, bm, bn int32
	var bo, aj, bp, bq, br, dV, bs, bt, bu, bv, bw, ak, al, am, bx, dW int32
	var by, bz, bA, an, ao, bB, dX, dY, bC, bD, dZ, d0, N, d1, d, bE int32
	var d2, x, bF, ap, bG, O, bH, bI, bJ, bK, aq, bL, bM, bN, d3, bO int32
	var bP, bQ, bR, bS, ar, as, at, bT, d4, bU, bV, bW, au, av, bX, d5 int32
	var d6, bY, bZ, d7, d8, P, d9, aw, Q, b0, ea, b1, b2, R, eb, b3 int32
	var b4, b5, b6, ax, ay, az, b7, aA, ec, aB, S, ed, aC, aD, ee, b8 int32
	var b9, ef, eg, ca, eh, ei, cb, ej, ek, el, em, aE, en, eo, cc, ep int32
	var eq, cd, ce, er, es, cf, et, eu, cg, ev, ew, ex, ey, aF, ez, eA int32
	var ch, eB, ci, cj, ck, cl, aG, eC, cm, eD, T, eE, y, aH, cn, o int32
	var e, co, U, V, eF, aI, eG, eH, eI, eJ, eK, eL, eM, eN, eO, cp int32
	var z, W, X, A, eP, eQ, cq, eR, aJ, cr, cs, aK, ct, aL, p, cu int32
	var eS, cv, eT, cw, cx, eU, aM, aN, cy, aO, aP, cz, eV, eW, cA, eX int32
	var aQ, aR, cB, eY, eZ, cC, B, cD, e0, e1, h, e2, C, cE, aS, cF int32
	var Y, cG, cH, cI, cJ, aT, cK, cL, cM, e3, cN, cO, cP, cQ, cR, aU int32
	var aV, aW, cS, e4, cT, cU, cV, aX, aY, cW, e5, e6, cX, cY, e7, e8 int32
	var Z, e9, fa, cZ, fb, c0, fc, fd, fe int32
	var c1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c8, c9, dg, dh, dA, dB, dE, dF, dM, dP, dQ, d1, d9, ed, en, ep
	_, _, _, _, _ = ez, eB, e9, fd, fe
	c3 = m.G0
	D = c3 - 16
	m.G0 = D
	f = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if f != 0 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if j != 0 {
		goto x
	}
y:
	bd = l1 + 16
	c1 = *(*int64)(unsafe.Add(a, uint32(bd)))
	if c1&-4294967296 == -523986010112 {
		goto f
	}
	be = base.I32_wrap_i64(c1)
	af = *(*int32)(unsafe.Add(a, uint32(be)+136))
	if af != 0 {
		goto z
	}
	c = be
A:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = m.G0
	n = dT - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	g = bi + 856
	dU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dU == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = -2
	ai = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bk = ai * -480352335
	if uint32(bk) <= 1 {
		goto B
	}
	L = bk & bj
C:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bm = int32(uint32(L) >> (uint(bl) % 32))
	bn = bm << 2
	bo = w + bn
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aj == 0 {
		goto b
	}
	bp = 32 - bl
	if w != 0 {
		goto D
	}
	bq = 0
E:
	br = w + bq<<2
	if L == aj&-2 {
		goto F
	}
G:
	bs = -1
	bt = int32(int64(bs<<(uint(bp)%32)) ^ int64(bs))
	bu = bt & (bm + 1)
	bv = w + bu<<2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto b
	}
	ak = 2
	al = bw
	am = bu
	bx = bv
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == al&-2 {
		goto I
	}
J:
	by = (ak + am) & bt
	bz = w + by<<2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		ak = ak + 1
		al = bA
		am = by
		bx = bz
		goto H
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(bi+848)))
	m.StepsLeft = b - 1
	bE = Fn1044(m, d+24168)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto K
	}
	ee = m.G1
	b8 = 40
	*(*int32)(unsafe.Add(a, uint32(ee+b8))) = bE
	b9 = 8530256
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef+b8)))
	m.StepsLeft = b - 1
	ca = Fn927(m, eg)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, _consts[52]))
	if eh < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	ei = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cb = ei
M:
	ej = *(*int32)(unsafe.Add(a, _consts[53]))
	ek = *(*int32)(unsafe.Add(a, _consts[54]))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if el == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	em = Fn1018(m, b9)
	a = m.M
	b = m.StepsLeft
	aE = 25925896
	m.StepsLeft = b - 1
	en = Fn985(m, b9, em, 1, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aE)
	a = m.M
	b = m.StepsLeft
N:
	m.StepsLeft = b - 1
	eo = Fn1018(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = 25925896
	m.StepsLeft = b - 1
	ep = Fn985(m, ca, eo, 1, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = ek
	*(*int32)(unsafe.Add(a, _consts[53])) = ej
	if base.B2i32(cb == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aZ != 0 {
		goto Q
	}
R:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if da != 0 {
		goto k
	}
	E = f + 4
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa == E {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(db))) = aa
	dc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
k:
	a2 = l1 & -1048576
	dd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dd == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto w
Q:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	a0 = int32(12) << (uint(32-c4) % 32)
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+160)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if c7 == 5 {
		goto U
	}
V:
	c9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a1)+48)), base.Ui32(a0)))
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto R
U:
	c8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a1)+56)), base.Ui32(a0)))
	goto V
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if de == 5 {
		goto W
	}
X:
	dh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a3)+48)), base.Ui32(int32(56))))
	goto T
W:
	df = 56
	dg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a3)+56)), base.Ui32(df)))
	goto X
x:
	di = m.G0
	F = di - 16
	m.G0 = F
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a4 != 0 {
		goto Y
	}
	ae = ab
Z:
	switch ae {
	case 0, 4:
		goto aa
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = dw << 2
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx+160)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	if dz == 5 {
		goto ab
	}
ac:
	dB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ba)+48)), base.Ui32(a9)))
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
aa:
	m.G0 = F + 16
	bb = l1 & -1048576
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dC == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto y
Y:
	dj = m.G1
	l = ab
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto c
	}
	G = i & -1048576
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 == 0 {
		goto ag
	}
	q = a5
ah:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if dt != 1 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if du == l {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, F+12)
	a = m.M
	b = m.StepsLeft
c:
	a8 = l + 4
	if uint32(a8) < uint32(ab+a4<<2) {
		l = a8
		goto af
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = dv
	goto Z
ag:
	ac = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if dk == 0 {
		goto c
	}
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(dl)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		ad = i
		goto l
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if dm == 1 {
		goto aj
	}
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, dq, i, ds)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a6 == 0 {
		goto c
	}
	ad = a6
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if a7 == 0 {
		goto c
	}
	q = a7
	goto ah
aj:
	dn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(dj+172)))
	if do != dp {
		ad = i
		goto l
	}
	goto ak
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto c
ab:
	dA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ba)+56)), base.Ui32(a9)))
	goto ac
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dD == 5 {
		goto al
	}
am:
	dF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bc)+48)), base.Ui32(int32(16))))
	goto ae
al:
	dE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bc)+56)), base.Ui32(int32(16))))
	goto am
f:
	m.G0 = D + 16
	m.StepsLeft = b
	return
z:
	k = *(*int32)(unsafe.Add(a, uint32(af)+24))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if k != 0 {
		goto an
	}
	H = 0
ao:
	ag = k + H<<2
	I = ag + H<<3
	if k == 0 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(dH) {
		J = k
		t = ag
		goto g
	}
	r = H<<2 + k + 8
	s = k + 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(r) {
		J = s
		t = r
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(dI) < 2 {
		r = r + 8
		s = s + 4
		goto aq
	}
	J = s
	t = r
g:
	if t != I {
		goto ar
	}
as:
	dS = *(*int32)(unsafe.Add(a, uint32(bd)))
	c = dS
	goto A
an:
	H = int32(1) << (uint(32-dG) % 32)
	goto ao
ap:
	J = 0
	t = ag
	goto g
ar:
	bf = J
	ah = t
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	Fn2451(m, u, l0)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.StepsLeft = b - 1
	dM = m.T0[dL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	bg = dJ & -1048576
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dN == 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	K = bf + 4
	v = ah + 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(v) {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dR) < 2 {
		K = K + 4
		v = v + 8
		goto aw
	}
ax:
	if v != I {
		bf = K
		ah = v
		goto at
	}
	goto as
au:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dO == 5 {
		goto ay
	}
az:
	dQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bh)+48)), base.Ui32(int32(20))))
	goto av
ay:
	dP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bh)+56)), base.Ui32(int32(20))))
	goto az
B:
	L = bj
	goto C
D:
	bq = int32(1) << (uint(bp) % 32)
	goto E
m:
	if uint32(an) < 2 {
		goto b
	}
	if an&1 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = 1
	bD = dY - bC
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bD
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d0 != 0 {
		goto aC
	}
	N = 0
aD:
	if base.B2i32(uint32(N) < 5)|base.B2i32(uint32(int32(uint32(N)>>2)) < uint32(bD)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d1 = Fn1135(m, g, int32(uint32(N)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
F:
	dV = *(*int32)(unsafe.Add(a, uint32(bn+br)))
	if dV == ai {
		an = aj
		ao = bo
		goto m
	}
	goto G
I:
	dW = *(*int32)(unsafe.Add(a, uint32(br+am<<2)))
	if dW == ai {
		an = al
		ao = bx
		goto m
	}
	goto J
aA:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB
	dX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dX + bB
	goto aB
aC:
	N = bC << (uint(32-dZ) % 32)
	goto aD
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ci != 0 {
		goto aF
	}
aG:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cj != 0 {
		goto aH
	}
aI:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ck != 0 {
		goto aJ
	}
aK:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if cl != 0 {
		goto aL
	}
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cm = aG + eC*12
	eD = m.G0
	T = eD - 16
	m.G0 = T
	if uint32(aG) < uint32(cm) {
		goto aN
	}
aO:
	m.G0 = T + 16
	cs = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if cs != 12 {
		goto aP
	}
aQ:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ct != 0 {
		goto aR
	}
	aM = aK
aS:
	if aM != 4 {
		goto aT
	}
aU:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cy != 0 {
		goto aV
	}
	aQ = aN
aW:
	if aQ != 4 {
		goto aX
	}
aY:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aR == 0 {
		goto n
	}
	cB = 1
	eY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aR))), base.Ui32(cB)))
	if eY != cB {
		goto n
	}
	m.StepsLeft = b - 1
	eZ = Fn7094(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
n:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cC == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cC&-1048576)))
	if B == 0 {
		goto a
	}
	cD = c + 92
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cD
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if e0 != 1 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if cD == e1 {
		goto aZ
	}
	h = B + 128
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e2 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cE = -2
	aS = *(*int32)(unsafe.Add(a, uint32(D+12)))
	cF = aS * -480352335
	if uint32(cF) <= 1 {
		goto a0
	}
	Y = cF & cE
a1:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cH = int32(uint32(Y) >> (uint(cG) % 32))
	cI = cH << 2
	cJ = C + cI
	aT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if aT == 0 {
		goto a
	}
	cK = 32 - cG
	if C != 0 {
		goto a2
	}
	cL = 0
a3:
	cM = C + cL<<2
	if Y == aT&-2 {
		goto a4
	}
a5:
	cN = -1
	cO = int32(int64(cN<<(uint(cK)%32)) ^ int64(cN))
	cP = cO & (cH + 1)
	cQ = C + cP<<2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR == 0 {
		goto a
	}
	aU = 2
	aV = cR
	aW = cP
	cS = cQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aV&-2 {
		goto a7
	}
a8:
	cT = (aU + aW) & cO
	cU = C + cT<<2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cV != 0 {
		aU = aU + 1
		aV = cV
		aW = cT
		cS = cU
		goto a6
	}
a:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	cZ = l1 & -1048576
	fb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fb != 0 {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fc == 5 {
		goto a9
	}
ba:
	fe = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c0)+48)), base.Ui32(int32(192))))
	goto f
bb:
	eq = m.G1
	cd = 40
	*(*int32)(unsafe.Add(a, uint32(eq+cd))) = aD
	ce = 8530192
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er+cd)))
	m.StepsLeft = b - 1
	cf = Fn927(m, es)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, _consts[52]))
	if et < 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	eu = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cg = eu
bd:
	ev = *(*int32)(unsafe.Add(a, _consts[53]))
	ew = *(*int32)(unsafe.Add(a, _consts[54]))
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ex == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	ey = Fn1018(m, ce)
	a = m.M
	b = m.StepsLeft
	aF = 25925896
	m.StepsLeft = b - 1
	ez = Fn985(m, ce, ey, 1, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aF)
	a = m.M
	b = m.StepsLeft
be:
	m.StepsLeft = b - 1
	eA = Fn1018(m, cf)
	a = m.M
	b = m.StepsLeft
	ch = 25925896
	m.StepsLeft = b - 1
	eB = Fn985(m, cf, eA, 1, ch)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = ew
	*(*int32)(unsafe.Add(a, _consts[53])) = ev
	if base.B2i32(cg == 0) == 0 {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if d2 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	bF = -2
	ap = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bG = ap * -480352335
	if uint32(bG) <= 1 {
		goto bh
	}
	O = bG & bF
bi:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	bI = int32(uint32(O) >> (uint(bH) % 32))
	bJ = bI << 2
	bK = x + bJ
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aq == 0 {
		goto d
	}
	bL = 32 - bH
	if x != 0 {
		goto bj
	}
	bM = 0
bk:
	bN = x + bM<<2
	if O == aq&-2 {
		goto bl
	}
bm:
	bO = -1
	bP = int32(int64(bO<<(uint(bL)%32)) ^ int64(bO))
	bQ = bP & (bI + 1)
	bR = x + bQ<<2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		goto d
	}
	ar = 2
	as = bS
	at = bQ
	bT = bR
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == as&-2 {
		goto bo
	}
bp:
	bU = (ar + at) & bP
	bV = x + bU<<2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != 0 {
		ar = ar + 1
		as = bW
		at = bU
		bT = bV
		goto bn
	}
d:
	aw = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	b0 = Q & 128
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	b1 = Q & 15
	if b1 == aw {
		ay = aw
		az = aw
		goto h
	}
	b2 = m.G1
	R = b2 + 52
	eb = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if eb != b3&1073741823 {
		aC = 63
		goto i
	}
	if Q&3 != 1 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if b4 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = b4 - 1
	aD = 0
bq:
	if aD != 0 {
		goto bb
	}
	m.G0 = n + 16
	goto aE
bh:
	O = bF
	goto bi
bj:
	bM = int32(1) << (uint(bL) % 32)
	goto bk
p:
	if uint32(au) < 2 {
		goto d
	}
	if au&1 != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
bs:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	bY = 1
	bZ = d6 - bY
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = bZ
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if d8 != 0 {
		goto bt
	}
	P = 0
bu:
	if base.B2i32(uint32(P) < 5)|base.B2i32(uint32(int32(uint32(P)>>2)) < uint32(bZ)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d9 = Fn1135(m, d+24192, int32(uint32(P)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ+bN)))
	if d3 == ap {
		au = aq
		av = bK
		goto p
	}
	goto bm
bo:
	d4 = *(*int32)(unsafe.Add(a, uint32(bN+at<<2)))
	if d4 == ap {
		au = as
		av = bT
		goto p
	}
	goto bp
br:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bX
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = d5 + bX
	goto bs
bt:
	P = bY << (uint(32-d7) % 32)
	goto bu
i:
	aD = aC
	goto bq
h:
	b7 = d + 24172
bv:
	c2++
	if c2&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	ec = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b7))), base.Ui32(aA), base.Ui32(ay)))
	if aA != ec {
		goto bv
	}
	aB = 0
	if base.B2i32(b1 == aB)|base.B2i32(b0 == aB) == aB {
		goto bw
	}
bx:
	S = 0
	if base.B2i32(ea == S)&base.B2i32(S <= aA) != 0 {
		aC = S
		goto i
	}
	ed = base.AtomicNotify(m, b7, int32(0), int32(1))
	aC = S
	goto i
o:
	if b0 != 0 {
		goto by
	}
bz:
	b5 = b3 << 1 & (Q << 29) >> 31 & 2147483647
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ax
	if ax == b2+124 {
		ay = b5
		az = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = b6
	ay = b5
	az = R
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = d + 24184
	goto bz
bw:
	*(*int32)(unsafe.Add(a, uint32(az)+80)) = 0
	goto bx
L:
	cb = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
bc:
	cg = 0
	goto bd
bf:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bg
aF:
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn7194(m, cl)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	eE = m.G1
	y = aG
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cn != 0 {
		goto bB
	}
	aJ = aH
bC:
	if aJ != 4 {
		goto bD
	}
bE:
	cr = y + 12
	if uint32(cr) < uint32(cm) {
		y = cr
		goto bA
	}
	goto aO
bB:
	o = aH
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto e
	}
	co = 1
	U = e & (e<<(uint(co)%32) ^ -1) & 3
	switch U - co {
	case 0:
		W = e
		X = U
		goto j
	default:
	case 2:
		goto bG
	}
	V = e & -1048576
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if eF != 0 {
		W = e
		X = U
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)+32))
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	if eG == 0 {
		W = e
		X = U
		goto j
	}
	eH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(eH)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		z = e
		goto q
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if eI == 1 {
		goto bH
	}
bI:
	eM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	Fn3508(m, eM, e&-4, eO)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if cp == 0 {
		goto e
	}
	z = cp
q:
	W = z
	X = z & (z<<1 ^ -1) & 3
j:
	switch X - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto bJ
	}
	A = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if eP != 1 {
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+228))
	if eQ == o {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn1413(m, A+200, T+12)
	a = m.M
	b = m.StepsLeft
e:
	cq = o + 4
	if uint32(cq) < uint32(aH+cn<<2) {
		o = cq
		goto bF
	}
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = eR
	goto bC
bG:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(eE+172)))
	if eK != eL {
		z = e
		goto q
	}
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(A)+228)) = 0
	goto e
bD:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto bE
aP:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	aL = aK
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	if p == 0 {
		goto r
	}
	cu = 1
	eS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(cu)))
	if eS != cu {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if cv != 1 {
		goto bM
	}
bN:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+56)))
	if eT == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cw == 1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
r:
	cx = aL + 4
	if uint32(cx) < uint32(aK+ct<<2) {
		aL = cx
		goto bL
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aM = eU
	goto aS
bM:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto bN
aT:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	aO = aN
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		goto t
	}
	cz = 1
	eV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aP))), base.Ui32(cz)))
	if eV != cz {
		goto t
	}
	m.StepsLeft = b - 1
	eW = Fn7364(m, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
t:
	cA = aO + 4
	if uint32(cA) < uint32(aN+cy<<2) {
		aO = cA
		goto bO
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aQ = eX
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto a
a0:
	Y = cE
	goto a1
a2:
	cL = int32(1) << (uint(cK) % 32)
	goto a3
u:
	if uint32(aX) < 2 {
		goto a
	}
	if aX&1 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
bQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cX = 1
	cY = e6 - cX
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cY
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e8 != 0 {
		goto bR
	}
	Z = 0
bS:
	if base.B2i32(uint32(Z) < 5)|base.B2i32(uint32(int32(uint32(Z)>>2)) < uint32(cY)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e9 = Fn1135(m, h, int32(uint32(Z)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
a4:
	e3 = *(*int32)(unsafe.Add(a, uint32(cI+cM)))
	if e3 == aS {
		aX = aT
		aY = cJ
		goto u
	}
	goto a5
a7:
	e4 = *(*int32)(unsafe.Add(a, uint32(cM+aW<<2)))
	if e4 == aS {
		aX = aV
		aY = cS
		goto u
	}
	goto a8
bP:
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cW
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e5 + cW
	goto bQ
bR:
	Z = cX << (uint(32-e7) % 32)
	goto bS
a9:
	fd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c0)+56)), base.Ui32(int32(192))))
	goto ba
}
func Fn7446(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, a7, b, aj, ak, L, al, N, O, P, a8, am, a9, an, ao, ba int32
	var ap, aq, C, Q, bb, bc, bd, ar, as, at, be, bf, bg, bh, u, bi int32
	var au, bj, av, D, v, aw, ax, w, E, bk, R, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, d, ay, o, az, bv, bw, aA, S, T, U, aB int32
	var bx, by, bz, bA, bB, h, aC, x, aD, y, F, bC, V, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, e, aE, p, aF, bN, bO, aG, W, X int32
	var Y, aH, bP, bQ, bR, bS, bT, bU, bV, z, aI, A, G, bW, Z, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, f, aJ, q, aK, b7, b8, aL int32
	var aa, ab, ac, aM, b9, ca, cb, cc, cd, l, n, ce, ad, H, i, cf int32
	var cg, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, ae, aN, aO, aP int32
	var aQ, cr, aR, g, B, s, cs, ct, aS, t, cu, cv, cw, cx, aT, aU int32
	var aV, aW, j, cy, af, cz, cA, cB, cC, cD, cE, aX int32
	var aY, aZ, a0, I, a1, a2, J, a3, k, cF, a4, ag, a5, ah, cG, a6 int64
	var ai int64
	K = 0
	aY = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	a0 = aZ & -4294967296
	if a0 != -489626271744 {
		goto r
	}
	aX = 1
s:
	m.G0 = b + 128
	m.StepsLeft = c
	return aX
r:
	ak = 0
	I = *(*int64)(unsafe.Add(a, uint32(aj+32)))
	if I&-4294967296 != -523986010112 {
		goto t
	}
	N = K
	O = K
	P = K
	a1 = aY
	a2 = aY
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	if a0 != -523986010112 {
		goto v
	}
	am = 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = an
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25524844
	ao = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(ba+24)))
	if a3&-4294967296 == -523986010112 {
		C = ak
		goto n
	}
	ap = base.I32_wrap_i64(a3)
	if ap == 0 {
		C = ak
		goto n
	}
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	C = aq
n:
	switch N - 1 {
	case 0:
		Q = 1948
		goto j
	case 1:
		goto x
	case 2:
		goto y
	default:
		as = C
	}
z:
	switch O {
	case 0:
		goto A
	case 1:
		at = 1876
		goto B
	default:
	}
	at = 544
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[18])))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+at)))
	bh = as | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524864
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	cF = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cF
	bi = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bi)
	au = b + 20
	m.StepsLeft = c - 1
	bj = Fn7593(m, l0, u, b+116, b+76, 14, P, au)
	a = m.M
	c = m.StepsLeft
	if bj == u {
		af = u
		goto o
	}
	m.StepsLeft = c - 1
	av = Fn7588(m, au, l0)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		af = u
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(av) | -489626271744
	v = 0
	aw = b + 120
	ax = D + 16
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)))
	if uint64(a4) < 18446743571198377984 {
		goto f
	}
	w = base.I32_wrap_i64(a4)
	E = w & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if bk != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if bl == 0 {
		goto f
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(bm)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bn == 1 {
		goto C
	}
D:
	bs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, bs, w, bu)
	a = m.M
	c = m.StepsLeft
f:
	ag = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = ag
	if uint64(ag) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag)&-1048576)))
	if d == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ay != D {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(v) < uint32(o) {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aA = bw + o
	if uint32(aA) < uint32(v) {
		goto k
	}
	S = 1
	T = aA
F:
	if uint32(v) < uint32(o) {
		goto G
	}
	U = o
H:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = U
	if uint32(S) < uint32(T) {
		goto I
	}
	aB = S
J:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aB - U
K:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(bV)+316)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG | -489626271744
	z = 1
	aI = h + 24
	a6 = *(*int64)(unsafe.Add(a, uint32(aI)))
	if uint64(a6) < 18446743571198377984 {
		goto g
	}
	A = base.I32_wrap_i64(a6)
	G = A & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if bW != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+32))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if bX == 0 {
		goto g
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(bY)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if bZ == 1 {
		goto M
	}
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, b4, A, b6)
	a = m.M
	c = m.StepsLeft
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = ai
	if uint64(ai) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)&-1048576)))
	if f == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aJ != h {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(z) < uint32(q) {
		goto O
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aL = b8 + q
	if uint32(aL) < uint32(z) {
		goto l
	}
	aa = 2
	ab = aL
P:
	if uint32(z) < uint32(q) {
		goto Q
	}
	ac = q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ac
	if uint32(aa) < uint32(ab) {
		goto S
	}
	aM = aa
T:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aM - ac
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		g = N
		goto a
	}
	n = 3
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ce != 5 {
		g = n
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H&64 != 0 {
		goto U
	}
	i = ad
V:
	if H&1024 == 0 {
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if ck^1701867637|(cl^114) != 0 {
		goto X
	}
	g = 1
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		j = O
		goto b
	}
	s = 2
	cs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cs != 4 {
		j = s
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if aS&64 != 0 {
		goto Y
	}
	t = ct
Z:
	if aS&1024 == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = 16711935
	aV = base.I32_rotr(aT&aU, int32(8)) | base.I32_rotr(aT, int32(24))&aU
	aW = 1953658213
	if base.B2i32(uint32(aV) < uint32(aW))-base.B2i32(uint32(aW) < uint32(aV)) != 0 {
		j = s
		goto b
	}
ab:
	j = 1
b:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cy+32))) = a2 | base.I64_extend_i32_u(P) | a1 | base.I64_extend_i32_u(j)<<5 | base.I64_extend_i32_u(g)<<7 | -541165879296
	af = 1
o:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	aX = af
	goto s
t:
	L = base.I32_wrap_i64(I)
	al = 3
	N = int32(uint32(L)>>7) & al
	O = int32(uint32(L)>>5) & al
	P = L & 1
	a1 = I & 24
	a2 = I & 6
	goto u
v:
	am = base.I32_wrap_i64(aZ)
	goto w
j:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+Q)))
	ar = C | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	as = ar
	goto z
y:
	Q = 544
	goto j
x:
	Q = 1036
	goto j
C:
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq+172)))
	if bp != br {
		goto f
	}
	goto D
ac:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto K
k:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bx != 1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if by != 0 {
		goto c
	}
	if ay != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bA) < uint32(bB) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto c
E:
	az = 1
	if uint32(az) < uint32(o) {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+196))
	S = az
	T = bv + o
	goto F
G:
	U = v
	goto H
I:
	aB = T
	goto J
ad:
	m.StepsLeft = c - 1
	bz = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bz == 0 {
		goto ac
	}
	goto ae
L:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(aC) | -489626271744
	x = 1
	aD = h + 24
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)))
	if uint64(a5) < 18446743571198377984 {
		goto h
	}
	y = base.I32_wrap_i64(a5)
	F = y & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if bC != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if bD == 0 {
		goto h
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if bF == 1 {
		goto af
	}
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[15])))
	m.StepsLeft = c - 1
	Fn3508(m, bK, y, bM)
	a = m.M
	c = m.StepsLeft
h:
	ah = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ah
	if uint64(ah) < 18446743571198377984 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)&-1048576)))
	if e == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aE != h {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(x) < uint32(p) {
		goto ah
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aG = bO + p
	if uint32(aG) < uint32(x) {
		goto m
	}
	W = 2
	X = aG
ai:
	if uint32(x) < uint32(p) {
		goto aj
	}
	Y = p
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Y
	if uint32(W) < uint32(X) {
		goto al
	}
	aH = W
am:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aH - Y
an:
	goto p
af:
	bG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	if bH != bJ {
		goto h
	}
	goto ag
ao:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto an
m:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bP != 1 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bQ != 0 {
		goto e
	}
	if aE != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bS = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bS) < uint32(bT) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto e
ah:
	aF = 2
	if uint32(aF) < uint32(p) {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+196))
	W = aF
	X = bN + p
	goto ai
aj:
	Y = x
	goto ak
al:
	aH = X
	goto am
ap:
	m.StepsLeft = c - 1
	bR = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		goto ao
	}
	goto aq
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+172)))
	if b1 != b3 {
		goto g
	}
	goto N
ar:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto p
l:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b9 != 1 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if ca != 0 {
		goto d
	}
	if aJ != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = h
	cc = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cc) < uint32(cd) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto d
O:
	aK = 2
	if uint32(aK) < uint32(q) {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aa = aK
	ab = b7 + q
	goto P
Q:
	ac = z
	goto R
S:
	aM = ab
	goto T
as:
	m.StepsLeft = c - 1
	cb = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if cb == 0 {
		goto ar
	}
	goto at
U:
	i = l + 8
	goto V
q:
	g = 2
	goto a
X:
	if H&64 != 0 {
		goto au
	}
	ae = ad
av:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	aO = 16711935
	aP = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
	if aP != 1819244389 {
		goto aw
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ae+4))))
	aR = 114 - cr
ax:
	if aR != 0 {
		g = n
		goto a
	}
	goto q
i:
	if H&64 != 0 {
		goto ay
	}
	r = ad
az:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if cm != 108 {
		g = n
		goto a
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if cn != 111 {
		g = n
		goto a
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if co != 119 {
		g = n
		goto a
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if cp != 101 {
		g = n
		goto a
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	if cq == 114 {
		goto q
	}
	g = n
	goto a
W:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cf != 117 {
		goto i
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if cg != 112 {
		goto i
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ch != 112 {
		goto i
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if ci != 101 {
		goto i
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if cj != 114 {
		goto i
	}
	g = 1
	goto a
ay:
	r = l + 8
	goto az
au:
	ae = l + 8
	goto av
aw:
	if 1819244389 < uint32(aP) {
		goto aA
	}
	aQ = 1
aB:
	aR = aQ
	goto ax
aA:
	aQ = -1
	goto aB
Y:
	t = B + 8
	goto Z
aa:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if cu != 116 {
		j = s
		goto b
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if cv != 114 {
		j = s
		goto b
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if cw != 117 {
		j = s
		goto b
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if cx == 101 {
		goto ab
	}
	j = s
	goto b
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bH, c, h, ao, ap, e, aq, bI, z, o, bJ, p, ar, bK, bL int32
	var j, bM, A, g, L, as, bN, N, at, bO, O, au, av, bP, aw, P int32
	var bQ, bR, ax, bS, ay, bT, az, d, aA, bU, f, bV, aB, aC, Q, aD int32
	var aE, aF, aG, bW, B, C, D, aH, R, bX, q, r, aI, aJ, S, bY int32
	var aK, bZ, T, aL, b0, aM, U, b1, aN, aO, aP, aQ, V, b2, aR, b3 int32
	var aS, aT, aU, s, aV, b4, t, u, b5, i, b6, b7, b8, k, b9, E int32
	var l, W, aW, aX, ca, X, aY, cb, Y, aZ, a0, cc, a1, Z, cd, ce int32
	var a2, cf, a3, cg, a4, ch, aa, a5, ab, a6, v, a7, a8, ci, a9, ba int32
	var cj, bb, bc, ck, bd, be, cl, ac, bf, F, bg, bh, cm, bi, cn, ad int32
	var G, bj, n, ae, af, w, bk, co, cp, cq, x, ag, bl, cr, cs, ct int32
	var H, bm, bn, cu, cv, I, cw, bo, bp, cx, cy, cz, bq, ah, cA, br int32
	var bs, cB, cC, cD, bt, ai, cE, aj, cF, bu, ak, bv, cG, cH, cI, bw int32
	var al, cJ, bx, y, cK, cL, by, cM, J, cN, bz, bA, cO, cP, am, bB int32
	var bC, bD, cQ, an, bE, bF int32
	var bG, cR int64
	K = 0
	bH = m.G0
	c = bH - 352
	m.G0 = c
	bG = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = l0 | 1
	h = c + 284
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = h
	ao = 12
	ap = c + ao
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bG
	m.StepsLeft = b - 1
	e = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if e == K {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(e))) = 25873120
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 32
	o = c + 348
	bJ = m.G0
	p = bJ - 80
	m.G0 = p
	ar = -1
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aq < bK {
		d = ar
		goto b
	}
	if h == 0 {
		goto v
	}
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 25837860
	m.StepsLeft = b - 1
	Fn8779(m, p+16, h, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn9228(m, bI, l2, p+16, e, o)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if A < 0 {
		goto w
	}
	g = A >> 5
x:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < L {
		goto e
	}
	as = 1
	if base.B2i32(h == 0)&1|A&as != 0 {
		P = as
		goto l
	}
	if base.B2i32(z < g)|base.B2i32(g <= 0) != 0 {
		O = L
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if A&2 != 0 {
		goto y
	}
	N = bN
z:
	if N == h {
		O = L
		goto m
	}
	at = g << 1
	if at != 0 {
		goto A
	}
B:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	O = bO
m:
	au = 0
	if base.B2i32(g < au)|base.B2i32(au < O) != 0 {
		goto e
	}
	if uint32(g) < uint32(z) {
		goto C
	}
	if z == g {
		goto D
	}
	aw = 15
E:
	P = aw
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = P
e:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bQ&4 == 0 {
		d = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bS - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		d = g
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = bT - 4
	if az == 25542640 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	d = g
b:
	m.G0 = p + 80
	aA = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if aA == 15 {
		goto F
	}
	aa = aA
G:
	if aa <= 0 {
		goto H
	}
	if aa == 7 {
		goto I
	}
	bz = 5
J:
	bA = bz
K:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	m.StepsLeft = b - 1
	m.T0[cP].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	am = bA
L:
	if am&1 == 0 {
		goto M
	}
	switch am&6 - 2 {
	case 0:
		goto k
	default:
	case 2:
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != bE {
		goto O
	}
P:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if h != bF {
		goto Q
	}
R:
	m.G0 = c + 352
	m.StepsLeft = b
	return an
M:
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+276)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if bC != 0 {
		goto S
	}
	bD = 2
T:
	m.StepsLeft = b - 1
	cQ = Fn7523(m, l0, cR|base.I64_extend_i32_u(bD)<<32, l3, c, l4)
	a = m.M
	b = m.StepsLeft
	an = cQ
	goto f
N:
	bB = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, bB, 1)
	a = m.M
	b = m.StepsLeft
	an = bB
	goto f
k:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	an = 0
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	d = ar
	goto b
w:
	g = bM
	goto x
y:
	N = j + 6
	goto z
A:
	base.MemoryCopy(m, h, N, at)
	goto B
C:
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(h+g<<1))) = uint16(av)
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == -124 {
		P = av
		goto l
	}
	goto e
D:
	aw = -124
	goto E
F:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(d) <= uint32(bU) {
		goto U
	}
	f = c + 268
	bV = *(*int32)(unsafe.Add(a, uint32(c)+276))
	aB = d - bV
	if aB != 1 {
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B == c+284 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C == 0 {
		goto X
	}
	if 536870911 < uint32(C) {
		goto g
	}
	D = 1
	aH = C << 2
	q = C<<(uint(D)%32) | base.B2i32(uint32(D) < uint32(D<<(uint(0-base.I32_clz(aH-D))%32)-aH))
	r = B
h:
	if c+284 == r {
		goto Y
	}
	aO = 1
	aP = q << (uint(aO) % 32)
	m.StepsLeft = b - 1
	aQ = Fn1064(m, r, aP)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aT = aQ
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V&1 == 0 {
		goto Z
	}
	aR = V & -2
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	m.StepsLeft = b - 1
	aS = Fn5610(m, b3, 2, aP, r, aR)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		aT = aS
		goto n
	}
	s = 0
a:
	if s == 0 {
		bA = 3
		goto K
	}
U:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aV
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	u = c + 348
	b5 = m.G0
	i = b5 - 80
	m.G0 = i
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if aV < b6 {
		goto c
	}
	if t == 0 {
		goto aa
	}
	if 0 <= d {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
c:
	m.G0 = i + 80
	ch = *(*int32)(unsafe.Add(a, uint32(c)+348))
	aa = ch
	goto G
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R&1 != 0 {
		goto ad
	}
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(bX)
	s = 0
	goto a
V:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = aC + aB
	if base.B2i32(uint32(Q) < uint32(aC))|base.B2i32(536870911 < uint32(Q)) != 0 {
		goto g
	}
	aD = 0
	aE = 1
	aF = (aD - base.I32_clz(Q<<(uint(aE)%32)-aE)) & 31
	if aF == aD {
		goto g
	}
	aG = 1
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = int32(uint32(aG<<(uint(aF)%32)) >> (uint(aG) % 32))
	r = bW
	goto h
W:
	q = 64
	r = B
	goto h
X:
	q = 1
	r = B
	goto h
ad:
	m.StepsLeft = b - 1
	Fn6732(m, R&-2)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto a
o:
	s = aU
	goto a
Y:
	aI = q << 1
	m.StepsLeft = b - 1
	aJ = Fn1061(m, aI)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto ae
	}
	aM = r
	U = aJ
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = b1 << 1
	if aN != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	s = 1
	goto a
ae:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&1 == 0 {
		goto ai
	}
	aK = S & -2
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	T = 0
	m.StepsLeft = b - 1
	aL = Fn5610(m, bZ, T, aI, T, aK)
	a = m.M
	b = m.StepsLeft
	if aL == T {
		aU = 0
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = b0
	U = aL
	goto af
ai:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+73)) = uint8(bY)
	s = 0
	goto a
ag:
	base.MemoryCopy(m, U, aM, aN)
	goto ah
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aT
	aU = aO
	goto o
Z:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+73)) = uint8(b2)
	s = 0
	goto a
p:
	m.StepsLeft = b - 1
	k = Fn9228(m, b4, l2, i+16, e, u)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if E < 0 {
		goto aj
	}
	l = E >> 5
ak:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < W {
		goto i
	}
	aW = 1
	aX = 0
	if base.B2i32(t == aX)&base.B2i32(d != aX)|E&aW != 0 {
		Z = aW
		goto q
	}
	if base.B2i32(d < l)|base.B2i32(l <= 0) != 0 {
		Y = W
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E&2 != 0 {
		goto al
	}
	X = ca
am:
	if X == t {
		Y = W
		goto r
	}
	aY = l << 1
	if aY != 0 {
		goto an
	}
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = cb
r:
	aZ = 0
	if base.B2i32(l < aZ)|base.B2i32(aZ < Y) != 0 {
		goto i
	}
	if uint32(l) < uint32(d) {
		goto ap
	}
	if d == l {
		goto aq
	}
	a1 = 15
ar:
	Z = a1
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cd&4 == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = ce - 4
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cf - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a4 = cg - 4
	if a4 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto c
ab:
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	m.StepsLeft = b - 1
	Fn8779(m, i+16, t, d)
	a = m.M
	b = m.StepsLeft
	goto p
aa:
	if d != 0 {
		goto ac
	}
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	goto p
aj:
	l = b9
	goto ak
al:
	X = k + 6
	goto am
an:
	base.MemoryCopy(m, t, X, aY)
	goto ao
ap:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(t+l<<1))) = uint16(a0)
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if cc == -124 {
		Z = a0
		goto q
	}
	goto i
aq:
	a1 = -124
	goto ar
H:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	if d != 0 {
		goto as
	}
	ad = 0
at:
	G = 0
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj == -1 {
		ak = G
		goto s
	}
	n = bj
	ae = G
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = n + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n < -1 {
		x = 0
		goto t
	}
	bk = n + 1
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co <= bk {
		x = 0
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+bk<<2)))
	x = cq
t:
	ag = n + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	bl = 0
	if n < -2 {
		H = bl
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cr <= af {
		H = 0
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+af<<2)))
	H = ct
u:
	bm = n + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(n < -3)|base.B2i32(bn <= ag) == 0 {
		goto av
	}
	I = bl
aw:
	if bn == bm {
		goto ax
	}
ay:
	if x < 0 {
		goto az
	}
	if uint32(x) <= 36 {
		goto aA
	}
	bo = 14
aB:
	if uint32(ae) < uint32(H) {
		goto aC
	}
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bs == cB {
		goto aE
	}
	bt = bs
aF:
	ai = bt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	if ai == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cE + ai<<3
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(aj-2))) = uint16(cF)
	*(*uint16)(unsafe.Add(a, uint32(aj-4))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = I
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != -1 {
		n = bu
		ae = I
		goto au
	}
	ak = I
s:
	if uint32(ad) <= uint32(ak) {
		y = G
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv == cG {
		goto aG
	}
	bw = bv
aH:
	al = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	if al == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = cJ + al<<3
	*(*int32)(unsafe.Add(a, uint32(bx-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(bx-8))) = ad
	y = G
d:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	am = y & 255
	goto L
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if a5 != 0 {
		goto aI
	}
	ab = 2
aJ:
	a6 = d & 3
	if 4 <= uint32(d) {
		goto aK
	}
	bf = K
aL:
	F = ab + bf<<1
	bg = a6
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if base.B2i32(bh != 8239)&base.B2i32(bh != 8201) == 0 {
		goto aN
	}
aO:
	bi = bg - 1
	if bi != 0 {
		F = F + 2
		bg = bi
		goto aM
	}
aP:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ad = cn
	goto at
aI:
	ab = a5
	goto aJ
aK:
	v = ab
	a7 = K
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if base.B2i32(a8 != 8239)&base.B2i32(a8 != 8201) == 0 {
		goto aR
	}
aS:
	a9 = v + 2
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if base.B2i32(ba != 8239)&base.B2i32(ba != 8201) == 0 {
		goto aT
	}
aU:
	bb = v + 4
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if base.B2i32(bc != 8239)&base.B2i32(bc != 8201) == 0 {
		goto aV
	}
aW:
	bd = v + 6
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if base.B2i32(be != 8239)&base.B2i32(be != 8201) == 0 {
		goto aX
	}
aY:
	ac = a7 + 4
	if d&-4 != ac {
		v = v + 8
		a7 = ac
		goto aQ
	}
	if a6 == 0 {
		goto aP
	}
	bf = ac
	goto aL
aR:
	ci = 32
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ci)
	goto aS
aT:
	cj = 32
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(cj)
	goto aU
aV:
	ck = 32
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(ck)
	goto aW
aX:
	cl = 32
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(cl)
	goto aY
aN:
	cm = 32
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(cm)
	goto aO
j:
	by = 0
	cM = m.G0
	J = cM - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	m.StepsLeft = b - 1
	cN = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+ag<<2)))
	I = cv
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto ay
az:
	ak = ae
	goto s
aA:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[69]))))
	bo = cw
	goto aB
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == cx {
		goto aZ
	}
	bq = bp
a0:
	ah = bq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	if ah == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	br = cA + ah<<3
	*(*int32)(unsafe.Add(a, uint32(br-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(br-8))) = H
	goto aD
aZ:
	m.StepsLeft = b - 1
	cy = Fn11146(m, c, 64)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
		bq = cz
		goto a0
	}
	y = 5
	goto d
aE:
	m.StepsLeft = b - 1
	cC = Fn11146(m, c, 64)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
		bt = cD
		goto aF
	}
	y = 5
	goto d
aG:
	m.StepsLeft = b - 1
	cH = Fn11146(m, c, 64)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
		bw = cI
		goto aH
	}
	y = 5
	goto d
I:
	bz = 3
	goto J
S:
	bD = bC
	goto T
O:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn7832(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, ah, d, ai, L, aj, b, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	var e, p, N, f, q, O, g, r, P, h, s, Q, i, t, R, j float64
	var u, S, k, v, T, l, w, U, n, x, V, o, y, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	z = 0
	ah = m.G0
	d = ah - 16
	m.G0 = d
	m.StepsLeft = c - 1
	ai = Fn7827(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if ai == z {
		K = z
	} else {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
		aj = 45
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
		*(*int64)(unsafe.Add(a, uint32(d))) = 0
		m.StepsLeft = c - 1
		b = Fn6851(m, l0, 25536272, 8637760, d)
		a = m.M
		c = m.StepsLeft
		if b == L {
			K = z
		} else {
			e = *(*float64)(unsafe.Add(a, uint32(l1)))
			p = base.F64_add(e, float64(0))
			A = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == A)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == A)|base.F64_ne(e, base.F64_trunc(p))) == A {
				X = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(p)) | -541165879296
			} else {
				if base.F64_ne(e, e) != 0 {
					N = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					N = p
				}
				X = base.I64_reinterpret_f64(N)
			}
			*(*int64)(unsafe.Add(a, uint32(b+16))) = X
			f = *(*float64)(unsafe.Add(a, uint32(l1)+8))
			q = base.F64_add(f, float64(0))
			B = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == B)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == B)|base.F64_ne(f, base.F64_trunc(q))) == B {
				Y = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(q)) | -541165879296
			} else {
				if base.F64_ne(f, f) != 0 {
					O = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					O = q
				}
				Y = base.I64_reinterpret_f64(O)
			}
			*(*int64)(unsafe.Add(a, uint32(b+24))) = Y
			g = *(*float64)(unsafe.Add(a, uint32(l1)+16))
			r = base.F64_add(g, float64(0))
			C = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(r)&9223372036854775807))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == C)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == C)|base.F64_ne(g, base.F64_trunc(r))) == C {
				Z = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(r)) | -541165879296
			} else {
				if base.F64_ne(g, g) != 0 {
					P = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					P = r
				}
				Z = base.I64_reinterpret_f64(P)
			}
			*(*int64)(unsafe.Add(a, uint32(b+32))) = Z
			h = *(*float64)(unsafe.Add(a, uint32(l1)+24))
			s = base.F64_add(h, float64(0))
			D = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(s)&9223372036854775807))|base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == D)|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == D)|base.F64_ne(h, base.F64_trunc(s))) == D {
				aa = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(s)) | -541165879296
			} else {
				if base.F64_ne(h, h) != 0 {
					Q = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					Q = s
				}
				aa = base.I64_reinterpret_f64(Q)
			}
			*(*int64)(unsafe.Add(a, uint32(b+40))) = aa
			i = *(*float64)(unsafe.Add(a, uint32(l1)+32))
			t = base.F64_add(i, float64(0))
			E = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807))|base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == E)|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == E)|base.F64_ne(i, base.F64_trunc(t))) == E {
				ab = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(t)) | -541165879296
			} else {
				if base.F64_ne(i, i) != 0 {
					R = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					R = t
				}
				ab = base.I64_reinterpret_f64(R)
			}
			*(*int64)(unsafe.Add(a, uint32(b+48))) = ab
			j = *(*float64)(unsafe.Add(a, uint32(l1)+40))
			u = base.F64_add(j, float64(0))
			F = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(u)&9223372036854775807))|base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == F)|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == F)|base.F64_ne(j, base.F64_trunc(u))) == F {
				ac = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(u)) | -541165879296
			} else {
				if base.F64_ne(j, j) != 0 {
					S = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					S = u
				}
				ac = base.I64_reinterpret_f64(S)
			}
			*(*int64)(unsafe.Add(a, uint32(b+56))) = ac
			k = *(*float64)(unsafe.Add(a, uint32(l1)+48))
			v = base.F64_add(k, float64(0))
			G = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(v)&9223372036854775807))|base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == G)|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == G)|base.F64_ne(k, base.F64_trunc(v))) == G {
				ad = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(v)) | -541165879296
			} else {
				if base.F64_ne(k, k) != 0 {
					T = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					T = v
				}
				ad = base.I64_reinterpret_f64(T)
			}
			*(*int64)(unsafe.Add(a, uint32(b - -64))) = ad
			l = *(*float64)(unsafe.Add(a, uint32(l1)+56))
			w = base.F64_add(l, float64(0))
			H = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(w)&9223372036854775807))|base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == H)|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == H)|base.F64_ne(l, base.F64_trunc(w))) == H {
				ae = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(w)) | -541165879296
			} else {
				if base.F64_ne(l, l) != 0 {
					U = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					U = w
				}
				ae = base.I64_reinterpret_f64(U)
			}
			*(*int64)(unsafe.Add(a, uint32(b+72))) = ae
			n = *(*float64)(unsafe.Add(a, uint32(l1)+64))
			x = base.F64_add(n, float64(0))
			I = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(x)&9223372036854775807))|base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == I)|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == I)|base.F64_ne(n, base.F64_trunc(x))) == I {
				af = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(x)) | -541165879296
			} else {
				if base.F64_ne(n, n) != 0 {
					V = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					V = x
				}
				af = base.I64_reinterpret_f64(V)
			}
			*(*int64)(unsafe.Add(a, uint32(b+80))) = af
			o = *(*float64)(unsafe.Add(a, uint32(l1)+72))
			y = base.F64_add(o, float64(0))
			J = 0
			if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(y)&9223372036854775807))|base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == J)|base.F64_ne(o, base.F64_trunc(y))) == J {
				ag = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(y)) | -541165879296
			} else {
				if base.F64_ne(o, o) != 0 {
					W = math.Float64frombits(uint64(0x7ff8000000000000))
				} else {
					W = y
				}
				ag = base.I64_reinterpret_f64(W)
			}
			*(*int64)(unsafe.Add(a, uint32(b+88))) = ag
			K = b
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return K
}
func Fn8071(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, b, an, H, w, x, ao, y, z, A, I, ap, aq, B, J, ar int32
	var K, as, j, L, at, k, N, au, l, O, av, n, aw, ax, ay, az int32
	var aA, aB, aC, aD, C, D, aE, aF, P, Q, aG, R, S, aH, e, aI int32
	var T, aJ, U, V, aK, aL, aM, W, aN, E, X, aO, Y, d, aP, f int32
	var p, F, Z, aa, ab, aQ, aR, aS, aT, aU, aV, ac, aW, ad, G, aX int32
	var o, aY, aZ, a0, q, a1, ae, g, a2, a3, af, a4, a5, r, a6, a7 int32
	var a8, a9 int32
	var s, ba, ag, t, h, u, i, ah, ai, v, bb, bc, bd, be, bf, bg int64
	var aj, ak, bh int64
	var al float64
	am = m.G0
	b = am - 464
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 8
	w = *(*int32)(unsafe.Add(a, uint32(an-H)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 25538884
	s = *(*int64)(unsafe.Add(a, uint32(w+24)))
	x = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ba = *(*int64)(unsafe.Add(a, uint32(w+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 400 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ao
	y = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = x & 255
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = x >> 12
	z = base.I32_wrap_i64(s)
	A = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = z & A
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = int32(uint32(x)>>(uint(H)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = int32(uint32(z)>>10) & A
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = int32(uint32(z)>>20) & A
	I = 63
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = base.I32_wrap_i64(int64(uint64(s)>>30)) & I
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = base.I32_wrap_i64(int64(uint64(s)>>36)) & I
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = base.I32_wrap_i64(int64(uint64(s)>>42)) & 31
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aq != 0 {
		goto h
	}
	B = 8637704
i:
	ag = *(*int64)(unsafe.Add(a, uint32(B)))
	if ag&-4294967296 != -498216206336 {
		goto j
	}
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j
	L = base.I32_wrap_i64(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = L
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = at
	k = 0
	if L == k {
		r = k
		goto d
	}
	N = b + 396
	m.StepsLeft = c - 1
	au = Fn8058(m, l0, N)
	a = m.M
	c = m.StepsLeft
	if au == 0 {
		r = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 25536196
	l = b + 272
	O = 0
	base.MemoryFill(m, l, O, int32(112))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 256 | 4
	t = -1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	n = b + 456
	m.StepsLeft = c - 1
	aw = Fn7794(m, l0, n, b+416, O, l)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto k
	}
	af = k
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	r = af
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	m.G0 = b + 464
	m.StepsLeft = c
	return r
h:
	B = ap
	goto i
j:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
	m.StepsLeft = c - 1
	ar = Fn6542(m, l0, B, b+256)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516026
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	if K != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l0 + 12
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = as
	r = J
	goto d
m:
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
	goto n
k:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_s(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_s(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = base.F64_convert_i32_s(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aD | 2680
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25536196
	C = b + 144
	D = 0
	base.MemoryFill(m, C, D, int32(112))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 128 | 4
	u = -1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	m.StepsLeft = c - 1
	aF = Fn7820(m, l0, n, N, 11257, D, 1, C)
	a = m.M
	c = m.StepsLeft
	if aF == D {
		g = k
		goto b
	}
	P = b + 16
	m.StepsLeft = c - 1
	Fn7822(m, P, n, l, C)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, l, P, int32(108))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aG) < 2 {
		E = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(R)+8))
	ai = ah & -4294967296
	if ai == -523986010112 {
		E = 0
		goto e
	}
	if ai != -498216206336 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	U = base.I32_wrap_i64(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if U == 0 {
		ae = V
		goto f
	}
	m.StepsLeft = c - 1
	aK = Fn8036(m, l0, b+24, b+12)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	W = 0
	if aK == W {
		g = W
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = aN
e:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	m.StepsLeft = c - 1
	aO = Fn8024(m, l0, n, l, E, b+16)
	a = m.M
	c = m.StepsLeft
	if aO == X {
		goto p
	}
	Y = 16
	d = b + Y
	aP = m.G0
	f = aP - Y
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(p+271820) < 547580 {
		goto a
	}
	if p < 0 {
		goto q
	}
	if p != 275760 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac == 9 {
		goto r
	}
	if ac < 10 {
		goto a
	}
c:
	ad = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 755, ad)
	a = m.M
	c = m.StepsLeft
	q = ad
g:
	m.G0 = f + 16
	if q == 0 {
		g = 0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a1-16))) = base.I64_extend_i32_u(q) | -498216206336
	g = 1
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	af = g
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	g = 0
	goto b
o:
	S = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	m.StepsLeft = c - 1
	aI = Fn6542(m, l0, R+8, e+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(e))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, e)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	if T != 0 {
		goto s
	}
t:
	m.G0 = e + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = aJ
	goto f
s:
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto t
p:
	g = 0
	goto b
a:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c - 1
	o = Fn6851(m, l0, 25540488, 8637760, f)
	a = m.M
	c = m.StepsLeft
	if o == G {
		q = G
		goto g
	}
	bb = int64(*(*int32)(unsafe.Add(a, uint32(d)+32)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	be = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = base.I64_extend_i32_u(aY|(aZ<<8|a0<<12)) | -541165879296
	aj = bb | (bf<<36 | bg<<42 | be<<30 | bd<<20 | bc<<10)
	al = base.F64_reinterpret_i64(aj)
	if base.F64_ne(al, al) != 0 {
		goto u
	}
	ak = aj
v:
	*(*int64)(unsafe.Add(a, uint32(o+24))) = ak
	bh = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o+32))) = bh
	q = o
	goto g
q:
	if p != -271821 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(F == 4)&base.B2i32(Z == 19) == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aV != 0 {
		goto a
	}
	goto c
w:
	aa = 4
	if F == aa {
		goto x
	}
	ab = base.B2i32(aa < F)
y:
	if ab != 0 {
		goto a
	}
	goto c
x:
	ab = base.B2i32(19 < Z)
	goto y
r:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= aW {
		goto c
	}
	goto a
u:
	ak = 9221120237041090560
	goto v
}
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var cO uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, L, cP, v, cQ, az, cR, cS, cT, aA, cU, cV, aB, aC, k int32
	var d, w, l, g, aD, cW, cX, aE, aF, cY, cZ, aG, aH, c0, c1, c2 int32
	var x, c3, aI, c4, c5, aJ, aK, c6, c7, aL, y, c8, n, c9, f, aM int32
	var aN, da, db, N, z, aO, dc, aP, aQ, A, dd, aR, aS, aT, aU, O int32
	var P, Q, R, S, de, T, B, df, U, V, aV, aW, aX, h, aY, aZ int32
	var W, a0, C, X, dg, Y, a1, Z, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var aa, dh, di, ba, bb, dj, dk, dl, ab, dm, ac, dn, D, do, bc, dp int32
	var dq, dr, bd, ds, dt, be, bf, bg, bh, du, e, i, E, dv, dw, bi int32
	var ad, bj, dx, dy, dz, bk, dA, dB, bl, ae, bm, F, af, dC, ag, bn int32
	var ah, bo, bp, bq, br, bs, bt, bu, bv, ai, dD, dE, bw, bx, dF, dG int32
	var by, G, bz, dH, dI, bA, dJ, bB, bC, dK, dL, bD, dM, dN, bE, dO int32
	var dP, dQ, dR, aj, dS, dT, bF, dU, dV, bG, bH, dW, dX, bI, dY, dZ int32
	var bJ, d0, d1, d2, d3, ak, d4, d5, bK, d6 int32
	var d7, bL, bM, bN, d8, d9, bO, al, bP, q, bQ, ea, H, eb, bR, bS int64
	var bT, am, bU, bV, ec, ed, bW, bX, bY, I, bZ, b0, b1, an, b2, b3 int64
	var b4, ao, b5, b6, t, ap, b7, b8, b9, aq, o, ca, r, cb, cc, cd int64
	var ce, cf, cg, ch, ci, ee, cj, ef, eg, eh, ei, ck, cl, cm, ej, ek int64
	var cn, ar, co, cp, cq, cr, as, cs, el, at, ct, cu, au, cv, cw, u int64
	var av, cx, cy, cz, aw, p, cA, s, cB, cC, cD, cE, cF, cG, cH, cI int64
	var em, cJ, en, eo, ep, eq int64
	var er, ax, cK, cL, J, es, ay, cM, cN, K float64
	_, _, _, _, _ = df, dS, dU, d4, d6
	j = m.G0
	c = j + -64
	m.G0 = c
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if d7<<32 == -523986010112 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j + -52
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dl
	ab = j + -44
	m.StepsLeft = b - 1
	dm = Fn8288(m, l0, l1, ab)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		goto n
	}
	bz = 0
o:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	bA = bz
p:
	m.G0 = c - -64
	m.StepsLeft = b
	return bA
q:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dV = m.G1
	bG = 40
	*(*int32)(unsafe.Add(a, uint32(dV+bG))) = V
	bH = 8530192
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW+bG)))
	m.StepsLeft = b - 1
	bI = Fn927(m, dX)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, _consts[52]))
	if dY < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	dZ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bJ = dZ
t:
	d0 = *(*int32)(unsafe.Add(a, _consts[53]))
	d1 = *(*int32)(unsafe.Add(a, _consts[54]))
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if d2 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	d3 = Fn1018(m, bH)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	d4 = Fn985(m, bH, d3, 1, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ak)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	d5 = Fn1018(m, bI)
	a = m.M
	b = m.StepsLeft
	bK = 25925896
	m.StepsLeft = b - 1
	d6 = Fn985(m, bI, d5, 1, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = d1
	*(*int32)(unsafe.Add(a, _consts[53])) = d0
	if base.B2i32(bJ == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dJ = m.G1
	bB = 40
	*(*int32)(unsafe.Add(a, uint32(dJ+bB))) = aM
	bC = 8530256
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK+bB)))
	m.StepsLeft = b - 1
	bD = Fn927(m, dL)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, _consts[52]))
	if dM < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	dN = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bE = dN
z:
	dO = *(*int32)(unsafe.Add(a, _consts[53]))
	dP = *(*int32)(unsafe.Add(a, _consts[54]))
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if dQ == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	dR = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	dS = Fn985(m, bC, dR, 1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aj)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	dT = Fn1018(m, bD)
	a = m.M
	b = m.StepsLeft
	bF = 25925896
	m.StepsLeft = b - 1
	dU = Fn985(m, bD, dT, 1, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = dP
	*(*int32)(unsafe.Add(a, _consts[53])) = dO
	if base.B2i32(bE == 0) == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
m:
	L = j + -40
	cP = m.G0
	v = cP - 16
	m.G0 = v
	cQ = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	az = Fn918(m, cQ, 1, v+8)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bM = 1000000000
	bN = base.I64_div_u_s(bL, bM)
	*(*int64)(unsafe.Add(a, uint32(L))) = bN
	d8 = bL - bN*bM
	*(*uint32)(unsafe.Add(a, uint32(L)+8)) = uint32(d8)
F:
	m.G0 = v + 16
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cT = base.I32_div_s(cS, int32(1000))
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bO = base.I64_extend_i32_s(cT) + d9*1000000
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+67)))
	if cU != 1 {
		goto g
	}
	cV = 0
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	if aB == cV {
		goto g
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+64)))
	if uint32(aC) <= 255 {
		goto D
	}
	m.StepsLeft = b - 1
	er = m.T0[aB].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(bO), aC, l0)
	a = m.M
	b = m.StepsLeft
	ax = base.F64_div(er, float64(1000))
	if base.F64_le(base.F64_abs(ax), float64(8.64e+15)) == 0 {
		J = math.Float64frombits(uint64(0xffffffffffffffff))
		goto b
	}
	cK = float64(0)
	if base.F64_eq(ax, cK) != 0 {
		J = cK
		goto b
	}
	J = base.F64_add(base.F64_trunc(ax), float64(0))
b:
	q = base.I64_trunc_sat_f64_s(J)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if d == 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	l = *(*int32)(unsafe.Add(a, uint32(k)+788))
	if l == 0 {
		goto H
	}
	aG = w + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if aH == 0 {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c2 = Fn1015(m, c0, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		goto J
	}
	aJ = aG
K:
	aK = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+788))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto L
	}
M:
	y = c6
N:
	if y != 0 {
		goto O
	}
	f = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	aM = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto x
	}
	aN = f + 24
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if da != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 658
	ed = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = ed
	bW = 1000
	bX = base.I64_div_s(q, bW)
	bY = q - bX*bW
	I = bY>>63 + bX
	if I < -8640000000000 {
		goto R
	}
	bZ = I
S:
	if 8640000000000 < I {
		goto T
	}
	b0 = bZ
U:
	m.StepsLeft = b - 1
	db = Fn6465(m, aN, f+112, b0, c)
	a = m.M
	b = m.StepsLeft
	N = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = z & 128
	dc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = z & 15
	if aP == N {
		P = N
		Q = N
		goto d
	}
	aQ = m.G1
	A = aQ + 52
	dd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dd != aR&1073741823 {
		U = 63
		goto e
	}
	if z&3 != 1 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aS == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aS - 1
	V = 0
V:
	if V != 0 {
		goto r
	}
	aV = db
	b1 = I
	an = bY
W:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b1
	aW = base.I32_wrap_i64(an)
	if an < 0 {
		goto X
	}
	aX = aW
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX * 1000000
	h = j + -40
	aY = j + -56
	b2 = base.I64_extend_i32_s(aV) * 1000000
	b3 = 1000000000
	b4 = base.I64_div_s(b2, b3)
	ao = b2 - b4*b3
	aZ = base.I32_wrap_i64(ao)
	if ao < 0 {
		goto Z
	}
	W = aZ
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	C = a0 + W
	if base.B2i32(W < 0) == base.B2i32(C < a0) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR+40))) = az
	goto F
g:
	al = base.I64_div_s(bO, int64(1000))
	bP = al >> 63
	if 8640000000000000 < uint64(al^bP-bP) {
		goto ac
	}
	cL = base.F64_convert_i64_s(al)
ad:
	J = cL
	goto b
ac:
	cL = math.Float64frombits(uint64(0xffffffffffffffff))
	goto ad
G:
	y = 0
	goto N
I:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	g = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 86400
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 3
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = bQ
	ea = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+140)) = ea
	cW = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(cW)
	*(*int64)(unsafe.Add(a, uint32(g)+152)) = bQ
	m.StepsLeft = b - 1
	Fn6460(m, g)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = cX - aD
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		goto af
	}
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+788))
	*(*int32)(unsafe.Add(a, uint32(k)+788)) = g
	if aF == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cY = Fn6462(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+788))
	if cZ != 0 {
		goto c
	}
ah:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+788)) = 0
	goto ah
af:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ag
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 3
	x = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = d
	if x == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c4 + 1
	m.StepsLeft = b - 1
	Fn6460(m, l)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = c5
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	H = 1000
	eb = base.I64_div_s(q, H)
	bR = base.I64_rem_s(q, H)
	bS = 63
	c8 = m.G0
	n = c8 - 32
	m.G0 = n
	bT = base.I64_div_s(q, H)
	am = (q-bT*H)>>(uint(bS)%64) + bT
	if am < -8640000000000 {
		goto ai
	}
	bU = am
aj:
	if 8640000000000 < am {
		goto ak
	}
	bV = bU
al:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 658
	ec = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ec
	m.StepsLeft = b - 1
	c9 = Fn6465(m, y, y+88, bV, n+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 32
	aV = c9
	b1 = eb + bR>>(uint(bS)%64)
	an = bR
	goto W
ai:
	bU = -8639999913600
	goto aj
ak:
	bV = 8640000000000
	goto al
P:
	m.StepsLeft = b - 1
	Fn6461(m, aN)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	bZ = -8639999913600
	goto S
T:
	b0 = 8640000000000
	goto U
e:
	V = U
	goto V
d:
	R = f + 4
am:
	cO++
	if cO&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	de = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(S), base.Ui32(P)))
	if S != de {
		goto am
	}
	T = 0
	if base.B2i32(aP == T)|base.B2i32(aO == T) == T {
		goto an
	}
ao:
	B = 0
	if base.B2i32(dc == B)&base.B2i32(B <= S) != 0 {
		U = B
		goto e
	}
	df = base.AtomicNotify(m, R, int32(0), int32(1))
	U = B
	goto e
h:
	if aO != 0 {
		goto ap
	}
aq:
	aT = aR << 1 & (z << 29) >> 31 & 2147483647
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	if O == aQ+124 {
		P = aT
		Q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O-4))) = aU
	P = aT
	Q = A
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = f + 16
	goto aq
an:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = 0
	goto ao
X:
	aX = aW + 1000
	goto Y
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dk
	ef = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ei
	bA = 1
	goto p
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	W = aZ + 1000000000
	goto aa
ab:
	b5 = ao>>63 + b4
	b6 = *(*int64)(unsafe.Add(a, uint32(aY)))
	t = b6 + b5
	X = base.B2i32(b5 < 0) ^ base.B2i32(t < b6)
	if 1000000000 <= C {
		goto as
	}
	if X != 0 {
		goto j
	}
	b9 = t
	Y = C
at:
	a1 = 1000000
	Z = base.I32_div_s(Y, a1)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	a2 = Y - Z*a1
	a3 = 1000
	a4 = base.I32_div_s(a2, a3)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a2 - a4*a3
	aq = 1000
	o = base.I64_extend_i32_s(Z) + b9*aq
	ca = base.I64_div_s(o, aq)
	r = 63
	cb = 60
	cc = base.I64_rem_s((o-ca*aq)>>(uint(r)%64)+ca, cb)
	a5 = 60
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = base.I32_wrap_i64(cc>>(uint(r)%64))&a5 + base.I32_wrap_i64(cc)
	cd = 60000
	ce = base.I64_div_s(o, cd)
	cf = base.I64_rem_s((o-ce*cd)>>(uint(r)%64)+ce, cb)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = base.I32_wrap_i64(cf>>(uint(r)%64))&a5 + base.I32_wrap_i64(cf)
	cg = 3600000
	ch = base.I64_div_s(o, cg)
	ci = base.I64_rem_s((o-ch*cg)>>(uint(r)%64)+ch, int64(24))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_wrap_i64(ci>>(uint(r)%64))&24 + base.I32_wrap_i64(ci)
	ee = base.I64_div_u_s(o+46387767571200000, int64(86400000))
	a6 = 3
	a7 = base.I32_wrap_i64(ee)<<2 | a6
	a8 = 146097
	a9 = base.I32_div_u_s(a7, a8)
	cj = base.I64_extend_i32_u(a7-a9*a8|a6) * 2939745
	aa = base.I32_wrap_i64(cj)
	dh = base.B2i32(3598247879 < uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(h))) = a9*100 + base.I32_wrap_i64(int64(uint64(cj)>>32)) + dh - 1468000
	di = base.I32_div_u_s(aa, int32(11758980))
	ba = di*2141 + 132377
	if 3598247879 < uint32(aa) {
		goto au
	}
	bb = 1
av:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = int32(uint32(ba)>>16) + bb
	dj = base.I32_div_u_s(ba&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dj + 1
	goto ar
as:
	ap = t + 1
	dg = base.B2i32(ap < t)
	if X|dg != 0 {
		goto j
	}
	if ap < t {
		goto aw
	}
	b7 = ap
ax:
	if X != 0 {
		goto ay
	}
	b8 = b7
az:
	b9 = b8
	Y = C - 1000000000
	goto at
aw:
	b7 = 0
	goto ax
ay:
	b8 = 1
	goto az
au:
	bb = -11
	goto av
n:
	ac = j + -40
	dn = m.G0
	D = dn - 16
	m.G0 = D
	do = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	bc = Fn918(m, do, 1, D+8)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	ck = *(*int64)(unsafe.Add(a, uint32(D)+8))
	cl = 1000000000
	cm = base.I64_div_u_s(ck, cl)
	*(*int64)(unsafe.Add(a, uint32(ac))) = cm
	ej = ck - cm*cl
	*(*uint32)(unsafe.Add(a, uint32(ac)+8)) = uint32(ej)
aB:
	m.G0 = D + 16
	dq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dr = base.I32_div_s(dq, int32(1000))
	ek = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cn = base.I64_extend_i32_s(dr) + ek*1000000
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+67)))
	if ds != 1 {
		goto k
	}
	dt = 0
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	if be == dt {
		goto k
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+64)))
	if uint32(bf) <= 255 {
		goto q
	}
	m.StepsLeft = b - 1
	es = m.T0[be].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(cn), bf, l0)
	a = m.M
	b = m.StepsLeft
	ay = base.F64_div(es, float64(1000))
	if base.F64_le(base.F64_abs(ay), float64(8.64e+15)) == 0 {
		K = math.Float64frombits(uint64(0xffffffffffffffff))
		goto f
	}
	cM = float64(0)
	if base.F64_eq(ay, cM) != 0 {
		K = cM
		goto f
	}
	K = base.F64_add(base.F64_trunc(ay), float64(0))
f:
	cp = base.I64_trunc_sat_f64_s(K)
	cq = 1000
	cr = base.I64_div_s(cp, cq)
	as = cp - cr*cq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as>>63 + cr
	bg = base.I32_wrap_i64(as)
	if as < 0 {
		goto aC
	}
	bh = bg
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh * 1000000
	du = m.G0
	e = du - 48
	m.G0 = e
	i = e + 4
	E = j + -40
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	cs = *(*int64)(unsafe.Add(a, uint32(dv+32)))
	if cs&-4294967296 == -541165879296 {
		goto aE
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	el = *(*int64)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	bi = Fn8282(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto aF
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ad
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	dx = base.I32_div_s(dw, int32(1000000))
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+24))
	m.StepsLeft = b - 1
	m.T0[dz].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, bj, base.F64_convert_i64_s(base.I64_extend_i32_s(dx)+el*1000), ad, e+4, e+44, e+40)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ad < bk {
		goto aG
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = base.I64_extend_i32_s(dA+dB) * 1000000
aH:
	ct = 1000000000
	cu = base.I64_div_s(at, ct)
	au = at - cu*ct
	bl = base.I32_wrap_i64(au)
	if au < 0 {
		goto aI
	}
	ae = bl
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bm + ae
	if base.B2i32(ae < 0) == base.B2i32(F < bm) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dp = m.G1
	*(*int32)(unsafe.Add(a, uint32(dp+40))) = bc
	goto aB
k:
	ar = base.I64_div_s(cn, int64(1000))
	co = ar >> 63
	if 8640000000000000 < uint64(ar^co-co) {
		goto aL
	}
	cN = base.F64_convert_i64_s(ar)
aM:
	K = cN
	goto f
aL:
	cN = math.Float64frombits(uint64(0xffffffffffffffff))
	goto aM
aC:
	bh = bg + 1000
	goto aD
a:
	m.G0 = e + 48
	bz = G
	goto o
aG:
	if bk == 7 {
		goto aN
	}
	by = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, by, 1)
	a = m.M
	b = m.StepsLeft
	G = by
	goto a
aE:
	at = base.I64_extend32_s(cs) * 60000000000
	goto aH
aF:
	G = 0
	goto a
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dG
	en = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eq
	G = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ae = bl + 1000000000
	goto aJ
aK:
	cv = au>>63 + cu
	cw = *(*int64)(unsafe.Add(a, uint32(E)))
	u = cw + cv
	af = base.B2i32(cv < 0) ^ base.B2i32(u < cw)
	if 1000000000 <= F {
		goto aP
	}
	if af != 0 {
		goto l
	}
	cz = u
	ag = F
aQ:
	bn = 1000000
	ah = base.I32_div_s(ag, bn)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ah
	bo = ag - ah*bn
	bp = 1000
	bq = base.I32_div_s(bo, bp)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bo - bq*bp
	aw = 1000
	p = base.I64_extend_i32_s(ah) + cz*aw
	cA = base.I64_div_s(p, aw)
	s = 63
	cB = 60
	cC = base.I64_rem_s((p-cA*aw)>>(uint(s)%64)+cA, cB)
	br = 60
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = base.I32_wrap_i64(cC>>(uint(s)%64))&br + base.I32_wrap_i64(cC)
	cD = 60000
	cE = base.I64_div_s(p, cD)
	cF = base.I64_rem_s((p-cE*cD)>>(uint(s)%64)+cE, cB)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = base.I32_wrap_i64(cF>>(uint(s)%64))&br + base.I32_wrap_i64(cF)
	cG = 3600000
	cH = base.I64_div_s(p, cG)
	cI = base.I64_rem_s((p-cH*cG)>>(uint(s)%64)+cH, int64(24))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = base.I32_wrap_i64(cI>>(uint(s)%64))&24 + base.I32_wrap_i64(cI)
	em = base.I64_div_u_s(p+46387767571200000, int64(86400000))
	bs = 3
	bt = base.I32_wrap_i64(em)<<2 | bs
	bu = 146097
	bv = base.I32_div_u_s(bt, bu)
	cJ = base.I64_extend_i32_u(bt-bv*bu|bs) * 2939745
	ai = base.I32_wrap_i64(cJ)
	dD = base.B2i32(3598247879 < uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(i))) = bv*100 + base.I32_wrap_i64(int64(uint64(cJ)>>32)) + dD - 1468000
	dE = base.I32_div_u_s(ai, int32(11758980))
	bw = dE*2141 + 132377
	if 3598247879 < uint32(ai) {
		goto aR
	}
	bx = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32(bw)>>16) + bx
	dF = base.I32_div_u_s(bw&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dF + 1
	goto aO
aP:
	av = u + 1
	dC = base.B2i32(av < u)
	if af|dC != 0 {
		goto l
	}
	if av < u {
		goto aT
	}
	cx = av
aU:
	if af != 0 {
		goto aV
	}
	cy = cx
aW:
	cz = cy
	ag = F - 1000000000
	goto aQ
aT:
	cx = 0
	goto aU
aV:
	cy = 1
	goto aW
aR:
	bx = -11
	goto aS
aN:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto a
y:
	bE = 0
	goto z
B:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto C
s:
	bJ = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn8687(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bc, j, bd, be, bf, aj, bg, d, ak, x, bh, E, f, bi, al int32
	var am, F, an, bj, ao, bk, bl, G, ap, bm, bn, bo, H, g, bp, aq int32
	var ar, I, as, bq, at, br, bs, J, au, bt, av, aw, c, ax, bu, k int32
	var ay, bv, K, y, L, az, aA, aB, n, aC, N, O, bw, bx, P, z int32
	var aD, by, Q, bz, R, S, T, U, bA, aE, V, aF, aG, A, r, B int32
	var aH, bB, l, aI, aJ, aK, aL, o, bC, W, X, bD, s, aM, t, bE int32
	var Y, Z, bF, aN, aO, aP, aa, ab, aQ, aR, aS, aT, aU, aV, u, v int32
	var bG, ac, e, p, ad, ae, aW, bH, aX, aY, bI, aZ, af, a0, q, bJ int32
	var a1, a2, w, bK, bL, a3, bM, bN, a4, bO, bP, a5, bQ, a6, C, bR int32
	var bS, bT, bU, bV, bW, ag, h, bX, a7, a8, ah, a9, bY, ba, bZ, b0 int32
	var ai, bb, i, b1 int32
	_ = bG
	D = 0
	bc = m.G0
	j = bc - 16
	m.G0 = j
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bd|be != 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bf&1 != 0 {
		goto d
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bg == aj {
		goto l
	}
m:
	m.StepsLeft = b - 1
	x = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bi == 0 {
		i = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al <= 0 {
		i = f
		goto a
	}
	am = al
	F = 0
	an = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bj+F)))
	if ao != 0 {
		goto r
	}
	G = am
s:
	ap = an + 1
	if ap < G {
		am = G
		F = F + 4
		an = ap
		goto q
	}
	i = f
a:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
b:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b1)
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return
n:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
	av = 0
	m.StepsLeft = b - 1
	aw = Fn8750(m, x, l1, av)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	ax = j + 4
	bu = m.G0
	k = bu - 16
	m.G0 = k
	ay = j + 8
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bv <= av {
		goto t
	}
u:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, by)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = k + 16
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bT <= 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bU|bV != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ag != 0 {
		goto v
	}
w:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bX == 0 {
		i = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a7 <= 0 {
		i = h
		goto a
	}
	a8 = a7
	ah = 0
	a9 = D
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(bY+ah)))
	if ba != 0 {
		goto y
	}
	ai = a8
z:
	bb = a9 + 1
	if bb < ai {
		a8 = ai
		ah = ah + 4
		a9 = bb
		goto x
	}
	i = h
	goto a
i:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H != 0 {
		goto A
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bp == 0 {
		i = g
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq <= 0 {
		i = g
		goto a
	}
	ar = aq
	I = 0
	as = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bq+I)))
	if at != 0 {
		goto D
	}
	J = ar
E:
	au = as + 1
	if au < J {
		ar = J
		I = I + 4
		as = au
		goto C
	}
	i = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	m.StepsLeft = b - 1
	Fn8930(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bm|bn != 0 {
		goto b
	}
	goto i
l:
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25857440
	m.StepsLeft = b - 1
	ak = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	if ak == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto i
o:
	if E != 25542640 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto p
H:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto I
r:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = bl
	goto s
A:
	if H != 25542640 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto B
J:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto K
D:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = bs
	goto E
j:
	S = *(*int32)(unsafe.Add(a, uint32(ax)))
	if R == 0 {
		goto L
	}
	T = 0
	U = R
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = 2
	V = base.I32_div_s(T+U, aE)
	aF = *(*int32)(unsafe.Add(a, uint32(bA+V<<(uint(aE)%32))))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	aG = 1
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	r = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if aH&aG != 0 {
		goto N
	}
	if r&1 != 0 {
		u = 255
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if r < 0 {
		goto O
	}
	l = r >> 5
P:
	aI = l & (l >> 31)
	aJ = l - aI
	if l < aJ {
		goto Q
	}
	aK = aJ
R:
	aL = 0
	if aL <= l {
		goto S
	}
	o = aL
T:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	W = base.I32_extend16_s(aH)
	if W&2 != 0 {
		goto U
	}
	X = bC
V:
	if X == 0 {
		goto W
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if W < 0 {
		goto X
	}
	s = W >> 5
Y:
	aM = 0
	if aM < s {
		goto Z
	}
	t = aM
aa:
	bE = base.B2i32(o < t)
	Y = base.B2i32(t < o) - bE
	if o < t {
		goto ab
	}
	Z = t
ac:
	if Z <= 0 {
		u = Y
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if r&2 != 0 {
		goto ad
	}
	aN = bF
ae:
	aO = aI<<1 + aN
	aP = X + s>>31&s<<1
	if aO == aP {
		u = Y
		goto c
	}
	aa = aO
	ab = aP
	aQ = Z + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if aR == aS {
		goto ag
	}
	u = int32(uint32(aR-aS)>>15) | 1
c:
	v = base.I32_extend8_s(u)
k:
	bG = base.B2i32(0 < v)
	if 0 < v {
		goto ah
	}
	ac = V + aG
ai:
	if 0 < v {
		goto aj
	}
	e = U
ak:
	if ac != e {
		T = ac
		U = e
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p <= e {
		C = e
		goto e
	}
	ad = (p - e) & 3
	if ad != 0 {
		goto al
	}
	af = p
am:
	if 4294967292 < uint32(e-p) {
		C = e
		goto e
	}
	a0 = af
	q = af<<2 - 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = bJ + q
	a2 = 8
	w = 4
	bK = *(*int32)(unsafe.Add(a, uint32(a1+w)))
	*(*int32)(unsafe.Add(a, uint32(a1+a2))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = bL + q
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3+w))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = bN + q
	bO = *(*int32)(unsafe.Add(a, uint32(a4-w)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = bP + q
	bQ = *(*int32)(unsafe.Add(a, uint32(a5-a2)))
	*(*int32)(unsafe.Add(a, uint32(a5-w))) = bQ
	a6 = a0 - w
	if e < a6 {
		a0 = a6
		q = q - 16
		goto an
	}
	C = e
e:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bR+C<<2))) = S
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS + 1
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = bz
	goto j
t:
	K = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y < -1 {
		z = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y < L {
		R = y
		goto j
	}
	if 1073741823 < L {
		z = K
		goto g
	}
	az = 1
	aA = L << (uint(az) % 32)
	aB = y + az
	if aB < aA {
		goto ao
	}
	n = aB
ap:
	if 536870911 < uint32(n) {
		z = K
		goto g
	}
	aC = n << 2
	N = 25542640
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == N {
		goto aq
	}
	if n == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bx = Fn1064(m, O, aC)
	a = m.M
	b = m.StepsLeft
	P = bx
as:
	if P != 0 {
		Q = P
		goto f
	}
	z = 7
g:
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	goto u
ao:
	n = aA
	goto ap
aq:
	if n == 0 {
		Q = N
		goto f
	}
	m.StepsLeft = b - 1
	bw = Fn1061(m, aC)
	a = m.M
	b = m.StepsLeft
	P = bw
	goto as
ar:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	Q = N
	goto f
L:
	C = 0
	goto e
N:
	v = base.I32_extend8_s((r ^ -1) & 1)
	goto k
O:
	l = bB
	goto P
Q:
	aK = l
	goto R
S:
	o = aK
	goto T
U:
	X = B + 6
	goto V
W:
	v = base.I32_extend8_s(base.B2i32(o != 0))
	goto k
X:
	s = bD
	goto Y
Z:
	t = s
	goto aa
ab:
	Z = o
	goto ac
ad:
	aN = A + 6
	goto ae
ag:
	aT = 2
	aU = 1
	aV = aQ - aU
	if aU < aV {
		aa = aa + aT
		ab = ab + aT
		aQ = aV
		goto af
	}
	u = Y
	goto c
ah:
	ac = T
	goto ai
aj:
	e = V
	goto ak
al:
	ae = p << 2
	aW = ad
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = bH + ae
	aY = 4
	bI = *(*int32)(unsafe.Add(a, uint32(aX-aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI
	aZ = aW - 1
	if aZ != 0 {
		ae = ae - aY
		aW = aZ
		goto at
	}
	af = p - ad
	goto am
v:
	if ag != 25542640 {
		goto au
	}
av:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto w
au:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto av
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32))(m, ba)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = b0
	goto z
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, d, ag, J, l, ah, v, e, w, ai, aj, ak, K, al, am, L int32
	var an, N, ao, O, n, ap, i, aq, ar, o, P, as, x, at, au, av int32
	var aw, ax, ay, az, y, aA, Q, aB, s, z, R, aC, h, A, aD, aE int32
	var aF, aG, S, t, aH, aI, c, aJ, f, aK, B, g, C, aL, aM, aN int32
	var T, aO, aP, U, aQ, aR, aS, D, aT, V, aU, u, W, aV, X, aW int32
	var j, aX, aY, p, aZ, E, a0, a1, a2, a3, a4, k, q, Y, a5, Z int32
	var F, a6, a7, a8, aa, ab, a9, ac, ba, bb, bc, bd, G, be, r, bf int32
	var ad, H, I, bg, ae, bh int32
	af = m.G0
	d = af - 32
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	J = Fn8596(m, ag, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto l
	}
m:
	n = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < ap {
		h = n
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m.StepsLeft = b - 1
	o = m.T0[ar].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto n
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if as == P {
		goto o
	}
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	m.StepsLeft = b - 1
	Fn8594(m, d+28, av, d+16, d+12, 3, l3)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aw {
		h = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax + 1
	h = n
a:
	m.G0 = d + 32
	if h != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aE {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	m.StepsLeft = b - 1
	S = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l1, 0, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	if S != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aH + 1
h:
	aI = m.G0
	c = aI - 32
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn8596(m, aJ, l1)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto r
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	m.StepsLeft = b - 1
	p = m.T0[aY].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if p == X {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aW
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aZ == 0 {
		goto s
	}
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn8594(m, c+28, a2, c+12, c+8, 3, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < a3 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a4 + 1
c:
	m.StepsLeft = b - 1
	Fn9125(m, l0)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 32
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G != be {
		goto b
	}
	r = G
u:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = bf - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	if ad == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
b:
	m.StepsLeft = b
	return
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = az
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	if Q != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB - 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto x
	}
	z = 1
	R = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R + z
	if R != 0 {
		h = z
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aC + 1
	h = z
	goto a
l:
	l = J
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto z
	}
	if v != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aj != 0 {
		goto d
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	O = Fn8596(m, ao, l1)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		l = O
		goto y
	}
	goto m
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak + K
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = am - K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	if L == 0 {
		goto B
	}
C:
	N = 0
	if base.B2i32(v == N)&base.B2i32(e == al) == N {
		goto d
	}
	goto j
z:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w + 1
	if w == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	if v != 0 {
		goto d
	}
	if e == ai {
		goto j
	}
	goto d
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an - 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	h = n
	goto a
o:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + x
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au + x
	goto p
x:
	h = 1
	goto a
q:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A == aD {
		r = A
		goto u
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a5
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Z != 0 {
		goto D
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6 + F
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a7 + F
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aa = a8
E:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa + ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = a9 - ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	if ac != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba - 1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bb == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto c
r:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		goto G
	}
	if B != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aM == 0 {
		goto f
	}
g:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	if V != 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aU - 1
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if u == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W + 1
	if W != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV + 1
	goto e
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN + T
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = aP - T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	if U == 0 {
		goto I
	}
J:
	if base.B2i32(B == 0)&base.B2i32(g == aO) != 0 {
		goto f
	}
	goto g
G:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C + 1
	if C == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	if B|base.B2i32(g != aL) != 0 {
		goto g
	}
	goto f
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ - 1
	goto J
s:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a0 + E
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1 + E
	goto t
D:
	aa = Z
	goto E
F:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if H != 0 {
		goto K
	}
	I = r
L:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if H != 0 {
		goto M
	}
	ae = 4
N:
	bh = *(*int32)(unsafe.Add(a, uint32(bg+ae)))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	goto w
K:
	I = H
	goto L
M:
	ae = 12
	goto N
}
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, a1, c, a2, a3, a4, a5, S, B, a6, T, a7, a8, a9, l int32
	var C, ba, D, j, U, V, bb, E, W, f, r, F, g, bc, k, G int32
	var X, Y, bd, Z, n, s, be, aa, ab, ac, ad, t, u, o, p, ae int32
	var af, bf, ag, H, bg, bh, bi, I, bj, bk, bl, bm, ah, J, bn, ai int32
	var h, aj, ak, al, am, K, an, ao, v, bo, ap, aq, w, bp, ar, as int32
	var at, bq, br, bs, bt, au, bu, av, bv, aw, L, ax, d, bw, N, ay int32
	var bx, by, bz, bA, bB, az, bC, aA, bD, bE, aB, bF, O, bG, bH, P int32
	var bI, bJ, bK, aC, bL, bM, aD, bN, bO, x, bP, aE, aF, aG, bQ, aH int32
	var Q, bR, aI, i, aJ, aK, aL, aM, R, aN, aO, y, bS, aP, aQ, z int32
	var aR, aS, bT, aT, aU, bU, bV, bW, bX, aV, bY, aW, bZ, aX, b0, b1 int32
	var b2, q, b3, b4, aY, b5, aZ, b6, a0 int32
	_, _, _, _, _, _ = a8, bk, bx, by, bE, bO
	A = l4
	e = 0
	a1 = m.G0
	c = a1 - 144
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = e
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25837860
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	S = Fn8593(m, a5, l3)
	a = m.M
	b = m.StepsLeft
	if S == e {
		goto o
	}
	B = 1
	if int32(base.Ui32(int32(7847))>>(uint(l1)%32))&B == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[75])))
	T = S + a6<<6
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if uint32(a7) < 32 {
		l = B
		goto f
	}
	m.StepsLeft = b - 1
	a8 = Fn8750(m, c+72, T, 0)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if 31 < uint32(a9) {
		aG = l3
		goto q
	}
	l = B
f:
	C = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if D < C {
		goto r
	}
	j = D >> 5
s:
	if j <= 0 {
		goto k
	}
	U = 2
	V = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(U)%32))+uint32(_consts[76])))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if D&U != 0 {
		goto t
	}
	E = bb
u:
	W = 0
	f = W
	r = W
	F = C
	g = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(j) {
		goto w
	}
	k = 65535
x:
	G = g & 65535
	X = 0
	if base.B2i32(G == k)|base.B2i32(F <= X) == X {
		goto y
	}
	n = F
z:
	if k == 39 {
		goto A
	}
	if r != 0 {
		t = f
		u = 1
		o = n
		p = g
		goto g
	}
	if 127 < uint32(k) {
		goto B
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))))
	if aa != 0 {
		goto C
	}
	ab = g
D:
	ac = ab
	ad = base.B2i32(aa != 0)
E:
	t = f
	u = 0
	o = ad + n
	p = ac
g:
	ae = t + 1
	if ae < j {
		f = ae
		r = u
		F = o
		g = p
		goto v
	}
	if o <= 0 {
		goto k
	}
	af = p & 65535
	if uint32(af) <= 127 {
		goto F
	}
	ag = -1
G:
	if V <= ag {
		H = 0
		goto l
	}
k:
	H = 1
l:
	if H != 0 {
		q = e
		goto c
	}
	if l1 == 9 {
		goto H
	}
	if l5 == 0 {
		x = l3
		goto h
	}
	L = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(L)%32))+uint32(_consts[78]))))
	d = 0
	m.StepsLeft = b - 1
	bw = Fn8750(m, l5, l2, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn8750(m, l6, l3, d)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ax)
	ay = c + 8
	m.StepsLeft = b - 1
	bx = Fn8759(m, bw, d, d, ay, d, L)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ax)
	m.StepsLeft = b - 1
	by = Fn8759(m, N, d, d, ay, d, L)
	a = m.M
	b = m.StepsLeft
	if l == d {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	az = Fn8593(m, bB, N)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto d
	}
	if int32(base.Ui32(int32(7847))>>(uint(l1)%32))&1 == 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[75])))
	aA = az + bC<<6
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
	if uint32(bD) < 32 {
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn8750(m, c+72, aA, 0)
	a = m.M
	b = m.StepsLeft
d:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if A|base.B2i32(31 < uint32(aB)) != 0 {
		aE = l3
		aF = aB
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	O = Fn9272(m, bF, N, c+143)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		x = l3
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if bG == 255 {
		x = l3
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = c + 136
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 < bI {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	aC = Fn8593(m, bK, O)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 < bL {
		goto a
	}
	if int32(base.Ui32(int32(32423))>>(uint(l1)%32))&1&base.B2i32(uint32(l1) <= 14) == 0 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[79])))
	aD = aC + bM<<6
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+4)))
	if uint32(bN) < 32 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn8750(m, c+72, aD, 0)
	a = m.M
	b = m.StepsLeft
a:
	x = O
h:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	aE = x
	aF = bP
J:
	if uint32(aF) < 32 {
		q = e
		goto c
	}
	aG = aE
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+132)))
	if aH&2 != 0 {
		goto L
	}
	Q = bQ
M:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aI = base.I32_extend16_s(aH)
	if aI < 0 {
		goto N
	}
	i = aI >> 5
O:
	aJ = i & (i >> 31)
	aK = i - aJ
	if i < aK {
		goto P
	}
	aL = aK
Q:
	aM = 0
	if aM <= i {
		goto R
	}
	R = aM
S:
	if R <= 0 {
		z = e
		goto m
	}
	aN = 1
	aO = R << (uint(aN) % 32)
	y = Q + aJ<<(uint(aN)%32)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bS == 74 {
		z = y
		goto m
	}
	aP = 2
	aQ = aO - aP
	if aQ != 0 {
		aO = aQ
		y = y + aP
		goto T
	}
	z = 0
m:
	aR = base.B2i32(z != 0) & base.B2i32(z-Q != -2)
	aS = int32(*(*int8)(unsafe.Add(a, uint32(c)+143)))
	if aR|aS != 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0)+68)))
	m.StepsLeft = b - 1
	Fn9215(m, l0, l1, c+72, b1)
	a = m.M
	b = m.StepsLeft
e:
	if l5 == 0 {
		goto b
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if 31 < uint32(b2) {
		q = 1
		goto c
	}
b:
	q = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25837860
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b3&4 == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aY = b4 - 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a0 = b6 - 4
	if a0 == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = c + 144
	m.StepsLeft = b
	return q
o:
	l = 1
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 1
	l = 0
	goto f
r:
	j = ba
	goto s
t:
	E = l3 + 6
	goto u
w:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(E+f<<1))))
	k = bc
	goto x
y:
	Y = 0
	if uint32(G) <= 127 {
		goto V
	}
	Z = -1
W:
	if V <= Z {
		H = Y
		goto l
	}
	n = Y
	goto z
V:
	bd = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[80])))
	Z = bd
	goto W
A:
	s = f + 1
	if base.B2i32(j <= s)|base.B2i32(uint32(j) <= uint32(s)) != 0 {
		goto X
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(E+s<<1))))
	if be == 39 {
		t = s
		u = r
		o = n
		p = g
		goto g
	}
X:
	t = f
	u = base.B2i32(r == 0)
	o = n
	p = g
	goto g
B:
	ac = g
	ad = 0
	goto E
C:
	ab = k
	goto D
F:
	bf = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[80])))
	ag = bf
	goto G
H:
	if l == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.StepsLeft = b - 1
	I = Fn8593(m, bi, l3)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto j
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(I)+324)))
	if uint32(bj) < 32 {
		goto j
	}
	m.StepsLeft = b - 1
	bk = Fn8750(m, c+72, I+320, 0)
	a = m.M
	b = m.StepsLeft
j:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if uint32(bl) < 32 {
		q = e
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+132)))
	if ah&2 != 0 {
		goto Y
	}
	J = bm
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ai = base.I32_extend16_s(ah)
	if ai < 0 {
		goto aa
	}
	h = ai >> 5
ab:
	aj = h & (h >> 31)
	ak = h - aj
	if h < ak {
		goto ac
	}
	al = ak
ad:
	am = 0
	if am <= h {
		goto ae
	}
	K = am
af:
	if K <= 0 {
		w = e
		goto n
	}
	an = 1
	ao = K << (uint(an) % 32)
	v = J + aj<<(uint(an)%32)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bo == 74 {
		w = v
		goto n
	}
	ap = 2
	aq = ao - ap
	if aq != 0 {
		ao = aq
		v = v + ap
		goto ag
	}
	w = 0
n:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bp)
	ar = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	as = 0
	at = c + 8
	m.StepsLeft = b - 1
	Fn9216(m, l2, l3, c+72, A, base.B2i32(w != as)&base.B2i32(w-J != -2), at)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq)+68)))
	m.StepsLeft = b - 1
	Fn9215(m, l0, 9, at, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bs&4 == as {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = bt - 4
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bu - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = bv - 4
	if aw == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto b
Y:
	J = l0 + 134
	goto Z
aa:
	h = bn
	goto ab
ac:
	al = h
	goto ad
ae:
	K = al
	goto af
I:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 1
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto a
L:
	Q = l0 + 134
	goto M
N:
	i = bR
	goto O
P:
	aL = i
	goto Q
R:
	R = aL
	goto S
U:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bT)
	aT = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	aU = c + 8
	m.StepsLeft = b - 1
	Fn9216(m, l2, aG, c+72, aS, aR, aU)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU)+68)))
	m.StepsLeft = b - 1
	Fn9215(m, l0, l1, aU, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bW&4 == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = bX - 4
	bY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = bZ - 4
	if aX == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var n, g, v, Q, w, x, R, be, y, S, T, U, V, W, X, c int32
	var d, Y, bf, Z, bg, aa, bh, ab, bi, ac, bj, ad, bk, ae, bl, af int32
	var bm, o, ag, bn, bo, bp, bq, ah, p, q, ai, aj, ak, z, al, br int32
	var A, am, bs, bt, h, an, ao, bu, ap, aq, bv, ar, as, bw, at, au int32
	var bx, av, r, aw, ax, ay, az, aA, aB, B, aC, by, aD, C, aE, aF int32
	var aG, aH, j, D, aI, k, l, E, aJ, aK, aL, i, aM, aN, aO, F int32
	var aP, G, H, bz, aQ, aR, aS, aT, aU, aV, s, e, f, aW, bA, aX int32
	var bB, aY, bC, aZ, bD, a0, bE, a1, bF, a2, bG, t, bH, a3, a4, bI int32
	var I, bJ, a5, J, bK, u, a6, a7, a8, bL, a9, bM, bN, K, ba, L int32
	var N, bb, O, bO, P, bc, bd, bP, bQ, bR int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = l3 - n
	if g <= 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp + g
	bq = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bq | 2048
	ah = 1
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p <= ah {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	if n < 0 {
		goto b
	}
	q = ah
i:
	if g == 1 {
		j = l2
		D = q
		aI = 0
		goto j
	}
	ai = l3 + (n ^ -1)
	aj = 3
	ak = ai & aj
	if uint32(aj) <= uint32(g-2) {
		goto k
	}
	az = l2
	aA = q
l:
	aB = ak
	B = az
	aC = aA
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if by != 0 {
		goto n
	}
	C = aC
o:
	aE = 1
	aF = aB - aE
	if aF != 0 {
		aB = aF
		B = B + aE
		aC = C
		goto m
	}
	aG = C
p:
	aH = g - 1
	j = l2 + aH
	D = aG
	aI = aH
j:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g - aI
	E = l - 1
	if E == 0 {
		goto q
	}
	a4 = E << 2
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[81])))
	I = int32(uint32(bI*int32(uint32(k)>>(uint(E)%32))) >> 17)
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[82])))
	if k != I*bJ {
		goto r
	}
	a5 = D
s:
	J = int32(uint32(I*6554) >> 16)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I+J*-10)+uint32(_consts[83]))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a5 + bK
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	a6 = 1 - l
	if u-a6 <= 0 {
		goto a
	}
	a7 = 1
	a8 = 2
	bL = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(a8)%32))+uint32(_consts[82])))
	a9 = l << (uint(a8) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[81])))
	K = j + a7
	ba = J
	L = l0 + 9
	N = u - a7
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	O = int32(uint32(int32(uint32(bb)>>(uint(l)%32))*bN) >> 17)
	bO = ba + (bb-O*bM)*bL
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bO)
	if N <= 0 {
		goto a
	}
	P = 1
	bc = L + P
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(O)
	bd = N - P
	if 0 < l+bd {
		K = K + P
		ba = O
		L = bc
		N = bd
		goto t
	}
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bQ == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bR | 32
d:
	m.StepsLeft = b
	return
g:
	v = l0 + 9
	if l2 != v {
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bn == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bo | 2080
	m.StepsLeft = b
	return
u:
	if l3 <= 0 {
		goto e
	}
	Q = l3 & 7
	if Q == 0 {
		goto w
	}
	w = l2
	x = v
	R = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(be)
	y = 1
	S = w + y
	T = x + y
	U = R - y
	if U != 0 {
		w = S
		x = T
		R = U
		goto x
	}
	V = S
	W = T
	X = l3 & -8
y:
	if uint32(l3) < 8 {
		goto e
	}
	c = V
	d = W
	Y = X + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bf)
	Z = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+Z))))
	*(*uint8)(unsafe.Add(a, uint32(d+Z))) = uint8(bg)
	aa = 2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+aa))))
	*(*uint8)(unsafe.Add(a, uint32(d+aa))) = uint8(bh)
	ab = 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	*(*uint8)(unsafe.Add(a, uint32(d+ab))) = uint8(bi)
	ac = 4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ac))))
	*(*uint8)(unsafe.Add(a, uint32(d+ac))) = uint8(bj)
	ad = 5
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(bk)
	ae = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint8)(unsafe.Add(a, uint32(d+ae))) = uint8(bl)
	af = 7
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	*(*uint8)(unsafe.Add(a, uint32(d+af))) = uint8(bm)
	o = 8
	ag = Y - o
	if o < ag {
		c = c + o
		d = d + o
		Y = ag
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	goto v
w:
	V = l2
	W = v
	X = l3
	goto y
k:
	h = l2
	an = q
	ao = ai & -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bu != 0 {
		goto B
	}
	aq = an
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if bv != 0 {
		goto D
	}
	as = aq
E:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if bw != 0 {
		goto F
	}
	au = as
G:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if bx != 0 {
		goto H
	}
	r = au
I:
	aw = 4
	ax = h + aw
	ay = ao - aw
	if ay != 0 {
		h = ax
		an = r
		ao = ay
		goto A
	}
	if ak == 0 {
		aG = r
		goto p
	}
	az = ax
	aA = r
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bt)
	m.StepsLeft = b
	return
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bs | 32
	goto f
J:
	if p == 1 {
		goto b
	}
	if 0 < l3 {
		goto K
	}
L:
	if p == 0 {
		goto f
	}
	goto b
h:
	if n < 0 {
		goto J
	}
	q = p
	goto i
K:
	z = l2
	al = l3 + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br != 0 {
		goto N
	}
	A = 1
	am = al - A
	if A < am {
		z = z + A
		al = am
		goto M
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
B:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	aq = ap
	goto C
D:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	as = ar
	goto E
F:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = at
	au = at
	goto G
H:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	r = av
	goto I
n:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD
	C = aD
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bP)
	goto a
q:
	if 5 <= uint32(k) {
		goto O
	}
	if k == 0 {
		goto P
	}
	aL = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL
P:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aM = l0 + 9
	aN = i & 7
	if aN == 0 {
		goto R
	}
	aO = j
	F = aM
	aP = aN
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = aO + G
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bz)
	aQ = F + G
	aR = aP - G
	if aR != 0 {
		aO = H
		F = aQ
		aP = aR
		goto S
	}
	aS = H
	aT = aQ
	aU = i & -8
T:
	if uint32(i) < 8 {
		goto a
	}
	aV = aU + 8
	s = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aT + s
	f = aS + s
	aW = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f+aW))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bA)
	aX = 2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+aX))))
	*(*uint8)(unsafe.Add(a, uint32(e+aW))) = uint8(bB)
	aY = 3
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+aX))) = uint8(bC)
	aZ = 4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(e+aY))) = uint8(bD)
	a0 = 5
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint8)(unsafe.Add(a, uint32(e+aZ))) = uint8(bE)
	a1 = 6
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	*(*uint8)(unsafe.Add(a, uint32(e+a0))) = uint8(bF)
	a2 = 7
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f+a2))))
	*(*uint8)(unsafe.Add(a, uint32(e+a1))) = uint8(bG)
	t = 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	*(*uint8)(unsafe.Add(a, uint32(e+a2))) = uint8(bH)
	a3 = aV - t
	if t < a3 {
		aV = a3
		s = s + t
		goto U
	}
	goto a
O:
	aJ = 5
	if k != aJ {
		goto V
	}
	aK = D + aJ
W:
	aL = aK
	goto Q
V:
	aK = 7
	goto W
R:
	aS = j
	aT = aM
	aU = i
	goto T
r:
	a5 = 1
	goto s
}
func Fn9938(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aP, c, aQ, aR, T, u, U, o, V, W, v, aS, aT, aU, aV int32
	var aW, X, w, aX, aY, aZ, a0, a1, a2, a3, a4, Y, a5, a6, a7, x int32
	var Z, a8, h, i, p, y, aa, ab, ac, q, j, ad, z, ae, af, r int32
	var ag, ah, s, ai, A, a9, ba, bb, bc, bd, aj, B, be, bf, bg, bh int32
	var bi, ak, bj, al, k, t, bk, l, am, C, an, ao, ap, aq, ar, e int32
	var f, as, bl, at, bm, D, E, bn, F, au, bo, av, bp, aw, ax, G int32
	var H, I, ay, az, aA, J, aB, K, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, L, bA, bB, bC, bD, bE, N, bF, bG, aC, bH, bI, aD, bJ int32
	var aE, bK, aF, bL, bM, aG, bN, aH, bO, aI, aJ, n, aK, aL, O, bP int32
	var bQ, bR, bS, bT, aM, P, bU, bV, bW, bX, bY, d int32
	var Q, aN, bZ, aO, b0 float64
	var b1, b2, b3, b4, b5, R, b6, b7, b8, b9, ca, S int64
	g = 0
	aP = m.G0
	c = aP - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if aQ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	m.StepsLeft = b - 1
	Fn9937(m, l0, c+140)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T
	if 0 < T {
		d = g
		goto a
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u == 0 {
		goto e
	}
	U = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Q = *(*float64)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(l2 == U)|base.F64_ne(Q, l1) == U {
		goto l
	}
	if base.F64_ge(l1, Q) == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, float64, int32, int32) int32)(m, Y, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = a7
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return d
j:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aR <= 0 {
		goto k
	}
	d = g
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if x == 0 {
		d = g
		goto a
	}
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	p = base.I32_extend16_s(a8+(h+i)) - 1
	y = base.I32_extend16_s(p)
	if y < Z {
		ag = y
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = p
	j = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend16_s(q) < i {
		goto n
	}
	z = base.I32_extend16_s(q - i)
	if z < h {
		goto o
	}
	ae = ac + base.I32_extend16_s(z-h)<<3
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(ae+4))))
	R = b4<<32 | b5
g:
	aN = base.F64_mul(base.F64_convert_i64_s(R), float64(1000))
	af = 0
	if base.F64_gt(l1, aN)|base.B2i32(base.B2i32(l2 != 0)|base.F64_ne(l1, aN) == af) == af {
		goto p
	}
	if p != j {
		goto q
	}
r:
	aJ = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if n == aJ {
		d = aJ
		goto a
	}
	aK = 1
	if n == l3 {
		d = aK
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = b0
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if O != 0 {
		goto s
	}
t:
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bT
	aM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if P != 0 {
		goto u
	}
v:
	bW = *(*int32)(unsafe.Add(a, uint32(aM)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	m.StepsLeft = b - 1
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bY
	d = aK
	goto a
l:
	V = 1
	if l3 == o {
		d = V
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = Q
	W = *(*int32)(unsafe.Add(a, uint32(o)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v != 0 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aW
	X = *(*int32)(unsafe.Add(a, uint32(o)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if w != 0 {
		goto y
	}
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = a1
	d = V
	goto a
w:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	goto z
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak+j))))
	al = 2
	k = *(*int32)(unsafe.Add(a, uint32(x+bj<<(uint(al)%32))))
	t = j + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ak+t))))
	l = *(*int32)(unsafe.Add(a, uint32(x+bk<<(uint(al)%32))))
	if base.I32_extend16_s(t) < i {
		goto A
	}
	C = base.I32_extend16_s(t - i)
	if C < h {
		goto B
	}
	an = ac + base.I32_extend16_s(C-h)<<3
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(an+4))))
	S = b9<<32 | ca
h:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ao)
	ap = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	aO = base.F64_mul(base.F64_convert_i64_s(S), float64(1000))
	aq = 4
	ar = 0
	m.StepsLeft = b - 1
	e = Fn8750(m, c+76, k+aq, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8750(m, c+12, l+aq, ar)
	a = m.M
	b = m.StepsLeft
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if as&1 != 0 {
		goto C
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if at&1 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = base.I32_extend16_s(as)
	if D < 0 {
		goto D
	}
	E = D >> 5
E:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = base.I32_extend16_s(at)
	if F < 0 {
		goto F
	}
	au = F >> 5
G:
	if E != au {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&2 != 0 {
		goto H
	}
	av = bo
I:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if F&2 != 0 {
		goto J
	}
	aw = bp
K:
	ax = E << 1
	G = 0
	if ax == G {
		K = G
		goto i
	}
	H = av
	I = aw
	ay = ax
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if az == aA {
		goto M
	}
	K = az - aA
i:
	if K != 0 {
		goto b
	}
N:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+68))
	br = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if bq != br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bs != bt {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, aO, 0, l3)
	a = m.M
	b = m.StepsLeft
	aC = bw
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH&4 == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = bI - 4
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = bK - 4
	if aF == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bL&4 == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = bM - 4
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = bO - 4
	if aI == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
d:
	d = aC
	goto a
f:
	if p == ag {
		goto r
	}
	ah = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l3 == s {
		d = ah
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = bZ
	ai = *(*int32)(unsafe.Add(a, uint32(s)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if A != 0 {
		goto P
	}
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bd
	aj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if B != 0 {
		goto R
	}
S:
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bi
	d = ah
	goto a
n:
	ad = aa + j<<3
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(ad+4))))
	R = b1<<32 | b2
	goto g
o:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(ab+z<<2))))
	R = b3
	goto g
p:
	r = base.I32_extend16_s(q - 1)
	if r < Z {
		ag = r
		goto f
	}
	q = r
	j = r
	goto m
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	goto S
A:
	am = aa + t<<16>>13
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(am+4))))
	S = b6<<32 | b7
	goto h
B:
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(ab+C<<2))))
	S = b8
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = aO
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if L != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bz
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.StepsLeft = b - 1
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if N != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bE
	aC = 1
	goto O
C:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bl&1 != 0 {
		goto N
	}
	goto b
D:
	E = bm
	goto E
F:
	au = bn
	goto G
H:
	av = e + 6
	goto I
J:
	aw = f + 6
	goto K
M:
	J = 1
	aB = ay - J
	if aB != 0 {
		H = H + J
		I = I + J
		ay = aB
		goto L
	}
	K = G
	goto i
T:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	goto W
s:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn9971(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var W, X, h, aC, o, b, Y, p, Z, z, q, aa, A, ab, aD, ac int32
	var l, e, ad, aE, r, ae, s, af, B, c, k, C, D, i, aF, t int32
	var E, ag, F, aG, ah, aH, ai, u, aI, G, H, I, v, J, aj, K int32
	var aJ, ak, aK, w, aL, L, N, O, P, aM, al, aN, n, aO, Q, aP int32
	var x, aQ, aR, aS, j, f, g, am, an, aT, R, ao, aU, y, ap, aq int32
	var S, T, ar, as, at, au, aV, aW, aX, av, aY, aw, aZ, ax, U, V int32
	var ay, a0, az, a1, aA, a2, aB, a3 int32
	var a4 int64
	_ = aV
	W = 0
	X = m.G0
	h = X + -64
	m.G0 = h
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W < aC {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	Z = p >> 5
	if p < 0 {
		goto l
	}
	z = Z
m:
	if z <= o {
		c = o
		k = p
		C = Y
		D = Z
		goto f
	}
	q = o
	aa = p
	A = o << 1
	ab = z
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(ab) <= uint32(q) {
		e = W
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa&2 != 0 {
		goto o
	}
	ac = aD
p:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(ac+A))))
	if uint32((l-48)&65535) < 10 {
		goto q
	}
	if uint32((l-97)&65535) < 26 {
		goto r
	}
	if l == 32 {
		goto s
	}
	switch l - 33 {
	case 0:
		goto t
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 29, 30:
		goto g
	case 4:
		goto u
	case 11:
		goto v
	case 13:
		goto w
	case 25:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	case 31:
		e = 6
		goto a
	default:
	}
	if l != 126 {
		goto A
	}
	e = 18
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = q
	k = ad
	C = aE
	D = ad >> 5
f:
	if k < 0 {
		goto B
	}
	i = D
C:
	if i <= c {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	switch aF - 1 {
	case 0:
		goto E
	case 1, 2, 4, 5, 8, 12, 15, 17:
		goto F
	default:
	case 6:
		goto G
	case 9:
		goto H
	case 16:
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65792
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = c + 1
	f = aS
	g = aR
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(am)
	an = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if R&am != 0 {
		goto J
	}
	ao = aT
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R < 0 {
		goto L
	}
	y = R >> 5
M:
	if g < y {
		goto N
	}
	ap = y
O:
	aq = 0
	if aq <= g {
		goto P
	}
	S = aq
Q:
	T = j - g
	ar = y - S
	if T < ar {
		goto R
	}
	as = ar
S:
	at = 0
	if at <= T {
		goto T
	}
	au = at
U:
	m.StepsLeft = d - 1
	aV = Fn8759(m, h, an, an, ao, S, au)
	a = m.M
	d = m.StepsLeft
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aW&4 == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = aX - 4
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = aY - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ax = aZ - 4
	if ax == 25542640 {
		goto d
	}
	m.StepsLeft = d - 1
	Fn1062(m, ax)
	a = m.M
	d = m.StepsLeft
d:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(U)
	V = base.I32_extend16_s(U)
	if U&2 != 0 {
		goto V
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	if 0 <= V {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
e:
	m.G0 = h - -64
	m.StepsLeft = d
	return
l:
	z = Y
	goto m
W:
	c = r
	k = s
	C = ae
	D = af
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 4
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	af = s >> 5
	if s < 0 {
		goto X
	}
	B = af
Y:
	if r < B {
		q = r
		aa = s
		A = A + 2
		ab = B
		goto n
	}
	goto W
o:
	ac = b + 6
	goto p
q:
	e = 1
	goto a
r:
	e = 10
	goto a
u:
	e = 13
	goto a
z:
	e = 16
	goto a
t:
	e = 17
	goto a
v:
	e = 2
	goto a
w:
	e = 7
	goto a
y:
	e = 3
	goto a
x:
	e = 5
	goto a
g:
	e = 0
	goto a
A:
	if l != 8230 {
		goto g
	}
	e = 9
	goto a
X:
	B = ae
	goto Y
B:
	i = C
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 30
	goto e
G:
	n = c + 1
	if base.B2i32(i <= n)|base.B2i32(uint32(i) <= uint32(n)) != 0 {
		j = n
		f = b
		g = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&2 != 0 {
		goto Z
	}
	Q = aO
aa:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))))
	if aP != 46 {
		j = n
		f = b
		g = c
		goto b
	}
	x = c + 2
	if base.B2i32(i <= x)|base.B2i32(uint32(i) <= uint32(x)) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 8
	j = x
	f = b
	g = c
	goto b
I:
	P = c + 1
	if uint32(i) <= uint32(P) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&2 != 0 {
		goto ad
	}
	al = aM
ae:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1+al))))
	if aN != 61 {
		goto h
	}
	j = c + 2
	f = b
	g = c
	goto b
F:
	j = c + 1
	f = b
	g = c
	goto b
H:
	v = c + 1
	if base.B2i32(i <= v)|base.B2i32(uint32(i) <= uint32(v)) != 0 {
		O = v
		goto i
	}
	J = v
	aj = k
	K = c<<1 + 2
af:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj&2 != 0 {
		goto ag
	}
	ak = aJ
ah:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ak+K))))
	if 25 < uint32((aK-97)&65535) {
		O = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 10
	w = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if L < 0 {
		goto ai
	}
	N = L >> 5
aj:
	if base.B2i32(w < N)&base.B2i32(uint32(w) < uint32(N)) != 0 {
		J = w
		aj = L
		K = K + 2
		goto af
	}
	O = w
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 10
	j = O
	f = b
	g = c
	goto b
E:
	t = c + 1
	if base.B2i32(i <= t)|base.B2i32(uint32(i) <= uint32(t)) != 0 {
		I = t
		goto j
	}
	E = t
	ag = k
	F = c<<1 + 2
ak:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag&2 != 0 {
		goto al
	}
	ah = aG
am:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ah+F))))
	if 9 < uint32((aH-48)&65535) {
		I = E
		goto j
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ai
	u = E + ai
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if G < 0 {
		goto an
	}
	H = G >> 5
ao:
	if base.B2i32(u < H)&base.B2i32(uint32(u) < uint32(H)) != 0 {
		E = u
		ag = G
		F = F + 2
		goto ak
	}
	I = u
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	j = I
	f = b
	g = c
	goto b
al:
	ah = b + 6
	goto am
an:
	H = aI
	goto ao
ag:
	ak = b + 6
	goto ah
ai:
	N = aL
	goto aj
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	j = P
	f = b
	g = c
	goto b
ad:
	al = b + 6
	goto ae
Z:
	Q = b + 6
	goto aa
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 9
	j = c + 3
	f = b
	g = c
	goto b
ab:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Q+x<<1))))
	if aQ == 46 {
		goto ap
	}
	goto ac
J:
	ao = f + 6
	goto K
L:
	y = aU
	goto M
N:
	ap = g
	goto O
P:
	S = ap
	goto Q
R:
	as = T
	goto S
T:
	au = as
	goto U
V:
	if l0+12 == h {
		goto k
	}
	ay = V >> 5 << 1
	if ay == 0 {
		goto k
	}
	base.MemoryCopy(m, l0+18, X+-58, ay)
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	if V&4 == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = a2 - 4
	if aB == 25542640 {
		goto c
	}
	m.StepsLeft = d - 1
	Fn1062(m, aB)
	a = m.M
	d = m.StepsLeft
	goto c
}
func Fn10689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, d, v, ai, F, G, o, a9, ba, p, aj, bb, bc, g, bd, H int32
	var ak, be, al, w, am, bf, x, an, bg, f, ao, q, ap, bh, bi, y int32
	var bj, aq, I, bk, J, bl, bm, ar, as, K, bn, L, bo, at, N, au int32
	var O, z, P, av, bp, Q, h, aw, ax, r, R, ay, S, T, az, aA int32
	var U, V, i, bq, aB, aC, aD, aE, aF, s, aG, br, aH, aI, aJ, t int32
	var aK, aL, bs, bt, bu, bv, u, aM, j, k, bw, A, bx, c, aN, by int32
	var bz, bA, B, W, X, bB, aO, l, aP, Y, Z, bC, bD, aa, C, aQ int32
	var aR, aS, aT, bE, e, bF, bG, D, ab, ac, bH, aU, n, aV, ad, ae int32
	var bI, bJ, af, E, aW, aX, aY, aZ, bK, bL, a0, bM, a1, bN, a2, bO int32
	var bP, a3, bQ, a4, bR, a5, a6, ag, a7, ah, bS, bT int32
	_ = bj
	a8 = m.G0
	d = a8 - 80
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v != 0 {
		goto s
	}
t:
	m.G0 = d + 80
	m.StepsLeft = b
	return
s:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 0 < ai {
		goto u
	}
	ah = v
v:
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.StepsLeft = b - 1
	m.T0[bT].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto t
u:
	F = v
	G = ai
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < G {
		goto x
	}
	p = 0
y:
	aj = o | 1
	if aj < G {
		goto z
	}
	g = 0
A:
	bd = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	if p != 0 {
		goto B
	}
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bf)
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	x = d + 16
	an = 0
	bg = m.G0
	f = bg + -64
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == an {
		goto D
	}
	ap = ao
E:
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bi != 0 {
		goto F
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	K = base.I32_extend16_s(as)
	if as&17 != 0 {
		L = 0
		goto k
	}
	if K&2 != 0 {
		L = d + 22
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	L = bn
k:
	bo = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if K < 0 {
		goto G
	}
	at = K >> 5
H:
	N = ap
	au = L
	O = at
I:
	if 0 < O {
		goto J
	}
	j = N
K:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bw {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 0 {
		goto M
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if bx != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if k != 0 {
		goto Q
	}
R:
	if c == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bK&4 == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = bL - 4
	bM = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = bM - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = bN - 4
	if a2 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bO&4 == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a3 = bP - 4
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = bR - 4
	if a5 == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
d:
	a6 = o + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a6 < a7 {
		F = ag
		G = a7
		o = a6
		goto w
	}
	ah = ag
	goto v
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+o<<2)))
	p = ba
	goto y
z:
	bb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+aj<<2)))
	g = bc
	goto A
B:
	H = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = H + 2
	be = int32(*(*uint16)(unsafe.Add(a, uint32(H+p))))
	if be != 0 {
		H = ak
		goto S
	}
	al = 1
	w = (ak - 2) >> (uint(al) % 32)
	if w <= 1023 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	am = 65512
U:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w + al
	goto C
T:
	am = w<<5 | 8
	goto U
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 512
	m.StepsLeft = b - 1
	q = Fn1061(m, 6144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(q))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		ap = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
F:
	m.StepsLeft = b - 1
	y = Fn8750(m, f, x, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn8793(m, y)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	I = base.I32_extend16_s(aq)
	if aq&17 != 0 {
		J = 0
		goto l
	}
	if I&2 != 0 {
		J = y + 6
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	J = bk
l:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if I < 0 {
		goto V
	}
	ar = I >> 5
W:
	N = bl
	au = J
	O = ar
	goto I
V:
	ar = bm
	goto W
G:
	at = bo
	goto H
J:
	z = N
	P = an
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av < bp {
		u = av
		goto e
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(au+P<<1))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if aw == 0 {
		goto Y
	}
	R = aw
	S = 0
	r = R
	ay = S
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = h + r&65535*12
	az = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if Q == az {
		u = T
		goto e
	}
	if uint32(Q) < uint32(az) {
		U = ay
		V = r
		goto m
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T)+8)))
	if aA != 0 {
		R = aA
		S = r
		r = R
		ay = S
		goto Z
	}
	U = r
	V = 0
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != bq {
		goto aa
	}
	if i != 65535 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	u = 0
e:
	aM = P + 1
	if aM != O {
		z = u
		P = aM
		goto X
	}
	j = u
	goto K
Y:
	ax = 0
	U = ax
	V = ax
	goto m
n:
	t = aH + aI*12
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Q)
	aL = U & 65535
	if aL == aK {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(bt+aL*12)+8)) = uint16(bu)
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bv + 1
	u = t
	goto e
aa:
	aH = h
	aI = i
	aJ = z
	goto n
o:
	aG = i * 12
	if aG != 0 {
		goto af
	}
ag:
	if h != 25542640 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = s
	aI = br
	aJ = s + (z - h)
	goto n
ab:
	aB = 64535
	if aB <= i {
		goto aj
	}
	aC = i
ak:
	aD = aC + 1000
	aE = aD * 12
	if aE == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	aF = Fn1061(m, aE)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		s = aF
		goto o
	}
	goto ac
aj:
	aC = aB
	goto ak
al:
	s = 25542640
	goto o
af:
	base.MemoryCopy(m, s, h, aG)
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto ai
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+6)) = uint16(bs)
	goto ae
L:
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	goto a
p:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bF != 0 {
		goto am
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bG <= 0 {
		goto an
	}
f:
	goto a
N:
	e = A
	goto p
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	if k != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bA <= 0 {
		goto aq
	}
c:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	e = c
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	m.StepsLeft = b - 1
	aN = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	if aN != 0 {
		goto ao
	}
	goto P
Q:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto R
ap:
	m.StepsLeft = b - 1
	Fn8933(m, c, A, l1)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT+aR<<2))) = A
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = aQ
	aS = aQ + 1
	aT = C
	goto q
aq:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B <= -2 {
		goto g
	}
	W = B + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B < X {
		goto ar
	}
	if 1073741824 <= X {
		goto g
	}
	aO = X << 1
	if W < aO {
		goto as
	}
	l = W
at:
	if 536870912 <= uint32(l) {
		goto g
	}
	aP = l << 2
	Y = 25542640
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == Y {
		goto au
	}
	if l == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	bD = Fn1064(m, Z, aP)
	a = m.M
	b = m.StepsLeft
	aa = bD
aw:
	if aa != 0 {
		C = aa
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = B
	aS = W
	aT = bB
	goto q
as:
	l = aO
	goto at
au:
	if l == 0 {
		C = Y
		goto h
	}
	m.StepsLeft = b - 1
	bC = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	aa = bC
	goto aw
av:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	C = Y
	goto h
am:
	m.StepsLeft = b - 1
	Fn8933(m, e, g, l1)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ+aX<<2))) = g
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = aW
	aY = aW + 1
	aZ = E
	goto r
an:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D <= -2 {
		goto i
	}
	ab = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D < ac {
		goto ax
	}
	if 1073741824 <= ac {
		goto i
	}
	aU = ac << 1
	if ab < aU {
		goto ay
	}
	n = ab
az:
	if 536870912 <= uint32(n) {
		goto i
	}
	aV = n << 2
	ad = 25542640
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae == ad {
		goto aA
	}
	if n == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	bJ = Fn1064(m, ae, aV)
	a = m.M
	b = m.StepsLeft
	af = bJ
aC:
	if af != 0 {
		E = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto f
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = D
	aY = ab
	aZ = bH
	goto r
ay:
	n = aU
	goto az
aA:
	if n == 0 {
		E = ad
		goto j
	}
	m.StepsLeft = b - 1
	bI = Fn1061(m, aV)
	a = m.M
	b = m.StepsLeft
	af = bI
	goto aC
aB:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	E = ad
	goto j
}
func Fn10739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bB, q, bC, bD, bE, aD, i, aE, aF, aG, bF, T, c, bG, bH int32
	var aH, bI, bJ, r, bK, U, y, bL, bM, bN, bO, V, aI, aJ, bP, bQ int32
	var aK, aL, aM, bR, z, bS, E, F, bT, W, aN, bU, bV, s, t, bW int32
	var X, Y, Z, aa, ab, aO, ac, aP, bX, aQ, bY, aR, ad, bZ, aS, b0 int32
	var ae, A, B, j, C, aT, aU, e, aV, b1, aW, b2, f, b3, b4, G int32
	var af, ag, b5, aX, u, aY, ah, ai, b6, b7, aj, H, aZ, a0, a1, a2 int32
	var b8, k, b9, I, ak, al, ca, a3, v, a4, am, an, cb, cc, ao, J int32
	var a5, a6, a7, a8, a9, K, L, cd, l, D, ba, bb, g, bc, ce, bd int32
	var cf, h, cg, ch, N, ap, aq, ci, be, w, bf, ar, as, cj, ck, at int32
	var O, bg, bh, bi, bj, cl, n, cm, P, au, av, cn, bk, x, bl, aw int32
	var ax, co, cp, ay, Q, bm, bn, bo, bp, bq, cq, cr, br, cs, ct, cu int32
	var cv, az, cw, cx, bs, bt, bu, d, bv, aA, cy, aB, R, cz, bw, S int32
	var cA, cB, cC, o, p int32
	var bx, by, bz, bA int64
	_ = bR
	aC = 0
	bB = m.G0
	q = bB - 32
	m.G0 = q
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aC < bC {
		o = aC
		p = q
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bD == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, _consts[85]))
	if bs <= 0 {
		d = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bs
	o = 0
	p = q
b:
	m.G0 = p + 32
	m.StepsLeft = b
	return o
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 0 {
		goto G
	}
	aA = 8637602
H:
	m.StepsLeft = b - 1
	cy = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25907928
	aB = 0
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cz != 0 {
		goto I
	}
J:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bw == 0 {
		o = aB
		p = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn10690(m, R, bw, l1, l2, l2, d+8, l4)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cA <= 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25907928
	if S == 0 {
		o = aB
		p = d
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	o = aB
	p = d
	goto b
s:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, _consts[85])) = bu
	if bt < bu {
		o = bt
		p = q
		goto b
	}
	d = q
	goto r
L:
	*(*int32)(unsafe.Add(a, _consts[87])) = 6455
	*(*int32)(unsafe.Add(a, _consts[88])) = 1363
	goto s
F:
	bE = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(bE)
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aD <= 0 {
		goto M
	}
	aF = aD
N:
	*(*int32)(unsafe.Add(a, _consts[85])) = aF
	o = 0
	p = q
	goto b
O:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bx
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25907660
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 6456
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(aG)
	*(*int32)(unsafe.Add(a, _consts[86])) = i
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	if bF == 0 {
		goto P
	}
Q:
	T = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	c = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto R
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(c))) = 25907680
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	bI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bI
d:
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bJ <= 0 {
		goto S
	}
	if c != 0 {
		goto c
	}
T:
	az = *(*int32)(unsafe.Add(a, _consts[86]))
	if az != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	goto s
M:
	m.StepsLeft = b - 1
	i = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	aE = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	aF = aE
	goto N
P:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	bG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	by = 0
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(c))) = 25907680
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	goto d
c:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cv <= 0 {
		goto L
	}
	goto T
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
S:
	r = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < bK {
		z = r
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if U == 0 {
		z = r
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bL <= y {
		z = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y + 1
	if y < 0 {
		V = r
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bM <= y {
		V = r
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+y<<2)))
	V = bO
u:
	aI = c + 4
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if aJ&1 != 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = base.I32_extend16_s(aJ)
	if aK < 0 {
		goto X
	}
	aL = aK >> 5
Y:
	aM = aL
Z:
	m.StepsLeft = b - 1
	bR = Fn8759(m, aI, 0, aM, V, 0, -1)
	a = m.M
	b = m.StepsLeft
	z = aI
e:
	if z == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bS {
		goto c
	}
	E = z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn10735(m, E, l4)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bT {
		goto c
	}
	if F == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if W == 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	bV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	s = bU
	t = bV
ac:
	if s|t == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	X = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if X != 0 {
		goto ad
	}
	Y = 0
ae:
	Z = 0
	if base.B2i32(s == Z)|base.B2i32(t == Z) == Z {
		goto af
	}
	ad = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if bZ == ad {
		goto ag
	}
ah:
	aS = *(*int32)(unsafe.Add(a, _consts[91]))
	if aS != 0 {
		goto ai
	}
	ae = 0
aj:
	if s == 0 {
		K = ad
		L = ae
		goto f
	}
	A = ad
	B = ae
ak:
	m.StepsLeft = b - 1
	j = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+24)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aU == aT {
		goto al
	}
	f = aU
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b3 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b4 <= 0 {
		goto an
	}
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b8 {
		goto v
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b9 <= 0 {
		goto ao
	}
h:
	K = A
	L = B
f:
	if t == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cd {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	D = *(*int32)(unsafe.Add(a, _consts[86]))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bb == ba {
		goto ap
	}
	h = bb
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ch <= 0 {
		goto ar
	}
i:
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cl {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cm <= 0 {
		goto as
	}
a:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	m.StepsLeft = b - 1
	br = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, l4)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cs <= 0 {
		E = br
		goto aa
	}
	goto c
W:
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bP)
	aM = 0
	goto Z
X:
	aL = bQ
	goto Y
ab:
	aN = 0
	s = aN
	t = aN
	goto ac
ad:
	Y = bW
	goto ae
af:
	aa = t
	ab = s
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto au
	}
	aP = 2
	if ac == aO {
		aa = aa + aP
		ab = ab + aP
		goto at
	}
au:
	bX = *(*int32)(unsafe.Add(a, _consts[89]))
	if bX == 0 {
		goto av
	}
aw:
	aQ = *(*int32)(unsafe.Add(a, _consts[91]))
	if aQ != 0 {
		goto ax
	}
	aR = 0
ay:
	A = base.B2i32(ac == aO)
	B = aR
	goto ak
av:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	bY = Fn8593(m, aQ, E)
	a = m.M
	b = m.StepsLeft
	aR = bY
	goto ay
ag:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	b0 = Fn8593(m, aS, E)
	a = m.M
	b = m.StepsLeft
	ae = b0
	goto aj
al:
	m.StepsLeft = b - 1
	e = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
x:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = e
	f = e
	goto am
az:
	aV = 0
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(e))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b1 <= aV {
		goto aA
	}
y:
	goto x
aA:
	m.StepsLeft = b - 1
	aW = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	if aW != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto y
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if a9 == 0 {
		K = A
		L = B
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	K = A
	L = B
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2+a0<<2))) = s
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = aZ
	a1 = aZ + 1
	a2 = H
	goto z
an:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G <= -2 {
		goto j
	}
	af = G + 1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G < ag {
		goto aB
	}
	if 1073741824 <= ag {
		goto j
	}
	aX = ag << 1
	if af < aX {
		goto aC
	}
	u = af
aD:
	if 536870912 <= uint32(u) {
		goto j
	}
	aY = u << 2
	ah = 25542640
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ai == ah {
		goto aE
	}
	if u == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	b7 = Fn1064(m, ai, aY)
	a = m.M
	b = m.StepsLeft
	aj = b7
aG:
	if aj != 0 {
		H = aj
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = G
	a1 = af
	a2 = b5
	goto z
aC:
	u = aX
	goto aD
aE:
	if u == 0 {
		H = ah
		goto k
	}
	m.StepsLeft = b - 1
	b6 = Fn1061(m, aY)
	a = m.M
	b = m.StepsLeft
	aj = b6
	goto aG
aF:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	H = ah
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8+a6<<2))) = j
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = a5
	a7 = a5 + 1
	a8 = J
	goto A
ao:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I <= -2 {
		goto l
	}
	ak = I + 1
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I < al {
		goto aH
	}
	if 1073741824 <= al {
		goto l
	}
	a3 = al << 1
	if ak < a3 {
		goto aI
	}
	v = ak
aJ:
	if 536870912 <= uint32(v) {
		goto l
	}
	a4 = v << 2
	am = 25542640
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an == am {
		goto aK
	}
	if v == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	cc = Fn1064(m, an, a4)
	a = m.M
	b = m.StepsLeft
	ao = cc
aM:
	if ao != 0 {
		J = ao
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto h
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = I
	a7 = ak
	a8 = ca
	goto A
aI:
	v = a3
	goto aJ
aK:
	if v == 0 {
		J = am
		goto m
	}
	m.StepsLeft = b - 1
	cb = Fn1061(m, a4)
	a = m.M
	b = m.StepsLeft
	ao = cb
	goto aM
aL:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	J = am
	goto m
ap:
	m.StepsLeft = b - 1
	g = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto aN
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cf {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
B:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = g
	h = g
	goto aq
aN:
	bc = 0
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(g))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bc
	ce = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ce <= bc {
		goto aO
	}
C:
	goto B
aO:
	m.StepsLeft = b - 1
	bd = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bd
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto C
w:
	bq = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if bq == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj+bh<<2))) = t
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = bg
	bi = bg + 1
	bj = O
	goto D
ar:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N <= -2 {
		goto n
	}
	ap = N + 1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N < aq {
		goto aP
	}
	if 1073741824 <= aq {
		goto n
	}
	be = aq << 1
	if ap < be {
		goto aQ
	}
	w = ap
aR:
	if 536870912 <= uint32(w) {
		goto n
	}
	bf = w << 2
	ar = 25542640
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as == ar {
		goto aS
	}
	if w == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	ck = Fn1064(m, as, bf)
	a = m.M
	b = m.StepsLeft
	at = ck
aU:
	if at != 0 {
		O = at
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto i
aP:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = N
	bi = ap
	bj = ci
	goto D
aQ:
	w = be
	goto aR
aS:
	if w == 0 {
		O = ar
		goto o
	}
	m.StepsLeft = b - 1
	cj = Fn1061(m, bf)
	a = m.M
	b = m.StepsLeft
	at = cj
	goto aU
aT:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	O = ar
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp+bn<<2))) = l
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = bm
	bo = bm + 1
	bp = Q
	goto E
as:
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if P <= -2 {
		goto p
	}
	au = P + 1
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if P < av {
		goto aV
	}
	if 1073741824 <= av {
		goto p
	}
	bk = av << 1
	if au < bk {
		goto aW
	}
	x = au
aX:
	if 536870912 <= uint32(x) {
		goto p
	}
	bl = x << 2
	aw = 25542640
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax == aw {
		goto aY
	}
	if x == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	cp = Fn1064(m, ax, bl)
	a = m.M
	b = m.StepsLeft
	ay = cp
a0:
	if ay != 0 {
		Q = ay
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = P
	bo = au
	bp = cn
	goto E
aW:
	x = bk
	goto aX
aY:
	if x == 0 {
		Q = aw
		goto q
	}
	m.StepsLeft = b - 1
	co = Fn1061(m, bl)
	a = m.M
	b = m.StepsLeft
	ay = co
	goto a0
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	Q = aw
	goto q
U:
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	goto V
G:
	aA = bv
	goto H
I:
	m.StepsLeft = b - 1
	Fn10689(m, R, l4)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	o = S
	p = d
	goto b
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, bS, i, az, bT, ab, aA, aB, d, aC, ac, bU, b, bV, bW, aD int32
	var bX, bY, bZ, aE, aF, b0, F, b1, b2, b3, b4, b5, b6, P, b7, b8 int32
	var aG, aH, b9, ca, cb, cc, e, aI, cd, g, ce, k, aJ, cf, aK, aL int32
	var aM, aN, cg, Q, ch, ci, aO, cj, ad, A, ck, aP, ae, cl, cm, cn int32
	var G, co, cp, cq, aQ, cr, af, s, cs, aR, R, ct, cu, cv, aS, cw int32
	var ag, t, cx, aT, S, cy, cz, cA, aU, cB, B, cC, cD, cE, cF, aV int32
	var cG, ah, q, cH, aW, H, cI, cJ, cK, cL, cM, u, cN, cO, cP, cQ int32
	var cR, I, v, ai, cS, cT, aX, cU, aY, cV, aZ, a0, a1, cW, J, cX int32
	var cY, cZ, c0, c1, c2, T, c3, c4, a2, a3, c5, c6, c7, c8, f, a4 int32
	var c9, h, da, l, a5, db, a6, a7, a8, a9, dc, U, dd, de, ba, df int32
	var aj, C, dg, bb, ak, dh, di, dj, K, dk, dl, dm, bc, dn, al, w int32
	var do, bd, V, dp, dq, dr, be, ds, am, x, dt, bf, W, du, dv, dw int32
	var bg, dx, D, dy, dz, dA, dB, bh, dC, an, r, dD, bi, L, dE, dF int32
	var dG, dH, dI, y, dJ, dK, dL, dM, dN, N, z, ao, dO, dP, bj, dQ int32
	var bk, dR, bl, dS, dT, bm, bn, bo, dU, O, bp, dV, dW, dX, bq, ap int32
	var br, X, n, aq, dY, ar, dZ, as, bs, at, au, bt, d0, bu, bv, bw int32
	var bx, by, bz, bA, o, p, bB, d1, bC, d2, bD, d3, bE, d4, Y, d5 int32
	var d6, d7, d8, bF, bG, bH, d9, ea, eb, bI, ec, bJ, ed, bK, ee, ef int32
	var Z, j, av, eg, aw, bL, eh, ax, bM, bN, ei, bO, ay, ej, ek, bP int32
	var el, bQ, em, bR, E int32
	_, _ = cb, c7
	aa = 0
	bS = m.G0
	i = bS - 80
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aa < az {
		E = aa
		goto f
	}
	if l2 == 0 {
		goto ac
	}
	if l1 != 0 {
		goto ad
	}
	ab = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	aA = 0
	aB = ab
af:
	d = i + 16
	aC = 0
	if aB <= aC {
		goto ag
	}
	ac = aC
ah:
	bU = m.G0
	b = bU - 80
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bV {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < aD {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE == 0 {
		goto al
	}
	F = ac + 288
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c = m.StepsLeft
	if b3 != 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	m.StepsLeft = c - 1
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c = m.StepsLeft
	if b6 != 0 {
		goto G
	}
	P = aE
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+72))
	m.StepsLeft = c - 1
	b8 = Fn9976(m, b7, F)
	a = m.M
	c = m.StepsLeft
	if b8 != 0 {
		goto an
	}
	aG = *(*int32)(unsafe.Add(a, uint32(P)+68))
	if aG != 0 {
		P = aG
		goto am
	}
G:
	aH = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	b9 = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
H:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cc {
		ai = 5
		goto I
	}
	e = b + 16
	aI = 0
	cd = m.G0
	g = cd + -64
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < aI {
		goto ao
	}
	aJ = k >> 5
ap:
	switch aJ - 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	default:
	}
a:
	I = -1
o:
	v = I
g:
	if 0 <= v {
		ai = v
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ai = 5
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cS&4 == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = cT - 4
	cU = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cU - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = cV - 4
	if aZ == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a0 == 0 {
		goto av
	}
	J = ac + 352
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	m.StepsLeft = c - 1
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	c = m.StepsLeft
	if cZ != 0 {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	m.StepsLeft = c - 1
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	c = m.StepsLeft
	if c2 != 0 {
		goto J
	}
	T = a0
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+72))
	m.StepsLeft = c - 1
	c4 = Fn9976(m, c3, J)
	a = m.M
	c = m.StepsLeft
	if c4 != 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if a2 != 0 {
		T = a2
		goto aw
	}
J:
	a3 = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	c5 = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
K:
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < c8 {
		ao = 5
		goto L
	}
	f = b + 16
	a4 = 0
	c9 = m.G0
	h = c9 + -64
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if l < a4 {
		goto ay
	}
	a5 = l >> 5
az:
	switch a5 - 1 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	default:
	}
b:
	N = -1
p:
	z = N
h:
	if 0 <= z {
		ao = z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ao = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dO&4 == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = dP - 4
	dQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dQ - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = dR - 4
	if bl == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, bl)
	a = m.M
	c = m.StepsLeft
x:
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dS {
		goto aF
	}
	bm = 5
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	if bo <= 0 {
		ap = bm
		goto M
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bn)))
	O = dU
	bp = bo
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if dV != ai {
		goto N
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if dW != ao {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(O+8)))
	ap = dX
M:
	br = 2
	X = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(br)%32))+uint32(_consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if X != 0 {
		goto aH
	}
c:
	m.G0 = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(i)+20)))
	if Z < 0 {
		goto aI
	}
	j = Z >> 5
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < av {
		goto y
	}
	if base.B2i32(l2 == 0)|Z&1 != 0 {
		ay = 1
		goto O
	}
	if base.B2i32(j <= 0)|base.B2i32(5 < j) != 0 {
		ax = av
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if Z&2 != 0 {
		goto aK
	}
	aw = eg
aL:
	if aw == l2 {
		ax = av
		goto P
	}
	bL = j << 1
	if bL != 0 {
		goto aM
	}
aN:
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = eh
P:
	bM = 0
	if base.B2i32(j < bM)|base.B2i32(bM < ax) != 0 {
		goto y
	}
	if uint32(j) < 5 {
		goto aO
	}
	if j == 5 {
		goto aP
	}
	bO = 15
aQ:
	ay = bO
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if ej&4 == 0 {
		E = j
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bP = ek - 4
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = el - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		E = j
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bR = em - 4
	if bR == 25542640 {
		E = j
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, bR)
	a = m.M
	c = m.StepsLeft
	E = j
f:
	m.G0 = i + 80
	m.StepsLeft = c
	return E
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	E = aa
	goto f
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bT == 1178881536 {
		aA = l1
		aB = az
		goto af
	}
	ab = 3
	goto ae
ag:
	ac = aA + 24
	goto ah
ai:
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
aj:
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
ak:
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
al:
	aF = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	b0 = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	goto H
an:
	ca = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	m.StepsLeft = c - 1
	cb = Fn8750(m, b+16, P+4, 0)
	a = m.M
	c = m.StepsLeft
	goto H
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25905956
	v = 4
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25905932
	v = 1
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25905920
	v = 6
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25905926
	if A == 2 {
		I = 7
		goto o
	}
	goto a
au:
	if k&1 != 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto aR
	}
	u = cM
aS:
	if u == 25905976 {
		goto T
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if cN != 111 {
		goto i
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if cO != 116 {
		goto i
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if cP != 104 {
		goto i
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if cQ != 101 {
		goto i
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	if cR == 114 {
		goto T
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 25905976
	goto a
at:
	if k&1 != 0 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto aT
	}
	B = cB
aU:
	if B == 25905956 {
		goto Q
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if cC != 109 {
		goto r
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if cD != 97 {
		goto r
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if cE != 110 {
		goto r
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if cF == 121 {
		goto Q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 25905956
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aV&1 != 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = base.I32_extend16_s(aV)
	if ah < 0 {
		goto aV
	}
	q = ah >> 5
aW:
	if q <= 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah&2 != 0 {
		goto aX
	}
	aW = cH
aY:
	H = q>>31&q<<1 + aW
	if H == 25905966 {
		goto d
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cI != 122 {
		goto s
	}
	if uint32(q) < 2 {
		goto d
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if cJ != 101 {
		goto s
	}
	if q == 2 {
		goto d
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if cK != 114 {
		goto s
	}
	if uint32(q) < 4 {
		goto d
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if cL == 111 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 25905966
	goto a
as:
	if k&1 != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto aZ
	}
	G = cn
a0:
	if G == 25905932 {
		goto R
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if co != 111 {
		goto z
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if cp != 110 {
		goto z
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if cq == 101 {
		goto R
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25905932
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aQ&1 != 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = base.I32_extend16_s(aQ)
	if af < 0 {
		goto a1
	}
	s = af >> 5
a2:
	if s <= 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if af&2 != 0 {
		goto a3
	}
	aR = cs
a4:
	R = s>>31&s<<1 + aR
	if R == 25905940 {
		goto j
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ct != 116 {
		goto A
	}
	if uint32(s) < 2 {
		goto j
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2)))
	if cu != 119 {
		goto A
	}
	if s == 2 {
		goto j
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if cv == 111 {
		goto j
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 25905940
a5:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aS&1 != 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = base.I32_extend16_s(aS)
	if ag < 0 {
		goto a6
	}
	t = ag >> 5
a7:
	if t <= 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ag&2 != 0 {
		goto a8
	}
	aT = cx
a9:
	S = t>>31&t<<1 + aT
	if S == 25905948 {
		goto k
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cy != 102 {
		goto B
	}
	if uint32(t) < 2 {
		goto k
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if cz != 101 {
		goto B
	}
	if t == 2 {
		goto k
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if cA == 119 {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25905948
	goto a
ar:
	if k&1 != 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto ba
	}
	Q = cg
bb:
	if Q == 25905920 {
		goto S
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ch != 61 {
		goto U
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if ci == 48 {
		goto S
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 25905920
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aO&1 != 0 {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = base.I32_extend16_s(aO)
	if ad < 0 {
		goto bc
	}
	A = ad >> 5
bd:
	if A <= 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&2 != 0 {
		goto be
	}
	aP = ck
bf:
	ae = A>>31&A<<1 + aP
	if ae == 25905926 {
		goto q
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cl != 61 {
		goto V
	}
	if uint32(A) < 2 {
		goto q
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if cm == 49 {
		goto q
	}
V:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25905926
	goto a
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto bg
	}
	aK = cf
bh:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if aL == 49 {
		goto bi
	}
	aM = -1
bj:
	if aL == 48 {
		goto bk
	}
	aN = aM
bl:
	v = aN
	goto g
ao:
	aJ = ce
	goto ap
bg:
	aK = b + 22
	goto bh
bi:
	aM = 7
	goto bj
bk:
	aN = 6
	goto bl
ba:
	Q = b + 22
	goto bb
bc:
	A = cj
	goto bd
be:
	aP = b + 22
	goto bf
aZ:
	G = b + 22
	goto a0
j:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 25905940
	if s == 3 {
		I = 2
		goto o
	}
	goto a5
a1:
	s = cr
	goto a2
a3:
	aR = b + 22
	goto a4
k:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 25905948
	aU = 3
	if t != aU {
		goto a
	}
	I = aU
	goto o
a6:
	t = cw
	goto a7
a8:
	aT = b + 22
	goto a9
aT:
	B = b + 22
	goto aU
d:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 25905966
	if q != 4 {
		goto a
	}
	I = aI
	goto o
aV:
	q = cG
	goto aW
aX:
	aW = b + 22
	goto aY
T:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25905976
	v = 5
	goto g
aR:
	u = b + 22
	goto aS
av:
	a1 = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	cW = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	goto K
ax:
	c6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	m.StepsLeft = c - 1
	c7 = Fn8750(m, b+16, T+4, 0)
	a = m.M
	c = m.StepsLeft
	goto K
W:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25905956
	z = 4
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25905932
	z = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25905920
	z = 6
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25905926
	if C == 2 {
		N = 7
		goto p
	}
	goto b
aE:
	if l&1 != 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto bm
	}
	y = dI
bn:
	if y == 25905976 {
		goto Z
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if dJ != 111 {
		goto l
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if dK != 116 {
		goto l
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if dL != 104 {
		goto l
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if dM != 101 {
		goto l
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	if dN == 114 {
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 25905976
	goto b
aD:
	if l&1 != 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto bo
	}
	D = dx
bp:
	if D == 25905956 {
		goto W
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dy != 109 {
		goto u
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if dz != 97 {
		goto u
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if dA != 110 {
		goto u
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if dB == 121 {
		goto W
	}
u:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 25905956
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bh&1 != 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = base.I32_extend16_s(bh)
	if an < 0 {
		goto bq
	}
	r = an >> 5
br:
	if r <= 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if an&2 != 0 {
		goto bs
	}
	bi = dD
bt:
	L = r>>31&r<<1 + bi
	if L == 25905966 {
		goto e
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if dE != 122 {
		goto v
	}
	if uint32(r) < 2 {
		goto e
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if dF != 101 {
		goto v
	}
	if r == 2 {
		goto e
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if dG != 114 {
		goto v
	}
	if uint32(r) < 4 {
		goto e
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if dH == 111 {
		goto e
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 25905966
	goto b
aC:
	if l&1 != 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto bu
	}
	K = dj
bv:
	if K == 25905932 {
		goto X
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if dk != 111 {
		goto C
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if dl != 110 {
		goto C
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if dm == 101 {
		goto X
	}
C:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25905932
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bc&1 != 0 {
		goto D
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = base.I32_extend16_s(bc)
	if al < 0 {
		goto bw
	}
	w = al >> 5
bx:
	if w <= 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al&2 != 0 {
		goto by
	}
	bd = do
bz:
	V = w>>31&w<<1 + bd
	if V == 25905940 {
		goto m
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if dp != 116 {
		goto D
	}
	if uint32(w) < 2 {
		goto m
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	if dq != 119 {
		goto D
	}
	if w == 2 {
		goto m
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if dr == 111 {
		goto m
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 25905940
bA:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if be&1 != 0 {
		goto E
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = base.I32_extend16_s(be)
	if am < 0 {
		goto bB
	}
	x = am >> 5
bC:
	if x <= 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am&2 != 0 {
		goto bD
	}
	bf = dt
bE:
	W = x>>31&x<<1 + bf
	if W == 25905948 {
		goto n
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if du != 102 {
		goto E
	}
	if uint32(x) < 2 {
		goto n
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if dv != 101 {
		goto E
	}
	if x == 2 {
		goto n
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if dw == 119 {
		goto n
	}
E:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25905948
	goto b
aB:
	if l&1 != 0 {
		goto aa
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto bF
	}
	U = dc
bG:
	if U == 25905920 {
		goto Y
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if dd != 61 {
		goto aa
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	if de == 48 {
		goto Y
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25905920
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ba&1 != 0 {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = base.I32_extend16_s(ba)
	if aj < 0 {
		goto bH
	}
	C = aj >> 5
bI:
	if C <= 0 {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj&2 != 0 {
		goto bJ
	}
	bb = dg
bK:
	ak = C>>31&C<<1 + bb
	if ak == 25905926 {
		goto t
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if dh != 61 {
		goto ab
	}
	if uint32(C) < 2 {
		goto t
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	if di == 49 {
		goto t
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25905926
	goto b
aA:
	db = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto bL
	}
	a6 = db
bM:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if a7 == 49 {
		goto bN
	}
	a8 = -1
bO:
	if a7 == 48 {
		goto bP
	}
	a9 = a8
bQ:
	z = a9
	goto h
ay:
	a5 = da
	goto az
bL:
	a6 = b + 22
	goto bM
bN:
	a8 = 7
	goto bO
bP:
	a9 = 6
	goto bQ
bF:
	U = b + 22
	goto bG
bH:
	C = df
	goto bI
bJ:
	bb = b + 22
	goto bK
bu:
	K = b + 22
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 25905940
	if w == 3 {
		N = 2
		goto p
	}
	goto bA
bw:
	w = dn
	goto bx
by:
	bd = b + 22
	goto bz
n:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 25905948
	bg = 3
	if x != bg {
		goto b
	}
	N = bg
	goto p
bB:
	x = ds
	goto bC
bD:
	bf = b + 22
	goto bE
bo:
	D = b + 22
	goto bp
e:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 25905966
	if r != 4 {
		goto b
	}
	N = a4
	goto p
bq:
	r = dC
	goto br
bs:
	bi = b + 22
	goto bt
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 25905976
	z = 5
	goto h
bm:
	y = b + 22
	goto bn
aF:
	dT = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
bR:
	ap = bm
	goto M
N:
	bq = bp - 1
	if bq != 0 {
		O = O + 12
		bp = bq
		goto aG
	}
	goto bR
aH:
	m.StepsLeft = c - 1
	n = Fn1018(m, X)
	a = m.M
	c = m.StepsLeft
	aq = 0
	m.StepsLeft = c - 1
	dY = Fn8754(m, d, n, n, aq, aq, aq)
	a = m.M
	c = m.StepsLeft
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dY != 0 {
		goto bS
	}
	if ar&4 == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = eb - 4
	ec = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ec - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto F
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = ed - 4
	if bK == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, bK)
	a = m.M
	c = m.StepsLeft
F:
	ee = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ee)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
bS:
	if 0 < n {
		goto bT
	}
	bH = ar
bU:
	d9 = bH&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(d9)
	goto c
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ea = bG | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ea)
	goto c
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar&2 != 0 {
		goto bW
	}
	as = dZ
bX:
	bs = n & 7
	if bs == 0 {
		goto bY
	}
	at = X
	au = as
	bt = bs
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(d0)
	bu = au + 2
	bv = 1
	bw = at + bv
	bx = bt - bv
	if bx != 0 {
		at = bw
		au = bu
		bt = bx
		goto bZ
	}
	by = bw
	bz = bu
	bA = n & -8
b0:
	if 8 <= uint32(n) {
		goto b1
	}
b2:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(n) {
		goto bV
	}
	bH = bG
	goto bU
bW:
	as = i + 22
	goto bX
bY:
	by = X
	bz = as
	bA = n
	goto b0
b1:
	o = by
	p = bz
	bB = bA + 8
b3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(d1)
	bC = 2
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+bC))) = uint16(d2)
	bD = 4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bC))))
	*(*uint16)(unsafe.Add(a, uint32(p+bD))) = uint16(d3)
	bE = 6
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+bE))) = uint16(d4)
	Y = 8
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bD))))
	*(*uint16)(unsafe.Add(a, uint32(p+Y))) = uint16(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(d6)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bE))))
	*(*uint16)(unsafe.Add(a, uint32(p+12))) = uint16(d7)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(d8)
	bF = bB - Y
	if Y < bF {
		o = o + Y
		p = p + 16
		bB = bF
		goto b3
	}
	goto b2
aI:
	j = ef
	goto aJ
aK:
	aw = i + 22
	goto aL
aM:
	base.MemoryCopy(m, l2, aw, bL)
	goto aN
aO:
	bN = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+j<<1))) = uint16(bN)
	ei = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ei == -124 {
		ay = bN
		goto O
	}
	goto y
aP:
	bO = -124
	goto aQ
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aJ, d, aK, aL, t, aM, b, N, aN, aO, aP, g, aQ, aR, aS, aT int32
	var z, aU, aV, aW, aX, aY, u, n, aZ, a0, a1, a2, v, A, a3, a4 int32
	var O, P, Q, R, o, a5, B, a6, a7, a8, a9, ba, bb, bc, h, S int32
	var bd, T, be, bf, bg, bh, bi, bj, e, C, bk, U, bl, V, W, bm int32
	var bn, X, Y, bo, bp, j, i, Z, bq, br, bs, D, bt, bu, bv, bw int32
	var p, bx, by, bz, aa, bA, k, ab, bB, bC, bD, bE, bF, bG, f, E int32
	var bH, ac, bI, ad, F, bJ, bK, ae, af, bL, bM, ag, bN, ah, ai, bO int32
	var bP, aj, bQ, w, G, bR, l, bS, bT, q, bU, bV, bW, bX, bY, ak int32
	var bZ, b0, b1, b2, H, b3, al, b4, am, b5, b6, b7, b8, b9, I, an int32
	var ca, ao, cb, x, cc, cd, ce, cf, ap, cg, aq, ar, r, ch, ci, J int32
	var cj, ck, cl, cm, K, cn, co, as, at, cp, cq, cr, au, av, aw, cs int32
	var ax, y, ct, cu, cv, cw, s, cx, cy, cz, cA, ay, cB, cC, cD, cE int32
	var cF, cG, az, aA, aB, cH, cI, aC, aD, cJ, cK, L, aE, aF, aG, cL int64
	var aH, aI int64
	aJ = m.G0
	d = aJ - 32
	m.G0 = d
	if l1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(cF)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	if l1 == 1 {
		goto n
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(cG)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 24
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	t = d + 16
	aM = m.G0
	b = aM - 112
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(N)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+916))
	g = d + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aP != aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)+1088))
	if aS != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	aT = Fn2322(m, l0, g, t, l3, l2)
	a = m.M
	c = m.StepsLeft
	ay = aT
o:
	m.G0 = b + 112
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	m.G0 = d + 32
	m.StepsLeft = c
	return ay
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	z = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 48
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 84
	u = 0
	n = b + 104
	m.StepsLeft = c - 1
	aZ = Fn1825(m, l0, g, g, b+92, n)
	a = m.M
	c = m.StepsLeft
	if aZ == u {
		s = u
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+1540))
	v = 0
	az = *(*int64)(unsafe.Add(a, uint32(n)))
	if az&-4294967296 != -498216206336 {
		o = v
		goto e
	}
	A = base.I32_wrap_i64(az)
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(O != 25515568)&base.B2i32(O != 25515592) != 0 {
		o = v
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(A+16)))
	if aA&8 == 0 {
		o = v
		goto e
	}
	P = base.I32_wrap_i64(aA)
	Q = 0
	if base.B2i32(P&16 == Q)|base.B2i32(P&96 == Q) != 0 {
		o = v
		goto e
	}
	aB = *(*int64)(unsafe.Add(a, uint32(A+48)))
	if aB&-4294967296 == -489626271744 {
		goto p
	}
	R = 0
q:
	o = base.B2i32(R == a2)
e:
	if o == 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 25457472 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 25457472 {
		D = 1
		goto l
	}
	h = B
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if bd&48 != 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if be != 25437567 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+672))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bg == bi {
		goto x
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if bj != 0 {
		j = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		j = e
		goto a
	}
	C = e & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if bk != 0 {
		j = e
		goto a
	}
	U = C - -64
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(e)>>6)&16380-256)))))
	V = int32(uint32(e) >> 3)
	if int32(uint32(bl)>>(uint(V)%32))&1 != 0 {
		j = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if bm != 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bn == 1 {
		j = e
		goto a
	}
	X = 1
	Y = V&131071 + X
	bo = 0
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(bp)>>(uint(Y)%32))&X == bo {
		j = e
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	j = e
a:
	i = j
f:
	if i != 0 {
		goto z
	}
A:
	Z = 0
	if i == Z {
		D = Z
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	D = base.B2i32(bs == 25457472)
l:
	if D == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz != 25457472 {
		goto C
	}
	G = p
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	q = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+792))
	*(*int32)(unsafe.Add(a, uint32(q)+792)) = bU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = q
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 24
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = b + 72
	m.StepsLeft = c - 1
	bZ = Fn6433(m, bY, l0, ak)
	a = m.M
	c = m.StepsLeft
	if bZ != 0 {
		goto E
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	an = 0
	if l != 0 {
		goto F
	}
	ao = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	if I == 0 {
		x = an
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)+792))
	*(*int32)(unsafe.Add(a, uint32(I)+792)) = cb - 1
	x = an
g:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	s = x
d:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	ay = s
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	aC = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI | aC
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	aD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362028
	ap = 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + ap
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cg)
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + ap
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ | -489626271744
	ar = 8
	r = b + ar
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	cK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(ch-16))) = cK
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int64)(unsafe.Add(a, uint32(b+72)))
	*(*int64)(unsafe.Add(a, uint32(ci-ar))) = L
	if L&-4294967296 != aC {
		goto h
	}
	J = base.I32_wrap_i64(L)
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+6)))
	if cm&2 == 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(n)))
	if aE&-4294967296 != -498216206336 {
		goto c
	}
	K = base.I32_wrap_i64(aE)
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	as = *(*int32)(unsafe.Add(a, uint32(co)))
	if base.B2i32(as != 25515568)&base.B2i32(as != 25515592) != 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(K+16)))
	if aF&96 != 0 {
		goto c
	}
	at = base.I32_wrap_i64(aF)
	if at&128|base.B2i32(at&7 == 6) != 0 {
		goto c
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(K+32))))
	if aG == 0 {
		goto c
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aG))+8)))
	if cp&14 == 0 {
		goto h
	}
c:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	cr = *(*int32)(unsafe.Add(a, uint32(J+56)))
	au = *(*int32)(unsafe.Add(a, uint32(cr)+840))
	if au != 0 {
		goto I
	}
	av = J
J:
	*(*int64)(unsafe.Add(a, uint32(cq-8))) = base.I64_extend_i32_u(av) | -498216206336
h:
	m.StepsLeft = c - 1
	aw = Fn5155(m, l0, r, 0, aq)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto K
	}
L:
	if aw == 0 {
		y = u
		goto i
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aH&-38654705664 != -532575944704 {
		goto M
	}
	ax = 1
	if l3 == 0 {
		y = ax
		goto i
	}
	aI = -498216206336
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(aH&aI == aI)) | -515396075520
	y = ax
i:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	s = y
	goto d
p:
	R = base.I32_wrap_i64(aB)
	goto q
r:
	m.StepsLeft = c - 1
	a5 = Fn1956(m, n)
	a = m.M
	c = m.StepsLeft
	if a5 != 0 {
		goto H
	}
	goto s
t:
	m.StepsLeft = c - 1
	a9 = Fn2322(m, l0, g, t, l3, l2)
	a = m.M
	c = m.StepsLeft
	s = a9
	goto d
v:
	i = h
	goto f
w:
	i = h
	goto f
x:
	i = h
	goto f
y:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	i = e
	goto f
z:
	if h != i {
		h = i
		goto u
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH | -498216206336
	m.StepsLeft = c - 1
	bu = Fn5682(m, l0, b+16, 1)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	s = bu
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if bA&48 != 0 {
		w = p
		goto j
	}
	k = p
	ab = aa
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 25437567 {
		w = k
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+672))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bE == bG {
		w = k
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if f == 0 {
		goto b
	}
	E = f & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if bH != 0 {
		goto b
	}
	ac = E - -64
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(f)>>6)&16380-256)))))
	ad = int32(uint32(f) >> 3)
	if int32(uint32(bI)>>(uint(ad)%32))&1 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if bJ != 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bN == 1 {
		goto b
	}
	ah = 1
	ai = ad&131071 + ah
	bO = 0
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(ai)>>3)&32764-256)))))
	if int32(uint32(bP)>>(uint(ai)%32))&ah == bO {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
b:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bQ&48 == 0 {
		k = f
		ab = aj
		goto N
	}
	w = f
j:
	G = w
	goto D
O:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ae = 7
	af = f & ae
	if af == ae {
		goto P
	}
	ag = af
Q:
	m.StepsLeft = c - 1
	Fn3508(m, bK, f&-8, ag)
	a = m.M
	c = m.StepsLeft
	goto b
P:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[15])))
	ag = bM
	goto Q
E:
	m.StepsLeft = c - 1
	b0 = Fn2322(m, l0, b+16, ak, l3, l2)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	if l != 0 {
		goto R
	}
	al = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = al
	if H != 0 {
		goto T
	}
U:
	am = 0
	if b0 == am {
		x = am
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.StepsLeft = c - 1
	b7 = Fn1079(m, b6, l0, l2)
	a = m.M
	c = m.StepsLeft
	x = b7
	goto g
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = b3
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = b4 - 1
	goto U
F:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = ca
	goto G
I:
	av = au
	goto J
K:
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	cL = *(*int64)(unsafe.Add(a, uint32(cs-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cL
	goto L
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 559, 0, 1)
	a = m.M
	c = m.StepsLeft
	y = u
	goto i
}
