//go:build !arm64 && !amd64

package p58

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p57"
	"sync/atomic"
	"unsafe"
)

func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, b1, c, b2, ap, z, b3, aq, b4, b5, b6, ar, b7, as, F, b8 int32
	var b9, at, ca, cb, cc, cd, ce, cf, au, cg, av, G, f, ch, ci, cj int32
	var ck, aw, cl, ax, o, cm, ay, az, A, aA, cn, co, cp, cq, cr, aB int32
	var aC, aD, cs, ct, cu, cv, ac, cw, aE, aF, ad, aG, cx, cy, cz, cA int32
	var cB, aH, aI, aJ, aK, cC, cD, cE, cF, R, cG, cH, cI, cJ, aL, cK int32
	var aM, S, d, cL, cM, cN, cO, aN, cP, aO, g, aP, cQ, cR, cS, cT int32
	var cU, aQ, aR, aS, cV, cW, cX, cY, cZ, aT, aU, aV, c0, c1, aW, c2 int32
	var aX, T, i, c3, c4, c5, c6, aY, c7, aZ, H, a0, c8, c9, da, db int32
	var dc, a1, a2, dd, de, df, dg, a3, dh, di, dj, dk, dl, a4, U, a5 int32
	var a6, dm, dn, do, dp, dq, a7, a8, a9, dr, ds, ba, dt, bb, V, j int32
	var du, dv, dw, dx, bc, dy, bd, I, be, dz, dA, dB, dC, dD, bf, bg int32
	var dE, dF, dG, dH, p, q, k, r, bh, l, u, v, s, J, W, K int32
	var dI, dJ, dK, dL, bi, dM, bj, L, h, bk, dN, dO, dP, dQ, bl, dR int32
	var ae, N, bm, dS, dT, dU, dV, dW, bn, bo, e, dX, bp, bq, w, B int32
	var y, br, bs, bt, bu, bv, bw, bx, C, by, af, bz, bA, bB, bC, ag int32
	var ah, ai, aj, ak, bD, dY, dZ, d0, d1, t, d2, d3, bE, d4, d5, D int32
	var bF, al, bG, bH, bI, d6, d7, bJ, am, bK, bL, X, bM, O, Y, Z int32
	var d8, d9, bN, bO, bP, ea, P, eb, ec, aa, ed, bQ, an, ab, bR, ee int32
	var bS, bT, bU, bV, ef, eg, eh, ei, ej, bW, ek, bX, Q, E, el, em int32
	var en, eo, ep, eq, er, es, et, eu, x, ev, ew int32
	var bY, ao, bZ, b0 int64
	_, _, _, _, _, _, _, _, _ = b3, cv, cF, cX, dg, do, dH, d1, ec
	n = 0
	b1 = m.G0
	c = b1 - 192
	m.G0 = c
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = b2 & 74
	switch ap {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7:
		goto z
	case 8:
		goto A
	default:
	}
	if ap == 64 {
		z = 8
		goto e
	}
z:
	z = 10
e:
	m.StepsLeft = b - 1
	b3 = Fn805(m, c+184, l3+28)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b4 = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = b4
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if b5 != -1 {
		goto B
	}
C:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = b6 - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32((b7-as)>>2) <= uint32(ar) {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(as+ar<<2)))
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn806(m, c+184)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	at = m.T0[b9].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32, int32))(m, c+172, F)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cc != cd {
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	m.StepsLeft = b - 1
	au = m.T0[cf].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(au == -1)
	if au == -1 {
		goto F
	}
	av = l1
G:
	G = cg
	f = av
l:
	if l2 == 0 {
		goto H
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ch != ci {
		goto I
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+36))
	m.StepsLeft = b - 1
	aw = m.T0[ck].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	cl = base.B2i32(aw == -1)
	if G == cl {
		goto f
	}
	if aw == -1 {
		goto J
	}
	ax = l2
K:
	o = ax
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ay < 0 {
		goto L
	}
	az = ay
M:
	if az == 0 {
		ad = c
		goto n
	}
	A = c
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aA == cn {
		goto O
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = cr
P:
	aC = 255
	if aB&aC != at&aC {
		ad = A
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aD == cs {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD + 1
R:
	if A-c <= 159 {
		goto S
	}
	ac = A
T:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if aE < 0 {
		goto U
	}
	aF = aE
V:
	if aF != 0 {
		A = ac
		goto N
	}
	ad = ac
n:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aG == cx {
		goto W
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = cB
X:
	aI = aH & 255
	switch aI - 43 {
	case 0, 2:
		goto Y
	default:
		R = n
	}
o:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cG == cH {
		goto Z
	}
	S = 0
	d = f
aa:
	if o == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cL != cM {
		goto ac
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	aN = m.T0[cO].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cP = base.B2i32(aN == -1)
	if S^cP == 0 {
		goto g
	}
	if aN == -1 {
		goto ad
	}
	aO = o
ae:
	g = aO
p:
	if z != 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aP == cQ {
		goto ag
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = cU
ah:
	if aQ&255 != 48 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aR == aS {
		goto aj
	}
	aT = aR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT
	aU = aS
	aV = aT
ak:
	if aU == aV {
		goto al
	}
	T = 0
	i = d
am:
	if g == 0 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c3 != c4 {
		goto ao
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	m.StepsLeft = b - 1
	aY = m.T0[c6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(aY == -1)
	if T == c7 {
		goto h
	}
	if aY == -1 {
		goto ap
	}
	aZ = g
aq:
	H = aZ
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a0 == c8 {
		goto ar
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = dc
as:
	if (a1|32)&255 != 120 {
		goto at
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a2 == dd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a2 + 1
	p = i
	q = H
	k = 16
	r = n
a:
	bh = 0
	l = ad
	u = bh
	v = p
	s = q
	J = bh
	W = r
	K = n
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aw
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dI != dJ {
		goto ax
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+36))
	m.StepsLeft = b - 1
	bi = m.T0[dL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dM = base.B2i32(bi == -1)
	if bi == -1 {
		goto ay
	}
	bj = v
az:
	L = dM
	h = bj
r:
	if s == 0 {
		goto aA
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dN != dO {
		goto aB
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	bl = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	dR = base.B2i32(bl == -1)
	if bl == -1 {
		goto aC
	}
	ae = s
aD:
	if L == dR {
		t = ae
		goto c
	}
	N = ae
s:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bm == dS {
		goto aE
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bn = dW
aF:
	bo = 255
	e = bn & bo
	if e != at&bo {
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if bp < 0 {
		goto aG
	}
	bq = bp
aH:
	if bq == 0 {
		goto t
	}
	if 159 < l-c {
		ag = l
		ah = u
		ai = J
		aj = W
		ak = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	ag = l + 4
	ah = u
	ai = 0
	aj = W
	ak = K
u:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bD == dY {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bD + 1
aJ:
	l = ag
	u = ah
	v = h
	s = N
	J = ai
	W = aj
	K = ak
	goto av
y:
	z = 0
	goto e
A:
	z = 16
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+172, 186)
	a = m.M
	b = m.StepsLeft
	goto C
b:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ev < 0 {
		goto aK
	}
aL:
	m.G0 = c + 192
	m.StepsLeft = b
	return x
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu | 6
	x = f
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = et | 6
	x = d
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = es | 2
	x = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = er | 2
	x = j
	goto b
c:
	if W == 0 {
		goto aM
	}
	if K&1 != 0 {
		goto aN
	}
	if R == 0 {
		goto aO
	}
	if 2147483649 <= uint32(u) {
		goto aP
	}
	D = 0 - u
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	bF = *(*int32)(unsafe.Add(a, uint32(c)+176))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if al < 0 {
		goto aQ
	}
	bG = al
aR:
	bH = 0
	bI = l - c
	if base.B2i32(bG == bH)|base.B2i32(159 < bI) == bH {
		goto aS
	}
	am = l
	bK = bI
	bL = bF
	X = al
aT:
	if base.I32_extend8_s(X) < 0 {
		goto aU
	}
	bM = X
aV:
	if base.B2i32(bM == 0)|base.B2i32(bK < 5) != 0 {
		goto j
	}
	O = am - 4
	if base.B2i32(c == am)|base.B2i32(uint32(O) <= uint32(c)) == 0 {
		goto aW
	}
	P = X
aX:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ec = base.B2i32(base.I32_extend8_s(P) < 0)
	if base.I32_extend8_s(P) < 0 {
		goto aY
	}
	aa = c + 172
aZ:
	if uint32(c) < uint32(O) {
		goto a0
	}
	bU = aa
a1:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 125 < uint32((bV-1)&255) {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ef-1) < uint32(bV) {
		goto j
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
j:
	if h == 0 {
		goto a3
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if eg != eh {
		goto a4
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	m.StepsLeft = b - 1
	bW = m.T0[ej].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ek = base.B2i32(bW == -1)
	if bW == -1 {
		goto a5
	}
	bX = h
a6:
	Q = ek
	E = bX
v:
	if t == 0 {
		goto a7
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)+12))
	em = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if el != em {
		goto a8
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+36))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if Q^base.B2i32(ep == -1) != 0 {
		x = E
		goto b
	}
w:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eq | 2
	x = E
	goto b
k:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = 1
	f = 0
	goto l
E:
	G = 0
	f = l1
	goto l
F:
	av = 0
	goto G
H:
	if G != 0 {
		goto f
	}
	o = 0
	goto m
I:
	if G != 0 {
		o = l2
		goto m
	}
	goto f
J:
	ax = 0
	goto K
L:
	az = cm
	goto M
O:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+36))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aB = cq
	goto P
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	m.StepsLeft = b - 1
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	ac = A + 4
	goto T
U:
	aF = cw
	goto V
W:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aH = cA
	goto X
Y:
	aJ = base.B2i32(aI == 45)
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aK != cC {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK + 1
		R = aJ
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	R = aJ
	goto o
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	m.StepsLeft = b - 1
	aL = m.T0[cJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cK = base.B2i32(aL == -1)
	if aL == -1 {
		goto a9
	}
	aM = f
ba:
	S = cK
	d = aM
	goto aa
a9:
	aM = 0
	goto ba
ab:
	if S != 0 {
		goto g
	}
	g = 0
	goto p
ac:
	if S != 0 {
		g = o
		goto p
	}
	goto g
ad:
	aO = 0
	goto ae
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a3 == dh {
		goto bc
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = dl
bd:
	U = 16
	if a4&255 != 48 {
		p = d
		q = g
		k = U
		r = n
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a5 == a6 {
		goto be
	}
	a7 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	a8 = a6
	a9 = a7
bf:
	if a8 == a9 {
		goto bg
	}
	V = 0
	j = d
bh:
	if g == 0 {
		goto bi
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if du != dv {
		goto bj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+36))
	m.StepsLeft = b - 1
	bc = m.T0[dx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dy = base.B2i32(bc == -1)
	if V^dy == 0 {
		goto i
	}
	if bc == -1 {
		goto bk
	}
	bd = g
bl:
	I = bd
x:
	be = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if be == dz {
		goto bm
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bf = dD
bn:
	if (bf|32)&255 != 120 {
		goto bo
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bg == dE {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bg + 1
	p = j
	q = I
	k = U
	r = n
	goto a
af:
	if z == 16 {
		goto bb
	}
	p = d
	q = g
	k = z
	r = n
	goto a
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = cT
	goto ah
ai:
	p = d
	q = g
	k = 10
	r = n
	goto a
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cY
	aV = cZ
	goto ak
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	aW = m.T0[c1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = base.B2i32(aW == -1)
	if aW == -1 {
		goto bq
	}
	aX = d
br:
	T = c2
	i = aX
	goto am
bq:
	aX = 0
	goto br
an:
	if T != 0 {
		goto h
	}
	H = 0
	goto q
ao:
	if T != 0 {
		H = g
		goto q
	}
	goto h
ap:
	aZ = 0
	goto aq
ar:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = db
	goto as
at:
	p = i
	q = H
	k = 8
	r = 1
	goto a
au:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+40))
	m.StepsLeft = b - 1
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	p = i
	q = H
	k = 16
	r = n
	goto a
bc:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = dk
	goto bd
be:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+40))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = dp
	a9 = dq
	goto bf
bg:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+36))
	m.StepsLeft = b - 1
	ba = m.T0[ds].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dt = base.B2i32(ba == -1)
	if ba == -1 {
		goto bs
	}
	bb = d
bt:
	V = dt
	j = bb
	goto bh
bs:
	bb = 0
	goto bt
bi:
	if V != 0 {
		goto i
	}
	I = 0
	goto x
bj:
	if V != 0 {
		I = g
		goto x
	}
	goto i
bk:
	bd = 0
	goto bl
bm:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bf = dC
	goto bn
bo:
	p = j
	q = I
	k = U
	r = 1
	goto a
bp:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+40))
	m.StepsLeft = b - 1
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	p = j
	q = I
	k = U
	r = n
	goto a
aw:
	L = 1
	h = 0
	goto r
ax:
	L = 0
	h = v
	goto r
ay:
	bj = 0
	goto az
aA:
	bk = 0
	if L != 0 {
		t = bk
		goto c
	}
	N = bk
	goto s
aB:
	if L != 0 {
		N = s
		goto s
	}
	t = s
	goto c
aC:
	ae = 0
	goto aD
t:
	w = 1
	B = 3
	y = 2
	br = 4
	bs = 12
	bt = 8
	bu = base.B2i32(e == 0)
	bv = bu | bu<<(uint(w)%32)
	bw = bv << (uint(y) % 32)
	bx = base.B2i32(e == 49)<<(uint(w)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(B)%32) | base.B2i32(e == 50)<<(uint(y)%32)) | (base.B2i32(e == 53)<<(uint(w)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(B)%32)|base.B2i32(e == 54)<<(uint(y)%32)))<<(uint(br)%32) | ((base.B2i32(e == 100)<<(uint(w)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(B)%32)|base.B2i32(e == 101)<<(uint(y)%32)))<<(uint(bs)%32) | (base.B2i32(e == 57)<<(uint(w)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(B)%32)|base.B2i32(e == 97)<<(uint(y)%32)))<<(uint(bt)%32)) | (base.B2i32(e == 66)<<(uint(w)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(B)%32)|base.B2i32(e == 67)<<(uint(y)%32))|(base.B2i32(e == 70)<<(uint(w)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(B)%32)|base.B2i32(e == 120)<<(uint(y)%32)))<<(uint(br)%32)|((bv|bw)<<(uint(bs)%32)|(base.B2i32(e == 45)<<(uint(w)%32)|base.B2i32(e == 43)|bw)<<(uint(bt)%32)))<<16
	if bx != 0 {
		goto bu
	}
	C = 26
bv:
	if 21 < uint32(C) {
		t = N
		goto c
	}
	if 15 < uint32(C) {
		goto bw
	}
	by = C
bx:
	if k == 16 {
		goto by
	}
	af = C
bz:
	if k <= af {
		t = N
		goto c
	}
	bY = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(u)
	bz = base.I32_wrap_i64(bY)
	if base.B2i32(int64(uint64(bY)>>32) == 0) == 0 {
		goto bA
	}
	ao = base.I64_extend_i32_s(af) + base.I64_extend_i32_u(bz)
	bZ = 31
	b0 = ao << (uint(bZ) % 64) >> (uint(bZ) % 64)
	bA = base.B2i32(b0 != ao) | base.B2i32(b0 < 0)
	bB = base.I32_wrap_i64(ao)
bB:
	bC = 1
	ag = l
	ah = bB
	ai = J + bC
	aj = 1
	ak = bA | K&bC
	goto u
aE:
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+36))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bn = dV
	goto aF
aG:
	bq = dX
	goto aH
bu:
	C = base.I32_ctz(bx | 67108864)
	goto bv
bw:
	by = C - 6
	goto bx
by:
	af = by
	goto bz
bA:
	bA = 1
	bB = bz
	goto bB
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+40))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aJ
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d2 | 4
	D = 0
	goto d
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d3 | 4
	if R != 0 {
		goto bC
	}
	bE = 2147483647
bD:
	D = bE
	goto d
bC:
	bE = -2147483648
	goto bD
aO:
	if 0 <= u {
		D = u
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d4 | 4
	D = 2147483647
	goto d
aP:
	d5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d5 | 4
	D = -2147483648
	goto d
aQ:
	bG = bF
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bJ = l + 4
	am = bJ
	bK = bJ - c
	bL = d7
	X = d6
	goto aT
aU:
	bM = bL
	goto aV
aW:
	Y = O
	Z = c
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	*(*int32)(unsafe.Add(a, uint32(Y))) = d8
	bN = 4
	bO = Z + bN
	bP = Y - bN
	if uint32(bO) < uint32(bP) {
		Y = bP
		Z = bO
		goto bE
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	P = ea
	goto aX
aY:
	aa = eb
	goto aZ
a0:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.I32_extend8_s(P) < 0 {
		goto bF
	}
	bQ = P & 255
bG:
	an = c
	ab = aa
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32((bR-1)&255) <= 125 {
		goto bI
	}
bJ:
	bS = ab + base.B2i32(1 < aa+bQ-ab)
	bT = an + 4
	if uint32(bT) < uint32(O) {
		an = bT
		ab = bS
		goto bH
	}
	bU = bS
	goto a1
bF:
	bQ = ed
	goto bG
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if ee != bR {
		goto a2
	}
	goto bJ
a3:
	Q = 1
	E = 0
	goto v
a4:
	Q = 0
	E = h
	goto v
a5:
	bX = 0
	goto a6
a7:
	if Q != 0 {
		goto w
	}
	x = E
	goto b
a8:
	if Q == 0 {
		goto w
	}
	x = E
	goto b
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
	goto aL
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cj, c, ck, ax, u, cl, ay, cm, cn, co, az, cp, aA, E, cq int32
	var cr, aB, cs, ct, cu, cv, cw, cx, aC, cy, aD, f, F, cz, cA, cB int32
	var cC, aE, cD, aF, n, cE, aG, aH, v, aI, cF, cG, cH, cI, cJ, aJ int32
	var aK, aL, cK, cL, cM, cN, ag, cO, aM, aN, ah, aO, cP, cQ, cR, cS int32
	var cT, aP, aQ, aR, aS, cU, cV, cW, cX, S, cY, cZ, c0, c1, aT, c2 int32
	var aU, d, T, c3, c4, c5, c6, aV, c7, aW, g, aX, c8, c9, da, db int32
	var dc, aY, aZ, a0, dd, de, df, dg, dh, a1, a2, a3, di, dj, a4, dk int32
	var a5, i, U, dl, dm, dn, do, a6, dp, a7, G, a8, dq, dr, ds, dt int32
	var du, a9, ba, dv, dw, dx, dy, bb, dz, dA, dB, dC, dD, bc, V, bd int32
	var be, dE, dF, dG, dH, dI, bf, bg, bh, dJ, dK, bi, dL, bj, j, W int32
	var dM, dN, dO, dP, bk, dQ, bl, H, bm, dR, dS, dT, dU, dV, bn, bo int32
	var dW, dX, dY, dZ, w, x, y, X, Y, z, Z, k, q, o, aa, I int32
	var J, d0, d1, d2, d3, bp, d4, bq, h, K, br, d5, d6, d7, d8, bs int32
	var d9, ai, L, bt, ea, eb, ec, ed, ee, bu, bv, e, ef, bw, bx, r int32
	var A, t, by, bz, bA, bB, bC, bD, bE, B, bF, aj, bG, bH, ak, al int32
	var am, an, bI, eg, eh, ei, ej, p, ek, el, em, en, bJ, ao, bK, bL int32
	var bM, bN, eo, ep, bO, ap, bP, bQ, ab, bR, aq, N, ac, ad, eq, er int32
	var bS, bT, bU, es, O, et, eu, ae, bV, ev, bW, ar, af, bX, ew, bY int32
	var bZ, b0, b1, ex, ey, ez, eA, eB, b2, eC, b3, C, P, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, s, eN, eO int32
	var as, l, b4, b5, b6, b7, b8, Q, b9, ca, cb, at, cc, au, eP, av int64
	var cd, ce, cf, cg, ch, aw, ci, D int64
	_, _, _, _, _, _, _, _, _ = cl, cN, cX, df, dy, dG, dZ, ej, eu
	R = 0
	cj = m.G0
	c = cj - 208
	m.G0 = c
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ax = ck & 74
	switch ax {
	case 0:
		goto z
	case 1, 2, 3, 4, 5, 6, 7:
		goto A
	case 8:
		goto B
	default:
	}
	if ax == 64 {
		u = 8
		goto e
	}
A:
	u = 10
e:
	m.StepsLeft = b - 1
	cl = Fn805(m, c+200, l3+28)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cm = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cm
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if cn != -1 {
		goto C
	}
D:
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	az = co - 1
	cp = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32((cp-aA)>>2) <= uint32(az) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(aA+az<<2)))
	if E == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn806(m, c+200)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	m.StepsLeft = b - 1
	aB = m.T0[cr].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32, int32))(m, c+188, E)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cu != cv {
		f = l1
		F = R
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+36))
	m.StepsLeft = b - 1
	aC = m.T0[cx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cy = base.B2i32(aC == -1)
	if aC == -1 {
		goto F
	}
	aD = l1
G:
	f = aD
	F = cy
m:
	if l2 == 0 {
		goto H
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cz != cA {
		goto I
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	m.StepsLeft = b - 1
	aE = m.T0[cC].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	cD = base.B2i32(aE == -1)
	if F == cD {
		goto f
	}
	if aE == -1 {
		goto J
	}
	aF = l2
K:
	n = aF
n:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+192))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if aG < 0 {
		goto L
	}
	aH = aG
M:
	if aH == 0 {
		goto N
	}
	v = c + 16
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aI == cF {
		goto P
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = cJ
Q:
	aK = 255
	if aJ&aK != aB&aK {
		ah = v
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aL == cK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL + 1
S:
	if v-(c+16) <= 159 {
		goto T
	}
	ag = v
U:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+192))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if aM < 0 {
		goto V
	}
	aN = aM
W:
	if aN != 0 {
		v = ag
		goto O
	}
	ah = ag
o:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aO == cP {
		goto X
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = cT
Y:
	aQ = aP & 255
	switch aQ - 43 {
	case 0, 2:
		goto Z
	default:
		S = R
	}
p:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cY == cZ {
		goto aa
	}
	d = f
	T = 0
ab:
	if n == 0 {
		goto ac
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c3 != c4 {
		goto ad
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	m.StepsLeft = b - 1
	aV = m.T0[c6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(aV == -1)
	if T^c7 == 0 {
		goto g
	}
	if aV == -1 {
		goto ae
	}
	aW = n
af:
	g = aW
q:
	if u != 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aX == c8 {
		goto ah
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = dc
ai:
	if aY&255 != 48 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aZ == a0 {
		goto ak
	}
	a1 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = a1
	a3 = a0
al:
	if a2 == a3 {
		goto am
	}
	i = d
	U = 0
an:
	if g == 0 {
		goto ao
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dl != dm {
		goto ap
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+36))
	m.StepsLeft = b - 1
	a6 = m.T0[do].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dp = base.B2i32(a6 == -1)
	if U == dp {
		goto h
	}
	if a6 == -1 {
		goto aq
	}
	a7 = g
ar:
	G = a7
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a8 == dq {
		goto as
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = du
at:
	if (a9|32)&255 != 120 {
		goto au
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ba == dv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ba + 1
	w = i
	x = G
	y = 16
b:
	X = w
	Y = x
	z = y
	Z = 0
i:
	as = base.I64_extend_i32_u(z)
	k = ah
	q = X
	o = Y
	aa = Z
	I = 0
	J = R
	l = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto ax
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if d0 != d1 {
		goto ay
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+36))
	m.StepsLeft = b - 1
	bp = m.T0[d3].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	d4 = base.B2i32(bp == -1)
	if bp == -1 {
		goto az
	}
	bq = q
aA:
	h = bq
	K = d4
s:
	if o == 0 {
		goto aB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if d5 != d6 {
		goto aC
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+36))
	m.StepsLeft = b - 1
	bs = m.T0[d8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	d9 = base.B2i32(bs == -1)
	if bs == -1 {
		goto aD
	}
	ai = o
aE:
	if d9 == K {
		p = ai
		goto c
	}
	L = ai
t:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bt == ea {
		goto aF
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = ee
aG:
	bv = 255
	e = bu & bv
	if e != aB&bv {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if bw < 0 {
		goto aH
	}
	bx = bw
aI:
	if bx == 0 {
		goto u
	}
	if 159 < k-(c+16) {
		ak = k
		al = aa
		am = I
		an = J
		aw = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	ak = k + 4
	al = aa
	am = 0
	an = J
	aw = l
v:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bI == eg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bI + 1
aK:
	k = ak
	q = h
	o = L
	aa = al
	I = am
	J = an
	l = aw
	goto aw
z:
	u = 0
	goto e
B:
	u = 16
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 16
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+188, 186)
	a = m.M
	b = m.StepsLeft
	goto D
a:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if eN < 0 {
		goto aL
	}
aM:
	m.G0 = c + 208
	m.StepsLeft = b
	return s
f:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eM | 6
	s = f
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eL | 6
	s = d
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eK | 2
	s = i
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eJ | 2
	s = j
	goto a
c:
	if aa == 0 {
		goto aN
	}
	if J&1 != 0 {
		goto aO
	}
	if S == 0 {
		goto aP
	}
	if 9223372036854775809 <= uint64(l) {
		goto aQ
	}
	D = 0 - l
d:
	*(*int64)(unsafe.Add(a, uint32(l5))) = D
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if ao < 0 {
		goto aR
	}
	bK = ao
aS:
	bL = 0
	bM = c + 16
	bN = k - bM
	if base.B2i32(bK == bL)|base.B2i32(159 < bN) == bL {
		goto aT
	}
	ap = k
	bP = bN
	bQ = bJ
	ab = ao
aU:
	if base.I32_extend8_s(ab) < 0 {
		goto aV
	}
	bR = ab
aW:
	if base.B2i32(bR == 0)|base.B2i32(bP < 5) != 0 {
		goto k
	}
	aq = c + 16
	N = ap - 4
	if base.B2i32(aq == ap)|base.B2i32(uint32(N) <= uint32(aq)) == 0 {
		goto aX
	}
	O = ab
aY:
	et = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eu = base.B2i32(base.I32_extend8_s(O) < 0)
	if base.I32_extend8_s(O) < 0 {
		goto aZ
	}
	ae = c + 188
a0:
	bV = c + 16
	if uint32(bV) < uint32(N) {
		goto a1
	}
	b0 = ae
a2:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if 125 < uint32((b1-1)&255) {
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ex-1) < uint32(b1) {
		goto k
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
k:
	if h == 0 {
		goto a4
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ey != ez {
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+36))
	m.StepsLeft = b - 1
	b2 = m.T0[eB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	eC = base.B2i32(b2 == -1)
	if b2 == -1 {
		goto a6
	}
	b3 = h
a7:
	C = b3
	P = eC
w:
	if p == 0 {
		goto a8
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if eD != eE {
		goto a9
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+36))
	m.StepsLeft = b - 1
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	if P^base.B2i32(eH == -1) != 0 {
		s = C
		goto a
	}
x:
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI | 2
	s = C
	goto a
l:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	f = 0
	F = 1
	goto m
F:
	aD = 0
	goto G
H:
	if F != 0 {
		goto f
	}
	n = 0
	goto n
I:
	if F != 0 {
		n = l2
		goto n
	}
	goto f
J:
	aF = 0
	goto K
L:
	aH = cE
	goto M
N:
	ah = c + 16
	goto o
P:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = cI
	goto Q
R:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	ag = v + 4
	goto U
V:
	aN = cO
	goto W
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aP = cS
	goto Y
Z:
	aR = base.B2i32(aQ == 45)
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aS != cU {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS + 1
		S = aR
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	S = aR
	goto p
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	aT = m.T0[c1].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	c2 = base.B2i32(aT == -1)
	if aT == -1 {
		goto ba
	}
	aU = f
bb:
	d = aU
	T = c2
	goto ab
ba:
	aU = 0
	goto bb
ac:
	if T != 0 {
		goto g
	}
	g = 0
	goto q
ad:
	if T != 0 {
		g = n
		goto q
	}
	goto g
ae:
	aW = 0
	goto af
bc:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bb == dz {
		goto bd
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = dD
be:
	V = 16
	if bc&255 != 48 {
		w = d
		x = g
		y = V
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bd == be {
		goto bf
	}
	bf = bd + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = bf
	bh = be
bg:
	if bg == bh {
		goto bh
	}
	j = d
	W = 0
bi:
	if g == 0 {
		goto bj
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dM != dN {
		goto bk
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+36))
	m.StepsLeft = b - 1
	bk = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(bk == -1)
	if W^dQ == 0 {
		goto j
	}
	if bk == -1 {
		goto bl
	}
	bl = g
bm:
	H = bl
y:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bm == dR {
		goto bn
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bn = dV
bo:
	if (bn|32)&255 != 120 {
		goto bp
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bo == dW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bo + 1
	w = j
	x = H
	y = V
	goto b
ag:
	if u == 16 {
		goto bc
	}
	X = d
	Y = g
	z = u
	Z = R
	goto i
ah:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aY = db
	goto ai
aj:
	w = d
	x = g
	y = 10
	goto b
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+40))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = dh
	a3 = dg
	goto al
am:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	a4 = m.T0[dj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dk = base.B2i32(a4 == -1)
	if a4 == -1 {
		goto br
	}
	a5 = d
bs:
	i = a5
	U = dk
	goto an
br:
	a5 = 0
	goto bs
ao:
	if U != 0 {
		goto h
	}
	G = 0
	goto r
ap:
	if U != 0 {
		G = g
		goto r
	}
	goto h
aq:
	a7 = 0
	goto ar
as:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+36))
	m.StepsLeft = b - 1
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a9 = dt
	goto at
au:
	X = i
	Y = G
	z = 8
	Z = 1
	goto i
av:
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+40))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	w = i
	x = G
	y = 16
	goto b
bd:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bc = dC
	goto be
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = dI
	bh = dH
	goto bg
bh:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	bi = m.T0[dK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dL = base.B2i32(bi == -1)
	if bi == -1 {
		goto bt
	}
	bj = d
bu:
	j = bj
	W = dL
	goto bi
bt:
	bj = 0
	goto bu
bj:
	if W != 0 {
		goto j
	}
	H = 0
	goto y
bk:
	if W != 0 {
		H = g
		goto y
	}
	goto j
bl:
	bl = 0
	goto bm
bn:
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+36))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bn = dU
	goto bo
bp:
	X = j
	Y = H
	z = V
	Z = 1
	goto i
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+40))
	m.StepsLeft = b - 1
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	w = j
	x = H
	y = V
	goto b
ax:
	h = 0
	K = 1
	goto s
ay:
	h = q
	K = 0
	goto s
az:
	bq = 0
	goto aA
aB:
	br = 0
	if K != 0 {
		p = br
		goto c
	}
	L = br
	goto t
aC:
	if K != 0 {
		L = o
		goto t
	}
	p = o
	goto c
aD:
	ai = 0
	goto aE
u:
	r = 1
	A = 3
	t = 2
	by = 4
	bz = 12
	bA = 8
	bB = base.B2i32(e == 0)
	bC = bB | bB<<(uint(r)%32)
	bD = bC << (uint(t) % 32)
	bE = base.B2i32(e == 49)<<(uint(r)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(A)%32) | base.B2i32(e == 50)<<(uint(t)%32)) | (base.B2i32(e == 53)<<(uint(r)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(A)%32)|base.B2i32(e == 54)<<(uint(t)%32)))<<(uint(by)%32) | ((base.B2i32(e == 100)<<(uint(r)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(A)%32)|base.B2i32(e == 101)<<(uint(t)%32)))<<(uint(bz)%32) | (base.B2i32(e == 57)<<(uint(r)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(A)%32)|base.B2i32(e == 97)<<(uint(t)%32)))<<(uint(bA)%32)) | (base.B2i32(e == 66)<<(uint(r)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(A)%32)|base.B2i32(e == 67)<<(uint(t)%32))|(base.B2i32(e == 70)<<(uint(r)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(A)%32)|base.B2i32(e == 120)<<(uint(t)%32)))<<(uint(by)%32)|((bC|bD)<<(uint(bz)%32)|(base.B2i32(e == 45)<<(uint(r)%32)|base.B2i32(e == 43)|bD)<<(uint(bA)%32)))<<16
	if bE != 0 {
		goto bv
	}
	B = 26
bw:
	if 21 < uint32(B) {
		p = L
		goto c
	}
	if 15 < uint32(B) {
		goto bx
	}
	bF = B
by:
	if z == 16 {
		goto bz
	}
	aj = B
bA:
	if z <= aj {
		p = L
		goto c
	}
	b4 = 0
	b5 = 4294967295
	b6 = l & b5
	b7 = as & b5
	b8 = b6 * b7
	Q = 32
	b9 = int64(uint64(l) >> (uint(Q) % 64))
	ca = b7 * b9
	cb = int64(uint64(as) >> (uint(Q) % 64))
	at = ca + b6*cb
	cc = b8 + at<<(uint(Q)%64)
	*(*int64)(unsafe.Add(a, uint32(c))) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cc) < uint64(b8))) + (b9*cb + (base.I64_extend_i32_u(base.B2i32(uint64(at) < uint64(ca)))<<(uint(Q)%64) | int64(uint64(at)>>(uint(Q)%64)))) + (as*b4 + b4*l)
	bG = 1
	au = *(*int64)(unsafe.Add(a, uint32(c)))
	eP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eP == 0 {
		goto bB
	}
	ch = au
	bH = 1
bC:
	ak = k
	al = bG
	am = I + bG
	an = bH | J&1
	aw = ch
	goto v
aF:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+36))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bu = ed
	goto aG
aH:
	bx = ef
	goto aI
bv:
	B = base.I32_ctz(bE | 67108864)
	goto bw
bx:
	bF = B - 6
	goto by
bz:
	aj = bF
	goto bA
bB:
	av = 0
	cd = base.I64_extend_i32_s(aj)
	ce = au + cd
	cf = base.I64_extend_i32_u(base.B2i32(uint64(ce) < uint64(au))) + cd>>63
	cg = av - cf&1
	ch = ce
	bH = base.B2i32(cg^cf != av) | base.B2i32(cg < av)
	goto bC
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+40))
	m.StepsLeft = b - 1
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aK
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ek | 4
	D = 0
	goto d
aO:
	el = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = el | 4
	if S != 0 {
		goto bD
	}
	ci = 9223372036854775807
bE:
	D = ci
	goto d
bD:
	ci = int64(-9223372036854775807 - 1)
	goto bE
aP:
	if 0 <= l {
		D = l
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = em | 4
	D = 9223372036854775807
	goto d
aQ:
	en = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = en | 4
	D = int64(-9223372036854775807 - 1)
	goto d
aR:
	bK = bJ
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+199)))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bO = k + 4
	ap = bO
	bP = bO - bM
	bQ = ep
	ab = eo
	goto aU
aV:
	bR = bQ
	goto aW
aX:
	ac = N
	ad = aq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq
	bS = 4
	bT = ad + bS
	bU = ac - bS
	if uint32(bT) < uint32(bU) {
		ac = bU
		ad = bT
		goto bF
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+199)))
	O = es
	goto aY
aZ:
	ae = et
	goto a0
a1:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if base.I32_extend8_s(O) < 0 {
		goto bG
	}
	bW = O & 255
bH:
	ar = bV
	af = ae
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((bX-1)&255) <= 125 {
		goto bJ
	}
bK:
	bY = af + base.B2i32(1 < ae+bW-af)
	bZ = ar + 4
	if uint32(bZ) < uint32(N) {
		ar = bZ
		af = bY
		goto bI
	}
	b0 = bY
	goto a2
bG:
	bW = ev
	goto bH
bJ:
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ew != bX {
		goto a3
	}
	goto bK
a4:
	C = 0
	P = 1
	goto w
a5:
	C = h
	P = 0
	goto w
a6:
	b3 = 0
	goto a7
a8:
	if P != 0 {
		goto x
	}
	s = C
	goto a
a9:
	if P == 0 {
		goto x
	}
	s = C
	goto a
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
	goto aM
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, dk, b, Y, aZ, a0, f, dl, dm, k, a1, a2, am, ab, dn, do int32
	var dp, dq, u, a3, dr, a4, ds, dt, du, dv, dw, dx, l, an, dy, a5 int32
	var dz, a6, a7, dA, dB, a8, a9, dC, dD, L, v, dE, ba, N, ao, dF int32
	var dG, bb, bc, dH, dI, dJ, dK, n, o, ac, dL, dM, ad, bd, dN, dO int32
	var O, dP, dQ, be, ae, bf, dR, dS, dT, dU, p, q, P, dV, dW, Q int32
	var bg, dX, dY, dZ, bh, bi, bj, bk, d0, d1, d2, ap, R, bl, af, d3 int32
	var g, w, d4, F, d5, d6, bm, aq, d7, d8, ar, d9, bn, bo, ea, bp int32
	var as, bq, br, bs, bt, eb, ec, bu, ag, ed, d, x, ee, G, ef, eg int32
	var bv, at, eh, ei, au, ej, bw, bx, ek, by, av, bz, bA, bB, bC, el int32
	var em, bD, en, eo, aw, r, bE, bF, bG, ep, ah, eq, h, y, er, H int32
	var es, et, bH, ax, eu, ev, ay, ew, bI, bJ, ex, bK, az, bL, bM, bN int32
	var bO, ey, ez, bP, S, z, eA, eB, eC, bQ, bR, bS, s, ai, eD, bT int32
	var eE, eF, eG, eH, eI, bU, eJ, bV, bW, bX, eK, eL, bY, eM, bZ, b0 int32
	var aA, aB, eN, A, eO, b1, aC, b2, b3, b4, aD, eP, eQ, b5, eR, eS int32
	var b6, eT, eU, eV, eW, b7, aE, eX, eY, eZ, b8, b9, e0, ca, cb, cc int32
	var e1, e2, e3, e4, cd, aF, e5, ce, cf, T, e6, e7, e8, Z, e9, fa int32
	var fb, fc, aj, fd, cg, fe, ff, ak, ch, ci, fg, U, fh, i, B, fi int32
	var I, fj, fk, cj, aG, fl, fm, aH, fn, ck, cl, fo, cm, aI, cn, co int32
	var cp, cq, fp, fq, cr, cs, ct, al, fr, e, C, fs, J, ft, fu, cu int32
	var aJ, fv, fw, aK, fx, cv, cw, fy, cx, aL, cy, cz, cA, cB, fz, fA int32
	var cC, fB, fC, aM, t, cD, cE, cF, fD, cG, fE, V, fF, j, D, fG int32
	var K, fH, fI, cH, aN, fJ, fK, aO, fL, cI, cJ, fM, cK, aP, cL, cM int32
	var cN, cO, fN, fO, cP, cQ, cR, fP, fQ, aQ, fR, cS, aR, fS, E, fT int32
	var fU, aS, fV, cT, fW, aT, fX, fY, fZ, aa, f0, f1, aU, f2, f3, aV int32
	var f4, f5, aW, f6, f7, W, f8, f9, cU int32
	var ga, cV, cW, cX, cY, cZ, gb, c0, aX, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, gc, db, aY, dc, dd, de, df, dg, dh, di, dj, gd int64
	_ = eX
	X = 0
	dk = m.G0
	b = dk - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Y = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aZ = base.B2i32(ga == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aZ)
	if aZ == X {
		goto x
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dl
	if l1 == a0 {
		goto y
	}
	cV = *(*int64)(unsafe.Add(a, uint32(Y)))
	if cV&-4294967296 != -498216206336 {
		goto z
	}
	ab = base.I32_wrap_i64(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if do&48 != 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq != 25437567 {
		goto q
	}
	u = ab
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if dr&48 != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ds != 25437567 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+672))
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if du == dw {
		goto D
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+9)))
	if dx != 0 {
		L = 0
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if l == 0 {
		L = l
		goto c
	}
	an = l & -1048576
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if dy != 0 {
		L = l
		goto c
	}
	a5 = an - -64
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5+int32(uint32(l)>>6)&16380-256)))))
	a6 = int32(uint32(l) >> 3)
	if int32(uint32(dz)>>(uint(a6)%32))&1 != 0 {
		L = l
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	if dA != 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if dB == 1 {
		L = l
		goto c
	}
	a8 = 1
	a9 = a6&131071 + a8
	dC = 0
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5+int32(uint32(a9)>>3)&32764-256)))))
	if int32(uint32(dD)>>(uint(a9)%32))&a8 == dC {
		L = l
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
	L = l
c:
	v = L
g:
	if v != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dE
	if v == 0 {
		goto H
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(N)
	ao = b + 124
	m.StepsLeft = c - 1
	dF = Fn1234(m, l0, ao, b+44, b+112, b+108, b+107)
	a = m.M
	c = m.StepsLeft
	if dF == N {
		aW = N
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = b + 92
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dG
	bc = *(*int32)(unsafe.Add(a, uint32(Y+l1<<3)))
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc != dH {
		goto I
	}
J:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	ad = *(*int32)(unsafe.Add(a, uint32(dM)))
	bd = 0
	if base.B2i32(base.B2i32(ad == 25454080)|base.B2i32(ad == 25454032) == bd)&base.B2i32(ad != 25454056) == bd {
		goto K
	}
	if ad != 25489056 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dN)+8))))
	bQ = dO
L:
	if uint32(o+n) <= uint32(bQ) {
		goto o
	}
	bR = 25
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, bR, 0, 1)
	a = m.M
	c = m.StepsLeft
	aV = N
s:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	aW = aV
r:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	W = aW
e:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	cU = W
N:
	m.G0 = b + 144
	m.StepsLeft = c
	return cU
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8402521
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	cU = X
	goto N
y:
	dm = m.G0
	k = dm - 144
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 1
	a1 = k + 96
	m.StepsLeft = c - 1
	Fn1068(m, a1, k+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	a2 = k + 48
	m.StepsLeft = c - 1
	Fn1068(m, a2, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(k))) = 8453350
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, k)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + 144
	W = X
	goto e
z:
	m.StepsLeft = c - 1
	am = Fn6416(m, l0, 1, Y, 25355324)
	a = m.M
	c = m.StepsLeft
	if am == 0 {
		W = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8427096
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	W = X
	goto e
o:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if s == 0 {
		goto d
	}
	ai = s & -1048576
	eD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eD != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)+8))))
	if eE != 0 {
		goto O
	}
	bU = ai - -64
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU+int32(uint32(s)>>6)&16380-256)))))
	bV = int32(uint32(s) >> 3)
	if int32(uint32(eJ)>>(uint(bV)%32))&1 != 0 {
		goto d
	}
	bW = 1
	bX = bV&131071 + bW
	eK = 0
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU+int32(uint32(bX)>>3)&32764-256)))))
	if int32(uint32(eL)>>(uint(bX)%32))&bW == eK {
		goto d
	}
	bY = 7
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(eM<<2)+uint32(_consts[2])))
	if uint32(bY) <= uint32(bZ) {
		goto P
	}
	b0 = bZ
Q:
	aA = s | b0
	aB = 0
	eN = m.G0
	A = eN - 16
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(aB)
	eO = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eO+172)))
	if b1 != 0 {
		goto R
	}
	b4 = aB
S:
	aD = aA & -1048576
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if eP == 0 {
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA&-8-8)))
	b5 = eQ & -4
U:
	eR = *(*int32)(unsafe.Add(a, uint32(b5)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if eS != 1 {
		goto V
	}
	b7 = b4
W:
	if b7 == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aE == 0 {
		goto t
	}
	eX = 8
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	eZ = eY - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aE)+8)), uint32(eZ))
t:
	m.G0 = A + 16
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = b + 80
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cb != 0 {
		goto X
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b9+56)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cc)+360))
	if e1 != 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	e2 = Fn6632(m, l0, b+88, 45, 1)
	a = m.M
	c = m.StepsLeft
	if e2 == 0 {
		goto Z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+56)))
	cd = e4
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	if aF == 0 {
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ce = aF
	cf = e5
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	Z = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)+792))
	*(*int32)(unsafe.Add(a, uint32(Z)+792)) = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Z
	fa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(Z)))
	aj = b - -64
	m.StepsLeft = c - 1
	fd = Fn6436(m, fc, l0, aj)
	a = m.M
	c = m.StepsLeft
	if fd != 0 {
		goto ad
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T
	if T != 0 {
		goto ae
	}
	cS = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cS
	aR = 0
	if aQ == aR {
		aa = aR
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aQ)+792))
	*(*int32)(unsafe.Add(a, uint32(aQ)+792)) = fS - 1
	aa = aR
h:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	aU = aa
u:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	aV = aU
	goto s
ag:
	eC = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	bQ = eC
	goto L
q:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(O)
	m.StepsLeft = c - 1
	dP = Fn1234(m, l0, b+40, b+44, b+92, b+80, b+68)
	a = m.M
	c = m.StepsLeft
	if dP == O {
		W = O
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	be = b + 116
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	ae = b + 124
	bf = *(*int32)(unsafe.Add(a, uint32(Y+l1<<3)))
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf != dR {
		goto ah
	}
ai:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	Q = *(*int32)(unsafe.Add(a, uint32(dW)))
	bg = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bg)&base.B2i32(Q != 25454056) == bg {
		goto aj
	}
	if Q != 25489056 {
		ap = P
		R = Q
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P+16)))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)+8))))
	bh = dZ
ak:
	if uint32(p+q) <= uint32(bh) {
		goto al
	}
	bi = 25
am:
	bj = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, bi, bj, 1)
	a = m.M
	c = m.StepsLeft
	z = bj
a:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	W = z
	goto e
B:
	v = u
	goto g
C:
	v = u
	goto g
D:
	v = u
	goto g
E:
	m.StepsLeft = c - 1
	Fn3537(m, l)
	a = m.M
	c = m.StepsLeft
	v = l
	goto g
F:
	if u != v {
		u = v
		goto A
	}
	goto G
H:
	ba = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, ba, 1)
	a = m.M
	c = m.StepsLeft
	aW = ba
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	m.StepsLeft = c - 1
	dI = Fn6852(m, l0, b+136, 45, b+100)
	a = m.M
	c = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dI == 0 {
		aV = N
		goto s
	}
	goto J
an:
	if base.B2i32(cW&16 == 0) == 0 {
		goto ag
	}
	goto o
K:
	cW = *(*int64)(unsafe.Add(a, uint32(ac+40)))
	if cW&8 == 0 {
		goto an
	}
	bR = 602
	goto M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	m.StepsLeft = c - 1
	dS = Fn6852(m, l0, b+136, 45, ae)
	a = m.M
	c = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dS == 0 {
		z = O
		goto a
	}
	goto ai
p:
	bl = 0
	if base.B2i32(base.B2i32(R == 25454080)|base.B2i32(R == 25454032) == bl)&base.B2i32(R != 25454056) == bl {
		goto ao
	}
	if R != 25489056 {
		goto v
	}
ap:
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	ed = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(ed)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c - 1
	d = Fn6851(m, l0, 25358416, ae, b+128)
	a = m.M
	c = m.StepsLeft
	if d == ag {
		z = ag
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d - -64))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(d+56))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(d+48))) = gb | -515396075520
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ee = m.G0
	G = ee - 16
	m.G0 = G
	if x != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = -515396075520
	bz = 0
	m.StepsLeft = c - 1
	Fn1206(m, d, bz, G+8)
	a = m.M
	c = m.StepsLeft
	bA = d + 48
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(bA)
	bB = p * 1
	if bB == bz {
		goto i
	}
	base.MemoryFill(m, bA, int32(0), bB)
i:
	bD = 1
ar:
	m.G0 = G + 16
	if bD == 0 {
		z = ag
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en-16))))
	if eo&8 != 0 {
		S = d
		goto f
	}
	aw = 16
	r = d + aw
	aX = *(*int64)(unsafe.Add(a, uint32(r)+48))
	bE = base.I32_wrap_i64(aX)
	c1 = *(*int64)(unsafe.Add(a, uint32(r)))
	if c1&-4294967296 == -515396075520 {
		goto as
	}
	bF = base.I32_wrap_i64(c1) + aw
at:
	c2 = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	bG = base.I32_wrap_i64(c2)
	if uint32(bG) < uint32(bE) {
		goto au
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if ep != 0 {
		goto av
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if uint32(bG) < uint32(base.I32_wrap_i64(c4)+bE) {
		goto aw
	}
	c5 = c4 & 4294967295
ax:
	c6 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aX & c6
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c5 & c6
	S = d
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(S) | -498216206336
	z = 1
	goto a
al:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ap = bk
	R = d2
	goto p
aj:
	cX = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(cX&8 == 0) == 0 {
		bi = 602
		goto am
	}
	if cX&16 == 0 {
		ap = P
		R = Q
		goto p
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P+24)))
	bh = dX
	goto ak
aw:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c8
	S = d
	goto f
v:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	eq = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(eq)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25358528, ae, b+128)
	a = m.M
	c = m.StepsLeft
	if h == ah {
		z = ah
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	er = m.G0
	H = er - 16
	m.G0 = H
	if y != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(h+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(h+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = -515396075520
	bL = 0
	m.StepsLeft = c - 1
	Fn1206(m, h, bL, H+8)
	a = m.M
	c = m.StepsLeft
	bM = h + 48
	*(*int64)(unsafe.Add(a, uint32(h+40))) = base.I64_extend_i32_u(bM)
	bN = p * 1
	if bN == bL {
		goto j
	}
	base.MemoryFill(m, bM, int32(0), bN)
j:
	bP = 1
az:
	m.G0 = H + 16
	if bP == 0 {
		z = ah
		goto a
	}
	S = h
	goto f
ao:
	cY = *(*int64)(unsafe.Add(a, uint32(ap+40)))
	if base.B2i32(cY&16 == 0) == 0 {
		goto ap
	}
	if cY&128 == 0 {
		goto v
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	d3 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c - 1
	g = Fn6851(m, l0, 25358440, ae, b+128)
	a = m.M
	c = m.StepsLeft
	if g == af {
		z = af
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d4 = m.G0
	F = d4 - 16
	m.G0 = F
	if w != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(g+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(g+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = -515396075520
	bq = 0
	m.StepsLeft = c - 1
	Fn1206(m, g, bq, F+8)
	a = m.M
	c = m.StepsLeft
	br = g + 48
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(br)
	bs = p * 1
	if bs == bq {
		goto k
	}
	base.MemoryFill(m, br, int32(0), bs)
k:
	bu = 1
aB:
	m.G0 = F + 16
	if bu != 0 {
		S = g
		goto f
	}
	z = af
	goto a
aC:
	bt = 0
	eb = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m.StepsLeft = c - 1
	ec = Fn5308(m, eb+104, l0, w, g)
	a = m.M
	c = m.StepsLeft
	if ec == bt {
		bu = bt
		goto aB
	}
	goto k
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bm = *(*int32)(unsafe.Add(a, uint32(d6)))
	if base.B2i32(bm != 25489032)&base.B2i32(bm != 25489056) == 0 {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(g+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(g+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(w) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, g, 0, F+8)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(w+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(w)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	if base.B2i32(ar == 25454080)|base.B2i32(ar == 25454032)|base.B2i32(ar == 25454056) != 0 {
		goto aF
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d9 != 0 {
		goto aG
	}
	bn = 24
aH:
	bo = aq + bn
aI:
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(bo + q)
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(ea)))
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(base.B2i32(as == 25454080)|base.B2i32(as == 25454032) == 0)&base.B2i32(as != 25454056) != 0 {
		goto k
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(w+32)))
	if base.B2i32(cZ&-4294967296 == -498216206336)&base.B2i32(cZ&4294967295 != 0) != 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, w, 2, F+8)
	a = m.M
	c = m.StepsLeft
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 25516600
	goto aE
aF:
	bo = aq
	goto aI
aG:
	bn = 96
	goto aH
aJ:
	bC = 0
	el = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = c - 1
	em = Fn5308(m, el+104, l0, x, d)
	a = m.M
	c = m.StepsLeft
	if em == bC {
		bD = bC
		goto ar
	}
	goto i
aq:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bv = *(*int32)(unsafe.Add(a, uint32(eg)))
	if base.B2i32(bv != 25489032)&base.B2i32(bv != 25489056) == 0 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(x) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, d, 0, G+8)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	au = *(*int32)(unsafe.Add(a, uint32(ei)))
	if base.B2i32(au == 25454080)|base.B2i32(au == 25454032)|base.B2i32(au == 25454056) != 0 {
		goto aM
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ej != 0 {
		goto aN
	}
	bw = 24
aO:
	bx = at + bw
aP:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(bx + q)
	ek = *(*int32)(unsafe.Add(a, uint32(x)))
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.B2i32(base.B2i32(av == 25454080)|base.B2i32(av == 25454032) == 0)&base.B2i32(av != 25454056) != 0 {
		goto i
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(x+32)))
	if base.B2i32(c0&-4294967296 == -498216206336)&base.B2i32(c0&4294967295 != 0) != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(d) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, x, 2, G+8)
	a = m.M
	c = m.StepsLeft
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25516600
	goto aL
aM:
	bx = at
	goto aP
aN:
	bw = 96
	goto aO
as:
	bF = aw
	goto at
au:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c3
	S = d
	goto f
av:
	c5 = c2 - aX
	goto ax
aQ:
	bO = 0
	ey = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = c - 1
	ez = Fn5308(m, ey+104, l0, y, h)
	a = m.M
	c = m.StepsLeft
	if ez == bO {
		bP = bO
		goto az
	}
	goto j
ay:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bH = *(*int32)(unsafe.Add(a, uint32(et)))
	if base.B2i32(bH != 25489032)&base.B2i32(bH != 25489056) == 0 {
		goto aR
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(h+24))) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(h+32))) = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(y) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, h, 0, H+8)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ay = *(*int32)(unsafe.Add(a, uint32(ev)))
	if base.B2i32(ay == 25454080)|base.B2i32(ay == 25454032)|base.B2i32(ay == 25454056) != 0 {
		goto aT
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ew != 0 {
		goto aU
	}
	bI = 24
aV:
	bJ = ax + bI
aW:
	*(*int64)(unsafe.Add(a, uint32(h+40))) = base.I64_extend_i32_u(bJ + q)
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	bK = *(*int32)(unsafe.Add(a, uint32(ex)))
	az = *(*int32)(unsafe.Add(a, uint32(bK)))
	if base.B2i32(base.B2i32(az == 25454080)|base.B2i32(az == 25454032) == 0)&base.B2i32(az != 25454056) != 0 {
		goto j
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(y+32)))
	if base.B2i32(c7&-4294967296 == -498216206336)&base.B2i32(c7&4294967295 != 0) != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(h) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, y, 2, H+8)
	a = m.M
	c = m.StepsLeft
	goto j
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25516600
	goto aS
aT:
	bJ = ax
	goto aW
aU:
	bI = 96
	goto aV
O:
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(eF)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, eG, s, eI)
	a = m.M
	c = m.StepsLeft
	goto d
P:
	b0 = bY
	goto Q
R:
	aC = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aC
	if aC != 0 {
		goto aX
	}
aY:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(b3)
	b4 = b3
	goto S
aX:
	b2 = 0
	m.StepsLeft = c - 1
	Fn1154(m, aC, 8495374, b2, A+8, 31, b2)
	a = m.M
	c = m.StepsLeft
	goto aY
aZ:
	b8 = 0
	m.StepsLeft = c - 1
	Fn10874(m, b8, b8)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b5 = aD + 32
	goto U
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(b6)+3444))
	if eT == 0 {
		goto aZ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b6)+3440))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = c - 1
	Fn3524(m, eV, aA)
	a = m.M
	c = m.StepsLeft
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	b7 = eW
	goto W
X:
	ce = cb
	cf = ca
	goto ac
Y:
	cd = cc
	goto aa
Z:
	aU = 0
	goto u
ab:
	aU = 0
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	fT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T
	if T != 0 {
		goto a0
	}
	cT = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cT
	if aS != 0 {
		goto a2
	}
a3:
	aT = 0
	if E == aT {
		aa = aT
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.StepsLeft = c - 1
	fZ = Fn6436(m, fY, l0, b+76)
	a = m.M
	c = m.StepsLeft
	if fZ == 0 {
		aa = aT
		goto h
	}
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gd | -498216206336
	aa = 1
	goto h
a4:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dj
	E = e
	goto b
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ak = *(*int32)(unsafe.Add(a, uint32(ff)))
	ch = 0
	if base.B2i32(base.B2i32(ak == 25454080)|base.B2i32(ak == 25454032) == ch)&base.B2i32(ak != 25454056) == ch {
		goto a5
	}
	if ak != 25489056 {
		goto w
	}
a6:
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	fr = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(fr)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c - 1
	e = Fn6851(m, l0, 25358416, aj, b+128)
	a = m.M
	c = m.StepsLeft
	if e == al {
		E = al
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(e+56))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(e+48))) = gc | -515396075520
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fs = m.G0
	J = fs - 16
	m.G0 = J
	if C != 0 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(e+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(e+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = -515396075520
	cy = 0
	m.StepsLeft = c - 1
	Fn1206(m, e, cy, J+8)
	a = m.M
	c = m.StepsLeft
	cz = e + 48
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(cz)
	cA = n * 1
	if cA == cy {
		goto l
	}
	base.MemoryFill(m, cz, int32(0), cA)
l:
	cC = 1
a8:
	m.G0 = J + 16
	if cC == 0 {
		E = al
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB-16))))
	if fC&8 != 0 {
		goto a9
	}
	aM = 16
	t = e + aM
	aY = *(*int64)(unsafe.Add(a, uint32(t)+48))
	cD = base.I32_wrap_i64(aY)
	dc = *(*int64)(unsafe.Add(a, uint32(t)))
	if dc&-4294967296 == -515396075520 {
		goto ba
	}
	cE = base.I32_wrap_i64(dc) + aM
bb:
	dd = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	cF = base.I32_wrap_i64(dd)
	if uint32(cF) < uint32(cD) {
		goto bc
	}
	fD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if fD != 0 {
		goto bd
	}
	df = *(*int64)(unsafe.Add(a, uint32(t)+40))
	if uint32(cF) < uint32(base.I32_wrap_i64(df)+cD) {
		goto a4
	}
	dg = df & 4294967295
be:
	dh = 4294967295
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aY & dh
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dg & dh
	E = e
	goto b
w:
	cG = 0
	fE = m.G0
	V = fE - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cG
	fF = 45
	*(*uint8)(unsafe.Add(a, uint32(V)+8)) = uint8(fF)
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25358528, aj, V)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto bf
	}
	cR = cG
bg:
	m.G0 = V + 16
	E = cR
	goto b
a5:
	c9 = *(*int64)(unsafe.Add(a, uint32(cg+40)))
	if base.B2i32(c9&16 == 0) == 0 {
		goto a6
	}
	if c9&128 == 0 {
		goto w
	}
	ci = 0
	fg = m.G0
	U = fg - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ci
	fh = 45
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(fh)
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25358440, aj, U)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto bh
	}
	ct = ci
bi:
	m.G0 = U + 16
	E = ct
	goto b
bh:
	B = *(*int32)(unsafe.Add(a, uint32(ao)))
	fi = m.G0
	I = fi - 16
	m.G0 = I
	if B != 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(i+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = -515396075520
	cn = 0
	m.StepsLeft = c - 1
	Fn1206(m, i, cn, I+8)
	a = m.M
	c = m.StepsLeft
	co = i + 48
	*(*int64)(unsafe.Add(a, uint32(i+40))) = base.I64_extend_i32_u(co)
	cp = n * 1
	if cp == cn {
		goto m
	}
	base.MemoryFill(m, co, int32(0), cp)
m:
	cr = 1
bk:
	m.G0 = I + 16
	if cr != 0 {
		goto bl
	}
	cs = 0
bm:
	ct = cs
	goto bi
bn:
	cq = 0
	fp = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = c - 1
	fq = Fn5308(m, fp+104, l0, B, i)
	a = m.M
	c = m.StepsLeft
	if fq == cq {
		cr = cq
		goto bk
	}
	goto m
bj:
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cj = *(*int32)(unsafe.Add(a, uint32(fk)))
	if base.B2i32(cj != 25489032)&base.B2i32(cj != 25489056) == 0 {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(i+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(B) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, i, 0, I+8)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(B+16)))
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aH = *(*int32)(unsafe.Add(a, uint32(fm)))
	if base.B2i32(aH == 25454080)|base.B2i32(aH == 25454032)|base.B2i32(aH == 25454056) != 0 {
		goto bq
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if fn != 0 {
		goto br
	}
	ck = 24
bs:
	cl = aG + ck
bt:
	*(*int64)(unsafe.Add(a, uint32(i+40))) = base.I64_extend_i32_u(cl + o)
	fo = *(*int32)(unsafe.Add(a, uint32(B)))
	cm = *(*int32)(unsafe.Add(a, uint32(fo)))
	aI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.B2i32(base.B2i32(aI == 25454080)|base.B2i32(aI == 25454032) == 0)&base.B2i32(aI != 25454056) != 0 {
		goto m
	}
	da = *(*int64)(unsafe.Add(a, uint32(B+32)))
	if base.B2i32(da&-4294967296 == -498216206336)&base.B2i32(da&4294967295 != 0) != 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(i) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, B, 2, I+8)
	a = m.M
	c = m.StepsLeft
	goto m
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25516600
	goto bp
bq:
	cl = aG
	goto bt
br:
	ck = 96
	goto bs
bl:
	cs = i
	goto bm
bu:
	cB = 0
	fz = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.StepsLeft = c - 1
	fA = Fn5308(m, fz+104, l0, C, e)
	a = m.M
	c = m.StepsLeft
	if fA == cB {
		cC = cB
		goto a8
	}
	goto l
a7:
	ft = *(*int32)(unsafe.Add(a, uint32(C)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if base.B2i32(cu != 25489032)&base.B2i32(cu != 25489056) == 0 {
		goto bv
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(e+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(C) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, e, 0, J+8)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if base.B2i32(aK == 25454080)|base.B2i32(aK == 25454032)|base.B2i32(aK == 25454056) != 0 {
		goto bx
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fx != 0 {
		goto by
	}
	cv = 24
bz:
	cw = aJ + cv
bA:
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(cw + o)
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = *(*int32)(unsafe.Add(a, uint32(fy)))
	aL = *(*int32)(unsafe.Add(a, uint32(cx)))
	if base.B2i32(base.B2i32(aL == 25454080)|base.B2i32(aL == 25454032) == 0)&base.B2i32(aL != 25454056) != 0 {
		goto l
	}
	db = *(*int64)(unsafe.Add(a, uint32(C+32)))
	if base.B2i32(db&-4294967296 == -498216206336)&base.B2i32(db&4294967295 != 0) != 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(e) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, C, 2, J+8)
	a = m.M
	c = m.StepsLeft
	goto l
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25516600
	goto bw
bx:
	cw = aJ
	goto bA
by:
	cv = 96
	goto bz
a9:
	E = e
	goto b
ba:
	cE = aM
	goto bb
bc:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = de
	E = e
	goto b
bd:
	dg = dd - aY
	goto be
bf:
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	fG = m.G0
	K = fG - 16
	m.G0 = K
	if D != 0 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(j+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = -515396075520
	cL = 0
	m.StepsLeft = c - 1
	Fn1206(m, j, cL, K+8)
	a = m.M
	c = m.StepsLeft
	cM = j + 48
	*(*int64)(unsafe.Add(a, uint32(j+40))) = base.I64_extend_i32_u(cM)
	cN = n * 1
	if cN == cL {
		goto n
	}
	base.MemoryFill(m, cM, int32(0), cN)
n:
	cP = 1
bC:
	m.G0 = K + 16
	if cP != 0 {
		goto bD
	}
	cQ = 0
bE:
	cR = cQ
	goto bg
bF:
	cO = 0
	fN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = c - 1
	fO = Fn5308(m, fN+104, l0, D, j)
	a = m.M
	c = m.StepsLeft
	if fO == cO {
		cP = cO
		goto bC
	}
	goto n
bB:
	fH = *(*int32)(unsafe.Add(a, uint32(D)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cH = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(cH != 25489032)&base.B2i32(cH != 25489056) == 0 {
		goto bG
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(j+24))) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(D) | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, j, 0, K+8)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(D+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	aO = *(*int32)(unsafe.Add(a, uint32(fK)))
	if base.B2i32(aO == 25454080)|base.B2i32(aO == 25454032)|base.B2i32(aO == 25454056) != 0 {
		goto bI
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fL != 0 {
		goto bJ
	}
	cI = 24
bK:
	cJ = aN + cI
bL:
	*(*int64)(unsafe.Add(a, uint32(j+40))) = base.I64_extend_i32_u(cJ + o)
	fM = *(*int32)(unsafe.Add(a, uint32(D)))
	cK = *(*int32)(unsafe.Add(a, uint32(fM)))
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if base.B2i32(base.B2i32(aP == 25454080)|base.B2i32(aP == 25454032) == 0)&base.B2i32(aP != 25454056) != 0 {
		goto n
	}
	di = *(*int64)(unsafe.Add(a, uint32(D+32)))
	if base.B2i32(di&-4294967296 == -498216206336)&base.B2i32(di&4294967295 != 0) != 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(j) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, D, 2, K+8)
	a = m.M
	c = m.StepsLeft
	goto n
bG:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 25516600
	goto bH
bI:
	cJ = aN
	goto bL
bJ:
	cI = 96
	goto bK
bD:
	cQ = j
	goto bE
ae:
	fR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cS = fR
	goto af
a0:
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cT = fV
	goto a1
a2:
	fW = *(*int32)(unsafe.Add(a, uint32(aS)+792))
	*(*int32)(unsafe.Add(a, uint32(aS)+792)) = fW - 1
	goto a3
}
func Fn1790(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, h1, f, h2, K, cV, h3, cW, h4, h5, bg, h6, L, h7, h8, bh int32
	var cX, h9, ia, bi, bj, ib, ic, cY, id, bk, ie, ig, x, ih, ii, ij int32
	var ik, il, im, N, in, cZ, c0, c1, bl, c2, c3, c4, c5, c6, io, c7 int32
	var c8, ip, c9, iq, bm, bn, da, bo, O, ir, db, c, is, y, p, it int32
	var e, ad, dc, l, iu, dd, de, df, bp, dg, dh, di, bq, dj, br, dk int32
	var bs, dl, dm, D, P, az, dn, do, dp, bt, dq, dr, bu, aA, ds, bv int32
	var aB, aC, bw, dt, du, dv, dw, dx, aD, bx, dy, dz, dA, iv, dB, iw int32
	var r, dC, dD, by, ix, aE, dE, dF, dG, dH, dI, dJ, Q, dK, bz, iy int32
	var aF, n, dL, bA, bB, bC, iz, dM, bD, bE, bF, iA, dN, dO, dP, aG int32
	var bG, iB, dQ, dR, iC, bH, dS, dT, dU, dV, iD, bI, iE, z, bJ, dW int32
	var dX, dY, aH, dZ, d0, d1, d2, bK, d3, d4, iF, d5, bL, d6, iG, d7 int32
	var bM, bN, bO, d8, d9, ea, aI, eb, ec, ed, ee, bP, ef, eg, iH, eh int32
	var bQ, ei, iI, ej, aJ, ek, el, iJ, E, em, aK, aL, iK, iL, en, eo int32
	var ep, iM, s, bR, iN, bS, R, eq, aM, er, bT, iO, bU, aN, bV, A int32
	var iP, es, et, bW, iQ, aO, eu, ev, ew, ex, ey, ez, S, eA, bX, iR int32
	var aP, T, eB, bY, bZ, b0, iS, eC, b1, b2, b3, iT, eD, eE, eF, aQ int32
	var b4, iU, eG, eH, iV, b5, eI, eJ, eK, eL, iW, b6, iX, b7, k, b8 int32
	var eM, U, eN, b9, eO, eP, eQ, iY, aR, eR, eS, eT, eU, eV, eW, V int32
	var eX, ca, iZ, aS, g, eY, cb, cc, cd, i0, eZ, ce, cf, cg, i1, e0 int32
	var e1, e2, aT, ch, i2, e3, e4, i3, ci, e5, e6, e7, e8, i4, h, i int32
	var j, aU, e9, fa, W, cj, fb, fc, F, fd, fe, ff, fg, fh, fi, fj int32
	var aV, fk, fl, i5, fm, aW, fn, ck, i6, aX, ae, i7, fo, fp, fq, fr int32
	var i8, af, d, i9, fs, cl, ft, fu, fv, fw, ja, fx, aY, fy, cm, jb int32
	var cn, t, fz, fA, X, co, fB, fC, G, fD, fE, fF, fG, fH, fI, fJ int32
	var aZ, fK, fL, jc, fM, a0, fN, cp, jd, a1, ag, je, fO, fP, fQ, fR int32
	var jf, ah, q, fS, fT, Y, cq, fU, fV, H, fW, fX, fY, fZ, f0, f1 int32
	var f2, a2, f3, f4, jg, f5, a3, f6, cr, jh, a4, ai, ji, f7, f8, f9 int32
	var ga, jj, aj, gb, o, jk, gc, gd, ak, ge, gf, gg, gh, al, jl, gi int32
	var gj, am, gk, gl, gm, gn, cs, jm, ct, a5, an, jn, Z, ao, gp, cu int32
	var jo, a6, u, gq, ap, jp, gr, aq, a7, gs, gt, gu, cv, cw, gv, gw int32
	var gx, gy, cx, gz, cy, jq, jr, ar, cz, js, gA, as, gB, gC, gD, gE int32
	var I, aa, gF, gG, jt, gH, gI, gJ, ju, cA, gK, gL, gM, gN, gO, gP int32
	var ab, gQ, cB, jv, a8, v, gR, jw, gS, a9, cC, jx, gT, gU, jy, cD int32
	var gV, gW, gX, jz, cE, gY, at, gZ, g0, g1, w, J, g2, jA, g3, g4 int32
	var jB, g5, g6, jC, g7, g8, jD, g9, ha, jE, hb, hc, jF, hd, jG, jH int32
	var B, cF, jI, he, au, hf, hg, cG, hh, hi, hj, hk, hl, jJ, hm, hn int32
	var jK, ho, jL, cH, cI, cJ, ac, jM, C, cK, jN int32
	var jO, ba, bb, hp float64
	var bc, cL, hq, hr, hs, av, ht, jP, hu, jQ, bd, hv, jR, hw, jS, cM int64
	var cN, hx, hy, jT, cO, hz, hA, hB, hC, aw, hD, jU, hE, jV, be, hF int64
	var jW, hG, jX, cP, cQ, hH, hI, jY, cR, hJ, hK, hL, hM, ax, hN, jZ int64
	var hO, j0, bf, hP, j1, hQ, j2, cS, cT, hR, hS, j3, cU, hT, hU, hV int64
	var hW, j4, j5, hX, hY, hZ, j6, h0 int64
	_, _ = ia, jn
	ay = 0
	h1 = m.G0
	f = h1 - 48
	m.G0 = f
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == ay)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == ay)|base.F64_ne(l1, base.F64_trunc(l1))) == ay {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+892))
	if cV == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+888))
	if l2 != h3 {
		goto m
	}
	jO = *(*float64)(unsafe.Add(a, uint32(K)+880))
	if base.F64_eq(l1, jO) != 0 {
		ac = cV
		goto c
	}
m:
	if l2 == 10 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if da == 0 {
		goto J
	}
	c = da
K:
	is = m.G0
	y = is - 16
	m.G0 = y
	m.StepsLeft = b - 1
	p = Fn1061(m, 1078)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto n
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto L
	}
	ba = l1
	e = p
M:
	cL = base.I64_reinterpret_f64(ba)
	ad = base.I32_wrap_i64(int64(uint64(cL) >> 32))
	dc = 2146435072
	if ad&dc == dc {
		goto N
	}
	bb = base.F64_floor(ba)
	if base.F64_le(bb, float64(4.294967295e+09)) != 0 {
		goto O
	}
	hq = base.I64_reinterpret_f64(bb)
	m.StepsLeft = b - 1
	r = Fn5123(m, c, base.I32_wrap_i64(hq), base.I32_wrap_i64(int64(uint64(hq)>>32)), y+12, y+8)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	by = dC >> 5
	ix = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aE = by + ix
	dE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dE <= aE {
		goto P
	}
	Q = dD
Q:
	if 7 < Q {
		goto o
	}
	dK = c + Q<<2
	bz = *(*int32)(unsafe.Add(a, uint32(dK)))
	if bz == 0 {
		goto o
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = iy
	n = bz
R:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	dL = n + 20
	if 0 < by {
		goto S
	}
	bB = dL
T:
	bC = r + 20
	iz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dM = bC + iz<<2
	bD = dC & 31
	if bD == 0 {
		goto U
	}
	dP = 0
	aG = bC
	bG = bB
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = int32(int64(iB<<(uint(bD)%32)) | int64(dP))
	dQ = 4
	dR = bG + dQ
	iC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bH = int32(uint32(iC) >> (uint(32-bD) % 32))
	dS = aG + dQ
	if uint32(dS) < uint32(dM) {
		dP = bH
		aG = dS
		bG = dR
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = bH
	dT = aE + base.B2i32(bH != 0)
W:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 <= dU {
		goto X
	}
	dV = c + dU<<2
	iD = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(r))) = iD
	*(*int32)(unsafe.Add(a, uint32(dV))) = r
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bI == 0 {
		goto Z
	}
	z = n + 16
	bJ = bI << 2
	dW = ay
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = bJ + z
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aH = 16
	dZ = int32(uint32(dY) >> (uint(aH) % 32))
	d0 = base.I32_div_u_s(dZ|dW<<(uint(aH)%32), l2)
	d1 = dY&65535 | (dZ-l2*d0)<<(uint(aH)%32)
	d2 = base.I32_div_u_s(d1, l2)
	*(*int32)(unsafe.Add(a, uint32(dX))) = d0<<(uint(aH)%32) | d2
	bK = d1 - l2*d2
	d3 = bJ - 4
	if d3 != 0 {
		bJ = d3
		dW = bK
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	iF = *(*int32)(unsafe.Add(a, uint32(z+bI<<2)))
	if iF == 0 {
		goto ab
	}
	bL = d4
ac:
	if 9 < uint32(bK) {
		goto ad
	}
	d6 = 48
ae:
	iG = d6 + bK
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iG)
	d7 = e + 1
	if bL == 0 {
		aJ = d7
		goto p
	}
	bM = bL
	bN = d7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bM << 2
	d8 = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = bO + z
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aI = 16
	eb = int32(uint32(ea) >> (uint(aI) % 32))
	ec = base.I32_div_u_s(eb|d8<<(uint(aI)%32), l2)
	ed = ea&65535 | (eb-l2*ec)<<(uint(aI)%32)
	ee = base.I32_div_u_s(ed, l2)
	*(*int32)(unsafe.Add(a, uint32(d9))) = ec<<(uint(aI)%32) | ee
	bP = ed - l2*ee
	ef = bO - 4
	if ef != 0 {
		bO = ef
		d8 = bP
		goto ag
	}
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	iH = *(*int32)(unsafe.Add(a, uint32(bM<<2+z)))
	if iH == 0 {
		goto ah
	}
	bQ = eg
ai:
	if 9 < uint32(bP) {
		goto aj
	}
	ei = 48
ak:
	iI = ei + bP
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(iI)
	ej = bN + 1
	if bQ != 0 {
		bM = bQ
		bN = ej
		goto af
	}
	aJ = ej
p:
	ek = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 8 <= ek {
		goto al
	}
	el = c + ek<<2
	iJ = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(n))) = iJ
	*(*int32)(unsafe.Add(a, uint32(el))) = n
	E = aJ
h:
	em = E - 1
	if uint32(e) < uint32(em) {
		goto am
	}
an:
	hp = base.F64_sub(ba, bb)
	if base.F64_eq(hp, float64(0)) != 0 {
		hd = E
		goto ao
	}
	iM = 46
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(iM)
	hr = base.I64_reinterpret_f64(hp)
	m.StepsLeft = b - 1
	s = Fn5123(m, c, base.I32_wrap_i64(hr), base.I32_wrap_i64(int64(uint64(hr)>>32)), y+12, y+8)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bR != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bS = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = 8589934593
	R = bS
aq:
	eq = int32(uint32(ad)>>20) & 2047
	if eq != 0 {
		goto ar
	}
	aM = 1075
as:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 4294967296
	er = base.I32_wrap_i64(cL)
	if ad&2145386496 == 0 {
		goto at
	}
	if ad&1048575|er != 0 {
		goto au
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bT != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	bU = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = 8589934593
	aN = bU
aw:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = 2
	*(*int64)(unsafe.Add(a, uint32(aN)+12)) = 4294967296
	bV = aN
	A = aM + 1
q:
	iP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = iP + A
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = es >> 5
	iQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aO = bW + iQ
	eu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eu <= aO {
		goto ax
	}
	S = et
ay:
	if 7 < S {
		goto r
	}
	eA = c + S<<2
	bX = *(*int32)(unsafe.Add(a, uint32(eA)))
	if bX == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = iR
	T = bX
az:
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	eB = T + 20
	if 0 < bW {
		goto aA
	}
	bZ = eB
aB:
	b0 = s + 20
	iS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eC = b0 + iS<<2
	b1 = es & 31
	if b1 == 0 {
		goto aC
	}
	eF = 0
	aQ = b0
	b4 = bZ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = int32(int64(iU<<(uint(b1)%32)) | int64(eF))
	eG = 4
	eH = b4 + eG
	iV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b5 = int32(uint32(iV) >> (uint(32-b1) % 32))
	eI = aQ + eG
	if uint32(eI) < uint32(eC) {
		eF = b5
		aQ = eI
		b4 = eH
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = b5
	eJ = aO + base.B2i32(b5 != 0)
aE:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 8 <= eK {
		goto aF
	}
	eL = c + eK<<2
	iW = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = iW
	*(*int32)(unsafe.Add(a, uint32(eL))) = s
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b6 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	b7 = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b7)+4)) = 8589934593
	k = b7
aI:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b8
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 4294967296
	eM = er & b8
	U = A >> 5
	eN = U + b8
	b9 = A & 31
	eO = -1
	eP = U << 2
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aR = U + iY
	eR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eR <= aR {
		goto aJ
	}
	V = eQ
aK:
	if 7 < V {
		goto s
	}
	eX = c + V<<2
	ca = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ca == 0 {
		goto s
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = iZ
	g = ca
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	eY = g + 20
	if 0 < U {
		goto aM
	}
	cc = eY
aN:
	cd = k + 20
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eZ = cd + i0<<2
	ce = A & 31
	if ce == 0 {
		goto aO
	}
	e2 = 0
	aT = cd
	ch = cc
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = int32(int64(i2<<(uint(ce)%32)) | int64(e2))
	e3 = 4
	e4 = ch + e3
	i3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ci = int32(uint32(i3) >> (uint(32-ce) % 32))
	e5 = aT + e3
	if uint32(e5) < uint32(eZ) {
		e2 = ci
		aT = e5
		ch = e4
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = ci
	e6 = aR + base.B2i32(ci != 0)
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= e7 {
		goto aR
	}
	e8 = c + e7<<2
	i4 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i4
	*(*int32)(unsafe.Add(a, uint32(e8))) = k
aS:
	h = bV
	i = R
	j = T
	aU = E
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = 0
	e9 = j + 20
	fa = 1
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W <= fa {
		goto aU
	}
	cj = W
aV:
	fb = cj & 3
	av = base.I64_extend_i32_s(l2)
	if 4 <= W {
		goto aW
	}
	fj = e9
	hx = hs
aX:
	aV = fj
	fk = fb
	hy = hx
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	cO = jT*av + hy
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(cO)
	hz = int64(uint64(cO) >> 32)
	fl = fk - 1
	if fl != 0 {
		aV = aV + 4
		fk = fl
		hy = hz
		goto aY
	}
	hA = hz
	hB = cO
aZ:
	if uint64(hB) < 4294967296 {
		goto a0
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if W < i5 {
		goto a1
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = fm + 1
	if 6 < fm {
		goto t
	}
	fn = c + aW<<2
	ck = *(*int32)(unsafe.Add(a, uint32(fn)))
	if ck == 0 {
		goto t
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = i6
	ae = ck
a2:
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fo = i7<<2 + 8
	if fo != 0 {
		goto a3
	}
a4:
	fq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 8 <= fq {
		goto a5
	}
	fr = c + fq<<2
	i8 = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i8
	*(*int32)(unsafe.Add(a, uint32(fr))) = j
	af = ae
u:
	*(*uint32)(unsafe.Add(a, uint32(af+W<<2+20))) = uint32(hA)
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = W + 1
	d = af
a6:
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fs = i9 - U
	if 0 < fs {
		goto a7
	}
	t = 0
a8:
	hC = 0
	fz = i + 20
	fA = 1
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X <= fA {
		goto a9
	}
	co = X
ba:
	fB = co & 3
	aw = base.I64_extend_i32_s(l2)
	if 4 <= X {
		goto bb
	}
	fJ = fz
	hH = hC
bc:
	aZ = fJ
	fK = fB
	hI = hH
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int64(*(*uint32)(unsafe.Add(a, uint32(aZ))))
	cR = jY*aw + hI
	*(*uint32)(unsafe.Add(a, uint32(aZ))) = uint32(cR)
	hJ = int64(uint64(cR) >> 32)
	fL = fK - 1
	if fL != 0 {
		aZ = aZ + 4
		fK = fL
		hI = hJ
		goto bd
	}
	hK = hJ
	hL = cR
be:
	if uint64(hL) < 4294967296 {
		goto bf
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X < jc {
		goto bg
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = fM + 1
	if 6 < fM {
		goto v
	}
	fN = c + a0<<2
	cp = *(*int32)(unsafe.Add(a, uint32(fN)))
	if cp == 0 {
		goto v
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = jd
	ag = cp
bh:
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = 0
	je = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fO = je<<2 + 8
	if fO != 0 {
		goto bi
	}
bj:
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 8 <= fQ {
		goto bk
	}
	fR = c + fQ<<2
	jf = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	*(*int32)(unsafe.Add(a, uint32(fR))) = i
	ah = ag
w:
	*(*uint32)(unsafe.Add(a, uint32(ah+X<<2+20))) = uint32(hK)
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = X + 1
	q = ah
bl:
	if base.B2i32(h == i) == 0 {
		goto bm
	}
	o = q
bn:
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gd = jk - gc
	if gd != 0 {
		al = gd
		goto x
	}
	ak = gc<<2 + 16
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ak+d)))
	gf = *(*int32)(unsafe.Add(a, uint32(ak+q)))
	if ge != gf {
		goto bp
	}
	gh = 4
	if 24 < ak+gh {
		ak = ak - gh
		goto bo
	}
	al = 0
x:
	jl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gj = jl - gi
	if gj != 0 {
		an = gj
		goto y
	}
	am = gi<<2 + 16
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(am+g)))
	gl = *(*int32)(unsafe.Add(a, uint32(am+o)))
	if gk != gl {
		goto br
	}
	gn = 4
	if 24 < am+gn {
		am = am - gn
		goto bq
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	ct = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(ct)+4)) = 4294967296
	a5 = ct
bt:
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = 4294967296
	ar = a5
	cz = 1
bu:
	js = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gA = js - cz
	if gA != 0 {
		I = ar
		aa = gA
		goto i
	}
	as = cz<<2 + 16
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(as+d)))
	gC = *(*int32)(unsafe.Add(a, uint32(ar+as)))
	if gB != gC {
		goto bw
	}
	gE = 4
	if 24 < as+gE {
		as = as - gE
		goto bv
	}
	I = ar
	aa = 0
i:
	gF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 8 <= gF {
		goto bx
	}
	gG = c + gF<<2
	jt = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = jt
	*(*int32)(unsafe.Add(a, uint32(gG))) = I
by:
	if aa|eM == 0 {
		goto bz
	}
	gH = 0
	if al|eM != 0 {
		goto bA
	}
	gI = gH
bB:
	if gI == 0 {
		goto bC
	}
	if aa <= 0 {
		goto bD
	}
	w = d
	J = t + 1
e:
	if 9 < uint32(J) {
		goto bE
	}
	g2 = 48
bF:
	jA = g2 + J
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(jA)
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 7 < g3 {
		goto bG
	}
	g4 = c + g3<<2
	jB = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = jB
	*(*int32)(unsafe.Add(a, uint32(g4))) = w
bH:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 8 <= g5 {
		goto bI
	}
	g6 = c + g5<<2
	jC = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jC
	*(*int32)(unsafe.Add(a, uint32(g6))) = g
bJ:
	if q == o {
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 8 <= g7 {
		goto bK
	}
	g8 = c + g7<<2
	jD = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = jD
	*(*int32)(unsafe.Add(a, uint32(g8))) = q
z:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 8 <= g9 {
		goto bL
	}
	ha = c + g9<<2
	jE = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(o))) = jE
	*(*int32)(unsafe.Add(a, uint32(ha))) = o
bM:
	hd = aU + 2
ao:
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(jG)
n:
	m.G0 = y + 16
	if p == 0 {
		goto bN
	}
	he = 0
	m.StepsLeft = b - 1
	au = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	if uint32(au) <= 2 {
		goto bO
	}
	if uint32(au) < 1073741823 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	hm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jJ + hm
	hn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, hn)
	a = m.M
	b = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jK - hm
	cI = hn
bP:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		ac = he
		goto c
	}
	cJ = cI
bQ:
	*(*int32)(unsafe.Add(a, uint32(K)+892)) = cJ
	*(*float64)(unsafe.Add(a, uint32(K)+880)) = l1
	*(*int32)(unsafe.Add(a, uint32(K)+888)) = l2
	ac = cJ
c:
	m.G0 = f + 48
	m.StepsLeft = b
	return ac
bR:
	jM = m.G0
	C = jM - 1056
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 8533250
	cK = C + 32
	m.StepsLeft = b - 1
	Fn3720(m, cK, 8452071, C+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(C))) = cK
	jN = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn973(m, jN, 8631474, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cK
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	h2 = Fn1791(m, l0, base.I32_trunc_sat_f64_s(l1), l2)
	a = m.M
	b = m.StepsLeft
	ac = h2
	goto c
I:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
	cW = 0
	h4 = base.AtomicLoad32_8u(m, int32(25959620), cW)
	if h4&1 != 0 {
		goto j
	}
	h5 = 25959620
	bg = 0
	h6 = m.G0
	L = h6 - 32
	m.G0 = L
	h7 = base.AtomicLoad32_8u(m, h5, bg)
	if h7 == bg {
		goto bS
	}
	cY = bg
bT:
	m.G0 = L + 32
	if cY == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = 6
	*(*int64)(unsafe.Add(a, _consts[6])) = 94489280506
	id = 101
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(id)
	*(*int32)(unsafe.Add(a, _consts[8])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[9])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[10])) = 9
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bk
	ie = 25959620
	ig = m.G0
	x = ig - 48
	m.G0 = x
	ih = 1
	base.AtomicStore32_8(m, ie, bk, ih)
	m.StepsLeft = b - 1
	ii = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ii == bk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, x+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = f
	m.StepsLeft = b - 1
	Fn10886(m, l1, f+36)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(f)+44))
	in = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(N+in))) = uint8(cZ)
	if uint32(N) <= 2 {
		goto bV
	}
	if uint32(N) < 1073741823 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = io + c7
	c8 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, c8)
	a = m.M
	b = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ip - c7
	bn = c8
bW:
	if bn != 0 {
		cJ = bn
		goto bQ
	}
	ac = cW
	goto c
bX:
	*(*int32)(unsafe.Add(a, uint32(L))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, L+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	h8 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if h8 != 0 {
		goto bY
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bh&2 != 0 {
		goto bZ
	}
	bj = bh
b0:
	if bj != 1 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	ic = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ic != 0 {
		goto bX
	}
	cY = base.B2i32(bj != 1)
	goto bT
bZ:
	cX = bh
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = cX | 4
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(h9)
	m.StepsLeft = b - 1
	ia = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bi&2 != 0 {
		cX = bi
		goto b3
	}
	bj = bi
	goto b0
b1:
	ib = 2
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(ib)
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(x))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, x+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ij = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ik = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(ik)
	m.StepsLeft = b - 1
	il = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		goto b5
	}
	if ij&4 != 0 {
		goto b6
	}
b7:
	m.G0 = x + 48
	goto j
b6:
	m.StepsLeft = b - 1
	im = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if im != 0 {
		goto b4
	}
	goto b7
k:
	bn = bm
	goto bW
b:
	m.StepsLeft = b - 1
	iq = Fn5977(m, l0, f, N, cZ)
	a = m.M
	b = m.StepsLeft
	bm = iq
	goto k
b8:
	c9 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	if c9 != 0 {
		bm = c9
		goto k
	}
	goto b
bV:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N == 0 {
		goto b8
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N == 1 {
		goto b9
	}
	if base.I32_extend8_s(bl) < 0 {
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[15]))))
	if c2 == 255 {
		goto b
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if c3 < 0 {
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[15]))))
	if c4 == 255 {
		goto b
	}
	c5 = c1 + c2<<8 + c4<<2
ca:
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == 0 {
		goto b
	}
	bm = c6
	goto k
b9:
	c5 = c1 + bl<<2 + 16384
	goto ca
J:
	bo = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = b - 1
	O = Fn1061(m, bo)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto A
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(O-4))))
	db = 0
	if base.B2i32(ir&3 == db)|base.B2i32(bo == db) != 0 {
		goto A
	}
	base.MemoryFill(m, O, int32(0), bo)
A:
	if O == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = O
	c = O
	goto K
d:
	jH = m.G0
	B = jH - 1056
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 8533250
	cF = B + 32
	m.StepsLeft = b - 1
	Fn3720(m, cF, 8452071, B+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	jI = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn973(m, jI, 8631474, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cF
	base.Wasm_trap_unreachable()
	for {
	}
L:
	it = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(it)
	ba = base.F64_neg(l1)
	e = p + 1
	goto M
N:
	if base.I32_wrap_i64(cL)|ad&1048575 != 0 {
		goto cb
	}
	l = 8395519
cc:
	if (l^e)&3 != 0 {
		goto cd
	}
	if l&3 == 0 {
		D = l
		P = e
		goto g
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dd)
	if dd == 0 {
		goto f
	}
	de = 1
	df = e + de
	bp = l + de
	if bp&3 == 0 {
		goto ce
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dg)
	if dg == 0 {
		goto f
	}
	dh = 2
	di = e + dh
	bq = l + dh
	if bq&3 == 0 {
		goto cf
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	if dj == 0 {
		goto f
	}
	br = 3
	dk = e + br
	bs = l + br
	if bs&br == 0 {
		goto cg
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	if dl == 0 {
		goto f
	}
	dm = 4
	D = l + dm
	P = e + dm
g:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = -2139062144
	if (16843008-az|az)&dn != dn {
		bv = D
		aB = az
		aC = P
		goto B
	}
	do = D
	dp = az
	bt = P
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dp
	dq = 4
	dr = bt + dq
	bu = do + dq
	aA = *(*int32)(unsafe.Add(a, uint32(bu)))
	ds = -2139062144
	if (16843008-aA|aA)&ds == ds {
		do = bu
		dp = aA
		bt = dr
		goto ch
	}
	bv = bu
	aB = aA
	aC = dr
B:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aB)
	if aB&255 == 0 {
		goto f
	}
	bw = bv + 1
	dt = aC
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 1
	dv = dt + du
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(dw)
	if dw != 0 {
		bw = bw + du
		dt = dv
		goto ci
	}
f:
	goto n
cb:
	l = 8554022
	goto cc
cd:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bv = l
	aB = iu
	aC = e
	goto B
ce:
	D = bp
	P = df
	goto g
cf:
	D = bq
	P = di
	goto g
cg:
	D = bs
	P = dk
	goto g
O:
	dx = base.I32_trunc_sat_f64_u(bb)
	if dx == 0 {
		iw = 48
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iw)
		E = e + 1
		goto h
	}
	aD = dx
	bx = e
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = base.I32_div_u_s(aD, l2)
	dz = aD - dy*l2
	if 9 < uint32(dz) {
		goto ck
	}
	dA = 48
cl:
	iv = dA + dz
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(iv)
	dB = bx + 1
	if base.B2i32(uint32(aD) < uint32(l2)) == 0 {
		aD = dy
		bx = dB
		goto cj
	}
	E = dB
	goto h
ck:
	dA = 87
	goto cl
P:
	dF = dD
	dG = dE
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 1
	dI = dF + dH
	dJ = dG << (uint(dH) % 32)
	if dJ <= aE {
		dF = dI
		dG = dJ
		goto cm
	}
	Q = dI
	goto Q
cn:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	aF = Fn1061(m, int32(int64(int32(4)<<(uint(Q)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = int32(1) << (uint(Q) % 32)
	n = aF
	goto R
S:
	bA = by << 2
	if bA != 0 {
		goto co
	}
cp:
	bB = bA + n + 20
	goto T
co:
	base.MemoryFill(m, dL, int32(0), bA)
	goto cp
U:
	bE = bC
	bF = bB
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = iA
	dN = 4
	dO = bE + dN
	if uint32(dO) < uint32(dM) {
		bE = dO
		bF = bF + dN
		goto cq
	}
	dT = aE
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	iE = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iE)
	aJ = e + 1
	goto p
ab:
	d5 = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	bL = d5
	goto ac
ad:
	d6 = 87
	goto ae
ah:
	eh = eg - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	bQ = eh
	goto ai
aj:
	ei = 87
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	E = aJ
	goto h
am:
	aK = em
	aL = e
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(iL)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(iK)
	en = 1
	eo = aK - en
	ep = aL + en
	if uint32(ep) < uint32(eo) {
		aK = eo
		aL = ep
		goto cr
	}
	goto an
ap:
	iN = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iN
	R = bR
	goto aq
ar:
	aM = 1076 - eq
	goto as
at:
	bV = R
	A = aM
	goto q
au:
	bV = R
	A = aM
	goto q
av:
	iO = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iO
	aN = bT
	goto aw
ax:
	ev = et
	ew = eu
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 1
	ey = ev + ex
	ez = ew << (uint(ex) % 32)
	if ez <= aO {
		ev = ey
		ew = ez
		goto cs
	}
	S = ey
	goto ay
ct:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	aP = Fn1061(m, int32(int64(int32(4)<<(uint(S)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = int32(1) << (uint(S) % 32)
	T = aP
	goto az
aA:
	bY = bW << 2
	if bY != 0 {
		goto cu
	}
cv:
	bZ = bY + T + 20
	goto aB
cu:
	base.MemoryFill(m, eB, int32(0), bY)
	goto cv
aC:
	b2 = b0
	b3 = bZ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = iT
	eD = 4
	eE = b2 + eD
	if uint32(eE) < uint32(eC) {
		b2 = eE
		b3 = b3 + eD
		goto cw
	}
	eJ = aO
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	iX = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iX
	k = b6
	goto aI
aJ:
	eS = eQ
	eT = eR
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	eV = eS + eU
	eW = eT << (uint(eU) % 32)
	if eW <= aR {
		eS = eV
		eT = eW
		goto cx
	}
	V = eV
	goto aK
cy:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	aS = Fn1061(m, int32(int64(int32(4)<<(uint(V)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = int32(1) << (uint(V) % 32)
	g = aS
	goto aL
aM:
	cb = U << 2
	if cb != 0 {
		goto cz
	}
cA:
	cc = cb + g + 20
	goto aN
cz:
	base.MemoryFill(m, eY, int32(0), cb)
	goto cA
aO:
	cf = cd
	cg = cc
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = i1
	e0 = 4
	e1 = cf + e0
	if uint32(e1) < uint32(eZ) {
		cf = e1
		cg = cg + e0
		goto cB
	}
	e6 = aR
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto aS
aU:
	cj = fa
	goto aV
aW:
	fc = cj & 2147483644
	F = e9
	ht = hs
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	hu = jP*av + ht
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(hu)
	fd = 4
	fe = F + fd
	jQ = int64(*(*uint32)(unsafe.Add(a, uint32(fe))))
	bd = 32
	hv = jQ*av + int64(uint64(hu)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fe))) = uint32(hv)
	ff = F + 8
	jR = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	hw = jR*av + int64(uint64(hv)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(ff))) = uint32(hw)
	fg = F + 12
	jS = int64(*(*uint32)(unsafe.Add(a, uint32(fg))))
	cM = jS*av + int64(uint64(hw)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fg))) = uint32(cM)
	cN = int64(uint64(cM) >> (uint(bd) % 64))
	fh = F + 16
	fi = fc - fd
	if fi != 0 {
		fc = fi
		F = fh
		ht = cN
		goto cC
	}
	if fb == 0 {
		hA = cN
		hB = cM
		goto aZ
	}
	fj = fh
	hx = cN
	goto aX
a0:
	d = j
	goto a6
cD:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	af = j
	goto u
t:
	m.StepsLeft = b - 1
	aX = Fn1061(m, int32(int64(int32(4)<<(uint(aW)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = int32(1) << (uint(aW) % 32)
	ae = aX
	goto a2
a3:
	fp = 12
	base.MemoryCopy(m, ae+fp, j+fp, fo)
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	af = ae
	goto u
a7:
	cl = d + (eP + 20)
	ft = *(*int32)(unsafe.Add(a, uint32(cl)))
	fu = ft & int32(int64(eO<<(uint(A)%32))^int64(eO))
	*(*int32)(unsafe.Add(a, uint32(cl))) = fu
	fv = int32(uint32(ft) >> (uint(b9) % 32))
	fw = 0
	if base.B2i32(b9 == fw)|base.B2i32(fs != 2) == fw {
		goto cE
	}
	fx = fv
cF:
	if fu|base.B2i32(uint32(A) < 32) != 0 {
		cn = eN
		goto C
	}
	aY = eP
	fy = eN
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = fy - 1
	if aY == 4 {
		cn = cm
		goto C
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aY+(d+16))))
	if jb == 0 {
		aY = aY - 4
		fy = cm
		goto cG
	}
	cn = cm
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
	t = fx
	goto a8
cE:
	ja = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fx = int32(int64(ja<<(uint(32-b9)%32)) | int64(fv))
	goto cF
a9:
	co = fA
	goto ba
bb:
	fC = co & 2147483644
	G = fz
	hD = hC
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	hE = jU*aw + hD
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(hE)
	fD = 4
	fE = G + fD
	jV = int64(*(*uint32)(unsafe.Add(a, uint32(fE))))
	be = 32
	hF = jV*aw + int64(uint64(hE)>>(uint(be)%64))
	*(*uint32)(unsafe.Add(a, uint32(fE))) = uint32(hF)
	fF = G + 8
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(fF))))
	hG = jW*aw + int64(uint64(hF)>>(uint(be)%64))
	*(*uint32)(unsafe.Add(a, uint32(fF))) = uint32(hG)
	fG = G + 12
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(fG))))
	cP = jX*aw + int64(uint64(hG)>>(uint(be)%64))
	*(*uint32)(unsafe.Add(a, uint32(fG))) = uint32(cP)
	cQ = int64(uint64(cP) >> (uint(be) % 64))
	fH = G + 16
	fI = fC - fD
	if fI != 0 {
		fC = fI
		G = fH
		hD = cQ
		goto cH
	}
	if fB == 0 {
		hK = cQ
		hL = cP
		goto be
	}
	fJ = fH
	hH = cQ
	goto bc
bf:
	q = i
	goto bl
cI:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	ah = i
	goto w
v:
	m.StepsLeft = b - 1
	a1 = Fn1061(m, int32(int64(int32(4)<<(uint(a0)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = int32(1) << (uint(a0) % 32)
	ag = a1
	goto bh
bi:
	fP = 12
	base.MemoryCopy(m, ag+fP, i+fP, fO)
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	ah = ag
	goto w
bm:
	hM = 0
	fS = h + 20
	fT = 1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y <= fT {
		goto cJ
	}
	cq = Y
cK:
	fU = cq & 3
	ax = base.I64_extend_i32_s(l2)
	if 4 <= Y {
		goto cL
	}
	f2 = fS
	hR = hM
cM:
	a2 = f2
	f3 = fU
	hS = hR
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int64(*(*uint32)(unsafe.Add(a, uint32(a2))))
	cU = j3*ax + hS
	*(*uint32)(unsafe.Add(a, uint32(a2))) = uint32(cU)
	hT = int64(uint64(cU) >> 32)
	f4 = f3 - 1
	if f4 != 0 {
		a2 = a2 + 4
		f3 = f4
		hS = hT
		goto cN
	}
	hU = hT
	hV = cU
cO:
	if uint64(hV) < 4294967296 {
		goto cP
	}
	jg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Y < jg {
		goto cQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = f5 + 1
	if 6 < f5 {
		goto D
	}
	f6 = c + a3<<2
	cr = *(*int32)(unsafe.Add(a, uint32(f6)))
	if cr == 0 {
		goto D
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = jh
	ai = cr
cR:
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f7 = ji<<2 + 8
	if f7 != 0 {
		goto cS
	}
cT:
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 <= f9 {
		goto cU
	}
	ga = c + f9<<2
	jj = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(h))) = jj
	*(*int32)(unsafe.Add(a, uint32(ga))) = h
	aj = ai
E:
	*(*uint32)(unsafe.Add(a, uint32(aj+Y<<2+20))) = uint32(hU)
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = Y + 1
	gb = aj
cV:
	o = gb
	goto bn
cJ:
	cq = fT
	goto cK
cL:
	fV = cq & 2147483644
	H = fS
	hN = hM
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	hO = jZ*ax + hN
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(hO)
	fW = 4
	fX = H + fW
	j0 = int64(*(*uint32)(unsafe.Add(a, uint32(fX))))
	bf = 32
	hP = j0*ax + int64(uint64(hO)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fX))) = uint32(hP)
	fY = H + 8
	j1 = int64(*(*uint32)(unsafe.Add(a, uint32(fY))))
	hQ = j1*ax + int64(uint64(hP)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fY))) = uint32(hQ)
	fZ = H + 12
	j2 = int64(*(*uint32)(unsafe.Add(a, uint32(fZ))))
	cS = j2*ax + int64(uint64(hQ)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fZ))) = uint32(cS)
	cT = int64(uint64(cS) >> (uint(bf) % 64))
	f0 = H + 16
	f1 = fV - fW
	if f1 != 0 {
		fV = f1
		H = f0
		hN = cT
		goto cW
	}
	if fU == 0 {
		hU = cT
		hV = cS
		goto cO
	}
	f2 = f0
	hR = cT
	goto cM
cP:
	gb = h
	goto cV
cX:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	aj = h
	goto E
D:
	m.StepsLeft = b - 1
	a4 = Fn1061(m, int32(int64(int32(4)<<(uint(a3)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = int32(1) << (uint(a3) % 32)
	ai = a4
	goto cR
cS:
	f8 = 12
	base.MemoryCopy(m, ai+f8, h+f8, f7)
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	aj = ai
	goto E
bp:
	if uint32(ge) < uint32(gf) {
		goto cY
	}
	gg = 1
cZ:
	al = gg
	goto x
cY:
	gg = -1
	goto cZ
y:
	jn = base.B2i32(an < 0)
	if an < 0 {
		goto c0
	}
	Z = g
c1:
	ao = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if 7 < ao {
		goto F
	}
	gp = c + ao<<2
	cu = *(*int32)(unsafe.Add(a, uint32(gp)))
	if cu == 0 {
		goto F
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = jo
	u = cu
c2:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = int32(uint32(an) >> 31)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	gq = 20
	if an < 0 {
		goto c3
	}
	ap = o
c4:
	jp = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aq = gq
	hW = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(aq+Z))))
	j5 = int64(*(*uint32)(unsafe.Add(a, uint32(aq+ap))))
	hX = j4 - (hW + j5)
	*(*uint32)(unsafe.Add(a, uint32(u+aq))) = uint32(hX)
	hY = int64(uint64(hX)>>32) & 1
	a7 = aq + 4
	if uint32(ap+a7) < uint32(ap+jp<<2+20) {
		aq = a7
		hW = hY
		goto c5
	}
	gs = u + a7
	gt = a7 + Z
	gu = Z + gq + gr<<2
	if uint32(gt) < uint32(gu) {
		goto c6
	}
	gy = gs
c7:
	cx = gy - 4
	gz = gr + 1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = gz - 1
	jq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jq == 0 {
		cx = cx - 4
		gz = cy
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cy
	jr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if jr == 0 {
		ar = u
		cz = cy
		goto bu
	}
	I = u
	aa = 1
	goto i
br:
	if uint32(gk) < uint32(gl) {
		goto c9
	}
	gm = 1
da:
	an = gm
	goto y
c9:
	gm = -1
	goto da
bs:
	jm = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jm
	a5 = cs
	goto bt
F:
	m.StepsLeft = b - 1
	a6 = Fn1061(m, int32(int64(int32(4)<<(uint(ao)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = int32(1) << (uint(ao) % 32)
	u = a6
	goto c2
c0:
	Z = o
	goto c1
c3:
	ap = g
	goto c4
c6:
	cv = gt
	cw = gs
	hZ = hY
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int64(*(*uint32)(unsafe.Add(a, uint32(cv))))
	h0 = j6 - hZ
	*(*uint32)(unsafe.Add(a, uint32(cw))) = uint32(h0)
	gv = 4
	gw = cw + gv
	gx = cv + gv
	if uint32(gx) < uint32(gu) {
		cv = gx
		cw = gw
		hZ = int64(uint64(h0)>>32) & 1
		goto db
	}
	gy = gw
	goto c7
bw:
	if uint32(gB) < uint32(gC) {
		goto dc
	}
	gD = 1
dd:
	I = ar
	aa = gD
	goto i
dc:
	gD = -1
	goto dd
bx:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto by
bD:
	hb = aU + 1
	if 9 < uint32(t) {
		goto de
	}
	hc = 48
df:
	jF = hc + t
	*(*uint8)(unsafe.Add(a, uint32(hb))) = uint8(jF)
	h = o
	i = q
	j = d
	aU = hb
	goto aT
bz:
	w = d
	J = t + base.B2i32(0 < al)
	goto e
bA:
	gI = base.B2i32(gH <= al)
	goto bB
bC:
	if aa <= 0 {
		w = d
		J = t
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = 0 + ju
	gK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gK <= cA {
		goto dg
	}
	ab = gJ
dh:
	if 7 < ab {
		goto G
	}
	gQ = c + ab<<2
	cB = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if cB == 0 {
		goto G
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = jv
	v = cB
di:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	gR = d + 20
	jw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gS = 0
	a9 = gR
	cC = v + 20
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = jx<<1 | gS
	gT = 4
	gU = cC + gT
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	cD = int32(uint32(jy) >> 31)
	gV = a9 + gT
	if uint32(gV) < uint32(gR+jw<<2) {
		gS = cD
		a9 = gV
		cC = gU
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = cD
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cA + base.B2i32(cD != 0)
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 8 <= gW {
		goto dk
	}
	gX = c + gW<<2
	jz = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	*(*int32)(unsafe.Add(a, uint32(gX))) = d
dl:
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cE == gY {
		goto dm
	}
	w = v
	J = t + base.B2i32(gY < cE)
	goto e
dg:
	gL = gJ
	gM = gK
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = 1
	gO = gL + gN
	gP = gM << (uint(gN) % 32)
	if gP <= cA {
		gL = gO
		gM = gP
		goto dn
	}
	ab = gO
	goto dh
do:
	m.StepsLeft = b - 1
	Fn6691(m, 8533250)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	a8 = Fn1061(m, int32(int64(int32(4)<<(uint(ab)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = int32(1) << (uint(ab) % 32)
	v = a8
	goto di
dk:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	at = cE<<2 + 16
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(at+v)))
	g0 = *(*int32)(unsafe.Add(a, uint32(at+g)))
	if gZ != g0 {
		goto dq
	}
	g1 = 4
	if 24 < at+g1 {
		at = at - g1
		goto dp
	}
	w = v
	J = t
	goto e
dq:
	w = v
	J = t + base.B2i32(uint32(g0) <= uint32(gZ))
	goto e
bE:
	g2 = 87
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto z
bL:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto bM
de:
	hc = 87
	goto df
bN:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = 0
	goto c
l:
	cI = cH
	goto bP
a:
	m.StepsLeft = b - 1
	jL = Fn5977(m, l0, p, au, he)
	a = m.M
	b = m.StepsLeft
	cH = jL
	goto l
dr:
	ho = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[13])))
	if ho != 0 {
		cH = ho
		goto l
	}
	goto a
bO:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if au == 0 {
		goto dr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[14])))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 1 {
		goto ds
	}
	if base.I32_extend8_s(cG) < 0 {
		goto a
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[15]))))
	if hh == 255 {
		goto a
	}
	hi = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if hi < 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[15]))))
	if hj == 255 {
		goto a
	}
	hk = hg + hh<<8 + hj<<2
dt:
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if hl == 0 {
		goto a
	}
	cH = hl
	goto l
ds:
	hk = hg + cG<<2 + 16384
	goto dt
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, cT, b, cU, Q, r, ad, cV, cW, cX, cY, ae, R, t, cZ, c0 int32
	var S, c1, c2, af, ag, c3, ba, c4, c5, bb, c6, c7, ah, c8, bc, c9 int32
	var ai, aj, ak, bd, n, da, db, al, j, E, f, be, y, bf, dc, dd int32
	var bg, am, an, ao, bh, de, df, dg, dh, di, F, g, bi, z, bj, dj int32
	var dk, bk, ap, aq, ar, bl, dl, dm, dn, do, dp, G, h, bm, A, bn int32
	var dq, dr, bo, as, at, au, bp, ds, dt, du, dv, dw, T, dx, bq, dy int32
	var dz, dA, dB, av, dC, dD, dE, H, br, dF, dG, aw, dH, bs, dI, dJ int32
	var bt, dK, dL, ax, bu, bv, dM, dN, bw, I, dO, ay, dP, p, dQ, bx int32
	var by, bz, bA, az, aA, J, B, bB, bC, U, V, aB, W, aC, i, dR int32
	var dS, bD, bE, dT, bF, dU, dV, dW, bG, dX, dY, bH, bI, bJ, bK, bL int32
	var bM, dZ, aD, bN, K, d0, d1, aE, d2, d3, d4, d5, aF, d6, d7, bO int32
	var bP, d8, d9, ea, bQ, bR, bS, eb, ec, ed, aG, aH, aI, aJ, ee, ef int32
	var eg, X, eh, ei, ej, aK, ek, bT, el, em, aL, en, u, bU, bV, v int32
	var bW, eo, bX, bY, ep, Y, eq, er, es, et, eu, ev, ew, bZ, b0, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, aM, eH, eI, b1, eJ, eK, eL int32
	var k, eM, aN, eN, eO, b2, b3, eP, eQ, eR, eS, eT, b4, b5, b6, b7 int32
	var eU, eV, eW, L, aO, aP, eX, eY, b8, N, eZ, e0, aQ, e1, e2, e3 int32
	var e4, aR, e5, e6, b9, ca, e7, e8, e9, cb, cc, cd, fa, fb, fc, fd int32
	var aS, fe, ff, fg, fh, fi, fj, fk, fl, ce, cf, fm, cg, q, ch, fn int32
	var ci, fo, fp, fq, fr, fs, ft, l, aT, fu, cj, fv, ck, cl, fw, fx int32
	var cm, cn, fy, fz, w, o, co, cp, fA, fB, cq, cr, fC, O, fD, fE int32
	var cs, fF, fG, fH, fI, ct, aU, aV, cu, fJ, fK, fL, fM, fN, fO, fP int32
	var Z, aW, C, D, aX, fQ, cv, fR, aY, aZ, a0, a1, a2, fS, fT, e int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, cw, gd, cx, ge, d, cy, gf, gg, cz, cA, gh, gi, gj int32
	var gk, gl, cB, cC, cD, gm, aa, cE, x, P, gn, gp, ab, cF, gq, gr int32
	var gs, a3, a4, gt, a5, ac, cG, gu, cH, gv, gw, a6, cI, cJ, cK, gx int64
	var gy, gz, gA, a7, gB, a8, cL, cM, cN, gC, gD, gE, a9, cO, cP, cQ int64
	var gF, gG, cR, gH, cS int64
	s = 0
	cT = m.G0
	b = cT - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(s)
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25380716
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	Q = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	r = b + 40
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+4)))
	if cW&48 != 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if cY != 25437567 {
		goto u
	}
	ae = ad
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	R = Fn5120(m, ae)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto K
	}
L:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	S = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c2
	m.StepsLeft = c - 1
	af = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto N
	}
	bc = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bc
	if ah == 0 {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+792))
	*(*int32)(unsafe.Add(a, uint32(ah)+792)) = c9 - 1
v:
	aj = 0
w:
	if aj != 0 {
		goto P
	}
	ab = b
	cF = s
Q:
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	m.G0 = ab + 272
	m.StepsLeft = c
	return cF
x:
	aj = 1
	goto w
u:
	m.StepsLeft = c - 1
	ai = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if ai == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ai) | -498216206336
	goto x
K:
	if ae != R {
		ae = R
		goto J
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(af) | -498216206336
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto S
	}
	ba = 0
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ba
	if ag != 0 {
		goto U
	}
	bb = t
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = c - 1
	c7 = Fn1079(m, c6, l0, r)
	a = m.M
	c = m.StepsLeft
	if c7 == 0 {
		goto v
	}
	goto x
S:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = c3
	goto T
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)+792))
	*(*int32)(unsafe.Add(a, uint32(ag)+792)) = c4 - 1
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bb = c5
	goto V
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = c8
	goto O
R:
	aj = 0
	goto w
P:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	bd = 12
	n = l0 + bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + bd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
	db = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	al = b + 208
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25377592, 8637760, al)
	a = m.M
	c = m.StepsLeft
	if j == ak {
		x = b
		P = s
		goto j
	}
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gs | -498216206336
	E = 0
	a3 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = a3
	if uint64(a3) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if f == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if be != j {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(E) < uint32(y) {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bg = dd + y
	if uint32(bg) < uint32(E) {
		goto l
	}
	am = 1
	an = bg
X:
	if uint32(E) < uint32(y) {
		goto Y
	}
	ao = y
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ao
	if uint32(am) < uint32(an) {
		goto aa
	}
	bh = am
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bh - ao
ac:
	*(*int64)(unsafe.Add(a, uint32(j+24))) = -541165879295
	F = 2
	a4 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = a4
	if uint64(a4) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a4)&-1048576)))
	if g == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bi != j {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(F) < uint32(z) {
		goto ad
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bk = dk + z
	if uint32(bk) < uint32(F) {
		goto m
	}
	ap = 3
	aq = bk
ae:
	if uint32(F) < uint32(z) {
		goto af
	}
	ar = z
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ar
	if uint32(ap) < uint32(aq) {
		goto ah
	}
	bl = ap
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bl - ar
aj:
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gt | -498216206336
	G = 3
	a5 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j+40))) = a5
	if uint64(a5) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a5)&-1048576)))
	if h == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bm != j {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(G) < uint32(A) {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bo = dr + A
	if uint32(bo) < uint32(G) {
		goto n
	}
	as = 4
	at = bo
al:
	if uint32(G) < uint32(A) {
		goto am
	}
	au = A
an:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = au
	if uint32(as) < uint32(at) {
		goto ao
	}
	bp = as
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bp - au
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	T = 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if dx != T {
		H = T
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bq)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if dA != 25358736 {
		H = T
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	av = dB - 16
	dC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dC != dD {
		H = T
		goto o
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	H = int32(uint32(dE) >> 7)
o:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dF = *(*int32)(unsafe.Add(a, uint32(br)+72))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(dG)+512))
	if aw != 0 {
		goto ar
	}
	bs = br + 72
	m.StepsLeft = c - 1
	dI = Fn6632(m, l0, bs, 64, 1)
	a = m.M
	c = m.StepsLeft
	if dI == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bt
	dK = *(*int32)(unsafe.Add(a, uint32(bs)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+56)))
	ax = *(*int32)(unsafe.Add(a, uint32(dL)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ax
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 196
	if ax == 0 {
		cE = bt
		goto y
	}
	bu = ax
at:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu == bv {
		goto au
	}
	bw = s
av:
	I = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(bv) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	ac = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 116
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	p = b + 136
	m.StepsLeft = c - 1
	dQ = Fn6586(m, l1, p, l5)
	a = m.M
	c = m.StepsLeft
	if dQ != 0 {
		goto aw
	}
ax:
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(fT)
	e = 0
a:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	if e == 0 {
		goto ay
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cw = gc + 24
	gd = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = gd - 1
	*(*int64)(unsafe.Add(a, uint32(cw))) = base.I64_extend_i32_u(cx) | -541165879296
	if cx != 0 {
		goto az
	}
	ge = m.G0
	d = ge - 80
	m.G0 = d
	cy = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if cy != 0 {
		goto aA
	}
	cB = 1
	cC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cC == 0 {
		aa = cB
		goto p
	}
	cD = cC + 16
	cS = *(*int64)(unsafe.Add(a, uint32(cD)))
	if cS&25 != 8 {
		aa = cB
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(cD))) = cS&4294967278 | -541165879280
	m.StepsLeft = c - 1
	gm = Fn1951(m, l0, l3, r)
	a = m.M
	c = m.StepsLeft
	aa = gm
p:
	m.G0 = d + 80
	x = b
	P = aa
j:
	gn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	ab = x
	cF = P
	goto Q
aB:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ac
l:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if de != 1 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if df != 0 {
		goto b
	}
	if be != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(f)+172))
	di = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dh) < uint32(di) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto b
W:
	bf = 1
	if uint32(bf) < uint32(y) {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+196))
	am = bf
	an = dc + y
	goto X
Y:
	ao = E
	goto Z
aa:
	bh = an
	goto ab
aC:
	m.StepsLeft = c - 1
	dg = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if dg == 0 {
		goto aB
	}
	goto aD
aE:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aj
m:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dl != 1 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dm != 0 {
		goto c
	}
	if bi != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = j
	do = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(do) < uint32(dp) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto c
ad:
	bj = 3
	if uint32(bj) < uint32(z) {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ap = bj
	aq = dj + z
	goto ae
af:
	ar = F
	goto ag
ah:
	bl = aq
	goto ai
aF:
	m.StepsLeft = c - 1
	dn = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dn == 0 {
		goto aE
	}
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aq
n:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ds != 1 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dt != 0 {
		goto d
	}
	if bm != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = j
	dv = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dv) < uint32(dw) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, h, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ak:
	bn = 4
	if uint32(bn) < uint32(A) {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+196))
	as = bn
	at = dq + A
	goto al
am:
	au = G
	goto an
ao:
	bp = at
	goto ap
aI:
	m.StepsLeft = c - 1
	du = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if du == 0 {
		goto aH
	}
	goto aJ
y:
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	x = b
	P = 0
	goto j
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aw
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dH
	bu = aw
	goto at
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	cE = dJ
	goto y
au:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+1080)))
	bw = base.B2i32(dN == 0)
	goto av
aw:
	bx = 48
	by = b + 228
	bz = b + 256
	bA = b + 216
	az = b + 72
	aA = b + 92
	J = b + 104
	B = b + 124
	bB = b + 152
	bC = b + 168
	U = H
	V = s
	aB = bw
	W = s
	aC = s
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if i != 0 {
		e = i
		goto a
	}
	if U&aB != 0 {
		goto aL
	}
	if aB == 0 {
		goto z
	}
aM:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cG&-4294967296 != -498216206336 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cG))))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	dT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dT != 25380976 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dU = *(*int32)(unsafe.Add(a, uint32(bF+1080)))
	if dU != 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+56)))
	bG = *(*int32)(unsafe.Add(a, uint32(dW)+516))
	if bG == 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if dX != bG {
		goto e
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if dY&15 != 0 {
		goto e
	}
	aG = H
	aH = 1
	aI = 0
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	X = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+792))
	*(*int32)(unsafe.Add(a, uint32(X)+792)) = eh + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = X
	ei = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	m.StepsLeft = c - 1
	ej = Fn1173(m, l0, b+bx, b+208)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aJ
	if aJ != 0 {
		goto aN
	}
	bT = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bT
	if aK != 0 {
		goto aP
	}
aQ:
	if ej == 0 {
		e = i
		goto a
	}
	em = 8637704
	aL = 0
	en = m.G0
	u = en - 16
	m.G0 = u
	bU = 1
	bV = 8637760
	m.StepsLeft = c - 1
	v = Fn6769(m, l0, 1017, bU, aL, bV, 25380944, bV, bU, aL)
	a = m.M
	c = m.StepsLeft
	if v == aL {
		goto B
	}
	gy = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if gy<<32 == -498216206336 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(aC) | -541165879296
	bW = u + 8
	m.StepsLeft = c - 1
	Fn1121(m, v, 4, bW)
	a = m.M
	c = m.StepsLeft
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(b+20))))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gz | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, v, 5, bW)
	a = m.M
	c = m.StepsLeft
B:
	m.G0 = u + 16
	if v == 0 {
		e = i
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = eo + 24
	gA = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = (gA+1)&4294967295 | -541165879296
	a7 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(v) | a7
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB | a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cL = a8 & -4294967296
	if cL == a7 {
		goto aS
	}
	if a8&-17179869184 == -532575944704 {
		goto aT
	}
	m.StepsLeft = c - 1
	ep = Fn6871(m, l0, p)
	a = m.M
	c = m.StepsLeft
	Y = ep
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	if Y == 0 {
		e = i
		goto a
	}
	if aI != 0 {
		goto aV
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
aW:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 25380976 {
		goto C
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if fh&8 == 0 {
		goto aX
	}
C:
	m.StepsLeft = c - 1
	fi = Fn1967(m, l0, aA, az, 1)
	a = m.M
	c = m.StepsLeft
	if fi == 0 {
		e = i
		goto a
	}
	m.StepsLeft = c - 1
	fj = Fn1969(m, l0, B, bC, bB, az)
	a = m.M
	c = m.StepsLeft
	if fj != 0 {
		goto D
	}
	e = i
	goto a
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = by
	cH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Q
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(aD)
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bz
	gv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	K = b + 208
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d0-16))) = gw
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b+184)))
	*(*int64)(unsafe.Add(a, uint32(d1-8))) = a6
	if a6&-4294967296 != -498216206336 {
		goto q
	}
	aE = base.I32_wrap_i64(a6)
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+6)))
	if d5&2 == 0 {
		goto q
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	if cI&-4294967296 != -498216206336 {
		goto g
	}
	aF = base.I32_wrap_i64(cI)
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)))
	if base.B2i32(bO != 25515568)&base.B2i32(bO != 25515592) != 0 {
		goto g
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(aF+16)))
	if cJ&96 != 0 {
		goto g
	}
	bP = base.I32_wrap_i64(cJ)
	if bP&128|base.B2i32(bP&7 == 6) != 0 {
		goto g
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(aF+32))))
	if cK == 0 {
		goto g
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cK))+8)))
	if d8&14 == 0 {
		goto q
	}
g:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ea = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ea)+840))
	if bQ != 0 {
		goto aZ
	}
	bR = aE
a0:
	*(*int64)(unsafe.Add(a, uint32(d9-8))) = base.I64_extend_i32_u(bR) | -498216206336
q:
	m.StepsLeft = c - 1
	bS = Fn5155(m, l0, K, 0, aD)
	a = m.M
	c = m.StepsLeft
	if bS != 0 {
		goto a1
	}
a2:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	if bS == 0 {
		e = i
		goto a
	}
	aG = U
	aH = aD
	aI = bN
	goto A
E:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bK) | -498216206336
	aG = bL
	aH = bM
	aI = 1
	goto A
z:
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if gu<<32 != -523986010112 {
		goto aY
	}
	m.StepsLeft = c - 1
	bJ = Fn1976(m, l0, l2, p)
	a = m.M
	c = m.StepsLeft
	if bJ == 0 {
		e = i
		goto a
	}
	bK = bJ
	bL = U
	bM = 0
	goto E
aL:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+1080)))
	if dS == 0 {
		goto aM
	}
	goto z
e:
	m.StepsLeft = c - 1
	bH = Fn1976(m, l0, l2, p)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		e = i
		goto a
	}
	bI = 1
	bK = bH
	bL = bI
	bM = bI
	goto E
aZ:
	bR = bQ
	goto a0
a1:
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	gx = *(*int64)(unsafe.Add(a, uint32(eb-16)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gx
	goto a2
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bT = ek
	goto aO
aP:
	el = *(*int32)(unsafe.Add(a, uint32(aK)+792))
	*(*int32)(unsafe.Add(a, uint32(aK)+792)) = el - 1
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn1121(m, v, 4, em)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, v, 5, u+8)
	a = m.M
	c = m.StepsLeft
	goto B
aS:
	Y = base.I32_wrap_i64(a8)
	goto aU
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if cL == -532575944704 {
		goto a3
	}
	bY = 8529440
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e = 0
	goto a
a3:
	bY = 8480040
	goto a4
r:
	m.StepsLeft = c - 1
	fS = Fn6586(m, l1, p, l5)
	a = m.M
	c = m.StepsLeft
	if fS != 0 {
		U = aG
		V = a1
		aB = aH
		W = a2
		aC = aC + 1
		goto aK
	}
	goto ax
D:
	fl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fl
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	fm = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = fm & 48
	if cg != 0 {
		goto a5
	}
	q = ce
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if fn&48 != 0 {
		goto a7
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if fo != 25437567 {
		goto a8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+672))
	fr = *(*int32)(unsafe.Add(a, uint32(ch)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if fq == fs {
		goto a9
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if ft != 0 {
		w = 0
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if l == 0 {
		w = l
		goto f
	}
	aT = l & -1048576
	fu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if fu != 0 {
		w = l
		goto f
	}
	cj = aT - -64
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj+int32(uint32(l)>>6)&16380-256)))))
	ck = int32(uint32(l) >> 3)
	if int32(uint32(fv)>>(uint(ck)%32))&1 != 0 {
		w = l
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)+8))))
	if fw != 0 {
		goto ba
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if fx == 1 {
		w = l
		goto f
	}
	cm = 1
	cn = ck&131071 + cm
	fy = 0
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj+int32(uint32(cn)>>3)&32764-256)))))
	if int32(uint32(fz)>>(uint(cn)%32))&cm == fy {
		w = l
		goto f
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
	w = l
f:
	o = w
k:
	if o != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o == 0 {
		goto bd
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+4)))
	if fA&48 != 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fB != 25436536 {
		goto F
	}
	cq = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, cq, 1)
	a = m.M
	c = m.StepsLeft
	e = cq
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	m.StepsLeft = c - 1
	fk = Fn1969(m, l0, B, bC, bB, az)
	a = m.M
	c = m.StepsLeft
	if fk != 0 {
		a1 = V
		a2 = W
		goto r
	}
	e = i
	goto a
aV:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	es = *(*int32)(unsafe.Add(a, uint32(er)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + bx
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	if bZ != 0 {
		goto be
	}
bf:
	m.StepsLeft = c - 1
	ex = Fn6978(m, l0, B, p, bA, J)
	a = m.M
	c = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ex == 0 {
		e = i
		goto a
	}
bg:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if eG != 25380976 {
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if cM&-4294967296 != -498216206336 {
		goto h
	}
	aM = base.I32_wrap_i64(cM)
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	b1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if base.B2i32(b1 != 25515568)&base.B2i32(b1 != 25515592) != 0 {
		goto h
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	if eJ&96 != 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	if eK != 1012 {
		goto h
	}
	eL = m.G0
	k = eL - 16
	m.G0 = k
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = eM + 72
	eN = *(*int32)(unsafe.Add(a, uint32(aN)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+56)))
	b2 = *(*int32)(unsafe.Add(a, uint32(eO+512)))
	if b2 != 0 {
		goto bh
	}
	m.StepsLeft = c - 1
	eQ = Fn6632(m, l0, aN, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eQ == 0 {
		goto bi
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+56)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eT+512)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b4
	b5 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b6
	if b4 == 0 {
		goto bj
	}
	b7 = k + 12
bk:
	m.StepsLeft = c - 1
	eU = Fn6881(m, l0, B, b7, 1018)
	a = m.M
	c = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = eU
	aO = eW
	aP = eV
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == 0 {
		e = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if L != eX {
		goto C
	}
	goto aW
bl:
	m.StepsLeft = c - 1
	eA = m.T0[b0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, B, p, bA, J)
	a = m.M
	c = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	if eA == 0 {
		e = i
		goto a
	}
	goto bg
be:
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if b0 != 0 {
		goto bl
	}
	goto bf
h:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = by
	cN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Q
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bz
	gC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eY
	N = b + 208
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	gE = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(eZ-16))) = gE
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	a9 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e0-8))) = a9
	if a9&-4294967296 != -498216206336 {
		goto s
	}
	aQ = base.I32_wrap_i64(a9)
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+6)))
	if e4&2 == 0 {
		goto s
	}
	cO = *(*int64)(unsafe.Add(a, uint32(J)))
	if cO&-4294967296 != -498216206336 {
		goto i
	}
	aR = base.I32_wrap_i64(cO)
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	b9 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if base.B2i32(b9 != 25515568)&base.B2i32(b9 != 25515592) != 0 {
		goto i
	}
	cP = *(*int64)(unsafe.Add(a, uint32(aR+16)))
	if cP&96 != 0 {
		goto i
	}
	ca = base.I32_wrap_i64(cP)
	if ca&128|base.B2i32(ca&7 == 6) != 0 {
		goto i
	}
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(aR+32))))
	if cQ == 0 {
		goto i
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cQ))+8)))
	if e7&14 == 0 {
		goto s
	}
i:
	e8 = *(*int32)(unsafe.Add(a, uint32(N)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	cb = *(*int32)(unsafe.Add(a, uint32(e9)+840))
	if cb != 0 {
		goto bm
	}
	cc = aQ
bn:
	*(*int64)(unsafe.Add(a, uint32(e8-8))) = base.I64_extend_i32_u(cc) | -498216206336
s:
	m.StepsLeft = c - 1
	cd = Fn5155(m, l0, N, 0, b8)
	a = m.M
	c = m.StepsLeft
	if cd != 0 {
		goto bo
	}
bp:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	if cd == 0 {
		e = i
		goto a
	}
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+140)))
	if gG<<32 != -498216206336 {
		a1 = V
		a2 = W
		goto r
	}
	goto D
bj:
	L = 0
	aO = b6
	aP = b5
	goto G
bh:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b2
	b3 = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + b3
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eP
	b7 = k + b3
	goto bk
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	L = 0
	aO = eR
	aP = l0 + 12
	goto G
bm:
	cc = cb
	goto bn
bo:
	fa = *(*int32)(unsafe.Add(a, uint32(N)))
	gF = *(*int64)(unsafe.Add(a, uint32(fa-16)))
	*(*int64)(unsafe.Add(a, uint32(J))) = gF
	goto bp
t:
	if aY == 0 {
		e = i
		goto a
	}
	a1 = aZ
	a2 = a0
	goto r
H:
	aX = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = D
	if D != 0 {
		goto bq
	}
	cv = 0
br:
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = cv
	if aX == 0 {
		aY = aW
		aZ = C
		a0 = D
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aX)+792))
	*(*int32)(unsafe.Add(a, uint32(aX)+792)) = fR - 1
	aY = aW
	aZ = C
	a0 = D
	goto t
a5:
	ct = cf
	aU = W
	aV = V & -256
bs:
	cu = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK != 25380976 {
		Z = cu
		goto I
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l3)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO != 25380976 {
		Z = cu
		goto I
	}
	m.StepsLeft = c - 1
	fP = Fn2106(m, l0, B, aA)
	a = m.M
	c = m.StepsLeft
	Z = fP
I:
	if cg != 0 {
		aY = Z
		aZ = aV
		a0 = aU
		goto t
	}
	aW = Z
	C = aV
	D = aU
	goto H
a7:
	o = q
	goto k
a8:
	o = q
	goto k
a9:
	o = q
	goto k
ba:
	m.StepsLeft = c - 1
	Fn3537(m, l)
	a = m.M
	c = m.StepsLeft
	o = l
	goto k
bb:
	if q != o {
		q = o
		goto a6
	}
	goto bc
bd:
	co = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, co, 1)
	a = m.M
	c = m.StepsLeft
	e = co
	goto a
F:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fC = *(*int32)(unsafe.Add(a, uint32(cp)))
	O = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = fD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	fE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fE
	cs = 0
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = c - 1
	fG = Fn6436(m, fF, l0, aA)
	a = m.M
	c = m.StepsLeft
	if fG != cs {
		fH = *(*int32)(unsafe.Add(a, uint32(b)+124))
		fI = *(*int32)(unsafe.Add(a, uint32(fH)))
		ct = fI
		aU = cr
		aV = l0
		goto bs
	}
	aW = cs
	C = l0
	D = cr
	goto H
bq:
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cv = fQ
	goto br
ay:
	x = b
	P = 0
	goto j
az:
	x = b
	P = 1
	goto j
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gf
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(cy) | -498216206336
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	cR = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cR
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gg
	gH = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = gH
	cA = d + 16
	m.StepsLeft = c - 1
	gh = Fn5157(m, l0, cA, 8637704, d+24, cA, cz)
	a = m.M
	c = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	aa = gh
	goto p
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, c0, b, c1, S, r, ah, c2, c3, c4, c5, ai, T, t, c6, c7 int32
	var U, c8, c9, aj, ak, da, bd, db, dc, be, dd, de, al, df, bf, dg int32
	var am, an, ao, bg, n, dh, di, ap, j, G, g, bh, A, bi, dj, dk int32
	var bj, aq, ar, as, bk, dl, dm, dn, do, dp, H, h, bl, B, bm, dq int32
	var dr, bn, at, au, av, bo, ds, dt, du, dv, dw, I, i, bp, C, bq int32
	var dx, dy, br, aw, ax, ay, bs, dz, dA, dB, dC, dD, V, dE, bt, dF int32
	var dG, dH, dI, az, dJ, dK, dL, J, bu, dM, dN, aA, dO, bv, dP, dQ int32
	var bw, dR, dS, aB, bx, by, dT, dU, bz, K, dV, aC, dW, p, dX, bA int32
	var bB, bC, bD, bE, aD, aE, L, D, bF, W, X, Y, aF, Z, aa, f int32
	var dY, dZ, bG, bH, d0, bI, d1, d2, d3, bJ, d4, d5, bK, bL, bM, bN int32
	var bO, bP, d6, aG, bQ, N, d7, d8, aH, d9, ea, eb, ec, aI, ed, ee int32
	var bR, bS, ef, eg, eh, bT, bU, bV, ei, ej, ek, aJ, aK, aL, aM, el int32
	var em, en, ab, eo, ep, eq, aN, er, bW, es, et, aO, eu, u, bX, bY int32
	var v, bZ, aP, ev, w, b0, b1, x, b2, ew, b3, b4, ex, ac, ey, ez int32
	var eA, eB, eC, eD, eE, b5, b6, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, aQ, eP, eQ, b7, eR, eS, eT, k, eU, aR, eV, eW, b8, b9, eX int32
	var eY, eZ, e0, e1, ca, cb, cc, cd, e2, e3, e4, O, aS, aT, e5, e6 int32
	var ce, P, e7, e8, aU, e9, fa, fb, fc, aV, fd, fe, cf, cg, ff, fg int32
	var fh, ch, ci, cj, fi, fj, fk, fl, aW, fm, fn, fo, fp, fq, fr, fs int32
	var ft, ck, cl, fu, cm, q, cn, fv, co, fw, fx, fy, fz, fA, fB, l int32
	var aX, fC, cp, fD, cq, cr, fE, fF, cs, ct, fG, fH, y, o, cu, cv int32
	var fI, fJ, cw, cx, fK, Q, fL, fM, cy, fN, fO, fP, fQ, cz, aY, aZ int32
	var cA, fR, fS, fT, fU, fV, fW, fX, ad, a0, E, F, a1, fY, cB, fZ int32
	var a2, a3, a4, a5, a6, f0, f1, e, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, cC, gl, cD, gm, d int32
	var cE, gn, gp, cF, cG, gq, gr, gs, gt, gu, cH, cI, cJ, gv, ae, cK int32
	var z, R, gw, gx, af, cL, gy, gz int32
	var gA, a7, a8, gB, a9, ag, cM, gC, cN, gD, gE, ba, cO, cP, cQ, gF int64
	var gG, gH, gI, gJ, cR, gK, bb, cS, cT, cU, gL, gM, gN, bc, cV, cW int64
	var cX, gO, gP, cY, gQ, cZ int64
	s = 0
	c0 = m.G0
	b = c0 - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(s)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25380716
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	S = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1
	r = b + 40
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+4)))
	if c3&48 != 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 != 25437567 {
		goto u
	}
	ai = ah
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	T = Fn5120(m, ai)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto L
	}
M:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	U = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+792))
	*(*int32)(unsafe.Add(a, uint32(U)+792)) = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c9
	m.StepsLeft = c - 1
	aj = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if aj != 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto O
	}
	bf = 0
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	if al == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)+792))
	*(*int32)(unsafe.Add(a, uint32(al)+792)) = dg - 1
v:
	an = 0
w:
	if an != 0 {
		goto Q
	}
	af = b
	cL = s
R:
	gy = *(*int32)(unsafe.Add(a, uint32(af)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(af)+32))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	m.G0 = af + 272
	m.StepsLeft = c
	return cL
x:
	an = 1
	goto w
u:
	m.StepsLeft = c - 1
	am = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(am) | -498216206336
	goto x
L:
	if ai != T {
		ai = T
		goto K
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aj) | -498216206336
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto T
	}
	bd = 0
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bd
	if ak != 0 {
		goto V
	}
	be = t
W:
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	de = Fn1079(m, dd, l0, r)
	a = m.M
	c = m.StepsLeft
	if de == 0 {
		goto v
	}
	goto x
T:
	da = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = da
	goto U
V:
	db = *(*int32)(unsafe.Add(a, uint32(ak)+792))
	*(*int32)(unsafe.Add(a, uint32(ak)+792)) = db - 1
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	be = dc
	goto W
O:
	df = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = df
	goto P
S:
	an = 0
	goto w
Q:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	bg = 12
	n = l0 + bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + bg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ao
	di = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	ap = b + 208
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25377592, 8637760, ap)
	a = m.M
	c = m.StepsLeft
	if j == ao {
		z = b
		R = s
		goto j
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gA | -498216206336
	G = 0
	a7 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = a7
	if uint64(a7) < 18446743571198377984 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a7)&-1048576)))
	if g == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bh != j {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(G) < uint32(A) {
		goto X
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bj = dk + A
	if uint32(bj) < uint32(G) {
		goto l
	}
	aq = 1
	ar = bj
Y:
	if uint32(G) < uint32(A) {
		goto Z
	}
	as = A
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = as
	if uint32(aq) < uint32(ar) {
		goto ab
	}
	bk = aq
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bk - as
ad:
	*(*int64)(unsafe.Add(a, uint32(j+24))) = -541165879295
	H = 2
	a8 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = a8
	if uint64(a8) < 18446743571198377984 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a8)&-1048576)))
	if h == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bl != j {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(H) < uint32(B) {
		goto ae
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bn = dr + B
	if uint32(bn) < uint32(H) {
		goto m
	}
	at = 3
	au = bn
af:
	if uint32(H) < uint32(B) {
		goto ag
	}
	av = B
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = av
	if uint32(at) < uint32(au) {
		goto ai
	}
	bo = at
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bo - av
ak:
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gB | -498216206336
	I = 3
	a9 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(j+40))) = a9
	if uint64(a9) < 18446743571198377984 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a9)&-1048576)))
	if i == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if bp != j {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(I) < uint32(C) {
		goto al
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+196))
	br = dy + C
	if uint32(br) < uint32(I) {
		goto n
	}
	aw = 4
	ax = br
am:
	if uint32(I) < uint32(C) {
		goto an
	}
	ay = C
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = ay
	if uint32(aw) < uint32(ax) {
		goto ap
	}
	bs = aw
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bs - ay
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	V = 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if dE != V {
		J = V
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if dH != 25358736 {
		J = V
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	az = dI - 16
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if dJ != dK {
		J = V
		goto o
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	J = int32(uint32(dL) >> 7)
o:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dM = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+56)))
	aA = *(*int32)(unsafe.Add(a, uint32(dN)+512))
	if aA != 0 {
		goto as
	}
	bv = bu + 72
	m.StepsLeft = c - 1
	dP = Fn6632(m, l0, bv, 64, 1)
	a = m.M
	c = m.StepsLeft
	if dP == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bw
	dR = *(*int32)(unsafe.Add(a, uint32(bv)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+56)))
	aB = *(*int32)(unsafe.Add(a, uint32(dS)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 196
	if aB == 0 {
		cK = bw
		goto y
	}
	bx = aB
au:
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bx == by {
		goto av
	}
	bz = s
aw:
	K = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(by) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	ag = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 116
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	p = b + 136
	m.StepsLeft = c - 1
	dX = Fn6586(m, l1, p, l5)
	a = m.M
	c = m.StepsLeft
	if dX != 0 {
		goto ax
	}
ay:
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(f1)
	e = 0
a:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	if e == 0 {
		goto az
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = gk + 24
	gl = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gl - 1
	*(*int64)(unsafe.Add(a, uint32(cC))) = base.I64_extend_i32_u(cD) | -541165879296
	if cD != 0 {
		goto aA
	}
	gm = m.G0
	d = gm - 80
	m.G0 = d
	cE = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if cE != 0 {
		goto aB
	}
	cH = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cI == 0 {
		ae = cH
		goto p
	}
	cJ = cI + 16
	cZ = *(*int64)(unsafe.Add(a, uint32(cJ)))
	if cZ&25 != 8 {
		ae = cH
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(cJ))) = cZ&4294967278 | -541165879280
	m.StepsLeft = c - 1
	gv = Fn1951(m, l0, l3, r)
	a = m.M
	c = m.StepsLeft
	ae = gv
p:
	m.G0 = d + 80
	z = b
	R = ae
j:
	gw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	af = z
	cL = R
	goto R
aC:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ad
l:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dl != 1 {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dm != 0 {
		goto b
	}
	if bh != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = j
	do = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(do) < uint32(dp) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto b
X:
	bi = 1
	if uint32(bi) < uint32(A) {
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aq = bi
	ar = dj + A
	goto Y
Z:
	as = G
	goto aa
ab:
	bk = ar
	goto ac
aD:
	m.StepsLeft = c - 1
	dn = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dn == 0 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ak
m:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ds != 1 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dt != 0 {
		goto c
	}
	if bl != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = j
	dv = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dv) < uint32(dw) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, h, 21)
	a = m.M
	c = m.StepsLeft
	goto c
ae:
	bm = 3
	if uint32(bm) < uint32(B) {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+196))
	at = bm
	au = dq + B
	goto af
ag:
	av = H
	goto ah
ai:
	bo = au
	goto aj
aG:
	m.StepsLeft = c - 1
	du = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if du == 0 {
		goto aF
	}
	goto aH
aI:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ar
n:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if dz != 1 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dA != 0 {
		goto d
	}
	if bp != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = j
	dC = *(*int32)(unsafe.Add(a, uint32(i)+172))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(dC) < uint32(dD) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, i, 21)
	a = m.M
	c = m.StepsLeft
	goto d
al:
	bq = 4
	if uint32(bq) < uint32(C) {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aw = bq
	ax = dx + C
	goto am
an:
	ay = I
	goto ao
ap:
	bs = ax
	goto aq
aJ:
	m.StepsLeft = c - 1
	dB = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if dB == 0 {
		goto aI
	}
	goto aK
y:
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	z = b
	R = 0
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dO
	bx = aA
	goto au
at:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	cK = dQ
	goto y
av:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+1080)))
	bz = base.B2i32(dU == 0)
	goto aw
ax:
	bA = 48
	bB = b + 20
	bC = b + 228
	bD = b + 256
	bE = b + 216
	aD = b + 72
	aE = b + 92
	L = b + 104
	D = b + 124
	bF = b + 152
	W = b + 168
	X = J
	Y = s
	aF = bz
	Z = s
	aa = s
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if f != 0 {
		e = f
		goto a
	}
	if X&aF != 0 {
		goto aM
	}
	if aF == 0 {
		goto z
	}
aN:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cM&-4294967296 != -498216206336 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cM))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if d0 != 25380976 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI+1080)))
	if d1 != 0 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+56)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d3)+516))
	if bJ == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if d4 != bJ {
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if d5&15 != 0 {
		goto e
	}
	aJ = J
	aK = 1
	aL = 0
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	el = *(*int32)(unsafe.Add(a, uint32(b)+48))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ab = *(*int32)(unsafe.Add(a, uint32(en)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+792))
	*(*int32)(unsafe.Add(a, uint32(ab)+792)) = eo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ab
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	m.StepsLeft = c - 1
	eq = Fn1173(m, l0, b+bA, b+208)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aM
	if aM != 0 {
		goto aO
	}
	bW = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bW
	if aN != 0 {
		goto aQ
	}
aR:
	if eq == 0 {
		e = f
		goto a
	}
	et = 8637704
	aO = 0
	eu = m.G0
	u = eu - 16
	m.G0 = u
	bX = 1
	bY = 8637760
	m.StepsLeft = c - 1
	v = Fn6769(m, l0, 1026, bX, aO, bY, 25380944, bY, bX, aO)
	a = m.M
	c = m.StepsLeft
	if v == aO {
		goto B
	}
	gG = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if gG<<32 == -498216206336 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(Z) | -541165879296
	bZ = u + 8
	m.StepsLeft = c - 1
	Fn1121(m, v, 4, bZ)
	a = m.M
	c = m.StepsLeft
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gH | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, v, 5, bZ)
	a = m.M
	c = m.StepsLeft
B:
	m.G0 = u + 16
	if v == 0 {
		e = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(v) | -498216206336
	aP = 0
	ev = m.G0
	w = ev - 16
	m.G0 = w
	b0 = 1
	b1 = 8637760
	m.StepsLeft = c - 1
	x = Fn6769(m, l0, 1027, b0, aP, b1, 25380944, b1, b0, aP)
	a = m.M
	c = m.StepsLeft
	if x == aP {
		goto C
	}
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(W)+4)))
	if gI<<32 == -498216206336 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(Z) | -541165879296
	b2 = w + 8
	m.StepsLeft = c - 1
	Fn1121(m, x, 4, b2)
	a = m.M
	c = m.StepsLeft
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gJ | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, x, 5, b2)
	a = m.M
	c = m.StepsLeft
C:
	m.G0 = w + 16
	if x == 0 {
		e = f
		goto a
	}
	cR = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(x) | cR
	ew = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b3 = ew + 24
	gK = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = (gK+1)&4294967295 | -541165879296
	bb = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cS = bb & -4294967296
	if cS == cR {
		goto aU
	}
	if bb&-17179869184 == -532575944704 {
		goto aV
	}
	m.StepsLeft = c - 1
	ex = Fn6871(m, l0, p)
	a = m.M
	c = m.StepsLeft
	ac = ex
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	if ac == 0 {
		e = f
		goto a
	}
	if aL != 0 {
		goto aX
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo != 25380976 {
		goto D
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aW+16))))
	if fp&8 == 0 {
		goto aZ
	}
D:
	m.StepsLeft = c - 1
	fq = Fn1967(m, l0, aE, aD, 1)
	a = m.M
	c = m.StepsLeft
	if fq == 0 {
		e = f
		goto a
	}
	m.StepsLeft = c - 1
	fr = Fn1969(m, l0, D, W, bF, aD)
	a = m.M
	c = m.StepsLeft
	if fr != 0 {
		goto E
	}
	e = f
	goto a
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bC
	cN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = S
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(aG)
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bD
	gD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d6
	N = b + 208
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d7-16))) = gE
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	ba = *(*int64)(unsafe.Add(a, uint32(b+184)))
	*(*int64)(unsafe.Add(a, uint32(d8-8))) = ba
	if ba&-4294967296 != -498216206336 {
		goto q
	}
	aH = base.I32_wrap_i64(ba)
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+6)))
	if ec&2 == 0 {
		goto q
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	if cO&-4294967296 != -498216206336 {
		goto g
	}
	aI = base.I32_wrap_i64(cO)
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if base.B2i32(bR != 25515568)&base.B2i32(bR != 25515592) != 0 {
		goto g
	}
	cP = *(*int64)(unsafe.Add(a, uint32(aI+16)))
	if cP&96 != 0 {
		goto g
	}
	bS = base.I32_wrap_i64(cP)
	if bS&128|base.B2i32(bS&7 == 6) != 0 {
		goto g
	}
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(aI+32))))
	if cQ == 0 {
		goto g
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cQ))+8)))
	if ef&14 == 0 {
		goto q
	}
g:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	eh = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	bT = *(*int32)(unsafe.Add(a, uint32(eh)+840))
	if bT != 0 {
		goto a1
	}
	bU = aH
a2:
	*(*int64)(unsafe.Add(a, uint32(eg-8))) = base.I64_extend_i32_u(bU) | -498216206336
q:
	m.StepsLeft = c - 1
	bV = Fn5155(m, l0, N, 0, aG)
	a = m.M
	c = m.StepsLeft
	if bV != 0 {
		goto a3
	}
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	if bV == 0 {
		e = f
		goto a
	}
	aJ = X
	aK = aG
	aL = bQ
	goto A
F:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bN) | -498216206336
	aJ = bO
	aK = bP
	aL = 1
	goto A
z:
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if gC<<32 != -523986010112 {
		goto a0
	}
	m.StepsLeft = c - 1
	bM = Fn1976(m, l0, l2, p)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		e = f
		goto a
	}
	bN = bM
	bO = X
	bP = 0
	goto F
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+1080)))
	if dZ == 0 {
		goto aN
	}
	goto z
e:
	m.StepsLeft = c - 1
	bK = Fn1976(m, l0, l2, p)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		e = f
		goto a
	}
	bL = 1
	bN = bK
	bO = bL
	bP = bL
	goto F
a1:
	bU = bT
	goto a2
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	gF = *(*int64)(unsafe.Add(a, uint32(ei-16)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gF
	goto a4
aO:
	er = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bW = er
	goto aP
aQ:
	es = *(*int32)(unsafe.Add(a, uint32(aN)+792))
	*(*int32)(unsafe.Add(a, uint32(aN)+792)) = es - 1
	goto aR
aS:
	m.StepsLeft = c - 1
	Fn1121(m, v, 4, et)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, v, 5, u+8)
	a = m.M
	c = m.StepsLeft
	goto B
aT:
	m.StepsLeft = c - 1
	Fn1121(m, x, 4, W)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, x, 5, w+8)
	a = m.M
	c = m.StepsLeft
	goto C
aU:
	ac = base.I32_wrap_i64(bb)
	goto aW
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if cS == -532575944704 {
		goto a5
	}
	b4 = 8529440
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e = 0
	goto a
a5:
	b4 = 8480040
	goto a6
r:
	m.StepsLeft = c - 1
	f0 = Fn6586(m, l1, p, l5)
	a = m.M
	c = m.StepsLeft
	if f0 != 0 {
		X = aJ
		Y = a5
		aF = aK
		Z = Z + 1
		aa = a6
		goto aL
	}
	goto ay
E:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ft
	ck = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	fu = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = fu & 48
	if cm != 0 {
		goto a7
	}
	q = ck
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if fv&48 != 0 {
		goto a9
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if fw != 25437567 {
		goto ba
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+672))
	fz = *(*int32)(unsafe.Add(a, uint32(cn)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fy == fA {
		goto bb
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(co)+9)))
	if fB != 0 {
		y = 0
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if l == 0 {
		y = l
		goto f
	}
	aX = l & -1048576
	fC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fC != 0 {
		y = l
		goto f
	}
	cp = aX - -64
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp+int32(uint32(l)>>6)&16380-256)))))
	cq = int32(uint32(l) >> 3)
	if int32(uint32(fD)>>(uint(cq)%32))&1 != 0 {
		y = l
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	if fE != 0 {
		goto bc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if fF == 1 {
		y = l
		goto f
	}
	cs = 1
	ct = cq&131071 + cs
	fG = 0
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp+int32(uint32(ct)>>3)&32764-256)))))
	if int32(uint32(fH)>>(uint(ct)%32))&cs == fG {
		y = l
		goto f
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
	y = l
f:
	o = y
k:
	if o != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o == 0 {
		goto bf
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+4)))
	if fI&48 != 0 {
		goto G
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fJ != 25436536 {
		goto G
	}
	cw = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, cw, 1)
	a = m.M
	c = m.StepsLeft
	e = cw
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	m.StepsLeft = c - 1
	fs = Fn1969(m, l0, D, W, bF, aD)
	a = m.M
	c = m.StepsLeft
	if fs != 0 {
		a5 = Y
		a6 = aa
		goto r
	}
	e = f
	goto a
aX:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[17])))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + bA
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	if b5 != 0 {
		goto bg
	}
bh:
	m.StepsLeft = c - 1
	eF = Fn6978(m, l0, D, p, bE, L)
	a = m.M
	c = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	if eF == 0 {
		e = f
		goto a
	}
bi:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO != 25380976 {
		goto h
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if cT&-4294967296 != -498216206336 {
		goto h
	}
	aQ = base.I32_wrap_i64(cT)
	eP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	b7 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if base.B2i32(b7 != 25515568)&base.B2i32(b7 != 25515592) != 0 {
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if eR&96 != 0 {
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	if eS != 1012 {
		goto h
	}
	eT = m.G0
	k = eT - 16
	m.G0 = k
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aR = eU + 72
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+56)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eW+512)))
	if b8 != 0 {
		goto bj
	}
	m.StepsLeft = c - 1
	eY = Fn6632(m, l0, aR, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eY == 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+56)))
	ca = *(*int32)(unsafe.Add(a, uint32(e1+512)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ca
	cb = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cc
	if ca == 0 {
		goto bl
	}
	cd = k + 12
bm:
	m.StepsLeft = c - 1
	e2 = Fn6881(m, l0, D, cd, 1018)
	a = m.M
	c = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	O = e2
	aS = e4
	aT = e3
H:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O == 0 {
		e = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if O != e5 {
		goto D
	}
	goto aY
bn:
	m.StepsLeft = c - 1
	eI = m.T0[b6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, p, bE, L)
	a = m.M
	c = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	if eI == 0 {
		e = f
		goto a
	}
	goto bi
bg:
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if b6 != 0 {
		goto bn
	}
	goto bh
h:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bC
	cU = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = S
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bD
	gL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e6
	P = b + 208
	e7 = *(*int32)(unsafe.Add(a, uint32(P)))
	gN = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(e7-16))) = gN
	e8 = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e8-8))) = bc
	if bc&-4294967296 != -498216206336 {
		goto s
	}
	aU = base.I32_wrap_i64(bc)
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+6)))
	if fc&2 == 0 {
		goto s
	}
	cV = *(*int64)(unsafe.Add(a, uint32(L)))
	if cV&-4294967296 != -498216206336 {
		goto i
	}
	aV = base.I32_wrap_i64(cV)
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cf = *(*int32)(unsafe.Add(a, uint32(fe)))
	if base.B2i32(cf != 25515568)&base.B2i32(cf != 25515592) != 0 {
		goto i
	}
	cW = *(*int64)(unsafe.Add(a, uint32(aV+16)))
	if cW&96 != 0 {
		goto i
	}
	cg = base.I32_wrap_i64(cW)
	if cg&128|base.B2i32(cg&7 == 6) != 0 {
		goto i
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(aV+32))))
	if cX == 0 {
		goto i
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cX))+8)))
	if ff&14 == 0 {
		goto s
	}
i:
	fg = *(*int32)(unsafe.Add(a, uint32(P)))
	fh = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(fh)+840))
	if ch != 0 {
		goto bo
	}
	ci = aU
bp:
	*(*int64)(unsafe.Add(a, uint32(fg-8))) = base.I64_extend_i32_u(ci) | -498216206336
s:
	m.StepsLeft = c - 1
	cj = Fn5155(m, l0, P, 0, ce)
	a = m.M
	c = m.StepsLeft
	if cj != 0 {
		goto bq
	}
br:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk
	if cj == 0 {
		e = f
		goto a
	}
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+140)))
	if gP<<32 != -498216206336 {
		a5 = Y
		a6 = aa
		goto r
	}
	goto E
bl:
	O = 0
	aS = cc
	aT = cb
	goto H
bj:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b8
	b9 = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + b9
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eX
	cd = k + b9
	goto bm
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	O = 0
	aS = eZ
	aT = l0 + 12
	goto H
bo:
	ci = ch
	goto bp
bq:
	fi = *(*int32)(unsafe.Add(a, uint32(P)))
	gO = *(*int64)(unsafe.Add(a, uint32(fi-16)))
	*(*int64)(unsafe.Add(a, uint32(L))) = gO
	goto br
t:
	if a2 == 0 {
		e = f
		goto a
	}
	a5 = a3
	a6 = a4
	goto r
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = F
	if F != 0 {
		goto bs
	}
	cB = 0
bt:
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = cB
	if a1 == 0 {
		a2 = a0
		a3 = E
		a4 = F
		goto t
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)+792))
	*(*int32)(unsafe.Add(a, uint32(a1)+792)) = fZ - 1
	a2 = a0
	a3 = E
	a4 = F
	goto t
a7:
	cz = cl
	aY = aa
	aZ = Y & -256
bu:
	cA = 1
	fR = *(*int32)(unsafe.Add(a, uint32(cz)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fS != 25380976 {
		ad = cA
		goto J
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fW != 25380976 {
		ad = cA
		goto J
	}
	m.StepsLeft = c - 1
	fX = Fn2106(m, l0, D, aE)
	a = m.M
	c = m.StepsLeft
	ad = fX
J:
	if cm != 0 {
		a2 = ad
		a3 = aZ
		a4 = aY
		goto t
	}
	a0 = ad
	E = aZ
	F = aY
	goto I
a9:
	o = q
	goto k
ba:
	o = q
	goto k
bb:
	o = q
	goto k
bc:
	m.StepsLeft = c - 1
	Fn3537(m, l)
	a = m.M
	c = m.StepsLeft
	o = l
	goto k
bd:
	if q != o {
		q = o
		goto a8
	}
	goto be
bf:
	cu = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, cu, 1)
	a = m.M
	c = m.StepsLeft
	e = cu
	goto a
G:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fK = *(*int32)(unsafe.Add(a, uint32(cv)))
	Q = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+792))
	*(*int32)(unsafe.Add(a, uint32(Q)+792)) = fL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Q
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fM
	cy = 0
	fN = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = c - 1
	fO = Fn6436(m, fN, l0, aE)
	a = m.M
	c = m.StepsLeft
	if fO != cy {
		fP = *(*int32)(unsafe.Add(a, uint32(b)+124))
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
		cz = fQ
		aY = cx
		aZ = l0
		goto bu
	}
	a0 = cy
	E = l0
	F = cx
	goto I
bs:
	fY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cB = fY
	goto bt
az:
	z = b
	R = 0
	goto j
aA:
	z = b
	R = 1
	goto j
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gn
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(cE) | -498216206336
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	cY = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cY
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gp
	gQ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = gQ
	cG = d + 16
	m.StepsLeft = c - 1
	gq = Fn5157(m, l0, cG, 8637704, d+24, cG, cF)
	a = m.M
	c = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	ae = gq
	goto p
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, cQ, b, cR, O, r, ab, cS, cT, cU, cV, ac, P, s, cW, cX int32
	var Q, cY, cZ, ad, ae, c0, ba, c1, c2, bb, c3, c4, af, c5, bc, c6 int32
	var ag, ah, ai, bd, l, c7, c8, aj, i, D, e, be, w, bf, c9, da int32
	var bg, ak, al, am, bh, db, dc, dd, de, df, E, f, bi, x, bj, dg int32
	var dh, bk, an, ao, ap, bl, di, dj, dk, dl, dm, F, g, bm, y, bn int32
	var dn, do, bo, aq, ar, as, bp, dp, dq, dr, ds, dt, at, du, dv, bq int32
	var dw, dx, au, R, dy, br, dz, dA, dB, dC, av, dD, dE, dF, G, bs int32
	var dG, dH, aw, dI, bt, dJ, dK, bu, dL, dM, ax, bv, bw, dN, dO, bx int32
	var H, dP, ay, dQ, o, dR, by, bz, bA, bB, az, aA, I, z, bC, bD int32
	var S, T, aB, U, aC, h, dS, dT, bE, bF, dU, bG, dV, dW, dX, bH int32
	var dY, dZ, bI, bJ, bK, bL, bM, bN, d0, aD, bO, J, d1, d2, aE, d3 int32
	var d4, d5, d6, aF, d7, d8, bP, bQ, d9, ea, eb, bR, bS, bT, ec, ed int32
	var ee, aG, aH, aI, aJ, ef, eg, eh, V, ei, ej, ek, aK, el, bU, em int32
	var en, aL, eo, t, bV, bW, u, bX, ep, bY, bZ, eq, W, er, es, et int32
	var eu, ev, ew, ex, b0, b1, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var aM, eI, eJ, b2, eK, eL, eM, j, eN, aN, eO, eP, b3, b4, eQ, eR int32
	var eS, eT, eU, b5, b6, b7, b8, eV, eW, eX, K, aO, aP, eY, eZ, b9 int32
	var aQ, e0, e1, e2, e3, e4, e5, e6, e7, ca, L, e8, e9, aR, fa, fb int32
	var fc, fd, aS, fe, ff, cb, cc, fg, fh, fi, cd, ce, cf, fj, fk, fl int32
	var fm, cg, ch, fn, ci, p, cj, fo, ck, fp, fq, fr, fs, ft, fu, k int32
	var aT, fv, cl, fw, cm, cn, fx, fy, co, cp, fz, fA, v, n, cq, cr int32
	var fB, fC, cs, ct, fD, N, fE, fF, cu, fG, fH, fI, fJ, cv, aU, aV int32
	var cw, fK, fL, fM, fN, fO, fP, fQ, X, aW, A, B, aX, fR, cx, fS int32
	var aY, aZ, a0, a1, a2, fT, fU, d, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, cy, gd, cz, ge, cA, cB int32
	var cC, cD, C, Y, gf, gg, Z, cE, gh, gi int32
	var gj, a3, a4, gk, a5, aa, cF, gl, cG, gm, gn, a6, cH, cI, cJ, gp int64
	var gq, gr, gs, a7, gt, a8, cK, cL, cM, gu, gv, gw, a9, cN, cO, cP int64
	var gx, gy int64
	q = 0
	cQ = m.G0
	b = cQ - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(q)
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25380716
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	O = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	r = b + 40
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+4)))
	if cT&48 != 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV != 25437567 {
		goto t
	}
	ac = ab
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	P = Fn5120(m, ac)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		goto K
	}
L:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	Q = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+792))
	*(*int32)(unsafe.Add(a, uint32(Q)+792)) = cY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Q
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cZ
	m.StepsLeft = c - 1
	ad = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	if s != 0 {
		goto N
	}
	bc = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bc
	if af == 0 {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+792))
	*(*int32)(unsafe.Add(a, uint32(af)+792)) = c6 - 1
u:
	ah = 0
v:
	if ah != 0 {
		goto P
	}
	Z = b
	cE = q
Q:
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	m.G0 = Z + 272
	m.StepsLeft = c
	return cE
w:
	ah = 1
	goto v
t:
	m.StepsLeft = c - 1
	ag = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ag) | -498216206336
	goto w
K:
	if ac != P {
		ac = P
		goto J
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ad) | -498216206336
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	if s != 0 {
		goto S
	}
	ba = 0
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ba
	if ae != 0 {
		goto U
	}
	bb = s
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = c - 1
	c4 = Fn1079(m, c3, l0, r)
	a = m.M
	c = m.StepsLeft
	if c4 == 0 {
		goto u
	}
	goto w
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = c0
	goto T
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+792))
	*(*int32)(unsafe.Add(a, uint32(ae)+792)) = c1 - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bb = c2
	goto V
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = c5
	goto O
R:
	ah = 0
	goto v
P:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	bd = 12
	l = l0 + bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + bd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ai
	c8 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	aj = b + 208
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25377592, 8637760, aj)
	a = m.M
	c = m.StepsLeft
	if i == ai {
		C = b
		Y = q
		goto k
	}
	gj = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gj | -498216206336
	D = 0
	a3 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = a3
	if uint64(a3) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if e == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if be != i {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(D) < uint32(w) {
		goto W
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bg = da + w
	if uint32(bg) < uint32(D) {
		goto l
	}
	ak = 1
	al = bg
X:
	if uint32(D) < uint32(w) {
		goto Y
	}
	am = w
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = am
	if uint32(ak) < uint32(al) {
		goto aa
	}
	bh = ak
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bh - am
ac:
	*(*int64)(unsafe.Add(a, uint32(i+24))) = -541165879295
	E = 2
	a4 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(i+32))) = a4
	if uint64(a4) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a4)&-1048576)))
	if f == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bi != i {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(E) < uint32(x) {
		goto ad
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bk = dh + x
	if uint32(bk) < uint32(E) {
		goto m
	}
	an = 3
	ao = bk
ae:
	if uint32(E) < uint32(x) {
		goto af
	}
	ap = x
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ap
	if uint32(an) < uint32(ao) {
		goto ah
	}
	bl = an
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bl - ap
aj:
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gk | -498216206336
	F = 3
	a5 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i+40))) = a5
	if uint64(a5) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a5)&-1048576)))
	if g == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bm != i {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(F) < uint32(y) {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bo = do + y
	if uint32(bo) < uint32(F) {
		goto n
	}
	aq = 4
	ar = bo
al:
	if uint32(F) < uint32(y) {
		goto am
	}
	as = y
an:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = as
	if uint32(aq) < uint32(ar) {
		goto ao
	}
	bp = aq
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bp - as
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bq = *(*int32)(unsafe.Add(a, uint32(dv)))
	if base.B2i32(bq != 25515568)&base.B2i32(bq != 25515592) != 0 {
		au = q
		goto x
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(at+16))))
	if dw&96 != 0 {
		au = q
		goto x
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at+24)))
	au = base.B2i32(dx == 1014)
x:
	R = 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if dy != R {
		G = R
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(br)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dB != 25358736 {
		G = R
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(br)+12))
	av = dC - 16
	dD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dD != dE {
		G = R
		goto o
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	G = int32(uint32(dF) >> 7)
o:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(dH)+512))
	if aw != 0 {
		goto ar
	}
	bt = bs + 72
	m.StepsLeft = c - 1
	dJ = Fn6632(m, l0, bt, 64, 1)
	a = m.M
	c = m.StepsLeft
	if dJ == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	dL = *(*int32)(unsafe.Add(a, uint32(bt)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+56)))
	ax = *(*int32)(unsafe.Add(a, uint32(dM)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ax
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 196
	if ax == 0 {
		cC = bu
		goto y
	}
	bv = ax
at:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv == bw {
		goto au
	}
	bx = q
av:
	H = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(bw) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	aa = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 116
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	o = b + 136
	m.StepsLeft = c - 1
	dR = Fn6586(m, l1, o, l5)
	a = m.M
	c = m.StepsLeft
	if dR != 0 {
		goto aw
	}
ax:
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(fU)
	d = 0
a:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	cy = 0
	if d == cy {
		C = b
		Y = cy
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cz = gd + 24
	ge = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 1
	cB = ge - cA
	*(*int64)(unsafe.Add(a, uint32(cz))) = base.I64_extend_i32_u(cB) | -541165879296
	if cB != 0 {
		C = b
		Y = cA
		goto k
	}
	m.StepsLeft = c - 1
	Fn2114(m, l0, r, l3)
	a = m.M
	c = m.StepsLeft
	cD = b
ay:
	C = cD
	Y = 0
k:
	gf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	Z = C
	cE = Y
	goto Q
az:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ac
l:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if db != 1 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dc != 0 {
		goto b
	}
	if be != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	de = *(*int32)(unsafe.Add(a, uint32(e)+172))
	df = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(de) < uint32(df) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
W:
	bf = 1
	if uint32(bf) < uint32(w) {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ak = bf
	al = c9 + w
	goto X
Y:
	am = D
	goto Z
aa:
	bh = al
	goto ab
aA:
	m.StepsLeft = c - 1
	dd = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if dd == 0 {
		goto az
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aj
m:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if di != 1 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dj != 0 {
		goto c
	}
	if bi != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = i
	dl = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dl) < uint32(dm) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
ad:
	bj = 3
	if uint32(bj) < uint32(x) {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+196))
	an = bj
	ao = dg + x
	goto ae
af:
	ap = E
	goto ag
ah:
	bl = ao
	goto ai
aD:
	m.StepsLeft = c - 1
	dk = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aq
n:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dp != 1 {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dq != 0 {
		goto d
	}
	if bm != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = i
	ds = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(ds) < uint32(dt) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ak:
	bn = 4
	if uint32(bn) < uint32(y) {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aq = bn
	ar = dn + y
	goto al
am:
	as = F
	goto an
ao:
	bp = ar
	goto ap
aG:
	m.StepsLeft = c - 1
	dr = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dr == 0 {
		goto aF
	}
	goto aH
y:
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	cD = b
	goto ay
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aw
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dI
	bv = aw
	goto at
as:
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	cC = dK
	goto y
au:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+1080)))
	bx = base.B2i32(dO == 0)
	goto av
aw:
	by = 48
	bz = b + 228
	bA = b + 256
	bB = b + 216
	az = b + 72
	aA = b + 92
	I = b + 104
	z = b + 124
	bC = b + 152
	bD = b + 168
	S = l
	T = G
	aB = bx
	U = q
	aC = q
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if h != 0 {
		d = h
		goto a
	}
	if T&aB != 0 {
		goto aJ
	}
	if aB == 0 {
		goto z
	}
aK:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cF&-4294967296 != -498216206336 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cF))))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dU != 25380976 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dV = *(*int32)(unsafe.Add(a, uint32(bG+1080)))
	if dV != 0 {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+56)))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+516))
	if bH == 0 {
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if dY != bH {
		goto e
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	if dZ&15 != 0 {
		goto e
	}
	aG = G
	aH = 1
	aI = 0
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	V = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(V)+792))
	*(*int32)(unsafe.Add(a, uint32(V)+792)) = ei + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = V
	ej = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	m.StepsLeft = c - 1
	ek = Fn1173(m, l0, b+by, b+208)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aJ
	if aJ != 0 {
		goto aL
	}
	bU = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bU
	if aK != 0 {
		goto aN
	}
aO:
	if ek == 0 {
		d = h
		goto a
	}
	en = 8637704
	aL = 0
	eo = m.G0
	t = eo - 16
	m.G0 = t
	bV = 1
	bW = 8637760
	m.StepsLeft = c - 1
	u = Fn6769(m, l0, 1034, bV, aL, bW, 25380944, bW, bV, aL)
	a = m.M
	c = m.StepsLeft
	if u == aL {
		goto B
	}
	gq = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if gq<<32 == -498216206336 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(aC) | -541165879296
	bX = t + 8
	m.StepsLeft = c - 1
	Fn1121(m, u, 4, bX)
	a = m.M
	c = m.StepsLeft
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b+20))))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gr | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, u, 5, bX)
	a = m.M
	c = m.StepsLeft
B:
	m.G0 = t + 16
	if u == 0 {
		d = h
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = ep + 24
	gs = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = (gs+1)&4294967295 | -541165879296
	a7 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(u) | a7
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gt | a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cK = a8 & -4294967296
	if cK == a7 {
		goto aQ
	}
	if a8&-17179869184 == -532575944704 {
		goto aR
	}
	m.StepsLeft = c - 1
	eq = Fn6871(m, l0, o)
	a = m.M
	c = m.StepsLeft
	W = eq
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W == 0 {
		d = h
		goto a
	}
	if aI != 0 {
		goto aT
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eZ
	b9 = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	if b9&au == 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if e2 != 25380976 {
		goto C
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if e3&8 == 0 {
		goto aV
	}
C:
	m.StepsLeft = c - 1
	e4 = Fn1967(m, l0, aA, az, 1)
	a = m.M
	c = m.StepsLeft
	if e4 == 0 {
		d = h
		goto a
	}
	m.StepsLeft = c - 1
	e5 = Fn1969(m, l0, z, bD, bC, az)
	a = m.M
	c = m.StepsLeft
	if e5 != 0 {
		goto D
	}
	d = h
	goto a
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bz
	cG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = O
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(aD)
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	gm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d0
	J = b + 208
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d1-16))) = gn
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b+184)))
	*(*int64)(unsafe.Add(a, uint32(d2-8))) = a6
	if a6&-4294967296 != -498216206336 {
		goto p
	}
	aE = base.I32_wrap_i64(a6)
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+6)))
	if d6&2 == 0 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	if cH&-4294967296 != -498216206336 {
		goto g
	}
	aF = base.I32_wrap_i64(cH)
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if base.B2i32(bP != 25515568)&base.B2i32(bP != 25515592) != 0 {
		goto g
	}
	cI = *(*int64)(unsafe.Add(a, uint32(aF+16)))
	if cI&96 != 0 {
		goto g
	}
	bQ = base.I32_wrap_i64(cI)
	if bQ&128|base.B2i32(bQ&7 == 6) != 0 {
		goto g
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(aF+32))))
	if cJ == 0 {
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cJ))+8)))
	if d9&14 == 0 {
		goto p
	}
g:
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	eb = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+840))
	if bR != 0 {
		goto aX
	}
	bS = aE
aY:
	*(*int64)(unsafe.Add(a, uint32(ea-8))) = base.I64_extend_i32_u(bS) | -498216206336
p:
	m.StepsLeft = c - 1
	bT = Fn5155(m, l0, J, 0, aD)
	a = m.M
	c = m.StepsLeft
	if bT != 0 {
		goto aZ
	}
a0:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	if bT == 0 {
		d = h
		goto a
	}
	aG = T
	aH = aD
	aI = bO
	goto A
E:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bL) | -498216206336
	aG = bM
	aH = bN
	aI = 1
	goto A
z:
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if gl<<32 != -523986010112 {
		goto aW
	}
	m.StepsLeft = c - 1
	bK = Fn1976(m, l0, l2, o)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		d = h
		goto a
	}
	bL = bK
	bM = T
	bN = 0
	goto E
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+1080)))
	if dT == 0 {
		goto aK
	}
	goto z
e:
	m.StepsLeft = c - 1
	bI = Fn1976(m, l0, l2, o)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		d = h
		goto a
	}
	bJ = 1
	bL = bI
	bM = bJ
	bN = bJ
	goto E
aX:
	bS = bR
	goto aY
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	gp = *(*int64)(unsafe.Add(a, uint32(ec-16)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gp
	goto a0
aL:
	el = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bU = el
	goto aM
aN:
	em = *(*int32)(unsafe.Add(a, uint32(aK)+792))
	*(*int32)(unsafe.Add(a, uint32(aK)+792)) = em - 1
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn1121(m, u, 4, en)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, u, 5, t+8)
	a = m.M
	c = m.StepsLeft
	goto B
aQ:
	W = base.I32_wrap_i64(a8)
	goto aS
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if cK == -532575944704 {
		goto a1
	}
	bZ = 8529440
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = 0
	goto a
a1:
	bZ = 8480040
	goto a2
q:
	m.StepsLeft = c - 1
	fT = Fn6586(m, l1, o, l5)
	a = m.M
	c = m.StepsLeft
	if fT != 0 {
		S = a1
		T = aG
		aB = aH
		U = a2
		aC = aC + 1
		goto aI
	}
	goto ax
D:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fm
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = fn & 48
	if ci != 0 {
		goto a3
	}
	p = cg
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+4)))
	if fo&48 != 0 {
		goto a5
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if fp != 25437567 {
		goto a6
	}
	fq = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+672))
	fs = *(*int32)(unsafe.Add(a, uint32(cj)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if fr == ft {
		goto a7
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+9)))
	if fu != 0 {
		v = 0
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if k == 0 {
		v = k
		goto f
	}
	aT = k & -1048576
	fv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if fv != 0 {
		v = k
		goto f
	}
	cl = aT - -64
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(k)>>6)&16380-256)))))
	cm = int32(uint32(k) >> 3)
	if int32(uint32(fw)>>(uint(cm)%32))&1 != 0 {
		v = k
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn)+8))))
	if fx != 0 {
		goto a8
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if fy == 1 {
		v = k
		goto f
	}
	co = 1
	cp = cm&131071 + co
	fz = 0
	fA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(cp)>>3)&32764-256)))))
	if int32(uint32(fA)>>(uint(cp)%32))&co == fz {
		v = k
		goto f
	}
	m.StepsLeft = c - 1
	Fn3593(m, k)
	a = m.M
	c = m.StepsLeft
	v = k
f:
	n = v
j:
	if n != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n == 0 {
		goto bb
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if fB&48 != 0 {
		goto F
	}
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC != 25436536 {
		goto F
	}
	cs = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, cs, 1)
	a = m.M
	c = m.StepsLeft
	d = cs
	goto a
h:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bz
	cM = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = O
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	gu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e7
	L = b + 208
	e8 = *(*int32)(unsafe.Add(a, uint32(L)))
	gw = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e8-16))) = gw
	e9 = *(*int32)(unsafe.Add(a, uint32(L)))
	a9 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e9-8))) = a9
	if a9&-4294967296 != -498216206336 {
		goto r
	}
	aR = base.I32_wrap_i64(a9)
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+6)))
	if fd&2 == 0 {
		goto r
	}
	cN = *(*int64)(unsafe.Add(a, uint32(I)))
	if cN&-4294967296 != -498216206336 {
		goto i
	}
	aS = base.I32_wrap_i64(cN)
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cb = *(*int32)(unsafe.Add(a, uint32(ff)))
	if base.B2i32(cb != 25515568)&base.B2i32(cb != 25515592) != 0 {
		goto i
	}
	cO = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	if cO&96 != 0 {
		goto i
	}
	cc = base.I32_wrap_i64(cO)
	if cc&128|base.B2i32(cc&7 == 6) != 0 {
		goto i
	}
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(aS+32))))
	if cP == 0 {
		goto i
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cP))+8)))
	if fg&14 == 0 {
		goto r
	}
i:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	fi = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	cd = *(*int32)(unsafe.Add(a, uint32(fi)+840))
	if cd != 0 {
		goto bc
	}
	ce = aR
bd:
	*(*int64)(unsafe.Add(a, uint32(fh-8))) = base.I64_extend_i32_u(ce) | -498216206336
r:
	m.StepsLeft = c - 1
	cf = Fn5155(m, l0, L, 0, ca)
	a = m.M
	c = m.StepsLeft
	if cf != 0 {
		goto be
	}
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	if cf == 0 {
		d = h
		goto a
	}
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+140)))
	if gy<<32 != -498216206336 {
		a1 = S
		a2 = U
		goto q
	}
	goto D
aT:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	et = *(*int32)(unsafe.Add(a, uint32(es)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + by
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(W)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+20))
	if b0 != 0 {
		goto bg
	}
bh:
	m.StepsLeft = c - 1
	ey = Fn6978(m, l0, z, o, bB, I)
	a = m.M
	c = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	if ey == 0 {
		d = h
		goto a
	}
bi:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH != 25380976 {
		goto h
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if cL&-4294967296 != -498216206336 {
		goto h
	}
	aM = base.I32_wrap_i64(cL)
	eI = *(*int32)(unsafe.Add(a, uint32(aM)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if base.B2i32(b2 != 25515568)&base.B2i32(b2 != 25515592) != 0 {
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	if eK&96 != 0 {
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	if eL != 1012 {
		goto h
	}
	eM = m.G0
	j = eM - 16
	m.G0 = j
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = eN + 72
	eO = *(*int32)(unsafe.Add(a, uint32(aN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+56)))
	b3 = *(*int32)(unsafe.Add(a, uint32(eP+512)))
	if b3 != 0 {
		goto bj
	}
	m.StepsLeft = c - 1
	eR = Fn6632(m, l0, aN, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eR == 0 {
		goto bk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+56)))
	b5 = *(*int32)(unsafe.Add(a, uint32(eU+512)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b5
	b6 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b7
	if b5 == 0 {
		goto bl
	}
	b8 = j + 12
bm:
	m.StepsLeft = c - 1
	eV = Fn6881(m, l0, z, b8, 1018)
	a = m.M
	c = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = eV
	aO = eX
	aP = eW
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	if K == 0 {
		d = h
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	b9 = base.B2i32(K == eY)
	goto aU
bn:
	m.StepsLeft = c - 1
	eB = m.T0[b1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, z, o, bB, I)
	a = m.M
	c = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	if eB == 0 {
		d = h
		goto a
	}
	goto bi
bg:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if b1 != 0 {
		goto bn
	}
	goto bh
bl:
	K = 0
	aO = b7
	aP = b6
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b3
	b4 = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + b4
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eQ
	b8 = j + b4
	goto bm
bk:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	K = 0
	aO = eS
	aP = l0 + 12
	goto G
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	m.StepsLeft = c - 1
	e6 = Fn1969(m, l0, z, bD, bC, az)
	a = m.M
	c = m.StepsLeft
	if e6 != 0 {
		a1 = S
		a2 = U
		goto q
	}
	d = h
	goto a
bc:
	ce = cd
	goto bd
be:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	gx = *(*int64)(unsafe.Add(a, uint32(fj-16)))
	*(*int64)(unsafe.Add(a, uint32(I))) = gx
	goto bf
s:
	if aY == 0 {
		d = h
		goto a
	}
	a1 = aZ
	a2 = a0
	goto q
H:
	aX = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = B
	if B != 0 {
		goto bo
	}
	cx = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = cx
	if aX == 0 {
		aY = aW
		aZ = A
		a0 = B
		goto s
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)+792))
	*(*int32)(unsafe.Add(a, uint32(aX)+792)) = fS - 1
	aY = aW
	aZ = A
	a0 = B
	goto s
a3:
	cv = ch
	aU = U
	aV = S & -256
bq:
	cw = 1
	fK = *(*int32)(unsafe.Add(a, uint32(cv)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL != 25380976 {
		X = cw
		goto I
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l3)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if fP != 25380976 {
		X = cw
		goto I
	}
	m.StepsLeft = c - 1
	fQ = Fn2106(m, l0, z, aA)
	a = m.M
	c = m.StepsLeft
	X = fQ
I:
	if ci != 0 {
		aY = X
		aZ = aV
		a0 = aU
		goto s
	}
	aW = X
	A = aV
	B = aU
	goto H
a5:
	n = p
	goto j
a6:
	n = p
	goto j
a7:
	n = p
	goto j
a8:
	m.StepsLeft = c - 1
	Fn3537(m, k)
	a = m.M
	c = m.StepsLeft
	n = k
	goto j
a9:
	if p != n {
		p = n
		goto a4
	}
	goto ba
bb:
	cq = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, cq, 1)
	a = m.M
	c = m.StepsLeft
	d = cq
	goto a
F:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fD = *(*int32)(unsafe.Add(a, uint32(cr)))
	N = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = fE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = N
	fF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fF
	cu = 0
	fG = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = c - 1
	fH = Fn6436(m, fG, l0, aA)
	a = m.M
	c = m.StepsLeft
	if fH != cu {
		fI = *(*int32)(unsafe.Add(a, uint32(b)+124))
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
		cv = fJ
		aU = ct
		aV = l0
		goto bq
	}
	aW = cu
	A = l0
	B = ct
	goto H
bo:
	fR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cx = fR
	goto bp
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, d, E, aO, dv, dw, Z, b2, aP, dx, dy, aQ, aR, b3, dz, x int32
	var b4, b5, dA, b6, b7, dB, dC, aS, b8, b9, y, F, aT, aa, dD, dE int32
	var ab, aU, aV, aW, dF, dG, aX, dH, dI, n, dJ, dK, dL, G, aY, ac int32
	var dM, dN, ad, aZ, a0, a1, dO, dP, a2, dQ, dR, o, dS, dT, dU, H int32
	var a3, ae, dV, dW, af, a4, a5, a6, dX, dY, a7, dZ, d0, p, d1, d2 int32
	var d3, I, a8, ag, d4, d5, ah, a9, ba, bb, d6, d7, bc, d8, d9, q int32
	var ea, eb, ec, J, bd, ai, ed, ee, aj, be, bf, bg, ef, eg, bh, eh int32
	var ei, r, ej, ek, el, K, ak, em, al, en, eo, am, bi, bj, bk, ep int32
	var eq, bl, er, es, s, et, eu, ca, cb, cc, ev, cd, ce, cf, ew, ex int32
	var cg, ey, L, N, bm, ez, an, bn, ch, ci, cj, eA, ck, eB, cl, eC int32
	var cm, eD, eE, ao, eF, ap, eG, eH, aq, bo, bp, bq, eI, eJ, br, eK int32
	var eL, t, cn, eM, eN, co, cp, cq, eO, f, cr, eP, ar, eQ, eR, as int32
	var bs, bt, bu, eS, eT, bv, eU, eV, j, eW, O, eX, eY, eZ, cs, e0 int32
	var e1, e2, ct, e3, e4, e5, e6, e7, bw, cu, e8, bx, e9, g, cv, fa int32
	var at, fb, fc, au, by, bz, bA, fd, fe, bB, ff, fg, k, fh, P, fi int32
	var fj, fk, cw, fl, fm, fn, cx, fo, fp, fq, fr, fs, bC, cy, ft, fu int32
	var fv, fw, cz, fx, cA, cB, cC, Q, R, cD, bD, fy, u, fz, fA, fB int32
	var cE, fC, fD, av, cF, cG, cH, fE, cI, fF, fG, fH, fI, fJ, bE, cJ int32
	var S, cK, fK, fL, fM, fN, cL, fO, cM, fP, cN, fQ, fR, cO, cP, cQ int32
	var cR, fS, cS, D, fT, cT, bF, cU, fU, fV, aw, bG, cV, cW, fW, fX int32
	var ax, cX, bH, bI, cY, fY, fZ, f0, cZ, f1, bJ, f2, f3, f4, f5, v int32
	var bK, c0, e, z, h, T, f6, U, f7, V, f8, ay, f9, az, c1, aA int32
	var bL, c2, c3, aB, bM, ga, bN, aC, bO, bP, c4, c5, A, B, i, W int32
	var gb, X, gc, Y, gd, aD, ge, aE, c6, aF, bQ, c7, c8, aG, bR, gf int32
	var bS, aH, bT, bU, c9, gg, da, aI, db, gh, bV, l, dc, dd, gi, de int32
	var df, gj, dg, gk, gl, dh, gm, gn, aJ, bW, di, dj, dk, gp, dl, gq int32
	var dm, gr, dn, gs, gt, aK, do, gu, dp, aL, gv, gw, aM, bX, bY, bZ int32
	var gx, gy, b0, gz, gA, w, gB, gC, dq, gD, aN, gE, dr, ds, c, b1 int32
	var gF int32
	var dt, C, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU int64
	_, _ = ga, gf
	du = m.G0
	d = du - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aO == 0 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	*(*int32)(unsafe.Add(a, uint32(aO)+104)) = dw + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aP == 0 {
		aQ = b2
		aR = Z
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)+104))
	dy = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	if uint32(dy) <= uint32(dx) {
		b3 = Z
		goto L
	}
	aQ = b2
	aR = Z
f:
	if uint32(aQ) < uint32(d) {
		goto M
	}
	b3 = aR
L:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+72)) = uint8(dz)
	c = 0
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if b1 != 0 {
		goto N
	}
O:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
M:
	x = l0 + 948
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b4 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dB = Fn3324(m, x, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto Q
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aS = dC
R:
	b8 = l0 + 628
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dt = *(*int64)(unsafe.Add(a, uint32(b8+b9<<5)))
	C = dt & 4294967295
	y = base.I32_wrap_i64(dt)
	switch aS&255 - 6 {
	case 0, 1:
		goto S
	default:
		cS = aS
	case 12:
		goto T
	case 39:
		goto U
	case 52:
		goto V
	case 93:
		goto W
	case 94:
		goto X
	case 99:
		goto Y
	case 100:
		goto Z
	case 101:
		goto aa
	case 102:
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	D = Fn2697(m, l0, l1, l2, cS&255, l3, l4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto ad
	}
	c = 0
	goto a
K:
	dv = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aQ = dv
	aR = E
	goto f
P:
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b4 - b5
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b6 = (dA + b5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b7)
	aS = b7
	goto R
Q:
	c = 0
	goto a
g:
	ds = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, cC, 228, ds)
	a = m.M
	b = m.StepsLeft
	c = ds
	goto a
ae:
	dr = 0
	m.StepsLeft = b - 1
	Fn11114(m, x, 134, dr, 1)
	a = m.M
	b = m.StepsLeft
	c = dr
	goto a
af:
	gD = m.G0
	aN = gD - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aN))) = ax
	m.StepsLeft = b - 1
	gE = Fn10873(m, 8584077, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = gE
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c = 0
	goto a
ad:
	aw = l0 + 624
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cV = aw + bG<<5
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cW != 0 {
		goto ah
	}
	bJ = 0
	m.StepsLeft = b - 1
	f2 = Fn3324(m, x, d+14, bJ)
	a = m.M
	b = m.StepsLeft
	if f2 == bJ {
		c = bJ
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f4 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = f4
	bK = f5
	c0 = f3 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bK - 1) & 3
	e = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(e)+532))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) < uint32(h) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	if fT&8 != 0 {
		goto al
	}
	bF = 0
	m.StepsLeft = b - 1
	cU = Fn2741(m, l0, l1, l2, l3, l4, bF)
	a = m.M
	b = m.StepsLeft
	if cU == bF {
		c = bF
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(fU)+156)) = y
	m.StepsLeft = b - 1
	fV = Fn11118(m, l0+920, y, cU, 1121)
	a = m.M
	b = m.StepsLeft
	c = fV
	goto a
V:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	cJ = bE & 16384
	S = 0
	cK = bE & 6
	if base.B2i32(bE&2 == S)|base.B2i32(base.B2i32(cK == S)|base.B2i32(cJ == S) == S) == S {
		goto am
	}
	cP = cK
	cQ = cJ
an:
	if cP != 0 {
		goto ao
	}
	cR = 0
ap:
	if cR != 0 {
		goto ak
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	cS = fS
	goto ac
U:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ft != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	fv = Fn3324(m, x, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		goto ag
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fw + cz
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cA = (fx - cz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cA
	cB = cA
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+(cB<<5+32)&96+628)))
	Q = 0
	m.StepsLeft = b - 1
	R = Fn2741(m, l0, l1, 1, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	if R == Q {
		c = Q
		goto a
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if cD == 1030 {
		goto as
	}
	av = cD
at:
	if av&65535 == 1019 {
		goto au
	}
	if av&65531 == 1017 {
		goto g
	}
	if av&65535 != 1015 {
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+33)))
	fG = fF & 65023
	*(*uint16)(unsafe.Add(a, uint32(cI)+33)) = uint16(fG)
h:
	m.StepsLeft = b - 1
	fH = Fn2751(m, l0+920, y, R)
	a = m.M
	b = m.StepsLeft
	c = fH
	goto a
T:
	if l5 != 0 {
		goto av
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 320, cy, 1)
	a = m.M
	b = m.StepsLeft
	c = cy
	goto a
S:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cb != 0 {
		goto aw
	}
	cf = 0
	m.StepsLeft = b - 1
	ew = Fn3324(m, x, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if ew == cf {
		c = cf
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	cg = ex
ax:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gM = *(*int64)(unsafe.Add(a, uint32(b8+ey<<5)))
	L = 0
	m.StepsLeft = b - 1
	N = Fn2697(m, l0, l1, 1, cg, L, L)
	a = m.M
	b = m.StepsLeft
	if N == L {
		c = L
		goto a
	}
	bm = base.I32_wrap_i64(gM)
	ez = m.G0
	an = ez - 16
	m.G0 = an
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	ch = bn - 1015
	if ch != 0 {
		goto ay
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+33)))
	eE = eD & 65023
	*(*uint16)(unsafe.Add(a, uint32(cm)+33)) = uint16(eE)
b:
	ao = 1
d:
	m.G0 = an + 16
	if ao == 0 {
		c = L
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(N)+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(eG) <= 19 {
		goto az
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bp = (0-bo)&7 + bo
	bq = bp + 20
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(eI) < uint32(bq))|base.B2i32(uint32(bq) < uint32(bo)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bq
	if bp != 0 {
		t = bp
		goto j
	}
i:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, ap, 20)
	a = m.M
	b = m.StepsLeft
	br = eJ
aA:
	if br != 0 {
		t = br
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+73)) = uint8(eL)
	c = 0
	goto a
Y:
	K = 0
	m.StepsLeft = b - 1
	ak = Fn2741(m, l0, l1, 1, K, K, K)
	a = m.M
	b = m.StepsLeft
	if ak == K {
		c = K
		goto a
	}
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(ak)+8)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	en = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(en) <= 19 {
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bj = (0-bi)&7 + bi
	bk = bj + 20
	ep = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(ep) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bk
	if bj != 0 {
		s = bj
		goto l
	}
k:
	m.StepsLeft = b - 1
	eq = Fn2611(m, al, 20)
	a = m.M
	b = m.StepsLeft
	bl = eq
aC:
	if bl != 0 {
		s = bl
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(er)+73)) = uint8(es)
	c = 0
	goto a
X:
	J = 0
	m.StepsLeft = b - 1
	bd = Fn2741(m, l0, l1, 1, J, J, J)
	a = m.M
	b = m.StepsLeft
	if bd == J {
		c = J
		goto a
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(bd)+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ed = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(ed) <= 19 {
		goto aD
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bf = (0-be)&7 + be
	bg = bf + 20
	ef = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(ef) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bg
	if bf != 0 {
		r = bf
		goto n
	}
m:
	m.StepsLeft = b - 1
	eg = Fn2611(m, ai, 20)
	a = m.M
	b = m.StepsLeft
	bh = eg
aE:
	if bh != 0 {
		r = bh
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh)+73)) = uint8(ei)
	c = 0
	goto a
W:
	I = 0
	m.StepsLeft = b - 1
	a8 = Fn2741(m, l0, l1, 1, I, I, I)
	a = m.M
	b = m.StepsLeft
	if a8 == I {
		c = I
		goto a
	}
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(a8)+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(d4) <= 19 {
		goto aF
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ba = (0-a9)&7 + a9
	bb = ba + 20
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if base.B2i32(uint32(d6) < uint32(bb))|base.B2i32(uint32(bb) < uint32(a9)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bb
	if ba != 0 {
		q = ba
		goto p
	}
o:
	m.StepsLeft = b - 1
	d7 = Fn2611(m, ag, 20)
	a = m.M
	b = m.StepsLeft
	bc = d7
aG:
	if bc != 0 {
		q = bc
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(d9)
	c = 0
	goto a
ab:
	H = 0
	m.StepsLeft = b - 1
	a3 = Fn2741(m, l0, l1, 1, H, H, H)
	a = m.M
	b = m.StepsLeft
	if a3 == H {
		c = H
		goto a
	}
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(a3)+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(dV) <= 19 {
		goto aH
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a5 = (0-a4)&7 + a4
	a6 = a5 + 20
	dX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(dX) < uint32(a6))|base.B2i32(uint32(a6) < uint32(a4)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a6
	if a5 != 0 {
		p = a5
		goto r
	}
q:
	m.StepsLeft = b - 1
	dY = Fn2611(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	a7 = dY
aI:
	if a7 != 0 {
		p = a7
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+73)) = uint8(d0)
	c = 0
	goto a
aa:
	G = 0
	m.StepsLeft = b - 1
	aY = Fn2741(m, l0, l1, 1, G, G, G)
	a = m.M
	b = m.StepsLeft
	if aY == G {
		c = G
		goto a
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(aY)+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dM = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(dM) <= 19 {
		goto aJ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a0 = (0-aZ)&7 + aZ
	a1 = a0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(dO) < uint32(a1))|base.B2i32(uint32(a1) < uint32(aZ)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a1
	if a0 != 0 {
		o = a0
		goto t
	}
s:
	m.StepsLeft = b - 1
	dP = Fn2611(m, ac, 20)
	a = m.M
	b = m.StepsLeft
	a2 = dP
aK:
	if a2 != 0 {
		o = a2
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ)+73)) = uint8(dR)
	c = 0
	goto a
Z:
	F = 0
	m.StepsLeft = b - 1
	aT = Fn2741(m, l0, l1, 1, F, F, F)
	a = m.M
	b = m.StepsLeft
	if aT == F {
		c = F
		goto a
	}
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(aT)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(dD) <= 19 {
		goto aL
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aV = (0-aU)&7 + aU
	aW = aV + 20
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(dF) < uint32(aW))|base.B2i32(uint32(aW) < uint32(aU)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	if aV != 0 {
		n = aV
		goto v
	}
u:
	m.StepsLeft = b - 1
	dG = Fn2611(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	aX = dG
aM:
	if aX != 0 {
		n = aX
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+73)) = uint8(dI)
	c = 0
	goto a
v:
	dJ = 1118
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	dL = dK & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = gG<<32 | C
	c = n
	goto a
aL:
	m.StepsLeft = b - 1
	dE = Fn2612(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	aX = dE
	goto aM
t:
	dS = 1119
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dS)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dU = dT & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = gH<<32 | C
	c = o
	goto a
aJ:
	m.StepsLeft = b - 1
	dN = Fn2612(m, ac, 20)
	a = m.M
	b = m.StepsLeft
	a2 = dN
	goto aK
r:
	d1 = 1120
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	d3 = d2 & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = gI<<32 | C
	c = p
	goto a
aH:
	m.StepsLeft = b - 1
	dW = Fn2612(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	a7 = dW
	goto aI
p:
	ea = 1007
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	ec = eb & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gJ<<32 | C
	c = q
	goto a
aF:
	m.StepsLeft = b - 1
	d5 = Fn2612(m, ag, 20)
	a = m.M
	b = m.StepsLeft
	bc = d5
	goto aG
n:
	ej = 1008
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ej)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	el = ek & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = gK<<32 | C
	c = r
	goto a
aD:
	m.StepsLeft = b - 1
	ee = Fn2612(m, ai, 20)
	a = m.M
	b = m.StepsLeft
	bh = ee
	goto aE
l:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	eu = et & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(eu)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = gL<<32 | C
	if em == 1030 {
		goto aN
	}
	ca = 1117
aO:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ca)
	c = s
	goto a
aB:
	m.StepsLeft = b - 1
	eo = Fn2612(m, al, 20)
	a = m.M
	b = m.StepsLeft
	bl = eo
	goto aC
aN:
	ca = 1116
	goto aO
aw:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cb - cc
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = (ev + cc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ce)
	cg = ce
	goto ax
ay:
	if ch == 15 {
		goto aP
	}
	if uint32((bn-1014)&65535) < 4 {
		goto b
	}
	if bn == 1028 {
		goto aQ
	}
	cl = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, bm, 165, cl)
	a = m.M
	b = m.StepsLeft
	ao = cl
	goto d
aP:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ci == 536871040 {
		goto aR
	}
	if ci != 536870925 {
		goto b
	}
	cj = 8432773
aS:
	*(*int32)(unsafe.Add(a, uint32(an))) = cj
	m.StepsLeft = b - 1
	eA = Fn2688(m, l0, bm, 171, an)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto b
	}
	ao = 0
	goto d
aR:
	cj = 8482065
	goto aS
aQ:
	ck = 0
	m.StepsLeft = b - 1
	eB = Fn2688(m, l0, bm, 165, ck)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		goto b
	}
	ao = ck
	goto d
j:
	if eF == 6 {
		goto aT
	}
	cn = 1011
aU:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eN = eM & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = gN<<32 | C
	c = t
	goto a
az:
	m.StepsLeft = b - 1
	eH = Fn2612(m, ap, 20)
	a = m.M
	b = m.StepsLeft
	br = eH
	goto aA
aT:
	cn = 1009
	goto aU
av:
	co = l0 + b9<<5
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+624)))
	if uint32((cp-17)&255) <= 1 {
		goto aV
	}
	cu = (cp - 25) & 255
	if uint32(cu) <= 81 {
		goto aW
	}
	bx = 0
aX:
	e9 = m.G0
	g = e9 - 32
	m.G0 = g
	cv = l0 + 628
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gR = *(*int64)(unsafe.Add(a, uint32(cv+fa<<5)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fb = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if uint32(fb) <= 23 {
		goto aY
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bz = (0-by)&7 + by
	bA = bz + 24
	fd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if base.B2i32(uint32(fd) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bA
	if bz != 0 {
		k = bz
		goto x
	}
w:
	m.StepsLeft = b - 1
	fe = Fn2611(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bB = fe
aZ:
	if bB != 0 {
		k = bB
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(ff)+73)) = uint8(fg)
	bC = 0
y:
	m.G0 = g + 32
	c = bC
	goto a
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(co+624)+16))
	eO = m.G0
	f = eO - 32
	m.G0 = f
	cr = l0 + 628
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gO = *(*int64)(unsafe.Add(a, uint32(cr+eP<<5)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(eQ) <= 23 {
		goto a0
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bt = (0-bs)&7 + bs
	bu = bt + 24
	eS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(eS) < uint32(bu))|base.B2i32(uint32(bu) < uint32(bs)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bu
	if bt != 0 {
		j = bt
		goto A
	}
z:
	m.StepsLeft = b - 1
	eT = Fn2611(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bv = eT
a1:
	if bv != 0 {
		j = bv
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+73)) = uint8(eV)
	bw = 0
B:
	m.G0 = f + 32
	c = bw
	goto a
A:
	eW = 1032
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eW)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = gO
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	eY = eX & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gP = *(*int64)(unsafe.Add(a, uint32(cr+eZ<<5)))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gP
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(cs)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if e0 != cs {
		goto a2
	}
a3:
	bw = j
	goto B
a0:
	m.StepsLeft = b - 1
	eR = Fn2612(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bv = eR
	goto a1
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(ct)+160))
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e6
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = gQ
	m.StepsLeft = b - 1
	e7 = Fn3150(m, e2, e1, cq, 1, e3, e5, f)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		bw = O
		goto B
	}
	goto a3
aW:
	e8 = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[18])))
	bx = e8
	goto aX
x:
	fh = 1032
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(fh)
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gR
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	fj = fi & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gS = *(*int64)(unsafe.Add(a, uint32(cv+fk<<5)))
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gS
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(cw)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if fl != cw {
		goto a4
	}
a5:
	bC = k
	goto y
aY:
	m.StepsLeft = b - 1
	fc = Fn2612(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bB = fc
	goto aZ
a4:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(cx)+160))
	fp = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fr
	gT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = gT
	m.StepsLeft = b - 1
	fs = Fn3150(m, fn, fm, bx, 1, fo, fq, g)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		bC = P
		goto y
	}
	goto a5
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cB = fu
	goto ar
as:
	bD = 0
	fy = m.G0
	u = fy - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cC
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(bD)
	m.StepsLeft = b - 1
	fz = Fn2739(m, l0, u+4, 207, u+12)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if 3 <= uint32(fA) {
		goto a6
	}
	m.G0 = u + 16
	if fz == 0 {
		c = bD
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = fC | 4096
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	av = fD
	goto at
a6:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cF = R
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if cH == 1019 {
		cF = cG
		goto a7
	}
	if cH&65531 != 1017 {
		goto h
	}
	goto g
am:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	m.StepsLeft = b - 1
	fM = m.T0[fL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+26)))
	if fN != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cM = *(*int32)(unsafe.Add(a, uint32(fO)+8))
		fP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
		cN = 16384
		*(*int32)(unsafe.Add(a, uint32(cM)+4)) = fP | cN
		fQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		fR = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
		cO = *(*int32)(unsafe.Add(a, uint32(fR)+4))
		cP = cO & 6
		cQ = cO & cN
		goto an
	}
	cL = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cL, 1)
	a = m.M
	b = m.StepsLeft
	c = cL
	goto a
ao:
	cR = cQ
	goto ap
al:
	cT = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 145, cT, 1)
	a = m.M
	b = m.StepsLeft
	c = cT
	goto a
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aI)
	if uint32((aI-8)&255) < 254 {
		goto a8
	}
	db = 0
	gh = m.G0
	bV = gh - 16
	m.G0 = bV
	l = x - 948
	dc = *(*int32)(unsafe.Add(a, uint32(l)+756))
	if dc != 0 {
		goto a9
	}
	df = bV + 15
	m.StepsLeft = b - 1
	gj = Fn3324(m, x, df, db)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		goto D
	}
	dg = df
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if gk == aI&255 {
		goto D
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l)+756))
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l)+756)) = gl + dh
	gm = *(*int32)(unsafe.Add(a, uint32(l)+752))
	*(*int32)(unsafe.Add(a, uint32(l)+752)) = (gm - dh) & 3
D:
	m.G0 = bV + 16
	gn = m.G0
	aJ = gn - 16
	m.G0 = aJ
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	di = bW - 1015
	if di != 0 {
		goto bb
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(dn)+33)))
	gt = gs & 65023
	*(*uint16)(unsafe.Add(a, uint32(dn)+33)) = uint16(gt)
c:
	aK = 1
e:
	m.G0 = aJ + 16
	if aK == 0 {
		c = db
		goto a
	}
	do = l0 + 920
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if gu == 6 {
		goto bc
	}
	dp = 1012
bd:
	gU = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(do)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(gv) <= 19 {
		goto be
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bY = (0-bX)&7 + bX
	bZ = bY + 20
	gx = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(gx) < uint32(bZ))|base.B2i32(uint32(bZ) < uint32(bX)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bZ
	if bY != 0 {
		w = bY
		goto F
	}
E:
	m.StepsLeft = b - 1
	gy = Fn2611(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	b0 = gy
bf:
	if b0 != 0 {
		w = b0
		goto F
	}
	gz = *(*int32)(unsafe.Add(a, uint32(do)))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz)+73)) = uint8(gA)
	dq = 0
bg:
	c = dq
	goto a
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	ax = fW - fX
	cX = ax + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bH) <= uint32(cX) {
		goto ae
	}
	if uint32(bH) <= uint32(ax) {
		goto af
	}
	bI = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fY = *(*int32)(unsafe.Add(a, uint32(cY+ax<<2)))
	if uint32(bI) < uint32(fY) {
		goto bh
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cY+cX<<2)))
	if !(uint32(fZ) <= uint32(bI)) {
		f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+(bG+1)&3<<5))))
		aI = f0
		goto C
	}
bh:
	cZ = (bG + 1) & 3
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+cZ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(f1)
	v = bI
	bK = cZ
	c0 = cW
	goto ai
G:
	c5 = aw + bK<<5
	A = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+532))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(B) < uint32(i) {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn10874(m, aB, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn10874(m, ay, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn10874(m, V, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn10874(m, U, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(T+z<<2)))
	if uint32(f6) <= uint32(v) {
		goto bn
	}
	az = 0
bo:
	c1 = h - 2
	if uint32(c1) <= uint32(az) {
		goto bp
	}
	aA = az
	bL = c1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 1
	c3 = int32(uint32(bL-aA)>>(uint(c2)%32)) + aA
	aB = c3 + c2
	if uint32(h) <= uint32(aB) {
		goto bj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T+aB<<2)))
	ga = base.B2i32(uint32(v) < uint32(bM))
	if uint32(v) < uint32(bM) {
		goto br
	}
	bN = bL
bs:
	if uint32(v) < uint32(bM) {
		goto bt
	}
	aC = aB
bu:
	if uint32(aC) < uint32(bN) {
		aA = aC
		bL = bN
		goto bq
	}
	bO = aC
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bO
	bP = bO
H:
	c4 = bP
	goto G
bn:
	U = z + 1
	if uint32(h) <= uint32(U) {
		goto bm
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if uint32(v) < uint32(f7) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = U
	V = z + 2
	if uint32(h) <= uint32(V) {
		goto bl
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(T+V<<2)))
	if uint32(v) < uint32(f8) {
		bP = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = V
	ay = z + 3
	if uint32(h) <= uint32(ay) {
		goto bk
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(T+ay<<2)))
	if uint32(v) < uint32(f9) {
		bP = V
		goto H
	}
	az = ay
	goto bo
bw:
	c4 = z
	goto G
bp:
	bO = az
	goto bv
br:
	bN = c3
	goto bs
bt:
	aC = aA
	goto bu
I:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if c4 != c9 {
		goto bx
	}
	da = gg
by:
	aI = da
	goto C
bz:
	m.StepsLeft = b - 1
	Fn10874(m, aG, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	Fn10874(m, aD, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, Y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	Fn10874(m, X, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(W+B<<2)))
	if uint32(gb) <= uint32(A) {
		goto bD
	}
	aE = 0
bE:
	c6 = i - 2
	if uint32(c6) <= uint32(aE) {
		goto bF
	}
	aF = aE
	bQ = c6
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 1
	c8 = int32(uint32(bQ-aF)>>(uint(c7)%32)) + aF
	aG = c8 + c7
	if uint32(i) <= uint32(aG) {
		goto bz
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W+aG<<2)))
	gf = base.B2i32(uint32(A) < uint32(bR))
	if uint32(A) < uint32(bR) {
		goto bH
	}
	bS = bQ
bI:
	if uint32(A) < uint32(bR) {
		goto bJ
	}
	aH = aG
bK:
	if uint32(aH) < uint32(bS) {
		aF = aH
		bQ = bS
		goto bG
	}
	bT = aH
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bT
	bU = bT
J:
	c9 = bU
	goto I
bD:
	X = B + 1
	if uint32(i) <= uint32(X) {
		goto bC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(W+X<<2)))
	if uint32(A) < uint32(gc) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = X
	Y = B + 2
	if uint32(i) <= uint32(Y) {
		goto bB
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W+Y<<2)))
	if uint32(A) < uint32(gd) {
		bU = X
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = Y
	aD = B + 3
	if uint32(i) <= uint32(aD) {
		goto bA
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W+aD<<2)))
	if uint32(A) < uint32(ge) {
		bU = Y
		goto J
	}
	aE = aD
	goto bE
bM:
	c9 = B
	goto I
bF:
	bT = aE
	goto bL
bH:
	bS = c8
	goto bI
bJ:
	aH = aF
	goto bK
bx:
	da = 1
	goto by
a8:
	c = D
	goto a
a9:
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(l)+756)) = dc - dd
	gi = *(*int32)(unsafe.Add(a, uint32(l)+752))
	de = (gi + dd) & 3
	*(*int32)(unsafe.Add(a, uint32(l)+752)) = de
	dg = l + de<<5 + 624
	goto ba
bb:
	if di == 15 {
		goto bN
	}
	if uint32((bW-1014)&65535) < 4 {
		goto c
	}
	if bW == 1028 {
		goto bO
	}
	dm = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, y, 165, dm)
	a = m.M
	b = m.StepsLeft
	aK = dm
	goto e
bN:
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dj == 536871040 {
		goto bP
	}
	if dj != 536870925 {
		goto c
	}
	dk = 8432773
bQ:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dk
	m.StepsLeft = b - 1
	gp = Fn2688(m, l0, y, 171, aJ)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto c
	}
	aK = 0
	goto e
bP:
	dk = 8482065
	goto bQ
bO:
	dl = 0
	m.StepsLeft = b - 1
	gq = Fn2688(m, l0, y, 165, dl)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto c
	}
	aK = dl
	goto e
bc:
	dp = 1010
	goto bd
F:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	gC = gB & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = base.I64_extend_i32_u(y) | gU<<32
	dq = w
	goto bg
be:
	m.StepsLeft = b - 1
	gw = Fn2612(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	b0 = gw
	goto bf
N:
	gF = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	*(*int32)(unsafe.Add(a, uint32(b1)+104)) = gF - 1
	goto O
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jN, c, aa, cC, ev, jO, jP, jQ, jR, jS, ew, ex, jT, jU, jV, ey int32
	var jW, g, cD, cE, jX, r, jY, jZ, j0, j1, aA, ez, eA, eB, j2, cF int32
	var j3, eC, eD, j4, j5, j6, j7, eE, j8, j9, eF, ka, kb, kc, kd, an int32
	var eG, ke, kf, kg, kh, ki, kj, eH, kk, kl, eI, km, kn, ko, eJ, eK int32
	var eL, aq, ae, cG, eM, kp, kq, kr, ks, kt, eN, ku, kv, kw, cH, kx int32
	var af, cI, eO, ky, kz, kA, kB, kC, eP, kD, kE, kF, cJ, kG, T, cK int32
	var eQ, kH, kI, kJ, kK, kL, eR, kM, eS, kN, kO, kP, cL, kQ, kR, h int32
	var kS, eT, ah, eU, kT, kU, kV, kW, kX, eV, kY, kZ, k0, k1, cM, eW int32
	var eX, k2, eY, k3, k4, eZ, k5, k6, cN, k7, cO, e, cP, aB, e0, aC int32
	var e1, k8, k9, la, lb, lc, ld, e2, le, lf, e3, lg, lh, aD, li, aE int32
	var lj, lk, ll, lm, e4, cQ, ln, lo, U, cR, e5, lp, lq, lr, ls, lt int32
	var e6, lu, e7, lv, lw, lx, cS, ly, lz, lA, cT, e8, s, lB, aF, e9 int32
	var lC, lD, lE, lF, lG, fa, lH, lI, lJ, lK, fb, lL, lM, fc, lN, lO int32
	var cU, lP, cV, ab, lQ, lR, fd, aG, fe, lS, lT, lU, ff, lV, lW, lX int32
	var cW, lY, lZ, fg, fh, l2, l3, cX, t, l4, aH, fi, l5, l6, l7, l8 int32
	var l9, fj, ma, mb, mc, md, fk, me, mf, fl, mg, mh, cY, mi, cZ, u int32
	var mj, aI, fm, mk, ml, mm, mn, mo, fn, mp, mq, mr, ms, fo, mt, mu int32
	var fp, mv, mw, c0, mx, c1, v, my, aJ, fq, mz, mA, mB, mC, mD, fr int32
	var mE, mF, mG, mH, fs, mI, mJ, ft, mK, mL, c2, mM, c3, fu, mN, mO int32
	var c4, mP, mQ, fv, aK, mR, mS, mT, mU, mV, mW, fw, fx, mX, mY, ar int32
	var mZ, fy, m0, m1, m2, m3, m4, m5, aL, w, fz, aM, fA, m6, m7, m8 int32
	var m9, na, fB, nb, nc, nd, ne, fC, nf, ng, fD, nh, ni, c5, nj, c6 int32
	var nk, nl, nm, nn, no, np, x, nq, aN, fE, nr, ns, nt, nu, nv, fF int32
	var nw, nx, ny, nz, fG, nA, nB, fH, nC, nD, c7, nE, c8, nF, nG, nH int32
	var ai, nI, nJ, fI, aO, nK, nL, nM, nN, nO, nP, aP, fJ, nQ, aQ, fK int32
	var fL, nR, aR, fM, fN, c9, aS, fO, fP, aT, fQ, da, aU, fR, fS, nS int32
	var aV, fT, fU, db, aW, fV, fW, aX, nT, fX, aY, nU, nV, nW, nX, nY int32
	var fY, dc, nZ, n0, V, dd, fZ, n1, n2, n3, n4, n5, f0, n6, f1, n7 int32
	var n8, n9, de, oa, ob, oc, df, f2, ag, y, od, aZ, f3, oe, of, og int32
	var oh, oi, f4, oj, ok, ol, om, f5, on, oo, f6, op, oq, dg, or, dh int32
	var f7, os, o, ot, di, ou, ov, f8, a0, ow, ox, oy, oz, oA, oB, f9 int32
	var ga, oC, oD, as, oE, gb, oF, oG, oH, oI, oJ, oK, a1, z, oL, a2 int32
	var gc, oM, oN, oO, oP, oQ, gd, oR, oS, oT, oU, ge, oV, oW, gf, oX int32
	var oY, dj, oZ, dk, o0, A, o1, o2, at, o3, p, o4, o5, o6, gg, o7 int32
	var dl, ao, gh, o8, o9, pa, dm, gi, gj, dn, gk, gl, gm, gn, gp, pb int32
	var gq, pc, ac, a3, gr, pd, pe, pf, pg, ph, gs, pi, pj, gt, pk, a4 int32
	var do, pl, pm, W, dp, gu, pn, po, pp, pq, pr, gv, ps, gw, pt, pu int32
	var pv, dq, pw, px, py, dr, gx, gy, ds, pz, pA, X, dt, gz, pB, pC int32
	var pD, pE, pF, gA, pG, gB, pH, pI, pJ, du, pK, pL, pM, dv, gC, B int32
	var pN, dw, a5, gD, pO, pP, pQ, pR, pS, gE, pT, pU, pV, pW, dx, gF int32
	var pX, pY, gG, pZ, p0, dy, p1, dz, p2, gH, dA, p3, p4, Y, dB, gI int32
	var p5, p6, p7, p8, p9, gJ, qa, gK, qb, qc, qd, dC, qe, qf, qg, dD int32
	var gL, gM, qh, i, qi, dE, qj, qk, gN, a6, ql, qm, qn, qo, qp, qq int32
	var gO, gP, qr, qs, au, qt, gQ, qu, qv, qw, qx, qy, qz, a7, qA, qB int32
	var C, qC, a8, gR, qD, qE, qF, qG, qH, gS, qI, qJ, qK, qL, gT, qM int32
	var qN, gU, qO, qP, dF, qQ, dG, D, qR, a9, gV, qS, qT, qU, qV, qW int32
	var gW, qX, qY, qZ, q0, gX, q1, q2, gY, q3, q4, dH, q5, dI, q6, q7 int32
	var q8, q9, ra, aj, rb, rc, gZ, ba, rd, re, rf, rg, rh, ri, bb, g0 int32
	var rj, bc, g1, g2, rk, bd, g3, g4, dJ, be, g5, g6, bf, g7, dK, bg int32
	var g8, g9, rl, bh, ha, hb, dL, bi, hc, hd, bj, rm, he, bk, rn, ro int32
	var rp, rq, rr, dM, f, E, rs, bl, hf, rt, ru, rv, rw, rx, hg, ry int32
	var rz, rA, rB, hh, rC, rD, hi, rE, rF, dN, rG, dO, hj, hk, rH, rI int32
	var rJ, rK, rL, hl, rM, d, rN, dP, rO, rP, hm, bm, rQ, rR, rS, rT int32
	var rU, rV, hn, ho, rW, rX, av, rY, hp, rZ, r0, r1, r2, r3, r4, bn int32
	var F, r5, bo, hq, r6, r7, r8, r9, sa, hr, sb, sc, sd, se, hs, sf int32
	var sg, ht, sh, si, dQ, sj, dR, sk, sl, G, sm, bp, hu, sn, so, sp int32
	var sq, sr, hv, ss, st, su, sv, hw, sw, sx, hx, sy, sz, dS, sA, dT int32
	var sB, sC, hy, sD, aw, sE, sF, hz, bq, sG, sH, sI, sJ, sK, sL, sM int32
	var sN, dU, br, sO, bs, hA, hB, sP, bt, hC, hD, dV, bu, hE, hF, sQ int32
	var hG, sR, hH, sS, sT, bv, sU, sV, sW, sX, bw, H, sY, bx, hI, sZ int32
	var s0, s1, s2, s3, hJ, s4, s5, s6, s7, hK, s8, s9, hL, ta, tb, dW int32
	var tc, dX, td, te, I, tf, by, hM, tg, th, ti, tj, tk, hN, tl, tm int32
	var tn, to, hO, tp, tq, hP, tr, ts, dY, tt, dZ, tu, tv, tw, ak, tx int32
	var ty, hQ, bz, tz, tA, tB, tC, tD, tE, bA, hR, tF, bB, hS, hT, tG int32
	var bC, hU, hV, d0, bD, hW, hX, bE, hY, d1, bF, hZ, h0, tH, bG, h1 int32
	var h2, d2, bH, h3, h4, bI, tI, l, h5, tJ, ax, tK, tL, h6, bJ, tM int32
	var tN, tO, tP, tQ, tR, tS, tT, d3, bK, tU, bL, h7, h8, tV, bM, h9 int32
	var ia, d4, bN, ib, ic, tW, id, tX, ie, tY, tZ, bO, t0, t1, t2, t3 int32
	var bP, J, t4, bQ, ig, t5, t6, t7, t8, t9, ih, ua, ub, uc, ud, ii int32
	var ue, uf, ij, ug, uh, d5, ui, d6, uj, uk, ul, K, um, bR, ik, un int32
	var uo, up, uq, ur, il, us, ut, uu, uv, im, uw, ux, in, uy, uz, d7 int32
	var uA, d8, L, uB, bS, io, uC, uD, uE, uF, uG, ip, uH, uI, uJ, uK int32
	var iq, uL, uM, ir, uN, uO, d9, uP, ea, uQ, uR, ad, uS, al, uT, uU int32
	var is, bT, uV, uW, uX, uY, uZ, u0, bU, it, u1, bV, iu, iv, u2, bW int32
	var iw, ix, eb, bX, iy, iz, bY, iA, ec, bZ, iB, iC, u3, b0, iD, iE int32
	var ed, b1, iF, iG, b2, N, u4, b3, iH, u5, u6, u7, u8, u9, iI, va int32
	var vb, vc, vd, iJ, ve, vf, iK, vg, vh, ee, vi, ef, n, vj, ay, vk int32
	var iL, b4, vl, vm, vn, vo, vp, vq, vr, b5, iM, vs, b6, iN, iO, vt int32
	var b7, iP, iQ, eg, b8, iR, iS, vu, iT, vv, vw, iU, vx, iV, b9, vy int32
	var vz, vA, vB, vC, vD, vE, vF, ca, vG, vH, vI, vJ, vK, vL, vM, O int32
	var vN, cb, iW, vO, vP, vQ, vR, vS, iX, vT, vU, vV, vW, iY, vX, vY int32
	var iZ, vZ, v0, eh, v1, ei, P, v2, cc, i0, v3, v4, v5, v6, v7, i1 int32
	var v8, v9, wa, wb, i2, wc, wd, i3, we, wf, ej, wg, ek, i4, wh, j int32
	var wi, el, wj, wk, i5, cd, wl, wm, wn, wo, wp, wq, i6, i7, wr, ws int32
	var az, wt, i8, wu, wv, ww, wx, wy, wz, ce, Q, i9, cf, ja, wA, wB int32
	var wC, wD, wE, jb, wF, wG, wH, wI, jc, wJ, wK, jd, wL, wM, em, wN int32
	var en, wO, wP, R, wQ, cg, je, wR, wS, wT, wU, wV, jf, wW, wX, wY int32
	var wZ, jg, w0, w1, jh, w2, w3, eo, w4, ep, w5, am, w6, w7, ji, ch int32
	var w8, w9, xa, xb, xc, xd, ci, jj, xe, cj, jk, jl, xf, ck, jm, jn int32
	var eq, cl, jo, jp, cm, jq, er, cn, jr, js, xg, co, jt, ju, es, cp int32
	var jv, jw, cq, xh, jx, cr, xi, xj, xk, xl, xm, jy, S, xn, cs, jz int32
	var xo, xp, xq, xr, xs, jA, xt, xu, xv, xw, jB, xx, xy, jC, xz, xA int32
	var et, xB, eu, xC, jD, ct, xD, xE, xF, xG, xH, k, xI, jE, cu, xJ int32
	var xK, xL, xM, xN, xO, jF, cv, xP, xQ, xR, xS, xT, Z, jG, ap, jH int32
	var xU, xV, cw, xW, jI, cx, xX, xY, xZ, x0, x1, x2, jJ, cy, x3, x4 int32
	var x5, x6, x7, q, x8, jK, cz, x9, ya, yb, yc, yd, ye, jL, cA, yf int32
	var yg, yh, yi, yj, yk, yl, cB int32
	var jM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k2, lH, ma, mp, mE, nb, nw, oj, oR, pT, qI, qX, ry, sb, ss, s4
	_, _, _, _, _, _, _, _, _, _ = tl, ua, us, uH, va, vT, v8, wF, wW, xt
	jN = m.G0
	c = jN - 256
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ev = cC + 1
	if ev < 0 {
		goto aG
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if cC == jQ {
		goto aH
	}
	ew = ev
aI:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ew
	ex = 1
	jT = *(*int32)(unsafe.Add(a, uint32(aa)+300))
	*(*int32)(unsafe.Add(a, uint32(aa)+300)) = jT + ex
	jU = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jV = 43
	*(*uint8)(unsafe.Add(a, uint32(jU+cC))) = uint8(jV)
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+184))
	jW = *(*int32)(unsafe.Add(a, uint32(aa)+180))
	if uint32(jW) < uint32(ey) {
		goto aJ
	}
aK:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+416))
	cE = c + 176
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = cE
	jX = *(*int32)(unsafe.Add(a, uint32(g)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+424)) = c + 204
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(r)
	jY = 13
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(jY)
	jM = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = jM
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = g + 416
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = g + 424
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = jZ
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = jX
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = g
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = jM
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = -1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = j1
	if cD == r {
		cF = ex
		goto E
	}
	aA = cD
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if int32(1)<<(uint(ez)%32)&212480 != 0 {
		goto aM
	}
	eA = 0
aN:
	if eA != 0 {
		goto aO
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if eB != 0 {
		aA = eB
		goto aL
	}
	cF = 1
E:
	j3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(j3)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cF
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	eC = c + 128
	eD = g + 12
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j4 != 0 {
		goto F
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j5 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	j6 = Fn2959(m, eD, 1)
	a = m.M
	b = m.StepsLeft
	if j6 == 0 {
		goto aQ
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eE = j7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eE
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j9 = 234
	*(*uint8)(unsafe.Add(a, uint32(j8))) = uint8(j9)
	eF = *(*int32)(unsafe.Add(a, uint32(g)+184))
	ka = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(eF) <= uint32(ka) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = eF
F:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+4)))
	if kb == 0 {
		goto G
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.StepsLeft = b - 1
	kd = Fn2985(m, g, kc)
	a = m.M
	b = m.StepsLeft
	if kd != 0 {
		goto G
	}
	aq = 0
g:
	if aq == 0 {
		q = r
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	eM = cG + 1
	if eM < 0 {
		goto aS
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if cG == kr {
		goto aT
	}
	eN = eM
aU:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = eN
	ku = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	kv = 228
	*(*uint8)(unsafe.Add(a, uint32(ku+cG))) = uint8(kv)
	kw = *(*int32)(unsafe.Add(a, uint32(ae)+184))
	cH = kw + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+184)) = cH
	kx = *(*int32)(unsafe.Add(a, uint32(ae)+180))
	if uint32(kx) < uint32(cH) {
		goto aV
	}
aW:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(af)+20))
	eO = cI + 1
	if eO < 0 {
		goto aX
	}
	kA = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if cI == kA {
		goto aY
	}
	eP = eO
aZ:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = eP
	kD = *(*int32)(unsafe.Add(a, uint32(af)+16))
	kE = 5
	*(*uint8)(unsafe.Add(a, uint32(kD+cI))) = uint8(kE)
	kF = *(*int32)(unsafe.Add(a, uint32(af)+184))
	cJ = kF + 1
	*(*int32)(unsafe.Add(a, uint32(af)+184)) = cJ
	kG = *(*int32)(unsafe.Add(a, uint32(af)+180))
	if uint32(kG) < uint32(cJ) {
		goto a0
	}
a1:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(T)+20))
	eQ = cK + 1
	if eQ < 0 {
		goto a2
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if cK == kJ {
		goto a3
	}
	eR = eQ
a4:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = eR
	kM = *(*int32)(unsafe.Add(a, uint32(T)+300))
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(T)+300)) = kM + eS
	kN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	kO = 34
	*(*uint8)(unsafe.Add(a, uint32(kN+cK))) = uint8(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(T)+184))
	cL = kP - eS
	*(*int32)(unsafe.Add(a, uint32(T)+184)) = cL
	kQ = *(*int32)(unsafe.Add(a, uint32(T)+180))
	if uint32(kQ) < uint32(cL) {
		goto a5
	}
a6:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	if kR == 0 {
		goto a7
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+172))
	kS = 154
	eT = c + 200
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eU = ah + 5
	if eU < 0 {
		goto a8
	}
	kV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(kV-ah) <= 4 {
		goto a9
	}
	eV = eU
ba:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = eV
	kY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if kY&1 != 0 {
		goto bb
	}
bc:
	k0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*uint8)(unsafe.Add(a, uint32(k0+ah))) = uint8(kS)
	k1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cM != -1 {
		goto bd
	}
	eX = 0
be:
	*(*int32)(unsafe.Add(a, uint32(ah+k1)+1)) = eX
	*(*int32)(unsafe.Add(a, uint32(eT))) = ah
	k2 = 25498192
	eY = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= eY {
		eZ = eY
		goto bf
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(k3+ah)+1)))
	eZ = k4 + 2
bf:
	k5 = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	k6 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	cN = k5 + (k6 - eZ)
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = cN
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(k7) < uint32(cN) {
		goto bg
	}
bh:
	cO = 1
H:
	if cO == 0 {
		q = r
		goto b
	}
	e = c + 128
	cP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if aB == -1 {
		goto I
	}
	e0 = aB + 5
	if e0 < aB {
		goto bi
	}
	if cP != e0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	aD = 1
t:
	if aD == 0 {
		q = r
		goto b
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if li != 0 {
		goto bj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	lj = *(*int32)(unsafe.Add(a, uint32(aE)+424))
	*(*int32)(unsafe.Add(a, uint32(aE)+424)) = c + 236
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = aE + 424
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ll
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(e4)
	if lm == e4 {
		goto bk
	}
bl:
	dc = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n0 = Fn3006(m, nZ, 1, 2)
	a = m.M
	b = m.StepsLeft
	if n0 == dc {
		df = dc
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fZ = dd + 1
	if fZ < 0 {
		goto bm
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if dd == n3 {
		goto bn
	}
	f0 = fZ
bo:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = f0
	n6 = *(*int32)(unsafe.Add(a, uint32(V)+300))
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(V)+300)) = n6 + f1
	n7 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	n8 = 77
	*(*uint8)(unsafe.Add(a, uint32(n7+dd))) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(V)+184))
	de = n9 - f1
	*(*int32)(unsafe.Add(a, uint32(V)+184)) = de
	oa = *(*int32)(unsafe.Add(a, uint32(V)+180))
	if uint32(oa) < uint32(de) {
		goto bp
	}
bq:
	ob = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	oc = Fn3011(m, ob, 76, 536871185)
	a = m.M
	b = m.StepsLeft
	df = oc
J:
	f2 = df
br:
	if f2 == 0 {
		goto d
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	od = 52
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	f3 = aZ + 1
	if f3 < ag {
		goto bs
	}
	og = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aZ == og {
		goto bt
	}
	f4 = f3
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = f4
	oj = 25497376
	ok = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ok&1 != 0 {
		goto bv
	}
bw:
	om = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*uint8)(unsafe.Add(a, uint32(om+aZ))) = uint8(od)
	f5 = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	if 0 <= f5 {
		f6 = f5
		goto bx
	}
	on = *(*int32)(unsafe.Add(a, uint32(y)+16))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(on+aZ)+1)))
	f6 = oo + 2
bx:
	op = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	oq = *(*int32)(unsafe.Add(a, uint32(y)+184))
	dg = op + (oq - f6)
	*(*int32)(unsafe.Add(a, uint32(y)+184)) = dg
	or = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if uint32(or) < uint32(dg) {
		goto by
	}
bz:
	dh = 1
K:
	if dh == 0 {
		q = ag
		goto b
	}
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(f7)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	os = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = os
	o = c + 128
	ot = m.G0
	di = ot - 16
	m.G0 = di
	ou = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ou != 0 {
		goto L
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if ov == 0 {
		goto L
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if f8 != 0 {
		goto bA
	}
bB:
	oz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	oA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oA
	oB = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(oB)
L:
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	oC = Fn2990(m, ga, 155, c+132)
	a = m.M
	b = m.StepsLeft
	if oC == 0 {
		a1 = f9
		goto u
	}
	m.StepsLeft = b - 1
	oD = Fn2991(m, ga, di+12)
	a = m.M
	b = m.StepsLeft
	if oD == 0 {
		a1 = f9
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	oE = *(*int32)(unsafe.Add(a, uint32(as)+184))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = oE
	gb = 1
	oF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if oF != 0 {
		a1 = gb
		goto u
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if oG != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = as + 424
	oH = *(*int32)(unsafe.Add(a, uint32(as)+424))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = oH
	*(*int32)(unsafe.Add(a, uint32(as)+424)) = c + 148
	oI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+80))
	oK = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(oK)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = oJ
	a1 = gb
u:
	m.G0 = di + 16
	if a1 == 0 {
		cw = ag
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	oL = 226
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gc = a2 + 1
	if gc < 0 {
		goto bD
	}
	oO = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if a2 == oO {
		goto bE
	}
	gd = gc
bF:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = gd
	oR = 25498768
	oS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if oS&1 != 0 {
		goto bG
	}
bH:
	oU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*uint8)(unsafe.Add(a, uint32(oU+a2))) = uint8(oL)
	ge = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= ge {
		gf = ge
		goto bI
	}
	oV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(oV+a2)+1)))
	gf = oW + 2
bI:
	oX = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	oY = *(*int32)(unsafe.Add(a, uint32(z)+184))
	dj = oX + (oY - gf)
	*(*int32)(unsafe.Add(a, uint32(z)+184)) = dj
	oZ = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(oZ) < uint32(dj) {
		goto bJ
	}
bK:
	dk = 1
M:
	if dk == 0 {
		cw = ag
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4294967296
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o0
	A = c + 92
	o1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if o1&-3 == 0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	gk = *(*int32)(unsafe.Add(a, uint32(dn)+184))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gl == 0 {
		ac = dn
		goto N
	}
	gm = dn
	gn = gl
	gp = gk
bM:
	pb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = 1
	if uint32(gq) < uint32(pb-gq) {
		ac = gm
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(gn)+16)) = base.I64_extend_i32_u(gp) | 4294967296
	pc = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = pc
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a3
	gr = a3 + 1
	if gr < 0 {
		goto bN
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if a3 == pf {
		goto bO
	}
	gs = gr
bP:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = gs
	pi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pj = 172
	*(*uint8)(unsafe.Add(a, uint32(pi+a3))) = uint8(pj)
	gt = *(*int32)(unsafe.Add(a, uint32(ac)+184))
	pk = *(*int32)(unsafe.Add(a, uint32(ac)+180))
	if uint32(pk) < uint32(gt) {
		goto bQ
	}
bR:
	a4 = 1
w:
	if a4 == 0 {
		Z = ag
		goto c
	}
	do = 0
	pl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pm = Fn3006(m, pl, 1, 2)
	a = m.M
	b = m.StepsLeft
	if pm == do {
		dr = do
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+20))
	gu = dp + 1
	if gu < 0 {
		goto bS
	}
	pp = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if dp == pp {
		goto bT
	}
	gv = gu
bU:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = gv
	ps = *(*int32)(unsafe.Add(a, uint32(W)+300))
	gw = 1
	*(*int32)(unsafe.Add(a, uint32(W)+300)) = ps + gw
	pt = *(*int32)(unsafe.Add(a, uint32(W)+16))
	pu = 77
	*(*uint8)(unsafe.Add(a, uint32(pt+dp))) = uint8(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(W)+184))
	dq = pv - gw
	*(*int32)(unsafe.Add(a, uint32(W)+184)) = dq
	pw = *(*int32)(unsafe.Add(a, uint32(W)+180))
	if uint32(pw) < uint32(dq) {
		goto bV
	}
bW:
	px = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	py = Fn3011(m, px, 76, 536871185)
	a = m.M
	b = m.StepsLeft
	dr = py
O:
	gx = dr
bX:
	if gx == 0 {
		Z = ag
		goto c
	}
	gy = 2
	ds = 0
	pz = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pA = Fn3006(m, pz, gy, gy)
	a = m.M
	b = m.StepsLeft
	if pA == ds {
		dv = ds
		goto P
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gz = dt + 1
	if gz < 0 {
		goto bY
	}
	pD = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if dt == pD {
		goto bZ
	}
	gA = gz
b0:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = gA
	pG = *(*int32)(unsafe.Add(a, uint32(X)+300))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(X)+300)) = pG + gB
	pH = *(*int32)(unsafe.Add(a, uint32(X)+16))
	pI = 77
	*(*uint8)(unsafe.Add(a, uint32(pH+dt))) = uint8(pI)
	pJ = *(*int32)(unsafe.Add(a, uint32(X)+184))
	du = pJ - gB
	*(*int32)(unsafe.Add(a, uint32(X)+184)) = du
	pK = *(*int32)(unsafe.Add(a, uint32(X)+180))
	if uint32(pK) < uint32(du) {
		goto b1
	}
b2:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	pM = Fn3011(m, pL, 76, 536871406)
	a = m.M
	b = m.StepsLeft
	dv = pM
P:
	gC = dv
b3:
	if gC == 0 {
		Z = ag
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	pN = 117
	dw = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gD = a5 + 3
	if gD < dw {
		goto b4
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(pQ-a5) <= 2 {
		goto b5
	}
	gE = gD
b6:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = gE
	pT = 25497896
	pU = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if pU&1 != 0 {
		goto b7
	}
b8:
	pW = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dx = pW + a5
	*(*uint8)(unsafe.Add(a, uint32(dx)+2)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(dx)+1)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(pN)
	gF = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= gF {
		gG = gF
		goto b9
	}
	pX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(pX+a5)+1)))
	gG = pY + 2
b9:
	pZ = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	p0 = *(*int32)(unsafe.Add(a, uint32(B)+184))
	dy = pZ + (p0 - gG)
	*(*int32)(unsafe.Add(a, uint32(B)+184)) = dy
	p1 = *(*int32)(unsafe.Add(a, uint32(B)+180))
	if uint32(p1) < uint32(dy) {
		goto ca
	}
cb:
	dz = 1
Q:
	if dz == 0 {
		Z = ag
		goto c
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p2 == 1 {
		goto cc
	}
	f = ag
cd:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	rs = 226
	bl = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hf = bl + 1
	if hf < 0 {
		goto ce
	}
	rv = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bl == rv {
		goto cf
	}
	hg = hf
cg:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = hg
	ry = 25498768
	rz = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if rz&1 != 0 {
		goto ch
	}
ci:
	rB = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*uint8)(unsafe.Add(a, uint32(rB+bl))) = uint8(rs)
	hh = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= hh {
		hi = hh
		goto cj
	}
	rC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(rC+bl)+1)))
	hi = rD + 2
cj:
	rE = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	rF = *(*int32)(unsafe.Add(a, uint32(E)+184))
	dN = rE + (rF - hi)
	*(*int32)(unsafe.Add(a, uint32(E)+184)) = dN
	rG = *(*int32)(unsafe.Add(a, uint32(E)+180))
	if uint32(rG) < uint32(dN) {
		goto ck
	}
cl:
	dO = 1
R:
	if dO == 0 {
		Z = f
		goto c
	}
	hj = c + 92
	hk = 0
	m.StepsLeft = b - 1
	rH = Fn3368(m, hj, hk)
	a = m.M
	b = m.StepsLeft
	if rH == hk {
		Z = f
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	rJ = Fn11126(m, rI, 3, 232)
	a = m.M
	b = m.StepsLeft
	if rJ == 0 {
		Z = f
		goto c
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	rL = Fn11126(m, rK, 4, 232)
	a = m.M
	b = m.StepsLeft
	if rL == 0 {
		Z = f
		goto c
	}
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(hl)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -1
	rM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = rM
	d = c + 52
	rN = m.G0
	dP = rN - 16
	m.G0 = dP
	rO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rO != 0 {
		goto S
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if rP == 0 {
		goto S
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if hm != 0 {
		goto cm
	}
cn:
	rT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	rU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rU
	rV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(rV)
S:
	hn = 0
	ho = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	rW = Fn2990(m, ho, 154, c+56)
	a = m.M
	b = m.StepsLeft
	if rW == 0 {
		bn = hn
		goto x
	}
	m.StepsLeft = b - 1
	rX = Fn2991(m, ho, dP+12)
	a = m.M
	b = m.StepsLeft
	if rX == 0 {
		bn = hn
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	rY = *(*int32)(unsafe.Add(a, uint32(av)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rY
	hp = 1
	rZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rZ != 0 {
		bn = hp
		goto x
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if r0 != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av + 424
	r1 = *(*int32)(unsafe.Add(a, uint32(av)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r1
	*(*int32)(unsafe.Add(a, uint32(av)+424)) = c + 72
	r2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+80))
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(r4)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r3
	bn = hp
x:
	m.G0 = dP + 16
	if bn == 0 {
		k = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	r5 = 169
	bo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hq = bo + 1
	if hq < 0 {
		goto cp
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bo == r8 {
		goto cq
	}
	hr = hq
cr:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = hr
	sb = 25498312
	sc = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if sc&1 != 0 {
		goto cs
	}
ct:
	se = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*uint8)(unsafe.Add(a, uint32(se+bo))) = uint8(r5)
	hs = int32(*(*int8)(unsafe.Add(a, _consts[32])))
	if 0 <= hs {
		ht = hs
		goto cu
	}
	sf = *(*int32)(unsafe.Add(a, uint32(F)+16))
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(sf+bo)+1)))
	ht = sg + 2
cu:
	sh = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	si = *(*int32)(unsafe.Add(a, uint32(F)+184))
	dQ = sh + (si - ht)
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = dQ
	sj = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(sj) < uint32(dQ) {
		goto cv
	}
cw:
	dR = 1
T:
	if dR == 0 {
		k = f
		goto a
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	sl = Fn11126(m, sk, 2, 233)
	a = m.M
	b = m.StepsLeft
	if sl == 0 {
		k = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	sm = 3
	bp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hu = bp + 1
	if hu < 0 {
		goto cx
	}
	sp = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if bp == sp {
		goto cy
	}
	hv = hu
cz:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = hv
	ss = 25496984
	st = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if st&1 != 0 {
		goto cA
	}
cB:
	sv = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*uint8)(unsafe.Add(a, uint32(sv+bp))) = uint8(sm)
	hw = int32(*(*int8)(unsafe.Add(a, _consts[35])))
	if 0 <= hw {
		hx = hw
		goto cC
	}
	sw = *(*int32)(unsafe.Add(a, uint32(G)+16))
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(sw+bp)+1)))
	hx = sx + 2
cC:
	sy = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	sz = *(*int32)(unsafe.Add(a, uint32(G)+184))
	dS = sy + (sz - hx)
	*(*int32)(unsafe.Add(a, uint32(G)+184)) = dS
	sA = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if uint32(sA) < uint32(dS) {
		goto cD
	}
cE:
	dT = 1
U:
	if dT == 0 {
		k = f
		goto a
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	sC = Fn11126(m, sB, 3, 233)
	a = m.M
	b = m.StepsLeft
	if sC == 0 {
		k = f
		goto a
	}
	hy = 0
	sD = m.G0
	aw = sD - 16
	m.G0 = aw
	sE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if sE != 0 {
		goto V
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if sF == 0 {
		goto V
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if hz != 0 {
		goto cF
	}
cG:
	sJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sK
	sL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(sL)
V:
	sM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	sN = Fn2990(m, sM, 153, c+60)
	a = m.M
	b = m.StepsLeft
	if sN == 0 {
		bw = hy
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br != -1 {
		goto cH
	}
	hG = dU
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	sR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hG)+184)) = sR
	hH = 1
	sS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if sS != 0 {
		bw = hH
		goto y
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if sT != 0 {
		goto cJ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bv + 424
	sU = *(*int32)(unsafe.Add(a, uint32(bv)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = sU
	*(*int32)(unsafe.Add(a, uint32(bv)+424)) = c + 72
	sV = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+80))
	sX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(sX)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = sW
	bw = hH
y:
	m.G0 = aw + 16
	if bw == 0 {
		k = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	sY = 226
	bx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	hI = bx + 1
	if hI < 0 {
		goto cK
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bx == s1 {
		goto cL
	}
	hJ = hI
cM:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = hJ
	s4 = 25498768
	s5 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if s5&1 != 0 {
		goto cN
	}
cO:
	s7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*uint8)(unsafe.Add(a, uint32(s7+bx))) = uint8(sY)
	hK = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= hK {
		hL = hK
		goto cP
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(s8+bx)+1)))
	hL = s9 + 2
cP:
	ta = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	tb = *(*int32)(unsafe.Add(a, uint32(H)+184))
	dW = ta + (tb - hL)
	*(*int32)(unsafe.Add(a, uint32(H)+184)) = dW
	tc = *(*int32)(unsafe.Add(a, uint32(H)+180))
	if uint32(tc) < uint32(dW) {
		goto cQ
	}
cR:
	dX = 1
W:
	if dX == 0 {
		k = f
		goto a
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	te = Fn11126(m, td, 2, 233)
	a = m.M
	b = m.StepsLeft
	if te == 0 {
		k = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	tf = 3
	by = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hM = by + 1
	if hM < 0 {
		goto cS
	}
	ti = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if by == ti {
		goto cT
	}
	hN = hM
cU:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = hN
	tl = 25496984
	tm = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if tm&1 != 0 {
		goto cV
	}
cW:
	to = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*uint8)(unsafe.Add(a, uint32(to+by))) = uint8(tf)
	hO = int32(*(*int8)(unsafe.Add(a, _consts[35])))
	if 0 <= hO {
		hP = hO
		goto cX
	}
	tp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(tp+by)+1)))
	hP = tq + 2
cX:
	tr = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	ts = *(*int32)(unsafe.Add(a, uint32(I)+184))
	dY = tr + (ts - hP)
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = dY
	tt = *(*int32)(unsafe.Add(a, uint32(I)+180))
	if uint32(tt) < uint32(dY) {
		goto cY
	}
cZ:
	dZ = 1
X:
	if dZ == 0 {
		k = f
		goto a
	}
	tu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	tv = Fn11126(m, tu, 3, 233)
	a = m.M
	b = m.StepsLeft
	if tv == 0 {
		k = f
		goto a
	}
	tw = m.G0
	ak = tw - 16
	m.G0 = ak
	tx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if tx != 0 {
		goto Y
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if ty == 0 {
		goto Y
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if hQ != 0 {
		goto c0
	}
c1:
	tC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tD
	tE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(tE)
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA == -1 {
		goto Z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = -1
	m.StepsLeft = b - 1
	tF = Fn2991(m, hR, ak+8)
	a = m.M
	b = m.StepsLeft
	if tF == 0 {
		goto c2
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hS = bB - bA
	hT = 0
	if base.B2i32(hS < bB)^base.B2i32(hT < bA) == hT {
		goto c3
	}
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = c + 256
	m.StepsLeft = b
	return cB
aG:
	jO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jO)+74)) = uint8(jP)
	cB = 0
	goto i
aH:
	m.StepsLeft = b - 1
	jR = Fn11124(m, aa+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jR != 0 {
		jS = *(*int32)(unsafe.Add(a, uint32(aa)+20))
		ew = jS + 1
		goto aI
	}
	cB = 0
	goto i
aJ:
	*(*int32)(unsafe.Add(a, uint32(aa)+180)) = ey
	goto aK
aO:
	j2 = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	cF = j2 + 1
	goto E
aM:
	eA = base.B2i32(uint32(ez) <= 17)
	goto aN
b:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if x8 != 0 {
		goto c4
	}
c5:
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	if ye == 0 {
		cB = q
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if jL != 0 {
		goto c6
	}
c7:
	yi = *(*int32)(unsafe.Add(a, uint32(c)+204))
	yj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yj
	yk = *(*int32)(unsafe.Add(a, uint32(c)+176))
	yl = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(yk))) = yl
	cB = q
	goto i
aP:
	eE = 1
	goto aR
aQ:
	aq = 0
	goto g
G:
	an = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(cE)+44)) = an
	eG = an + 6
	if eG < 0 {
		goto c8
	}
	kg = *(*int32)(unsafe.Add(a, uint32(g)+300))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(kh-an) <= 5 {
		goto c9
	}
	eH = eG
da:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eH
	kk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kl = 152
	*(*uint8)(unsafe.Add(a, uint32(kk+an))) = uint8(kl)
	eI = *(*int32)(unsafe.Add(a, uint32(g)+184))
	km = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(km) < uint32(eI) {
		goto db
	}
dc:
	kn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(kn+an)+1)) = kg
	ko = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eJ = 255
	eK = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if uint32(eJ) <= uint32(eK) {
		goto dd
	}
	eL = eK
de:
	*(*uint8)(unsafe.Add(a, uint32(ko+an)+5)) = uint8(eL)
	aq = 1
	goto g
c8:
	ke = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kf = 1
	*(*uint8)(unsafe.Add(a, uint32(ke)+74)) = uint8(kf)
	aq = 0
	goto g
c9:
	m.StepsLeft = b - 1
	ki = Fn2959(m, eD, 6)
	a = m.M
	b = m.StepsLeft
	if ki != 0 {
		kj = *(*int32)(unsafe.Add(a, uint32(g)+20))
		eH = kj + 6
		goto da
	}
	aq = 0
	goto g
db:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = eI
	goto dc
dd:
	eL = eJ
	goto de
aS:
	kp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(kp)+74)) = uint8(kq)
	q = r
	goto b
aT:
	m.StepsLeft = b - 1
	ks = Fn11124(m, ae+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		q = r
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	eN = kt + 1
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(ae)+180)) = cH
	goto aW
aX:
	ky = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kz = 1
	*(*uint8)(unsafe.Add(a, uint32(ky)+74)) = uint8(kz)
	q = r
	goto b
aY:
	m.StepsLeft = b - 1
	kB = Fn11124(m, af+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kB == 0 {
		q = r
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, uint32(af)+20))
	eP = kC + 1
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = cJ
	goto a1
a2:
	kH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kI = 1
	*(*uint8)(unsafe.Add(a, uint32(kH)+74)) = uint8(kI)
	q = r
	goto b
a3:
	m.StepsLeft = b - 1
	kK = Fn11124(m, T+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kK == 0 {
		q = r
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(T)+20))
	eR = kL + 1
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(T)+180)) = cL
	goto a6
a8:
	kT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(kT)+74)) = uint8(kU)
	cO = 0
	goto H
a9:
	m.StepsLeft = b - 1
	kW = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		kX = *(*int32)(unsafe.Add(a, uint32(h)+20))
		eV = kX + 5
		goto ba
	}
	cO = 0
	goto H
bb:
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = kZ + 1
	goto bc
df:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	eW = cM - ah
	if base.B2i32(eW < cM) != base.B2i32(0 < ah) {
		goto df
	}
	eX = eW
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = cN
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = cP
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e1 = aC + 5
	if e1 < 0 {
		goto dg
	}
	la = *(*int32)(unsafe.Add(a, uint32(h)+300))
	lb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(lb-aC) <= 4 {
		goto dh
	}
	e2 = e1
di:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e2
	le = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lf = 151
	*(*uint8)(unsafe.Add(a, uint32(le+aC))) = uint8(lf)
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	lg = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(lg) < uint32(e3) {
		goto dj
	}
dk:
	lh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(lh+aC)+1)) = la
	aD = 1
	goto t
dg:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k9 = 1
	*(*uint8)(unsafe.Add(a, uint32(k8)+74)) = uint8(k9)
	aD = 0
	goto t
dh:
	m.StepsLeft = b - 1
	lc = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		ld = *(*int32)(unsafe.Add(a, uint32(h)+20))
		e2 = ld + 5
		goto di
	}
	aD = 0
	goto t
dj:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = e3
	goto dk
d:
	q = 0
	goto b
e:
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if x2 == 0 {
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if jJ != 0 {
		goto dl
	}
dm:
	x6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x7
	goto d
bk:
	cQ = 0
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	lo = Fn3006(m, ln, 1, 2)
	a = m.M
	b = m.StepsLeft
	if lo == cQ {
		cT = cQ
		goto aa
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(U)+20))
	e5 = cR + 1
	if e5 < 0 {
		goto dn
	}
	lr = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if cR == lr {
		goto do
	}
	e6 = e5
dp:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = e6
	lu = *(*int32)(unsafe.Add(a, uint32(U)+300))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(U)+300)) = lu + e7
	lv = *(*int32)(unsafe.Add(a, uint32(U)+16))
	lw = 77
	*(*uint8)(unsafe.Add(a, uint32(lv+cR))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(U)+184))
	cS = lx - e7
	*(*int32)(unsafe.Add(a, uint32(U)+184)) = cS
	ly = *(*int32)(unsafe.Add(a, uint32(U)+180))
	if uint32(ly) < uint32(cS) {
		goto dq
	}
dr:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	lA = Fn3011(m, lz, 76, 536871108)
	a = m.M
	b = m.StepsLeft
	cT = lA
aa:
	e8 = cT
ds:
	if e8 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	lB = 21
	aF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	e9 = aF + 1
	if e9 < 0 {
		goto dt
	}
	lE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aF == lE {
		goto du
	}
	fa = e9
dv:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fa
	lH = 25497128
	lI = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if lI&1 != 0 {
		goto dw
	}
dx:
	lK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*uint8)(unsafe.Add(a, uint32(lK+aF))) = uint8(lB)
	fb = int32(*(*int8)(unsafe.Add(a, _consts[38])))
	if 0 <= fb {
		fc = fb
		goto dy
	}
	lL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(lL+aF)+1)))
	fc = lM + 2
dy:
	lN = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	lO = *(*int32)(unsafe.Add(a, uint32(s)+184))
	cU = lN + (lO - fc)
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = cU
	lP = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if uint32(lP) < uint32(cU) {
		goto dz
	}
dA:
	cV = 1
ab:
	if cV == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	lQ = 6
	lR = 0
	fd = 2
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	fe = aG + 4
	if fe < 0 {
		goto dC
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if uint32(lS-aG) <= 3 {
		goto dD
	}
	ff = fe
dE:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ff
	lV = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lW = 230
	*(*uint8)(unsafe.Add(a, uint32(lV+aG))) = uint8(lW)
	lX = *(*int32)(unsafe.Add(a, uint32(ab)+184))
	cW = lX + 1
	*(*int32)(unsafe.Add(a, uint32(ab)+184)) = cW
	lY = *(*int32)(unsafe.Add(a, uint32(ab)+180))
	if uint32(lY) < uint32(cW) {
		goto dF
	}
dG:
	lZ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fg = lZ + aG
	*(*uint16)(unsafe.Add(a, uint32(fg)+1)) = uint16(lQ)
	*(*uint8)(unsafe.Add(a, uint32(fg+3))) = uint8(lR)
	fh = fd - 1
	if fh != 0 {
		fd = fh
		goto dB
	}
	cX = 1
ac:
	if cX == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	l4 = 21
	aH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fi = aH + 1
	if fi < 0 {
		goto dH
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aH == l7 {
		goto dI
	}
	fj = fi
dJ:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = fj
	ma = 25497128
	mb = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if mb&1 != 0 {
		goto dK
	}
dL:
	md = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*uint8)(unsafe.Add(a, uint32(md+aH))) = uint8(l4)
	fk = int32(*(*int8)(unsafe.Add(a, _consts[38])))
	if 0 <= fk {
		fl = fk
		goto dM
	}
	me = *(*int32)(unsafe.Add(a, uint32(t)+16))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(me+aH)+1)))
	fl = mf + 2
dM:
	mg = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	mh = *(*int32)(unsafe.Add(a, uint32(t)+184))
	cY = mg + (mh - fl)
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = cY
	mi = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(mi) < uint32(cY) {
		goto dN
	}
dO:
	cZ = 1
ad:
	if cZ == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	mj = 24
	aI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fm = aI + 1
	if fm < 0 {
		goto dP
	}
	mm = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aI == mm {
		goto dQ
	}
	fn = fm
dR:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = fn
	mp = 25497152
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if mq&1 != 0 {
		goto dS
	}
dT:
	ms = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*uint8)(unsafe.Add(a, uint32(ms+aI))) = uint8(mj)
	fo = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	if 0 <= fo {
		fp = fo
		goto dU
	}
	mt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(mt+aI)+1)))
	fp = mu + 2
dU:
	mv = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	mw = *(*int32)(unsafe.Add(a, uint32(u)+184))
	c0 = mv + (mw - fp)
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = c0
	mx = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(mx) < uint32(c0) {
		goto dV
	}
dW:
	c1 = 1
ae:
	if c1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	my = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fq = aJ + 1
	if fq < 0 {
		goto dX
	}
	mB = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ == mB {
		goto dY
	}
	fr = fq
dZ:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = fr
	mE = 25497152
	mF = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if mF&1 != 0 {
		goto d0
	}
d1:
	mH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*uint8)(unsafe.Add(a, uint32(mH+aJ))) = uint8(my)
	fs = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	if 0 <= fs {
		ft = fs
		goto d2
	}
	mI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(mI+aJ)+1)))
	ft = mJ + 2
d2:
	mK = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	mL = *(*int32)(unsafe.Add(a, uint32(v)+184))
	c2 = mK + (mL - ft)
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = c2
	mM = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(mM) < uint32(c2) {
		goto d3
	}
d4:
	c3 = 1
af:
	if c3 == 0 {
		goto d
	}
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(fu)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	mN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = mN
	mO = m.G0
	c4 = mO - 16
	m.G0 = c4
	mP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if mP != 0 {
		goto ag
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if mQ == 0 {
		goto ag
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if fv != 0 {
		goto d5
	}
d6:
	mU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mV
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(mW)
ag:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	mX = Fn2990(m, fx, 154, c+132)
	a = m.M
	b = m.StepsLeft
	if mX == 0 {
		aL = fw
		goto z
	}
	m.StepsLeft = b - 1
	mY = Fn2991(m, fx, c4+12)
	a = m.M
	b = m.StepsLeft
	if mY == 0 {
		aL = fw
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ar)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = mZ
	fy = 1
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if m0 != 0 {
		aL = fy
		goto z
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if m1 != 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ar + 424
	m2 = *(*int32)(unsafe.Add(a, uint32(ar)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = m2
	*(*int32)(unsafe.Add(a, uint32(ar)+424)) = c + 148
	m3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+80))
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(m5)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = m4
	aL = fy
z:
	m.G0 = c4 + 16
	if aL == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = 0
	aM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	fA = aM + 1
	if fA < fz {
		goto d8
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aM == m8 {
		goto d9
	}
	fB = fA
ea:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = fB
	nb = 25496960
	nc = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if nc&1 != 0 {
		goto eb
	}
ec:
	ne = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*uint8)(unsafe.Add(a, uint32(ne+aM))) = uint8(fz)
	fC = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	if 0 <= fC {
		fD = fC
		goto ed
	}
	nf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(nf+aM)+1)))
	fD = ng + 2
ed:
	nh = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	ni = *(*int32)(unsafe.Add(a, uint32(w)+184))
	c5 = nh + (ni - fD)
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = c5
	nj = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(nj) < uint32(c5) {
		goto ee
	}
ef:
	c6 = 1
ah:
	if c6 == 0 {
		goto e
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	nl = Fn3050(m, nk, l1)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		goto e
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	nn = Fn11126(m, nm, 6, 232)
	a = m.M
	b = m.StepsLeft
	if nn == 0 {
		goto e
	}
	no = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	np = Fn2994(m, no, 2)
	a = m.M
	b = m.StepsLeft
	if np == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	nq = 2
	aN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fE = aN + 1
	if fE < 0 {
		goto eg
	}
	nt = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if aN == nt {
		goto eh
	}
	fF = fE
ei:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = fF
	nw = 25496976
	nx = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if nx&1 != 0 {
		goto ej
	}
ek:
	nz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*uint8)(unsafe.Add(a, uint32(nz+aN))) = uint8(nq)
	fG = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	if 0 <= fG {
		fH = fG
		goto el
	}
	nA = *(*int32)(unsafe.Add(a, uint32(x)+16))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(nA+aN)+1)))
	fH = nB + 2
el:
	nC = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	nD = *(*int32)(unsafe.Add(a, uint32(x)+184))
	c7 = nC + (nD - fH)
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = c7
	nE = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(nE) < uint32(c7) {
		goto em
	}
en:
	c8 = 1
ai:
	if c8 == 0 {
		goto e
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	nG = Fn11126(m, nF, 5, 233)
	a = m.M
	b = m.StepsLeft
	if nG == 0 {
		goto e
	}
	nH = m.G0
	ai = nH - 16
	m.G0 = ai
	nI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if nI != 0 {
		goto aj
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if nJ == 0 {
		goto aj
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if fI != 0 {
		goto eo
	}
ep:
	nN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nO
	nP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(nP)
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP == -1 {
		goto ak
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = -1
	m.StepsLeft = b - 1
	nQ = Fn2991(m, fJ, ai+8)
	a = m.M
	b = m.StepsLeft
	if nQ == 0 {
		goto eq
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fK = aQ - aP
	fL = 0
	if base.B2i32(fK < aQ)^base.B2i32(fL < aP) == fL {
		goto er
	}
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	lp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+74)) = uint8(lq)
	e8 = 0
	goto ds
do:
	m.StepsLeft = b - 1
	ls = Fn2959(m, U+12, 1)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		cT = cQ
		goto aa
	}
	lt = *(*int32)(unsafe.Add(a, uint32(U)+20))
	e6 = lt + 1
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(U)+180)) = cS
	goto dr
dt:
	lC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lD = 1
	*(*uint8)(unsafe.Add(a, uint32(lC)+74)) = uint8(lD)
	cV = 0
	goto ab
du:
	m.StepsLeft = b - 1
	lF = Fn2959(m, s+12, 1)
	a = m.M
	b = m.StepsLeft
	if lF != 0 {
		lG = *(*int32)(unsafe.Add(a, uint32(s)+20))
		fa = lG + 1
		goto dv
	}
	cV = 0
	goto ab
dw:
	lJ = *(*int32)(unsafe.Add(a, uint32(s)+300))
	*(*int32)(unsafe.Add(a, uint32(s)+300)) = lJ + 1
	goto dx
dz:
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = cU
	goto dA
dC:
	l2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+74)) = uint8(l3)
	cX = 0
	goto ac
dD:
	m.StepsLeft = b - 1
	lT = Fn2959(m, ab+12, 4)
	a = m.M
	b = m.StepsLeft
	if lT != 0 {
		lU = *(*int32)(unsafe.Add(a, uint32(ab)+20))
		ff = lU + 4
		goto dE
	}
	cX = 0
	goto ac
dF:
	*(*int32)(unsafe.Add(a, uint32(ab)+180)) = cW
	goto dG
dH:
	l5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+74)) = uint8(l6)
	cZ = 0
	goto ad
dI:
	m.StepsLeft = b - 1
	l8 = Fn2959(m, t+12, 1)
	a = m.M
	b = m.StepsLeft
	if l8 != 0 {
		l9 = *(*int32)(unsafe.Add(a, uint32(t)+20))
		fj = l9 + 1
		goto dJ
	}
	cZ = 0
	goto ad
dK:
	mc = *(*int32)(unsafe.Add(a, uint32(t)+300))
	*(*int32)(unsafe.Add(a, uint32(t)+300)) = mc + 1
	goto dL
dN:
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = cY
	goto dO
dP:
	mk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(mk)+74)) = uint8(ml)
	c1 = 0
	goto ae
dQ:
	m.StepsLeft = b - 1
	mn = Fn2959(m, u+12, 1)
	a = m.M
	b = m.StepsLeft
	if mn != 0 {
		mo = *(*int32)(unsafe.Add(a, uint32(u)+20))
		fn = mo + 1
		goto dR
	}
	c1 = 0
	goto ae
dS:
	mr = *(*int32)(unsafe.Add(a, uint32(u)+300))
	*(*int32)(unsafe.Add(a, uint32(u)+300)) = mr + 1
	goto dT
dV:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = c0
	goto dW
dX:
	mz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mA = 1
	*(*uint8)(unsafe.Add(a, uint32(mz)+74)) = uint8(mA)
	c3 = 0
	goto af
dY:
	m.StepsLeft = b - 1
	mC = Fn2959(m, v+12, 1)
	a = m.M
	b = m.StepsLeft
	if mC != 0 {
		mD = *(*int32)(unsafe.Add(a, uint32(v)+20))
		fr = mD + 1
		goto dZ
	}
	c3 = 0
	goto af
d0:
	mG = *(*int32)(unsafe.Add(a, uint32(v)+300))
	*(*int32)(unsafe.Add(a, uint32(v)+300)) = mG + 1
	goto d1
d3:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = c2
	goto d4
d5:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mR = *(*int32)(unsafe.Add(a, uint32(aK)+140))
	mS = *(*int32)(unsafe.Add(a, uint32(aK)+144))
	*(*int32)(unsafe.Add(a, uint32(mR+mS<<2))) = fv
	mT = *(*int32)(unsafe.Add(a, uint32(aK)+144))
	*(*int32)(unsafe.Add(a, uint32(aK)+144)) = mT + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(m6)+74)) = uint8(m7)
	c6 = 0
	goto ah
d9:
	m.StepsLeft = b - 1
	m9 = Fn2959(m, w+12, 1)
	a = m.M
	b = m.StepsLeft
	if m9 != 0 {
		na = *(*int32)(unsafe.Add(a, uint32(w)+20))
		fB = na + 1
		goto ea
	}
	c6 = 0
	goto ah
eb:
	nd = *(*int32)(unsafe.Add(a, uint32(w)+300))
	*(*int32)(unsafe.Add(a, uint32(w)+300)) = nd + 1
	goto ec
ee:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = c5
	goto ef
eg:
	nr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(nr)+74)) = uint8(ns)
	c8 = 0
	goto ai
eh:
	m.StepsLeft = b - 1
	nu = Fn2959(m, x+12, 1)
	a = m.M
	b = m.StepsLeft
	if nu != 0 {
		nv = *(*int32)(unsafe.Add(a, uint32(x)+20))
		fF = nv + 1
		goto ei
	}
	c8 = 0
	goto ai
ej:
	ny = *(*int32)(unsafe.Add(a, uint32(x)+300))
	*(*int32)(unsafe.Add(a, uint32(x)+300)) = ny + 1
	goto ek
em:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = c7
	goto en
es:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if nT != 0 {
		goto et
	}
eu:
	fY = 0
	if aX == fY {
		q = fY
		goto b
	}
	goto bl
eo:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	nK = *(*int32)(unsafe.Add(a, uint32(aO)+140))
	nL = *(*int32)(unsafe.Add(a, uint32(aO)+144))
	*(*int32)(unsafe.Add(a, uint32(nK+nL<<2))) = fI
	nM = *(*int32)(unsafe.Add(a, uint32(aO)+144))
	*(*int32)(unsafe.Add(a, uint32(aO)+144)) = nM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto ep
k:
	m.G0 = ai + 16
	goto es
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aT == -1 {
		goto ev
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = -1
	m.StepsLeft = b - 1
	da = Fn2991(m, fQ, ai+12)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		aX = da
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fR = aU - aT
	fS = 0
	if base.B2i32(fR < aU)^base.B2i32(fS < aT) == fS {
		goto ew
	}
ex:
	goto j
eq:
	aX = 0
	goto k
er:
	nR = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	aR = aP
	fM = fK
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = aR + (nR + 1)
	c9 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM
	if c9 == 0 {
		goto ak
	}
	aS = aR + c9
	if base.B2i32(c9 < 0) != base.B2i32(aS < aR) {
		goto j
	}
	fO = aQ - aS
	fP = 0
	if base.B2i32(fO < aQ)^base.B2i32(fP < aS) == fP {
		aR = aS
		fM = fO
		goto ey
	}
	goto j
ev:
	aX = 1
	goto k
ew:
	nS = *(*int32)(unsafe.Add(a, uint32(fQ)+16))
	aV = aT
	fT = fR
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = aV + (nS + 1)
	db = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fT
	if db == 0 {
		aX = da
		goto k
	}
	aW = aV + db
	if base.B2i32(db < 0) != base.B2i32(aW < aV) {
		goto j
	}
	fV = aU - aW
	fW = 0
	if base.B2i32(fV < aU)^base.B2i32(fW < aW) == fW {
		aV = aW
		fT = fV
		goto ez
	}
	goto ex
et:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if fX != 0 {
		goto eA
	}
eB:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nY
	goto eu
eA:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	nU = *(*int32)(unsafe.Add(a, uint32(aY)+140))
	nV = *(*int32)(unsafe.Add(a, uint32(aY)+144))
	*(*int32)(unsafe.Add(a, uint32(nU+nV<<2))) = fX
	nW = *(*int32)(unsafe.Add(a, uint32(aY)+144))
	*(*int32)(unsafe.Add(a, uint32(aY)+144)) = nW + 1
	goto eB
bm:
	n1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	n2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n1)+74)) = uint8(n2)
	f2 = 0
	goto br
bn:
	m.StepsLeft = b - 1
	n4 = Fn2959(m, V+12, 1)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		df = dc
		goto J
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	f0 = n5 + 1
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(V)+180)) = de
	goto bq
bs:
	oe = *(*int32)(unsafe.Add(a, uint32(y)+4))
	of = 1
	*(*uint8)(unsafe.Add(a, uint32(oe)+74)) = uint8(of)
	dh = 0
	goto K
bt:
	m.StepsLeft = b - 1
	oh = Fn2959(m, y+12, 1)
	a = m.M
	b = m.StepsLeft
	if oh != 0 {
		oi = *(*int32)(unsafe.Add(a, uint32(y)+20))
		f4 = oi + 1
		goto bu
	}
	dh = 0
	goto K
bv:
	ol = *(*int32)(unsafe.Add(a, uint32(y)+300))
	*(*int32)(unsafe.Add(a, uint32(y)+300)) = ol + 1
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = dg
	goto bz
v:
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if xW == 0 {
		q = cw
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if jI != 0 {
		goto eC
	}
eD:
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x1
	q = cw
	goto b
bA:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ow = *(*int32)(unsafe.Add(a, uint32(a0)+140))
	ox = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	*(*int32)(unsafe.Add(a, uint32(ow+ox<<2))) = f8
	oy = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	*(*int32)(unsafe.Add(a, uint32(a0)+144)) = oy + 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	goto bB
bC:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	oM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oN = 1
	*(*uint8)(unsafe.Add(a, uint32(oM)+74)) = uint8(oN)
	dk = 0
	goto M
bE:
	m.StepsLeft = b - 1
	oP = Fn2959(m, z+12, 1)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		oQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
		gd = oQ + 1
		goto bF
	}
	dk = 0
	goto M
bG:
	oT = *(*int32)(unsafe.Add(a, uint32(z)+300))
	*(*int32)(unsafe.Add(a, uint32(z)+300)) = oT + 1
	goto bH
bJ:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = dj
	goto bK
c:
	jG = c + 92
	ap = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = 0
	if ap != 0 {
		goto eE
	}
eF:
	cw = Z
	goto v
bL:
	o2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	o3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	p = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 416
	o6 = *(*int32)(unsafe.Add(a, uint32(at)+416))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(at)+416)) = p
	if uint32(o2-1) < 2 {
		goto eH
	}
	gg = 6
eI:
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(gg)
	o7 = *(*int32)(unsafe.Add(a, uint32(at)+420))
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = -1
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dl
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o7
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = p + 44
eJ:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	if ao != 0 {
		goto eK
	}
	dm = p
eL:
	if dm == 0 {
		goto eM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(A)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+184))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gj
	gm = gi
	gn = dm
	gp = gj
	goto bM
eG:
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = 1
	*(*uint8)(unsafe.Add(a, uint32(o4)+73)) = uint8(o5)
	goto eJ
eH:
	gg = 7
	goto eI
eK:
	gh = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if gh != ao+44 {
		goto eN
	}
eO:
	o8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	o9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(o8))) = o9
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	pa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dm = pa
	goto eL
eN:
	m.StepsLeft = b - 1
	Fn1062(m, gh)
	a = m.M
	b = m.StepsLeft
	goto eO
eM:
	a4 = 0
	goto w
bN:
	pd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(pd)+74)) = uint8(pe)
	a4 = 0
	goto w
bO:
	m.StepsLeft = b - 1
	pg = Fn2959(m, ac+12, 1)
	a = m.M
	b = m.StepsLeft
	if pg != 0 {
		ph = *(*int32)(unsafe.Add(a, uint32(ac)+20))
		gs = ph + 1
		goto bP
	}
	a4 = 0
	goto w
bQ:
	*(*int32)(unsafe.Add(a, uint32(ac)+180)) = gt
	goto bR
bS:
	pn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	po = 1
	*(*uint8)(unsafe.Add(a, uint32(pn)+74)) = uint8(po)
	gx = 0
	goto bX
bT:
	m.StepsLeft = b - 1
	pq = Fn2959(m, W+12, 1)
	a = m.M
	b = m.StepsLeft
	if pq == 0 {
		dr = do
		goto O
	}
	pr = *(*int32)(unsafe.Add(a, uint32(W)+20))
	gv = pr + 1
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(W)+180)) = dq
	goto bW
bY:
	pB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pC = 1
	*(*uint8)(unsafe.Add(a, uint32(pB)+74)) = uint8(pC)
	gC = 0
	goto b3
bZ:
	m.StepsLeft = b - 1
	pE = Fn2959(m, X+12, 1)
	a = m.M
	b = m.StepsLeft
	if pE == 0 {
		dv = ds
		goto P
	}
	pF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gA = pF + 1
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(X)+180)) = du
	goto b2
b4:
	pO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pP = 1
	*(*uint8)(unsafe.Add(a, uint32(pO)+74)) = uint8(pP)
	dz = 0
	goto Q
b5:
	m.StepsLeft = b - 1
	pR = Fn2959(m, B+12, 3)
	a = m.M
	b = m.StepsLeft
	if pR != 0 {
		pS = *(*int32)(unsafe.Add(a, uint32(B)+20))
		gE = pS + 3
		goto b6
	}
	dz = 0
	goto Q
b7:
	pV = *(*int32)(unsafe.Add(a, uint32(B)+300))
	*(*int32)(unsafe.Add(a, uint32(B)+300)) = pV + 1
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(B)+180)) = dy
	goto cb
f:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if xO != 0 {
		goto eP
	}
eQ:
	Z = ag
	goto c
cc:
	gH = 2
	dA = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p4 = Fn3006(m, p3, gH, gH)
	a = m.M
	b = m.StepsLeft
	if p4 == dA {
		dD = dA
		goto al
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	gI = dB + 1
	if gI < 0 {
		goto eR
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if dB == p7 {
		goto eS
	}
	gJ = gI
eT:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = gJ
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+300))
	gK = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+300)) = qa + gK
	qb = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	qc = 77
	*(*uint8)(unsafe.Add(a, uint32(qb+dB))) = uint8(qc)
	qd = *(*int32)(unsafe.Add(a, uint32(Y)+184))
	dC = qd - gK
	*(*int32)(unsafe.Add(a, uint32(Y)+184)) = dC
	qe = *(*int32)(unsafe.Add(a, uint32(Y)+180))
	if uint32(qe) < uint32(dC) {
		goto eU
	}
eV:
	qf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	qg = Fn3011(m, qf, 76, 536871108)
	a = m.M
	b = m.StepsLeft
	dD = qg
al:
	gL = dD
eW:
	if gL == 0 {
		Z = ag
		goto c
	}
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(gM)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(gM)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -1
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qh
	i = c + 52
	qi = m.G0
	dE = qi - 16
	m.G0 = dE
	qj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if qj != 0 {
		goto am
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if qk == 0 {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gN != 0 {
		goto eX
	}
eY:
	qo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	qp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qp
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(qq)
am:
	gO = 0
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	qr = Fn2990(m, gP, 154, c+56)
	a = m.M
	b = m.StepsLeft
	if qr == 0 {
		a7 = gO
		goto A
	}
	m.StepsLeft = b - 1
	qs = Fn2991(m, gP, dE+12)
	a = m.M
	b = m.StepsLeft
	if qs == 0 {
		a7 = gO
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	qt = *(*int32)(unsafe.Add(a, uint32(au)+184))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = qt
	gQ = 1
	qu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if qu != 0 {
		a7 = gQ
		goto A
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if qv != 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = au + 424
	qw = *(*int32)(unsafe.Add(a, uint32(au)+424))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = qw
	*(*int32)(unsafe.Add(a, uint32(au)+424)) = c + 72
	qx = *(*int32)(unsafe.Add(a, uint32(au)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+80))
	qz = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(qz)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = qy
	a7 = gQ
A:
	m.G0 = dE + 16
	if a7 == 0 {
		goto f
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	qB = Fn11126(m, qA, 5, 232)
	a = m.M
	b = m.StepsLeft
	if qB == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	qC = 226
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gR = a8 + 1
	if gR < 0 {
		goto e0
	}
	qF = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if a8 == qF {
		goto e1
	}
	gS = gR
e2:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = gS
	qI = 25498768
	qJ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if qJ&1 != 0 {
		goto e3
	}
e4:
	qL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*uint8)(unsafe.Add(a, uint32(qL+a8))) = uint8(qC)
	gT = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= gT {
		gU = gT
		goto e5
	}
	qM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+a8)+1)))
	gU = qN + 2
e5:
	qO = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	qP = *(*int32)(unsafe.Add(a, uint32(C)+184))
	dF = qO + (qP - gU)
	*(*int32)(unsafe.Add(a, uint32(C)+184)) = dF
	qQ = *(*int32)(unsafe.Add(a, uint32(C)+180))
	if uint32(qQ) < uint32(dF) {
		goto e6
	}
e7:
	dG = 1
an:
	if dG == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	qR = 3
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gV = a9 + 1
	if gV < 0 {
		goto e8
	}
	qU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if a9 == qU {
		goto e9
	}
	gW = gV
fa:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = gW
	qX = 25496984
	qY = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if qY&1 != 0 {
		goto fb
	}
fc:
	q0 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*uint8)(unsafe.Add(a, uint32(q0+a9))) = uint8(qR)
	gX = int32(*(*int8)(unsafe.Add(a, _consts[35])))
	if 0 <= gX {
		gY = gX
		goto fd
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(q1+a9)+1)))
	gY = q2 + 2
fd:
	q3 = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	q4 = *(*int32)(unsafe.Add(a, uint32(D)+184))
	dH = q3 + (q4 - gY)
	*(*int32)(unsafe.Add(a, uint32(D)+184)) = dH
	q5 = *(*int32)(unsafe.Add(a, uint32(D)+180))
	if uint32(q5) < uint32(dH) {
		goto fe
	}
ff:
	dI = 1
ao:
	if dI == 0 {
		goto f
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q7 = Fn11126(m, q6, 5, 233)
	a = m.M
	b = m.StepsLeft
	if q7 == 0 {
		goto f
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q9 = Fn3050(m, q8, l1)
	a = m.M
	b = m.StepsLeft
	if q9 == 0 {
		goto f
	}
	ra = m.G0
	aj = ra - 16
	m.G0 = aj
	rb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if rb != 0 {
		goto ap
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if rc == 0 {
		goto ap
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gZ != 0 {
		goto fg
	}
fh:
	rg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	rh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(rg))) = rh
	ri = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(ri)
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bb == -1 {
		goto aq
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = -1
	m.StepsLeft = b - 1
	rj = Fn2991(m, g0, aj+8)
	a = m.M
	b = m.StepsLeft
	if rj == 0 {
		goto fi
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	g1 = bc - bb
	g2 = 0
	if base.B2i32(g1 < bc)^base.B2i32(g2 < bb) == g2 {
		goto fj
	}
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	p5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p6 = 1
	*(*uint8)(unsafe.Add(a, uint32(p5)+74)) = uint8(p6)
	gL = 0
	goto eW
eS:
	m.StepsLeft = b - 1
	p8 = Fn2959(m, Y+12, 1)
	a = m.M
	b = m.StepsLeft
	if p8 == 0 {
		dD = dA
		goto al
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	gJ = p9 + 1
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(Y)+180)) = dC
	goto eV
eX:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ql = *(*int32)(unsafe.Add(a, uint32(a6)+140))
	qm = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(ql+qm<<2))) = gN
	qn = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(a6)+144)) = qn + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	qD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qE = 1
	*(*uint8)(unsafe.Add(a, uint32(qD)+74)) = uint8(qE)
	dG = 0
	goto an
e1:
	m.StepsLeft = b - 1
	qG = Fn2959(m, C+12, 1)
	a = m.M
	b = m.StepsLeft
	if qG != 0 {
		qH = *(*int32)(unsafe.Add(a, uint32(C)+20))
		gS = qH + 1
		goto e2
	}
	dG = 0
	goto an
e3:
	qK = *(*int32)(unsafe.Add(a, uint32(C)+300))
	*(*int32)(unsafe.Add(a, uint32(C)+300)) = qK + 1
	goto e4
e6:
	*(*int32)(unsafe.Add(a, uint32(C)+180)) = dF
	goto e7
e8:
	qS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qT = 1
	*(*uint8)(unsafe.Add(a, uint32(qS)+74)) = uint8(qT)
	dI = 0
	goto ao
e9:
	m.StepsLeft = b - 1
	qV = Fn2959(m, D+12, 1)
	a = m.M
	b = m.StepsLeft
	if qV != 0 {
		qW = *(*int32)(unsafe.Add(a, uint32(D)+20))
		gW = qW + 1
		goto fa
	}
	dI = 0
	goto ao
fb:
	qZ = *(*int32)(unsafe.Add(a, uint32(D)+300))
	*(*int32)(unsafe.Add(a, uint32(D)+300)) = qZ + 1
	goto fc
fe:
	*(*int32)(unsafe.Add(a, uint32(D)+180)) = dH
	goto ff
fk:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if rm != 0 {
		goto fl
	}
fm:
	dM = 0
	if bj == dM {
		Z = dM
		goto c
	}
	f = dM
	goto cd
fg:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+28))
	rd = *(*int32)(unsafe.Add(a, uint32(ba)+140))
	re = *(*int32)(unsafe.Add(a, uint32(ba)+144))
	*(*int32)(unsafe.Add(a, uint32(rd+re<<2))) = gZ
	rf = *(*int32)(unsafe.Add(a, uint32(ba)+144))
	*(*int32)(unsafe.Add(a, uint32(ba)+144)) = rf + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto fh
m:
	m.G0 = aj + 16
	goto fk
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bf == -1 {
		goto fn
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = -1
	m.StepsLeft = b - 1
	dK = Fn2991(m, g7, aj+12)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		bj = dK
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	g8 = bg - bf
	g9 = 0
	if base.B2i32(g8 < bg)^base.B2i32(g9 < bf) == g9 {
		goto fo
	}
fp:
	goto l
fi:
	bj = 0
	goto m
fj:
	rk = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	bd = bb
	g3 = g1
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = bd + (rk + 1)
	dJ = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g3
	if dJ == 0 {
		goto aq
	}
	be = bd + dJ
	if base.B2i32(dJ < 0) != base.B2i32(be < bd) {
		goto l
	}
	g5 = bc - be
	g6 = 0
	if base.B2i32(g5 < bc)^base.B2i32(g6 < be) == g6 {
		bd = be
		g3 = g5
		goto fq
	}
	goto l
fn:
	bj = 1
	goto m
fo:
	rl = *(*int32)(unsafe.Add(a, uint32(g7)+16))
	bh = bf
	ha = g8
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = bh + (rl + 1)
	dL = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ha
	if dL == 0 {
		bj = dK
		goto m
	}
	bi = bh + dL
	if base.B2i32(dL < 0) != base.B2i32(bi < bh) {
		goto l
	}
	hc = bg - bi
	hd = 0
	if base.B2i32(hc < bg)^base.B2i32(hd < bi) == hd {
		bh = bi
		ha = hc
		goto fr
	}
	goto fp
fl:
	he = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if he != 0 {
		goto fs
	}
ft:
	rq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	rr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	goto fm
fs:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rn = *(*int32)(unsafe.Add(a, uint32(bk)+140))
	ro = *(*int32)(unsafe.Add(a, uint32(bk)+144))
	*(*int32)(unsafe.Add(a, uint32(rn+ro<<2))) = he
	rp = *(*int32)(unsafe.Add(a, uint32(bk)+144))
	*(*int32)(unsafe.Add(a, uint32(bk)+144)) = rp + 1
	goto ft
ce:
	rt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ru = 1
	*(*uint8)(unsafe.Add(a, uint32(rt)+74)) = uint8(ru)
	dO = 0
	goto R
cf:
	m.StepsLeft = b - 1
	rw = Fn2959(m, E+12, 1)
	a = m.M
	b = m.StepsLeft
	if rw != 0 {
		rx = *(*int32)(unsafe.Add(a, uint32(E)+20))
		hg = rx + 1
		goto cg
	}
	dO = 0
	goto R
ch:
	rA = *(*int32)(unsafe.Add(a, uint32(E)+300))
	*(*int32)(unsafe.Add(a, uint32(E)+300)) = rA + 1
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = dN
	goto cl
a:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if xI == 0 {
		Z = k
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if jE != 0 {
		goto fu
	}
fv:
	xM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xN
	Z = k
	goto c
cm:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rQ = *(*int32)(unsafe.Add(a, uint32(bm)+140))
	rR = *(*int32)(unsafe.Add(a, uint32(bm)+144))
	*(*int32)(unsafe.Add(a, uint32(rQ+rR<<2))) = hm
	rS = *(*int32)(unsafe.Add(a, uint32(bm)+144))
	*(*int32)(unsafe.Add(a, uint32(bm)+144)) = rS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	r6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r7 = 1
	*(*uint8)(unsafe.Add(a, uint32(r6)+74)) = uint8(r7)
	dR = 0
	goto T
cq:
	m.StepsLeft = b - 1
	r9 = Fn2959(m, F+12, 1)
	a = m.M
	b = m.StepsLeft
	if r9 != 0 {
		sa = *(*int32)(unsafe.Add(a, uint32(F)+20))
		hr = sa + 1
		goto cr
	}
	dR = 0
	goto T
cs:
	sd = *(*int32)(unsafe.Add(a, uint32(F)+300))
	*(*int32)(unsafe.Add(a, uint32(F)+300)) = sd + 1
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = dQ
	goto cw
cx:
	sn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	so = 1
	*(*uint8)(unsafe.Add(a, uint32(sn)+74)) = uint8(so)
	dT = 0
	goto U
cy:
	m.StepsLeft = b - 1
	sq = Fn2959(m, G+12, 1)
	a = m.M
	b = m.StepsLeft
	if sq != 0 {
		sr = *(*int32)(unsafe.Add(a, uint32(G)+20))
		hv = sr + 1
		goto cz
	}
	dT = 0
	goto U
cA:
	su = *(*int32)(unsafe.Add(a, uint32(G)+300))
	*(*int32)(unsafe.Add(a, uint32(G)+300)) = su + 1
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = dS
	goto cE
cF:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	sG = *(*int32)(unsafe.Add(a, uint32(bq)+140))
	sH = *(*int32)(unsafe.Add(a, uint32(bq)+144))
	*(*int32)(unsafe.Add(a, uint32(sG+sH<<2))) = hz
	sI = *(*int32)(unsafe.Add(a, uint32(bq)+144))
	*(*int32)(unsafe.Add(a, uint32(bq)+144)) = sI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto cG
cJ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = -1
	m.StepsLeft = b - 1
	sO = Fn2991(m, dU, aw+12)
	a = m.M
	b = m.StepsLeft
	if sO == 0 {
		bw = hy
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hA = bs - br
	hB = 0
	if base.B2i32(hA < bs)^base.B2i32(hB < br) == hB {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	sQ = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = sQ
	goto cI
fx:
	sP = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	bt = br
	hC = hA
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = bt + (sP + 1)
	dV = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hC
	if dV == 0 {
		goto fz
	}
	bu = bt + dV
	if base.B2i32(dV < 0) != base.B2i32(bu < bt) {
		goto fw
	}
	hE = bs - bu
	hF = 0
	if base.B2i32(hE < bs)^base.B2i32(hF < bu) == hF {
		bt = bu
		hC = hE
		goto fA
	}
	goto fy
cK:
	sZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s0 = 1
	*(*uint8)(unsafe.Add(a, uint32(sZ)+74)) = uint8(s0)
	dX = 0
	goto W
cL:
	m.StepsLeft = b - 1
	s2 = Fn2959(m, H+12, 1)
	a = m.M
	b = m.StepsLeft
	if s2 != 0 {
		s3 = *(*int32)(unsafe.Add(a, uint32(H)+20))
		hJ = s3 + 1
		goto cM
	}
	dX = 0
	goto W
cN:
	s6 = *(*int32)(unsafe.Add(a, uint32(H)+300))
	*(*int32)(unsafe.Add(a, uint32(H)+300)) = s6 + 1
	goto cO
cQ:
	*(*int32)(unsafe.Add(a, uint32(H)+180)) = dW
	goto cR
cS:
	tg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	th = 1
	*(*uint8)(unsafe.Add(a, uint32(tg)+74)) = uint8(th)
	dZ = 0
	goto X
cT:
	m.StepsLeft = b - 1
	tj = Fn2959(m, I+12, 1)
	a = m.M
	b = m.StepsLeft
	if tj != 0 {
		tk = *(*int32)(unsafe.Add(a, uint32(I)+20))
		hN = tk + 1
		goto cU
	}
	dZ = 0
	goto X
cV:
	tn = *(*int32)(unsafe.Add(a, uint32(I)+300))
	*(*int32)(unsafe.Add(a, uint32(I)+300)) = tn + 1
	goto cW
cY:
	*(*int32)(unsafe.Add(a, uint32(I)+180)) = dY
	goto cZ
fB:
	if bI == 0 {
		k = f
		goto a
	}
	m.StepsLeft = b - 1
	tI = Fn3370(m, hj)
	a = m.M
	b = m.StepsLeft
	if tI == 0 {
		k = f
		goto a
	}
	l = c + 128
	h5 = 0
	tJ = m.G0
	ax = tJ - 16
	m.G0 = ax
	tK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if tK != 0 {
		goto ar
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if tL == 0 {
		goto ar
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if h6 != 0 {
		goto fC
	}
fD:
	tP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	tQ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tQ
	tR = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(tR)
ar:
	tS = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	tT = Fn2990(m, tS, 153, c+136)
	a = m.M
	b = m.StepsLeft
	if tT == 0 {
		bP = h5
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bK != -1 {
		goto fE
	}
	id = d3
fF:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = -1
	tX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(id)+184)) = tX
	ie = 1
	tY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if tY != 0 {
		bP = ie
		goto B
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if tZ != 0 {
		goto fG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bO + 424
	t0 = *(*int32)(unsafe.Add(a, uint32(bO)+424))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t0
	*(*int32)(unsafe.Add(a, uint32(bO)+424)) = c + 148
	t1 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+80))
	t3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(t3)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = t2
	bP = ie
B:
	m.G0 = ax + 16
	if bP == 0 {
		k = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	t4 = 226
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ig = bQ + 1
	if ig < 0 {
		goto fH
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bQ == t7 {
		goto fI
	}
	ih = ig
fJ:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ih
	ua = 25498768
	ub = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ub&1 != 0 {
		goto fK
	}
fL:
	ud = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*uint8)(unsafe.Add(a, uint32(ud+bQ))) = uint8(t4)
	ii = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= ii {
		ij = ii
		goto fM
	}
	ue = *(*int32)(unsafe.Add(a, uint32(J)+16))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(ue+bQ)+1)))
	ij = uf + 2
fM:
	ug = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	uh = *(*int32)(unsafe.Add(a, uint32(J)+184))
	d5 = ug + (uh - ij)
	*(*int32)(unsafe.Add(a, uint32(J)+184)) = d5
	ui = *(*int32)(unsafe.Add(a, uint32(J)+180))
	if uint32(ui) < uint32(d5) {
		goto fN
	}
fO:
	d6 = 1
as:
	if d6 == 0 {
		k = f
		goto a
	}
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uj == 1 {
		goto fP
	}
fQ:
	ad = c + 128
	uS = m.G0
	al = uS - 16
	m.G0 = al
	uT = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if uT != 0 {
		goto at
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+36)))
	if uU == 0 {
		goto at
	}
	is = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if is != 0 {
		goto fR
	}
fS:
	uY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	uZ = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	*(*int32)(unsafe.Add(a, uint32(uY))) = uZ
	u0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+36)) = uint8(u0)
at:
	bU = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bU == -1 {
		goto au
	}
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = -1
	m.StepsLeft = b - 1
	u1 = Fn2991(m, it, al+8)
	a = m.M
	b = m.StepsLeft
	if u1 == 0 {
		goto fT
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	iu = bV - bU
	iv = 0
	if base.B2i32(iu < bV)^base.B2i32(iv < bU) == iv {
		goto fU
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	tz = *(*int32)(unsafe.Add(a, uint32(bz)+140))
	tA = *(*int32)(unsafe.Add(a, uint32(bz)+144))
	*(*int32)(unsafe.Add(a, uint32(tz+tA<<2))) = hQ
	tB = *(*int32)(unsafe.Add(a, uint32(bz)+144))
	*(*int32)(unsafe.Add(a, uint32(bz)+144)) = tB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto c1
o:
	m.G0 = ak + 16
	goto fB
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE == -1 {
		goto fV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = -1
	m.StepsLeft = b - 1
	d1 = Fn2991(m, hY, ak+12)
	a = m.M
	b = m.StepsLeft
	if d1 == 0 {
		bI = d1
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hZ = bF - bE
	h0 = 0
	if base.B2i32(hZ < bF)^base.B2i32(h0 < bE) == h0 {
		goto fW
	}
fX:
	goto h
c2:
	bI = 0
	goto o
c3:
	tG = *(*int32)(unsafe.Add(a, uint32(hR)+16))
	bC = bA
	hU = hS
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = bC + (tG + 1)
	d0 = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hU
	if d0 == 0 {
		goto Z
	}
	bD = bC + d0
	if base.B2i32(d0 < 0) != base.B2i32(bD < bC) {
		goto h
	}
	hW = bB - bD
	hX = 0
	if base.B2i32(hW < bB)^base.B2i32(hX < bD) == hX {
		bC = bD
		hU = hW
		goto fY
	}
	goto h
fV:
	bI = 1
	goto o
fW:
	tH = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	bG = bE
	h1 = hZ
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = bG + (tH + 1)
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h1
	if d2 == 0 {
		bI = d1
		goto o
	}
	bH = bG + d2
	if base.B2i32(d2 < 0) != base.B2i32(bH < bG) {
		goto h
	}
	h3 = bF - bH
	h4 = 0
	if base.B2i32(h3 < bF)^base.B2i32(h4 < bH) == h4 {
		bG = bH
		h1 = h3
		goto fZ
	}
	goto fX
fC:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	tM = *(*int32)(unsafe.Add(a, uint32(bJ)+140))
	tN = *(*int32)(unsafe.Add(a, uint32(bJ)+144))
	*(*int32)(unsafe.Add(a, uint32(tM+tN<<2))) = h6
	tO = *(*int32)(unsafe.Add(a, uint32(bJ)+144))
	*(*int32)(unsafe.Add(a, uint32(bJ)+144)) = tO + 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	goto fD
fG:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = -1
	m.StepsLeft = b - 1
	tU = Fn2991(m, d3, ax+12)
	a = m.M
	b = m.StepsLeft
	if tU == 0 {
		bP = h5
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	h7 = bL - bK
	h8 = 0
	if base.B2i32(h7 < bL)^base.B2i32(h8 < bK) == h8 {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	tW = *(*int32)(unsafe.Add(a, uint32(l)))
	id = tW
	goto fF
f1:
	tV = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	bM = bK
	h9 = h7
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = bM + (tV + 1)
	d4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = h9
	if d4 == 0 {
		goto f3
	}
	bN = bM + d4
	if base.B2i32(d4 < 0) != base.B2i32(bN < bM) {
		goto f0
	}
	ib = bL - bN
	ic = 0
	if base.B2i32(ib < bL)^base.B2i32(ic < bN) == ic {
		bM = bN
		h9 = ib
		goto f4
	}
	goto f2
fH:
	t5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	t6 = 1
	*(*uint8)(unsafe.Add(a, uint32(t5)+74)) = uint8(t6)
	d6 = 0
	goto as
fI:
	m.StepsLeft = b - 1
	t8 = Fn2959(m, J+12, 1)
	a = m.M
	b = m.StepsLeft
	if t8 != 0 {
		t9 = *(*int32)(unsafe.Add(a, uint32(J)+20))
		ih = t9 + 1
		goto fJ
	}
	d6 = 0
	goto as
fK:
	uc = *(*int32)(unsafe.Add(a, uint32(J)+300))
	*(*int32)(unsafe.Add(a, uint32(J)+300)) = uc + 1
	goto fL
fN:
	*(*int32)(unsafe.Add(a, uint32(J)+180)) = d5
	goto fO
fP:
	uk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ul = Fn11126(m, uk, 5, 232)
	a = m.M
	b = m.StepsLeft
	if ul == 0 {
		k = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	um = 226
	bR = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ik = bR + 1
	if ik < 0 {
		goto f5
	}
	up = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bR == up {
		goto f6
	}
	il = ik
f7:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = il
	us = 25498768
	ut = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ut&1 != 0 {
		goto f8
	}
f9:
	uv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*uint8)(unsafe.Add(a, uint32(uv+bR))) = uint8(um)
	im = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= im {
		in = im
		goto ga
	}
	uw = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(uw+bR)+1)))
	in = ux + 2
ga:
	uy = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	uz = *(*int32)(unsafe.Add(a, uint32(K)+184))
	d7 = uy + (uz - in)
	*(*int32)(unsafe.Add(a, uint32(K)+184)) = d7
	uA = *(*int32)(unsafe.Add(a, uint32(K)+180))
	if uint32(uA) < uint32(d7) {
		goto gb
	}
gc:
	d8 = 1
av:
	if d8 == 0 {
		k = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	uB = 3
	bS = *(*int32)(unsafe.Add(a, uint32(L)+20))
	io = bS + 1
	if io < 0 {
		goto gd
	}
	uE = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bS == uE {
		goto ge
	}
	ip = io
gf:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ip
	uH = 25496984
	uI = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if uI&1 != 0 {
		goto gg
	}
gh:
	uK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*uint8)(unsafe.Add(a, uint32(uK+bS))) = uint8(uB)
	iq = int32(*(*int8)(unsafe.Add(a, _consts[35])))
	if 0 <= iq {
		ir = iq
		goto gi
	}
	uL = *(*int32)(unsafe.Add(a, uint32(L)+16))
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(uL+bS)+1)))
	ir = uM + 2
gi:
	uN = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	uO = *(*int32)(unsafe.Add(a, uint32(L)+184))
	d9 = uN + (uO - ir)
	*(*int32)(unsafe.Add(a, uint32(L)+184)) = d9
	uP = *(*int32)(unsafe.Add(a, uint32(L)+180))
	if uint32(uP) < uint32(d9) {
		goto gj
	}
gk:
	ea = 1
aw:
	if ea == 0 {
		k = f
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	uR = Fn11126(m, uQ, 5, 233)
	a = m.M
	b = m.StepsLeft
	if uR == 0 {
		k = f
		goto a
	}
	goto fQ
f5:
	un = *(*int32)(unsafe.Add(a, uint32(K)+4))
	uo = 1
	*(*uint8)(unsafe.Add(a, uint32(un)+74)) = uint8(uo)
	d8 = 0
	goto av
f6:
	m.StepsLeft = b - 1
	uq = Fn2959(m, K+12, 1)
	a = m.M
	b = m.StepsLeft
	if uq != 0 {
		ur = *(*int32)(unsafe.Add(a, uint32(K)+20))
		il = ur + 1
		goto f7
	}
	d8 = 0
	goto av
f8:
	uu = *(*int32)(unsafe.Add(a, uint32(K)+300))
	*(*int32)(unsafe.Add(a, uint32(K)+300)) = uu + 1
	goto f9
gb:
	*(*int32)(unsafe.Add(a, uint32(K)+180)) = d7
	goto gc
gd:
	uC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uD = 1
	*(*uint8)(unsafe.Add(a, uint32(uC)+74)) = uint8(uD)
	ea = 0
	goto aw
ge:
	m.StepsLeft = b - 1
	uF = Fn2959(m, L+12, 1)
	a = m.M
	b = m.StepsLeft
	if uF != 0 {
		uG = *(*int32)(unsafe.Add(a, uint32(L)+20))
		ip = uG + 1
		goto gf
	}
	ea = 0
	goto aw
gg:
	uJ = *(*int32)(unsafe.Add(a, uint32(L)+300))
	*(*int32)(unsafe.Add(a, uint32(L)+300)) = uJ + 1
	goto gh
gj:
	*(*int32)(unsafe.Add(a, uint32(L)+180)) = d9
	goto gk
gl:
	if b2 == 0 {
		k = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	u4 = 43
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	iH = b3 + 1
	if iH < 0 {
		goto gm
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if b3 == u7 {
		goto gn
	}
	iI = iH
gp:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = iI
	va = 25497304
	vb = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if vb&1 != 0 {
		goto gq
	}
gr:
	vd = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*uint8)(unsafe.Add(a, uint32(vd+b3))) = uint8(u4)
	iJ = int32(*(*int8)(unsafe.Add(a, _consts[50])))
	if 0 <= iJ {
		iK = iJ
		goto gs
	}
	ve = *(*int32)(unsafe.Add(a, uint32(N)+16))
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(ve+b3)+1)))
	iK = vf + 2
gs:
	vg = int32(*(*int8)(unsafe.Add(a, _consts[51])))
	vh = *(*int32)(unsafe.Add(a, uint32(N)+184))
	ee = vg + (vh - iK)
	*(*int32)(unsafe.Add(a, uint32(N)+184)) = ee
	vi = *(*int32)(unsafe.Add(a, uint32(N)+180))
	if uint32(vi) < uint32(ee) {
		goto gt
	}
gu:
	ef = 1
ax:
	if ef == 0 {
		k = f
		goto a
	}
	n = c + 172
	vj = m.G0
	ay = vj - 16
	m.G0 = ay
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	if vk != 0 {
		goto gv
	}
gw:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	if vr != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	bT = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	uV = *(*int32)(unsafe.Add(a, uint32(bT)+140))
	uW = *(*int32)(unsafe.Add(a, uint32(bT)+144))
	*(*int32)(unsafe.Add(a, uint32(uV+uW<<2))) = is
	uX = *(*int32)(unsafe.Add(a, uint32(bT)+144))
	*(*int32)(unsafe.Add(a, uint32(bT)+144)) = uX + 1
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = 0
	goto fS
p:
	m.G0 = al + 16
	goto gl
au:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bY == -1 {
		goto gy
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = -1
	m.StepsLeft = b - 1
	ec = Fn2991(m, iA, al+12)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		b2 = ec
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	iB = bZ - bY
	iC = 0
	if base.B2i32(iB < bZ)^base.B2i32(iC < bY) == iC {
		goto gz
	}
gA:
	goto n
fT:
	b2 = 0
	goto p
fU:
	u2 = *(*int32)(unsafe.Add(a, uint32(it)+16))
	bW = bU
	iw = iu
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = bW + (u2 + 1)
	eb = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iw
	if eb == 0 {
		goto au
	}
	bX = bW + eb
	if base.B2i32(eb < 0) != base.B2i32(bX < bW) {
		goto n
	}
	iy = bV - bX
	iz = 0
	if base.B2i32(iy < bV)^base.B2i32(iz < bX) == iz {
		bW = bX
		iw = iy
		goto gB
	}
	goto n
gy:
	b2 = 1
	goto p
gz:
	u3 = *(*int32)(unsafe.Add(a, uint32(iA)+16))
	b0 = bY
	iD = iB
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = b0 + (u3 + 1)
	ed = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iD
	if ed == 0 {
		b2 = ec
		goto p
	}
	b1 = b0 + ed
	if base.B2i32(ed < 0) != base.B2i32(b1 < b0) {
		goto n
	}
	iF = bZ - b1
	iG = 0
	if base.B2i32(iF < bZ)^base.B2i32(iG < b1) == iG {
		b0 = b1
		iD = iF
		goto gC
	}
	goto gA
gm:
	u5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u6 = 1
	*(*uint8)(unsafe.Add(a, uint32(u5)+74)) = uint8(u6)
	ef = 0
	goto ax
gn:
	m.StepsLeft = b - 1
	u8 = Fn2959(m, N+12, 1)
	a = m.M
	b = m.StepsLeft
	if u8 != 0 {
		u9 = *(*int32)(unsafe.Add(a, uint32(N)+20))
		iI = u9 + 1
		goto gp
	}
	ef = 0
	goto ax
gq:
	vc = *(*int32)(unsafe.Add(a, uint32(N)+300))
	*(*int32)(unsafe.Add(a, uint32(N)+300)) = vc + 1
	goto gr
gt:
	*(*int32)(unsafe.Add(a, uint32(N)+180)) = ee
	goto gu
gD:
	if ca == 0 {
		k = f
		goto a
	}
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	vH = Fn2994(m, vG, 2)
	a = m.M
	b = m.StepsLeft
	if vH == 0 {
		k = f
		goto a
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if vI == 1 {
		goto gE
	}
gF:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	xn = 231
	cs = *(*int32)(unsafe.Add(a, uint32(S)+20))
	jz = cs + 1
	if jz < 0 {
		goto gG
	}
	xq = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if cs == xq {
		goto gH
	}
	jA = jz
gI:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = jA
	xt = 25498808
	xu = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if xu&1 != 0 {
		goto gJ
	}
gK:
	xw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*uint8)(unsafe.Add(a, uint32(xw+cs))) = uint8(xn)
	jB = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if 0 <= jB {
		jC = jB
		goto gL
	}
	xx = *(*int32)(unsafe.Add(a, uint32(S)+16))
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(xx+cs)+1)))
	jC = xy + 2
gL:
	xz = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	xA = *(*int32)(unsafe.Add(a, uint32(S)+184))
	et = xz + (xA - jC)
	*(*int32)(unsafe.Add(a, uint32(S)+184)) = et
	xB = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if uint32(xB) < uint32(et) {
		goto gM
	}
gN:
	eu = 1
ay:
	k = eu
	goto a
gv:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if iL != 0 {
		goto gO
	}
gP:
	vo = *(*int32)(unsafe.Add(a, uint32(n)+64))
	vp = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vp
	vq = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+80)) = uint8(vq)
	goto gw
gO:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+72))
	vl = *(*int32)(unsafe.Add(a, uint32(b4)+140))
	vm = *(*int32)(unsafe.Add(a, uint32(b4)+144))
	*(*int32)(unsafe.Add(a, uint32(vl+vm<<2))) = iL
	vn = *(*int32)(unsafe.Add(a, uint32(b4)+144))
	*(*int32)(unsafe.Add(a, uint32(b4)+144)) = vn + 1
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if b5 != -1 {
		goto gS
	}
gT:
	iT = 0
	vv = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	vw = Fn2989(m, c+176, vv, 153, 5)
	a = m.M
	b = m.StepsLeft
	if vw == iT {
		ca = iT
		goto C
	}
	iU = 1
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	if vx == 0 {
		ca = iU
		goto C
	}
	iV = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if iV != 0 {
		goto gU
	}
gV:
	vB = *(*int32)(unsafe.Add(a, uint32(n)+32))
	vC = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vE
	vF = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(vF)
	ca = iU
C:
	m.G0 = ay + 16
	goto gD
gS:
	iM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = -1
	m.StepsLeft = b - 1
	vs = Fn2991(m, iM, ay+12)
	a = m.M
	b = m.StepsLeft
	if vs == 0 {
		goto gW
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	iN = b6 - b5
	iO = 0
	if base.B2i32(iN < b6)^base.B2i32(iO < b5) == iO {
		goto gX
	}
gY:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	ca = 0
	goto C
gZ:
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	if vu == 0 {
		goto gQ
	}
	goto gT
gX:
	vt = *(*int32)(unsafe.Add(a, uint32(iM)+16))
	b7 = b5
	iP = iN
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = b7 + (vt + 1)
	eg = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iP
	if eg == 0 {
		goto gZ
	}
	b8 = b7 + eg
	if base.B2i32(eg < 0) != base.B2i32(b8 < b7) {
		goto gR
	}
	iR = b6 - b8
	iS = 0
	if base.B2i32(iR < b6)^base.B2i32(iS < b8) == iS {
		b7 = b8
		iP = iR
		goto g0
	}
	goto gY
gU:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	vy = *(*int32)(unsafe.Add(a, uint32(b9)+140))
	vz = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(vy+vz<<2))) = iV
	vA = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = vA + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	goto gV
q:
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if xC != 0 {
		goto g1
	}
g2:
	k = f
	goto a
gE:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	vK = Fn11126(m, vJ, 3, 232)
	a = m.M
	b = m.StepsLeft
	if vK == 0 {
		k = f
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	vM = Fn11126(m, vL, 3, 232)
	a = m.M
	b = m.StepsLeft
	if vM == 0 {
		k = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	vN = 21
	cb = *(*int32)(unsafe.Add(a, uint32(O)+20))
	iW = cb + 1
	if iW < 0 {
		goto g3
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if cb == vQ {
		goto g4
	}
	iX = iW
g5:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = iX
	vT = 25497128
	vU = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if vU&1 != 0 {
		goto g6
	}
g7:
	vW = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*uint8)(unsafe.Add(a, uint32(vW+cb))) = uint8(vN)
	iY = int32(*(*int8)(unsafe.Add(a, _consts[38])))
	if 0 <= iY {
		iZ = iY
		goto g8
	}
	vX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(vX+cb)+1)))
	iZ = vY + 2
g8:
	vZ = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	v0 = *(*int32)(unsafe.Add(a, uint32(O)+184))
	eh = vZ + (v0 - iZ)
	*(*int32)(unsafe.Add(a, uint32(O)+184)) = eh
	v1 = *(*int32)(unsafe.Add(a, uint32(O)+180))
	if uint32(v1) < uint32(eh) {
		goto g9
	}
ha:
	ei = 1
az:
	if ei == 0 {
		k = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v2 = 24
	cc = *(*int32)(unsafe.Add(a, uint32(P)+20))
	i0 = cc + 1
	if i0 < 0 {
		goto hb
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if cc == v5 {
		goto hc
	}
	i1 = i0
hd:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = i1
	v8 = 25497152
	v9 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if v9&1 != 0 {
		goto he
	}
hf:
	wb = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*uint8)(unsafe.Add(a, uint32(wb+cc))) = uint8(v2)
	i2 = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	if 0 <= i2 {
		i3 = i2
		goto hg
	}
	wc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(wc+cc)+1)))
	i3 = wd + 2
hg:
	we = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	wf = *(*int32)(unsafe.Add(a, uint32(P)+184))
	ej = we + (wf - i3)
	*(*int32)(unsafe.Add(a, uint32(P)+184)) = ej
	wg = *(*int32)(unsafe.Add(a, uint32(P)+180))
	if uint32(wg) < uint32(ej) {
		goto hh
	}
hi:
	ek = 1
aA:
	if ek == 0 {
		k = f
		goto a
	}
	i4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i4)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i4)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	wh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = wh
	j = c + 12
	wi = m.G0
	el = wi - 16
	m.G0 = el
	wj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if wj != 0 {
		goto aB
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if wk == 0 {
		goto aB
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if i5 != 0 {
		goto hj
	}
hk:
	wo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	wp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wp
	wq = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(wq)
aB:
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	wr = Fn2990(m, i7, 154, c+16)
	a = m.M
	b = m.StepsLeft
	if wr == 0 {
		ce = i6
		goto D
	}
	m.StepsLeft = b - 1
	ws = Fn2991(m, i7, el+12)
	a = m.M
	b = m.StepsLeft
	if ws == 0 {
		ce = i6
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	wt = *(*int32)(unsafe.Add(a, uint32(az)+184))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = wt
	i8 = 1
	wu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if wu != 0 {
		ce = i8
		goto D
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if wv != 0 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = az + 424
	ww = *(*int32)(unsafe.Add(a, uint32(az)+424))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ww
	*(*int32)(unsafe.Add(a, uint32(az)+424)) = c + 32
	wx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+80))
	wz = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(wz)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = wy
	ce = i8
D:
	m.G0 = el + 16
	if ce == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i9 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	ja = cf + 1
	if ja < i9 {
		goto hm
	}
	wC = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if cf == wC {
		goto hn
	}
	jb = ja
ho:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = jb
	wF = 25496960
	wG = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if wG&1 != 0 {
		goto hp
	}
hq:
	wI = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*uint8)(unsafe.Add(a, uint32(wI+cf))) = uint8(i9)
	jc = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	if 0 <= jc {
		jd = jc
		goto hr
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(wJ+cf)+1)))
	jd = wK + 2
hr:
	wL = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	wM = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	em = wL + (wM - jd)
	*(*int32)(unsafe.Add(a, uint32(Q)+184)) = em
	wN = *(*int32)(unsafe.Add(a, uint32(Q)+180))
	if uint32(wN) < uint32(em) {
		goto hs
	}
ht:
	en = 1
aC:
	if en == 0 {
		goto q
	}
	wO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	wP = Fn3050(m, wO, l1)
	a = m.M
	b = m.StepsLeft
	if wP == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	wQ = 226
	cg = *(*int32)(unsafe.Add(a, uint32(R)+20))
	je = cg + 1
	if je < 0 {
		goto hu
	}
	wT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if cg == wT {
		goto hv
	}
	jf = je
hw:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = jf
	wW = 25498768
	wX = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if wX&1 != 0 {
		goto hx
	}
hy:
	wZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*uint8)(unsafe.Add(a, uint32(wZ+cg))) = uint8(wQ)
	jg = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= jg {
		jh = jg
		goto hz
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(w0+cg)+1)))
	jh = w1 + 2
hz:
	w2 = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	w3 = *(*int32)(unsafe.Add(a, uint32(R)+184))
	eo = w2 + (w3 - jh)
	*(*int32)(unsafe.Add(a, uint32(R)+184)) = eo
	w4 = *(*int32)(unsafe.Add(a, uint32(R)+180))
	if uint32(w4) < uint32(eo) {
		goto hA
	}
hB:
	ep = 1
aD:
	if ep == 0 {
		goto q
	}
	w5 = m.G0
	am = w5 - 16
	m.G0 = am
	w6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if w6 != 0 {
		goto aE
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if w7 == 0 {
		goto aE
	}
	ji = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ji != 0 {
		goto hC
	}
hD:
	xb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	xc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xc
	xd = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(xd)
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ci == -1 {
		goto aF
	}
	jj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = -1
	m.StepsLeft = b - 1
	xe = Fn2991(m, jj, am+8)
	a = m.M
	b = m.StepsLeft
	if xe == 0 {
		goto hE
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jk = cj - ci
	jl = 0
	if base.B2i32(jk < cj)^base.B2i32(jl < ci) == jl {
		goto hF
	}
r:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	vO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vP = 1
	*(*uint8)(unsafe.Add(a, uint32(vO)+74)) = uint8(vP)
	ei = 0
	goto az
g4:
	m.StepsLeft = b - 1
	vR = Fn2959(m, O+12, 1)
	a = m.M
	b = m.StepsLeft
	if vR != 0 {
		vS = *(*int32)(unsafe.Add(a, uint32(O)+20))
		iX = vS + 1
		goto g5
	}
	ei = 0
	goto az
g6:
	vV = *(*int32)(unsafe.Add(a, uint32(O)+300))
	*(*int32)(unsafe.Add(a, uint32(O)+300)) = vV + 1
	goto g7
g9:
	*(*int32)(unsafe.Add(a, uint32(O)+180)) = eh
	goto ha
hb:
	v3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v4 = 1
	*(*uint8)(unsafe.Add(a, uint32(v3)+74)) = uint8(v4)
	ek = 0
	goto aA
hc:
	m.StepsLeft = b - 1
	v6 = Fn2959(m, P+12, 1)
	a = m.M
	b = m.StepsLeft
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(a, uint32(P)+20))
		i1 = v7 + 1
		goto hd
	}
	ek = 0
	goto aA
he:
	wa = *(*int32)(unsafe.Add(a, uint32(P)+300))
	*(*int32)(unsafe.Add(a, uint32(P)+300)) = wa + 1
	goto hf
hh:
	*(*int32)(unsafe.Add(a, uint32(P)+180)) = ej
	goto hi
hj:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	wl = *(*int32)(unsafe.Add(a, uint32(cd)+140))
	wm = *(*int32)(unsafe.Add(a, uint32(cd)+144))
	*(*int32)(unsafe.Add(a, uint32(wl+wm<<2))) = i5
	wn = *(*int32)(unsafe.Add(a, uint32(cd)+144))
	*(*int32)(unsafe.Add(a, uint32(cd)+144)) = wn + 1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	wA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	wB = 1
	*(*uint8)(unsafe.Add(a, uint32(wA)+74)) = uint8(wB)
	en = 0
	goto aC
hn:
	m.StepsLeft = b - 1
	wD = Fn2959(m, Q+12, 1)
	a = m.M
	b = m.StepsLeft
	if wD != 0 {
		wE = *(*int32)(unsafe.Add(a, uint32(Q)+20))
		jb = wE + 1
		goto ho
	}
	en = 0
	goto aC
hp:
	wH = *(*int32)(unsafe.Add(a, uint32(Q)+300))
	*(*int32)(unsafe.Add(a, uint32(Q)+300)) = wH + 1
	goto hq
hs:
	*(*int32)(unsafe.Add(a, uint32(Q)+180)) = em
	goto ht
hu:
	wR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	wS = 1
	*(*uint8)(unsafe.Add(a, uint32(wR)+74)) = uint8(wS)
	ep = 0
	goto aD
hv:
	m.StepsLeft = b - 1
	wU = Fn2959(m, R+12, 1)
	a = m.M
	b = m.StepsLeft
	if wU != 0 {
		wV = *(*int32)(unsafe.Add(a, uint32(R)+20))
		jf = wV + 1
		goto hw
	}
	ep = 0
	goto aD
hx:
	wY = *(*int32)(unsafe.Add(a, uint32(R)+300))
	*(*int32)(unsafe.Add(a, uint32(R)+300)) = wY + 1
	goto hy
hA:
	*(*int32)(unsafe.Add(a, uint32(R)+180)) = eo
	goto hB
hG:
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if xh != 0 {
		goto hH
	}
hI:
	jy = 0
	if cq == jy {
		k = jy
		goto a
	}
	goto gF
hC:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+28))
	w8 = *(*int32)(unsafe.Add(a, uint32(ch)+140))
	w9 = *(*int32)(unsafe.Add(a, uint32(ch)+144))
	*(*int32)(unsafe.Add(a, uint32(w8+w9<<2))) = ji
	xa = *(*int32)(unsafe.Add(a, uint32(ch)+144))
	*(*int32)(unsafe.Add(a, uint32(ch)+144)) = xa + 1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	goto hD
s:
	m.G0 = am + 16
	goto hG
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cm == -1 {
		goto hJ
	}
	jq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = -1
	m.StepsLeft = b - 1
	er = Fn2991(m, jq, am+12)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		cq = er
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jr = cn - cm
	js = 0
	if base.B2i32(jr < cn)^base.B2i32(js < cm) == js {
		goto hK
	}
hL:
	goto r
hE:
	cq = 0
	goto s
hF:
	xf = *(*int32)(unsafe.Add(a, uint32(jj)+16))
	ck = ci
	jm = jk
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = ck + (xf + 1)
	eq = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jm
	if eq == 0 {
		goto aF
	}
	cl = ck + eq
	if base.B2i32(eq < 0) != base.B2i32(cl < ck) {
		goto r
	}
	jo = cj - cl
	jp = 0
	if base.B2i32(jo < cj)^base.B2i32(jp < cl) == jp {
		ck = cl
		jm = jo
		goto hM
	}
	goto r
hJ:
	cq = 1
	goto s
hK:
	xg = *(*int32)(unsafe.Add(a, uint32(jq)+16))
	co = cm
	jt = jr
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = co + (xg + 1)
	es = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jt
	if es == 0 {
		cq = er
		goto s
	}
	cp = co + es
	if base.B2i32(es < 0) != base.B2i32(cp < co) {
		goto r
	}
	jv = cn - cp
	jw = 0
	if base.B2i32(jv < cn)^base.B2i32(jw < cp) == jw {
		co = cp
		jt = jv
		goto hN
	}
	goto hL
hH:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if jx != 0 {
		goto hO
	}
hP:
	xl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xm
	goto hI
hO:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	xi = *(*int32)(unsafe.Add(a, uint32(cr)+140))
	xj = *(*int32)(unsafe.Add(a, uint32(cr)+144))
	*(*int32)(unsafe.Add(a, uint32(xi+xj<<2))) = jx
	xk = *(*int32)(unsafe.Add(a, uint32(cr)+144))
	*(*int32)(unsafe.Add(a, uint32(cr)+144)) = xk + 1
	goto hP
gG:
	xo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	xp = 1
	*(*uint8)(unsafe.Add(a, uint32(xo)+74)) = uint8(xp)
	eu = 0
	goto ay
gH:
	m.StepsLeft = b - 1
	xr = Fn2959(m, S+12, 1)
	a = m.M
	b = m.StepsLeft
	if xr != 0 {
		xs = *(*int32)(unsafe.Add(a, uint32(S)+20))
		jA = xs + 1
		goto gI
	}
	eu = 0
	goto ay
gJ:
	xv = *(*int32)(unsafe.Add(a, uint32(S)+300))
	*(*int32)(unsafe.Add(a, uint32(S)+300)) = xv + 1
	goto gK
gM:
	*(*int32)(unsafe.Add(a, uint32(S)+180)) = et
	goto gN
g1:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if jD != 0 {
		goto hQ
	}
hR:
	xG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xH
	goto g2
hQ:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	xD = *(*int32)(unsafe.Add(a, uint32(ct)+140))
	xE = *(*int32)(unsafe.Add(a, uint32(ct)+144))
	*(*int32)(unsafe.Add(a, uint32(xD+xE<<2))) = jD
	xF = *(*int32)(unsafe.Add(a, uint32(ct)+144))
	*(*int32)(unsafe.Add(a, uint32(ct)+144)) = xF + 1
	goto hR
fu:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xJ = *(*int32)(unsafe.Add(a, uint32(cu)+140))
	xK = *(*int32)(unsafe.Add(a, uint32(cu)+144))
	*(*int32)(unsafe.Add(a, uint32(xJ+xK<<2))) = jE
	xL = *(*int32)(unsafe.Add(a, uint32(cu)+144))
	*(*int32)(unsafe.Add(a, uint32(cu)+144)) = xL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto fv
eP:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if jF != 0 {
		goto hS
	}
hT:
	xS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	xT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xT
	goto eQ
hS:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xP = *(*int32)(unsafe.Add(a, uint32(cv)+140))
	xQ = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	*(*int32)(unsafe.Add(a, uint32(xP+xQ<<2))) = jF
	xR = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	*(*int32)(unsafe.Add(a, uint32(cv)+144)) = xR + 1
	goto hT
eE:
	jH = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if jH != ap+44 {
		goto hU
	}
hV:
	xU = *(*int32)(unsafe.Add(a, uint32(ap)))
	xV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xV
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto eF
hU:
	m.StepsLeft = b - 1
	Fn1062(m, jH)
	a = m.M
	b = m.StepsLeft
	goto hV
eC:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+156))
	xX = *(*int32)(unsafe.Add(a, uint32(cx)+140))
	xY = *(*int32)(unsafe.Add(a, uint32(cx)+144))
	*(*int32)(unsafe.Add(a, uint32(xX+xY<<2))) = jI
	xZ = *(*int32)(unsafe.Add(a, uint32(cx)+144))
	*(*int32)(unsafe.Add(a, uint32(cx)+144)) = xZ + 1
	goto eD
dl:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	x3 = *(*int32)(unsafe.Add(a, uint32(cy)+140))
	x4 = *(*int32)(unsafe.Add(a, uint32(cy)+144))
	*(*int32)(unsafe.Add(a, uint32(x3+x4<<2))) = jJ
	x5 = *(*int32)(unsafe.Add(a, uint32(cy)+144))
	*(*int32)(unsafe.Add(a, uint32(cy)+144)) = x5 + 1
	goto dm
c4:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if jK != 0 {
		goto hW
	}
hX:
	yc = *(*int32)(unsafe.Add(a, uint32(c)+236))
	yd = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(yc))) = yd
	goto c5
hW:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+244))
	x9 = *(*int32)(unsafe.Add(a, uint32(cz)+140))
	ya = *(*int32)(unsafe.Add(a, uint32(cz)+144))
	*(*int32)(unsafe.Add(a, uint32(x9+ya<<2))) = jK
	yb = *(*int32)(unsafe.Add(a, uint32(cz)+144))
	*(*int32)(unsafe.Add(a, uint32(cz)+144)) = yb + 1
	goto hX
c6:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	yf = *(*int32)(unsafe.Add(a, uint32(cA)+140))
	yg = *(*int32)(unsafe.Add(a, uint32(cA)+144))
	*(*int32)(unsafe.Add(a, uint32(yf+yg<<2))) = jL
	yh = *(*int32)(unsafe.Add(a, uint32(cA)+144))
	*(*int32)(unsafe.Add(a, uint32(cA)+144)) = yh + 1
	goto c7
}
func Fn5225(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, Z, aa, aP, d, aQ, cU, aR, aS, D, aT, cV, aU, cW, i int32
	var w, k, p, cX, b, cY, aV, cZ, ab, aW, ac, c0, c1, c2, ad, c3 int32
	var c4, E, c5, c6, aX, c7, c8, c9, F, da, aY, ae, db, dc, af, aZ int32
	var ag, dd, de, df, ah, dg, dh, G, di, dj, a0, dk, x, a1, dl, dm int32
	var a2, dn, a3, y, ai, do, dp, H, a4, a5, a6, dq, dr, a7, ds, aj int32
	var a8, I, dt, du, a9, dv, ba, dw, q, bb, bc, bd, dx, be, dy, dz int32
	var dA, ak, bf, al, dB, dC, dD, am, dE, dF, J, dG, dH, bg, dI, an int32
	var dJ, bh, dK, dL, dM, dN, K, L, bi, bj, bk, dO, dP, ao, ap, N int32
	var dQ, r, aq, dR, g, dS, bl, dT, ar, bm, as, dU, s, t, dV, l int32
	var O, dW, bn, bo, at, dX, bp, bq, dY, br, bs, au, dZ, bt, bu, av int32
	var P, bv, aw, bw, ax, d0, u, d1, d2, ay, bx, az, d3, Q, n, d4 int32
	var by, o, R, d5, bz, bA, aA, d6, bB, bC, d7, bD, bE, aB, d8, bF int32
	var bG, z, bH, bI, bJ, bK, d9, ea, eb, A, ec, bL, ed, ee, ef, eg int32
	var f, bM, eh, ei, ej, bN, e, ek, el, bO, aC, em, en, eo, bP, ep int32
	var eq, aD, er, bQ, bR, bS, bT, es, et, aE, eu, bU, bV, bW, bX, ev int32
	var ew, aF, ex, bY, bZ, b0, aG, ey, b1, b2, b3, b4, ez, eA, S, eB int32
	var b5, b6, b7, eC, b8, b9, ca, cb, eD, eE, aH, eF, cc, cd, ce, T int32
	var eG, cf, cg, ch, eH, ci, cj, ck, cl, eI, eJ, B, eK, cm, cn, co int32
	var eL, cp, cq, cr, eM, cs, ct, cu, cv, eN, eO, h, cw, eP, eQ, eR int32
	var eS, eT, cx, eU, eV, aI, cy, eW, cz, eX, eY, v, eZ, cA, cB, cC int32
	var e0, e1, e2, e3, aJ, cD, aK, e4, e5, e6, aL, e7, e8, U, e9, fa int32
	var cE, fb, cF, cG, fc, fd, fe, ff, cH, cI, cJ, fg, fh, fi, fj, j int32
	var fk, fl, fm, fn, cK, cL, cM, fo, fp, fq, fr, fs, ft, cN int32
	var fu, cO, cP, cQ, V, C, fv, W, aM, cR, aN, cS, cT, aO, fw int64
	X = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+296))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = l0
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = fu
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aP
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aR = 8
	*(*int64)(unsafe.Add(a, uint32(X-aR))) = 4294967296
	aS = 12
	D = X - aS
	*(*int32)(unsafe.Add(a, uint32(D))) = cU + 48
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	aT = X - 16
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	cV = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(cV)+36)) = D
	aU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	cW = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	*(*int32)(unsafe.Add(a, uint32(aU)+60)) = aT
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = Y + aR
	k = Z + 24
	p = aa + 40
	cX = m.G0
	b = cX - 416
	m.G0 = b
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cY + aP
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aV)+92))
	if cZ == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	F = c9
g:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if da&32 == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aY&3 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	if ae == 0 {
		goto d
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+68)))
	if db != 1 {
		goto d
	}
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(ae)+68)) = uint8(dc)
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)+60))
	aZ = af & 3
	if 2 <= uint32(aZ) {
		goto w
	}
	ah = af & -4
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if dg&1 != 0 {
		goto x
	}
	G = ah
y:
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if di&1 != 0 {
		goto z
	}
	a0 = G
A:
	dk = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	x = dk
n:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = x
	a1 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = a1
	dl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 368
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 380
	dm = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if a2 != 0 {
		goto B
	}
	a3 = 0
C:
	y = a3 + dm
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	do = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	m.StepsLeft = c - 1
	Fn4321(m, d, l2, 8590574, b)
	a = m.M
	c = m.StepsLeft
	cO = *(*int64)(unsafe.Add(a, uint32(w)))
	if cO&-4294967296 == -498216206336 {
		goto D
	}
	m.StepsLeft = c - 1
	dp = Fn6873(m, d, w, -3, k)
	a = m.M
	c = m.StepsLeft
	H = dp
E:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = H
	a4 = d + 12
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a5
	if H == 0 {
		goto F
	}
	a6 = b + 388
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dr
	m.StepsLeft = c - 1
	Fn4323(m, d, i, l2)
	a = m.M
	c = m.StepsLeft
	a7 = 0
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	aj = ds & 3
	if aj == 2 {
		goto G
	}
	a8 = 1
	I = 0
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if dt&a8 != 0 {
		ao = a7
		ap = I
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ba = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ba | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 68
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	cP = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cP
	dw = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(dw)
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bb)
	bc = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	bd = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -64512
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = q
	dx = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d
	be = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(aj|a9 == q))
	dy = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(dy)
	m.StepsLeft = c - 1
	dz = Fn4806(m, ba)
	a = m.M
	c = m.StepsLeft
	switch dz - bb {
	case 0:
		goto H
	case 1:
		K = a8
		L = I
		goto h
	case 2:
		goto I
	default:
	}
p:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dN = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dN)
	K = 0
	L = I
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	bi = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if be != bi {
		goto J
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bd != bj {
		goto L
	}
M:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bc != bk {
		goto N
	}
O:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	ao = K
	ap = L
o:
	N = b + 364
	if uint32((ai-65)&255) <= 2 {
		goto P
	}
	if ai == 108 {
		goto Q
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = c - 1
	eT = Fn5191(m, d, N, k, p, w, base.B2i32(eS == 81))
	a = m.M
	c = m.StepsLeft
	if eT != 0 {
		goto e
	}
	j = 0
b:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+344))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cK = j
	cL = fm
	cM = fn
R:
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	fo = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(b)+380))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	m.G0 = b + 416
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(ft)+60)) = cW
	aO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = aO
	if cK != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+60))
	aW = ab & 3
	if 2 <= uint32(aW) {
		goto T
	}
	ad = ab & -4
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if c3&1 != 0 {
		goto U
	}
	E = ad
V:
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if c5&1 != 0 {
		goto W
	}
	aX = E
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	F = c7
	goto g
T:
	if aW == 3 {
		goto i
	}
	ac = ab & -4
	c0 = 0
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if c1&1 == c0 {
		F = ac
		goto g
	}
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	F = c2 & -8
	goto g
U:
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	E = c4 & -8
	goto V
W:
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	aX = c6 & -8
	goto X
w:
	if aZ == 3 {
		goto i
	}
	ag = af & -4
	dd = 0
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if de&1 == dd {
		x = ag
		goto n
	}
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	x = df & -8
	goto n
x:
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	G = dh & -8
	goto y
z:
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	a0 = dj & -8
	goto A
B:
	dn = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = dn + 33
	goto C
D:
	H = base.I32_wrap_i64(cO)
	goto E
F:
	cK = 0
	cL = a4
	cM = a5
	goto R
G:
	ao = a7
	ap = 0
	goto o
I:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dL == 0 {
		goto p
	}
	K = 0
	L = 1
	goto h
H:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+60))
	bf = ak & 3
	if 2 <= uint32(bf) {
		goto Y
	}
	am = ak & -4
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if dE&1 != 0 {
		goto Z
	}
	J = am
aa:
	dG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if dG&1 != 0 {
		goto ab
	}
	bg = J
ac:
	dI = *(*int32)(unsafe.Add(a, uint32(bg+32)))
	an = dI
q:
	dJ = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+406)) = uint16(dJ)
	bh = 1
	m.StepsLeft = c - 1
	dK = Fn4344(m, d, b+16, dA, an, du, l2, bh, b+406)
	a = m.M
	c = m.StepsLeft
	if dK != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535067, 0)
	a = m.M
	c = m.StepsLeft
	K = bh
	L = I
	goto h
Y:
	if bf == 3 {
		goto i
	}
	al = ak & -4
	dB = 0
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if dC&1 == dB {
		an = al
		goto q
	}
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	an = dD & -8
	goto q
Z:
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	J = dF & -8
	goto aa
ab:
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	bg = dH & -8
	goto ac
J:
	m.StepsLeft = c - 1
	Fn1062(m, bi)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	m.StepsLeft = c - 1
	Fn1062(m, bj)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	m.StepsLeft = c - 1
	Fn1062(m, bk)
	a = m.M
	c = m.StepsLeft
	goto O
ad:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	j = 0
	goto b
ae:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591783
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if ao == 0 {
		goto ag
	}
ah:
	j = 1
	goto b
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	r = b + 24
	V = *(*int64)(unsafe.Add(a, uint32(k)))
	C = V & -4294967296
	if C <= -489626271745 {
		goto ai
	}
	if C == -485331304448 {
		goto aj
	}
	if C != -489626271744 {
		goto j
	}
	ay = base.I32_wrap_i64(V)
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bx&8 == 0 {
		goto ak
	}
	Q = bx
	n = ay
al:
	if Q&512 == 0 {
		A = n
		goto f
	}
	if Q&2048 != 0 {
		goto am
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if by&64 != 0 {
		goto an
	}
	o = d4
ao:
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if by&1024 != 0 {
		goto ap
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	bD = (d7 + 208) & 255
	if uint32(R) < 2 {
		z = bD
		goto k
	}
	bE = bD
	aB = o + 2
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	bF = bE*10 + (d8+208)&255
	bG = aB + 2
	if uint32(bG) < uint32(o+R<<1) {
		bE = bF
		aB = bG
		goto aq
	}
	z = bF
k:
	if z < 0 {
		A = n
		goto f
	}
	bH = z
ar:
	bI = 1
	A = bH<<(uint(bI)%32) | bI
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
r:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bL = (ec - 62) & 255
	if 6 <= uint32(bL) {
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[57])))
	m.StepsLeft = c - 1
	ee = Fn6838(m, d, N, r, p, ed)
	a = m.M
	c = m.StepsLeft
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	if ee != 0 {
		goto e
	}
	j = 0
	goto b
aj:
	A = base.I32_wrap_i64(V) | 4
	goto f
l:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	j = 0
	goto b
j:
	m.StepsLeft = c - 1
	d9 = Fn6727(m, d, k, r)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		goto r
	}
	goto l
as:
	bJ = base.I32_wrap_i64(V)
	if bJ < 0 {
		goto j
	}
	bK = 1
	A = bJ<<(uint(bK)%32) | bK
	goto f
ai:
	if C == -541165879296 {
		goto as
	}
	if C != -498216206336 {
		goto j
	}
	aq = 0
	dR = m.G0
	g = dR - 16
	m.G0 = g
	fv = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 52
	dS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dS
	bl = g + 8
	m.StepsLeft = c - 1
	dT = Fn6869(m, d, 3, bl)
	a = m.M
	c = m.StepsLeft
	if dT == aq {
		u = aq
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aM = W & -4294967296
	if aM != -541165879296 {
		goto at
	}
	bw = base.I32_wrap_i64(W)
	if bw < 0 {
		goto s
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw<<(uint(ax)%32) | ax
	u = ax
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	m.G0 = g + 16
	if u == 0 {
		goto l
	}
	goto r
s:
	m.StepsLeft = c - 1
	d0 = Fn6727(m, d, bl, r)
	a = m.M
	c = m.StepsLeft
	u = d0
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(W) | 4
	u = 1
	goto c
at:
	if aM == -485331304448 {
		goto au
	}
	if aM != -489626271744 {
		goto s
	}
	ar = base.I32_wrap_i64(W)
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bm&8 == 0 {
		goto av
	}
	s = bm
	t = ar
aw:
	if s&512 == 0 {
		aw = t
		goto t
	}
	if s&2048 != 0 {
		goto ax
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if s&64 != 0 {
		goto ay
	}
	l = dV
az:
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if s&1024 != 0 {
		goto aA
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	br = (dY + 208) & 255
	if uint32(O) < 2 {
		P = br
		goto m
	}
	bs = br
	au = l + 2
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	bt = bs*10 + (dZ+208)&255
	bu = au + 2
	if uint32(bu) < uint32(l+O<<1) {
		bs = bt
		au = bu
		goto aB
	}
	av = bt
aC:
	if av < 0 {
		aw = t
		goto t
	}
	P = av
m:
	bv = 1
	aw = P<<(uint(bv)%32) | bv
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	u = 1
	goto c
av:
	m.StepsLeft = c - 1
	as = Fn6706(m, d, ar)
	a = m.M
	c = m.StepsLeft
	if as == 0 {
		u = aq
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	s = dU
	t = as
	goto aw
ax:
	P = int32(uint32(s) >> 16)
	goto m
ay:
	l = t + 8
	goto az
aA:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bn = (dW - 48) & 255
	if uint32(O) < 2 {
		P = bn
		goto m
	}
	bo = bn
	at = l + 1
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bp = bo*10 + (dX-48)&255
	bq = at + 1
	if uint32(bq) < uint32(l+O) {
		bo = bp
		at = bq
		goto aD
	}
	av = bp
	goto aC
ak:
	m.StepsLeft = c - 1
	az = Fn6706(m, d, ay)
	a = m.M
	c = m.StepsLeft
	if az == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	Q = d3
	n = az
	goto al
am:
	bH = int32(uint32(Q) >> 16)
	goto ar
an:
	o = n + 8
	goto ao
ap:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bz = (d5 - 48) & 255
	if uint32(R) < 2 {
		z = bz
		goto k
	}
	bA = bz
	aA = o + 1
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bB = bA*10 + (d6-48)&255
	bC = aA + 1
	if uint32(bC) < uint32(o+R) {
		bA = bB
		aA = bC
		goto aE
	}
	z = bB
	goto k
Q:
	cR = *(*int64)(unsafe.Add(a, uint32(k)))
	f = base.I32_wrap_i64(cR)
	if f == 2147483647 {
		goto aF
	}
	aN = *(*int64)(unsafe.Add(a, uint32(p)))
	eh = base.B2i32(aN&-4294967296 == -506806140928)
	if eh&base.B2i32(base.I32_wrap_i64(aN) != 1) != 0 {
		goto ae
	}
	if aN&-4294967296 == -506806140928 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 48
	ej = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ej
	if 0 <= f {
		goto aH
	}
	e = b + 406
	if uint32(f) <= 999999 {
		goto aI
	}
	if uint32(f) <= 99999999 {
		goto aJ
	}
	aH = base.I32_div_u_s(f, int32(100000000))
	if uint32(f) <= 999999999 {
		goto aK
	}
	B = 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(B)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(eK)
	cm = f - aH*100000000
	cn = 1000000
	co = base.I32_div_u_s(cm, cn)
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(co<<(uint(B)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(eL)
	cp = cm - co*cn
	cq = 10000
	cr = base.I32_div_u_s(cp, cq)
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<(uint(B)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eM)
	cs = cp - cr*cq
	ct = 65535
	cu = 100
	cv = base.I32_div_u_s(cs&ct, cu)
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<(uint(B)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(eN)
	eO = int32(*(*uint16)(unsafe.Add(a, uint32((cs-cv*cu)&ct<<(uint(B)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(eO)
	h = b + 416
a:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	m.StepsLeft = c - 1
	cw = Fn6707(m, d, e, h-e, b+392)
	a = m.M
	c = m.StepsLeft
	if cw == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
aL:
	m.StepsLeft = c - 1
	eP = Fn6838(m, d, N, b+24, p, 1)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if eP != 0 {
		goto e
	}
	j = 0
	goto b
aF:
	bM = 0
	m.StepsLeft = c - 1
	Fn11038(m, d, 27, bM, 1)
	a = m.M
	c = m.StepsLeft
	j = bM
	goto b
aG:
	m.StepsLeft = c - 1
	ei = Fn1146(m, d, N, (cR+1)&4294967295)
	a = m.M
	c = m.StepsLeft
	if ei != 0 {
		goto e
	}
	j = 0
	goto b
aH:
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f<<(uint(bN)%32) | bN
	goto aL
aI:
	if uint32(f) <= 9999 {
		goto aM
	}
	aD = base.I32_div_u_s(f, int32(10000))
	if uint32(f) <= 99999 {
		goto aN
	}
	aE = 1
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(aE)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(eu)
	bU = f - aD*10000
	bV = 65535
	bW = 100
	bX = base.I32_div_u_s(bU&bV, bW)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<(uint(aE)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ev)
	ew = int32(*(*uint16)(unsafe.Add(a, uint32((bU-bX*bW)&bV<<(uint(aE)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ew)
	h = b + 412
	goto a
aM:
	if uint32(f) <= 99 {
		goto aO
	}
	bO = f & 65535
	aC = base.I32_div_u_s(bO, int32(100))
	if uint32(f) <= 999 {
		goto aP
	}
	bP = 1
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(bP)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ep)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32((f-aC*100)&65535<<(uint(bP)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(eq)
	h = b + 410
	goto a
aO:
	if !(uint32(f) <= 9) {
		el = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[58]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(el)
		h = b + 408
		goto a
	}
	ek = f | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ek)
	h = b + 407
	goto a
aP:
	em = aC | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(em)
	en = base.I32_rem_u_s(bO, int32(100))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(eo)
	h = b + 409
	goto a
aN:
	er = aD | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(er)
	bQ = base.I32_rem_u_s(f, int32(10000))
	bR = 100
	bS = base.I32_div_u_s(bQ, bR)
	bT = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<(uint(bT)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(es)
	et = int32(*(*uint16)(unsafe.Add(a, uint32((bQ-bS*bR)&65535<<(uint(bT)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(et)
	h = b + 411
	goto a
aJ:
	aF = base.I32_div_u_s(f, int32(1000000))
	if !(uint32(f) <= 9999999) {
		S = 1
		eB = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(S)%32))+uint32(_consts[58]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(eB)
		b5 = f - aF*1000000
		b6 = 10000
		b7 = base.I32_div_u_s(b5, b6)
		eC = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<(uint(S)%32))+uint32(_consts[58]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(eC)
		b8 = b5 - b7*b6
		b9 = 65535
		ca = 100
		cb = base.I32_div_u_s(b8&b9, ca)
		eD = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<(uint(S)%32))+uint32(_consts[58]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eD)
		eE = int32(*(*uint16)(unsafe.Add(a, uint32((b8-cb*ca)&b9<<(uint(S)%32))+uint32(_consts[58]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(eE)
		h = b + 414
		goto a
	}
	ex = aF + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ex)
	bY = base.I32_rem_u_s(f, int32(1000000))
	bZ = 10000
	b0 = base.I32_div_u_s(bY, bZ)
	aG = 1
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<(uint(aG)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(ey)
	b1 = bY - b0*bZ
	b2 = 65535
	b3 = 100
	b4 = base.I32_div_u_s(b1&b2, b3)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<(uint(aG)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32((b1-b4*b3)&b2<<(uint(aG)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(eA)
	h = b + 413
	goto a
aK:
	eF = aH | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eF)
	cc = base.I32_rem_u_s(f, int32(100000000))
	cd = 1000000
	ce = base.I32_div_u_s(cc, cd)
	T = 1
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<(uint(T)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(eG)
	cf = cc - ce*cd
	cg = 10000
	ch = base.I32_div_u_s(cf, cg)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<(uint(T)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(eH)
	ci = cf - ch*cg
	cj = 65535
	ck = 100
	cl = base.I32_div_u_s(ci&cj, ck)
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<(uint(T)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(eI)
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32((ci-cl*ck)&cj<<(uint(T)%32))+uint32(_consts[58]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+7)) = uint16(eJ)
	h = b + 415
	goto a
ag:
	m.StepsLeft = c - 1
	Fn4323(m, d, i, l2)
	a = m.M
	c = m.StepsLeft
	cx = 1
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	aI = eV & 3
	if ap&((eU^cx)&base.B2i32(aI != 2)) == 0 {
		j = cx
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cz = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cz | 4
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	cS = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cS
	eY = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(eY)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -64512
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = v
	eZ = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(eZ)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	cA = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(aI|cy == v))
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(e0)
	m.StepsLeft = c - 1
	e1 = Fn4821(m, cz, b+352)
	a = m.M
	c = m.StepsLeft
	switch e1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
u:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	ff = fe + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(ff)
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	cH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cC != cH {
		goto aT
	}
aU:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cB != cI {
		goto aV
	}
aW:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cA != cJ {
		goto aX
	}
aY:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	goto ah
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8531279
	goto u
aR:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	cD = aJ & 3
	if 2 <= uint32(cD) {
		goto aZ
	}
	aL = aJ & -4
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	if e7&1 != 0 {
		goto a0
	}
	U = aL
a1:
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if e9&1 != 0 {
		goto a2
	}
	cE = U
a3:
	fb = *(*int32)(unsafe.Add(a, uint32(cE+32)))
	cF = fb
a4:
	cG = cF
a5:
	fc = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+406)) = uint16(fc)
	m.StepsLeft = c - 1
	fd = Fn4344(m, d, b+16, e3, cG, e2, l2, 1, b+406)
	a = m.M
	c = m.StepsLeft
	if fd != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535067, 0)
	a = m.M
	c = m.StepsLeft
	goto aS
a6:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if cD == 3 {
		goto a6
	}
	aK = aJ & -4
	e4 = 0
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if e5&1 == e4 {
		cF = aK
		goto a4
	}
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	cG = e6 & -8
	goto a5
a0:
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	U = e8 & -8
	goto a1
a2:
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	cE = fa & -8
	goto a3
aT:
	m.StepsLeft = c - 1
	Fn1062(m, cH)
	a = m.M
	c = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = c - 1
	Fn1062(m, cI)
	a = m.M
	c = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = c - 1
	Fn1062(m, cJ)
	a = m.M
	c = m.StepsLeft
	goto aY
S:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fw = *(*int64)(unsafe.Add(a, uint32(cN)+72))
	*(*int64)(unsafe.Add(a, uint32(cN)+72)) = -523986010112
	m.StepsLeft = c
	return fw
}
func Fn5234(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, aj, g, ak, bI, al, am, w, an, bJ, ao, bK, p, ap, bL int32
	var bM, d, bN, aq, bO, F, ar, G, bP, bQ, bR, H, bS, bT, x, bU int32
	var bV, as, bW, bX, bY, y, at, bZ, au, I, b0, b1, b2, b3, J, av int32
	var K, b4, b5, b6, L, b7, b8, z, b9, ca, aw, cb, A, cc, cd, ax int32
	var ce, ay, cf, az, aA, cg, ch, b, ci, cj, j, aB, aC, aD, ck, aE int32
	var aF, cl, cm, N, aG, l, cn, B, aH, O, co, cp, P, cq, cr, cs int32
	var aI, ct, cu, Q, cv, cw, aJ, cx, cy, cz, cA, cB, k, cC, cD, cE int32
	var cF, cG, aK, cH, cI, cJ, cK, aL, cL, n, aM, cM, cN, cO, aN, cP int32
	var cQ, cR, aO, cS, cT, R, cU, cV, cW, aP, cX, cY, cZ, c0, c1, S int32
	var c2, aQ, c3, c4, c5, aR, c6, c7, c8, aS, c9, da, T, db, dc, dd int32
	var aT, de, df, dg, dh, di, aU, aV, aW, dj, dk, dl, aX, dm, dn, do int32
	var aY, dp, dq, U, dr, ds, dt, aZ, du, a0, dv, dw, a1, dx, o, dy int32
	var e, dz, V, W, q, r, C, dA, a2, a3, dB, h, X, dC, dD, dE int32
	var dF, a4, dG, dH, i, a5, dI, a6, dJ, a7, dK, dL, dM, dN, a8, a9 int32
	var dO, Y, Z, dP, dQ, dR, s, dS, dT, aa, dU, f, ab, dV, ac, ba int32
	var ad, dW, ae, bb, af, dX, dY, bc, dZ, d0, d1, d2, d3, bd, be, bf int32
	var d4, d5, d6, bg, d7, d8, d9, bh, ea, eb, ag, ec, ed, ee, bi, ef int32
	var eg, eh, ei, ej, bj, ek, bk, bl, el, em, en, bm, eo, ep, eq, bn int32
	var er, es, ah, et, eu, ev, bo, ew, bp, ex, ey, ez, bq, eA, eB, eC int32
	var eD, t, u, v, br, eE, bs, eF, bt, bu, eG, eH, eI, bv, eJ, eK int32
	var eL, bw, eM, eN, ai, eO, eP, eQ, bx, eR, by, eS, eT, eU, eV, eW int32
	var bz, eX, eY, eZ, bA, bB, bC, e0, e1, e2, e3, e4, e5, e6, bD int32
	var bE, bF, bG, bH, e7 int64
	_ = dZ
	D = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = l0
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aj
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	al = 8
	*(*int64)(unsafe.Add(a, uint32(D-al))) = 4294967296
	am = 12
	w = D - am
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 48
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	an = D - 16
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+132))
	*(*int32)(unsafe.Add(a, uint32(bJ)+36)) = w
	ao = *(*int32)(unsafe.Add(a, uint32(g)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	*(*int32)(unsafe.Add(a, uint32(ao)+60)) = an
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = E + al
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bM = m.G0
	d = bM - 352
	m.G0 = d
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bN + aj
	aq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	if bO == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	y = bY
e:
	at = l2 + 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bZ&32 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if au&3 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if I == 0 {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+68)))
	if b0 != 1 {
		goto c
	}
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+68)) = uint8(b1)
c:
	m.StepsLeft = c - 1
	Fn4321(m, g, l2, 8481247, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4323(m, g, p, l2)
	a = m.M
	c = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if b2&3 == 2 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if b3&1 != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+60))
	av = J & 3
	if 2 <= uint32(av) {
		goto l
	}
	L = J & -4
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if b7&1 != 0 {
		goto m
	}
	z = L
n:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if b9&1 != 0 {
		goto o
	}
	aw = z
p:
	cb = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	A = cb
h:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = g + 16
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = A
	cd = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if ax != 0 {
		goto q
	}
	ay = 0
r:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	aA = 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aA))))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+68))
	b = d + aA
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = b | 4
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bE = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = bE
	cj = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(cj)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = j
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = bF
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ch
	aC = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	aD = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = j
	ck = 20
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = ay + cd
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	aE = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aE
	aF = cg & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(az|aF == j))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+306)))
	if cl != aB {
		o = j
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bG = *(*int64)(unsafe.Add(a, uint32(cm)))
	if bG&-4294967296 != -498216206336 {
		o = j
		goto b
	}
	N = base.I32_wrap_i64(bG)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	l = 0
	cn = m.G0
	B = cn - 16
	m.G0 = B
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if co != 25358736 {
		k = l
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = cp - 16
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cq != cr {
		k = l
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs&128 != 0 {
		k = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aI)+968))
	if ct != 0 {
		k = l
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(cu+56)))
	cv = *(*int32)(unsafe.Add(a, uint32(Q)+872))
	if aH == cv {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if cw == 0 {
		k = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if aJ == 0 {
		k = l
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cx != aJ {
		k = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[59])))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	m.StepsLeft = c - 1
	Fn6986(m, B+8, N, cA|4)
	a = m.M
	c = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	k = base.B2i32(cB == 0)
a:
	m.G0 = B + 16
	if k == 0 {
		o = j
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+976))
	if cD != 0 {
		o = j
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+88))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aK = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if cF != cJ {
		o = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK + aL
	cL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL + aL
	n = d + 32
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aM == cM {
		goto t
	}
	aN = aM
u:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+cP))) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = cR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	R = aO
v:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cU == R {
		goto w
	}
	aP = R
x:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+cX))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + 1
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1 + 1
	S = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, S)
	a = m.M
	c = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = c - 1
	Fn11169(m, b, S, c2, 4, S, 20)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aQ == c3 {
		goto z
	}
	aR = aQ
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = 98
	*(*uint8)(unsafe.Add(a, uint32(aR+c6))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	T = aS
B:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if db == T {
		goto C
	}
	aT = T
D:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+de))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + 1
E:
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di + aU
	aV = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, aV)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11172(m, b, aU, aV, 26)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == dj {
		goto F
	}
	aX = aW
G:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dn = 45
	*(*uint8)(unsafe.Add(a, uint32(aX+dm))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = do + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	U = aY
H:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dr == U {
		goto I
	}
	aZ = U
J:
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+du))) = uint8(a0)
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + a0
K:
	a1 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx + a1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8398699
	o = a1
b:
	if o != 0 {
		goto i
	}
	dy = m.G0
	e = dy - 32
	m.G0 = e
	dz = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bH = *(*int64)(unsafe.Add(a, uint32(dz)))
	if bH&-4294967296 == -498216206336 {
		goto L
	}
	br = 0
M:
	m.G0 = e + 32
	if br != 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eE + bs
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eF + bs
	bt = d + 32
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bu == eG {
		goto N
	}
	bv = bu
O:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eK = 62
	*(*uint8)(unsafe.Add(a, uint32(bv+eJ))) = uint8(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = eL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	ai = bw
P:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eO == ai {
		goto Q
	}
	bx = ai
R:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(bx+eR))) = uint8(by)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS + by
S:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8514284
	eU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU + 1
i:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+344))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+350)) = uint16(bz)
	m.StepsLeft = c - 1
	eX = Fn4344(m, g, b, eW, eV, cf, l2, 1, d+350)
	a = m.M
	c = m.StepsLeft
	if eX == bz {
		goto T
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	eZ = eY + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(eZ)
U:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bA = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if aE != bA {
		goto V
	}
W:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if aD != bB {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aC != bC {
		goto Z
	}
aa:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+336))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
g:
	m.StepsLeft = c - 1
	e4 = Fn5183(m, g, ap, bL+72)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 352
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(e6)+60)) = bK
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -523986010112
	if e4 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
k:
	F = *(*int32)(unsafe.Add(a, uint32(p)+60))
	ar = F & 3
	if 2 <= uint32(ar) {
		goto ac
	}
	H = F & -4
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bS&1 != 0 {
		goto ad
	}
	x = H
ae:
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if bU&1 != 0 {
		goto af
	}
	as = x
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(as+32)))
	y = bW
	goto e
ah:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if ar == 3 {
		goto ah
	}
	G = F & -4
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bQ&1 == bP {
		y = G
		goto e
	}
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	y = bR & -8
	goto e
ad:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	x = bT & -8
	goto ae
af:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	as = bV & -8
	goto ag
ai:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if av == 3 {
		goto ai
	}
	K = J & -4
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if b5&1 == b4 {
		A = K
		goto h
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	A = b6 & -8
	goto h
m:
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	z = b8 & -8
	goto n
o:
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	aw = ca & -8
	goto p
q:
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ce + 33
	goto r
s:
	k = 1
	goto a
aj:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = cT
	goto v
t:
	m.StepsLeft = c - 1
	cN = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cN == 0 {
		goto aj
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = cO
	goto u
ak:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c0)
	goto y
w:
	m.StepsLeft = c - 1
	cV = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cV == 0 {
		goto ak
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = cW
	goto x
al:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = da
	goto B
z:
	m.StepsLeft = c - 1
	c4 = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c4 == 0 {
		goto al
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aR = c5
	goto A
am:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dh)
	goto E
C:
	m.StepsLeft = c - 1
	dc = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dc == 0 {
		goto am
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = dd
	goto D
an:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = dq
	goto H
F:
	m.StepsLeft = c - 1
	dk = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		goto an
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = dl
	goto G
ao:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dw)
	goto K
I:
	m.StepsLeft = c - 1
	ds = Fn11088(m, n, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		goto ao
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = dt
	goto J
L:
	V = base.I32_wrap_i64(bH)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+288))
	q = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = e + 20
	r = W + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	C = 0
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	a2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(a3 != 25454128)&base.B2i32(a3 != 25454104) != 0 {
		t = C
		u = q
		v = r
		goto d
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if dB&23 != 0 {
		t = C
		u = q
		v = r
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+288))
	X = *(*int32)(unsafe.Add(a, uint32(h)+88))
	dC = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if X != dC {
		t = C
		u = q
		v = r
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(X)+984))
	if dD != 0 {
		t = C
		u = q
		v = r
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(X)+72))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+56)))
	a4 = *(*int32)(unsafe.Add(a, uint32(dF)+872))
	if a4 != 0 {
		goto ap
	}
	dH = m.G0
	i = dH - 16
	m.G0 = i
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(dI+56)))
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	if dJ != 0 {
		goto aq
	}
	a7 = a5 + 72
	m.StepsLeft = c - 1
	dK = Fn6632(m, h, a7, 4, 1)
	a = m.M
	c = m.StepsLeft
	if dK == 0 {
		goto ar
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a7)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+56)))
	a8 = dN
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 12
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dO
	Y = 0
	if a9 == Y {
		s = Y
		goto f
	}
	m.StepsLeft = c - 1
	Z = Fn1187(m, h, i+12)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		s = Y
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+88))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+56)))
	*(*int32)(unsafe.Add(a, uint32(dR)+872)) = Z
	s = Z
f:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 20
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dU
	if s != 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	ab = f + 1104
	dV = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if ab == dV {
		goto at
	}
au:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	ad = f + 1128
	dW = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if ad == dW {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	bq = 0
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = bq
	u = eD
	v = eC
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	br = t
	goto M
j:
	af = 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX + af
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY + af
	bc = 0
	m.StepsLeft = c - 1
	dZ = Fn11174(m, b, bc, bc)
	a = m.M
	c = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 == 25454128 {
		goto ay
	}
	bd = 11
az:
	m.StepsLeft = c - 1
	Fn11171(m, b, 0, bd, 25)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11171(m, b, 0, 23, 99)
	a = m.M
	c = m.StepsLeft
	be = d + 32
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf == d4 {
		goto aA
	}
	bg = bf
aB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d8 = 100
	*(*uint8)(unsafe.Add(a, uint32(bg+d7))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	ag = bh
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ec == ag {
		goto aD
	}
	bi = ag
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+ef))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh + 1
aF:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej + 1
	bj = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, bj)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11172(m, b, 2, bj, 26)
	a = m.M
	c = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = d + 32
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bl == el {
		goto aG
	}
	bm = bl
aH:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = 199
	*(*uint8)(unsafe.Add(a, uint32(bm+eo))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = eq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	ah = bn
aI:
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if et == ah {
		goto aJ
	}
	bo = ah
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(bo+ew))) = uint8(bp)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + bp
aL:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(ek), 3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8432817
	bq = af
	goto ax
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h + 20
	dG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dG
	goto j
aq:
	a8 = a6
	goto as
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 12
	dL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dL
	s = 0
	goto f
at:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	ac = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = ac + 3936
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+3940)) = ab
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = ae + 3816
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = ad
	goto aw
ay:
	bd = 10
	goto az
aM:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = eb
	goto aC
aA:
	m.StepsLeft = c - 1
	d5 = Fn11088(m, be, 1, 64)
	a = m.M
	c = m.StepsLeft
	if d5 == 0 {
		goto aM
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = d6
	goto aB
aN:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ei)
	goto aF
aD:
	m.StepsLeft = c - 1
	ed = Fn11088(m, be, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ed == 0 {
		goto aN
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = ee
	goto aE
aO:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = es
	goto aI
aG:
	m.StepsLeft = c - 1
	em = Fn11088(m, bk, 1, 64)
	a = m.M
	c = m.StepsLeft
	if em == 0 {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = en
	goto aH
aP:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ey)
	goto aL
aJ:
	m.StepsLeft = c - 1
	eu = Fn11088(m, bk, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eu == 0 {
		goto aP
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = ev
	goto aK
aQ:
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = eN
	goto P
N:
	m.StepsLeft = c - 1
	eH = Fn11088(m, bt, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eH == 0 {
		goto aQ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = eI
	goto O
aR:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eT)
	goto S
Q:
	m.StepsLeft = c - 1
	eP = Fn11088(m, bt, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eP == 0 {
		goto aR
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = eQ
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8481247
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	m.StepsLeft = c - 1
	Fn1062(m, bB)
	a = m.M
	c = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn1062(m, bC)
	a = m.M
	c = m.StepsLeft
	goto aa
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e7 = *(*int64)(unsafe.Add(a, uint32(bD)+72))
	*(*int64)(unsafe.Add(a, uint32(bD)+72)) = -523986010112
	m.StepsLeft = c
	return e7
}
func Fn6132(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ab, bE, c, bF, f, bG, ac, ad, q, bH, bI, ae, bJ, bK, bL, bM int32
	var g, af, J, bN, bO, ag, bP, bQ, bR, bS, bT, bU, bV, bW, bX, u int32
	var ah, ai, aj, R, bY, ak, bZ, b, al, b0, b1, am, an, ao, b2, b3 int32
	var ap, b4, aq, K, ar, v, as, at, au, av, b5, b6, j, w, b7, aw int32
	var ax, ay, x, az, aA, b8, b9, aB, aC, L, y, aD, z, S, aE, aF int32
	var aG, aH, ca, N, aI, aJ, cb, aK, cc, k, aL, aM, e, r, s, aN int32
	var aO, A, aP, cd, aQ, t, ce, cf, aR, cg, ch, ci, cj, h, aS, O int32
	var ck, cl, aT, cm, cn, co, cp, cq, cr, cs, ct, cu, B, aU, aV, aW int32
	var T, cv, aX, cw, i, cx, aY, cy, cz, aZ, cA, a0, a1, a2, a3, a4 int32
	var a5, cB, cC, U, a6, a7, a8, V, W, a9, X, cD, l, cE, cF int32
	var ba, cG, n, P, C, bb, bc, bd, be, bf, bg, cH, o, Y, Q, D float64
	var bh, bi, bj, bk, bl, bm, bn, cI, p, E, F, bo, bp, bq, br, bs float64
	var bt float64
	var bu, bv, bw, G, Z, H, aa, bx, by, I, bz, bA, bB, cJ, bC, bD int64
	var cK int64
	ab = 0
	ba = float64(0)
	bE = m.G0
	c = bE - 32
	m.G0 = c
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(bF-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	ad = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ad != 0 {
		b = ad
		goto e
	}
	q = 0
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH-16))))
	if bI&8 != 0 {
		g = q
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bu&-4294967296 == -515396075520 {
		g = q
		goto a
	}
	ae = base.I32_wrap_i64(bu)
	if ae == 0 {
		g = q
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(bv&8 == 0) == 0 {
		goto t
	}
	if bv&16 == 0 {
		g = q
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bJ != 0 {
		g = q
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bK != 0 {
		g = q
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bL != 0 {
		g = 1
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	g = base.B2i32(bM != 0)
a:
	af = g
u:
	if af != 0 {
		goto v
	}
	J = 0
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN-16))))
	if bO&8 == J {
		b = J
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 25489056 {
		b = J
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bS == 0 {
		b = J
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)+8))))
	bV = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	u = *(*int32)(unsafe.Add(a, uint32(bX)))
	if base.B2i32(uint32(u) < 25493792)|base.B2i32(25494656 <= uint32(u)) != 0 {
		goto w
	}
	ah = 25494368
	if uint32(u) < uint32(ah) {
		goto x
	}
	ai = ah
y:
	if uint32(u) < 25494080 {
		goto z
	}
	aj = ai
A:
	R = base.I32_div_s(u-aj, int32(24))
	if base.B2i32(14 < uint32(R))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(R)%32))&1 == 0) != 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[61])))
	ak = bY
C:
	bZ = base.I32_div_u_s(bU-bV, ak)
	b = bZ
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	am = *(*int32)(unsafe.Add(a, uint32(b1)))
	if base.B2i32(uint32(am) < 25494080)|base.B2i32(25494368 <= uint32(am)) != 0 {
		goto D
	}
	an = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 603, an, 1)
	a = m.M
	d = m.StepsLeft
	l = an
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	m.G0 = c + 32
	m.StepsLeft = d
	return l
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599187
	base.Wasm_trap_unreachable()
	for {
	}
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != 0 {
		goto F
	}
	aw = al
	ax = ab
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	aM = b
	e = aw
	r = ab
	s = ax
H:
	aN = b - s
	aO = aM - r
	if uint32(aN) < uint32(aO) {
		goto I
	}
	A = aO
J:
	if A != 0 {
		goto K
	}
	aP = e
L:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cd-16))) = base.I64_extend_i32_u(aP) | -498216206336
o:
	l = 1
	goto c
v:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 != 0 {
		goto g
	}
	bw = *(*int64)(unsafe.Add(a, uint32(ao+16)))
	if bw&-4294967296 == -515396075520 {
		goto g
	}
	ap = base.I32_wrap_i64(bw)
	if ap == 0 {
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+40))))
	if b4&8 != 0 {
		aq = 602
		goto M
	}
g:
	aq = 605
M:
	m.StepsLeft = d - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	d = m.StepsLeft
	l = 0
	goto c
t:
	af = 1
	goto u
B:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = 1
	goto C
x:
	ai = 25494080
	goto y
z:
	aj = 25493792
	goto A
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aQ != 0 {
		i = aQ
		goto f
	}
	t = 0
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce-16))))
	if cf&8 != 0 {
		h = t
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bA&-4294967296 == -515396075520 {
		h = t
		goto b
	}
	aR = base.I32_wrap_i64(bA)
	if aR == 0 {
		h = t
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(aR+40)))
	if base.B2i32(bB&8 == 0) == 0 {
		goto N
	}
	if bB&16 == 0 {
		h = t
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cg != 0 {
		h = t
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ch != 0 {
		h = t
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if ci != 0 {
		h = 1
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	h = base.B2i32(cj != 0)
b:
	aS = h
O:
	if aS != 0 {
		goto P
	}
	O = 0
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck-16))))
	if cl&8 == O {
		i = O
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 25489056 {
		i = O
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cp == 0 {
		i = O
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cq)+8))))
	cs = *(*int32)(unsafe.Add(a, uint32(e+32)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	B = *(*int32)(unsafe.Add(a, uint32(cu)))
	if base.B2i32(uint32(B) < 25493792)|base.B2i32(25494656 <= uint32(B)) != 0 {
		goto Q
	}
	aU = 25494368
	if uint32(B) < uint32(aU) {
		goto R
	}
	aV = aU
S:
	if uint32(B) < 25494080 {
		goto T
	}
	aW = aV
U:
	T = base.I32_div_s(B-aW, int32(24))
	if base.B2i32(14 < uint32(T))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(T)%32))&1 == 0) != 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[61])))
	aX = cv
W:
	cw = base.I32_div_u_s(cr-cs, aX)
	i = cw
f:
	if uint32(b) <= uint32(i) {
		a4 = A
		goto p
	}
	if base.B2i32(uint32(s) < uint32(i))&base.B2i32(uint32(r) < uint32(i)) != 0 {
		goto X
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(cx-16))) = cJ | -498216206336
	goto o
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	aa = H & -4294967296
	if aa == -523986010112 {
		L = j
		y = 0
		goto h
	}
	if aa == -541165879296 {
		goto Z
	}
	if uint64(H) < 18446743528248705024 {
		goto aa
	}
	if aa != -489626271744 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))))
	if aA&2048 == 0 {
		goto q
	}
	D = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
i:
	bh = base.F64_convert_i32_u(b)
	if base.F64_lt(bh, D) != 0 {
		goto ab
	}
	bi = D
ac:
	bm = bi
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = b9
	y = base.I32_trunc_sat_f64_u(bm)
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	if uint32(L) < 3 {
		k = b
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	by = bx & -4294967296
	if by == -523986010112 {
		k = b
		goto d
	}
	if by == -541165879296 {
		goto ae
	}
	aG = 16
	aH = aD + aG
	bn = float64(0)
	ca = m.G0
	N = ca - aG
	m.G0 = N
	I = *(*int64)(unsafe.Add(a, uint32(aH)))
	bz = I & -4294967296
	if bz == -541165879296 {
		goto af
	}
	if uint64(I) < 18446743528248705024 {
		goto ag
	}
	if bz != -489626271744 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I))))
	if aI&2048 == 0 {
		goto r
	}
	F = base.F64_convert_i32_u(int32(uint32(aI) >> 16))
j:
	bo = base.F64_convert_i32_u(b)
	if base.F64_lt(bo, F) != 0 {
		goto ah
	}
	bp = F
ai:
	bt = bp
aj:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = base.I32_trunc_sat_f64_u(bt)
	aK = 1
ak:
	m.G0 = N + 16
	if aK == 0 {
		l = 0
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = cc
d:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k) < uint32(y) {
		aP = aL
		goto L
	}
	aM = k
	e = aL
	r = y
	s = w
	goto H
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(ar)))
	Z = G & -4294967296
	if Z == -523986010112 {
		j = K
		w = 0
		goto k
	}
	if Z == -541165879296 {
		goto al
	}
	if uint64(G) < 18446743528248705024 {
		goto am
	}
	if Z != -489626271744 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G))))
	if av&2048 == 0 {
		goto s
	}
	C = base.F64_convert_i32_u(int32(uint32(av) >> 16))
l:
	bb = base.F64_convert_i32_u(b)
	if base.F64_lt(bb, C) != 0 {
		goto an
	}
	bc = C
ao:
	bg = bc
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = b6
	w = base.I32_trunc_sat_f64_u(bg)
k:
	if 1 < uint32(j) {
		goto Y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = b7
	ax = w
	goto G
al:
	v = base.I32_wrap_i64(G)
	if 0 <= v {
		goto aq
	}
	at = 0
	if uint32(at-v) <= uint32(b) {
		goto ar
	}
	au = at
as:
	j = K
	w = au
	goto k
aq:
	if uint32(b) < uint32(v) {
		goto at
	}
	as = v
au:
	j = K
	w = as
	goto k
at:
	as = b
	goto au
ar:
	au = v + b
	goto as
av:
	bd = float64(0)
	be = base.F64_add(P, base.F64_convert_i32_u(b))
	if base.F64_lt(be, bd) != 0 {
		goto aw
	}
	bf = be
ax:
	bg = bf
	goto ap
ay:
	l = 0
	goto c
am:
	n = base.F64_reinterpret_i64(G)
az:
	if base.F64_eq(n, float64(0)) != 0 {
		C = ba
		goto l
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		goto aA
	}
	P = base.F64_add(base.F64_trunc(n), float64(0))
aB:
	if base.F64_ge(P, float64(0)) == 0 {
		goto av
	}
	C = P
	goto l
s:
	m.StepsLeft = d - 1
	b5 = Fn1672(m, l0, ar, c+24)
	a = m.M
	d = m.StepsLeft
	if b5 == 0 {
		goto ay
	}
	cG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	n = cG
	goto az
aA:
	if base.F64_eq(n, n) != 0 {
		P = n
		goto aB
	}
	C = ba
	goto l
an:
	bc = bb
	goto ao
aw:
	bf = bd
	goto ax
aC:
	aB = 0
	if uint32(aB-x) <= uint32(b) {
		goto aD
	}
	aC = aB
aE:
	L = j
	y = aC
	goto h
Z:
	x = base.I32_wrap_i64(H)
	if x < 0 {
		goto aC
	}
	if uint32(b) < uint32(x) {
		goto aF
	}
	az = x
aG:
	L = j
	y = az
	goto h
aF:
	az = b
	goto aG
aH:
	bj = float64(0)
	bk = base.F64_add(Q, base.F64_convert_i32_u(b))
	if base.F64_lt(bk, bj) != 0 {
		goto aI
	}
	bl = bk
aJ:
	bm = bl
	goto ad
aK:
	l = 0
	goto c
aa:
	o = base.F64_reinterpret_i64(H)
aL:
	Y = float64(0)
	if base.F64_eq(o, Y) != 0 {
		D = Y
		goto i
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		goto aM
	}
	Q = base.F64_add(base.F64_trunc(o), float64(0))
aN:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto aH
	}
	D = Q
	goto i
q:
	m.StepsLeft = d - 1
	b8 = Fn1672(m, l0, ay+8, c+24)
	a = m.M
	d = m.StepsLeft
	if b8 == 0 {
		goto aK
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+24))
	o = cH
	goto aL
aM:
	if base.F64_eq(o, o) != 0 {
		Q = o
		goto aN
	}
	D = Y
	goto i
ab:
	bi = bh
	goto ac
aI:
	bl = bj
	goto aJ
aD:
	aC = x + b
	goto aE
ae:
	z = base.I32_wrap_i64(bx)
	if 0 <= z {
		goto aO
	}
	if uint32(0-z) <= uint32(b) {
		goto aP
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	k = aF
	goto d
aO:
	if uint32(b) < uint32(z) {
		goto aQ
	}
	S = z
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	k = S
	goto d
aQ:
	S = b
	goto aR
aP:
	aE = z + b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	k = aE
	goto d
aS:
	bq = float64(0)
	br = base.F64_add(E, base.F64_convert_i32_u(b))
	if base.F64_lt(br, bq) != 0 {
		goto aT
	}
	bs = br
aU:
	bt = bs
	goto aj
m:
	if base.F64_ge(E, float64(0)) == 0 {
		goto aS
	}
	F = E
	goto j
af:
	E = base.F64_convert_i32_s(base.I32_wrap_i64(I))
	goto m
ag:
	p = base.F64_reinterpret_i64(I)
aV:
	if base.F64_eq(p, float64(0)) != 0 {
		F = bn
		goto j
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		goto aW
	}
	E = base.F64_add(base.F64_trunc(p), float64(0))
	goto m
r:
	aJ = 0
	m.StepsLeft = d - 1
	cb = Fn1672(m, l0, aH, N+8)
	a = m.M
	d = m.StepsLeft
	if cb == aJ {
		aK = aJ
		goto ak
	}
	cI = *(*float64)(unsafe.Add(a, uint32(N)+8))
	p = cI
	goto aV
aW:
	if base.F64_eq(p, p) != 0 {
		E = p
		goto m
	}
	F = bn
	goto j
ah:
	bp = bo
	goto ai
aT:
	bs = bq
	goto aU
I:
	A = aN
	goto J
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a5)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	U = *(*int32)(unsafe.Add(a, uint32(cC)))
	a6 = 25494368
	if uint32(U) < uint32(a6) {
		goto aX
	}
	a7 = a6
aY:
	if uint32(U) < 25494080 {
		goto aZ
	}
	a8 = a7
a0:
	V = base.I32_div_s(U-a8, int32(24))
	if base.B2i32(13 < uint32(V))|base.B2i32(int32(base.Ui32(int32(12287))>>(uint(V)%32))&1 == 0) != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[60])))
	a9 = a4 << (uint(W) % 32)
	if a9 != 0 {
		goto a1
	}
a2:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(cD-16))) = cK | -498216206336
	goto o
X:
	if uint32(r) < uint32(s) {
		goto a3
	}
	a1 = r
a4:
	a2 = i - a1
	if uint32(a2) < uint32(A) {
		goto a5
	}
	a3 = A
a6:
	a4 = a3
	goto p
P:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy-16))))
	if cz&8 != 0 {
		goto n
	}
	bC = *(*int64)(unsafe.Add(a, uint32(aY+16)))
	if bC&-4294967296 == -515396075520 {
		goto n
	}
	aZ = base.I32_wrap_i64(bC)
	if aZ == 0 {
		goto n
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+40))))
	if cA&8 != 0 {
		a0 = 602
		goto a7
	}
n:
	a0 = 605
a7:
	m.StepsLeft = d - 1
	Fn11038(m, l0, a0, 0, 1)
	a = m.M
	d = m.StepsLeft
	l = 0
	goto c
N:
	aS = 1
	goto O
V:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aX = 1
	goto W
R:
	aV = 25494080
	goto S
T:
	aW = 25493792
	goto U
a3:
	a1 = s
	goto a4
a5:
	a3 = a2
	goto a6
aX:
	a7 = 25494080
	goto aY
aZ:
	a8 = 25493792
	goto a0
a1:
	bD = *(*int64)(unsafe.Add(a, uint32(a5+40)))
	if bD&-4294967296 != -523986010112 {
		goto a8
	}
	X = 0
a9:
	base.MemoryCopy(m, int32(int64(X)+int64(s<<(uint(W)%32))), int32(int64(X)+int64(r<<(uint(W)%32))), a9)
	goto a2
a8:
	X = base.I32_wrap_i64(bD)
	goto a9
}
func Fn6657(m *base.Module, l0 int32, l1 int32) {
	var E uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, t, S, bC, d8, bD, bE, T, d9, bF, bG, bH, bI, as, at, au int32
	var av, aw, ea, ax, U, eb, ay, az, ec, bJ, aA, ed, ee, ef, eg, bK int32
	var eh, aB, ei, d, j, ej, g, bL, ek, F, el, aC, bM, bN, bO, em int32
	var bP, en, eo, G, aD, bQ, bR, bS, ep, bT, eq, er, H, aE, bU, bV int32
	var bW, es, bX, et, aF, bY, eu, ev, ew, aG, ex, ey, bZ, ez, eA, b0 int32
	var b1, p, k, aH, b2, eB, c, eC, i, h, b3, aI, b4, b5, aJ, aK int32
	var b6, b7, eD, aL, b8, aM, V, b9, eE, ca, cb, W, eF, cc, cd, ce int32
	var cf, aN, aO, aP, aQ, aR, eG, aS, X, eH, aT, aU, Y, cg, aV, eI int32
	var eJ, eK, aW, ch, eL, ci, aX, eM, eN, I, aY, eO, aZ, a0, eP, eQ int32
	var cj, a1, ck, eR, eS, eT, cl, eU, cm, eV, eW, w, eX, cn, eY, eZ int32
	var a2, e0, l, co, e1, e2, e3, e4, e5, cp, e6, cq, cr, e7, e8, cs int32
	var a3, e9, fa, fb, a4, ct, fc, cu, a5, fd, fe, J, a6, ff, a7, a8 int32
	var fg, fh, cv, a9, cw, fi, fj, fk, cx, fl, cy, fm, fn, x, fo, cz int32
	var fp, fq, ba, fr, n, cA, fs, ft, fu, fv, fw, cB, fx, cC, cD, fy int32
	var fz, cE, fA, fB, Z, fC, fD, aa, fE, cF, u, cG, o, fF, C, fG int32
	var cH, fH, cI, cJ, cK, cL, fI, cM, fJ, fK, fL, cN, fM, fN, cO, fO int32
	var fP, fQ, cP, fR, bb, ab, cQ, fS, cR, cS, ac, fT, cT, cU, cV, cW int32
	var bc, bd, be, bf, bg, fU, bh, ad, fV, bi, bj, fW, cX, fX, cY, fY int32
	var fZ, f0, f1, cZ, f2, f3, c0, f4, f5, f6, f, f7, K, f8, L, c1 int32
	var c2, c3, f9, c4, ga, gb, gc, gd, N, O, c5, c6, c7, ge, c8, gf int32
	var gg, gh, gi, P, Q, c9, da, db, gj, dc, gk, gl, gm, y, dd, z int32
	var de, A, df, ae, gn, dg, bk, dh, bl, gp, di, dj, e, gq, dk, dl int32
	var bm, dm, af, dn, do, dp, gr, bn, dq, dr, ds, dt, du, bo, dv, ag int32
	var dw, dx, dy, gs, bp, dz, dA, dB, gt, dC, bq, gu, gv, gw, br, gx int32
	var ah, dD, B, v, dE, gy, dF, q, D, ai, dG, bs, dH, aj, bt, gz int32
	var dI, dJ, dK, dL, ak, al, gA, gB, gC, dM, dN, bu, dO, dP, dQ, bv int32
	var am, an, dR, gD, bw, dS, dT, dU, ao, ap, gE, gF, gG, dV, gH, bx int32
	var by, bz, dW, aq, gI, dX, gJ, gK, gL, gM, gN, gO, gP, dY, gQ, gR int32
	var dZ, gS, gT, d0, gU, gV, gW, gX, bA, gY, gZ, d1, g0, d2, g1, g2 int32
	var d3, g3, g4, d4, g5, g6, g7, g8, bB, g9, ha, d5, hb int32
	var ar, r, d6, s, d7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eb, eH, eR, e2, e3, e4, e5, e6, e7, fi, ft, fu, fv, fw, fx, fy
	_, _, _, _, _, _, _, _, _, _, _, _ = fK, fM, fP, fR, fV, gC, gG, gN, gY, g0, g9, hb
	R = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = S & 128
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = S & 15
	if bD == R {
		at = R
		au = R
		goto f
	}
	bE = m.G1
	T = bE + 52
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d9 != bF&1073741823 {
		ay = 63
		goto g
	}
	if S&3 != 1 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bG == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bG - 1
	az = 0
D:
	if az == 0 {
		goto E
	}
	gO = m.G1
	*(*int32)(unsafe.Add(a, uint32(gO+40))) = az
F:
	d2 = 8530192
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+40)))
	m.StepsLeft = b - 1
	d3 = Fn927(m, g2)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, _consts[62]))
	if g3 < 0 {
		goto G
	}
	m.StepsLeft = b - 1
	g4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	d4 = g4
H:
	g5 = *(*int32)(unsafe.Add(a, _consts[63]))
	g6 = *(*int32)(unsafe.Add(a, _consts[64]))
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if g7 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	g8 = Fn1018(m, d2)
	a = m.M
	b = m.StepsLeft
	bB = 25925896
	m.StepsLeft = b - 1
	g9 = Fn985(m, d2, g8, 1, bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bB)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	ha = Fn1018(m, d3)
	a = m.M
	b = m.StepsLeft
	d5 = 25925896
	m.StepsLeft = b - 1
	hb = Fn985(m, d3, ha, 1, d5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, d5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[64])) = g6
	*(*int32)(unsafe.Add(a, _consts[63])) = g5
	if base.B2i32(d4 == 0) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dY = 8530256
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+40)))
	m.StepsLeft = b - 1
	dZ = Fn927(m, gR)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, _consts[62]))
	if gS < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	gT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	d0 = gT
M:
	gU = *(*int32)(unsafe.Add(a, _consts[63]))
	gV = *(*int32)(unsafe.Add(a, _consts[64]))
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if gW == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	gX = Fn1018(m, dY)
	a = m.M
	b = m.StepsLeft
	bA = 25925896
	m.StepsLeft = b - 1
	gY = Fn985(m, dY, gX, 1, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bA)
	a = m.M
	b = m.StepsLeft
N:
	m.StepsLeft = b - 1
	gZ = Fn1018(m, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = 25925896
	m.StepsLeft = b - 1
	g0 = Fn985(m, dZ, gZ, 1, d1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, d1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[64])) = gV
	*(*int32)(unsafe.Add(a, _consts[63])) = gU
	if base.B2i32(d0 == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gP = m.G1
	*(*int32)(unsafe.Add(a, uint32(gP+40))) = dC
	goto h
g:
	az = ay
	goto D
f:
	av = t + 4
S:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ea = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(av))), base.Ui32(aw), base.Ui32(at)))
	if aw != ea {
		goto S
	}
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(bC == ax) == ax {
		goto T
	}
U:
	U = 0
	if base.B2i32(d8 == U)&base.B2i32(U <= aw) != 0 {
		ay = U
		goto g
	}
	eb = base.AtomicNotify(m, av, int32(0), int32(1))
	ay = U
	goto g
s:
	if bC != 0 {
		goto V
	}
W:
	bH = bF << 1 & (S << 29) >> 31 & 2147483647
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	as = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	if as == bE+124 {
		at = bH
		au = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(as-4))) = bI
	at = bH
	au = T
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = t + 16
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(au)+80)) = 0
	goto U
E:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ec != 0 {
		goto X
	}
Y:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	ei = m.G0
	d = ei - 112
	m.G0 = d
	j = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = 1024
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aB
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25397628
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ar
	ej = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ej
	g = d + 24
	bL = 4096
	ek = m.G0
	F = ek - 16
	m.G0 = F
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if el != 0 {
		goto t
	}
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eo != 0 {
		goto aa
	}
ab:
	er = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if er != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bL
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF
	m.G0 = F + 16
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(bY)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		goto d
	}
	aG = l0 + 40
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	if ex == 1 {
		goto af
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32, int32))(m, d+16, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = d + 24
	b1 = d + 80
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = d + 12
	b2 = 0
	eB = m.G0
	c = eB - 144
	m.G0 = c
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	h = i + 20
	m.StepsLeft = b - 1
	b3 = Fn1044(m, h)
	a = m.M
	b = m.StepsLeft
	if b3 == b2 {
		goto ag
	}
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(fA+40))) = b3
	goto h
X:
	bJ = R
	aA = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+aA)))
	ef = *(*int32)(unsafe.Add(a, _consts[68]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+324))
	m.StepsLeft = b - 1
	m.T0[eg].(func(*base.Module, int32))(m, ee)
	a = m.M
	b = m.StepsLeft
	bK = bJ + 1
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bK) < uint32(eh) {
		bJ = bK
		aA = aA + 4
		goto ah
	}
	goto Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bO != 0 {
		goto ai
	}
	bP = bN
aj:
	if bP == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aC)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if en != 0 {
		goto t
	}
	goto Z
ai:
	m.StepsLeft = b - 1
	Fn2133(m, bO)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = em
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto al
aa:
	G = d + 32
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bS != 0 {
		goto an
	}
	bT = bR
ao:
	if bT == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aD)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eq != 0 {
		goto am
	}
	goto ab
an:
	m.StepsLeft = b - 1
	Fn2133(m, bS)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	bT = ep
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto aq
ac:
	H = d + 40
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bW != 0 {
		goto as
	}
	bX = bV
at:
	if bX == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aE)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if et != 0 {
		goto ar
	}
	goto ad
as:
	m.StepsLeft = b - 1
	Fn2133(m, bW)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	bX = es
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto av
d:
	f = d + 24
	f7 = m.G0
	K = f7 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if f8 != 0 {
		goto u
	}
aw:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gd != 0 {
		goto ax
	}
ay:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gi != 0 {
		goto az
	}
aA:
	m.G0 = K + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	if y != 0 {
		goto aB
	}
aC:
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	if z != 0 {
		goto aD
	}
aE:
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if A != 0 {
		goto aF
	}
aG:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if ae != 0 {
		goto aH
	}
aI:
	e = *(*int32)(unsafe.Add(a, uint32(j)+100))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+840))
	if gq != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3109(m, e)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(e)+280))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+284))
	if dl != 0 {
		goto aJ
	}
	bn = dk
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = 0
	dq = e + 292
	if dq != bn {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+424)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(e)+420))
	ds = e + 432
	if dr != ds {
		goto aN
	}
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(e)+560))
	du = *(*int32)(unsafe.Add(a, uint32(e)+564))
	if du != 0 {
		goto aP
	}
	bp = dt
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+564)) = 0
	dz = e + 572
	if dz != bp {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+704)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(e)+700))
	dB = e + 712
	if dA == dB {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+708)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+700)) = dB
v:
	m.G0 = d + 112
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	dC = Fn1044(m, gt)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bq)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	m.StepsLeft = b - 1
	gw = m.T0[gv].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto w
	}
	br = l0 + 4
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if br != gx {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah + 248
	dD = *(*int32)(unsafe.Add(a, uint32(ah)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(dD))) = br
	*(*int32)(unsafe.Add(a, uint32(ah)+252)) = br
	m.StepsLeft = b - 1
	Fn6647(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
af:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+128)) = uint8(ey)
	goto d
aT:
	if u == 0 {
		goto aU
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	f1 = Fn6457(m, f0, aG, d+16)
	a = m.M
	b = m.StepsLeft
	if f1 == 0 {
		goto aV
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32) int32)(m, c0)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto ae
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX+40))) = cX
	goto F
b:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if b8 != 0 {
		goto aW
	}
aX:
	m.G0 = c + 144
	goto aT
c:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF
	u = cF
	goto a
aY:
	fD = m.G0
	aa = fD - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	m.StepsLeft = b - 1
	fE = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = fE
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	fB = m.G0
	Z = fB - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW
	m.StepsLeft = b - 1
	fC = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = fC
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aI = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if 4 <= uint32(b4) {
		goto a0
	}
	b7 = aI
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+44))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eD + aL
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(b7)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aL)
	b8 = aL
a2:
	aM = 0
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = V & 128
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ca = V & 15
	if ca == aM {
		aO = aM
		aP = aM
		goto i
	}
	cb = m.G1
	W = cb + 52
	eF = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eF != cc&1073741823 {
		aT = 63
		goto j
	}
	if V&3 != 1 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cd == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cd - 1
	aU = 0
a3:
	if aU != 0 {
		cX = aU
		goto x
	}
	Y = i + 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if 4 <= uint32(cg) {
		goto a4
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	eI = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if uint32(eI) <= uint32(p) {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+80))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+p*20)+18)))
	if eK&4 != 0 {
		u = aV
		goto a
	}
	aW = p - 1
	ch = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ch) <= uint32(aW) {
		goto aZ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eL+aW<<2)))))
	if ci != 0 {
		u = ci
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	eM = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if uint32(eM) <= uint32(p) {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	I = eN + p*36
	aY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch a0 {
	case 0, 2:
		goto c
	case 1:
		goto z
	default:
	}
	if 8 <= uint32((a0-3)&255) {
		goto b
	}
	if a0 != 3 {
		goto c
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	switch eP - 2 {
	case 0, 2, 3, 4, 5, 6, 7, 8:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	switch b4 - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		aJ = aI
		aK = b2
		goto k
	default:
		goto b
	}
	b7 = 1
	goto a1
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aK)
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(b6)
	b8 = b6
	goto a2
a8:
	b5 = 1
	aJ = b5
	aK = b5
	goto k
a7:
	aJ = aI
	aK = 1
	goto k
j:
	aU = aT
	goto a3
i:
	aQ = i + 24
a9:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aQ))), base.Ui32(aR), base.Ui32(aO)))
	if aR != eG {
		goto a9
	}
	aS = 0
	if base.B2i32(ca == aS)|base.B2i32(b9 == aS) == aS {
		goto ba
	}
bb:
	X = 0
	if base.B2i32(eE == X)&base.B2i32(X <= aR) != 0 {
		aT = X
		goto j
	}
	eH = base.AtomicNotify(m, aQ, int32(0), int32(1))
	aT = X
	goto j
y:
	if b9 != 0 {
		goto bc
	}
bd:
	ce = cc << 1 & (V << 29) >> 31 & 2147483647
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aN
	if aN == cb+124 {
		aO = ce
		aP = W
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aN-4))) = cf
	aO = ce
	aP = W
	goto i
bc:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = i + 36
	goto bd
ba:
	*(*int32)(unsafe.Add(a, uint32(aP)+80)) = 0
	goto bb
be:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if uint32(e9) <= uint32(p) {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a3)+80))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+p*20)+18)))
	if fb&4 != 0 {
		u = a3
		goto a
	}
	a4 = p - 1
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ct) <= uint32(a4) {
		goto aY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fc+a4<<2)))))
	if cu != 0 {
		u = cu
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	fd = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	if uint32(fd) <= uint32(p) {
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	J = fe + p*36
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch a8 {
	case 0, 1, 2, 3, 4, 6:
		goto c
	case 5:
		goto bf
	default:
	}
	if 4 <= uint32((a8-7)&255) {
		goto b
	}
	if a8 != 7 {
		goto c
	}
bf:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	switch fg - 1 {
	case 0, 1, 2, 3, 5, 7, 8, 9:
		goto bg
	case 4, 6:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	switch cg - 4 {
	case 0, 1, 2, 3, 5:
		goto be
	case 4:
		goto bi
	case 6:
	default:
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if cj == 0 {
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+134)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = r
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(a1)
	ck = 0
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(c)+117)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = r
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(eS)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+104)))
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(eT)
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+60))
	if cl != 0 {
		goto bj
	}
	cm = ck
bk:
	eV = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cm
	eW = *(*int32)(unsafe.Add(a, uint32(I)+24))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+141)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eW
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(w)
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(base.B2i32(eX&512 == w))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(w)
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 80
	cn = c + 24
	m.StepsLeft = b - 1
	Fn2978(m, cn, k, p, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eY = Fn2976(m, w, aG, b0, cn, b1, aY+cj, eO-aY, k, c+20)
	a = m.M
	b = m.StepsLeft
	if eY == w {
		goto bl
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = eZ
bm:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if 3 <= uint32(e0) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l == 0 {
		goto l
	}
	co = 1
	e1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(co)))
	if e1 != co {
		goto l
	}
	m.StepsLeft = b - 1
	e2 = Fn5928(m, l+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e3 = Fn5928(m, l+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e4 = Fn5928(m, l+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e5 = Fn5928(m, l+60)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if cp != 0 {
		goto bn
	}
bo:
	m.StepsLeft = b - 1
	cq = Fn932(m, l+20)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto bp
	}
	e8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e8+40))) = cq
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	goto z
a5:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	goto bq
bj:
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = eU
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	a2 = 0
	goto bm
l:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cs == 4 {
		u = a2
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	u = a2
	goto a
br:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto l
bn:
	if uint32(cp) <= 2 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 0
	goto bo
bs:
	m.StepsLeft = b - 1
	e6 = Fn5928(m, l+48)
	a = m.M
	b = m.StepsLeft
	goto bt
bp:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if 8 <= uint32(cr) {
		goto bu
	}
	m.StepsLeft = b - 1
	e7 = Fn5928(m, l+8)
	a = m.M
	b = m.StepsLeft
bv:
	goto br
bu:
	if uint32(cr) < 11 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	cv = *(*int32)(unsafe.Add(a, uint32(fh)))
	if cv == 0 {
		goto c
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+134)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = s
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(a9)
	cw = 0
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(c)+117)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = s
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+104)))
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(fk)
	cx = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	if cx != 0 {
		goto bx
	}
	cy = cw
by:
	fm = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cy
	fn = *(*int32)(unsafe.Add(a, uint32(J)+24))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+141)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = fn
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(x)
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(base.B2i32(fo&512 == x))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(x)
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d7
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 80
	cz = c + 24
	m.StepsLeft = b - 1
	Fn2978(m, cz, k, p, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fp = Fn2977(m, x, aG, b0, cz, b1, cv+a6<<1, ff-a6, k, c+20)
	a = m.M
	b = m.StepsLeft
	if fp == x {
		goto bz
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = fq
bA:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if 3 <= uint32(fr) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if n == 0 {
		goto m
	}
	cA = 1
	fs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(cA)))
	if fs != cA {
		goto m
	}
	m.StepsLeft = b - 1
	ft = Fn5928(m, n+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fu = Fn5928(m, n+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fv = Fn5928(m, n+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fw = Fn5928(m, n+60)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if cB != 0 {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	cC = Fn932(m, n+20)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto bD
	}
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz+40))) = cC
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	goto bw
bx:
	fl = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fl
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	ba = 0
	goto bA
m:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cE == 4 {
		u = ba
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	u = ba
	goto a
bE:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto m
bB:
	if uint32(cB) <= 2 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	goto bC
bF:
	m.StepsLeft = b - 1
	fx = Fn5928(m, n+48)
	a = m.M
	b = m.StepsLeft
	goto bG
bD:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if 8 <= uint32(cD) {
		goto bH
	}
	m.StepsLeft = b - 1
	fy = Fn5928(m, n+8)
	a = m.M
	b = m.StepsLeft
bI:
	goto bE
bH:
	if uint32(cD) < 11 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cX = bj
	goto x
bK:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(fW+40))) = cG
	goto h
aW:
	m.StepsLeft = b - 1
	cG = Fn1044(m, h)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		goto bK
	}
	o = i + 44
	fF = m.G0
	C = fF - 16
	m.G0 = C
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	cH = fG - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto n
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fH == 0 {
		goto n
	}
	cI = i + 48
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cK = cJ + 8
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	if 4 <= uint32(cL) {
		goto bL
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fI
	cM = C + 8
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn6900(m, cK, cM, fJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fK = Fn5928(m, cM)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cN = 1
	if uint32(fL-cN) <= uint32(cN) {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
n:
	m.G0 = C + 16
	bb = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	cQ = ab & 128
	fS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = ab & 15
	if cR == bb {
		bd = bb
		be = bb
		goto o
	}
	cS = m.G1
	ac = cS + 52
	fT = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fT != cT&1073741823 {
		bi = 63
		goto p
	}
	if ab&3 != 1 {
		goto A
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cU == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cU - 1
	bj = 0
bO:
	if bj != 0 {
		goto bJ
	}
	goto aX
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fN
	cO = C + 12
	fO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn6901(m, cK, cO, fO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn5928(m, cO)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cP = 1
	if uint32(fQ-cP) <= uint32(cP) {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto n
bL:
	switch cL - 4 {
	case 0, 1, 2, 3, 5:
		goto bP
	case 4:
		goto bS
	case 6:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	fM = Fn5928(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bN
bQ:
	m.StepsLeft = b - 1
	fR = Fn5928(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bR
p:
	bj = bi
	goto bO
o:
	bf = i + 24
bU:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	fU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bf))), base.Ui32(bg), base.Ui32(bd)))
	if bg != fU {
		goto bU
	}
	bh = 0
	if base.B2i32(cR == bh)|base.B2i32(cQ == bh) == bh {
		goto bV
	}
bW:
	ad = 0
	if base.B2i32(fS == ad)&base.B2i32(ad <= bg) != 0 {
		bi = ad
		goto p
	}
	fV = base.AtomicNotify(m, bf, int32(0), int32(1))
	bi = ad
	goto p
A:
	if cQ != 0 {
		goto bX
	}
bY:
	cV = cT << 1 & (ab << 29) >> 31 & 2147483647
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bc
	if bc == cS+124 {
		bd = cV
		be = ac
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bc-4))) = cW
	bd = cV
	be = ac
	goto o
bX:
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = i + 36
	goto bY
bV:
	*(*int32)(unsafe.Add(a, uint32(be)+80)) = 0
	goto bW
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(cY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	m.StepsLeft = b - 1
	m.T0[fZ].(func(*base.Module, int32))(m, cY)
	a = m.M
	b = m.StepsLeft
	goto d
aV:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	m.StepsLeft = b - 1
	m.T0[f3].(func(*base.Module, int32))(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c3 != 0 {
		goto bZ
	}
	c4 = c2
b0:
	if c4 == 0 {
		goto b1
	}
b2:
	ga = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ga + (L - gb)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, L)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gc != 0 {
		goto u
	}
	goto aw
bZ:
	m.StepsLeft = b - 1
	Fn2133(m, c3)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	c4 = f9
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto b2
ax:
	N = d + 32
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c5
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c7 != 0 {
		goto b4
	}
	c8 = c6
b5:
	if c8 == 0 {
		goto b6
	}
b7:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = gf + (O - gg)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, O)
	a = m.M
	b = m.StepsLeft
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gh != 0 {
		goto b3
	}
	goto ay
b4:
	m.StepsLeft = b - 1
	Fn2133(m, c7)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	c8 = ge
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto b7
az:
	P = d + 40
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if db != 0 {
		goto b9
	}
	dc = da
ca:
	if dc == 0 {
		goto cb
	}
cc:
	gk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = gk + (Q - gl)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, Q)
	a = m.M
	b = m.StepsLeft
	gm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gm != 0 {
		goto b8
	}
	goto aA
b9:
	m.StepsLeft = b - 1
	Fn2133(m, db)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	dc = gj
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto cc
aB:
	if y != 0 {
		goto cd
	}
ce:
	goto aC
cd:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = y + 16
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if dd != 0 {
		goto cf
	}
cg:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2133(m, dd)
	a = m.M
	b = m.StepsLeft
	goto cg
aD:
	if z != 0 {
		goto ch
	}
ci:
	goto aE
ch:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = z + 16
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if de != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn2133(m, de)
	a = m.M
	b = m.StepsLeft
	goto ck
aF:
	if A != 0 {
		goto cl
	}
cm:
	goto aG
cl:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 16
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	if df != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2133(m, df)
	a = m.M
	b = m.StepsLeft
	goto co
aH:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	dg = int32(1) << (uint(32-gn) % 32)
	bk = ae
	dh = dg
	bl = dg<<2 + ae + 16
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(gp) < 2 {
		goto B
	}
	di = *(*int32)(unsafe.Add(a, uint32(bl)))
	if di == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
B:
	dj = dh - 1
	if dj != 0 {
		bk = bk + 4
		dh = dj
		bl = bl + 48
		goto cp
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	bm = dk
	dm = dl << 2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bm)))
	if af != 0 {
		goto cr
	}
cs:
	do = 4
	dp = dm - do
	if dp != 0 {
		bm = bm + do
		dm = dp
		goto cq
	}
	gr = *(*int32)(unsafe.Add(a, uint32(e)+280))
	bn = gr
	goto aK
cr:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if dn != af+12 {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1062(m, dn)
	a = m.M
	b = m.StepsLeft
	goto cu
aL:
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = dq
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+428)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+420)) = ds
	goto aO
aP:
	bo = dt
	dv = du << 2
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ag != 0 {
		goto cw
	}
cx:
	dx = 4
	dy = dv - dx
	if dy != 0 {
		bo = bo + dx
		dv = dy
		goto cv
	}
	gs = *(*int32)(unsafe.Add(a, uint32(e)+560))
	bp = gs
	goto aQ
cw:
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dw != ag+12 {
		goto cy
	}
cz:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto cz
aR:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+568)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+560)) = dz
	goto aS
w:
	m.StepsLeft = b - 1
	B = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto cA
	}
cB:
	m.StepsLeft = b
	return
cA:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(B))) = 25513664
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+264))
	gy = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if dE == gy {
		goto cC
	}
	dX = dE
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+260))
	*(*int32)(unsafe.Add(a, uint32(gJ+dX<<2))) = B
	gK = *(*int32)(unsafe.Add(a, uint32(v)+264))
	*(*int32)(unsafe.Add(a, uint32(v)+264)) = gK + 1
	m.StepsLeft = b - 1
	Fn6647(m, v, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
cE:
	gL = *(*int32)(unsafe.Add(a, uint32(B)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	m.StepsLeft = b - 1
	gN = m.T0[gM].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto cB
cC:
	dF = 0
	q = v + 260
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D != v+272 {
		goto cF
	}
	dG = 0
	m.StepsLeft = b - 1
	bs = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if bs == dG {
		aq = dG
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dH == 0 {
		goto C
	}
	aj = D
	bt = bs
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = gz
	dI = 4
	dJ = aj + dI
	if uint32(dJ) < uint32(D+dH<<2) {
		aj = dJ
		bt = bt + dI
		goto cG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dK == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = dL
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	if al != 0 {
		goto cI
	}
cJ:
	dM = ak + 4
	if uint32(dM) < uint32(dL+dK<<2) {
		ak = dM
		goto cH
	}
C:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
cK:
	dW = 1
cL:
	aq = dW
q:
	if aq == 0 {
		goto cE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)+264))
	dX = gI
	goto cD
r:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	goto cK
cM:
	bu = 1
	dO = 0
	dP = 3
	dQ = ai << (uint(dP) % 32)
	bv = ai<<(uint(bu)%32) | base.B2i32(uint32(dP) < uint32(bu<<(uint(dO-base.I32_clz(dQ-bu))%32)-dQ))
	m.StepsLeft = b - 1
	am = Fn1061(m, bv<<2)
	a = m.M
	b = m.StepsLeft
	if am == dO {
		dW = dF
		goto cL
	}
	an = dF
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = D + an
	gD = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	*(*int32)(unsafe.Add(a, uint32(an+am))) = gD
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = bw + dS<<2
	dU = an + 4
	if uint32(D+dU) < uint32(dT) {
		an = dU
		goto cN
	}
	if dS == 0 {
		goto cO
	}
	ao = bw
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	if ap != 0 {
		goto cQ
	}
cR:
	dV = ao + 4
	if uint32(dV) < uint32(dT) {
		ao = dV
		goto cP
	}
	gH = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = gH
	by = am
	bz = bv
	goto r
cS:
	m.StepsLeft = b - 1
	dN = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		bx = D
		by = dN
		bz = 1
		goto r
	}
	aq = 0
	goto q
cF:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ai == 0 {
		goto cS
	}
	if uint32(ai) < 268435456 {
		goto cM
	}
	aq = 0
	goto q
cI:
	gA = *(*int32)(unsafe.Add(a, uint32(al)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	m.StepsLeft = b - 1
	gC = m.T0[gB].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto cJ
cO:
	bx = bw
	by = am
	bz = bv
	goto r
cQ:
	gE = *(*int32)(unsafe.Add(a, uint32(ap)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	m.StepsLeft = b - 1
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto cR
L:
	d0 = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
G:
	d4 = 0
	goto H
J:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn6822(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var er, i, a4, H, Q, bT, r, es, ar, bU, a5, as, s, bV, et, at int32
	var bW, bX, eu, bY, bZ, R, au, S, b0, a6, a7, b1, ev, c, b2, ew int32
	var T, I, b3, b4, b5, b6, ex, a8, ey, b7, ez, eA, b8, eB, b9, av int32
	var ca, cb, eC, eD, cc, E, cd, a9, ba, bb, aw, bc, ax, ce, cf, cg int32
	var q, ch, U, bd, ci, be, cj, eE, ck, bf, cl, t, eF, cm, cn, bg int32
	var ay, u, co, eG, az, cp, cq, eH, cr, cs, V, aA, W, ct, bh, bi int32
	var cu, eI, d, cv, eJ, X, J, cw, cx, cy, cz, eK, bj, eL, cA, eM int32
	var eN, cB, eO, cC, aB, cD, cE, eP, eQ, bk, cF, cG, bl, eR, cH, eS int32
	var bm, cI, Y, F, cJ, l, n, cK, G, eT, eU, eV, eW, cL, eX, eY int32
	var eZ, e0, e1, cM, bn, aC, cN, cO, cP, bo, bp, e2, cQ, bq, e3, e4 int32
	var k, v, br, cR, e5, cS, aD, e6, e7, e8, e9, cT, cU, cV, fa, fb int32
	var fc, cW, fd, bs, bt, cX, w, fe, cY, cZ, bu, aE, x, c0, ff, aF int32
	var c1, c2, fg, c3, c4, Z, aG, aa, c5, bv, bw, c6, fh, e, c7, fi int32
	var ab, K, c8, c9, da, db, fj, bx, fk, dc, fl, fm, dd, fn, de, aH int32
	var df, dg, fo, fp, ac, dh, fq, ad, aI, fr, ae, aJ, fs, af, aK, ft int32
	var ag, aL, fu, di, aM, dj, aN, dk, aO, dl, L, by, dm, y, fv, dn int32
	var do, bz, aP, z, dp, fw, aQ, dq, dr, fx, ds, dt, ah, aR, ai, du int32
	var bA, bB, dv, fy, f, dw, fz, aj, N, dx, dy, dz, dA, fA, bC, fB int32
	var dB, fC, fD, dC, fE, dD, aS, dE, dF, fF, fG, bD, dG, A, fH, dH int32
	var dI, bE, aT, B, dJ, fI, aU, dK, dL, fJ, dM, dN, ak, aV, al, dO int32
	var bF, bG, dP, fK, g, dQ, fL, am, O, dR, dS, dT, dU, fM, bH, fN int32
	var dV, fO, fP, dW, fQ, dX, aW, dY, dZ, fR, fS, bI, bJ, bK, bL, o int32
	var fT, d0, fU, fV, fW, d1, fX, fY, d2, fZ, f0, f1, d3, f2, f3, aX int32
	var an, aY, bM, bN, aZ, bO, d4, C, f4, d5, d6, bP, a0, D, d7, f5 int32
	var a1, d8, d9, f6, ea, eb, ao, a2, ap, ec, bQ, bR, ed, f7, h, ee int32
	var f8, aq, P, ef, eg, eh, ei, f9, bS, ga, ej, gb, gc, ek, gd, el int32
	var a3, em, en, ge, gf, j, gg, eo, ep, eq, p int32
	_, _, _, _ = fr, fs, ft, fu
	er = m.G0
	i = er - 128
	m.G0 = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == H {
		goto K
	}
	cc = Q - H
	if uint32(cc) < 4 {
		q = H
		goto o
	}
	E = a4 + 4
	cd = cc
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(a9) < 32 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if uint32(ba) < 32 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E-2))))
	if uint32(bb) < 32 {
		goto e
	}
	aw = 34
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E-3))))
	ax = 92
	if base.B2i32(a9 == aw)|base.B2i32(uint32(bc) < 32)|(base.B2i32(ba == aw)|base.B2i32(bb == aw))|(base.B2i32(bc == aw)|base.B2i32(bc == ax)|(base.B2i32(bb == ax)|base.B2i32(ba == ax)))|base.B2i32(a9 == ax) != 0 {
		goto e
	}
	ce = 4
	cf = E + ce
	cg = cd - ce
	if 3 < uint32(cg) {
		E = cf
		cd = cg
		goto L
	}
	q = cf - 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	if uint32(Q) <= uint32(q) {
		bl = q
		goto p
	}
	ch = Q - q
	U = q
	bd = a4 ^ -1 + q
	ci = ch
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if be == 92 {
		bl = U
		goto p
	}
	if be == 34 {
		goto N
	}
	if uint32(be) <= 31 {
		goto O
	}
	bk = 1
	cF = U + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cF
	cG = ci - bk
	if cG != 0 {
		U = cF
		bd = bd + bk
		ci = cG
		goto M
	}
	bl = q + ch
p:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cH
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25954168
	eS = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(eS)
	bm = i + 36
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cH | 1
	cI = i + 16
	Y = bl
	F = H
	cJ = Q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) < uint32(Y) {
		goto Q
	}
	k = Y
	v = cJ
R:
	if uint32(v) <= uint32(k) {
		goto g
	}
	br = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cR != 92 {
		goto S
	}
	if uint32(v) <= uint32(br) {
		goto g
	}
	ac = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	dh = 34
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch fq - dh {
	case 0:
		o = dh
		goto b
	default:
	case 13:
		goto T
	case 58:
		goto U
	case 64:
		goto V
	case 68:
		goto W
	case 76:
		goto X
	case 80:
		goto Y
	case 82:
		goto Z
	case 83:
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	bD = 1
	dG = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if fH == bD {
		j = dG
		goto a
	}
	dH = 1
	dI = *(*int32)(unsafe.Add(a, uint32(A)+120))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+116))
	if uint32(dI) < uint32(bE) {
		goto ab
	}
	bF = dH
	bG = bD
ac:
	dP = 8459893
	fK = m.G0
	g = fK - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bG
	dQ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, dQ, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bF
	m.StepsLeft = b - 1
	Fn2728(m, g+202, dQ, g+32)
	a = m.M
	b = m.StepsLeft
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if fL == 1 {
		goto ad
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, fS, 87, g+16)
	a = m.M
	b = m.StepsLeft
ae:
	m.G0 = g + 224
	j = dG
a:
	gg = *(*int32)(unsafe.Add(a, uint32(i)+116))
	switch gg - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		p = j
	}
c:
	m.G0 = i + 128
	m.StepsLeft = b
	return p
K:
	bT = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	es = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if es == 1 {
		p = bT
		goto c
	}
	ar = 1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+120))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if uint32(bU) < uint32(a5) {
		goto ah
	}
	a6 = ar
	a7 = ar
ai:
	b1 = 8482690
	ev = m.G0
	c = ev - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	b2 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, b2, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	m.StepsLeft = b - 1
	Fn2728(m, c+202, b2, c+32)
	a = m.M
	b = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ew == 1 {
		goto aj
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, eD, 87, c+16)
	a = m.M
	b = m.StepsLeft
ak:
	m.G0 = c + 224
	p = bT
	goto c
ah:
	as = ar
	s = bU
	bV = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch et - 10 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
	R = as
	au = s
	S = bV + 1
h:
	b0 = au + 1
	if uint32(b0) < uint32(a5) {
		as = R
		s = b0
		bV = S
		goto al
	}
	a6 = R
	a7 = S
	goto ai
am:
	bZ = 1
	R = as + bZ
	au = s
	S = bZ
	goto h
an:
	at = 1
	bW = as + at
	bX = s + at
	if uint32(a5) <= uint32(bX) {
		R = bW
		au = s
		S = at
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if eu == 10 {
		goto ao
	}
	bY = s
ap:
	R = bW
	au = bY
	S = at
	goto h
ao:
	bY = bX
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = T
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = I
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = b3 + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = I + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if b4 != 0 {
		goto aq
	}
ar:
	a8 = 1
q:
	ey = *(*int32)(unsafe.Add(a, uint32(I+a8<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ey
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a6
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if ez != 0 {
		goto as
	}
	b8 = 8637602
at:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	eB = m.G0
	b9 = 16
	av = eB - b9
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, av+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = av + b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ca != 0 {
		goto au
	}
av:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if cb != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto ak
aq:
	b5 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(b3)+568))
	if b6 == 0 {
		a8 = b5
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+296))
	if ex != b6 {
		a8 = b5
		goto q
	}
	goto ar
as:
	b8 = eA
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, cb, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto ax
e:
	q = E - 3
	goto o
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U + 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.StepsLeft = b - 1
	ck = Fn6720(m, eE, H, bd)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		*(*int64)(unsafe.Add(a, uint32(cj)+16)) = base.I64_extend_i32_u(ck) | -489626271744
		p = 0
		goto c
	}
	p = 11
	goto c
O:
	bf = 1
	cl = 12
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if eF == bf {
		p = cl
		goto c
	}
	cm = 1
	cn = *(*int32)(unsafe.Add(a, uint32(t)+120))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+116))
	if uint32(cn) < uint32(bg) {
		goto ay
	}
	bh = cm
	bi = bf
az:
	cu = 8482594
	eI = m.G0
	d = eI - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	cv = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, cv, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bh
	m.StepsLeft = b - 1
	Fn2728(m, d+202, cv, d+32)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if eJ == 1 {
		goto aA
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, eQ, 87, d+16)
	a = m.M
	b = m.StepsLeft
aB:
	m.G0 = d + 224
	p = cl
	goto c
ay:
	ay = cm
	u = cn
	co = bf
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch eG - 10 {
	case 0:
		goto aD
	default:
	case 3:
		goto aE
	}
	V = ay
	aA = u
	W = co + 1
i:
	ct = aA + 1
	if uint32(ct) < uint32(bg) {
		ay = V
		u = ct
		co = W
		goto aC
	}
	bh = V
	bi = W
	goto az
aD:
	cs = 1
	V = ay + cs
	aA = u
	W = cs
	goto i
aE:
	az = 1
	cp = ay + az
	cq = u + az
	if uint32(bg) <= uint32(cq) {
		V = cp
		aA = u
		W = az
		goto i
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if eH == 10 {
		goto aF
	}
	cr = u
aG:
	V = cp
	aA = cr
	W = az
	goto i
aF:
	cr = cq
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = X
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = J
	cw = *(*int32)(unsafe.Add(a, uint32(J)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cw + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = J + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	cx = *(*int32)(unsafe.Add(a, uint32(J)+88))
	if cx != 0 {
		goto aH
	}
aI:
	bj = 1
r:
	eL = *(*int32)(unsafe.Add(a, uint32(J+bj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = eL
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bh
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if eM != 0 {
		goto aJ
	}
	cB = 8637602
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	eO = m.G0
	cC = 16
	aB = eO - cC
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, aB+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cD != 0 {
		goto aL
	}
aM:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cE != 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto aB
aH:
	cy = 2
	cz = *(*int32)(unsafe.Add(a, uint32(cw)+568))
	if cz == 0 {
		bj = cy
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+296))
	if eK != cz {
		bj = cy
		goto r
	}
	goto aI
aJ:
	cB = eN
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, cE, eP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto aO
aP:
	bO = 1
	d4 = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if f4 == bO {
		j = d4
		goto a
	}
	d5 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+120))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+116))
	if uint32(d6) < uint32(bP) {
		goto aQ
	}
	bQ = d5
	bR = bO
aR:
	ed = 8493761
	f7 = m.G0
	h = f7 - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bR
	ee = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ee, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bQ
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ee, h+32)
	a = m.M
	b = m.StepsLeft
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if f8 == 1 {
		goto aS
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, gf, 87, h+16)
	a = m.M
	b = m.StepsLeft
aT:
	m.G0 = h + 224
	j = d4
	goto a
g:
	goto aP
Q:
	l = i + 12
	n = Y - F
	cK = i + 16
	G = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if eT == 1 {
		goto aU
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eZ-G) < uint32(n) {
		goto aV
	}
	cM = G
aW:
	bn = cM + n
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bn
	if uint32(bn) < uint32(G) {
		goto aX
	}
	if F != 0 {
		goto aY
	}
	aC = 1
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cN != 0 {
		goto a0
	}
	cO = 2
a1:
	cP = G<<1 + cO
	if uint32(n) <= 15 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn315(m, aC, n, cP, bn-G)
	a = m.M
	b = m.StepsLeft
j:
	bq = 1
s:
	if bq == 0 {
		goto a3
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = e4
	v = e3
	goto R
aX:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	eU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eU) < uint32(n+G) {
		goto a4
	}
	cL = G
a5:
	if n != 0 {
		goto a6
	}
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eY + n
	goto j
a4:
	m.StepsLeft = b - 1
	eV = Fn1105(m, cK, n)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(l)+16))
		cL = eW
		goto a5
	}
	bq = 0
	goto s
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	base.MemoryCopy(m, eX+cL, F, n)
	goto a7
aV:
	m.StepsLeft = b - 1
	e0 = Fn1106(m, cK, n)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		e1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
		cM = e1
		goto aW
	}
	bq = 0
	goto s
aY:
	aC = F
	goto aZ
a0:
	cO = cN
	goto a1
a2:
	if F == Y {
		goto j
	}
	bo = cP
	bp = aC
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(e2)
	cQ = bp + 1
	if uint32(cQ) < uint32(n+aC) {
		bo = bo + 2
		bp = cQ
		goto a8
	}
	goto j
a3:
	j = 11
	goto a
S:
	if cR == 34 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	bt = 1
	cX = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if fe == bt {
		j = cX
		goto a
	}
	cY = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+116))
	if uint32(cZ) < uint32(bu) {
		goto ba
	}
	bv = cY
	bw = bt
bb:
	c6 = 8482634
	fh = m.G0
	e = fh - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bw
	c7 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, c7, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	m.StepsLeft = b - 1
	Fn2728(m, e+202, c7, e+32)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fi == 1 {
		goto bc
	}
	fp = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, fp, 87, e+16)
	a = m.M
	b = m.StepsLeft
bd:
	m.G0 = e + 224
	j = cX
	goto a
a9:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	if cS == aD {
		goto be
	}
	cT = cS - aD
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fa == 1 {
		goto bf
	}
	m.StepsLeft = b - 1
	fc = Fn6721(m, cV, cU+aD<<1, cT)
	a = m.M
	b = m.StepsLeft
	cW = fc
bg:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fd
	bs = cW
bh:
	if bs == 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(e5)+16)) = base.I64_extend_i32_u(bs) | -489626271744
	j = 0
	goto a
be:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[17])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+448))
	bs = e9
	goto bh
bf:
	m.StepsLeft = b - 1
	fb = Fn6720(m, cV, aD+cU, cT)
	a = m.M
	b = m.StepsLeft
	cW = fb
	goto bg
bi:
	j = 11
	goto a
ba:
	aE = cY
	x = cZ
	c0 = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch ff - 10 {
	case 0:
		goto bk
	default:
	case 3:
		goto bl
	}
	Z = aE
	aG = x
	aa = c0 + 1
k:
	c5 = aG + 1
	if uint32(c5) < uint32(bu) {
		aE = Z
		x = c5
		c0 = aa
		goto bj
	}
	bv = Z
	bw = aa
	goto bb
bk:
	c4 = 1
	Z = aE + c4
	aG = x
	aa = c4
	goto k
bl:
	aF = 1
	c1 = aE + aF
	c2 = x + aF
	if uint32(bu) <= uint32(c2) {
		Z = c1
		aG = x
		aa = aF
		goto k
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fg == 10 {
		goto bm
	}
	c3 = x
bn:
	Z = c1
	aG = c3
	aa = aF
	goto k
bm:
	c3 = c2
	goto bn
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ab
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = K
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = c8 + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = K + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if c9 != 0 {
		goto bo
	}
bp:
	bx = 1
t:
	fk = *(*int32)(unsafe.Add(a, uint32(K+bx<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fk
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = dc
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bv
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	fm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if fl != 0 {
		goto bq
	}
	dd = 8637602
br:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	fn = m.G0
	de = 16
	aH = fn - de
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, aH+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + de
	df = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if df != 0 {
		goto bs
	}
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if dg != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto bd
bo:
	da = 2
	db = *(*int32)(unsafe.Add(a, uint32(c8)+568))
	if db == 0 {
		bx = da
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c9)+296))
	if fj != db {
		bx = da
		goto t
	}
	goto bp
bq:
	dd = fm
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, dg, fo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bv
b:
	fT = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fT != 1 {
		goto u
	}
	if uint32(o&65535) <= 255 {
		goto bw
	}
	m.StepsLeft = b - 1
	fY = Fn5134(m, i+12)
	a = m.M
	b = m.StepsLeft
	if fY != 0 {
		goto u
	}
	j = 11
	goto a
v:
	if uint32(aI&255) < 10 {
		bI = aI
		goto w
	}
	if uint32((ad-65)&255) <= 25 {
		goto bx
	}
	bI = ad - 87
w:
	if uint32(aJ&255) < 10 {
		bJ = aJ
		goto x
	}
	if uint32((ae-65)&255) <= 25 {
		goto by
	}
	bJ = ae - 87
x:
	if uint32(aK&255) < 10 {
		bK = aK
		goto y
	}
	if uint32((af-65)&255) <= 25 {
		goto bz
	}
	bK = af - 87
y:
	if uint32(aL&255) < 10 {
		bL = aL
		goto z
	}
	if uint32((ag-65)&255) <= 25 {
		goto bA
	}
	bL = ag - 87
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 6
	o = bJ<<8 | bI<<12 | bK&255<<4 | bL&255
	goto b
T:
	o = 47
	goto b
aa:
	if uint32(v-ac) < 4 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = ad - 48
	fr = base.B2i32(uint32(aI&255) < 10)
	if uint32(aI&255) < 10 {
		goto A
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto A
	default:
	}
f:
	if v == ac {
		goto B
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((di-48)&255) < 10 {
		goto C
	}
	switch di - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto C
	default:
	}
B:
	by = 1
	dm = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if fv == by {
		j = dm
		goto a
	}
	dn = 1
	do = *(*int32)(unsafe.Add(a, uint32(y)+120))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+116))
	if uint32(do) < uint32(bz) {
		goto bB
	}
	bA = dn
	bB = by
bC:
	dv = 8509093
	fy = m.G0
	f = fy - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bB
	dw = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, dw, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bA
	m.StepsLeft = b - 1
	Fn2728(m, f+202, dw, f+32)
	a = m.M
	b = m.StepsLeft
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fz == 1 {
		goto bD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, fG, 87, f+16)
	a = m.M
	b = m.StepsLeft
bE:
	m.G0 = f + 224
	j = dm
	goto a
Z:
	o = 9
	goto b
Y:
	o = 13
	goto b
X:
	o = 10
	goto b
W:
	o = 12
	goto b
V:
	o = 8
	goto b
U:
	o = 92
	goto b
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	aJ = ae - 48
	fs = base.B2i32(uint32(aJ&255) < 10)
	if uint32(aJ&255) < 10 {
		goto bF
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto f
	}
bF:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aK = af - 48
	ft = base.B2i32(uint32(aK&255) < 10)
	if uint32(aK&255) < 10 {
		goto bG
	}
	switch af - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto f
	}
bG:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	aL = ag - 48
	fu = base.B2i32(uint32(aL&255) < 10)
	if uint32(aL&255) < 10 {
		goto v
	}
	switch ag - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto f
	}
C:
	aM = k + 3
	if aM == v {
		L = aM
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if uint32((dj-48)&255) < 10 {
		goto D
	}
	switch dj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
		L = aM
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto B
D:
	aN = k + 4
	if aN == v {
		L = aN
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32((dk-48)&255) < 10 {
		goto bH
	}
	switch dk - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		L = aN
		goto d
	}
bH:
	aO = k + 5
	if aO == v {
		L = aO
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((dl-48)&255) < 10 {
		goto bI
	}
	switch dl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		L = aO
		goto d
	}
bI:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	aP = dn
	z = do
	dp = by
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch fw - 10 {
	case 0:
		goto bK
	default:
	case 3:
		goto bL
	}
	ah = aP
	aR = z
	ai = dp + 1
l:
	du = aR + 1
	if uint32(du) < uint32(bz) {
		aP = ah
		z = du
		dp = ai
		goto bJ
	}
	bA = ah
	bB = ai
	goto bC
bK:
	dt = 1
	ah = aP + dt
	aR = z
	ai = dt
	goto l
bL:
	aQ = 1
	dq = aP + aQ
	dr = z + aQ
	if uint32(bz) <= uint32(dr) {
		ah = dq
		aR = z
		ai = aQ
		goto l
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fx == 10 {
		goto bM
	}
	ds = z
bN:
	ah = dq
	aR = ds
	ai = aQ
	goto l
bM:
	ds = dr
	goto bN
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aj
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = N
	dx = *(*int32)(unsafe.Add(a, uint32(N)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = dx + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = N + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	dy = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if dy != 0 {
		goto bO
	}
bP:
	bC = 1
E:
	fB = *(*int32)(unsafe.Add(a, uint32(N+bC<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = fB
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dB
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bA
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if fC != 0 {
		goto bQ
	}
	dC = 8637602
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	fE = m.G0
	dD = 16
	aS = fE - dD
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, aS+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dE != 0 {
		goto bS
	}
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if dF != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto bE
bO:
	dz = 2
	dA = *(*int32)(unsafe.Add(a, uint32(dx)+568))
	if dA == 0 {
		bC = dz
		goto E
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dy)+296))
	if fA != dA {
		bC = dz
		goto E
	}
	goto bP
bQ:
	dC = fD
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, dF, fF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto bV
ab:
	aT = dH
	B = dI
	dJ = bD
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch fI - 10 {
	case 0:
		goto bX
	default:
	case 3:
		goto bY
	}
	ak = aT
	aV = B
	al = dJ + 1
m:
	dO = aV + 1
	if uint32(dO) < uint32(bE) {
		aT = ak
		B = dO
		dJ = al
		goto bW
	}
	bF = ak
	bG = al
	goto ac
bX:
	dN = 1
	ak = aT + dN
	aV = B
	al = dN
	goto m
bY:
	aU = 1
	dK = aT + aU
	dL = B + aU
	if uint32(bE) <= uint32(dL) {
		ak = dK
		aV = B
		al = aU
		goto m
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fJ == 10 {
		goto bZ
	}
	dM = B
b0:
	ak = dK
	aV = dM
	al = aU
	goto m
bZ:
	dM = dL
	goto b0
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = am
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = O
	dR = *(*int32)(unsafe.Add(a, uint32(O)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = dR + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = O + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	dS = *(*int32)(unsafe.Add(a, uint32(O)+88))
	if dS != 0 {
		goto b1
	}
b2:
	bH = 1
F:
	fN = *(*int32)(unsafe.Add(a, uint32(O+bH<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = fN
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bF
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if fO != 0 {
		goto b3
	}
	dW = 8637602
b4:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	fQ = m.G0
	dX = 16
	aW = fQ - dX
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, aW+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if dY != 0 {
		goto b5
	}
b6:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if dZ != 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto ae
b1:
	dT = 2
	dU = *(*int32)(unsafe.Add(a, uint32(dR)+568))
	if dU == 0 {
		bH = dT
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(dS)+296))
	if fM != dU {
		bH = dT
		goto F
	}
	goto b2
b3:
	dW = fP
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	fR = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, dZ, fR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto b8
bx:
	bI = ad - 55
	goto w
by:
	bJ = ae - 55
	goto x
bz:
	bK = af - 55
	goto y
bA:
	bL = ag - 55
	goto z
G:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f3 + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(an) <= uint32(aX) {
		aZ = aX
		goto H
	}
	aY = aX
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(bM == 34)|base.B2i32(bM == 92)|base.B2i32(uint32(bM) < 32) != 0 {
		aZ = aY
		goto H
	}
	bN = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	if bN != an {
		aY = bN
		goto b9
	}
	aZ = an
H:
	if uint32(aZ) < uint32(an) {
		Y = aZ
		F = aX
		cJ = an
		goto P
	}
	goto g
u:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d2 == fZ {
		goto ca
	}
	d3 = d2
cb:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint16)(unsafe.Add(a, uint32(f2+d3<<1))) = uint16(o)
	goto G
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d0 == fU {
		goto cc
	}
	d1 = d0
cd:
	fX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint8)(unsafe.Add(a, uint32(d1+fX))) = uint8(o)
	goto G
cc:
	m.StepsLeft = b - 1
	fV = Fn1105(m, cI, 1)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d1 = fW
		goto cd
	}
	j = 11
	goto a
ca:
	m.StepsLeft = b - 1
	f0 = Fn1106(m, cI, 1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		f1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d3 = f1
		goto cb
	}
	j = 11
	goto a
aQ:
	a0 = d5
	D = d6
	d7 = bO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch f5 - 10 {
	case 0:
		goto cf
	default:
	case 3:
		goto cg
	}
	ao = a0
	a2 = D
	ap = d7 + 1
n:
	ec = a2 + 1
	if uint32(ec) < uint32(bP) {
		a0 = ao
		D = ec
		d7 = ap
		goto ce
	}
	bQ = ao
	bR = ap
	goto aR
cf:
	eb = 1
	ao = a0 + eb
	a2 = D
	ap = eb
	goto n
cg:
	a1 = 1
	d8 = a0 + a1
	d9 = D + a1
	if uint32(bP) <= uint32(d9) {
		ao = d8
		a2 = D
		ap = a1
		goto n
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if f6 == 10 {
		goto ch
	}
	ea = D
ci:
	ao = d8
	a2 = ea
	ap = a1
	goto n
ch:
	ea = d9
	goto ci
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aq
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = P
	ef = *(*int32)(unsafe.Add(a, uint32(P)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = ef + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = P + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	eg = *(*int32)(unsafe.Add(a, uint32(P)+88))
	if eg != 0 {
		goto cj
	}
ck:
	bS = 1
I:
	ga = *(*int32)(unsafe.Add(a, uint32(P+bS<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = ga
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ej
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bQ
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if gb != 0 {
		goto cl
	}
	ek = 8637602
cm:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ek
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	gd = m.G0
	el = 16
	a3 = gd - el
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, a3+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + el
	em = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if em != 0 {
		goto cn
	}
co:
	en = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if en != 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aT
cj:
	eh = 2
	ei = *(*int32)(unsafe.Add(a, uint32(ef)+568))
	if ei == 0 {
		bS = eh
		goto I
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(eg)+296))
	if f9 != ei {
		bS = eh
		goto I
	}
	goto ck
cl:
	ek = gc
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, en, ge)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto cq
J:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	p = j
	goto c
ag:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ep == bm {
		p = j
		goto c
	}
	eq = ep
	goto J
af:
	eo = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if eo != bm {
		eq = eo
		goto J
	}
	p = j
	goto c
}
func Fn6827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var es, i, aU, E, O, aV, bM, p, et, bN, bO, aW, aq, q, bP, eu int32
	var aX, bQ, bR, ev, bS, bT, P, ar, Q, bU, aY, aZ, bV, ew, c, bW int32
	var ex, R, F, bX, bY, bZ, b0, ey, a0, ez, b1, eA, eB, b2, eC, b3 int32
	var as, b4, b5, eD, eE, b6, C, b7, a1, a2, a3, at, a4, au, b8, b9 int32
	var D, S, a5, a6, ca, eF, cb, a7, cc, r, eG, cd, ce, a8, av, s int32
	var cf, eH, a9, cg, ch, eI, ci, cj, T, aw, U, ck, ba, bb, cl, eJ int32
	var d, cm, eK, V, G, cn, co, cp, cq, eL, bc, eM, cr, eN, eO, cs int32
	var eP, ct, ax, cu, cv, eQ, eR, cw, ay, bd, eS, cx, eT, be, cy, H int32
	var cz, W, k, cA, eU, X, cB, cC, eV, eW, eX, eY, cD, cE, eZ, e0 int32
	var cF, e1, bf, e2, cG, bg, cH, e3, e4, cI, cJ, e5, e6, Y, e7, e8 int32
	var l, t, bh, cK, e9, cL, az, fa, fb, fc, fd, cM, cN, cO, fe, ff int32
	var fg, cP, fh, bi, bj, cQ, u, fi, cR, cS, bk, aA, v, cT, fj, bl int32
	var cU, cV, fk, cW, cX, Z, aB, aa, cY, bm, bn, cZ, fl, e, c0, fm int32
	var ab, I, c1, c2, c3, c4, fn, bo, fo, c5, fp, fq, c6, fr, c7, aC int32
	var c8, c9, fs, ft, ac, da, ad, db, dc, ae, dd, de, af, df, dg, ag int32
	var dh, di, dj, aD, dk, aE, dl, aF, dm, J, bp, dn, w, fu, do, dp int32
	var bq, aG, x, dq, fv, br, dr, ds, fw, dt, du, ah, aH, ai, dv, bs int32
	var bt, dw, fx, f, dx, fy, aj, K, dy, dz, dA, dB, fz, bu, fA, dC int32
	var fB, fC, dD, fD, dE, aI, dF, dG, fE, fF, bv, dH, y, fG, dI, dJ int32
	var bw, aJ, z, dK, fH, bx, dL, dM, fI, dN, dO, ak, aK, al, dP, by int32
	var bz, dQ, fJ, g, dR, fK, am, L, dS, dT, dU, dV, fL, bA, fM, dW int32
	var fN, fO, dX, fP, dY, aL, dZ, d0, fQ, fR, bB, bC, bD, bE, o, fS int32
	var d1, fT, fU, fV, d2, fW, fX, d3, fY, fZ, f0, d4, f1, f2, aM, aN int32
	var aO, bF, aP, aQ, bG, d5, A, f3, d6, d7, bH, aR, B, d8, f4, bI int32
	var d9, ea, f5, eb, ec, an, aS, ao, ed, bJ, bK, ee, f6, h, ef, f7 int32
	var ap, N, eg, eh, ei, ej, f8, bL, f9, ek, ga, gb, el, gc, em, aT int32
	var en, eo, gd, ge, j, gf, ep, eq, er, n int32
	es = m.G0
	i = es - 128
	m.G0 = i
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = aU + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == E {
		goto L
	}
	b6 = O - E
	if uint32(b6) < 8 {
		D = E
		goto o
	}
	C = aU + 8
	b7 = int32(uint32(b6) >> 1)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(a1) < 32 {
		goto e
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if uint32(a2) < 32 {
		goto e
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(C-4))))
	if uint32(a3) < 32 {
		goto e
	}
	at = 34
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(C-6))))
	au = 92
	if base.B2i32(a1 == at)|base.B2i32(uint32(a4) < 32)|(base.B2i32(a2 == at)|base.B2i32(a3 == at))|(base.B2i32(a4 == at)|base.B2i32(a4 == au)|(base.B2i32(a3 == au)|base.B2i32(a2 == au)))|base.B2i32(a1 == au) != 0 {
		goto e
	}
	b8 = C + 8
	b9 = b7 - 4
	if 3 < uint32(b9) {
		C = b8
		b7 = b9
		goto M
	}
	D = b8 - 6
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	if uint32(O) <= uint32(D) {
		bd = D
		goto p
	}
	S = D
	a5 = D - aU - 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if a6 == 92 {
		bd = S
		goto p
	}
	if a6 == 34 {
		goto O
	}
	if uint32(a6) <= 31 {
		goto P
	}
	cw = 2
	ay = S + cw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	if uint32(ay) < uint32(O) {
		S = ay
		a5 = a5 + cw
		goto N
	}
	bd = ay
p:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25954168
	eT = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(eT)
	be = i + 36
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cx | 1
	cy = i + 16
	H = bd
	cz = O
	W = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) < uint32(H) {
		goto R
	}
	l = H
	t = cz
S:
	if uint32(t) <= uint32(l) {
		goto h
	}
	bh = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cK != 92 {
		goto T
	}
	if uint32(t) <= uint32(bh) {
		goto h
	}
	ac = l + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	switch da - 34 {
	case 0, 13, 58:
		o = da
		goto c
	default:
	case 64:
		goto U
	case 68:
		goto V
	case 76:
		goto W
	case 80:
		goto X
	case 82:
		goto Y
	case 83:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	bv = 1
	dH = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if fG == bv {
		j = dH
		goto a
	}
	dI = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+120))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+116))
	if uint32(dJ) < uint32(bw) {
		goto aa
	}
	by = dI
	bz = bv
ab:
	dQ = 8459893
	fJ = m.G0
	g = fJ - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bz
	dR = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, dR, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = by
	m.StepsLeft = b - 1
	Fn2728(m, g+202, dR, g+32)
	a = m.M
	b = m.StepsLeft
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fK == 1 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, fR, 87, g+16)
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = g + 224
	j = dH
a:
	gf = *(*int32)(unsafe.Add(a, uint32(i)+116))
	switch gf - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		n = j
	}
b:
	m.G0 = i + 128
	m.StepsLeft = b
	return n
L:
	aV = 1
	bM = 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	et = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if et == aV {
		n = bM
		goto b
	}
	bN = 1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+120))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if uint32(bO) < uint32(aW) {
		goto ag
	}
	aY = bN
	aZ = aV
ah:
	bV = 8482690
	ew = m.G0
	c = ew - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ
	bW = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, bW, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	m.StepsLeft = b - 1
	Fn2728(m, c+202, bW, c+32)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ex == 1 {
		goto ai
	}
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, eE, 87, c+16)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = c + 224
	n = bM
	goto b
ag:
	aq = bN
	q = bO
	bP = aV
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch eu - 10 {
	case 0:
		goto al
	default:
	case 3:
		goto am
	}
	P = aq
	ar = q
	Q = bP + 1
i:
	bU = ar + 2
	if uint32(bU) < uint32(aW) {
		aq = P
		q = bU
		bP = Q
		goto ak
	}
	aY = P
	aZ = Q
	goto ah
al:
	bT = 1
	P = aq + bT
	ar = q
	Q = bT
	goto i
am:
	aX = 1
	bQ = aq + aX
	bR = q + 2
	if uint32(aW) <= uint32(bR) {
		P = bQ
		ar = q
		Q = aX
		goto i
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if ev == 10 {
		goto an
	}
	bS = q
ao:
	P = bQ
	ar = bS
	Q = aX
	goto i
an:
	bS = bR
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = R
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = F
	bX = *(*int32)(unsafe.Add(a, uint32(F)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bX + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = F + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	bY = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if bY != 0 {
		goto ap
	}
aq:
	a0 = 1
q:
	ez = *(*int32)(unsafe.Add(a, uint32(F+a0<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ez
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aY
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if eA != 0 {
		goto ar
	}
	b2 = 8637602
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	eC = m.G0
	b3 = 16
	as = eC - b3
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, as+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b4 != 0 {
		goto at
	}
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if b5 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aj
ap:
	bZ = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(bX)+568))
	if b0 == 0 {
		a0 = bZ
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+296))
	if ey != b0 {
		a0 = bZ
		goto q
	}
	goto aq
ar:
	b2 = eB
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, b5, eD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto aw
e:
	D = C - 6
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + 2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.StepsLeft = b - 1
	cb = Fn6721(m, eF, E, int32(uint32(a5)>>1))
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		*(*int64)(unsafe.Add(a, uint32(ca)+16)) = base.I64_extend_i32_u(cb) | -489626271744
		n = 0
		goto b
	}
	n = 11
	goto b
P:
	a7 = 1
	cc = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eG == a7 {
		n = cc
		goto b
	}
	cd = 1
	ce = *(*int32)(unsafe.Add(a, uint32(r)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if uint32(ce) < uint32(a8) {
		goto ax
	}
	ba = cd
	bb = a7
ay:
	cl = 8482594
	eJ = m.G0
	d = eJ - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	cm = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, cm, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ba
	m.StepsLeft = b - 1
	Fn2728(m, d+202, cm, d+32)
	a = m.M
	b = m.StepsLeft
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eK == 1 {
		goto az
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, eR, 87, d+16)
	a = m.M
	b = m.StepsLeft
aA:
	m.G0 = d + 224
	n = cc
	goto b
ax:
	av = cd
	s = ce
	cf = a7
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch eH - 10 {
	case 0:
		goto aC
	default:
	case 3:
		goto aD
	}
	T = av
	aw = s
	U = cf + 1
j:
	ck = aw + 2
	if uint32(ck) < uint32(a8) {
		av = T
		s = ck
		cf = U
		goto aB
	}
	ba = T
	bb = U
	goto ay
aC:
	cj = 1
	T = av + cj
	aw = s
	U = cj
	goto j
aD:
	a9 = 1
	cg = av + a9
	ch = s + 2
	if uint32(a8) <= uint32(ch) {
		T = cg
		aw = s
		U = a9
		goto j
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if eI == 10 {
		goto aE
	}
	ci = s
aF:
	T = cg
	aw = ci
	U = a9
	goto j
aE:
	ci = ch
	goto aF
az:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = V
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = G
	cn = *(*int32)(unsafe.Add(a, uint32(G)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cn + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = G + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	co = *(*int32)(unsafe.Add(a, uint32(G)+88))
	if co != 0 {
		goto aG
	}
aH:
	bc = 1
r:
	eM = *(*int32)(unsafe.Add(a, uint32(G+bc<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = eM
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ba
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	eO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if eN != 0 {
		goto aI
	}
	cs = 8637602
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	eP = m.G0
	ct = 16
	ax = eP - ct
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, ax+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cu != 0 {
		goto aK
	}
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cv != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto aA
aG:
	cp = 2
	cq = *(*int32)(unsafe.Add(a, uint32(cn)+568))
	if cq == 0 {
		bc = cp
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(co)+296))
	if eL != cq {
		bc = cp
		goto r
	}
	goto aH
aI:
	cs = eO
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, cv, eQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto aN
aO:
	bG = 1
	d5 = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if f3 == bG {
		j = d5
		goto a
	}
	d6 = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+120))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+116))
	if uint32(d7) < uint32(bH) {
		goto aP
	}
	bJ = d6
	bK = bG
aQ:
	ee = 8493761
	f6 = m.G0
	h = f6 - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bK
	ef = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ef, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bJ
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ef, h+32)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if f7 == 1 {
		goto aR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, ge, 87, h+16)
	a = m.M
	b = m.StepsLeft
aS:
	m.G0 = h + 224
	j = d5
	goto a
h:
	goto aO
R:
	k = i + 12
	cA = i + 16
	eU = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if eU != 1 {
		bf = W
		goto s
	}
	if uint32(H) <= uint32(W) {
		goto aT
	}
	X = W
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(cB) <= 255 {
		goto aV
	}
	m.StepsLeft = b - 1
	e1 = Fn5134(m, k)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		bf = X
		goto s
	}
	Y = 0
f:
	if Y == 0 {
		goto aW
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e8
	t = e7
	goto S
t:
	Y = 1
	goto f
s:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cG = H - bf
	bg = int32(uint32(cG) >> 1)
	cH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e2) < uint32(bg+cH) {
		goto aX
	}
	cI = cH
aY:
	cJ = cG & -2
	if cJ != 0 {
		goto aZ
	}
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e6 + bg
	goto t
aT:
	Y = 1
	goto f
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cC == eV {
		goto a1
	}
	cD = cB
	cE = cC
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(eZ+cE))) = uint8(cD)
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e0 + 1
	cF = X + 2
	if uint32(cF) < uint32(H) {
		X = cF
		goto aU
	}
	goto t
a1:
	m.StepsLeft = b - 1
	eW = Fn1105(m, cA, 1)
	a = m.M
	b = m.StepsLeft
	if eW != 0 {
		eX = *(*int32)(unsafe.Add(a, uint32(k)+16))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
		cD = eY
		cE = eX
		goto a2
	}
	Y = 0
	goto f
aX:
	m.StepsLeft = b - 1
	e3 = Fn1106(m, cA, bg)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
		cI = e4
		goto aY
	}
	Y = 0
	goto f
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	base.MemoryCopy(m, e5+cI<<1, bf, cJ)
	goto a0
aW:
	j = 11
	goto a
T:
	if cK == 34 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	bj = 1
	cQ = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if fi == bj {
		j = cQ
		goto a
	}
	cR = 1
	cS = *(*int32)(unsafe.Add(a, uint32(u)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+116))
	if uint32(cS) < uint32(bk) {
		goto a4
	}
	bm = cR
	bn = bj
a5:
	cZ = 8482634
	fl = m.G0
	e = fl - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bn
	c0 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, c0, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bm
	m.StepsLeft = b - 1
	Fn2728(m, e+202, c0, e+32)
	a = m.M
	b = m.StepsLeft
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if fm == 1 {
		goto a6
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, ft, 87, e+16)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = e + 224
	j = cQ
	goto a
a3:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	if cL == az {
		goto a8
	}
	cM = cL - az
	cN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fe == 1 {
		goto a9
	}
	m.StepsLeft = b - 1
	fg = Fn6721(m, cO, cN+az<<1, cM)
	a = m.M
	b = m.StepsLeft
	cP = fg
ba:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fh
	bi = cP
bb:
	if bi == 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(e9)+16)) = base.I64_extend_i32_u(bi) | -489626271744
	j = 0
	goto a
a8:
	fa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[17])))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+448))
	bi = fd
	goto bb
a9:
	m.StepsLeft = b - 1
	ff = Fn6720(m, cO, cN+az, cM)
	a = m.M
	b = m.StepsLeft
	cP = ff
	goto ba
bc:
	j = 11
	goto a
a4:
	aA = cR
	v = cS
	cT = bj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	switch fj - 10 {
	case 0:
		goto be
	default:
	case 3:
		goto bf
	}
	Z = aA
	aB = v
	aa = cT + 1
k:
	cY = aB + 2
	if uint32(cY) < uint32(bk) {
		aA = Z
		v = cY
		cT = aa
		goto bd
	}
	bm = Z
	bn = aa
	goto a5
be:
	cX = 1
	Z = aA + cX
	aB = v
	aa = cX
	goto k
bf:
	bl = 1
	cU = aA + bl
	cV = v + 2
	if uint32(bk) <= uint32(cV) {
		Z = cU
		aB = v
		aa = bl
		goto k
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if fk == 10 {
		goto bg
	}
	cW = v
bh:
	Z = cU
	aB = cW
	aa = bl
	goto k
bg:
	cW = cV
	goto bh
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ab
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = I
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = c1 + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = I + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if c2 != 0 {
		goto bi
	}
bj:
	bo = 1
u:
	fo = *(*int32)(unsafe.Add(a, uint32(I+bo<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fo
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = c5
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bm
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if fp != 0 {
		goto bk
	}
	c6 = 8637602
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	fr = m.G0
	c7 = 16
	aC = fr - c7
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, aC+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + c7
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c8 != 0 {
		goto bm
	}
bn:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if c9 != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto a7
bi:
	c3 = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(c1)+568))
	if c4 == 0 {
		bo = c3
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c2)+296))
	if fn != c4 {
		bo = c3
		goto u
	}
	goto bj
bk:
	c6 = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, c9, fs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bp
c:
	fS = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fS != 1 {
		goto v
	}
	if uint32(o&65535) <= 255 {
		goto bq
	}
	m.StepsLeft = b - 1
	fX = Fn5134(m, i+12)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		goto v
	}
	j = 11
	goto a
w:
	if uint32(dc) <= 9 {
		bB = db
		goto x
	}
	if uint32((ad-65)&65535) <= 25 {
		goto br
	}
	bB = ad - 87
x:
	if uint32(de) <= 9 {
		bC = dd
		goto y
	}
	if uint32((ae-65)&65535) <= 25 {
		goto bs
	}
	bC = ae - 87
y:
	if uint32(dg) <= 9 {
		bD = df
		goto z
	}
	if uint32((af-65)&65535) <= 25 {
		goto bt
	}
	bD = af - 87
z:
	if uint32(di) <= 9 {
		bE = dh
		goto A
	}
	if uint32((ag-65)&65535) <= 25 {
		goto bu
	}
	bE = ag - 87
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 12
	o = bC<<8 | bB<<12 | bD&255<<4 | bE&255
	goto c
U:
	o = 8
	goto c
Z:
	if uint32(t-ac) < 8 {
		goto g
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	db = ad - 48
	dc = db & 65535
	if uint32(dc) < 10 {
		goto B
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto B
	default:
	}
g:
	if t == ac {
		goto C
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32((dj-48)&65535) < 10 {
		goto D
	}
	switch dj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
C:
	bp = 1
	dn = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if fu == bp {
		j = dn
		goto a
	}
	do = 1
	dp = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+116))
	if uint32(dp) < uint32(bq) {
		goto bv
	}
	bs = do
	bt = bp
bw:
	dw = 8509093
	fx = m.G0
	f = fx - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bt
	dx = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, dx, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bs
	m.StepsLeft = b - 1
	Fn2728(m, f+202, dx, f+32)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fy == 1 {
		goto bx
	}
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, fF, 87, f+16)
	a = m.M
	b = m.StepsLeft
by:
	m.G0 = f + 224
	j = dn
	goto a
Y:
	o = 9
	goto c
X:
	o = 13
	goto c
W:
	o = 10
	goto c
V:
	o = 12
	goto c
B:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	dd = ae - 48
	de = dd & 65535
	if uint32(de) < 10 {
		goto bz
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto g
	}
bz:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	df = af - 48
	dg = df & 65535
	if uint32(dg) < 10 {
		goto bA
	}
	switch af - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto g
	}
bA:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l)+10)))
	dh = ag - 48
	di = dh & 65535
	if uint32(di) < 10 {
		goto w
	}
	switch ag - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto w
	default:
		goto g
	}
D:
	aD = l + 6
	if aD == t {
		J = aD
		goto d
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32((dk-48)&65535) < 10 {
		goto E
	}
	switch dk - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
		J = aD
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto C
E:
	aE = l + 8
	if aE == t {
		J = aE
		goto d
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32((dl-48)&65535) < 10 {
		goto bB
	}
	switch dl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		J = aE
		goto d
	}
bB:
	aF = l + 10
	if aF == t {
		J = aF
		goto d
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if uint32((dm-48)&65535) < 10 {
		goto bC
	}
	switch dm - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		J = aF
		goto d
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	aG = do
	x = dp
	dq = bp
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch fv - 10 {
	case 0:
		goto bE
	default:
	case 3:
		goto bF
	}
	ah = aG
	aH = x
	ai = dq + 1
l:
	dv = aH + 2
	if uint32(dv) < uint32(bq) {
		aG = ah
		x = dv
		dq = ai
		goto bD
	}
	bs = ah
	bt = ai
	goto bw
bE:
	du = 1
	ah = aG + du
	aH = x
	ai = du
	goto l
bF:
	br = 1
	dr = aG + br
	ds = x + 2
	if uint32(bq) <= uint32(ds) {
		ah = dr
		aH = x
		ai = br
		goto l
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if fw == 10 {
		goto bG
	}
	dt = x
bH:
	ah = dr
	aH = dt
	ai = br
	goto l
bG:
	dt = ds
	goto bH
bx:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aj
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = K
	dy = *(*int32)(unsafe.Add(a, uint32(K)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = dy + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = K + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	dz = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if dz != 0 {
		goto bI
	}
bJ:
	bu = 1
F:
	fA = *(*int32)(unsafe.Add(a, uint32(K+bu<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = fA
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bs
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if fB != 0 {
		goto bK
	}
	dD = 8637602
bL:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = dD
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	fD = m.G0
	dE = 16
	aI = fD - dE
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, aI+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dF != 0 {
		goto bM
	}
bN:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if dG != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto by
bI:
	dA = 2
	dB = *(*int32)(unsafe.Add(a, uint32(dy)+568))
	if dB == 0 {
		bu = dA
		goto F
	}
	fz = *(*int32)(unsafe.Add(a, uint32(dz)+296))
	if fz != dB {
		bu = dA
		goto F
	}
	goto bJ
bK:
	dD = fC
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, dG, fE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto bP
aa:
	aJ = dI
	z = dJ
	dK = bv
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch fH - 10 {
	case 0:
		goto bR
	default:
	case 3:
		goto bS
	}
	ak = aJ
	aK = z
	al = dK + 1
m:
	dP = aK + 2
	if uint32(dP) < uint32(bw) {
		aJ = ak
		z = dP
		dK = al
		goto bQ
	}
	by = ak
	bz = al
	goto ab
bR:
	dO = 1
	ak = aJ + dO
	aK = z
	al = dO
	goto m
bS:
	bx = 1
	dL = aJ + bx
	dM = z + 2
	if uint32(bw) <= uint32(dM) {
		ak = dL
		aK = z
		al = bx
		goto m
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if fI == 10 {
		goto bT
	}
	dN = z
bU:
	ak = dL
	aK = dN
	al = bx
	goto m
bT:
	dN = dM
	goto bU
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = am
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = L
	dS = *(*int32)(unsafe.Add(a, uint32(L)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = dS + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = L + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	dT = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if dT != 0 {
		goto bV
	}
bW:
	bA = 1
G:
	fM = *(*int32)(unsafe.Add(a, uint32(L+bA<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = fM
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = by
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if fN != 0 {
		goto bX
	}
	dX = 8637602
bY:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	fP = m.G0
	dY = 16
	aL = fP - dY
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, aL+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + dY
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if dZ != 0 {
		goto bZ
	}
b0:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if d0 != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto ad
bV:
	dU = 2
	dV = *(*int32)(unsafe.Add(a, uint32(dS)+568))
	if dV == 0 {
		bA = dU
		goto G
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dT)+296))
	if fL != dV {
		bA = dU
		goto G
	}
	goto bW
bX:
	dX = fO
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, d0, fQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto b2
br:
	bB = ad - 55
	goto x
bs:
	bC = ae - 55
	goto y
bt:
	bD = af - 55
	goto z
bu:
	bE = ag - 55
	goto A
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f2 + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aN) <= uint32(aM) {
		aQ = aM
		goto I
	}
	aO = aM
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(bF == 34)|base.B2i32(bF == 92)|base.B2i32(uint32(bF) < 32) != 0 {
		aQ = aO
		goto I
	}
	aP = aO + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	if uint32(aP) < uint32(aN) {
		aO = aP
		goto b3
	}
	aQ = aP
I:
	if uint32(aQ) < uint32(aN) {
		H = aQ
		cz = aN
		W = aM
		goto Q
	}
	goto h
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d3 == fY {
		goto b4
	}
	d4 = d3
b5:
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint16)(unsafe.Add(a, uint32(f1+d4<<1))) = uint16(o)
	goto H
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d1 == fT {
		goto b6
	}
	d2 = d1
b7:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint8)(unsafe.Add(a, uint32(d2+fW))) = uint8(o)
	goto H
b6:
	m.StepsLeft = b - 1
	fU = Fn1105(m, cy, 1)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		fV = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d2 = fV
		goto b7
	}
	j = 11
	goto a
b4:
	m.StepsLeft = b - 1
	fZ = Fn1106(m, cy, 1)
	a = m.M
	b = m.StepsLeft
	if fZ != 0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d4 = f0
		goto b5
	}
	j = 11
	goto a
aP:
	aR = d6
	B = d7
	d8 = bG
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	switch f4 - 10 {
	case 0:
		goto b9
	default:
	case 3:
		goto ca
	}
	an = aR
	aS = B
	ao = d8 + 1
n:
	ed = aS + 2
	if uint32(ed) < uint32(bH) {
		aR = an
		B = ed
		d8 = ao
		goto b8
	}
	bJ = an
	bK = ao
	goto aQ
b9:
	ec = 1
	an = aR + ec
	aS = B
	ao = ec
	goto n
ca:
	bI = 1
	d9 = aR + bI
	ea = B + 2
	if uint32(bH) <= uint32(ea) {
		an = d9
		aS = B
		ao = bI
		goto n
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if f5 == 10 {
		goto cb
	}
	eb = B
cc:
	an = d9
	aS = eb
	ao = bI
	goto n
cb:
	eb = ea
	goto cc
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = ap
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = N
	eg = *(*int32)(unsafe.Add(a, uint32(N)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = eg + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = N + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	eh = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if eh != 0 {
		goto cd
	}
ce:
	bL = 1
J:
	f9 = *(*int32)(unsafe.Add(a, uint32(N+bL<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = f9
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ek
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bJ
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ee
	if ga != 0 {
		goto cf
	}
	el = 8637602
cg:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = el
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	gc = m.G0
	em = 16
	aT = gc - em
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, aT+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + em
	en = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if en != 0 {
		goto ch
	}
ci:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if eo != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aS
cd:
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(eg)+568))
	if ej == 0 {
		bL = ei
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(eh)+296))
	if f8 != ej {
		bL = ei
		goto J
	}
	goto ce
cf:
	el = gb
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, eo, gd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto ck
K:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
af:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if eq == be {
		n = j
		goto b
	}
	er = eq
	goto K
ae:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ep != be {
		er = ep
		goto K
	}
	n = j
	goto b
}
func Fn6831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var er, i, a4, H, Q, bT, r, es, ar, bU, a5, as, s, bV, et, at int32
	var bW, bX, eu, bY, bZ, R, au, S, b0, a6, a7, b1, ev, c, b2, ew int32
	var T, I, b3, b4, b5, b6, ex, a8, ey, b7, ez, eA, b8, eB, b9, av int32
	var ca, cb, eC, eD, cc, E, cd, a9, ba, bb, aw, bc, ax, ce, cf, cg int32
	var q, ch, U, bd, ci, be, cj, eE, ck, bf, cl, t, eF, cm, cn, bg int32
	var ay, u, co, eG, az, cp, cq, eH, cr, cs, V, aA, W, ct, bh, bi int32
	var cu, eI, d, cv, eJ, X, J, cw, cx, cy, cz, eK, bj, eL, cA, eM int32
	var eN, cB, eO, cC, aB, cD, cE, eP, eQ, bk, cF, cG, bl, eR, cH, eS int32
	var bm, cI, Y, F, cJ, l, n, cK, G, eT, eU, eV, eW, cL, eX, eY int32
	var eZ, e0, e1, cM, bn, aC, cN, cO, cP, bo, bp, e2, cQ, bq, e3, e4 int32
	var k, v, br, cR, e5, cS, aD, e6, e7, e8, e9, cT, cU, cV, fa, fb int32
	var fc, cW, fd, bs, bt, cX, w, fe, cY, cZ, bu, aE, x, c0, ff, aF int32
	var c1, c2, fg, c3, c4, Z, aG, aa, c5, bv, bw, c6, fh, e, c7, fi int32
	var ab, K, c8, c9, da, db, fj, bx, fk, dc, fl, fm, dd, fn, de, aH int32
	var df, dg, fo, fp, ac, dh, fq, ad, aI, fr, ae, aJ, fs, af, aK, ft int32
	var ag, aL, fu, di, aM, dj, aN, dk, aO, dl, L, by, dm, y, fv, dn int32
	var do, bz, aP, z, dp, fw, aQ, dq, dr, fx, ds, dt, ah, aR, ai, du int32
	var bA, bB, dv, fy, f, dw, fz, aj, N, dx, dy, dz, dA, fA, bC, fB int32
	var dB, fC, fD, dC, fE, dD, aS, dE, dF, fF, fG, bD, dG, A, fH, dH int32
	var dI, bE, aT, B, dJ, fI, aU, dK, dL, fJ, dM, dN, ak, aV, al, dO int32
	var bF, bG, dP, fK, g, dQ, fL, am, O, dR, dS, dT, dU, fM, bH, fN int32
	var dV, fO, fP, dW, fQ, dX, aW, dY, dZ, fR, fS, bI, bJ, bK, bL, o int32
	var fT, d0, fU, fV, fW, d1, fX, fY, d2, fZ, f0, f1, d3, f2, f3, aX int32
	var an, aY, bM, bN, aZ, bO, d4, C, f4, d5, d6, bP, a0, D, d7, f5 int32
	var a1, d8, d9, f6, ea, eb, ao, a2, ap, ec, bQ, bR, ed, f7, h, ee int32
	var f8, aq, P, ef, eg, eh, ei, f9, bS, ga, ej, gb, gc, ek, gd, el int32
	var a3, em, en, ge, gf, j, gg, eo, ep, eq, p int32
	_, _, _, _ = fr, fs, ft, fu
	er = m.G0
	i = er - 128
	m.G0 = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == H {
		goto K
	}
	cc = Q - H
	if uint32(cc) < 4 {
		q = H
		goto o
	}
	E = a4 + 4
	cd = cc
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(a9) < 32 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if uint32(ba) < 32 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E-2))))
	if uint32(bb) < 32 {
		goto e
	}
	aw = 34
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E-3))))
	ax = 92
	if base.B2i32(a9 == aw)|base.B2i32(uint32(bc) < 32)|(base.B2i32(ba == aw)|base.B2i32(bb == aw))|(base.B2i32(bc == aw)|base.B2i32(bc == ax)|(base.B2i32(bb == ax)|base.B2i32(ba == ax)))|base.B2i32(a9 == ax) != 0 {
		goto e
	}
	ce = 4
	cf = E + ce
	cg = cd - ce
	if 3 < uint32(cg) {
		E = cf
		cd = cg
		goto L
	}
	q = cf - 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	if uint32(Q) <= uint32(q) {
		bl = q
		goto p
	}
	ch = Q - q
	U = q
	bd = a4 ^ -1 + q
	ci = ch
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if be == 92 {
		bl = U
		goto p
	}
	if be == 34 {
		goto N
	}
	if uint32(be) <= 31 {
		goto O
	}
	bk = 1
	cF = U + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cF
	cG = ci - bk
	if cG != 0 {
		U = cF
		bd = bd + bk
		ci = cG
		goto M
	}
	bl = q + ch
p:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cH
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25954168
	eS = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(eS)
	bm = i + 36
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cH | 1
	cI = i + 16
	Y = bl
	F = H
	cJ = Q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) < uint32(Y) {
		goto Q
	}
	k = Y
	v = cJ
R:
	if uint32(v) <= uint32(k) {
		goto g
	}
	br = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cR != 92 {
		goto S
	}
	if uint32(v) <= uint32(br) {
		goto g
	}
	ac = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	dh = 34
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch fq - dh {
	case 0:
		o = dh
		goto b
	default:
	case 13:
		goto T
	case 58:
		goto U
	case 64:
		goto V
	case 68:
		goto W
	case 76:
		goto X
	case 80:
		goto Y
	case 82:
		goto Z
	case 83:
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	bD = 1
	dG = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if fH == bD {
		j = dG
		goto a
	}
	dH = 1
	dI = *(*int32)(unsafe.Add(a, uint32(A)+176))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if uint32(dI) < uint32(bE) {
		goto ab
	}
	bF = dH
	bG = bD
ac:
	dP = 8459893
	fK = m.G0
	g = fK - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bG
	dQ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, dQ, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bF
	m.StepsLeft = b - 1
	Fn2728(m, g+202, dQ, g+32)
	a = m.M
	b = m.StepsLeft
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if fL == 1 {
		goto ad
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, fS, 87, g+16)
	a = m.M
	b = m.StepsLeft
ae:
	m.G0 = g + 224
	j = dG
a:
	gg = *(*int32)(unsafe.Add(a, uint32(i)+116))
	switch gg - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		p = j
	}
c:
	m.G0 = i + 128
	m.StepsLeft = b
	return p
K:
	bT = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	es = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if es == 1 {
		p = bT
		goto c
	}
	ar = 1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+176))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if uint32(bU) < uint32(a5) {
		goto ah
	}
	a6 = ar
	a7 = ar
ai:
	b1 = 8482690
	ev = m.G0
	c = ev - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	b2 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, b2, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	m.StepsLeft = b - 1
	Fn2728(m, c+202, b2, c+32)
	a = m.M
	b = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ew == 1 {
		goto aj
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, eD, 87, c+16)
	a = m.M
	b = m.StepsLeft
ak:
	m.G0 = c + 224
	p = bT
	goto c
ah:
	as = ar
	s = bU
	bV = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch et - 10 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
	R = as
	au = s
	S = bV + 1
h:
	b0 = au + 1
	if uint32(b0) < uint32(a5) {
		as = R
		s = b0
		bV = S
		goto al
	}
	a6 = R
	a7 = S
	goto ai
am:
	bZ = 1
	R = as + bZ
	au = s
	S = bZ
	goto h
an:
	at = 1
	bW = as + at
	bX = s + at
	if uint32(a5) <= uint32(bX) {
		R = bW
		au = s
		S = at
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if eu == 10 {
		goto ao
	}
	bY = s
ap:
	R = bW
	au = bY
	S = at
	goto h
ao:
	bY = bX
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = T
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = I
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = b3 + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = I + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if b4 != 0 {
		goto aq
	}
ar:
	a8 = 1
q:
	ey = *(*int32)(unsafe.Add(a, uint32(I+a8<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ey
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a6
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if ez != 0 {
		goto as
	}
	b8 = 8637602
at:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	eB = m.G0
	b9 = 16
	av = eB - b9
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, av+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = av + b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ca != 0 {
		goto au
	}
av:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if cb != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto ak
aq:
	b5 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(b3)+568))
	if b6 == 0 {
		a8 = b5
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+296))
	if ex != b6 {
		a8 = b5
		goto q
	}
	goto ar
as:
	b8 = eA
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, cb, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto ax
e:
	q = E - 3
	goto o
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U + 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.StepsLeft = b - 1
	ck = Fn6720(m, eE, H, bd)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		*(*int64)(unsafe.Add(a, uint32(cj)+16)) = base.I64_extend_i32_u(ck) | -489626271744
		p = 0
		goto c
	}
	p = 11
	goto c
O:
	bf = 1
	cl = 12
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if eF == bf {
		p = cl
		goto c
	}
	cm = 1
	cn = *(*int32)(unsafe.Add(a, uint32(t)+176))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if uint32(cn) < uint32(bg) {
		goto ay
	}
	bh = cm
	bi = bf
az:
	cu = 8482594
	eI = m.G0
	d = eI - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	cv = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, cv, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bh
	m.StepsLeft = b - 1
	Fn2728(m, d+202, cv, d+32)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if eJ == 1 {
		goto aA
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, eQ, 87, d+16)
	a = m.M
	b = m.StepsLeft
aB:
	m.G0 = d + 224
	p = cl
	goto c
ay:
	ay = cm
	u = cn
	co = bf
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch eG - 10 {
	case 0:
		goto aD
	default:
	case 3:
		goto aE
	}
	V = ay
	aA = u
	W = co + 1
i:
	ct = aA + 1
	if uint32(ct) < uint32(bg) {
		ay = V
		u = ct
		co = W
		goto aC
	}
	bh = V
	bi = W
	goto az
aD:
	cs = 1
	V = ay + cs
	aA = u
	W = cs
	goto i
aE:
	az = 1
	cp = ay + az
	cq = u + az
	if uint32(bg) <= uint32(cq) {
		V = cp
		aA = u
		W = az
		goto i
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if eH == 10 {
		goto aF
	}
	cr = u
aG:
	V = cp
	aA = cr
	W = az
	goto i
aF:
	cr = cq
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = X
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = J
	cw = *(*int32)(unsafe.Add(a, uint32(J)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cw + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = J + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	cx = *(*int32)(unsafe.Add(a, uint32(J)+88))
	if cx != 0 {
		goto aH
	}
aI:
	bj = 1
r:
	eL = *(*int32)(unsafe.Add(a, uint32(J+bj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = eL
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bh
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if eM != 0 {
		goto aJ
	}
	cB = 8637602
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	eO = m.G0
	cC = 16
	aB = eO - cC
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, aB+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cD != 0 {
		goto aL
	}
aM:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cE != 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto aB
aH:
	cy = 2
	cz = *(*int32)(unsafe.Add(a, uint32(cw)+568))
	if cz == 0 {
		bj = cy
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+296))
	if eK != cz {
		bj = cy
		goto r
	}
	goto aI
aJ:
	cB = eN
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, cE, eP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto aO
aP:
	bO = 1
	d4 = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if f4 == bO {
		j = d4
		goto a
	}
	d5 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+176))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if uint32(d6) < uint32(bP) {
		goto aQ
	}
	bQ = d5
	bR = bO
aR:
	ed = 8493761
	f7 = m.G0
	h = f7 - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bR
	ee = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ee, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bQ
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ee, h+32)
	a = m.M
	b = m.StepsLeft
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if f8 == 1 {
		goto aS
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, gf, 87, h+16)
	a = m.M
	b = m.StepsLeft
aT:
	m.G0 = h + 224
	j = d4
	goto a
g:
	goto aP
Q:
	l = i + 12
	n = Y - F
	cK = i + 16
	G = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if eT == 1 {
		goto aU
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eZ-G) < uint32(n) {
		goto aV
	}
	cM = G
aW:
	bn = cM + n
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bn
	if uint32(bn) < uint32(G) {
		goto aX
	}
	if F != 0 {
		goto aY
	}
	aC = 1
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cN != 0 {
		goto a0
	}
	cO = 2
a1:
	cP = G<<1 + cO
	if uint32(n) <= 15 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn315(m, aC, n, cP, bn-G)
	a = m.M
	b = m.StepsLeft
j:
	bq = 1
s:
	if bq == 0 {
		goto a3
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = e4
	v = e3
	goto R
aX:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	eU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eU) < uint32(n+G) {
		goto a4
	}
	cL = G
a5:
	if n != 0 {
		goto a6
	}
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eY + n
	goto j
a4:
	m.StepsLeft = b - 1
	eV = Fn1105(m, cK, n)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(l)+16))
		cL = eW
		goto a5
	}
	bq = 0
	goto s
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	base.MemoryCopy(m, eX+cL, F, n)
	goto a7
aV:
	m.StepsLeft = b - 1
	e0 = Fn1106(m, cK, n)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		e1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
		cM = e1
		goto aW
	}
	bq = 0
	goto s
aY:
	aC = F
	goto aZ
a0:
	cO = cN
	goto a1
a2:
	if F == Y {
		goto j
	}
	bo = cP
	bp = aC
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(e2)
	cQ = bp + 1
	if uint32(cQ) < uint32(n+aC) {
		bo = bo + 2
		bp = cQ
		goto a8
	}
	goto j
a3:
	j = 11
	goto a
S:
	if cR == 34 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	bt = 1
	cX = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if fe == bt {
		j = cX
		goto a
	}
	cY = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+176))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if uint32(cZ) < uint32(bu) {
		goto ba
	}
	bv = cY
	bw = bt
bb:
	c6 = 8482634
	fh = m.G0
	e = fh - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bw
	c7 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, c7, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	m.StepsLeft = b - 1
	Fn2728(m, e+202, c7, e+32)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fi == 1 {
		goto bc
	}
	fp = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, fp, 87, e+16)
	a = m.M
	b = m.StepsLeft
bd:
	m.G0 = e + 224
	j = cX
	goto a
a9:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	if cS == aD {
		goto be
	}
	cT = cS - aD
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fa == 1 {
		goto bf
	}
	m.StepsLeft = b - 1
	fc = Fn6721(m, cV, cU+aD<<1, cT)
	a = m.M
	b = m.StepsLeft
	cW = fc
bg:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fd
	bs = cW
bh:
	if bs == 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(e5)+16)) = base.I64_extend_i32_u(bs) | -489626271744
	j = 0
	goto a
be:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[17])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+448))
	bs = e9
	goto bh
bf:
	m.StepsLeft = b - 1
	fb = Fn6720(m, cV, aD+cU, cT)
	a = m.M
	b = m.StepsLeft
	cW = fb
	goto bg
bi:
	j = 11
	goto a
ba:
	aE = cY
	x = cZ
	c0 = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch ff - 10 {
	case 0:
		goto bk
	default:
	case 3:
		goto bl
	}
	Z = aE
	aG = x
	aa = c0 + 1
k:
	c5 = aG + 1
	if uint32(c5) < uint32(bu) {
		aE = Z
		x = c5
		c0 = aa
		goto bj
	}
	bv = Z
	bw = aa
	goto bb
bk:
	c4 = 1
	Z = aE + c4
	aG = x
	aa = c4
	goto k
bl:
	aF = 1
	c1 = aE + aF
	c2 = x + aF
	if uint32(bu) <= uint32(c2) {
		Z = c1
		aG = x
		aa = aF
		goto k
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fg == 10 {
		goto bm
	}
	c3 = x
bn:
	Z = c1
	aG = c3
	aa = aF
	goto k
bm:
	c3 = c2
	goto bn
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ab
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = K
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = c8 + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = K + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if c9 != 0 {
		goto bo
	}
bp:
	bx = 1
t:
	fk = *(*int32)(unsafe.Add(a, uint32(K+bx<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fk
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = dc
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bv
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	fm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if fl != 0 {
		goto bq
	}
	dd = 8637602
br:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	fn = m.G0
	de = 16
	aH = fn - de
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, aH+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + de
	df = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if df != 0 {
		goto bs
	}
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if dg != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto bd
bo:
	da = 2
	db = *(*int32)(unsafe.Add(a, uint32(c8)+568))
	if db == 0 {
		bx = da
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c9)+296))
	if fj != db {
		bx = da
		goto t
	}
	goto bp
bq:
	dd = fm
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, dg, fo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bv
b:
	fT = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fT != 1 {
		goto u
	}
	if uint32(o&65535) <= 255 {
		goto bw
	}
	m.StepsLeft = b - 1
	fY = Fn5134(m, i+12)
	a = m.M
	b = m.StepsLeft
	if fY != 0 {
		goto u
	}
	j = 11
	goto a
v:
	if uint32(aI&255) < 10 {
		bI = aI
		goto w
	}
	if uint32((ad-65)&255) <= 25 {
		goto bx
	}
	bI = ad - 87
w:
	if uint32(aJ&255) < 10 {
		bJ = aJ
		goto x
	}
	if uint32((ae-65)&255) <= 25 {
		goto by
	}
	bJ = ae - 87
x:
	if uint32(aK&255) < 10 {
		bK = aK
		goto y
	}
	if uint32((af-65)&255) <= 25 {
		goto bz
	}
	bK = af - 87
y:
	if uint32(aL&255) < 10 {
		bL = aL
		goto z
	}
	if uint32((ag-65)&255) <= 25 {
		goto bA
	}
	bL = ag - 87
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 6
	o = bJ<<8 | bI<<12 | bK&255<<4 | bL&255
	goto b
T:
	o = 47
	goto b
aa:
	if uint32(v-ac) < 4 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = ad - 48
	fr = base.B2i32(uint32(aI&255) < 10)
	if uint32(aI&255) < 10 {
		goto A
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto A
	default:
	}
f:
	if v == ac {
		goto B
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((di-48)&255) < 10 {
		goto C
	}
	switch di - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto C
	default:
	}
B:
	by = 1
	dm = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if fv == by {
		j = dm
		goto a
	}
	dn = 1
	do = *(*int32)(unsafe.Add(a, uint32(y)+176))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if uint32(do) < uint32(bz) {
		goto bB
	}
	bA = dn
	bB = by
bC:
	dv = 8509093
	fy = m.G0
	f = fy - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bB
	dw = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, dw, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bA
	m.StepsLeft = b - 1
	Fn2728(m, f+202, dw, f+32)
	a = m.M
	b = m.StepsLeft
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fz == 1 {
		goto bD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, fG, 87, f+16)
	a = m.M
	b = m.StepsLeft
bE:
	m.G0 = f + 224
	j = dm
	goto a
Z:
	o = 9
	goto b
Y:
	o = 13
	goto b
X:
	o = 10
	goto b
W:
	o = 12
	goto b
V:
	o = 8
	goto b
U:
	o = 92
	goto b
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	aJ = ae - 48
	fs = base.B2i32(uint32(aJ&255) < 10)
	if uint32(aJ&255) < 10 {
		goto bF
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto f
	}
bF:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aK = af - 48
	ft = base.B2i32(uint32(aK&255) < 10)
	if uint32(aK&255) < 10 {
		goto bG
	}
	switch af - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto f
	}
bG:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	aL = ag - 48
	fu = base.B2i32(uint32(aL&255) < 10)
	if uint32(aL&255) < 10 {
		goto v
	}
	switch ag - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto f
	}
C:
	aM = k + 3
	if aM == v {
		L = aM
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if uint32((dj-48)&255) < 10 {
		goto D
	}
	switch dj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
		L = aM
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto B
D:
	aN = k + 4
	if aN == v {
		L = aN
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32((dk-48)&255) < 10 {
		goto bH
	}
	switch dk - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		L = aN
		goto d
	}
bH:
	aO = k + 5
	if aO == v {
		L = aO
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((dl-48)&255) < 10 {
		goto bI
	}
	switch dl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		L = aO
		goto d
	}
bI:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	aP = dn
	z = do
	dp = by
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch fw - 10 {
	case 0:
		goto bK
	default:
	case 3:
		goto bL
	}
	ah = aP
	aR = z
	ai = dp + 1
l:
	du = aR + 1
	if uint32(du) < uint32(bz) {
		aP = ah
		z = du
		dp = ai
		goto bJ
	}
	bA = ah
	bB = ai
	goto bC
bK:
	dt = 1
	ah = aP + dt
	aR = z
	ai = dt
	goto l
bL:
	aQ = 1
	dq = aP + aQ
	dr = z + aQ
	if uint32(bz) <= uint32(dr) {
		ah = dq
		aR = z
		ai = aQ
		goto l
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fx == 10 {
		goto bM
	}
	ds = z
bN:
	ah = dq
	aR = ds
	ai = aQ
	goto l
bM:
	ds = dr
	goto bN
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aj
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = N
	dx = *(*int32)(unsafe.Add(a, uint32(N)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = dx + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = N + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	dy = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if dy != 0 {
		goto bO
	}
bP:
	bC = 1
E:
	fB = *(*int32)(unsafe.Add(a, uint32(N+bC<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = fB
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dB
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bA
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if fC != 0 {
		goto bQ
	}
	dC = 8637602
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	fE = m.G0
	dD = 16
	aS = fE - dD
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, aS+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dE != 0 {
		goto bS
	}
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if dF != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto bE
bO:
	dz = 2
	dA = *(*int32)(unsafe.Add(a, uint32(dx)+568))
	if dA == 0 {
		bC = dz
		goto E
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dy)+296))
	if fA != dA {
		bC = dz
		goto E
	}
	goto bP
bQ:
	dC = fD
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, dF, fF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto bV
ab:
	aT = dH
	B = dI
	dJ = bD
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch fI - 10 {
	case 0:
		goto bX
	default:
	case 3:
		goto bY
	}
	ak = aT
	aV = B
	al = dJ + 1
m:
	dO = aV + 1
	if uint32(dO) < uint32(bE) {
		aT = ak
		B = dO
		dJ = al
		goto bW
	}
	bF = ak
	bG = al
	goto ac
bX:
	dN = 1
	ak = aT + dN
	aV = B
	al = dN
	goto m
bY:
	aU = 1
	dK = aT + aU
	dL = B + aU
	if uint32(bE) <= uint32(dL) {
		ak = dK
		aV = B
		al = aU
		goto m
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fJ == 10 {
		goto bZ
	}
	dM = B
b0:
	ak = dK
	aV = dM
	al = aU
	goto m
bZ:
	dM = dL
	goto b0
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = am
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = O
	dR = *(*int32)(unsafe.Add(a, uint32(O)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = dR + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = O + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	dS = *(*int32)(unsafe.Add(a, uint32(O)+88))
	if dS != 0 {
		goto b1
	}
b2:
	bH = 1
F:
	fN = *(*int32)(unsafe.Add(a, uint32(O+bH<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = fN
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bF
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if fO != 0 {
		goto b3
	}
	dW = 8637602
b4:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	fQ = m.G0
	dX = 16
	aW = fQ - dX
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, aW+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if dY != 0 {
		goto b5
	}
b6:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if dZ != 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto ae
b1:
	dT = 2
	dU = *(*int32)(unsafe.Add(a, uint32(dR)+568))
	if dU == 0 {
		bH = dT
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(dS)+296))
	if fM != dU {
		bH = dT
		goto F
	}
	goto b2
b3:
	dW = fP
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	fR = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, dZ, fR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto b8
bx:
	bI = ad - 55
	goto w
by:
	bJ = ae - 55
	goto x
bz:
	bK = af - 55
	goto y
bA:
	bL = ag - 55
	goto z
G:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f3 + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(an) <= uint32(aX) {
		aZ = aX
		goto H
	}
	aY = aX
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(bM == 34)|base.B2i32(bM == 92)|base.B2i32(uint32(bM) < 32) != 0 {
		aZ = aY
		goto H
	}
	bN = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	if bN != an {
		aY = bN
		goto b9
	}
	aZ = an
H:
	if uint32(aZ) < uint32(an) {
		Y = aZ
		F = aX
		cJ = an
		goto P
	}
	goto g
u:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d2 == fZ {
		goto ca
	}
	d3 = d2
cb:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint16)(unsafe.Add(a, uint32(f2+d3<<1))) = uint16(o)
	goto G
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d0 == fU {
		goto cc
	}
	d1 = d0
cd:
	fX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint8)(unsafe.Add(a, uint32(d1+fX))) = uint8(o)
	goto G
cc:
	m.StepsLeft = b - 1
	fV = Fn1105(m, cI, 1)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d1 = fW
		goto cd
	}
	j = 11
	goto a
ca:
	m.StepsLeft = b - 1
	f0 = Fn1106(m, cI, 1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		f1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d3 = f1
		goto cb
	}
	j = 11
	goto a
aQ:
	a0 = d5
	D = d6
	d7 = bO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch f5 - 10 {
	case 0:
		goto cf
	default:
	case 3:
		goto cg
	}
	ao = a0
	a2 = D
	ap = d7 + 1
n:
	ec = a2 + 1
	if uint32(ec) < uint32(bP) {
		a0 = ao
		D = ec
		d7 = ap
		goto ce
	}
	bQ = ao
	bR = ap
	goto aR
cf:
	eb = 1
	ao = a0 + eb
	a2 = D
	ap = eb
	goto n
cg:
	a1 = 1
	d8 = a0 + a1
	d9 = D + a1
	if uint32(bP) <= uint32(d9) {
		ao = d8
		a2 = D
		ap = a1
		goto n
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if f6 == 10 {
		goto ch
	}
	ea = D
ci:
	ao = d8
	a2 = ea
	ap = a1
	goto n
ch:
	ea = d9
	goto ci
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aq
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = P
	ef = *(*int32)(unsafe.Add(a, uint32(P)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = ef + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = P + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	eg = *(*int32)(unsafe.Add(a, uint32(P)+88))
	if eg != 0 {
		goto cj
	}
ck:
	bS = 1
I:
	ga = *(*int32)(unsafe.Add(a, uint32(P+bS<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = ga
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ej
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bQ
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if gb != 0 {
		goto cl
	}
	ek = 8637602
cm:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ek
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	gd = m.G0
	el = 16
	a3 = gd - el
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, a3+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + el
	em = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if em != 0 {
		goto cn
	}
co:
	en = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if en != 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aT
cj:
	eh = 2
	ei = *(*int32)(unsafe.Add(a, uint32(ef)+568))
	if ei == 0 {
		bS = eh
		goto I
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(eg)+296))
	if f9 != ei {
		bS = eh
		goto I
	}
	goto ck
cl:
	ek = gc
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, en, ge)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto cq
J:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	p = j
	goto c
ag:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ep == bm {
		p = j
		goto c
	}
	eq = ep
	goto J
af:
	eo = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if eo != bm {
		eq = eo
		goto J
	}
	p = j
	goto c
}
func Fn6833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var es, i, aU, E, O, aV, bM, p, et, bN, bO, aW, aq, q, bP, eu int32
	var aX, bQ, bR, ev, bS, bT, P, ar, Q, bU, aY, aZ, bV, ew, c, bW int32
	var ex, R, F, bX, bY, bZ, b0, ey, a0, ez, b1, eA, eB, b2, eC, b3 int32
	var as, b4, b5, eD, eE, b6, C, b7, a1, a2, a3, at, a4, au, b8, b9 int32
	var D, S, a5, a6, ca, eF, cb, a7, cc, r, eG, cd, ce, a8, av, s int32
	var cf, eH, a9, cg, ch, eI, ci, cj, T, aw, U, ck, ba, bb, cl, eJ int32
	var d, cm, eK, V, G, cn, co, cp, cq, eL, bc, eM, cr, eN, eO, cs int32
	var eP, ct, ax, cu, cv, eQ, eR, cw, ay, bd, eS, cx, eT, be, cy, H int32
	var cz, W, k, cA, eU, X, cB, cC, eV, eW, eX, eY, cD, cE, eZ, e0 int32
	var cF, e1, bf, e2, cG, bg, cH, e3, e4, cI, cJ, e5, e6, Y, e7, e8 int32
	var l, t, bh, cK, e9, cL, az, fa, fb, fc, fd, cM, cN, cO, fe, ff int32
	var fg, cP, fh, bi, bj, cQ, u, fi, cR, cS, bk, aA, v, cT, fj, bl int32
	var cU, cV, fk, cW, cX, Z, aB, aa, cY, bm, bn, cZ, fl, e, c0, fm int32
	var ab, I, c1, c2, c3, c4, fn, bo, fo, c5, fp, fq, c6, fr, c7, aC int32
	var c8, c9, fs, ft, ac, da, ad, db, dc, ae, dd, de, af, df, dg, ag int32
	var dh, di, dj, aD, dk, aE, dl, aF, dm, J, bp, dn, w, fu, do, dp int32
	var bq, aG, x, dq, fv, br, dr, ds, fw, dt, du, ah, aH, ai, dv, bs int32
	var bt, dw, fx, f, dx, fy, aj, K, dy, dz, dA, dB, fz, bu, fA, dC int32
	var fB, fC, dD, fD, dE, aI, dF, dG, fE, fF, bv, dH, y, fG, dI, dJ int32
	var bw, aJ, z, dK, fH, bx, dL, dM, fI, dN, dO, ak, aK, al, dP, by int32
	var bz, dQ, fJ, g, dR, fK, am, L, dS, dT, dU, dV, fL, bA, fM, dW int32
	var fN, fO, dX, fP, dY, aL, dZ, d0, fQ, fR, bB, bC, bD, bE, o, fS int32
	var d1, fT, fU, fV, d2, fW, fX, d3, fY, fZ, f0, d4, f1, f2, aM, aN int32
	var aO, bF, aP, aQ, bG, d5, A, f3, d6, d7, bH, aR, B, d8, f4, bI int32
	var d9, ea, f5, eb, ec, an, aS, ao, ed, bJ, bK, ee, f6, h, ef, f7 int32
	var ap, N, eg, eh, ei, ej, f8, bL, f9, ek, ga, gb, el, gc, em, aT int32
	var en, eo, gd, ge, j, gf, ep, eq, er, n int32
	es = m.G0
	i = es - 128
	m.G0 = i
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = aU + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == E {
		goto L
	}
	b6 = O - E
	if uint32(b6) < 8 {
		D = E
		goto o
	}
	C = aU + 8
	b7 = int32(uint32(b6) >> 1)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(a1) < 32 {
		goto e
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if uint32(a2) < 32 {
		goto e
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(C-4))))
	if uint32(a3) < 32 {
		goto e
	}
	at = 34
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(C-6))))
	au = 92
	if base.B2i32(a1 == at)|base.B2i32(uint32(a4) < 32)|(base.B2i32(a2 == at)|base.B2i32(a3 == at))|(base.B2i32(a4 == at)|base.B2i32(a4 == au)|(base.B2i32(a3 == au)|base.B2i32(a2 == au)))|base.B2i32(a1 == au) != 0 {
		goto e
	}
	b8 = C + 8
	b9 = b7 - 4
	if 3 < uint32(b9) {
		C = b8
		b7 = b9
		goto M
	}
	D = b8 - 6
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	if uint32(O) <= uint32(D) {
		bd = D
		goto p
	}
	S = D
	a5 = D - aU - 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if a6 == 92 {
		bd = S
		goto p
	}
	if a6 == 34 {
		goto O
	}
	if uint32(a6) <= 31 {
		goto P
	}
	cw = 2
	ay = S + cw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	if uint32(ay) < uint32(O) {
		S = ay
		a5 = a5 + cw
		goto N
	}
	bd = ay
p:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25954168
	eT = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(eT)
	be = i + 36
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cx | 1
	cy = i + 16
	H = bd
	cz = O
	W = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) < uint32(H) {
		goto R
	}
	l = H
	t = cz
S:
	if uint32(t) <= uint32(l) {
		goto h
	}
	bh = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cK != 92 {
		goto T
	}
	if uint32(t) <= uint32(bh) {
		goto h
	}
	ac = l + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	switch da - 34 {
	case 0, 13, 58:
		o = da
		goto c
	default:
	case 64:
		goto U
	case 68:
		goto V
	case 76:
		goto W
	case 80:
		goto X
	case 82:
		goto Y
	case 83:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	bv = 1
	dH = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if fG == bv {
		j = dH
		goto a
	}
	dI = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+176))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if uint32(dJ) < uint32(bw) {
		goto aa
	}
	by = dI
	bz = bv
ab:
	dQ = 8459893
	fJ = m.G0
	g = fJ - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bz
	dR = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, dR, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = by
	m.StepsLeft = b - 1
	Fn2728(m, g+202, dR, g+32)
	a = m.M
	b = m.StepsLeft
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fK == 1 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, fR, 87, g+16)
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = g + 224
	j = dH
a:
	gf = *(*int32)(unsafe.Add(a, uint32(i)+116))
	switch gf - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		n = j
	}
b:
	m.G0 = i + 128
	m.StepsLeft = b
	return n
L:
	aV = 1
	bM = 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	et = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if et == aV {
		n = bM
		goto b
	}
	bN = 1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+176))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if uint32(bO) < uint32(aW) {
		goto ag
	}
	aY = bN
	aZ = aV
ah:
	bV = 8482690
	ew = m.G0
	c = ew - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ
	bW = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, bW, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	m.StepsLeft = b - 1
	Fn2728(m, c+202, bW, c+32)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ex == 1 {
		goto ai
	}
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, eE, 87, c+16)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = c + 224
	n = bM
	goto b
ag:
	aq = bN
	q = bO
	bP = aV
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch eu - 10 {
	case 0:
		goto al
	default:
	case 3:
		goto am
	}
	P = aq
	ar = q
	Q = bP + 1
i:
	bU = ar + 2
	if uint32(bU) < uint32(aW) {
		aq = P
		q = bU
		bP = Q
		goto ak
	}
	aY = P
	aZ = Q
	goto ah
al:
	bT = 1
	P = aq + bT
	ar = q
	Q = bT
	goto i
am:
	aX = 1
	bQ = aq + aX
	bR = q + 2
	if uint32(aW) <= uint32(bR) {
		P = bQ
		ar = q
		Q = aX
		goto i
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if ev == 10 {
		goto an
	}
	bS = q
ao:
	P = bQ
	ar = bS
	Q = aX
	goto i
an:
	bS = bR
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = R
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = F
	bX = *(*int32)(unsafe.Add(a, uint32(F)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bX + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = F + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	bY = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if bY != 0 {
		goto ap
	}
aq:
	a0 = 1
q:
	ez = *(*int32)(unsafe.Add(a, uint32(F+a0<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ez
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aY
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if eA != 0 {
		goto ar
	}
	b2 = 8637602
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	eC = m.G0
	b3 = 16
	as = eC - b3
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, as+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b4 != 0 {
		goto at
	}
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if b5 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aj
ap:
	bZ = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(bX)+568))
	if b0 == 0 {
		a0 = bZ
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+296))
	if ey != b0 {
		a0 = bZ
		goto q
	}
	goto aq
ar:
	b2 = eB
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, b5, eD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto aw
e:
	D = C - 6
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + 2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.StepsLeft = b - 1
	cb = Fn6721(m, eF, E, int32(uint32(a5)>>1))
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		*(*int64)(unsafe.Add(a, uint32(ca)+16)) = base.I64_extend_i32_u(cb) | -489626271744
		n = 0
		goto b
	}
	n = 11
	goto b
P:
	a7 = 1
	cc = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eG == a7 {
		n = cc
		goto b
	}
	cd = 1
	ce = *(*int32)(unsafe.Add(a, uint32(r)+176))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if uint32(ce) < uint32(a8) {
		goto ax
	}
	ba = cd
	bb = a7
ay:
	cl = 8482594
	eJ = m.G0
	d = eJ - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	cm = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, cm, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ba
	m.StepsLeft = b - 1
	Fn2728(m, d+202, cm, d+32)
	a = m.M
	b = m.StepsLeft
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eK == 1 {
		goto az
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, eR, 87, d+16)
	a = m.M
	b = m.StepsLeft
aA:
	m.G0 = d + 224
	n = cc
	goto b
ax:
	av = cd
	s = ce
	cf = a7
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch eH - 10 {
	case 0:
		goto aC
	default:
	case 3:
		goto aD
	}
	T = av
	aw = s
	U = cf + 1
j:
	ck = aw + 2
	if uint32(ck) < uint32(a8) {
		av = T
		s = ck
		cf = U
		goto aB
	}
	ba = T
	bb = U
	goto ay
aC:
	cj = 1
	T = av + cj
	aw = s
	U = cj
	goto j
aD:
	a9 = 1
	cg = av + a9
	ch = s + 2
	if uint32(a8) <= uint32(ch) {
		T = cg
		aw = s
		U = a9
		goto j
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if eI == 10 {
		goto aE
	}
	ci = s
aF:
	T = cg
	aw = ci
	U = a9
	goto j
aE:
	ci = ch
	goto aF
az:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = V
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = G
	cn = *(*int32)(unsafe.Add(a, uint32(G)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cn + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = G + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	co = *(*int32)(unsafe.Add(a, uint32(G)+88))
	if co != 0 {
		goto aG
	}
aH:
	bc = 1
r:
	eM = *(*int32)(unsafe.Add(a, uint32(G+bc<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = eM
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ba
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	eO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if eN != 0 {
		goto aI
	}
	cs = 8637602
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	eP = m.G0
	ct = 16
	ax = eP - ct
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, ax+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cu != 0 {
		goto aK
	}
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cv != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto aA
aG:
	cp = 2
	cq = *(*int32)(unsafe.Add(a, uint32(cn)+568))
	if cq == 0 {
		bc = cp
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(co)+296))
	if eL != cq {
		bc = cp
		goto r
	}
	goto aH
aI:
	cs = eO
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, cv, eQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto aN
aO:
	bG = 1
	d5 = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if f3 == bG {
		j = d5
		goto a
	}
	d6 = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+176))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if uint32(d7) < uint32(bH) {
		goto aP
	}
	bJ = d6
	bK = bG
aQ:
	ee = 8493761
	f6 = m.G0
	h = f6 - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bK
	ef = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ef, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bJ
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ef, h+32)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if f7 == 1 {
		goto aR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, ge, 87, h+16)
	a = m.M
	b = m.StepsLeft
aS:
	m.G0 = h + 224
	j = d5
	goto a
h:
	goto aO
R:
	k = i + 12
	cA = i + 16
	eU = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if eU != 1 {
		bf = W
		goto s
	}
	if uint32(H) <= uint32(W) {
		goto aT
	}
	X = W
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(cB) <= 255 {
		goto aV
	}
	m.StepsLeft = b - 1
	e1 = Fn5134(m, k)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		bf = X
		goto s
	}
	Y = 0
f:
	if Y == 0 {
		goto aW
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e8
	t = e7
	goto S
t:
	Y = 1
	goto f
s:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cG = H - bf
	bg = int32(uint32(cG) >> 1)
	cH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e2) < uint32(bg+cH) {
		goto aX
	}
	cI = cH
aY:
	cJ = cG & -2
	if cJ != 0 {
		goto aZ
	}
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e6 + bg
	goto t
aT:
	Y = 1
	goto f
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cC == eV {
		goto a1
	}
	cD = cB
	cE = cC
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(eZ+cE))) = uint8(cD)
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e0 + 1
	cF = X + 2
	if uint32(cF) < uint32(H) {
		X = cF
		goto aU
	}
	goto t
a1:
	m.StepsLeft = b - 1
	eW = Fn1105(m, cA, 1)
	a = m.M
	b = m.StepsLeft
	if eW != 0 {
		eX = *(*int32)(unsafe.Add(a, uint32(k)+16))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
		cD = eY
		cE = eX
		goto a2
	}
	Y = 0
	goto f
aX:
	m.StepsLeft = b - 1
	e3 = Fn1106(m, cA, bg)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
		cI = e4
		goto aY
	}
	Y = 0
	goto f
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	base.MemoryCopy(m, e5+cI<<1, bf, cJ)
	goto a0
aW:
	j = 11
	goto a
T:
	if cK == 34 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	bj = 1
	cQ = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if fi == bj {
		j = cQ
		goto a
	}
	cR = 1
	cS = *(*int32)(unsafe.Add(a, uint32(u)+176))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if uint32(cS) < uint32(bk) {
		goto a4
	}
	bm = cR
	bn = bj
a5:
	cZ = 8482634
	fl = m.G0
	e = fl - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bn
	c0 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, c0, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bm
	m.StepsLeft = b - 1
	Fn2728(m, e+202, c0, e+32)
	a = m.M
	b = m.StepsLeft
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if fm == 1 {
		goto a6
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, ft, 87, e+16)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = e + 224
	j = cQ
	goto a
a3:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	if cL == az {
		goto a8
	}
	cM = cL - az
	cN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fe == 1 {
		goto a9
	}
	m.StepsLeft = b - 1
	fg = Fn6721(m, cO, cN+az<<1, cM)
	a = m.M
	b = m.StepsLeft
	cP = fg
ba:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fh
	bi = cP
bb:
	if bi == 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(e9)+16)) = base.I64_extend_i32_u(bi) | -489626271744
	j = 0
	goto a
a8:
	fa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[17])))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+448))
	bi = fd
	goto bb
a9:
	m.StepsLeft = b - 1
	ff = Fn6720(m, cO, cN+az, cM)
	a = m.M
	b = m.StepsLeft
	cP = ff
	goto ba
bc:
	j = 11
	goto a
a4:
	aA = cR
	v = cS
	cT = bj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	switch fj - 10 {
	case 0:
		goto be
	default:
	case 3:
		goto bf
	}
	Z = aA
	aB = v
	aa = cT + 1
k:
	cY = aB + 2
	if uint32(cY) < uint32(bk) {
		aA = Z
		v = cY
		cT = aa
		goto bd
	}
	bm = Z
	bn = aa
	goto a5
be:
	cX = 1
	Z = aA + cX
	aB = v
	aa = cX
	goto k
bf:
	bl = 1
	cU = aA + bl
	cV = v + 2
	if uint32(bk) <= uint32(cV) {
		Z = cU
		aB = v
		aa = bl
		goto k
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if fk == 10 {
		goto bg
	}
	cW = v
bh:
	Z = cU
	aB = cW
	aa = bl
	goto k
bg:
	cW = cV
	goto bh
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ab
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = I
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = c1 + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = I + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if c2 != 0 {
		goto bi
	}
bj:
	bo = 1
u:
	fo = *(*int32)(unsafe.Add(a, uint32(I+bo<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fo
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = c5
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bm
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if fp != 0 {
		goto bk
	}
	c6 = 8637602
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	fr = m.G0
	c7 = 16
	aC = fr - c7
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, aC+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + c7
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c8 != 0 {
		goto bm
	}
bn:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if c9 != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto a7
bi:
	c3 = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(c1)+568))
	if c4 == 0 {
		bo = c3
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c2)+296))
	if fn != c4 {
		bo = c3
		goto u
	}
	goto bj
bk:
	c6 = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, c9, fs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bp
c:
	fS = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if fS != 1 {
		goto v
	}
	if uint32(o&65535) <= 255 {
		goto bq
	}
	m.StepsLeft = b - 1
	fX = Fn5134(m, i+12)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		goto v
	}
	j = 11
	goto a
w:
	if uint32(dc) <= 9 {
		bB = db
		goto x
	}
	if uint32((ad-65)&65535) <= 25 {
		goto br
	}
	bB = ad - 87
x:
	if uint32(de) <= 9 {
		bC = dd
		goto y
	}
	if uint32((ae-65)&65535) <= 25 {
		goto bs
	}
	bC = ae - 87
y:
	if uint32(dg) <= 9 {
		bD = df
		goto z
	}
	if uint32((af-65)&65535) <= 25 {
		goto bt
	}
	bD = af - 87
z:
	if uint32(di) <= 9 {
		bE = dh
		goto A
	}
	if uint32((ag-65)&65535) <= 25 {
		goto bu
	}
	bE = ag - 87
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 12
	o = bC<<8 | bB<<12 | bD&255<<4 | bE&255
	goto c
U:
	o = 8
	goto c
Z:
	if uint32(t-ac) < 8 {
		goto g
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	db = ad - 48
	dc = db & 65535
	if uint32(dc) < 10 {
		goto B
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto B
	default:
	}
g:
	if t == ac {
		goto C
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32((dj-48)&65535) < 10 {
		goto D
	}
	switch dj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
C:
	bp = 1
	dn = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if fu == bp {
		j = dn
		goto a
	}
	do = 1
	dp = *(*int32)(unsafe.Add(a, uint32(w)+176))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if uint32(dp) < uint32(bq) {
		goto bv
	}
	bs = do
	bt = bp
bw:
	dw = 8509093
	fx = m.G0
	f = fx - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bt
	dx = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, dx, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bs
	m.StepsLeft = b - 1
	Fn2728(m, f+202, dx, f+32)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fy == 1 {
		goto bx
	}
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, fF, 87, f+16)
	a = m.M
	b = m.StepsLeft
by:
	m.G0 = f + 224
	j = dn
	goto a
Y:
	o = 9
	goto c
X:
	o = 13
	goto c
W:
	o = 10
	goto c
V:
	o = 12
	goto c
B:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	dd = ae - 48
	de = dd & 65535
	if uint32(de) < 10 {
		goto bz
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto g
	}
bz:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	df = af - 48
	dg = df & 65535
	if uint32(dg) < 10 {
		goto bA
	}
	switch af - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto g
	}
bA:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l)+10)))
	dh = ag - 48
	di = dh & 65535
	if uint32(di) < 10 {
		goto w
	}
	switch ag - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto w
	default:
		goto g
	}
D:
	aD = l + 6
	if aD == t {
		J = aD
		goto d
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32((dk-48)&65535) < 10 {
		goto E
	}
	switch dk - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
		J = aD
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto C
E:
	aE = l + 8
	if aE == t {
		J = aE
		goto d
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32((dl-48)&65535) < 10 {
		goto bB
	}
	switch dl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		J = aE
		goto d
	}
bB:
	aF = l + 10
	if aF == t {
		J = aF
		goto d
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if uint32((dm-48)&65535) < 10 {
		goto bC
	}
	switch dm - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		J = aF
		goto d
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	aG = do
	x = dp
	dq = bp
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch fv - 10 {
	case 0:
		goto bE
	default:
	case 3:
		goto bF
	}
	ah = aG
	aH = x
	ai = dq + 1
l:
	dv = aH + 2
	if uint32(dv) < uint32(bq) {
		aG = ah
		x = dv
		dq = ai
		goto bD
	}
	bs = ah
	bt = ai
	goto bw
bE:
	du = 1
	ah = aG + du
	aH = x
	ai = du
	goto l
bF:
	br = 1
	dr = aG + br
	ds = x + 2
	if uint32(bq) <= uint32(ds) {
		ah = dr
		aH = x
		ai = br
		goto l
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if fw == 10 {
		goto bG
	}
	dt = x
bH:
	ah = dr
	aH = dt
	ai = br
	goto l
bG:
	dt = ds
	goto bH
bx:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aj
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = K
	dy = *(*int32)(unsafe.Add(a, uint32(K)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = dy + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = K + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	dz = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if dz != 0 {
		goto bI
	}
bJ:
	bu = 1
F:
	fA = *(*int32)(unsafe.Add(a, uint32(K+bu<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = fA
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bs
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if fB != 0 {
		goto bK
	}
	dD = 8637602
bL:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = dD
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	fD = m.G0
	dE = 16
	aI = fD - dE
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, aI+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dF != 0 {
		goto bM
	}
bN:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if dG != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto by
bI:
	dA = 2
	dB = *(*int32)(unsafe.Add(a, uint32(dy)+568))
	if dB == 0 {
		bu = dA
		goto F
	}
	fz = *(*int32)(unsafe.Add(a, uint32(dz)+296))
	if fz != dB {
		bu = dA
		goto F
	}
	goto bJ
bK:
	dD = fC
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, dG, fE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto bP
aa:
	aJ = dI
	z = dJ
	dK = bv
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch fH - 10 {
	case 0:
		goto bR
	default:
	case 3:
		goto bS
	}
	ak = aJ
	aK = z
	al = dK + 1
m:
	dP = aK + 2
	if uint32(dP) < uint32(bw) {
		aJ = ak
		z = dP
		dK = al
		goto bQ
	}
	by = ak
	bz = al
	goto ab
bR:
	dO = 1
	ak = aJ + dO
	aK = z
	al = dO
	goto m
bS:
	bx = 1
	dL = aJ + bx
	dM = z + 2
	if uint32(bw) <= uint32(dM) {
		ak = dL
		aK = z
		al = bx
		goto m
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if fI == 10 {
		goto bT
	}
	dN = z
bU:
	ak = dL
	aK = dN
	al = bx
	goto m
bT:
	dN = dM
	goto bU
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = am
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = L
	dS = *(*int32)(unsafe.Add(a, uint32(L)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = dS + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = L + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	dT = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if dT != 0 {
		goto bV
	}
bW:
	bA = 1
G:
	fM = *(*int32)(unsafe.Add(a, uint32(L+bA<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = fM
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = by
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if fN != 0 {
		goto bX
	}
	dX = 8637602
bY:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	fP = m.G0
	dY = 16
	aL = fP - dY
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, aL+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + dY
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if dZ != 0 {
		goto bZ
	}
b0:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if d0 != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto ad
bV:
	dU = 2
	dV = *(*int32)(unsafe.Add(a, uint32(dS)+568))
	if dV == 0 {
		bA = dU
		goto G
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dT)+296))
	if fL != dV {
		bA = dU
		goto G
	}
	goto bW
bX:
	dX = fO
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, d0, fQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto b2
br:
	bB = ad - 55
	goto x
bs:
	bC = ae - 55
	goto y
bt:
	bD = af - 55
	goto z
bu:
	bE = ag - 55
	goto A
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f2 + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aN) <= uint32(aM) {
		aQ = aM
		goto I
	}
	aO = aM
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(bF == 34)|base.B2i32(bF == 92)|base.B2i32(uint32(bF) < 32) != 0 {
		aQ = aO
		goto I
	}
	aP = aO + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	if uint32(aP) < uint32(aN) {
		aO = aP
		goto b3
	}
	aQ = aP
I:
	if uint32(aQ) < uint32(aN) {
		H = aQ
		cz = aN
		W = aM
		goto Q
	}
	goto h
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d3 == fY {
		goto b4
	}
	d4 = d3
b5:
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint16)(unsafe.Add(a, uint32(f1+d4<<1))) = uint16(o)
	goto H
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if d1 == fT {
		goto b6
	}
	d2 = d1
b7:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*uint8)(unsafe.Add(a, uint32(d2+fW))) = uint8(o)
	goto H
b6:
	m.StepsLeft = b - 1
	fU = Fn1105(m, cy, 1)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		fV = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d2 = fV
		goto b7
	}
	j = 11
	goto a
b4:
	m.StepsLeft = b - 1
	fZ = Fn1106(m, cy, 1)
	a = m.M
	b = m.StepsLeft
	if fZ != 0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
		d4 = f0
		goto b5
	}
	j = 11
	goto a
aP:
	aR = d6
	B = d7
	d8 = bG
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	switch f4 - 10 {
	case 0:
		goto b9
	default:
	case 3:
		goto ca
	}
	an = aR
	aS = B
	ao = d8 + 1
n:
	ed = aS + 2
	if uint32(ed) < uint32(bH) {
		aR = an
		B = ed
		d8 = ao
		goto b8
	}
	bJ = an
	bK = ao
	goto aQ
b9:
	ec = 1
	an = aR + ec
	aS = B
	ao = ec
	goto n
ca:
	bI = 1
	d9 = aR + bI
	ea = B + 2
	if uint32(bH) <= uint32(ea) {
		an = d9
		aS = B
		ao = bI
		goto n
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if f5 == 10 {
		goto cb
	}
	eb = B
cc:
	an = d9
	aS = eb
	ao = bI
	goto n
cb:
	eb = ea
	goto cc
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = ap
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = N
	eg = *(*int32)(unsafe.Add(a, uint32(N)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = eg + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = N + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	eh = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if eh != 0 {
		goto cd
	}
ce:
	bL = 1
J:
	f9 = *(*int32)(unsafe.Add(a, uint32(N+bL<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = f9
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ek
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bJ
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ee
	if ga != 0 {
		goto cf
	}
	el = 8637602
cg:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = el
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	gc = m.G0
	em = 16
	aT = gc - em
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, aT+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + em
	en = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if en != 0 {
		goto ch
	}
ci:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if eo != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aS
cd:
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(eg)+568))
	if ej == 0 {
		bL = ei
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(eh)+296))
	if f8 != ej {
		bL = ei
		goto J
	}
	goto ce
cf:
	el = gb
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, eo, gd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto ck
K:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
af:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if eq == be {
		n = j
		goto b
	}
	er = eq
	goto K
ae:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ep != be {
		er = ep
		goto K
	}
	n = j
	goto b
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, cq, b, d, H, cr, cs, ct, cu, aB, p, aC, cv, aD, cw, cx int32
	var cy, cz, cA, cB, f, ad, cC, aE, cD, aF, aG, cE, cF, aH, aI, cG int32
	var cH, v, i, cI, cJ, cK, ae, af, cL, I, cM, cN, cO, cP, aJ, cQ int32
	var aK, aL, cR, cS, cT, ag, cU, cV, cW, q, aM, cX, aN, cY, cZ, c0 int32
	var c1, c2, c3, g, ah, c4, aO, c5, aP, aQ, c6, c7, aR, aS, c8, c9 int32
	var w, j, da, db, dc, x, ai, dd, aT, aU, de, df, dg, aV, y, aj int32
	var aW, dh, di, aX, dj, dk, dl, dm, dn, do, dp, dq, D, dr, r, aY int32
	var aZ, ak, a0, J, al, ds, am, a1, an, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ao, dt, du, ba, bb, dv, bc, dw, k, dx, bd, dy, be, bf, dz int32
	var dA, dB, dC, ap, dD, dE, dF, s, bg, dG, bh, dH, dI, dJ, dK, dL int32
	var dM, h, aq, dN, bi, dO, bj, bk, dP, dQ, bl, bm, dR, dS, z, l int32
	var dT, dU, dV, ar, as, dW, K, dX, dY, dZ, bn, d0, n, d1, bo, d2 int32
	var bp, bq, d3, d4, d5, d6, br, L, N, d7, O, P, d8, d9, bs, ea int32
	var o, eb, bt, ec, bu, bv, at, ed, ee, ef, eg, bw, eh, e, t, au int32
	var bx, by, bz, bA, u, Q, ei, R, bB, bC, bD, ej, ek, el, S, bE int32
	var av, bF, em, aw, bG, en, eo, ep, eq, er, bH, es, bI, bJ, bK, et int32
	var eu, ev, T, bL, bM, bN, ew, ex, ey, ez, eA, eB, eC, bO, bP, bQ int32
	var E, eD, eE, bR, eF, eG, eH, eI, bS, U, eJ, eK, bT, eL, eM, bU int32
	var V, eN, eO, bV, F, eP, eQ, bW, W, eR, eS, X, eT, eU, Y int32
	var ax, bX, eV, bY, bZ, eW, eX, eY, eZ, e0, e1, e2, Z, e3, e4, b0 int64
	var b1, b2, ay, b3, b4, G, az, b5, b6, b7, aA, A, b8, B, b9, ca int64
	var cb, cc, cd, ce, cf, cg, e5, ch, ci, cj, e6, e7, e8, ck, cl, e9 int64
	var aa, C, cm, cn, fa, fb, ab, co, cp, fc, fd int64
	var fe float64
	ac = 0
	cq = m.G0
	b = cq - 272
	m.G0 = b
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	bX = ax & -4294967296
	if bX != -489626271744 {
		goto H
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(ax)
	bF = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	em = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	bG = b - -64
	m.StepsLeft = c - 1
	en = Fn8272(m, l0, b+76, b+80, bG)
	a = m.M
	c = m.StepsLeft
	if en == aw {
		bR = ac
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 208 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ep == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	eq = Fn7777(m, l0, bG, b+224)
	a = m.M
	c = m.StepsLeft
	if eq != 0 {
		goto u
	}
	E = 0
g:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	bR = E
I:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	Y = bR
s:
	m.G0 = b + 272
	m.StepsLeft = c
	return Y
h:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	Y = X
	goto s
i:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	X = W
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	W = I
	goto i
e:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	X = F
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	F = D
	goto e
j:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	X = V
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	V = K
	goto j
y:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	X = bT
	goto h
k:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	bT = U
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	U = 0
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	E = 0
	goto g
f:
	bO = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, bO, 1)
	a = m.M
	c = m.StepsLeft
	E = bO
	goto g
l:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc
	eC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eC
	fd = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = fd
	E = 1
	goto g
J:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 14 <= eB {
		goto f
	}
	goto l
K:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	U = at
	goto k
L:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	F = 0
	goto e
H:
	if bX == -498216206336 {
		goto M
	}
	bE = 0
	m.StepsLeft = c - 1
	av = Fn6416(m, l0, bE, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if av == bE {
		Y = ac
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	Y = ac
	goto s
M:
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	H = base.I32_wrap_i64(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu == 25536320 {
		goto N
	}
	aB = b + 76
	p = H
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if cv&48 != 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cw != 25437567 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+672))
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cy == cA {
		goto R
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+9)))
	if cB != 0 {
		v = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if f == 0 {
		v = f
		goto b
	}
	ad = f & -1048576
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cC != 0 {
		v = f
		goto b
	}
	aE = ad - -64
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(f)>>6)&16380-256)))))
	aF = int32(uint32(f) >> 3)
	if int32(uint32(cD)>>(uint(aF)%32))&1 != 0 {
		v = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if cE != 0 {
		goto S
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if cF == 1 {
		v = f
		goto b
	}
	aH = 1
	aI = aF&131071 + aH
	cG = 0
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(aI)>>3)&32764-256)))))
	if int32(uint32(cH)>>(uint(aI)%32))&aH == cG {
		v = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	v = f
b:
	i = v
m:
	if i != 0 {
		goto T
	}
U:
	if i == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK != 25536320 {
		goto B
	}
	ae = i
V:
	af = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	eV = *(*int64)(unsafe.Add(a, uint32(ae+24)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	I = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.StepsLeft = c - 1
	cO = Fn1079(m, cN, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if cO == I {
		W = I
		goto i
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bZ = bY & -4294967296
	if bZ != -523986010112 {
		goto W
	}
X:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = eW
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af & 255
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(af)>>8) & 15
	*(*int32)(unsafe.Add(a, uint32(l3))) = af >> 12
	W = 1
	goto i
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == 25542440 {
		goto Y
	}
	q = ag
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if cX&48 != 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if cY != 25437567 {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+672))
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c0 == c2 {
		goto ac
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+9)))
	if c3 != 0 {
		w = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if g == 0 {
		w = g
		goto c
	}
	ah = g & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c4 != 0 {
		w = g
		goto c
	}
	aO = ah - -64
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO+int32(uint32(g)>>6)&16380-256)))))
	aP = int32(uint32(g) >> 3)
	if int32(uint32(c5)>>(uint(aP)%32))&1 != 0 {
		w = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if c6 != 0 {
		goto ad
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if c7 == 1 {
		w = g
		goto c
	}
	aR = 1
	aS = aP&131071 + aR
	c8 = 0
	c9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO+int32(uint32(aS)>>3)&32764-256)))))
	if int32(uint32(c9)>>(uint(aS)%32))&aR == c8 {
		w = g
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
	w = g
c:
	j = w
n:
	if j != 0 {
		goto ae
	}
af:
	if j == 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != 25542440 {
		goto C
	}
	x = j
ag:
	eX = int64(*(*int8)(unsafe.Add(a, uint32(x+40))))
	fe = *(*float64)(unsafe.Add(a, uint32(x+16)))
	eY = *(*int64)(unsafe.Add(a, uint32(x+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(x+32)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(eY)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536176
	aU = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_trunc_sat_f64_s(fe)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eX&4294967295 | -541165879296
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dg)))
	y = b + 96
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aj == 0 {
		goto ah
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aV != dh {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	aX = di
ai:
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if aX == dm {
		goto aj
	}
D:
	eZ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aU
	m.StepsLeft = c - 1
	dn = Fn8289(m, l0, b+260)
	a = m.M
	c = m.StepsLeft
	if dn == 0 {
		goto L
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(y))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
aj:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e4
	m.StepsLeft = c - 1
	dr = Fn8290(m, l0, y, b+56)
	a = m.M
	c = m.StepsLeft
	if dr == D {
		F = D
		goto e
	}
	r = b + 208
	aY = b + 248
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	b1 = 1000000000
	b2 = base.I64_div_s(b0, b1)
	ay = b0 - b2*b1
	aZ = base.I32_wrap_i64(ay)
	if ay < 0 {
		goto ak
	}
	ak = aZ
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	J = a0 + ak
	if base.B2i32(ak < 0) == base.B2i32(J < a0) {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ae = H
	goto V
P:
	i = p
	goto m
Q:
	i = p
	goto m
R:
	i = p
	goto m
S:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	i = f
	goto m
T:
	if p != i {
		p = i
		goto O
	}
	goto U
W:
	if bZ != -498216206336 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	aK = base.I32_wrap_i64(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aL
	if aK == 0 {
		bW = aL
		goto v
	}
	m.StepsLeft = c - 1
	cR = Fn8036(m, l0, b+216, b+248)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cR == 0 {
		W = I
		goto i
	}
	goto X
an:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	m.StepsLeft = c - 1
	cP = Fn6542(m, l0, l2, b+248)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if aJ != 0 {
		goto ao
	}
ap:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = cQ
	goto v
ao:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto ap
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == 25540488 {
		goto aq
	}
	s = ap
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if dG&48 != 0 {
		goto as
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if dH != 25437567 {
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+672))
	dK = *(*int32)(unsafe.Add(a, uint32(bg)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dJ == dL {
		goto au
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+9)))
	if dM != 0 {
		z = 0
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if h == 0 {
		z = h
		goto d
	}
	aq = h & -1048576
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dN != 0 {
		z = h
		goto d
	}
	bi = aq - -64
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi+int32(uint32(h)>>6)&16380-256)))))
	bj = int32(uint32(h) >> 3)
	if int32(uint32(dO)>>(uint(bj)%32))&1 != 0 {
		z = h
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	if dP != 0 {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if dQ == 1 {
		z = h
		goto d
	}
	bl = 1
	bm = bj&131071 + bl
	dR = 0
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi+int32(uint32(bm)>>3)&32764-256)))))
	if int32(uint32(dS)>>(uint(bm)%32))&bl == dR {
		z = h
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, h)
	a = m.M
	c = m.StepsLeft
	z = h
d:
	l = z
o:
	if l != 0 {
		goto aw
	}
ax:
	if l == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dV != 25540488 {
		goto E
	}
	ar = l
ay:
	as = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	e8 = *(*int64)(unsafe.Add(a, uint32(ar+32)))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	K = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.StepsLeft = c - 1
	dZ = Fn1079(m, dY, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if dZ == K {
		V = K
		goto j
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	cl = ck & -4294967296
	if cl != -523986010112 {
		goto az
	}
aA:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = e9
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = as & 255
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(as)>>8) & 15
	*(*int32)(unsafe.Add(a, uint32(l3))) = as >> 12
	V = 1
	goto j
Y:
	x = ag
	goto ag
aa:
	j = q
	goto n
ab:
	j = q
	goto n
ac:
	j = q
	goto n
ad:
	m.StepsLeft = c - 1
	Fn3537(m, g)
	a = m.M
	c = m.StepsLeft
	j = g
	goto n
ae:
	if q != j {
		q = j
		goto Z
	}
	goto af
ah:
	aW = 0
	if aV == aW {
		aX = aW
		goto ai
	}
	goto D
aB:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = ci & -4294967296
	if cj != -523986010112 {
		goto aC
	}
aD:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e6
	dC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dC
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = e7
	F = 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ak = aZ + 1000000000
	goto al
am:
	b3 = ay>>63 + b2
	b4 = *(*int64)(unsafe.Add(a, uint32(aY)))
	G = b4 + b3
	al = base.B2i32(b3 < 0) ^ base.B2i32(G < b4)
	if 1000000000 <= J {
		goto aE
	}
	if al != 0 {
		goto F
	}
	b7 = G
	am = J
aF:
	a1 = 1000000
	an = base.I32_div_s(am, a1)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = an
	a2 = am - an*a1
	a3 = 1000
	a4 = base.I32_div_s(a2, a3)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = a2 - a4*a3
	aA = 1000
	A = base.I64_extend_i32_s(an) + b7*aA
	b8 = base.I64_div_s(A, aA)
	B = 63
	b9 = 60
	ca = base.I64_rem_s((A-b8*aA)>>(uint(B)%64)+b8, b9)
	a5 = 60
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = base.I32_wrap_i64(ca>>(uint(B)%64))&a5 + base.I32_wrap_i64(ca)
	cb = 60000
	cc = base.I64_div_s(A, cb)
	cd = base.I64_rem_s((A-cc*cb)>>(uint(B)%64)+cc, b9)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = base.I32_wrap_i64(cd>>(uint(B)%64))&a5 + base.I32_wrap_i64(cd)
	ce = 3600000
	cf = base.I64_div_s(A, ce)
	cg = base.I64_rem_s((A-cf*ce)>>(uint(B)%64)+cf, int64(24))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = base.I32_wrap_i64(cg>>(uint(B)%64))&24 + base.I32_wrap_i64(cg)
	e5 = base.I64_div_u_s(A+46387767571200000, int64(86400000))
	a6 = 3
	a7 = base.I32_wrap_i64(e5)<<2 | a6
	a8 = 146097
	a9 = base.I32_div_u_s(a7, a8)
	ch = base.I64_extend_i32_u(a7-a9*a8|a6) * 2939745
	ao = base.I32_wrap_i64(ch)
	dt = base.B2i32(3598247879 < uint32(ao))
	*(*int32)(unsafe.Add(a, uint32(r))) = a9*100 + base.I32_wrap_i64(int64(uint64(ch)>>32)) + dt - 1468000
	du = base.I32_div_u_s(ao, int32(11758980))
	ba = du*2141 + 132377
	if 3598247879 < uint32(ao) {
		goto aG
	}
	bb = 1
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = int32(uint32(ba)>>16) + bb
	dv = base.I32_div_u_s(ba&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dv + 1
	goto aB
aE:
	az = G + 1
	ds = base.B2i32(az < G)
	if al|ds != 0 {
		goto F
	}
	if az < G {
		goto aI
	}
	b5 = az
aJ:
	if al != 0 {
		goto aK
	}
	b6 = b5
aL:
	b7 = b6
	am = J - 1000000000
	goto aF
aI:
	b5 = 0
	goto aJ
aK:
	b6 = 1
	goto aL
aG:
	bb = -11
	goto aH
aC:
	if cj != -498216206336 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	be = base.I32_wrap_i64(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bf
	if be == 0 {
		bV = bf
		goto w
	}
	m.StepsLeft = c - 1
	dz = Fn8036(m, l0, b+256, b+56)
	a = m.M
	c = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	if dz == 0 {
		F = D
		goto e
	}
	goto aD
aM:
	bc = 0
	dw = m.G0
	k = dw - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bc
	m.StepsLeft = c - 1
	dx = Fn6542(m, l0, l2, k+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(k))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, k)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bc
	if bd != 0 {
		goto aN
	}
aO:
	m.G0 = k + 16
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = dy
	goto w
aN:
	m.StepsLeft = c - 1
	Fn1062(m, bd)
	a = m.M
	c = m.StepsLeft
	goto aO
E:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 208 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25524824
	br = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d6
	L = 0
	N = b + 224
	m.StepsLeft = c - 1
	d7 = Fn7780(m, l0, aB, N)
	a = m.M
	c = m.StepsLeft
	if d7 == L {
		bT = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536196
	O = b + 96
	P = 0
	base.MemoryFill(m, O, P, int32(112))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	aa = -1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	m.StepsLeft = c - 1
	d9 = Fn7820(m, l0, N, aB, 8577, P, P, O)
	a = m.M
	c = m.StepsLeft
	if d9 == P {
		U = L
		goto k
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = cm & -4294967296
	if cn != -523986010112 {
		goto aP
	}
	bw = L
aQ:
	eh = m.G0
	e = eh - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	au = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if au == 0 {
		goto aR
	}
	if t&384 == 0 {
		u = 8519562
		goto a
	}
	if t&1 == 0 {
		u = 8399302
		goto a
	}
	bx = au & 255
	if uint32(bx-5) < 11 {
		goto G
	}
	switch bx - 1 {
	case 0, 2:
		goto G
	case 1, 3:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ar = ap
	goto ay
as:
	l = s
	goto o
at:
	l = s
	goto o
au:
	l = s
	goto o
av:
	m.StepsLeft = c - 1
	Fn3537(m, h)
	a = m.M
	c = m.StepsLeft
	l = h
	goto o
aw:
	if s != l {
		s = l
		goto ar
	}
	goto ax
az:
	if cl != -498216206336 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	bp = base.I32_wrap_i64(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bq
	if bp == 0 {
		bU = bq
		goto x
	}
	m.StepsLeft = c - 1
	d3 = Fn8036(m, l0, b+216, b+248)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d3 == 0 {
		V = K
		goto j
	}
	goto aA
aT:
	bn = 0
	d0 = m.G0
	n = d0 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bn
	m.StepsLeft = c - 1
	d1 = Fn6542(m, l0, l2, n+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(n))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, n)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bn
	if bo != 0 {
		goto aU
	}
aV:
	m.G0 = n + 16
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = d2
	goto x
aU:
	m.StepsLeft = c - 1
	Fn1062(m, bo)
	a = m.M
	c = m.StepsLeft
	goto aV
aP:
	if cn != -498216206336 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	bu = base.I32_wrap_i64(cm)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bv
	if bu == 0 {
		bS = bv
		goto z
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	m.StepsLeft = c - 1
	ed = Fn8036(m, l0, b+256, b+56)
	a = m.M
	c = m.StepsLeft
	if ed == at {
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	bw = ee
	goto aQ
aW:
	bs = 0
	ea = m.G0
	o = ea - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bs
	m.StepsLeft = c - 1
	eb = Fn6542(m, l0, l2, o+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(o))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, o)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bs
	if bt != 0 {
		goto aX
	}
aY:
	m.G0 = o + 16
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = ec
	goto z
aX:
	m.StepsLeft = c - 1
	Fn1062(m, bt)
	a = m.M
	c = m.StepsLeft
	goto aY
aZ:
	U = S
	goto k
p:
	m.G0 = e + 16
	goto aZ
t:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = c - 1
	ei = Fn7796(m, l0, au, O, bw, e+4)
	a = m.M
	c = m.StepsLeft
	if ei == Q {
		S = Q
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(R+271820) < 547580 {
		goto q
	}
	if R < 0 {
		goto a0
	}
	if R != 275760 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC == 9 {
		goto a1
	}
	bD = base.B2i32(bC < 10)
a2:
	if bD != 0 {
		goto q
	}
r:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	S = Q
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, e)
	a = m.M
	c = m.StepsLeft
	S = 0
	goto p
aR:
	if t&8192 == 0 {
		u = 8464644
		goto a
	}
	if t&1 == 0 {
		u = 8399302
		goto a
	}
	if t&384 != 0 {
		goto t
	}
	u = 8488334
	goto a
G:
	by = 2
	bz = t & by
	if int32(uint32(bz)>>1) != int32(uint32(t&4)>>(uint(by)%32)) {
		goto a3
	}
	if t&8196 != 0 {
		goto t
	}
	u = 8464920
	goto a
aS:
	if t&8192 != 0 {
		goto t
	}
	u = 8464644
	goto a
a3:
	if bz != 0 {
		goto a4
	}
	bA = 8536996
a5:
	u = bA
	goto a
a4:
	bA = 8464920
	goto a5
q:
	fa = *(*int64)(unsafe.Add(a, uint32(N)))
	el = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = el
	fb = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fb
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = fa
	S = 1
	goto p
a1:
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 14 <= ek {
		goto r
	}
	goto q
a6:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ej <= 18 {
		goto r
	}
	goto q
a0:
	if R != -271821 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bB == 4 {
		goto a6
	}
	bD = base.B2i32(3 < bB)
	goto a2
u:
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	cp = co & -4294967296
	if cp == -523986010112 {
		goto a7
	}
	if cp != -498216206336 {
		goto a8
	}
	bI = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = base.I32_wrap_i64(co)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	if bJ == 0 {
		bP = bI
		bQ = bK
		goto A
	}
	m.StepsLeft = c - 1
	et = Fn8036(m, l0, b+256, b+268)
	a = m.M
	c = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if et == 0 {
		E = 0
		goto g
	}
a7:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(T+271820) < 547580 {
		goto l
	}
	if T < 0 {
		goto a9
	}
	if T != 275760 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 9 {
		goto J
	}
	bN = base.B2i32(bM < 10)
ba:
	if bN != 0 {
		goto l
	}
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	m.StepsLeft = c - 1
	er = Fn6542(m, l0, l2, b+268)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if bH != 0 {
		goto bb
	}
bc:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = l0 + 12
	bQ = es
	goto A
bb:
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
	goto bc
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ew <= 18 {
		goto f
	}
	goto l
a9:
	if T != -271821 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bL == 4 {
		goto bd
	}
	bN = base.B2i32(3 < bL)
	goto ba
}
func Fn9634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gV, c, df, gW, gX, dg, dh, bL, bM, k, gY, bN, o, aC, aq, bO int32
	var B, gZ, bP, aD, di, g0, dj, g1, g2, bQ, g3, g4, g5, g6, g7, dk int32
	var dl, g8, g9, ha, hb, dm, hc, hd, dn, do, he, ae, f, bc, bR, C int32
	var hf, dp, dq, hg, D, bS, aE, dr, hh, ds, hi, hj, bT, hk, hl, hm int32
	var hn, ho, dt, du, hp, hq, hr, hs, dv, ht, hu, aF, ar, bU, E, hv int32
	var bV, aG, dw, hw, dx, hx, hy, bW, hz, hA, hB, hC, hD, dy, dz, hE int32
	var hF, hG, hH, dA, hI, hJ, as, p, hK, q, aH, at, aI, bX, F, hL int32
	var bY, aJ, dB, hM, dC, hN, hO, bZ, hP, hQ, hR, hS, hT, dD, dE, hU int32
	var hV, hW, hX, dF, hY, hZ, b0, dG, dH, dI, dJ, dK, h0, b1, h1, G int32
	var g, bd, r, b2, H, h2, dL, dM, h3, I, b3, aK, dN, h4, dO, h5 int32
	var h6, b4, h7, h8, h9, ia, ib, dP, dQ, ic, id, ie, ig, dR, ih, ii int32
	var aL, au, b5, J, ij, b6, aM, dS, ik, dT, il, im, b7, in, io, ip int32
	var iq, ir, dU, dV, is, it, iu, iv, dW, iw, ix, iy, iz, b8, iA, iB int32
	var be, iC, bf, aN, b9, dX, iD, iE, s, av, dY, ca, iF, dZ, iG, iH int32
	var iI, iJ, cb, iK, af, z, iL, l, bg, bh, iM, d0, iN, d1, iO, d2 int32
	var iP, d3, d4, iQ, iR, d5, iS, d6, iT, d7, iU, iV, d8, iW, d9, iX int32
	var ea, cc, eb, iY, aO, ec, iZ, i0, ed, i1, ee, i2, ef, i3, am, cd int32
	var eg, ce, i4, aw, i5, i6, ag, bi, aP, eh, i7, bj, ei, i8, i9, ej int32
	var ja, ek, el, cf, bk, jb, em, en, eo, ep, eq, bl, bm, er, bn, jc int32
	var es, bo, jd, et, cg, eu, je, jf, ev, ew, ex, jg, jh, ji, ey, jj int32
	var ez, jk, eA, t, ch, eB, eC, eD, eE, eF, jl, ci, jm, K, bp, cj int32
	var L, jn, eG, eH, jo, N, ck, aQ, eI, jp, eJ, jq, jr, cl, js, jt int32
	var ju, jv, jw, eK, eL, jx, jy, jz, jA, eM, jB, jC, ah, bq, eN, eO int32
	var cm, eP, cn, co, cp, br, eQ, cq, cr, eR, aR, u, cs, O, jD, eS int32
	var eT, jE, P, ct, aS, eU, jF, eV, jG, jH, cu, jI, jJ, jK, jL, jM int32
	var eW, eX, jN, jO, jP, jQ, eY, jR, jS, jT, jU, cv, d, aT, ax, h int32
	var cw, Q, jV, cx, aU, eZ, jW, e0, jX, jY, cy, jZ, j0, j1, j2, j3 int32
	var e1, e2, j4, j5, j6, j7, e3, j8, j9, an, bs, cz, R, ka, e4, e5 int32
	var kb, S, cA, aV, e6, kc, e7, kd, ke, cB, kf, kg, kh, ki, kj, e8 int32
	var e9, kk, kl, km, kn, fa, ko, kp, aW, ay, cC, T, kq, cD, aX, fb int32
	var kr, fc, ks, kt, cE, ku, kv, kw, kx, ky, fd, fe, kz, kA, kB, kC int32
	var ff, kD, kE, fg, aY, kF, kG, kH, kI, bt, aZ, cF, fh, kJ, kK, v int32
	var az, fi, cG, kL, fj, kM, kN, kO, kP, cH, kQ, ai, A, kR, n, bu int32
	var bv, kS, fk, kT, fl, kU, fm, kV, fn, fo, kW, kX, fp, kY, fq, kZ int32
	var fr, k0, k1, fs, k2, ft, k3, fu, cI, fv, k4, a0, fw, k5, k6, cJ int32
	var k7, fx, k8, k9, la, fy, lb, fz, lc, fA, cK, cL, ld, fB, le, cM int32
	var lf, fC, aj, fD, bw, lg, fE, cN, fF, bx, fG, fH, lh, li, lj, fI int32
	var cO, w, a1, aA, cP, U, lk, cQ, a2, fJ, ll, fK, lm, ln, cR, lo int32
	var lp, lq, lr, ls, fL, fM, lt, lu, lv, lw, fN, lx, ly, lz, a3, al int32
	var x, cS, V, lA, fO, fP, lB, W, cT, a4, fQ, lC, fR, lD, lE, cU int32
	var lF, lG, lH, lI, lJ, fS, fT, lK, lL, lM, lN, fU, lO, lP, y, ao int32
	var by, cV, X, lQ, fV, fW, lR, Y, cW, a5, fX, lS, fY, lT, lU, cX int32
	var lV, lW, lX, lY, lZ, fZ, f0, l6, l7, l8, l9, f1, ma, mb, mc, md int32
	var cY, e, ap, bz, cZ, Z, me, f2, f3, mf, aa, c0, a6, f4, mg, f5 int32
	var mh, mi, c1, mj, mk, ml, mm, mn, f6, f7, mo, mp, mq, mr, f8, ms int32
	var mt, a7, aB, c2, ab, mu, c3, a8, f9, mv, ga, mw, mx, c4, my, mz int32
	var mA, mB, mC, gb, gc, mD, mE, mF, mG, gd, mH, mI, bA, c5, ac, mJ int32
	var ge, gf, mK, ad, c6, a9, gg, mL, gh, mM, mN, c7, mO, mP, mQ, mR int32
	var mS, gi, gj, mT, mU, mV, mW, gk, mX, mY, gl, c8, ba, mZ, i, m0 int32
	var gm, m1, m2, m3, gn, gp, bB, m4, gq, c9, gr, bC, gs, m5, m6, m7 int32
	var gt, gu, da, bb, m8, j, m9, gv, na, nb, nc, gw, gx, bD, nd, gy int32
	var db, gz, bE, gA, ne, nf, ng, gB, nh, gC, ni, gD, nj, gE, ak, gF int32
	var bF, nk, gG, dc, gH, bG, gI, gJ, nl, nm, gK, bH, nn, gL, dd, gM int32
	var bI, gN, gO, no, np, nq, gP, gQ, bJ, nr, gR, de, gS, bK, gT, gU int32
	var ns, nt int32
	var nu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g3, g6, hk, hn, hz, hC, hP, hS, h7, ia, in, iq, iz, js, jv, jI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jL, jZ, j2, kf, ki, ku, kx, kG, lo, lr, lF, lI, lV, lY, mj, mm
	_, _, _, _ = my, mB, mO, mR
	gV = m.G0
	c = gV - 560
	m.G0 = c
	m.StepsLeft = b - 1
	df = Fn9642(m, c+548, l4)
	a = m.M
	b = m.StepsLeft
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch gW {
	case 0:
		bL = 8637602
		goto y
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = 0
	m.StepsLeft = b - 1
	k = Fn8848(m, bM, 8422077, bL, bM, l5)
	a = m.M
	b = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bM < gY {
		goto z
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+500)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = c + 501
	o = c + 492
	aC = 8579116
	aq = 1
	bO = m.G0
	B = bO + -64
	m.G0 = B
	gZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bN < gZ {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+52))
	di = bP + aD
	if di == aC {
		goto ay
	}
	if base.B2i32(uint32(aC) < uint32(bP))|base.B2i32(uint32(di) <= uint32(aC)) != 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aq < g2-aD {
		goto O
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = bQ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bO + -47
	m.StepsLeft = b - 1
	g3 = Fn8440(m, bO+-56, aC, aq, l5)
	a = m.M
	b = m.StepsLeft
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	g6 = Fn8440(m, o, g4, g5, l5)
	a = m.M
	b = m.StepsLeft
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if g7 == bQ {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dk == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = B - -64
	dn = 8637602
	do = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if do != -1 {
		goto az
	}
	ae = dn
aA:
	f = c + 492
	m.StepsLeft = b - 1
	bc = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	bR = m.G0
	C = bR + -64
	m.G0 = C
	hf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hf {
		goto a
	}
	dp = 0
	if ae|base.B2i32(bc == dp) != 0 {
		goto aB
	}
	dq = dp
aC:
	if dq == 0 {
		goto aD
	}
	if bc < 0 {
		goto aE
	}
	D = bc
aF:
	if D <= 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dr = bS + aE
	if dr == ae {
		goto aG
	}
	if base.B2i32(uint32(ae) < uint32(bS))|base.B2i32(uint32(dr) <= uint32(ae)) != 0 {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D < hj-aE {
		goto P
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bR + -47
	m.StepsLeft = b - 1
	hk = Fn8440(m, bR+-56, ae, D, l5)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.StepsLeft = b - 1
	hn = Fn8440(m, f, hl, hm, l5)
	a = m.M
	b = m.StepsLeft
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if ho == bT {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dt == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = C - -64
	aF = 8579116
	ar = 1
	bU = m.G0
	E = bU + -64
	m.G0 = E
	hv = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hv {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dw = bV + aG
	if dw == aF {
		goto aH
	}
	if base.B2i32(uint32(aF) < uint32(bV))|base.B2i32(uint32(dw) <= uint32(aF)) != 0 {
		goto Q
	}
	hy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar < hy-aG {
		goto Q
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bU + -47
	m.StepsLeft = b - 1
	hz = Fn8440(m, bU+-56, aF, ar, l5)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	hC = Fn8440(m, f, hA, hB, l5)
	a = m.M
	b = m.StepsLeft
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if hD == bW {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dy == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = E - -64
	as = 0
	m.StepsLeft = b - 1
	p = Fn8848(m, as, 8572580, 8535962, as, l5)
	a = m.M
	b = m.StepsLeft
	hK = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = hK
	base.MemoryFill(m, c+376, as, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = c + 329
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(as)
	q = c + 320
	aH = 8579007
	at = 11
	aI = c + 488
	bX = m.G0
	F = bX + -64
	m.G0 = F
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if as < hL {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	dB = bY + aJ
	if dB == aH {
		goto aI
	}
	if base.B2i32(uint32(aH) < uint32(bY))|base.B2i32(uint32(dB) <= uint32(aH)) != 0 {
		goto R
	}
	hO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if at < hO-aJ {
		goto R
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bX + -47
	m.StepsLeft = b - 1
	hP = Fn8440(m, bX+-56, aH, at, aI)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	hS = Fn8440(m, q, hQ, hR, aI)
	a = m.M
	b = m.StepsLeft
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if hT == bZ {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dD == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = F - -64
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if b0 == -1 {
		G = dn
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dG != 0 {
		goto aJ
	}
	dJ = -1
	if b0 < 0 {
		b1 = dJ
		goto T
	}
	dK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if dK < 0 {
		b1 = dJ
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[70])))
	b1 = h0 + dK
T:
	h1 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[71])))
	G = h1
S:
	g = c + 320
	m.StepsLeft = b - 1
	bd = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	r = c + 488
	b2 = m.G0
	H = b2 + -64
	m.G0 = H
	h2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < h2 {
		goto b
	}
	dL = 0
	if G|base.B2i32(bd == dL) != 0 {
		goto aK
	}
	dM = dL
aL:
	if dM == 0 {
		goto aM
	}
	if bd < 0 {
		goto aN
	}
	I = bd
aO:
	if I <= 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dN = b3 + aK
	if dN == G {
		goto aP
	}
	if base.B2i32(uint32(G) < uint32(b3))|base.B2i32(uint32(dN) <= uint32(G)) != 0 {
		goto U
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I < h6-aK {
		goto U
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = b4
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b2 + -47
	m.StepsLeft = b - 1
	h7 = Fn8440(m, b2+-56, G, I, r)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	ia = Fn8440(m, g, h8, h9, r)
	a = m.M
	b = m.StepsLeft
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ib == b4 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dP == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H - -64
	aL = 8414074
	au = 12
	b5 = m.G0
	J = b5 + -64
	m.G0 = J
	ij = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < ij {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dS = b6 + aM
	if dS == aL {
		goto aQ
	}
	if base.B2i32(uint32(aL) < uint32(b6))|base.B2i32(uint32(dS) <= uint32(aL)) != 0 {
		goto V
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au < im-aM {
		goto V
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = b7
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b5 + -47
	m.StepsLeft = b - 1
	in = Fn8440(m, b5+-56, aL, au, r)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+60))
	m.StepsLeft = b - 1
	iq = Fn8440(m, g, io, ip, r)
	a = m.M
	b = m.StepsLeft
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ir == b7 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dU == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = J - -64
	iy = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	iz = Fn8850(m, p, iy, c+376, r)
	a = m.M
	b = m.StepsLeft
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c + 273
	*(*uint16)(unsafe.Add(a, uint32(c)+272)) = uint16(b8)
	iA = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if iA <= b8 {
		goto aR
	}
	t = c + 264
	ch = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if ch == -1 {
		K = 8637602
		goto W
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eB != 0 {
		goto aS
	}
	eE = -1
	if ch < 0 {
		ci = eE
		goto X
	}
	eF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if eF < 0 {
		ci = eE
		goto X
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ch<<2)+uint32(_consts[70])))
	ci = jl + eF
X:
	jm = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[71])))
	K = jm
W:
	m.StepsLeft = b - 1
	bp = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	cj = m.G0
	L = cj + -64
	m.G0 = L
	jn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < jn {
		goto c
	}
	eG = 0
	if K|base.B2i32(bp == eG) != 0 {
		goto aT
	}
	eH = eG
aU:
	if eH == 0 {
		goto aV
	}
	if bp < 0 {
		goto aW
	}
	N = bp
aX:
	if N <= 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+52))
	eI = ck + aQ
	if eI == K {
		goto aY
	}
	if base.B2i32(uint32(K) < uint32(ck))|base.B2i32(uint32(eI) <= uint32(K)) != 0 {
		goto Y
	}
	jr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N < jr-aQ {
		goto Y
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cj + -47
	m.StepsLeft = b - 1
	js = Fn8440(m, cj+-56, K, N, l5)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+60))
	m.StepsLeft = b - 1
	jv = Fn8440(m, t, jt, ju, l5)
	a = m.M
	b = m.StepsLeft
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if jw == cl {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eK == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = L - -64
t:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+264))
	m.StepsLeft = b - 1
	bq = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	if 8 <= bq {
		goto aZ
	}
	aR = bq
a0:
	u = c + 492
	cs = m.G0
	O = cs + -64
	m.G0 = O
	jD = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < jD {
		goto d
	}
	eS = 0
	if ah|base.B2i32(aR == eS) != 0 {
		goto a1
	}
	eT = eS
a2:
	if eT == 0 {
		goto a3
	}
	if aR < 0 {
		goto a4
	}
	P = aR
a5:
	if P <= 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+52))
	eU = ct + aS
	if eU == ah {
		goto a6
	}
	if base.B2i32(uint32(ah) < uint32(ct))|base.B2i32(uint32(eU) <= uint32(ah)) != 0 {
		goto Z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if P < jH-aS {
		goto Z
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = cu
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cs + -47
	m.StepsLeft = b - 1
	jI = Fn8440(m, cs+-56, ah, P, l5)
	a = m.M
	b = m.StepsLeft
	jJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(O)+60))
	m.StepsLeft = b - 1
	jL = Fn8440(m, u, jJ, jK, l5)
	a = m.M
	b = m.StepsLeft
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if jM == cu {
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if eW == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = O - -64
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jT == 2 {
		goto A
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = jU
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = c + 213
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(cv)
	d = c + 204
	aT = 8433777
	ax = 5
	h = c + 260
	cw = m.G0
	Q = cw + -64
	m.G0 = Q
	jV = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv < jV {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eZ = cx + aU
	if eZ == aT {
		goto a7
	}
	if base.B2i32(uint32(aT) < uint32(cx))|base.B2i32(uint32(eZ) <= uint32(aT)) != 0 {
		goto aa
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax < jY-aU {
		goto aa
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = cy
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cw + -47
	m.StepsLeft = b - 1
	jZ = Fn8440(m, cw+-56, aT, ax, h)
	a = m.M
	b = m.StepsLeft
	j0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	m.StepsLeft = b - 1
	j2 = Fn8440(m, d, j0, j1, h)
	a = m.M
	b = m.StepsLeft
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if j3 == cy {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if e1 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = Q - -64
	an = *(*int32)(unsafe.Add(a, uint32(c)+492))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+544))
	cz = m.G0
	R = cz + -64
	m.G0 = R
	ka = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ka {
		goto e
	}
	e4 = 0
	if an|base.B2i32(bs == e4) != 0 {
		goto a8
	}
	e5 = e4
a9:
	if e5 == 0 {
		goto ba
	}
	if bs < 0 {
		goto bb
	}
	S = bs
bc:
	if S <= 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e6 = cA + aV
	if e6 == an {
		goto bd
	}
	if base.B2i32(uint32(an) < uint32(cA))|base.B2i32(uint32(e6) <= uint32(an)) != 0 {
		goto ab
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S < ke-aV {
		goto ab
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cz + -47
	m.StepsLeft = b - 1
	kf = Fn8440(m, cz+-56, an, S, h)
	a = m.M
	b = m.StepsLeft
	kg = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	ki = Fn8440(m, d, kg, kh, h)
	a = m.M
	b = m.StepsLeft
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if kj == cB {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if e8 == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = R - -64
	aW = 8463372
	ay = 7
	cC = m.G0
	T = cC + -64
	m.G0 = T
	kq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < kq {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fb = cD + aX
	if fb == aW {
		goto be
	}
	if base.B2i32(uint32(aW) < uint32(cD))|base.B2i32(uint32(fb) <= uint32(aW)) != 0 {
		goto ac
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay < kt-aX {
		goto ac
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = cE
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cC + -47
	m.StepsLeft = b - 1
	ku = Fn8440(m, cC+-56, aW, ay, h)
	a = m.M
	b = m.StepsLeft
	kv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(T)+60))
	m.StepsLeft = b - 1
	kx = Fn8440(m, d, kv, kw, h)
	a = m.M
	b = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if ky == cE {
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if fd == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = T - -64
	fg = c + 92
	aY = 0
	base.MemoryFill(m, fg, aY, int32(112))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	kG = Fn8850(m, k, kF, fg, h)
	a = m.M
	b = m.StepsLeft
	kH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	kI = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if aY < kI {
		ai = aY
		A = aY
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if aZ&-268435456 == 1610612736 {
		goto bf
	}
	if uint32(aZ) <= 268435455 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 17
	ai = 0
	A = aY
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	kR = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if kR <= 0 {
		goto bh
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if k5&4 == 0 {
		goto ad
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cJ = k6 - 4
	k7 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fx = k7 - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fx
	if fx != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
ad:
	k8 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(k8)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
bi:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+644)))
	if k9&4 == 0 {
		goto B
	}
	la = *(*int32)(unsafe.Add(a, uint32(l4)+656))
	fy = la - 4
	lb = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = lb - 1
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	if fz != 0 {
		goto B
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l4)+656))
	fA = lc - 4
	if fA == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, fA)
	a = m.M
	b = m.StepsLeft
B:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	*(*uint16)(unsafe.Add(a, uint32(l4)+644)) = uint16(cK)
	cL = base.I32_extend16_s(cK)
	if cK&2 == 0 {
		goto bj
	}
	fB = cL >> 5 << 1
	if fB != 0 {
		goto bk
	}
bl:
	if cL&4 == 0 {
		goto u
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cM = le - 4
	lf = *(*int32)(unsafe.Add(a, uint32(cM)))
	fC = lf - 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fC
	if fC != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
u:
	aj = c + 92
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if fD != 0 {
		goto bm
	}
bn:
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fF = 0
	if base.B2i32(cN == fF)|base.B2i32(cN == 25542640) == fF {
		goto bo
	}
bp:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fG = 0
	if base.B2i32(bx == 25542640)|base.B2i32(bx == fG)|base.B2i32(bx == c+112) == fG {
		goto bq
	}
br:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+84)) = fH
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = fH
	lh = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	if base.B2i32(aj == 25542640)|base.B2i32(lh != 19700503) != 0 {
		goto ae
	}
	li = *(*int32)(unsafe.Add(a, uint32(aj)+100))
	if li != 19641227 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
ae:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if lj == 0 {
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if fI == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, fI)
	a = m.M
	b = m.StepsLeft
A:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 101
	w = c + 92
	a1 = 8433777
	aA = 5
	cP = m.G0
	U = cP + -64
	m.G0 = U
	lk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cO < lk {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+52))
	fJ = cQ + a2
	if fJ == a1 {
		goto bs
	}
	if base.B2i32(uint32(a1) < uint32(cQ))|base.B2i32(uint32(fJ) <= uint32(a1)) != 0 {
		goto af
	}
	ln = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aA < ln-a2 {
		goto af
	}
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = cR
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cP + -47
	m.StepsLeft = b - 1
	lo = Fn8440(m, cP+-56, a1, aA, l5)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(U)+60))
	m.StepsLeft = b - 1
	lr = Fn8440(m, w, lp, lq, l5)
	a = m.M
	b = m.StepsLeft
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if ls == cR {
		goto p
	}
	fL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fL == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = U - -64
	lz = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch lz {
	case 0:
		a3 = 6
		al = 8401862
		goto ag
	case 1:
		goto bt
	default:
	}
bu:
	y = c + 92
	ao = *(*int32)(unsafe.Add(a, uint32(c)+492))
	by = *(*int32)(unsafe.Add(a, uint32(c)+544))
	cV = m.G0
	X = cV + -64
	m.G0 = X
	lQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < lQ {
		goto f
	}
	fV = 0
	if ao|base.B2i32(by == fV) != 0 {
		goto bv
	}
	fW = fV
bw:
	if fW == 0 {
		goto bx
	}
	if by < 0 {
		goto by
	}
	Y = by
bz:
	if Y <= 0 {
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	fX = cW + a5
	if fX == ao {
		goto bA
	}
	if base.B2i32(uint32(ao) < uint32(cW))|base.B2i32(uint32(fX) <= uint32(ao)) != 0 {
		goto ah
	}
	lU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Y < lU-a5 {
		goto ah
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = cX
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(X)+16)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cV + -47
	m.StepsLeft = b - 1
	lV = Fn8440(m, cV+-56, ao, Y, l5)
	a = m.M
	b = m.StepsLeft
	lW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	lY = Fn8440(m, y, lW, lX, l5)
	a = m.M
	b = m.StepsLeft
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if lZ == cX {
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if fZ == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, fZ)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = X - -64
	mc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mc != 2 {
		goto v
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if md == 0 {
		goto v
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 37
	e = c + 28
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cZ = m.G0
	Z = cZ + -64
	m.G0 = Z
	me = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cY < me {
		goto g
	}
	f2 = 0
	if ap|base.B2i32(bz == f2) != 0 {
		goto bB
	}
	f3 = f2
bC:
	if f3 == 0 {
		goto bD
	}
	if bz < 0 {
		goto bE
	}
	aa = bz
bF:
	if aa <= 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f4 = c0 + a6
	if f4 == ap {
		goto bG
	}
	if base.B2i32(uint32(ap) < uint32(c0))|base.B2i32(uint32(f4) <= uint32(ap)) != 0 {
		goto ai
	}
	mi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa < mi-a6 {
		goto ai
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = c1
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Z)+16)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cZ + -47
	m.StepsLeft = b - 1
	mj = Fn8440(m, cZ+-56, ap, aa, l5)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	m.StepsLeft = b - 1
	mm = Fn8440(m, e, mk, ml, l5)
	a = m.M
	b = m.StepsLeft
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if mn == c1 {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if f6 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = Z - -64
	a7 = 8579086
	aB = 6
	c2 = m.G0
	ab = c2 + -64
	m.G0 = ab
	mu = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < mu {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f9 = c3 + a8
	if f9 == a7 {
		goto bH
	}
	if base.B2i32(uint32(a7) < uint32(c3))|base.B2i32(uint32(f9) <= uint32(a7)) != 0 {
		goto aj
	}
	mx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB < mx-a8 {
		goto aj
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c2 + -47
	m.StepsLeft = b - 1
	my = Fn8440(m, c2+-56, a7, aB, l5)
	a = m.M
	b = m.StepsLeft
	mz = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	m.StepsLeft = b - 1
	mB = Fn8440(m, e, mz, mA, l5)
	a = m.M
	b = m.StepsLeft
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if mC == c4 {
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if gb == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gb)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = ab - -64
	m.StepsLeft = b - 1
	bA = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	c5 = m.G0
	ac = c5 + -64
	m.G0 = ac
	mJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < mJ {
		goto h
	}
	ge = 0
	if l3|base.B2i32(bA == ge) != 0 {
		goto bI
	}
	gf = ge
bJ:
	if gf == 0 {
		goto bK
	}
	if bA < 0 {
		goto bL
	}
	ad = bA
bM:
	if ad <= 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gg = c6 + a9
	if gg == l3 {
		goto bN
	}
	if base.B2i32(uint32(l3) < uint32(c6))|base.B2i32(uint32(gg) <= uint32(l3)) != 0 {
		goto ak
	}
	mN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad < mN-a9 {
		goto ak
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = c7
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = c5 + -47
	m.StepsLeft = b - 1
	mO = Fn8440(m, c5+-56, l3, ad, l5)
	a = m.M
	b = m.StepsLeft
	mP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	m.StepsLeft = b - 1
	mR = Fn8440(m, e, mP, mQ, l5)
	a = m.M
	b = m.StepsLeft
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if mS == c7 {
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if gi == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ac - -64
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = gl
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = c + 204
	mZ = m.G0
	i = mZ - 144
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25839704
	m0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gl < m0 {
		goto w
	}
	if c8 == 0 {
		goto bO
	}
	gm = i + 32
	base.MemoryFill(m, gm, int32(0), int32(112))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if m1 != 0 {
		goto bP
	}
	gn = k
bQ:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, gn, i+12, i+4, ba)
	a = m.M
	b = m.StepsLeft
bR:
	gp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if gp != 0 {
		goto bS
	}
bT:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gr = 0
	if base.B2i32(c9 == gr)|base.B2i32(c9 == 25542640) == gr {
		goto bU
	}
bV:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+48))
	gs = 0
	if base.B2i32(bC == 25542640)|base.B2i32(bC == gs)|base.B2i32(bC == i+52) == gs {
		goto bW
	}
bX:
	m5 = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if m5 != 19700503 {
		goto w
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if m6 != 19641227 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, i+32)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = i + 144
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if m7 == 0 {
		goto v
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gt == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, gt)
	a = m.M
	b = m.StepsLeft
v:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gu
	da = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bb = c + 28
	m8 = m.G0
	j = m8 - 144
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25839704
	m9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gu < m9 {
		goto x
	}
	if da == 0 {
		goto bY
	}
	gv = j + 32
	base.MemoryFill(m, gv, int32(0), int32(112))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if na != 0 {
		goto bZ
	}
	gw = k
b0:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, gw, j+12, j+4, bb)
	a = m.M
	b = m.StepsLeft
b1:
	gx = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if gx != 0 {
		goto b2
	}
b3:
	db = *(*int32)(unsafe.Add(a, uint32(j)+40))
	gz = 0
	if base.B2i32(db == gz)|base.B2i32(db == 25542640) == gz {
		goto b4
	}
b5:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+48))
	gA = 0
	if base.B2i32(bE == 25542640)|base.B2i32(bE == gA)|base.B2i32(bE == j+52) == gA {
		goto b6
	}
b7:
	ne = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if ne != 19700503 {
		goto x
	}
	nf = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if nf != 19641227 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, j+32)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = j + 144
	ng = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ng != 1 {
		goto al
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gB <= 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gB
al:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if nh == 0 {
		goto am
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if gC == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
am:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if ni == 0 {
		goto an
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if gD == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
an:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if nj == 0 {
		goto ao
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if gE == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
ao:
	ak = c + 376
	gF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if gF != 0 {
		goto b8
	}
b9:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gH = 0
	if base.B2i32(dc == gH)|base.B2i32(dc == 25542640) == gH {
		goto ca
	}
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gI = 0
	if base.B2i32(bG == 25542640)|base.B2i32(bG == gI)|base.B2i32(bG == c+396) == gI {
		goto cc
	}
cd:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+84)) = gJ
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = gJ
	nl = *(*int32)(unsafe.Add(a, uint32(ak)+96))
	if base.B2i32(ak == 25542640)|base.B2i32(nl != 19700503) != 0 {
		goto ap
	}
	nm = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if nm != 19641227 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
ap:
	if p == 0 {
		goto C
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if gK != 0 {
		goto ce
	}
cf:
	dd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gM = 0
	if base.B2i32(dd == gM)|base.B2i32(dd == 25542640) == gM {
		goto cg
	}
ch:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gN = 0
	if base.B2i32(bI == 25542640)|base.B2i32(bI == gN)|base.B2i32(bI == p+20) == gN {
		goto ci
	}
cj:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = gO
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = gO
	no = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(no != 19700503) != 0 {
		goto C
	}
	np = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if np != 19641227 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
C:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if nq == 0 {
		goto z
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if gP == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, gP)
	a = m.M
	b = m.StepsLeft
z:
	if k == 0 {
		goto D
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gQ != 0 {
		goto ck
	}
cl:
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gS = 0
	if base.B2i32(de == gS)|base.B2i32(de == 25542640) == gS {
		goto cm
	}
cn:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gT = 0
	if base.B2i32(bK == 25542640)|base.B2i32(bK == gT)|base.B2i32(bK == k+20) == gT {
		goto co
	}
cp:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = gU
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = gU
	ns = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if base.B2i32(k == 25542640)|base.B2i32(ns != 19700503) != 0 {
		goto D
	}
	nt = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if nt != 19641227 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = c + 560
	m.StepsLeft = b
	return
aw:
	bL = l0 + 19
	goto y
ax:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if dg != 0 {
		goto cq
	}
	dh = 8637602
cr:
	bL = dh
	goto y
cq:
	dh = dg
	goto cr
ay:
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(g0-aD <= aq) {
		dj = aq + aD
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = dj
		g1 = 0
		*(*uint8)(unsafe.Add(a, uint32(dj+bP))) = uint8(g1)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto j
O:
	dl = 0
	m.StepsLeft = b - 1
	g8 = Fn8438(m, o, aD+2, dl, l5)
	a = m.M
	b = m.StepsLeft
	if g8 == dl {
		goto j
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ha = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, g9+ha, aC, aq)
	hb = *(*int32)(unsafe.Add(a, uint32(o)+52))
	dm = hb + aq
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = dm
	hc = *(*int32)(unsafe.Add(a, uint32(o)))
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(hc+dm))) = uint8(hd)
	goto j
az:
	he = *(*int32)(unsafe.Add(a, uint32(do<<2)+uint32(_consts[72])))
	ae = he
	goto aA
aB:
	dq = base.B2i32(-1 <= bc)
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
aE:
	m.StepsLeft = b - 1
	hg = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	D = hg
	goto aF
aG:
	hh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(hh-aE <= D) {
		ds = D + aE
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = ds
		hi = 0
		*(*uint8)(unsafe.Add(a, uint32(ds+bS))) = uint8(hi)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto a
P:
	du = 0
	m.StepsLeft = b - 1
	hp = Fn8438(m, f, D+aE+1, du, l5)
	a = m.M
	b = m.StepsLeft
	if hp == du {
		goto a
	}
	if D != 0 {
		goto cs
	}
ct:
	hs = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dv = hs + D
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dv
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(ht+dv))) = uint8(hu)
	goto a
cs:
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, hq+hr, ae, D)
	goto ct
aH:
	hw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(hw-aG <= ar) {
		dx = ar + aG
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = dx
		hx = 0
		*(*uint8)(unsafe.Add(a, uint32(dx+bV))) = uint8(hx)
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto k
Q:
	dz = 0
	m.StepsLeft = b - 1
	hE = Fn8438(m, f, aG+2, dz, l5)
	a = m.M
	b = m.StepsLeft
	if hE == dz {
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(f)))
	hG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, hF+hG, aF, ar)
	hH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dA = hH + ar
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dA
	hI = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(hI+dA))) = uint8(hJ)
	goto k
aI:
	hM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(hM-aJ <= at) {
		dC = at + aJ
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = dC
		hN = 0
		*(*uint8)(unsafe.Add(a, uint32(dC+bY))) = uint8(hN)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 5
	goto l
R:
	dE = 0
	m.StepsLeft = b - 1
	hU = Fn8438(m, q, aJ+12, dE, aI)
	a = m.M
	b = m.StepsLeft
	if hU == dE {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	hW = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, hV+hW, aH, at)
	hX = *(*int32)(unsafe.Add(a, uint32(q)+52))
	dF = hX + at
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = dF
	hY = *(*int32)(unsafe.Add(a, uint32(q)))
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(hY+dF))) = uint8(hZ)
	goto l
aJ:
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	if dH != 0 {
		goto cu
	}
	dI = 8637602
cv:
	G = dI
	goto S
cu:
	dI = dH
	goto cv
aK:
	dM = base.B2i32(-1 <= bd)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto b
aN:
	m.StepsLeft = b - 1
	h3 = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	I = h3
	goto aO
aP:
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(h4-aK <= I) {
		dO = I + aK
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = dO
		h5 = 0
		*(*uint8)(unsafe.Add(a, uint32(dO+b3))) = uint8(h5)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 5
	goto b
U:
	dQ = 0
	m.StepsLeft = b - 1
	ic = Fn8438(m, g, I+aK+1, dQ, r)
	a = m.M
	b = m.StepsLeft
	if ic == dQ {
		goto b
	}
	if I != 0 {
		goto cw
	}
cx:
	ig = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dR = ig + I
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dR
	ih = *(*int32)(unsafe.Add(a, uint32(g)))
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(ih+dR))) = uint8(ii)
	goto b
cw:
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	ie = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, id+ie, G, I)
	goto cx
aQ:
	ik = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(ik-aM <= au) {
		dT = au + aM
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = dT
		il = 0
		*(*uint8)(unsafe.Add(a, uint32(dT+b6))) = uint8(il)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 5
	goto m
V:
	dV = 0
	m.StepsLeft = b - 1
	is = Fn8438(m, g, aM+13, dV, r)
	a = m.M
	b = m.StepsLeft
	if is == dV {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(g)))
	iu = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, it+iu, aL, au)
	iv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dW = iv + au
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dW
	iw = *(*int32)(unsafe.Add(a, uint32(g)))
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(iw+dW))) = uint8(ix)
	goto m
aR:
	iB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(iB)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	be = 0
	iC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if be < iC {
		af = be
		z = be
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+380))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if aN&-268435456 == 1610612736 {
		goto cy
	}
	if uint32(aN) <= 268435455 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 17
	af = 0
	z = be
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	iL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if iL <= 0 {
		goto cA
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if iZ&4 == 0 {
		goto E
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ed = i0 - 4
	i1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = i1 - 1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	if ee != 0 {
		goto E
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ef = i2 - 4
	if ef == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
E:
	i3 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(i3)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
cB:
	am = c + 264
	cd = c + 92
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+4)))
	ce = base.I32_extend16_s(eg)
	if eg&17 != 0 {
		aw = 0
		goto aq
	}
	if ce&2 != 0 {
		aw = c + 98
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	aw = i4
aq:
	i5 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < i5 {
		goto F
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if ce < 0 {
		goto cC
	}
	ag = ce >> 5
cD:
	bi = aw
	aP = ag
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP < 0 {
		goto cF
	}
	if aP == 0 {
		goto ar
	}
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = i7
	ei = aP - 1
cG:
	if uint32(bj&65535) <= 127 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 26
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if jh&4 == 0 {
		goto t
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = ji - 4
	jj = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = jj - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		goto t
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eA = jk - 4
	if eA == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, eA)
	a = m.M
	b = m.StepsLeft
	goto t
cy:
	b9 = aN & 268435455
	dX = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if b9 < dX {
		goto cK
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	s = iE + (b9-dX)<<1
cL:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if av&64512 != 56320 {
		goto cM
	}
	if uint32(av) <= 57326 {
		goto cN
	}
	if uint32(av) <= 57342 {
		goto cO
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	af = s + 6
	z = iH | iI<<16
	goto s
cK:
	iD = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	s = iD + b9<<1
	goto cL
cM:
	if av != 0 {
		goto cP
	}
	dZ = s
cQ:
	af = s
	z = (dZ - s) >> 1
	goto s
cP:
	dY = s
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = dY + 2
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if iF != 0 {
		dY = ca
		goto cR
	}
	dZ = ca
	goto cQ
cN:
	af = s + 2
	z = av & 1023
	goto s
cO:
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	af = s + 4
	z = iG | av<<16 + 537985024
	goto s
cz:
	if aN != 0 {
		goto cS
	}
	cb = 25856192
cT:
	iK = *(*int32)(unsafe.Add(a, uint32(cb)))
	af = cb + 4
	z = iK
	goto s
cS:
	iJ = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	cb = iJ + aN<<2
	goto cT
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	l = c + 92
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bg&16 == 0 {
		goto cU
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	goto cB
cU:
	bh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bh == 0 {
		goto cV
	}
	d3 = -1
	d4 = base.B2i32(z == d3)
	if d4&0|base.B2i32(z < d3) == 0 {
		goto cW
	}
cX:
	if bg&4 == 0 {
		goto H
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d5 = iR - 4
	iS = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = iS - 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	if d6 != 0 {
		goto H
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d7 = iT - 4
	if d7 == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
H:
	iU = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(iU)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto G
cV:
	if bg&4 == 0 {
		goto I
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d0 = iM - 4
	iN = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = iN - 1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	if d1 != 0 {
		goto I
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d2 = iO - 4
	if d2 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
I:
	iP = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(iP)
	goto G
as:
	if bg&4 == 0 {
		goto J
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d8 = iV - 4
	iW = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = iW - 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto J
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ea = iX - 4
	if ea == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
J:
	if z == -1 {
		goto cY
	}
	aO = z
cZ:
	if aO <= 1023 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	ec = 65512
c1:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bh
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO + 1
	goto G
cW:
	if d4|0 != 0 {
		goto as
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(bh+z<<1))))
	if iQ == 0 {
		goto as
	}
	goto cX
cY:
	cc = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = cc + 2
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(bh+cc))))
	if iY != 0 {
		cc = eb
		goto c2
	}
	aO = (eb - 2) >> 1
	goto cZ
c0:
	ec = aO<<5 | 8
	goto c1
F:
	goto cJ
cC:
	ag = i6
	goto cD
ar:
	i9 = *(*int32)(unsafe.Add(a, uint32(am)+52))
	ej = 0
	m.StepsLeft = b - 1
	ja = Fn8438(m, am, ag+i9+1, ej, l5)
	a = m.M
	b = m.StepsLeft
	if ja == ej {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(am)+52))
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 0 < ag {
		goto c3
	}
	ev = el
	ew = ek
c4:
	ex = ew + ag
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = ex
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(ex+ev))) = uint8(jg)
	goto F
cF:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if eh != 0 {
		bj = eh
		ei = aP
		goto cG
	}
	goto ar
cH:
	i8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>3)&8188)+uint32(_consts[73])))
	if int32(uint32(i8)>>(uint(bj)%32))&1 != 0 {
		bi = bi + 2
		aP = ei
		goto cE
	}
	goto cI
c3:
	cf = ek + el
	if ag&1 != 0 {
		goto c5
	}
	eo = cf
	ep = aw
	eq = ag
c6:
	if ag != 1 {
		goto c7
	}
c8:
	je = *(*int32)(unsafe.Add(a, uint32(am)))
	jf = *(*int32)(unsafe.Add(a, uint32(am)+52))
	ev = je
	ew = jf
	goto c4
c5:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32(bk) <= 127 {
		goto c9
	}
da:
	em = 0
db:
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(em)
	en = 1
	eo = cf + en
	ep = aw + 2
	eq = ag - en
	goto c6
c9:
	jb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>3)&8188)+uint32(_consts[73])))
	if int32(uint32(jb)>>(uint(bk)%32))&1 != 0 {
		em = bk
		goto db
	}
	goto da
c7:
	bl = eo
	bm = ep
	er = eq + 2
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if uint32(bn) <= 127 {
		goto dd
	}
de:
	es = 0
df:
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(es)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm+2))))
	if uint32(bo) <= 127 {
		goto dg
	}
dh:
	et = 0
di:
	*(*uint8)(unsafe.Add(a, uint32(bl+1))) = uint8(et)
	cg = 2
	eu = er - cg
	if cg < eu {
		bl = bl + cg
		bm = bm + 4
		er = eu
		goto dc
	}
	goto c8
dd:
	jc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>3)&8188)+uint32(_consts[73])))
	if int32(uint32(jc)>>(uint(bn)%32))&1 != 0 {
		es = bn
		goto df
	}
	goto de
dg:
	jd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>3)&8188)+uint32(_consts[73])))
	if int32(uint32(jd)>>(uint(bo)%32))&1 != 0 {
		et = bo
		goto di
	}
	goto dh
aS:
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+52))
	if eC != 0 {
		goto dj
	}
	eD = 8637602
dk:
	K = eD
	goto W
dj:
	eD = eC
	goto dk
aT:
	eH = base.B2i32(-1 <= bp)
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto c
aW:
	m.StepsLeft = b - 1
	jo = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	N = jo
	goto aX
aY:
	jp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if !(jp-aQ <= N) {
		eJ = N + aQ
		*(*int32)(unsafe.Add(a, uint32(t)+52)) = eJ
		jq = 0
		*(*uint8)(unsafe.Add(a, uint32(eJ+ck))) = uint8(jq)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto c
Y:
	eL = 0
	m.StepsLeft = b - 1
	jx = Fn8438(m, t, N+aQ+1, eL, l5)
	a = m.M
	b = m.StepsLeft
	if jx == eL {
		goto c
	}
	if N != 0 {
		goto dl
	}
dm:
	jA = *(*int32)(unsafe.Add(a, uint32(t)+52))
	eM = jA + N
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = eM
	jB = *(*int32)(unsafe.Add(a, uint32(t)))
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(jB+eM))) = uint8(jC)
	goto c
dl:
	jy = *(*int32)(unsafe.Add(a, uint32(t)))
	jz = *(*int32)(unsafe.Add(a, uint32(t)+52))
	base.MemoryCopy(m, jy+jz, K, N)
	goto dm
aZ:
	eN = bq - 7
	eO = ah + eN
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if base.B2i32(cm == 0)|base.B2i32(cm != eP) != 0 {
		cq = cm
		cr = eP
		goto at
	}
	cn = eO + 1
	co = 8469983
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if br == 0 {
		cq = br
		cr = cp
		goto at
	}
	eQ = 1
	if br == cp {
		cn = cn + eQ
		co = co + eQ
		goto dn
	}
	cq = br
	cr = cp
at:
	if cq-cr != 0 {
		goto do
	}
	eR = eN
dp:
	aR = eR
	goto a0
do:
	eR = bq
	goto dp
a1:
	eT = base.B2i32(-1 <= aR)
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto d
a4:
	m.StepsLeft = b - 1
	jE = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	P = jE
	goto a5
a6:
	jF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if !(jF-aS <= P) {
		eV = P + aS
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = eV
		jG = 0
		*(*uint8)(unsafe.Add(a, uint32(eV+ct))) = uint8(jG)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto d
Z:
	eX = 0
	m.StepsLeft = b - 1
	jN = Fn8438(m, u, P+aS+1, eX, l5)
	a = m.M
	b = m.StepsLeft
	if jN == eX {
		goto d
	}
	if P != 0 {
		goto dq
	}
dr:
	jQ = *(*int32)(unsafe.Add(a, uint32(u)+52))
	eY = jQ + P
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = eY
	jR = *(*int32)(unsafe.Add(a, uint32(u)))
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(jR+eY))) = uint8(jS)
	goto d
dq:
	jO = *(*int32)(unsafe.Add(a, uint32(u)))
	jP = *(*int32)(unsafe.Add(a, uint32(u)+52))
	base.MemoryCopy(m, jO+jP, ah, P)
	goto dr
a7:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(jW-aU <= ax) {
		e0 = ax + aU
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = e0
		jX = 0
		*(*uint8)(unsafe.Add(a, uint32(e0+cx))) = uint8(jX)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	goto n
aa:
	e2 = 0
	m.StepsLeft = b - 1
	j4 = Fn8438(m, d, aU+6, e2, h)
	a = m.M
	b = m.StepsLeft
	if j4 == e2 {
		goto n
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)))
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, j5+j6, aT, ax)
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e3 = j7 + ax
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e3
	j8 = *(*int32)(unsafe.Add(a, uint32(d)))
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j8+e3))) = uint8(j9)
	goto n
a8:
	e5 = base.B2i32(-1 <= bs)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto e
bb:
	m.StepsLeft = b - 1
	kb = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	S = kb
	goto bc
bd:
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(kc-aV <= S) {
		e7 = S + aV
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = e7
		kd = 0
		*(*uint8)(unsafe.Add(a, uint32(e7+cA))) = uint8(kd)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	goto e
ab:
	e9 = 0
	m.StepsLeft = b - 1
	kk = Fn8438(m, d, S+aV+1, e9, h)
	a = m.M
	b = m.StepsLeft
	if kk == e9 {
		goto e
	}
	if S != 0 {
		goto ds
	}
dt:
	kn = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fa = kn + S
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fa
	ko = *(*int32)(unsafe.Add(a, uint32(d)))
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(ko+fa))) = uint8(kp)
	goto e
ds:
	kl = *(*int32)(unsafe.Add(a, uint32(d)))
	km = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, kl+km, an, S)
	goto dt
be:
	kr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(kr-aX <= ay) {
		fc = ay + aX
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = fc
		ks = 0
		*(*uint8)(unsafe.Add(a, uint32(fc+cD))) = uint8(ks)
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	goto o
ac:
	fe = 0
	m.StepsLeft = b - 1
	kz = Fn8438(m, d, aX+8, fe, h)
	a = m.M
	b = m.StepsLeft
	if kz == fe {
		goto o
	}
	kA = *(*int32)(unsafe.Add(a, uint32(d)))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, kA+kB, aW, ay)
	kC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ff = kC + ay
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ff
	kD = *(*int32)(unsafe.Add(a, uint32(d)))
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(kD+ff))) = uint8(kE)
	goto o
bf:
	cF = aZ & 268435455
	fh = *(*int32)(unsafe.Add(a, uint32(bt)+48))
	if cF < fh {
		goto du
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	v = kK + (cF-fh)<<1
dv:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if az&64512 != 56320 {
		goto dw
	}
	if uint32(az) <= 57326 {
		goto dx
	}
	if uint32(az) <= 57342 {
		goto dy
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	ai = v + 6
	A = kN | kO<<16
	goto r
du:
	kJ = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	v = kJ + cF<<1
	goto dv
dw:
	if az != 0 {
		goto dz
	}
	fj = v
dA:
	ai = v
	A = (fj - v) >> 1
	goto r
dz:
	fi = v
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = fi + 2
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if kL != 0 {
		fi = cG
		goto dB
	}
	fj = cG
	goto dA
dx:
	ai = v + 2
	A = az & 1023
	goto r
dy:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	ai = v + 4
	A = kM | az<<16 + 537985024
	goto r
bg:
	if aZ != 0 {
		goto dC
	}
	cH = 25856192
dD:
	kQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	ai = cH + 4
	A = kQ
	goto r
dC:
	kP = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	cH = kP + aZ<<2
	goto dD
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = ai
	n = c + 28
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bu&16 == 0 {
		goto dE
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	goto bi
dE:
	bv = *(*int32)(unsafe.Add(a, uint32(c+556)))
	if bv == 0 {
		goto dF
	}
	fn = -1
	fo = base.B2i32(A == fn)
	if fo&0|base.B2i32(A < fn) == 0 {
		goto dG
	}
dH:
	if bu&4 == 0 {
		goto L
	}
	kX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fp = kX - 4
	kY = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = kY - 1
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	if fq != 0 {
		goto L
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fr = kZ - 4
	if fr == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
L:
	k0 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(k0)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto K
dF:
	if bu&4 == 0 {
		goto M
	}
	kS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fk = kS - 4
	kT = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = kT - 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	if fl != 0 {
		goto M
	}
	kU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fm = kU - 4
	if fm == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, fm)
	a = m.M
	b = m.StepsLeft
M:
	kV = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(kV)
	goto K
au:
	if bu&4 == 0 {
		goto N
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fs = k1 - 4
	k2 = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	if ft != 0 {
		goto N
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fu = k3 - 4
	if fu == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, fu)
	a = m.M
	b = m.StepsLeft
N:
	if A == -1 {
		goto dI
	}
	a0 = A
dJ:
	if a0 <= 1023 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a0
	fw = 65512
dL:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bv
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0 + 1
	goto K
dG:
	if fo|0 != 0 {
		goto au
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(bv+A<<1))))
	if kW == 0 {
		goto au
	}
	goto dH
dI:
	cI = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = cI + 2
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(bv+cI))))
	if k4 != 0 {
		cI = fv
		goto dM
	}
	a0 = (fv - 2) >> 1
	goto dJ
dK:
	fw = a0<<5 | 8
	goto dL
bj:
	nu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l4)+652)) = nu
	if 0 <= cL {
		goto u
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l4)+648)) = ld
	goto u
bk:
	base.MemoryCopy(m, l4+646, c+34, fB)
	goto bl
bm:
	bw = fD
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bw)+64))
	*(*int32)(unsafe.Add(a, uint32(bw)+64)) = lg - 1
	fE = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if fE != 0 {
		bw = fE
		goto dN
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	ll = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if !(ll-a2 <= aA) {
		fK = aA + a2
		*(*int32)(unsafe.Add(a, uint32(w)+52)) = fK
		lm = 0
		*(*uint8)(unsafe.Add(a, uint32(fK+cQ))) = uint8(lm)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto p
af:
	fM = 0
	m.StepsLeft = b - 1
	lt = Fn8438(m, w, a2+6, fM, l5)
	a = m.M
	b = m.StepsLeft
	if lt == fM {
		goto p
	}
	lu = *(*int32)(unsafe.Add(a, uint32(w)))
	lv = *(*int32)(unsafe.Add(a, uint32(w)+52))
	base.MemoryCopy(m, lu+lv, a1, aA)
	lw = *(*int32)(unsafe.Add(a, uint32(w)+52))
	fN = lw + aA
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = fN
	lx = *(*int32)(unsafe.Add(a, uint32(w)))
	ly = 0
	*(*uint8)(unsafe.Add(a, uint32(lx+fN))) = uint8(ly)
	goto p
ag:
	x = c + 92
	cS = m.G0
	V = cS + -64
	m.G0 = V
	lA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < lA {
		goto i
	}
	fO = 0
	if al|base.B2i32(a3 == fO) != 0 {
		goto dO
	}
	fP = fO
dP:
	if fP == 0 {
		goto dQ
	}
	if a3 < 0 {
		goto dR
	}
	W = a3
dS:
	if W <= 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	fQ = cT + a4
	if fQ == al {
		goto dT
	}
	if base.B2i32(uint32(al) < uint32(cT))|base.B2i32(uint32(fQ) <= uint32(al)) != 0 {
		goto av
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if W < lE-a4 {
		goto av
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cS + -47
	m.StepsLeft = b - 1
	lF = Fn8440(m, cS+-56, al, W, l5)
	a = m.M
	b = m.StepsLeft
	lG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(V)+60))
	m.StepsLeft = b - 1
	lI = Fn8440(m, x, lG, lH, l5)
	a = m.M
	b = m.StepsLeft
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if lJ == cU {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if fS == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = V - -64
	goto bu
bt:
	a3 = 5
	al = 8408984
	goto ag
dO:
	fP = base.B2i32(-1 <= a3)
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
dR:
	m.StepsLeft = b - 1
	lB = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	W = lB
	goto dS
dT:
	lC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if !(lC-a4 <= W) {
		fR = W + a4
		*(*int32)(unsafe.Add(a, uint32(x)+52)) = fR
		lD = 0
		*(*uint8)(unsafe.Add(a, uint32(fR+cT))) = uint8(lD)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto i
av:
	fT = 0
	m.StepsLeft = b - 1
	lK = Fn8438(m, x, W+a4+1, fT, l5)
	a = m.M
	b = m.StepsLeft
	if lK == fT {
		goto i
	}
	if W != 0 {
		goto dU
	}
dV:
	lN = *(*int32)(unsafe.Add(a, uint32(x)+52))
	fU = lN + W
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = fU
	lO = *(*int32)(unsafe.Add(a, uint32(x)))
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(lO+fU))) = uint8(lP)
	goto i
dU:
	lL = *(*int32)(unsafe.Add(a, uint32(x)))
	lM = *(*int32)(unsafe.Add(a, uint32(x)+52))
	base.MemoryCopy(m, lL+lM, al, W)
	goto dV
bv:
	fW = base.B2i32(-1 <= by)
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto f
by:
	m.StepsLeft = b - 1
	lR = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	Y = lR
	goto bz
bA:
	lS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if !(lS-a5 <= Y) {
		fY = Y + a5
		*(*int32)(unsafe.Add(a, uint32(y)+52)) = fY
		lT = 0
		*(*uint8)(unsafe.Add(a, uint32(fY+cW))) = uint8(lT)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto f
ah:
	f0 = 0
	m.StepsLeft = b - 1
	l6 = Fn8438(m, y, Y+a5+1, f0, l5)
	a = m.M
	b = m.StepsLeft
	if l6 == f0 {
		goto f
	}
	if Y != 0 {
		goto dW
	}
dX:
	l9 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	f1 = l9 + Y
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = f1
	ma = *(*int32)(unsafe.Add(a, uint32(y)))
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(ma+f1))) = uint8(mb)
	goto f
dW:
	l7 = *(*int32)(unsafe.Add(a, uint32(y)))
	l8 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	base.MemoryCopy(m, l7+l8, ao, Y)
	goto dX
bB:
	f3 = base.B2i32(-1 <= bz)
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto g
bE:
	m.StepsLeft = b - 1
	mf = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	aa = mf
	goto bF
bG:
	mg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(mg-a6 <= aa) {
		f5 = aa + a6
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = f5
		mh = 0
		*(*uint8)(unsafe.Add(a, uint32(f5+c0))) = uint8(mh)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto g
ai:
	f7 = 0
	m.StepsLeft = b - 1
	mo = Fn8438(m, e, aa+a6+1, f7, l5)
	a = m.M
	b = m.StepsLeft
	if mo == f7 {
		goto g
	}
	if aa != 0 {
		goto dY
	}
dZ:
	mr = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f8 = mr + aa
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f8
	ms = *(*int32)(unsafe.Add(a, uint32(e)))
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(ms+f8))) = uint8(mt)
	goto g
dY:
	mp = *(*int32)(unsafe.Add(a, uint32(e)))
	mq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, mp+mq, ap, aa)
	goto dZ
bH:
	mv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(mv-a8 <= aB) {
		ga = aB + a8
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = ga
		mw = 0
		*(*uint8)(unsafe.Add(a, uint32(ga+c3))) = uint8(mw)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto q
aj:
	gc = 0
	m.StepsLeft = b - 1
	mD = Fn8438(m, e, a8+7, gc, l5)
	a = m.M
	b = m.StepsLeft
	if mD == gc {
		goto q
	}
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	mF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, mE+mF, a7, aB)
	mG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gd = mG + aB
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gd
	mH = *(*int32)(unsafe.Add(a, uint32(e)))
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(mH+gd))) = uint8(mI)
	goto q
bI:
	gf = base.B2i32(-1 <= bA)
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
bL:
	m.StepsLeft = b - 1
	mK = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	ad = mK
	goto bM
bN:
	mL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(mL-a9 <= ad) {
		gh = ad + a9
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = gh
		mM = 0
		*(*uint8)(unsafe.Add(a, uint32(gh+c6))) = uint8(mM)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto h
ak:
	gj = 0
	m.StepsLeft = b - 1
	mT = Fn8438(m, e, ad+a9+1, gj, l5)
	a = m.M
	b = m.StepsLeft
	if mT == gj {
		goto h
	}
	if ad != 0 {
		goto d0
	}
d1:
	mW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gk = mW + ad
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gk
	mX = *(*int32)(unsafe.Add(a, uint32(e)))
	mY = 0
	*(*uint8)(unsafe.Add(a, uint32(mX+gk))) = uint8(mY)
	goto h
d0:
	mU = *(*int32)(unsafe.Add(a, uint32(e)))
	mV = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, mU+mV, l3, ad)
	goto d1
bO:
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	goto w
bP:
	m.StepsLeft = b - 1
	m2 = Fn8850(m, k, c8, gm, ba)
	a = m.M
	b = m.StepsLeft
	m3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 0 < m3 {
		goto bR
	}
	gn = m2
	goto bQ
bS:
	bB = gp
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	*(*int32)(unsafe.Add(a, uint32(bB)+64)) = m4 - 1
	gq = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if gq != 0 {
		bB = gq
		goto d2
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = 1
	goto x
bZ:
	m.StepsLeft = b - 1
	nb = Fn8850(m, k, da, gv, bb)
	a = m.M
	b = m.StepsLeft
	nc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 0 < nc {
		goto b1
	}
	gw = nb
	goto b0
b2:
	bD = gx
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = nd - 1
	gy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if gy != 0 {
		bD = gy
		goto d3
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	bF = gF
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = nk - 1
	gG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if gG != 0 {
		bF = gG
		goto d4
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	bH = gK
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bH)+64))
	*(*int32)(unsafe.Add(a, uint32(bH)+64)) = nn - 1
	gL = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if gL != 0 {
		bH = gL
		goto d5
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	bJ = gQ
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bJ)+64))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = nr - 1
	gR = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if gR != 0 {
		bJ = gR
		goto d6
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto cn
co:
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	goto cp
}
func Fn9678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dt, j, i, aV, aW, aX, B, aY, e, aZ, C, a0, f, du, ab, L int32
	var N, dv, a1, D, a2, r, dw, dx, ac, dy, dz, dA, dB, a3, dC, a4 int32
	var dD, s, dE, dF, a5, ad, dG, O, ae, dH, a6, dI, k, dJ, l, dK int32
	var dL, af, dM, dN, dO, dP, a7, dQ, a8, dR, E, dS, ag, ah, ai, aj int32
	var dT, dU, a9, dV, ak, ba, dW, bb, dX, bc, dY, dZ, bd, be, bf, bg int32
	var bh, bi, d0, t, bj, d1, bk, bl, P, al, bm, d2, bn, d3, bo, d4 int32
	var bp, bq, am, br, d5, bs, an, Q, bt, d6, d7, bu, bv, bw, bx, d8 int32
	var by, c, bz, bA, bB, F, bC, g, d9, ao, R, S, ea, bD, G, bE int32
	var u, eb, ec, ap, ed, ee, ef, eg, bF, eh, bG, ei, v, ej, ek, bH int32
	var aq, el, T, ar, em, bI, en, n, eo, o, ep, eq, as, er, es, et int32
	var eu, bJ, ev, bK, ew, H, ex, at, au, av, aw, ey, ez, bL, eA, ax int32
	var bM, eB, bN, eC, bO, eD, eE, bP, bQ, bR, bS, bT, bU, eF, w, bV int32
	var eG, bW, bX, U, ay, bY, eH, bZ, eI, b0, eJ, b1, b2, az, b3, eK int32
	var b4, eL, b5, b6, eM, eN, eO, b7, aA, V, b8, eP, eQ, b9, ca, cb int32
	var cc, eR, cd, ce, d, cf, cg, ch, I, ci, h, eS, aB, W, X, eT int32
	var cj, J, ck, x, eU, eV, aC, eW, eX, eY, eZ, cl, e0, cm, e1, y int32
	var e2, e3, cn, aD, e4, Y, aE, e5, co, e6, p, e7, q, e8, e9, aF int32
	var fa, fb, fc, fd, cp, fe, cq, ff, K, fg, aG, aH, aI, aJ, fh, fi int32
	var cr, fj, aK, cs, fk, ct, fl, cu, fm, fn, cv, cw, cx, cy, cz, cA int32
	var fo, z, cB, fp, cC, cD, Z, aL, cE, fq, cF, fr, cG, fs, cH, cI int32
	var aM, cJ, ft, cK, fu, cL, aN, aO, fv, cM, cN, fw, cO, cP, cQ, fx int32
	var fy, fz, cR, aP, aa, cS, fA, fB, cT, cU, cV, cW, fC, cX, cY, cZ int32
	var c0, aQ, fD, fE, c1, fF, fG, fH, c2, c3, fI, c4, c5, c6, c7, c8 int32
	var c9, aR, fJ, fK, aS, fL, fM, da, fN, fO, fP, db, dc, fQ, dd, de int32
	var df, dg, dh, di, aT, fR, fS, aU, fT, fU, dj, fV, fW, fX, dk, dl int32
	var fY, dm, dn, do, dp, A, dq, dr, ds, fZ, f0 int32
	dt = m.G0
	j = dt - 16
	m.G0 = j
	switch l3 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto H
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = I
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25885456
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = d + 152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ci <= I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
m:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	m.StepsLeft = b - 1
	m.T0[f0].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	dq = l0 + 8
	dr = A
	ds = l0 + 4
	goto n
f:
	dp = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = dp
	A = dp
	goto b
o:
	fT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fU != 0 {
		goto J
	}
	dj = e + 8
K:
	fV = 0
	*(*uint16)(unsafe.Add(a, uint32(aU<<1+dj))) = uint16(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fX != 0 {
		goto L
	}
	dk = e + 88
M:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(dk+aU))) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	fY = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = fY - 1
	dm = l0 + 8
	dn = l0 + 4
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dl < do {
		dq = dm
		dr = do
		ds = dn
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = e
	goto a
g:
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	m.StepsLeft = b - 1
	m.T0[fS].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	goto g
q:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if fM != 0 {
		goto N
	}
	da = c + 8
O:
	fN = 0
	*(*uint16)(unsafe.Add(a, uint32(aS<<1+da))) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if fP != 0 {
		goto P
	}
	db = c + 88
Q:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(db+aS))) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = fQ - 1
	dd = l0 + 8
	de = l0 + 4
	df = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dc < df {
		dg = de
		dh = dd
		di = df
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	*(*int32)(unsafe.Add(a, uint32(de))) = c
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	goto m
s:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fE != 0 {
		goto R
	}
	c1 = d + 8
S:
	fF = 0
	*(*uint16)(unsafe.Add(a, uint32(aQ<<1+c1))) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fH != 0 {
		goto T
	}
	c2 = d + 88
U:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2+aQ))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	fI = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = fI - 1
	c4 = l0 + 8
	c5 = l0 + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c3 < c6 {
		c7 = c5
		c8 = c4
		c9 = c6
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c5))) = d
	goto a
t:
	c0 = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = c0
	aR = c0
	goto i
u:
	cZ = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = cZ
	aT = cZ
	goto h
G:
	m.StepsLeft = b - 1
	c = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto V
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25885456
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bC <= F {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto g
F:
	m.StepsLeft = b - 1
	e = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto X
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = C
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+136)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25885456
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e + 152
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < a0 {
		A = a0
		goto b
	}
	f = e + 4
	du = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ab < 0 {
		goto Y
	}
	L = ab >> 5
Z:
	switch L {
	case 0:
		goto c
	case 1:
		goto aa
	default:
	}
	k = 0
	dJ = 49
	l = L - k
	dK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k < dK {
		E = l
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+124))
	af = dL - l
	if af < 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = af
	dM = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = dM + l
	E = af
j:
	if l <= 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dS {
		goto c
	}
	ag = 0
	ah = k
	ai = E << 1
	aj = E
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dU != 0 {
		goto ad
	}
	a9 = e + 8
ae:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ak < 0 {
		goto af
	}
	ba = ak >> 5
ag:
	if uint32(ah) < uint32(ba) {
		goto ah
	}
	bc = 65535
ai:
	*(*uint16)(unsafe.Add(a, uint32(a9+ai))) = uint16(bc)
	dY = *(*int32)(unsafe.Add(a, uint32(f)+84))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dZ != 0 {
		goto aj
	}
	bd = e + 88
ak:
	*(*uint8)(unsafe.Add(a, uint32(bd+aj))) = uint8(dJ)
	be = 2
	bf = 1
	bg = ah + bf
	if L != bg {
		ag = ag + be
		ah = bg
		ai = ai + be
		aj = aj + bf
		goto ac
	}
c:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bh {
		A = bh
		goto b
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if t != bj {
		goto al
	}
	if t <= 0 {
		goto f
	}
	bk = t << 5
	if bk == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bl = Fn1061(m, bk)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto f
	}
	P = bl
an:
	al = *(*int32)(unsafe.Add(a, uint32(e)+140))
	bm = t << 4
	if bm != 0 {
		goto ao
	}
ap:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	bn = 0
	if base.B2i32(d2 == bn)|base.B2i32(al == 25542640) == bn {
		goto aq
	}
	bo = t
ar:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = t << 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = P
	bp = P
	bq = bo
as:
	am = bp + bq<<4
	if bi < 0 {
		goto at
	}
	br = bi >> 5
au:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(am))) = 4099
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = d5 + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		A = bs
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if Q != 0 {
		goto v
	}
	if an <= 0 {
		goto v
	}
	bt = an - 1
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bt
	bw = bt
	bx = 1
av:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = bx
	aU = bw
	goto o
E:
	m.StepsLeft = b - 1
	i = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aw
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = B
	*(*uint8)(unsafe.Add(a, uint32(i)+148)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+136)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25885456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = i + 152
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aY <= B {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aV <= 0 {
		goto ay
	}
	aX = aV
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto a
ay:
	aW = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = aW
	aX = aW
	goto az
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aZ {
		A = aZ
		goto b
	}
	goto f
aa:
	N = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ab&2 != 0 {
		goto aA
	}
	a1 = dv
aB:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	a2 = 49
	if uint32(D) < 65536 {
		goto aC
	}
	r = 2
aD:
	dw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dw {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ac = dx - r
	if ac < 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = ac
	dy = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = dy + r
	s = ac
x:
	dE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dE {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+84))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a5 != 0 {
		goto aF
	}
	ad = e + 88
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 != 0 {
		goto aH
	}
	O = e + 8
aI:
	if uint32(D) <= 65535 {
		goto aJ
	}
	ae = 1
	dH = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(O+s<<(uint(ae)%32)))) = uint16(dH)
	a6 = s + ae
	dI = D&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(O+a6<<(uint(ae)%32)))) = uint16(dI)
	*(*uint8)(unsafe.Add(a, uint32(ad+a6))) = uint8(a2)
aK:
	*(*uint8)(unsafe.Add(a, uint32(ad+s))) = uint8(a2)
w:
	goto c
Y:
	L = du
	goto Z
aA:
	a1 = l2 + 6
	goto aB
aC:
	r = 1
	goto aD
aE:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if N != dz {
		goto aL
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dB != 0 {
		goto aM
	}
	a3 = 40
aN:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+124))
	a4 = dC + N
	if !(a3-a4 < r) {
		*(*int32)(unsafe.Add(a, uint32(f)+128)) = N + r
		s = a4
		goto x
	}
aL:
	m.StepsLeft = b - 1
	dD = Fn9499(m, f, N, r, l4)
	a = m.M
	b = m.StepsLeft
	s = dD
	goto x
aM:
	a3 = dA
	goto aN
aF:
	ad = dF
	goto aG
aH:
	O = dG
	goto aI
aJ:
	*(*uint16)(unsafe.Add(a, uint32(O+s<<1))) = uint16(D)
	goto aK
ab:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if k != dN {
		goto aO
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dP != 0 {
		goto aP
	}
	a7 = 40
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+124))
	a8 = dQ + k
	if !(a7-a8 < l) {
		*(*int32)(unsafe.Add(a, uint32(f)+128)) = k + l
		E = a8
		goto j
	}
aO:
	m.StepsLeft = b - 1
	dR = Fn9499(m, f, k, l, l4)
	a = m.M
	b = m.StepsLeft
	E = dR
	goto j
aP:
	a7 = dO
	goto aQ
ad:
	a9 = dT
	goto ae
af:
	ba = dV
	goto ag
ah:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ak&2 != 0 {
		goto aR
	}
	bb = dW
aS:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(bb+ag))))
	bc = dX
	goto ai
aR:
	bb = l2 + 6
	goto aS
aj:
	bd = dY
	goto ak
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	bp = d1
	bq = bj
	goto as
am:
	P = 25542640
	goto an
ao:
	base.MemoryCopy(m, P, al, bm)
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	bo = d3
	goto ar
at:
	br = d0
	goto au
aT:
	m.StepsLeft = b - 1
	d8 = Fn9499(m, f, Q, 1, l4)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if by <= 0 {
		aU = d8
		goto o
	}
	A = by
	goto b
v:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7 != 0 {
		goto aU
	}
	bu = 40
aV:
	bv = an + Q
	if bu-bv <= 0 {
		goto aT
	}
	bw = bv
	bx = Q + 1
	goto av
aU:
	bu = d6
	goto aV
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bz <= 0 {
		goto aW
	}
	bB = bz
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto a
aW:
	bA = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = bA
	bB = bA
	goto aX
W:
	g = c + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ao < 0 {
		goto aY
	}
	R = ao >> 5
aZ:
	switch R {
	case 0:
		goto d
	case 1:
		goto a0
	default:
	}
	n = 0
	eo = 49
	o = R - n
	ep = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < ep {
		H = o
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)+124))
	as = eq - o
	if as < 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = as
	er = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = er + o
	H = as
k:
	if o <= 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ex {
		goto d
	}
	at = 0
	au = n
	av = H << 1
	aw = H
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ez != 0 {
		goto a3
	}
	bL = c + 8
a4:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ax < 0 {
		goto a5
	}
	bM = ax >> 5
a6:
	if uint32(au) < uint32(bM) {
		goto a7
	}
	bO = 65535
a8:
	*(*uint16)(unsafe.Add(a, uint32(bL+av))) = uint16(bO)
	eD = *(*int32)(unsafe.Add(a, uint32(g)+84))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eE != 0 {
		goto a9
	}
	bP = c + 88
ba:
	*(*uint8)(unsafe.Add(a, uint32(bP+aw))) = uint8(eo)
	bQ = 2
	bR = 1
	bS = au + bR
	if R != bS {
		at = at + bQ
		au = bS
		av = av + bQ
		aw = aw + bR
		goto a2
	}
d:
	bT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bT {
		aT = bT
		goto h
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if w != bV {
		goto bb
	}
	if w <= 0 {
		goto u
	}
	bW = w << 5
	if bW == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	bX = Fn1061(m, bW)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto u
	}
	U = bX
bd:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = w << 4
	if bY != 0 {
		goto be
	}
bf:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	bZ = 0
	if base.B2i32(eH == bZ)|base.B2i32(ay == 25542640) == bZ {
		goto bg
	}
	b0 = w
bh:
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = w << 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = U
	b1 = b0
	b2 = U
bi:
	az = b2 + b1<<4
	if bU < 0 {
		goto bj
	}
	b3 = bU >> 5
bk:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(az))) = 4099
	eK = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = eK + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b4 {
		aT = b4
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)+140))
	b6 = l2 - -64
	eM = *(*int32)(unsafe.Add(a, uint32(b5)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	m.StepsLeft = b - 1
	eO = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, b5, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9679(m, j+12, eO, b6, 1, l4)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b7 <= 0 {
		goto bl
	}
	ce = b7
bm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	dg = l0 + 4
	dh = l0 + 8
	di = ce
	goto p
a0:
	S = 0
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ao&2 != 0 {
		goto bn
	}
	bD = ea
bo:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	bE = 49
	if uint32(G) < 65536 {
		goto bp
	}
	u = 2
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eb {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+124))
	ap = ec - u
	if ap < 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = ap
	ed = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = ed + u
	v = ap
z:
	ej = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ej {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+84))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bH != 0 {
		goto bs
	}
	aq = c + 88
bt:
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bH != 0 {
		goto bu
	}
	T = c + 8
bv:
	if uint32(G) <= 65535 {
		goto bw
	}
	ar = 1
	em = int32(uint32(G)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(T+v<<(uint(ar)%32)))) = uint16(em)
	bI = v + ar
	en = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(T+bI<<(uint(ar)%32)))) = uint16(en)
	*(*uint8)(unsafe.Add(a, uint32(aq+bI))) = uint8(bE)
bx:
	*(*uint8)(unsafe.Add(a, uint32(aq+v))) = uint8(bE)
y:
	goto d
aY:
	R = d9
	goto aZ
bn:
	bD = l2 + 6
	goto bo
bp:
	u = 1
	goto bq
br:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if S != ee {
		goto by
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eg != 0 {
		goto bz
	}
	bF = 40
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+124))
	bG = eh + S
	if !(bF-bG < u) {
		*(*int32)(unsafe.Add(a, uint32(g)+128)) = S + u
		v = bG
		goto z
	}
by:
	m.StepsLeft = b - 1
	ei = Fn9499(m, g, S, u, l4)
	a = m.M
	b = m.StepsLeft
	v = ei
	goto z
bz:
	bF = ef
	goto bA
bs:
	aq = ek
	goto bt
bu:
	T = el
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(T+v<<1))) = uint16(G)
	goto bx
a1:
	es = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if n != es {
		goto bB
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eu != 0 {
		goto bC
	}
	bJ = 40
bD:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+124))
	bK = ev + n
	if !(bJ-bK < o) {
		*(*int32)(unsafe.Add(a, uint32(g)+128)) = n + o
		H = bK
		goto k
	}
bB:
	m.StepsLeft = b - 1
	ew = Fn9499(m, g, n, o, l4)
	a = m.M
	b = m.StepsLeft
	H = ew
	goto k
bC:
	bJ = et
	goto bD
a3:
	bL = ey
	goto a4
a5:
	bM = eA
	goto a6
a7:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ax&2 != 0 {
		goto bE
	}
	bN = eB
bF:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bN+at))))
	bO = eC
	goto a8
bE:
	bN = l2 + 6
	goto bF
a9:
	bP = eD
	goto ba
bb:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b1 = bV
	b2 = eG
	goto bi
bc:
	U = 25542640
	goto bd
be:
	base.MemoryCopy(m, U, ay, bY)
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(c)+280))
	b0 = eI
	goto bh
bj:
	b3 = eF
	goto bk
bl:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if V != 0 {
		goto A
	}
	if aA <= 0 {
		goto A
	}
	b8 = aA - 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b8
	cb = b8
	cc = 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cc
	aS = cb
	goto q
bH:
	m.StepsLeft = b - 1
	eR = Fn9499(m, g, V, 1, l4)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cd <= 0 {
		aS = eR
		goto q
	}
	ce = cd
	goto bm
A:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if eQ != 0 {
		goto bI
	}
	b9 = 40
bJ:
	ca = aA + V
	if b9-ca <= 0 {
		goto bH
	}
	cb = ca
	cc = V + 1
	goto bG
bI:
	b9 = eP
	goto bJ
H:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cf <= 0 {
		goto bK
	}
	ch = cf
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	goto a
bK:
	cg = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = cg
	ch = cg
	goto bL
I:
	h = d + 4
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aB < 0 {
		goto bM
	}
	W = aB >> 5
bN:
	switch W {
	case 0:
		goto e
	case 1:
		goto bO
	default:
	}
	p = 0
	e7 = 49
	q = W - p
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < e8 {
		K = q
		goto l
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	aF = e9 - q
	if aF < 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = aF
	fa = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = fa + q
	K = aF
l:
	if q <= 0 {
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fg {
		goto e
	}
	aG = 0
	aH = p
	aI = K << 1
	aJ = K
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fi != 0 {
		goto bR
	}
	cr = d + 8
bS:
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aK < 0 {
		goto bT
	}
	cs = aK >> 5
bU:
	if uint32(aH) < uint32(cs) {
		goto bV
	}
	cu = 65535
bW:
	*(*uint16)(unsafe.Add(a, uint32(cr+aI))) = uint16(cu)
	fm = *(*int32)(unsafe.Add(a, uint32(h)+84))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fn != 0 {
		goto bX
	}
	cv = d + 88
bY:
	*(*uint8)(unsafe.Add(a, uint32(cv+aJ))) = uint8(e7)
	cw = 2
	cx = 1
	cy = aH + cx
	if W != cy {
		aG = aG + cw
		aH = cy
		aI = aI + cw
		aJ = aJ + cx
		goto bQ
	}
e:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cz {
		aR = cz
		goto i
	}
	cA = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if z != cB {
		goto bZ
	}
	if z <= 0 {
		goto t
	}
	cC = z << 5
	if cC == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	cD = Fn1061(m, cC)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto t
	}
	Z = cD
b1:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+140))
	cE = z << 4
	if cE != 0 {
		goto b2
	}
b3:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	cF = 0
	if base.B2i32(fq == cF)|base.B2i32(aL == 25542640) == cF {
		goto b4
	}
	cG = z
b5:
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(fs)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = z << 1
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = Z
	cH = cG
	cI = Z
b6:
	aM = cI + cH<<4
	if cA < 0 {
		goto b7
	}
	cJ = cA >> 5
b8:
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(aM))) = 4099
	ft = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = ft + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cK {
		aR = cK
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = 4
	m.StepsLeft = b - 1
	Fn9679(m, j+8, fu+cL, l2 - -64, 1, l4)
	a = m.M
	b = m.StepsLeft
	if cL <= l3 {
		goto b9
	}
ca:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(fw)+140))
	cP = l3 - 1
	cQ = l2 + cP<<6
	fx = *(*int32)(unsafe.Add(a, uint32(cO)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	m.StepsLeft = b - 1
	fz = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, cO, cQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9679(m, j+8, fz, cQ, cP, l4)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cR <= 0 {
		goto cb
	}
	cY = cR
cc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885320
	c7 = l0 + 4
	c8 = l0 + 8
	c9 = cY
	goto r
bO:
	X = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aB&2 != 0 {
		goto cd
	}
	cj = eT
ce:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	ck = 49
	if uint32(J) < 65536 {
		goto cf
	}
	x = 2
cg:
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eU {
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+124))
	aC = eV - x
	if aC < 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = aC
	eW = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = eW + x
	y = aC
C:
	e2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e2 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cn != 0 {
		goto ci
	}
	aD = d + 88
cj:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cn != 0 {
		goto ck
	}
	Y = d + 8
cl:
	if uint32(J) <= 65535 {
		goto cm
	}
	aE = 1
	e5 = int32(uint32(J)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(Y+y<<(uint(aE)%32)))) = uint16(e5)
	co = y + aE
	e6 = J&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Y+co<<(uint(aE)%32)))) = uint16(e6)
	*(*uint8)(unsafe.Add(a, uint32(aD+co))) = uint8(ck)
cn:
	*(*uint8)(unsafe.Add(a, uint32(aD+y))) = uint8(ck)
B:
	goto e
bM:
	W = eS
	goto bN
cd:
	cj = l2 + 6
	goto ce
cf:
	x = 1
	goto cg
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if X != eX {
		goto co
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eZ != 0 {
		goto cp
	}
	cl = 40
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	cm = e0 + X
	if !(cl-cm < x) {
		*(*int32)(unsafe.Add(a, uint32(h)+128)) = X + x
		y = cm
		goto C
	}
co:
	m.StepsLeft = b - 1
	e1 = Fn9499(m, h, X, x, l4)
	a = m.M
	b = m.StepsLeft
	y = e1
	goto C
cp:
	cl = eY
	goto cq
ci:
	aD = e3
	goto cj
ck:
	Y = e4
	goto cl
cm:
	*(*uint16)(unsafe.Add(a, uint32(Y+y<<1))) = uint16(J)
	goto cn
bP:
	fb = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if p != fb {
		goto cr
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fd != 0 {
		goto cs
	}
	cp = 40
ct:
	fe = *(*int32)(unsafe.Add(a, uint32(h)+124))
	cq = fe + p
	if !(cp-cq < q) {
		*(*int32)(unsafe.Add(a, uint32(h)+128)) = p + q
		K = cq
		goto l
	}
cr:
	m.StepsLeft = b - 1
	ff = Fn9499(m, h, p, q, l4)
	a = m.M
	b = m.StepsLeft
	K = ff
	goto l
cs:
	cp = fc
	goto ct
bR:
	cr = fh
	goto bS
bT:
	cs = fj
	goto bU
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aK&2 != 0 {
		goto cu
	}
	ct = fk
cv:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(ct+aG))))
	cu = fl
	goto bW
cu:
	ct = l2 + 6
	goto cv
bX:
	cv = fm
	goto bY
bZ:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+140))
	cH = cB
	cI = fp
	goto b6
b0:
	Z = 25542640
	goto b1
b2:
	base.MemoryCopy(m, Z, aL, cE)
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(d)+280))
	cG = fr
	goto b5
b7:
	cJ = fo
	goto b8
b9:
	aN = l2 + 128
	aO = 3
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = 1
	m.StepsLeft = b - 1
	Fn9679(m, j+8, fv+72, aN, aO-cM, l4)
	a = m.M
	b = m.StepsLeft
	cN = aO + cM
	if l3 != cN {
		aN = aN - -64
		aO = cN
		goto cw
	}
	goto ca
cb:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if aa != 0 {
		goto D
	}
	if aP <= 0 {
		goto D
	}
	cS = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cS
	cV = cS
	cW = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cW
	aQ = cV
	goto s
cy:
	m.StepsLeft = b - 1
	fC = Fn9499(m, h, aa, 1, l4)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cX <= 0 {
		aQ = fC
		goto s
	}
	cY = cX
	goto cc
D:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fB != 0 {
		goto cz
	}
	cT = 40
cA:
	cU = aP + aa
	if cT-cU <= 0 {
		goto cy
	}
	cV = cU
	cW = aa + 1
	goto cx
cz:
	cT = fA
	goto cA
R:
	c1 = fD
	goto S
T:
	c2 = fG
	goto U
N:
	da = fL
	goto O
P:
	db = fO
	goto Q
J:
	dj = fT
	goto K
L:
	dk = fW
	goto M
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cl, b, cm, aj, ak, e, cn, al, h, co, am, cp, cq, l, k, K int32
	var r, L, an, cr, ao, cs, ct, ap, N, aq, O, ar, as, cu, cv, at int32
	var au, cw, cx, w, x, y, z, av, cy, cz, A, aw, P, ax, Q, cA int32
	var ay, cB, n, az, aA, aB, aC, aD, aE, aF, R, aG, S, aH, cC, cD int32
	var cE, aI, aJ, aK, aL, aM, aN, aO, T, U, cF, cG, aP, cH, aQ, cI int32
	var cJ, cK, cL, aR, cM, V, B, W, cN, cO, C, cP, cQ, cR, cS, D int32
	var cT, X, s, cU, Y, aS, o, E, aT, i, aU, aV, aW, f, aX, aY int32
	var cV, aZ, a0, a1, F, t, a2, a3, a4, Z, G, cW, aa, u, cX, ab int32
	var a5, p, H, a6, j, a7, a8, a9, g, ba, bb, cY, bc, bd, be, I int32
	var v, bf, bg, bh, ac, cZ, c0, c1, J, q, c2, bi, c3, bj, c4, bk int32
	var c5, c6, bl, bm, bn, c7, c8, bo, bp, c9, bq, br, bs, bt, da, db int32
	var dc, bu, dd, bv, de, bw, ad, ae, bx, df, by, dg, bz, dh, bA, di int32
	var dj, bB, dk, dl, bC, dm, bD, dn, bE, do, dp, bF, dq, bG, dr, bH int32
	var bI, bJ, ds, dt, du, dv, dw, dx, dy, bK, dz, bL, dA, bM, af, ag int32
	var bN, dB, bO, dC, bP, dD, bQ, dE, dF, dG, dH, dI, bR, dJ, bS, dK int32
	var bT, ah, ai, bU, dL, bV, dM, bW, dN, bX, dO, dP, dQ, bY, dR, bZ int32
	var dS, b0, dT, dU, dV, b1, dW, b2, dX, b3, dY, dZ, d0, d1, d2, b4 int32
	var d3, b5, d4, b6, d5, d6, b7, d7, b8, d8, b9, d9, ca, cb, ea, cc int32
	var cd, eb, ec, ce, ed, cf, ee, cg int32
	var ch, d, ci, cj, ef, eg, eh int64
	var ei, ck float64
	_, _, _, _, _, _, _ = cp, c2, c7, c8, da, ds, dt
	cl = m.G0
	b = cl - 672
	m.G0 = b
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < 0 {
		goto E
	}
	ak = aj >> 5
F:
	if ak == 0 {
		goto G
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	ch = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	cn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25888192
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(e)
	al = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(e)
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = h | 4
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = d
	co = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < co {
		goto f
	}
	am = 0
	m.StepsLeft = c - 1
	cp = Fn8750(m, b+12, l0, am)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+400)) = b + 80
	m.StepsLeft = c - 1
	Fn9813(m, h, l3)
	a = m.M
	c = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am < cq {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+396))
	k = *(*int32)(unsafe.Add(a, uint32(h)+392))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	L = r >> 5
	if r < 0 {
		goto H
	}
	an = L
I:
	if uint32(an) <= uint32(l) {
		w = r
		x = l
		y = K
		z = L
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if r&2 != 0 {
		goto J
	}
	ao = cr
K:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+ao))))
	if cs != 59 {
		w = r
		x = l
		y = K
		z = L
		goto j
	}
	m.StepsLeft = c - 1
	ct = Fn8768(m, k, l)
	a = m.M
	c = m.StepsLeft
	if uint32(ct) < 65536 {
		goto L
	}
	ap = 2
M:
	N = ap + l
	*(*int32)(unsafe.Add(a, uint32(h)+396)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	ar = O >> 5
	if O < 0 {
		goto N
	}
	as = ar
O:
	if N == as {
		w = O
		x = N
		y = aq
		z = ar
		goto j
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+404)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(h)+400)) = b + 240
	m.StepsLeft = c - 1
	Fn9813(m, h, l3)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cv {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+392))
	au = int32(*(*int16)(unsafe.Add(a, uint32(at)+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+396))
	cx = *(*int32)(unsafe.Add(a, uint32(at)+8))
	w = au
	x = cw
	y = cx
	z = au >> 5
j:
	if w < 0 {
		goto P
	}
	av = z
Q:
	if x == av {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65555
f:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cy {
		goto g
	}
	switch l2 {
	case 0:
		A = 0
		goto r
	case 1:
		goto R
	default:
	}
	A = 1
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aw = base.I32_wrap_i64(ci)
	P = aw >> 16
	cj = 281470681743360
	if ci&cj == cj {
		goto S
	}
	ax = P
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+728)) = ax
	Q = -1
	cA = base.B2i32(P != Q)
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(cA)
	if P != Q {
		goto U
	}
	ay = Q
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = ay
	cB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = 0
	if cB|base.B2i32(n <= az) == az {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD|aE != 0 {
		goto X
	}
	aF = 1
Y:
	R = aE
	aG = aF
Z:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if 0 < S {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cD != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	aL = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = aL
	aM = A & 1
	if aM != 0 {
		goto ac
	}
	aN = n
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aN
	if aM != 0 {
		goto ae
	}
	aO = R
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aO
	T = n
	U = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = U
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	aP = 0
	cH = cG & base.B2i32(T == aP)
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(cH)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aP < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = aG
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = aR
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(cM)
	V = aR
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = V
	B = b + 608
	W = b + 8
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	m.StepsLeft = c - 1
	m.T0[cO].(func(*base.Module, int32, int32, int32))(m, B, W, 256)
	a = m.M
	c = m.StepsLeft
	C = b + 544
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	m.StepsLeft = c - 1
	m.T0[cQ].(func(*base.Module, int32, int32, int32))(m, C, W, 0)
	a = m.M
	c = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if cR == 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = -1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+376)))
	if do&4 == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	bF = dp - 4
	dq = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dq - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	bH = dr - 4
	if bH == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
k:
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+376)) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(l1)+384)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bI)
h:
	bJ = 0
	m.StepsLeft = c - 1
	ds = Fn8750(m, l1+520, b+608, bJ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	dt = Fn8750(m, l1+648, b+544, bJ)
	a = m.M
	c = m.StepsLeft
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	if du == 1 {
		goto ai
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if dP&4 == 0 {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	bY = dQ - 4
	dR = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = dR - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	b0 = dS - 4
	if b0 == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, b0)
	a = m.M
	c = m.StepsLeft
l:
	dT = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+176)) = uint16(dT)
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if dU&4 == 0 {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	b1 = dV - 4
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dW - 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	if b2 != 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	b3 = dX - 4
	if b3 == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, b3)
	a = m.M
	c = m.StepsLeft
m:
	dY = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+304)) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = 0
d:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if dZ == 1 {
		goto aj
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if d0 == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 25837860
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	if d1&4 == 0 {
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	b4 = d2 - 4
	d3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	b6 = d4 - 4
	if b6 == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 25837860
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+612)))
	if d5&4 == 0 {
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+624))
	b7 = d6 - 4
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+624))
	b9 = d8 - 4
	if b9 == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, b9)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25888192
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if d9 == 1 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25882208
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ea == 1 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eb&4 == 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ce = ec - 4
	ed = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = ed - 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = ee - 4
	if cg == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, cg)
	a = m.M
	c = m.StepsLeft
i:
	m.G0 = b + 672
	m.StepsLeft = c
	return
E:
	ak = cm
	goto F
G:
	m.StepsLeft = c - 1
	Fn9834(m, l1)
	a = m.M
	c = m.StepsLeft
	goto i
H:
	an = K
	goto I
J:
	ao = k + 6
	goto K
L:
	ap = 1
	goto M
N:
	as = aq
	goto O
P:
	av = y
	goto Q
R:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+210)))
	A = cz
	goto r
S:
	ax = -1
	goto T
U:
	ay = base.I32_extend16_s(aw)
	goto V
W:
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB <= aA {
		goto ap
	}
	aC = aB
aq:
	R = aC
	aG = 0
	goto Z
ap:
	aC = aA
	goto aq
X:
	aF = aD
	goto Y
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	aH = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = S
	cC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = n
	U = cC + S
	goto s
ab:
	if A&1 == 0 {
		goto ar
	}
	aI = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aI
	aJ = n
	ck = float64(0)
as:
	aK = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = aK
	*(*float64)(unsafe.Add(a, uint32(l1)+712)) = ck
	T = aJ
	U = aK
	goto s
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = R
	m.StepsLeft = c - 1
	ei = Fn9525(m, b+136)
	a = m.M
	c = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aJ = cE
	ck = ei
	goto as
ac:
	aN = aL
	goto ad
ae:
	aO = -1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = aQ
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cJ != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 1
		V = -1
		goto t
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = cL
	goto t
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	D = 0
	cT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if X < D {
		goto at
	}
	s = X >> 5
au:
	if s <= 0 {
		Z = D
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if X&2 != 0 {
		goto av
	}
	Y = cU
aw:
	aS = 0
	o = D
	E = D
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(s) <= uint32(o) {
		f = 65535
		goto b
	}
	aT = Y + o<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if i&63488 != 55296 {
		f = i
		goto b
	}
	if i&1024 == 0 {
		goto ay
	}
	if o == 0 {
		f = i
		goto b
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aT-2))))
	if aW&64512 != 55296 {
		f = i
		goto b
	}
	f = i + aW<<10 - 56613888
b:
	switch aS - 1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	aX = 39
	F = base.B2i32(f == aX)
	t = E + base.B2i32(f != aX)
w:
	if uint32(f) < 65536 {
		goto aC
	}
	a2 = 2
aD:
	a3 = a2 + o
	if a3 < s {
		aS = F
		o = a3
		E = t
		goto ax
	}
	a4 = 1
	if uint32(a4) < uint32(F-a4) {
		Z = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	Z = t
v:
	G = 0
	cW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if aa < G {
		goto aE
	}
	u = aa >> 5
aF:
	if u <= 0 {
		ac = G
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aa&2 != 0 {
		goto aG
	}
	ab = cX
aH:
	a5 = 0
	p = G
	H = G
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(u) <= uint32(p) {
		g = 65535
		goto c
	}
	a6 = ab + p<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if j&63488 != 55296 {
		g = j
		goto c
	}
	if j&1024 == 0 {
		goto aJ
	}
	if p == 0 {
		g = j
		goto c
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if a9&64512 != 55296 {
		g = j
		goto c
	}
	g = j + a9<<10 - 56613888
c:
	switch a5 - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
	}
	ba = 39
	I = base.B2i32(g == ba)
	v = H + base.B2i32(g != ba)
y:
	if uint32(g) < 65536 {
		goto aN
	}
	bf = 2
aO:
	bg = bf + p
	if bg < u {
		a5 = I
		p = bg
		H = v
		goto aI
	}
	bh = 1
	if uint32(bh) < uint32(I-bh) {
		ac = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ac = v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = cS + Z + ac
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	m.StepsLeft = c - 1
	m.T0[c0].(func(*base.Module, int32, int32, int32))(m, b+480, W, 1024)
	a = m.M
	c = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+484)))
	if J < 0 {
		goto aP
	}
	q = J >> 5
aQ:
	switch q - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 25837860
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(bo)
	bp = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if J&bo != 0 {
		goto aT
	}
	bq = c9
aU:
	if 0 < q {
		goto aV
	}
	br = q
aW:
	bs = 2
	if q <= bs {
		goto aX
	}
	bt = q
aY:
	m.StepsLeft = c - 1
	da = Fn8759(m, b+416, bp, bp, bq, br, bt-2)
	a = m.M
	c = m.StepsLeft
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+376)))
	if db&4 == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	bu = dc - 4
	dd = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	bw = de - 4
	if bw == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, bw)
	a = m.M
	c = m.StepsLeft
o:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+420)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+376)) = uint16(ad)
	ae = base.I32_extend16_s(ad)
	if ad&2 != 0 {
		goto aZ
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l1)+384)) = ef
	if 0 <= ae {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = di
a:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = dj
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25837860
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+484)))
	if dk&4 == bB {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bC = dl - 4
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dm - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bE = dn - 4
	if bE == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bE)
	a = m.M
	c = m.StepsLeft
	goto h
at:
	s = cT
	goto au
av:
	Y = b + 614
	goto aw
ay:
	aU = o + 1
	if aU == s {
		f = i
		goto b
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aU<<1))))
	if aV&64512 != 56320 {
		f = i
		goto b
	}
	f = i<<10 + aV - 56613888
	goto b
z:
	F = a1
	t = E + 1
	goto w
aB:
	if f == 39 {
		goto a0
	}
	a0 = 3
a1:
	a1 = a0
	goto z
aA:
	cV = base.B2i32(f != 39)
	if f != 39 {
		goto a2
	}
	aZ = 3
a3:
	F = aZ
	t = cV + E
	goto w
az:
	if f != 39 {
		goto a4
	}
	aY = 0
a5:
	a1 = aY
	goto z
a4:
	aY = 2
	goto a5
a2:
	aZ = 2
	goto a3
a0:
	a0 = 2
	goto a1
aC:
	a2 = 1
	goto aD
aE:
	u = cW
	goto aF
aG:
	ab = b + 550
	goto aH
aJ:
	a7 = p + 1
	if a7 == u {
		g = j
		goto c
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+a7<<1))))
	if a8&64512 != 56320 {
		g = j
		goto c
	}
	g = j<<10 + a8 - 56613888
	goto c
A:
	I = be
	v = H + 1
	goto y
aM:
	if g == 39 {
		goto a6
	}
	bd = 3
a7:
	be = bd
	goto A
aL:
	cY = base.B2i32(g != 39)
	if g != 39 {
		goto a8
	}
	bc = 3
a9:
	I = bc
	v = cY + H
	goto y
aK:
	if g != 39 {
		goto ba
	}
	bb = 0
bb:
	be = bb
	goto A
ba:
	bb = 2
	goto bb
a8:
	bc = 2
	goto a9
a6:
	bd = 2
	goto a7
aN:
	bf = 1
	goto aO
aS:
	bi = l1 + 372
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if J&2 != 0 {
		goto bc
	}
	bj = c3
bd:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if c4 == 39 {
		goto be
	}
	m.StepsLeft = c - 1
	c8 = Fn8750(m, bi, b+480, 0)
	a = m.M
	c = m.StepsLeft
	goto a
aR:
	m.StepsLeft = c - 1
	c2 = Fn8750(m, l1+372, b+480, 0)
	a = m.M
	c = m.StepsLeft
	goto a
aP:
	q = c1
	goto aQ
bc:
	bj = b + 486
	goto bd
be:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+376)))
	if bk&1 != 0 {
		goto bf
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	bl = base.I32_extend16_s(bk)
	if bl < 0 {
		goto bg
	}
	bm = int32(uint32(bl&65504) >> 5)
bh:
	bn = bm
bi:
	m.StepsLeft = c - 1
	c7 = Fn8759(m, bi, 0, bn, 25888108, 0, -1)
	a = m.M
	c = m.StepsLeft
	goto a
bf:
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+376)) = uint16(c5)
	bn = 0
	goto bi
bg:
	bm = c6
	goto bh
aT:
	bq = b + 486
	goto aU
aV:
	br = 1
	goto aW
aX:
	bt = bs
	goto aY
aZ:
	if l1 == b+44 {
		goto B
	}
	bx = ae >> 5 << 1
	if bx == 0 {
		goto B
	}
	base.MemoryCopy(m, l1+378, b+422, bx)
B:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 25837860
	if ae&4 == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+432))
	by = df - 4
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dg - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bA = dh - 4
	if bA == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	goto a
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	m.StepsLeft = c - 1
	m.T0[dw].(func(*base.Module, int32, int32, int32))(m, b+480, b+8, 768)
	a = m.M
	c = m.StepsLeft
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if dx&4 == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	bK = dy - 4
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dz - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bL != 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	bM = dA - 4
	if bM == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, bM)
	a = m.M
	c = m.StepsLeft
p:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+484)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+176)) = uint16(af)
	ag = base.I32_extend16_s(af)
	if af&2 != 0 {
		goto bj
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = eg
	if 0 <= ag {
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = dE
e:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	m.StepsLeft = c - 1
	m.T0[dG].(func(*base.Module, int32, int32, int32))(m, b+480, b+8, 512)
	a = m.M
	c = m.StepsLeft
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if dH&4 == 0 {
		goto q
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	bR = dI - 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	bT = dK - 4
	if bT == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, bT)
	a = m.M
	c = m.StepsLeft
q:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+484)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+304)) = uint16(ah)
	ai = base.I32_extend16_s(ah)
	if ah&2 != 0 {
		goto bk
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = eh
	if 0 <= ai {
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l1)+308)) = dO
	goto d
bj:
	if l1 == b+308 {
		goto C
	}
	bN = ag >> 5 << 1
	if bN == 0 {
		goto C
	}
	base.MemoryCopy(m, l1+178, b+486, bN)
C:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25837860
	if ag&4 == 0 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bO = dB - 4
	dC = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dC - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bQ = dD - 4
	if bQ == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
	goto e
bk:
	if l1 == b+180 {
		goto D
	}
	bU = ai >> 5 << 1
	if bU == 0 {
		goto D
	}
	base.MemoryCopy(m, l1+306, b+486, bU)
D:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25837860
	if ai&4 == 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bV = dL - 4
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = dM - 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+496))
	bX = dN - 4
	if bX == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bX)
	a = m.M
	c = m.StepsLeft
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 2
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 3
	goto u
al:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ca != 25542640 {
		goto bl
	}
bm:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cb
	goto am
bl:
	m.StepsLeft = c - 1
	Fn1062(m, ca)
	a = m.M
	c = m.StepsLeft
	goto bm
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cc != 25542640 {
		goto bn
	}
bo:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	goto ao
bn:
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
	goto bo
}
func Fn10841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var I, dz, c, a4, r, h, s, a5, ai, a6, a7, J, aj, K, a8, dA int32
	var dB, L, ak, a9, dC, l, al, am, t, an, N, O, ba, bb, bc, ao int32
	var ap, bd, be, e, bf, bg, bh, d, bi, bj, P, Q, bk, bl, R, bm int32
	var bn, bo, bp, bq, br, u, v, aq, dD, bs, bt, bu, bv, dE, ar, S int32
	var as, bw, T, w, bx, by, bz, bA, bB, bC, bD, bE, at, bF, au, bG int32
	var bH, bI, bJ, bK, U, bL, bM, dF, av, bN, bO, bP, bQ, bR, x, n int32
	var y, bS, bT, bU, bV, o, bW, bX, dG, aw, dH, dI, dJ, ax, bY, bZ int32
	var b0, b1, ay, b2, b3, dK, b4, b5, b6, az, b7, b8, b9, ca, dL, aA int32
	var cb, aB, dM, aC, aD, cc, V, dN, cd, W, X, ce, cf, cg, aE, aF int32
	var ch, i, ci, cj, ck, cl, z, cm, cn, aG, co, f, g, cp, cq, cr int32
	var cs, A, dO, Y, Z, aa, ct, dP, cu, dQ, cv, ab, ac, aH, ad, cw int32
	var cx, cy, aI, k, cz, ae, aJ, cA, af, cB, cC, cD, cE, aK, cF, cG int32
	var cH, cI, cJ, aL, p, cK, cL, cM, cN, q, aM, cO, cP, aN, cQ, cR int32
	var cS, cT, cU, cV, dR, dS, dT, dU, aO, cW, dV, dW, cX, aP, aQ, cY float64
	var cZ, c0, dX, c1, c2, dY, aR, aS, c3, dZ, B, c4, c5, C, c6, c7 float64
	var D, c8, aT, c9, da, E, j, db, dc, d0, d1, d2, d3, aU, dd, d4 float64
	var d5, aV, de, df, F, ag, aW, dg, dh, G, aX, di, aY, dj, dk, dl float64
	var d6, d7, d8, d9, ea, eb, ec, ed, aZ, dm, dn, ee, ef, do, a0, dp float64
	var eg, dq, a1, dr, eh, ei, ej, ek, ds, H, dt, el, a2, du, em, en float64
	var eo, ep, a3, dv, dw, eq, dx, ah, dy float64
	I = 0
	dz = m.G0
	c = dz - 560
	m.G0 = c
	a4 = base.I32_div_s(l2-3, int32(24))
	if I < a4 {
		goto q
	}
	r = I
r:
	h = *(*int32)(unsafe.Add(b, _consts[75]))
	s = l3 - 1
	a5 = h + s
	if a5 < 0 {
		goto g
	}
	ai = r - s
	if a5 != 0 {
		goto s
	}
	ak = ai
	a9 = I
t:
	if ak < 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(b, uint32(ak<<2)+uint32(_consts[76])))
	cU = base.F64_convert_i32_s(dC)
v:
	*(*float64)(unsafe.Add(b, uint32(c+320+a9<<3))) = cU
g:
	l = l2 + r*-24
	al = 0
	if al < h {
		goto w
	}
	am = al
x:
	if 0 < l3 {
		goto y
	}
	be = am<<3 + 8
	if be == 0 {
		goto h
	}
	base.MemoryFill(m, c, int32(0), be)
h:
	e = l - 24
	bf = 48 - l
	bg = c + 476
	bh = 2
	d = h
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = d << 3
	aP = *(*float64)(unsafe.Add(b, uint32(c+bi)))
	if d <= 0 {
		B = aP
		goto i
	}
	bj = 0
	if d == 1 {
		goto A
	}
	P = bi + (c - 16)
	Q = c + 480
	bk = bj
	aQ = aP
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = float64(5.960464477539063e-08)
	cZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aQ, cY)))
	c0 = float64(1.6777216e+07)
	*(*int32)(unsafe.Add(b, uint32(Q))) = base.I32_trunc_sat_f64_s(base.F64_sub(aQ, base.F64_mul(cZ, c0)))
	bl = 8
	dX = *(*float64)(unsafe.Add(b, uint32(P+bl)))
	c1 = base.F64_add(dX, cZ)
	c2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(c1, cY)))
	*(*int32)(unsafe.Add(b, uint32(Q+4))) = base.I32_trunc_sat_f64_s(base.F64_sub(c1, base.F64_mul(c2, c0)))
	dY = *(*float64)(unsafe.Add(b, uint32(P)))
	aR = base.F64_add(dY, c2)
	R = bk + 2
	if d&2147483646 != R {
		P = P - 16
		Q = Q + bl
		bk = R
		aQ = aR
		goto B
	}
	if d&1 == 0 {
		B = aR
		goto i
	}
	bm = R
	aS = aR
	bn = d - R
C:
	c3 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aS, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(b, uint32(c+480+bm<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(aS, base.F64_mul(c3, float64(-1.6777216e+07))))
	dZ = *(*float64)(unsafe.Add(b, uint32(c+bn<<3-8)))
	B = base.F64_add(dZ, c3)
i:
	if 1024 <= e {
		goto D
	}
	if -1023 < e {
		C = B
		u = e
		goto a
	}
	c5 = base.F64_mul(B, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto E
	}
	bq = -2960
	if uint32(e) <= uint32(bq) {
		goto F
	}
	br = e
G:
	C = base.F64_mul(c5, float64(2.004168360008973e-292))
	u = br + 1938
a:
	c6 = base.F64_mul(C, base.F64_reinterpret_i64(base.I64_extend_i32_u(u+1023)<<52))
	c7 = base.F64_add(c6, base.F64_mul(base.F64_floor(base.F64_mul(c6, float64(0.125))), float64(-8)))
	v = base.I32_trunc_sat_f64_s(c7)
	D = base.F64_sub(c7, base.F64_convert_i32_s(v))
	aq = 0
	dD = base.B2i32(e <= aq)
	if dD == aq {
		goto H
	}
	if e != 0 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(b, uint32(d<<2+c+476)))
	ar = v
	S = dE >> 23
J:
	if S <= 0 {
		n = S
		y = ar
		j = D
		goto b
	}
	as = S
	bw = ar
K:
	if d <= 0 {
		U = 1
		goto f
	}
	T = 0
	if d != 1 {
		goto L
	}
	bG = T
	bH = T
M:
	bI = c + 480 + bG<<2
	bJ = *(*int32)(unsafe.Add(b, uint32(bI)))
	if bH != 0 {
		goto N
	}
	if bJ == 0 {
		U = 1
		goto f
	}
	bK = 16777216
O:
	*(*int32)(unsafe.Add(b, uint32(bI))) = bK - bJ
	U = 0
f:
	if e <= aq {
		goto j
	}
	switch l - 25 {
	case 0:
		bL = 8388607
		goto k
	case 1:
		goto P
	default:
	}
j:
	av = bw + 1
	if as != 2 {
		n = as
		y = av
		j = D
		goto b
	}
	c8 = base.F64_sub(float64(1), D)
	bN = 2
	if U != 0 {
		n = bN
		y = av
		j = c8
		goto b
	}
	aT = float64(1)
	if 1024 <= e {
		goto Q
	}
	if -1023 < e {
		E = aT
		x = e
		goto c
	}
	da = base.F64_mul(aT, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto R
	}
	bQ = -2960
	if uint32(e) <= uint32(bQ) {
		goto S
	}
	bR = e
T:
	E = base.F64_mul(da, float64(2.004168360008973e-292))
	x = bR + 1938
c:
	n = bN
	y = av
	j = base.F64_sub(c8, base.F64_mul(E, base.F64_reinterpret_i64(base.I64_extend_i32_u(x+1023)<<52)))
b:
	if base.F64_eq(j, float64(0)) != 0 {
		goto U
	}
	i = 24 - l
	if 1024 <= i {
		goto V
	}
	if -1023 < i {
		F = j
		z = i
		goto d
	}
	df = base.F64_mul(j, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto W
	}
	ck = -2960
	if uint32(i) <= uint32(ck) {
		goto X
	}
	cl = i
Y:
	F = base.F64_mul(df, float64(2.004168360008973e-292))
	z = cl + 1938
d:
	ag = base.F64_mul(F, base.F64_reinterpret_i64(base.I64_extend_i32_u(z+1023)<<52))
	if base.F64_ge(ag, float64(1.6777216e+07)) != 0 {
		goto Z
	}
	cn = base.I32_trunc_sat_f64_s(ag)
	aG = d
	co = e
aa:
	*(*int32)(unsafe.Add(b, uint32(c+480+aG<<2))) = cn
	f = aG
	g = co
ab:
	if 0 <= f {
		goto ac
	}
ad:
	if f < 0 {
		goto ae
	}
	cD = 3
	if f&cD == cD {
		goto af
	}
	cE = 3
	aK = c + 160 + f<<(uint(cE)%32)
	cF = f
	cG = (f + 1) & cE
	dp = float64(0)
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = 1
	cI = cF - cH
	eg = *(*float64)(unsafe.Add(b, uint32(aK)))
	dq = base.F64_add(dp, eg)
	cJ = cG - cH
	if cJ != 0 {
		aK = aK - 8
		cF = cI
		cG = cJ
		dp = dq
		goto ag
	}
	aL = cI
	a1 = dq
ah:
	if uint32(f) < 3 {
		H = a1
		goto l
	}
	p = aL<<3 + c + 136
	cK = aL + 1
	dr = a1
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eh = *(*float64)(unsafe.Add(b, uint32(p+24)))
	ei = *(*float64)(unsafe.Add(b, uint32(p+16)))
	ej = *(*float64)(unsafe.Add(b, uint32(p+8)))
	ek = *(*float64)(unsafe.Add(b, uint32(p)))
	ds = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dr, eh), ei), ej), ek)
	cL = cK - 4
	if cL != 0 {
		p = p - 32
		cK = cL
		dr = ds
		goto ai
	}
	H = ds
l:
	if n != 0 {
		goto aj
	}
	dt = H
ak:
	*(*float64)(unsafe.Add(b, uint32(l1))) = dt
	el = *(*float64)(unsafe.Add(b, uint32(c)+160))
	a2 = base.F64_sub(el, H)
	if f <= 0 {
		ah = a2
		goto m
	}
	cM = 3
	cN = f & cM
	if uint32(cM) <= uint32(f-1) {
		goto al
	}
	dv = a2
	cP = 1
am:
	aN = c + 160 + cP<<3
	cQ = cN
	dw = dv
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eq = *(*float64)(unsafe.Add(b, uint32(aN)))
	dx = base.F64_add(dw, eq)
	cR = cQ - 1
	if cR != 0 {
		aN = aN + 8
		cQ = cR
		dw = dx
		goto an
	}
	ah = dx
m:
	if n != 0 {
		goto ao
	}
	dy = ah
ap:
	*(*float64)(unsafe.Add(b, uint32(l1)+8)) = dy
	m.G0 = c + 560
	m.StepsLeft = a
	return y & 7
q:
	r = a4
	goto r
s:
	a6 = l3 + h
	a7 = 2
	J = c + 320
	aj = I
	K = r<<(uint(a7)%32) - l3<<(uint(a7)%32) + 25910376
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = ai + aj
	if 0 <= a8 {
		goto ar
	}
	cS = float64(0)
as:
	*(*float64)(unsafe.Add(b, uint32(J))) = cS
	if -1 <= a8 {
		goto at
	}
	cT = float64(0)
au:
	*(*float64)(unsafe.Add(b, uint32(J+8))) = cT
	L = aj + 2
	if a6&-2 != L {
		J = J + 16
		aj = L
		K = K + 8
		goto aq
	}
	if a6&1 == 0 {
		goto g
	}
	ak = ai + L
	a9 = L
	goto t
ar:
	dA = *(*int32)(unsafe.Add(b, uint32(K-4)))
	cS = base.F64_convert_i32_s(dA)
	goto as
at:
	dB = *(*int32)(unsafe.Add(b, uint32(K)))
	cT = base.F64_convert_i32_s(dB)
	goto au
u:
	cU = float64(0)
	goto v
w:
	am = h
	goto x
y:
	t = al
	an = l3<<3 + c + 304
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto aw
	}
	N = an
	O = l0
	ba = 0
	cV = float64(0)
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dR = *(*float64)(unsafe.Add(b, uint32(O)))
	bb = 8
	dS = *(*float64)(unsafe.Add(b, uint32(N+bb)))
	dT = *(*float64)(unsafe.Add(b, uint32(O+bb)))
	dU = *(*float64)(unsafe.Add(b, uint32(N)))
	aO = base.F64_add(base.F64_add(cV, base.F64_mul(dR, dS)), base.F64_mul(dT, dU))
	bc = 16
	ao = ba + 2
	if l3&2147483646 != ao {
		N = N - bc
		O = O + bc
		ba = ao
		cV = aO
		goto ax
	}
	if l3&1 == 0 {
		cX = aO
		goto ay
	}
	ap = ao
	cW = aO
az:
	bd = 3
	dV = *(*float64)(unsafe.Add(b, uint32(l0+ap<<(uint(bd)%32))))
	dW = *(*float64)(unsafe.Add(b, uint32(c+320+(t+s-ap)<<(uint(bd)%32))))
	cX = base.F64_add(cW, base.F64_mul(dV, dW))
ay:
	*(*float64)(unsafe.Add(b, uint32(c+t<<3))) = cX
	if base.B2i32(am == t) == 0 {
		t = t + 1
		an = an + 8
		goto av
	}
	goto h
aw:
	ap = 0
	cW = float64(0)
	goto az
A:
	bm = bj
	aS = aP
	bn = d
	goto C
D:
	c4 = base.F64_mul(B, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aA
	}
	bo = 3069
	if uint32(bo) <= uint32(e) {
		goto aB
	}
	bp = e
aC:
	C = base.F64_mul(c4, float64(8.98846567431158e+307))
	u = bp - 2046
	goto a
aA:
	C = c4
	u = e - 1023
	goto a
aB:
	bp = bo
	goto aC
E:
	C = c5
	u = e + 969
	goto a
F:
	br = bq
	goto G
I:
	if base.F64_ge(D, float64(0.5)) != 0 {
		as = 2
		bw = v
		goto K
	}
	n = 0
	y = v
	j = D
	goto b
H:
	bs = d<<2 + c + 476
	bt = *(*int32)(unsafe.Add(b, uint32(bs)))
	bu = bt >> (uint(bf) % 32)
	bv = bt - bu<<(uint(bf)%32)
	*(*int32)(unsafe.Add(b, uint32(bs))) = bv
	ar = bu + v
	S = bv >> (uint(47-l) % 32)
	goto J
L:
	w = c + 480
	bx = T
	by = T
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(w)))
	if by != 0 {
		goto aE
	}
	if bz == 0 {
		goto aF
	}
	bA = 16777216
aG:
	*(*int32)(unsafe.Add(b, uint32(w))) = bA - bz
	bB = 0
aH:
	bC = w + 4
	bD = *(*int32)(unsafe.Add(b, uint32(bC)))
	if bB != 0 {
		goto aI
	}
	bE = 16777215
aJ:
	*(*int32)(unsafe.Add(b, uint32(bC))) = bE - bD
	at = 1
	bF = 0
aK:
	au = bx + 2
	if d&2147483646 != au {
		w = w + 8
		bx = au
		by = at
		goto aD
	}
	if d&1 == 0 {
		U = bF
		goto f
	}
	bG = au
	bH = at
	goto M
aF:
	bB = 1
	goto aH
aE:
	bA = 16777215
	goto aG
aL:
	at = 0
	bF = 1
	goto aK
aI:
	if bD == 0 {
		goto aL
	}
	bE = 16777216
	goto aJ
N:
	bK = 16777215
	goto O
k:
	bM = d<<2 + c + 476
	dF = *(*int32)(unsafe.Add(b, uint32(bM)))
	*(*int32)(unsafe.Add(b, uint32(bM))) = dF & bL
	goto j
P:
	bL = 4194303
	goto k
Q:
	c9 = base.F64_mul(aT, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aM
	}
	bO = 3069
	if uint32(bO) <= uint32(e) {
		goto aN
	}
	bP = e
aO:
	E = base.F64_mul(c9, float64(8.98846567431158e+307))
	x = bP - 2046
	goto c
aM:
	E = c9
	x = e - 1023
	goto c
aN:
	bP = bO
	goto aO
R:
	E = da
	x = e + 969
	goto c
S:
	bR = bQ
	goto T
U:
	if d <= h {
		goto n
	}
	bS = d - h
	bT = bS & 3
	bU = 0
	if uint32(h-d) <= 4294967292 {
		goto aP
	}
	b0 = bU
	b1 = d
aQ:
	ay = bg + b1<<2
	b2 = b0
	b3 = bT
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dK = *(*int32)(unsafe.Add(b, uint32(ay)))
	b4 = dK | b2
	b5 = b3 - 1
	if b5 != 0 {
		ay = ay - 4
		b2 = b4
		b3 = b5
		goto aR
	}
	b6 = b4
aS:
	if b6 == 0 {
		goto n
	}
	az = d<<2 + c + 476
	b7 = d
	b8 = e
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = b7 - 1
	ca = b8 - 24
	dL = *(*int32)(unsafe.Add(b, uint32(az)))
	if dL == 0 {
		az = az - 4
		b7 = b9
		b8 = ca
		goto aT
	}
	f = b9
	g = ca
	goto ab
n:
	aA = bg + h<<(uint(bh)%32)
	cb = d
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = cb + 1
	dM = *(*int32)(unsafe.Add(b, uint32(aA)))
	if dM == 0 {
		aA = aA - 4
		cb = aB
		goto aU
	}
	aC = c + 312 + (l3+d)<<3
	aD = d
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = l3 + aD
	V = aD + 1
	dN = *(*int32)(unsafe.Add(b, uint32(r<<(uint(bh)%32)+25910368+V<<2)))
	*(*float64)(unsafe.Add(b, uint32(c+320+cc<<3))) = base.F64_convert_i32_s(dN)
	if l3 <= 0 {
		goto aW
	}
	cd = 0
	db = float64(0)
	if s != 0 {
		goto aX
	}
	aF = cd
	dd = db
aY:
	ch = 3
	d4 = *(*float64)(unsafe.Add(b, uint32(l0+aF<<(uint(ch)%32))))
	d5 = *(*float64)(unsafe.Add(b, uint32(c+320+(cc-aF)<<(uint(ch)%32))))
	aV = base.F64_add(dd, base.F64_mul(d4, d5))
o:
	*(*float64)(unsafe.Add(b, uint32(c+V<<3))) = aV
	if V < aB {
		aC = aC + 8
		aD = V
		goto aV
	}
	d = aB
	goto z
aP:
	bV = bS & -4
	o = c + 464 + d<<2
	bW = bU
	bX = d
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dG = *(*int32)(unsafe.Add(b, uint32(o)))
	aw = 4
	dH = *(*int32)(unsafe.Add(b, uint32(o+aw)))
	dI = *(*int32)(unsafe.Add(b, uint32(o+8)))
	dJ = *(*int32)(unsafe.Add(b, uint32(o+12)))
	ax = dG | (dH | (dI | (dJ | bW)))
	bY = bX - aw
	bZ = bV - aw
	if bZ != 0 {
		bV = bZ
		o = o - 16
		bW = ax
		bX = bY
		goto aZ
	}
	if bT == 0 {
		b6 = ax
		goto aS
	}
	b0 = ax
	b1 = bY
	goto aQ
aW:
	aV = float64(0)
	goto o
aX:
	W = aC
	X = l0
	ce = cd
	dc = db
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d0 = *(*float64)(unsafe.Add(b, uint32(X)))
	cf = 8
	d1 = *(*float64)(unsafe.Add(b, uint32(W+cf)))
	d2 = *(*float64)(unsafe.Add(b, uint32(X+cf)))
	d3 = *(*float64)(unsafe.Add(b, uint32(W)))
	aU = base.F64_add(base.F64_add(dc, base.F64_mul(d0, d1)), base.F64_mul(d2, d3))
	cg = 16
	aE = ce + 2
	if l3&2147483646 != aE {
		W = W - cg
		X = X + cg
		ce = aE
		dc = aU
		goto a0
	}
	if l3&1 == 0 {
		aV = aU
		goto o
	}
	aF = aE
	dd = aU
	goto aY
V:
	de = base.F64_mul(j, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto a1
	}
	ci = 3069
	if uint32(ci) <= uint32(i) {
		goto a2
	}
	cj = i
a3:
	F = base.F64_mul(de, float64(8.98846567431158e+307))
	z = cj - 2046
	goto d
a1:
	F = de
	z = i - 1023
	goto d
a2:
	cj = ci
	goto a3
W:
	F = df
	z = i + 969
	goto d
X:
	cl = ck
	goto Y
Z:
	cm = base.I32_trunc_sat_f64_s(base.F64_mul(ag, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(b, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(ag, base.F64_mul(base.F64_convert_i32_s(cm), float64(-1.6777216e+07))))
	cn = cm
	aG = d + 1
	co = l
	goto aa
ac:
	aW = float64(1)
	if 1024 <= g {
		goto a4
	}
	if -1023 < g {
		G = aW
		A = g
		goto e
	}
	dh = base.F64_mul(aW, float64(2.004168360008973e-292))
	if 4294965304 < uint32(g) {
		goto a5
	}
	cr = -2960
	if uint32(g) <= uint32(cr) {
		goto a6
	}
	cs = g
a7:
	G = base.F64_mul(dh, float64(2.004168360008973e-292))
	A = cs + 1938
e:
	aX = base.F64_mul(G, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	if f&1 != 0 {
		goto a8
	}
	dO = *(*int32)(unsafe.Add(b, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(b, uint32(c+f<<3))) = base.F64_mul(aX, base.F64_convert_i32_s(dO))
	di = base.F64_mul(aX, float64(5.960464477539063e-08))
	Y = f - 1
a9:
	if f != 0 {
		goto ba
	}
bb:
	ab = c + f<<3
	ac = f
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = f - ac
	if h < aH {
		goto bd
	}
	ad = aH
be:
	if ad < 0 {
		goto bf
	}
	cw = ad + 1
	cx = 3
	cy = cw & cx
	if uint32(ad) < uint32(cx) {
		goto bg
	}
	aI = 0
	k = aI
	cz = aI
	dl = float64(0)
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[77])))
	ae = ab + k
	d7 = *(*float64)(unsafe.Add(b, uint32(ae)))
	d8 = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[78])))
	d9 = *(*float64)(unsafe.Add(b, uint32(ae+8)))
	ea = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[79])))
	eb = *(*float64)(unsafe.Add(b, uint32(ae+16)))
	ec = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[80])))
	ed = *(*float64)(unsafe.Add(b, uint32(ae+24)))
	aZ = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dl, base.F64_mul(d6, d7)), base.F64_mul(d8, d9)), base.F64_mul(ea, eb)), base.F64_mul(ec, ed))
	aJ = cz - 4
	if aI-cw&-4 != aJ {
		k = k + 32
		cz = aJ
		dl = aZ
		goto bh
	}
	if cy == 0 {
		a0 = aZ
		goto p
	}
	dm = aZ
	cA = 0 - aJ
bi:
	af = cA << 3
	cB = cy
	dn = dm
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ee = *(*float64)(unsafe.Add(b, uint32(af)+uint32(_consts[77])))
	ef = *(*float64)(unsafe.Add(b, uint32(ab+af)))
	do = base.F64_add(dn, base.F64_mul(ee, ef))
	cC = cB - 1
	if cC != 0 {
		af = af + 8
		cB = cC
		dn = do
		goto bj
	}
	a0 = do
p:
	*(*float64)(unsafe.Add(b, uint32(c+160+aH<<3))) = a0
	if 0 < ac {
		ab = ab - 8
		ac = ac - 1
		goto bc
	}
	goto ad
a4:
	dg = base.F64_mul(aW, float64(8.98846567431158e+307))
	if uint32(g) < 2047 {
		goto bk
	}
	cp = 3069
	if uint32(cp) <= uint32(g) {
		goto bl
	}
	cq = g
bm:
	G = base.F64_mul(dg, float64(8.98846567431158e+307))
	A = cq - 2046
	goto e
bk:
	G = dg
	A = g - 1023
	goto e
bl:
	cq = cp
	goto bm
a5:
	G = dh
	A = g + 969
	goto e
a6:
	cs = cr
	goto a7
a8:
	di = aX
	Y = f
	goto a9
ba:
	Z = Y<<2 + c + 476
	aa = Y<<3 + c - 8
	ct = Y + 1
	aY = di
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = float64(5.960464477539063e-08)
	dk = base.F64_mul(aY, dj)
	dP = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_mul(dk, base.F64_convert_i32_s(dP))
	cu = 8
	dQ = *(*int32)(unsafe.Add(b, uint32(Z+4)))
	*(*float64)(unsafe.Add(b, uint32(aa+cu))) = base.F64_mul(aY, base.F64_convert_i32_s(dQ))
	cv = ct - 2
	if cv != 0 {
		Z = Z - cu
		aa = aa - 16
		ct = cv
		aY = base.F64_mul(dk, dj)
		goto bn
	}
	goto bb
bd:
	ad = h
	goto be
bf:
	a0 = float64(0)
	goto p
bg:
	dm = float64(0)
	cA = 0
	goto bi
ae:
	H = float64(0)
	goto l
af:
	aL = f
	a1 = float64(0)
	goto ah
aj:
	dt = base.F64_neg(H)
	goto ak
al:
	q = c + 192
	aM = 0
	du = a2
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	em = *(*float64)(unsafe.Add(b, uint32(q-24)))
	en = *(*float64)(unsafe.Add(b, uint32(q-16)))
	eo = *(*float64)(unsafe.Add(b, uint32(q-8)))
	ep = *(*float64)(unsafe.Add(b, uint32(q)))
	a3 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(du, em), en), eo), ep)
	cO = aM + 4
	if f&2147483644 != cO {
		q = q + 32
		aM = cO
		du = a3
		goto bo
	}
	if cN == 0 {
		ah = a3
		goto m
	}
	dv = a3
	cP = aM + 5
	goto am
ao:
	dy = base.F64_neg(ah)
	goto ap
}
